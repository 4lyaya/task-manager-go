package main

import (
	"log"
	"os"
	"task-manager/database"
	"task-manager/handlers"
	"task-manager/middleware"
	"task-manager/repository"
	"task-manager/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	database.Connect()

	r := gin.Default()

	r.POST("/login", handlers.Login)

	repo := repository.NewTaskRepository()
	service := services.NewTaskService(repo)
	handler := handlers.NewTaskHandler(service)

	auth := r.Group("/")
	auth.Use(middleware.Auth())
	{
		auth.GET("/tasks", handler.GetTasks)
		auth.POST("/tasks", handler.CreateTask)
		auth.PUT("/tasks/:id", handler.UpdateTask)
		auth.DELETE("/tasks/:id", handler.DeleteTask)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
