package cache

import (
	"context"

	"github.com/jhw66/todo_list/conf"
	"github.com/redis/go-redis/v9"
)

var (
	Rdb *redis.Client
	Ctx = context.Background()
)

func InitRedis() {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     conf.RdbAddr,
		Password: conf.RdbPw,
		DB:       conf.RdbDb,
	})

	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		panic("Redis 连接失败: " + err.Error())
	}
}
