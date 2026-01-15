---
title: Creating Pages
description: Add new pages and connect them to navigation.
---

# Creating Pages

## Step 1. Create a Markdown file

Example: `contents/en/guides/first-page.md`:

```md
---
title: First Page
description: Short description for search and meta.
---

# First Page

Your content...
```

## Step 2. Add the page to the menu

Open `settings.json` and add a `menu` item:

```json
{
  "titles": { "ru": "Первая страница", "en": "First Page" },
  "file": "guides/first-page.md"
}
```

## Step 3. Rebuild

```bash
qdocs build -config settings.json
```

## Custom URL

By default the URL follows the file path. You can override it:

```json
{
  "titles": { "ru": "Маршрут", "en": "Route" },
  "file": "guides/first-page.md",
  "url": "/my-page/"
}
```
