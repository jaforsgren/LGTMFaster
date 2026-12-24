package storage

import "github.com/jaforsgren/LGTMFaster/internal/domain"

type Config struct {
	RepositoryLinks   []domain.RepositoryLink `json:"repository_links,omitempty"`
	PipelineFavorites []string                `json:"pipeline_favorites,omitempty"`
	PRFavorites       []string                `json:"pr_favorites,omitempty"`
	PRColors          map[string]string       `json:"pr_colors,omitempty"`
	Settings          domain.Settings         `json:"settings"`
}
