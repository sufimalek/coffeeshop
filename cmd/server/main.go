package main

import (
	"log"
	"net"

	"github.com/sufimalek/coffeeshop/internal/server"
	proto "github.com/sufimalek/coffeeshop/proto"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	store := server.NewOrderStore()
	coffeeService := server.NewCoffeeService(store)

	grpcServer := grpc.NewServer()
	proto.RegisterCoffeeServiceServer(grpcServer, coffeeService)

	log.Println("☕ CoffeeShop gRPC server running on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
