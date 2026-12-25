package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/gymynnym/feed2readme/internal/model"
)

type Config struct {
	Feeds []model.FeedSource
}

type rawConfig struct {
	Feed feedConfig `toml:"feed"`
}

type feedConfig struct {
	Zenn          []string `toml:"zenn"`
	AkukLanguages []string `toml:"blog.akuk.in"`
	Blog          struct {
		Akuk struct {
			Languages []string `toml:"in"`
		} `toml:"akuk"`
	} `toml:"blog"`
}

func Load(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	raw := rawConfig{}
	meta, err := toml.Decode(string(content), &raw)
	if err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	akukLanguages := orderedAkukLanguages(meta.Keys(), raw.Feed.AkukLanguages, raw.Feed.Blog.Akuk.Languages)
	for _, language := range akukLanguages {
		if model.ProviderAkuk.FeedURL(language) == "" {
			return Config{}, fmt.Errorf("unsupported language code %q for feed.blog.akuk.in in config %q (allowed codes are ko, ja, and en)", language, path)
		}
	}

	return Config{
		Feeds: orderedFeedSources(meta.Keys(), raw.Feed.Zenn, akukLanguages),
	}, nil
}

func orderedAkukLanguages(keys []toml.Key, quoted, dotted []string) []string {
	var raw []string
	var addedQuoted, addedDotted bool

	for _, key := range keys {
		switch {
		case !addedQuoted && len(key) == 2 && key[0] == "feed" && key[1] == "blog.akuk.in":
			raw = append(raw, quoted...)
			addedQuoted = true
		case !addedDotted && len(key) == 4 && key[0] == "feed" && key[1] == "blog" && key[2] == "akuk" && key[3] == "in":
			raw = append(raw, dotted...)
			addedDotted = true
		}
	}

	languages := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, language := range raw {
		if seen[language] {
			continue
		}
		seen[language] = true
		languages = append(languages, language)
	}

	return languages
}

func orderedFeedSources(keys []toml.Key, zennUsers, akukLanguages []string) []model.FeedSource {
	sources := make([]model.FeedSource, 0, 2)
	seen := make(map[model.Provider]bool, 2)

	for _, key := range keys {
		provider, ok := providerFromKey(key)
		if !ok || seen[provider] {
			continue
		}
		seen[provider] = true

		switch provider {
		case model.ProviderZenn:
			sources = append(sources, model.FeedSource{
				Provider:    model.ProviderZenn,
				Identifiers: zennUsers,
			})
		case model.ProviderAkuk:
			sources = append(sources, model.FeedSource{
				Provider:    model.ProviderAkuk,
				Identifiers: akukLanguages,
			})
		}
	}

	return sources
}

func providerFromKey(key toml.Key) (model.Provider, bool) {
	if len(key) < 2 || key[0] != "feed" {
		return 0, false
	}

	switch {
	case len(key) == 2 && key[1] == "zenn":
		return model.ProviderZenn, true
	case len(key) == 2 && key[1] == "blog.akuk.in":
		return model.ProviderAkuk, true
	case len(key) == 4 && key[1] == "blog" && key[2] == "akuk" && key[3] == "in":
		return model.ProviderAkuk, true
	default:
		return 0, false
	}
}
