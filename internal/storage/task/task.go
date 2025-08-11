package task

import "context"

type Task struct {
	ID          int64
	Title       string
	Description string
	CreatedAt   int64
	UpdatedAt   int64
}

type Repository interface {
	Create(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id int64) (*Task, error)
	Update(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]*Task, error)
}
