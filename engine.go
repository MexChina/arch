package arch

import (
	"sync"
	"time"

	"github.com/valyala/fasthttp"
)

// Engine 框架引擎
type Engine struct {
	*RouterGroup
	router *Router
	pool   sync.Pool
	server *fasthttp.Server
}

// New 创建新的引擎实例
func New() *Engine {
	engine := &Engine{
		router: newRouter(),
	}
	engine.RouterGroup = &RouterGroup{engine: engine}
	engine.pool.New = func() any {
		return &Context{
			RequestCtx: nil,
			Params:     make(map[string]string),
			index:      -1,
			handlers:   nil,
		}
	}
	return engine
}

// Run 启动服务器
func (e *Engine) Run(addr string) error {
	e.server = &fasthttp.Server{
		Handler:               e.ServeHTTP,
		Name:                  "Hbhy",
		ReadTimeout:           10 * time.Second, // 读取超时
		WriteTimeout:          10 * time.Second, // 写入超时
		IdleTimeout:           30 * time.Second, // 空闲连接超时
		MaxIdleWorkerDuration: 10 * time.Second, // 空闲worker超时
		CloseOnShutdown:       true,             // 关闭时断开连接
		MaxConnsPerIP:         100,
		MaxRequestsPerConn:    1000,
		DisableKeepalive:      false,
	}
	return e.server.ListenAndServe(addr)
}

// Shutdown 关闭服务器
func (e *Engine) Shutdown() error {
	if e.server != nil {
		return e.server.Shutdown()
	}
	return nil
}

// ServeHTTP 实现 fasthttp 请求处理接口
func (e *Engine) ServeHTTP(ctx *fasthttp.RequestCtx) {

	// 从池中获取 Context
	c := e.pool.Get().(*Context)
	c.RequestCtx = ctx
	c.Params = make(map[string]string)
	c.index = -1
	c.handlers = nil
	c.keys = nil

	// 处理请求
	e.handleRequest(c)

	// 重置并放回池中
	c.RequestCtx = nil
	c.Params = nil
	c.index = -1
	c.handlers = nil
	c.keys = nil
	e.pool.Put(c)
}

// handleRequest 处理请求
func (e *Engine) handleRequest(c *Context) {
	method := string(c.Method())
	path := string(c.Path())

	// OPTIONS请求快速放行（因为只有GET/POST，肯定都是浏览器CORS预检）
	if method == "OPTIONS" {
		c.SetHeader("Access-Control-Allow-Origin", "*")
		c.SetHeader("Access-Control-Allow-Methods", "GET, POST, OPTIONS") // 明确指定方法
		c.SetHeader("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.SetStatusCode(204)
		return
	}

	// 查找路由
	handlers, params := e.router.getRoute(method, path)
	if handlers == nil {
		c.JSON(404, "Not Found", nil)
		return
	}

	// 设置路径参数
	c.Params = params
	c.handlers = handlers
	c.Next()
}
