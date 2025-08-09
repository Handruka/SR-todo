package main

import (
	database "SR-todo/db"
	"SR-todo/handlers"
	repo "SR-todo/repository"
	"SR-todo/routes"
	"SR-todo/service"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	dbpool, err := database.Connect()
	if err != nil {
		log.Fatalf("Ошибка подключения к базе: %v", err)
	}
	defer dbpool.Close()

	app := fiber.New()

	taskRepo := repo.NewTaskRepository(dbpool)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskService)

	routes.RegisterTaskRoutes(app, taskHandler)

	log.Fatal(app.Listen(":3000"))
}
