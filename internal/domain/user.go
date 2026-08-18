package domain

import "time"

// User merepresentasikan entitas pengguna di database
type User struct {
	UserID    int64     `json:"userid"`
	Email     string    `json:"email"`
	Password  string    `json:"password,omitempty"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4"`
	Name     string `json:"name" binding:"required"`
}

type UserRepository interface {
	Create(user *User) (*User, error)
	FindByID(id int64) (*User, error)
	FindByEmail(email string) (*User, error)
	FindAll() ([]User, error)
	EnsureDefaultUser() (*User, error)
}

type UserUsecase interface {
	Register(req *CreateUserRequest) (*User, error)
	GetByID(id int64) (*User, error)
	GetAll() ([]User, error)
	GetDefaultUser() (*User, error)
}
