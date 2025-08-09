package service

import (
	"github.com/byte556/petProject/APIServer/pkg/models"
)

type taskRepo interface {
	GetAllTasks() ([]models.Task, error)
	CreateTask(title, description string) error
	DeleteTask(id string) error
	MarkComplete(id string) error
}
type Service struct {
	repo taskRepo
}

func New(repo taskRepo) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAllTasks() ([]models.Task, error) {
	return s.repo.GetAllTasks()
}
func (s *Service) CreateTask(title, description string) error {
	return s.repo.CreateTask(title, description)
}
func (s *Service) DeleteTask(id string) error {
	return s.repo.DeleteTask(id)
}
func (s *Service) MarkComplete(id string) error {
	return s.repo.MarkComplete(id)
}
