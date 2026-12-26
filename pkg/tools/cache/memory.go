package cache

import (
	"sync"
	"time"
)

type MemoryCache struct {
	data  map[string]interface{}
	exp   map[string]time.Time
	mutex sync.RWMutex
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once
}

func NewMemoryCache() *MemoryCache {
	cache := &MemoryCache{
		data: make(map[string]interface{}),
		exp:  make(map[string]time.Time),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go cache.cleanExpired()
	return cache
}

func (c *MemoryCache) Set(key string, value interface{}, expiration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data[key] = value
	if expiration > 0 {
		c.exp[key] = time.Now().Add(expiration)
	} else {
		delete(c.exp, key)
	}
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	val, ok := c.data[key]
	exp, hasExpiration := c.exp[key]
	if !ok {
		c.mutex.RUnlock()
		return nil, false
	}
	if !hasExpiration || exp.After(time.Now()) {
		c.mutex.RUnlock()
		return val, true
	}
	c.mutex.RUnlock()

	c.mutex.Lock()
	defer c.mutex.Unlock()
	val, ok = c.data[key]
	exp, hasExpiration = c.exp[key]
	if !ok {
		return nil, false
	}
	if !hasExpiration || exp.After(time.Now()) {
		return val, true
	}
	delete(c.data, key)
	delete(c.exp, key)
	return nil, false
}

// Close stops the cache cleanup goroutine.
func (c *MemoryCache) Close() {
	c.once.Do(func() { close(c.stop) })
	<-c.done
}

func (c *MemoryCache) cleanExpired() {
	defer close(c.done)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			c.mutex.Lock()
			for k, exp := range c.exp {
				if exp.Before(now) {
					delete(c.data, k)
					delete(c.exp, k)
				}
			}
			c.mutex.Unlock()
		case <-c.stop:
			return
		}
	}
}
