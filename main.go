package main

import (
	"container/list"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// CacheEntry represents an entry in the cache with a key, value, and TTL (Time to Live).
type CacheEntry struct {
	key   string
	value string
	ttl   time.Time
}

// LRUCache is a cache implementation that stores key-value pairs with expiration using an LRU (Least Recently Used) eviction strategy.
type LRUCache struct {
	maxItems int                      // Maximum number of items the cache can store.
	cache    map[string]*list.Element // A map to quickly look up cache items.
	lruList  *list.List               // A linked list to maintain the order of items by their usage.
	mu       sync.RWMutex             // Mutex for concurrent access to the cache.
}

// NewLRUCache creates a new LRUCache with the specified maximum number of items.
func NewLRUCache(maxItems int) *LRUCache {
	return &LRUCache{
		maxItems: maxItems,
		cache:    make(map[string]*list.Element),
		lruList:  list.New(),
	}
}

// Get retrieves the value associated with a key from the cache and a boolean indicating whether the key exists.
func (c *LRUCache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if element, exists := c.cache[key]; exists {
		entry := element.Value.(*CacheEntry)
		return entry.value, true
	}

	return "", false
}

// Set stores a key-value pair in the cache with the provided TTL (Time to Live).
func (c *LRUCache) Set(key, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if the cache is full and evict the least recently used item if necessary.
	if len(c.cache) >= c.maxItems {
		c.evict()
	}

	// Calculate the expiration time based on the TTL.
	expireTime := time.Now().Add(ttl)
	entry := &CacheEntry{key: key, value: value, ttl: expireTime}
	element := c.lruList.PushFront(entry)
	c.cache[key] = element
}

// evict removes the least recently used item from the cache.
func (c *LRUCache) evict() {
	if element := c.lruList.Back(); element != nil {
		entry := element.Value.(*CacheEntry)
		delete(c.cache, entry.key)
		c.lruList.Remove(element)
	}
}

func main() {
	// Create a new LRUCache with a maximum capacity of 1024 items.
	cache := NewLRUCache(1024)

	// Define API endpoints:

	// GET endpoint to retrieve a value associated with a key.
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key != "" {
			value, exists := cache.Get(key)
			if exists {
				// Respond with the key and its associated value.
				fmt.Fprintf(w, "Value for key %s: %s\n", key, value)
			} else {
				// Respond with an error if the key is not found.
				http.Error(w, "Key not found", http.StatusNotFound)
			}
		}
	})

	// SET endpoint to store a key-value pair with a TTL.
	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		ttl, _ := time.ParseDuration(r.URL.Query().Get("ttl"))

		if key != "" && value != "" {
			// Store the key-value pair in the cache.
			cache.Set(key, value, ttl)
			// Respond with a confirmation message.
			fmt.Fprintf(w, "Key %s set with value %s and TTL %s\n", key, value, ttl)
		}
	})

	// Start an HTTP server on port 8080 to handle incoming requests.
	http.ListenAndServe(":8080", nil)
}
