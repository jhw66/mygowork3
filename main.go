package main

import (
	"time"

	"github.com/jhw66/todo_list/api/router"
	cache "github.com/jhw66/todo_list/cache"
	conf "github.com/jhw66/todo_list/conf"
	models "github.com/jhw66/todo_list/models"
)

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
	r.Run(conf.HttpPort)
}
