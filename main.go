package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements генерирует слайс заданной длины из случайных положительных чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	// Используем собственный генератор с сидом
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, size)
	for i := range data {
		data[i] = rng.Intn(10_000_000) + 1 // только положительные числа > 0
	}
	return data
}

// maximum находит максимальное значение в слайсе. Возвращает 0 для пустого слайса.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks делит слайс на CHUNKS частей, находит максимум в каждой из них и затем среди них.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var wg sync.WaitGroup
	chunkSize := len(data) / CHUNKS
	maxValues := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start := i * chunkSize
			end := start + chunkSize
			// последний чанк может включать остаток
			if i == CHUNKS-1 {
				end = len(data)
			}
			max := data[start]
			for _, v := range data[start+1 : end] {
				if v > max {
					max = v
				}
			}
			maxValues[i] = max
		}(i)
	}

	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max, elapsed)
}
