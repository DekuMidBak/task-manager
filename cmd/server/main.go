package main

import (
	"log"

	"github.com/DekuMidBak/task-manager/internal/repository"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := repository.InitDb(
		"postgres",
		"postgres",
		"localhost",
		"task_manager",
		5433)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
	    })
	})

	r.Run(":8080")
}