package repository

import (
	"errors"
	"task-manager/database"
	"task-manager/models"
)

type TaskRepository interface {
	GetAll() ([]models.Task, error)
	Create(title string) (models.Task, error)
	Update(id int, done bool) error
	Delete(id int) error
}

type taskRepository struct{}

func NewTaskRepository() TaskRepository {
	return &taskRepository{}
}

func (r *taskRepository) GetAll() ([]models.Task, error) {
	rows, err := database.DB.Query("SELECT id, title, done FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		rows.Scan(&t.ID, &t.Title, &t.Done)
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (r *taskRepository) Create(title string) (models.Task, error) {
	res, err := database.DB.Exec(
		"INSERT INTO tasks (title) VALUES (?)", title,
	)
	if err != nil {
		return models.Task{}, err
	}

	id, _ := res.LastInsertId()
	return models.Task{ID: int(id), Title: title, Done: false}, nil
}

func (r *taskRepository) Update(id int, done bool) error {
	res, err := database.DB.Exec(
		"UPDATE tasks SET done=? WHERE id=?", done, id,
	)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("task not found")
	}
	return nil
}

func (r *taskRepository) Delete(id int) error {
	res, err := database.DB.Exec(
		"DELETE FROM tasks WHERE id=?", id,
	)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("task not found")
	}
	return nil
}
