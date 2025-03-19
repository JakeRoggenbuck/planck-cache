package plcache

import "sync"

const MAX_ITEMS = 10

type Node struct {
	Data string `json:"data"`
	Uses int    `json:"uses"`
}

type Cache struct {
	Data  map[string]Node
	Mutex sync.RWMutex
}

type CacheMetadata struct {
	Most_used_item int
	Max_items      int
	Current_items  int
}

func Make_cache() Cache {
	return Cache{Data: make(map[string]Node), Mutex: sync.RWMutex{}}
}

func Make_cache_meta() CacheMetadata {
	return CacheMetadata{Most_used_item: 0, Max_items: MAX_ITEMS, Current_items: 0}
}
