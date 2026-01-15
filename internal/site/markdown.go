package site

import (
	"bytes"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	rendererhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

type MarkdownRenderer struct {
	md     goldmark.Markdown
	locale Locale
}

type PageMeta struct {
	Title       string
	Description string
}

func NewMarkdownRenderer(locale Locale) *MarkdownRenderer {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(rendererhtml.WithUnsafe()),
	)

	return &MarkdownRenderer{md: md, locale: locale}
}

func (r *MarkdownRenderer) Render(input string) (string, []TOCItem, PageMeta, error) {
	return r.render(input, true)
}

func (r *MarkdownRenderer) render(input string, escape bool) (string, []TOCItem, PageMeta, error) {
	meta, content := parseFrontmatter(input)
	if meta.Description == "" {
		meta.Description = deriveDescription(content)
	}

	if escape {
		content = escapeHTMLTags(content)
	}

	processed, err := preprocessDirectives(content, r.renderFragment, r.locale)
	if err != nil {
		return "", nil, meta, err
	}

	source := []byte(processed)
	doc := r.md.Parser().Parse(text.NewReader(source))
	var toc []TOCItem
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		head, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}

		textContent := string(head.Text(source))
		id := slugify(textContent)
		head.SetAttributeString("id", []byte(id))
		toc = append(toc, TOCItem{
			ID:    id,
			Text:  textContent,
			Level: head.Level,
		})
		return ast.WalkContinue, nil
	})

	var buf bytes.Buffer
	if err := r.md.Renderer().Render(&buf, source, doc); err != nil {
		return "", nil, meta, fmt.Errorf("render markdown: %w", err)
	}

	return buf.String(), toc, meta, nil
}

func (r *MarkdownRenderer) renderFragment(input string) (string, error) {
	html, _, _, err := r.render(input, false)
	return html, err
}

var htmlTagPattern = regexp.MustCompile(`<\/?[A-Za-z][^>]*>`)

func escapeHTMLTags(input string) string {
	var out []string
	inCodeFence := false
	for _, line := range strings.Split(input, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inCodeFence = !inCodeFence
			out = append(out, line)
			continue
		}
		if inCodeFence {
			out = append(out, line)
			continue
		}
		parts := strings.Split(line, "`")
		for i, part := range parts {
			if i%2 == 0 {
				parts[i] = htmlTagPattern.ReplaceAllStringFunc(part, func(tag string) string {
					return html.EscapeString(tag)
				})
			}
		}
		out = append(out, strings.Join(parts, "`"))
	}
	return strings.Join(out, "\n")
}

func preprocessDirectives(input string, fragmentRenderer func(string) (string, error), locale Locale) (string, error) {
	lines := strings.Split(input, "\n")
	var out strings.Builder
	inCodeFence := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inCodeFence = !inCodeFence
			out.WriteString(line + "\n")
			continue
		}
		if inCodeFence {
			out.WriteString(line + "\n")
			continue
		}
		if !strings.HasPrefix(trim, ":::") {
			out.WriteString(line + "\n")
			continue
		}

		name, param := parseDirective(trim)
		if name == "" {
			out.WriteString(line + "\n")
			continue
		}

		if name == "image" {
			htmlBlock := renderImage(param)
			out.WriteString("\n" + htmlBlock + "\n")
			continue
		}
		if name == "button" {
			htmlBlock, ok := renderButton(param)
			if !ok {
				out.WriteString(line + "\n")
				continue
			}
			out.WriteString("\n" + htmlBlock + "\n")
			continue
		}

		var blockLines []string
		endIndex := -1
		depth := 1
		inBlockCode := false
		for j := i + 1; j < len(lines); j++ {
			end := strings.TrimSpace(lines[j])
			if strings.HasPrefix(end, "```") || strings.HasPrefix(end, "~~~") {
				inBlockCode = !inBlockCode
				blockLines = append(blockLines, lines[j])
				continue
			}
			if !inBlockCode && strings.HasPrefix(end, ":::") {
				nestedName, _ := parseDirective(end)
				if nestedName == "image" {
					blockLines = append(blockLines, lines[j])
					continue
				}
				if nestedName == "" {
					depth--
					if depth == 0 {
						endIndex = j
						break
					}
					blockLines = append(blockLines, lines[j])
					continue
				}
				depth++
				blockLines = append(blockLines, lines[j])
				continue
			}
			blockLines = append(blockLines, lines[j])
		}

		if endIndex == -1 {
			out.WriteString(line + "\n")
			continue
		}

		i = endIndex
		block := strings.Join(blockLines, "\n")

		var (
			htmlBlock string
			err       error
		)
		switch name {
		case "dropdown":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			if param == "" {
				param = "Подробнее"
			}
			htmlBlock = fmt.Sprintf(`<details class="qd-dropdown"><summary>%s</summary><div class="qd-dropdown-body">%s</div></details>`, html.EscapeString(param), contentHTML)
		case "warning":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			htmlBlock = fmt.Sprintf(`<div class="qd-callout qd-warning"><div class="qd-callout-title">⚠️ %s</div>%s</div>`, html.EscapeString(locale.CalloutWarning), contentHTML)
		case "info":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			htmlBlock = fmt.Sprintf(`<div class="qd-callout qd-info"><div class="qd-callout-title">ℹ️ %s</div>%s</div>`, html.EscapeString(locale.CalloutInfo), contentHTML)
		case "tip":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			htmlBlock = fmt.Sprintf(`<div class="qd-callout qd-tip"><div class="qd-callout-title">💡 %s</div>%s</div>`, html.EscapeString(locale.CalloutTip), contentHTML)
		case "danger":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			htmlBlock = fmt.Sprintf(`<div class="qd-callout qd-danger"><div class="qd-callout-title">⛔ %s</div>%s</div>`, html.EscapeString(locale.CalloutDanger), contentHTML)
		case "note":
			contentHTML, err := fragmentRenderer(block)
			if err != nil {
				return "", err
			}
			htmlBlock = fmt.Sprintf(`<div class="qd-callout qd-note"><div class="qd-callout-title">📝 %s</div>%s</div>`, html.EscapeString(locale.CalloutNote), contentHTML)
		case "code":
			htmlBlock = fmt.Sprintf(`<div class="qd-code"><button class="icon-button" data-copy aria-label="Copy"><span class="material-symbols-rounded" data-copy-icon>content_copy</span></button><pre><code>%s</code></pre></div>`, html.EscapeString(block))
		case "tabs":
			htmlBlock, err = renderTabs(block, fragmentRenderer)
			if err != nil {
				return "", err
			}
		default:
			out.WriteString(line + "\n")
			continue
		}
		out.WriteString("\n" + htmlBlock + "\n")
	}

	return out.String(), nil
}

