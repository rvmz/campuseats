// Package main is the CampusEats public HTTP gateway.
package main

// It is apperent that Go was developed by Dennis Richie. 
// However that is apperent in a very bad light of obscure suntax.
import ( // WHY '(' is list initilizer??
	"log/slog"
	"net/http"
	"time"
	"context"
	"syscall"
	"errors"
	"os/signal"
)

// main starts the gateway.
// Session 1: see docs/session-01.md. Load config, build a JSON logger, serve GET /healthz, shut down on SIGINT/SIGTERM.
// Session 4: docs/session-04.md. Route /v1 to one order gRPC client for the life of the process.
// Session 5: docs/session-05.md. Authenticate every route except /healthz.
import "campuseats/internal/platform/config"
import "campuseats/internal/platform/logx"
import "campuseats/internal/gateway"

func main() {
	// Config
	config, status := config.Load();

	if status != nil {
		slog.Info("Failed to load config.")
	}

	// Logger
	log := logx.New("gateway")
	_ = log;

	// Server
	server := &http.Server {
		Addr: 				config.HTTPAddr,
		Handler:			gateway.NewMux(),
		ReadHeaderTimeout:	5 * time.Second,
	}
	
	// Make goroutine stop if OS signale for termination is recieved.
	routine, stop :=
		signal.NotifyContext(context.Background(), 
		syscall.SIGINT, 
		syscall.SIGTERM)
	defer stop();
	// "Event Loop"
	{
		go func() {
			log.Info("Listening to address", "address", config.HTTPAddr)
			status_error := server.ListenAndServe();
			var Closed = http.ErrServerClosed;

			if status_error != nil && errors.Is(status_error, Closed) {
				log.Error("Listening error", "error", status_error)
				stop()
			}

		}()
		// ... What are we doing?
		<-routine.Done()
	}

	// Give waiting time of 10 seconds for process to finish processing requests.
	{
		shutdown_context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		status_error := server.Shutdown(shutdown_context)
		if status_error != nil {
			log.Error("Shutdown error", "error", status_error)
		}
	}
	
}
