package main

import (
	"github.com/jhw66/todo_list/api/router"
	conf "github.com/jhw66/todo_list/conf"
	models "github.com/jhw66/todo_list/models"
)

func main() {
	conf.Init()
	db := models.Init()

	r := router.Setup(db)
	r.Run(conf.HttpPort)
}
