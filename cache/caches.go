package cache

import (
	"iter"
	"slices"
	"sync"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// SelfUserCache caches the current bot user ([discord.OAuth2User]).
type SelfUserCache interface {
	// SelfUser returns the cached current bot [discord.OAuth2User] and a bool whether it is set.
	SelfUser() (discord.OAuth2User, bool)
	// SetSelfUser sets the current bot user.
	SetSelfUser(selfUser discord.OAuth2User)
}

// NewSelfUserCache returns a new default thread safe [SelfUserCache].
func NewSelfUserCache() SelfUserCache {
	return &selfUserCacheImpl{}
}

type selfUserCacheImpl struct {
	selfUserMu sync.Mutex
	selfUser   *discord.OAuth2User
}

func (c *selfUserCacheImpl) SelfUser() (discord.OAuth2User, bool) {
	c.selfUserMu.Lock()
	defer c.selfUserMu.Unlock()

	if c.selfUser == nil {
		return discord.OAuth2User{}, false
	}
	return *c.selfUser, true
}

func (c *selfUserCacheImpl) SetSelfUser(user discord.OAuth2User) {
	c.selfUserMu.Lock()
	defer c.selfUserMu.Unlock()

	c.selfUser = &user
}

// GuildCache caches guilds ([discord.CacheGuild]) and keeps track of unready and unavailable guilds.
type GuildCache interface {
	// GuildCache returns the underlying [discord.CacheGuild] [Cache].
	GuildCache() Cache[discord.CacheGuild]

	// IsGuildUnready returns whether the given guild is unready,
	// meaning it was sent in the Ready event ([github.com/disgoorg/disgo/gateway.EventReady]) but its Guild Create event ([github.com/disgoorg/disgo/gateway.EventGuildCreate]) has not been received yet.
	IsGuildUnready(guildID snowflake.ID) bool
	// SetGuildUnready marks the given guild as unready or ready.
	SetGuildUnready(guildID snowflake.ID, unready bool)
	// UnreadyGuildIDs returns the IDs of all guilds which are still unready.
	UnreadyGuildIDs() []snowflake.ID
	// UnreadyGuildsLen returns how many guilds are still unready.
	UnreadyGuildsLen() int

	// IsGuildUnavailable returns whether the given guild is unavailable (e.g. due to an outage).
	//
	// See: https://discord.com/developers/docs/resources/guild#unavailable-guild-object
	IsGuildUnavailable(guildID snowflake.ID) bool
	// SetGuildUnavailable marks the given guild as unavailable or available.
	SetGuildUnavailable(guildID snowflake.ID, unavailable bool)
	// UnavailableGuildIDs returns the IDs of all guilds which are currently unavailable.
	UnavailableGuildIDs() []snowflake.ID

	// Guild returns the cached [discord.CacheGuild] with the given guildID and a bool whether it was found.
	Guild(guildID snowflake.ID) (discord.CacheGuild, bool)
	// Guilds returns an [iter.Seq] of all cached guilds.
	Guilds() iter.Seq[discord.CacheGuild]
	// GuildsLen returns the number of cached guilds.
	GuildsLen() int
	// AddGuild adds the given guild to the cache, if allowed by the configured [Flags] and [Policy].
	AddGuild(guild discord.CacheGuild)
	// RemoveGuild removes the guild with the given guildID from the cache and returns it and a bool whether it was removed.
	RemoveGuild(guildID snowflake.ID) (discord.CacheGuild, bool)
}

// NewGuildCache returns a new default [GuildCache] backed by the given [Cache] and [Set] values for unready and unavailable guilds.
func NewGuildCache(cache Cache[discord.CacheGuild], unreadyGuilds Set[snowflake.ID], unavailableGuilds Set[snowflake.ID]) GuildCache {
	return &guildCacheImpl{
		cache:             cache,
		unreadyGuilds:     unreadyGuilds,
		unavailableGuilds: unavailableGuilds,
	}
}

type guildCacheImpl struct {
	cache             Cache[discord.CacheGuild]
	unreadyGuilds     Set[snowflake.ID]
	unavailableGuilds Set[snowflake.ID]
}

func (c *guildCacheImpl) GuildCache() Cache[discord.CacheGuild] {
	return c.cache
}

func (c *guildCacheImpl) IsGuildUnready(guildID snowflake.ID) bool {
	return c.unreadyGuilds.Has(guildID)
}

func (c *guildCacheImpl) SetGuildUnready(guildID snowflake.ID, unready bool) {
	if c.unreadyGuilds.Has(guildID) && !unready {
		c.unreadyGuilds.Remove(guildID)
	} else if !c.unreadyGuilds.Has(guildID) && unready {
		c.unreadyGuilds.Add(guildID)
	}
}

func (c *guildCacheImpl) UnreadyGuildsLen() int {
	return c.unreadyGuilds.Len()
}

func (c *guildCacheImpl) UnreadyGuildIDs() []snowflake.ID {
	var guilds []snowflake.ID
	for guildID := range c.unreadyGuilds.All() {
		guilds = append(guilds, guildID)
	}
	return guilds
}

func (c *guildCacheImpl) IsGuildUnavailable(guildID snowflake.ID) bool {
	return c.unavailableGuilds.Has(guildID)
}

func (c *guildCacheImpl) SetGuildUnavailable(guildID snowflake.ID, unavailable bool) {
	if c.unavailableGuilds.Has(guildID) && !unavailable {
		c.unavailableGuilds.Remove(guildID)
	} else if !c.unavailableGuilds.Has(guildID) && unavailable {
		c.unavailableGuilds.Add(guildID)
	}
}

func (c *guildCacheImpl) UnavailableGuildIDs() []snowflake.ID {
	var guilds []snowflake.ID
	for guildId := range c.unavailableGuilds.All() {
		guilds = append(guilds, guildId)
	}
	return guilds
}

func (c *guildCacheImpl) Guild(guildID snowflake.ID) (discord.CacheGuild, bool) {
	return c.cache.Get(guildID)
}

func (c *guildCacheImpl) Guilds() iter.Seq[discord.CacheGuild] {
	return c.cache.All()
}

func (c *guildCacheImpl) GuildsLen() int {
	return c.cache.Len()
}

func (c *guildCacheImpl) AddGuild(guild discord.CacheGuild) {
	c.cache.Put(guild.ID, guild)
}

func (c *guildCacheImpl) RemoveGuild(guildID snowflake.ID) (discord.CacheGuild, bool) {
	return c.cache.Remove(guildID)
}

// ChannelCache caches guild channels ([discord.GuildChannel]), including threads ([discord.GuildThread]).
type ChannelCache interface {
	// ChannelCache returns the underlying [discord.GuildChannel] [Cache].
	ChannelCache() Cache[discord.GuildChannel]

	// Channel returns the cached [discord.GuildChannel] with the given channelID and a bool whether it was found.
	Channel(channelID snowflake.ID) (discord.GuildChannel, bool)
	// Channels returns an [iter.Seq] of all cached channels.
	Channels() iter.Seq[discord.GuildChannel]
	// ChannelsForGuild returns an [iter.Seq] of all cached channels of the given guildID.
	ChannelsForGuild(guildID snowflake.ID) iter.Seq[discord.GuildChannel]
	// ChannelsLen returns the number of cached channels.
	ChannelsLen() int
	// AddChannel adds the given channel to the cache, if allowed by the configured [Flags] and [Policy].
	AddChannel(channel discord.GuildChannel)
	// RemoveChannel removes the channel with the given channelID from the cache and returns it and a bool whether it was removed.
	RemoveChannel(channelID snowflake.ID) (discord.GuildChannel, bool)
	// RemoveChannelsByGuildID removes all cached channels of the given guildID.
	RemoveChannelsByGuildID(guildID snowflake.ID)
}

// NewChannelCache returns a new default [ChannelCache] backed by the given [Cache].
func NewChannelCache(cache Cache[discord.GuildChannel]) ChannelCache {
	return &channelCacheImpl{
		cache: cache,
	}
}

type channelCacheImpl struct {
	cache Cache[discord.GuildChannel]
}

func (c *channelCacheImpl) ChannelCache() Cache[discord.GuildChannel] {
	return c.cache
}

func (c *channelCacheImpl) Channel(channelID snowflake.ID) (discord.GuildChannel, bool) {
	return c.cache.Get(channelID)
}

func (c *channelCacheImpl) Channels() iter.Seq[discord.GuildChannel] {
	return c.cache.All()
}

func (c *channelCacheImpl) ChannelsForGuild(guildID snowflake.ID) iter.Seq[discord.GuildChannel] {
	return func(yield func(discord.GuildChannel) bool) {
		for channel := range c.Channels() {
			if channel.GuildID() == guildID {
				if !yield(channel) {
					return
				}
			}
		}
	}
}

func (c *channelCacheImpl) ChannelsLen() int {
	return c.cache.Len()
}

func (c *channelCacheImpl) AddChannel(channel discord.GuildChannel) {
	c.cache.Put(channel.ID(), channel)
}

func (c *channelCacheImpl) RemoveChannel(channelID snowflake.ID) (discord.GuildChannel, bool) {
	return c.cache.Remove(channelID)
}

func (c *channelCacheImpl) RemoveChannelsByGuildID(guildID snowflake.ID) {
	c.cache.RemoveIf(func(channel discord.GuildChannel) bool {
		return channel.GuildID() == guildID
	})
}

// StageInstanceCache caches stage instances ([discord.StageInstance]), grouped by guild ID.
type StageInstanceCache interface {
	// StageInstanceCache returns the underlying [discord.StageInstance] [GroupedCache].
	StageInstanceCache() GroupedCache[discord.StageInstance]

	// StageInstance returns the cached [discord.StageInstance] with the given guildID and stage instance ID and a bool whether it was found.
	StageInstance(guildID snowflake.ID, stageInstanceID snowflake.ID) (discord.StageInstance, bool)
	// StageInstances returns an [iter.Seq] of all cached stage instances for the given guildID.
	StageInstances(guildID snowflake.ID) iter.Seq[discord.StageInstance]
	// StageInstancesAllLen returns the total number of cached stage instances across all guilds.
	StageInstancesAllLen() int
	// StageInstancesLen returns the number of cached stage instances for the given guildID.
	StageInstancesLen(guildID snowflake.ID) int
	// AddStageInstance adds the given stage instance to the cache, if allowed by the configured [Flags] and [Policy].
	AddStageInstance(stageInstance discord.StageInstance)
	// RemoveStageInstance removes the stage instance with the given guildID and stage instance ID from the cache and returns it and a bool whether it was removed.
	RemoveStageInstance(guildID snowflake.ID, stageInstanceID snowflake.ID) (discord.StageInstance, bool)
	// RemoveStageInstancesByGuildID removes all cached stage instances of the given guildID.
	RemoveStageInstancesByGuildID(guildID snowflake.ID)
}

// NewStageInstanceCache returns a new default [StageInstanceCache] backed by the given [GroupedCache].
func NewStageInstanceCache(cache GroupedCache[discord.StageInstance]) StageInstanceCache {
	return &stageInstanceCacheImpl{
		cache: cache,
	}
}

type stageInstanceCacheImpl struct {
	cache GroupedCache[discord.StageInstance]
}

func (c *stageInstanceCacheImpl) StageInstanceCache() GroupedCache[discord.StageInstance] {
	return c.cache
}

func (c *stageInstanceCacheImpl) StageInstance(guildID snowflake.ID, stageInstanceID snowflake.ID) (discord.StageInstance, bool) {
	return c.cache.Get(guildID, stageInstanceID)
}

func (c *stageInstanceCacheImpl) StageInstances(guildID snowflake.ID) iter.Seq[discord.StageInstance] {
	return c.cache.GroupAll(guildID)
}

func (c *stageInstanceCacheImpl) StageInstancesAllLen() int {
	return c.cache.Len()
}

func (c *stageInstanceCacheImpl) StageInstancesLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *stageInstanceCacheImpl) AddStageInstance(stageInstance discord.StageInstance) {
	c.cache.Put(stageInstance.GuildID, stageInstance.ID, stageInstance)
}

