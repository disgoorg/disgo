package events

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// GenericAutoModerationRule is called upon receiving [AutoModerationRuleCreate], [AutoModerationRuleUpdate] or
// [AutoModerationRuleDelete] (requires [gateway.IntentAutoModerationConfiguration]).
type GenericAutoModerationRule struct {
	*GenericEvent
	discord.AutoModerationRule
}

// Guild returns the [discord.Guild] the event happened in.
// This will only check cached guilds!
func (e *GenericAutoModerationRule) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}

// AutoModerationRuleCreate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is created (requires [gateway.IntentAutoModerationConfiguration]).
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-create
type AutoModerationRuleCreate struct {
	*GenericAutoModerationRule
}

// AutoModerationRuleUpdate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is updated (requires [gateway.IntentAutoModerationConfiguration]).
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-update
type AutoModerationRuleUpdate struct {
	*GenericAutoModerationRule
}

// AutoModerationRuleDelete is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is deleted (requires [gateway.IntentAutoModerationConfiguration]).
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-delete
type AutoModerationRuleDelete struct {
	*GenericAutoModerationRule
}

// AutoModerationActionExecution is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is triggered and an action is executed (e.g. when
// a message is blocked) (requires [gateway.IntentAutoModerationExecution]).
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-action-execution
type AutoModerationActionExecution struct {
	*GenericEvent
	gateway.EventAutoModerationActionExecution
}

// Guild returns the [discord.Guild] the event happened in.
// This will only check cached guilds!
func (e *AutoModerationActionExecution) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}
