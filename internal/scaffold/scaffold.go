package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"qDocs/internal/config"
)

//go:embed assets/* contents/*/* contents/*/*/*
var scaffoldFS embed.FS

func Ensure(configPath string, writeConfig bool) error {
	rootDir := filepath.Dir(configPath)
	if rootDir == "." {
		rootDir = "."
	}

	configExists := false
	if _, err := os.Stat(configPath); err == nil {
		configExists = true
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat config: %w", err)
	}

	if !configExists {
		if err := writeEmbeddedTree(filepath.Join(rootDir, "assets"), "assets"); err != nil {
			return err
		}
		if err := writeEmbeddedTree(filepath.Join(rootDir, "contents"), "contents"); err != nil {
			return err
		}
	}
	if !writeConfig || configExists {
		return nil
	}

	settings := defaultSettings()
	if err := config.WriteConfig(configPath, settings); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func defaultSettings() config.Settings {
	return config.Settings{
		Site: config.SiteSettings{
			Title:       "qDocs",
			Tagline:     "Lightweight docs generator",
			Logo:        "/assets/logo.svg",
			AccentColor: "#945bba",
			FontFamily:  "Roboto",
			BaseURL:     "http://localhost:8080",
			Language:    "ru",
			Languages:   []string{"ru", "en"},
		},
		Paths: config.Paths{
			Content: "contents",
			Output:  "public",
			Assets:  "assets",
		},
		Menu: []config.MenuItem{
			{
				Titles: map[string]string{"ru": "Обзор", "en": "Overview"},
				Children: []config.MenuItem{
					{
						Titles: map[string]string{"ru": "Введение", "en": "Introduction"},
						File:   "index.md",
						URL:    "/",
					},
					{
						Titles: map[string]string{"ru": "Установка и запуск", "en": "Installation and Run"},
						File:   "getting-started.md",
					},
					{
						Titles: map[string]string{"ru": "Структура проекта", "en": "Project Structure"},
						File:   "guides/structure.md",
					},
					{
						Titles: map[string]string{"ru": "Предпросмотр дизайна", "en": "Design Overview"},
						File:   "design-overview.md",
						URL:    "/design/",
					},
				},
			},
			{
				Titles: map[string]string{"ru": "Контент", "en": "Content"},
				Children: []config.MenuItem{
					{
						Titles: map[string]string{"ru": "Создание страниц", "en": "Creating Pages"},
						File:   "guides/pages.md",
					},
					{
						Titles: map[string]string{"ru": "Редактирование и меню", "en": "Editing and Navigation"},
						File:   "guides/editing.md",
					},
					{
						Titles: map[string]string{"ru": "Изображения и медиа", "en": "Images and Media"},
						File:   "guides/media.md",
					},
					{
						Titles: map[string]string{"ru": "Markdown и директивы", "en": "Markdown and Directives"},
						File:   "guides/markdown.md",
					},
				},
			},
			{
				Titles: map[string]string{"ru": "Настройки", "en": "Configuration"},
				Children: []config.MenuItem{
					{
						Titles: map[string]string{"ru": "settings.json", "en": "settings.json"},
						File:   "guides/config.md",
					},
					{
						Titles: map[string]string{"ru": "Шапка и бренд", "en": "Header and Branding"},
						File:   "guides/header.md",
					},
					{
						Titles: map[string]string{"ru": "Языки", "en": "Languages"},
						File:   "guides/languages.md",
					},
				},
			},
		},
		Header: config.Header{
			Links: []config.HeaderLink{
				{Label: "Discord", URL: "https://discord.com", Icon: "discord"},
				{Label: "GitHub", URL: "https://github.com", Icon: "github"},
				{Label: "Telegram", URL: "https://t.me", Icon: "telegram"},
			},
		},
		Server: config.Server{Host: "127.0.0.1", Port: 8080},
	}
}

func writeEmbeddedTree(destDir string, embedRoot string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", destDir, err)
	}
	return fs.WalkDir(scaffoldFS, embedRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(embedRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		outPath := filepath.Join(destDir, filepath.FromSlash(rel))
		if entry.IsDir() {
			return os.MkdirAll(outPath, 0o755)
		}
		if _, err := os.Stat(outPath); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		data, err := scaffoldFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(outPath, data, 0o644)
	})
}
