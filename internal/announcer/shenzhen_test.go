package announcer

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestShenzhenDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("http://zjj.sz.gov.cn/ztfw/zfbz/tzgg2017/index.html")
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

	doc.Find("li.bgstyle").Each(func(i int, s *goquery.Selection) {
		a := s.Find("a")
		link, _ := a.Attr("href")
		date := s.Find("span").Text()
		fmt.Printf("标题: %s\n", a.Text())
		fmt.Printf("链接: %s\n", link)
		fmt.Printf("日期: %s\n\n", date)
	})
}
