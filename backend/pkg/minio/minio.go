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
	signer *sdk.Client
}

func NewMinIO(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*MinIO, error) {
	return NewMinIOWithPublicEndpoint(endpoint, "", accessKey, secretKey, bucket, useSSL)
}

func NewMinIOWithPublicEndpoint(endpoint, publicEndpoint, accessKey, secretKey, bucket string, useSSL bool) (*MinIO, error) {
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
	storage := &MinIO{client: client, bucket: bucket}
	if publicEndpoint != "" {
		storage.signer, err = sdk.New(publicEndpoint, &sdk.Options{
			Creds:        credentials.NewStaticV4(accessKey, secretKey, ""),
			Secure:       useSSL,
			Region:       "us-east-1",
			BucketLookup: sdk.BucketLookupPath,
		})
		if err != nil {
			return nil, errors.New("invalid MinIO public endpoint")
		}
	}
	return storage, nil
}

// signingClient uses the browser-facing host without routing server operations through it.
func (m *MinIO) signingClient() *sdk.Client {
	if m.signer != nil {
		return m.signer
	}
	return m.client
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
