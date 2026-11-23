package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache     map[string]cacheEntry
	cacheLock *sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		cache:     make(map[string]cacheEntry),
		cacheLock: &sync.RWMutex{},
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.cacheLock.Lock()
	defer c.cacheLock.Unlock()
	newCacheEntry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.cache[key] = newCacheEntry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	val, ok := c.cache[key]
	return val.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now(), interval)
	}
}

func (c *Cache) reap(timeNow time.Time, interval time.Duration) {
	c.cacheLock.Lock()
	defer c.cacheLock.Unlock()
	for k, v := range c.cache {
		if v.createdAt.Before(timeNow.Add(-interval)) {
			delete(c.cache, k)
		}
	}
}
