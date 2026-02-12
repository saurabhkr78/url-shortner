package repository

import (
	"database/sql"
	"errors"
	"url-shortener/internal/models"
)

type URLRepository interface {
	Save(url *models.URL) error
	GetByCode(code string) (*models.URL, error)
	GetByOriginalURL(originalURL string) (*models.URL, error)
}

type postgresURLRepository struct {
	db *sql.DB
}

func NewPostgresURLRepository(db *sql.DB) URLRepository {
	return &postgresURLRepository{db: db}
}

func (r *postgresURLRepository) Save(url *models.URL) error {
	query := `INSERT INTO urls (original_url, short_code, created_at) 
			  VALUES ($1, $2, $3) RETURNING id`

	err := r.db.QueryRow(query, url.OriginalURL, url.ShortCode, url.CreatedAt).Scan(&url.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *postgresURLRepository) GetByCode(code string) (*models.URL, error) {
	query := `SELECT id, original_url, short_code, created_at FROM urls WHERE short_code = $1`

	url := &models.URL{}
	err := r.db.QueryRow(query, code).Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("URL not found")
		}
		return nil, err
	}
	return url, nil
}

func (r *postgresURLRepository) GetByOriginalURL(originalURL string) (*models.URL, error) {
	query := `SELECT id, original_url, short_code, created_at FROM urls WHERE original_url = $1`

	url := &models.URL{}
	err := r.db.QueryRow(query, originalURL).Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil if not found, let service handle it
		}
		return nil, err
	}
	return url, nil
}
