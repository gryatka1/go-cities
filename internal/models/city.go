package models

import (
	"github.com/google/uuid"
)

type City struct {
	Id         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name       string    `gorm:"not null" json:"name"`
	Country    string    `json:"country,omitempty"`
	Region     string    `json:"region,omitempty"`
	Latitude   float64   `json:"latitude,omitempty"`
	Longitude  float64   `json:"longitude,omitempty"`
	ExternalID int       `gorm:"index" json:"external_id,omitempty"`
	Timezone   string    `json:"timezone,omitempty"`
}
