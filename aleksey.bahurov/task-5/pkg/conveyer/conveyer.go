package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

const (
	undefinedValue  = "undefined"
	errMsgRunFailed = "conveyer run failed"
	msgNilHandler   = "conveyer: nil handler"

	minChanSize   = 0
	senderWGDelta = 1
)

var (
	errChanNotFound = errors.New("chan not found")
	errChanClosed   = errors.New("chan closed")
	errAlreadyRun   = errors.New("conveyer already run")
)

type handlerFunc func(ctx context.Context) error

type myConveyer struct {
	mutex     sync.RWMutex
	size      int
	channels  map[string]chan string
	handlers  []handlerFunc
	stopCh    chan struct{}
	sendersWG sync.WaitGroup
	closed    bool
	started   atomic.Bool
}

func New(size int) *myConveyer {
	if size < minChanSize {
		size = minChanSize
	}

	return &myConveyer{
		mutex:     sync.RWMutex{},
		size:      size,
		channels:  make(map[string]chan string),
		handlers:  make([]handlerFunc, 0),
		stopCh:    make(chan struct{}),
		sendersWG: sync.WaitGroup{},
		closed:    false,
	}
}

func (conv *myConveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	if handlerFn == nil {
		panic(msgNilHandler)
	}

	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChan := conv.getOrCreateChannelLocked(input)
	outChan := conv.getOrCreateChannelLocked(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inChan, outChan)
	})
}

func (conv *myConveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	if handlerFn == nil {
		panic(msgNilHandler)
	}

	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, conv.getOrCreateChannelLocked(name))
	}

	outChan := conv.getOrCreateChannelLocked(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inChans, outChan)
	})
}

func (conv *myConveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	if handlerFn == nil {
		panic(msgNilHandler)
	}

	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChan := conv.getOrCreateChannelLocked(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, conv.getOrCreateChannelLocked(name))
	}

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inChan, outChans)
	})
}

func (conv *myConveyer) Run(ctx context.Context) error {
	if !conv.started.CompareAndSwap(false, true) {
		return errAlreadyRun
	}

	defer conv.shutdown()

	conv.mutex.RLock()
	handlers := make([]handlerFunc, len(conv.handlers))
	copy(handlers, conv.handlers)
	conv.mutex.RUnlock()

	group, groupCtx := errgroup.WithContext(ctx)

	if len(handlers) == 0 {
		<-groupCtx.Done()

		return nil
	}

	for _, handler := range handlers {
		group.Go(func() error {
			return handler(groupCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("%s: %w", errMsgRunFailed, err)
	}

	return nil
}

func (conv *myConveyer) Send(input string, data string) error {
	conv.mutex.RLock()

	channel, exists := conv.channels[input]
	if !exists {
		conv.mutex.RUnlock()

		return fmt.Errorf("%s: %w", input, errChanNotFound)
	}

	if conv.closed {
		conv.mutex.RUnlock()

		return fmt.Errorf("%s: %w", input, errChanClosed)
	}

	conv.sendersWG.Add(senderWGDelta)
	conv.mutex.RUnlock()

	defer conv.sendersWG.Done()

	select {
	case channel <- data:
		return nil
	case <-conv.stopCh:
		return fmt.Errorf("%s: %w", input, errChanClosed)
	}
}

func (conv *myConveyer) Recv(output string) (string, error) {
	conv.mutex.RLock()
	channel, exists := conv.channels[output]
	conv.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("%s: %w", output, errChanNotFound)
	}

	val, opened := <-channel
	if !opened {
		return undefinedValue, nil
	}

	return val, nil
}

func (conv *myConveyer) getOrCreateChannelLocked(name string) chan string {
	if channel, exists := conv.channels[name]; exists {
		return channel
	}

	channel := make(chan string, conv.size)
	conv.channels[name] = channel

	return channel
}

func (conv *myConveyer) shutdown() {
	conv.mutex.Lock()
	conv.closed = true
	close(conv.stopCh)
	conv.mutex.Unlock()

	conv.sendersWG.Wait()

	conv.mutex.Lock()

	for _, channel := range conv.channels {
		close(channel)
	}

	conv.mutex.Unlock()
}
