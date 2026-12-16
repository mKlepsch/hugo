FROM docker.io/hugomods/hugo:0.147.9 AS site
WORKDIR /src
COPY hugo.toml ./
COPY layouts layouts
COPY assets assets
COPY static static
COPY data data
COPY i18n i18n
COPY content content
ARG SITE_URL=http://localhost:8080/
RUN hugo --gc --minify --baseURL "$SITE_URL"

FROM docker.io/library/golang:1-alpine AS server
WORKDIR /src
COPY server.go .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server server.go

FROM scratch
COPY --from=server /server /server
COPY --from=site /src/public /public
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD ["/server", "healthcheck"]
ENTRYPOINT ["/server"]
