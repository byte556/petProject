package main

import (
	"petProject/APIServer/internal/gateway/taskservice/grpc"
	"petProject/APIServer/internal/handler/http"
	"petProject/APIServer/internal/service"
)

func main() {
	addr := ""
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
