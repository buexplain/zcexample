package api

import "github.com/buexplain/zckg/zchttp"

// PageReq 演示仪表盘首页：TLS/HTTP/2 连接下先推送页面依赖的静态资源再返回 HTML，
// 明文 HTTP/1.1 连接下自动降级为普通响应。
type PageReq struct {
	zchttp.OpenAPIMeta `tags:"HTTP/2 服务端推送" summary:"演示仪表盘" description:"访问 https://127.0.0.1:8443/ 时服务器主动推送 /assets/app.css 与 /assets/app.js"`
}

// PageRes 页面已直接写入响应。
type PageRes struct{}
