// Package pokecache comment
package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	mutex   sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	c := Cache{entries: make(map[string]cacheEntry)}
	go c.reapLoop(interval)
	return &c
}

func (c *Cache) Add(key string, item []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	entry := cacheEntry{time.Now(), item}
	c.entries[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	item, exists := c.entries[key]
	if !exists {
		return nil, exists
	}
	return item.val, exists
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		time := <-ticker.C
		for key, entry := range c.entries {
			elapsed := time.Sub(entry.createdAt)
			if elapsed.Seconds() > interval.Seconds() {
				delete(c.entries, key)
			}
		}
	}
}
