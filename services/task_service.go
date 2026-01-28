package services

import (
	"errors"
	"task-manager/models"
	"task-manager/repository"
)

type TaskService interface {
	GetTasks() ([]models.Task, error)
	CreateTask(title string) (models.Task, error)
	UpdateTask(id int, done bool) error
	DeleteTask(id int) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(r repository.TaskRepository) TaskService {
	return &taskService{repo: r}
}

func (s *taskService) GetTasks() ([]models.Task, error) {
	return s.repo.GetAll()
}

func (s *taskService) CreateTask(title string) (models.Task, error) {
	if title == "" {
		return models.Task{}, errors.New("title required")
	}
	return s.repo.Create(title)
}

func (s *taskService) UpdateTask(id int, done bool) error {
	return s.repo.Update(id, done)
}

func (s *taskService) DeleteTask(id int) error {
	return s.repo.Delete(id)
}
