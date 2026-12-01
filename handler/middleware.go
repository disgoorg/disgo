package handler

// Handler is a function that handles an [InteractionEvent].
type Handler func(e *InteractionEvent) error

type (
	// Middleware is a function that wraps a [Handler] to intercept and short-circuit the interactions.
	Middleware func(next Handler) Handler

	// Middlewares is a list of [Middleware] functions.
	Middlewares []Middleware
)
