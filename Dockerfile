# syntax=docker/dockerfile:1

# Same Go version as .github/workflows/api-checks.yml.
FROM golang:1.27.5-alpine3.24 AS modules
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

# Development (compose.yaml): rebuilds and restarts the API when a file
# changes. The source is mounted over /src; the copy here only fills the Go
# build cache, so the first start is quick.
FROM modules AS dev
RUN go install github.com/air-verse/air@v1.68.0
COPY . .
RUN go build -o /dev/null .
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8080
EXPOSE 8080
CMD ["air", "-c", ".air.server.toml", "--build.poll", "true"]

FROM modules AS build
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags '-s -w' -o /out/api .

# Release image (the default target): one binary, no Go toolchain, not root.
FROM alpine:3.24 AS release
RUN addgroup -S -g 10001 fixme && adduser -S -u 10001 -G fixme -h /srv/api fixme
WORKDIR /srv/api
COPY --from=build /out/api ./api
COPY --from=build --chown=fixme:fixme /src/storage ./storage
USER 10001:10001
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --start-interval=1s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${SERVER_PORT}/v1/health" || exit 1
ENTRYPOINT ["./api"]
CMD ["serve"]
