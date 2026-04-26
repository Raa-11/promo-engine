package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type operation func(ctx context.Context) error

func gracefulShutdown(ctx context.Context, timeout time.Duration, ops map[string]operation) <-chan struct{} {
	wait := make(chan struct{})
	go func() {
		s := make(chan os.Signal, 1)

		signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		<-s

		slog.Info("shutting down...")

		timeoutFunc := time.AfterFunc(timeout, func() {
			slog.Info("timeout has been elapsed, force exit", "timeout_ms", timeout.Microseconds())
			os.Exit(0)
		})
		defer timeoutFunc.Stop()

		var wg sync.WaitGroup

		for key, op := range ops {
			wg.Add(1)
			innerOp := op
			innerKey := key
			go func() {
				defer wg.Done()
				slog.Info("cleaning up", "operation", innerKey)
				if err := innerOp(ctx); err != nil {
					slog.Error("clean up failed", "operation", innerKey, "error", err)
					return
				}
				slog.Info("shutdown gracefully", "operation", innerKey)
			}()
		}
		wg.Wait()
		close(wait)
	}()
	return wait
}
