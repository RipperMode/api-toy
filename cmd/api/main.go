package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"api-test/internal/config"
	"api-test/internal/server"
	"api-test/internal/store"
	"api-test/internal/worker"

	_ "modernc.org/sqlite"
)

func main() {
	cfg := config.LoadConfig()

	db, err := sql.Open("sqlite", cfg.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store.MustMigrate(db)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	queue := worker.NewQueue(32)
	queue.StartPool(ctx, 3)

	srv := server.NewServer(db, queue, cfg.Port)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("server forced to shutdown:", err)
	}

	queue.Shutdown()

	log.Println("server exiting")
}
