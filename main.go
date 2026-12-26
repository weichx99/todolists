package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"weichx/todolists/handler"
	"weichx/todolists/storage"
)

func main() {
	const (
		filename = "todos.json"
		address  = ":8080"
	)

	list, err := storage.Load(filename)
	if err != nil {
		log.Fatal("加载待办事项失败:", err)
	}

	gin.SetMode(gin.ReleaseMode)
	log.Printf("TodoList API正在监听 http://localhost%s", address)
	if err := handler.APIHandler(list, filename).Run(address); err != nil {
		log.Fatal(err)
	}
}
