package site

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"qDocs/internal/config"
)

type Generator struct {
	Settings config.Settings
	Renderer *MarkdownRenderer
	Locale   Locale
	Language string
}

func NewGenerator(settings config.Settings, language string) *Generator {
	locale := GetLocale(language)
	return &Generator{Settings: settings, Renderer: NewMarkdownRenderer(locale), Locale: locale, Language: language}
}

func (g *Generator) Build() error {
	defaultDir := g.defaultContentDir()
	contentDir := g.languageContentDir(defaultDir)
	outputDir := g.languageOutputDir()
	assetBase := filepath.Join(g.Settings.Paths.Output, "assets")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output: %w", err)
	}

	pages, err := g.scanMarkdownForLang(defaultDir, contentDir)
	if err != nil {
		return err
	}

	urlMap := map[string]string{}
	buildURLMap(g.Settings.Menu, urlMap, g.Language, g.Settings.Site.Language)

	has404 := false
	for _, page := range pages {
		if filepath.ToSlash(page.RelPath) == "404.md" {
			has404 = true
		}
		if err := g.buildPage(page, outputDir, assetBase); err != nil {
			return err
		}
	}

	if !has404 {
		if err := g.build404(outputDir, assetBase); err != nil {
			return err
		}
	}

	if err := g.writeSitemap(outputDir, pages, urlMap); err != nil {
		return err
	}
	if err := g.writeSearchIndex(outputDir, pages, urlMap); err != nil {
		return err
	}

	return nil
}

func BuildAll(settings config.Settings) error {
	if err := os.RemoveAll(settings.Paths.Output); err != nil {
		return fmt.Errorf("clear output: %w", err)
	}
	if err := os.MkdirAll(settings.Paths.Output, 0o755); err != nil {
		return fmt.Errorf("create output: %w", err)
	}

	baseGenerator := NewGenerator(settings, settings.Site.Language)
	assetBase := filepath.Join(settings.Paths.Output, "assets")
	if err := os.MkdirAll(assetBase, 0o755); err != nil {
		return fmt.Errorf("create assets: %w", err)
	}
	if err := baseGenerator.writeEmbeddedAssets(assetBase); err != nil {
		return err
	}
	if err := baseGenerator.copyAssets(settings.Paths.Content, settings.Paths.Output); err != nil {
		return err
	}

	for _, lang := range settings.Site.Languages {
		gen := NewGenerator(settings, lang)
		if err := gen.Build(); err != nil {
			return err
		}
	}
	if err := writeBuildInfo(settings.Paths.Output); err != nil {
		return err
	}
	return nil
}

type pageInfo struct {
	SourcePath string
	RelPath    string
	Title      string
}

