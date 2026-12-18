package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/snowflake/v2"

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
	userID    = snowflake.GetEnv("disgo_user_id")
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

	slog.Info("starting playback")

	if err := conn.SetSpeaking(ctx, voice.SpeakingFlagMicrophone); err != nil {
		slog.Error("error while setting speaking flag", slog.Any("err", err))
		return
	}

	if _, err := conn.UDP().Write(voice.SilenceAudioFrame); err != nil {
		slog.Error("error while sending silence", slog.Any("err", err))
		return
	}

	for {
		packet, err := conn.UDP().ReadPacket()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				slog.Info("connection closed")
				return
			}
			slog.Error("error while reading from UDPConn", slog.Any("err", err))
			continue
		}
		if voiceUserID := conn.UserIDBySSRC(packet.SSRC); voiceUserID != userID {
			continue
		}
		if _, err = conn.UDP().Write(packet.Opus); err != nil {
			if errors.Is(err, net.ErrClosed) {
				slog.Info("connection closed")
				return
			}
			slog.Error("error while writing to UDPConn", slog.Any("err", err))
			continue
		}
	}
}
