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

func (p Provider) Language() string {
	switch p {
	case ProviderZenn:
		return "日本語"
	case ProviderAkuk:
		return ""
	default:
		return "unknown"
	}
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
