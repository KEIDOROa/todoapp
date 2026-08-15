package todo

import (
	"errors"
	"time"
)

type Todo struct {
	id        uint64
	content   string
	completed bool
	createdAt time.Time
}

// Repositoryから取得したデータをTodoとして再構築する
func ReconstructTodo(id uint64, content string, completed bool, createdAt time.Time) (*Todo, error) {
	todo := &Todo{}
	if err := todo.SetID(id); err != nil {
		return nil, err
	}
	if err := todo.SetContent(content); err != nil {
		return nil, err
	}
	todo.SetCompleted(completed)
	if err := todo.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}
	return todo, nil
}

// todoを新規作成
func NewTodo(content string) (*Todo, error) {
	todo := &Todo{}
	if err := todo.SetContent(content); err != nil {
		return nil, err
	}
	return todo, nil
}

func (t *Todo) SetID(id uint64) error {
	if id < 1 {
		return errors.New("id must be more than 0")
	}
	t.id = id
	return nil
}

func (t *Todo) SetContent(content string) error {
	if len(content) < 1 {
		return errors.New("cotent must be more than 0")
	}
	t.content = content
	return nil
}

func (t *Todo) SetCompleted(completed bool) {
	t.completed = completed
}

func (t *Todo) SetCreatedAt(createdAt time.Time) error {
	// createdAtは未来の日付でないこと
	if createdAt.After(time.Now()) {
		return errors.New("createdAt must not be in the future")
	}
	// createdAtのタイムゾーンはJSTであること
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	jstCreatedAt := createdAt.In(jst)
	if !createdAt.Equal(jstCreatedAt) {
		return errors.New("createdAt must be in JST")
	}
	t.createdAt = createdAt
	return nil
}

func (t *Todo) ID() uint64 {
	return t.id
}

func (t *Todo) Content() string {
	return t.content
}

func (t *Todo) Completed() bool {
	return t.completed
}

func (t *Todo) CreatedAt() time.Time {
	return t.createdAt
}
