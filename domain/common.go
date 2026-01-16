package domain

//基础序列化器
type Response struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data"`
}

type TokenData struct {
	Username string `json:"username"`
	Token    string `json:"token"`
}

type TaskListData struct {
	Items []TaskResponse `json:"items"`
	Total int64          `json:"total"`
}

type TaskResponse struct {
	Uid       uint   `json:"uid"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	View      int    `json:"view"`
	Status    int    `json:"status"`
	CreatedAt int64  `json:"created_at"`
	StartTime int64  `json:"start_time"`
	EndTime   int64  `json:"end_time"`
}
