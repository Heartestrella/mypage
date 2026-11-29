# 构建阶段
FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/go-homepage .

# 运行阶段
FROM alpine:3.20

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

ENTRYPOINT ["/app/go-homepage"]
CMD ["-addr", ":8080", "-config", "/app/config.yaml", "-data", "/app/data", "-plugins", "/app/plugins"]
