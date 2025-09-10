package main

import "testing"

func TestCalculateArea(t *testing.T) {
	tests := []struct {
		length   float64
		width    float64
		expected float64
	}{
		{5.0, 3.0, 15.0},
		{0.0, 10.0, 0.0},
		{7.5, 2.0, 15.0},
		{1.2, 3.4, 4.08},
		{-2.0, 3.0, -6.0},
	}

	for _, tt := range tests {
		result := calculateArea(tt.length, tt.width)
		if result != tt.expected {
			t.Errorf("calculateArea(%v, %v) = %v; want %v", tt.length, tt.width, result, tt.expected)
		}
	}
}
