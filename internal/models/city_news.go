package models

import (
	"time"

	"github.com/google/uuid"
)

type CityNews struct {
	Id          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CityInfoId  uuid.UUID `gorm:"type:uuid;not null;index" json:"city_info_id"`
	Title       string    `gorm:"not null" json:"title"`
	URL         string    `gorm:"not null" json:"url"`
	PublishedAt time.Time `gorm:"not null;index" json:"published_at"`
	Source      string    `json:"source,omitempty"`
}
