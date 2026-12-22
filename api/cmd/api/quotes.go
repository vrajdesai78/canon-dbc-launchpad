package main

import (
	"sync"
	"time"

	"github.com/vrajdesai78/canon/api/internal/launch"
)

type quoteCache struct {
	mu      sync.Mutex
	entries map[string]cachedTrade
}

func (c *quoteCache) reserve(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]cachedTrade{}
	}
	now := time.Now()
	for k, v := range c.entries {
		if !v.expires.IsZero() && !now.Before(v.expires) {
			delete(c.entries, k)
		}
	}
	if _, exists := c.entries[id]; exists || len(c.entries) >= 1024 {
		return false
	}
	c.entries[id] = cachedTrade{}
	return true
}

func (c *quoteCache) release(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries[id].expires.IsZero() {
		delete(c.entries, id)
	}
}

func (c *quoteCache) complete(id string, trade launch.Prepared, expires time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[id] = cachedTrade{trade, expires}
}

func (c *quoteCache) get(id string) (cachedTrade, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.entries[id]
	return v, time.Now().Before(v.expires)
}
