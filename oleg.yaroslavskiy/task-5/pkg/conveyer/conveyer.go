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

type Conveyer interface {
	RegisterDecorator(handler HandlerFunc, input, output string)
	RegisterMultiplexer(handler MultiplexerFunc, inputs []string, output string)
	RegisterSeparator(handler SeparatorFunc, input string, outputs []string)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	mu       sync.RWMutex
	channels map[string]chan string
	workers  []func(ctx context.Context) error
	bufSize  int
}

func New(size int) Conveyer {
	return &conveyer{
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		workers:  make([]func(ctx context.Context) error, 0),
		bufSize:  size,
	}
}

func (c *conveyer) getOrCreateChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.bufSize)
	c.channels[name] = channel

	return channel
}

func (c *conveyer) RegisterDecorator(handler HandlerFunc, input, output string) {
	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *conveyer) RegisterMultiplexer(handler MultiplexerFunc, inputs []string, output string) {
	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChannel(name))
	}

	outCh := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChans, outCh)
	})
}

func (c *conveyer) RegisterSeparator(handler SeparatorFunc, input string, outputs []string) {
	inCh := c.getOrCreateChannel(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChannel(name))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChans)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	group, groupCtx := errgroup.WithContext(runCtx)

	c.mu.RLock()
	workers := c.workers
	c.mu.RUnlock()

	for _, worker := range workers {
		workerFunc := worker

		group.Go(func() error {
			return workerFunc(groupCtx)
		})
	}

	defer c.shutdown()

	err := group.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("conveyer run: %w", err)
	}

	return nil
}

func (c *conveyer) shutdown() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	channel <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, opened := <-channel
	if !opened {
		return Undefined, nil
	}

	return val, nil
}