func (c *stageInstanceCacheImpl) RemoveStageInstance(guildID snowflake.ID, stageInstanceID snowflake.ID) (discord.StageInstance, bool) {
	return c.cache.Remove(guildID, stageInstanceID)
}

func (c *stageInstanceCacheImpl) RemoveStageInstancesByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// GuildScheduledEventCache caches guild scheduled events ([discord.GuildScheduledEvent]), grouped by guild ID.
type GuildScheduledEventCache interface {
	// GuildScheduledEventCache returns the underlying [discord.GuildScheduledEvent] [GroupedCache].
	GuildScheduledEventCache() GroupedCache[discord.GuildScheduledEvent]

	// GuildScheduledEvent returns the cached [discord.GuildScheduledEvent] with the given guildID and guild scheduled event ID and a bool whether it was found.
	GuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID) (discord.GuildScheduledEvent, bool)
	// GuildScheduledEvents returns an [iter.Seq] of all cached guild scheduled events for the given guildID.
	GuildScheduledEvents(guildID snowflake.ID) iter.Seq[discord.GuildScheduledEvent]
	// GuildScheduledEventsAllLen returns the total number of cached guild scheduled events across all guilds.
	GuildScheduledEventsAllLen() int
	// GuildScheduledEventsLen returns the number of cached guild scheduled events for the given guildID.
	GuildScheduledEventsLen(guildID snowflake.ID) int
	// AddGuildScheduledEvent adds the given guild scheduled event to the cache, if allowed by the configured [Flags] and [Policy].
	AddGuildScheduledEvent(guildScheduledEvent discord.GuildScheduledEvent)
	// RemoveGuildScheduledEvent removes the guild scheduled event with the given guildID and guild scheduled event ID from the cache and returns it and a bool whether it was removed.
	RemoveGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID) (discord.GuildScheduledEvent, bool)
	// RemoveGuildScheduledEventsByGuildID removes all cached guild scheduled events of the given guildID.
	RemoveGuildScheduledEventsByGuildID(guildID snowflake.ID)
}

