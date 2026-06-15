package repository

import (
	"cities/internal/dto"
	"cities/internal/models"

	"gorm.io/gorm"
)

type CityRepository struct {
	db *gorm.DB
}

func NewCityRepository(db *gorm.DB) *CityRepository {
	return &CityRepository{db: db}
}

func (cr *CityRepository) Create(city models.City) error {
	return cr.db.Create(&city).Error
}

func (cr *CityRepository) FindAll() ([]models.City, error) {
	var cities []models.City
	result := cr.db.Find(&cities)

	return cities, result.Error
}

func (cr *CityRepository) DeleteByExternalID(id string) error {
	return cr.db.Where("external_id = ?", id).Delete(&models.City{}).Error
}

func (cr *CityRepository) FindByExternalId(externalID string) (models.City, error) {
	var city models.City
	result := cr.db.Where("external_id = ?", externalID).Limit(1).Find(&city)

	return city, result.Error
}
