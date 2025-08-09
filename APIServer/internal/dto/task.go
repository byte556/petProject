package dto

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskItem struct {
	ID          int32  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsComplete  bool   `json:"isComplete"`
}

type GetListResponse struct {
	Tasks []TaskItem `json:"tasks"`
}

type DeleteTaskRequest struct {
	ID string `json:"id"`
}

type PutDone struct {
	ID string `json:"id"`
}