// NewGuildScheduledEventCache returns a new default [GuildScheduledEventCache] backed by the given [GroupedCache].
func NewGuildScheduledEventCache(cache GroupedCache[discord.GuildScheduledEvent]) GuildScheduledEventCache {
	return &guildScheduledEventCacheImpl{
		cache: cache,
	}
}

type guildScheduledEventCacheImpl struct {
	cache GroupedCache[discord.GuildScheduledEvent]
}

func (c *guildScheduledEventCacheImpl) GuildScheduledEventCache() GroupedCache[discord.GuildScheduledEvent] {
	return c.cache
}

func (c *guildScheduledEventCacheImpl) GuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID) (discord.GuildScheduledEvent, bool) {
	return c.cache.Get(guildID, guildScheduledEventID)
}

func (c *guildScheduledEventCacheImpl) GuildScheduledEvents(guildID snowflake.ID) iter.Seq[discord.GuildScheduledEvent] {
	return c.cache.GroupAll(guildID)
}

func (c *guildScheduledEventCacheImpl) GuildScheduledEventsAllLen() int {
	return c.cache.Len()
}

func (c *guildScheduledEventCacheImpl) GuildScheduledEventsLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *guildScheduledEventCacheImpl) AddGuildScheduledEvent(guildScheduledEvent discord.GuildScheduledEvent) {
	c.cache.Put(guildScheduledEvent.GuildID, guildScheduledEvent.ID, guildScheduledEvent)
}

func (c *guildScheduledEventCacheImpl) RemoveGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID) (discord.GuildScheduledEvent, bool) {
	return c.cache.Remove(guildID, guildScheduledEventID)
}

func (c *guildScheduledEventCacheImpl) RemoveGuildScheduledEventsByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// GuildSoundboardSoundCache caches guild soundboard sounds ([discord.SoundboardSound]), grouped by guild ID.
type GuildSoundboardSoundCache interface {
	// GuildSoundboardSoundCache returns the underlying [discord.SoundboardSound] [GroupedCache].
	GuildSoundboardSoundCache() GroupedCache[discord.SoundboardSound]
	// GuildSoundboardSound returns the cached [discord.SoundboardSound] with the given guildID and soundboard sound ID and a bool whether it was found.
	GuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID) (discord.SoundboardSound, bool)
	// GuildSoundboardSounds returns an [iter.Seq] of all cached guild soundboard sounds for the given guildID.
	GuildSoundboardSounds(guildID snowflake.ID) iter.Seq[discord.SoundboardSound]
	// GuildSoundboardSoundsAllLen returns the total number of cached guild soundboard sounds across all guilds.
	GuildSoundboardSoundsAllLen() int
	// GuildSoundboardSoundsLen returns the number of cached guild soundboard sounds for the given guildID.
	GuildSoundboardSoundsLen(guildID snowflake.ID) int
	// AddGuildSoundboardSound adds the given guild soundboard sound to the cache, if allowed by the configured [Flags] and [Policy].
	AddGuildSoundboardSound(sound discord.SoundboardSound)
	// RemoveGuildSoundboardSound removes the guild soundboard sound with the given guildID and soundboard sound ID from the cache and returns it and a bool whether it was removed.
	RemoveGuildSoundboardSound(guildID snowflake.ID, sound snowflake.ID) (discord.SoundboardSound, bool)
	// RemoveGuildSoundboardSoundsByGuildID removes all cached guild soundboard sounds of the given guildID.
	RemoveGuildSoundboardSoundsByGuildID(guildID snowflake.ID)
}

// NewGuildSoundboardSoundCache returns a new default [GuildSoundboardSoundCache] backed by the given [GroupedCache].
func NewGuildSoundboardSoundCache(cache GroupedCache[discord.SoundboardSound]) GuildSoundboardSoundCache {
	return &guildSoundboardSoundCacheImpl{
		cache: cache,
	}
}

type guildSoundboardSoundCacheImpl struct {
	cache GroupedCache[discord.SoundboardSound]
}

func (c *guildSoundboardSoundCacheImpl) GuildSoundboardSoundCache() GroupedCache[discord.SoundboardSound] {
	return c.cache
}

func (c *guildSoundboardSoundCacheImpl) GuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID) (discord.SoundboardSound, bool) {
	return c.cache.Get(guildID, soundID)
}

func (c *guildSoundboardSoundCacheImpl) GuildSoundboardSounds(guildID snowflake.ID) iter.Seq[discord.SoundboardSound] {
	return c.cache.GroupAll(guildID)
}

func (c *guildSoundboardSoundCacheImpl) GuildSoundboardSoundsAllLen() int {
	return c.cache.Len()
}

func (c *guildSoundboardSoundCacheImpl) GuildSoundboardSoundsLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *guildSoundboardSoundCacheImpl) AddGuildSoundboardSound(sound discord.SoundboardSound) {
	c.cache.Put(*sound.GuildID, sound.SoundID, sound)
}

func (c *guildSoundboardSoundCacheImpl) RemoveGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID) (discord.SoundboardSound, bool) {
	return c.cache.Remove(guildID, soundID)
}

func (c *guildSoundboardSoundCacheImpl) RemoveGuildSoundboardSoundsByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// RoleCache caches roles ([discord.Role]), grouped by guild ID.
type RoleCache interface {
	// RoleCache returns the underlying [discord.Role] [GroupedCache].
	RoleCache() GroupedCache[discord.Role]

	// Role returns the cached [discord.Role] with the given guildID and role ID and a bool whether it was found.
	Role(guildID snowflake.ID, roleID snowflake.ID) (discord.Role, bool)
	// Roles returns an [iter.Seq] of all cached roles for the given guildID.
	Roles(guildID snowflake.ID) iter.Seq[discord.Role]
	// RolesAllLen returns the total number of cached roles across all guilds.
	RolesAllLen() int
	// RolesLen returns the number of cached roles for the given guildID.
	RolesLen(guildID snowflake.ID) int
	// AddRole adds the given role to the cache, if allowed by the configured [Flags] and [Policy].
	AddRole(role discord.Role)
	// RemoveRole removes the role with the given guildID and role ID from the cache and returns it and a bool whether it was removed.
	RemoveRole(guildID snowflake.ID, roleID snowflake.ID) (discord.Role, bool)
	// RemoveRolesByGuildID removes all cached roles of the given guildID.
	RemoveRolesByGuildID(guildID snowflake.ID)
}

