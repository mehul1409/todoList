package main

import (
	"todo-backend/config"
	"todo-backend/database"
	"todo-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()

	database.ConnectMongo()

	r := gin.Default()

	routes.RegisterRoutes(r)

	port := config.GetEnv("PORT", "8080")
	err := r.Run(":" + port)
	if err != nil {
		return
	}
}
