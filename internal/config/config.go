package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Settings struct {
	Site   SiteSettings `json:"site"`
	Paths  Paths        `json:"paths"`
	Menu   []MenuItem   `json:"menu"`
	Header Header       `json:"header"`
	Server Server       `json:"server"`
}

type SiteSettings struct {
	Title      string `json:"title"`
	Tagline    string `json:"tagline"`
	Logo       string `json:"logo"`
	AccentColor string `json:"accentColor"`
	FontFamily  string `json:"fontFamily"`
	FontURL     string `json:"fontURL"`
	BaseURL     string `json:"baseUrl"`
	Language    string `json:"language"`
	Languages   []string `json:"languages"`
}

type Paths struct {
	Content string `json:"content"`
	Output  string `json:"output"`
	Assets  string `json:"assets"`
}

type Header struct {
	Links []HeaderLink `json:"links"`
}

type HeaderLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
}

type Server struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type MenuItem struct {
	Title    string            `json:"title"`
	Titles   map[string]string `json:"titles"`
	File     string            `json:"file"`
	URL      string            `json:"url"`
	Children []MenuItem        `json:"children"`
}

func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}

	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("parse settings: %w", err)
	}

	if s.Paths.Content == "" {
		s.Paths.Content = "contents"
	}
	if s.Paths.Output == "" {
		s.Paths.Output = "public"
	}
	if s.Paths.Assets == "" {
		s.Paths.Assets = "assets"
	}
	if s.Site.AccentColor == "" {
		s.Site.AccentColor = "#945bba"
	}
	if s.Site.FontFamily == "" {
		s.Site.FontFamily = "Roboto"
	}
	if s.Site.FontURL == "" {
		s.Site.FontURL = buildFontURL(s.Site.FontFamily)
	}
	if s.Site.BaseURL == "" {
		s.Site.BaseURL = "http://localhost:8080"
	}
	if s.Site.Language == "" {
		s.Site.Language = "ru"
	}
	if len(s.Site.Languages) == 0 {
		s.Site.Languages = []string{s.Site.Language}
	}
	if !containsLang(s.Site.Languages, s.Site.Language) {
		s.Site.Languages = append([]string{s.Site.Language}, s.Site.Languages...)
	}
	if s.Server.Port == 0 {
		s.Server.Port = 8080
	}
	if s.Server.Host == "" {
		s.Server.Host = "127.0.0.1"
	}
	baseDir := filepath.Dir(path)
	if abs, err := filepath.Abs(baseDir); err == nil {
		baseDir = abs
	}
	s.Paths.Content = resolvePath(baseDir, s.Paths.Content)
	s.Paths.Output = resolvePath(baseDir, s.Paths.Output)
	s.Paths.Assets = resolvePath(baseDir, s.Paths.Assets)

	return s, nil
}

func Validate(s Settings) []error {
	var errs []error
	if s.Site.Title == "" {
		errs = append(errs, fmt.Errorf("site.title is required"))
	}
	if s.Paths.Content == "" {
		errs = append(errs, fmt.Errorf("paths.content is required"))
	}
	if s.Paths.Output == "" {
		errs = append(errs, fmt.Errorf("paths.output is required"))
	}
	if err := ValidateOutputPath(s.Paths.Output); err != nil {
		errs = append(errs, err)
	}
	// language codes are user-defined
	if _, err := os.Stat(s.Paths.Content); err != nil {
		errs = append(errs, fmt.Errorf("paths.content not found: %w", err))
	}
	baseDir := contentBaseDir(s)
	for _, item := range s.Menu {
		errs = append(errs, validateMenuItem(item, baseDir)...)
	}
	return errs
}

func ValidateOutputPath(outputPath string) error {
	clean := filepath.Clean(outputPath)
	if clean == "." || clean == string(filepath.Separator) {
		return fmt.Errorf("paths.output is unsafe: %s", outputPath)
	}
	volume := filepath.VolumeName(clean)
	if volume != "" && clean == volume+string(filepath.Separator) {
		return fmt.Errorf("paths.output is unsafe: %s", outputPath)
	}
	return nil
}

func validateMenuItem(item MenuItem, contentDir string) []error {
	var errs []error
	if item.File != "" {
		path := filepath.Join(contentDir, item.File)
		if _, err := os.Stat(path); err != nil {
			errs = append(errs, fmt.Errorf("menu file missing: %s", item.File))
		}
	}
	for _, child := range item.Children {
		errs = append(errs, validateMenuItem(child, contentDir)...)
	}
	return errs
}

func contentBaseDir(s Settings) string {
	langDir := filepath.Join(s.Paths.Content, s.Site.Language)
	if _, err := os.Stat(langDir); err == nil {
		return langDir
	}
	return s.Paths.Content
}

func buildFontURL(family string) string {
	trimmed := strings.TrimSpace(family)
	if trimmed == "" {
		return ""
	}
	escaped := url.QueryEscape(trimmed)
	return "https://fonts.googleapis.com/css2?family=" + escaped + ":wght@300;400;500;600&display=swap"
}

func containsLang(items []string, lang string) bool {
	for _, item := range items {
		if item == lang {
			return true
		}
	}
	return false
}

func resolvePath(baseDir, value string) string {
	if value == "" || filepath.IsAbs(value) {
		return value
	}
	return filepath.Join(baseDir, value)
}
