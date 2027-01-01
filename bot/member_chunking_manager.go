package bot

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

var _ MemberChunkingManager = (*memberChunkingManagerImpl)(nil)

var (
	// ErrNoUserIDs is returned when no user IDs are provided to request members.
	ErrNoUserIDs = errors.New("no user ids to request")

	// ErrMemberChunkingInterrupted is returned when a shard starts a new gateway session after some, but not all, chunks of a request arrived.
	// Discord does not send the remaining chunks to the new session.
	ErrMemberChunkingInterrupted = errors.New("member chunking interrupted by a new gateway session")

	// ErrMemberChunkingClosed is returned when the gateway is closed for good while a request is still waiting or running.
	ErrMemberChunkingClosed = errors.New("member chunking stopped as the gateway was closed")

	// errMemberChunkingCompleted is the cancel cause of a request for which all chunks arrived.
	errMemberChunkingCompleted = errors.New("member chunking completed")
)

const (
	// allMembersCooldownMargin is added to the all members cooldown, as a request can reach Discord faster than the one before it
	// and would then arrive before the cooldown is over.
	allMembersCooldownMargin = time.Second

	// notReadyRetryDelay is how long the queue waits before sending again when the shard is not ready.
	notReadyRetryDelay = time.Second
)

// NewMemberChunkingManager returns a new [MemberChunkingManager] for the given [Client], configured by the given opts.
func NewMemberChunkingManager(client *Client, opts ...MemberChunkingManagerConfigOpt) MemberChunkingManager {
	cfg := defaultMemberChunkingManagerConfig()
	cfg.apply(opts)

	return &memberChunkingManagerImpl{
		logger:               cfg.Logger,
		memberChunkingFilter: cfg.MemberChunkingFilter,
		config:               cfg,
		notReadyRetryDelay:   notReadyRetryDelay,
		resolveShard: func(guildID snowflake.ID) (int, gateway.Intents, error) {
			shard, err := client.Shard(guildID)
			if err != nil {
				return 0, 0, err
			}
			return shard.ShardID(), shard.Intents(), nil
		},
		send: func(ctx context.Context, command gateway.MessageDataRequestGuildMembers) error {
			shard, err := client.Shard(command.GuildID)
			if err != nil {
				return err
			}
			return shard.Send(ctx, gateway.OpcodeRequestGuildMembers, command)
		},
		addMember: func(member discord.Member) {
			client.Caches.AddMember(member)
		},
		addPresence: func(presence discord.Presence) {
			client.Caches.AddPresence(presence)
		},
		chunkingRequests: map[string]*chunkingRequest{},
		queues:           map[int]*chunkingQueue{},
		cooldowns:        map[snowflake.ID]time.Time{},
	}
}

// MemberChunkingManager is used to request members for guilds from the discord Gateway
// via Request Guild Members ([gateway.MessageDataRequestGuildMembers]) and to collect the resulting Guild Members Chunk events ([gateway.EventGuildMembersChunk]).
//
// Requests are queued per shard and sent one at a time, as fast as the gateway's rate limiter ([gateway.RateLimiter]) allows.
// Requests for all members of a guild wait [DefaultAllMembersRequestCooldown] between each other, as Discord requires,
// and a request Discord rate limits ([gateway.EventRateLimited]) is sent again once the limit is over.
// Requests made by [MemberChunkingManager.HandleGuildCreate] are only sent while no other request is waiting.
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
	// Requests made by HandleGuildCreate always end, as the new session sends a [gateway.EventGuildCreate] for every guild again.
	HandleReady(shardID int)
	// HandleGatewayClose handles the gateway of the given shard closing without reconnecting. err is why it closed.
	// All requests of the shard end with [ErrMemberChunkingClosed].
	HandleGatewayClose(shardID int, err error)
	// HandleGuildCreate handles a [gateway.EventGuildCreate]: for a guild becoming ready, becoming available again or being joined.
	// It requests all members of the guild if the [MemberChunkingFilter] allows it and the event does not already contain every member.
	// The members and presences only go to the cache. Presences are requested as well if the shard has the [gateway.IntentGuildPresences],
	// unless disabled with [WithMemberChunkingManagerPresences].
	HandleGuildCreate(event gateway.EventGuildCreate)
	// Close ends all requests with [ErrMemberChunkingClosed]. It is called by [Client.Close].
	Close()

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
	// Returns a function which cancels the request if it is still running, and returns why the request ended.
	// Call it after the channel is closed to check for errors: it returns nil only if all members were sent.
	// The request is queued, so errors while sending it are returned by that function and not by this method.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersChan(guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) (<-chan discord.Member, func() error, error)
	// RequestAllMembersChan requests all members ([discord.Member]) from the given guildID.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which cancels the request if it is still running, and returns why the request ended.
	// Call it after the channel is closed to check for errors: it returns nil only if all members were sent.
	// The request is queued, so errors while sending it are returned by that function and not by this method.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func() error, error)
	// RequestMembersWithQueryChan requests members ([discord.Member]) from the given guildID whose username starts with query.
	// limit is the maximum number of members to send matching the query; a limit of 0 can be used with an empty query to return all members.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which cancels the request if it is still running, and returns why the request ended.
	// Call it after the channel is closed to check for errors: it returns nil only if all members were sent.
	// The request is queued, so errors while sending it are returned by that function and not by this method.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func() error, error)
	// RequestMembersWithFilterChan requests all members ([discord.Member]) from the given guildID. memberFilterFunc is used to filter all returned members.
	// Returns a channel which will receive the members. It is closed once all members were sent, or when the request fails or is cancelled.
	// Returns a function which cancels the request if it is still running, and returns why the request ended.
	// Call it after the channel is closed to check for errors: it returns nil only if all members were sent.
	// The request is queued, so errors while sending it are returned by that function and not by this method.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func() error, error)
}

