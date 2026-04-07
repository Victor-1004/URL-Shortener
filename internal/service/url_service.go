package service

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"time"
	"url-shortener/internal/config"
	entity "url-shortener/internal/entities"
	repository "url-shortener/internal/repositories"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type URLService struct {
	config *config.AppConfig
	repo   *repository.URLRepository
	cache  *redis.Client
	logger *zap.Logger
}

type URLCache struct {
	OriginalURL string    `json:"original_url"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func NewURLService(config *config.AppConfig, repo *repository.URLRepository, cache *redis.Client, logger *zap.Logger) *URLService {
	return &URLService{
		config: config,
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

func (s *URLService) CreateShortURL(original string) (string, error) {
	shortCode, err := s.generateShortCode()
	s.logger.Info("Creating short URL", zap.String("original", original), zap.String("shortCode", shortCode))
	if err != nil {
		return "", err
	}
	key := "short:" + shortCode
	ctx := context.Background()
	_, err = s.cache.Exists(ctx, key).Result()
	if err == nil {
		new, err := s.generateShortCode()
		if err != nil {
			return "", err
		}
		shortCode, err = s.compareShortCode(new, shortCode)
		if err != nil {
			return "", err
		}
	}
	existing, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		return "", err
	}
	if existing != nil {
		new, err := s.generateShortCode()
		if err != nil {
			return "", err
		}
		shortCode, err = s.compareShortCode(new, shortCode)
		if err != nil {
			return "", err
		}
	}
	url := entity.NewURL(original, shortCode)
	if err := s.repo.Create(url); err != nil {
		return "", err
	}
	urlJson, err := json.Marshal(URLCache{
		OriginalURL: original,
		ExpiresAt:   url.ExpiresAt,
	})
	s.cache.Set(ctx, key, urlJson, 3*time.Hour)
	return s.config.URLPrefix + "/" + shortCode, nil
}

func (s *URLService) GetOriginalURL(shortCode string) (*entity.URL, error) {
	key := "short:" + shortCode
	ctx := context.Background()
	val, err := s.cache.Get(ctx, key).Result()
	if err == nil {
		s.repo.IncrementClicksByCode(shortCode)
		urlFromJson := &URLCache{}
		if err := json.Unmarshal([]byte(val), urlFromJson); err != nil {
			return nil, err
		}
		if urlFromJson.ExpiresAt.Before(time.Now()) {
			s.cache.Del(ctx, key)
			return nil, errors.New("URL has expired")
		}
		return &entity.URL{OriginalURL: urlFromJson.OriginalURL, ExpiresAt: urlFromJson.ExpiresAt}, nil
	}
	url, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	if url == nil {
		return nil, errors.New("URL not found")
	}
	if url.OriginalURL == "" {
		return nil, errors.New("original URL is empty")
	}
	s.logger.Info("Expire at check", zap.String("shortCode", shortCode), zap.Time("expiresAt", url.ExpiresAt))
	if url.IsExpired() {
		return nil, errors.New("URL has expired")
	}
	urlJson, err := json.Marshal(URLCache{
		OriginalURL: url.OriginalURL,
		ExpiresAt:   url.ExpiresAt,
	})
	s.cache.Set(context.Background(), key, urlJson, 3*time.Hour)
	s.repo.IncrementClicksByCode(shortCode)
	return url, nil
}

func (s *URLService) compareShortCode(a, b string) (string, error) {
	for a == b {
		newCode, err := s.generateShortCode()
		if err != nil {
			return "", err
		}
		a = newCode
	}
	return a, nil
}

func (s *URLService) generateShortCode() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	shortCode := string(b)
	if shortCode == "" {
		return "", errors.New("failed to generate short code")
	}
	return shortCode, nil
}
