package models

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type CityWeather struct {
	Id         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CityInfoId uuid.UUID `gorm:"type:uuid;not null;" json:"city_info_id"`
	CityInfo   CityInfo  `gorm:"foreignKey:CityInfoId;references:Id" json:"-"`

	HourlyData datatypes.JSON `gorm:"type:jsonb" json:"hourly_data,omitempty"`
}
