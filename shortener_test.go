package main

import "testing"

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && (len(shortID) < 6 || len(shortID) > 8) {
				t.Errorf("короткий ID некорректной длины: %s", shortID)
			}
			if !tt.wantErr {
				gotURL, getErr := shortener.GetOriginal(shortID)
				if getErr != nil {
					t.Fatalf("GetOriginal() ошибка = %v", getErr)
				}
				if gotURL != tt.url {
					t.Fatalf("GetOriginal() = %q, ожидаем %q", gotURL, tt.url)
				}
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	validURL := "https://example.com/path"
	shortID, err := shortener.Shorten(validURL)
	if err != nil {
		t.Fatalf("не удалось подготовить данные: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		wantURL string
		wantErr bool
	}{
		{"существующий short id", shortID, validURL, false},
		{"несуществующий short id", "unknown1", "", true},
		{"пустой short id", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotURL, err := shortener.GetOriginal(tt.id)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ошибка = %v, wantErr = %v", err, tt.wantErr)
			}
			if gotURL != tt.wantURL {
				t.Fatalf("GetOriginal() = %q, ожидали %q", gotURL, tt.wantURL)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"валидный http", "http://example.com", true},
		{"валидный https", "https://example.com/path?q=1", true},
		{"без схемы", "example.com/path", false},
		{"неподдерживаемая схема", "ftp://example.com", false},
		{"пустая строка", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Fatalf("isValidURL(%q) = %v, ожидаем %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	t.Run("длина в диапазоне 6-8", func(t *testing.T) {
		id := generateShortID()
		if len(id) < 6 || len(id) > 8 {
			t.Fatalf("длина short id = %d, ожидаем от 6 до 8", len(id))
		}
	})
}
