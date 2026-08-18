package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

type postgresTodoListRepository struct {
	db *sql.DB
}

func NewPostgresTodoListRepository(db *sql.DB) domain.TodoListRepository {
	return &postgresTodoListRepository{db: db}
}

func (r *postgresTodoListRepository) Create(todo *domain.TodoItem) (*domain.TodoItem, error) {
	query := `
		INSERT INTO todolist (listname, description, status, created_at, updated_at, userid)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING listid, listname, description, status, created_at, updated_at, userid
	`
	now := time.Now()
	if todo.Status == "" {
		todo.Status = "pending"
	}
	todo.CreatedAt = now
	todo.UpdatedAt = now

	err := r.db.QueryRow(query, todo.ListName, todo.Description, todo.Status, todo.CreatedAt, todo.UpdatedAt, todo.UserID).
		Scan(&todo.ListID, &todo.ListName, &todo.Description, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt, &todo.UserID)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (r *postgresTodoListRepository) FindAll(userID int64) ([]domain.TodoItem, error) {
	var query string
	var rows *sql.Rows
	var err error

	if userID > 0 {
		query = `SELECT listid, listname, description, status, created_at, updated_at, userid FROM todolist WHERE userid = $1 ORDER BY listid DESC`
		rows, err = r.db.Query(query, userID)
	} else {
		query = `SELECT listid, listname, description, status, created_at, updated_at, userid FROM todolist ORDER BY listid DESC`
		rows, err = r.db.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.TodoItem, 0)
	for rows.Next() {
		var item domain.TodoItem
		if err := rows.Scan(&item.ListID, &item.ListName, &item.Description, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.UserID); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *postgresTodoListRepository) FindByID(listID int64) (*domain.TodoItem, error) {
	query := `SELECT listid, listname, description, status, created_at, updated_at, userid FROM todolist WHERE listid = $1`
	var item domain.TodoItem
	err := r.db.QueryRow(query, listID).
		Scan(&item.ListID, &item.ListName, &item.Description, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("data todo tidak ditemukan")
		}
		return nil, err
	}
	return &item, nil
}

func (r *postgresTodoListRepository) Update(todo *domain.TodoItem) (*domain.TodoItem, error) {
	query := `
		UPDATE todolist
		SET listname = $1, description = $2, status = $3, updated_at = $4
		WHERE listid = $5
		RETURNING listid, listname, description, status, created_at, updated_at, userid
	`
	todo.UpdatedAt = time.Now()
	err := r.db.QueryRow(query, todo.ListName, todo.Description, todo.Status, todo.UpdatedAt, todo.ListID).
		Scan(&todo.ListID, &todo.ListName, &todo.Description, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt, &todo.UserID)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (r *postgresTodoListRepository) ToggleStatus(listID int64) (*domain.TodoItem, error) {
	// Ambil status saat ini
	current, err := r.FindByID(listID)
	if err != nil {
		return nil, err
	}

	newStatus := "completed"
	if current.Status == "completed" {
		newStatus = "pending"
	}

	query := `
		UPDATE todolist
		SET status = $1, updated_at = $2
		WHERE listid = $3
		RETURNING listid, listname, description, status, created_at, updated_at, userid
	`
	now := time.Now()
	err = r.db.QueryRow(query, newStatus, now, listID).
		Scan(&current.ListID, &current.ListName, &current.Description, &current.Status, &current.CreatedAt, &current.UpdatedAt, &current.UserID)
	if err != nil {
		return nil, err
	}
	return current, nil
}

func (r *postgresTodoListRepository) Delete(listID int64) error {
	query := `DELETE FROM todolist WHERE listid = $1`
	res, err := r.db.Exec(query, listID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("data todo tidak ditemukan")
	}
	return nil
}
