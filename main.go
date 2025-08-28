package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/AeaZer/shenzhen-housing/internal/announcer"
	"github.com/AeaZer/shenzhen-housing/internal/notifier"
	"github.com/AeaZer/shenzhen-housing/internal/scheduler"
	"github.com/AeaZer/shenzhen-housing/internal/storage"
	"github.com/sirupsen/logrus"
)

var (
	configPath = flag.String("config", "config.json", "配置文件路径")
	debug      = flag.Bool("debug", false, "启用调试模式")
)

const VERSION = "1.0.0"

func main() {
	flag.Parse()
	logger := initLogger(*debug)
	logger.WithField("version", VERSION).Info("深圳住建公告监控服务启动")

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		logger.WithError(err).Fatal("加载配置失败")
	}

	logger.WithField("config_path", *configPath).Info("配置加载成功")

	// 检查配置
	if err := validateConfig(cfg); err != nil {
		logger.WithError(err).Fatal("配置验证失败")
	}

	// 初始化数据源管理器
	dataSourceManager := announcer.NewDataSourceManager(logger)

	// 注册数据源
	if err := registerDataSources(dataSourceManager, cfg, logger); err != nil {
		logger.WithError(err).Fatal("注册数据源失败")
	}

	// 初始化消息推送
	notificationManager := notifier.NewNotificationManager(cfg.Notifications, logger)

	// 构建启动消息
	startupMessage := buildStartupMessage(cfg)

	results := notificationManager.SendMarkdownMessage(startupMessage)
	for _, result := range results {
		if !result.Success {
			logger.WithFields(logrus.Fields{
				"notifier": result.NotifierName,
				"error":    result.Error,
			}).Warn("发送启动通知失败")
		}
	}

	schedule := scheduler.NewScheduler(cfg, logger, dataSourceManager, notificationManager, storage.NewStorage(logger))
	if err := schedule.Start(); err != nil {
		logger.WithError(err).Fatal("启动调度器失败")
	}

	setupGracefulShutdown(schedule, notificationManager, logger)

	logger.Info("深圳住建公告监控服务运行中，按 Ctrl+C 退出")

	select {}
}

// buildStartupMessage 构建启动消息
func buildStartupMessage(cfg *config.Config) string {
	var scheduleInfo strings.Builder
	for _, sourceID := range cfg.EnabledSources {
		if sourceConfig, exists := cfg.DataSources[sourceID]; exists && sourceConfig.Enabled {
			scheduleInfo.WriteString(fmt.Sprintf("• %s\n", sourceConfig.Name))
		}
	}

	return fmt.Sprintf("🚀 **深圳住建公告监控服务已启动**\n\n🔗 **监控列表**: \n%s", scheduleInfo.String())
}

// registerDataSources 注册数据源
func registerDataSources(manager *announcer.Manager, cfg *config.Config, logger *logrus.Logger) error {
	if c, exists := cfg.DataSources["shen_zhen"]; exists && c.Enabled {
		manager.RegisterDataSource("shen_zhen", announcer.NewShenZhenDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["fu_tian"]; exists && c.Enabled {
		manager.RegisterDataSource("fu_tian", announcer.NewFuTianDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["bao_an"]; exists && c.Enabled {
		manager.RegisterDataSource("bao_an", announcer.NewCommonDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["light"]; exists && c.Enabled {
		manager.RegisterDataSource("light", announcer.NewCommonDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["nan_shan"]; exists && c.Enabled {
		manager.RegisterDataSource("nan_shan", announcer.NewCommonDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["long_hua"]; exists && c.Enabled {
		manager.RegisterDataSource("long_hua", announcer.NewLongHuaDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["luo_hu"]; exists && c.Enabled {
		manager.RegisterDataSource("luo_hu", announcer.NewCommonDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["long_gang"]; exists && c.Enabled {
		manager.RegisterDataSource("long_gang", announcer.NewLongGangDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["da_peng"]; exists && c.Enabled {
		manager.RegisterDataSource("da_peng", announcer.NewCommonDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["ping_shan"]; exists && c.Enabled {
		manager.RegisterDataSource("ping_shan", announcer.NewPingShanDataSource(&c, logger))
	}
	if c, exists := cfg.DataSources["yan_tian"]; exists && c.Enabled {
		manager.RegisterDataSource("yan_tian", announcer.NewCommonDataSource(&c, logger))
	}
	return nil
}

// initLogger 初始化日志
func initLogger(debug bool) *logrus.Logger {
	logger := logrus.New()

	// 设置日志格式
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: time.DateTime,
		ForceColors:     true,
	})

	// 设置日志级别
	if debug {
		logger.SetLevel(logrus.DebugLevel)
	} else {
		logger.SetLevel(logrus.InfoLevel)
	}

	return logger
}

// validateConfig 验证配置
func validateConfig(cfg *config.Config) error {
	if len(cfg.DataSources) == 0 {
		return fmt.Errorf("至少需要配置一个数据源")
	}
	hasEnabledNotifier := false
	for _, notification := range cfg.Notifications {
		if notification.Enabled {
			hasEnabledNotifier = true
			break
		}
	}
	if !hasEnabledNotifier {
		return fmt.Errorf("请至少启用一个通知渠道（企业微信、钉钉或飞书）")
	}
	for _, sourceID := range cfg.EnabledSources {
		if _, exists := cfg.DataSources[sourceID]; !exists {
			return fmt.Errorf("启用的数据源 '%s' 在配置中不存在", sourceID)
		}
	}
	hasEnabledSource := false
	for _, sourceConfig := range cfg.DataSources {
		if sourceConfig.Enabled {
			hasEnabledSource = true
			break
		}
	}
	if !hasEnabledSource {
		return fmt.Errorf("至少需要启用一个数据源")
	}
	for _, sourceID := range cfg.EnabledSources {
		if sourceConfig, exists := cfg.DataSources[sourceID]; exists && sourceConfig.Enabled {
			if sourceConfig.Schedule == "" {
				return fmt.Errorf("数据源 '%s' 的调度间隔不能为空", sourceID)
			}
		}
	}
	return nil
}

// setupGracefulShutdown 设置优雅退出
func setupGracefulShutdown(scheduler *scheduler.Scheduler, notificationManager *notifier.Manager, logger *logrus.Logger) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		logger.Info("接收到退出信号，正在优雅关闭...")

		scheduler.Stop()

		shutdownMessage := fmt.Sprintf("🛑 **深圳住建公告监控服务已停止**\n\n"+
			"⏰ 停止时间: %s\n"+
			"📊 运行统计: 服务已安全停止",
			time.Now().Format("2006-01-02 15:04:05"))

		results := notificationManager.SendMarkdownMessage(shutdownMessage)
		for _, result := range results {
			if !result.Success {
				logger.WithFields(logrus.Fields{
					"notifier": result.NotifierName,
					"error":    result.Error,
				}).Warn("发送关闭通知失败")
			}
		}

		logger.Info("关闭完成")
		os.Exit(0)
	}()
}
