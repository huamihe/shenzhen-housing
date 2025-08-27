package notifier

import (
	"fmt"
	"sync"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/sirupsen/logrus"
)

// Manager 通知管理器
type Manager struct {
	notifiers []Notifier
	logger    *logrus.Logger
	config    []config.NotificationConfig
}

// NewNotificationManager 创建新的通知管理器
func NewNotificationManager(cfg []config.NotificationConfig, logger *logrus.Logger) *Manager {
	manager := &Manager{
		notifiers: make([]Notifier, 0),
		logger:    logger,
		config:    cfg,
	}

	manager.registerNotifiers(cfg, logger)

	return manager
}

// registerNotifiers 注册所有通知器
func (m *Manager) registerNotifiers(cfg []config.NotificationConfig, logger *logrus.Logger) {
	for _, notifierConfig := range cfg {
		if !notifierConfig.Enabled {
			m.logger.WithFields(logrus.Fields{
				"type": notifierConfig.Type,
				"name": notifierConfig.Name,
			}).Info("通知器已禁用，跳过注册")
			continue
		}

		switch notifierConfig.Type {
		case "wechat":
			m.AddNotifier(NewWeChatNotifier(&notifierConfig, logger))
		case "dingtalk":
			m.AddNotifier(NewDingTalkNotifier(&notifierConfig, logger))
		case "feishu":
			m.AddNotifier(NewFeishuNotifier(&notifierConfig, logger))
		default:
			m.logger.WithFields(logrus.Fields{
				"type": notifierConfig.Type,
				"name": notifierConfig.Name,
			}).Warn("未知的通知器类型，跳过注册")
		}
	}
}

// AddNotifier 添加通知器
func (m *Manager) AddNotifier(notifier Notifier) {
	m.notifiers = append(m.notifiers, notifier)
}

// GetNotifiers 获取所有通知器
func (m *Manager) GetNotifiers() []Notifier {
	return m.notifiers
}

// SendAnnouncementNotification 发送公告通知
func (m *Manager) SendAnnouncementNotification(items []announcer.AnnouncementItem) []NotificationResult {
	if len(items) == 0 {
		return []NotificationResult{}
	}

	var results []NotificationResult
	var wg sync.WaitGroup

	// 并发发送通知
	resultChan := make(chan NotificationResult, len(m.notifiers))

	for _, notifier := range m.notifiers {
		wg.Add(1)
		go func(n Notifier) {
			defer wg.Done()

			result := NotificationResult{
				NotifierName: n.GetName(),
				Success:      false,
			}

			err := n.SendAnnouncementNotification(items)
			if err != nil {
				result.Error = err
				m.logger.WithFields(logrus.Fields{
					"notifier": n.GetName(),
					"error":    err,
				}).Error("发送公告通知失败")
			} else {
				result.Success = true
			}
			resultChan <- result
		}(notifier)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

// SendMarkdownMessage 发送Markdown格式消息
func (m *Manager) SendMarkdownMessage(message string) []NotificationResult {
	if len(m.notifiers) == 0 {
		m.logger.Warn("没有可用的通知器")
		return []NotificationResult{{
			NotifierName: "system",
			Success:      false,
			Error:        fmt.Errorf("没有可用的通知器"),
		}}
	}

	var results []NotificationResult
	var wg sync.WaitGroup

	// 并发发送通知
	resultChan := make(chan NotificationResult, len(m.notifiers))

	for _, notifier := range m.notifiers {
		wg.Add(1)
		go func(n Notifier) {
			defer wg.Done()

			result := NotificationResult{
				NotifierName: n.GetName(),
				Success:      false,
			}

			err := n.SendMarkdownMessage(message)
			if err != nil {
				result.Error = err
				m.logger.WithFields(logrus.Fields{
					"notifier": n.GetName(),
					"error":    err,
				}).Error("发送Markdown消息失败")
			} else {
				result.Success = true
				m.logger.WithField("notifier", n.GetName()).Info("发送Markdown消息成功")
			}

			resultChan <- result
		}(notifier)
	}

	// 等待所有通知完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

// SendErrorNotification 发送错误通知
func (m *Manager) SendErrorNotification(title, content string) []NotificationResult {
	if len(m.notifiers) == 0 {
		m.logger.Warn("没有可用的通知器")
		return []NotificationResult{{
			NotifierName: "system",
			Success:      false,
			Error:        fmt.Errorf("没有可用的通知器"),
		}}
	}

	var results []NotificationResult
	var wg sync.WaitGroup

	// 并发发送通知
	resultChan := make(chan NotificationResult, len(m.notifiers))

	for _, notifier := range m.notifiers {
		wg.Add(1)
		go func(n Notifier) {
			defer wg.Done()

			result := NotificationResult{
				NotifierName: n.GetName(),
				Success:      false,
			}

			// 格式化错误消息
			errorMessage := fmt.Sprintf("🚨 **%s**\n\n%s", title, content)
			err := n.SendMarkdownMessage(errorMessage)
			if err != nil {
				result.Error = err
				m.logger.WithFields(logrus.Fields{
					"notifier": n.GetName(),
					"error":    err,
				}).Error("发送错误通知失败")
			} else {
				result.Success = true
				m.logger.WithField("notifier", n.GetName()).Info("发送错误通知成功")
			}

			resultChan <- result
		}(notifier)
	}

	// 等待所有通知完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

// GetEnabledNotifiersCount 获取启用的通知器数量
func (m *Manager) GetEnabledNotifiersCount() int {
	return len(m.notifiers)
}

// GetNotifierNames 获取所有通知器名称
func (m *Manager) GetNotifierNames() []string {
	names := make([]string, len(m.notifiers))
	for i, notifier := range m.notifiers {
		names[i] = notifier.GetName()
	}
	return names
}
