package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateProductRequest_Validate(t *testing.T) {
	tests := []struct {
		name     string
		req      CreateProductRequest
		wantErrs int
	}{
		{
			name:     "valid request",
			req:      CreateProductRequest{Name: "Widget", Price: 9.99, Quantity: 10},
			wantErrs: 0,
		},
		{
			name:     "missing name",
			req:      CreateProductRequest{Price: 9.99, Quantity: 10},
			wantErrs: 1,
		},
		{
			name:     "zero price",
			req:      CreateProductRequest{Name: "Widget", Price: 0, Quantity: 10},
			wantErrs: 1,
		},
		{
			name:     "negative price",
			req:      CreateProductRequest{Name: "Widget", Price: -5, Quantity: 10},
			wantErrs: 1,
		},
		{
			name:     "negative quantity",
			req:      CreateProductRequest{Name: "Widget", Price: 9.99, Quantity: -1},
			wantErrs: 1,
		},
		{
			name:     "all invalid",
			req:      CreateProductRequest{},
			wantErrs: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.req.Validate()
			assert.Equal(t, tt.wantErrs, len(errs))
		})
	}
}
