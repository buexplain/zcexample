package controllers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/buexplain/zcexample/api"
)

// Upload 文件上传：multipart 绑定完成后把文件流落盘到 runtime/uploads，
// 同时计算内容 SHA-256，返回文件元信息。
func Upload(_ context.Context, req api.UploadReq) (api.UploadRes, error) {
	dir := filepath.Join("runtime", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return api.UploadRes{}, fmt.Errorf("创建上传目录失败: %w", err)
	}
	base := filepath.Base(req.File.Filename)
	savedPath := filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), base))

	src, err := req.File.Open()
	if err != nil {
		return api.UploadRes{}, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer func(src multipart.File) {
		_ = src.Close()
	}(src)

	dst, err := os.Create(savedPath)
	if err != nil {
		return api.UploadRes{}, fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer func(dst *os.File) {
		_ = dst.Close()
	}(dst)

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(dst, hasher), src)
	if err != nil {
		return api.UploadRes{}, fmt.Errorf("保存文件失败: %w", err)
	}
	return api.UploadRes{
		Filename:    req.File.Filename,
		Size:        written,
		ContentType: req.File.Header.Get("Content-Type"),
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
		SavedTo:     filepath.ToSlash(savedPath),
		Description: req.Description,
	}, nil
}
