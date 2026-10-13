package api

import "github.com/buexplain/zckg/zchttp"

// GreetReq 可选路由参数：{name?} 省略时回退到 default 值。
type GreetReq struct {
	zchttp.OpenAPIMeta `tags:"路由形态" summary:"可选参数" description:"演示可选路由参数 {name?}：/greet 省略参数时回退到 default 值，/greet/张三 命中参数段"`
	Name               string `json:"name" default:"guest" description:"问候对象，路径中省略时使用默认值"`
}

// GreetRes 问候语。
type GreetRes struct {
	Message string `json:"message" description:"问候语"`
}

// ProxyReq 通配尾段：{path...} 捕获匹配点之后的剩余全部路径（可含 /）。
type ProxyReq struct {
	zchttp.OpenAPIMeta `tags:"路由形态" summary:"通配尾段" description:"演示通配尾段 {path...}：/proxy/a/b/c 捕获 a/b/c，/proxy 零段命中时字段保留零值"`
	Path               string `json:"path" description:"捕获到的剩余路径（相对 /proxy，可含 /）"`
}

// ProxyRes 通配尾段捕获结果。
type ProxyRes struct {
	Path     string   `json:"path" description:"捕获到的剩余路径"`
	Segments []string `json:"segments" description:"按 / 切分后的各段"`
	Depth    int      `json:"depth" description:"路径深度（段数）"`
}
