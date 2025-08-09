package routes

import (
	"SR-todo/handlers"

	"github.com/gofiber/fiber/v2"
)

func RegisterTaskRoutes(app *fiber.App, taskHandler *handlers.TaskHandler) {

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Добро пожаловать в SR-todo API. Используйте /tasks чтобы получить список всех задач.")
	})

	taskRoutes := app.Group("/tasks")

	taskRoutes.Get("/", taskHandler.GetAllTasks)
	taskRoutes.Get("/:id", taskHandler.GetTaskById)
	taskRoutes.Post("/", taskHandler.CreateTask)
	taskRoutes.Put("/:id", taskHandler.UpdateTaskById)
	taskRoutes.Delete("/:id", taskHandler.DeleteTaskById)
}
