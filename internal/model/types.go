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

type Feed struct {
	Provider Provider
	Posts    []Post
}

type Options struct {
	ConfigPath   string
	MarkdownPath string
	Limit        int
}
