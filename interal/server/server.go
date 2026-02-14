package server

import (
	"context"
	"net/http"
	"otel-demo/interal/service"

	"github.com/gin-gonic/gin"
)

type Server struct {
	userService service.UserService
}

func NewServer(userService service.UserService) *Server {
	return &Server{
		userService: userService,
	}
}
func (s *Server) Start(e *gin.Engine) {
	ug := e.Group("/users")
	ug.GET("/list", s.GetUserList)
}

func (s *Server) GetUserList(c *gin.Context) {
	ctx := context.Background()
	userList, err := s.userService.GetUserList(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed",
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "success",
		"data":    userList,
	})
}
