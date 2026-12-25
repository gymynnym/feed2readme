package feed

import (
	"testing"
	"time"

	"github.com/gymynnym/feed2readme/internal/model"
)

func TestAlignAkukRowsMatchesBySlugAndPreservesLanguageOrder(t *testing.T) {
	day1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	languages := []string{"en", "ko", "ja"}
	postsByLanguage := [][]model.Post{
		{
			{Title: "Second EN", Link: "https://blog.akuk.in/en/posts/second", PubDate: day2},
			{Title: "First EN", Link: "https://blog.akuk.in/en/posts/first", PubDate: day1},
		},
		{
			{Title: "두번째 KO", Link: "https://blog.akuk.in/ko/posts/second", PubDate: day2},
			{Title: "첫번째 KO", Link: "https://blog.akuk.in/ko/posts/first", PubDate: day1},
		},
		{
			{Title: "一番目 JA", Link: "https://blog.akuk.in/ja/posts/first", PubDate: day1},
			{Title: "二番目 JA", Link: "https://blog.akuk.in/ja/posts/second", PubDate: day2},
		},
	}

	rows := alignAkukRows(languages, postsByLanguage, 5)
	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}

	if rows[0].Posts[0].Title != "Second EN" || rows[0].Posts[1].Title != "두번째 KO" || rows[0].Posts[2].Title != "二番目 JA" {
		t.Fatalf("unexpected first row: %#v", rows[0])
	}
	if rows[1].Posts[0].Title != "First EN" || rows[1].Posts[1].Title != "첫번째 KO" || rows[1].Posts[2].Title != "一番目 JA" {
		t.Fatalf("unexpected second row: %#v", rows[1])
	}
}

func TestAlignAkukRowsFallsBackToIndexWhenSlugsDiffer(t *testing.T) {
	day2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	languages := []string{"ko", "en"}
	postsByLanguage := [][]model.Post{
		{
			{Title: "한글 글", Link: "https://blog.akuk.in/ko/posts/hangul-slug", PubDate: day2},
		},
		{
			{Title: "English Post", Link: "https://blog.akuk.in/en/posts/english-slug", PubDate: day2},
		},
	}

	rows := alignAkukRows(languages, postsByLanguage, 5)
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	if rows[0].Posts[0].Title != "한글 글" || rows[0].Posts[1].Title != "English Post" {
		t.Fatalf("unexpected aligned row: %#v", rows[0])
	}
}
