package bot

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

type sentCommand struct {
	command gateway.MessageDataRequestGuildMembers
	at      time.Time
}

type fakeChunkingShard struct {
	mu      sync.Mutex
	sendErr []error // returned by the next sends, in order

	sent chan sentCommand
}

func newTestChunkingManager(t *testing.T, opts ...MemberChunkingManagerConfigOpt) (*memberChunkingManagerImpl, *fakeChunkingShard) {
	t.Helper()
	cfg := defaultMemberChunkingManagerConfig()
	cfg.SendInterval = 0
	cfg.NotReadyRetryDelay = 10 * time.Millisecond
	cfg.apply(opts)

	shard := &fakeChunkingShard{sent: make(chan sentCommand, 100)}
	m := newMemberChunkingManager(slog.New(slog.DiscardHandler), nil, cfg)
	m.resolveShard = func(snowflake.ID) (int, gateway.Intents, error) {
		return 0, gateway.IntentGuildMembers | gateway.IntentGuildPresences, nil
	}
	m.send = func(ctx context.Context, command gateway.MessageDataRequestGuildMembers) error {
		shard.mu.Lock()
		var err error
		if len(shard.sendErr) > 0 {
			err, shard.sendErr = shard.sendErr[0], shard.sendErr[1:]
		}
		shard.mu.Unlock()
		if err == nil {
			shard.sent <- sentCommand{command: command, at: time.Now()}
		}
		return err
	}
	m.addMember = func(discord.Member) {}
	return m, shard
}

func (s *fakeChunkingShard) next(t *testing.T) sentCommand {
	t.Helper()
	select {
	case c := <-s.sent:
		return c
	case <-time.After(2 * time.Second):
		t.Fatal("no member request was sent")
		return sentCommand{}
	}
}

func (s *fakeChunkingShard) none(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case c := <-s.sent:
		t.Fatalf("unexpected member request for guild %d", c.command.GuildID)
	case <-time.After(d):
	}
}

func chunk(command gateway.MessageDataRequestGuildMembers, index int, count int, userIDs ...snowflake.ID) gateway.EventGuildMembersChunk {
	members := make([]discord.Member, len(userIDs))
	for i, id := range userIDs {
		members[i] = discord.Member{GuildID: command.GuildID, User: discord.User{ID: id}}
	}
	return gateway.EventGuildMembersChunk{
		GuildID:    command.GuildID,
		Members:    members,
		ChunkIndex: index,
		ChunkCount: count,
		Nonce:      command.Nonce,
	}
}

func collect(t *testing.T, members <-chan discord.Member) []discord.Member {
	t.Helper()
	var all []discord.Member
	timeout := time.After(2 * time.Second)
	for {
		select {
		case member, ok := <-members:
			if !ok {
				return all
			}
			all = append(all, member)
		case <-timeout:
			t.Fatal("member channel was not closed")
		}
	}
}

