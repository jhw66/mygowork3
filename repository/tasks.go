package repository

import (
	"time"

	"github.com/jhw66/todo_list/domain"
	"github.com/jhw66/todo_list/models"
)

type tasksRepository struct {
	database *models.Database
}

func NewtasksRepository(db *models.Database) domain.TasksRepository {
	return &tasksRepository{
		database: db,
	}
}

func (repo *tasksRepository) Create(task *domain.CreateTask) domain.Response {
	now := time.Now()
	id, err := repo.database.UsernameToId(task.UserName)
	if err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "获取用户ID失败",
		}
	}
	taskModel := domain.Task{
		Uid:       id,
		Title:     task.Title,
		Status:    0,
		Content:   task.Content,
		StartTime: &now,
		CreateAt:  &now,
	}
	if err := repo.database.CtreateTask(&taskModel); err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "创建备忘录失败",
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "备忘录创建成功",
	}
}

func (repo *tasksRepository) Show(task *domain.ShowTask) domain.Response {
	var tasks []domain.Task
	var count int64

	id, err := repo.database.UsernameToId(task.UserName)
	if err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "获取用户ID失败",
		}
	}
	if err := repo.database.ShowTask(task, id, &count, &tasks); err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "查询备忘录失败",
		}
	}

	Response := make([]domain.TaskResponse, len(tasks))
	for i, t := range tasks {
		endTime := int64(0)
		if t.EndTime != nil {
			endTime = t.EndTime.Unix()
		}
		Response[i] = domain.TaskResponse{
			Uid:       t.Uid,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			View:      t.View,
			CreatedAt: t.CreateAt.Unix(),
			StartTime: t.StartTime.Unix(),
			EndTime:   endTime,
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "ok",
		Data: domain.TaskListData{
			Items: Response,
			Total: count,
		},
	}
}

func (repo *tasksRepository) Update(task *domain.UpdateTask) domain.Response {
	var newtask domain.Task
	uid, err := repo.database.UsernameToId(task.UserName)
	if err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "获取用户ID失败",
		}
	}
	newtask.Uid = uid
	newtask.Status = task.Status
	newtask.Title = task.Title
	if err := repo.database.UpdateTask(&newtask); err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "更新失败",
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "更新完成",
	}
}

func (repo *tasksRepository) Delete(task *domain.DeleteTask) domain.Response {
	uid, err := repo.database.UsernameToId(task.UserName)
	if err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "获取用户ID失败",
		}
	}
	var newtask domain.Task
	newtask.Uid = uid
	newtask.Status = task.Status
	newtask.Title = task.Title
	if err := repo.database.DeleteTask(&newtask); err != nil {
		return domain.Response{
			Status: 500,
			Msg:    "删除失败",
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "删除成功",
	}
}
