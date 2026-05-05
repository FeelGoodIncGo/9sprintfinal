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
		return nil
	}

	data := make([]int, size)
	for i := 0; i < size; i++ {
		// Генерируем случайные положительные числа
		data[i] = rand.Int()
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, v := range data[1:] {
		if v > maxValue {
			maxValue = v
		}
	}
	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}

	maxS := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			start := index * chunkSize
			end := start + chunkSize

			if index == CHUNKS-1 {
				end = len(data)
			}

			maxS[index] = maximum(data[start:end])
		}(i)
	}

	wg.Wait()

	return maximum(maxS)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	startMulty := time.Now()
	maxMulty := maxChunks(data)
	elapsedMulty := time.Since(startMulty).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxMulty, elapsedMulty)
}
