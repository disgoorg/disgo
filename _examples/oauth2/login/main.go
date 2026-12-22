package main

import (
	"crypto/rand"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/oauth2"
)

var (
	clientID     = snowflake.GetEnv("client_id")
	clientSecret = os.Getenv("client_secret")
	baseURL      = os.Getenv("base_url")

	client *oauth2.Client

	// sessions maps the session cookie to the oauth2 session. Use a persistent store in a real application.
	sessions   = map[string]oauth2.Session{}
	sessionsMu sync.Mutex
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	client = oauth2.New(clientID, clientSecret)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleRoot)
	mux.HandleFunc("GET /login", handleLogin)
	mux.HandleFunc("GET /trylogin", handleTryLogin)

	slog.Info("example is now running. Press CTRL-C to exit.", slog.String("addr", ":6969"))
	if err := http.ListenAndServe(":6969", mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("error while running http server", slog.Any("err", err))
	}
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")

	session, ok := sessionFromRequest(r)
	if !ok {
		_, _ = w.Write([]byte(`<button><a href="/login">login</a></button>`))
		return
	}

	user, err := client.GetUser(session)
	if err != nil {
		writeError(w, "error while getting user data", err)
		return
	}
	userJSON, err := json.Marshal(user, jsontext.WithIndentPrefix("<br />"), jsontext.WithIndent("&ensp;"))
	if err != nil {
		writeError(w, "error while formatting user data", err)
		return
	}

	connections, err := client.GetConnections(session)
	if err != nil {
		writeError(w, "error while getting connections data", err)
		return
	}
	connectionsJSON, err := json.Marshal(connections, jsontext.WithIndentPrefix("<br />"), jsontext.WithIndent("&ensp;"))
	if err != nil {
		writeError(w, "error while formatting connections data", err)
		return
	}

	_, _ = fmt.Fprintf(w, "user:<br />%s<br />connections: <br />%s", userJSON, connectionsJSON)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	params := oauth2.AuthorizationURLParams{
		RedirectURI: baseURL + "/trylogin",
		Scopes: []discord.OAuth2Scope{
			discord.OAuth2ScopeIdentify,
			discord.OAuth2ScopeGuilds,
			discord.OAuth2ScopeEmail,
			discord.OAuth2ScopeConnections,
			discord.OAuth2ScopeWebhookIncoming,
		},
	}
	http.Redirect(w, r, client.GenerateAuthorizationURL(params), http.StatusSeeOther)
}

func handleTryLogin(w http.ResponseWriter, r *http.Request) {
	var (
		query = r.URL.Query()
		code  = query.Get("code")
		state = query.Get("state")
	)
	if code != "" && state != "" {
		session, _, err := client.StartSession(code, state)
		if err != nil {
			writeError(w, "error while starting session", err)
			return
		}

		identifier := rand.Text()
		sessionsMu.Lock()
		sessions[identifier] = session
		sessionsMu.Unlock()

		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    identifier,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}

func sessionFromRequest(r *http.Request) (oauth2.Session, bool) {
	cookie, err := r.Cookie("token")
	if err != nil {
		return oauth2.Session{}, false
	}

	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	session, ok := sessions[cookie.Value]
	return session, ok
}

func writeError(w http.ResponseWriter, text string, err error) {
	slog.Error(text, slog.Any("err", err))
	http.Error(w, text+": "+err.Error(), http.StatusInternalServerError)
}
