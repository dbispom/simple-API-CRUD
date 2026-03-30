package main

import (
	"../router"
)

func main() {
	r := controller.SetupRouter()

	r.Run()
}
