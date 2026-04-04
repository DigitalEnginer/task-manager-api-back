package main

import (
	"task-manage-back/config"
	"task-manage-back/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()

	r.POST("/boards", handlers.CreateBoard)
	r.GET("/boards", handlers.GetBoards)
	r.GET("/boards/:id", handlers.GetBoardByID)
	r.PUT("/boards/:id", handlers.UpdateBoard)
	r.DELETE("/boards/:id", handlers.DeleteBoard)

	r.POST("/tasks", handlers.CreateTask)
	r.GET("/tasks", handlers.GetTasks)
	r.GET("/tasks/:id", handlers.GetTaskByID)
	r.PUT("/tasks/:id", handlers.UpdateTask)
	r.DELETE("/tasks/:id", handlers.DeleteTask)

	// Запуск сервера
	r.Run(":8080")
}
