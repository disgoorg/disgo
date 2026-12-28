package handler

import (
	"context"
	"maps"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
)

func NewRecorder() *InteractionResponseRecorder {
	return &InteractionResponseRecorder{}
}

type InteractionResponseRecorder struct {
	Response *discord.InteractionResponse
}

func (i *InteractionResponseRecorder) Respond(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
	i.Response = &discord.InteractionResponse{
		Type: responseType,
		Data: data,
	}
	return nil
}

func TestCommandMux(t *testing.T) {
	slashData, err := os.ReadFile("testdata/command/slash_command.json")
	if err != nil {
		t.Fatalf("failed to read slash command data: %v", err)
	}

	userData, err := os.ReadFile("testdata/command/user_command.json")
	if err != nil {
		t.Fatalf("failed to read user command data: %v", err)
	}

	messageData, err := os.ReadFile("testdata/command/message_command.json")
	if err != nil {
		t.Fatalf("failed to read message command data: %v", err)
	}

	entryPointData, err := os.ReadFile("testdata/command/entry_point_command.json")
	if err != nil {
		t.Fatalf("failed to read entry point command data: %v", err)
	}

	data := []struct {
		data     []byte
		expected *discord.InteractionResponse
	}{
		{
			data: slashData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar"},
			},
		},
		{
			data: userData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar2"},
			},
		},
		{
			data: messageData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar3"},
			},
		},
		{
			data: entryPointData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar4"},
			},
		},
	}

	mux := New()
	mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar"})
	})
	mux.UserCommand("/foo", func(data discord.UserCommandInteractionData, e *CommandEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar2"})
	})
	mux.MessageCommand("/foo", func(data discord.MessageCommandInteractionData, e *CommandEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar3"})
	})
	mux.EntryPointCommand("/foo", func(data discord.EntryPointCommandInteractionData, e *CommandEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar4"})
	})

	for _, d := range data {
		interaction, err := discord.UnmarshalInteraction(d.data)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		recorder := NewRecorder()
		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(nil, 0, 0),
			Interaction:  interaction,
			Respond:      recorder.Respond,
		})

		if !reflect.DeepEqual(d.expected, recorder.Response) {
			t.Errorf("expected %+v, got %+v", d.expected, recorder.Response)
		}
	}
}

func TestComponentMux(t *testing.T) {
	buttonData, err := os.ReadFile("testdata/component/button_component.json")
	if err != nil {
		t.Fatalf("failed to read button component data: %v", err)
	}

	selectMenuData, err := os.ReadFile("testdata/component/select_menu_component.json")
	if err != nil {
		t.Fatalf("failed to read select menu component data: %v", err)
	}

	menuActionItemData, err := os.ReadFile("testdata/component/menu_action_item_component.json")
	if err != nil {
		t.Fatalf("failed to read menu action item component data: %v", err)
	}

	data := []struct {
		data     []byte
		expected *discord.InteractionResponse
	}{
		{
			data: buttonData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar"},
			},
		},
		{
			data: selectMenuData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar2"},
			},
		},
		{
			data: menuActionItemData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar3"},
			},
		},
	}

	mux := New()
	mux.ButtonComponent("/foo", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar"})
	})
	mux.SelectMenuComponent("/foo", func(data discord.SelectMenuInteractionData, e *ComponentEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar2"})
	})
	mux.MenuActionItemComponent("/foo", func(data discord.MenuActionItemInteractionData, e *ComponentEvent) error {
		return e.CreateMessage(discord.MessageCreate{Content: "bar3"})
	})

	for _, d := range data {
		interaction, err := discord.UnmarshalInteraction(d.data)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		recorder := NewRecorder()
		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(nil, 0, 0),
			Interaction:  interaction,
			Respond:      recorder.Respond,
		})

		if !reflect.DeepEqual(d.expected, recorder.Response) {
			t.Errorf("expected %+v, got %+v", d.expected, recorder.Response)
		}
	}
}

