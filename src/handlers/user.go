package handlers

import (
	"kittymail-api/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJpc3MiOiJ0ZXN0IiwiZXhwIjoxNzkzNzQwNzgzLCJpYXQiOjE3OTM3MzcxODN9._eG1q5fBkeePGZJyd0d18QFYFu9MHzotoi8cgDujf0c"`
}

type UserLogin struct {
	Email    string `json:"email" binding:"required"`
	Password []byte `json:"password" binding:"required"`
}


type CreateUserResponse struct {
	Message string `json:"message"`
	Id      uint   `json:"Id"`
}

// @Summary Register a new account
// @Tags User
// @Accepts json
// @Param Request body UserLogin true "User login info"
// @Success 201 {object} LoginResponse "Account Created"
// @Failure 400 "Missing arguments"
// @Failure 406 "User name or password too long"
// @Failure 409 "User with that name already exists"
// @Failure 500 "Failed to generate JWT token"
// @Failure 503 "Failed to reach database"
// @Router /user/create [post]
func (h *Handlers) CreateUser(c *gin.Context) {
	var req UserLogin
	if err := c.BindJSON(&req); err != nil {
		return
	}

	// TODO name and password validation

	var resp CreateUserResponse
	statusCode, err := h.DBClient.DoRequest("POST", "/user/register", req, &resp)

	if err != nil || statusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	token, err := auth.GenerateToken(resp.Id)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{})
		return
	}

	c.JSON(http.StatusCreated, LoginResponse{Token: token})
}

// @Summary Delete an account
// @Tags User
// @Security BearerAuth
// @Success 202 "Account deleted"
// @Failure 401 "Invalid or expired JWT token"
// @Failure 404 "User not found"
// @Failure 503 "Failed to reach database"
// @Router /user/delete [delete]
func (h *Handlers) DeleteUser(c *gin.Context) {
	userID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}

	var resp any
	statusCode, err := h.DBClient.DoRequest("DELETE", "/user/delete", map[string]any{"id": userID}, &resp)

	if err != nil || statusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{})
}
