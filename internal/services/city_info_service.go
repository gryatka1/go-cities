package services

import (
	"cities/internal/clients/openmeteo"
	"cities/internal/models"
	"cities/internal/repository"
	"cities/internal/shared/clock"
	"cities/internal/shared/uuid"
	"context"
	"encoding/json"
	"time"
)

type CityInfoService struct {
	cityRepository            *repository.CityRepository
	openmeteoClient           *openmeteo.OpenmeteoClient
	cityInfoRequestRepository *repository.CityInfoRequestRepository
	uuidFactory               *uuid.UuidFactory
	clockFactory              *clock.ClockFactory
	cityInfoRepository        *repository.CityInfoRepository
}

func NewCityInfoService(
	cityRepository *repository.CityRepository,
	openmeteoClient *openmeteo.OpenmeteoClient,
	cityInfoRequestRepository *repository.CityInfoRequestRepository,
	uuidFactory *uuid.UuidFactory,
	clockFactory *clock.ClockFactory,
	cityInfoRepository *repository.CityInfoRepository,
) *CityInfoService {
	return &CityInfoService{
		cityRepository:            cityRepository,
		openmeteoClient:           openmeteoClient,
		cityInfoRequestRepository: cityInfoRequestRepository,
		uuidFactory:               uuidFactory,
		clockFactory:              clockFactory,
		cityInfoRepository:        cityInfoRepository,
	}
}

func (cis *CityInfoService) RequestCityInfo(ctx context.Context, id string) error {
	city, err := cis.cityRepository.FindByExternalId(id)
	if err != nil {
		return err
	}

	timezone, err := time.LoadLocation(city.Timezone)
	if err != nil {
		return err
	}

	cityInfoRequest := models.CityInfoRequest{
		Id:          cis.uuidFactory.NewUuid(),
		CityId:      city.Id,
		Status:      models.RequestStatusCreated,
		RequestDate: cis.clockFactory.NowInTimezone(timezone),
		CreatedAt:   cis.clockFactory.Now(),
	}

	err = cis.cityInfoRequestRepository.Create(cityInfoRequest)
	if err != nil {
		return err
	}

	return nil
}

func (cis *CityInfoService) SearchWeatherForecast(ctx context.Context, id string) error {
	cityInfoRequest, err := cis.cityInfoRequestRepository.FindById(id)
	if err != nil {
		return err
	}

	weatherForecast, err := cis.openmeteoClient.WeatherForecast(ctx, openmeteo.WeatherForecastRequest{
		Latitude:  cityInfoRequest.City.Latitude,
		Longitude: cityInfoRequest.City.Longitude,
	})
	if err != nil {
		return err
	}

	cityInfo := models.CityInfo{
		Id:                cis.uuidFactory.NewUuid(),
		CityId:            cityInfoRequest.CityId,
		CityName:          cityInfoRequest.City.Name,
		InfoDate:          cityInfoRequest.RequestDate,
		CityInfoRequestId: cityInfoRequest.Id,
	}

	hourlyData, err := json.Marshal(weatherForecast)
	if err != nil {
		return err
	}

	cityWeather := models.CityWeather{
		Id:         cis.uuidFactory.NewUuid(),
		CityInfoId: cityInfo.Id,
		HourlyData: hourlyData,
	}

	cityInfoRequest.WeatherAt = cis.clockFactory.Now()
	cityInfoRequest.Status = models.RequestStatusWeatherFetched

	cityInfo.Weather = &cityWeather

	err = cis.cityInfoRepository.Create(cityInfo)
	if err != nil {
		return err
	}

	cis.cityInfoRequestRepository.Update(cityInfoRequest)
	if err != nil {
		return err
	}

	return nil
}
