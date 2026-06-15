package main

import (
	"cities/internal/config"
	"cities/internal/models"

	"github.com/gin-gonic/gin"
)

func init() {
	config.LoadEnvVariables()
	config.ConnectDB()
	models.AutoMigrate(config.DB)
}

func main() {
	r := gin.Default()

	config.InitApiDependencies(r)

	r.Run()
}
