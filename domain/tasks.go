package domain

type CreateTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Title    string `json:"title" form:"title"`
	Content  string `json:"content" form:"content"`
	Status   int    `json:"status" form:"status"`
}

type ShowTask struct {
	Info     string `form:"info"`
	PageNum  int    `form:"page_num"`
	PageSize int    `form:"page_size"`
	Status   *int   `form:"status"`
}

type UpdateTask struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
	Title    string `json:"title" form:"title"`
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
	Show(username string, task *ShowTask) Response
	Update(task *UpdateTask) Response
	Delete(task *DeleteTask) Response
}

type TasksUsecase interface {
	Create(task *CreateTask) Response
	Show(username string, task *ShowTask) Response
	Update(task *UpdateTask) Response
	Delete(task *DeleteTask) Response
}
