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

// LongHuaDataSource 龙华住建局数据源
type LongHuaDataSource struct {
	config     *config.DataSourceConfig
	httpClient *http.Client
	logger     *logrus.Logger
	lastError  error
}

// NewLongHuaDataSource 创建数据源
func NewLongHuaDataSource(cfg *config.DataSourceConfig, logger *logrus.Logger) *LongHuaDataSource {
	return &LongHuaDataSource{
		config:     cfg,
		httpClient: &http.Client{Timeout: time.Second * 30},
		logger:     logger,
	}
}

// GetSourceInfo 获取数据源信息
func (b *LongHuaDataSource) GetSourceInfo(id string) SourceInfo {
	return SourceInfo{
		ID:      id,
		Name:    b.config.Name,
		BaseURL: b.config.BaseURL,
		Website: b.config.Website,
	}
}

// FetchAnnouncements 获取公告列表
func (b *LongHuaDataSource) FetchAnnouncements() ([]AnnouncementItem, error) {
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
	doc.Find("ul.article_list li").Each(func(i int, li *goquery.Selection) {
		a := li.Find("a")
		var id string
		href, exists := a.Attr("href")
		if exists {
			parts := strings.Split(href, "/")
			id = parts[len(parts)-1]
		}
		title, _ := a.Attr("title")
		date, _ := time.Parse(time.DateOnly, a.Find("i").Text())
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
