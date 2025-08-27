package notifier

import (
	"fmt"
	"time"

	"github.com/AeaZer/shenzhen-housing/internal/announcer"
)

// DefaultMessageFormatter 默认消息格式化器
type DefaultMessageFormatter struct{}

// NewDefaultMessageFormatter 创建默认消息格式化器
func NewDefaultMessageFormatter() *DefaultMessageFormatter {
	return &DefaultMessageFormatter{}
}

// FormatAnnouncementMessage 格式化公告信息为消息
func (f *DefaultMessageFormatter) FormatAnnouncementMessage(items []announcer.AnnouncementItem) string {
	if len(items) == 0 {
		return "暂无新的住建公告信息"
	}

	content := fmt.Sprintf("🏠 **深圳住建公告信息更新** (%d条)\n\n", len(items))
	for i, item := range items {
		if i >= 5 {
			content += fmt.Sprintf("... 还有 %d 条消息\n", len(items)-5)
			break
		}

		content += fmt.Sprintf("**%s**\n", item.Title)
		content += fmt.Sprintf("ℹ️ 来源: %s\n", item.SourceName)
		content += fmt.Sprintf("ℹ️ [公告详情](%s)\n", item.URL)

		if !item.PublishTime.IsZero() {
			content += fmt.Sprintf("📅 发布时间: %s\n", item.PublishTime.Format(time.DateTime))
		}
	}
	return content
}

// FormatErrorMessage 格式化错误消息
func (f *DefaultMessageFormatter) FormatErrorMessage(title, content string) string {
	return fmt.Sprintf("🚨 **%s**\n\n%s\n\n⏰ 时间: %s",
		title, content, time.Now().Format("2006-01-02 15:04:05"))
}

// FormatStatusMessage 格式化状态消息
func (f *DefaultMessageFormatter) FormatStatusMessage(title, content string) string {
	return fmt.Sprintf("ℹ️ **%s**\n\n%s\n\n⏰ 时间: %s",
		title, content, time.Now().Format("2006-01-02 15:04:05"))
}

// DingTalkMessageFormatter 钉钉消息格式化器
type DingTalkMessageFormatter struct {
	*DefaultMessageFormatter
}

// NewDingTalkMessageFormatter 创建钉钉消息格式化器
func NewDingTalkMessageFormatter() *DingTalkMessageFormatter {
	return &DingTalkMessageFormatter{
		DefaultMessageFormatter: NewDefaultMessageFormatter(),
	}
}

// FormatAnnouncementMessage 钉钉特定的公告消息格式
func (f *DingTalkMessageFormatter) FormatAnnouncementMessage(items []announcer.AnnouncementItem) string {
	if len(items) == 0 {
		return "暂无新的住建公告信息"
	}

	content := fmt.Sprintf("## 深圳住建公告信息更新 (%d条)\n\n", len(items))

	for i, item := range items {
		if i >= 5 { // 限制显示前5条
			content += fmt.Sprintf("> 还有 %d 条消息...\n", len(items)-5)
			break
		}

		content += fmt.Sprintf("### %s\n", item.Title)
		content += fmt.Sprintf("- **来源**: %s\n", item.SourceName)

		if !item.PublishTime.IsZero() {
			content += fmt.Sprintf("- **发布时间**: %s\n", item.PublishTime.Format("2006-01-02 15:04:05"))
		}

		content += "\n"
	}

	content += fmt.Sprintf("---\n检查时间: %s", time.Now().Format("2006-01-02 15:04:05"))

	return content
}

// FeishuMessageFormatter 飞书消息格式化器
type FeishuMessageFormatter struct {
	*DefaultMessageFormatter
}

// NewFeishuMessageFormatter 创建飞书消息格式化器
func NewFeishuMessageFormatter() *FeishuMessageFormatter {
	return &FeishuMessageFormatter{
		DefaultMessageFormatter: NewDefaultMessageFormatter(),
	}
}

// FormatAnnouncementMessage 飞书特定的公告消息格式
func (f *FeishuMessageFormatter) FormatAnnouncementMessage(items []announcer.AnnouncementItem) string {
	if len(items) == 0 {
		return "暂无新的住建公告信息"
	}

	content := fmt.Sprintf("**深圳住建公告信息更新** (%d条)\n\n", len(items))

	for i, item := range items {
		if i >= 5 { // 限制显示前5条
			content += fmt.Sprintf("... 还有 %d 条消息\n", len(items)-5)
			break
		}

		content += fmt.Sprintf("**%s**\n", item.Title)
		content += fmt.Sprintf("来源: %s\n", item.SourceName)

		if !item.PublishTime.IsZero() {
			content += fmt.Sprintf("发布时间: %s\n", item.PublishTime.Format("2006-01-02 15:04:05"))
		}

		content += "\n"
	}

	content += fmt.Sprintf("检查时间: %s", time.Now().Format("2006-01-02 15:04:05"))

	return content
}
