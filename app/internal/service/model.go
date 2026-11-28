package service

import "time"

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

// validateText confere o texto antes de criar o segredo

func ValidateText(text string) error {
	if text == "" {
		return ErrInvalid
	}
	if len(text) > MaxTextLength {
		return ErrInvalid
	}
	return nil
}
