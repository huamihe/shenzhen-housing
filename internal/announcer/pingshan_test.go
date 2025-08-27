package announcer

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestPingShanDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("http://www.szpsq.gov.cn/ztfw/zfbzfw/index.html")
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

	doc.Find(".theme1_right .lists ul li").Each(func(i int, s *goquery.Selection) {
		a := s.Find("a")
		title, _ := a.Attr("title")
		link, _ := a.Attr("href")
		date := a.Find("em").Text()
		fmt.Printf("标题: %s\n", title)
		fmt.Printf("链接: %s\n", link)
		fmt.Printf("日期: %s\n\n", date)
	})
}
