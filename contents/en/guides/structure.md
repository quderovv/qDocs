---
title: Project Structure
description: Where articles, assets, and config live.
---

# Project Structure

Typical layout:

```
project/
  assets/
    logo.svg
  contents/
    en/
      index.md
      guides/
    ru/
      index.md
  public/
  settings.json
```

## What goes where

- `contents/` — source articles. Each language has its own folder (`contents/en`, `contents/ru`).
- `assets/` — images, logos, fonts, and any static files.
- `settings.json` — menu, site title, default language, paths.
- `public/` — build output. Safe to delete and rebuild.

## Tips

- Keep file names simple and ASCII.
- Create sections as subfolders inside `contents/<lang>/`.
- Navigation is configured manually in `settings.json`.
