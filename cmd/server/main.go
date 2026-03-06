package main

import (
	"log"

	"github.com/DekuMidBak/task-manager/internal/handlers"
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

	taskRepo := repository.NewTaskRepository(db)
	taskHandler := handlers.NewTaskHandler(taskRepo)

	r := gin.Default()

	r.POST("/tasks", taskHandler.CreateTask)
	r.GET("/tasks", taskHandler.GetTasks)
	r.GET("/tasks/:id", taskHandler.GetTaskById)
	r.PUT("/tasks/:id", taskHandler.UpdateTask)
	r.DELETE("/tasks/:id", taskHandler.DeleteTask)

	r.Run(":8080")
}