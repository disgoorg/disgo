package bot

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"sync"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

var _ MemberChunkingManager = (*memberChunkingManagerImpl)(nil)

// ErrNoUserIDs is returned when no user IDs are provided to request members.
var ErrNoUserIDs = errors.New("no user ids to request")

// NewMemberChunkingManager returns a new [MemberChunkingManager] with the given [MemberChunkingFilter].
func NewMemberChunkingManager(client *Client, logger *slog.Logger, memberChunkingFilter MemberChunkingFilter) MemberChunkingManager {
	if memberChunkingFilter == nil {
		memberChunkingFilter = MemberChunkingFilterNone
	}
	if logger == nil {
		logger = slog.Default()
	}
	logger = logger.With(slog.String("name", "bot_member_chunking_manager"))

	return &memberChunkingManagerImpl{
		client:               client,
		logger:               logger,
		memberChunkingFilter: memberChunkingFilter,
		chunkingRequests:     map[string]*chunkingRequest{},
	}
}

// MemberChunkingManager is used to request members for guilds from the discord Gateway
// via Request Guild Members ([gateway.MessageDataRequestGuildMembers]) and to collect the resulting Guild Members Chunk events ([gateway.EventGuildMembersChunk]).
//
// See: https://discord.com/developers/docs/events/gateway-events#request-guild-members
type MemberChunkingManager interface {
	// MemberChunkingFilter returns the configured [MemberChunkingFilter] used by this [MemberChunkingManager].
	MemberChunkingFilter() MemberChunkingFilter

	// HandleChunk handles the [gateway.EventGuildMembersChunk] event payloads from the discord Gateway.
	HandleChunk(payload gateway.EventGuildMembersChunk)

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
	// Returns a channel which will receive the members.
	// Returns a function which can be used to cancel the request and close the channel.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersChan(guildID snowflake.ID, presences bool, userIDs ...snowflake.ID) (<-chan discord.Member, func(), error)
	// RequestAllMembersChan requests all members ([discord.Member]) from the given guildID.
	// Returns a channel which will receive the members.
	// Returns a function which can be used to cancel the request and close the channel.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func(), error)
	// RequestMembersWithQueryChan requests members ([discord.Member]) from the given guildID whose username starts with query.
	// limit is the maximum number of members to send matching the query; a limit of 0 can be used with an empty query to return all members.
	// Returns a channel which will receive the members.
	// Returns a function which can be used to cancel the request and close the channel.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func(), error)
	// RequestMembersWithFilterChan requests all members ([discord.Member]) from the given guildID. memberFilterFunc is used to filter all returned members.
	// Returns a channel which will receive the members.
	// Returns a function which can be used to cancel the request and close the channel.
	// presences requests the members' presences as well and requires the [gateway.IntentGuildPresences].
	// Notice: This action requires the [gateway.IntentGuildMembers].
	RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error)
}

type chunkingRequest struct {
	sync.Mutex
	// ctx is cancelled when the request ends, so HandleChunk stops sending to memberChan.
	ctx    context.Context
	cancel context.CancelFunc

	memberChan       chan<- discord.Member
	memberFilterFunc func(member discord.Member) bool

	chunks int
}

type memberChunkingManagerImpl struct {
	client               *Client
	logger               *slog.Logger
	memberChunkingFilter MemberChunkingFilter

	chunkingRequestsMu sync.RWMutex
	chunkingRequests   map[string]*chunkingRequest
}

func (m *memberChunkingManagerImpl) MemberChunkingFilter() MemberChunkingFilter {
	return m.memberChunkingFilter
}

func (m *memberChunkingManagerImpl) HandleChunk(payload gateway.EventGuildMembersChunk) {
	m.chunkingRequestsMu.RLock()
	request, ok := m.chunkingRequests[payload.Nonce]
	m.chunkingRequestsMu.RUnlock()
	if !ok {
		m.logger.Debug("received unknown member chunk event", slog.Any("payload", payload))
		return
	}

	request.Lock()
	defer request.Unlock()

	// the request ended while this chunk was waiting for the lock
	if request.ctx.Err() != nil {
		return
	}

	for _, member := range payload.Members {
		// try to cache member
		m.client.Caches.AddMember(member)
		if request.memberFilterFunc != nil && !request.memberFilterFunc(member) {
			continue
		}
		select {
		case request.memberChan <- member:
		case <-request.ctx.Done():
			return
		}
	}

	// all chunks sent cleanup
	if request.chunks == payload.ChunkCount-1 {
		request.cancel()
		return
	}
	request.chunks++
}