func TestMiddlewareMux(t *testing.T) {
	slashData, err := os.ReadFile("testdata/middleware/slash_command.json")
	if err != nil {
		t.Fatalf("failed to read slash command data: %v", err)
	}

	data := []struct {
		data          []byte
		expected      *discord.InteractionResponse
		expectedVars1 map[string]string
		expectedVars2 map[string]string
		expectedVars3 map[string]string
	}{
		{
			data: slashData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "bar"},
			},
			expectedVars1: map[string]string{},
			expectedVars2: map[string]string{"bar": "bar"},
			expectedVars3: map[string]string{"bar": "bar"},
		},
	}

	var (
		dataVars1      = make(map[string]string)
		dataVars2      = make(map[string]string)
		dataVars3      = make(map[string]string)
		pattern1Before string
		pattern1After  string
		pattern2Before string
		pattern2After  string
		pattern3       string
	)

	mux := New()
	mux.Use(func(next Handler) Handler {
		return func(e *InteractionEvent) error {
			maps.Copy(dataVars1, e.Vars)
			pattern1Before = e.Pattern
			err := next(e)
			pattern1After = e.Pattern
			return err
		}
	})
	mux.Route("/foo/{bar}", func(r Router) {
		r.Use(func(next Handler) Handler {
			return func(e *InteractionEvent) error {
				maps.Copy(dataVars2, e.Vars)
				pattern2Before = e.Pattern
				err := next(e)
				pattern2After = e.Pattern
				return err
			}
		})
		r.Command("/baz", func(e *CommandEvent) error {
			maps.Copy(dataVars3, e.Vars)
			pattern3 = e.Pattern
			return e.CreateMessage(discord.MessageCreate{Content: "bar"})
		})
	})

	for _, d := range data {
		interaction, err := discord.UnmarshalInteraction(d.data)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		recorder := NewRecorder()
		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(nil, 0, 0),
			Interaction:  interaction,
			Respond:      recorder.Respond,
		})

		if !reflect.DeepEqual(d.expected, recorder.Response) {
			t.Errorf("expected %+v, got %+v", d.expected, recorder.Response)
		}
		if !reflect.DeepEqual(d.expectedVars1, dataVars1) {
			t.Errorf("expected vars1 %+v, got %+v", d.expectedVars1, dataVars1)
		}
		if !reflect.DeepEqual(d.expectedVars2, dataVars2) {
			t.Errorf("expected vars2 %+v, got %+v", d.expectedVars2, dataVars2)
		}
		if !reflect.DeepEqual(d.expectedVars3, dataVars3) {
			t.Errorf("expected vars3 %+v, got %+v", d.expectedVars3, dataVars3)
		}
		if pattern1Before != "" {
			t.Errorf("expected pattern1Before %q, got %q", "", pattern1Before)
		}
		if pattern1After != "/foo/{bar}/baz" {
			t.Errorf("expected pattern1After %q, got %q", "/foo/{bar}/baz", pattern1After)
		}
		if pattern2Before != "" {
			t.Errorf("expected pattern2Before %q, got %q", "", pattern2Before)
		}
		if pattern2After != "/foo/{bar}/baz" {
			t.Errorf("expected pattern2After %q, got %q", "/foo/{bar}/baz", pattern2After)
		}
		if pattern3 != "/foo/{bar}/baz" {
			t.Errorf("expected pattern3 %q, got %q", "/foo/{bar}/baz", pattern3)
		}
	}
}

func TestMux(t *testing.T) {
	buttonFooData, err := os.ReadFile("testdata/mux/button_foo_component.json")
	if err != nil {
		t.Fatalf("failed to read button foo data: %v", err)
	}

	buttonFooBarData, err := os.ReadFile("testdata/mux/button_foo_bar_component.json")
	if err != nil {
		t.Fatalf("failed to read button foo bar data: %v", err)
	}

	data := []struct {
		data     []byte
		expected *discord.InteractionResponse
	}{
		{
			data: buttonFooData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "/foo/"},
			},
		},
		{
			data: buttonFooBarData,
			expected: &discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{Content: "/foo/bar"},
			},
		},
	}

	mux := New()
	mux.Route("/foo", func(r Router) {
		r.ButtonComponent("/", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
			return e.CreateMessage(discord.MessageCreate{Content: "/foo/"})
		})
		r.ButtonComponent("/bar", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
			return e.CreateMessage(discord.MessageCreate{Content: "/foo/bar"})
		})
	})

	for _, d := range data {
		interaction, err := discord.UnmarshalInteraction(d.data)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		recorder := NewRecorder()
		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(nil, 0, 0),
			Interaction:  interaction,
			Respond:      recorder.Respond,
		})

		if !reflect.DeepEqual(d.expected, recorder.Response) {
			t.Errorf("expected %+v, got %+v", d.expected, recorder.Response)
		}
	}
}

