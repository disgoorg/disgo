package bot

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

var _ MemberChunkingManager = (*memberChunkingManagerImpl)(nil)

// ErrNoUserIDs is returned when no user IDs are provided to request members.
var ErrNoUserIDs = errors.New("no user ids to request")

// ErrMemberChunkingInterrupted is returned when a shard starts a new gateway session after some, but not all, chunks of a request arrived.
// Discord does not send the remaining chunks to the new session.
var ErrMemberChunkingInterrupted = errors.New("member chunking interrupted by a new gateway session")

// NewMemberChunkingManager returns a new [MemberChunkingManager] with the given [MemberChunkingFilter].
func NewMemberChunkingManager(client *Client, logger *slog.Logger, memberChunkingFilter MemberChunkingFilter, opts ...MemberChunkingManagerConfigOpt) MemberChunkingManager {
	cfg := defaultMemberChunkingManagerConfig()
	cfg.apply(opts)

	m := newMemberChunkingManager(memberChunkingLogger(logger), memberChunkingFilter, cfg)
	m.client = client
	m.resolveShard = func(guildID snowflake.ID) (int, gateway.Intents, error) {
		shard, err := client.Shard(guildID)
		if err != nil {
			return 0, 0, err
		}
		return shard.ShardID(), shard.Intents(), nil
	}
	m.send = func(ctx context.Context, command gateway.MessageDataRequestGuildMembers) error {
		shard, err := client.Shard(command.GuildID)
		if err != nil {
			return err
		}
		return shard.Send(ctx, gateway.OpcodeRequestGuildMembers, command)
	}
	m.addMember = func(member discord.Member) {
		client.Caches.AddMember(member)
	}
	return m
}

func newMemberChunkingManager(logger *slog.Logger, memberChunkingFilter MemberChunkingFilter, cfg memberChunkingManagerConfig) *memberChunkingManagerImpl {
	if memberChunkingFilter == nil {
		memberChunkingFilter = MemberChunkingFilterNone
	}
	return &memberChunkingManagerImpl{
		logger:               logger,
		memberChunkingFilter: memberChunkingFilter,
		config:               cfg,
		chunkingRequests:     map[string]*chunkingRequest{},
		queues:               map[int]*chunkingQueue{},
		cooldowns:            map[snowflake.ID]time.Time{},
	}
}

