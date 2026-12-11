package minio

import (
	"context"
	"errors"
	"fmt"

	sdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIO struct {
	client *sdk.Client
	bucket string
}

func NewMinIO(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*MinIO, error) {
	if bucket == "" {
		return nil, errors.New("MinIO bucket name is required")
	}

	client, err := sdk.New(endpoint, &sdk.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, errors.New("invalid MinIO client configuration")
	}
	return &MinIO{client: client, bucket: bucket}, nil
}

func (m *MinIO) Client() *sdk.Client {
	return m.client
}

func (m *MinIO) Bucket() string {
	return m.bucket
}

// Healthy checks whether the configured bucket is accessible.
func (m *MinIO) Healthy(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return fmt.Errorf("check MinIO bucket: %w", err)
	}
	if !exists {
		return fmt.Errorf("MinIO bucket %q does not exist", m.bucket)
	}
	return nil
}
