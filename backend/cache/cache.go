package cache

import (
	"sync"
	"time"

	"github.com/ThanadolU/simple-multi-language-linter/models"
)

type Item struct {
	value      []models.Issue
	expiration int64
}

type Cache struct {
	mu         sync.RWMutex
	data       map[string]Item
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]Item),
	}
}

func (c *Cache) Get(key string) ([]models.Issue, bool) {
    c.mu.RLock()
    item, found := c.data[key]
    c.mu.RUnlock()

    if !found {
        return nil, false
    }
    if time.Now().UnixNano() > item.expiration {
        c.Delete(key)      // takes write lock, but read lock is already released
        return nil, false
    }
    return item.value, true
}

func (c *Cache) Set(key string, value []models.Issue, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = Item{
		value:      value,
		expiration: time.Now().Add(ttl).UnixNano(),
	}
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
}

var LintCache = NewCache()