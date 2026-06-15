package routes

import (
	"cities/internal/controllers"

	"github.com/gin-gonic/gin"
)

type Router struct {
	cityController       *controllers.CitiesController
	citiesInfoController *controllers.CitiesInfoController
}

func NewRouter(
	cityController *controllers.CitiesController,
	citiesInfoController *controllers.CitiesInfoController,
) *Router {
	return &Router{
		cityController:       cityController,
		citiesInfoController: citiesInfoController,
	}
}

func (router *Router) Routes(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		c.File("web/index.html")
	})

	citiesGroup := r.Group("/cities")
	{
		citiesGroup.GET("/search", router.cityController.SearchCities)
		citiesGroup.POST("/add", router.cityController.AddCity)
		citiesGroup.GET("/list", router.cityController.GetCities)
		citiesGroup.DELETE("/:id", router.cityController.DeleteCity)
	}

	citiesInfoGroup := r.Group("/cities-info")
	{
		citiesInfoGroup.GET("/list", router.citiesInfoController.CitiesInfoList)
		citiesInfoGroup.GET("/:id", router.citiesInfoController.GetCityInfo)
		citiesInfoGroup.POST("/request-info/:id", router.citiesInfoController.RequestCityInfo)
	}
}
