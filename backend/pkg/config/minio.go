package config

import (
	"fmt"
	"strconv"

	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type MinIOConfig struct {
	Endpoint       string
	PublicEndpoint string
	RootUser       string
	RootPassword   string
	BucketName     string
	UseSSL         bool
}

func ReadMinIO(values envfile.Values) (MinIOConfig, error) {
	useSSL, err := strconv.ParseBool(values.Get("MINIO_USE_SSL", "false"))
	if err != nil {
		return MinIOConfig{}, fmt.Errorf("MINIO_USE_SSL must be a boolean")
	}

	return MinIOConfig{
		Endpoint:       values.Get("MINIO_ENDPOINT", "minio:9000"),
		PublicEndpoint: values.Get("MINIO_PUBLIC_ENDPOINT", ""),
		RootUser:       values.Get("MINIO_ROOT_USER", ""),
		RootPassword:   values.Get("MINIO_ROOT_PASSWORD", ""),
		BucketName:     values.Get("MINIO_BUCKET_NAME", ""),
		UseSSL:         useSSL,
	}, nil
}
