package main

import (
	"fmt"
	"log"
	"todolist/http"
	"todolist/todo"
)

func main() {
	log.Println("Starting ToDo service...")
	todoList := todo.NewList()
	httpHandlers := http.NewHttpHandlers(todoList)
	httpServer := http.NewHttpServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}
