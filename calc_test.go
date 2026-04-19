package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDivide(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		res, err := Divide(10, 2)
		assert.NoError(t, err)
		assert.Equal(t, 5, res)
	})

	t.Run("division by zero", func(t *testing.T) {
		_, err := Divide(10, 0)
		assert.Error(t, err)
		assert.Equal(t, "division by zero", err.Error())
	})
}

func TestSubtractTableDriven(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"both positive", 10, 5, 5},
		{"positive minus zero", 10, 0, 10},
		{"negative minus positive", -5, 5, -10},
		{"both negative", -5, -10, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Subtract(tt.a, tt.b)
			assert.Equal(t, tt.want, got)
		})
	}
}
