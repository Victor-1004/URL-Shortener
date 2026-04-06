package entity

import (
	"time"
	"math/rand"
	"errors"
	"github.com/google/uuid"
)

type URL struct {
	ID          uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OriginalURL string    `gorm:"not null"`
	ShortCode   string    `gorm:"uniqueIndex;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	Clicks      int       `gorm:"default:0"`
	ExpiresAt   time.Time `gorm:"column:expires_at;not null"`
}

func NewURL(originalURL, shortCode string) *URL {
	return &URL{
		ID:          uuid.New(),
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		ExpiresAt:   time.Now().Add(24 * time.Hour),
	}
}

func (u *URL) IncrementClicks() {
	u.Clicks++
}

func (u *URL) IsExpired() bool {
	return time.Now().After(u.ExpiresAt)
}


func (u *URL) GenerateShortCode() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	shortCode := string(b)
	if shortCode == "" {
		return "", errors.New("failed to generate short code")
	}
	return shortCode, nil
}