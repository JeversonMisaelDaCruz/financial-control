.PHONY: dev build run

build:
	mkdir -p bin
	cd web && npm ci && npm run build
	go build -o bin/financial-control ./cmd/financial-control

run: build
	./bin/financial-control

dev: build
	@go run ./cmd/financial-control -addr 127.0.0.1:8080 & backend_pid=$$!; \
	(cd web && exec npm run dev -- --port 3001) & frontend_pid=$$!; \
	trap 'kill -INT $$backend_pid $$frontend_pid 2>/dev/null || true' INT TERM; \
	wait $$backend_pid $$frontend_pid
