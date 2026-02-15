package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheEntries map[string]CacheEntry
	mu           sync.Mutex
	interval     time.Duration
}

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(timeInterval time.Duration) *Cache {

	newCache := &Cache{
		cacheEntries: make(map[string]CacheEntry),
		interval:     timeInterval,
	}

	go newCache.reapLoop()
	return newCache

}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheEntries[key] = CacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value, exists := c.cacheEntries[key]; !exists {
		return nil, false
	} else {
		return value.val, true
	}
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		for key, value := range c.cacheEntries {
			if time.Since(value.createdAt) > c.interval {
				delete(c.cacheEntries, key)
			}
		}
		c.mu.Unlock()
	}
}

// need to understand
// have goroutine that infinitely loops ReapLoop
