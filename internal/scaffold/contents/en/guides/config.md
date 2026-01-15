---
title: settings.json
description: Full configuration reference and examples.
---

# settings.json

## Minimal example

```json
{
  "site": {
    "title": "qDocs",
    "tagline": "Static documentation generator",
    "logo": "/assets/logo.svg",
    "accentColor": "#945bba",
    "fontFamily": "Roboto",
    "baseUrl": "http://localhost:8080",
    "language": "en",
    "languages": ["en", "ru"]
  },
  "paths": {
    "content": "contents",
    "output": "public",
    "assets": "assets"
  },
  "menu": [
    {
      "titles": { "ru": "Обзор", "en": "Overview" },
      "children": [
        { "titles": { "ru": "Введение", "en": "Introduction" }, "file": "index.md", "url": "/" }
      ]
    }
  ],
  "header": {
    "links": [
      { "label": "GitHub", "url": "https://github.com", "icon": "github" }
    ]
  },
  "server": { "host": "127.0.0.1", "port": 8080 }
}
```

## site

- `title` — site title.
- `tagline` — header subtitle.
- `logo` — logo path (from `assets/`).
- `accentColor` — accent color.
- `fontFamily` — font family.
- `fontURL` — font URL (if you want a custom font).
- `baseUrl` — base URL for `sitemap.xml`.
- `language` — default language.
- `languages` — enabled languages list.

## paths

- `content` — source articles directory (for example, `contents/en`).
- `output` — build output directory.
- `assets` — assets directory.

## menu

Navigation is defined manually. For each item:

- `title` — label (single language).
- `titles` — labels per language.
- `file` — markdown path.
- `url` — custom URL (independent of file name).
- `children` — child items.

## header.links

Header links:

- `label` — label.
- `url` — target URL.
- `icon` — `discord`, `github`, `telegram` or default icon.

## server

- `host` — dev server bind address (default `127.0.0.1`).
- `port` — dev server port.

## Validation

The build validates required fields and menu file presence.
