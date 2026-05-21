package models

import "time"

type Transfer struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	UserID         uint           `json:"user_id" gorm:"index;not null"`
	SourceProvider string         `json:"source_provider" gorm:"not null"`
	TargetProvider string         `json:"target_provider" gorm:"not null"`
	Type           TransferType   `json:"type" gorm:"not null"`
	Status         TransferStatus `json:"status" gorm:"not null;default:'pending'"`
	TotalTracks    int            `json:"total_tracks"`
	Matched        int            `json:"matched"`
	Failed         int            `json:"failed"`
	PlaylistName   string         `json:"playlist_name,omitempty"`
	ErrorMessage   string         `json:"error_message,omitempty"`
	StartedAt      *time.Time     `json:"started_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
	CreatedAt      time.Time      `json:"created_at"`
}

type TransferType string

const (
	TransferLiked    TransferType = "liked"
	TransferPlaylist TransferType = "playlist"
)

type TransferStatus string

const (
	TransferPending    TransferStatus = "pending"
	TransferRunning    TransferStatus = "running"
	TransferCompleted  TransferStatus = "completed"
	TransferFailed     TransferStatus = "failed"
	TransferCancelled  TransferStatus = "cancelled"
)

type TransferRequest struct {
	SourceProvider string       `json:"source_provider" validate:"required"`
	TargetProvider string       `json:"target_provider" validate:"required"`
	Type           TransferType `json:"type" validate:"required"`
	PlaylistID     string       `json:"playlist_id,omitempty"`
	TrackIDs       []string     `json:"track_ids,omitempty"`
}

type TransferProgress struct {
	TransferID  uint           `json:"transfer_id"`
	Status      TransferStatus `json:"status"`
	Total       int            `json:"total"`
	Processed   int            `json:"processed"`
	Matched     int            `json:"matched"`
	Failed      int            `json:"failed"`
	CurrentItem string         `json:"current_item,omitempty"`
}
