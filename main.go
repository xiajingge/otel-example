package main

import (
	"otel-demo/interal/repository"
	"otel-demo/interal/repository/dao"
	"otel-demo/interal/server"
	"otel-demo/interal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(mysql.Open("root:abc123@tcp(localhost:3316)/otel"))
	if err != nil {
		panic(err)
	}

	userService := service.NewUserService(repository.NewUserRepository(dao.NewUserDAO(db)))
	server := server.NewServer(userService)
	s := gin.Default()
	server.Start(s)
	s.Run(":8080")
}