func TestMemberChunkingManager_DeliversChunksAndCloses(t *testing.T) {
	m, shard := newTestChunkingManager(t)

	members, _, err := m.RequestAllMembersChan(1, false)
	if err != nil {
		t.Fatal(err)
	}
	sent := shard.next(t)

	go func() {
		m.HandleChunk(chunk(sent.command, 0, 2, 10, 11))
		m.HandleChunk(chunk(sent.command, 1, 2, 12))
	}()

	if got := collect(t, members); len(got) != 3 {
		t.Fatalf("got %d members, want 3", len(got))
	}
	// the channel closes just before the request is forgotten
	deadline := time.Now().Add(2 * time.Second)
	for {
		m.chunkingRequestsMu.RLock()
		remaining := len(m.chunkingRequests)
		m.chunkingRequestsMu.RUnlock()
		if remaining == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("finished request was not removed")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestMemberChunkingManager_PacesSends(t *testing.T) {
	const interval = 50 * time.Millisecond
	m, shard := newTestChunkingManager(t, WithMemberChunkingSendInterval(interval))

	for guildID := snowflake.ID(1); guildID <= 3; guildID++ {
		if _, _, err := m.RequestMembersChan(guildID, false, 10); err != nil {
			t.Fatal(err)
		}
	}

	previous := shard.next(t)
	for range 2 {
		current := shard.next(t)
		if gap := current.at.Sub(previous.at); gap < interval-5*time.Millisecond {
			t.Fatalf("sends %s apart, want at least %s", gap, interval)
		}
		previous = current
	}
}

func TestMemberChunkingManager_RetriesAfterRateLimited(t *testing.T) {
	m, shard := newTestChunkingManager(t, WithAllMembersRequestCooldown(0))

	members, _, err := m.RequestAllMembersChan(1, false)
	if err != nil {
		t.Fatal(err)
	}
	first := shard.next(t)

	const retryAfter = 100 * time.Millisecond
	m.HandleRateLimited(0, gateway.EventRateLimited{
		Opcode:     gateway.OpcodeRequestGuildMembers,
		RetryAfter: retryAfter.Seconds(),
		Meta:       gateway.RateLimitedMetadataRequestGuildMembers{GuildID: 1, Nonce: first.command.Nonce},
	})

	retried := shard.next(t)
	if retried.command.Nonce != first.command.Nonce {
		t.Fatal("retry used a different nonce")
	}
	if gap := retried.at.Sub(first.at); gap < retryAfter {
		t.Fatalf("retried after %s, want at least %s", gap, retryAfter)
	}

	go m.HandleChunk(chunk(retried.command, 0, 1, 10))
	if got := collect(t, members); len(got) != 1 {
		t.Fatalf("got %d members, want 1", len(got))
	}
}

func TestMemberChunkingManager_AllMembersCooldownPerGuild(t *testing.T) {
	const cooldown = 150 * time.Millisecond
	m, shard := newTestChunkingManager(t, WithAllMembersRequestCooldown(cooldown))

	if _, _, err := m.RequestAllMembersChan(1, false); err != nil {
		t.Fatal(err)
	}
	first := shard.next(t)

	// the same guild has to wait, another guild and a request for specific users don't
	if _, _, err := m.RequestAllMembersChan(1, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.RequestAllMembersChan(2, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.RequestMembersChan(1, false, 10); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		c := shard.next(t)
		if c.command.GuildID == 1 && c.command.UserIDs == nil {
			t.Fatal("second all members request for guild 1 was not delayed")
		}
	}

	again := shard.next(t)
	if again.command.GuildID != 1 || again.command.UserIDs != nil {
		t.Fatalf("unexpected request %+v", again.command)
	}
	if gap := again.at.Sub(first.at); gap < cooldown {
		t.Fatalf("second all members request after %s, want at least %s", gap, cooldown)
	}
}

func TestMemberChunkingManager_WaitsForReadyShard(t *testing.T) {
	m, shard := newTestChunkingManager(t)
	shard.sendErr = []error{discord.ErrShardNotReady, discord.ErrShardNotConnected}

	members, _, err := m.RequestMembersChan(1, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	sent := shard.next(t)

	go m.HandleChunk(chunk(sent.command, 0, 1, 10))
	if got := collect(t, members); len(got) != 1 {
		t.Fatalf("got %d members, want 1", len(got))
	}
}

func TestMemberChunkingManager_SendErrorEndsRequest(t *testing.T) {
	m, shard := newTestChunkingManager(t)
	sendErr := errors.New("boom")
	shard.sendErr = []error{sendErr}

	_, err := m.RequestMembers(context.Background(), 1, false, 10)
	if !errors.Is(err, sendErr) {
		t.Fatalf("got err %v, want %v", err, sendErr)
	}
}

func TestMemberChunkingManager_ReadyResendsOrInterrupts(t *testing.T) {
	m, shard := newTestChunkingManager(t)

	// a request without chunks is sent again
	waiting, _, err := m.RequestMembersChan(1, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	first := shard.next(t)

	// a request with some chunks can't be completed any more
	result := make(chan error, 1)
	go func() {
		_, err := m.RequestAllMembers(context.Background(), 2, false)
		result <- err
	}()
	partial := shard.next(t)
	m.HandleChunk(chunk(partial.command, 0, 2))

	m.HandleReady(0)

	select {
	case err := <-result:
		if !errors.Is(err, ErrMemberChunkingInterrupted) {
			t.Fatalf("got err %v, want %v", err, ErrMemberChunkingInterrupted)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("interrupted request did not end")
	}

	resent := shard.next(t)
	if resent.command.Nonce != first.command.Nonce {
		t.Fatal("request without chunks was not sent again")
	}
	go m.HandleChunk(chunk(resent.command, 0, 1, 10))
	if got := collect(t, waiting); len(got) != 1 {
		t.Fatalf("got %d members, want 1", len(got))
	}
}

// Cancelling a request while HandleChunk is blocked sending to its unread channel must neither deadlock nor panic.
func TestMemberChunkingManager_CancelWhileChunkBlocked(t *testing.T) {
	m, shard := newTestChunkingManager(t)

	_, cancel, err := m.RequestAllMembersChan(1, false)
	if err != nil {
		t.Fatal(err)
	}
	sent := shard.next(t)

	handled := make(chan struct{})
	go func() {
		m.HandleChunk(chunk(sent.command, 0, 1, 10, 11))
		close(handled)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()
	cancel()

	select {
	case <-handled:
	case <-time.After(2 * time.Second):
		t.Fatal("HandleChunk stayed blocked after cancel")
	}

	// a late chunk for the cancelled request is ignored
	m.HandleChunk(chunk(sent.command, 0, 1, 12))
}

func TestMemberChunkingManager_GuildCreateChunksIntoCache(t *testing.T) {
	m, shard := newTestChunkingManager(t)
	m.memberChunkingFilter = MemberChunkingFilterIncludeGuildIDs(1)

	var cachedMu sync.Mutex
	var cached []snowflake.ID
	m.addMember = func(member discord.Member) {
		cachedMu.Lock()
		cached = append(cached, member.User.ID)
		cachedMu.Unlock()
	}

	// the filter keeps guild 2 from being chunked
	m.HandleGuildCreate(guildCreate(2, 3))
	m.HandleGuildCreate(guildCreate(1, 3))

	sent := shard.next(t)
	if sent.command.GuildID != 1 || sent.command.Query == nil || *sent.command.Query != "" || sent.command.Limit == nil || *sent.command.Limit != 0 {
		t.Fatalf("unexpected request %+v", sent.command)
	}
	if !sent.command.Presences {
		t.Fatal("presences were not requested although the shard has the intent")
	}
	shard.none(t, 50*time.Millisecond)

	// nobody reads the members, so the chunks must not block
	done := make(chan struct{})
	go func() {
		m.HandleChunk(chunk(sent.command, 0, 2, 10, 11))
		m.HandleChunk(chunk(sent.command, 1, 2, 12))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HandleChunk blocked on a guild_create request")
	}

	cachedMu.Lock()
	defer cachedMu.Unlock()
	if len(cached) != 3 {
		t.Fatalf("cached %d members, want 3", len(cached))
	}
}

func TestMemberChunkingManager_CancelledWhileQueuedIsNotSent(t *testing.T) {
	m, shard := newTestChunkingManager(t, WithMemberChunkingSendInterval(100*time.Millisecond))

	if _, _, err := m.RequestMembersChan(1, false, 10); err != nil {
		t.Fatal(err)
	}
	_, cancel, err := m.RequestMembersChan(2, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	shard.next(t)
	cancel()
	shard.none(t, 200*time.Millisecond)
}

func guildCreate(guildID snowflake.ID, memberCount int) gateway.EventGuildCreate {
	var event gateway.EventGuildCreate
	event.ID = guildID
	event.MemberCount = memberCount
	return event
}
