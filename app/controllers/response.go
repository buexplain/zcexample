package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/buexplain/zckg/zchttp"
)

// writeJSON 向响应写入统一 JSON 结构；handler 内已写入响应时，
// 引擎默认响应回调会自动跳过 JSON 编码（见 http-engine-callback.md）。
func writeJSON(w http.ResponseWriter, status, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(zchttp.Response{Data: nil, Code: code, Message: message})
}
