package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nuvotlyuba/pet_auth/internal/server"
)

func InitAndRun(ctx context.Context) error {

	cfg := server.NewConfig()

	srv := server.New(cfg.Server)
	go func() {
		if err := srv.Start(); err != nil {
			log.Println("server error: %w", err)
		}
	}()

	<-watch()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

func watch() <-chan os.Signal {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-interrupt
		signal.Stop(interrupt)
		close(interrupt)
	}()

	return interrupt
}
