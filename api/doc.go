package api

import "github.com/buexplain/zckg/zchttp"

type DocReq struct {
	zchttp.OpenAPIMeta `tags:"项目文档" summary:"获取接口文档"`
}
type DocRes struct{}
