package main

import (
	"net/http"
	"GOWEB/controller"
	"log"
)

func main() {
	controller.RegisterRoutes()

	log.Println("HTTPS服务器启动在 https://localhost:8080")
	log.Fatal(http.ListenAndServeTLS("localhost:8080", "cert.pem", "key.pem", nil))
}