package routes

import (
	"github.com/WazedKhan/NovaCart/services/user-service/internal/handler"
	"github.com/gin-gonic/gin"
)

func UserRoutes(rg *gin.RouterGroup, userHandler *handler.UserHandler) {
	user := rg.Group("/users")

	user.GET("/", userHandler.UserList)
}
