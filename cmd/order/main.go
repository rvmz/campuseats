// Package main is the CampusEats order service.
package main

import ( 
	"log/slog"
	//"net/http"
	//"errors"
	//"time"
	"context"
	"syscall"
	"os/signal"
)

// main starts the order gRPC server and the outbox publisher.
// Session 1: load config, log, block until SIGINT/SIGTERM.
// Session 3: docs/session-03.md. Open one pgx pool in main and pass it in.
// Session 4: docs/session-04.md. Listen on GRPC_ADDR and shut down with GracefulStop.
// Session 6: run the publisher until the root context is cancelled.
// Session 9: serve /healthz and /readyz on HEALTH_ADDR.
import "campuseats/internal/platform/config"
import "campuseats/internal/platform/logx"

func main() {
	// Config
	config, status := config.Load();
	_ = config;

	if status != nil {
		slog.Info("Failed to load config.")
	}

	// Logger
	log := logx.New("kitchen")
	_ = log;

	// Make goroutine stop if OS signale for termination is recieved.
	routine, stop :=
		signal.NotifyContext(context.Background(), 
		syscall.SIGINT, 
		syscall.SIGTERM)
	defer stop();
	// "Event Loop"
	{
		go func() {
			log.Info("Doing absolutely nothing.")
		}()
		// ... What are we doing?
		<-routine.Done()
	}

}
