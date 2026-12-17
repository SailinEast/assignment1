package shapes

import (
	"math"
	"testing"
)

const tolerance = 1e-9

func TestShapeInterface(t *testing.T) {
	tests := []struct {
		shape         Shape
		wantArea      float64
		wantPerimeter float64
	}{
		{Rectangle{4.0, 3.0}, 12.0, 14.0},
		{Circle{5.0}, math.Pi * 25.0, 2.0 * math.Pi * 5.0},
		{Square{8.0}, 64.0, 32.0},
		{Triangle{3.0, 4.0, 5.0}, 6.0, 12.0},
	}

	for _, tt := range tests {
		if got := tt.shape.Area(); math.Abs(got-tt.wantArea) > tolerance {
			t.Errorf("got %f, want %f for Area in %T", got, tt.wantArea, tt.shape)
		}
		if got := tt.shape.Perimeter(); math.Abs(got-tt.wantPerimeter) > tolerance {
			t.Errorf("got %f, want %f for Perimeter in %T", got, tt.wantPerimeter, tt.shape)
		}
	}
}
