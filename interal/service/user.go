package service

import (
	"context"
	"otel-demo/interal/repository"
	"otel-demo/model"
)

type UserService interface {
	GetUserList(ctx context.Context) ([]*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *userService {
	return &userService{
		repo: repo,
	}
}

func (u *userService) GetUserList(ctx context.Context) ([]*model.User, error) {
	return u.repo.GetUserList(ctx)
}
