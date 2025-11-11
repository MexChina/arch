package middleware

import (
	"runtime/debug"

	"github.com/MexChina/arch"

	"github.com/MexChina/arch/logger"
)

// Recovery 恢复中间件
func Recovery() arch.HandlerFunc {
	return func(c *arch.Context) {
		defer func() {
			if err := recover(); err != nil {
				requestID := c.GetHeader("X-Request-ID")
				logger.WithRequestID(requestID).Printf("HTTP请求发生panic error=%v path=%s method=%s stack=%s",
					err,
					string(c.Path()),
					string(c.Method()),
					string(debug.Stack()),
				)
				c.JSON(500, "internal server error", map[string]any{"request_id": requestID})
			}
		}()

		c.Next()
	}
}

// CORS 跨域中间件
func CORS() arch.HandlerFunc {
	return func(c *arch.Context) {
		c.SetHeader("Access-Control-Allow-Origin", "*")
		c.SetHeader("Access-Control-Allow-Methods", "*")
		c.SetHeader("Access-Control-Allow-Headers", "*")
		if string(c.Method()) == "OPTIONS" {
			c.SetStatusCode(204)
			return
		}

		c.Next()
	}
}
