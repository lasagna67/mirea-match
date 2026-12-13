package repo

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
)

//go:embed catalog_seed/seed.sql
var seedCatalogSQL string

//go:embed catalog_seed/tags_hard_skill.txt
var skillSeed string

//go:embed catalog_seed/tags_interest.txt
var interestSeed string

//go:embed catalog_seed/goals.txt
var goalSeed string

// SeedCatalog adds bundled global tags and goals before Profile serves requests.
func (r *PostgresRepository) SeedCatalog(ctx context.Context) error {
	if r.db == nil {
		return nil
	}
	_, err := r.db.Pool().Exec(ctx, seedCatalogSQL,
		seedTitles(skillSeed), seedTitles(interestSeed), seedTitles(goalSeed))
	if err != nil {
		return fmt.Errorf("seed catalog: %w", err)
	}
	return nil
}

func seedTitles(data string) []string {
	lines := strings.Split(strings.TrimPrefix(data, "\uFEFF"), "\n")
	titles := make([]string, 0, len(lines))
	for _, line := range lines {
		if title := strings.TrimSpace(line); title != "" {
			titles = append(titles, title)
		}
	}
	return titles
}