// NewRoleCache returns a new default [RoleCache] backed by the given [GroupedCache].
func NewRoleCache(cache GroupedCache[discord.Role]) RoleCache {
	return &roleCacheImpl{
		cache: cache,
	}
}

type roleCacheImpl struct {
	cache GroupedCache[discord.Role]
}

func (c *roleCacheImpl) RoleCache() GroupedCache[discord.Role] {
	return c.cache
}

func (c *roleCacheImpl) Role(guildID snowflake.ID, roleID snowflake.ID) (discord.Role, bool) {
	return c.cache.Get(guildID, roleID)
}

func (c *roleCacheImpl) Roles(guildID snowflake.ID) iter.Seq[discord.Role] {
	return c.cache.GroupAll(guildID)
}

func (c *roleCacheImpl) RolesAllLen() int {
	return c.cache.Len()
}

func (c *roleCacheImpl) RolesLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *roleCacheImpl) AddRole(role discord.Role) {
	c.cache.Put(role.GuildID, role.ID, role)
}

func (c *roleCacheImpl) RemoveRole(guildID snowflake.ID, roleID snowflake.ID) (discord.Role, bool) {
	return c.cache.Remove(guildID, roleID)
}

func (c *roleCacheImpl) RemoveRolesByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// MemberCache caches guild members ([discord.Member]), grouped by guild ID.
type MemberCache interface {
	// MemberCache returns the underlying [discord.Member] [GroupedCache].
	MemberCache() GroupedCache[discord.Member]

	// Member returns the cached [discord.Member] with the given guildID and user ID and a bool whether it was found.
	Member(guildID snowflake.ID, userID snowflake.ID) (discord.Member, bool)
	// Members returns an [iter.Seq] of all cached members for the given guildID.
	Members(guildID snowflake.ID) iter.Seq[discord.Member]
	// MembersAllLen returns the total number of cached members across all guilds.
	MembersAllLen() int
	// MembersLen returns the number of cached members for the given guildID.
	MembersLen(guildID snowflake.ID) int
	// AddMember adds the given member to the cache, if allowed by the configured [Flags] and [Policy].
	AddMember(member discord.Member)
	// RemoveMember removes the member with the given guildID and user ID from the cache and returns it and a bool whether it was removed.
	RemoveMember(guildID snowflake.ID, userID snowflake.ID) (discord.Member, bool)
	// RemoveMembersByGuildID removes all cached members of the given guildID.
	RemoveMembersByGuildID(guildID snowflake.ID)
}

// NewMemberCache returns a new default [MemberCache] backed by the given [GroupedCache].
func NewMemberCache(cache GroupedCache[discord.Member]) MemberCache {
	return &memberCacheImpl{
		cache: cache,
	}
}

type memberCacheImpl struct {
	cache GroupedCache[discord.Member]
}

func (c *memberCacheImpl) MemberCache() GroupedCache[discord.Member] {
	return c.cache
}

func (c *memberCacheImpl) Member(guildID snowflake.ID, userID snowflake.ID) (discord.Member, bool) {
	return c.cache.Get(guildID, userID)
}

func (c *memberCacheImpl) Members(guildID snowflake.ID) iter.Seq[discord.Member] {
	return c.cache.GroupAll(guildID)
}

func (c *memberCacheImpl) MembersAllLen() int {
	return c.cache.Len()
}

func (c *memberCacheImpl) MembersLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *memberCacheImpl) AddMember(member discord.Member) {
	c.cache.Put(member.GuildID, member.User.ID, member)
}

func (c *memberCacheImpl) RemoveMember(guildID snowflake.ID, userID snowflake.ID) (discord.Member, bool) {
	return c.cache.Remove(guildID, userID)
}

func (c *memberCacheImpl) RemoveMembersByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// ThreadMemberCache caches thread members ([discord.ThreadMember]), grouped by thread ID.
type ThreadMemberCache interface {
	// ThreadMemberCache returns the underlying [discord.ThreadMember] [GroupedCache].
	ThreadMemberCache() GroupedCache[discord.ThreadMember]

	// ThreadMember returns the cached [discord.ThreadMember] with the given threadID and user ID and a bool whether it was found.
	ThreadMember(threadID snowflake.ID, userID snowflake.ID) (discord.ThreadMember, bool)
	// ThreadMembers returns an [iter.Seq] of all cached thread members for the given threadID.
	ThreadMembers(threadID snowflake.ID) iter.Seq[discord.ThreadMember]
	// ThreadMembersAllLen returns the total number of cached thread members across all threads.
	ThreadMembersAllLen() int
	// ThreadMembersLen returns the number of cached thread members of the given thread.
	// Despite its name, guildID is the thread ID the thread members are grouped by.
	ThreadMembersLen(guildID snowflake.ID) int
	// AddThreadMember adds the given thread member to the cache, if allowed by the configured [Flags] and [Policy].
	AddThreadMember(threadMember discord.ThreadMember)
	// RemoveThreadMember removes the thread member with the given threadID and user ID from the cache and returns it and a bool whether it was removed.
	RemoveThreadMember(threadID snowflake.ID, userID snowflake.ID) (discord.ThreadMember, bool)
	// RemoveThreadMembersByThreadID removes all cached thread members of the given threadID.
	RemoveThreadMembersByThreadID(threadID snowflake.ID)
}

// NewThreadMemberCache returns a new default [ThreadMemberCache] backed by the given [GroupedCache].
func NewThreadMemberCache(cache GroupedCache[discord.ThreadMember]) ThreadMemberCache {
	return &threadMemberCacheImpl{
		cache: cache,
	}
}

type threadMemberCacheImpl struct {
	cache GroupedCache[discord.ThreadMember]
}

func (c *threadMemberCacheImpl) ThreadMemberCache() GroupedCache[discord.ThreadMember] {
	return c.cache
}

func (c *threadMemberCacheImpl) ThreadMember(threadID snowflake.ID, userID snowflake.ID) (discord.ThreadMember, bool) {
	return c.cache.Get(threadID, userID)
}

func (c *threadMemberCacheImpl) ThreadMembers(threadID snowflake.ID) iter.Seq[discord.ThreadMember] {
	return c.cache.GroupAll(threadID)
}

func (c *threadMemberCacheImpl) ThreadMembersAllLen() int {
	return c.cache.Len()
}

func (c *threadMemberCacheImpl) ThreadMembersLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *threadMemberCacheImpl) AddThreadMember(threadMember discord.ThreadMember) {
	c.cache.Put(threadMember.ThreadID, threadMember.UserID, threadMember)
}

func (c *threadMemberCacheImpl) RemoveThreadMember(threadID snowflake.ID, userID snowflake.ID) (discord.ThreadMember, bool) {
	return c.cache.Remove(threadID, userID)
}

func (c *threadMemberCacheImpl) RemoveThreadMembersByThreadID(threadID snowflake.ID) {
	c.cache.GroupRemove(threadID)
}

