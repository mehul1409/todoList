package routes

import (
	"todo-backend/controllers"
	"todo-backend/middlewares"

	"github.com/gin-gonic/gin"
)

func TodoRoutes(r *gin.Engine) {
	todos := r.Group("/api/todos")
	todos.Use(middlewares.JWTAuthMiddleware())

	{
		todos.POST("", controllers.CreateTodo)
		todos.GET("", controllers.GetTodos)
		todos.GET("/:id", controllers.GetTodoByID)
		todos.PUT("/:id", controllers.UpdateTodo)
		todos.DELETE("/:id", controllers.DeleteTodo)
	}
}
