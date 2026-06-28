package models

import (
	"time"

	"github.com/google/uuid"
)

type URL struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OriginalURL string    `gorm:"not null" json:"originalUrl"`
	ShortCode  string    `gorm:"uniqueIndex;not null" json:"shortCode"`
	ClickCount uint64    `gorm:"not null;default:0" json:"clickCount"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

