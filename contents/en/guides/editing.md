---
title: Editing and Navigation
description: What to edit and where to manage the site structure.
---

# Editing and Navigation

## What you usually edit

- Page text — files in `contents/<lang>/`.
- Menu and order — `settings.json`.
- Logo and images — `assets/`.
- Site title and tagline — `site` block in `settings.json`.

## Menu

Navigation is defined manually. Example section with items:

```json
{
  "titles": { "ru": "Контент", "en": "Content" },
  "children": [
    { "titles": { "ru": "Введение", "en": "Introduction" }, "file": "index.md", "url": "/" },
    { "titles": { "ru": "Установка", "en": "Getting Started" }, "file": "getting-started.md" }
  ]
}
```

## Renaming a file

If you rename a file in `contents/`, update the `file` field in the menu.

## Pages without menu

You can keep pages out of the navigation. They will still be built, but not listed.
