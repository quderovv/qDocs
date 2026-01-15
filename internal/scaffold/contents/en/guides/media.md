---
title: Images and Media
description: Add images and use them in Markdown.
---

# Images and Media

## Step 1. Put the file into assets

Example: `assets/hero.png`.

## Step 2. Reference it in Markdown

### Standard Markdown

```md
![Alt text](/assets/hero.png)
```

### image directive

```md
:::image(/assets/hero.png, width=420px)
```

## Tips

- Use absolute paths from the site root: `/assets/...`.
- SVGs work best if stored in `assets/` and linked directly.
