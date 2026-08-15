package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("SizeZero", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("expected empty slice for size 0, got length %d", len(result))
		}
	})

	t.Run("SizeNegative", func(t *testing.T) {
		result := generateRandomElements(-5)
		if len(result) != 0 {
			t.Errorf("expected empty slice for negative size, got length %d", len(result))
		}
	})

	t.Run("SizePositive", func(t *testing.T) {
		size := 1000
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected slice length %d, got %d", size, len(result))
		}

		for i, v := range result {
			if v <= 0 || v > 1_000_000 {
				t.Errorf("element at index %d has invalid value %d; expected in range (0, 1_000_000]", i, v)
			}
		}
	})

	t.Run("SizeOne", func(t *testing.T) {
		result := generateRandomElements(1)
		if len(result) != 1 {
			t.Errorf("expected slice length 1, got %d", len(result))
		}
		v := result[0]
		if v <= 0 || v > 1_000_000 {
			t.Errorf("single element has invalid value %d; expected in range (0, 1_000_000]", v)
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("EmptySlice", func(t *testing.T) {
		result := maximum([]int{})
		if result != 0 {
			t.Errorf("expected 0 for empty slice, got %d", result)
		}
	})

	t.Run("SingleElement", func(t *testing.T) {
		data := []int{42}
		result := maximum(data)
		if result != 42 {
			t.Errorf("expected 42 for single-element slice, got %d", result)
		}
	})

	t.Run("AllElementsEqual", func(t *testing.T) {
		data := []int{7, 7, 7, 7}
		result := maximum(data)
		if result != 7 {
			t.Errorf("expected 7 for slice with all equal elements, got %d", result)
		}
	})

	t.Run("MaximumAtStart", func(t *testing.T) {
		data := []int{100, 1, 2, 3}
		result := maximum(data)
		if result != 100 {
			t.Errorf("expected 100 when max is at start, got %d", result)
		}
	})

	t.Run("MaximumInMiddle", func(t *testing.T) {
		data := []int{1, 2, 99, 3, 4}
		result := maximum(data)
		if result != 99 {
			t.Errorf("expected 99 when max is in middle, got %d", result)
		}
	})

	t.Run("MaximumAtEnd", func(t *testing.T) {
		data := []int{1, 2, 3, 88}
		result := maximum(data)
		if result != 88 {
			t.Errorf("expected 88 when max is at end, got %d", result)
		}
	})

	t.Run("NegativeAndPositiveValues", func(t *testing.T) {
		data := []int{-10, -5, -20, 3, -1}
		result := maximum(data)
		if result != 3 {
			t.Errorf("expected 3 as maximum among mixed values, got %d", result)
		}
	})
}
