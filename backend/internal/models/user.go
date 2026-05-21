package models

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserToken struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"index;not null"`
	Provider     string    `json:"provider" gorm:"not null;index:idx_user_provider,unique"`
	AccessToken  string    `json:"-" gorm:"not null"`
	RefreshToken string    `json:"-"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AuthResponse struct {
	Token    string   `json:"token"`
	UserID   uint     `json:"user_id"`
	Provider string   `json:"provider"`
	Connected bool    `json:"connected"`
}

type UserStatusResponse struct {
	UserID          uint `json:"user_id"`
	YandexConnected bool `json:"yandex_connected"`
	SpotifyConnected bool `json:"spotify_connected"`
}
