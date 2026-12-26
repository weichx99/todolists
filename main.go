package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"weichx/todolists/handler"
	"weichx/todolists/storage"
)

func main() {
	const (
		filename = "/data/todos.json"
		address  = ":8080"
	)

	list, err := storage.Load(filename)
	if err != nil {
		log.Fatal("Failed to load todo items:", err)
	}

	gin.SetMode(gin.ReleaseMode)
	log.Printf("TodoList API is listening at http://localhost%s", address)
	if err := handler.APIHandler(list, filename).Run(address); err != nil {
		log.Fatal(err)
	}
}
