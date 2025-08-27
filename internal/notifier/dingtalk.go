package notifier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// DingTalkNotifier 钉钉通知器
type DingTalkNotifier struct {
	config     *config.NotificationConfig
	httpClient *resty.Client
	logger     *logrus.Logger
	formatter  *DingTalkMessageFormatter
}

// DingTalkMessage 钉钉消息结构
type DingTalkMessage struct {
	MsgType  string               `json:"msgtype"`
	Text     *DingTalkTextMsg     `json:"text,omitempty"`
	Markdown *DingTalkMarkdownMsg `json:"markdown,omitempty"`
	At       *DingTalkAtMsg       `json:"at,omitempty"`
}

// DingTalkTextMsg 文本消息
type DingTalkTextMsg struct {
	Content string `json:"content"`
}

// DingTalkMarkdownMsg Markdown消息
type DingTalkMarkdownMsg struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// DingTalkAtMsg @消息
type DingTalkAtMsg struct {
	AtMobiles []string `json:"atMobiles,omitempty"`
	IsAtAll   bool     `json:"isAtAll,omitempty"`
}

// DingTalkResponse 钉钉响应
type DingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// NewDingTalkNotifier 创建新的钉钉通知器
func NewDingTalkNotifier(cfg *config.NotificationConfig, logger *logrus.Logger) *DingTalkNotifier {
	client := resty.New()
	client.SetTimeout(time.Duration(cfg.Timeout) * time.Second)

	return &DingTalkNotifier{
		config:     cfg,
		httpClient: client,
		logger:     logger,
		formatter:  NewDingTalkMessageFormatter(),
	}
}

// GetName 获取通知器名称
func (d *DingTalkNotifier) GetName() string {
	if d.config.Name != "" {
		return fmt.Sprintf("钉钉-%s", d.config.Name)
	}
	return "钉钉"
}

// IsEnabled 检查通知器是否启用
func (d *DingTalkNotifier) IsEnabled() bool {
	return d.config.Enabled &&
		d.config.WebhookURL != "" &&
		strings.HasPrefix(d.config.WebhookURL, "https://oapi.dingtalk.com/robot/send?access_token=")
}

// TestConnection 测试连接
func (d *DingTalkNotifier) TestConnection() error {
	if !d.IsEnabled() {
		return fmt.Errorf("钉钉通知器未启用或配置不完整")
	}

	testMessage := DingTalkMessage{
		MsgType: "text",
		Text: &DingTalkTextMsg{
			Content: "🔧 连接测试：深圳住建公告监控服务",
		},
	}

	return d.sendMessage(testMessage)
}

// SendTextMessage 发送文本消息
func (d *DingTalkNotifier) SendTextMessage(content string) error {
	if !d.IsEnabled() {
		d.logger.Warn("钉钉通知器未启用，跳过消息发送")
		return nil
	}

	message := DingTalkMessage{
		MsgType: "text",
		Text: &DingTalkTextMsg{
			Content: content,
		},
	}

	return d.sendMessage(message)
}

// SendMarkdownMessage 发送Markdown消息
func (d *DingTalkNotifier) SendMarkdownMessage(content string) error {
	if !d.IsEnabled() {
		d.logger.Warn("钉钉通知器未启用，跳过消息发送")
		return nil
	}

	message := DingTalkMessage{
		MsgType: "markdown",
		Markdown: &DingTalkMarkdownMsg{
			Title: "深圳住建公告监控",
			Text:  content,
		},
	}

	return d.sendMessage(message)
}

// SendAnnouncementNotification 发送公告通知
func (d *DingTalkNotifier) SendAnnouncementNotification(items []announcer.AnnouncementItem) error {
	if len(items) == 0 {
		d.logger.Info("没有新的住建公告信息，不发送钉钉通知")
		return nil
	}

	message := d.formatter.FormatAnnouncementMessage(items)
	return d.SendMarkdownMessage(message)
}

// sendMessage 发送消息的通用方法
func (d *DingTalkNotifier) sendMessage(message DingTalkMessage) error {
	// 构造请求URL（包含签名）
	requestURL, err := d.buildRequestURL()
	if err != nil {
		return fmt.Errorf("构造请求URL失败: %w", err)
	}

	resp, err := d.httpClient.R().
		SetBody(message).
		SetResult(&DingTalkResponse{}).
		Post(requestURL)

	if err != nil {
		d.logger.WithError(err).Error("发送钉钉消息失败")
		return fmt.Errorf("发送钉钉消息失败: %w", err)
	}

	result, ok := resp.Result().(*DingTalkResponse)
	if !ok {
		d.logger.Error("钉钉响应格式错误")
		return fmt.Errorf("钉钉响应格式错误")
	}

	if result.ErrCode != 0 {
		d.logger.WithFields(logrus.Fields{
			"errcode": result.ErrCode,
			"errmsg":  result.ErrMsg,
		}).Error("钉钉返回错误")
		return fmt.Errorf("钉钉返回错误: %s", result.ErrMsg)
	}

	d.logger.Info("钉钉消息发送成功")
	return nil
}

// buildRequestURL 构造请求URL（包含签名）
func (d *DingTalkNotifier) buildRequestURL() (string, error) {
	baseURL := d.config.WebhookURL

	// 如果没有配置密钥，直接返回原URL
	if d.config.Secret == "" {
		return baseURL, nil
	}

	// 生成时间戳和签名
	timestamp := time.Now().UnixNano() / 1e6
	sign, err := d.generateSign(timestamp, d.config.Secret)
	if err != nil {
		return "", err
	}

	// 解析URL并添加签名参数
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	q.Set("timestamp", strconv.FormatInt(timestamp, 10))
	q.Set("sign", sign)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// generateSign 生成钉钉签名
func (d *DingTalkNotifier) generateSign(timestamp int64, secret string) (string, error) {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return url.QueryEscape(signature), nil
}
