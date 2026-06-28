package utils

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/url"
	"regexp"
	"strings"
)

func ValidateURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("originalUrl is required")
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return errors.New("invalid originalUrl")
	}
	if u.Scheme == "" || u.Host == "" {
		return errors.New("originalUrl must be absolute")
	}
	return nil
}

var shortCodeRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

func ValidateShortCode(code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return errors.New("shortCode is required")
	}
	if len(code) < 3 {
		return errors.New("shortCode must be at least 3 characters")
	}
	if !shortCodeRe.MatchString(code) {
		return errors.New("shortCode must be alphanumeric/underscore/dash (max 32)")
	}
	return nil
}

func GenerateShortCode(length int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"
	if length <= 0 {
		length = 8
	}

	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		buf[i] = alphabet[n.Int64()]
	}
	return string(buf)
}

