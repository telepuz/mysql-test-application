package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/telepuz/mysql-test-application/internal/mysql"
)

type AppContext struct {
	RW *mysql.Mysql
	RO *mysql.Mysql
}

const sleepTimeout = 1000 * time.Millisecond

func (a *AppContext) Run() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		sig := <-ch
		slog.Info(fmt.Sprintf("Run(): Received signal: %v", sig))
		slog.Info("Run(): Shutdown signal received. Waiting for graceful stop...")

		cancel()
		time.Sleep(5 * time.Second)
		os.Exit(0)
	}()
	wg := sync.WaitGroup{}
	wg.Add(2)

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				wg.Done()
				return
			default:
				res, err := a.RW.Write(ctx)
				if err != nil {
					slog.Error(err.Error())
				} else {
					slog.Info(res)
				}
				time.Sleep(sleepTimeout)
			}
		}
	}(ctx)

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				wg.Done()
				return
			default:
				res, err := a.RO.Read(ctx)
				if err != nil {
					slog.Error(err.Error())
				} else {
					slog.Info(res)
				}
				time.Sleep(sleepTimeout)
			}
		}
	}(ctx)
	wg.Wait()
}
