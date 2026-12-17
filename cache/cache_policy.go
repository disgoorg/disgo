package cache

import (
	"slices"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// PolicyNone is a [Policy] that will never cache anything.
func PolicyNone[T any](_ T) bool { return false }

// PolicyAll is a [Policy] that will cache all entities.
func PolicyAll[T any](_ T) bool { return true }

// PolicyMembersInclude returns a [Policy] that will only cache members ([discord.Member]) of the given guilds.
func PolicyMembersInclude(guildIDs ...snowflake.ID) Policy[discord.Member] {
	return func(member discord.Member) bool {
		return slices.Contains(guildIDs, member.GuildID)
	}
}

// PolicyMembersPending is a [Policy] that will only cache members ([discord.Member]) that are pending,
// meaning they have not yet passed the guild's Membership Screening requirements.
//
// See: https://discord.com/developers/docs/resources/guild#guild-member-object
func PolicyMembersPending(member discord.Member) bool {
	return member.Pending
}

// PolicyMembersInVoice returns a [Policy] that will only cache members ([discord.Member]) that have a cached [discord.VoiceState],
// meaning they are connected to an audio channel.
func PolicyMembersInVoice(caches Caches) Policy[discord.Member] {
	return func(member discord.Member) bool {
		_, ok := caches.VoiceState(member.GuildID, member.User.ID)
		return ok
	}
}

// PolicyChannelInclude returns a [Policy] that will only cache channels ([discord.GuildChannel]) of the given [discord.ChannelType] values.
func PolicyChannelInclude(channelTypes ...discord.ChannelType) Policy[discord.GuildChannel] {
	return func(channel discord.GuildChannel) bool {
		return slices.Contains(channelTypes, channel.Type())
	}
}

// PolicyChannelExclude returns a [Policy] that will not cache channels ([discord.GuildChannel]) of the given [discord.ChannelType] values.
func PolicyChannelExclude(channelTypes ...discord.ChannelType) Policy[discord.GuildChannel] {
	return func(channel discord.GuildChannel) bool {
		return !slices.Contains(channelTypes, channel.Type())
	}
}

// Policy can be used to define your own policy for when entities should be cached.
type Policy[T any] func(entity T) bool

// Or allows you to combine the [Policy] with another, meaning either of them needs to be true.
func (p Policy[T]) Or(policy Policy[T]) Policy[T] {
	return func(entity T) bool {
		return p(entity) || policy(entity)
	}
}

// And allows you to require both [Policy] values to be true for the entity to be cached.
func (p Policy[T]) And(policy Policy[T]) Policy[T] {
	return func(entity T) bool {
		return p(entity) && policy(entity)
	}
}

// AnyPolicy is a shorthand for chaining [Policy.Or], e.g. Policy.Or(Policy).Or(Policy).
func AnyPolicy[T any](policies ...Policy[T]) Policy[T] {
	var policy Policy[T]
	for _, p := range policies {
		if policy == nil {
			policy = p
			continue
		}
		policy = policy.Or(p)
	}
	return policy
}

// AllPolicies is a shorthand for chaining [Policy.And], e.g. Policy.And(Policy).And(Policy).
func AllPolicies[T any](policies ...Policy[T]) Policy[T] {
	var policy Policy[T]
	for _, p := range policies {
		if policy == nil {
			policy = p
			continue
		}
		policy = policy.And(p)
	}
	return policy
}
