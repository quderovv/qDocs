---
title: Языки
description: Как добавить свои языки и настроить навигацию.
---

# Языки

qDocs поддерживает несколько языков через папки и список `languages`.

## Шаг 1. Добавьте язык в settings.json

```json
"site": {
  "language": "ru",
  "languages": ["ru", "en", "de"]
}
```

`language` — язык по умолчанию.

## Шаг 2. Создайте папку контента

```
contents/de/
  index.md
  guides/
```

## Шаг 3. Настройте заголовки меню

Для многоязычного меню используйте `titles`:

```json
{
  "titles": { "ru": "Обзор", "en": "Overview", "de": "Ubersicht" },
  "children": [
    { "titles": { "ru": "Введение", "en": "Introduction", "de": "Einleitung" }, "file": "index.md", "url": "/" }
  ]
}
```

## Шаг 4. Переведите страницы

Создайте соответствующие файлы в `contents/<lang>/` и наполните их переводом.