func parseDirective(line string) (string, string) {
	trim := strings.TrimSpace(strings.TrimPrefix(line, ":::"))
	if trim == "" {
		return "", ""
	}

	name := trim
	param := ""
	for idx, ch := range trim {
		if ch == '[' || ch == '(' || ch == ' ' {
			name = strings.TrimSpace(trim[:idx])
			param = strings.TrimSpace(trim[idx:])
			break
		}
	}

	param = strings.TrimSpace(param)
	if strings.HasPrefix(param, "[") && strings.HasSuffix(param, "]") {
		param = strings.TrimSuffix(strings.TrimPrefix(param, "["), "]")
	}
	if strings.HasPrefix(param, "(") && strings.HasSuffix(param, ")") {
		param = strings.TrimSuffix(strings.TrimPrefix(param, "("), ")")
	}

	return name, strings.TrimSpace(param)
}

func renderImage(param string) string {
	parts := splitParams(param)
	if len(parts) == 0 {
		return ""
	}
	path := parts[0]
	attrs := map[string]string{}
	for _, part := range parts[1:] {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		attrs[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}

	style := ""
	className := "qd-image"
	if width, ok := attrs["width"]; ok {
		style += fmt.Sprintf("width:%s;", width)
	}
	if height, ok := attrs["height"]; ok {
		style += fmt.Sprintf("height:%s;", height)
	}
	if align, ok := attrs["align"]; ok {
		switch strings.ToLower(align) {
		case "left":
			className += " qd-image-left"
		case "center":
			className += " qd-image-center"
		case "right":
			className += " qd-image-right"
		}
	}
	if style != "" {
		style = fmt.Sprintf(` style="%s"`, style)
	}

	return fmt.Sprintf(`<img class="%s" src="%s"%s />`, className, html.EscapeString(path), style)
}

func renderButton(param string) (string, bool) {
	parts := splitParams(param)
	if len(parts) == 0 {
		return "", false
	}
	label := strings.TrimSpace(parts[0])
	if label == "" {
		return "", false
	}
	attrs := map[string]string{}
	for _, part := range parts[1:] {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(kv[0]))
		value := strings.TrimSpace(kv[1])
		attrs[key] = trimQuotes(value)
	}

	link := attrs["link"]
	if link == "" {
		return "", false
	}

	className := "qd-button"
	if align, ok := attrs["align"]; ok {
		switch strings.ToLower(align) {
		case "left":
			className += " qd-button-left"
		case "center":
			className += " qd-button-center"
		case "right":
			className += " qd-button-right"
		}
	}

	return fmt.Sprintf(`<a class="%s" href="%s" role="button">%s</a>`, className, html.EscapeString(link), html.EscapeString(label)), true
}

