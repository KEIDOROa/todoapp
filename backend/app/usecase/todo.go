package usecase

import (
	"context"

	"github.com/KEIDOROa/todoapp/backend/app/domain/object/todo"
	"github.com/KEIDOROa/todoapp/backend/app/domain/repository"
)

type TodoUsecase interface {
	Todo(ctx context.Context, content string) (*todo.Todo, error)
}

var _ TodoUsecase = (*TodoUsecaseImpl)(nil)

type TodoUsecaseImpl struct {
	todoRepo repository.Todo
}

func NewTodoUsecase(
	todoRepo repository.Todo,
) *TodoUsecaseImpl {
	return &TodoUsecaseImpl{
		todoRepo: todoRepo,
	}
}

func (uc *TodoUsecaseImpl) Todo(ctx context.Context, content string) (*todo.Todo, error) {
	//contentからtodo作成
	todoDate, err := todo.NewTodo(content)
	if err != nil {
		return nil, err
	}
	//作成したtodoをrepoに渡す
	createdTodo, err := uc.todoRepo.Insert(ctx, todoDate)
	if err != nil {
		return nil, err
	}
	return createdTodo, nil

}
