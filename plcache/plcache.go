package plcache

import "sync"

const MAX_ITEMS = 10

type Node struct {
	Data string `json:"data"`
	Uses int    `json:"uses"`
}

type CacheMetadata struct {
	Most_used_item int
	Max_items      int
	Current_items  int
}

type CleanupAlgo interface {
	Clean_cache(c *Cache)
}

type LRUAlgo struct{}

func (a *LRUAlgo) Clean_cache(c *Cache) {
	// TODO: Implement LRU
}

type CustomAlgo struct{}

func (a *CustomAlgo) Clean_cache(c *Cache) {
	var keys_to_remove []string

	for key, value := range c.Data {
		if value.Uses < (c.Meta.Most_used_item / 2) {
			keys_to_remove = append(keys_to_remove, key)
		}
	}

	// Only lock the data hashmap when we need to
	c.Mutex.Lock()
	for k := range keys_to_remove {
		delete(c.Data, keys_to_remove[k])
	}
	c.Mutex.Unlock()
}

type Cache struct {
	Data  map[string]Node
	Mutex sync.RWMutex
	Meta  CacheMetadata
	Algo  CleanupAlgo
}

func Make_cache() Cache {
	return Cache{Data: make(map[string]Node), Mutex: sync.RWMutex{}, Meta: Make_cache_meta()}
}

func Make_cache_meta() CacheMetadata {
	return CacheMetadata{Most_used_item: 0, Max_items: MAX_ITEMS, Current_items: 0}
}

func (c *Cache) Clean_cache() {
	c.Algo.Clean_cache(c)
}

func (c *Cache) Add_use(key string) {
	c.Mutex.Lock()
	a := c.Data[key]
	a.Uses += 1
	c.Mutex.Unlock()
}
