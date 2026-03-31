package router

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"project/controller"
)

func SetupRouter() *gin.Engine {
	log.Println("Router: Setting up routes")
	r := gin.Default()

	// Add custom recovery middleware
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			log.Printf("Router: Panic recovered: %s", err)
		} else {
			log.Printf("Router: Panic recovered: %v", recovered)
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
	}))

	r.GET("/", func(c *gin.Context) {
		log.Println("Router: Handling GET /")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from GO!",
		})
	})

	r.GET("/ping", func(c *gin.Context) {
		log.Println("Router: Handling GET /ping")
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Product routes
	log.Println("Router: Registering product routes")
	r.GET("/products", controller.GetProducts)
	r.GET("/products/:id", controller.GetProduct)
	r.POST("/products", controller.CreateProduct)
	r.PUT("/products/:id", controller.UpdateProduct)
	r.DELETE("/products/:id", controller.DeleteProduct)

	log.Println("Router: Route setup complete")
	return r
}