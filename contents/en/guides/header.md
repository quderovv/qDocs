---
title: Header and Branding
description: Change site title, tagline, and logo.
---

# Header and Branding

Everything is configured in `settings.json` under the `site` block.

## Site title

```json
"site": {
  "title": "My Project"
}
```

## Tagline

```json
"site": {
  "tagline": "Short description"
}
```

## Logo

1. Put the file into `assets/` (for example, `assets/logo.svg`).
2. Update the path:

```json
"site": {
  "logo": "/assets/logo.svg"
}
```

## Colors and fonts

```json
"site": {
  "accentColor": "#0e6cfa",
  "fontFamily": "Inter",
  "fontURL": "https://fonts.googleapis.com/css2?family=Inter:wght@400;600&display=swap"
}
```
