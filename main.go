package main

import (
	"micro/config"
	"micro/pkg/todo"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDB()
	defer db.Close()

	config.Migrate(db)

	todoRepo := todo.NewTodoRepository(db)
	todoService := todo.NewTodoService(todoRepo)
	todoHandler := todo.NewTodoHandler(todoService)

	r := gin.Default()
	todos := r.Group("/todos")
	{
		todos.POST("", todoHandler.CreateTodo)
		todos.PUT("/:id", todoHandler.UpdateTodo)
		todos.DELETE("/:id", todoHandler.DeleteTodo)
		todos.GET("", todoHandler.GetAllTodo)
	}

	r.Run(":8085")

}
