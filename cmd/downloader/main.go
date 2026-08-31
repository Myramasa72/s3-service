package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"s3-service/internal/config"
	"s3-service/internal/minio"
	"s3-service/internal/service"
	"s3-service/pkg/log"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Fatal error: %v", err)
	}
}

func run() error {
	logger := log.NewStdOut(nil)
	log.SetLogger(logger)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	client, err := minio.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("create MinIO client: %w", err)
	}
	defer client.Close()

	ctx := context.Background()

	downloadService := service.NewDownloadService(client)

	destDir := "./downloads"
	prefix := "uploads/"

	if err := downloadService.DownloadAll(ctx, prefix, destDir); err != nil {
		return fmt.Errorf("download files: %w", err)
	}

	logger.Info("Download completed")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down...")
	return nil
}
