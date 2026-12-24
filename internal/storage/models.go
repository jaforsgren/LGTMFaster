package storage

import (
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

type Config struct {
	RepositoryLinks    []domain.RepositoryLink `json:"repository_links,omitempty"`
	PipelineFavorites  []string                `json:"pipeline_favorites,omitempty"`
	PipelineLastViewed map[string]time.Time    `json:"pipeline_last_viewed,omitempty"`
	RunLastViewed      map[string]time.Time    `json:"pipeline_run_last_viewed,omitempty"`
	PRFavorites        []string                `json:"pr_favorites,omitempty"`
	PRColors           map[string]string       `json:"pr_colors,omitempty"`
	PRLastViewed       map[string]time.Time    `json:"pr_last_viewed,omitempty"`
	Settings           domain.Settings         `json:"settings"`
	Session            domain.Session          `json:"session"`
}
