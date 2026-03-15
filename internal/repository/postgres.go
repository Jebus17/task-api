package repository

import (
	"database/sql"
	"fmt"

	"github.com/Jebus17/task-api/internal/models"

	_ "github.com/lib/pq" // Driver PostgreSQL
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(connString string) (*TaskRepository, error) {
	db, err := sql.Open("postgres", connString)
	if err != nil {
		return nil, fmt.Errorf("error abriendo BD: %w", err)
	}

	// Verificar conexión
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error conectando a BD: %w", err)
	}

	return &TaskRepository{db: db}, nil
}

func (r *TaskRepository) Close() error {
	return r.db.Close()
}

// Métodos CRUD (implementaremos uno para probar)
func (r *TaskRepository) Create(task *models.Task) error {
	query := `
        INSERT INTO tasks (description, completed, created_at, completed_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `

	err := r.db.QueryRow(
		query,
		task.Description,
		task.Completed,
		task.CreatedAt,
		task.CompletedAt,
	).Scan(&task.ID)

	return err
}
