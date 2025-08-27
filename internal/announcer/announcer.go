package announcer

import (
	"time"

	"github.com/sirupsen/logrus"
)

// AnnouncementItem 公告项结构
type AnnouncementItem struct {
	ID          string    `json:"id"`           // 唯一标识
	Title       string    `json:"title"`        // 公告标题
	URL         string    `json:"url"`          // 公告链接
	PublishTime time.Time `json:"publish_time"` // 发布时间
	Source      string    `json:"source"`       // 数据源标识
	SourceName  string    `json:"source_name"`  // 数据源名称
	Category    string    `json:"category"`     // 公告分类
	Keywords    string    `json:"keywords"`     // 关键词
	Publisher   string    `json:"publisher"`    // 发布者
}

// DataSource 数据源接口
type DataSource interface {
	// GetSourceInfo 获取数据源信息
	GetSourceInfo(id string) SourceInfo

	// FetchAnnouncements 获取公告列表
	FetchAnnouncements() ([]AnnouncementItem, error)
}

// SourceInfo 数据源信息
type SourceInfo struct {
	ID      string `json:"id"`       // 数据源ID
	Name    string `json:"name"`     // 数据源名称
	BaseURL string `json:"base_url"` // API基础URL
	Website string `json:"website"`  // 官网地址
}

// Manager 数据源管理器
type Manager struct {
	sources map[string]DataSource
	logger  *logrus.Logger
}

// NewDataSourceManager 创建数据源管理器
func NewDataSourceManager(logger *logrus.Logger) *Manager {
	return &Manager{
		sources: make(map[string]DataSource),
		logger:  logger,
	}
}

// RegisterDataSource 注册数据源
func (m *Manager) RegisterDataSource(id string, source DataSource) {
	info := source.GetSourceInfo(id)
	m.sources[info.ID] = source
}

// GetDataSource 获取数据源
func (m *Manager) GetDataSource(id string) (DataSource, bool) {
	source, exists := m.sources[id]
	return source, exists
}
