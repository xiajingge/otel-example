package repository

import (
	"context"
	"otel-demo/interal/repository/dao"
	"otel-demo/model"
)

type UserRepository interface {
	GetUserList(ctx context.Context) ([]*model.User, error)
}

type userRepository struct {
	dao dao.UserDAO
}

func NewUserRepository(dao dao.UserDAO) *userRepository {
	return &userRepository{
		dao: dao,
	}
}

func (u *userRepository) GetUserList(ctx context.Context) ([]*model.User, error) {
	return u.dao.GetUserList(ctx)
}
