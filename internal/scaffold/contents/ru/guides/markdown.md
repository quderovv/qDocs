---
title: Markdown и директивы
description: Поддерживаемый синтаксис Markdown и расширения.
---

# Markdown и директивы

## Frontmatter

```yaml
---
title: Название страницы
description: Короткое описание для meta.
---
```

Если `description` не задан, берется первый текстовый абзац.

## Базовый Markdown

Поддерживаются списки, ссылки, таблицы и кодовые блоки.

## Директивы

### Dropdown

```md
:::dropdown[Заголовок]
Текст внутри.
:::
```

### Tabs

```md
:::tabs
---[CLI]
Текст таба.
---[Site]
Текст таба.
:::
```

### Warning / Info / Tip / Danger / Note

```md
:::warning
Важное сообщение.
:::

:::info
Информация.
:::

:::tip
Совет.
:::

:::danger
Описание риска.
:::

:::note
Примечание.
:::
```

### Code

```md
:::code
qdocs build -config settings.json
:::
```

### Image

```md
:::image(/assets/logo.svg, width=160px)
```

### Button

```md
:::button(Перейти к гайду, link="/guides/markdown", align=center)
```

Обычный Markdown‑вариант тоже работает:

```md
![Логотип](/assets/logo.svg)
```
