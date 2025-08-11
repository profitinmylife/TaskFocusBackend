package task

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{pool: pool}
}

func (r *pgRepository) Create(ctx context.Context, task *Task) error {
	query := `INSERT INTO tasks (title, description, created_at, updated_at) VALUES ($1, $2, EXTRACT(EPOCH FROM now())::bigint, EXTRACT(EPOCH FROM now())::bigint) RETURNING id`
	return r.pool.QueryRow(ctx, query, task.Title, task.Description).Scan(&task.ID)
}

func (r *pgRepository) GetByID(ctx context.Context, id int64) (*Task, error) {
	task := &Task{}
	query := `SELECT id, title, description, created_at, updated_at FROM tasks WHERE id=$1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *pgRepository) Update(ctx context.Context, task *Task) error {
	query := `UPDATE tasks SET title=$1, description=$2, updated_at=EXTRACT(EPOCH FROM now())::bigint WHERE id=$3`
	cmd, err := r.pool.Exec(ctx, query, task.Title, task.Description, task.ID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("task not found")
	}
	return nil
}

func (r *pgRepository) Delete(ctx context.Context, id int64) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("task not found")
	}
	return nil
}

func (r *pgRepository) List(ctx context.Context) ([]*Task, error) {
	query := `SELECT id, title, description, created_at, updated_at FROM tasks ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		task := &Task{}
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}
