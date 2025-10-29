package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"small size", 100},
		{"big size", 10_000},
		{"large size", 1_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			assert.Equal(t, tt.size, len(result), "Slice length should match requested size")

			for _, num := range result {
				assert.GreaterOrEqual(t, num, 0, "Number should be non-negative")
				assert.Less(t, num, tt.size, "Number should be less than size")
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{23}, 23},
		{"multiple elements", []int{1, 6, 3, 12, 10}, 12},
		{"all same", []int{20, 20, 20, 20, 20, 20, 20, 20}, 20},
		{"with zero", []int{0, 1, 5, 3}, 5},
		{"large numbers", []int{100_000, 33_333, 130_000, 250, 400, 50_000}, 130_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			assert.Equal(t, tt.expected, result, "Maximum value should match expected")
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{23}, 23},
		{"multiple elements", []int{1, 6, 3, 12, 10, 2, 3, 11, 9}, 12},
		{"all same", []int{20, 20, 20, 20, 20, 20, 20, 20, 20}, 20},
		{"with zero", []int{0, 1, 5, 3}, 5},
		{"less than 8 elements", []int{1, 2, 3}, 3},
		{"exactly 8 elements", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"large numbers", []int{100_000, 33_333, 130_000, 250, 400, 50_000, 222, 1000}, 130_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			assert.Equal(t, tt.expected, result, "MaxChunks value should match expected")
		})
	}
}
