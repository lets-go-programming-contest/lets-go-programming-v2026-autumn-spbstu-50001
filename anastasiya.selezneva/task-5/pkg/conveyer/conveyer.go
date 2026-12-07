package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size int

	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in, out := c.channel(input), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, id := range inputs {
		ins = append(ins, c.channel(id))
	}

	out := c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.channel(input)

	outs := make([]chan string, 0, len(outputs))
	for _, id := range outputs {
		outs = append(outs, c.channel(id))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg      sync.WaitGroup
		errOnce sync.Once
		runErr  error
	)

	for _, handler := range c.handlers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := handler(ctx); err != nil {
				errOnce.Do(func() {
					runErr = err
					cancel()
				})
			}
		}()
	}

	<-ctx.Done()
	wg.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.channels {
		close(ch)
	}

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	ch, err := c.find(input)
	if err != nil {
		return err
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, err := c.find(output)
	if err != nil {
		return "", err
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}

	return data, nil
}

func (c *Conveyer) channel(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[id]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[id] = ch
	}

	return ch
}

func (c *Conveyer) find(id string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.channels[id]
	if !ok {
		return nil, ErrChanNotFound
	}

	return ch, nil
}
