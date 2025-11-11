package arch

import "strings"

// node 路由树节点
type node struct {
	pattern  string
	part     string
	children []*node
	isWild   bool
	handlers []HandlerFunc
}

// Router 路由器
type Router struct {
	roots map[string]*node
}

// newRouter 创建新路由器
func newRouter() *Router {
	return &Router{
		roots: make(map[string]*node),
	}
}

// parsePattern 解析模式
func parsePattern(pattern string) []string {
	parts := strings.Split(pattern, "/")

	result := make([]string, 0)
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
			if part[0] == '*' {
				break
			}
		}
	}
	return result
}

// addRoute 添加路由
func (r *Router) addRoute(method string, pattern string, handlers ...HandlerFunc) {
	parts := parsePattern(pattern)

	if _, ok := r.roots[method]; !ok {
		r.roots[method] = &node{}
	}

	r.roots[method].insert(pattern, parts, 0, handlers)
}

// getRoute 获取路由
func (r *Router) getRoute(method string, path string) ([]HandlerFunc, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)

	root, ok := r.roots[method]
	if !ok {
		return nil, nil
	}

	n := root.search(searchParts, 0)
	if n == nil {
		return nil, nil
	}

	parts := parsePattern(n.pattern)
	for index, part := range parts {
		if part[0] == ':' {
			params[part[1:]] = searchParts[index]
		}
		if part[0] == '*' && len(part) > 1 {
			params[part[1:]] = strings.Join(searchParts[index:], "/")
			break
		}
	}

	return n.handlers, params
}

// insert 插入节点
func (n *node) insert(pattern string, parts []string, height int, handlers []HandlerFunc) {
	if len(parts) == height {
		n.pattern = pattern
		n.handlers = handlers
		return
	}

	part := parts[height]
	child := n.matchChild(part)
	if child == nil {
		child = &node{
			part:   part,
			isWild: part[0] == ':' || part[0] == '*',
		}
		n.children = append(n.children, child)
	}

	child.insert(pattern, parts, height+1, handlers)
}

// search 搜索节点
func (n *node) search(parts []string, height int) *node {
	if len(parts) == height || strings.HasPrefix(n.part, "*") {
		if n.pattern == "" {
			return nil
		}
		return n
	}

	part := parts[height]
	children := n.matchChildren(part)

	for _, child := range children {
		result := child.search(parts, height+1)
		if result != nil {
			return result
		}
	}

	return nil
}

// matchChild 匹配子节点
func (n *node) matchChild(part string) *node {
	for _, child := range n.children {
		if child.part == part || child.isWild {
			return child
		}
	}
	return nil
}

// matchChildren 匹配所有子节点
func (n *node) matchChildren(part string) []*node {
	nodes := make([]*node, 0)
	for _, child := range n.children {
		if child.part == part || child.isWild {
			nodes = append(nodes, child)
		}
	}
	return nodes
}

// RouterGroup 路由组
type RouterGroup struct {
	prefix      string
	middlewares []HandlerFunc
	engine      *Engine
	parent      *RouterGroup // 添加父组引用
}

// Group 创建路由组
func (g *RouterGroup) Group(prefix string) *RouterGroup {
	return &RouterGroup{
		prefix:      g.prefix + prefix,
		middlewares: g.middlewares, // 继承父组的中间件
		engine:      g.engine,
		parent:      g, // 设置父组
	}
}

// Use 添加中间件
func (g *RouterGroup) Use(middlewares ...HandlerFunc) {
	g.middlewares = append(g.middlewares, middlewares...)
}

// GET 注册 GET 路由
func (g *RouterGroup) GET(pattern string, handlers ...HandlerFunc) {
	g.addRoute("GET", pattern, handlers...)
}

// POST 注册 POST 路由
func (g *RouterGroup) POST(pattern string, handlers ...HandlerFunc) {
	g.addRoute("POST", pattern, handlers...)
}

// PUT 注册 PUT 路由
func (g *RouterGroup) PUT(pattern string, handlers ...HandlerFunc) {
	g.addRoute("PUT", pattern, handlers...)
}

// DELETE 注册 DELETE 路由
func (g *RouterGroup) DELETE(pattern string, handlers ...HandlerFunc) {
	g.addRoute("DELETE", pattern, handlers...)
}

// PATCH 注册 PATCH 路由
func (g *RouterGroup) PATCH(pattern string, handlers ...HandlerFunc) {
	g.addRoute("PATCH", pattern, handlers...)
}

// addRoute 添加路由
func (g *RouterGroup) addRoute(method string, pattern string, handlers ...HandlerFunc) {
	path := g.prefix + pattern
	// 合并中间件：组中间件 + 路由特定中间件
	allHandlers := make([]HandlerFunc, 0)
	if len(g.middlewares) > 0 {
		allHandlers = append(allHandlers, g.middlewares...)
	}
	allHandlers = append(allHandlers, handlers...)

	g.engine.router.addRoute(method, path, allHandlers...)
}
