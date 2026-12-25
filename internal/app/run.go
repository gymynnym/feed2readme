package app

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gymynnym/feed2readme/internal/config"
	"github.com/gymynnym/feed2readme/internal/feed"
	"github.com/gymynnym/feed2readme/internal/markdown"
	"github.com/gymynnym/feed2readme/internal/model"
)

func Run(opts model.Options) error {
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}

	feeds := make([]model.Feed, 0, len(cfg.Feeds))
	for _, source := range cfg.Feeds {
		posts := feed.GetPosts(client, source.Provider, source.Identifiers, opts.Limit)
		feeds = append(feeds, model.Feed{
			Provider: source.Provider,
			Posts:    posts,
		})
	}
	feedSection := markdown.BuildFeedSection(feeds)

	existingMarkdown, err := markdown.Read(opts.MarkdownPath)
	if err != nil {
		return err
	}

	appendSection := strings.Join(feedSection, "\n")
	updatedMarkdown, err := markdown.ReplaceOrAppend(existingMarkdown, appendSection)
	if err != nil {
		return err
	}

	if err := os.WriteFile(opts.MarkdownPath, []byte(updatedMarkdown), 0o644); err != nil {
		return fmt.Errorf("write markdown %q: %w", opts.MarkdownPath, err)
	}

	return nil
}