type roundTripperFunc func(req *http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestContextPropagation(t *testing.T) {
	slashData, err := os.ReadFile("testdata/command/slash_command.json")
	if err != nil {
		t.Fatalf("failed to read slash command data: %v", err)
	}

	type ctxKey struct{}

	var capturedCtxs []context.Context
	restClient := rest.NewClient("",
		rest.WithRateLimiter(rest.NewNoopRateLimiter()),
		rest.WithHTTPClient(&http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				capturedCtxs = append(capturedCtxs, req.Context())
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       http.NoBody,
				}, nil
			}),
		}),
	)
	client := &bot.Client{
		Rest: rest.New(restClient),
	}

	t.Run("default event context is propagated", func(t *testing.T) {
		capturedCtxs = nil

		mux := New()
		mux.Use(func(next Handler) Handler {
			return func(e *InteractionEvent) error {
				e.Ctx = context.WithValue(e.Ctx, ctxKey{}, "middleware-ctx")
				return next(e)
			}
		})
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			if err := e.CreateMessage(discord.MessageCreate{Content: "bar"}); err != nil {
				return err
			}
			return e.DeleteInteractionResponse()
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 2 {
			t.Fatalf("expected 2 requests, got %d", len(capturedCtxs))
		}
		for i, ctx := range capturedCtxs {
			if got := ctx.Value(ctxKey{}); got != "middleware-ctx" {
				t.Errorf("request %d: expected context value %q, got %v", i, "middleware-ctx", got)
			}
		}
	})

	t.Run("reassigned handler event context is propagated", func(t *testing.T) {
		capturedCtxs = nil

		mux := New()
		mux.Use(func(next Handler) Handler {
			return func(e *InteractionEvent) error {
				e.Ctx = context.WithValue(e.Ctx, ctxKey{}, "middleware-ctx")
				return next(e)
			}
		})
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			e.Ctx = context.WithValue(e.Ctx, ctxKey{}, "handler-ctx")
			if err := e.CreateMessage(discord.MessageCreate{Content: "bar"}); err != nil {
				return err
			}
			return e.DeleteInteractionResponse()
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 2 {
			t.Fatalf("expected 2 requests, got %d", len(capturedCtxs))
		}
		for i, ctx := range capturedCtxs {
			if got := ctx.Value(ctxKey{}); got != "handler-ctx" {
				t.Errorf("request %d: expected context value %q, got %v", i, "handler-ctx", got)
			}
		}
	})

	t.Run("explicit WithCtx overrides event context", func(t *testing.T) {
		capturedCtxs = nil

		mux := New()
		mux.Use(func(next Handler) Handler {
			return func(e *InteractionEvent) error {
				e.Ctx = context.WithValue(e.Ctx, ctxKey{}, "middleware-ctx")
				return next(e)
			}
		})
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			customCtx := context.WithValue(context.Background(), ctxKey{}, "custom-ctx")
			if err := e.CreateMessage(discord.MessageCreate{Content: "bar"}, rest.WithCtx(customCtx)); err != nil {
				return err
			}
			return e.DeleteInteractionResponse(rest.WithCtx(customCtx))
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 2 {
			t.Fatalf("expected 2 requests, got %d", len(capturedCtxs))
		}
		for i, ctx := range capturedCtxs {
			if got := ctx.Value(ctxKey{}); got != "custom-ctx" {
				t.Errorf("request %d: expected context value %q, got %v", i, "custom-ctx", got)
			}
		}
	})

	t.Run("inbound event context is propagated when DefaultContext is unset", func(t *testing.T) {
		capturedCtxs = nil

		mux := New()
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			if got := e.Ctx.Value(ctxKey{}); got != "http-ctx" {
				t.Errorf("expected CommandEvent.Ctx value %q, got %v", "http-ctx", got)
			}
			if got := e.ApplicationCommandInteractionCreate.Ctx.Value(ctxKey{}); got != "http-ctx" {
				t.Errorf("expected embedded event Ctx value %q, got %v", "http-ctx", got)
			}
			if err := e.CreateMessage(discord.MessageCreate{Content: "bar"}); err != nil {
				return err
			}
			return e.DeleteInteractionResponse()
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Ctx:          context.WithValue(context.Background(), ctxKey{}, "http-ctx"),
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 2 {
			t.Fatalf("expected 2 requests, got %d", len(capturedCtxs))
		}
		for i, ctx := range capturedCtxs {
			if got := ctx.Value(ctxKey{}); got != "http-ctx" {
				t.Errorf("request %d: expected context value %q, got %v", i, "http-ctx", got)
			}
		}
	})

	t.Run("DefaultContext receives inbound event context", func(t *testing.T) {
		capturedCtxs = nil

		type defaultCtxKey struct{}
		mux := New()
		mux.DefaultContext(func(ctx context.Context) context.Context {
			return context.WithValue(ctx, defaultCtxKey{}, "default-ctx")
		})
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			return e.CreateMessage(discord.MessageCreate{Content: "bar"})
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Ctx:          context.WithValue(context.Background(), ctxKey{}, "http-ctx"),
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 1 {
			t.Fatalf("expected 1 request, got %d", len(capturedCtxs))
		}
		if got := capturedCtxs[0].Value(ctxKey{}); got != "http-ctx" {
			t.Errorf("expected inbound context value %q, got %v", "http-ctx", got)
		}
		if got := capturedCtxs[0].Value(defaultCtxKey{}); got != "default-ctx" {
			t.Errorf("expected default context value %q, got %v", "default-ctx", got)
		}
	})

	t.Run("nil event context falls back to background for DefaultContext", func(t *testing.T) {
		capturedCtxs = nil

		mux := New()
		mux.DefaultContext(func(ctx context.Context) context.Context {
			if ctx == nil {
				t.Error("expected non-nil context passed to DefaultContext")
			}
			return context.WithValue(ctx, ctxKey{}, "default-ctx")
		})
		mux.SlashCommand("/foo", func(data discord.SlashCommandInteractionData, e *CommandEvent) error {
			return e.CreateMessage(discord.MessageCreate{Content: "bar"})
		})

		interaction, err := discord.UnmarshalInteraction(slashData)
		if err != nil {
			t.Fatalf("failed to unmarshal interaction: %v", err)
		}

		mux.OnEvent(&events.InteractionCreate{
			GenericEvent: events.NewGenericEvent(client, 0, 0),
			Interaction:  interaction,
			Ctx:          nil,
			Respond: func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
				return restClient.Do(rest.CreateInteractionResponse.Compile(nil, interaction.ID(), interaction.Token()), nil, nil, opts...)
			},
		})

		if len(capturedCtxs) != 1 {
			t.Fatalf("expected 1 request, got %d", len(capturedCtxs))
		}
		if got := capturedCtxs[0].Value(ctxKey{}); got != "default-ctx" {
			t.Errorf("expected context value %q, got %v", "default-ctx", got)
		}
	})
}

