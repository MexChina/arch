package middleware

import (
	"github.com/MexChina/arch"
	"github.com/MexChina/arch/config"
	"github.com/MexChina/arch/logger"
	"github.com/MexChina/arch/xxtea"
)

// Auth 验证请求头信息
func Auth() arch.HandlerFunc {
	return func(c *arch.Context) {

		token := c.GetHeader("Authorization")
		tokenSource := "header"
		if token == "" {
			token = c.Query("t")
			tokenSource = "query"
			if token == "" {
				logger.Infow("认证失败", "reason", "未提供Token", "ip", c.RemoteIP())
				c.JSON(401, "未提供Token", nil)
				return // 直接返回，不执行后续中间件和处理器
			}
		}

		data, err := xxtea.DecryptData(token, config.GetGlobal().Key.Authorization)
		if err != nil {
			logger.Infow("认证失败", "reason", "token无效", "ip", c.RemoteIP(), "source", tokenSource)
			c.JSON(401, "token无效", nil)
			return // 直接返回，不执行后续中间件和处理器
		}
		// 认证成功，设置用户信息
		c.Set("user_id", data["id"])
		c.Set("user_name", data["name"])
		c.Set("user_phone", data["phone"])
		c.Set("user_email", data["email"])
		// 执行后续的中间件和处理器
		c.Next()
	}
}
