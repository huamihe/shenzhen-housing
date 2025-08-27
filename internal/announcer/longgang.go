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

// LongGangDataSource 龙岗住建局数据源
type LongGangDataSource struct {
	config     *config.DataSourceConfig
	httpClient *http.Client
	logger     *logrus.Logger
	lastError  error
}

// NewLongGangDataSource 创建数据源
func NewLongGangDataSource(cfg *config.DataSourceConfig, logger *logrus.Logger) *LongGangDataSource {
	return &LongGangDataSource{
		config:     cfg,
		httpClient: &http.Client{Timeout: time.Second * 10},
		logger:     logger,
	}
}

// GetSourceInfo 获取数据源信息
func (b *LongGangDataSource) GetSourceInfo(id string) SourceInfo {
	return SourceInfo{
		ID:      id,
		Name:    b.config.Name,
		BaseURL: b.config.BaseURL,
		Website: b.config.Website,
	}
}

// FetchAnnouncements 获取公告列表
func (b *LongGangDataSource) FetchAnnouncements() ([]AnnouncementItem, error) {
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
	doc.Find("ul li").Each(func(i int, li *goquery.Selection) {
		a := li.Find("a._recurl")
		href, exists := a.Attr("href")
		var id string
		if exists {
			parts := strings.Split(href, "/")
			id = parts[len(parts)-1]
		}
		date, _ := time.Parse(time.DateOnly, li.Find("span").Text())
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
