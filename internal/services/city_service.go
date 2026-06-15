package services

import (
	"cities/internal/clients/openmeteo"
	"cities/internal/dto"
	"cities/internal/models"
	"cities/internal/repository"
	"context"
	"strconv"

	"cities/internal/shared/uuid"
)

type CityService struct {
	geocodingClient *openmeteo.GeocodingClient
	cityRepository  *repository.CityRepository
	uuidFactory     *uuid.UuidFactory
}

func NewCityService(
	geocodingClient *openmeteo.GeocodingClient,
	cityRepository *repository.CityRepository,
	uuidFactory *uuid.UuidFactory,
) *CityService {
	return &CityService{
		geocodingClient: geocodingClient,
		cityRepository:  cityRepository,
		uuidFactory:     uuidFactory,
	}
}

func (cs *CityService) SearchCities(ctx context.Context, name, countryCode string) ([]dto.SearchCityResponse, error) {
	cities, err := cs.geocodingClient.SearchCities(ctx, openmeteo.SearchParams{
		Name:        name,
		CountryCode: countryCode,
	})

	var result []dto.SearchCityResponse
	for _, city := range cities {
		result = append(result, dto.SearchCityResponse{
			Id:      city.Id,
			Name:    city.Name,
			Country: city.Country,
			Region:  city.Region,
		})
	}

	return result, err
}

func (cs *CityService) AddCity(ctx context.Context, name, countryCode, id string) (dto.SearchCityResponse, error) {
	cities, err := cs.geocodingClient.SearchCities(ctx, openmeteo.SearchParams{
		Name:        name,
		CountryCode: countryCode,
	})
	if err != nil {
		return dto.SearchCityResponse{}, err
	}

	var newCity models.City
	intId, _ := strconv.Atoi(id)

	for _, city := range cities {
		if city.Id == intId {
			newCity = models.City{
				Id:         cs.uuidFactory.NewUuid(),
				Name:       city.Name,
				Country:    city.Country,
				Region:     city.Region,
				Latitude:   city.Latitude,
				Longitude:  city.Longitude,
				ExternalID: city.Id,
				Timezone:   city.Timezone,
			}
		}
	}

	errRepo := cs.cityRepository.Create(newCity)
	if errRepo != nil {
		return dto.SearchCityResponse{}, errRepo
	}

	return dto.SearchCityResponse{
		Id:      newCity.ExternalID,
		Name:    newCity.Name,
		Country: newCity.Country,
		Region:  newCity.Region,
	}, nil
}

func (cs *CityService) GetCities() ([]dto.SearchCityResponse, error) {
	cities, err := cs.cityRepository.FindAll()
	if err != nil {
		return nil, err
	}

	var result []dto.SearchCityResponse
	for _, city := range cities {
		result = append(result, dto.SearchCityResponse{
			Id:      city.ExternalID,
			Name:    city.Name,
			Country: city.Country,
			Region:  city.Region,
		})
	}

	return result, nil
}

func (cs *CityService) DeleteCityByExternalId(id string) error {
	return cs.cityRepository.DeleteByExternalID(id)
}
