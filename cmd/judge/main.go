// Command judge is the hook of the user's judge agent in Claude Code. It reads a hook's input and is given the user's
// commandments.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/smantic/dotfiles/judge"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := judge.Run(ctx, os.Args[1:], judge.Options{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr})
	stop()
	os.Exit(code)
}
