package minio

import (
	"net/url"
	"testing"

	sdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func TestNewMinIO(t *testing.T) {
	storage, err := NewMinIO("minio:9000", "test-user", "test-password", "test-bucket", true)
	if err != nil {
		t.Fatal(err)
	}
	if storage.Bucket() != "test-bucket" || storage.Client().EndpointURL().Scheme != "https" {
		t.Fatal("expected the configured bucket and HTTPS endpoint")
	}
}

func TestGenerateUploadURLChecksAndSignsSize(t *testing.T) {
	client, err := sdk.New("minio:9000", &sdk.Options{
		Creds:  credentials.NewStaticV4("test-user", "test-password", ""),
		Region: "us-east-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	storage := &MinIO{client: client, bucket: "test-bucket"}

	for _, size := range []int64{0, 101} {
		if _, err := storage.GenerateUploadURL(t.Context(), "file.pdf", size, 100); err == nil {
			t.Fatalf("expected size %d to be rejected", size)
		}
	}

	rawURL, err := storage.GenerateUploadURL(t.Context(), "file.pdf", 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	signedURL, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	if signedURL.Query().Get("X-Amz-SignedHeaders") != "content-length;host" {
		t.Fatal("expected Content-Length to be signed")
	}
}
