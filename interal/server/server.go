package server

import (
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
	route := c.FullPath()
	ctx, span := startGetUserListSpan(c.Request.Context(), c.Request.Method, route)
	defer span.End()

	recordUserListRequest(ctx, c.Request.Method, route)

	userList, err := s.userService.GetUserList(ctx)
	if err != nil {
		markGetUserListSpanError(span, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed",
		})
		return
	}
	markGetUserListSpanSuccess(span)
	c.JSON(200, gin.H{
		"message": "success",
		"data":    userList,
	})
}
