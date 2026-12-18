package main

import "C"
import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/snowflake/v2"
	"github.com/thomas-vilte/dave-go/session"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/voice"
)

var (
	token     = os.Getenv("disgo_token")
	guildID   = snowflake.GetEnv("disgo_guild_id")
	channelID = snowflake.GetEnv("disgo_channel_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithIntents(gateway.IntentGuildVoiceStates)),
		bot.WithEventListenerFunc(func(e *events.Ready) {
			go play(e.Client())
		}),
		bot.WithVoiceManagerConfigOpts(
			voice.WithDaveSessionCreateFunc(session.CreateFunc()),
		),
	)
	if err != nil {
		slog.Error("error creating client", slog.Any("err", err))
		return
	}

	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client.Close(closeCtx)
	}()

	if err = client.OpenGateway(ctx); err != nil {
		slog.Error("error while connecting to gateway", slog.Any("err", err))
		return
	}

	slog.Info("example is now running. Press CTRL-C to exit.")
	<-ctx.Done()
}

func play(client *bot.Client) {
	conn := client.VoiceManager.CreateConn(guildID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := conn.Open(ctx, channelID, false, false); err != nil {
		slog.Error("error while connecting to voice channel", slog.Any("err", err))
		return
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer closeCancel()
		conn.Close(closeCtx)
	}()

	if err := conn.SetSpeaking(ctx, voice.SpeakingFlagMicrophone); err != nil {
		slog.Error("error while setting speaking flag", slog.Any("err", err))
		return
	}
	go func() {
		for {
			if !conn.DAVE().Ready() {
				continue
			}

			if _, err := conn.UDP().ReadPacket(); err != nil {
				slog.Error("error while reading udp packet", slog.Any("err", err))
				return
			}
		}
	}()
	for {
		if err := writeOpus(conn); err != nil {
			slog.Error("error while writing opus frames", slog.Any("err", err))
			return
		}
	}
}

// writeOpus reads from the included `nico.dca` file in the [DCA0] file format
// and writes its Opus frames to the voice connection. It returns nil once the whole file was written.
//
// [DCA0]: https://github.com/bwmarrin/dca/wiki/DCA0-specification
func writeOpus(conn voice.Conn) error {
	w := conn.UDP()

	file, err := os.Open("nico.dca")
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	var frameLen int16
	// Don't wait for the first tick, run immediately.
	for ; true; <-ticker.C {
		if !conn.DAVE().Ready() {
			continue
		}

		if err = binary.Read(file, binary.LittleEndian, &frameLen); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("error reading file: %w", err)
		}

		// Copy the frame.
		if _, err = io.CopyN(w, file, int64(frameLen)); err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("error copying frame: %w", err)
		}
	}
	return nil
}
