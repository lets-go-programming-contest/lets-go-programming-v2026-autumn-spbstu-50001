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
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(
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
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(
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
		return fn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(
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
		return fn(ctx, inCh, outChs)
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
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, h := range handlers {
		wg.Add(1)
		go func(fn handlerFunc) {
			defer wg.Done()
			if err := fn(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(h)
	}

	wg.Wait()
	c.closeChannels()

	return firstErr
}

func (c *Conveyer) closeChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return Undefined, nil
	}

	return val, nil
}
