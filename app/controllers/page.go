package controllers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zcexample/web"
	"github.com/buexplain/zckg/zchttp"
)

// pushTargets 首页依赖的静态资源：TLS/HTTP/2 连接下由服务器主动推送。
var pushTargets = []string{"/assets/app.css", "/assets/app.js"}

// Page 演示仪表盘首页：w 实现 http.Pusher（仅 HTTP/2）时先推送页面依赖的
// 静态资源再返回 HTML；明文 HTTP/1.1 连接下断言失败自动降级为普通响应，
// 资源由浏览器正常拉取。
func Page(ctx context.Context, req api.PageReq) (api.PageRes, error) {
	w, ok := zchttp.ResponseWriterFromContext(ctx)
	if !ok {
		return api.PageRes{}, errors.New("no response writer in context")
	}
	if pusher, ok := w.(http.Pusher); ok {
		for _, target := range pushTargets {
			if err := pusher.Push(target, nil); err != nil {
				slog.Info("http2 push failed", "target", target, "error", err)
			} else {
				slog.Info("http2 pushed", "target", target)
			}
		}
	}
	data, err := web.FS.ReadFile("index.html")
	if err != nil {
		return api.PageRes{}, err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
	return api.PageRes{}, nil
}
