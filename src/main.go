package main

import (
	"api/auth"
	"net/http"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "api/docs"
)

func main() {
	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/ping", func(c *gin.Context) {
		token, err := auth.GenerateToken(3)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"Error": "Could not generate JWT Token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token": token,
		})
	})
	router.GET("/pong", auth.VerifyToken(), func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.Status(http.StatusUnauthorized)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": userID,
		})
	})
	router.Run("0.0.0.0:8080")
}
