package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/api/controller"
	"github.com/jhw66/todo_list/models"
	"github.com/jhw66/todo_list/repository"
	"github.com/jhw66/todo_list/usecase"
)

func NewtasksRouter(db *models.Database, group *gin.RouterGroup) {
	tr := repository.NewtasksRepository(db)
	tc := &controller.TasksController{
		TaskUsecase: usecase.NewTasksUseCase(tr),
	}
	group.GET("/show", tc.Show)
	group.PUT("/update", tc.Update)
	group.DELETE("/delete", tc.Delete)
	group.POST("/create", tc.Create)
}
