package repository

import (
	"context"

	"github.com/KEIDOROa/todoapp/backend/app/domain/object/todo"
)

type Todo interface {
	//todoを保存
	Insert(ctx context.Context, todo *todo.Todo)
}
