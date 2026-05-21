package models

import "time"

type Track struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null;index"`
	Artist    string    `json:"artist" gorm:"not null;index"`
	Album     string    `json:"album"`
	Duration  int       `json:"duration_ms"`
	ISRC      string    `json:"isrc" gorm:"index"`
	CreatedAt time.Time `json:"created_at"`
}

type ProviderTrack struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	TrackID    uint   `json:"track_id" gorm:"index"`
	Track      Track  `json:"track,omitempty" gorm:"foreignKey:TrackID"`
	Provider   string `json:"provider" gorm:"not null;index"`
	ExternalID string `json:"external_id" gorm:"not null;index"`
	URI        string `json:"uri"`
	ImageURL   string `json:"image_url"`
}

type TrackMatch struct {
	ID             uint   `json:"id" gorm:"primaryKey"`
	SourceProvider string `json:"source_provider" gorm:"not null;index:idx_match_pair"`
	SourceID       string `json:"source_id" gorm:"not null;index:idx_match_pair"`
	TargetProvider string `json:"target_provider" gorm:"not null;index:idx_match_pair"`
	TargetID       string `json:"target_id"`
	Confidence     float64 `json:"confidence"`
	Status         MatchStatus `json:"status" gorm:"not null;default:'pending'"`
	CreatedAt      time.Time   `json:"created_at"`
}

type MatchStatus string

const (
	MatchPending  MatchStatus = "pending"
	MatchFound    MatchStatus = "matched"
	MatchNotFound MatchStatus = "not_found"
	MatchAmbiguous MatchStatus = "ambiguous"
)

type TrackDTO struct {
	Title      string  `json:"title"`
	Artist     string  `json:"artist"`
	Album      string  `json:"album"`
	DurationMs int     `json:"duration_ms"`
	ISRC       string  `json:"isrc,omitempty"`
	ExternalID string  `json:"external_id"`
	URI        string  `json:"uri,omitempty"`
	ImageURL   string  `json:"image_url,omitempty"`
	Provider   string  `json:"provider"`
}

type MatchedTrackDTO struct {
	Source     TrackDTO    `json:"source"`
	Target     *TrackDTO   `json:"target,omitempty"`
	Status     MatchStatus `json:"status"`
	Confidence float64     `json:"confidence"`
}
