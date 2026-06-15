package models

import (
	"time"

	"github.com/google/uuid"
)

type CityInfo struct {
	Id       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CityId   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_city_info_city_date" json:"city_id"`
	CityName string    `gorm:"not null" json:"city_name"`
	InfoDate time.Time `gorm:"type:date;not null;uniqueIndex:idx_city_info_city_date" json:"info_date"`

	CityInfoRequestId uuid.UUID       `gorm:"type:uuid;not null;" json:"city_info_request_id"`
	CityInfoRequest   CityInfoRequest `gorm:"foreignKey:CityInfoRequestId;references:Id" json:"city_info_request,omitempty"`

	City    City         `gorm:"foreignKey:CityId;references:Id" json:"-"`
	News    []CityNews   `gorm:"foreignKey:CityInfoId" json:"news,omitempty"`
	Weather *CityWeather `gorm:"foreignKey:CityInfoId" json:"weather,omitempty"`
}
