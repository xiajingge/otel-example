package main

import (
	"context"
	"log"
	"otel-demo/interal/repository"
	"otel-demo/interal/repository/dao"
	"otel-demo/interal/server"
	"otel-demo/interal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	ctx := context.Background()
	provider, err := initOTel(ctx)
	if err != nil {
		panic(err)
	}
	defer shutdownOTel(provider)

	db, err := gorm.Open(mysql.Open("root:abc123@tcp(localhost:3316)/otel"))
	if err != nil {
		panic(err)
	}

	userService := service.NewUserService(repository.NewUserRepository(dao.NewUserDAO(db)))
	appServer := server.NewServer(userService)
	s := gin.Default()
	appServer.Start(s)
	log.Fatal(s.Run(":8080"))
}
