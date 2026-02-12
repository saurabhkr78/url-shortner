package services

import (
	"math/rand"
	"time"
	"url-shortener/internal/models"
	"url-shortener/internal/repository"
)

type URLService interface {
	ShortenURL(originalURL string) (*models.URL, error)
	GetOriginalURL(shortCode string) (string, error)
}

type urlService struct {
	repo repository.URLRepository
	rnd  *rand.Rand
}

func NewURLService(repo repository.URLRepository) URLService {
	source := rand.NewSource(time.Now().UnixNano())
	return &urlService{
		repo: repo,
		rnd:  rand.New(source),
	}
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const codeLength = 6

func (s *urlService) generateShortCode() string {
	b := make([]byte, codeLength)
	for i := range b {
		b[i] = charset[s.rnd.Intn(len(charset))]
	}
	return string(b)
}

func (s *urlService) ShortenURL(originalURL string) (*models.URL, error) {
	// Check if already exists
	existingURL, err := s.repo.GetByOriginalURL(originalURL)
	if err != nil {
		return nil, err
	}
	if existingURL != nil {
		return existingURL, nil
	}

	// Generate new code
	// In a real app, we should check for collisions and retry
	shortCode := s.generateShortCode()

	newURL := &models.URL{
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now(),
	}

	err = s.repo.Save(newURL)
	if err != nil {
		return nil, err
	}

	return newURL, nil
}

func (s *urlService) GetOriginalURL(shortCode string) (string, error) {
	url, err := s.repo.GetByCode(shortCode)
	if err != nil {
		return "", err
	}
	return url.OriginalURL, nil
}
