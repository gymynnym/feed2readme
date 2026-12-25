package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gymynnym/feed2readme/internal/model"
)

func TestLoadPreservesKeyOrder(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []model.FeedSource
	}{
		{
			name: "zenn before dotted blog.akuk.in",
			content: `[feed]
zenn = ["alice"]
blog.akuk.in = ["ko", "en"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderZenn, Identifiers: []string{"alice"}},
				{Provider: model.ProviderAkuk, Identifiers: []string{"ko", "en"}},
			},
		},
		{
			name: "dotted blog.akuk.in before zenn",
			content: `[feed]
blog.akuk.in = ["ko"]
zenn = ["alice"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderAkuk, Identifiers: []string{"ko"}},
				{Provider: model.ProviderZenn, Identifiers: []string{"alice"}},
			},
		},
		{
			name: "quoted blog.akuk.in before zenn",
			content: `[feed]
"blog.akuk.in" = ["ja"]
zenn = ["alice"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderAkuk, Identifiers: []string{"ja"}},
				{Provider: model.ProviderZenn, Identifiers: []string{"alice"}},
			},
		},
		{
			name: "subtable blog.akuk.in before zenn",
			content: `[feed.blog.akuk]
in = ["en"]

[feed]
zenn = ["alice"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderAkuk, Identifiers: []string{"en"}},
				{Provider: model.ProviderZenn, Identifiers: []string{"alice"}},
			},
		},
		{
			name: "quoted and dotted blog.akuk.in deduplicated at first occurrence",
			content: `[feed]
"blog.akuk.in" = ["ko", "en"]
zenn = ["alice"]
blog.akuk.in = ["en", "ja"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderAkuk, Identifiers: []string{"ko", "en", "ja"}},
				{Provider: model.ProviderZenn, Identifiers: []string{"alice"}},
			},
		},
		{
			name: "dotted blog.akuk.in before quoted preserves value order",
			content: `[feed]
blog.akuk.in = ["ja", "ko"]
"blog.akuk.in" = ["en", "ko"]
`,
			want: []model.FeedSource{
				{Provider: model.ProviderAkuk, Identifiers: []string{"ja", "ko", "en"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "feed2readme.toml")
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatalf("write temp config: %v", err)
			}

			cfg, err := Load(path)
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}

			if !reflect.DeepEqual(cfg.Feeds, tt.want) {
				t.Fatalf("Load().Feeds = %#v, want %#v", cfg.Feeds, tt.want)
			}
		})
	}
}
