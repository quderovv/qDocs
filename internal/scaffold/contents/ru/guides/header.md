---
title: Шапка и бренд
description: Как изменить название сайта, подзаголовок и логотип.
---

# Шапка и бренд

Все изменения делаются в `settings.json` в блоке `site`.

## Название сайта

```json
"site": {
  "title": "Мой проект"
}
```

## Подзаголовок

```json
"site": {
  "tagline": "Краткое описание"
}
```

## Логотип

1. Положите файл в `assets/` (например, `assets/logo.svg`).
2. Обновите путь:

```json
"site": {
  "logo": "/assets/logo.svg"
}
```

## Цвет и шрифты

```json
"site": {
  "accentColor": "#0e6cfa",
  "fontFamily": "Inter",
  "fontURL": "https://fonts.googleapis.com/css2?family=Inter:wght@400;600&display=swap"
}
```