// MemberChunkingManager is used to request members for guilds from the discord Gateway
// via Request Guild Members ([gateway.MessageDataRequestGuildMembers]) and to collect the resulting Guild Members Chunk events ([gateway.EventGuildMembersChunk]).
//
// Requests are queued per shard and sent one at a time, at most one every [DefaultMemberChunkingSendInterval] by default.
// Requests for all members of a guild wait [DefaultAllMembersRequestCooldown] between each other, as Discord requires,
// and a request Discord rate limits ([gateway.EventRateLimited]) is sent again once the limit is over.
// A request also waits while its shard is not ready, so it can be made before the shard has connected.
//
// See: https://discord.com/developers/docs/events/gateway-events#request-guild-members
type MemberChunkingManager interface {
	// MemberChunkingFilter returns the configured [MemberChunkingFilter] used by this [MemberChunkingManager].
	MemberChunkingFilter() MemberChunkingFilter

	// HandleChunk handles the [gateway.EventGuildMembersChunk] event payloads from the discord Gateway.
	HandleChunk(payload gateway.EventGuildMembersChunk)
	// HandleRateLimited handles the [gateway.EventRateLimited] event payloads from the discord Gateway.
	// A rate limited request is sent again after [gateway.EventRateLimited.RetryAfter].
	HandleRateLimited(shardID int, event gateway.EventRateLimited)
	// HandleReady handles a new gateway session ([gateway.EventReady]) of the given shard.
	// Discord sends no more chunks for requests of the previous session:
	// a request that got no chunks yet is sent again, the others end with [ErrMemberChunkingInterrupted].
	HandleReady(shardID int)
	// HandleGuildCreate handles a [gateway.EventGuildCreate]: for a guild becoming ready, becoming available again or being joined.
	// It requests all members of the guild if the [MemberChunkingFilter] allows it and the event does not already contain every member.
	// The members only go to the cache. Presences are requested as well if the shard has the [gateway.IntentGuildPresences].
	HandleGuildCreate(event gateway.EventGuildCreate)

	// RequestMembers requests members ([discord.Member]) from the given guildID and userIDs.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembers(ctx context.Context, guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) ([]discord.Member, error)
	// RequestAllMembers requests all members ([discord.Member]) from the given guildID.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestAllMembers(ctx context.Context, guildID snowflake.ID, presences bool) ([]discord.Member, error)
	// RequestMembersWithQuery requests members ([discord.Member]) from the given guildID whose username starts with query.
	// limit is the maximum number of members to send matching the query; a limit of 0 can be used with an empty query to return all members.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithQuery(ctx context.Context, guildID snowflake.ID, presences bool, query string, limit int) ([]discord.Member, error)
	// RequestMembersWithFilter requests all members ([discord.Member]) from the given guildID. memberFilterFunc is used to filter all returned members.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithFilter(ctx context.Context, guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) ([]discord.Member, error)

	// RequestMembersChan requests members ([discord.Member]) from the given guildID and userIDs.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which can be used to cancel the request and close the channel.
	// The request is queued, so errors while sending it are logged and end the request instead of being returned.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersChan(guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) (<-chan discord.Member, func(), error)
	// RequestAllMembersChan requests all members ([discord.Member]) from the given guildID.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which can be used to cancel the request and close the channel.
	// The request is queued, so errors while sending it are logged and end the request instead of being returned.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func(), error)
	// RequestMembersWithQueryChan requests members ([discord.Member]) from the given guildID whose username starts with query.
	// limit is the maximum number of members to send matching the query; a limit of 0 can be used with an empty query to return all members.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which can be used to cancel the request and close the channel.
	// The request is queued, so errors while sending it are logged and end the request instead of being returned.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func(), error)
	// RequestMembersWithFilterChan requests all members ([discord.Member]) from the given guildID. memberFilterFunc is used to filter all returned members.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which can be used to cancel the request and close the channel.
	// The request is queued, so errors while sending it are logged and end the request instead of being returned.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error)
}

type chunkingRequest struct {
	nonce      string
	shardID    int
	command    gateway.MessageDataRequestGuildMembers
	allMembers bool

	// ctx is cancelled when the request ends, which stops a send that waits in the gateway's rate limiter.
	ctx    context.Context
	cancel context.CancelFunc

	memberFilterFunc func(member discord.Member) bool

	// done is closed when the request ends: all chunks arrived, it was cancelled, or it failed.
	done       chan struct{}
	finishOnce sync.Once
	// err is set before done is closed and may be read after done or memberChan is closed.
	err error

	// mu guards memberChan, sent and chunks. memberChan is only sent to and closed while holding mu,
	// and only closed after done, so a sender that holds mu and sees done open can send safely.
	mu         sync.Mutex
	memberChan chan discord.Member
	sent       bool
	chunks     int
}

func (r *chunkingRequest) isDone() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

func (r *chunkingRequest) setSent(sent bool) {
	r.mu.Lock()
	r.sent = sent
	r.mu.Unlock()
}

// chunkingQueue holds the requests of one shard that wait to be sent. It is guarded by memberChunkingManagerImpl.queuesMu.
type chunkingQueue struct {
	shardID  int
	pending  []*chunkingRequest
	running  bool
	nextSend time.Time
}

type memberChunkingManagerImpl struct {
	client               *Client
	logger               *slog.Logger
	memberChunkingFilter MemberChunkingFilter
	config               memberChunkingManagerConfig

	resolveShard func(guildID snowflake.ID) (shardID int, intents gateway.Intents, err error)
	send         func(ctx context.Context, command gateway.MessageDataRequestGuildMembers) error
	addMember    func(member discord.Member)

	chunkingRequestsMu sync.RWMutex
	chunkingRequests   map[string]*chunkingRequest

	queuesMu sync.Mutex
	queues   map[int]*chunkingQueue

	cooldownsMu       sync.Mutex
	cooldowns         map[snowflake.ID]time.Time
	lastCooldownSweep time.Time
}

