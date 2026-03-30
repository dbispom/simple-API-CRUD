package main

import (
	"controller"
)

func main() {
	r := controller.SetupRouter()

	r.Run()
}
