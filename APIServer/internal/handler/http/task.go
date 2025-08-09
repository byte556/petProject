package http

import (
	"github.com/byte556/petProject/APIServer/internal/dto"
	"github.com/byte556/petProject/APIServer/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type TaskHandler struct {
	serv *service.Service
}

func NewTaskHandler(s *service.Service) *TaskHandler {
	return &TaskHandler{s}
}

func (t *TaskHandler) CreateTask(g *gin.Context) {
	var req dto.CreateTaskRequest
	if err := g.ShouldBindJSON(&req); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	err := t.serv.CreateTask(req.Title, req.Description)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
func (t *TaskHandler) GetList(g *gin.Context) {
	tasks, err := t.serv.GetTasks()
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	var resp dto.GetListResponse

	for _, task := range tasks {
		resp.Tasks = append(resp.Tasks, dto.TaskItem{ID: task.ID, Title: task.Title, Description: task.Description, IsComplete: task.IsComplete})
	}
	g.JSON(http.StatusOK, resp)
}

func (t *TaskHandler) DeleteTask(g *gin.Context) {
	var req dto.DeleteTaskRequest
	if err := g.ShouldBindJSON(&req); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	err := t.serv.DeleteTask(req.ID)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	g.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}

func (t *TaskHandler) PutDone(g *gin.Context) {
	var req dto.PutDone
	if err := g.ShouldBindJSON(&req); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	err := t.serv.MarkTask(req.ID)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	g.JSON(http.StatusOK, gin.H{"message": "Task completed"})
}
