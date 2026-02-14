package dao

import (
	"context"
	"otel-demo/model"

	"gorm.io/gorm"
)

type UserDAO interface {
	GetUserList(ctx context.Context) ([]*model.User, error)
}

type userDAO struct {
	// 数据库连接
	db *gorm.DB
}

func NewUserDAO(db *gorm.DB) *userDAO {
	return &userDAO{db: db}
}

func (u *userDAO) GetUserList(ctx context.Context) ([]*model.User, error) {
	var userList []*model.User
	err := u.db.WithContext(ctx).Find(&userList).Error
	if err != nil {
		return nil, err
	}
	return userList, nil
}
