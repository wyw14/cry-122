package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"potline/internal/api"
)

func main() {
	dataRoot := os.Getenv("POTLINE_DATA_DIR")
	if dataRoot == "" {
		dataRoot = filepath.Join("data", "potline")
	}
	address := os.Getenv("POTLINE_ADDR")
	if address == "" {
		address = "127.0.0.1:21222"
	}
	server, err := api.NewServer(dataRoot)
	if err != nil {
		log.Fatal(err)
	}
	startup, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	if err := server.Recover(startup); err != nil {
		cancelStartup()
		log.Fatal(err)
	}
	cancelStartup()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 45 * time.Second,
	}
	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- httpServer.Serve(listener)
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case signalValue := <-signals:
		log.Printf("shutdown signal %s", signalValue)
	case serveErr := <-serveErrors:
		if !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatal(serveErr)
		}
	}
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancelShutdown()
	if err := httpServer.Shutdown(shutdown); err != nil {
		log.Fatal(err)
	}
}
