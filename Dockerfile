# 构建阶段
FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
ARG GOPROXY=https://proxy.golang.org,direct

WORKDIR /src
ENV GOPROXY=${GOPROXY}
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
    -ldflags "-s -w -X go-homepage/internal/server.Version=${VERSION}" \
    -o /out/go-homepage .

# 运行阶段
FROM alpine:3.20

ARG VERSION=dev
LABEL org.opencontainers.image.title="go-homepage" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/Heartestrella/mypage"

RUN apk add --no-cache ca-certificates tzdata python3 && \
    adduser -D -u 10001 app

WORKDIR /app
COPY --from=builder /out/go-homepage /app/go-homepage
COPY --from=builder /src/plugins /app/plugins
RUN mkdir -p /app/data && chmod +x /app/plugins/*.py 2>/dev/null || true
RUN chown -R app:app /app

USER app
VOLUME ["/app/data"]
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:8080/api/health >/dev/null || exit 1

ENTRYPOINT ["/app/go-homepage"]
CMD ["-addr", ":8080", "-config", "/app/config.yaml", "-data", "/app/data", "-plugins", "/app/plugins"]
