package handlers

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrCantDecorate = errors.New("can't be decorated")
	ErrEmptyChannel = errors.New("empty channel")
)

const (
	DecoratedPrefix     = "decorated: "
	NoDecoratorMarker   = "no decorator"
	NoMultiplexerMarker = "no multiplexer"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, NoDecoratorMarker) {
				return ErrCantDecorate
			}

			if !strings.HasPrefix(data, DecoratedPrefix) {
				data = DecoratedPrefix + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrEmptyChannel
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			outCh := outputs[index%len(outputs)]
			index++

			select {
			case outCh <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		for _, in := range inputs {
			select {
			case data, ok := <-in:
				if !ok {
					continue
				}
				if strings.Contains(data, NoMultiplexerMarker) {
					continue
				}

				select {
				case output <- data:
				case <-ctx.Done():
					return nil
				}
			default:
				continue
			}
		}
	}
}
