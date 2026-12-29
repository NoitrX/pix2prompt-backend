package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"pix2prompt-backend/internal/config"
	"pix2prompt-backend/internal/database"
	"pix2prompt-backend/internal/router"
	"pix2prompt-backend/internal/seed"
)

func main() {
	cfg := config.Load()

	db, err := database.ConnectAndMigrate(cfg)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}

	if err := seed.Run(db, cfg.UploadDir); err != nil {
		log.Fatalf("initial database seed failed: %v", err)
	}

	engine := router.New(cfg, db)
	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Pix2Prompt API listening on http://127.0.0.1:%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down Pix2Prompt API gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("forced server shutdown: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