// PresenceCache caches presences ([discord.Presence]), grouped by guild ID.
type PresenceCache interface {
	// PresenceCache returns the underlying [discord.Presence] [GroupedCache].
	PresenceCache() GroupedCache[discord.Presence]

	// Presence returns the cached [discord.Presence] with the given guildID and user ID and a bool whether it was found.
	Presence(guildID snowflake.ID, userID snowflake.ID) (discord.Presence, bool)
	// Presences returns an [iter.Seq] of all cached presences for the given guildID.
	Presences(guildID snowflake.ID) iter.Seq[discord.Presence]
	// PresencesAllLen returns the total number of cached presences across all guilds.
	PresencesAllLen() int
	// PresencesLen returns the number of cached presences for the given guildID.
	PresencesLen(guildID snowflake.ID) int
	// AddPresence adds the given presence to the cache, if allowed by the configured [Flags] and [Policy].
	AddPresence(presence discord.Presence)
	// RemovePresence removes the presence with the given guildID and user ID from the cache and returns it and a bool whether it was removed.
	RemovePresence(guildID snowflake.ID, userID snowflake.ID) (discord.Presence, bool)
	// RemovePresencesByGuildID removes all cached presences of the given guildID.
	RemovePresencesByGuildID(guildID snowflake.ID)
}

// NewPresenceCache returns a new default [PresenceCache] backed by the given [GroupedCache].
func NewPresenceCache(cache GroupedCache[discord.Presence]) PresenceCache {
	return &presenceCacheImpl{
		cache: cache,
	}
}

type presenceCacheImpl struct {
	cache GroupedCache[discord.Presence]
}

func (c *presenceCacheImpl) PresenceCache() GroupedCache[discord.Presence] {
	return c.cache
}

func (c *presenceCacheImpl) Presence(guildID snowflake.ID, userID snowflake.ID) (discord.Presence, bool) {
	return c.cache.Get(guildID, userID)
}

func (c *presenceCacheImpl) Presences(guildID snowflake.ID) iter.Seq[discord.Presence] {
	return c.cache.GroupAll(guildID)
}

func (c *presenceCacheImpl) PresencesAllLen() int {
	return c.cache.Len()
}

func (c *presenceCacheImpl) PresencesLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *presenceCacheImpl) AddPresence(presence discord.Presence) {
	c.cache.Put(presence.GuildID, presence.PresenceUser.ID, presence)
}

func (c *presenceCacheImpl) RemovePresence(guildID snowflake.ID, userID snowflake.ID) (discord.Presence, bool) {
	return c.cache.Remove(guildID, userID)
}

func (c *presenceCacheImpl) RemovePresencesByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// VoiceStateCache caches voice states ([discord.VoiceState]), grouped by guild ID.
type VoiceStateCache interface {
	// VoiceStateCache returns the underlying [discord.VoiceState] [GroupedCache].
	VoiceStateCache() GroupedCache[discord.VoiceState]

	// VoiceState returns the cached [discord.VoiceState] with the given guildID and user ID and a bool whether it was found.
	VoiceState(guildID snowflake.ID, userID snowflake.ID) (discord.VoiceState, bool)
	// VoiceStates returns an [iter.Seq] of all cached voice states for the given guildID.
	VoiceStates(guildID snowflake.ID) iter.Seq[discord.VoiceState]
	// VoiceStatesAllLen returns the total number of cached voice states across all guilds.
	VoiceStatesAllLen() int
	// VoiceStatesLen returns the number of cached voice states for the given guildID.
	VoiceStatesLen(guildID snowflake.ID) int
	// AddVoiceState adds the given voice state to the cache, if allowed by the configured [Flags] and [Policy].
	AddVoiceState(voiceState discord.VoiceState)
	// RemoveVoiceState removes the voice state with the given guildID and user ID from the cache and returns it and a bool whether it was removed.
	RemoveVoiceState(guildID snowflake.ID, userID snowflake.ID) (discord.VoiceState, bool)
	// RemoveVoiceStatesByGuildID removes all cached voice states of the given guildID.
	RemoveVoiceStatesByGuildID(guildID snowflake.ID)
}

// NewVoiceStateCache returns a new default [VoiceStateCache] backed by the given [GroupedCache].
func NewVoiceStateCache(cache GroupedCache[discord.VoiceState]) VoiceStateCache {
	return &voiceStateCacheImpl{
		cache: cache,
	}
}

type voiceStateCacheImpl struct {
	cache GroupedCache[discord.VoiceState]
}

func (c *voiceStateCacheImpl) VoiceStateCache() GroupedCache[discord.VoiceState] {
	return c.cache
}

func (c *voiceStateCacheImpl) VoiceState(guildID snowflake.ID, userID snowflake.ID) (discord.VoiceState, bool) {
	return c.cache.Get(guildID, userID)
}

func (c *voiceStateCacheImpl) VoiceStates(guildID snowflake.ID) iter.Seq[discord.VoiceState] {
	return c.cache.GroupAll(guildID)
}

func (c *voiceStateCacheImpl) VoiceStatesAllLen() int {
	return c.cache.Len()
}

func (c *voiceStateCacheImpl) VoiceStatesLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *voiceStateCacheImpl) AddVoiceState(voiceState discord.VoiceState) {
	c.cache.Put(voiceState.GuildID, voiceState.UserID, voiceState)
}

func (c *voiceStateCacheImpl) RemoveVoiceState(guildID snowflake.ID, userID snowflake.ID) (discord.VoiceState, bool) {
	return c.cache.Remove(guildID, userID)
}

func (c *voiceStateCacheImpl) RemoveVoiceStatesByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// MessageCache caches messages ([discord.Message]), grouped by channel ID.
type MessageCache interface {
	// MessageCache returns the underlying [discord.Message] [GroupedCache].
	MessageCache() GroupedCache[discord.Message]

	// Message returns the cached [discord.Message] with the given channelID and message ID and a bool whether it was found.
	Message(channelID snowflake.ID, messageID snowflake.ID) (discord.Message, bool)
	// Messages returns an [iter.Seq] of all cached messages for the given channelID.
	Messages(channelID snowflake.ID) iter.Seq[discord.Message]
	// MessagesAllLen returns the total number of cached messages across all channels.
	MessagesAllLen() int
	// MessagesLen returns the number of cached messages in the given channel.
	// Despite its name, guildID is the channel ID the messages are grouped by.
	MessagesLen(guildID snowflake.ID) int
	// AddMessage adds the given message to the cache, if allowed by the configured [Flags] and [Policy].
	AddMessage(message discord.Message)
	// RemoveMessage removes the message with the given channelID and message ID from the cache and returns it and a bool whether it was removed.
	RemoveMessage(channelID snowflake.ID, messageID snowflake.ID) (discord.Message, bool)
	// RemoveMessagesByChannelID removes all cached messages of the given channelID.
	RemoveMessagesByChannelID(channelID snowflake.ID)
	// RemoveMessagesByGuildID removes all cached messages of the given guildID.
	RemoveMessagesByGuildID(guildID snowflake.ID)
}