func TestRoutePattern(t *testing.T) {
	tests := []struct {
		name            string
		file            string
		setup           func(mux *Mux, onMatch func(pattern string))
		expectedPattern string
		expectedVars    map[string]string
		expectNotFound  bool
	}{
		{
			name: "static route",
			file: "testdata/mux/button_foo_component.json",
			setup: func(mux *Mux, onMatch func(string)) {
				mux.ButtonComponent("/foo", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
					onMatch(e.Pattern)
					return nil
				})
			},
			expectedPattern: "/foo",
			expectedVars:    map[string]string{},
		},
		{
			name: "parameterized route",
			file: "testdata/mux/button_foo_bar_component.json",
			setup: func(mux *Mux, onMatch func(string)) {
				mux.Route("/foo", func(r Router) {
					r.ButtonComponent("/{bar}", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
						onMatch(e.Pattern)
						return nil
					})
				})
			},
			expectedPattern: "/foo/{bar}",
			expectedVars:    map[string]string{"bar": "bar"},
		},
		{
			name: "repeated segment value",
			file: "testdata/mux/button_foo_bar_bar_component.json",
			setup: func(mux *Mux, onMatch func(string)) {
				mux.ButtonComponent("/foo/{bar}/bar", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
					onMatch(e.Pattern)
					return nil
				})
			},
			expectedPattern: "/foo/{bar}/bar",
			expectedVars:    map[string]string{"bar": "bar"},
		},
		{
			name: "nested route with trailing slash leaf",
			file: "testdata/mux/button_foo_component.json",
			setup: func(mux *Mux, onMatch func(string)) {
				mux.Route("/foo", func(r Router) {
					r.ButtonComponent("/", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
						onMatch(e.Pattern)
						return nil
					})
				})
			},
			expectedPattern: "/foo/",
			expectedVars:    map[string]string{},
		},
		{
			name: "nested group and mount with prefix",
			file: "testdata/middleware/slash_command.json",
			setup: func(mux *Mux, onMatch func(string)) {
				sub := New()
				sub.Command("/{bar}/baz", func(e *CommandEvent) error {
					onMatch(e.Pattern)
					return nil
				})
				mux.Group(func(r Router) {
					r.Mount("/foo", sub)
				})
			},
			expectedPattern: "/foo/{bar}/baz",
			expectedVars:    map[string]string{"bar": "bar"},
		},
		{
			name: "mount with empty prefix",
			file: "testdata/mux/button_foo_bar_component.json",
			setup: func(mux *Mux, onMatch func(string)) {
				sub := New()
				sub.ButtonComponent("/foo/{bar}", func(data discord.ButtonInteractionData, e *ComponentEvent) error {
					onMatch(e.Pattern)
					return nil
				})
				mux.Mount("", sub)
			},
			expectedPattern: "/foo/{bar}",
			expectedVars:    map[string]string{"bar": "bar"},
		},
		{
			name:            "unmatched route",
			file:            "testdata/mux/button_foo_bar_component.json",
			setup:           func(mux *Mux, onMatch func(string)) {},
			expectedPattern: "",
			expectedVars:    map[string]string{},
			expectNotFound:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatalf("failed to read %s: %v", tt.file, err)
			}
			interaction, err := discord.UnmarshalInteraction(raw)
			if err != nil {
				t.Fatalf("failed to unmarshal interaction: %v", err)
			}

			var (
				mwPattern      string
				mwVars         = make(map[string]string)
				handlerPattern string
				notFoundCalled bool
				notFoundPat    string
			)

			mux := New()
			mux.Use(func(next Handler) Handler {
				return func(e *InteractionEvent) error {
					err := next(e)
					mwPattern = e.Pattern
					maps.Copy(mwVars, e.Vars)
					return err
				}
			})

			tt.setup(mux, func(pattern string) {
				handlerPattern = pattern
			})

			mux.NotFound(func(e *InteractionEvent) error {
				notFoundCalled = true
				notFoundPat = e.Pattern
				return nil
			})

			mux.OnEvent(&events.InteractionCreate{
				GenericEvent: events.NewGenericEvent(nil, 0, 0),
				Interaction:  interaction,
				Respond:      NewRecorder().Respond,
			})

			if mwPattern != tt.expectedPattern {
				t.Errorf("middleware pattern: expected %q, got %q", tt.expectedPattern, mwPattern)
			}
			if !reflect.DeepEqual(tt.expectedVars, mwVars) {
				t.Errorf("middleware vars: expected %+v, got %+v", tt.expectedVars, mwVars)
			}
			if tt.expectNotFound {
				if !notFoundCalled {
					t.Fatalf("expected NotFound handler to be called")
				}
				if notFoundPat != "" {
					t.Errorf("NotFound pattern: expected %q, got %q", "", notFoundPat)
				}
			} else if handlerPattern != tt.expectedPattern {
				t.Errorf("handler pattern: expected %q, got %q", tt.expectedPattern, handlerPattern)
			}
		})
	}
}
