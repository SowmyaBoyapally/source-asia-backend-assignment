package routes

import (
	"backend-assignment/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	// Part 1
	r.POST("/request", handlers.HandleRequest)
	r.GET("/stats", handlers.GetStats)

	// Part 2
	r.POST("/products", handlers.CreateProduct)
	r.GET("/products", handlers.ListProducts)
	r.GET("/products/:id", handlers.GetProduct)
	r.POST("/products/:id/media", handlers.AddMedia)
}