type chunkingRequest struct {
	nonce      string
	shardID    int
	command    gateway.MessageDataRequestGuildMembers
	allMembers bool
	// automatic is true for requests made by HandleGuildCreate. They are sent after all other requests.
	automatic bool

	// ctx is done when the request ends: all chunks arrived, it was cancelled, or it failed. Its cause is why, see err.
	// Cancelling it never blocks, memberChan is closed from another goroutine.
	ctx    context.Context
	cancel context.CancelCauseFunc

	memberFilterFunc func(member discord.Member) bool

	// mu guards memberChan, sent and chunks. memberChan is only sent to and closed while holding mu,
	// and only closed after ctx is done, so a sender that holds mu and sees ctx not done can send safely.
	mu         sync.Mutex
	memberChan chan discord.Member
	sent       bool
	chunks     int
}

func (r *chunkingRequest) isDone() bool {
	return r.ctx.Err() != nil
}

// err returns why the request ended, or nil if it is still running or all members arrived.
func (r *chunkingRequest) err() error {
	if err := context.Cause(r.ctx); !errors.Is(err, errMemberChunkingCompleted) {
		return err
	}
	return nil
}

func (r *chunkingRequest) setSent(sent bool) {
	r.mu.Lock()
	r.sent = sent
	r.mu.Unlock()
}

// chunkingQueue holds the requests of one shard that wait to be sent. It is guarded by memberChunkingManagerImpl.queuesMu.
type chunkingQueue struct {
	shardID int
	pending []*chunkingRequest
	// automatic holds the requests made by HandleGuildCreate. They are only sent while pending is empty.
	automatic []*chunkingRequest
	running   bool
}

func (q *chunkingQueue) push(request *chunkingRequest, front bool) {
	requests := &q.pending
	if request.automatic {
		requests = &q.automatic
	}
	if front {
		*requests = slices.Insert(*requests, 0, request)
		return
	}
	*requests = append(*requests, request)
}

// pop returns the next request to send, or nil if the queue is empty.
func (q *chunkingQueue) pop() *chunkingRequest {
	requests := &q.pending
	if len(*requests) == 0 {
		requests = &q.automatic
	}
	if len(*requests) == 0 {
		return nil
	}
	request := (*requests)[0]
	(*requests)[0] = nil
	*requests = (*requests)[1:]
	return request
}

