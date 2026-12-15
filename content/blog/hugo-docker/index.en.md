---
title: How my portfolio fits in an 8 MB image
date: 2026-12-14T12:00:00+01:00
description: My original portrait was bigger than the whole container is today. Here’s how Hugo, a small Go server, and Docker fit together.
tags: [Hugo, Docker, Go]
---

Straight out of the camera, my portrait measured 6,720 × 4,480 pixels and weighed about 13 MB. On my desktop, the photo takes up just under 440 pixels of the home page. A browser would have downloaded more data for that one photo than the entire Docker image contains today.

## Resize the image at build time

The photo originally lived in `static/`. Hugo copies files from there into the finished site unchanged. I moved the original into `assets/images/` and let the template specify the size I want to serve.

~~~go-html-template
{{ with (resources.Get "images/portrait.jpg").Resize "1050x q85" }}
  <img src="{{ .RelPermalink }}" width="{{ .Width }}"
       height="{{ .Height }}" alt="Maximilian Klepsch">
{{ end }}
~~~

A width of 1,050 pixels leaves some headroom for high-resolution screens. The original stays in the repository in case I want to crop it differently later.

## What goes into the container

The Docker build has three stages. Hugo generates both language versions of the site in the first stage. Go compiles the file server in the second. The last stage starts with an empty filesystem and copies in just the two outputs.

~~~dockerfile
FROM scratch
COPY --from=server /server /server
COPY --from=site /src/public /public
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
~~~

I compile the Go server with `CGO_ENABLED=0` so it can run without external libraries. There’s no shell in the finished container either. To check whether the server started, I read the logs through Docker Compose.

## Publishing a post

For each new post, I add a Markdown file under `content/blog/`. The English and German versions share a directory. Once I’ve updated the repository on my home server, I run two commands.

~~~sh
docker compose up -d --build
docker compose logs website
~~~

When only the text changes, Docker can reuse the compiled Go server from its build cache. Hugo rebuilds the pages and RSS feed, and the post automatically appears on the home page.
