package usecase

import (
	"errors"
	"strings"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{userRepo: repo}
}

func (u *userUsecase) Register(req *domain.CreateUserRequest) (*domain.User, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	cleanName := strings.TrimSpace(req.Name)

	if cleanEmail == "" || cleanName == "" {
		return nil, errors.New("nama dan email tidak boleh kosong")
	}

	// Cek apakah email sudah ada
	existing, _ := u.userRepo.FindByEmail(cleanEmail)
	if existing != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	newUser := &domain.User{
		Email:    cleanEmail,
		Password: req.Password,
		Name:     cleanName,
	}

	return u.userRepo.Create(newUser)
}

func (u *userUsecase) GetByID(id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("ID user tidak valid")
	}
	return u.userRepo.FindByID(id)
}

func (u *userUsecase) GetAll() ([]domain.User, error) {
	return u.userRepo.FindAll()
}

func (u *userUsecase) GetDefaultUser() (*domain.User, error) {
	return u.userRepo.EnsureDefaultUser()
}
