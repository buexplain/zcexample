package api

import (
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/buexplain/zckg/zchttp"
)

// UploadReq 文件上传：演示 multipart/form-data 绑定（*multipart.FileHeader）
// 与结构体级业务校验接口（文件必传、大小上限、扩展名白名单）。
type UploadReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"上传文件" description:"multipart/form-data 文件上传，演示 *multipart.FileHeader 绑定与自定义校验"`
	Description        string                `form:"description" description:"文件描述（可选）"`
	File               *multipart.FileHeader `form:"file" description:"上传的文件（不超过 10MB）"`
}

// uploadAllowedExt 允许上传的扩展名（演示业务校验白名单）。
var uploadAllowedExt = map[string]bool{
	".txt": true, ".png": true, ".jpg": true, ".jpeg": true,
	".gif": true, ".pdf": true, ".zip": true,
}

// Validate 业务校验：文件必传、大小不超过 10MB、扩展名在白名单内。
func (r UploadReq) Validate() error {
	if r.File == nil {
		return zchttp.NewValidationError("file", "请选择要上传的文件", nil)
	}
	if r.File.Size > 10<<20 {
		return zchttp.NewValidationError("file", "文件大小不能超过 10MB", nil)
	}
	ext := strings.ToLower(filepath.Ext(r.File.Filename))
	if ext == "" || !uploadAllowedExt[ext] {
		return zchttp.NewValidationError("file", "不支持的文件类型，仅允许 txt/png/jpg/jpeg/gif/pdf/zip", nil)
	}
	return nil
}

// UploadRes 上传结果：文件元信息与内容哈希。
type UploadRes struct {
	Filename    string `json:"filename" description:"原始文件名"`
	Size        int64  `json:"size" description:"文件大小（字节）"`
	ContentType string `json:"contentType" description:"Content-Type"`
	SHA256      string `json:"sha256" description:"文件内容 SHA-256"`
	SavedTo     string `json:"savedTo" description:"服务端保存路径"`
	Description string `json:"description,omitempty" description:"文件描述"`
}
