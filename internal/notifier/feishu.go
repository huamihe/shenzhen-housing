package notifier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// FeishuNotifier 飞书通知器
type FeishuNotifier struct {
	config     *config.NotificationConfig
	httpClient *resty.Client
	logger     *logrus.Logger
	formatter  *FeishuMessageFormatter
}

// FeishuMessage 飞书消息结构
type FeishuMessage struct {
	MsgType   string         `json:"msg_type"`
	Content   *FeishuContent `json:"content,omitempty"`
	Timestamp string         `json:"timestamp,omitempty"`
	Sign      string         `json:"sign,omitempty"`
}

// FeishuContent 飞书消息内容
type FeishuContent struct {
	Text string      `json:"text,omitempty"`
	Post *FeishuPost `json:"post,omitempty"`
}

// FeishuPost 飞书富文本消息
type FeishuPost struct {
	ZhCn *FeishuPostContent `json:"zh_cn,omitempty"`
}

// FeishuPostContent 飞书富文本内容
type FeishuPostContent struct {
	Title   string                `json:"title"`
	Content [][]FeishuPostElement `json:"content"`
}

// FeishuPostElement 飞书富文本元素
type FeishuPostElement struct {
	Tag  string `json:"tag"`
	Text string `json:"text,omitempty"`
	Href string `json:"href,omitempty"`
}

// FeishuResponse 飞书响应
type FeishuResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// NewFeishuNotifier 创建新的飞书通知器
func NewFeishuNotifier(cfg *config.NotificationConfig, logger *logrus.Logger) *FeishuNotifier {
	client := resty.New()
	client.SetTimeout(time.Duration(cfg.Timeout) * time.Second)

	return &FeishuNotifier{
		config:     cfg,
		httpClient: client,
		logger:     logger,
		formatter:  NewFeishuMessageFormatter(),
	}
}

// GetName 获取通知器名称
func (f *FeishuNotifier) GetName() string {
	if f.config.Name != "" {
		return fmt.Sprintf("飞书-%s", f.config.Name)
	}
	return "飞书"
}

// IsEnabled 检查通知器是否启用
func (f *FeishuNotifier) IsEnabled() bool {
	return f.config.Enabled &&
		f.config.WebhookURL != "" &&
		strings.HasPrefix(f.config.WebhookURL, "https://open.feishu.cn/open-apis/bot/v2/hook/")
}

// TestConnection 测试连接
func (f *FeishuNotifier) TestConnection() error {
	if !f.IsEnabled() {
		return fmt.Errorf("飞书通知器未启用或配置不完整")
	}

	testMessage := FeishuMessage{
		MsgType: "text",
		Content: &FeishuContent{
			Text: "🔧 连接测试：深圳住建公告监控服务",
		},
	}

	return f.sendMessage(testMessage)
}

// SendTextMessage 发送文本消息
func (f *FeishuNotifier) SendTextMessage(content string) error {
	if !f.IsEnabled() {
		f.logger.Warn("飞书通知器未启用，跳过消息发送")
		return nil
	}

	message := FeishuMessage{
		MsgType: "text",
		Content: &FeishuContent{
			Text: content,
		},
	}

	return f.sendMessage(message)
}

// SendMarkdownMessage 发送Markdown消息（飞书使用富文本）
func (f *FeishuNotifier) SendMarkdownMessage(content string) error {
	if !f.IsEnabled() {
		f.logger.Warn("飞书通知器未启用，跳过消息发送")
		return nil
	}

	// 飞书使用富文本格式，这里简化为文本消息
	message := FeishuMessage{
		MsgType: "text",
		Content: &FeishuContent{
			Text: content,
		},
	}

	return f.sendMessage(message)
}

// SendAnnouncementNotification 发送公告通知
func (f *FeishuNotifier) SendAnnouncementNotification(items []announcer.AnnouncementItem) error {
	if len(items) == 0 {
		f.logger.Info("没有新的住建公告信息，不发送飞书通知")
		return nil
	}

	message := f.formatter.FormatAnnouncementMessage(items)
	return f.SendTextMessage(message)
}

// sendMessage 发送消息的通用方法
func (f *FeishuNotifier) sendMessage(message FeishuMessage) error {
	// 如果配置了密钥，添加签名
	if f.config.Secret != "" {
		timestamp := time.Now().Unix()
		sign, err := f.generateSign(timestamp, f.config.Secret)
		if err != nil {
			return fmt.Errorf("生成飞书签名失败: %w", err)
		}
		message.Timestamp = strconv.FormatInt(timestamp, 10)
		message.Sign = sign
	}

	resp, err := f.httpClient.R().
		SetBody(message).
		SetResult(&FeishuResponse{}).
		Post(f.config.WebhookURL)

	if err != nil {
		f.logger.WithError(err).Error("发送飞书消息失败")
		return fmt.Errorf("发送飞书消息失败: %w", err)
	}

	result, ok := resp.Result().(*FeishuResponse)
	if !ok {
		f.logger.Error("飞书响应格式错误")
		return fmt.Errorf("飞书响应格式错误")
	}

	if result.Code != 0 {
		f.logger.WithFields(logrus.Fields{
			"code": result.Code,
			"msg":  result.Msg,
		}).Error("飞书返回错误")
		return fmt.Errorf("飞书返回错误: %s", result.Msg)
	}

	f.logger.Info("飞书消息发送成功")
	return nil
}

// generateSign 生成飞书签名
func (f *FeishuNotifier) generateSign(timestamp int64, secret string) (string, error) {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)

	h := hmac.New(sha256.New, []byte(stringToSign))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return signature, nil
}

// SendRichTextMessage 发送富文本消息（飞书特有）
func (f *FeishuNotifier) SendRichTextMessage(title string, items []announcer.AnnouncementItem) error {
	if !f.IsEnabled() {
		f.logger.Warn("飞书通知器未启用，跳过消息发送")
		return nil
	}

	if len(items) == 0 {
		return nil
	}

	// 构造富文本内容
	var content [][]FeishuPostElement

	// 添加标题行
	content = append(content, []FeishuPostElement{
		{Tag: "text", Text: fmt.Sprintf("发现 %d 条新公告:", len(items))},
	})

	// 添加公告信息
	for i, item := range items {
		if i >= 3 { // 限制显示前3条
			content = append(content, []FeishuPostElement{
				{Tag: "text", Text: fmt.Sprintf("... 还有 %d 条", len(items)-3)},
			})
			break
		}

		// 公告标题
		content = append(content, []FeishuPostElement{
			{Tag: "text", Text: fmt.Sprintf("📋 %s", item.Title)},
		})

		// 来源和时间信息
		sourceInfo := fmt.Sprintf("来源: %s", item.SourceName)
		if !item.PublishTime.IsZero() {
			sourceInfo += fmt.Sprintf(" | 时间: %s", item.PublishTime.Format("01-02 15:04"))
		}
		content = append(content, []FeishuPostElement{
			{Tag: "text", Text: sourceInfo},
		})

		// 分隔线
		if i < len(items)-1 && i < 2 {
			content = append(content, []FeishuPostElement{
				{Tag: "text", Text: ""},
			})
		}
	}

	message := FeishuMessage{
		MsgType: "post",
		Content: &FeishuContent{
			Post: &FeishuPost{
				ZhCn: &FeishuPostContent{
					Title:   title,
					Content: content,
				},
			},
		},
	}

	return f.sendMessage(message)
}
