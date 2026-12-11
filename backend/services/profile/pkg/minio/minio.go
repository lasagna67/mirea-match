package minio

import (
	shared "github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/config"
)

type MinIO = shared.MinIO

func NewMinIO(cfg config.MinIOConfig) (*MinIO, error) {
	return shared.NewMinIOWithPublicEndpoint(cfg.Endpoint, cfg.PublicEndpoint, cfg.RootUser, cfg.RootPassword, cfg.BucketName, cfg.UseSSL)
}
