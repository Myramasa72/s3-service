package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"s3-service/internal/config"
	"s3-service/internal/minio"
	"s3-service/internal/service"
	"s3-service/pkg/log"
)

func main() {
	logger := log.NewStdOut(nil)
	log.SetLogger(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Errorf("Failed to load config: %v", err)
		os.Exit(1)
	}

	client, err := minio.NewClient(cfg)
	if err != nil {
		logger.Errorf("Failed to create MinIO client: %v", err)
		os.Exit(1)
	}
	defer client.Close()

	ctx := context.Background()

	downloadService := service.NewDownloadService(client)

	destDir := "./downloads"
	prefix := "uploads/"

	if err := downloadService.DownloadAll(ctx, prefix, destDir); err != nil {
		logger.Errorf("Failed to download files: %v", err)
	}

	logger.Info("Download completed")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down...")
}
