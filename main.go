package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	initCache()

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.File("index.html")
	})
	r.GET("/merge", handleMerge)

	log.Println("sub-merge server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
