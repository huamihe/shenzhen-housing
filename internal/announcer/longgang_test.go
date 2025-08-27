package announcer

import (
	"net/http"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestLongGangDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("http://www.lg.gov.cn/bmzz/zjj/zfbz/rcaj/")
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

	// Find the review items
	doc.Find("ul li").Each(func(i int, li *goquery.Selection) {
		a := li.Find("a._recurl")
		link, exists := a.Attr("href")
		if exists {
			t.Log(a.Text() + " " + link + " " + li.Find("span").Text() + "\n")
		}
	})
}
