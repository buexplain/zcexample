package api

import "github.com/buexplain/zckg/zchttp"

// WebsocketReq WebSocket 聊天室：握手成功后连接升级，后续交互脱离 HTTP 语义。
type WebsocketReq struct {
	zchttp.OpenAPIMeta `tags:"WebSocket" summary:"WebSocket 聊天室" description:"消息回显 + 服务器广播；浏览器控制台连接 ws://127.0.0.1:8080/ws 体验"`
}

// WebsocketRes WebSocket 无结构化响应（连接已升级）。
type WebsocketRes struct{}
