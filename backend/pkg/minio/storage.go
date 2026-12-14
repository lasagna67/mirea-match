package minio

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	sdk "github.com/minio/minio-go/v7"
)

const SignedURLTTL = 15 * time.Minute

type Storage interface {
	GenerateUploadURL(ctx context.Context, key string, size, maxSize int64) (string, error)
	GenerateDownloadURL(ctx context.Context, key string) (string, error)
	GenerateAttachmentURL(ctx context.Context, key, filename, contentType string) (string, error)
	GenerateDeleteURL(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	ReadObjectPrefix(ctx context.Context, key string, count int64) (ObjectPrefix, error)
	CopyObjectVersion(ctx context.Context, source, destination, etag, contentType string) error
}

var _ Storage = (*MinIO)(nil)

// GenerateUploadURL signs the exact upload size after checking the caller's limit.
func (m *MinIO) GenerateUploadURL(ctx context.Context, key string, size, maxSize int64) (string, error) {
	if maxSize <= 0 {
		return "", fmt.Errorf("MinIO upload size limit must be positive")
	}
	if size <= 0 || size > maxSize {
		return "", fmt.Errorf("MinIO upload size must be between 1 and %d bytes", maxSize)
	}

	headers := make(http.Header)
	headers.Set("Content-Length", strconv.FormatInt(size, 10))
	url, err := m.signingClient().PresignHeader(ctx, http.MethodPut, m.bucket, key, SignedURLTTL, nil, headers)
	if err != nil {
		return "", fmt.Errorf("sign MinIO upload URL: %w", err)
	}
	return url.String(), nil
}

func (m *MinIO) GenerateDownloadURL(ctx context.Context, key string) (string, error) {
	return m.signDownload(ctx, key, nil)
}

func (m *MinIO) GenerateAttachmentURL(ctx context.Context, key, filename, contentType string) (string, error) {
	return m.signDownload(ctx, key, url.Values{
		"response-content-disposition": {fmt.Sprintf("attachment; filename=%q", filename)},
		"response-content-type":        {contentType},
	})
}

func (m *MinIO) signDownload(ctx context.Context, key string, params url.Values) (string, error) {
	url, err := m.signingClient().PresignedGetObject(ctx, m.bucket, key, SignedURLTTL, params)
	if err != nil {
		return "", fmt.Errorf("sign MinIO download URL: %w", err)
	}
	return url.String(), nil
}

func (m *MinIO) GenerateDeleteURL(ctx context.Context, key string) (string, error) {
	url, err := m.signingClient().Presign(ctx, http.MethodDelete, m.bucket, key, SignedURLTTL, nil)
	if err != nil {
		return "", fmt.Errorf("sign MinIO delete URL: %w", err)
	}
	return url.String(), nil
}

func (m *MinIO) Delete(ctx context.Context, key string) error {
	if err := m.client.RemoveObject(ctx, m.bucket, key, sdk.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete MinIO object: %w", err)
	}
	return nil
}

func (m *MinIO) Exists(ctx context.Context, key string) (bool, error) {
	_, err := m.client.StatObject(ctx, m.bucket, key, sdk.StatObjectOptions{})
	if err == nil {
		return true, nil
	}
	if sdk.ToErrorResponse(err).Code == sdk.NoSuchKey {
		return false, nil
	}
	return false, fmt.Errorf("stat MinIO object: %w", err)
}
