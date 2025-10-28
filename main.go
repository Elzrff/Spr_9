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

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, size)

	for i := 0; i < size; i++ {
		data[i] = r.Intn(size)
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	chunkSize := len(data) / CHUNKS
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	maxVal := make([]int, 0, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		go func(chunkIndex int) {
			defer wg.Done()

			start := chunkIndex * chunkSize
			end := start + chunkSize

			if chunkIndex == CHUNKS-1 {
				end = len(data)
			}

			if start < len(data) {
				chunkMax := data[start]
				for j := start; j < end && j < len(data); j++ {
					if data[j] > chunkMax {
						chunkMax = data[j]
					}
				}

				mu.Lock()
				maxVal = append(maxVal, chunkMax)
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()

	return maximum(maxVal)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
