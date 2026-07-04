package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/s-usmonalizoda25/grpcPractice/server/userpb"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:8080",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal("failed to connect: ", err)
	}
	defer conn.Close()

	client := userpb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.GetUser(ctx, &userpb.GetUserRequest{
		UserId: 1,
	})
	if err != nil {
		log.Fatal("failed to get user: ", err)
	}

	log.Println(resp.String())

	respCreate, err := client.CreateUser(ctx, &userpb.CreateUserRequest{
		Name: "Suhrob",
	})
	if err != nil {
		log.Fatal("failed to create user: ", err)
	}

	log.Println("User created successfully: ", respCreate.String())
}
