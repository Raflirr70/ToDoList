package domain

import "time"

// TodoItem merepresentasikan entitas todolist di database PostgreSQL
type TodoItem struct {
	ListID      int64     `json:"listid"`
	ListName    string    `json:"listname"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // 'pending' atau 'completed'
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	UserID      int64     `json:"userid"`
}

type CreateTodoListRequest struct {
	ListName    string `json:"listname" binding:"required"`
	Description string `json:"description"`
	UserID      int64  `json:"userid"`
}

type UpdateTodoListRequest struct {
	ListName    string `json:"listname"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type TodoListRepository interface {
	Create(todo *TodoItem) (*TodoItem, error)
	FindAll(userID int64) ([]TodoItem, error)
	FindByID(listID int64) (*TodoItem, error)
	Update(todo *TodoItem) (*TodoItem, error)
	ToggleStatus(listID int64) (*TodoItem, error)
	Delete(listID int64) error
}

type TodoListUsecase interface {
	Create(req *CreateTodoListRequest) (*TodoItem, error)
	GetAll(userID int64) ([]TodoItem, error)
	GetByID(listID int64) (*TodoItem, error)
	Update(listID int64, req *UpdateTodoListRequest) (*TodoItem, error)
	ToggleStatus(listID int64) (*TodoItem, error)
	Delete(listID int64) error
}
