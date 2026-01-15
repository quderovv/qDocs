---
title: Introduction
description: Overview and the first steps with qDocs.
---

# Introduction

qDocs is a static documentation generator. It turns Markdown files into a ready‑to‑host website without a database or app server.

Version: 1.1.0

## Project layout

- `contents/` — your Markdown articles.
- `assets/` — images, logos, fonts, and other static files.
- `settings.json` — site settings and navigation.
- `public/` — build output (safe to delete and rebuild).

## Quick start

1. Check `settings.json` (title, language, menu).
2. Edit articles in `contents/en/`.
3. Build the site:

```bash
qdocs build -config settings.json
```

4. Open `public/index.html` or run the local server.

## Next steps

- Creating pages: `guides/pages.md`.
- What to edit and where: `guides/editing.md`.
- Adding images: `guides/media.md`.
- Changing header title: `guides/header.md`.
- Adding languages: `guides/languages.md`.
