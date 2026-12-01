// Package disgo is a collection of packages for interaction with the Discord Bot and OAuth2 API.
package disgo

import (
	"runtime"
	"runtime/debug"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/bot/handlers"
)

const (
	// Name is the library name.
	Name = "disgo"
	// Module is the library module name.
	Module = "github.com/disgoorg/disgo"
	// GitHub is a link to the library's GitHub repository.
	GitHub = "https://github.com/disgoorg/disgo"
)

var (
	// Version is the currently used version of DisGo, read from the module build info ("unknown" if unavailable).
	Version = getVersion()

	// SemVersion is [Version] prefixed with "semver:".
	SemVersion = "semver:" + Version
)

func getVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if ok {
		for _, dep := range bi.Deps {
			if dep.Path == Module {
				return dep.Version
			}
		}
	}
	return "unknown"
}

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
