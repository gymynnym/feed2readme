package model

import "fmt"

type Provider int

const (
	ProviderZenn Provider = iota
	ProviderAkuk
)

func (p Provider) FeedURL(identifier string) string {
	switch p {
	case ProviderZenn:
		return fmt.Sprintf("https://zenn.dev/%s/feed", identifier)
	case ProviderAkuk:
		switch identifier {
		case "ko", "ja", "en":
			return fmt.Sprintf("https://blog.akuk.in/%s/feed", identifier)
		}
	}
	return ""
}

func (p Provider) Language(identifier string) string {
	switch p {
	case ProviderZenn:
		return "日本語"
	case ProviderAkuk:
		switch identifier {
		case "ko":
			return "한국어"
		case "ja":
			return "日本語"
		case "en":
			return "English"
		}
	}
	return ""
}

func (p Provider) Heading(identifier string) string {
	name := p.String()
	if language := p.Language(identifier); language != "" {
		return fmt.Sprintf("%s (%s)", name, language)
	}
	return name
}

func (p Provider) String() string {
	switch p {
	case ProviderZenn:
		return "Zenn"
	case ProviderAkuk:
		return "blog.akuk.in"
	default:
		return "unknown"
	}
}
