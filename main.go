package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gcommit/cmd"
)

func main() {
	// Create a context that can be cancelled on interrupt signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\n🛑 Received interrupt signal, shutting down gracefully...\n")
		cancel()
	}()

	if err := cmd.ExecuteWithContext(ctx); err != nil {
		if ctx.Err() == context.Canceled {
			fmt.Fprintf(os.Stderr, "Operation cancelled\n")
			os.Exit(130) // Standard exit code for SIGINT
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
