---
title: Установка и запуск
description: Сборка, первый запуск и режимы работы qDocs.
---

# Установка и запуск

## Требования

- Go 1.22+ (для сборки из исходников)
- Папка с Markdown‑файлами (обычно `contents/`)

## Сборка бинарника

```bash
go build -o qdocs .
```

## Первый запуск

```bash
./qdocs build -config settings.json
```

При первом запуске qDocs создаст `assets/` и `contents/` из шаблонов, если их нет.

## TUI (интерактивный режим)

```bash
./qdocs
```

Горячие клавиши:
- `b` — build
- `s` — start server
- `r` — restart
- `R` — rebuild + restart
- `l` — clear logs
- `q` — quit

## Серверный режим (dev-preview)

```bash
./qdocs-server -config settings.json
```

## Генерация settings.json из структуры

```bash
./qdocs init
```

Команда читает структуру `contents/` и формирует `settings.json`.
