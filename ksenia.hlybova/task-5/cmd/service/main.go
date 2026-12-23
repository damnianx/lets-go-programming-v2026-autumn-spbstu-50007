package main

import (
	"context"
	"fmt"
	"time"

	"github.com/damnianx/task-5/pkg/conveyor"
	"github.com/damnianx/task-5/pkg/handlers"
)

func main() {
	conv := conveyor.New(10)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"sep1", "sep2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"sep1", "sep2"}, "out")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		err := conv.Run(ctx)
		if err != nil {
			fmt.Println("Run finished with error:", err)
		}
	}()

	time.Sleep(100 * time.Millisecond)
	_ = conv.Send("in", "hello")
	_ = conv.Send("in", "world")
	fmt.Println("Recv:", mustRecv(conv, "out"))
	fmt.Println("Recv:", mustRecv(conv, "out"))
}

func mustRecv(conv conveyor.Conveyor, channelName string) string {
	res, err := conv.Recv(channelName)
	if err != nil {
		return err.Error()
	}

	return res
}
