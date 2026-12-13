package app

import (
	"context"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
)

func (app *App) cleanUpPhotos(ctx context.Context, store *repo.PostgresRepository) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	remove := func(ctx context.Context, key string) error {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return app.infra.minio.Delete(ctx, key)
	}
	for ctx.Err() == nil {
		for range 20 {
			jobCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			processed, err := store.ProcessMediaCleanup(jobCtx, remove)
			cancel()
			if err != nil && ctx.Err() == nil {
				app.log.ErrorContext(ctx, "clean up profile media", "error", err)
			}
			if err != nil || !processed {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
