package services

import (
    "context"
    "testing"

    pb "github.com/cooplen/orderbook/pkg/proto"
)

func TestOrderService_CreateOrder_Buy(t *testing.T) {
    service := &OrderService{}

    req := &pb.CreateOrderRequest{
        Symbol:   "AAPL",
        Quantity: 10,
        Price:    150.0,
        Side:     "buy",
    }

    resp, err := service.CreateOrder(context.Background(), req)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if resp.Error != "" {
        t.Fatalf("expected no error in response, got %s", resp.Error)
    }

    if resp.Order == nil {
        t.Fatal("expected order in response, got nil")
    }

    if resp.Order.Symbol != "AAPL" || resp.Order.Quantity != 10 || resp.Order.Price != 150.0 || resp.Order.Side != "buy" {
        t.Errorf("order fields mismatch: %+v", resp.Order)
    }

    if resp.Order.Id == "" {
        t.Error("expected non-empty order ID")
    }
}