func (m *memberChunkingManagerImpl) MemberChunkingFilter() MemberChunkingFilter {
	return m.memberChunkingFilter
}

func (m *memberChunkingManagerImpl) HandleChunk(payload gateway.EventGuildMembersChunk) {
	m.chunkingRequestsMu.RLock()
	request, ok := m.chunkingRequests[payload.Nonce]
	m.chunkingRequestsMu.RUnlock()
	if !ok {
		m.logger.Debug("received unknown member chunk event", slog.String("nonce", payload.Nonce), slog.String("guild_id", payload.GuildID.String()))
		return
	}

	request.mu.Lock()
	for _, member := range payload.Members {
		// try to cache member
		m.addMember(member)
		if request.isDone() {
			continue
		}
		if request.memberFilterFunc != nil && !request.memberFilterFunc(member) {
			continue
		}
		select {
		case request.memberChan <- member:
		case <-request.done:
		}
	}
	request.chunks++
	last := request.chunks >= payload.ChunkCount
	request.mu.Unlock()

	if last {
		m.finish(request, nil)
	}
}

func (m *memberChunkingManagerImpl) HandleRateLimited(shardID int, event gateway.EventRateLimited) {
	if event.Opcode != gateway.OpcodeRequestGuildMembers {
		return
	}
	meta, ok := event.Meta.(gateway.RateLimitedMetadataRequestGuildMembers)
	if !ok {
		return
	}

	retryAfter := time.Duration(event.RetryAfter * float64(time.Second))
	m.setCooldown(meta.GuildID, retryAfter)

	m.chunkingRequestsMu.RLock()
	request, ok := m.chunkingRequests[meta.Nonce]
	m.chunkingRequestsMu.RUnlock()
	if !ok {
		m.logger.Debug("received rate limit for unknown member request", slog.Int("shard_id", shardID), slog.String("nonce", meta.Nonce), slog.String("guild_id", meta.GuildID.String()))
		return
	}

	m.logger.Debug("member request rate limited, retrying", slog.String("guild_id", meta.GuildID.String()), slog.Duration("retry_after", retryAfter))
	request.setSent(false)
	m.retryAfter(request, retryAfter)
}

func (m *memberChunkingManagerImpl) HandleReady(shardID int) {
	var requests []*chunkingRequest
	m.chunkingRequestsMu.RLock()
	for _, request := range m.chunkingRequests {
		if request.shardID == shardID {
			requests = append(requests, request)
		}
	}
	m.chunkingRequestsMu.RUnlock()

	for _, request := range requests {
		request.mu.Lock()
		sent, chunks := request.sent, request.chunks
		if sent && chunks == 0 {
			request.sent = false
		}
		request.mu.Unlock()

		// not sent yet: it still waits in the queue or for a retry
		if !sent {
			continue
		}
		if chunks == 0 {
			m.enqueue(request, true)
			continue
		}
		m.finish(request, ErrMemberChunkingInterrupted)
	}
}

func (m *memberChunkingManagerImpl) HandleGuildCreate(event gateway.EventGuildCreate) {
	guildID := event.ID
	if !m.memberChunkingFilter(guildID) {
		return
	}
	// small guilds can come with every member already, then there is nothing left to request
	if event.MemberCount > 0 && len(event.Members) >= event.MemberCount {
		return
	}

	_, intents, err := m.resolveShard(guildID)
	if err != nil {
		m.logger.Error("failed to get shard of guild on guild_create", slog.String("guild_id", guildID.String()), slog.Any("err", err))
		return
	}

	query := ""
	limit := 0
	// nobody reads these members: HandleChunk caches them and the filter keeps them out of the channel
	if _, err = m.newRequest(context.Background(), guildID, intents.Has(gateway.IntentGuildPresences), &query, &limit, nil, func(discord.Member) bool { return false }); err != nil {
		m.logger.Error("failed to chunk guild on guild_create", slog.String("guild_id", guildID.String()), slog.Any("err", err))
	}
}

