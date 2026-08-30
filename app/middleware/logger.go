package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/buexplain/zckg/zchttp"
)

// Logger 中间件，用于记录请求参数和响应结果
func Logger(ctx context.Context, w http.ResponseWriter, r *http.Request, next zchttp.NextFunc) error {
	req, err := zchttp.BoundReqFromContext[any](ctx)
	if err != nil {
		return err
	}
	reqData, err := json.Marshal(req)
	if err != nil {
		return err
	}
	var resData = "{}"
	err = next(w, r)
	if err == nil {
		if res, err := zchttp.BoundResFromContext[any](ctx); err == nil {
			if data, err := json.Marshal(res); err == nil {
				resData = string(data)
			}
		}
	}
	slog.Default().Info("request",
		"path", r.URL.Path,
		"method", r.Method,
		"remoteAddr", r.RemoteAddr,
		"header", r.Header,
		"req", string(reqData),
		"res", resData,
	)
	return err
}
