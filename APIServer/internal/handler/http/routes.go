package http

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	return r
}

func RegisterRoutes(r *gin.Engine, taskHandler *TaskHandler) {

	r.POST("/create", taskHandler.CreateTask)
	r.GET("/list", taskHandler.GetList)
	r.DELETE("/delete", taskHandler.DeleteTask)
	r.PUT("/done", taskHandler.PutDone)
}
