package main

import (
	"context"
	"fmt"
	"log"
	"net"

	userpb "github.com/khbdev/amaliy-proto/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)



var users = map[int64]*userpb.User{}

type server struct {
	userpb.UnimplementedUserServiceServer
}





func (s *server) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
    user, ok := users[req.Id]
    if !ok {
        return nil, status.Errorf(codes.NotFound, "User with id %d not found", req.Id)
    }
    return &userpb.GetUserResponse{User: user}, nil
}



func (s *server) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	if _, exits := users[req.Id]; exits {
		 return nil, status.Errorf(codes.AlreadyExists, "User already exists")
	}

	user := &userpb.User{
		Id: req.Id,
		Name: req.Name,
	}
	users[req.Id] = user
	return  &userpb.CreateUserResponse{User: user}, nil
}


func main(){
lis, err := net.Listen("tcp", ":50051")
if err != nil {
	log.Fatal("Failed to listen: %v", err)
}
    grpcServer := grpc.NewServer()
    userpb.RegisterUserServiceServer(grpcServer, &server{})

	   fmt.Println("gRPC server running on :50051")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}