func (g *Generator) scanMarkdown(contentDir string) ([]pageInfo, error) {
	var pages []pageInfo
	walkErr := filepath.WalkDir(contentDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if filepath.Ext(entry.Name()) != ".md" {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		pages = append(pages, pageInfo{SourcePath: path, RelPath: rel})
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("scan markdown: %w", walkErr)
	}
	return pages, nil
}

func (g *Generator) scanMarkdownForLang(defaultDir, contentDir string) ([]pageInfo, error) {
	pages, err := g.scanMarkdown(defaultDir)
	if err != nil {
		return nil, err
	}
	index := make(map[string]int, len(pages))
	for i, page := range pages {
		index[filepath.ToSlash(page.RelPath)] = i
	}
	if contentDir == defaultDir {
		return pages, nil
	}

	langPages, err := g.scanMarkdown(contentDir)
	if err != nil {
		return nil, err
	}
	for _, page := range langPages {
		rel := filepath.ToSlash(page.RelPath)
		if idx, ok := index[rel]; ok {
			pages[idx].SourcePath = page.SourcePath
			continue
		}
		index[rel] = len(pages)
		pages = append(pages, page)
	}
	return pages, nil
}

func (g *Generator) buildPage(page pageInfo, outputDir, assetBase string) error {
	data, err := os.ReadFile(page.SourcePath)
	if err != nil {
		return fmt.Errorf("read page: %w", err)
	}

	htmlContent, toc, meta, err := g.Renderer.Render(string(data))
	if err != nil {
		return err
	}

	pageTitle := g.Settings.Site.Title
	if meta.Title != "" {
		pageTitle = meta.Title
	} else if len(toc) > 0 {
		pageTitle = toc[0].Text
	} else if page.Title != "" {
		pageTitle = page.Title
	}
	pageDescription := meta.Description
	openGraphTitle := fmt.Sprintf("%s - %s", g.Settings.Site.Title, pageTitle)
	openGraphDescription := pageDescription
	if openGraphDescription == "" {
		openGraphDescription = g.Settings.Site.Tagline
	}
	openGraphImage := absoluteURL(g.Settings.Site.BaseURL, g.Settings.Site.Logo)

	menu := buildMenu(g.Settings.Menu, page.RelPath, g.Language, g.Settings.Site.Language)
	assetBaseRel := "/assets"

	result, err := RenderTemplate(PageData{
		SiteTitle:   g.Settings.Site.Title,
		Tagline:     g.Settings.Site.Tagline,
		Logo:        g.Settings.Site.Logo,
		AccentColor: g.Settings.Site.AccentColor,
		FontFamily:  g.Settings.Site.FontFamily,
		FontURL:     g.Settings.Site.FontURL,
		AssetBase:   assetBaseRel,
		PageTitle:   pageTitle,
		PageDesc:    pageDescription,
		Lang:        g.Locale.Lang,
		SearchLabel: g.Locale.SearchPlaceholder,
		TocTitle:    g.Locale.TocTitle,
		TocEmpty:    g.Locale.TocEmpty,
		ThemeLabel:  g.Locale.ThemeToggleLabel,
		CurrentLangLabel: strings.ToUpper(g.Language),
		LangUnsupported: g.Locale.LangUnsupported,
		SearchIndex: g.searchIndexPath(),
		OpenGraphTitle: openGraphTitle,
		OpenGraphDescription: openGraphDescription,
		OpenGraphImage: openGraphImage,
		LanguageLinks: g.languageLinks(page.RelPath),
		ShowLangToggle: len(g.Settings.Site.Languages) > 1,
		PageClass:   "",
		Content:     template.HTML(htmlContent),
		TOC:         toc,
		Menu:        menu,
		HeaderLinks: toHeaderLinks(g.Settings.Header.Links),
	})
	if err != nil {
		return err
	}

	outPath := outputPathFor(page.RelPath, outputDir, g.Settings.Menu, g.Language, g.Settings.Site.Language)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("mkdir page dir: %w", err)
	}

	if err := os.WriteFile(outPath, []byte(result), 0o644); err != nil {
		return fmt.Errorf("write page: %w", err)
	}
	return nil
}

func (g *Generator) build404(outputDir, assetBase string) error {
	homeURL := "/"
	if g.Language != g.Settings.Site.Language {
		homeURL = "/" + g.Language + "/"
	}
	content := fmt.Sprintf(`<div class="qd-404"><div class="qd-404-card"><svg class="qd-404-graphic" viewBox="0 0 400 200" aria-hidden="true"><text x="50%%" y="55%%" text-anchor="middle" dominant-baseline="middle" fill="currentColor" font-family="inherit" font-weight="700" font-size="120">404</text><rect x="150" y="165" width="100" height="8" rx="4" fill="var(--md-primary)"/></svg><h1>%s</h1><a class="qd-404-button" href="%s">%s</a></div></div>`, g.Locale.NotFoundDesc, homeURL, g.Locale.BackHome)
	menu := buildMenu(g.Settings.Menu, "404.md", g.Language, g.Settings.Site.Language)
	openGraphTitle := fmt.Sprintf("%s - %s", g.Settings.Site.Title, g.Locale.NotFoundTitle)
	openGraphDescription := g.Locale.NotFoundDesc
	if openGraphDescription == "" {
		openGraphDescription = g.Settings.Site.Tagline
	}
	openGraphImage := absoluteURL(g.Settings.Site.BaseURL, g.Settings.Site.Logo)
	result, err := RenderTemplate(PageData{
		SiteTitle:   g.Settings.Site.Title,
		Tagline:     g.Settings.Site.Tagline,
		Logo:        g.Settings.Site.Logo,
		AccentColor: g.Settings.Site.AccentColor,
		FontFamily:  g.Settings.Site.FontFamily,
		FontURL:     g.Settings.Site.FontURL,
		AssetBase:   "/assets",
		PageTitle:   g.Locale.NotFoundTitle,
		PageDesc:    g.Locale.NotFoundDesc,
		Lang:        g.Locale.Lang,
		SearchLabel: g.Locale.SearchPlaceholder,
		TocTitle:    g.Locale.TocTitle,
		TocEmpty:    g.Locale.TocEmpty,
		ThemeLabel:  g.Locale.ThemeToggleLabel,
		CurrentLangLabel: strings.ToUpper(g.Language),
		LangUnsupported: g.Locale.LangUnsupported,
		SearchIndex: g.searchIndexPath(),
		OpenGraphTitle: openGraphTitle,
		OpenGraphDescription: openGraphDescription,
		OpenGraphImage: openGraphImage,
		LanguageLinks: g.languageLinks("404.md"),
		ShowLangToggle: len(g.Settings.Site.Languages) > 1,
		PageClass:   "page-404",
		Content:     template.HTML(content),
		Menu:        menu,
		HeaderLinks: toHeaderLinks(g.Settings.Header.Links),
	})
	if err != nil {
		return err
	}
	outPath := filepath.Join(outputDir, "404.html")
	return os.WriteFile(outPath, []byte(result), 0o644)
}

