// Package store 提供签到状态的本地文件持久化（傻瓜模式，无需任何外部依赖）。
package store

import (
	"os"
	"path/filepath"
	"strings"
)

// FileStore 基于本地文件系统记录签到状态，每个 key 对应一个空文件。
type FileStore struct {
	dir string
}

// NewFileStore 创建本地文件存储，目录不存在时自动创建。
func NewFileStore(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &FileStore{dir: dir}, nil
}

// path 将 key 转换为安全的文件路径（替换路径分隔符等非法字符）。
func (s *FileStore) path(key string) string {
	safe := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(key)
	return filepath.Join(s.dir, safe)
}

// Has 判断 key 是否存在。
func (s *FileStore) Has(key string) (bool, error) {
	_, err := os.Stat(s.path(key))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// Set 写入 key（创建空文件）。
func (s *FileStore) Set(key string) error {
	return os.WriteFile(s.path(key), []byte("1"), 0o644)
}
