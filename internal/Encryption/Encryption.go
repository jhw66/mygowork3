package Encryption

import (
	"github.com/jhw66/todo_list/domain"
	"golang.org/x/crypto/bcrypt"
)

// 加密
func SetPassword(password string, user *domain.User) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}
	user.PasswordDigest = string(bytes)
	return nil
}

// 验证密码
func CheckPassword(password string, user domain.User) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordDigest), []byte(password))
	return err == nil
}
