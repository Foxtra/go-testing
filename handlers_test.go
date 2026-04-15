package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleShorten(t *testing.T) {
	s := newServer(NewURLShortener())
	handler := s.routes()

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "успешное сокращение",
			body:       `{"url":"https://example.com/very/long/path"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "некорректный json",
			body:       `{"url":"https://example.com"`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "невалидный url",
			body:       `{"url":"not-a-url"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tt.body))
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, ожидаем %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var resp shortenResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("ошибка декодирования ответа: %v", err)
				}
				if resp.ShortURL == "" {
					t.Fatalf("short_url пустой")
				}
				if len(resp.ShortURL) < 6 || len(resp.ShortURL) > 8 {
					t.Fatalf("длина short_url = %d, ожидаем 6..8", len(resp.ShortURL))
				}
				if resp.OriginalURL != "https://example.com/very/long/path" {
					t.Fatalf("original_url = %q", resp.OriginalURL)
				}
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	shortener := NewURLShortener()
	s := newServer(shortener)
	handler := s.routes()

	existingURL := "https://golang.org/doc/"
	shortID, err := shortener.Shorten(existingURL)
	if err != nil {
		t.Fatalf("не удалось подготовить данные: %v", err)
	}

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantLocation string
	}{
		{
			name:         "успешный редирект",
			path:         "/" + shortID,
			wantStatus:   http.StatusFound,
			wantLocation: existingURL,
		},
		{
			name:       "short url не найден",
			path:       "/unknown1",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "пустой short url",
			path:       "/",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, ожидаем %d", w.Code, tt.wantStatus)
			}
			if tt.wantLocation != "" {
				if got := w.Header().Get("Location"); got != tt.wantLocation {
					t.Fatalf("Location = %q, ожидаем %q", got, tt.wantLocation)
				}
			}
		})
	}
}
