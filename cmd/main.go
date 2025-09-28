package main

import (
	"context"
	"log"
	h "main/internal/handler"
	r "main/internal/router"
	t "main/internal/service"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	var wg sync.WaitGroup

	svc := t.NewTaskService()
	svc.Restart()
	h := h.NewTaskHandler(svc)
	r := r.NewRouter(h)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Printf("Server running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Server will shutdown gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	if err := svc.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown:", err)
	}

	wg.Wait()
}

/*
	multi download
	graceful shutdown
	restart(not clear history and stop download)
	history
*/
