package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"s3-service/internal/repository"
	"s3-service/pkg/log"
)

type DownloadService struct {
	storage repository.Storage
	logger  *log.Logger
}

func NewDownloadService(storage repository.Storage) *DownloadService {
	return &DownloadService{
		storage: storage,
		logger:  log.NewStdOut(nil),
	}
}

func (s *DownloadService) DownloadFile(ctx context.Context, objectName, destPath string) error {
	reader, err := s.storage.DownloadFile(ctx, objectName)
	if err != nil {
		return fmt.Errorf("download file: %w", err)
	}
	defer reader.Close()

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		s.logger.Errorf("Failed to create directory: %v", err)
		return fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(destPath)
	if err != nil {
		s.logger.Errorf("Failed to create file: %v", err)
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, reader); err != nil {
		s.logger.Errorf("Failed to copy data: %v", err)
		return fmt.Errorf("failed to copy data: %w", err)
	}

	s.logger.Infof("File downloaded: %s -> %s", objectName, destPath)
	return nil
}

func (s *DownloadService) DownloadAll(ctx context.Context, prefix string, destDir string) error {
	files, err := s.storage.ListFiles(ctx, prefix)
	if err != nil {
		return fmt.Errorf("list files: %w", err)
	}

	for _, objectName := range files {
		destPath := filepath.Join(destDir, objectName)
		if err := s.DownloadFile(ctx, objectName, destPath); err != nil {
			s.logger.Errorf("Failed to download %s: %v", objectName, err)
			continue
		}
	}

	s.logger.Infof("All files downloaded successfully")
	return nil
}
