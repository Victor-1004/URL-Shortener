package test

import (
	"testing"
	entity "url-shortener/internal/entities"

	"github.com/google/uuid"
)

var url = entity.URL{
	ID:          uuid.New(),
	OriginalURL: "https://www.example.com",
	ShortCode:   "abc123",
	Clicks:      0,
}

func TestCreateShortURL(t *testing.T) {
	url.GenerateShortCode()
	if url.ShortCode == "" {
		t.Error("Expected short code to be generated, got empty string")
	}

}

func TestGetOriginalURL(t *testing.T) {
	if url.OriginalURL != "https://www.example.com" {
		t.Errorf("Expected original URL to be 'https://www.example.com', got '%s'", url.OriginalURL)
	}
}

