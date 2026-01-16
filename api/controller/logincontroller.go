package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/domain"
)

type LoginController struct {
	LoginUsecase domain.LoginUsecase
}

func (lc *LoginController) Register(c *gin.Context) {
	login := domain.LoginRequest{}
	if err := c.ShouldBind(&login); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	res := lc.LoginUsecase.Register(&login)
	c.JSON(res.Status, res)
}
func (lc *LoginController) Login(c *gin.Context) {
	login := domain.LoginRequest{}
	if err := c.ShouldBind(&login); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	res := lc.LoginUsecase.Login(&login)
	c.JSON(res.Status, res)
}
