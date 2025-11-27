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
	if size < 1 {
		return []int{}
	}

	seed := time.Now().Unix()
	rnd := rand.New(rand.NewSource(seed))
	elements := make([]int, size)

	for i := range size {
		elements[i] = rnd.Int()
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxNumber := data[0]

	for _, number := range data {
		maxNumber = max(maxNumber, number)
	}

	return maxNumber
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup

	chunkSize := len(data) / CHUNKS
	chunkResult := make([]int, CHUNKS)

	for chunk := range CHUNKS {
		var slice []int

		if chunk == CHUNKS-1 {
			slice = data[chunkSize*chunk:]
		} else {
			slice = data[chunkSize*chunk : chunkSize*(chunk+1)]
		}

		wg.Add(1)
		go func(wg *sync.WaitGroup, slice []int, result *int) {
			defer wg.Done()

			*result = maximum(slice)
		}(&wg, slice, &chunkResult[chunk])
	}

	wg.Wait()

	maximumValue := maximum(chunkResult)

	return maximumValue
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	max := maximum(data)
	elapsed := time.Since(startTime).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(startTime).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
