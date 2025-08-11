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
	client taskservicepb.TaskServiceClient
}

func getClient(addr string) (taskservicepb.TaskServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	c := taskservicepb.NewTaskServiceClient(conn)
	return c, nil
}
func (g Gateway) GetAllTasks() ([]models.Task, error) {
	tasks, err := g.client.GetAllTasks(context.Background(), &emptypb.Empty{})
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

	args := &taskservicepb.CreateTaskRequest{Title: title, Description: description}
	_, err := g.client.CreateTask(context.Background(), args)
	return err
}

func (g Gateway) DeleteTask(id string) error {
	args := &taskservicepb.DeleteTaskRequest{Id: id}
	_, err := g.client.DeleteTask(context.Background(), args)
	return err
}

func (g Gateway) MarkComplete(id string) error {
	args := &taskservicepb.MarkTaskDoneRequest{Id: id}
	_, err := g.client.MarkTaskDone(context.Background(), args)
	return err
}

func New(addr string) *Gateway {
	client, err := getClient(addr)
	if err != nil {
		panic(err)
	}
	return &Gateway{client}
}
