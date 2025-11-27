package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		inputSize    int
		expectedSize int
	}{
		{0, 0},
		{1, 1},
		{10000, 10000},
	}

	for _, test := range tests {
		result := generateRandomElements(test.inputSize)

		assert.Len(t, result, test.expectedSize)
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{2, 1}, 2},
		{[]int{3131, 134, 1231, 44444}, 44444},
	}

	for _, test := range tests {
		result := maximum(test.input)

		assert.Equal(t, test.expected, result)
	}
}
