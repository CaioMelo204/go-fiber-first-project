package model

import (
	"gorm.io/gorm"
)

type TodoModel struct {
	gorm.Model
	Id    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}
