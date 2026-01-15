package site

import (
	"bytes"
	"html/template"
	"path/filepath"
	"strings"
)

type TOCItem struct {
	ID    string
	Text  string
	Level int
}

type MenuSection struct {
	Title string
	Items []MenuLink
}

type MenuLink struct {
	Title  string
	URL    string
	Active bool
}

type PageData struct {
	SiteTitle   string
	Tagline     string
	Logo        string
	AccentColor string
	FontFamily  string
	FontURL     string
	AssetBase   string
	PageTitle   string
	PageDesc    string
	Lang        string
	SearchLabel string
	TocTitle    string
	TocEmpty    string
	ThemeLabel  string
	CurrentLangLabel string
	LangUnsupported string
	SearchIndex string
	OpenGraphTitle string
	OpenGraphDescription string
	OpenGraphImage string
	LanguageLinks []LanguageLink
	ShowLangToggle bool
	PageClass   string
	Content     template.HTML
	TOC         []TOCItem
	Menu        []MenuSection
	HeaderLinks []HeaderLink
}

type LanguageLink struct {
	Lang      string
	Label     string
	URL       string
	Supported bool
	Active    bool
}

type HeaderLink struct {
	Label string
	URL   string
	Icon  string
}

func RenderTemplate(data PageData) (string, error) {
	baseTpl, err := template.New("base.html").ParseFS(embeddedFS, "templates/base.html")
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := baseTpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func OutputPath(outDir, relPath string) string {
	ext := filepath.Ext(relPath)
	rel := strings.TrimSuffix(relPath, ext)
	rel = filepath.Clean(rel)
	if rel == "404" {
		return filepath.Join(outDir, "404.html")
	}
	if rel == "index" {
		return filepath.Join(outDir, "index.html")
	}
	if strings.HasSuffix(rel, string(filepath.Separator)+"index") {
		dir := strings.TrimSuffix(rel, string(filepath.Separator)+"index")
		return filepath.Join(outDir, dir, "index.html")
	}
	return filepath.Join(outDir, rel, "index.html")
}
