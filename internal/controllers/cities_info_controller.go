package controllers

import (
	"cities/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CitiesInfoController struct {
	cityInfoService *services.CityInfoService
}

func NewCitiesInfoController(cityInfoService *services.CityInfoService) *CitiesInfoController {
	return &CitiesInfoController{cityInfoService: cityInfoService}
}

func (cic *CitiesInfoController) RequestCityInfo(ctx *gin.Context) {
	id := ctx.Query("id")
	err := cic.cityInfoService.RequestCityInfo(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "city info requested"})
}

func (cic *CitiesInfoController) CitiesInfoList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []string{"Moscow", "Berlin", "Paris"}})
}

func (cic *CitiesInfoController) GetCityInfo(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"id": id, "name": "Moscow"})
}
