package config

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func GenerateFromContent(contentDir string) (Settings, error) {
	items := map[string][]MenuItem{}
	rootKey := "Pages"

	walkErr := filepath.WalkDir(contentDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "assets" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(entry.Name()) != ".md" {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(rel)
		key := rootKey
		if dir != "." {
			key = strings.Title(filepath.Base(dir))
		}
		title := deriveTitleFromFile(rel)
		items[key] = append(items[key], MenuItem{Title: title, File: filepath.ToSlash(rel)})
		return nil
	})
	if walkErr != nil {
		return Settings{}, fmt.Errorf("scan content: %w", walkErr)
	}

	var menu []MenuItem
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		children := items[key]
		sort.Slice(children, func(i, j int) bool { return children[i].Title < children[j].Title })
		menu = append(menu, MenuItem{Title: key, Children: children})
	}

	settings := Settings{
		Site: SiteSettings{
			Title:      "qDocs",
			Tagline:    "Static documentation generator",
			Logo:       "/assets/logo.svg",
			AccentColor: "#945bba",
			FontFamily: "Roboto",
			BaseURL:    "http://localhost:8080",
			Language:   "en",
			Languages:  []string{"en"},
		},
		Paths: Paths{
			Content: "contents",
			Output:  "public",
			Assets:  "assets",
		},
		Menu: menu,
		Header: Header{
			Links: []HeaderLink{
				{Label: "Discord", URL: "https://discord.com", Icon: "discord"},
				{Label: "GitHub", URL: "https://github.com", Icon: "github"},
				{Label: "Telegram", URL: "https://t.me", Icon: "telegram"},
			},
		},
		Server: Server{
			Host: "127.0.0.1",
			Port: 8080,
		},
	}

	settings.Site.FontURL = buildFontURL(settings.Site.FontFamily)
	return settings, nil
}

func WriteConfig(path string, settings Settings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func deriveTitleFromFile(rel string) string {
	base := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	base = strings.ReplaceAll(base, "-", " ")
	if base == "index" {
		return "Index"
	}
	return strings.Title(base)
}
