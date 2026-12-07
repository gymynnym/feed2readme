package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/gymynnym/feed2readme/internal/model"
)

type config struct {
	Feed feedConfig `toml:"feed"`
}

type feedConfig struct {
	LogHub        []string `toml:"loghub"`
	Zenn          []string `toml:"zenn"`
	AkukLanguages []string `toml:"blog.akuk.in"`
	Blog          struct {
		Akuk struct {
			Languages []string `toml:"in"`
		} `toml:"akuk"`
	} `toml:"blog"`
}

func Load(path string) (config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	cfg := config{}
	if err := toml.Unmarshal(content, &cfg); err != nil {
		return config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	cfg.Feed.AkukLanguages = append(cfg.Feed.AkukLanguages, cfg.Feed.Blog.Akuk.Languages...)
	for _, language := range cfg.Feed.AkukLanguages {
		if model.ProviderAkuk.FeedURL(language) == "" {
			return config{}, fmt.Errorf("unsupported language code %q for feed.blog.akuk.in in config %q (allowed codes are ko, ja, and en)", language, path)
		}
	}

	return cfg, nil
}
