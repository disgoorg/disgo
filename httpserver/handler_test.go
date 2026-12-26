package httpserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
)

func signRequest(t *testing.T, privKey ed25519.PrivateKey, target string, body []byte) *http.Request {
	t.Helper()
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := ed25519.Sign(privKey, append([]byte(ts), body...))
	req := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature-Ed25519", hex.EncodeToString(sig))
	req.Header.Set("X-Signature-Timestamp", ts)
	return req
}

func TestHandleInteractionPropagatesContextWithoutCancel(t *testing.T) {
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	type ctxKey struct{}
	var (
		capturedCtx context.Context
		done        = make(chan struct{})
	)

	h := HandleInteraction(DefaultVerifier{}, pubKey, slog.Default(), func(ctx context.Context, respond RespondFunc, event EventInteractionCreate) {
		defer close(done)
		capturedCtx = ctx
		if err := respond(discord.InteractionResponse{
			Type: discord.InteractionResponseTypeDeferredCreateMessage,
		}); err != nil {
			t.Errorf("respond failed: %v", err)
		}
	})

	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(context.WithValue(r.Context(), ctxKey{}, "from-middleware"))
		defer cancel()
		h.ServeHTTP(w, r.WithContext(ctx))
	})

	pingData, err := os.ReadFile("testdata/ping.json")
	if err != nil {
		t.Fatalf("failed to read ping data: %v", err)
	}

	rec := httptest.NewRecorder()
	req := signRequest(t, privKey, "/interactions/callback", pingData)
	wrapped.ServeHTTP(rec, req)
	<-done

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if capturedCtx == nil {
		t.Fatal("expected event.Ctx to be non-nil")
	}
	if got := capturedCtx.Value(ctxKey{}); got != "from-middleware" {
		t.Errorf("expected context value %q, got %v", "from-middleware", got)
	}
	if err := capturedCtx.Err(); err != nil {
		t.Errorf("expected event.Ctx to not be canceled after HTTP response returned, got %v", err)
	}
}
