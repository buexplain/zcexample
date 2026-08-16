package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zckg/zchttp"
	"github.com/buexplain/zckg/zcquit"
)

// sseNotices 每隔几秒向客户端推送一条示例通知。
var sseNotices = []string{
	"zchttp 路由支持精确匹配与基数树参数路由",
	"参数绑定按 path > body > query 优先级写入 Req",
	"中间件遵循洋葱模型：先注册的外层，后注册的内层",
	"handler 签名固定为 func(ctx, req) (res, err)，绑定与校验全自动",
	"响应已写入时默认回调自动跳过 JSON 编码",
	"SSE 依赖 http.Flusher，WebSocket 依赖 http.Hijacker，推送依赖 http.Pusher",
}

// Sse 服务器事件流：每 1s 推送时钟事件，每 5s 推送一条框架知识小贴士。
// 通过 zchttp.ResponseWriterFromContext 获取响应对象直接写入 text/event-stream，
// 客户端断开或进程退出时结束流。
func Sse(ctx context.Context, _ api.SseReq) (api.SseRes, error) {
	w, ok := zchttp.ResponseWriterFromContext(ctx)
	if !ok {
		return api.SseRes{}, errors.New("no response writer in context")
	}
	r, ok := zchttp.RequestFromContext(ctx)
	if !ok {
		return api.SseRes{}, errors.New("no request in context")
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		return api.SseRes{}, errors.New("streaming not supported by response writer")
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var id, tick int
	for {
		select {
		case now := <-ticker.C:
			id++
			tick++
			var event, data string
			if tick%5 == 0 {
				payload, _ := json.Marshal(map[string]string{
					"content": sseNotices[(id-1)%len(sseNotices)],
				})
				event, data = "notice", string(payload)
			} else {
				payload, _ := json.Marshal(map[string]string{
					"time": now.Format("15:04:05"),
				})
				event, data = "clock", string(payload)
			}
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, data)
			flusher.Flush()
		case <-r.Context().Done():
			// 客户端断开连接
			return api.SseRes{}, nil
		case <-zcquit.GetCtx().Done():
			// 进程优雅退出
			return api.SseRes{}, nil
		}
	}
}
