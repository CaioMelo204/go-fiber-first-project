package main

import (
	"fiber-2/internal/handler"
	"fiber-2/internal/infra"
	"fiber-2/internal/repository"
	"fiber-2/internal/service"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	db := infra.NewSQLiteConnection()

	repo := repository.NewTodoRepository(db)
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	app.Post("/todos", h.Create)
	app.Get("/todos", h.GetAll)
	app.Get("/todos/:id", h.GetOne)
	app.Put("/todos/:id", h.Update)
	app.Delete("/todos/:id", h.Delete)

	err := app.Listen(":3000")
	if err != nil {
		log.Fatalf("error on Listen")
	}
}
