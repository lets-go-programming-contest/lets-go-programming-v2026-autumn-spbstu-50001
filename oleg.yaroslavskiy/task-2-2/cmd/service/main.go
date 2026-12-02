package main

import (
	"container/heap"
	"errors"
	"fmt"
)

var (
	ErrDishesCount     = errors.New("invalid dishes count")
	ErrPreferenceCount = errors.New("invalid preference number")
	ErrHeapIsEmpty     = errors.New("cannot pop from an empty heap")
)

type minHeap []int

func (h *minHeap) Len() int {
	return len(*h)
}

func (h *minHeap) Less(i, j int) bool {
	if i < 0 || i >= len(*h) || j < 0 || j >= len(*h) {
		return false
	}

	return (*h)[i] < (*h)[j]
}

func (h *minHeap) Swap(i, j int) {
	if i < 0 || i >= len(*h) || j < 0 || j >= len(*h) {
		return
	}

	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *minHeap) Push(x any) {
	value, ok := x.(int)
	if !ok {
		panic(fmt.Sprintf("minHeap: expected int, got %T", x))
	}

	*h = append(*h, value)
}

func (h *minHeap) Pop() any {
	oldHeap := *h
	oldLength := len(oldHeap)

	if oldLength == 0 {
		return nil
	}

	lastElement := oldHeap[oldLength-1]
	*h = oldHeap[0 : oldLength-1]

	return lastElement
}

func (h *minHeap) SafePop() (int, error) {
	if h.Len() == 0 {
		return 0, ErrHeapIsEmpty
	}

	val, ok := heap.Pop(h).(int)
	if !ok {
		return 0, ErrHeapIsEmpty
	}

	return val, nil
}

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

	dishHeap := &minHeap{}
	heap.Init(dishHeap)

	for _, rating := range ratings {
		heap.Push(dishHeap, rating)

		if dishHeap.Len() > preference {
			_, err := dishHeap.SafePop()
			if err != nil {
				fmt.Println("Error:", err)

				return
			}
		}
	}

	result, err := dishHeap.SafePop()
	if err != nil {
		fmt.Println("Error:", err)

		return
	}

	fmt.Println(result)
}
