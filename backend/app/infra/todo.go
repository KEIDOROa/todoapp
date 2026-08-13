package infra

import (
	"context"

	"github.com/KEIDOROa/todoapp/backend/app/domain/object/todo"
	"github.com/KEIDOROa/todoapp/backend/app/domain/repository"
)

type todoRepository struct {
	id    uint64
	todos map[uint64]*todo.Todo
}

func NewTodoRepository() repository.Todo {
	return &todoRepository{
		todos: make(map[uint64]*todo.Todo),
	}
}

func (r *todoRepository) Insert(ctx context.Context, t *todo.Todo) {
	r.id++
	t.SetID(r.id)
	r.todos[r.id] = t
}
