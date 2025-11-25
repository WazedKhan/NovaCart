package service

import "github.com/WazedKhan/NovaCart/services/user-service/internal/model"

type UserService interface {
    GetAllUsers() []model.User
}

type userService struct{}

func NewUserService() UserService {
    return &userService{}
}

func (s *userService) GetAllUsers() []model.User {
    return model.DummyUsers()
}
