package main

import (
	"github.com/gin-gonic/gin"
	"sync"
)

type Node struct {
	Data string `json:"data"`
	Uses int    `json:"uses"`
}

var (
	data          = make(map[string]Node)
	m             sync.RWMutex
	most_used     int
	max_items     = 10
	current_items = 0
)

func clean_cache() {
	var keys_to_remove []string

	for key, value := range data {
		if value.Uses < (most_used / 2) {
			keys_to_remove = append(keys_to_remove, key)
		}
	}

	// Only lock the data hashmap when we need to
	m.Lock()
	for k := range keys_to_remove {
		delete(data, keys_to_remove[k])
	}
	m.Unlock()
}

func add_use(key string) {
	m.Lock()
	a := data[key]
	a.Uses += 1
	m.Unlock()
}

func main() {
	router := gin.Default()

	router.GET("/set/:key/:value", func(c *gin.Context) {
		key := c.Param("key")
		value := c.Param("value")

		if current_items > max_items {
			clean_cache()
		}

		m.Lock()
		data[key] = Node{Data: value, Uses: 0}
		current_items += 1
		m.Unlock()

		c.JSON(200, gin.H{
			"message": "Value set successfully",
		})
	})

	router.GET("/get/:key", func(c *gin.Context) {
		key := c.Param("key")

		m.RLock()
		value, exists := data[key]
		m.RUnlock()

		go add_use(key)

		if !exists {
			c.JSON(404, gin.H{"error": "Key not found"})
			return
		}

		c.JSON(200, gin.H{"key": key, "value": value.Data})
	})

	router.Run()
}
