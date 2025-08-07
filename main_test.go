package main

import (
	"testing"
)

// TestGenerateRandomElements проверяет корректность генерации случайных чисел.
func TestGenerateRandomElements(t *testing.T) {
	t.Run("Zero size", func(t *testing.T) {
		// Проверка, что функция возвращает пустой слайс при нулевом размере.
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("Expected length 0, got %d", len(result))
		}
	})

	t.Run("Positive size", func(t *testing.T) {
		// Проверка, что слайс создаётся нужной длины, и все элементы положительные.
		size := 100
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Expected length %d, got %d", size, len(result))
		}
		for i, v := range result {
			if v <= 0 {
				t.Errorf("Expected positive number at index %d, got %d", i, v)
			}
		}
	})
}

// TestMaximum проверяет поведение функции maximum() в разных ситуациях.
func TestMaximum(t *testing.T) {
	t.Run("Empty slice", func(t *testing.T) {
		// Ожидаем 0 для пустого слайса.
		if got := maximum([]int{}); got != 0 {
			t.Errorf("Expected 0 for empty slice, got %d", got)
		}
	})

	t.Run("Single element", func(t *testing.T) {
		// Проверка слайса из одного элемента.
		if got := maximum([]int{42}); got != 42 {
			t.Errorf("Expected 42, got %d", got)
		}
	})

	t.Run("Multiple elements", func(t *testing.T) {
		// Проверка слайса с несколькими элементами.
		data := []int{10, 99, 3, 45, 2}
		expected := 99
		if got := maximum(data); got != expected {
			t.Errorf("Expected %d, got %d", expected, got)
		}
	})
}

// TestMaxChunks проверяет корректность параллельного поиска максимума
// с разделением слайса на CHUNKS частей.
func TestMaxChunks(t *testing.T) {
	t.Run("Empty slice", func(t *testing.T) {
		// Проверка, что для пустого слайса результатом будет 0.
		if got := maxChunks([]int{}); got != 0 {
			t.Errorf("Expected 0 for empty slice, got %d", got)
		}
	})

	t.Run("Known slice", func(t *testing.T) {
		// Слайс длиной 80 равномерно делится на CHUNKS = 8 по 10 элементов.
		// Максимум должен быть равен 79 (последний элемент).
		data := make([]int, 80)
		for i := range data {
			data[i] = i
		}
		expected := 79
		if got := maxChunks(data); got != expected {
			t.Errorf("Expected %d, got %d", expected, got)
		}
	})

	t.Run("Non-divisible length (83 elements)", func(t *testing.T) {
		// Проверка случая, когда длина слайса не делится на CHUNKS = 8.
		// 83 / 8 = 10, остаток 3. Эти 3 элемента должны попасть в последний чанк.
		// Максимум помещён в самый конец, чтобы убедиться, что он не теряется.
		data := make([]int, 83)
		for i := range data {
			data[i] = i
		}
		expected := 82
		if got := maxChunks(data); got != expected {
			t.Errorf("Expected %d, got %d", expected, got)
		}
	})
}
