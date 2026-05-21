package models

type Playlist struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	ExternalID  string `json:"external_id" gorm:"not null"`
	Provider    string `json:"provider" gorm:"not null"`
	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	TrackCount  int    `json:"track_count"`
	ImageURL    string `json:"image_url"`
	OwnerID     string `json:"owner_id"`
}

type PlaylistDTO struct {
	ExternalID  string     `json:"external_id"`
	Provider    string     `json:"provider"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	TrackCount  int        `json:"track_count"`
	ImageURL    string     `json:"image_url"`
	Tracks      []TrackDTO `json:"tracks,omitempty"`
}
