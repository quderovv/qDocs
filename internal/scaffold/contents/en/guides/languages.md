---
title: Languages
description: Add your own languages and configure navigation.
---

# Languages

qDocs supports multiple languages via folders and the `languages` list.

## Step 1. Add the language to settings.json

```json
"site": {
  "language": "en",
  "languages": ["en", "ru", "de"]
}
```

`language` is the default language.

## Step 2. Create a content folder

```
contents/de/
  index.md
  guides/
```

## Step 3. Configure menu titles

For multi‑language navigation use `titles`:

```json
{
  "titles": { "ru": "Обзор", "en": "Overview", "de": "Ubersicht" },
  "children": [
    { "titles": { "ru": "Введение", "en": "Introduction", "de": "Einleitung" }, "file": "index.md", "url": "/" }
  ]
}
```

## Step 4. Translate pages

Create matching files under `contents/<lang>/` and add translations.
