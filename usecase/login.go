package usecase

import (
	"github.com/jhw66/todo_list/domain"
)

type LoginUseCase struct {
	repo domain.LoginRepository
}

func NewLoginUseCase(repo domain.LoginRepository) domain.LoginUsecase {
	return &LoginUseCase{
		repo: repo,
	}
}

func (uc *LoginUseCase) Register(login *domain.LoginRequest) domain.Response {
	return uc.repo.Register(login)
}
func (uc *LoginUseCase) Login(login *domain.LoginRequest) domain.Response {
	return uc.repo.Login(login)
}
