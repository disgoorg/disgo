package ctxhelper

import (
	"context"
	"testing"
)

func TestMerge(t *testing.T) {
	t.Run("canceled by other", func(t *testing.T) {
		other, cancelOther := context.WithCancel(context.Background())
		ctx, cancel := Merge(context.Background(), other)
		defer cancel()

		cancelOther()
		<-ctx.Done()
	})

	t.Run("canceled by ctx", func(t *testing.T) {
		parent, cancelParent := context.WithCancel(context.Background())
		ctx, cancel := Merge(parent, context.Background())
		defer cancel()

		cancelParent()
		<-ctx.Done()
	})

	t.Run("cancel func", func(t *testing.T) {
		ctx, cancel := Merge(context.Background(), context.Background())
		cancel()
		<-ctx.Done()
	})

	t.Run("other already done", func(t *testing.T) {
		other, cancelOther := context.WithCancel(context.Background())
		cancelOther()
		ctx, cancel := Merge(context.Background(), other)
		defer cancel()

		<-ctx.Done()
	})
}
