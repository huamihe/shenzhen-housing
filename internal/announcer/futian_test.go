package announcer

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestFutianDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("http://www.szft.gov.cn/bmxx/qjsj/tzgg/index.html")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	doc.Find("div.ListconC").Each(func(i int, s *goquery.Selection) {
		// 提取日期
		date := s.Find("span").Text()
		// 提取链接
		link, _ := s.Find("a").Attr("href")
		// 提取标题
		title, _ := s.Find("a").Attr("title")

		fmt.Printf("日期: %s\n", date)
		fmt.Printf("标题: %s\n", title)
		fmt.Printf("链接: %s\n\n", link)
	})
}
