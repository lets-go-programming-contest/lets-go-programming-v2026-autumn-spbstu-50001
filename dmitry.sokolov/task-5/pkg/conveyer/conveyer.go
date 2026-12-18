package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrAlreadyRun   = errors.New("conveyer has already been started")
	ErrStopped      = errors.New("conveyer has stopped")
)

type handlerFunc func(ctx context.Context) error

type conveyerState uint8

const (
	configuring conveyerState = iota
	running
	stopped
)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	state    conveyerState
	channels map[string]chan string
	handlers []handlerFunc
	done     chan struct{}
	sends    sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		state:    configuring,
		channels: make(map[string]chan string),
		handlers: nil,
		done:     make(chan struct{}),
		sends:    sync.WaitGroup{},
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state != configuring {
		return
	}

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state != configuring {
		return
	}

	inChs := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChs = append(inChs, c.getOrCreateChan(name))
	}

	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state != configuring {
		return
	}

	inCh := c.getOrCreateChan(input)

	outChs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChs = append(outChs, c.getOrCreateChan(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.state != configuring {
		c.mu.Unlock()

		return ErrAlreadyRun
	}

	c.state = running
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	stopCallback := context.AfterFunc(runCtx, c.stopSending)
	defer stopCallback()

	results := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		go func() {
			results <- handler(runCtx)
		}()
	}

	var firstErr error

	for range c.handlers {
		if err := <-results; err != nil && firstErr == nil {
			firstErr = err

			cancel()
		}
	}

	c.stopSending()
	c.sends.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	if firstErr != nil {
		return fmt.Errorf("run conveyer: %w", firstErr)
	}

	return nil
}

func (c *Conveyer) stopSending() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state != stopped {
		c.state = stopped
		close(c.done)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return ErrChanNotFound
	}

	if c.state == stopped {
		c.mu.RUnlock()

		return ErrStopped
	}

	c.sends.Add(1)
	c.mu.RUnlock()
	defer c.sends.Done()

	select {
	case <-c.done:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, isOpen := <-channel
	if !isOpen {
		return undefined, nil
	}

	return val, nil
}
