package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yarsoleg/task-5/pkg/conveyer"
	"github.com/yarsoleg/task-5/pkg/handlers"
)

func main() {
	conv, err := conveyer.New(10)
	if err != nil {
		log.Fatal(err)
	}

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep1", "sep2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep1", "sep2"}, "output")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		if err := conv.Run(ctx); err != nil {
			log.Println("Conveyer stopped:", err)
		}
	}()

	for i := 0; i < 5; i++ {
		if err := conv.Send("input", fmt.Sprintf("data%d", i)); err != nil {
			log.Fatal(err)
		}
	}

	time.Sleep(500 * time.Millisecond)

	for i := 0; i < 5; i++ {
		res, err := conv.Recv("output")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Received:", res)
	}
}
