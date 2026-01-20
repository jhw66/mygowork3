package cache

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jhw66/todo_list/domain"
	"github.com/jhw66/todo_list/models"
)

func SyncTaskViewToDB(db *models.Database) {
	keys, err := Rdb.Keys(Ctx, "task:user:*").Result()
	if err != nil {
		panic(err)
	}
	for _, key := range keys {
		parts := strings.Split(key, ":")
		uid, _ := strconv.Atoi(parts[2])
		title := parts[4]

		view, err := Rdb.Get(Ctx, key).Int()
		if err != nil {
			continue
		}

		db.DB.Model(&domain.Task{}).Where("uid=? AND title=?", uid, title).Update("view", view)
	}

}

func DelRedTaskByUser(uid uint) {
	key := fmt.Sprintf("task:users:%d:*", uid)
	keys, _ := Rdb.Keys(Ctx, key).Result()
	Rdb.Del(Ctx, keys...)
}

func DelRedViewByUser(uid uint) {
	key := fmt.Sprintf("task:user:%d:*", uid)
	keys, _ := Rdb.Keys(Ctx, key).Result()
	Rdb.Del(Ctx, keys...)
}
