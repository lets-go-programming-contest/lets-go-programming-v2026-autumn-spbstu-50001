package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	noDecoratorMark = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var ErrNoDecorator = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorator stopped: %w", ctx.Err())

		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, noDecoratorMark) {
				return fmt.Errorf("%q: %w", value, ErrNoDecorator)
			}

			if !strings.HasPrefix(value, decoratorPrefix) {
				value = decoratorPrefix + value
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("decorator stopped: %w", ctx.Err())

			case output <- value:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator stopped: %w", ctx.Err())

		case value, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator stopped: %w", ctx.Err())

			case outputs[index] <- value:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var waitGroup sync.WaitGroup

	for _, inputChannel := range inputs {
		waitGroup.Add(1)

		go func(currentInput chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case value, ok := <-currentInput:
					if !ok {
						return
					}

					if strings.Contains(value, noMultiplexer) {
						continue
					}

					select {
					case <-ctx.Done():
						return

					case output <- value:
					}
				}
			}
		}(inputChannel)
	}

	waitGroup.Wait()

	if ctx.Err() != nil {
		return fmt.Errorf("multiplexer stopped: %w", ctx.Err())
	}

	return nil
}
