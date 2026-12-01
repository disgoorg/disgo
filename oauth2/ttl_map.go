package oauth2

import (
	"sync"
	"time"
)

// ttlMapSweepInterval is the minimum time between two sweeps of expired entries.
const ttlMapSweepInterval = 10 * time.Second

type value struct {
	value      string
	insertedAt time.Time
}

func newTTLMap(maxTTL time.Duration) *ttlMap {
	return &ttlMap{
		maxTTL: maxTTL,
		m:      map[string]value{},
	}
}

type ttlMap struct {
	maxTTL    time.Duration
	m         map[string]value
	mu        sync.Mutex
	lastSweep time.Time
}

func (m *ttlMap) expired(v value, now time.Time) bool {
	return m.maxTTL > 0 && now.Sub(v.insertedAt) > m.maxTTL
}

// evictExpired removes all expired entries. m.mu must be held.
func (m *ttlMap) evictExpired(now time.Time) {
	for k, v := range m.m {
		if m.expired(v, now) {
			delete(m.m, k)
		}
	}
	m.lastSweep = now
}

// put stores v under k. At most every ttlMapSweepInterval it also evicts expired entries,
// so the map does not grow unbounded without needing a background goroutine.
func (m *ttlMap) put(k string, v string) {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.maxTTL > 0 && now.Sub(m.lastSweep) > ttlMapSweepInterval {
		m.evictExpired(now)
	}
	m.m[k] = value{v, now}
}

func (m *ttlMap) get(k string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.m[k]
	if !ok || m.expired(v, time.Now()) {
		return ""
	}
	return v.value
}

func (m *ttlMap) delete(k string) {
	m.mu.Lock()
	delete(m.m, k)
	m.mu.Unlock()
}
