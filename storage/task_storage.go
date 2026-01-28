package storage

import (
	"errors"
	"task-manager/database"
	"task-manager/models"
)

func GetAll() ([]models.Task, error) {
	rows, err := database.DB.Query("SELECT id, title, done FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		rows.Scan(&task.ID, &task.Title, &task.Done)
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func Create(title string) (models.Task, error) {
	result, err := database.DB.Exec(
		"INSERT INTO tasks (title) VALUES (?)", title,
	)
	if err != nil {
		return models.Task{}, err
	}

	id, _ := result.LastInsertId()
	return models.Task{
		ID:    int(id),
		Title: title,
		Done:  false,
	}, nil
}

func Update(id int, done bool) error {
	result, err := database.DB.Exec(
		"UPDATE tasks SET done=? WHERE id=?", done, id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("task not found")
	}
	return nil
}

func Delete(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM tasks WHERE id=?", id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("task not found")
	}
	return nil
}
