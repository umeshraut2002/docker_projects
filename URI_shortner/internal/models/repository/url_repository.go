package repository

import (
	"go-url-shortener/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URLRepository interface {
	Create(originalURL, shortCode string) (*models.URL, error)
	FindByShortCode(code string) (*models.URL, error)
	FindAll() ([]models.URL, error)
	FindByID(id uuid.UUID) (*models.URL, error)
	Update(id uuid.UUID, originalURL string, shortCode string) (*models.URL, error)
	Delete(id uuid.UUID) error
	IncrementClickCount(id uuid.UUID) error
}

type urlRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) URLRepository {
	return &urlRepository{db: db}
}

func (r *urlRepository) Create(originalURL, shortCode string) (*models.URL, error) {
	u := &models.URL{OriginalURL: originalURL, ShortCode: shortCode}
	if err := r.db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (r *urlRepository) FindByShortCode(code string) (*models.URL, error) {
	var u models.URL
	if err := r.db.Where("short_code = ?", code).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *urlRepository) FindAll() ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Order("created_at desc").Find(&urls).Error; err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *urlRepository) FindByID(id uuid.UUID) (*models.URL, error) {
	var u models.URL
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *urlRepository) Update(id uuid.UUID, originalURL string, shortCode string) (*models.URL, error) {
	var u models.URL
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	u.OriginalURL = originalURL
	u.ShortCode = shortCode
	if err := r.db.Save(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *urlRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.URL{}, "id = ?", id).Error
}

func (r *urlRepository) IncrementClickCount(id uuid.UUID) error {
	// Atomic increment
	return r.db.Model(&models.URL{}).Where("id = ?", id).UpdateColumn("click_count", gorm.Expr("click_count + 1")).Error
}

