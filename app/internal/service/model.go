package service

import (
	"time"
	"unicode/utf8"
)

const (
	MaxTextLength = 10_000
	DefaultTTL    = 24 * time.Hour
)

type Secret struct {
	Id        string
	Text      string
	ExpiresAt time.Time
}

func (secret Secret) IsExpired(now time.Time) bool {
	return !now.Before(secret.ExpiresAt)
}

// ValidateText confere o texto antes de criar o segredo.
func ValidateText(text string) error {
	if text == "" {
		return ErrInvalid
	}
	if utf8.RuneCountInString(text) > MaxTextLength {
		return ErrInvalid
	}
	return nil
}
