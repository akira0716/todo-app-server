package main

import (
	"todo-app-server/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// デフォルトの設定を適用（すべてのオリジンを許可）
	router.Use(cors.Default())

	// Serve static files and HTML templates
	router.StaticFile("/favicon.ico", "./static/favicon.ico")
	router.LoadHTMLGlob("templates/*")

	// HTML Routes
	router.GET("/", controllers.GetIndexHandler)
	router.GET("/frontend-doc", controllers.GetFrontendDocHandler)
	router.GET("/backend-doc", controllers.GetBackendDocHandler)
	router.GET("/test", controllers.GetTestHandler)

	// API Routes
	router.GET("/api/todos", controllers.GetTodosHandler)
	router.POST("/api/todos", controllers.CreateTodoHandler)
	router.PUT("/api/todos/:id", controllers.UpdateTodoHandler)
	router.DELETE("/api/todos/:id", controllers.DeleteTodoHandler)

	router.Run(":8080")
}