// NewMessageCache returns a new default [MessageCache] backed by the given [GroupedCache].
func NewMessageCache(cache GroupedCache[discord.Message]) MessageCache {
	return &messageCacheImpl{
		cache: cache,
	}
}

type messageCacheImpl struct {
	cache GroupedCache[discord.Message]
}

func (c *messageCacheImpl) MessageCache() GroupedCache[discord.Message] {
	return c.cache
}

func (c *messageCacheImpl) Message(channelID snowflake.ID, messageID snowflake.ID) (discord.Message, bool) {
	return c.cache.Get(channelID, messageID)
}

func (c *messageCacheImpl) Messages(channelID snowflake.ID) iter.Seq[discord.Message] {
	return c.cache.GroupAll(channelID)
}

func (c *messageCacheImpl) MessagesAllLen() int {
	return c.cache.Len()
}

func (c *messageCacheImpl) MessagesLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *messageCacheImpl) AddMessage(message discord.Message) {
	c.cache.Put(message.ChannelID, message.ID, message)
}

func (c *messageCacheImpl) RemoveMessage(channelID snowflake.ID, messageID snowflake.ID) (discord.Message, bool) {
	return c.cache.Remove(channelID, messageID)
}

func (c *messageCacheImpl) RemoveMessagesByChannelID(channelID snowflake.ID) {
	c.cache.GroupRemove(channelID)
}

func (c *messageCacheImpl) RemoveMessagesByGuildID(guildID snowflake.ID) {
	c.cache.RemoveIf(func(_ snowflake.ID, message discord.Message) bool {
		return message.GuildID != nil && *message.GuildID == guildID
	})
}

// EmojiCache caches emojis ([discord.Emoji]), grouped by guild ID.
type EmojiCache interface {
	// EmojiCache returns the underlying [discord.Emoji] [GroupedCache].
	EmojiCache() GroupedCache[discord.Emoji]

	// Emoji returns the cached [discord.Emoji] with the given guildID and emoji ID and a bool whether it was found.
	Emoji(guildID snowflake.ID, emojiID snowflake.ID) (discord.Emoji, bool)
	// Emojis returns an [iter.Seq] of all cached emojis for the given guildID.
	Emojis(guildID snowflake.ID) iter.Seq[discord.Emoji]
	// EmojisAllLen returns the total number of cached emojis across all guilds.
	EmojisAllLen() int
	// EmojisLen returns the number of cached emojis for the given guildID.
	EmojisLen(guildID snowflake.ID) int
	// AddEmoji adds the given emoji to the cache, if allowed by the configured [Flags] and [Policy].
	AddEmoji(emoji discord.Emoji)
	// RemoveEmoji removes the emoji with the given guildID and emoji ID from the cache and returns it and a bool whether it was removed.
	RemoveEmoji(guildID snowflake.ID, emojiID snowflake.ID) (discord.Emoji, bool)
	// RemoveEmojisByGuildID removes all cached emojis of the given guildID.
	RemoveEmojisByGuildID(guildID snowflake.ID)
}

// NewEmojiCache returns a new default [EmojiCache] backed by the given [GroupedCache].
func NewEmojiCache(cache GroupedCache[discord.Emoji]) EmojiCache {
	return &emojiCacheImpl{
		cache: cache,
	}
}

type emojiCacheImpl struct {
	cache GroupedCache[discord.Emoji]
}

func (c *emojiCacheImpl) EmojiCache() GroupedCache[discord.Emoji] {
	return c.cache
}

func (c *emojiCacheImpl) Emoji(guildID snowflake.ID, emojiID snowflake.ID) (discord.Emoji, bool) {
	return c.cache.Get(guildID, emojiID)
}

func (c *emojiCacheImpl) Emojis(guildID snowflake.ID) iter.Seq[discord.Emoji] {
	return c.cache.GroupAll(guildID)
}

func (c *emojiCacheImpl) EmojisAllLen() int {
	return c.cache.Len()
}

func (c *emojiCacheImpl) EmojisLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *emojiCacheImpl) AddEmoji(emoji discord.Emoji) {
	c.cache.Put(emoji.GuildID, emoji.ID, emoji)
}

func (c *emojiCacheImpl) RemoveEmoji(guildID snowflake.ID, emojiID snowflake.ID) (discord.Emoji, bool) {
	return c.cache.Remove(guildID, emojiID)
}

func (c *emojiCacheImpl) RemoveEmojisByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// StickerCache caches stickers ([discord.Sticker]), grouped by guild ID.
type StickerCache interface {
	// StickerCache returns the underlying [discord.Sticker] [GroupedCache].
	StickerCache() GroupedCache[discord.Sticker]

	// Sticker returns the cached [discord.Sticker] with the given guildID and sticker ID and a bool whether it was found.
	Sticker(guildID snowflake.ID, stickerID snowflake.ID) (discord.Sticker, bool)
	// Stickers returns an [iter.Seq] of all cached stickers for the given guildID.
	Stickers(guildID snowflake.ID) iter.Seq[discord.Sticker]
	// StickersAllLen returns the total number of cached stickers across all guilds.
	StickersAllLen() int
	// StickersLen returns the number of cached stickers for the given guildID.
	StickersLen(guildID snowflake.ID) int
	// AddSticker adds the given sticker to the cache, if allowed by the configured [Flags] and [Policy].
	AddSticker(sticker discord.Sticker)
	// RemoveSticker removes the sticker with the given guildID and sticker ID from the cache and returns it and a bool whether it was removed.
	RemoveSticker(guildID snowflake.ID, stickerID snowflake.ID) (discord.Sticker, bool)
	// RemoveStickersByGuildID removes all cached stickers of the given guildID.
	RemoveStickersByGuildID(guildID snowflake.ID)
}

// NewStickerCache returns a new default [StickerCache] backed by the given [GroupedCache].
func NewStickerCache(cache GroupedCache[discord.Sticker]) StickerCache {
	return &stickerCacheImpl{
		cache: cache,
	}
}

type stickerCacheImpl struct {
	cache GroupedCache[discord.Sticker]
}

func (c *stickerCacheImpl) StickerCache() GroupedCache[discord.Sticker] {
	return c.cache
}

func (c *stickerCacheImpl) Sticker(guildID snowflake.ID, stickerID snowflake.ID) (discord.Sticker, bool) {
	return c.cache.Get(guildID, stickerID)
}

func (c *stickerCacheImpl) Stickers(guildID snowflake.ID) iter.Seq[discord.Sticker] {
	return c.cache.GroupAll(guildID)
}

func (c *stickerCacheImpl) StickersAllLen() int {
	return c.cache.Len()
}

