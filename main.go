package main

import (
	"log"

	"project/router"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Main: Panic recovered: %v", r)
			log.Println("Main: Application crashed, but recovered")
		}
	}()

	log.Println("Main: Starting application")
	r := router.SetupRouter()
	log.Println("Main: Router setup complete, starting server")
	r.Run()
}
