package models

import (
	"github.com/jhw66/todo_list/domain"
	"gorm.io/gorm"
)

func Migration(DB *gorm.DB) {
	db := DB.Set("gorm:table_options", "ENGINE=InnoDB CHARSET=utf8mb4")
	db.AutoMigrate(&domain.User{}, &domain.Task{}) //User → Task,因为 Task 依赖 User（外键），顺序不能反。
}
