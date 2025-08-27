package config

import (
	"encoding/json"
	"os"
)

// Config 项目配置结构
type Config struct {
	// 数据源配置
	DataSources map[string]DataSourceConfig `json:"data_sources"`

	// 启用的数据源
	EnabledSources []string `json:"enabled_sources"`

	// 通知配置
	Notifications []NotificationConfig `json:"notifications"`
}

// DataSourceConfig 数据源配置
type DataSourceConfig struct {
	Name      string `json:"name"`       // 数据源名称
	BaseURL   string `json:"base_url"`   // API基础URL
	Website   string `json:"website"`    // 官网地址
	Timeout   int    `json:"timeout"`    // 请求超时时间（秒）
	UserAgent string `json:"user_agent"` // 用户代理
	Enabled   bool   `json:"enabled"`    // 是否启用
	Schedule  string `json:"schedule"`   // 调度间隔（cron表达式）
}

// NotificationConfig 通知配置
type NotificationConfig struct {
	Type       string `json:"type"`        // 通知类型 (wechat, dingtalk, feishu)
	Name       string `json:"name"`        // 通知渠道名称 (用于区分同类型的多个配置)
	Enabled    bool   `json:"enabled"`     // 是否启用
	WebhookURL string `json:"webhook_url"` // Webhook地址
	Secret     string `json:"secret"`      // 密钥（如果需要）
	Timeout    int    `json:"timeout"`     // 超时时间（秒）
}

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	config := &Config{}
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, config); err != nil {
			return nil, err
		}
	}
	return config, nil
}
