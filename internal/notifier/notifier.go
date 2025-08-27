package notifier

import (
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
)

// Notifier 通知器接口
type Notifier interface {
	// GetName 获取通知器名称
	GetName() string

	// SendTextMessage 发送文本消息
	SendTextMessage(content string) error

	// SendMarkdownMessage 发送Markdown消息
	SendMarkdownMessage(content string) error

	// SendAnnouncementNotification 发送公告通知
	SendAnnouncementNotification(items []announcer.AnnouncementItem) error

	// IsEnabled 检查通知器是否启用
	IsEnabled() bool

	// TestConnection 测试连接
	TestConnection() error
}

// NotificationResult 通知结果
type NotificationResult struct {
	NotifierName string
	Success      bool
	Error        error
	Message      string
}

// NotificationLevel 通知级别
type NotificationLevel int

// NotificationMessage 通知消息结构
type NotificationMessage struct {
	Title   string
	Content string
	Level   NotificationLevel
	Tags    []string
}

// MessageFormatter 消息格式化器接口
type MessageFormatter interface {
	// FormatAnnouncementMessage 格式化公告消息
	FormatAnnouncementMessage(items []announcer.AnnouncementItem) string

	// FormatErrorMessage 格式化错误消息
	FormatErrorMessage(title, content string) string

	// FormatStatusMessage 格式化状态消息
	FormatStatusMessage(title, content string) string
}
