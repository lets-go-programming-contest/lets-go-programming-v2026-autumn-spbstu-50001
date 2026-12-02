package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

var ErrChanNotFound = errors.New("chan not found")

const Undefined = "undefined"

type HandlerFunc func(ctx context.Context, input chan string, output chan string) error

type MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

type SeparatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

// Делаем структуру публичной, чтобы тесты могли её использовать
type Conveyer struct {
	mu       sync.RWMutex
	channels map[string]chan string
	workers  []func(ctx context.Context) error
	bufSize  int
}

// Возвращаем указатель на конкретную структуру
func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		workers:  make([]func(ctx context.Context) error, 0),
		bufSize:  size,
	}
}

// Далее все методы остаются как были, только получатель *Conveyer
