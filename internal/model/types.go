package model

import "time"

type Post struct {
	Title   string
	Link    string
	PubDate time.Time
}

type FeedSource struct {
	Provider    Provider
	Identifiers []string
}

type FeedRow struct {
	Posts   []*Post
	PubDate time.Time
}

type Feed struct {
	Headers []string
	Rows    []FeedRow
}

type Options struct {
	ConfigPath   string
	MarkdownPath string
	Limit        int
}
