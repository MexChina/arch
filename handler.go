package arch

import (
	"encoding/json"
	"fmt"

	"github.com/valyala/fasthttp"
)

// H 便捷的 map 类型
type H map[string]any

// HandlerFunc 处理器函数类型
type HandlerFunc func(*Context)

// Context 封装 fasthttp 的上下文
type Context struct {
	*fasthttp.RequestCtx
	Params   map[string]string // 路径参数
	index    int               // 中间件索引
	handlers []HandlerFunc     // 中间件链
	keys     map[string]string // 存储用户数据的

	responseCode int
	responseMsg  string
}

// JSON 返回 JSON 响应
func (c *Context) JSON(code int, msg string, data any) {
	c.SetContentType("application/json; charset=utf-8")
	c.SetStatusCode(fasthttp.StatusOK)

	c.responseCode = code
	c.responseMsg = msg

	if err := json.NewEncoder(c).Encode(H{"code": code, "msg": msg, "data": data}); err != nil {
		c.Error(err.Error(), fasthttp.StatusInternalServerError)
	}
}

// HTML 返回 HTML 响应
func (c *Context) HTML(code int, html string) {
	c.SetContentType("text/html; charset=utf-8")
	c.SetStatusCode(code)
	c.WriteString(html)
}

// Query 获取查询参数
func (c *Context) Query(key string) string {
	return string(c.QueryArgs().Peek(key))
}

// QueryDefault 获取查询参数，带默认值
func (c *Context) QueryDefault(key, defaultValue string) string {
	if value := c.Query(key); value != "" {
		return value
	}
	return defaultValue
}

// Post 获取表单参数
// application/x-www-form-urlencoded 格式
// multipart/form-data 格式
// 同时会解析 URL 查询参数
func (c *Context) Post(key string) string {
	return string(c.FormValue(key))
}

// Param 获取路径参数
func (c *Context) Param(key string) string {
	return c.Params[key]
}

// BindJSON 绑定 JSON 请求体
func (c *Context) BindJSON(obj any) error {
	return json.Unmarshal(c.PostBody(), obj)
}

// GetHeader 获取请求头
func (c *Context) GetHeader(key string) string {
	return string(c.Request.Header.Peek(key))
}

// SetHeader 设置响应头
func (c *Context) SetHeader(key, value string) {
	c.Response.Header.Set(key, value)
}

// Set 在上下文中设置键值对
func (c *Context) Set(key string, value any) {
	if c.keys == nil {
		c.keys = make(map[string]string)
	}
	c.keys[key] = fmt.Sprintf("%v", value)
}

// GetString 获取字符串值
func (c *Context) Get(key string) string {
	if c.keys == nil {
		return ""
	}
	return c.keys[key]
}

// Next 执行下一个中间件
func (c *Context) Next() {
	c.index++
	if c.index < len(c.handlers) {
		c.handlers[c.index](c)
	}
}

// GetResponseInfo 获取响应信息（供中间件使用）
func (c *Context) GetResponseStatus() (int, string) {
	return c.responseCode, c.responseMsg
}
