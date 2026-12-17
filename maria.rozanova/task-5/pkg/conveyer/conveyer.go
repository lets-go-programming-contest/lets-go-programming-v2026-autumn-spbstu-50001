package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	lock     sync.RWMutex
	channels map[string]chan string
	tasks    []func(ctx context.Context) error
	stopCh   chan struct{}
	stopped  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		lock:     sync.RWMutex{},
		channels: make(map[string]chan string),
		tasks:    make([]func(ctx context.Context) error, 0),
		stopCh:   make(chan struct{}),
		stopped:  false,
	}
}

func (conv *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	conv.lock.Lock()
	defer conv.lock.Unlock()

	inChan := conv.channelLocked(input)
	outChan := conv.channelLocked(output)

	conv.tasks = append(conv.tasks, func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	conv.lock.Lock()
	defer conv.lock.Unlock()

	inChans := conv.channelsLocked(inputs)
	outChan := conv.channelLocked(output)

	conv.tasks = append(conv.tasks, func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (conv *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	conv.lock.Lock()
	defer conv.lock.Unlock()

	inChan := conv.channelLocked(input)
	outChans := conv.channelsLocked(outputs)

	conv.tasks = append(conv.tasks, func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}

func (conv *Conveyer) Run(ctx context.Context) error {
	conv.lock.RLock()
	tasks := make([]func(ctx context.Context) error, len(conv.tasks))
	copy(tasks, conv.tasks)
	conv.lock.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		runErr    error
	)

	for _, job := range tasks {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := job(runCtx); err != nil {
				errOnce.Do(func() {
					runErr = err

					cancel()
				})
			}
		}()
	}

	if len(tasks) == 0 {
		<-runCtx.Done()
	}

	waitGroup.Wait()
	conv.shutdown()

	return runErr
}

func (conv *Conveyer) Send(input string, data string) error {
	conv.lock.RLock()
	defer conv.lock.RUnlock()

	channel, found := conv.channels[input]
	if !found {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	if conv.stopped {
		return ErrConveyerStopped
	}

	select {
	case channel <- data:
		return nil
	case <-conv.stopCh:
		return ErrConveyerStopped
	}
}

func (conv *Conveyer) Recv(output string) (string, error) {
	conv.lock.RLock()
	channel, found := conv.channels[output]
	conv.lock.RUnlock()

	if !found {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	data, opened := <-channel
	if !opened {
		return undefinedValue, nil
	}

	return data, nil
}

func (conv *Conveyer) channelLocked(name string) chan string {
	channel, found := conv.channels[name]
	if !found {
		channel = make(chan string, conv.size)
		conv.channels[name] = channel
	}

	return channel
}

func (conv *Conveyer) channelsLocked(names []string) []chan string {
	result := make([]chan string, 0, len(names))

	for _, name := range names {
		result = append(result, conv.channelLocked(name))
	}

	return result
}

func (conv *Conveyer) shutdown() {
	close(conv.stopCh)

	conv.lock.Lock()
	defer conv.lock.Unlock()

	conv.stopped = true

	for _, channel := range conv.channels {
		close(channel)
	}
}
