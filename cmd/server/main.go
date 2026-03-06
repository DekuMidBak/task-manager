package main

import (
	"log"

	"github.com/DekuMidBak/task-manager/internal/handlers"
	"github.com/DekuMidBak/task-manager/internal/repository"
	"github.com/DekuMidBak/task-manager/internal/service"
	"github.com/DekuMidBak/task-manager/internal/casbin"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := repository.InitDb(
		"postgres",
		"password",
		"db",
		"taskmanager",
		5432)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	casbin.InitEnforcer()

	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.Default()

	r.POST("/tasks", taskHandler.CreateTask)
	r.GET("/tasks", taskHandler.GetTasks)
	r.GET("/tasks/:id", taskHandler.GetTaskById)
	r.PUT("/tasks/:id", taskHandler.UpdateTask)
	r.DELETE("/tasks/:id", taskHandler.DeleteTask)

	r.POST("/users", userHandler.CreateUser)
	r.GET("/users/:id", userHandler.GetUserByID)
	r.GET("/users", userHandler.GetAllUsers)
	r.PUT("/users/:id", userHandler.UpdateUser)
	r.DELETE("/users/:id", userHandler.DeleteUser)

	r.Run(":8080")
}
