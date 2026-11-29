VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X go-homepage/internal/server.Version=$(VERSION)

.PHONY: build run test vet fmt docker static dev

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o go-homepage .

run: build
	./go-homepage -addr :8080 -config config.yaml -data ./data -plugins ./plugins

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

docker:
	docker build -t go-homepage:$(VERSION) --build-arg VERSION=$(VERSION) .

# 纯静态版本地预览
static:
	python3 -m http.server 8080 --directory static

# Cloudflare Worker 本地模拟
dev:
	npm run dev
