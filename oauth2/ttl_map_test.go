package oauth2

import (
	"testing"
	"time"
)

// age moves the insertion time of k back by d.
func age(m *ttlMap, k string, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.m[k]
	v.insertedAt = v.insertedAt.Add(-d)
	m.m[k] = v
}

func TestTTLMap_GetExpired(t *testing.T) {
	m := newTTLMap(time.Hour)

	m.put("key", "val")
	if v := m.get("key"); v != "val" {
		t.Fatalf("expected val, got %q", v)
	}

	age(m, "key", 2*time.Hour)
	if v := m.get("key"); v != "" {
		t.Fatalf("expected expired key to return empty string, got %q", v)
	}
}

func TestTTLMap_PutSweepsExpired(t *testing.T) {
	m := newTTLMap(time.Hour)

	m.put("old", "val")
	m.put("fresh", "val")
	age(m, "old", 2*time.Hour)

	// The first put already swept, so the next one within the interval must not.
	m.put("other", "val")
	if _, ok := m.m["old"]; !ok {
		t.Fatal("expected no sweep within the sweep interval")
	}

	m.lastSweep = m.lastSweep.Add(-2 * ttlMapSweepInterval)
	m.put("other", "val")
	if _, ok := m.m["old"]; ok {
		t.Fatal("expected expired key to be swept on put")
	}
	if _, ok := m.m["fresh"]; !ok {
		t.Fatal("expected fresh key to survive the sweep")
	}
}

func TestTTLMap_NoTTL(t *testing.T) {
	m := newTTLMap(0)

	m.put("key", "val")
	age(m, "key", 100*365*24*time.Hour)
	m.lastSweep = time.Time{}
	m.put("other", "val")
	if v := m.get("key"); v != "val" {
		t.Fatalf("expected key to never expire without TTL, got %q", v)
	}
}
