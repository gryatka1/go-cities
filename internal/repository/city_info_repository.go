package repository

import (
	"cities/internal/models"

	"gorm.io/gorm"
)

type CityInfoRepository struct {
	db *gorm.DB
}

func NewCityInfoRepository(db *gorm.DB) *CityInfoRepository {
	return &CityInfoRepository{db: db}
}

func (cr *CityInfoRepository) Create(cityInfo models.CityInfo) error {
	return cr.db.Create(&cityInfo).Error
}
