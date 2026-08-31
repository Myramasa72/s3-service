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

	if err := client.CreateBucket(ctx); err != nil {
		return fmt.Errorf("create bucket: %w", err)
	}

	uploadService := service.NewUploadService(client)

	inputDir := "./images/originals"
	if err := uploadService.UploadDirectory(ctx, inputDir); err != nil {
		return fmt.Errorf("upload directory: %w", err)
	}

	logger.Info("Upload completed")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down...")
	return nil
}
