package storage

import (
	"sync"
	"time"

	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/sirupsen/logrus"
)

// MemoryStorage 内存存储 - 使用map记录已推送的数据ID
type MemoryStorage struct {
	logger       *logrus.Logger
	processedIDs map[string]time.Time // ID -> 处理时间
	mutex        sync.RWMutex
}

// NewMemoryStorage 创建新的内存存储实例
func NewMemoryStorage(logger *logrus.Logger) *MemoryStorage {
	storage := &MemoryStorage{
		logger:       logger,
		processedIDs: make(map[string]time.Time),
	}
	return storage
}

// IsProcessed 检查ID是否已被处理
func (s *MemoryStorage) isProcessed(id string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	_, exists := s.processedIDs[id]
	return exists
}

// FilterNewItems 过滤出新的（未处理的）且今天发布的项目
func (s *MemoryStorage) FilterNewItems(items []announcer.AnnouncementItem) []announcer.AnnouncementItem {
	var newItems []announcer.AnnouncementItem
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := today.Add(24 * time.Hour)

	for _, item := range items {
		if s.isProcessed(item.ID) {
			continue
		}
		if item.PublishTime.Before(today) || item.PublishTime.After(tomorrow) {
			continue
		}

		newItems = append(newItems, item)
	}

	s.logger.WithFields(logrus.Fields{
		"total_items": len(items),
		"new_items":   len(newItems),
		"filter_date": today.Format("2006-01-02"),
	}).Info("有新消息")

	return newItems
}

// SaveProcessedItems 保存已处理的项目（仅记录在内存中）
func (s *MemoryStorage) SaveProcessedItems(items []announcer.AnnouncementItem) {
	if len(items) == 0 {
		return
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	for _, item := range items {
		s.processedIDs[item.ID] = now
	}

	s.logger.WithField("count", len(items)).Info("成功保存已处理项目到内存")
}
