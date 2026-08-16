package controllers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zcexample/app/ws"
	"github.com/buexplain/zckg/zchttp"
	"github.com/gorilla/websocket"
)

// wsUpgrader 演示用升级器：允许任意来源（生产环境应校验 Origin）。
var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Websocket 聊天室：握手成功后连接升级，读循环回显客户端消息，
// 服务器每 10s 通过 hub 向全部在线客户端广播服务器时间。
func Websocket(ctx context.Context, req api.WebsocketReq) (api.WebsocketRes, error) {
	w, ok := zchttp.ResponseWriterFromContext(ctx)
	if !ok {
		return api.WebsocketRes{}, errors.New("no response writer in context")
	}
	r, ok := zchttp.RequestFromContext(ctx)
	if !ok {
		return api.WebsocketRes{}, errors.New("no request in context")
	}
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		// 升级失败（如非 WebSocket 握手请求），交给框架错误回调处理
		return api.WebsocketRes{}, err
	}
	client := ws.NewClient(conn)
	hub := ws.Default
	hub.Register(client)
	defer hub.Unregister(client)
	go client.WritePump(ctx)

	hub.BroadcastEvent(ws.Event{Type: "join", Time: time.Now().Format(time.RFC3339), Content: "有新的客户端加入"})

	seq := 0
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		seq++
		msg := ws.Event{
			Type:    "echo",
			Seq:     seq,
			Content: string(data),
			Time:    time.Now().Format(time.RFC3339),
		}
		client.Send(msg.Bytes())
	}
	hub.BroadcastEvent(ws.Event{Type: "leave", Time: time.Now().Format(time.RFC3339), Content: "有客户端离开"})
	// 连接已升级，响应早已写入，返回空 Res 即可
	return api.WebsocketRes{}, nil
}
