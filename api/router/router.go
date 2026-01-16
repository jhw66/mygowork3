package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/api/middleware"
	"github.com/jhw66/todo_list/models"
)

func Setup(db *models.Database) *gin.Engine {
	r := gin.Default()
	login := r.Group("")
	NewloginRouter(db, login)

	tasks := r.Group("")
	tasks.Use(middleware.JWT())
	NewtasksRouter(db, tasks)

	return r
}
