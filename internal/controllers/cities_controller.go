package controllers

import (
	"cities/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CitiesController struct {
    cityService *services.CityService
}

func NewCitiesController(cityService *services.CityService) *CitiesController {
	return &CitiesController{cityService: cityService}
}

func (cc *CitiesController) SearchCities(ctx *gin.Context) {
	name := ctx.Query("name")
	countryCode := ctx.Query("countryCode")

	response, err := cc.cityService.SearchCities(ctx.Request.Context(), name, countryCode)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": response})
}

func (cc *CitiesController) AddCity(ctx *gin.Context) {
	id := ctx.Query("id")
	name := ctx.Query("name")
	countryCode := ctx.Query("countryCode")

	response, err := cc.cityService.AddCity(ctx.Request.Context(), name, countryCode, id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": response})
}

func (cc *CitiesController) GetCities(ctx *gin.Context) {
	response, err := cc.cityService.GetCities()

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": response})
}

func (cc *CitiesController) DeleteCity(ctx *gin.Context) {
	id := ctx.Param("id")

	err := cc.cityService.DeleteCityByExternalId(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "city deleted"})
}
