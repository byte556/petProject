package models

import "petProject/api/gen/taskservicepb"

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsComplete  bool   `json:"is_complete"`
}

func TaskFromProto(task *taskservicepb.Task) *Task {
	return &Task{task.Id, task.Title, task.Description, task.IsComplete}
}
