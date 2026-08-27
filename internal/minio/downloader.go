package minio

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
)

func (c *client) DownloadFile(ctx context.Context, objectName string) (io.ReadCloser, error) {
	object, err := c.client.GetObject(ctx, c.cfg.MinioBucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		c.logger.Errorf("Failed to get object: %v", err)
		return nil, fmt.Errorf("failed to get object: %w", err)
	}

	c.logger.Infof("File downloaded: %s", objectName)
	return object, nil
}
