package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/api/controller"
	"github.com/jhw66/todo_list/models"
	"github.com/jhw66/todo_list/repository"
	"github.com/jhw66/todo_list/usecase"
)

func NewloginRouter(db *models.Database, group *gin.RouterGroup) {
	tr := repository.NewLoginRepository(db)
	tc := &controller.LoginController{
		LoginUsecase: usecase.NewLoginUseCase(tr),
	}
	group.POST("/login", tc.Login)
	group.POST("/register", tc.Register)
}
