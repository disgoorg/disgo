package oauth2

import "log/slog"

var _ StateController = (*defaultStateController)(nil)

// StateController is responsible for generating, storing and validating OAuth2 states.
//
// See: https://discord.com/developers/docs/topics/oauth2#state-and-security
type StateController interface {
	// NewState generates and stores a new random state for the given redirect URI.
	NewState(redirectURI string) string

	// UseState validates and consumes a state and returns its redirect URI or an empty string if it is invalid.
	UseState(state string) string
}

// NewStateController returns a new empty [StateController].
func NewStateController(opts ...StateControllerConfigOpt) StateController {
	cfg := defaultStateControllerConfig()
	cfg.apply(opts)

	states := newTTLMap(cfg.MaxTTL)
	for state, url := range cfg.States {
		states.put(state, url)
	}

	return &defaultStateController{
		states:       states,
		newStateFunc: cfg.NewStateFunc,
		logger:       cfg.Logger,
	}
}

type defaultStateController struct {
	logger       *slog.Logger
	states       *ttlMap
	newStateFunc func() string
}

func (c *defaultStateController) NewState(redirectURI string) string {
	state := c.newStateFunc()
	c.logger.Debug("new state: %s for redirect uri", slog.String("state", state), slog.String("redirect_uri", redirectURI))
	c.states.put(state, redirectURI)
	return state
}

func (c *defaultStateController) UseState(state string) string {
	uri := c.states.get(state)
	if uri == "" {
		return ""
	}
	c.logger.Debug("using state: %s for redirect uri", slog.String("state", state), slog.String("redirect_uri", uri))
	c.states.delete(state)
	return uri
}
