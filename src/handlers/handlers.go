package handlers

import (
	"kittymail-api/auth"
	"kittymail-api/dbclient"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	DBClient *dbclient.Client
}

func NewHandlers(db *dbclient.Client) *Handlers {
	return &Handlers{DBClient: db}
}

func (h *Handlers) Load(router *gin.Engine) {
	user := router.Group("/user")

	user.POST("/login", h.Login)
	user.POST("/create", h.CreateUser)
	user.DELETE("/delete", auth.VerifyToken(), h.DeleteUser)
}
