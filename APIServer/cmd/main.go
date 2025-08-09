package main

import (
	"github.com/byte556/petProject/APIServer/internal/gateway/taskservice/grpc"
	"github.com/byte556/petProject/APIServer/internal/handler/http"
	"github.com/byte556/petProject/APIServer/internal/service"
	"os"
)

func main() {
	addr := os.Getenv("GRPC_TASKSERVICE_ADDR")
	taskservice := grpc.New(addr)

	serv := service.New(taskservice)
	taskHandler := http.NewTaskHandler(serv)

	router := http.SetupRouter()
	http.RegisterRoutes(router, taskHandler)

	err := router.Run(":8080")
	if err != nil {
		return
	}
}
