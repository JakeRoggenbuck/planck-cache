package main

import (
	"github.com/gin-gonic/gin"
	"planckcache/plcache"
)

var CACHE plcache.Cache = plcache.Make_cache()
var CACHE_META plcache.CacheMetadata = plcache.Make_cache_meta()

func clean_cache() {
	var keys_to_remove []string

	for key, value := range CACHE.Data {
		if value.Uses < (CACHE_META.Most_used_item / 2) {
			keys_to_remove = append(keys_to_remove, key)
		}
	}

	// Only lock the data hashmap when we need to
	CACHE.Mutex.Lock()
	for k := range keys_to_remove {
		delete(CACHE.Data, keys_to_remove[k])
	}
	CACHE.Mutex.Unlock()
}

func add_use(key string) {
	CACHE.Mutex.Lock()
	a := CACHE.Data[key]
	a.Uses += 1
	CACHE.Mutex.Unlock()
}

func main() {
	router := gin.Default()

	router.GET("/set/:key/:value", func(c *gin.Context) {
		key := c.Param("key")
		value := c.Param("value")

		if CACHE_META.Current_items > CACHE_META.Max_items {
			clean_cache()
		}

		CACHE.Mutex.Lock()
		CACHE.Data[key] = plcache.Node{Data: value, Uses: 0}
		CACHE_META.Current_items += 1
		CACHE.Mutex.Unlock()

		c.JSON(200, gin.H{
			"message": "Value set successfully",
		})
	})

	router.GET("/get/:key", func(c *gin.Context) {
		key := c.Param("key")

		CACHE.Mutex.RLock()
		value, exists := CACHE.Data[key]
		CACHE.Mutex.RUnlock()

		go add_use(key)

		if !exists {
			c.JSON(404, gin.H{"error": "Key not found"})
			return
		}

		c.JSON(200, gin.H{"key": key, "value": value.Data})
	})

	router.Run()
}
