package usecase

import (
	"github.com/jhw66/todo_list/domain"
)

type TasksUseCase struct {
	repo domain.TasksRepository
}

func NewTasksUseCase(repo domain.TasksRepository) domain.TasksUsecase {
	return &TasksUseCase{
		repo: repo,
	}
}

func (uc *TasksUseCase) Create(task *domain.CreateTask) domain.Response {
	return uc.repo.Create(task)
}
func (uc *TasksUseCase) Show(task *domain.ShowTask) domain.Response {
	return uc.repo.Show(task)
}
func (uc *TasksUseCase) Update(task *domain.UpdateTask) domain.Response {
	return uc.repo.Update(task)
}
func (uc *TasksUseCase) Delete(task *domain.DeleteTask) domain.Response {
	return uc.repo.Delete(task)
}
