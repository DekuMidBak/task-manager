package repository

import (
	"context"
	"errors"

	"github.com/DekuMidBak/task-manager/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *models.Tasks) error {
	query := `INSERT INTO tasks (title, user_id) VALUES ($1, $2) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, task.Title, task.UserId).Scan(&task.Id, &task.CreatedAt)
	return err
}

func (r *TaskRepository) GetAll(ctx context.Context) ([]*models.Tasks, error) {
	query := `SELECT id, title, user_id, created_at FROM tasks`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*models.Tasks
	for rows.Next() {
		var t models.Tasks
		if err := rows.Scan(&t.Id, &t.Title, &t.UserId, &t.CreatedAt); err != nil {
			return nil, err
		}

		tasks = append(tasks, &t)
	}

	if len(tasks) == 0 {
		return nil, errors.New("no tasks found")
	}

	return tasks, nil
}

func (r *TaskRepository) GetById(ctx context.Context, id int) (*models.Tasks, error) {
	query := `SELECT id, title, user_id, created_at FROM tasks WHERE id=$1`

	task := &models.Tasks{}

	err := r.db.QueryRow(ctx, query, id).Scan(&task.Id, &task.Title, &task.UserId, &task.CreatedAt)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM tasks WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id)

	return err
}

func (r *TaskRepository) Update(ctx context.Context, task *models.Tasks) (*models.Tasks, error) {
	query := `UPDATE tasks SET title=$1 WHERE id=$2 RETURNING id, title, user_id, created_at`

	updatedTask := &models.Tasks{}
	err := r.db.QueryRow(ctx, query, task.Title, task.Id).Scan(&updatedTask.Id, &updatedTask.Title, &updatedTask.UserId, &updatedTask.CreatedAt)
	if err != nil {
		return nil, err
	}
	return updatedTask, nil
}