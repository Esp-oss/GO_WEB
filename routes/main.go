package main

import (
	"net/http"
	"GOWEB/controller"
)

func main() {
	controller.RegisterRoutes()

	http.ListenAndServe("localhost:8080", nil)
}