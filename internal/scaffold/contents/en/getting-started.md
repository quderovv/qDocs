---
title: Installation and Run
description: Build, first run, and qDocs modes.
---

# Installation and Run

## Requirements

- Go 1.22+ (for building from source)
- A folder with Markdown files (usually `contents/`)

## Build the binary

```bash
go build -o qdocs .
```

## First run

```bash
./qdocs build -config settings.json
```

On first run qDocs creates `assets/` and `contents/` from templates if they are missing.

## TUI (interactive mode)

```bash
./qdocs
```

Hotkeys:
- `b` — build
- `s` — start server
- `r` — restart
- `R` — rebuild + restart
- `l` — clear logs
- `q` — quit

## Server mode (no TUI)

```bash
./qdocs-server -config settings.json
```

## Generate settings.json from content

```bash
./qdocs init
```

The command reads the `contents/` structure and generates `settings.json`.
