package oauth2

import (
	"crypto/rand"
	"log/slog"
	"time"
)

func defaultStateControllerConfig() stateControllerConfig {
	return stateControllerConfig{
		MaxTTL: time.Hour,
	}
}

type stateControllerConfig struct {
	Logger       *slog.Logger
	States       map[string]string
	NewStateFunc func() string
	MaxTTL       time.Duration
}

// StateControllerConfigOpt is used to pass optional parameters to [NewStateController].
type StateControllerConfigOpt func(config *stateControllerConfig)

func (c *stateControllerConfig) apply(opts []StateControllerConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "oauth2_state_controller"))
	if c.States == nil {
		c.States = map[string]string{}
	}
	if c.NewStateFunc == nil {
		c.NewStateFunc = rand.Text
	}
}

// WithStateControllerLogger sets the [slog.Logger] for the [StateController].
func WithStateControllerLogger(logger *slog.Logger) StateControllerConfigOpt {
	return func(config *stateControllerConfig) {
		config.Logger = logger
	}
}

// WithStates loads states from an existing map.
func WithStates(states map[string]string) StateControllerConfigOpt {
	return func(config *stateControllerConfig) {
		config.States = states
	}
}

// WithNewStateFunc sets the function which is used to generate a new random state.
func WithNewStateFunc(newStateFunc func() string) StateControllerConfigOpt {
	return func(config *stateControllerConfig) {
		config.NewStateFunc = newStateFunc
	}
}

// WithMaxTTL sets the maximum time to live for a state.
func WithMaxTTL(maxTTL time.Duration) StateControllerConfigOpt {
	return func(config *stateControllerConfig) {
		config.MaxTTL = maxTTL
	}
}
