package storage

import (
	"io"
	"os"
)

// openFS 打开文件, 抽出辅助函数便于测试.
func openFS(p string) (io.ReadCloser, error) {
	return os.Open(p)
}
