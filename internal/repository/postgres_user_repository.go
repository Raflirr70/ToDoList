package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

type postgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) domain.UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) Create(user *domain.User) (*domain.User, error) {
	query := `
		INSERT INTO users (email, password, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING userid, email, name, created_at, updated_at
	`
	now := time.Now()
	err := r.db.QueryRow(query, user.Email, user.Password, user.Name, now, now).
		Scan(&user.UserID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *postgresUserRepository) FindByID(id int64) (*domain.User, error) {
	query := `SELECT userid, email, name, created_at, updated_at FROM users WHERE userid = $1`
	var user domain.User
	err := r.db.QueryRow(query, id).
		Scan(&user.UserID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindByEmail(email string) (*domain.User, error) {
	query := `SELECT userid, email, name, password, created_at, updated_at FROM users WHERE email = $1`
	var user domain.User
	err := r.db.QueryRow(query, email).
		Scan(&user.UserID, &user.Email, &user.Name, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindAll() ([]domain.User, error) {
	query := `SELECT userid, email, name, created_at, updated_at FROM users ORDER BY userid ASC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.UserID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, nil
}

func (r *postgresUserRepository) EnsureDefaultUser() (*domain.User, error) {
	// Cek apakah sudah ada user pertama
	users, err := r.FindAll()
	if err == nil && len(users) > 0 {
		return &users[0], nil
	}

	// Jika belum ada user, buat user default
	defaultUser := &domain.User{
		Email:    "rafli@todolist.local",
		Password: "password123",
		Name:     "Rafli",
	}
	return r.Create(defaultUser)
}