func (g *Generator) writeSitemap(outputDir string, pages []pageInfo, urlMap map[string]string) error {
	var urls []string
	for _, page := range pages {
		rel := filepath.ToSlash(page.RelPath)
		if rel == "404.md" {
			continue
		}
		url := urlMap[rel]
		if url == "" {
			url = cleanURL(rel, g.Language, g.Settings.Site.Language)
		}
		if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
			continue
		}
		urls = append(urls, strings.TrimSuffix(g.Settings.Site.BaseURL, "/")+url)
	}
	sitemap := buildSitemap(urls)
	return os.WriteFile(filepath.Join(outputDir, "sitemap.xml"), []byte(sitemap), 0o644)
}

func (g *Generator) writeSearchIndex(outputDir string, pages []pageInfo, urlMap map[string]string) error {
	type entry struct {
		Title string `json:"title"`
		URL   string `json:"url"`
		Text  string `json:"text"`
	}
	var entries []entry
	for _, page := range pages {
		rel := filepath.ToSlash(page.RelPath)
		if rel == "404.md" {
			continue
		}
		data, err := os.ReadFile(page.SourcePath)
		if err != nil {
			return err
		}
		meta, content := parseFrontmatter(string(data))
		title := meta.Title
		if title == "" {
			title = extractTitleFromContent(content, rel)
		}
		text := extractSearchText(content)
		if text == "" {
			continue
		}
		url := urlMap[rel]
		if url == "" {
			url = cleanURL(rel, g.Language, g.Settings.Site.Language)
		}
		entries = append(entries, entry{Title: title, URL: url, Text: text})
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	fileName := "search.json"
	if g.Language != g.Settings.Site.Language {
		fileName = "search." + g.Language + ".json"
	}
	return os.WriteFile(filepath.Join(g.Settings.Paths.Output, "assets", fileName), data, 0o644)
}

func (g *Generator) defaultContentDir() string {
	langDir := filepath.Join(g.Settings.Paths.Content, g.Settings.Site.Language)
	if _, err := os.Stat(langDir); err == nil {
		return langDir
	}
	return g.Settings.Paths.Content
}

func (g *Generator) languageContentDir(defaultDir string) string {
	langDir := filepath.Join(g.Settings.Paths.Content, g.Language)
	if _, err := os.Stat(langDir); err == nil {
		return langDir
	}
	return defaultDir
}

func (g *Generator) languageOutputDir() string {
	if g.Language == g.Settings.Site.Language {
		return g.Settings.Paths.Output
	}
	return filepath.Join(g.Settings.Paths.Output, g.Language)
}

func (g *Generator) searchIndexPath() string {
	if g.Language == g.Settings.Site.Language {
		return "/assets/search.json"
	}
	return "/assets/search." + g.Language + ".json"
}

func (g *Generator) languageLinks(currentRel string) []LanguageLink {
	langs := g.Settings.Site.Languages
	if len(langs) == 0 {
		langs = []string{g.Settings.Site.Language}
	}
	rel := filepath.ToSlash(currentRel)
	menuURL := findURLForFile(g.Settings.Menu, rel)
	if strings.HasPrefix(menuURL, "http://") || strings.HasPrefix(menuURL, "https://") {
		menuURL = ""
	}
	var links []LanguageLink
	for _, lang := range langs {
		pageExists := g.pageExistsInLang(currentRel, lang)
		supported := pageExists
		if filepath.ToSlash(currentRel) == "404.md" {
			supported = true
		}
		url := cleanURL(rel, lang, g.Settings.Site.Language)
		if menuURL != "" {
			url = localizeURL(menuURL, lang, g.Settings.Site.Language)
		} else if !pageExists {
			url = localizeURL("/", lang, g.Settings.Site.Language)
		}
		links = append(links, LanguageLink{
			Lang:      lang,
			Label:     strings.ToUpper(lang),
			URL:       url,
			Supported: supported,
			Active:    g.Language == lang,
		})
	}
	return links
}

func (g *Generator) pageExistsInLang(rel string, lang string) bool {
	contentDir := filepath.Join(g.Settings.Paths.Content, lang)
	if _, err := os.Stat(contentDir); err == nil {
		if _, err := os.Stat(filepath.Join(contentDir, rel)); err == nil {
			return true
		}
	}
	defaultDir := g.defaultContentDir()
	_, err := os.Stat(filepath.Join(defaultDir, rel))
	return err == nil
}

// configContainsLang removed; language list is user-defined.

func (g *Generator) writeEmbeddedAssets(assetDir string) error {
	entries, err := embeddedFS.ReadDir("assets")
	if err != nil {
		return fmt.Errorf("read embedded assets: %w", err)
	}

	for _, entry := range entries {
		data, err := embeddedFS.ReadFile(path.Join("assets", entry.Name()))
		if err != nil {
			return fmt.Errorf("read embedded asset: %w", err)
		}
		outName := entry.Name()
		switch entry.Name() {
		case "style.css":
			outName = "qdocs.css"
		case "app.js":
			outName = "qdocs.js"
		}
		outPath := filepath.Join(assetDir, outName)
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return fmt.Errorf("write embedded asset: %w", err)
		}
	}
	return nil
}

