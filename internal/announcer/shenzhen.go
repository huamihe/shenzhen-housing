package announcer

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AeaZer/shenzhen-housing/config"
	"github.com/PuerkitoBio/goquery"
	"github.com/sirupsen/logrus"
)

// ShenZhenDataSource 深圳市住房和建设局数据源
type ShenZhenDataSource struct {
	config     *config.DataSourceConfig
	httpClient *http.Client
	logger     *logrus.Logger
	lastError  error
}

// NewShenZhenDataSource 创建数据源
func NewShenZhenDataSource(cfg *config.DataSourceConfig, logger *logrus.Logger) *ShenZhenDataSource {
	return &ShenZhenDataSource{
		config:     cfg,
		httpClient: &http.Client{Timeout: time.Second * 30},
		logger:     logger,
	}
}

// shenZhenDateLayouts 列表页日期为两位年份（如 26-12-03），同时兼容四位年份
var shenZhenDateLayouts = []string{"06-01-02", time.DateOnly}

// parseShenZhenDate 解析列表页日期，解析失败返回零值
func parseShenZhenDate(text string) time.Time {
	text = strings.TrimSpace(text)
	for _, layout := range shenZhenDateLayouts {
		if t, err := time.Parse(layout, text); err == nil {
			return t
		}
	}
	return time.Time{}
}

// GetSourceInfo 获取数据源信息
func (b *ShenZhenDataSource) GetSourceInfo(id string) SourceInfo {
	return SourceInfo{
		ID:      id,
		Name:    b.config.Name,
		BaseURL: b.config.BaseURL,
		Website: b.config.Website,
	}
}

// FetchAnnouncements 获取公告列表
func (b *ShenZhenDataSource) FetchAnnouncements() ([]AnnouncementItem, error) {
	items := make([]AnnouncementItem, 0)
	resp, err := b.httpClient.Get(b.config.BaseURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("加载 go query failed: %v", err)
	}
	doc.Find("li.bgstyle").Each(func(i int, s *goquery.Selection) {
		a := s.Find("a")
		href, exists := a.Attr("href")
		var id string
		if exists {
			parts := strings.Split(href, "/")
			id = parts[len(parts)-1]
		}
		date := parseShenZhenDate(s.Find("span").Text())
		// 链接文本可能被截断为 "..."，优先使用 title 属性中的完整标题
		title, exists := a.Attr("title")
		if !exists || strings.TrimSpace(title) == "" {
			title = strings.TrimSpace(a.Text())
		}
		items = append(items, AnnouncementItem{
			ID:          id,
			Title:       title,
			URL:         href,
			PublishTime: date,
			SourceName:  b.config.Name,
			Publisher:   b.config.Name,
		})
	})
	return items, nil
}