// finish ends the request with err, closes its channel and forgets it. Only the first call has an effect.
func (m *memberChunkingManagerImpl) finish(request *chunkingRequest, err error) {
	request.finishOnce.Do(func() {
		request.err = err
		close(request.done)
		request.cancel()

		// a HandleChunk blocked on sending a member sees done, returns and unlocks
		request.mu.Lock()
		close(request.memberChan)
		request.mu.Unlock()

		m.chunkingRequestsMu.Lock()
		delete(m.chunkingRequests, request.nonce)
		m.chunkingRequestsMu.Unlock()
	})
}

func (m *memberChunkingManagerImpl) enqueue(request *chunkingRequest, front bool) {
	m.queuesMu.Lock()
	queue, ok := m.queues[request.shardID]
	if !ok {
		queue = &chunkingQueue{shardID: request.shardID}
		m.queues[request.shardID] = queue
	}
	if front {
		queue.pending = append([]*chunkingRequest{request}, queue.pending...)
	} else {
		queue.pending = append(queue.pending, request)
	}
	start := !queue.running
	queue.running = true
	m.queuesMu.Unlock()

	if start {
		go m.processQueue(queue)
	}
}

func (m *memberChunkingManagerImpl) retryAfter(request *chunkingRequest, delay time.Duration) {
	time.AfterFunc(delay, func() {
		if !request.isDone() {
			m.enqueue(request, false)
		}
	})
}

// processQueue sends the queued requests of one shard one at a time and returns once the queue is empty.
func (m *memberChunkingManagerImpl) processQueue(queue *chunkingQueue) {
	for {
		m.queuesMu.Lock()
		if len(queue.pending) == 0 {
			queue.running = false
			m.queuesMu.Unlock()
			return
		}
		request := queue.pending[0]
		queue.pending[0] = nil
		queue.pending = queue.pending[1:]
		wait := time.Until(queue.nextSend)
		m.queuesMu.Unlock()

		if request.isDone() {
			continue
		}

		if request.allMembers {
			if cooldown := m.cooldownRemaining(request.command.GuildID); cooldown > 0 {
				m.retryAfter(request, cooldown)
				continue
			}
		}

		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-timer.C:
			case <-request.done:
				timer.Stop()
				continue
			}
		}

		request.setSent(true)
		err := m.send(request.ctx, request.command)

		m.queuesMu.Lock()
		queue.nextSend = time.Now().Add(m.config.SendInterval)
		m.queuesMu.Unlock()

		switch {
		case err == nil:
			if request.allMembers {
				m.setCooldown(request.command.GuildID, m.config.AllMembersCooldown)
			}

		case request.ctx.Err() != nil:
			request.setSent(false)
			m.finish(request, request.ctx.Err())

		case errors.Is(err, discord.ErrShardNotReady) || errors.Is(err, discord.ErrShardNotConnected):
			request.setSent(false)
			m.logger.Debug("shard not ready, waiting to send member request", slog.Int("shard_id", queue.shardID), slog.Any("err", err))
			m.enqueue(request, true)
			time.Sleep(m.config.NotReadyRetryDelay)

		default:
			request.setSent(false)
			m.logger.Error("failed to send member request", slog.String("guild_id", request.command.GuildID.String()), slog.Any("err", err))
			m.finish(request, err)
		}
	}
}

func (m *memberChunkingManagerImpl) cooldownRemaining(guildID snowflake.ID) time.Duration {
	m.cooldownsMu.Lock()
	defer m.cooldownsMu.Unlock()
	until, ok := m.cooldowns[guildID]
	if !ok {
		return 0
	}
	remaining := time.Until(until)
	if remaining <= 0 {
		delete(m.cooldowns, guildID)
		return 0
	}
	return remaining
}

