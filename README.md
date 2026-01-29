# qDocs

![qDocs logo](assets/logo.svg)

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](#license)
[![Status](https://img.shields.io/badge/Status-Active-2ea44f)](#)

Version: 1.1.0

Single-binary static documentation generator.

qDocs generates a static documentation site from Markdown. It focuses on predictable builds, speed, and explicit control over structure.

> Important  
> qDocs is a generator with a local preview server.  
> The preview server is intended for development only.

---

## English

### What it is (and is not)

qDocs builds a static site from Markdown and ships with a local preview server for development.

It is not:
- a hosting platform
- a SaaS service
- a production application server

### Key features

- Clean URLs and explicit routes
- Frontmatter (title/description) and meta tags
- Markdown directives for structured content (tabs, callouts, dropdowns, code, images)
- Automatic `sitemap.xml` and `404.html`
- Content search index
- Config validation and `qdocs init`
- Interactive TUI (build/preview/logs)

### Quick start

```bash
qdocs init
qdocs
```

### Build only

```bash
qdocs build -config settings.json
```

### Local preview server

```bash
qdocs-server -config settings.json
```

Defaults to `127.0.0.1` and is intended for dev-preview only.

### TUI keys

- `b` build
- `s` start preview server
- `r` restart server
- `R` rebuild + restart
- `c` clear output
- `l` clear logs
- `q` quit

### Project structure

```text
project/
  assets/
  contents/
    en/
    ru/
  public/
  settings.json
```

- `contents/` — Markdown articles
- `assets/` — images, logos, static files
- `public/` — build output (safe to delete and rebuild)
- `settings.json` — site settings and navigation

### Config

Generate a config from `contents/`:

```bash
qdocs init
```

Minimal `settings.json` example:

```json
{
  "site": {
    "title": "qDocs",
    "tagline": "Static documentation generator",
    "logo": "/assets/logo.svg",
    "accentColor": "#945bba",
    "fontFamily": "Roboto",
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
      "titles": { "en": "Overview", "ru": "Обзор" },
      "children": [
        { "titles": { "en": "Introduction", "ru": "Введение" }, "file": "index.md", "url": "/" }
      ]
    }
  ],
  "server": {
    "host": "127.0.0.1",
    "port": 8080
  }
}
```

> The `server` section affects local preview only.  
> It has no effect on production hosting.

### Frontmatter example

```yaml
---
title: Design Overview
description: Visual inventory of available UI elements.
---
```
 
---

## Русский

### Что это такое (и что это не такое)

qDocs собирает статический сайт из Markdown и включает локальный сервер предпросмотра для разработки.

Это не:
- хостинг-платформа
- SaaS-сервис
- сервер приложений для продакшена

### Ключевые возможности

- Чистые URL и явные маршруты
- Frontmatter (title/description) и мета-теги
- Markdown-директивы для структурирования контента (tabs, callouts, dropdowns, code, images)
- Автогенерация `sitemap.xml` и `404.html`
- Поиск по содержимому
- Валидация конфига и `qdocs init`
- Интерактивный TUI (сборка/предпросмотр/логи)

### Быстрый старт:

```bash
qdocs init
qdocs
```

### Только сборка:

```bash
qdocs build -config settings.json
```

### Локальный сервер предпросмотра:

```bash
qdocs-server -config settings.json
```

По умолчанию биндинг `127.0.0.1`. Сервер предназначен только для dev-preview.

### Горячие клавиши TUI

- `b` build
- `s` start preview server
- `r` restart server
- `R` rebuild + restart
- `c` clear output
- `l` clear logs
- `q` quit

### Структура проекта

```text
project/
  assets/
  contents/
    ru/
    en/
  public/
  settings.json
```

- `contents/` — Markdown-статьи
- `assets/` — изображения, логотипы, статические файлы
- `public/` — папка сборки (можно удалить и пересобрать)
- `settings.json` — настройки сайта и меню

### Конфиг

Сгенерировать `settings.json` из `contents/`:

```bash
qdocs init
```

Минимальный пример `settings.json`:

```json
{
  "site": {
    "title": "qDocs",
    "tagline": "Статический генератор документации",
    "logo": "/assets/logo.svg",
    "accentColor": "#945bba",
    "fontFamily": "Roboto",
    "language": "ru",
    "languages": ["ru", "en"]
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
  "server": {
    "host": "127.0.0.1",
    "port": 8080
  }
}
```

> Секция `server` влияет только на локальный предпросмотр.  
> На продакшен-хостинг она не влияет.

### Пример Frontmatter

```yaml
---
title: Design Overview
description: Визуальная проверка доступных элементов.
---
```

---

## License

MIT
