package api

import "github.com/buexplain/zckg/zchttp"

// SseReq Server-Sent Events 事件流：handler 直接向响应写入流式数据，
// Req/Res 仅用于路由注册与文档展示。
type SseReq struct {
	zchttp.OpenAPIMeta `tags:"Server-Sent Events" summary:"服务器事件流" description:"每秒推送服务器时钟事件，间隔推送示例通知；演示 text/event-stream 流式响应"`
}

// SseRes SSE 无结构化响应（已由 handler 直接写入响应流）。
type SseRes struct{}
