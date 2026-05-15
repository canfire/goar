package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Local 基于本地文件系统的 Storage 实现.
//
// 文件实际写入 baseDir 下, URL 通过 publicBaseURL 拼出.
// 适合开发期, 配合静态文件服务 (gin.Static) 即可访问.
type Local struct {
	baseDir       string // 本地存储根目录, 如 "./data/storage"
	publicBaseURL string // URL 前缀, 如 "http://localhost:8080/static"
}

// NewLocal 构造本地存储实例.
//
//   - baseDir: 文件保存的根目录, 不存在会自动创建
//   - publicBaseURL: 暴露给客户端的 URL 前缀, 不应以 "/" 结尾
func NewLocal(baseDir, publicBaseURL string) (*Local, error) {
	if baseDir == "" {
		return nil, errors.New("baseDir is required")
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create baseDir: %w", err)
	}
	publicBaseURL = strings.TrimRight(publicBaseURL, "/")
	return &Local{baseDir: baseDir, publicBaseURL: publicBaseURL}, nil
}

// Put 写入文件, 返回公开 URL.
func (l *Local) Put(_ context.Context, key string, r io.Reader, _ string) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}
	full := filepath.Join(l.baseDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", fmt.Errorf("mkdir: %w", err)
	}
	f, err := os.Create(full)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return l.URL(key), nil
}

// Get 打开文件读取.
func (l *Local) Get(_ context.Context, key string) (io.ReadCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	full := filepath.Join(l.baseDir, filepath.FromSlash(key))
	return os.Open(full)
}

// Delete 删除文件. 已不存在视为成功.
func (l *Local) Delete(_ context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	full := filepath.Join(l.baseDir, filepath.FromSlash(key))
	err := os.Remove(full)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// URL 拼接公开访问 URL.
func (l *Local) URL(key string) string {
	return l.publicBaseURL + "/" + strings.TrimLeft(key, "/")
}

// validateKey 校验 key 合法性, 防止路径穿越.
func validateKey(key string) error {
	if key == "" {
		return errors.New("key is empty")
	}
	if strings.HasPrefix(key, "/") {
		return errors.New("key must not start with /")
	}
	if strings.Contains(key, "..") {
		return errors.New("key must not contain '..'")
	}
	return nil
}
