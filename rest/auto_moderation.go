package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ AutoModeration = (*autoModerationImpl)(nil)

// NewAutoModeration returns a new [AutoModeration] which uses the given [Client] to make requests.
func NewAutoModeration(client Client) AutoModeration {
	return &autoModerationImpl{client: client}
}

// AutoModeration provides access to Discord's auto moderation endpoints.
// Users are required to have the [discord.PermissionManageGuild] permission to access all Auto Moderation resources.
//
// See: https://discord.com/developers/docs/resources/auto-moderation
type AutoModeration interface {
	// GetAutoModerationRules gets a list of all rules currently configured for the guild.
	// Returns a list of [discord.AutoModerationRule] objects for the given guild.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#list-auto-moderation-rules-for-guild
	GetAutoModerationRules(guildID snowflake.ID, opts ...RequestOpt) ([]discord.AutoModerationRule, error)
	// GetAutoModerationRule gets a single rule. Returns a [discord.AutoModerationRule].
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#get-auto-moderation-rule
	GetAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, opts ...RequestOpt) (*discord.AutoModerationRule, error)
	// CreateAutoModerationRule creates a new rule. Returns a [discord.AutoModerationRule] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeAutoModerationRuleCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#create-auto-moderation-rule
	CreateAutoModerationRule(guildID snowflake.ID, ruleCreate discord.AutoModerationRuleCreate, opts ...RequestOpt) (*discord.AutoModerationRule, error)
	// UpdateAutoModerationRule modifies an existing rule. Returns a [discord.AutoModerationRule] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeAutoModerationRuleUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#modify-auto-moderation-rule
	UpdateAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, ruleUpdate discord.AutoModerationRuleUpdate, opts ...RequestOpt) (*discord.AutoModerationRule, error)
	// DeleteAutoModerationRule deletes a rule. Returns a 204 on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeAutoModerationRuleDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#delete-auto-moderation-rule
	DeleteAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, opts ...RequestOpt) error
}

type autoModerationImpl struct {
	client Client
}

func (s *autoModerationImpl) GetAutoModerationRules(guildID snowflake.ID, opts ...RequestOpt) (rules []discord.AutoModerationRule, err error) {
	err = s.client.Do(GetAutoModerationRules.Compile(nil, guildID), nil, &rules, opts...)
	return
}

func (s *autoModerationImpl) GetAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, opts ...RequestOpt) (rule *discord.AutoModerationRule, err error) {
	err = s.client.Do(GetAutoModerationRule.Compile(nil, guildID, ruleID), nil, &rule, opts...)
	return
}

func (s *autoModerationImpl) CreateAutoModerationRule(guildID snowflake.ID, ruleCreate discord.AutoModerationRuleCreate, opts ...RequestOpt) (rule *discord.AutoModerationRule, err error) {
	err = s.client.Do(CreateAutoModerationRule.Compile(nil, guildID), ruleCreate, &rule, opts...)
	return
}

func (s *autoModerationImpl) UpdateAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, ruleUpdate discord.AutoModerationRuleUpdate, opts ...RequestOpt) (rule *discord.AutoModerationRule, err error) {
	err = s.client.Do(UpdateAutoModerationRule.Compile(nil, guildID, ruleID), ruleUpdate, &rule, opts...)
	return
}

func (s *autoModerationImpl) DeleteAutoModerationRule(guildID snowflake.ID, ruleID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteAutoModerationRule.Compile(nil, guildID, ruleID), nil, nil, opts...)
}
