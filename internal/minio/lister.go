package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
)

func (c *client) ListFiles(ctx context.Context, prefix string) ([]string, error) {
	var files []string
	objectsCh := c.client.ListObjects(ctx, c.cfg.MinioBucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectsCh {
		if object.Err != nil {
			c.logger.Errorf("Error listing object: %v", object.Err)
			continue
		}
		files = append(files, object.Key)
		c.logger.Infof("Found file: %s", object.Key)
	}

	return files, nil
}

func (c *client) DeleteFile(ctx context.Context, objectName string) error {
	err := c.client.RemoveObject(ctx, c.cfg.MinioBucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		c.logger.Errorf("Failed to delete file: %v", err)
		return fmt.Errorf("failed to delete file: %w", err)
	}
	c.logger.Infof("File deleted: %s", objectName)
	return nil
}
