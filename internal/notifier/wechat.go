package notifier

import (
	"fmt"
	"strings"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// WeChatNotifier 企业微信通知器
type WeChatNotifier struct {
	config     *config.NotificationConfig
	httpClient *resty.Client
	logger     *logrus.Logger
	formatter  *DefaultMessageFormatter
}

// WeChatMessage 企业微信消息结构
type WeChatMessage struct {
	MsgType  string             `json:"msgtype"`
	Text     *WeChatTextMsg     `json:"text,omitempty"`
	Markdown *WeChatMarkdownMsg `json:"markdown,omitempty"`
}

// WeChatTextMsg 文本消息
type WeChatTextMsg struct {
	Content             string   `json:"content"`
	MentionedList       []string `json:"mentioned_list,omitempty"`
	MentionedMobileList []string `json:"mentioned_mobile_list,omitempty"`
}

// WeChatMarkdownMsg Markdown消息
type WeChatMarkdownMsg struct {
	Content string `json:"content"`
}

// WeChatResponse 企业微信响应
type WeChatResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// NewWeChatNotifier 创建新的企业微信通知器
func NewWeChatNotifier(cfg *config.NotificationConfig, logger *logrus.Logger) *WeChatNotifier {
	client := resty.New()
	client.SetTimeout(30 * time.Second)

	return &WeChatNotifier{
		config:     cfg,
		httpClient: client,
		logger:     logger,
		formatter:  NewDefaultMessageFormatter(),
	}
}

// GetName 获取通知器名称
func (w *WeChatNotifier) GetName() string {
	if w.config.Name != "" {
		return fmt.Sprintf("企业微信-%s", w.config.Name)
	}
	return "企业微信"
}

// IsEnabled 检查通知器是否启用
func (w *WeChatNotifier) IsEnabled() bool {
	return w.config.Enabled &&
		w.config.WebhookURL != "" &&
		strings.HasPrefix(w.config.WebhookURL, "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=")
}

// TestConnection 测试连接
func (w *WeChatNotifier) TestConnection() error {
	if !w.IsEnabled() {
		return fmt.Errorf("企业微信通知器未启用或配置不完整")
	}

	testMessage := WeChatMessage{
		MsgType: "text",
		Text: &WeChatTextMsg{
			Content: "🔧 连接测试：深圳住建公告监控服务",
		},
	}

	return w.sendMessage(testMessage)
}

// SendTextMessage 发送文本消息
func (w *WeChatNotifier) SendTextMessage(content string) error {
	if !w.IsEnabled() {
		w.logger.Warn("企业微信通知器未启用，跳过消息发送")
		return nil
	}

	message := WeChatMessage{
		MsgType: "text",
		Text: &WeChatTextMsg{
			Content: content,
		},
	}

	return w.sendMessage(message)
}

// SendMarkdownMessage 发送Markdown消息
func (w *WeChatNotifier) SendMarkdownMessage(content string) error {
	if !w.IsEnabled() {
		w.logger.Warn("企业微信通知器未启用，跳过消息发送")
		return nil
	}

	message := WeChatMessage{
		MsgType: "markdown",
		Markdown: &WeChatMarkdownMsg{
			Content: content,
		},
	}

	return w.sendMessage(message)
}

// SendAnnouncementNotification 发送公告通知
func (w *WeChatNotifier) SendAnnouncementNotification(items []announcer.AnnouncementItem) error {
	if len(items) == 0 {
		w.logger.Info("没有新的住建公告信息，不发送企业微信通知")
		return nil
	}

	message := w.formatter.FormatAnnouncementMessage(items)
	return w.SendMarkdownMessage(message)
}

// sendMessage 发送消息的通用方法
func (w *WeChatNotifier) sendMessage(message WeChatMessage) error {
	resp, err := w.httpClient.R().
		SetBody(message).
		SetResult(&WeChatResponse{}).
		Post(w.config.WebhookURL)

	if err != nil {
		w.logger.WithError(err).Error("发送企业微信消息失败")
		return fmt.Errorf("发送企业微信消息失败: %w", err)
	}

	result, ok := resp.Result().(*WeChatResponse)
	if !ok {
		w.logger.Error("企业微信响应格式错误")
		return fmt.Errorf("企业微信响应格式错误")
	}

	if result.ErrCode != 0 {
		w.logger.WithFields(logrus.Fields{
			"errcode": result.ErrCode,
			"errmsg":  result.ErrMsg,
		}).Error("企业微信返回错误")
		return fmt.Errorf("企业微信返回错误: %s", result.ErrMsg)
	}

	w.logger.Info("企业微信消息发送成功")
	return nil
}
