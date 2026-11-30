package conveyer

import (
	"context"
	"sync"
)

type conveyer interface {
	RegisterDecorator(
		handlerFn func(
			ctx context.Context,
			input chan string,
			output chan string,
		) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handlerFn func(
			ctx context.Context,
			inputs []chan string,
			output chan string,
		) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handlerFn func(
			ctx context.Context,
			input chan string,
			outputs []chan string,
		) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type handlerFunc func(ctx context.Context) error

type myConveyer struct {
	mutex     sync.RWMutex
	size      int
	channels  map[string]chan string
	handlers  []handlerFunc
	stopCh    chan struct{}
	sendersWG sync.WaitGroup
	closeOnce sync.Once
	closed    bool
}