type memberChunkingManagerImpl struct {
	logger               *slog.Logger
	memberChunkingFilter MemberChunkingFilter
	config               memberChunkingManagerConfig
	notReadyRetryDelay   time.Duration

	resolveShard func(guildID snowflake.ID) (shardID int, intents gateway.Intents, err error)
	send         func(ctx context.Context, command gateway.MessageDataRequestGuildMembers) error
	addMember    func(member discord.Member)
	addPresence  func(presence discord.Presence)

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

	for _, presence := range payload.Presences {
		m.addPresence(presence)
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
		case <-request.ctx.Done():
		}
	}
	request.chunks++
	last := request.chunks >= payload.ChunkCount
	request.mu.Unlock()

	if last {
		request.cancel(errMemberChunkingCompleted)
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
	// Discord knows best how long the cooldown still is, so this also shortens the one set when sending the request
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
	for _, request := range m.requests() {
		if request.shardID != shardID || request.isDone() {
			continue
		}
		// the new session sends a GUILD_CREATE for every guild, which requests the members again
		if request.automatic {
			request.cancel(ErrMemberChunkingInterrupted)
			continue
		}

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
		m.logger.Warn("member request interrupted by a new gateway session", slog.Int("shard_id", shardID), slog.String("guild_id", request.command.GuildID.String()), slog.Int("chunks", chunks))
		request.cancel(ErrMemberChunkingInterrupted)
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

	presences := m.config.Presences && intents.Has(gateway.IntentGuildPresences)
	query := ""
	limit := 0
	// nobody reads these members: HandleChunk caches them and the filter keeps them out of the channel
	if _, err = m.newRequest(context.Background(), guildID, presences, &query, &limit, nil, func(discord.Member) bool { return false }, true); err != nil {
		m.logger.Error("failed to chunk guild on guild_create", slog.String("guild_id", guildID.String()), slog.Any("err", err))
	}
}

func (m *memberChunkingManagerImpl) HandleGatewayClose(shardID int, err error) {
	if err == nil {
		err = ErrMemberChunkingClosed
	} else {
		err = fmt.Errorf("%w: %w", ErrMemberChunkingClosed, err)
	}
	for _, request := range m.requests() {
		if request.shardID == shardID {
			request.cancel(err)
		}
	}
}

func (m *memberChunkingManagerImpl) Close() {
	for _, request := range m.requests() {
		request.cancel(ErrMemberChunkingClosed)
	}
}

// requests returns all requests that have not ended yet.
func (m *memberChunkingManagerImpl) requests() []*chunkingRequest {
	m.chunkingRequestsMu.RLock()
	defer m.chunkingRequestsMu.RUnlock()
	return slices.Collect(maps.Values(m.chunkingRequests))
}

func (m *memberChunkingManagerImpl) enqueue(request *chunkingRequest, front bool) {
	m.queuesMu.Lock()
	queue, ok := m.queues[request.shardID]
	if !ok {
		queue = &chunkingQueue{shardID: request.shardID}
		m.queues[request.shardID] = queue
	}
	queue.push(request, front)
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
		request := queue.pop()
		if request == nil {
			queue.running = false
			m.queuesMu.Unlock()
			return
		}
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

		request.setSent(true)
		err := m.send(request.ctx, request.command)

		switch {
		case err == nil:
			if request.allMembers && m.config.AllMembersCooldown > 0 {
				m.setCooldown(request.command.GuildID, m.config.AllMembersCooldown+allMembersCooldownMargin)
			}

		case request.isDone():
			// it ended while it was being sent, nothing left to do

		case errors.Is(err, discord.ErrShardNotReady) || errors.Is(err, discord.ErrShardNotConnected):
			request.setSent(false)
			m.logger.Debug("shard not ready, waiting to send member request", slog.Int("shard_id", queue.shardID), slog.Any("err", err))
			m.enqueue(request, true)
			time.Sleep(m.notReadyRetryDelay)

		default:
			request.setSent(false)
			m.logger.Error("failed to send member request", slog.String("guild_id", request.command.GuildID.String()), slog.Any("err", err))
			request.cancel(err)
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

// setCooldown makes requests for all members of the guild wait for d. It replaces the current cooldown of the guild.
func (m *memberChunkingManagerImpl) setCooldown(guildID snowflake.ID, d time.Duration) {
	now := time.Now()

	m.cooldownsMu.Lock()
	defer m.cooldownsMu.Unlock()
	m.cooldowns[guildID] = now.Add(d)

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

func (m *memberChunkingManagerImpl) newRequest(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool, automatic bool) (*chunkingRequest, error) {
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

	requestCtx, cancel := context.WithCancelCause(ctx)
	request := &chunkingRequest{
		shardID: shardID,
		command: gateway.MessageDataRequestGuildMembers{
			GuildID:   guildID,
			Query:     query,
			Limit:     limit,
			Presences: presences,
			// the request is sent later, when the caller may have changed the slice already
			UserIDs: slices.Clone(userIDs),
		},
		allMembers:       len(userIDs) == 0 && query != nil && *query == "" && limit != nil && *limit == 0,
		automatic:        automatic,
		ctx:              requestCtx,
		cancel:           cancel,
		memberFilterFunc: memberFilterFunc,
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

	context.AfterFunc(requestCtx, func() {
		m.chunkingRequestsMu.Lock()
		delete(m.chunkingRequests, request.nonce)
		m.chunkingRequestsMu.Unlock()

		// wait for HandleChunk to stop sending
		request.mu.Lock()
		defer request.mu.Unlock()
		close(request.memberChan)
	})

	m.enqueue(request, false)
	return request, nil
}

func (m *memberChunkingManagerImpl) requestGuildMembersChan(guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func() error, error) {
	request, err := m.newRequest(context.Background(), guildID, presences, query, limit, userIDs, memberFilterFunc, false)
	if err != nil {
		return nil, nil, err
	}
	return request.memberChan, func() error {
		request.cancel(context.Canceled)
		return request.err()
	}, nil
}

func (m *memberChunkingManagerImpl) requestGuildMembers(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) ([]discord.Member, error) {
	request, err := m.newRequest(ctx, guildID, presences, query, limit, userIDs, memberFilterFunc, false)
	if err != nil {
		return nil, err
	}

	var members []discord.Member
	for {
		select {
		case <-ctx.Done():
			// the request's context derives from ctx, so the request ends as well
			return nil, ctx.Err()
		case member, ok := <-request.memberChan:
			if !ok {
				if err = request.err(); err != nil {
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					return nil, err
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

func (m *memberChunkingManagerImpl) RequestMembersChan(guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) (<-chan discord.Member, func() error, error) {
	if len(userIDs) == 0 {
		return nil, nil, ErrNoUserIDs
	}
	return m.requestGuildMembersChan(guildID, presences, nil, nil, userIDs, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func() error, error) {
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func() error, error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func() error, error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(guildID, presences, &query, &limit, nil, memberFilterFunc)
}
