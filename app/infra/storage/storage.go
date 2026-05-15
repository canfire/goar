// Package storage 提供对象存储的统一抽象.
//
// 接口设计为后端无关, 当前提供本地文件系统实现 (Local),
// 后续可平滑切换到阿里云 OSS / 七牛 / S3 等.
package storage

import (
	"context"
	"io"
)

// Storage 对象存储统一接口.
type Storage interface {
	// Put 写入对象, 返回可公开访问的 URL.
	// key 形如 "words/audio/123/uk.mp3", 不应以 "/" 开头.
	// contentType 例如 "image/jpeg" / "audio/mpeg".
	Put(ctx context.Context, key string, r io.Reader, contentType string) (publicURL string, err error)

	// Get 读取对象内容.
	Get(ctx context.Context, key string) (io.ReadCloser, error)

	// Delete 删除对象. 已不存在视为成功.
	Delete(ctx context.Context, key string) error

	// URL 返回 key 的公开访问 URL, 不检查对象是否存在.
	URL(key string) string
}
