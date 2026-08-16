// Package web 通过 go:embed 嵌入演示仪表盘的前端资源，随二进制一起分发。
package web

import "embed"

//go:embed index.html assets
var FS embed.FS
