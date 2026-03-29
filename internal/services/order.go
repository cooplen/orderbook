package services

import (
	"context"
	"fmt"
	"time"

	pb "github.com/cooplen/orderbook/pkg/proto"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
}

func (s *OrderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	if req.Symbol == "" || req.Quantity <= 0 || req.Price <= 0 || (req.Side != "buy" && req.Side != "sell") {
		return &pb.CreateOrderResponse{
			Error: "invalid order parameters",
		}, nil
	}

	order := &pb.Order{
		Id:       fmt.Sprintf("order-%d", time.Now().UnixNano()),
		Symbol:   req.Symbol,
		Quantity: req.Quantity,
		Price:    req.Price,
		Side:     req.Side,
	}

	return &pb.CreateOrderResponse{Order: order}, nil
}
