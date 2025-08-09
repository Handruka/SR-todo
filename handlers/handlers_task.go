package handlers

import (
	"SR-todo/models"
	repo "SR-todo/repository"
	"SR-todo/service"
	"context"
	"errors"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(s *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: s,
	}
}

func (h *TaskHandler) GetAllTasks(c *fiber.Ctx) error {
	ctx := context.Background()

	tasks, err := h.service.GetAllTasks(ctx)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Не удалось получить задачи",
		})
	}

	return c.Status(fiber.StatusOK).JSON(tasks)

}

func (h *TaskHandler) GetTaskById(c *fiber.Ctx) error {
	ctx := context.Background()

	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		log.Printf("GetTaskById strconv.Atoi error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Укажите id задачи",
		})
	}

	task, err := h.service.GetTaskById(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrTaskNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Задача не найдена",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Не удалось получить задачу",
		})
	}
	return c.Status(fiber.StatusOK).JSON(task)

}

func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {

	ctx := context.Background()

	var task models.Task

	err := c.BodyParser(&task)
	if err != nil {
		log.Printf("CreateTask in BodyParser error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	err = h.service.CreateTask(ctx, task)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Не удалось создать задачу",
		})
	}
	return c.SendStatus(fiber.StatusCreated)

}

func (h *TaskHandler) UpdateTaskById(c *fiber.Ctx) error {
	ctx := context.Background()

	var task models.Task

	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		log.Printf("UpdateTaskById strconv.Atoi error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Укажите id задачи",
		})
	}

	err = c.BodyParser(&task)
	if err != nil {
		log.Printf("UpdateTaskById in BodyParser error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	task.Id = id

	err = h.service.UpdateTaskById(ctx, task)
	if errors.Is(err, repo.ErrTaskNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Задача не найдена",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Не удалось обновить задачу",
		})
	}

	return c.SendStatus(fiber.StatusOK)

}

func (h *TaskHandler) DeleteTaskById(c *fiber.Ctx) error {
	ctx := context.Background()

	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		log.Printf("DeleteTaskById strconv.Atoi error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Укажите id задачи",
		})
	}

	err = h.service.DeleteTaskById(ctx, id)
	if errors.Is(err, repo.ErrTaskNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Задача не найдена",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Не удалось удалить задачу",
		})
	}

	return c.SendStatus(fiber.StatusOK)
}