func renderTabs(content string, fragmentRenderer func(string) (string, error)) (string, error) {
	tabs := parseTabs(content)
	if len(tabs) == 0 {
		htmlContent, err := fragmentRenderer(content)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`<div class="qd-tabs" data-tabs><div class="qd-tab-list"><button class="qd-tab-button" data-tab-button>Tab</button></div><div class="qd-tab-panel" data-tab-panel>%s</div></div>`, htmlContent), nil
	}

	var list strings.Builder
	var panels strings.Builder
	for _, tab := range tabs {
		list.WriteString(fmt.Sprintf(`<button class="qd-tab-button" data-tab-button>%s</button>`, html.EscapeString(tab.Title)))
		htmlContent, err := fragmentRenderer(tab.Content)
		if err != nil {
			return "", err
		}
		panels.WriteString(fmt.Sprintf(`<div class="qd-tab-panel" data-tab-panel>%s</div>`, htmlContent))
	}

	return fmt.Sprintf(`<div class="qd-tabs" data-tabs><div class="qd-tab-list">%s</div>%s</div>`, list.String(), panels.String()), nil
}

type tabSection struct {
	Title   string
	Content string
}

func parseTabs(content string) []tabSection {
	lines := strings.Split(content, "\n")
	var sections []tabSection
	var current *tabSection

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "---[") && strings.HasSuffix(trim, "]") {
			title := strings.TrimSuffix(strings.TrimPrefix(trim, "---["), "]")
			section := tabSection{Title: title}
			sections = append(sections, section)
			current = &sections[len(sections)-1]
			continue
		}
		if current == nil {
			section := tabSection{Title: "Tab", Content: line}
			sections = append(sections, section)
			current = &sections[len(sections)-1]
			continue
		}
		if current.Content == "" {
			current.Content = line
		} else {
			current.Content += "\n" + line
		}
	}

	return sections
}

func splitParams(param string) []string {
	var parts []string
	for _, part := range strings.Split(param, ",") {
		trim := strings.TrimSpace(part)
		if trim != "" {
			parts = append(parts, trim)
		}
	}
	return parts
}

func trimQuotes(value string) string {
	if len(value) < 2 {
		return value
	}
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return strings.TrimSuffix(strings.TrimPrefix(value, "\""), "\"")
	}
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return strings.TrimSuffix(strings.TrimPrefix(value, "'"), "'")
	}
	return value
}

func slugify(input string) string {
	normalized := strings.ToLower(strings.TrimSpace(input))
	var out strings.Builder
	prevDash := false
	for _, r := range normalized {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash && out.Len() > 0 {
			out.WriteRune('-')
			prevDash = true
		}
	}
	return strings.Trim(out.String(), "-")
}

func parseFrontmatter(input string) (PageMeta, string) {
	lines := strings.Split(input, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return PageMeta{}, input
	}

	meta := PageMeta{}
	end := -1
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			end = i
			break
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		switch strings.ToLower(key) {
		case "title":
			meta.Title = value
		case "description":
			meta.Description = value
		}
	}
	if end == -1 {
		return meta, input
	}
	return meta, strings.Join(lines[end+1:], "\n")
}

func deriveDescription(input string) string {
	lines := strings.Split(input, "\n")
	inCode := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if trim == "" || strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, ":::") {
			continue
		}
		text := stripMarkdown(trim)
		if text != "" {
			return text
		}
	}
	return ""
}

func stripMarkdown(input string) string {
	out := input
	out = regexp.MustCompile(`\\[(.*?)\\]\\(.*?\\)`).ReplaceAllString(out, "$1")
	out = strings.ReplaceAll(out, "`", "")
	out = strings.ReplaceAll(out, "*", "")
	out = strings.ReplaceAll(out, "_", "")
	return strings.TrimSpace(out)
}

func extractSearchText(input string) string {
	lines := strings.Split(input, "\n")
	inCode := false
	var parts []string
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode || trim == "" || strings.HasPrefix(trim, ":::") {
			continue
		}
		if strings.HasPrefix(trim, "#") {
			trim = strings.TrimLeft(trim, "#")
		}
		parts = append(parts, stripMarkdown(trim))
	}
	text := strings.Join(parts, " ")
	text = strings.TrimSpace(text)
	return text
}

func extractTitleFromContent(content, rel string) string {
	lines := strings.Split(content, "\n")
	inCode := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if strings.HasPrefix(trim, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "# "))
		}
	}
	base := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	if base == "index" {
		return "Index"
	}
	return strings.Title(strings.ReplaceAll(base, "-", " "))
}
