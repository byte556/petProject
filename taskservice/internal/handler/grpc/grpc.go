package grpc

import (
	"context"
	"github.com/byte556/petProject/APIServer/pkg/models"
	"github.com/byte556/petProject/api/gen/taskservicepb"
	"github.com/byte556/petProject/taskservice/internal/service"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type Handler struct {
	taskservicepb.UnimplementedTaskServiceServer
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}
func (h Handler) GetAllTasks(ctx context.Context, empty *emptypb.Empty) (*taskservicepb.GetAllTasksResponse, error) {
	tasks, err := h.service.GetAllTasks()
	if err != nil {
		return nil, err
	}
	var resp taskservicepb.GetAllTasksResponse
	for _, task := range tasks {
		respTask := models.TaskToProto(&task)
		resp.Tasks = append(resp.Tasks, respTask)
	}
	return &resp, nil
}

func (h Handler) CreateTask(ctx context.Context, request *taskservicepb.CreateTaskRequest) (*taskservicepb.CreateTaskResponse, error) {
	err := h.service.CreateTask(request.Title, request.Description)
	if err != nil {
		return nil, err
	}
	return &taskservicepb.CreateTaskResponse{}, nil
}

func (h Handler) DeleteTask(ctx context.Context, request *taskservicepb.DeleteTaskRequest) (*emptypb.Empty, error) {
	err := h.service.DeleteTask(request.Id)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h Handler) MarkTaskDone(ctx context.Context, request *taskservicepb.MarkTaskDoneRequest) (*emptypb.Empty, error) {
	err := h.service.MarkComplete(request.Id)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
