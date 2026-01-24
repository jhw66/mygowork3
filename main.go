package main

import (
	"time"

	"github.com/jhw66/todo_list/api/router"
	cache "github.com/jhw66/todo_list/cache"
	conf "github.com/jhw66/todo_list/conf"
	_ "github.com/jhw66/todo_list/docs"
	models "github.com/jhw66/todo_list/models"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

//@title ToDoList API 文档
//@version 1.0
//@description 这是ToDoList的API文档
//@termsOfService http://swagger.io/terms/

//@contact.name API Support
//@contact.url http://www.swagger.io/support
//@contact.email support@example.com

//@license.name MIT
//@license.url https://opensource.org/licenses/MIT

// @host localhost:3000
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	conf.Init()
	db := models.Init()
	cache.InitRedis()

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		for range ticker.C {
			cache.SyncTaskViewToDB(db)
		}
	}()

	r := router.Setup(db)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Run(conf.HttpPort)
}
