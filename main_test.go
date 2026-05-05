package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int // ожидаемая длина слайса
	}{
		{
			name: "Positive size",
			size: 123,
			want: 123,
		},
		{
			name: "Zero size",
			size: 0,
			want: 0,
		},
		{
			name: "Negative size",
			size: -25,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			assert.Equal(t, len(got), tt.want, "generateRandomElements() returned slice of length %v, want %v", len(got), tt.want)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Normal slice",
			data: []int{1, 33, 66, 777, 27},
			want: 777,
		},
		{
			name: "Empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "Single element",
			data: []int{13},
			want: 13,
		},
		{
			name: "All identical elements",
			data: []int{8, 8, 8, 8},
			want: 8,
		},
		{
			name: "Negative elements",
			data: []int{-11, -25, -55, -7},
			want: -7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, got, tt.want, "maximum() = %v, want %v", got, tt.want)
		})
	}
}

func TestMaximumEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		// Максимум в начале
		{
			name: "Maximum at the beginning",
			data: []int{100, 1, 2, 3},
			want: 100,
		},

		// Максимум в конце
		{
			name: "Maximum at the end",
			data: []int{1, 2, 3, 100},
			want: 100,
		},

		// Перевёрнутый порядок
		{
			name: "Reversed order",
			data: []int{5, 4, 3, 2, 1},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, got, tt.want, "maximum() = %v, want %v", got, tt.want)
		})
	}
}

// Тест стабильности: многократный запуск
func TestStability(t *testing.T) {
	data := []int{1, 5, 3, 9, 2}
	expected := 9

	// Запускаем тест 10 раз
	for i := 0; i < 10; i++ {
		got := maximum(data)
		assert.Equal(t, got, expected, "Test %d: maximum() = %v, want %v", i, got, expected)
	}
}

// Тест гонки данных (data race) — запускается командой: go test -race
func TestDataRace(t *testing.T) {
	data := generateRandomElements(1000)

	var results []int
	ch := make(chan int, 8) // буферный канал для результатов

	// Запускаем горутины с копией индекса, чтобы избежать гонки
	for i := 0; i < 8; i++ {
		go func(idx int) { // передаём индекс как параметр
			chunk := data[idx*len(data)/8 : (idx+1)*len(data)/8]
			ch <- maximum(chunk)
		}(i) // передаём текущее значение i
	}

	// Даём немного времени для выполнения горутин (временное решение)
	time.Sleep(100 * time.Millisecond)

	// Собираем результаты с проверкой на закрытие канала
	for i := 0; i < 8; i++ {
		select {
		case val := <-ch:
			results = append(results, val)
		default:
			t.Fatal("Channel is blocked, no data received") // если чанн завис
		}
	}

	close(ch) // закрываем чанн для хорошей практики

	finalMax := maximum(results) // финальный максимум из частичных результатов
	expected := maximum(data)    // ожидаемый максимум

	assert.Equal(t, finalMax, expected, "Final max %v doesn't match expected %v", finalMax, expected)
}
