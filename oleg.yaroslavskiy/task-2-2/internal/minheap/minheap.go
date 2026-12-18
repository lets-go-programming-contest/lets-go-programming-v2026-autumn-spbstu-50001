package minheap

import (
	"container/heap"
	"errors"
)

var ErrHeapIsEmpty = errors.New("cannot pop from an empty heap")

type minHeap []int

func (h *minHeap) Len() int {
	return len(*h)
}

func (h *minHeap) Less(i, j int) bool {
	return (*h)[i] < (*h)[j]
}

func (h *minHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *minHeap) Push(x any) {
	if v, ok := x.(int); ok {
		*h = append(*h, v)
	}
}

func (h *minHeap) Pop() any {
	oldHeap := *h
	oldLength := len(oldHeap)
	lastElement := oldHeap[oldLength-1]
	*h = oldHeap[0 : oldLength-1]

	return lastElement
}

type Heap struct {
	inner minHeap
}

func New() *Heap {
	h := &Heap{
		inner: make(minHeap, 0),
	}
	heap.Init(&h.inner)

	return h
}

func (h *Heap) Push(x int) {
	heap.Push(&h.inner, x)
}

func (h *Heap) Pop() (int, error) {
	if h.inner.Len() == 0 {
		return 0, ErrHeapIsEmpty
	}

	value, ok := heap.Pop(&h.inner).(int)
	if !ok {
		return 0, ErrHeapIsEmpty
	}

	return value, nil
}

func (h *Heap) Len() int {
	return h.inner.Len()
}
