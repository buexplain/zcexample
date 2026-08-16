package api

import "github.com/buexplain/zckg/zchttp"

// AssetReq 静态资源：演示路径参数绑定，从嵌入的 web 资源目录读取文件。
type AssetReq struct {
	zchttp.OpenAPIMeta `tags:"静态资源" summary:"读取静态资源" description:"从 go:embed 嵌入的 web 目录读取静态文件，供演示页面使用"`
	File               string `json:"file" description:"文件名（相对 assets 目录）"`
}

// AssetRes 资源已直接写入响应。
type AssetRes struct{}
