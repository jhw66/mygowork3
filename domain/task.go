package domain

import (
	"time"
)

type Task struct {
	Uid       uint   `gorm:"not null"`
	Title     string `gorm:"index;not null"`
	Status    int    `gorm:"default:0"` //0未完成，1已完成
	View      int    `gorm:"default:0"`
	Content   string `gorm:"type:longtext"`
	CreateAt  *time.Time
	StartTime *time.Time
	EndTime   *time.Time
	User      User `gorm:"foreignKey:Uid;references:ID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
}

type TaskCache struct {
	Tasks []Task
	Count int64
}
