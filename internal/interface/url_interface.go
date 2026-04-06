package interfaces

import entity "url-shortener/internal/entities"

type URLService interface {
	CreateShortURL(original string) (string, error)
	GetOriginalURL(shortCode string) (*entity.URL, error)
}
