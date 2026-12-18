package main

import (
	"errors"
	"log/slog"
	"os"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/rest"
)

var (
	token     = os.Getenv("disgo_token")
	channelID = snowflake.GetEnv("disgo_channel_id")
	// messageID is the message to start paginating from.
	messageID = snowflake.GetEnv("disgo_message_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	client := rest.New(rest.NewClient(token))

	// fetch up to 3 pages with 3 messages each
	page := client.GetMessagesPage(channelID, messageID, 3)
	for range 3 {
		if !page.Next() {
			break
		}
		for _, message := range page.Items {
			slog.Info("message", slog.Any("id", message.ID), slog.String("content", message.Content))
		}
		slog.Info("---")
	}
	if page.Err != nil && !errors.Is(page.Err, rest.ErrNoMorePages) {
		slog.Error("error while getting messages", slog.Any("err", page.Err))
	}
}