// setCooldown makes requests for all members of the guild wait for d. It never shortens a longer cooldown.
func (m *memberChunkingManagerImpl) setCooldown(guildID snowflake.ID, d time.Duration) {
	if d <= 0 {
		return
	}
	now := time.Now()
	until := now.Add(d)

	m.cooldownsMu.Lock()
	defer m.cooldownsMu.Unlock()
	if current, ok := m.cooldowns[guildID]; !ok || until.After(current) {
		m.cooldowns[guildID] = until
	}

	// drop expired cooldowns now and then so guilds that are never requested again don't stay in the map
	if now.Sub(m.lastCooldownSweep) > time.Minute {
		m.lastCooldownSweep = now
		for id, t := range m.cooldowns {
			if now.After(t) {
				delete(m.cooldowns, id)
			}
		}
	}
}

func (m *memberChunkingManagerImpl) newRequest(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) (*chunkingRequest, error) {
	shardID, intents, err := m.resolveShard(guildID)
	if err != nil {
		return nil, err
	}

	if intents.Missing(gateway.IntentGuildMembers) {
		return nil, discord.ErrNoGuildMembersIntent
	}
	if presences && intents.Missing(gateway.IntentGuildPresences) {
		return nil, discord.ErrNoGuildPresencesIntent
	}

	requestCtx, cancel := context.WithCancel(ctx)
	request := &chunkingRequest{
		shardID: shardID,
		command: gateway.MessageDataRequestGuildMembers{
			GuildID:   guildID,
			Query:     query,
			Limit:     limit,
			Presences: presences,
			UserIDs:   userIDs,
		},
		allMembers:       len(userIDs) == 0 && query != nil && *query == "" && limit != nil && *limit == 0,
		ctx:              requestCtx,
		cancel:           cancel,
		memberFilterFunc: memberFilterFunc,
		done:             make(chan struct{}),
		memberChan:       make(chan discord.Member),
	}

	m.chunkingRequestsMu.Lock()
	for {
		request.nonce = rand.Text()
		if _, ok := m.chunkingRequests[request.nonce]; !ok {
			break
		}
	}
	request.command.Nonce = request.nonce
	m.chunkingRequests[request.nonce] = request
	m.chunkingRequestsMu.Unlock()

	m.enqueue(request, false)
	return request, nil
}

func (m *memberChunkingManagerImpl) requestGuildMembersChan(guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error) {
	request, err := m.newRequest(context.Background(), guildID, presences, query, limit, userIDs, memberFilterFunc)
	if err != nil {
		return nil, nil, err
	}
	return request.memberChan, func() {
		m.finish(request, context.Canceled)
	}, nil
}

func (m *memberChunkingManagerImpl) requestGuildMembers(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) ([]discord.Member, error) {
	request, err := m.newRequest(ctx, guildID, presences, query, limit, userIDs, memberFilterFunc)
	if err != nil {
		return nil, err
	}

	var members []discord.Member
	for {
		select {
		case <-ctx.Done():
			m.finish(request, ctx.Err())
			return nil, ctx.Err()
		case member, ok := <-request.memberChan:
			if !ok {
				if request.err != nil {
					return nil, request.err
				}
				return members, nil
			}
			members = append(members, member)
		}
	}
}

func (m *memberChunkingManagerImpl) RequestMembers(ctx context.Context, guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) ([]discord.Member, error) {
	if len(userIDs) == 0 {
		return nil, ErrNoUserIDs
	}
	return m.requestGuildMembers(ctx, guildID, presences, nil, nil, userIDs, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithQuery(ctx context.Context, guildID snowflake.ID, presences bool, query string, limit int) ([]discord.Member, error) {
	return m.requestGuildMembers(ctx, guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestAllMembers(ctx context.Context, guildID snowflake.ID, presences bool) ([]discord.Member, error) {
	query := ""
	limit := 0
	return m.requestGuildMembers(ctx, guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithFilter(ctx context.Context, guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) ([]discord.Member, error) {
	query := ""
	limit := 0
	return m.requestGuildMembers(ctx, guildID, presences, &query, &limit, nil, memberFilterFunc)
}

func (m *memberChunkingManagerImpl) RequestMembersChan(guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) (<-chan discord.Member, func(), error) {
	if len(userIDs) == 0 {
		return nil, nil, ErrNoUserIDs
	}
	return m.requestGuildMembersChan(guildID, presences, nil, nil, userIDs, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func(), error) {
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func(), error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, memberFilterFunc)
}
