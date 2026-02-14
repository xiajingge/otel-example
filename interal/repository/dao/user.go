package dao

import (
	"context"
	"otel-demo/model"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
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
	ctx, span := otel.Tracer("otel-demo-dao").Start(ctx, "UserDAO.GetUserList")
	defer span.End()
	span.SetAttributes(
		attribute.String("db.operation", "SELECT"),
		attribute.String("db.table", "users"),
	)

	var userList []*model.User
	err := u.db.WithContext(ctx).Find(&userList).Error
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "query user list failed")
		return nil, err
	}

	span.SetStatus(codes.Ok, "success")
	return userList, nil
}
