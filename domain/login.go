package domain

type LoginRequest struct {
	UserName string `form:"user_name" json:"user_name" binding:"required,min=3,max=15"`
	//表示这个字段既可以从 JSON 请求体中取值，也可以从表单参数中取值并且Gin 在绑定参数时自动做参数校验，不符合规则就直接报错
	PassWord string `form:"password" json:"password" binding:"required,min=5,max=16"`
}

type LoginRepository interface {
	Register(login *LoginRequest) Response
	Login(login *LoginRequest) Response
}

type LoginUsecase interface {
	Register(login *LoginRequest) Response
	Login(login *LoginRequest) Response
}
