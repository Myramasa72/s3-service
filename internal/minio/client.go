package minio

import (
	"context"
	"fmt"
	"s3-service/internal/config"
	"s3-service/pkg/log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type client struct {
	client *minio.Client
	cfg    *config.Config
	logger *log.Logger
}

func NewClient(cfg *config.Config) (*client, error) {
	logger := log.NewStdOut(nil)
	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioSSL,
		Region: cfg.MinioRegion,
	})
	if err != nil {
		logger.Errorf("Failed to create MinIO client: %v", err)
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}
	logger.Info("MinIO client created successfully")
	return &client{
		client: minioClient,
		cfg:    cfg,
		logger: logger,
	}, nil
}

func (c *client) CreateBucket(ctx context.Context) error {
	exists, err := c.client.BucketExists(ctx, c.cfg.MinioBucket)
	if err != nil {
		c.logger.Errorf("Failed to check bucket existence: %v", err)
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}
	if !exists {
		err = c.client.MakeBucket(ctx, c.cfg.MinioBucket, minio.MakeBucketOptions{
			Region: c.cfg.MinioRegion,
		})
		if err != nil {
			c.logger.Errorf("Failed to create bucket: %v", err)
			return fmt.Errorf("failed to create bucket: %w", err)
		}
		c.logger.Infof("Bucket '%s' created successfully", c.cfg.MinioBucket)
	} else {
		c.logger.Infof("Bucket '%s' already exists", c.cfg.MinioBucket)
	}
	return nil
}

func (c *client) Close() error {
	c.logger.Info("MinIO client closed")
	return nil
}
