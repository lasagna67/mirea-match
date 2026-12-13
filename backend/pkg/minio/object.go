package minio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	sdk "github.com/minio/minio-go/v7"
)

var (
	ErrObjectNotFound = errors.New("storage object not found")
	ErrObjectChanged  = errors.New("storage object changed")
)

type ObjectPrefix struct {
	Data []byte
	Size int64
	ETag string
}

// ReadObjectPrefix reads the metadata and a prefix of the same object version.
func (m *MinIO) ReadObjectPrefix(ctx context.Context, key string, count int64) (ObjectPrefix, error) {
	info, err := m.client.StatObject(ctx, m.bucket, key, sdk.StatObjectOptions{})
	if err != nil {
		return ObjectPrefix{}, objectError("stat storage object", err)
	}
	result := ObjectPrefix{Size: info.Size, ETag: info.ETag}
	length := min(count, info.Size)
	if length <= 0 {
		return result, nil
	}
	var opts sdk.GetObjectOptions
	if err := opts.SetRange(0, length-1); err != nil {
		return ObjectPrefix{}, err
	}
	if err := opts.SetMatchETag(info.ETag); err != nil {
		return ObjectPrefix{}, err
	}
	object, err := m.client.GetObject(ctx, m.bucket, key, opts)
	if err != nil {
		return ObjectPrefix{}, objectError("open storage object", err)
	}
	defer object.Close()
	result.Data = make([]byte, length)
	if _, err := io.ReadFull(object, result.Data); err != nil {
		return ObjectPrefix{}, objectError("read storage object", err)
	}
	return result, nil
}

// CopyObjectVersion publishes only the object version that was checked by the caller.
func (m *MinIO) CopyObjectVersion(ctx context.Context, source, destination, etag, contentType string) error {
	_, err := m.client.CopyObject(ctx, sdk.CopyDestOptions{
		Bucket: m.bucket, Object: destination, ContentType: contentType, ReplaceMetadata: true,
	}, sdk.CopySrcOptions{Bucket: m.bucket, Object: source, MatchETag: etag})
	if err != nil {
		return objectError("copy storage object", err)
	}
	return nil
}

func objectError(operation string, err error) error {
	switch response := sdk.ToErrorResponse(err); response.StatusCode {
	case http.StatusNotFound:
		return ErrObjectNotFound
	case http.StatusPreconditionFailed:
		return ErrObjectChanged
	default:
		return fmt.Errorf("%s: %w", operation, err)
	}
}
