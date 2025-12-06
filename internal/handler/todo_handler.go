package handler

import (
	"fiber-2/internal/model"
	"fiber-2/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	svc service.TodoService
}

func NewTodoHandler(svc service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

func (h *TodoHandler) GetAll(c *fiber.Ctx) error {
	todos, err := h.svc.GetAll(c)
	if err != nil {
		return err
	}

	return c.JSON(todos)
}

func (h *TodoHandler) GetOne(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	todo, err := h.svc.GetByID(c, id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "todo not found")
	}

	return c.JSON(todo)
}

func (s *TodoHandler) Create(ctx *fiber.Ctx) error {
	var body model.TodoModel
	if err := ctx.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	todo, err := s.svc.Create(ctx, &body)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return ctx.Status(fiber.StatusCreated).JSON(todo)
}

func (h *TodoHandler) Update(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	var body model.TodoModel
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}

	body.ID = uint(id)

	todo, err := h.svc.Update(c, &body)
	if err != nil {
		return err
	}

	return c.JSON(todo)
}

func (h *TodoHandler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	err := h.svc.Delete(c, id)
	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
