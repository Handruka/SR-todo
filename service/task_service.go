package service

import (
	"SR-todo/models"
	repo "SR-todo/repository"
	"context"
)

type TaskService struct {
	repo *repo.TaskRepository
}

func NewTaskService(r *repo.TaskRepository) *TaskService {
	return &TaskService{
		repo: r,
	}
}

func (r *TaskService) GetAllTasks(ctx context.Context) ([]models.Task, error) {
	return r.repo.GetAllTasks(ctx)
}

func (r *TaskService) GetTaskById(ctx context.Context, id int) (models.Task, error) {
	return r.repo.GetTaskById(ctx, id)
}

func (r *TaskService) CreateTask(ctx context.Context, task models.Task) error {
	if task.Status == "" {
		task.Status = "new"
	}
	return r.repo.CreateTask(ctx, task)
}

func (r *TaskService) UpdateTaskById(ctx context.Context, task models.Task) error {
	return r.repo.UpdateTaskById(ctx, task)
}

func (r *TaskService) DeleteTaskById(ctx context.Context, id int) error {
	return r.repo.DeleteTaskById(ctx, id)
}
