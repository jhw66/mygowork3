package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/domain"
)

type TasksController struct {
	TaskUsecase domain.TasksUsecase
}

func (tk *TasksController) Create(c *gin.Context) {
	task := domain.CreateTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"meg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Create(&task)
	c.JSON(res.Status, res)
	//c.JSON() 已经自动帮你完成了序列化，不需要再手动调用 json.Marshal
}

func (tk *TasksController) Update(c *gin.Context) {
	task := domain.UpdateTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"meg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Update(&task)
	c.JSON(res.Status, res)
}

func (tk *TasksController) Show(c *gin.Context) {
	task := domain.ShowTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"meg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Show(&task)
	c.JSON(res.Status, res)
}

func (tk *TasksController) Delete(c *gin.Context) {
	task := domain.DeleteTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"meg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"meg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Delete(&task)
	c.JSON(res.Status, res)
}
