package bot

import (
	"testing"
	"time"

	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

func newTestMemberChunkingManager() *memberChunkingManagerImpl {
	client := &Client{Caches: cache.New()}
	return NewMemberChunkingManager(client, nil, nil).(*memberChunkingManagerImpl)
}

// The cancel func returned by the RequestMembersChan family is called after the request is done when it
// is deferred, and the request is gone once the last chunk arrived. Closing the channel twice panics.
func TestMemberChunkingCancelAfterCompletion(t *testing.T) {
	m := newTestMemberChunkingManager()
	request := m.addRequest("nonce", make(chan discord.Member), nil)

	m.HandleChunk(gateway.EventGuildMembersChunk{Nonce: "nonce", ChunkCount: 1})

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("cancel after the request finished panicked: %v", r)
		}
	}()
	request.cancel()
}

// Cancelling a request whose channel a chunk handler is blocked sending on closes the channel under the
// sender, which panics in the gateway event handler.
func TestMemberChunkingCancelWhileHandlerBlocked(t *testing.T) {
	m := newTestMemberChunkingManager()
	request := m.addRequest("nonce", make(chan discord.Member), nil)

	panicked := make(chan any, 1)
	go func() {
		defer func() { panicked <- recover() }()
		m.HandleChunk(gateway.EventGuildMembersChunk{
			Nonce:      "nonce",
			ChunkCount: 2,
			Members:    []discord.Member{{User: discord.User{ID: 1}}},
		})
	}()

	// HandleChunk holds the request lock while it sends, so a failed TryLock means it is about to send
	deadline := time.Now().Add(2 * time.Second)
	for request.TryLock() {
		request.Unlock()
		if time.Now().After(deadline) {
			t.Fatal("HandleChunk never started")
		}
		time.Sleep(time.Millisecond)
	}

	request.cancel()

	select {
	case r := <-panicked:
		if r != nil {
			t.Fatalf("cancelling while a chunk handler was sending panicked: %v", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("HandleChunk did not return after the request was cancelled")
	}
}
