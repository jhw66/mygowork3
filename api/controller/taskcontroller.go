package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/jhw66/todo_list/domain"
)

type TasksController struct {
	TaskUsecase domain.TasksUsecase
}

// @Summary 创建任务
// @Description 用户创建任务
// @Tags 任务管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param createtask body domain.CreateTask true "创建任务信息"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /create [post]
func (tk *TasksController) Create(c *gin.Context) {
	task := domain.CreateTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"msg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Create(&task)
	c.JSON(res.Status, res)
	//c.JSON() 已经自动帮你完成了序列化，不需要再手动调用 json.Marshal
}

// @Summary 更新任务
// @Description 用户更新任务
// @Tags 任务管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param updatetask body domain.UpdateTask true "更新任务信息"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /update [put]
func (tk *TasksController) Update(c *gin.Context) {
	task := domain.UpdateTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"msg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Update(&task)
	c.JSON(res.Status, res)
}

// @Summary 查看任务
// @Description 用户查看任务
// @Tags 任务管理
// @Produce json
// @Security BearerAuth
// @Param page_num query int false "页码"
// @Param page_size query int false "每页数量"
// @Param status query int false "任务状态"
// @Param info query string false "任务信息关键词"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /show [get]
func (tk *TasksController) Show(c *gin.Context) {
	task := domain.ShowTask{}
	if err := c.ShouldBindQuery(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	res := tk.TaskUsecase.Show(username, &task)
	c.JSON(res.Status, res)
}

// @Summary 删除任务
// @Description 用户删除任务
// @Tags 任务管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param deletetask body domain.DeleteTask true "删除任务信息"
// @Success 200 {object} domain.Response
// @Failure 400 {object} map[string]interface{}
// @Router /delete [delete]
func (tk *TasksController) Delete(c *gin.Context) {
	task := domain.DeleteTask{}
	if err := c.ShouldBind(&task); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
			"msg":   "binding error",
		})
		return
	}
	username := c.MustGet("Username").(string)
	if task.UserName != username {
		c.JSON(400, gin.H{
			"msg": "error user",
		})
		return
	}
	res := tk.TaskUsecase.Delete(&task)
	c.JSON(res.Status, res)
}
