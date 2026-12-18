package main

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/disgo/webhook"
)

var (
	webhookID    = snowflake.GetEnv("webhook_id")
	webhookToken = os.Getenv("webhook_token")
)

func main() {
	slog.Info("starting webhook example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	// construct new webhook client
	client := webhook.New(webhookID, webhookToken)
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client.Close(closeCtx)
	}()

	// new sync.WaitGroup to await all messages to be sent before shutting down
	var wg sync.WaitGroup

	// send 10 messages with the webhook
	for i := range 10 {
		wg.Add(1)
		go send(&wg, client, i+1)
	}

	// wait for all messages to be sent
	wg.Wait()
	slog.Info("exiting webhook example...")
}

// send(s) a message to the webhook
func send(wg *sync.WaitGroup, client *webhook.Client, i int) {
	defer wg.Done()

	if _, err := client.CreateMessage(discord.NewWebhookMessageCreate().
		WithContentf("test %d", i),
		rest.CreateWebhookMessageParams{Wait: true},
		// delay each request by 2 seconds
		rest.WithDelay(2*time.Second),
	); err != nil {
		slog.Error("error while sending message to webhook", slog.Any("err", err), slog.Int("i", i))
	}
}
