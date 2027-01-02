package voice

import (
	"context"
	"iter"
	"log/slog"
	"maps"
	"slices"
	"sync"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/gateway"
)

type (
	// StateUpdateFunc is used to update the voice state of the bot from the [Manager].
	StateUpdateFunc func(ctx context.Context, guildID snowflake.ID, channelID *snowflake.ID, selfMute bool, selfDeaf bool) error

	// Manager manages all voice connections.
	Manager interface {
		// HandleVoiceStateUpdate handles a [gateway.EventVoiceStateUpdate].
		HandleVoiceStateUpdate(update gateway.EventVoiceStateUpdate)

		// HandleVoiceServerUpdate handles a [gateway.EventVoiceServerUpdate].
		HandleVoiceServerUpdate(update gateway.EventVoiceServerUpdate)

		// CreateConn creates a new voice connection ([Conn]) for the given guild.
		CreateConn(guildID snowflake.ID) Conn

		// GetConn returns the voice connection ([Conn]) for the given guild.
		GetConn(guildID snowflake.ID) Conn

		// Conns returns all voice connections ([Conn]). This function is thread-safe.
		Conns() iter.Seq[Conn]

		// RemoveConn removes the voice connection for the given guild.
		RemoveConn(guildID snowflake.ID)

		// Close closes all voice connections.
		Close(ctx context.Context)
	}
)

// NewManager creates a new [Manager].
func NewManager(voiceStateUpdateFunc StateUpdateFunc, userID snowflake.ID, opts ...ManagerConfigOpt) Manager {
	cfg := defaultManagerConfig()
	cfg.apply(opts)

	return &managerImpl{
		config:               cfg,
		voiceStateUpdateFunc: voiceStateUpdateFunc,
		userID:               userID,
		conns:                make(map[snowflake.ID]Conn),
	}
}

type managerImpl struct {
	config               managerConfig
	voiceStateUpdateFunc StateUpdateFunc
	userID               snowflake.ID

	conns   map[snowflake.ID]Conn
	connsMu sync.Mutex
}

func (m *managerImpl) HandleVoiceStateUpdate(update gateway.EventVoiceStateUpdate) {
	m.config.Logger.Debug("new VoiceStateUpdate", slog.Int64("guild_id", int64(update.GuildID)))

	conn := m.GetConn(update.GuildID)
	if conn == nil {
		return
	}
	conn.HandleVoiceStateUpdate(update)
}

func (m *managerImpl) HandleVoiceServerUpdate(update gateway.EventVoiceServerUpdate) {
	m.config.Logger.Debug("new VoiceServerUpdate", slog.Int64("guild_id", int64(update.GuildID)))

	conn := m.GetConn(update.GuildID)
	if conn == nil {
		return
	}
	conn.HandleVoiceServerUpdate(update)
}

func (m *managerImpl) CreateConn(guildID snowflake.ID) Conn {
	m.connsMu.Lock()
	defer m.connsMu.Unlock()

	m.config.Logger.Debug("Creating new voice conn", slog.Int64("guild_id", int64(guildID)))
	if conn, ok := m.conns[guildID]; ok {
		return conn
	}

	var once sync.Once
	removeFunc := func() { once.Do(func() { m.RemoveConn(guildID) }) }

	conn := m.config.ConnCreateFunc(guildID, m.userID, m.voiceStateUpdateFunc, removeFunc, append([]ConnConfigOpt{WithConnLogger(m.config.Logger)}, m.config.ConnOpts...)...)
	m.conns[guildID] = conn

	return conn
}

func (m *managerImpl) GetConn(guildID snowflake.ID) Conn {
	m.connsMu.Lock()
	defer m.connsMu.Unlock()
	return m.conns[guildID]
}

func (m *managerImpl) Conns() iter.Seq[Conn] {
	return func(yield func(Conn) bool) {
		// iterate over a copy, so the loop body can call back into the manager, e.g. through Conn.Close
		m.connsMu.Lock()
		conns := slices.Collect(maps.Values(m.conns))
		m.connsMu.Unlock()

		for _, connection := range conns {
			if !yield(connection) {
				return
			}
		}
	}
}

func (m *managerImpl) RemoveConn(guildID snowflake.ID) {
	m.connsMu.Lock()
	defer m.connsMu.Unlock()

	m.config.Logger.Debug("Removing voice conn", slog.Int64("guild_id", int64(guildID)))

	if _, ok := m.conns[guildID]; !ok {
		return
	}

	delete(m.conns, guildID)
}

func (m *managerImpl) Close(ctx context.Context) {
	m.connsMu.Lock()
	conns := m.conns
	m.conns = map[snowflake.ID]Conn{}
	m.connsMu.Unlock()
	for i := range conns {
		conns[i].Close(ctx)
	}
}
