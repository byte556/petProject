package main

import (
	"database/sql"
	"fmt"
	"github.com/byte556/petProject/api/gen/taskservicepb"
	handler "github.com/byte556/petProject/taskservice/internal/handler/grpc"
	"github.com/byte556/petProject/taskservice/internal/repository/postrgesql"
	"github.com/byte556/petProject/taskservice/internal/service"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"log"
	"net"
)

func main() {
	dsn := "postgres://user:password@db:5432/tasksdb?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db connection: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}
	defer db.Close()
	repository := postrgesql.New(db)
	serv := service.New(repository)
	handl := handler.NewHandler(serv)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%v", 8081))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()
	reflection.Register(srv)
	taskservicepb.RegisterTaskServiceServer(srv, handl)
	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}
