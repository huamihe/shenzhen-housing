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

// ShenZhenDataSource 龙岗住建局数据源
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
		date, _ := time.Parse(time.DateOnly, s.Find("span").Text())
		items = append(items, AnnouncementItem{
			ID:          id,
			Title:       a.Text(),
			URL:         href,
			PublishTime: date,
			SourceName:  b.config.Name,
			Publisher:   b.config.Name,
		})
	})
	return items, nil
}
