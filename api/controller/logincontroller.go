package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/domain"
)

type LoginController struct {
	LoginUsecase domain.LoginUsecase
}

// @Summary 注册新用户
// @Description 用户注册入口
// @Tags 登录与注册
// @Accept json
// @Produce json
// @Param register body domain.LoginRequest true "注册信息"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /register [post]
func (lc *LoginController) Register(c *gin.Context) {
	login := domain.LoginRequest{}
	if err := c.ShouldBind(&login); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	res := lc.LoginUsecase.Register(&login)
	c.JSON(res.Status, res)
}

// @Summary 登录用户
// @Description 用户登录入口
// @Tags 登录与注册
// @Accept json
// @Produce json
// @Param login body domain.LoginRequest true "登录信息"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /login [post]
func (lc *LoginController) Login(c *gin.Context) {
	login := domain.LoginRequest{}
	if err := c.ShouldBind(&login); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	res := lc.LoginUsecase.Login(&login)
	c.JSON(res.Status, res)
}
