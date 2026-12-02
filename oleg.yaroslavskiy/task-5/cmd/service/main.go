package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yarosleg/task-5/pkg/conveyer"
	"github.com/yarosleg/task-5/pkg/handlers"
)

const (
	bufferSize      = 10
	timeoutDuration = 2 * time.Second
	sleepDuration   = 500 * time.Millisecond
	itemsCount      = 5
)

func main() {
	conv := conveyer.New(bufferSize)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep1", "sep2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep1", "sep2"}, "output")

	ctx, cancel := context.WithTimeout(context.Background(), timeoutDuration)
	defer cancel()

	go func() {
		if err := conv.Run(ctx); err != nil {
			log.Printf("Conveyer stopped: %v", err)
		}
	}()

	for i := range itemsCount {
		if err := conv.Send("input", fmt.Sprintf("data%d", i)); err != nil {
			log.Printf("Send error: %v", err)

			return
		}
	}

	time.Sleep(sleepDuration)

	for range itemsCount {
		res, err := conv.Recv("output")
		if err != nil {
			log.Printf("Recv error: %v", err)

			return
		}

		log.Printf("Received: %s", res)
	}
}
