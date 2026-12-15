# Maximilian Klepsch — portfolio

Hugo renders the [portfolio](https://www.klepschmatics.com) as a static site. Docker builds the site and compiles a small Go file server in separate stages. The final image starts from scratch and contains just the server and Hugo's public directory. It runs as UID 65532 and listens on port 8080.

## Deploy

From a checkout with Docker Compose installed, run:

```sh
docker compose up -d --build
```

Open [localhost:8080](http://localhost:8080) or use your home server’s IP address. To change the host port, set `PORT=8081` in a local `.env` file. For a public domain, point your HTTPS reverse proxy to the published port. The site expects to be served at the domain root.

Set `SITE_URL=https://www.klepschmatics.com/` in `.env` before building for that domain. For a different host, use its full address including the trailing slash. This sets the absolute links in RSS and the sitemap. Compose defaults to localhost on the selected port.

Run the same Compose command after pulling changes. Stop the container with `docker compose down`.

The CV is accessible to anyone with the URL. Both languages include a `noindex` directive asking search engines to omit the pages from search results. To allow indexing, set `noindex = false` in `hugo.toml` and rebuild.

## Edit and preview

Run `hugo server` for live reload with Hugo 0.147.9. Hugo alone builds the site. No npm install or external asset service is required.

- Hugo generates English at `/` and German at `/de/`. The language links in the header work without JavaScript. With JavaScript enabled, they also keep the current URL fragment.
- Edit the timeline (newest entry first), skills and projects in `data/en/` and `data/de/`. Each timeline entry’s `description` is a list of paragraphs. Both languages use the original publication titles from `data/publications.json`.
- Edit navigation, introductory text, biography and page metadata in `i18n/en.toml` and `i18n/de.toml`. Both versions share `layouts/index.html`.
- Replace `assets/images/portrait.jpg` to change the portrait. Hugo resizes it for the web.
- The [shadcn/ui preset b5cRetZ6Q](https://ui.shadcn.com/create?preset=b5cRetZ6Q) was applied once during setup. Its light and dark colors and radius live in `assets/css/theme.css`. The layout uses plain CSS in `assets/css/main.css`, native HTML disclosures and a small script in `assets/js/site.js`.
- Noto Sans and Phosphor icons are served locally. Their licenses are in `static/fonts/noto-sans-LICENSE.txt` and `static/phosphor-LICENSE.txt`.

To run the production server outside Docker, build with `hugo --minify` and run `go run server.go` from the repository root with Go 1.22 or later. Stop the Compose container first if it already uses port 8080.

## Write a blog post

The blog is currently paused. To restore the blog, navigation, previews and RSS feeds in both languages, remove `excludeFiles = ['blog/**']` from `hugo.toml` and rebuild. The Markdown files remain in the repository.

Create `content/blog/my-post/index.en.md` or `content/blog/my-post/index.de.md`. Use both files in the same folder to enable the language switch on the article. Each file starts with metadata followed by Markdown:

```markdown
---
title: "My first post"
date: 2026-12-14
description: "A short preview for the home page and blog index."
tags: [Hugo, Docker]
draft: true
---

Write the article here.
```

Preview drafts with `hugo server -D`. Remove `draft: true` and rebuild to publish. The three newest posts in each language appear on its home page. The indexes at `/blog/` and `/de/blog/` each have an RSS feed at `index.xml`. Use fenced Markdown code blocks with a language identifier to highlight code.
