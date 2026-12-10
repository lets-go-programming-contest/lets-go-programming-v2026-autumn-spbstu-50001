package minheap

import (
	"container/heap"
	"errors"
)

var ErrHeapIsEmpty = errors.New("cannot pop from an empty heap")

type MinHeap []int

func (h *MinHeap) Len() int {
	return len(*h)
}

func (h *MinHeap) Less(i, j int) bool {
	return (*h)[i] < (*h)[j]
}

func (h *MinHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *MinHeap) Push(x any) {
	value, ok := x.(int)
	if !ok {
		return
	}

	*h = append(*h, value)
}

func (h *MinHeap) Pop() any {
	oldHeap := *h
	oldLength := len(oldHeap)
	lastElement := oldHeap[oldLength-1]
	*h = oldHeap[0 : oldLength-1]

	return lastElement
}

func (h *MinHeap) SafePop() (int, error) {
	if h.Len() == 0 {
		return 0, ErrHeapIsEmpty
	}

	val, ok := heap.Pop(h).(int)
	if !ok {
		return 0, ErrHeapIsEmpty
	}

	return val, nil
}
