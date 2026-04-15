package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type server struct {
	shortener *URLShortener
}

func newServer(shortener *URLShortener) *server {
	return &server{shortener: shortener}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", s.handleShorten)
	mux.HandleFunc("/", s.handleRedirect)
	return mux
}

func (s *server) handleShorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	shortID, err := s.shortener.Shorten(req.URL)
	if err != nil {
		if errors.Is(err, ErrInvalidURL) {
			http.Error(w, "невалидный URL", http.StatusBadRequest)
			return
		}
		http.Error(w, "не удалось сократить URL", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{
		ShortURL:    shortID,
		OriginalURL: req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "не удалось сформировать ответ", http.StatusInternalServerError)
		return
	}
}

func (s *server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := r.PathValue("short_url")
	if shortID == "" {
		shortID = r.URL.Path
		if len(shortID) > 0 && shortID[0] == '/' {
			shortID = shortID[1:]
		}
	}

	if shortID == "" {
		http.NotFound(w, r)
		return
	}

	originalURL, err := s.shortener.GetOriginal(shortID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func main() {
	shortener := NewURLShortener()
	srv := newServer(shortener)

	log.Println("сервер запущен на :8080")
	if err := http.ListenAndServe(":8080", srv.routes()); err != nil {
		log.Fatal(err)
	}
}
