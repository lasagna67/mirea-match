package minio

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func TestReadPrefixAndCopyObjectVersion(t *testing.T) {
	const etag = "e42b37e6e921b5ecb4d8d1c0c6d550f5"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"`+etag+`"`)
		w.Header().Set("Last-Modified", "Tue, 01 Dec 2026 10:00:00 GMT")
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/test-bucket/source":
			w.Header().Set("Content-Length", "100")
		case r.Method == http.MethodGet && r.URL.Path == "/test-bucket/source":
			if r.Header.Get("Range") != "bytes=0-3" || strings.Trim(r.Header.Get("If-Match"), `"`) != etag {
				t.Error("range or version condition missing from object read")
			}
			w.Header().Set("Content-Range", "bytes 0-3/100")
			w.Header().Set("Content-Length", "4")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte("abcd"))
		case r.Method == http.MethodPut && r.URL.Path == "/test-bucket/published":
			if r.Header.Get("X-Amz-Copy-Source") != "test-bucket/source" ||
				strings.Trim(r.Header.Get("X-Amz-Copy-Source-If-Match"), `"`) != etag ||
				r.Header.Get("Content-Type") != "image/png" || r.Header.Get("X-Amz-Metadata-Directive") != "REPLACE" {
				t.Error("source, version condition, or replacement content type missing from copy")
			}
			_, _ = fmt.Fprintf(w, "<CopyObjectResult><LastModified>2026-12-01T10:00:00.000Z</LastModified><ETag>%s</ETag></CopyObjectResult>", etag)
		default:
			t.Errorf("unexpected storage request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client, err := sdk.New(strings.TrimPrefix(server.URL, "http://"), &sdk.Options{
		Creds: credentials.NewStaticV4("test-user", "test-password", ""), Region: "us-east-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	storage := &MinIO{client: client, bucket: "test-bucket"}
	prefix, err := storage.ReadObjectPrefix(t.Context(), "source", 4)
	if err != nil || prefix.Size != 100 || prefix.ETag != etag || string(prefix.Data) != "abcd" {
		t.Fatalf("read object: %+v, %v", prefix, err)
	}
	if err := storage.CopyObjectVersion(t.Context(), "source", "published", prefix.ETag, "image/png"); err != nil {
		t.Fatal(err)
	}
}