func absoluteURL(base string, url string) string {
	if url == "" {
		return ""
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	if base == "" {
		return url
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(url, "/")
}

func (g *Generator) copyAssets(_ string, outputDir string) error {
	assetsDir := g.Settings.Paths.Assets
	_, err := os.Stat(assetsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat assets: %w", err)
	}

	return copyDir(assetsDir, filepath.Join(outputDir, "assets"))
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		outPath := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(outPath, 0o755)
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer out.Close()
		if _, err := io.Copy(out, in); err != nil {
			return err
		}
		return nil
	})
}

func buildMenu(items []config.MenuItem, currentRel string, lang string, defaultLang string) []MenuSection {
	var sections []MenuSection
	for _, item := range items {
		section := MenuSection{Title: resolveMenuTitle(item, lang, defaultLang)}
		if item.File != "" || item.URL != "" {
			section.Items = append(section.Items, toMenuLink(item, currentRel, lang, defaultLang))
		}
		for _, child := range item.Children {
			section.Items = append(section.Items, toMenuLink(child, currentRel, lang, defaultLang))
		}
		if len(section.Items) == 0 {
			continue
		}
		sections = append(sections, section)
	}
	return sections
}

func toMenuLink(item config.MenuItem, currentRel string, lang string, defaultLang string) MenuLink {
	url := item.URL
	if url == "" {
		rel := filepath.ToSlash(item.File)
		url = cleanURL(rel, lang, defaultLang)
	} else {
		url = localizeURL(url, lang, defaultLang)
	}
	current := filepath.ToSlash(currentRel)
	active := false
	if item.File != "" {
		active = cleanURL(current, lang, defaultLang) == cleanURL(filepath.ToSlash(item.File), lang, defaultLang)
	}
	return MenuLink{
		Title:  resolveMenuTitle(item, lang, defaultLang),
		URL:    url,
		Active: active,
	}
}

