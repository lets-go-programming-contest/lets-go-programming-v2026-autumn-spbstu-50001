package main

import (
	"errors"
	"fmt"

	"github.com/yarsoleg/task-2-2/internal/minheap"
)

var (
	ErrDishesCount     = errors.New("invalid dishes count")
	ErrPreferenceCount = errors.New("invalid preference number")
)

func main() {
	var dishesCount int
	if _, err := fmt.Scan(&dishesCount); err != nil || dishesCount < 1 {
		fmt.Println("Error:", ErrDishesCount)

		return
	}

	ratings := make([]int, dishesCount)
	for i := range dishesCount {
		if _, err := fmt.Scan(&ratings[i]); err != nil {
			fmt.Println("Error: invalid rating format")

			return
		}
	}

	var preference int
	if _, err := fmt.Scan(&preference); err != nil || preference < 1 || preference > dishesCount {
		fmt.Println("Error:", ErrPreferenceCount)

		return
	}

	dishHeap := minheap.New()

	for _, rating := range ratings {
		dishHeap.Push(rating)

		if dishHeap.Len() > preference {
			if _, err := dishHeap.Pop(); err != nil {
				fmt.Println("Error:", err)

				return
			}
		}
	}

	result, err := dishHeap.Pop()
	if err != nil {
		fmt.Println("Error:", err)

		return
	}

	fmt.Println(result)
}
