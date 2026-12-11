package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/DreamCo-Technologies/dreamco-go-cloud/internal/gateway"
)

func main() {
	if err := run(); err != nil {
		log.Printf("gateway stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	address := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if address == "" {
		address = "127.0.0.1:8080"
	}
	key := []byte(os.Getenv("BUDDY_HMAC_KEY"))
	repository := strings.TrimSpace(os.Getenv("DREAMCO_REPOSITORY"))

	server := &http.Server{
		Addr:              address,
		Handler:           gateway.NewHandler(key, repository),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	shutdownResult := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownResult <- server.Shutdown(shutdownContext)
	}()

	log.Printf(
		"Go Cloud gateway listening on %s (authenticated_intake_configured=%t)",
		listener.Addr(),
		len(key) >= 32 && repository != "",
	)
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return <-shutdownResult
	}
	return err
}
