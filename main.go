package main

import (
	"github.com/gin-gonic/gin"
	"planckcache/plcache"
)

var CACHE plcache.Cache = plcache.Make_cache()

func main() {
	router := gin.Default()

	router.GET("/set/:key/:value", func(c *gin.Context) {
		key := c.Param("key")
		value := c.Param("value")

		if CACHE.Meta.Current_items > CACHE.Meta.Max_items {
			CACHE.Clean_cache()
		}

		CACHE.Mutex.Lock()
		CACHE.Data[key] = plcache.Node{Data: value, Uses: 0}
		CACHE.Meta.Current_items += 1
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

		go CACHE.Add_use(key)

		if !exists {
			c.JSON(404, gin.H{"error": "Key not found"})
			return
		}

		c.JSON(200, gin.H{"key": key, "value": value.Data})
	})

	router.Run()
}
