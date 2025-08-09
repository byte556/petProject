package models

import "github.com/byte556/petProject/api/gen/taskservicepb"

type Task struct {
	ID          int32  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsComplete  bool   `json:"is_complete"`
}

func TaskFromProto(task *taskservicepb.Task) *Task {
	return &Task{task.Id, task.Title, task.Description, task.IsComplete}
}
func TaskToProto(task *Task) *taskservicepb.Task {
	return &taskservicepb.Task{Id: task.ID, Title: task.Title, Description: task.Description, IsComplete: task.IsComplete}
}
