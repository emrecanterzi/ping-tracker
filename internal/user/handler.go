package user

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup) {
	user := r.Group("/user")
	user.GET("/me", h.GetMe)
}

func (h *UserHandler) GetMe(c *gin.Context) {
	user := c.MustGet("user").(*User)

	fmt.Println(user)

	c.JSON(200, GetMeResponse{
		User: user.ToResponse(),
	})
}
