package voice

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/disgoorg/snowflake/v2"
)

type fakeManagerConn struct {
	Conn
	onClose func(context.Context)
	closes  atomic.Int32
}

func (c *fakeManagerConn) Close(ctx context.Context) {
	c.closes.Add(1)
	if c.onClose != nil {
		c.onClose(ctx)
	}
}

func TestManagerCloseDetachesConnsBeforeClosing(t *testing.T) {
	const (
		guild1 = snowflake.ID(1)
		guild2 = snowflake.ID(2)
		guild3 = snowflake.ID(3)
	)

	var (
		mgr   Manager
		mu    sync.Mutex
		conns = make(map[snowflake.ID]*fakeManagerConn)
	)

	createFn := func(guildID, _ snowflake.ID, _ StateUpdateFunc, removeConnFunc func(), _ ...ConnConfigOpt) Conn {
		c := &fakeManagerConn{}
		c.onClose = func(context.Context) {
			if guildID == guild1 {
				if got := mgr.GetConn(guild1); got != nil {
					t.Errorf("expected guild1 detached from manager before Close, got %v", got)
				}
				// Simulate a new connection being created while the previous snapshot is closing.
				mgr.CreateConn(guild3)
			}
			removeConnFunc()
		}
		mu.Lock()
		conns[guildID] = c
		mu.Unlock()
		return c
	}

	mgr = NewManager(
		func(context.Context, snowflake.ID, *snowflake.ID, bool, bool) error { return nil },
		snowflake.ID(99),
		WithConnCreateFunc(createFn),
	)

	mgr.CreateConn(guild1)
	mgr.CreateConn(guild2)

	mgr.Close(context.Background())

	mu.Lock()
	c1 := conns[guild1]
	c2 := conns[guild2]
	c3 := conns[guild3]
	mu.Unlock()

	if c1.closes.Load() != 1 || c2.closes.Load() != 1 {
		t.Fatalf("expected guild1 and guild2 closed once, got c1=%d c2=%d", c1.closes.Load(), c2.closes.Load())
	}
	if c3 == nil {
		t.Fatal("expected guild3 to be created during Close")
	}
	if c3.closes.Load() != 0 {
		t.Fatalf("expected newly created guild3 not to be closed, got %d", c3.closes.Load())
	}
	if got := mgr.GetConn(guild3); got != c3 {
		t.Fatalf("expected guild3 to remain registered after Close, got %v", got)
	}
}

func TestManagerCloseConcurrentReaders(t *testing.T) {
	mgr := NewManager(
		func(context.Context, snowflake.ID, *snowflake.ID, bool, bool) error { return nil },
		snowflake.ID(99),
		WithConnCreateFunc(func(_, _ snowflake.ID, _ StateUpdateFunc, removeConnFunc func(), _ ...ConnConfigOpt) Conn {
			return &fakeManagerConn{
				onClose: func(context.Context) {
					runtime.Gosched()
					removeConnFunc()
				},
			}
		}),
	)

	const count = 8
	for i := 1; i <= count; i++ {
		mgr.CreateConn(snowflake.ID(i))
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					for i := 1; i <= count; i++ {
						_ = mgr.GetConn(snowflake.ID(i))
						mgr.RemoveConn(snowflake.ID(i))
					}
				}
			}
		}()
	}

	mgr.Close(context.Background())
	close(stop)
	wg.Wait()
}

func TestManagerCloseConnWhileIteratingConns(t *testing.T) {
	mgr := NewManager(
		func(context.Context, snowflake.ID, *snowflake.ID, bool, bool) error { return nil },
		snowflake.ID(99),
		WithConnCreateFunc(func(_, _ snowflake.ID, _ StateUpdateFunc, removeConnFunc func(), _ ...ConnConfigOpt) Conn {
			return &fakeManagerConn{onClose: func(context.Context) { removeConnFunc() }}
		}),
	)
	mgr.CreateConn(snowflake.ID(1))
	mgr.CreateConn(snowflake.ID(2))

	done := make(chan struct{})
	go func() {
		defer close(done)
		for conn := range mgr.Conns() {
			conn.Close(context.Background())
		}
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("closing a conn while iterating Conns deadlocked")
	}

	for conn := range mgr.Conns() {
		t.Fatalf("expected no conns left, got %v", conn)
	}
}
