package verify

import (
	"sync"
	"time"
)

type expiringValue[V any] struct {
	value     V
	expiresAt time.Time
}

type ttlCache[V any] struct {
	mu       sync.Mutex
	lifetime time.Duration
	entries  map[string]expiringValue[V]
}

func newTTLCache[V any](lifetime time.Duration) *ttlCache[V] {
	return &ttlCache[V]{lifetime: lifetime, entries: map[string]expiringValue[V]{}}
}

func (c *ttlCache[V]) get(key string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, found := c.entries[key]
	if !found || time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		var zero V
		return zero, false
	}
	return entry.value, true
}

func (c *ttlCache[V]) set(key string, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = expiringValue[V]{value, time.Now().Add(c.lifetime)}
}
