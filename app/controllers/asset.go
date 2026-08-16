package controllers

import (
	"context"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zcexample/web"
	"github.com/buexplain/zckg/zchttp"
)

// Asset 从 go:embed 嵌入的 web 目录读取静态资源。
// embed.FS.Open 会拒绝 ".." 与绝对路径，无路径穿越风险。
func Asset(ctx context.Context, req api.AssetReq) (api.AssetRes, error) {
	w, _ := zchttp.ResponseWriterFromContext(ctx)
	data, err := web.FS.ReadFile("assets/" + req.File)
	if err != nil {
		writeJSON(w, http.StatusNotFound, http.StatusNotFound, "asset not found")
		return api.AssetRes{}, nil
	}
	if ct := mime.TypeByExtension(filepath.Ext(req.File)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	_, _ = w.Write(data)
	return api.AssetRes{}, nil
}
