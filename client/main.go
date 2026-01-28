package main

import (
	"context"
	"fmt"
	"log"
	"time"

	proto "github.com/sufimalek/coffeeshop/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := proto.NewCoffeeServiceClient(conn)

	// Create Order
	createResp, err := client.CreateOrder(context.Background(), &proto.CreateOrderRequest{
		CoffeeType: "Latte",
		Quantity:   2,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅ Order Created:", createResp.OrderId)

	// Get Order
	order, err := client.GetOrder(context.Background(), &proto.GetOrderRequest{
		OrderId: createResp.OrderId,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("📦 Order:", order)

	// Stream Orders
	stream, err := client.ListOrders(context.Background(), &proto.Empty{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("📡 Streaming Orders:")
	for {
		o, err := stream.Recv()
		time.Sleep(2 * time.Second)
		if err != nil {
			break
		}
		fmt.Println(" →", o)
	}
}
