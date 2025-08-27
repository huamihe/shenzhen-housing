package announcer

import (
	"fmt"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// CommonDataSource 宝安区住建局数据源
type CommonDataSource struct {
	config     *config.DataSourceConfig
	httpClient *resty.Client
	logger     *logrus.Logger
	lastError  error
}

// CommonAPIResponse 宝安、光明、南山通用
type CommonAPIResponse struct {
	Articles []CommonItem `json:"articles"`
}

// CommonItem 宝安区原始数据项
type CommonItem struct {
	ID                 int64  `json:"id"`                   // 公告ID
	Identifier         string `json:"identifier"`           // 标识符
	Title              string `json:"title"`                // 标题
	Description        string `json:"description"`          // 描述
	Date               int64  `json:"date"`                 // 发布时间戳（秒）
	DocumentNumber     string `json:"document_number"`      // 文件编号
	Publisher          string `json:"publisher"`            // 发布者
	Keywords           string `json:"keywords"`             // 关键词
	Category           string `json:"category"`             // 分类
	ClassifyMainName   string `json:"classify_main_name"`   // 主分类名称
	ClassifyGenreName  string `json:"classify_genre_name"`  // 子分类名称
	ClassifyThemeName  string `json:"classify_theme_name"`  // 主题分类名称
	URL                string `json:"url"`                  // 链接
	CreatedAt          string `json:"created_at"`           // 创建时间
	FirstPublishTime   int64  `json:"first_publish_time"`   // 首次发布时间戳
	DisplayPublishTime int64  `json:"display_publish_time"` // 显示发布时间戳
}

// NewCommonDataSource 创建数据源
func NewCommonDataSource(cfg *config.DataSourceConfig, logger *logrus.Logger) *CommonDataSource {
	client := resty.New()
	client.SetTimeout(time.Duration(cfg.Timeout) * time.Second)
	client.SetHeader("User-Agent", cfg.UserAgent)
	client.SetHeader("Accept", "application/json")
	client.SetHeader("Content-Type", "application/json")

	return &CommonDataSource{
		config:     cfg,
		httpClient: client,
		logger:     logger,
	}
}

// GetSourceInfo 获取数据源信息
func (b *CommonDataSource) GetSourceInfo(id string) SourceInfo {
	return SourceInfo{
		ID:      id,
		Name:    b.config.Name,
		BaseURL: b.config.BaseURL,
		Website: b.config.Website,
	}
}

// FetchAnnouncements 获取公告列表
func (b *CommonDataSource) FetchAnnouncements() ([]AnnouncementItem, error) {
	// 获取所有页面的数据
	allItems, err := b.fetch()
	if err != nil {
		b.lastError = err
		return nil, err
	}

	// 转换为通用格式
	var announcements []AnnouncementItem
	for _, item := range allItems {
		announcement := b.convertToAnnouncement(item)
		announcements = append(announcements, announcement)
	}

	b.logger.WithField("count", len(announcements)).Info("宝安区数据获取完成")
	return announcements, nil
}

// fetch 获取所有页面的数据
func (b *CommonDataSource) fetch() ([]CommonItem, error) {
	resp, err := b.fetchFirstPage()
	if err != nil {
		return nil, err
	}
	return resp.Articles, err
}

// fetchFirstPage 获取指定页面的数据
func (b *CommonDataSource) fetchFirstPage() (*CommonAPIResponse, error) {
	resp, err := b.httpClient.R().
		SetQueryParam("Page", "1").
		SetResult(&CommonAPIResponse{}).
		Get(b.config.BaseURL)

	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("HTTP状态码: %d", resp.StatusCode())
	}
	result, ok := resp.Result().(*CommonAPIResponse)
	if !ok {
		return nil, fmt.Errorf("响应格式错误")
	}
	return result, nil
}

// convertToAnnouncement 转换为通用公告格式
func (b *CommonDataSource) convertToAnnouncement(item CommonItem) AnnouncementItem {
	publishTime := time.Unix(item.FirstPublishTime, 0)
	category := item.ClassifyMainName
	if category == "" {
		category = item.Category
	}
	return AnnouncementItem{
		ID:          item.Identifier,
		Title:       item.Title,
		URL:         item.URL,
		PublishTime: publishTime,
		Source:      b.config.Name,
		SourceName:  item.Publisher,
		Category:    category,
		Keywords:    item.Keywords,
		Publisher:   item.Publisher,
	}
}
