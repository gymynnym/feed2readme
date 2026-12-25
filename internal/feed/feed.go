package feed

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gymynnym/feed2readme/internal/model"
)

type rss struct {
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
}

func GetFeed(client *http.Client, source model.FeedSource, limit int) model.Feed {
	if source.Provider == model.ProviderAkuk {
		return getAkukFeed(client, source.Identifiers, limit)
	}

	posts := GetPosts(client, source.Provider, source.Identifiers, limit)
	rows := make([]model.FeedRow, 0, len(posts))
	for i := range posts {
		post := posts[i]
		rows = append(rows, model.FeedRow{
			Posts:   []*model.Post{&post},
			PubDate: post.PubDate,
		})
	}

	return model.Feed{
		Headers: []string{source.Provider.Heading("")},
		Rows:    rows,
	}
}

func getAkukFeed(client *http.Client, languages []string, limit int) model.Feed {
	if len(languages) == 0 {
		return model.Feed{}
	}

	headers := make([]string, 0, len(languages))
	postsByLanguage := make([][]model.Post, 0, len(languages))

	for _, language := range languages {
		headers = append(headers, model.ProviderAkuk.Heading(language))
		posts := GetPosts(client, model.ProviderAkuk, []string{language}, limit)
		postsByLanguage = append(postsByLanguage, posts)
	}

	return model.Feed{
		Headers: headers,
		Rows:    alignAkukRows(languages, postsByLanguage, limit),
	}
}

func alignAkukRows(languages []string, postsByLanguage [][]model.Post, limit int) []model.FeedRow {
	if len(languages) == 1 {
		return alignByIndex(len(languages), postsByLanguage, limit)
	}
	if hasSharedAkukKey(languages, postsByLanguage) {
		return alignByKey(languages, postsByLanguage, limit)
	}
	return alignByIndex(len(languages), postsByLanguage, limit)
}

func hasSharedAkukKey(languages []string, postsByLanguage [][]model.Post) bool {
	seen := make(map[string]int)
	for langIdx, posts := range postsByLanguage {
		for _, post := range posts {
			key := akukPostKey(languages[langIdx], post.Link)
			if key == "" {
				continue
			}
			if prevLang, exists := seen[key]; exists && prevLang != langIdx {
				return true
			}
			seen[key] = langIdx
		}
	}
	return false
}

func akukPostKey(language, rawLink string) string {
	parsed, err := url.Parse(rawLink)
	if err != nil {
		return ""
	}

	path := strings.TrimSuffix(parsed.Path, "/")
	prefix := "/" + language
	if path == prefix {
		return "/"
	}
	if strings.HasPrefix(path, prefix+"/") {
		return strings.TrimPrefix(path, prefix)
	}
	return ""
}

func alignByKey(languages []string, postsByLanguage [][]model.Post, limit int) []model.FeedRow {
	rowMap := make(map[string]*model.FeedRow)
	ordered := make([]*model.FeedRow, 0)

	for langIdx, posts := range postsByLanguage {
		for i := range posts {
			post := posts[i]
			key := akukPostKey(languages[langIdx], post.Link)
			if key == "" {
				key = post.Link
			}

			row, exists := rowMap[key]
			if !exists {
				row = &model.FeedRow{
					Posts:   make([]*model.Post, len(languages)),
					PubDate: post.PubDate,
				}
				rowMap[key] = row
				ordered = append(ordered, row)
			}

			if row.Posts[langIdx] == nil {
				row.Posts[langIdx] = &post
			}
			if row.PubDate.IsZero() && !post.PubDate.IsZero() {
				row.PubDate = post.PubDate
			}
		}
	}

	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].PubDate.Equal(ordered[j].PubDate) {
			return firstTitle(ordered[i].Posts) < firstTitle(ordered[j].Posts)
		}
		return ordered[i].PubDate.After(ordered[j].PubDate)
	})

	if len(ordered) > limit {
		ordered = ordered[:limit]
	}

	rows := make([]model.FeedRow, len(ordered))
	for i, row := range ordered {
		rows[i] = *row
	}
	return rows
}

func alignByIndex(columnCount int, postsByLanguage [][]model.Post, limit int) []model.FeedRow {
	maxLen := 0
	for _, posts := range postsByLanguage {
		if len(posts) > maxLen {
			maxLen = len(posts)
		}
	}
	if maxLen > limit {
		maxLen = limit
	}

	rows := make([]model.FeedRow, 0, maxLen)
	for i := 0; i < maxLen; i++ {
		row := model.FeedRow{
			Posts: make([]*model.Post, columnCount),
		}
		for langIdx, posts := range postsByLanguage {
			if i >= len(posts) {
				continue
			}
			post := posts[i]
			row.Posts[langIdx] = &post
			if row.PubDate.IsZero() && !post.PubDate.IsZero() {
				row.PubDate = post.PubDate
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func firstTitle(posts []*model.Post) string {
	for _, post := range posts {
		if post != nil {
			return post.Title
		}
	}
	return ""
}

func GetPosts(client *http.Client, provider model.Provider, identifiers []string, limit int) []model.Post {
	combined := make([]model.Post, 0)

	for _, identifier := range identifiers {
		identifier = strings.TrimSpace(identifier)
		if identifier == "" {
			continue
		}

		url := provider.FeedURL(identifier)
		feed, err := fetchRSSFeed(client, url)
		if err != nil {
			panic(fmt.Sprintf("failed to fetch feed: %v", err))
		}

		posts, err := parsePosts(feed, limit)
		if err != nil {
			panic(fmt.Sprintf("failed to parse feed: %v", err))
		}

		combined = append(combined, posts...)
	}

	sort.Slice(combined, func(i, j int) bool {
		if combined[i].PubDate.Equal(combined[j].PubDate) {
			return combined[i].Title < combined[j].Title
		}
		return combined[i].PubDate.After(combined[j].PubDate)
	})

	if len(combined) > limit {
		combined = combined[:limit]
	}

	return combined
}

func fetchRSSFeed(client *http.Client, url string) (*rss, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed rss
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode rss %s: %w", url, err)
	}

	return &parsed, nil
}

func parsePosts(feed *rss, limit int) ([]model.Post, error) {
	posts := make([]model.Post, 0, limit)
	for _, item := range feed.Channel.Items {
		title := normalizeText(item.Title)
		link := strings.TrimSpace(item.Link)
		if title == "" || link == "" {
			continue
		}

		pubDate, err := parsePubDate(item.PubDate)
		if err != nil {
			pubDate = time.Time{}
		}

		posts = append(posts, model.Post{
			Title:   title,
			Link:    link,
			PubDate: pubDate,
		})

		if len(posts) >= limit {
			break
		}
	}

	return posts, nil
}

func parsePubDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, errors.New("empty pubDate")
	}

	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, raw)
		if err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported pubDate format %q", raw)
}

func normalizeText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	return strings.Join(strings.Fields(value), " ")
}
