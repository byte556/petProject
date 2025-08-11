package postrgesql

import (
	"database/sql"
	"github.com/byte556/petProject/APIServer/pkg/models"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r Repository) GetAllTasks() ([]models.Task, error) {
	rows, err := r.db.Query("SELECT * FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		err = rows.Scan(&task.ID, &task.Title, &task.Description, &task.IsComplete)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r Repository) CreateTask(title, description string) error {
	query := `INSERT INTO tasks (title, description) VALUES ($1, $2)`
	_, err := r.db.Exec(query, title, description)
	return err
}
func (r Repository) DeleteTask(id string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r Repository) MarkComplete(id string) error {
	query := `UPDATE tasks SET is_complete = true WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
