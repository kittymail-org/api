package main

import (
	"kittymail-api/dbclient"
	"kittymail-api/handlers"
	_ "kittymail-api/handlers"
	"log"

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
	router := gin.Default()
	handlers := handlers.NewHandlers(db)
	handlers.Load(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
