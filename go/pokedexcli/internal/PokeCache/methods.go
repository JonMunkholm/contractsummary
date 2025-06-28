package cache

import (
	"sync"
	"time"
)


func (c *Cache) Add(key string, val []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()


	c.entry[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}

	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if entry, ok := c.entry[key]; ok {
		return entry.val, true
	}

	return nil, false
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		for key,ent := range c.entry{
			expirationTime := ent.createdAt.Add(c.interval)
			if time.Now().After(expirationTime) {
				delete(c.entry, key)
			}
		}
		c.mu.Unlock()

	}
}


func NewCache(interval time.Duration) *Cache{
	newCache := &Cache{
		entry: make(map[string]cacheEntry),
		mu: &sync.RWMutex{},
		interval: interval,
	}

	go newCache.reapLoop()


	return newCache
}
