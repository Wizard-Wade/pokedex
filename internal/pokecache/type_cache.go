package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	cacheEntry map[string]cacheEntry
	mu         sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	data      []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		cacheEntry: make(map[string]cacheEntry),
		mu:         sync.Mutex{},
	}

	cache.reapLoop(interval)
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	entry := cacheEntry{
		createdAt: time.Now(),
		data:      val,
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cacheEntry[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, found := c.cacheEntry[key]
	if !found {
		fmt.Printf("Could not find %s\nPokedex > ", key)
		return nil, false
	}

	fmt.Print("Found Data in Cache\nPokedex > ")
	return value.data, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	fmt.Print("Starting reapLoop \n")
	go func() {
		for range ticker.C {
			fmt.Print("Running ReapLoop \nPokedex > ")
			c.mu.Lock()

			now := time.Now()
			for key, entry := range c.cacheEntry {
				if now.Sub(entry.createdAt) > interval {
					delete(c.cacheEntry, key)
					fmt.Printf("Deleting %s \nPokedex > ", key)
				}
			}
			c.mu.Unlock()
		}
	}()
}
