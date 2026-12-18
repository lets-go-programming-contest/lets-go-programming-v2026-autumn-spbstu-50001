package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

const Undefined = "undefined"

type (
	HandlerFunc     func(ctx context.Context, input chan string, output chan string) error
	MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error
	SeparatorFunc   func(ctx context.Context, input chan string, outputs []chan string) error
)

type Conveyer struct {
	mu        sync.RWMutex
	channels  map[string]chan string
	workers   []func(ctx context.Context) error
	bufSize   int
	closed    bool
	stopCh    chan struct{}
	sendersWG sync.WaitGroup
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		workers:   make([]func(ctx context.Context) error, 0),
		bufSize:   size,
		closed:    false,
		stopCh:    make(chan struct{}),
		sendersWG: sync.WaitGroup{},
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChannelLocked(name string) chan string {
	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.bufSize)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(handler HandlerFunc, input, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannelLocked(input)
	outCh := c.getOrCreateChannelLocked(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(handler MultiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChannelLocked(name))
	}

	outCh := c.getOrCreateChannelLocked(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(handler SeparatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannelLocked(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChannelLocked(name))
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer c.shutdown()

	group, groupCtx := errgroup.WithContext(runCtx)

	c.mu.RLock()
	workers := append([]func(ctx context.Context) error(nil), c.workers...)
	c.mu.RUnlock()

	for _, worker := range workers {
		group.Go(func() error {
			return worker(groupCtx)
		})
	}

	err := group.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("conveyer run: %w", err)
	}

	return nil
}

func (c *Conveyer) shutdown() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		close(c.stopCh)
		c.mu.Unlock()

		c.sendersWG.Wait()

		c.mu.Lock()
		for _, channel := range c.channels {
			close(channel)
		}
		c.mu.Unlock()
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	closed := c.closed

	if !exists || closed {
		c.mu.RUnlock()

		if !exists {
			return fmt.Errorf("%w: %s", ErrChanNotFound, input)
		}

		return fmt.Errorf("%w: %s", ErrConveyerClosed, input)
	}

	c.sendersWG.Add(1)
	c.mu.RUnlock()

	defer c.sendersWG.Done()

	select {
	case channel <- data:
		return nil
	case <-c.stopCh:
		return fmt.Errorf("%w: %s", ErrConveyerClosed, input)
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	value, opened := <-channel
	if !opened {
		return Undefined, nil
	}

	return value, nil
}
