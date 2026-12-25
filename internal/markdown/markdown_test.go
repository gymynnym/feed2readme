package markdown

import (
	"strings"
	"testing"
	"time"

	"github.com/gymynnym/feed2readme/internal/model"
)

func TestBuildFeedSectionPreservesFeedOrder(t *testing.T) {
	pubDate := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	feeds := []model.Feed{
		{
			Provider: model.ProviderAkuk,
			Posts: []model.Post{
				{Title: "Akuk Post", Link: "https://blog.akuk.in/ko/posts/1", PubDate: pubDate},
			},
		},
		{
			Provider: model.ProviderZenn,
			Posts: []model.Post{
				{Title: "Zenn Post", Link: "https://zenn.dev/alice/articles/1", PubDate: pubDate},
			},
		},
	}

	got := strings.Join(BuildFeedSection(feeds), "\n")
	akukIdx := strings.Index(got, "|blog.akuk.in|date|")
	zennIdx := strings.Index(got, "|Zenn (日本語)|date|")

	if akukIdx == -1 || zennIdx == -1 {
		t.Fatalf("missing expected tables in output:\n%s", got)
	}
	if akukIdx >= zennIdx {
		t.Fatalf("expected blog.akuk.in table before Zenn table, got:\n%s", got)
	}
}
