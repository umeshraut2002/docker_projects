package services

import (
	"errors"
	"go-url-shortener/internal/models"
	"go-url-shortener/internal/models/repository"
	"go-url-shortener/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URLService interface {
	CreateShortURL(originalURL string) (*models.URL, error)
	GetByShortCode(code string) (*models.URL, error)
	ListAll() ([]models.URL, error)
	UpdateURL(id uuid.UUID, originalURL string, shortCode string) (*models.URL, error)
	DeleteURL(id uuid.UUID) error
	IncrementClickCount(id uuid.UUID) error
}

type urlService struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) URLService {
	return &urlService{repo: repo}
}

func (s *urlService) CreateShortURL(originalURL string) (*models.URL, error) {
	if err := utils.ValidateURL(originalURL); err != nil {
		return nil, err
	}

	// Generate a short code and rely on DB unique index to avoid collisions.
	for i := 0; i < 5; i++ {
		code := utils.GenerateShortCode(8)
		u, err := s.repo.Create(originalURL, code)
		if err == nil {
			return u, nil
		}
		if utils.IsUniqueConstraintError(err) {
			continue
		}
		return nil, err
	}
	return nil, errors.New("could not generate unique short code")
}

func (s *urlService) GetByShortCode(code string) (*models.URL, error) {
	return s.repo.FindByShortCode(code)
}

func (s *urlService) ListAll() ([]models.URL, error) {
	return s.repo.FindAll()
}

func (s *urlService) UpdateURL(id uuid.UUID, originalURL string, shortCode string) (*models.URL, error) {
	if err := utils.ValidateURL(originalURL); err != nil {
		return nil, err
	}
	if err := utils.ValidateShortCode(shortCode); err != nil {
		return nil, err
	}

	u, err := s.repo.Update(id, originalURL, shortCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (s *urlService) DeleteURL(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *urlService) IncrementClickCount(id uuid.UUID) error {
	// id exists for redirect flow, but keep logic consistent.
	return s.repo.IncrementClickCount(id)
}

