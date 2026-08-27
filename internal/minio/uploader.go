package minio

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
)

func (c *client) UploadFile(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error {
	uploadInfo, err := c.client.PutObject(ctx, c.cfg.MinioBucket, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		c.logger.Errorf("Failed to upload file: %v", err)
		return fmt.Errorf("failed to upload file: %w", err)
	}

	c.logger.Infof("File uploaded: %s (size: %d bytes)", objectName, uploadInfo.Size)
	return nil
}
