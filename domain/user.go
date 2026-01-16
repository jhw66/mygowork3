package domain

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	UserName       string `gorm:"type:varchar(64);not null;uniqueIndex:idx_user_name"`
	PasswordDigest string `gorm:"type:varchar(255);not null"` //存储的是密文，也就是加密后的密码
}
