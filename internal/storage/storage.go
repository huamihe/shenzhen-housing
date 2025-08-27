package storage

import (
	"github.com/sirupsen/logrus"
)

// NewStorage 创建内存存储实例
func NewStorage(logger *logrus.Logger) *MemoryStorage {
	return NewMemoryStorage(logger)
}
