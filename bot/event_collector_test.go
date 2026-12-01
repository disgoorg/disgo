package bot

import (
	"testing"
	"time"
)

type testEvent struct {
	client *Client
}

func (e *testEvent) Client() *Client {
	return e.client
}

func (e *testEvent) SequenceNumber() int {
	return 1
}

// Closing a collector while its handler is blocked sending an unread event must not deadlock.
func TestEventCollector_CloseWhileHandlerBlocked(t *testing.T) {
	client := &Client{EventManager: NewEventManager(nil)}

	filtered := make(chan struct{})
	_, closeCollector := NewEventCollector(client, func(e *testEvent) bool {
		close(filtered)
		return true
	})

	dispatched := make(chan struct{})
	go func() {
		defer close(dispatched)
		client.EventManager.DispatchEvent(&testEvent{client: client})
	}()

	// The handler is now about to block sending to the collector channel, which nobody reads.
	<-filtered

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		closeCollector()
	}()

	for _, c := range []chan struct{}{closed, dispatched} {
		select {
		case <-c:
		case <-time.After(2 * time.Second):
			t.Fatal("closing the event collector deadlocked with a blocked handler")
		}
	}
}

// Closing a collector after DispatchEvent snapshotted the listeners but before the collector's handler ran
// must not panic sending on the closed channel, which would skip the remaining listeners.
func TestEventCollector_CloseDuringDispatch(t *testing.T) {
	for range 50 {
		client := &Client{EventManager: NewEventManager(nil)}

		entered := make(chan struct{})
		release := make(chan struct{})
		client.EventManager.AddEventListeners(NewListenerFunc(func(e *testEvent) {
			close(entered)
			<-release
		}))
		_, closeCollector := NewEventCollector(client, func(e *testEvent) bool { return true })
		ran := false
		client.EventManager.AddEventListeners(NewListenerFunc(func(e *testEvent) {
			ran = true
		}))

		dispatched := make(chan struct{})
		go func() {
			defer close(dispatched)
			client.EventManager.DispatchEvent(&testEvent{client: client})
		}()

		<-entered
		closeCollector()
		close(release)
		<-dispatched

		if !ran {
			t.Fatal("listener after the collector did not run, the collector handler panicked")
		}
	}
}

func TestEventManager_ReentrantListenerMutationNoDeadlock(t *testing.T) {
	em := NewEventManager(nil)

	var selfListener EventListener
	executed := false

	selfListener = NewListenerFunc(func(e *testEvent) {
		executed = true
		// Re-entrantly remove self during callback execution
		em.RemoveEventListeners(selfListener)
	})

	em.AddEventListeners(selfListener)

	done := make(chan struct{})
	go func() {
		defer close(done)
		em.DispatchEvent(&testEvent{})
	}()

	select {
	case <-done:
		if !executed {
			t.Fatal("expected listener to execute")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("DispatchEvent deadlocked on re-entrant listener mutation")
	}
}

// Closing the collector must close the channel, so ranging over it ends.
func TestEventCollector_CloseClosesChannel(t *testing.T) {
	client := &Client{EventManager: NewEventManager(nil)}

	ch, closeCollector := NewEventCollector(client, func(e *testEvent) bool { return true })
	closeCollector()

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("expected channel to be closed, received an event")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected channel to be closed after closing the collector")
	}
}
