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

	emptyLen     = 0
	initialIndex = 0
)

var (
	errCantBeDecorated = errors.New("can't be decorated")
	errNilChannel      = errors.New("nil channel")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	if input == nil || output == nil {
		return errNilChannel
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			result, err := decorateString(data)
			if err != nil {
				return err
			}

			if !sendWithContext(ctx, output, result) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if err := validateChannelSlice(input, outputs); err != nil {
		return err
	}

	index := initialIndex

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			if len(outputs) == emptyLen {
				continue
			}

			targetChan := outputs[index%len(outputs)]
			index++

			if !sendWithContext(ctx, targetChan, data) {
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if err := validateChannelSlice(output, inputs); err != nil {
		return err
	}

	var waitGroup sync.WaitGroup

	for _, inChan := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()
			forwardInput(ctx, inChan, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func decorateString(data string) (string, error) {
	if strings.Contains(data, noDecoratorMarker) {
		return "", errCantBeDecorated
	}

	if strings.HasPrefix(data, decoratedPrefix) {
		return data, nil
	}

	return decoratedPrefix + data, nil
}

func validateChannelSlice(single chan string, slice []chan string) error {
	if single == nil {
		return errNilChannel
	}

	for _, channel := range slice {
		if channel == nil {
			return errNilChannel
		}
	}

	return nil
}

func forwardInput(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		if ctx.Err() != nil {
			return
		}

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

			if !sendWithContext(ctx, output, data) {
				return
			}
		}
	}
}

func sendWithContext(ctx context.Context, output chan<- string, value string) bool {
	select {
	case output <- value:
		return true
	case <-ctx.Done():
		return false
	}
}
