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
	"reflect"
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

	h := HandleInteraction(DefaultVerifier{}, pubKey, slog.Default(), func(respond RespondFunc, event EventInteractionCreate) {
		defer close(done)
		capturedCtx = event.Ctx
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

func TestWithMiddlewaresOrder(t *testing.T) {
	pubKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	var order []string
	makeMW := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "before:"+name)
				next.ServeHTTP(w, r)
				order = append(order, "after:"+name)
			})
		}
	}

	httpSrv := &http.Server{ReadHeaderTimeout: 5 * time.Second}
	srv, err := New(
		hex.EncodeToString(pubKey),
		func(RespondFunc, EventInteractionCreate) {},
		WithHTTPServer(httpSrv),
		WithAddress("127.0.0.1:0"),
		WithMiddlewares(makeMW("m1"), makeMW("m2")),
		WithMiddlewares(makeMW("m3")),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	srv.Start()
	defer srv.Close(context.Background())

	rec := httptest.NewRecorder()
	httpSrv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/interactions/callback", bytes.NewReader(nil)))

	expected := []string{"before:m1", "before:m2", "before:m3", "after:m3", "after:m2", "after:m1"}
	if !reflect.DeepEqual(expected, order) {
		t.Errorf("expected middleware order %v, got %v", expected, order)
	}
}

func TestStartPreservesCustomHTTPServerHandler(t *testing.T) {
	pubKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	called := false
	customHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusTeapot)
	})
	httpSrv := &http.Server{
		Handler:           customHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	srv, err := New(
		hex.EncodeToString(pubKey),
		func(RespondFunc, EventInteractionCreate) {},
		WithHTTPServer(httpSrv),
		WithAddress("127.0.0.1:0"),
		WithMiddlewares(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("expected WithMiddlewares to be ignored when custom Handler is set")
				next.ServeHTTP(w, r)
			})
		}),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	srv.Start()
	defer srv.Close(context.Background())

	rec := httptest.NewRecorder()
	httpSrv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/interactions/callback", nil))

	if !called {
		t.Fatal("expected custom handler to be preserved and called")
	}
	if rec.Code != http.StatusTeapot {
		t.Errorf("expected status %d, got %d", http.StatusTeapot, rec.Code)
	}
}
