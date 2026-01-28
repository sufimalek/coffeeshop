package server

import (
	"context"
	"errors"

	proto "github.com/sufimalek/coffeeshop/proto"
)

type CoffeeService struct {
	proto.UnimplementedCoffeeServiceServer
	store *OrderStore
}

func NewCoffeeService(store *OrderStore) *CoffeeService {
	return &CoffeeService{store: store}
}

func (s *CoffeeService) CreateOrder(
	ctx context.Context,
	req *proto.CreateOrderRequest,
) (*proto.OrderResponse, error) {

	order := s.store.Create(req.CoffeeType, req.Quantity)

	return &proto.OrderResponse{
		OrderId:    order.ID,
		CoffeeType: order.CoffeeType,
		Quantity:   order.Quantity,
		Status:     order.Status,
	}, nil
}

func (s *CoffeeService) GetOrder(
	ctx context.Context,
	req *proto.GetOrderRequest,
) (*proto.OrderResponse, error) {

	order, ok := s.store.Get(req.OrderId)
	if !ok {
		return nil, errors.New("order not found")
	}

	return &proto.OrderResponse{
		OrderId:    order.ID,
		CoffeeType: order.CoffeeType,
		Quantity:   order.Quantity,
		Status:     order.Status,
	}, nil
}

func (s *CoffeeService) ListOrders(
	req *proto.Empty,
	stream proto.CoffeeService_ListOrdersServer,
) error {

	for _, order := range s.store.List() {
		if err := stream.Send(&proto.OrderResponse{
			OrderId:    order.ID,
			CoffeeType: order.CoffeeType,
			Quantity:   order.Quantity,
			Status:     order.Status,
		}); err != nil {
			return err
		}
	}
	return nil
}
