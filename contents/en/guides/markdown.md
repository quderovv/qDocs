---
title: Markdown and Directives
description: Supported Markdown syntax and extensions.
---

# Markdown and Directives

## Frontmatter

```yaml
---
title: Page title
description: Short description for meta.
---
```

If `description` is missing, the first text paragraph is used.

## Basic Markdown

Lists, links, tables, and code blocks are supported.

## Directives

### Dropdown

```md
:::dropdown[Title]
Content.
:::
```

### Tabs

```md
:::tabs
---[CLI]
Tab text.
---[Site]
Tab text.
:::
```

### Warning / Info / Tip / Danger / Note

```md
:::warning
Important message.
:::

:::info
Information.
:::

:::tip
Tip.
:::

:::danger
Risk description.
:::

:::note
Note.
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
:::button(Go to the guide, link="/guides/markdown", align=center)
```

Standard Markdown also works:

```md
![Logo](/assets/logo.svg)
```