func (c *stickerCacheImpl) StickersLen(guildID snowflake.ID) int {
	return c.cache.GroupLen(guildID)
}

func (c *stickerCacheImpl) AddSticker(sticker discord.Sticker) {
	if sticker.GuildID == nil {
		return
	}
	c.cache.Put(*sticker.GuildID, sticker.ID, sticker)
}

func (c *stickerCacheImpl) RemoveSticker(guildID snowflake.ID, stickerID snowflake.ID) (discord.Sticker, bool) {
	return c.cache.Remove(guildID, stickerID)
}

func (c *stickerCacheImpl) RemoveStickersByGuildID(guildID snowflake.ID) {
	c.cache.GroupRemove(guildID)
}

// Caches combines all different entity caches (e.g. [GuildCache], [MemberCache]) into one with some utility methods.
type Caches interface {
	SelfUserCache
	GuildCache
	ChannelCache
	StageInstanceCache
	GuildScheduledEventCache
	GuildSoundboardSoundCache
	RoleCache
	MemberCache
	ThreadMemberCache
	PresenceCache
	VoiceStateCache
	MessageCache
	EmojiCache
	StickerCache

	// CacheFlags returns the currently configured [Flags] of the caches.
	CacheFlags() Flags

	// MemberPermissions returns the calculated [discord.Permissions] of the given [discord.Member].
	// This requires the [FlagRoles] to be set.
	MemberPermissions(member discord.Member) discord.Permissions

	// MemberPermissionsInChannel returns the calculated [discord.Permissions] of the given [discord.Member] in the given [discord.GuildChannel].
	// This requires the [FlagRoles] and [FlagChannels] to be set.
	MemberPermissionsInChannel(channel discord.GuildChannel, member discord.Member) discord.Permissions

	// MemberRoles returns all roles ([discord.Role]) of the given [discord.Member].
	// This requires the [FlagRoles] to be set.
	MemberRoles(member discord.Member) []discord.Role

	// AudioChannelMembers returns all members ([discord.Member]) which are in the given [discord.GuildAudioChannel].
	// This requires the [FlagVoiceStates] to be set.
	AudioChannelMembers(channel discord.GuildAudioChannel) []discord.Member

	// SelfMember returns the current bot [discord.Member] from the given guildID.
	// This is only available after we received the [github.com/disgoorg/disgo/gateway.EventTypeGuildCreate] event for the given guildID.
	SelfMember(guildID snowflake.ID) (discord.Member, bool)

	// GuildThreadsInChannel returns all cached threads ([discord.GuildThread]) whose parent is the given channelID.
	GuildThreadsInChannel(channelID snowflake.ID) []discord.GuildThread

	// GuildMessageChannel returns a [discord.GuildMessageChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildMessageChannel(channelID snowflake.ID) (discord.GuildMessageChannel, bool)

	// GuildThread returns a [discord.GuildThread] from the [ChannelCache] and a bool indicating if it exists.
	GuildThread(channelID snowflake.ID) (discord.GuildThread, bool)

	// GuildAudioChannel returns a [discord.GuildAudioChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildAudioChannel(channelID snowflake.ID) (discord.GuildAudioChannel, bool)

	// GuildTextChannel returns a [discord.GuildTextChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildTextChannel(channelID snowflake.ID) (discord.GuildTextChannel, bool)

	// GuildVoiceChannel returns a [discord.GuildVoiceChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildVoiceChannel(channelID snowflake.ID) (discord.GuildVoiceChannel, bool)

	// GuildCategoryChannel returns a [discord.GuildCategoryChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildCategoryChannel(channelID snowflake.ID) (discord.GuildCategoryChannel, bool)

	// GuildNewsChannel returns a [discord.GuildNewsChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildNewsChannel(channelID snowflake.ID) (discord.GuildNewsChannel, bool)

	// GuildNewsThread returns a [discord.GuildThread] from the [ChannelCache] and a bool indicating if it exists.
	GuildNewsThread(channelID snowflake.ID) (discord.GuildThread, bool)

	// GuildPublicThread returns a [discord.GuildThread] from the [ChannelCache] and a bool indicating if it exists.
	GuildPublicThread(channelID snowflake.ID) (discord.GuildThread, bool)

	// GuildPrivateThread returns a [discord.GuildThread] from the [ChannelCache] and a bool indicating if it exists.
	GuildPrivateThread(channelID snowflake.ID) (discord.GuildThread, bool)

	// GuildStageVoiceChannel returns a [discord.GuildStageVoiceChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildStageVoiceChannel(channelID snowflake.ID) (discord.GuildStageVoiceChannel, bool)

	// GuildForumChannel returns a [discord.GuildForumChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildForumChannel(channelID snowflake.ID) (discord.GuildForumChannel, bool)

	// GuildMediaChannel returns a [discord.GuildMediaChannel] from the [ChannelCache] and a bool indicating if it exists.
	GuildMediaChannel(channelID snowflake.ID) (discord.GuildMediaChannel, bool)
}

// New returns a new default [Caches] instance with the given [ConfigOpt] values applied.
func New(opts ...ConfigOpt) Caches {
	cfg := defaultConfig()
	cfg.apply(opts)

	return &cachesImpl{
		config:                    cfg,
		selfUserCache:             cfg.SelfUserCache,
		guildCache:                cfg.GuildCache,
		channelCache:              cfg.ChannelCache,
		stageInstanceCache:        cfg.StageInstanceCache,
		guildScheduledEventCache:  cfg.GuildScheduledEventCache,
		guildSoundboardSoundCache: cfg.GuildSoundboardSoundCache,
		roleCache:                 cfg.RoleCache,
		memberCache:               cfg.MemberCache,
		threadMemberCache:         cfg.ThreadMemberCache,
		presenceCache:             cfg.PresenceCache,
		voiceStateCache:           cfg.VoiceStateCache,
		messageCache:              cfg.MessageCache,
		emojiCache:                cfg.EmojiCache,
		stickerCache:              cfg.StickerCache,
	}
}

// these type aliases are needed to allow having the [GuildCache], [ChannelCache], etc. as methods on the cachesImpl struct
type (
	guildCache                = GuildCache
	channelCache              = ChannelCache
	stageInstanceCache        = StageInstanceCache
	guildScheduledEventCache  = GuildScheduledEventCache
	guildSoundboardSoundCache = GuildSoundboardSoundCache
	roleCache                 = RoleCache
	memberCache               = MemberCache
	threadMemberCache         = ThreadMemberCache
	presenceCache             = PresenceCache
	voiceStateCache           = VoiceStateCache
	messageCache              = MessageCache
	emojiCache                = EmojiCache
	stickerCache              = StickerCache
	selfUserCache             = SelfUserCache
)

