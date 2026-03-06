package service

import (
	"context"
	"errors"

	"github.com/DekuMidBak/task-manager/internal/models"
	"github.com/DekuMidBak/task-manager/internal/repository"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(ctx context.Context, task *models.Tasks) error {
	if task.Title == "" {
		return errors.New("title cannot be empty")
	}

	return s.repo.Create(ctx, task)
}

func (s *TaskService) GetAllTasks(ctx context.Context) ([]*models.Tasks, error) {
	return s.repo.GetAll(ctx)
}

func (s *TaskService) GetTaskByID(ctx context.Context, id int) (*models.Tasks, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return s.repo.GetById(ctx, id)
}

func (s *TaskService) UpdateTask(ctx context.Context, task *models.Tasks) (*models.Tasks, error) {
	if task.Title == "" {
		return nil, errors.New("title cannot be empty")
	}
	return s.repo.Update(ctx, task)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return s.repo.Delete(ctx, id)
}
