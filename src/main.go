package main

import (
	"kittymail-api/dbclient"
	"kittymail-api/handlers"
	_ "kittymail-api/handlers"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "kittymail-api/docs"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT token authorization
func main() {
	// TODO Load URL from environment
	db := dbclient.NewClient("http://localhost:8081")
	handlers := handlers.NewHandlers(db)
	router := gin.Default()

	handlers.Load(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":8080")
}
