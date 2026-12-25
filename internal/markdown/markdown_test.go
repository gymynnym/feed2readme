package markdown

import (
	"strings"
	"testing"
	"time"

	"github.com/gymynnym/feed2readme/internal/model"
)

func TestBuildFeedSectionPreservesFeedOrder(t *testing.T) {
	pubDate := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	akukPost := model.Post{Title: "Akuk Post", Link: "https://blog.akuk.in/ko/posts/1", PubDate: pubDate}
	zennPost := model.Post{Title: "Zenn Post", Link: "https://zenn.dev/alice/articles/1", PubDate: pubDate}

	feeds := []model.Feed{
		{
			Headers: []string{model.ProviderAkuk.Heading("ko")},
			Rows: []model.FeedRow{
				{Posts: []*model.Post{&akukPost}, PubDate: pubDate},
			},
		},
		{
			Headers: []string{model.ProviderZenn.Heading("")},
			Rows: []model.FeedRow{
				{Posts: []*model.Post{&zennPost}, PubDate: pubDate},
			},
		},
	}

	got := strings.Join(BuildFeedSection(feeds), "\n")
	akukIdx := strings.Index(got, "|blog.akuk.in (한국어)|date|")
	zennIdx := strings.Index(got, "|Zenn (日本語)|date|")

	if akukIdx == -1 || zennIdx == -1 {
		t.Fatalf("missing expected tables in output:\n%s", got)
	}
	if akukIdx >= zennIdx {
		t.Fatalf("expected blog.akuk.in table before Zenn table, got:\n%s", got)
	}
}

func TestBuildFeedSectionRendersMultiLanguageColumns(t *testing.T) {
	pubDate := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	enPost := model.Post{Title: "Hello", Link: "https://blog.akuk.in/en/posts/hello", PubDate: pubDate}
	koPost := model.Post{Title: "안녕", Link: "https://blog.akuk.in/ko/posts/hello", PubDate: pubDate}
	jaPost := model.Post{Title: "こんにちは", Link: "https://blog.akuk.in/ja/posts/hello", PubDate: pubDate}

	feeds := []model.Feed{
		{
			Headers: []string{
				model.ProviderAkuk.Heading("en"),
				model.ProviderAkuk.Heading("ko"),
				model.ProviderAkuk.Heading("ja"),
			},
			Rows: []model.FeedRow{
				{
					Posts:   []*model.Post{&enPost, &koPost, &jaPost},
					PubDate: pubDate,
				},
			},
		},
	}

	got := strings.Join(BuildFeedSection(feeds), "\n")
	want := strings.Join([]string{
		"<!-- FEED START -->",
		"## Latest Posts",
		"",
		"|blog.akuk.in (English)|blog.akuk.in (한국어)|blog.akuk.in (日本語)|date|",
		"|:---|:---|:---|:---|",
		"|[Hello](https://blog.akuk.in/en/posts/hello)|[안녕](https://blog.akuk.in/ko/posts/hello)|[こんにちは](https://blog.akuk.in/ja/posts/hello)|**`2026-01-02`**|",
		"<!-- FEED END -->",
	}, "\n")

	if got != want {
		t.Fatalf("BuildFeedSection() =\n%s\n\nwant:\n%s", got, want)
	}
}
