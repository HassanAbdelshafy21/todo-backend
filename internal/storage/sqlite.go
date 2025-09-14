package storage

import (
	"database/sql"
	"time"

	"github.com/yourname/todo-backend/internal/todo"
	_ "github.com/mattn/go-sqlite3"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepository) GetAll() ([]todo.Todo, error) {
	rows, err := r.db.Query(`
		SELECT id, title, description, completed, created_at
		FROM todos
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []todo.Todo
	for rows.Next() {
		var t todo.Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}

	return todos, rows.Err()
}

func (r *SQLiteRepository) GetByID(id int) (*todo.Todo, error) {
	var t todo.Todo
	err := r.db.QueryRow(`
		SELECT id, title, description, completed, created_at
		FROM todos
		WHERE id = ?
	`, id).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &t, nil
}

func (r *SQLiteRepository) Create(t *todo.Todo) error {
	result, err := r.db.Exec(`
		INSERT INTO todos (title, description, completed, created_at)
		VALUES (?, ?, ?, ?)
	`, t.Title, t.Description, t.Completed, time.Now())

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	t.ID = int(id)
	t.CreatedAt = time.Now()
	return nil
}

func (r *SQLiteRepository) Update(t *todo.Todo) error {
	_, err := r.db.Exec(`
		UPDATE todos
		SET title = ?, description = ?, completed = ?
		WHERE id = ?
	`, t.Title, t.Description, t.Completed, t.ID)

	return err
}

func (r *SQLiteRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
	return err
}