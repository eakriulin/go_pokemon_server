package cache

import (
	"log"
	"sync"
	"time"
)

type entry struct {
	mu        sync.RWMutex
	value     any
	expiresAt time.Time
}

// note: For simplicity, cache eviction strategy is not implemented
// (e.g., removing expired entries, making sure memory limit is not exceeded, etc.)
type CacheService struct {
	mu    sync.RWMutex
	cache map[string]*entry
}

func NewCacheService() *CacheService {
	return &CacheService{cache: make(map[string]*entry)}
}

func (c *CacheService) Get(key string, supplier func() (any, error), ttl time.Duration) (any, error) {
	// Lock cache for read and get entry
	c.mu.RLock()
	e, ok := c.cache[key]
	c.mu.RUnlock()

	// Check if entry exists and not expired
	if ok {
		e.mu.RLock()
		if e.value != nil && time.Now().Before(e.expiresAt) {
			defer e.mu.RUnlock()
			log.Printf("Cache hit, key=%s", key)
			return e.value, nil
		}
		e.mu.RUnlock()
	}

	// Lock cache for write and ensure entry exists
	c.mu.Lock()
	e, ok = c.cache[key]
	if !ok {
		e = &entry{}
		c.cache[key] = e
	}
	c.mu.Unlock()

	// Lock entry for write
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check if entry is set by another goroutine
	if e.value != nil && time.Now().Before(e.expiresAt) {
		log.Printf("Cache hit, key=%s", key)
		return e.value, nil
	}

	log.Printf("Cache miss, key=%s", key)

	// Get value for entry
	value, err := supplier()
	if err != nil {
		return nil, err
	}

	// Set value for entry
	e.value = value
	e.expiresAt = time.Now().Add(ttl)

	return value, nil
}

func (c *CacheService) Set(key string, value any, ttl time.Duration) {
	// Lock cache for write and ensure entry exists
	c.mu.Lock()
	e, ok := c.cache[key]
	if !ok {
		e = &entry{}
		c.cache[key] = e
	}
	c.mu.Unlock()

	// Lock entry for write
	e.mu.Lock()
	defer e.mu.Unlock()

	// Set value for entry
	e.value = value
	e.expiresAt = time.Now().Add(ttl)
}

func (c *CacheService) GetSize() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.cache)
}
