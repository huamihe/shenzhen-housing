package scheduler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/AeaZer/shenzhen-housing/internal/notifier"
	"github.com/AeaZer/shenzhen-housing/internal/storage"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

// DataSourceScheduler 单个数据源的调度器
type DataSourceScheduler struct {
	sourceID   string
	sourceName string
	schedule   string
	entryID    cron.EntryID
}

// Scheduler 任务调度器
type Scheduler struct {
	config              *config.Config
	logger              *logrus.Logger
	cron                *cron.Cron
	dataSourceManager   *announcer.Manager
	notificationManager *notifier.Manager
	storage             *storage.MemoryStorage
	schedulers          map[string]*DataSourceScheduler
	isRunning           bool
	cancelFunc          context.CancelFunc
}

// NewScheduler 创建新的任务调度器
func NewScheduler(
	cfg *config.Config,
	logger *logrus.Logger,
	dataSourceManager *announcer.Manager,
	notificationManager *notifier.Manager,
	storage *storage.MemoryStorage,
) *Scheduler {
	c := cron.New()

	return &Scheduler{
		config:              cfg,
		logger:              logger,
		cron:                c,
		dataSourceManager:   dataSourceManager,
		notificationManager: notificationManager,
		storage:             storage,
		schedulers:          make(map[string]*DataSourceScheduler),
		isRunning:           false,
	}
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	if s.isRunning {
		s.logger.Warn("调度器已在运行中")
		return nil
	}

	for _, sourceID := range s.config.EnabledSources {
		if sourceConfig, exists := s.config.DataSources[sourceID]; exists && sourceConfig.Enabled {
			err := s.addDataSourceSchedule(sourceID, sourceConfig)
			if err != nil {
				return err
			}
		}
	}

	s.cron.Start()
	s.isRunning = true

	go s.runAllDataSourcesOnce()

	return nil
}

// addDataSourceSchedule 为单个数据源添加调度任务
func (s *Scheduler) addDataSourceSchedule(sourceID string, sourceConfig config.DataSourceConfig) error {
	// 创建针对特定数据源的检查函数
	checkFunc := func() {
		s.checkSingleDataSource(sourceID)
	}

	// 添加定时任务
	entryID, err := s.cron.AddFunc(sourceConfig.Schedule, checkFunc)
	if err != nil {
		return fmt.Errorf("添加数据源 %s 的定时任务失败: %w", sourceID, err)
	}

	// 保存调度器信息
	s.schedulers[sourceID] = &DataSourceScheduler{
		sourceID:   sourceID,
		sourceName: sourceConfig.Name,
		schedule:   sourceConfig.Schedule,
		entryID:    entryID,
	}

	s.logger.WithFields(logrus.Fields{
		"source_id":   sourceID,
		"source_name": sourceConfig.Name,
		"schedule":    sourceConfig.Schedule,
	}).Info("数据源调度任务已添加")

	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	if !s.isRunning {
		return
	}

	if s.cancelFunc != nil {
		s.cancelFunc()
	}

	s.cron.Stop()
	s.isRunning = false

	s.logger.WithField("stopped_sources", len(s.schedulers)).Info("任务调度器已停止")
}

// runAllDataSourcesOnce 立即执行所有数据源的检查
func (s *Scheduler) runAllDataSourcesOnce() {
	s.logger.Info("立即执行所有数据源检查")
	for sourceID := range s.schedulers {
		go s.checkSingleDataSource(sourceID)
	}
}

