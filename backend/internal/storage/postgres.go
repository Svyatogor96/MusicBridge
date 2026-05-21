package storage

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/podpivasiki/musicbridge/internal/config"
	"github.com/podpivasiki/musicbridge/internal/models"
)

type DB struct {
	*gorm.DB
}

func NewPostgres(cfg config.DBConfig) (*DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	return &DB{db}, nil
}

func (db *DB) AutoMigrate() error {
	return db.DB.AutoMigrate(
		&models.User{},
		&models.UserToken{},
		&models.Track{},
		&models.ProviderTrack{},
		&models.TrackMatch{},
		&models.Transfer{},
	)
}

func (db *DB) SaveUserToken(token *models.UserToken) error {
	return db.DB.
		Where("user_id = ? AND provider = ?", token.UserID, token.Provider).
		Assign(token).
		FirstOrCreate(token).Error
}

func (db *DB) GetUserToken(userID uint, provider string) (*models.UserToken, error) {
	var token models.UserToken
	err := db.DB.Where("user_id = ? AND provider = ?", userID, provider).First(&token).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (db *DB) CreateUser() (*models.User, error) {
	user := &models.User{}
	if err := db.DB.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (db *DB) GetUser(id uint) (*models.User, error) {
	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) SaveTrackMatch(match *models.TrackMatch) error {
	return db.DB.
		Where("source_provider = ? AND source_id = ? AND target_provider = ?",
			match.SourceProvider, match.SourceID, match.TargetProvider).
		Assign(match).
		FirstOrCreate(match).Error
}

func (db *DB) GetTrackMatch(sourceProvider, sourceID, targetProvider string) (*models.TrackMatch, error) {
	var match models.TrackMatch
	err := db.DB.Where(
		"source_provider = ? AND source_id = ? AND target_provider = ?",
		sourceProvider, sourceID, targetProvider,
	).First(&match).Error
	if err != nil {
		return nil, err
	}
	return &match, nil
}

func (db *DB) SaveTransfer(t *models.Transfer) error {
	return db.DB.Save(t).Error
}

func (db *DB) GetTransfer(id uint) (*models.Transfer, error) {
	var t models.Transfer
	if err := db.DB.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (db *DB) GetUserTransfers(userID uint) ([]models.Transfer, error) {
	var transfers []models.Transfer
	err := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&transfers).Error
	return transfers, err
}

func (db *DB) Close() {
	sqlDB, err := db.DB.DB()
	if err != nil {
		log.Printf("error getting sql.DB for close: %v", err)
		return
	}
	sqlDB.Close()
}
