package markdown

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gymynnym/feed2readme/internal/model"
)

const (
	feedStartMarker = "<!-- FEED START -->"
	feedEndMarker   = "<!-- FEED END -->"
)

func BuildFeedSection(feeds []model.Feed) []string {
	lines := make([]string, 0, 32)
	lines = append(lines, feedStartMarker)

	lines = append(lines, "## Latest Posts")

	for _, feed := range feeds {
		if len(feed.Headers) > 0 && len(feed.Rows) > 0 {
			lines = append(lines, "", buildFeedTable(feed))
		}
	}

	lines = append(lines, feedEndMarker)
	return lines
}

func buildFeedTable(feed model.Feed) string {
	lines := make([]string, 0, len(feed.Rows)+2)

	headerCells := make([]string, 0, len(feed.Headers)+1)
	headerCells = append(headerCells, feed.Headers...)
	headerCells = append(headerCells, "date")
	lines = append(lines, "|"+strings.Join(headerCells, "|")+"|")

	separators := make([]string, len(headerCells))
	for i := range separators {
		separators[i] = ":---"
	}
	lines = append(lines, "|"+strings.Join(separators, "|")+"|")

	for _, row := range feed.Rows {
		cells := make([]string, 0, len(feed.Headers)+1)
		for i := range feed.Headers {
			var post *model.Post
			if i < len(row.Posts) {
				post = row.Posts[i]
			}
			if post != nil {
				cells = append(cells, fmt.Sprintf("[%s](%s)", post.Title, post.Link))
			} else {
				cells = append(cells, "")
			}
		}
		cells = append(cells, fmt.Sprintf("**`%s`**", row.PubDate.Format("2006-01-02")))
		lines = append(lines, "|"+strings.Join(cells, "|")+"|")
	}

	return strings.Join(lines, "\n")
}

func Read(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read markdown %q: %w", path, err)
	}
	return string(content), nil
}

func ReplaceOrAppend(markdown, feedBlock string) (string, error) {
	start := strings.Index(markdown, feedStartMarker)
	end := strings.Index(markdown, feedEndMarker)

	switch {
	case start == -1 && end == -1:
		trimmed := strings.TrimRight(markdown, "\n")
		if trimmed == "" {
			return feedBlock + "\n", nil
		}
		return trimmed + "\n\n" + feedBlock + "\n", nil
	case start == -1 || end == -1:
		return "", errors.New("found only one feed marker; both FEED START and FEED END are required")
	case end < start:
		return "", errors.New("FEED END appears before FEED START")
	}

	before := strings.TrimRight(markdown[:start], "\n")
	after := strings.TrimLeft(markdown[end+len(feedEndMarker):], "\n")

	var out strings.Builder
	if before != "" {
		out.WriteString(before)
		out.WriteString("\n\n")
	}
	out.WriteString(feedBlock)
	if after != "" {
		out.WriteString("\n\n")
		out.WriteString(after)
	}

	result := out.String()
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result, nil
}