// checkSingleDataSource 检查单个数据源的数据
func (s *Scheduler) checkSingleDataSource(sourceID string) {
	sourceConfig, exists := s.config.DataSources[sourceID]
	if !exists {
		s.logger.WithField("source_id", sourceID).Error("数据源配置不存在")
		return
	}

	s.logger.WithFields(logrus.Fields{
		"source_id":   sourceID,
		"source_name": sourceConfig.Name,
	}).Info("开始执行数据源检查")

	startTime := time.Now()

	defer func() {
		duration := time.Since(startTime)
		s.logger.WithFields(logrus.Fields{
			"source_id":   sourceID,
			"source_name": sourceConfig.Name,
			"duration":    duration,
		}).Info("数据源检查完成")
	}()

	// 获取特定数据源的数据
	source, exists := s.dataSourceManager.GetDataSource(sourceID)
	if !exists {
		s.logger.WithField("source_id", sourceID).Error("数据源未注册")
		return
	}

	// 获取最新数据
	items, err := source.FetchAnnouncements()
	if err != nil {
		s.logger.WithFields(logrus.Fields{
			"source_id":   sourceID,
			"source_name": sourceConfig.Name,
			"error":       err,
		}).Error("获取数据失败")

		// 发送错误通知
		title := fmt.Sprintf("%s 数据获取失败", sourceConfig.Name)
		content := fmt.Sprintf("无法获取 %s 的最新数据，请检查网络连接或API状态。\n错误信息: %s", sourceConfig.Name, err.Error())

		results := s.notificationManager.SendErrorNotification(title, content)
		for _, result := range results {
			if !result.Success {
				s.logger.WithFields(logrus.Fields{
					"notifier": result.NotifierName,
					"error":    result.Error,
				}).Error("发送错误通知失败")
			}
		}

		return
	}

	if len(items) == 0 {
		s.logger.WithFields(logrus.Fields{
			"source_id":   sourceID,
			"source_name": sourceConfig.Name,
		}).Info("未获取到任何数据")
		return
	}

	// 过滤出新的项目
	newItems := s.storage.FilterNewItems(items)

	// 再次验证和去重，确保数据一致性
	newItems = s.validateItemsBeforeNotification(newItems)

	if len(newItems) > 0 {
		s.logger.WithFields(logrus.Fields{
			"source_id":       sourceID,
			"source_name":     sourceConfig.Name,
			"new_items_count": len(newItems),
		}).Info("发现新信息")

		// 发送通知并处理结果
		successfullyNotifiedItems, err := s.sendNotificationsWithRetry(newItems, sourceConfig.Name)
		if err != nil {
			s.logger.WithFields(logrus.Fields{
				"source_id":   sourceID,
				"source_name": sourceConfig.Name,
				"error":       err,
			}).Error("通知发送过程中发生错误")
		}

		if len(successfullyNotifiedItems) > 0 {
			s.storage.SaveProcessedItems(successfullyNotifiedItems)
		}

		failedItems := s.getFailedItems(newItems, successfullyNotifiedItems)
		if len(failedItems) > 0 {
			s.logger.WithFields(logrus.Fields{
				"source_id":    sourceID,
				"source_name":  sourceConfig.Name,
				"failed_count": len(failedItems),
			}).Warn("部分项目通知发送失败，将在下次检查时重试")
		}
	} else {
		s.logger.WithFields(logrus.Fields{
			"source_id":   sourceID,
			"source_name": sourceConfig.Name,
		}).Info("没有发现新信息")
	}
}

// checkAnnouncementData 保留原有方法用于兼容性（已弃用）
func (s *Scheduler) checkAnnouncementData() {
	s.logger.Warn("checkAnnouncementData 方法已弃用，请使用新的独立数据源调度")
	s.runAllDataSourcesOnce()
}

// RunOnce 执行一次检查（用于测试）
func (s *Scheduler) RunOnce() {
	s.runAllDataSourcesOnce()
}

// IsRunning 检查调度器是否正在运行
func (s *Scheduler) IsRunning() bool {
	return s.isRunning
}

// GetNextRun 获取下次执行时间（返回最近的一个数据源的执行时间）
func (s *Scheduler) GetNextRun() time.Time {
	entries := s.cron.Entries()
	if len(entries) > 0 {
		nextRun := entries[0].Next
		for _, entry := range entries {
			if entry.Next.Before(nextRun) {
				nextRun = entry.Next
			}
		}
		return nextRun
	}
	return time.Time{}
}

// GetDataSourceSchedules 获取所有数据源的调度信息
func (s *Scheduler) GetDataSourceSchedules() map[string]*DataSourceScheduler {
	return s.schedulers
}

// SendHeartbeat 发送心跳消息（可选功能）
func (s *Scheduler) SendHeartbeat() error {
	if !s.isRunning {
		return nil
	}

	// 构建数据源调度信息
	var scheduleInfo strings.Builder
	scheduleInfo.WriteString("📋 **数据源调度状态:**\n")
	for _, scheduler := range s.schedulers {
		nextRun := time.Time{}
		for _, entry := range s.cron.Entries() {
			if entry.ID == scheduler.entryID {
				nextRun = entry.Next
				break
			}
		}

		scheduleInfo.WriteString(fmt.Sprintf("🟢 %s: %s\n",
			scheduler.sourceName, nextRun.Format("15:04:05")))
	}

	message := fmt.Sprintf("💓 **深圳住建公告监控服务运行状态**\n\n"+
		"🟢 服务状态: 正常运行\n"+
		"🔗 启用数据源: %d 个\n"+
		"%s"+
		"🕐 当前时间: %s",
		len(s.schedulers),
		scheduleInfo.String(),
		time.Now().Format("2006-01-02 15:04:05"))

	results := s.notificationManager.SendMarkdownMessage(message)
	for _, result := range results {
		if !result.Success {
			return result.Error
		}
	}
	return nil
}

