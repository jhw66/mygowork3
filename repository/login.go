package repository

import (
	"github.com/jhw66/todo_list/domain"
	encry "github.com/jhw66/todo_list/internal/Encryption"
	jwt "github.com/jhw66/todo_list/internal/jwt"
	"github.com/jhw66/todo_list/models"
)

type loginRepository struct {
	database *models.Database
}

func NewLoginRepository(db *models.Database) domain.LoginRepository {
	return &loginRepository{
		database: db,
	}
}

func (repo *loginRepository) Register(login *domain.LoginRequest) domain.Response {
	var user domain.User
	if repo.database.FindUserByUsername(login.UserName, &user) != nil {
		return domain.Response{
			Status: 400,
			Msg:    "存在用户，无需注册",
		}
	}
	user.UserName = login.UserName
	//密码加密
	if err := encry.SetPassword(login.PassWord, &user); err != nil {
		return domain.Response{
			Status: 400,
			Msg:    err.Error(),
		}
	}
	//创建用户
	if repo.database.CreateUser(&user) != nil {
		return domain.Response{
			Status: 400,
			Msg:    "数据库操作错误",
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "用户注册成功",
	}
}

func (repo *loginRepository) Login(login *domain.LoginRequest) domain.Response {
	var user domain.User
	if err := repo.database.FindUserByUsername(login.UserName, &user); err == nil {
		return domain.Response{
			Status: 400,
			Msg:    "用户不存在,请先登录",
		}
	}
	if encry.CheckPassword(login.PassWord, user) == false {
		return domain.Response{
			Status: 400,
			Msg:    "密码错误",
		}
	}

	token, err := jwt.GenerateToken(int(user.ID), login.UserName, login.PassWord)
	if err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "Token签发错误",
		}
	}
	return domain.Response{
		Status: 200,
		Data: domain.TokenData{
			Username: login.UserName,
			Token:    token,
		},
		Msg: "登录成功",
	}
}
