package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akimo12345/go-redfish-server/middleware"
	"github.com/akimo12345/go-redfish-server/storages"
	"github.com/spf13/viper"
)

var srv *http.Server

// Run starts the server, listens for OS signals, and shuts down gracefully.
func Run() {
	start()
	signalAction()
	stop()
}

func start() {
	// Initialize storage layer
	storages.New()

	// Build router and start HTTP server
	addr := fmt.Sprintf("%s:%d", viper.GetString("server.host"), viper.GetInt("server.port"))
	srv = &http.Server{
		Addr:    addr,
		Handler: middleware.CORS(router()),
	}

	log.Printf("Go Redfish Mock Server starting on %s", addr)
	log.Printf("  Service Root: http://localhost:%d/redfish/v1", viper.GetInt("server.port"))
	log.Printf("  Credentials:  %s / %s", viper.GetString("admin.username"), viper.GetString("admin.password"))

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
}

func stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	log.Println("Server stopped")
}

func signalAction() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal: %v, shutting down...", sig)
}
