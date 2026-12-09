package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type handlerFn func(context.Context) error

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)

	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)

	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handlerFn
	started  bool
	done     chan struct{}
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]handlerFn, 0),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, exists := c.channels[name]
	if exists {
		return ch
	}

	ch = make(chan string, c.size)
	c.channels[name] = ch

	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreateChannel(input)
	out := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	in := make([]chan string, len(inputs))

	for i, name := range inputs {
		in[i] = c.getOrCreateChannel(name)
	}

	out := c.getOrCreateChannel(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreateChannel(input)
	out := make([]chan string, len(outputs))

	for i, name := range outputs {
		out[i] = c.getOrCreateChannel(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()
		return errors.New("conveyer already started")
	}

	c.started = true
	handlers := append([]handlerFn(nil), c.handlers...)

	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))

	var wg sync.WaitGroup

	for _, handler := range handlers {
		wg.Add(1)

		go func(fn handlerFn) {
			defer wg.Done()

			if err := fn(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(handler)
	}

	var runErr error

	select {
	case <-ctx.Done():
		runErr = ctx.Err()
	case runErr = <-errCh:
	}

	cancel()
	close(c.done)

	wg.Wait()

	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	if errors.Is(runErr, context.Canceled) {
		return nil
	}

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	ch, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()
		return ErrChanNotFound
	}

	select {
	case <-c.done:
		c.mu.RUnlock()
		return errors.New("conveyer is stopped")
	case ch <- data:
		c.mu.RUnlock()
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	value, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return value, nil
}

var _ conveyer = (*Conveyer)(nil)
