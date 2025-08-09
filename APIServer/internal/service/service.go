package service

import (
	"github.com/byte556/petProject/APIServer/pkg/models"
)

type taskGateway interface {
	GetAllTasks() ([]models.Task, error)
	CreateTask(title, description string) error
	DeleteTask(id string) error
	MarkComplete(id string) error
}
type Service struct {
	taskGateway taskGateway
}

func New(t taskGateway) *Service {
	return &Service{t}
}

func (s *Service) GetTasks() ([]models.Task, error) {

	return s.taskGateway.GetAllTasks()
}

func (s *Service) CreateTask(title, description string) error {
	return s.taskGateway.CreateTask(title, description)
}
func (s *Service) DeleteTask(id string) error {
	return s.taskGateway.DeleteTask(id)
}
func (s *Service) MarkTask(id string) error {
	return s.taskGateway.MarkComplete(id)
}
