package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

var (
	ErrInvalidURL    = errors.New("невалидный url")
	ErrShortNotFound = errors.New("короткий url не найден")
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten валидирует и сохраняет URL под уникальным коротким ID.
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}

	// Повторяем несколько раз, если сгенерированный ID совпал.
	for i := 0; i < 20; i++ {
		shortID := generateShortID()

		us.mu.Lock()
		if _, exists := us.urls[shortID]; !exists {
			us.urls[shortID] = originalURL
			us.mu.Unlock()
			return shortID, nil
		}
		us.mu.Unlock()
	}

	return "", fmt.Errorf("не удалось сгенерировать уникальный короткий id")
}

// GetOriginal возвращает оригинальный URL по короткому ID.
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	if strings.TrimSpace(shortID) == "" {
		return "", ErrShortNotFound
	}

	us.mu.RLock()
	originalURL, ok := us.urls[shortID]
	us.mu.RUnlock()
	if !ok {
		return "", ErrShortNotFound
	}

	return originalURL, nil
}

// generateShortID генерирует безопасный для URL идентификатор длиной 8 символов.
func generateShortID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		// Резервный вариант всегда возвращает ID ожидаемой длины.
		return "aaaaaa"
	}
	return base64.RawURLEncoding.EncodeToString(b)[:8]
}

// isValidURL проверяет, что URL валидный и использует HTTP/HTTPS.
func isValidURL(str string) bool {
	parsed, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	if parsed.Host == "" {
		return false
	}
	return true
}