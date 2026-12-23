package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix     = "decorated: "
	noDecoratorMarker   = "no decorator"
	noMultiplexerMarker = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			if strings.Contains(data, noDecoratorMarker) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}

			if !deliver(ctx, output, data) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	position := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			target := outputs[position%len(outputs)]
			position++

			if !deliver(ctx, target, data) {
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, opened := <-input:
					if !opened {
						return
					}

					if strings.Contains(data, noMultiplexerMarker) {
						continue
					}

					if !deliver(ctx, output, data) {
						return
					}
				}
			}
		}()
	}

	waitGroup.Wait()

	return nil
}

func deliver(ctx context.Context, target chan string, value string) bool {
	select {
	case target <- value:
		return true
	case <-ctx.Done():
		return false
	}
}
