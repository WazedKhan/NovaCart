package main

import (
	"github.com/gin-gonic/gin"

	"github.com/WazedKhan/NovaCart/services/user-service/internal/handler"
	routes "github.com/WazedKhan/NovaCart/services/user-service/internal/router"
	"github.com/WazedKhan/NovaCart/services/user-service/internal/service"
)

func main() {
	r := gin.Default()

	userService := service.NewUserService()
	userHandler := handler.NewUserHandler(userService)

	api := r.Group("/api/v1")
	routes.UserRoutes(api, userHandler)

	r.Run(":8080")
}
