// Package main is the CampusEats kitchen service.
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

// main starts the kitchen consumer.
// Session 1: load config, log, block until SIGINT/SIGTERM.
// Session 6: consume orders.v1 in group "kitchen" and log order.created.
// Session 7: accept only from status placed; commit the Kafka offset after a successful handle.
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
