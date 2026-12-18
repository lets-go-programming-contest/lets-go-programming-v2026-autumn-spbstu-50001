package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrAlreadyStarted  = errors.New("conveyer already started")
	ErrConveyerStopped = errors.New("conveyer is stopped")
)

type handlerFn func(context.Context) error

type conveyer interface {
	RegisterDecorator(
		handler func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)

	RegisterMultiplexer(
		handler func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)

	RegisterSeparator(
		handler func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Conveyer)(nil)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handlerFn
	started  bool
	stopped  bool
	done     chan struct{}
	sendWG   sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]handlerFn, 0),
		started:  false,
		stopped:  false,
		done:     make(chan struct{}),
		sendWG:   sync.WaitGroup{},
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[name]
	if exists {
		return channel
	}

	channel = make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getOrCreateChannel(input)
	outputChannel := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, len(inputs))

	for index, name := range inputs {
		inputChannels[index] = c.getOrCreateChannel(name)
	}

	outputChannel := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getOrCreateChannel(input)
	outputChannels := make([]chan string, len(outputs))

	for index, name := range outputs {
		outputChannels[index] = c.getOrCreateChannel(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()

	c.sendWG.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return ErrAlreadyStarted
	}

	c.started = true
	handlers := append([]handlerFn(nil), c.handlers...)

	c.mu.Unlock()

	if len(handlers) == 0 {
		close(c.done)
		c.closeChannels()

		return nil
	}

	runError := c.runHandlers(ctx, handlers)

	close(c.done)
	c.closeChannels()

	return runError
}

func (c *Conveyer) runHandlers(
	ctx context.Context,
	handlers []handlerFn,
) error {
	runContext, cancel := context.WithCancel(ctx)
	defer cancel()

	errorChannel := make(chan error, len(handlers))
	handlersDone := make(chan struct{})

	var waitGroup sync.WaitGroup

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(currentHandler handlerFn) {
			defer waitGroup.Done()

			if err := currentHandler(runContext); err != nil {
				select {
				case errorChannel <- err:
				default:
				}
			}
		}(handler)
	}

	go func() {
		waitGroup.Wait()
		close(handlersDone)
	}()

	var runError error

	select {
	case <-ctx.Done():
		runError = nil

	case runError = <-errorChannel:
		cancel()

	case <-handlersDone:
		select {
		case runError = <-errorChannel:
		default:
			runError = nil
		}
	}

	cancel()
	waitGroup.Wait()

	if ctx.Err() != nil {
		return nil
	}

	return runError
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return ErrChanNotFound
	}

	if c.stopped {
		c.mu.Unlock()

		return ErrConveyerStopped
	}

	c.sendWG.Add(1)
	c.mu.Unlock()

	defer c.sendWG.Done()

	select {
	case <-c.done:
		return ErrConveyerStopped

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

	value, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return value, nil
}
