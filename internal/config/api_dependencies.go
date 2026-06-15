package config

import (
	"cities/internal/clients/openmeteo"
	"cities/internal/controllers"
	"cities/internal/repository"
	"cities/internal/routes"
	"cities/internal/services"
	"cities/internal/shared/clock"
	"cities/internal/shared/uuid"

	"github.com/gin-gonic/gin"
)

func InitApiDependencies(r *gin.Engine) (*gin.Engine, error) {
	citiesController := initCityController()
	citiesInfoController := initCityInfoController()

	router := routes.NewRouter(
		citiesController,
		citiesInfoController,
	)

	router.Routes(r)

	return r, nil
}

func initCityController() *controllers.CitiesController {
	openmeteoClient := openmeteo.NewGeocodingClient("https://geocoding-api.open-meteo.com/v1/search")
	cityRepository := repository.NewCityRepository(DB)
	uuidFactory := uuid.NewUuidFactory()
	cityService := services.NewCityService(
		openmeteoClient,
		cityRepository,
		uuidFactory,
	)
	citiesController := controllers.NewCitiesController(cityService)

	return citiesController
}

func initCityInfoController() *controllers.CitiesInfoController {
	openmeteoClient := openmeteo.NewOpenmeteoClient("https://api.open-meteo.com/v1/forecast")
	cityRepository := repository.NewCityRepository(DB)
	cityInfoRequestRepository := repository.NewCityInfoRequestRepository(DB)
	uuidFactory := uuid.NewUuidFactory()
	clockFactory := clock.NewClockFactory()
	cityInfoService := services.NewCityInfoService(
		cityRepository,
		openmeteoClient,
		cityInfoRequestRepository,
		uuidFactory,
		clockFactory,
	)
	citiesInfoController := controllers.NewCitiesInfoController(cityInfoService)

	return citiesInfoController
}
