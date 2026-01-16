package domain

type CreateTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Title    string `json:"title" form:"title"`
	Content  string `json:"content" form:"content"`
	Status   int    `json:"status" form:"status"`
}

type ShowTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Info     string `form:"info"`
	PageNum  int    `json:"page_num" form:"page_num"`
	PageSize int    `json:"page_size" form:"page_size"`
	Status   *int   `json:"status" form:"status"`
}

type UpdateTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Title    string `json:"title" form:"title"`
	Content  string `json:"content" form:"content"`
	Status   int    `json:"status" form:"status"`
}

type DeleteTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Title    string `json:"title" form:"title"`
	Status   int    `json:"status" form:"status"`
}

type TasksRepository interface {
	Create(task *CreateTask) Response
	Show(task *ShowTask) Response
	Update(task *UpdateTask) Response
	Delete(task *DeleteTask) Response
}

type TasksUsecase interface {
	Create(task *CreateTask) Response
	Show(task *ShowTask) Response
	Update(task *UpdateTask) Response
	Delete(task *DeleteTask) Response
}
