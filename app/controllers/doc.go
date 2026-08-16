package controllers

import (
	"context"
	"encoding/json"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zckg/zchttp"
)

func Doc(ctx context.Context, _ api.DocReq) (api.DocRes, error) {
	engine, _ := zchttp.EngineFromContext(ctx)
	data := zchttp.GenerateOpenAPI(engine.Router, zchttp.OpenAPIInfo{
		Title:       "示例 API",
		Version:     "1.0.0",
		Description: "演示用接口文档",
		Servers: []zchttp.OpenAPIServer{
			{URL: "http://localhost:8081", Description: "本地"},
		},
		ResponseWrapper: struct {
			Code    int         `json:"code"`
			Data    interface{} `json:"data"`
			Message string      `json:"message"`
		}{},
	})
	w, _ := zchttp.ResponseWriterFromContext(ctx)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
	return api.DocRes{}, nil
}
