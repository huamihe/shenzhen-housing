package announcer

import (
	"net/http"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestLongHuaDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("http://www.szlhq.gov.cn/bmxxgk/zfhjsj/dtxx_124333/tzgg_124335/index.html")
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
	doc.Find("ul.article_list li").Each(func(i int, li *goquery.Selection) {
		a := li.Find("a")
		link, exists := a.Attr("href")
		if exists {
			t.Log(link)
		}
	})
}
