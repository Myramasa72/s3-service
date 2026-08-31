package service

import (
	"context"
	"fmt"
	"path/filepath"

	"os"
	"s3-service/internal/repository"
	"s3-service/pkg/log"
)

type UploadService struct {
	storage repository.Storage
	logger  *log.Logger
}

func NewUploadService(storage repository.Storage) *UploadService {
	return &UploadService{
		storage: storage,
		logger:  log.NewStdOut(nil),
	}
}

func (s *UploadService) UploadFile(ctx context.Context, filePath, objectName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		s.logger.Errorf("Failed to open file: %v", err)
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		s.logger.Errorf("Failed to get file info: %v", err)
		return fmt.Errorf("failed to get file info: %w", err)
	}

	contentType := "image/jpeg"

	if err := s.storage.UploadFile(ctx, objectName, file, fileInfo.Size(), contentType); err != nil {
		return fmt.Errorf("upload file: %w", err)
	}

	s.logger.Infof("File uploaded: %s -> %s", filePath, objectName)
	return nil
}

func (s *UploadService) UploadDirectory(ctx context.Context, dirPath string) error {
	files, err := os.ReadDir(dirPath)
	if err != nil {
		s.logger.Errorf("Failed to read directory: %v", err)
		return fmt.Errorf("failed to read directory: %w", err)
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		filePath := filepath.Join(dirPath, file.Name())
		objectName := filepath.Join("uploads", file.Name())
		if err := s.UploadFile(ctx, filePath, objectName); err != nil {
			s.logger.Errorf("Failed to upload %s: %v", file.Name(), err)
			continue
		}

	}
	s.logger.Infof("All files uploaded successfully")
	return nil
}
