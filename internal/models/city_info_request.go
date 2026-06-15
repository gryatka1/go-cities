package models

import (
	"time"

	"github.com/google/uuid"
)

type RequestStatus string

const (
	RequestStatusCreated        RequestStatus = "created"
	RequestStatusWeatherFetched RequestStatus = "weather_fetched"
	RequestStatusNewsFetched    RequestStatus = "news_fetched"
	RequestStatusDone           RequestStatus = "done"
	RequestStatusFailed         RequestStatus = "failed"
)

type CityInfoRequest struct {
	Id          uuid.UUID     `gorm:"type:uuid;primaryKey" json:"id"`
	CityId      uuid.UUID     `gorm:"type:uuid;not null;index" json:"city_id"`
	City        City          `gorm:"foreignKey:CityId;references:Id" json:"-"`
	Status      RequestStatus `gorm:"not null" json:"status"`
	RequestDate time.Time     `gorm:"type:date;not null" json:"request_date"`

	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
	WeatherAt   time.Time `json:"weather_at,omitempty"`
	NewsAt      time.Time `json:"news_at,omitempty"`
	CompletedAt time.Time `json:"completed_at,omitempty"`

	CityInfoId uuid.UUID `gorm:"type:uuid;index" json:"city_info_id,omitempty"`
	CityInfo   *CityInfo `gorm:"foreignKey:CityInfoId;references:Id" json:"city_info,omitempty"`

	ErrorMessage string `json:"error_message,omitempty"`
}
