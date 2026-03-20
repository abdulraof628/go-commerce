package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateOrderRequest_Validate(t *testing.T) {
	tests := []struct {
		name     string
		req      CreateOrderRequest
		wantErrs int
	}{
		{
			name: "valid request",
			req: CreateOrderRequest{
				CustomerID: "cust-1",
				Items:      []OrderItem{{ProductID: "prod-1", Price: 9.99, Quantity: 2}},
			},
			wantErrs: 0,
		},
		{
			name: "missing customer_id",
			req: CreateOrderRequest{
				Items: []OrderItem{{ProductID: "prod-1", Price: 9.99, Quantity: 2}},
			},
			wantErrs: 1,
		},
		{
			name: "empty items",
			req: CreateOrderRequest{
				CustomerID: "cust-1",
			},
			wantErrs: 1,
		},
		{
			name:     "all invalid",
			req:      CreateOrderRequest{},
			wantErrs: 2,
		},
		{
			name: "item missing product_id",
			req: CreateOrderRequest{
				CustomerID: "cust-1",
				Items:      []OrderItem{{Price: 9.99, Quantity: 2}},
			},
			wantErrs: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.req.Validate()
			assert.Equal(t, tt.wantErrs, len(errs))
		})
	}
}
