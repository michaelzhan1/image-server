package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/michaelzhan1/image-server/internal/handler"
)

type Server struct {
	http.Server
}

func New(port int) *Server {
	store := &handler.ImageStore{}

	mux := http.NewServeMux()

	// apis
	mux.HandleFunc("GET /api/image", handler.GetImage(store))
	mux.HandleFunc("PUT /api/image", handler.PutImage(store))

	// frontend
	mux.Handle("GET /", http.FileServer(http.Dir("./web")))

	addr := ":" + strconv.Itoa(port)

	return &Server{
		http.Server{
			Addr:         addr,
			Handler:      mux,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  30 * time.Second,
		},
	}
}

func (srv *Server) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errChan := make(chan error, 1)

	go func() {
		log.Printf("Server listening on %s...\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- fmt.Errorf("server failed to start: %w", err)
			return
		}
	}()

	select {
	case err := <-errChan:
		if errors.Is(err, http.ErrServerClosed) {
			log.Println("Server closed")
			return nil
		}
		return err
	case <-ctx.Done():
	}
	log.Println("Shutdown signal received, draining active connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("Server forced to shutdown: %w", err)
	}

	log.Println("Server exited gracefully.")
	return nil
}
