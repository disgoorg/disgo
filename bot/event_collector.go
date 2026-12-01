package bot

import (
	"context"
	"sync"
)

// WaitForEvent waits for an [Event] passing the filterFunc and then calls the actionFunc.
// You can cancel this function with the passed [context.Context], in which case the cancelFunc gets called.
func WaitForEvent[E Event](client *Client, ctx context.Context, filterFunc func(e E) bool, actionFunc func(e E), cancelFunc func()) {
	ch, cancel := NewEventCollector(client, filterFunc)

	select {
	case <-ctx.Done():
		cancel()
		if cancelFunc != nil {
			cancelFunc()
		}
	case e := <-ch:
		cancel()
		if actionFunc != nil {
			actionFunc(e)
		}
	}
}

// NewEventCollector returns a channel to which the events ([Event]) of type E that pass the filterFunc are sent, and a function which can be used to stop the event collector.
// The close function needs to be called to stop the event collector.
func NewEventCollector[E Event](client *Client, filterFunc func(e E) bool) (<-chan E, func()) {
	ch := make(chan E)
	var once sync.Once

	handler := NewListenerFunc(func(e E) {
		if !filterFunc(e) {
			return
		}
		ch <- e
	})
	client.EventManager.AddEventListeners(handler)

	return ch, func() {
		once.Do(func() {
			client.EventManager.RemoveEventListeners(handler)
			close(ch)
		})
	}
}
