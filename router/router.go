package router

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"project/auth"
	"project/controller"
)

type requestLimiter struct {
	mutex     sync.Mutex
	windowSec int64
	count     int
}

func newRequestLimiter() *requestLimiter {
	return &requestLimiter{}
}

func (rl *requestLimiter) allow() bool {
	rh := time.Now().Unix()
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	if rl.windowSec != rh {
		rl.windowSec = rh
		rl.count = 0
	}

	if rl.count >= 5 {
		return false
	}

	rl.count++
	return true
}

func rateLimitMiddleware(limiter *requestLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !limiter.allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func SetupRouter() *gin.Engine {
	log.Println("Router: Setting up routes")
	r := gin.Default()
	limiter := newRequestLimiter()
	r.Use(rateLimitMiddleware(limiter))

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

	r.GET("/ping", func(c *gin.Context) {
		log.Println("Router: Handling GET /ping")
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/login", auth.LoginHandler)

	// Product routes require a valid JWT token.
	log.Println("Router: Registering protected product routes")
	productGroup := r.Group("/", auth.JWTAuthMiddleware())
	productGroup.GET("products", controller.GetProducts)
	productGroup.GET("products/:id", controller.GetProduct)
	productGroup.POST("products", controller.CreateProduct)
	productGroup.PUT("products/:id", controller.UpdateProduct)
	productGroup.DELETE("products/:id", controller.DeleteProduct)

	log.Println("Router: Route setup complete")
	return r
}
