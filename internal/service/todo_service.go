package service

import (
	"fiber-2/internal/model"
	"fiber-2/internal/repository"

	"github.com/gofiber/fiber/v2"
)

type TodoService interface {
	Create(ctx *fiber.Ctx, input *model.TodoModel) (*model.TodoModel, error)
	GetByID(ctx *fiber.Ctx, id int) (*model.TodoModel, error)
	GetAll(ctx *fiber.Ctx) ([]*model.TodoModel, error)
	Update(ctx *fiber.Ctx, input *model.TodoModel) (*model.TodoModel, error)
	Delete(ctx *fiber.Ctx, id int) error
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) Create(ctx *fiber.Ctx, input *model.TodoModel) (*model.TodoModel, error) {
	if input.Title == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "title is required")
	}

	return s.repo.CreateTodo(ctx, input)
}

func (s *todoService) GetByID(ctx *fiber.Ctx, id int) (*model.TodoModel, error) {
	return s.repo.GetTodo(ctx, id)
}

func (s *todoService) GetAll(ctx *fiber.Ctx) ([]*model.TodoModel, error) {
	return s.repo.GetTodos(ctx)
}

func (s *todoService) Update(ctx *fiber.Ctx, input *model.TodoModel) (*model.TodoModel, error) {
	if input.ID == 0 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "id is required")
	}

	return s.repo.UpdateTodo(ctx, input)
}

func (s *todoService) Delete(ctx *fiber.Ctx, id int) error {
	return s.repo.DeleteTodo(ctx, id)
}
