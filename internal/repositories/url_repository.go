package repository

import (
	"errors"
	entity "url-shortener/internal/entities"

	"gorm.io/gorm"
)

type URLRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) *URLRepository {
	return &URLRepository{
		db: db,
	}
}

func (r *URLRepository) Create(url *entity.URL) error {
	return r.db.Create(url).Error
}

func (r *URLRepository) GetByShortCode(shortCode string) (*entity.URL, error) {
	var url entity.URL
	if err := r.db.Where("short_code = ?", shortCode).First(&url).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &url, nil
}

func (r *URLRepository) Update(url *entity.URL) error {
	return r.db.Save(url).Error
}

func (r *URLRepository) IncrementClicksByCode(shortCode string) error {
	var url entity.URL
	if err := r.db.Where("short_code = ?", shortCode).First(&url).Error; err != nil {
		return err
	}
	if url.IsExpired() {
		return errors.New("URL has expired")
	}
	url.Clicks++
	return r.db.Save(&url).Error
}
