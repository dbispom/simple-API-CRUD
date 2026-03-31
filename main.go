package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"project/controller"
	"project/repository"
	"project/router"
)

func newApp() *gin.Engine {
	repo := &repository.ProductRepositoryImpl{}
	controller.SetProductRepository(repo)
	return router.SetupRouter()
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Main: Panic recovered: %v", r)
			log.Println("Main: Application crashed, but recovered")
		}
	}()

	log.Println("Main: Starting application")

	r := newApp()
	log.Println("Main: Router setup complete, starting server")
	r.Run()
}
