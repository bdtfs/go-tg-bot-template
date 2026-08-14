package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bdtfs/go-tg-bot-template/internal/di"
)

var (
	appVersion = "v0.0.0"
	gitHash    = "unknown"
)

func main() { os.Exit(run()) }

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := di.Run(ctx, appVersion, gitHash); err != nil {
		log.Print(err)
		return 1
	}
	return 0
}