// addRequest registers a new request. Cancelling its context removes the request and closes memberChan.
func (m *memberChunkingManagerImpl) addRequest(nonce string, memberChan chan<- discord.Member, memberFilterFunc func(member discord.Member) bool) *chunkingRequest {
	// not derived from the caller's context, as its expiry would look like a completed request
	ctx, cancel := context.WithCancel(context.Background())
	request := &chunkingRequest{
		ctx:              ctx,
		cancel:           cancel,
		memberChan:       memberChan,
		memberFilterFunc: memberFilterFunc,
	}

	m.chunkingRequestsMu.Lock()
	m.chunkingRequests[nonce] = request
	m.chunkingRequestsMu.Unlock()

	context.AfterFunc(ctx, func() {
		m.chunkingRequestsMu.Lock()
		delete(m.chunkingRequests, nonce)
		m.chunkingRequestsMu.Unlock()

		// wait for HandleChunk to stop sending
		request.Lock()
		defer request.Unlock()
		close(memberChan)
	})
	return request
}

func (m *memberChunkingManagerImpl) requestGuildMembersChan(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error) {
	shard, err := m.client.Shard(guildID)
	if err != nil {
		return nil, nil, err
	}

	if shard.Intents().Missing(gateway.IntentGuildMembers) {
		return nil, nil, discord.ErrNoGuildMembersIntent
	}
	if presences && shard.Intents().Missing(gateway.IntentGuildPresences) {
		return nil, nil, discord.ErrNoGuildPresencesIntent
	}

	var nonce string
	for {
		nonce = rand.Text()
		m.chunkingRequestsMu.RLock()
		_, ok := m.chunkingRequests[nonce]
		m.chunkingRequestsMu.RUnlock()
		if !ok {
			break
		}
	}
	memberChan := make(chan discord.Member)
	request := m.addRequest(nonce, memberChan, memberFilterFunc)

	command := gateway.MessageDataRequestGuildMembers{
		GuildID:   guildID,
		Query:     query,
		Limit:     limit,
		Presences: presences,
		UserIDs:   userIDs,
		Nonce:     nonce,
	}

	return memberChan, request.cancel, shard.Send(ctx, gateway.OpcodeRequestGuildMembers, command)
}

func (m *memberChunkingManagerImpl) requestGuildMembers(ctx context.Context, guildID snowflake.ID, presences bool, query *string, limit *int, userIDs []snowflake.ID, memberFilterFunc func(member discord.Member) bool) ([]discord.Member, error) {
	var members []discord.Member
	memberChan, cls, err := m.requestGuildMembersChan(ctx, guildID, presences, query, limit, userIDs, memberFilterFunc)
	if err != nil {
		return nil, err
	}
	for {
		select {
		case <-ctx.Done():
			cls()
			return nil, ctx.Err()
		case member, ok := <-memberChan:
			if !ok {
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
	return m.requestGuildMembersChan(context.Background(), guildID, presences, nil, nil, userIDs, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithQueryChan(guildID snowflake.ID, presences bool, query string, limit int) (<-chan discord.Member, func(), error) {
	return m.requestGuildMembersChan(context.Background(), guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestAllMembersChan(guildID snowflake.ID, presences bool) (<-chan discord.Member, func(), error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(context.Background(), guildID, presences, &query, &limit, nil, nil)
}

func (m *memberChunkingManagerImpl) RequestMembersWithFilterChan(guildID snowflake.ID, presences bool, memberFilterFunc func(member discord.Member) bool) (<-chan discord.Member, func(), error) {
	query := ""
	limit := 0
	return m.requestGuildMembersChan(context.Background(), guildID, presences, &query, &limit, nil, memberFilterFunc)
}
