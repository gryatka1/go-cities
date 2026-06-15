package repository

import (
	"cities/internal/models"

	"gorm.io/gorm"
)

type CityInfoRequestRepository struct {
	db *gorm.DB
}

func NewCityInfoRequestRepository(db *gorm.DB) *CityInfoRequestRepository {
	return &CityInfoRequestRepository{db: db}
}

func (cr *CityInfoRequestRepository) Create(cityInfoRequest models.CityInfoRequest) error {
	return cr.db.Create(&cityInfoRequest).Error
}

func (cr *CityInfoRequestRepository) FindById(id string) (models.CityInfoRequest, error) {
	var cityInfoRequest models.CityInfoRequest
	err := cr.db.Preload("City").Where("id = ?", id).First(&cityInfoRequest).Error
	if err != nil {
		return models.CityInfoRequest{}, err
	}

	return cityInfoRequest, nil
}

func (cr *CityInfoRequestRepository) Update(cityInfoRequest models.CityInfoRequest) error {
	return cr.db.Save(&cityInfoRequest).Error
}
