package announcer

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func TestParseShenZhenDate(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"26-12-03", "2026-12-03"},
		{"  26-12-03\n", "2026-12-03"},
		{"2026-12-03", "2026-12-03"},
		{"", ""},
		{"abc", ""},
	}
	for _, c := range cases {
		got := parseShenZhenDate(c.text)
		if c.want == "" {
			if !got.IsZero() {
				t.Errorf("parseShenZhenDate(%q) = %v, 期望零值", c.text, got)
			}
			continue
		}
		if got.Format(time.DateOnly) != c.want {
			t.Errorf("parseShenZhenDate(%q) = %v, 期望 %s", c.text, got, c.want)
		}
	}
}

func TestShenzhenDataSource_FetchAnnouncements(t *testing.T) {
	res, err := http.Get("https://zjj.sz.gov.cn/xxgk/tzgg/index.html")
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

	count := 0
	doc.Find("li.bgstyle").Each(func(i int, s *goquery.Selection) {
		count++
		a := s.Find("a")
		link, _ := a.Attr("href")
		title, _ := a.Attr("title")
		date := strings.TrimSpace(s.Find("span").Text())
		fmt.Printf("标题: %s\n", title)
		fmt.Printf("链接: %s\n", link)
		fmt.Printf("日期: %s\n\n", date)

		if strings.TrimSpace(title) == "" {
			t.Errorf("第 %d 条缺少 title 属性", i)
		}
		if !strings.HasPrefix(link, "http") {
			t.Errorf("第 %d 条链接不是绝对地址: %q", i, link)
		}
		if parsed := parseShenZhenDate(date); parsed.IsZero() {
			t.Errorf("第 %d 条日期解析失败: %q", i, date)
		}
	})
	if count == 0 {
		t.Fatal("未找到任何 li.bgstyle 列表项")
	}
}
