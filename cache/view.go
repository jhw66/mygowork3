package cache

import (
	"fmt"
	"time"
)

func taskViewKey(Uid uint, taskTitle string) string {
	return fmt.Sprintf("task:user:%d:tasktitle:%s", Uid, taskTitle)
}

func IncrTaskView(Uid uint, taskTitle string) {
	Rdb.Incr(Ctx, taskViewKey(Uid, taskTitle))
}

func GetTaskView(Uid uint, taskTitle string, mysqlView int) int {
	key := taskViewKey(Uid, taskTitle)

	val, err := Rdb.Get(Ctx, key).Int()
	if err == nil {
		return val
	}
	Rdb.Set(Ctx, key, mysqlView, 1*time.Hour)
	return mysqlView
}
