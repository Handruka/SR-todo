package repo

import (
	"SR-todo/models"
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	getAll          = "SELECT id, title, description, status, created_at, updated_at FROM tasks"
	getId           = "SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id = $1"
	createTaskQuery = "INSERT INTO tasks (title, description, status) VALUES ($1, $2, $3)"
	updateTaskQuery = "UPDATE tasks SET title = $1, description = $2, status = $3, updated_at = now() WHERE id = $4"
	deleteTaskQuery = "DELETE FROM tasks WHERE id = $1"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		db: pool,
	}
}

func (r *TaskRepository) GetAllTasks(ctx context.Context) ([]models.Task, error) {

	var tasks []models.Task

	rows, err := r.db.Query(ctx, getAll)

	if err != nil {
		log.Printf("GetAllTasks Query error: %v", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task

		err = rows.Scan(&task.Id, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)

		if err != nil {
			log.Printf("GetAllTasks rows.Scan error: %v", err)
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		log.Printf("GetAllTasks rows.Next error: %v", err)
		return nil, err
	}

	log.Printf("Get all tasks")

	return tasks, nil
}

func (r *TaskRepository) GetTaskById(ctx context.Context, id int) (models.Task, error) {

	var task models.Task

	row := r.db.QueryRow(ctx, getId, id)

	err := row.Scan(&task.Id, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("Task with id %d not found", id)
			return task, ErrTaskNotFound
		}
		log.Printf("GetTaskById row.Scan error: %v", err)
		return task, err

	}

	log.Printf("Get task with id: %d", task.Id)

	return task, nil
}

func (r *TaskRepository) CreateTask(ctx context.Context, task models.Task) error {

	_, err := r.db.Exec(ctx, createTaskQuery,
		task.Title,
		task.Description,
		task.Status,
	)
	if err != nil {
		log.Printf("CreateTask Exec error: %v", err)
		return err
	}
	log.Printf("Create task")
	return nil
}

func (r *TaskRepository) UpdateTaskById(ctx context.Context, task models.Task) error {

	updateTag, err := r.db.Exec(ctx, updateTaskQuery,
		task.Title,
		task.Description,
		task.Status,
		task.Id)

	if err != nil {
		log.Printf("UpdateTaskById Exec error: %v", err)
		return err
	}

	if updateTag.RowsAffected() == 0 {
		log.Printf("UpdateTaskById RowsAffected=0, error: %v", ErrTaskNotFound)
		return ErrTaskNotFound
	}

	return nil
}

func (r *TaskRepository) DeleteTaskById(ctx context.Context, id int) error {

	deleteTag, err := r.db.Exec(ctx, deleteTaskQuery, id)

	if err != nil {
		log.Printf("DeleteTaskById Exec error: %v", err)
		return err
	}

	if deleteTag.RowsAffected() == 0 {
		log.Printf("DeleteTaskById RowsAffected=0, error: %v", ErrTaskNotFound)
		return ErrTaskNotFound
	}

	log.Printf("Delete task with id: %d", id)
	return nil

}
