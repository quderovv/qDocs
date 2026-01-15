---
title: Создание страниц
description: Как добавить новую страницу и подключить ее к меню.
---

# Создание страниц

## Шаг 1. Создайте Markdown‑файл

Например, `contents/ru/guides/first-page.md`:

```md
---
title: Первая страница
description: Описание страницы для поиска и meta.
---

# Первая страница

Текст статьи...
```

## Шаг 2. Добавьте страницу в меню

Откройте `settings.json` и добавьте пункт в `menu`:

```json
{
  "titles": { "ru": "Первая страница", "en": "First Page" },
  "file": "guides/first-page.md"
}
```

## Шаг 3. Пересоберите сайт

```bash
qdocs build -config settings.json
```

## Переопределение URL

По умолчанию URL строится из пути файла. Можно задать вручную:

```json
{
  "titles": { "ru": "Роут", "en": "Route" },
  "file": "guides/first-page.md",
  "url": "/my-page/"
}
```
