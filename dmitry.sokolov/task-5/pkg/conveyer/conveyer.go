package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	handlers  []handlerFunc
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  nil,
		closeOnce: sync.Once{},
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
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := make([]handlerFunc, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(runHandler handlerFunc) {
			defer waitGroup.Done()

			if err := runHandler(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(handler)
	}

	waitGroup.Wait()
	c.closeChannels()

	return firstErr
}

func (c *Conveyer) closeChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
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
		return Undefined, nil
	}

	return val, nil
}
