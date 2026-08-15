package main

import (
	"log"
	"net/http"

	"github.com/KEIDOROa/todoapp/backend/app/infra"
	"github.com/KEIDOROa/todoapp/backend/app/ui"
	"github.com/KEIDOROa/todoapp/backend/app/usecase"
)

func main() {
	todoRepo := infra.NewTodoRepository()
	todoUsecase := usecase.NewTodoUsecase(todoRepo)
	todoHandler := ui.NewTodoHandler(todoUsecase)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", todoHandler.CreateTodo)

	log.Println("listening on :8081")
	if err := http.ListenAndServe(":8081", mux); err != nil {
		log.Fatal(err)
	}
}
