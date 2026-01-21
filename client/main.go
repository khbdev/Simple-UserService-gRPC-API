package main

import (
    "context"
    "fmt"
    "log"

    "google.golang.org/grpc"
    "google.golang.org/grpc/status"

    userpb "github.com/khbdev/amaliy-proto/proto/user"
)

func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer conn.Close()

    client := userpb.NewUserServiceClient(conn)

    // Create user
    createResp, err := client.CreateUser(context.Background(), &userpb.CreateUserRequest{
        Id:   1,
        Name: "Azizbek",
    })
    if err != nil {
        s, ok := status.FromError(err)
        if ok {
            fmt.Println("CreateUser error:", s.Code(), s.Message())
        } else {
            fmt.Println("CreateUser unknown error:", err)
        }
    } else {
        fmt.Println("User created:", createResp.User)
    }

    // Get user
    getResp, err := client.GetUser(context.Background(), &userpb.GetUserRequest{
        Id: 1,
    })
    if err != nil {
        s, ok := status.FromError(err)
        if ok {
            fmt.Println("GetUser error:", s.Code(), s.Message())
        } else {
            fmt.Println("GetUser unknown error:", err)
        }
    } else {
        fmt.Println("User fetched:", getResp.User)
    }
}
