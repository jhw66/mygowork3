package models

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jhw66/todo_list/conf"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 在其他模块引入models时会自动执行init()方法
// Go 的 init() 是特殊函数,但是DatabaseInit 是普通函数不会自动执行
func Init() *Database {
	// fmt.Println(dsn)
	dsn := conf.GetMysqlDSN()

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // 输出到控制台
		logger.Config{
			SlowThreshold:             time.Second, // 慢 SQL 阈值
			LogLevel:                  logger.Info, //输出所有 SQL
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:                                   newLogger,
		SkipDefaultTransaction:                   true, //禁用事务(不使用时禁用可提高效率)
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		// fmt.Println(err)
		panic("数据库连接失败")
	} else {
		fmt.Println("数据库连接成功")
	}
	Migration(db)
	return &Database{DB: db}
}
