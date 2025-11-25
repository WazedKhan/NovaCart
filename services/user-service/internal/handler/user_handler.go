package handler

import (
	"net/http"

	"github.com/WazedKhan/NovaCart/services/user-service/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{userService: s}
}

func (h *UserHandler) UserList(c *gin.Context) {
	users := h.userService.GetAllUsers()
	c.JSON(http.StatusOK, gin.H{"users": users})
}

// Example placeholders
func (h *UserHandler) GetUserByID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "single user"})
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "user created"})
}
