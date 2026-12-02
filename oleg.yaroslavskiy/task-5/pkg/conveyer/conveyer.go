package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrEmptyBuffer  = errors.New("buffer size cannot be negative")
)

const Undefined = "undefined"

type Conveyer interface {
	RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input, output string)
	RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string)
	RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string)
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

func New(size int) (Conveyer, error) {
	if size < 0 {
		return nil, ErrEmptyBuffer
	}

	return &conveyer{
		channels: make(map[string]chan string),
		workers:  make([]func(ctx context.Context) error, 0),
		bufSize:  size,
	}, nil
}

func (c *conveyer) getOrCreateChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := make(chan string, c.bufSize)
	c.channels[name] = ch

	return ch
}

func (c *conveyer) RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input, output string) {
	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *conveyer) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	inChans := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChans[i] = c.getOrCreateChannel(name)
	}
	outCh := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inChans, outCh)
	})
}

func (c *conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	inCh := c.getOrCreateChannel(input)
	outChans := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChans[i] = c.getOrCreateChannel(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChans)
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
		w := worker
		group.Go(func() error {
			return w(groupCtx)
		})
	}

	defer c.shutdown()

	err := group.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}

func (c *conveyer) shutdown() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.channels {
		close(ch)
	}
}

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	ch <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, opened := <-ch
	if !opened {
		return Undefined, nil
	}

	return val, nil
}
