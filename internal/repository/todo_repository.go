package repository

import (
	"fiber-2/internal/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TodoRepository interface {
	CreateTodo(ctx *fiber.Ctx, todo *model.TodoModel) (*model.TodoModel, error)
	GetTodo(ctx *fiber.Ctx, todoId int) (*model.TodoModel, error)
	GetTodos(ctx *fiber.Ctx) ([]*model.TodoModel, error)
	UpdateTodo(ctx *fiber.Ctx, update *model.TodoModel) (*model.TodoModel, error)
	DeleteTodo(ctx *fiber.Ctx, todoId int) error
}

type todoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) TodoRepository {
	return &todoRepository{
		db: db,
	}
}

func (r *todoRepository) CreateTodo(ctx *fiber.Ctx, todo *model.TodoModel) (*model.TodoModel, error) {
	if err := r.db.WithContext(ctx.Context()).Create(todo).Error; err != nil {
		return nil, err
	}
	return todo, nil
}

func (r *todoRepository) GetTodo(ctx *fiber.Ctx, todoId int) (*model.TodoModel, error) {
	var todo model.TodoModel

	err := r.db.WithContext(ctx.Context()).First(&todo, todoId).Error
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *todoRepository) GetTodos(ctx *fiber.Ctx) ([]*model.TodoModel, error) {
	var todos []*model.TodoModel
	err := r.db.WithContext(ctx.Context()).Find(&todos).Error
	if err != nil {
		return nil, err
	}
	return todos, nil
}

func (r *todoRepository) UpdateTodo(ctx *fiber.Ctx, update *model.TodoModel) (*model.TodoModel, error) {
	err := r.db.WithContext(ctx.Context()).Save(&update).Error
	if err != nil {
		return nil, err
	}
	return update, nil
}

func (r *todoRepository) DeleteTodo(ctx *fiber.Ctx, todoId int) error {
	err := r.db.WithContext(ctx.Context()).Delete(&model.TodoModel{}, todoId).Error
	if err != nil {
		return err
	}
	return nil
}
