package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"

	"github.com/disgoorg/omit"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/oauth2"
)

var (
	token        = os.Getenv("disgo_token")
	clientSecret = os.Getenv("disgo_client_secret")
	baseURL      = os.Getenv("disgo_base_url")

	client       *bot.Client
	oAuth2Client *oauth2.Client
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	var err error
	client, err = disgo.New(token)
	if err != nil {
		slog.Error("error while building disgo instance", slog.Any("err", err))
		return
	}

	if _, err = client.Rest.UpdateApplicationRoleConnectionMetadata(client.ApplicationID, []discord.ApplicationRoleConnectionMetadata{
		{
			Type:        discord.ApplicationRoleConnectionMetadataTypeIntegerGreaterThanOrEqual,
			Key:         "cookies_eaten",
			Name:        "Cookies Eaten",
			Description: "How many cookies have you eaten?",
		},
	}); err != nil {
		slog.Error("error while updating role connection metadata", slog.Any("err", err))
		return
	}

	oAuth2Client = oauth2.New(client.ApplicationID, clientSecret)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /verify", handleVerify)
	mux.HandleFunc("GET /callback", handleCallback)

	slog.Info("example is now running. Press CTRL-C to exit.", slog.String("addr", ":6969"))
	if err = http.ListenAndServe(":6969", mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("error while running http server", slog.Any("err", err))
	}
}

func handleVerify(w http.ResponseWriter, r *http.Request) {
	params := oauth2.AuthorizationURLParams{
		RedirectURI: baseURL + "/callback",
		Scopes:      []discord.OAuth2Scope{discord.OAuth2ScopeIdentify, discord.OAuth2ScopeRoleConnectionsWrite},
	}
	http.Redirect(w, r, oAuth2Client.GenerateAuthorizationURL(params), http.StatusTemporaryRedirect)
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	var (
		query = r.URL.Query()
		code  = query.Get("code")
		state = query.Get("state")
	)
	if code == "" || state == "" {
		http.Error(w, "missing code or state", http.StatusBadRequest)
		return
	}

	session, _, err := oAuth2Client.StartSession(code, state)
	if err != nil {
		writeError(w, "error while starting session", err)
		return
	}

	user, err := oAuth2Client.GetUser(session)
	if err != nil {
		writeError(w, "error while getting user", err)
		return
	}

	if _, err = oAuth2Client.UpdateApplicationRoleConnection(session, client.ApplicationID, discord.ApplicationRoleConnectionUpdate{
		PlatformName:     omit.Ptr("Cookie Monster " + user.Username),
		PlatformUsername: omit.Ptr("Cookie Monster " + user.Tag()),
		Metadata: omit.New(map[string]string{
			"cookies_eaten": strconv.Itoa(rand.IntN(100)),
		}),
	}); err != nil {
		writeError(w, "error while updating role connection", err)
		return
	}

	metadata, err := oAuth2Client.GetApplicationRoleConnection(session, client.ApplicationID)
	if err != nil {
		writeError(w, "error while getting role connection", err)
		return
	}

	data, err := json.Marshal(metadata, jsontext.WithIndent("\t"))
	if err != nil {
		writeError(w, "error while formatting role connection", err)
		return
	}
	_, _ = w.Write([]byte("updated role connection:\n" + string(data)))
}

func writeError(w http.ResponseWriter, text string, err error) {
	slog.Error(text, slog.Any("err", err))
	http.Error(w, text+": "+err.Error(), http.StatusInternalServerError)
}
