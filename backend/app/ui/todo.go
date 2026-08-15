package ui

import (
	"encoding/json"
	"net/http"

	"github.com/KEIDOROa/todoapp/backend/app/domain/object/todo"
	"github.com/KEIDOROa/todoapp/backend/app/usecase"
)

type CreateTodoRequest struct {
	Content string `json:"content"`
}

type CreateTodoResponse struct {
	ID        uint64 `json:"id"`
	Content   string `json:"content"`
	Completed bool   `json:"completed"`
	CreatedAt string `json:"created_at"`
}

func toCreateTodoResponse(t *todo.Todo) *CreateTodoResponse {
	return &CreateTodoResponse{
		ID:        t.ID(),
		Content:   t.Content(),
		Completed: t.Completed(),
		CreatedAt: t.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
	}
}

type Handler interface {
	CreateTodo(w http.ResponseWriter, r *http.Request)
}

type TodoHandler struct {
	todoUsecase usecase.TodoUsecase
}

func NewTodoHandler(todoUsecase usecase.TodoUsecase) Handler {
	return &TodoHandler{
		todoUsecase: todoUsecase,
	}
}

var _ Handler = (*TodoHandler)(nil)

func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	created, err := h.todoUsecase.Todo(r.Context(), req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := toCreateTodoResponse(created)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
