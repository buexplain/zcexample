package controllers

import (
	"context"
	"strings"

	"github.com/buexplain/zcexample/api"
)

// Greet 可选路由参数：{name?} 未出现在请求路径中时不写入字段，保留模板 default 值 guest。
func Greet(_ context.Context, req api.GreetReq) (api.GreetRes, error) {
	return api.GreetRes{Message: "Hello, " + req.Name}, nil
}

// Proxy 通配尾段：{path...} 捕获 /proxy 之后的剩余全部路径并回显，用于演示
// 「按任意深度子路径处理」；访问 /proxy 时零段命中，捕获值为空。
func Proxy(_ context.Context, req api.ProxyReq) (api.ProxyRes, error) {
	segments := make([]string, 0, 4)
	if req.Path != "" {
		segments = strings.Split(req.Path, "/")
	}
	return api.ProxyRes{Path: req.Path, Segments: segments, Depth: len(segments)}, nil
}
