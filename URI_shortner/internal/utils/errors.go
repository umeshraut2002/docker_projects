package utils

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("not found")
	ErrBadRequest = errors.New("bad request")
)

func IsNotFoundErr(err error) bool {
	return err != nil && (errors.Is(err, ErrNotFound) || errors.Is(err, gorm.ErrRecordNotFound))
}

// Postgres uniqueness errors vary by driver/version; use string matching.
func IsUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "duplicate") || strings.Contains(s, "unique")
}

func ParseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

