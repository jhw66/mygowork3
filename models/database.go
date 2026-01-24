package models

import (
	"errors"

	"github.com/jhw66/todo_list/domain"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func (d *Database) FindUserByUsername(username string, user *domain.User) error {
	var count int64
	d.DB.Where("user_name=?", username).First(&user).Count(&count)
	if count == 1 {
		return errors.New("存在用户，无需注册")
	}
	return nil
}

func (d *Database) CreateUser(user *domain.User) error {
	return d.DB.Create(user).Error
}

func (d *Database) UsernameToId(username string) (uint, error) {
	var user domain.User
	result := d.DB.Where("user_name=?", username).First(&user)
	if result.Error != nil {
		return 0, result.Error
	}
	return user.ID, nil
}

func (d *Database) FindTaskById(id uint, task *domain.Task) error {
	return d.DB.First(task, id).Error

}

// 增
// 添加一条新的待办事项

func (d *Database) CtreateTask(task *domain.Task) error {
	return d.DB.Create(task).Error
}

// 查
// 查看所有 已完成/未完成/所有 事项。 (需要分页)
// 输入关键词查询事项。（需要分页）

func (d *Database) ShowTask(task *domain.ShowTask, uid uint, count *int64, tasks *[]domain.Task) error {
	return d.DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&domain.Task{}).Preload("User").Where("uid = ?", uid)
		if task.Status != nil {
			query = query.Where("status = ?", *task.Status)
		}
		if task.Info != "" {
			query = query.Where("title LIKE ? OR content LIKE ?", "%"+task.Info+"%", "%"+task.Info+"%")
		}
		if err := query.Count(count).Error; err != nil {
			return err
		}
		if err := query.Limit(task.PageSize).Offset((task.PageNum - 1) * task.PageSize).Find(tasks).Error; err != nil {
			return err
		}

		//view 已经交给 Redis 管理，MySQL 不允许在请求链路里再动它
		// if len(*tasks) > 0 {
		// 	titles := make([]string, len(*tasks))
		// 	for _, t := range *tasks {
		// 		titles = append(titles, t.Title)
		// 	}
		// 	if err := tx.Model(&domain.Task{}).
		// 		Where("title IN ?", titles).
		// 		UpdateColumn("view", gorm.Expr("view + ?", 1)).Error; err != nil {
		// 		return err
		// 	}
		// }

		return nil
	})
}

// 改
// 将 一条/所有 代办事项设置为已完成
// 将 一条/所有 已完成事项设置为待办

func (d *Database) UpdateTask(task *domain.Task) error {
	db := d.DB.Model(&domain.Task{}).Where("uid = ?", task.Uid)

	if task.Title != "" {
		db = db.Where("title = ?", task.Title)
	}
	var count int64
	db.Count(&count)
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return db.Update("status", task.Status).Error
}

// 删
// 删除 一条/所有已经完成/所有待办/所有 事项

func (d *Database) DeleteTask(task *domain.Task) error {
	db := d.DB.Where("uid = ?", task.Uid)
	if task.Title != "" {
		db = db.Where("title = ?", task.Title)
	}
	return db.Delete(&domain.Task{}).Error
}