// sendNotificationsWithRetry 发送通知并重试，返回成功发送通知的项目列表
func (s *Scheduler) sendNotificationsWithRetry(items []announcer.AnnouncementItem, sourceName string) ([]announcer.AnnouncementItem, error) {
	if len(items) == 0 {
		return []announcer.AnnouncementItem{}, nil
	}

	maxRetries := 3
	retryDelay := time.Second * 2
	var successfulItems []announcer.AnnouncementItem
	var lastError error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		s.logger.WithFields(logrus.Fields{
			"attempt":     attempt,
			"max_retries": maxRetries,
			"items_count": len(items),
			"source_name": sourceName,
		}).Info("开始发送通知")

		// 发送通知
		results := s.notificationManager.SendAnnouncementNotification(items)

		// 检查结果
		successCount := 0
		var errors []string

		for _, result := range results {
			if result.Success {
				successCount++
			} else {
				if result.Error != nil {
					errors = append(errors, fmt.Sprintf("%s: %s", result.NotifierName, result.Error.Error()))
				}
			}
		}

		if successCount > 0 {
			successfulItems = items // 所有项目都算成功发送
			s.logger.WithFields(logrus.Fields{
				"successful_notifiers": successCount,
				"source_name":          sourceName,
			}).Info("通知发送成功")
			break
		}

		// 所有通知器都失败了
		if len(errors) > 0 {
			lastError = fmt.Errorf("所有通知器发送失败: %s", strings.Join(errors, "; "))
		} else {
			lastError = fmt.Errorf("所有通知器发送失败，原因未知")
		}

		s.logger.WithFields(logrus.Fields{
			"attempt":     attempt,
			"error":       lastError,
			"source_name": sourceName,
		}).Warn("通知发送失败")

		if attempt < maxRetries {
			s.logger.WithFields(logrus.Fields{
				"delay":       retryDelay,
				"source_name": sourceName,
			}).Info("等待重试")
			time.Sleep(retryDelay)
			retryDelay *= 2 // 指数退避
		}
	}

	return successfulItems, lastError
}

// logFailedSaveItems 记录保存失败的项目，用于故障排查
func (s *Scheduler) logFailedSaveItems(items []announcer.AnnouncementItem) {
	if len(items) == 0 {
		return
	}

	s.logger.Error("以下项目已发送通知但保存失败，可能导致重复发送:")
	for i, item := range items {
		if i >= 5 { // 最多记录5个
			s.logger.WithField("remaining", len(items)-5).Error("... 还有更多项目")
			break
		}
		s.logger.WithFields(logrus.Fields{
			"id":          item.ID,
			"title":       item.Title,
			"source":      item.Source,
			"source_name": item.SourceName,
		}).Error("保存失败的项目")
	}
}

// getFailedItems 获取发送失败的项目列表
func (s *Scheduler) getFailedItems(allItems, successfulItems []announcer.AnnouncementItem) []announcer.AnnouncementItem {
	if len(successfulItems) == len(allItems) {
		return []announcer.AnnouncementItem{}
	}

	// 创建成功项目的ID映射
	successfulIDs := make(map[string]bool)
	for _, item := range successfulItems {
		successfulIDs[item.ID] = true
	}

	// 找出失败的项目
	var failedItems []announcer.AnnouncementItem
	for _, item := range allItems {
		if !successfulIDs[item.ID] {
			failedItems = append(failedItems, item)
		}
	}

	return failedItems
}

// validateItemsBeforeNotification 发送前验证项目，确保不重复
func (s *Scheduler) validateItemsBeforeNotification(items []announcer.AnnouncementItem) []announcer.AnnouncementItem {
	if len(items) == 0 {
		return items
	}

	// 使用map去重，基于ID
	uniqueItems := make(map[string]announcer.AnnouncementItem)
	var duplicateCount int

	for _, item := range items {
		if item.ID == "" {
			s.logger.WithField("item", item.Title).Warn("发现空ID的项目，跳过")
			continue
		}

		if _, exists := uniqueItems[item.ID]; exists {
			duplicateCount++
			s.logger.WithFields(logrus.Fields{
				"id":    item.ID,
				"title": item.Title,
			}).Warn("发现重复的项目ID，保留第一个")
			continue
		}

		uniqueItems[item.ID] = item
	}

	if duplicateCount > 0 {
		s.logger.WithField("duplicate_count", duplicateCount).Warn("已去除重复项目")
	}

	var result []announcer.AnnouncementItem
	for _, item := range uniqueItems {
		result = append(result, item)
	}

	return result
}
