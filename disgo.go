// Package disgo is a collection of packages for interaction with the Discord Bot and OAuth2 API.
package disgo

import (
	"runtime"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/bot/handlers"
	"github.com/disgoorg/disgo/internal/libinfo"
)

const (
	// Name is the library name.
	Name = libinfo.Name
	// Module is the library module name.
	Module = libinfo.Module
	// GitHub is a link to the library's GitHub repository.
	GitHub = libinfo.GitHub
)

var (
	// Version is the currently used version of DisGo, read from the module build info ("unknown" if unavailable).
	Version = libinfo.Version

	// SemVersion is [Version] prefixed with "semver:".
	SemVersion = "semver:" + Version
)

// New creates a new [bot.Client] with the provided token & [bot.ConfigOpt] values and the default gateway and HTTP server event handlers from [handlers.GetGatewayHandlers] and [handlers.GetHTTPServerHandler].
func New(token string, opts ...bot.ConfigOpt) (*bot.Client, error) {
	return bot.BuildClient(token,
		opts,
		handlers.GetGatewayHandlers(),
		handlers.GetHTTPServerHandler(),
		runtime.GOOS,
		Name,
		GitHub,
		Version,
	)
}
