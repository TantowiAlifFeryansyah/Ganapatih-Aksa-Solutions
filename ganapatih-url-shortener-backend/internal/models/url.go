package models

import (
	"time"

	"github.com/google/uuid"
)

type URLMapping struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Token     string    `gorm:"size:16;uniqueIndex;not null"`
	LongURL   string    `gorm:"type:text;not null"`
	URLHash   string    `gorm:"size:64;uniqueIndex;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type URLClick struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	MappingID uuid.UUID `gorm:"type:uuid;not null;index"`
	UserAgent string    `gorm:"type:text"`
	Referrer  string    `gorm:"type:text"`
	IPHash    string    `gorm:"size:64"`
	ClickedAt time.Time `gorm:"autoCreateTime"`
}
