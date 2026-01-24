package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jhw66/todo_list/cache"
	"github.com/jhw66/todo_list/domain"
	"github.com/jhw66/todo_list/internal/util"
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
	id, _ := repo.database.UsernameToId(task.UserName)

	taskModel := domain.Task{
		Uid:       id,
		Title:     task.Title,
		Status:    0,
		Content:   task.Content,
		StartTime: &now,
		CreateAt:  &now,
	}
	cache.DelRedTaskByUser(id)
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

func (repo *tasksRepository) Show(usernames string, task *domain.ShowTask) domain.Response {
	var tasks []domain.Task
	var taskscache domain.TaskCache
	var count int64

	id, _ := repo.database.UsernameToId(usernames)

	if task.PageSize == 0 {
		task.PageSize = 15
	}
	if task.PageNum == 0 {
		task.PageNum = 1
	}

	var CacheKey string
	if task.Status != nil {
		CacheKey = fmt.Sprintf("tasks:user:%d:page:%d:size:%d:status:%d:info:%s",
			id, task.PageNum, task.PageSize, *task.Status, task.Info)
	} else {
		CacheKey = fmt.Sprintf("tasks:user:%d:page:%d:size:%d:status:%d:info:%s",
			id, task.PageNum, task.PageSize, 3, task.Info)
	}

	val, err := cache.Rdb.Get(cache.Ctx, CacheKey).Result()
	if err == nil {
		fmt.Println("使用了redis")
		_ = json.Unmarshal([]byte(val), &taskscache)
		tasks = taskscache.Tasks
	} else {
		if err := repo.database.ShowTask(task, id, &count, &tasks); err != nil {
			return domain.Response{
				Status: 500,
				Msg:    "查询备忘录失败",
			}
		}
		taskscache.Tasks = tasks
		taskscache.Count = count
		bytes, _ := json.Marshal(taskscache)
		cache.Rdb.Set(cache.Ctx, CacheKey, bytes, time.Duration(util.RandInit(5, 15))*time.Minute)
	}

	Response := make([]domain.TaskResponse, len(tasks))
	for i, t := range tasks {
		endTime := int64(0)
		if t.EndTime != nil {
			endTime = t.EndTime.Unix()
		}

		view := cache.GetTaskView(t.Uid, t.Title, t.View)

		// view +1（异步）
		go cache.IncrTaskView(t.Uid, t.Title)

		Response[i] = domain.TaskResponse{
			Uid:       t.Uid,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			View:      view,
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
	uid, _ := repo.database.UsernameToId(task.UserName)

	newtask.Uid = uid
	newtask.Status = task.Status
	newtask.Title = task.Title
	cache.DelRedTaskByUser(uid)
	if err := repo.database.UpdateTask(&newtask); err != nil {
		return domain.Response{
			Status: 500,
			Msg:    err.Error(),
		}
	}
	return domain.Response{
		Status: 200,
		Msg:    "更新完成",
	}
}

func (repo *tasksRepository) Delete(task *domain.DeleteTask) domain.Response {
	uid, _ := repo.database.UsernameToId(task.UserName)
	var newtask domain.Task
	newtask.Uid = uid
	newtask.Status = task.Status
	newtask.Title = task.Title
	cache.DelRedTaskByUser(uid)
	cache.DelRedViewByUser(uid)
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