type cachesImpl struct {
	config config

	guildCache
	channelCache
	stageInstanceCache
	guildScheduledEventCache
	guildSoundboardSoundCache
	roleCache
	memberCache
	threadMemberCache
	presenceCache
	voiceStateCache
	messageCache
	emojiCache
	stickerCache
	selfUserCache
}

func (c *cachesImpl) CacheFlags() Flags {
	return c.config.CacheFlags
}

func (c *cachesImpl) MemberPermissions(member discord.Member) discord.Permissions {
	if guild, ok := c.Guild(member.GuildID); ok && guild.OwnerID == member.User.ID {
		return discord.PermissionsAll
	}

	var permissions discord.Permissions
	if publicRole, ok := c.Role(member.GuildID, member.GuildID); ok {
		permissions = publicRole.Permissions
	}

	for _, role := range c.MemberRoles(member) {
		permissions = permissions.Add(role.Permissions)
		if permissions.Has(discord.PermissionAdministrator) {
			return discord.PermissionsAll
		}
	}
	if member.CommunicationDisabledUntil != nil && member.CommunicationDisabledUntil.After(time.Now()) {
		permissions &= discord.PermissionViewChannel | discord.PermissionReadMessageHistory
	}
	return permissions
}

func (c *cachesImpl) MemberPermissionsInChannel(channel discord.GuildChannel, member discord.Member) discord.Permissions {
	if channel.Flags().Has(discord.ChannelFlagObfuscated) {
		return discord.PermissionsNone
	}

	permissions := c.MemberPermissions(member)
	if permissions.Has(discord.PermissionAdministrator) {
		return discord.PermissionsAll
	}

	var (
		allow discord.Permissions
		deny  discord.Permissions
	)

	if overwrite, ok := channel.PermissionOverwrites().Role(channel.GuildID()); ok {
		permissions |= overwrite.Allow
		permissions &= ^overwrite.Deny
	}

	for _, roleID := range member.RoleIDs {
		if roleID == channel.GuildID() {
			continue
		}

		if overwrite, ok := channel.PermissionOverwrites().Role(roleID); ok {
			allow |= overwrite.Allow
			deny |= overwrite.Deny
		}
	}

	permissions &= ^deny
	permissions |= allow

	if overwrite, ok := channel.PermissionOverwrites().Member(member.User.ID); ok {
		permissions &= ^overwrite.Deny
		permissions |= overwrite.Allow
	}

	if member.CommunicationDisabledUntil != nil && member.CommunicationDisabledUntil.After(time.Now()) {
		permissions &= discord.PermissionViewChannel | discord.PermissionReadMessageHistory
	}

	return permissions
}

func (c *cachesImpl) MemberRoles(member discord.Member) []discord.Role {
	var roles []discord.Role

	for role := range c.Roles(member.GuildID) {
		if slices.Contains(member.RoleIDs, role.ID) {
			roles = append(roles, role)
		}
	}
	return roles
}

func (c *cachesImpl) AudioChannelMembers(channel discord.GuildAudioChannel) []discord.Member {
	var members []discord.Member
	for state := range c.VoiceStates(channel.GuildID()) {
		if member, ok := c.Member(channel.GuildID(), state.UserID); ok && state.ChannelID != nil && *state.ChannelID == channel.ID() {
			members = append(members, member)
		}
	}
	return members
}

func (c *cachesImpl) SelfMember(guildID snowflake.ID) (discord.Member, bool) {
	selfUser, ok := c.SelfUser()
	if !ok {
		return discord.Member{}, false
	}
	return c.Member(guildID, selfUser.ID)
}

func (c *cachesImpl) GuildThreadsInChannel(channelID snowflake.ID) []discord.GuildThread {
	var threads []discord.GuildThread
	for channel := range c.Channels() {
		if thread, ok := channel.(discord.GuildThread); ok && *thread.ParentID() == channelID {
			threads = append(threads, thread)
		}
	}
	return threads
}

func (c *cachesImpl) MessageChannel(channelID snowflake.ID) (discord.MessageChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.MessageChannel); ok {
			return cCh, true
		}
	}
	return nil, false
}

func (c *cachesImpl) GuildMessageChannel(channelID snowflake.ID) (discord.GuildMessageChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if chM, ok := ch.(discord.GuildMessageChannel); ok {
			return chM, true
		}
	}
	return nil, false
}

func (c *cachesImpl) GuildThread(channelID snowflake.ID) (discord.GuildThread, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildThread); ok {
			return cCh, true
		}
	}
	return discord.GuildThread{}, false
}

func (c *cachesImpl) GuildAudioChannel(channelID snowflake.ID) (discord.GuildAudioChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildAudioChannel); ok {
			return cCh, true
		}
	}
	return nil, false
}

func (c *cachesImpl) GuildTextChannel(channelID snowflake.ID) (discord.GuildTextChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildTextChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildTextChannel{}, false
}

func (c *cachesImpl) GuildVoiceChannel(channelID snowflake.ID) (discord.GuildVoiceChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildVoiceChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildVoiceChannel{}, false
}

func (c *cachesImpl) GuildCategoryChannel(channelID snowflake.ID) (discord.GuildCategoryChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildCategoryChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildCategoryChannel{}, false
}

func (c *cachesImpl) GuildNewsChannel(channelID snowflake.ID) (discord.GuildNewsChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildNewsChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildNewsChannel{}, false
}

func (c *cachesImpl) GuildNewsThread(channelID snowflake.ID) (discord.GuildThread, bool) {
	if ch, ok := c.GuildThread(channelID); ok && ch.Type() == discord.ChannelTypeGuildNewsThread {
		return ch, true
	}
	return discord.GuildThread{}, false
}

func (c *cachesImpl) GuildPublicThread(channelID snowflake.ID) (discord.GuildThread, bool) {
	if ch, ok := c.GuildThread(channelID); ok && ch.Type() == discord.ChannelTypeGuildPublicThread {
		return ch, true
	}
	return discord.GuildThread{}, false
}

func (c *cachesImpl) GuildPrivateThread(channelID snowflake.ID) (discord.GuildThread, bool) {
	if ch, ok := c.GuildThread(channelID); ok && ch.Type() == discord.ChannelTypeGuildPrivateThread {
		return ch, true
	}
	return discord.GuildThread{}, false
}

func (c *cachesImpl) GuildStageVoiceChannel(channelID snowflake.ID) (discord.GuildStageVoiceChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildStageVoiceChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildStageVoiceChannel{}, false
}

func (c *cachesImpl) GuildForumChannel(channelID snowflake.ID) (discord.GuildForumChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildForumChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildForumChannel{}, false
}

func (c *cachesImpl) GuildMediaChannel(channelID snowflake.ID) (discord.GuildMediaChannel, bool) {
	if ch, ok := c.Channel(channelID); ok {
		if cCh, ok := ch.(discord.GuildMediaChannel); ok {
			return cCh, true
		}
	}
	return discord.GuildMediaChannel{}, false
}
