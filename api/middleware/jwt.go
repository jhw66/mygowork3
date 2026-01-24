package middleware

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/jhw66/todo_list/internal/jwt"
)

func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var claim *jwt.MyClaims
		code := 200
		token := c.GetHeader("Authorization")
		if token == "" {
			code = 401 //401：未提供凭证

		} else {
			var err error
			claim, err = jwt.ParseToken(token)
			if err != nil {
				code = 403 //403：凭证无效 / 无权限
				// } else if claim == nil {
				// 	code = 403
				//如果 ParseToken 成功：claim 一定不为 nil,这个判断没有实际意义,可以删掉
				// } else if time.Now().Unix() > claim.ExpiresAt.Unix() {
				// 	code = 403
				// JWT 库已经自动校验 exp过期 → err != nil你这里属于重复逻辑✔ 建议删掉
			}
		}
		if code != 200 {
			c.JSON(code, gin.H{
				"msg": "Token解析错误",
			})
			c.Abort()
			return
		}
		c.Set("Username", claim.Username)
		c.Next()
	}
}

//404：资源不存在（这里不合适）
//500：服务器内部错误（这里不合适）
//401：未提供凭证
//403：凭证无效 / 无权限
//400：请求错误
