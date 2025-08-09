package grpc

import (
	"context"
	"github.com/byte556/petProject/APIServer/pkg/models"
	"github.com/byte556/petProject/api/gen/taskservicepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type Gateway struct {
	addr string
}

func (g Gateway) getClient() (taskservicepb.TaskServiceClient, error) {
	conn, err := grpc.NewClient(g.addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	c := taskservicepb.NewTaskServiceClient(conn)
	return c, nil
}
func (g Gateway) GetAllTasks() ([]models.Task, error) {
	serv, err := g.getClient()
	if err != nil {
		return nil, err
	}
	tasks, err := serv.GetAllTasks(context.Background(), &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	var ret []models.Task

	for _, task := range tasks.Tasks {
		t := models.TaskFromProto(task)
		ret = append(ret, *t)
	}
	return ret, nil
}

func (g Gateway) CreateTask(title, description string) error {
	serv, err := g.getClient()
	if err != nil {
		return err
	}
	args := &taskservicepb.CreateTaskRequest{Title: title, Description: description}
	_, err = serv.CreateTask(context.Background(), args)
	return err
}

func (g Gateway) DeleteTask(id string) error {
	serv, err := g.getClient()
	if err != nil {
		return err
	}
	args := &taskservicepb.DeleteTaskRequest{Id: id}
	_, err = serv.DeleteTask(context.Background(), args)
	return err
}

func (g Gateway) MarkComplete(id string) error {
	serv, err := g.getClient()
	if err != nil {
		return err
	}
	args := &taskservicepb.MarkTaskDoneRequest{Id: id}
	_, err = serv.MarkTaskDone(context.Background(), args)
	return err
}

func New(addr string) *Gateway {
	return &Gateway{addr: addr}
}
