package sharding

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"testing"

	"github.com/disgoorg/snowflake/v2"
	"github.com/gorilla/websocket"

	"github.com/disgoorg/disgo/gateway"
)

type shard struct {
	id    int
	count int
}

func TestSplit(t *testing.T) {
	var guildIDs []snowflake.ID
	for i := range 16 {
		guildIDs = append(guildIDs, snowflake.ID(i))
	}

	shards := []shard{
		{0, 4},
		{1, 4},
		{2, 4},
		{3, 4},
	}

	printShards(shards, guildIDs)

	fmt.Println("-----")

	shards = []shard{
		{0, 12},
		{4, 12},
		{8, 12},
		{1, 4},
		{2, 4},
		{3, 4},
	}

	printShards(shards, guildIDs)
}

func printShards(shards []shard, guildIDs []snowflake.ID) {
	for _, s := range shards {
		for _, guildID := range guildIDs {
			shardID := ShardIDByGuild(guildID, s.count)
			if shardID == s.id {
				fmt.Printf("shard %d/%d handles guild %d\n", s.id, s.count, guildID)
			}
		}
	}
}

// fakeShard is a real, unopened gateway whose Open and Close don't touch the network.
type fakeShard struct {
	gateway.Gateway
}

func (s *fakeShard) Open(context.Context) error { return nil }
func (s *fakeShard) Close(context.Context)      {}

func TestCloseHandlerSplitsIntoTheClosingShardsGuilds(t *testing.T) {
	var (
		mu     sync.Mutex
		opened []shard
	)
	m := New("token", nil, nil,
		WithShardIDs(0, 1),
		WithShardCount(2),
		WithAutoScaling(true),
		WithLogger(slog.New(slog.DiscardHandler)),
		WithGatewayCreateFunc(func(token string, eventHandlerFunc gateway.EventHandlerFunc, closeHandlerFunc gateway.CloseHandlerFunc, opts ...gateway.ConfigOpt) gateway.Gateway {
			g := &fakeShard{Gateway: gateway.New(token, eventHandlerFunc, closeHandlerFunc, opts...)}
			mu.Lock()
			opened = append(opened, shard{g.ShardID(), g.ShardCount()})
			mu.Unlock()
			return g
		}),
	).(*shardManagerImpl)
	m.Open(context.Background())

	shardingRequired := &websocket.CloseError{Code: gateway.CloseEventCodeShardingRequired.Code}

	// Split shard 0 of 2 first, which raises the manager's shard count to 4, then shard 1 of 2.
	for _, id := range []int{0, 1} {
		mu.Lock()
		opened = nil
		mu.Unlock()

		m.closeHandler(m.Shard(id), shardingRequired)

		want := []shard{{id, 4}, {id + 2, 4}}
		slices.SortFunc(opened, func(a, b shard) int { return a.id - b.id })
		if !slices.Equal(opened, want) {
			t.Fatalf("splitting shard %d of 2 opened %v, want %v", id, opened, want)
		}
	}

	// Every guild must be handled by exactly one of the shards that are left.
	for i := range 16 {
		guildID := snowflake.ID(i << 22)
		var handlers int
		for s := range m.Shards() {
			if ShardIDByGuild(guildID, s.ShardCount()) == s.ShardID() {
				handlers++
			}
		}
		if handlers != 1 {
			t.Errorf("guild %d is handled by %d shards, want 1", guildID, handlers)
		}
	}
}
