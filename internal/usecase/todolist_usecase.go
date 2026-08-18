package usecase

import (
	"errors"
	"strings"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

type todoListUsecase struct {
	todoRepo domain.TodoListRepository
	userRepo domain.UserRepository
}

func NewTodoListUsecase(todoRepo domain.TodoListRepository, userRepo domain.UserRepository) domain.TodoListUsecase {
	return &todoListUsecase{
		todoRepo: todoRepo,
		userRepo: userRepo,
	}
}

func (u *todoListUsecase) Create(req *domain.CreateTodoListRequest) (*domain.TodoItem, error) {
	cleanName := strings.TrimSpace(req.ListName)
	if cleanName == "" {
		return nil, errors.New("nama tugas (listname) tidak boleh kosong")
	}

	// Pastikan user valid
	userID := req.UserID
	if userID <= 0 {
		defaultUser, err := u.userRepo.EnsureDefaultUser()
		if err != nil {
			return nil, errors.New("gagal memuat user default: " + err.Error())
		}
		userID = defaultUser.UserID
	}

	newItem := &domain.TodoItem{
		ListName:    cleanName,
		Description: req.Description,
		Status:      "pending",
		UserID:      userID,
	}

	return u.todoRepo.Create(newItem)
}

func (u *todoListUsecase) GetAll(userID int64) ([]domain.TodoItem, error) {
	return u.todoRepo.FindAll(userID)
}

func (u *todoListUsecase) GetByID(listID int64) (*domain.TodoItem, error) {
	if listID <= 0 {
		return nil, errors.New("ID tugas tidak valid")
	}
	return u.todoRepo.FindByID(listID)
}

func (u *todoListUsecase) Update(listID int64, req *domain.UpdateTodoListRequest) (*domain.TodoItem, error) {
	if listID <= 0 {
		return nil, errors.New("ID tugas tidak valid")
	}

	existing, err := u.todoRepo.FindByID(listID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.ListName) != "" {
		existing.ListName = strings.TrimSpace(req.ListName)
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Status != "" {
		existing.Status = req.Status
	}

	return u.todoRepo.Update(existing)
}

func (u *todoListUsecase) ToggleStatus(listID int64) (*domain.TodoItem, error) {
	if listID <= 0 {
		return nil, errors.New("ID tugas tidak valid")
	}
	return u.todoRepo.ToggleStatus(listID)
}

func (u *todoListUsecase) Delete(listID int64) error {
	if listID <= 0 {
		return errors.New("ID tugas tidak valid")
	}
	return u.todoRepo.Delete(listID)
}
