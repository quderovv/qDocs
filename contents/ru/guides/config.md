---
title: settings.json
description: Полное описание конфигурации и примеры.
---

# settings.json

## Минимальный пример

```json
{
  "site": {
    "title": "qDocs",
    "tagline": "Статический генератор документации",
    "logo": "/assets/logo.svg",
    "accentColor": "#945bba",
    "fontFamily": "Roboto",
    "baseUrl": "http://localhost:8080",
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
  "header": {
    "links": [
      { "label": "GitHub", "url": "https://github.com", "icon": "github" }
    ]
  },
  "server": { "host": "127.0.0.1", "port": 8080 }
}
```

## site

- `title` — название сайта.
- `tagline` — подзаголовок в шапке.
- `logo` — путь к логотипу (из `assets/`).
- `accentColor` — акцентный цвет.
- `fontFamily` — семейство шрифтов.
- `fontURL` — URL шрифта (если хотите загрузить кастомный).
- `baseUrl` — базовый URL для `sitemap.xml`.
- `language` — язык по умолчанию.
- `languages` — список включенных языков.

## paths

- `content` — папка исходных статей (например, `contents/ru`).
- `output` — папка сборки.
- `assets` — папка ассетов.

## menu

Меню задается вручную. Для каждого пункта:

- `title` — подпись (если один язык).
- `titles` — подписи по языкам.
- `file` — путь к Markdown.
- `url` — пользовательский URL (не зависит от имени файла).
- `children` — дочерние пункты.

## header.links

Ссылки в шапке:

- `label` — подпись.
- `url` — адрес.
- `icon` — `discord`, `github`, `telegram` или иконка по умолчанию.

## server

- `host` — адрес для dev‑сервера (по умолчанию `127.0.0.1`).
- `port` — порт dev‑сервера.

## Валидация

При сборке проверяются обязательные поля и наличие файлов в `menu`.