func resolveMenuTitle(item config.MenuItem, lang string, defaultLang string) string {
	if len(item.Titles) > 0 {
		if title := item.Titles[lang]; title != "" {
			return title
		}
		if title := item.Titles[defaultLang]; title != "" {
			return title
		}
		for _, title := range item.Titles {
			if title != "" {
				return title
			}
		}
	}
	return item.Title
}

func cleanURL(relPath string, lang string, defaultLang string) string {
	rel := strings.TrimSuffix(relPath, filepath.Ext(relPath))
	if rel == "index" {
		return localizeURL("/", lang, defaultLang)
	}
	if strings.HasSuffix(rel, "/index") {
		return localizeURL("/"+strings.TrimSuffix(rel, "/index")+"/", lang, defaultLang)
	}
	return localizeURL("/"+rel+"/", lang, defaultLang)
}

func outputPathFor(relPath, outDir string, menu []config.MenuItem, lang string, defaultLang string) string {
	rel := filepath.ToSlash(relPath)
	if rel == "404.md" {
		return filepath.Join(outDir, "404.html")
	}
	if url := findURLForFile(menu, rel); url != "" {
		if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
			return OutputPath(outDir, relPath)
		}
		return outputPathFromURL(outDir, url, lang, defaultLang)
	}
	return OutputPath(outDir, relPath)
}

func findURLForFile(items []config.MenuItem, rel string) string {
	for _, item := range items {
		if filepath.ToSlash(item.File) == rel && item.URL != "" {
			return item.URL
		}
		if len(item.Children) > 0 {
			if url := findURLForFile(item.Children, rel); url != "" {
				return url
			}
		}
	}
	return ""
}

func outputPathFromURL(outDir, urlPath string, lang string, defaultLang string) string {
	urlPath = strings.TrimSpace(ensureTrailingSlash(urlPath))
	if strings.HasPrefix(urlPath, "http://") || strings.HasPrefix(urlPath, "https://") {
		return filepath.Join(outDir, "index.html")
	}
	if lang != "" && lang != defaultLang {
		prefix := "/" + lang + "/"
		if strings.HasPrefix(urlPath, prefix) {
			urlPath = "/" + strings.TrimPrefix(urlPath, prefix)
		}
	}
	if urlPath == "" || urlPath == "/" {
		return filepath.Join(outDir, "index.html")
	}
	urlPath = strings.TrimPrefix(urlPath, "/")
	urlPath = strings.TrimSuffix(urlPath, "/")
	return filepath.Join(outDir, filepath.FromSlash(urlPath), "index.html")
}

func buildURLMap(items []config.MenuItem, out map[string]string, lang string, defaultLang string) {
	for _, item := range items {
		if item.File != "" && item.URL != "" {
			out[filepath.ToSlash(item.File)] = localizeURL(item.URL, lang, defaultLang)
		}
		for _, child := range item.Children {
			buildURLMap([]config.MenuItem{child}, out, lang, defaultLang)
		}
	}
}

func ensureTrailingSlash(url string) string {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	if !strings.HasPrefix(url, "/") {
		url = "/" + url
	}
	if !strings.HasSuffix(url, "/") {
		url += "/"
	}
	return url
}

func localizeURL(url string, lang string, defaultLang string) string {
	url = ensureTrailingSlash(url)
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	if lang == "" || lang == defaultLang {
		return url
	}
	if url == "/" {
		return "/" + lang + "/"
	}
	return "/" + lang + strings.TrimSuffix(url, "/") + "/"
}

func buildSitemap(urls []string) string {
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	out.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, url := range urls {
		out.WriteString("  <url><loc>")
		out.WriteString(url)
		out.WriteString("</loc></url>\n")
	}
	out.WriteString(`</urlset>`)
	return out.String()
}

func toHeaderLinks(items []config.HeaderLink) []HeaderLink {
	links := make([]HeaderLink, 0, len(items))
	for _, item := range items {
		links = append(links, HeaderLink{
			Label: item.Label,
			URL:   item.URL,
			Icon:  item.Icon,
		})
	}
	return links
}
