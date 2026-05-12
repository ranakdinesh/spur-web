.PHONY: dev build run test theme templ css css-watch clean setup

GO_BIN ?= $(shell go env GOPATH)/bin
TEMPL ?= $(GO_BIN)/templ
AIR ?= $(GO_BIN)/air
CLIENT_THEME ?=

# Dev: run templ generate + tailwind + server with hot reload
dev:
	@make theme
	@make templ
	@make css
	@$(AIR)

# Apply client theme package
theme:
	node scripts/apply-theme.mjs $(CLIENT_THEME)

# Generate templ files
templ:
	$(TEMPL) generate

# Build tailwind CSS
css:
	@make theme
	npx tailwindcss -i static/css/input.css -o static/dist/styles.css --minify

# Watch tailwind CSS for changes
css-watch:
	npx tailwindcss -i static/css/input.css -o static/dist/styles.css --watch

# Build binary
build:
	@make theme
	@make templ
	@make css
	go build -o bin/spur-web ./cmd/server

# Run without hot reload
run:
	@make theme
	@make templ
	@make css
	go run ./cmd/server

# Test Go source roots without walking node_modules
test:
	@make theme
	@make templ
	go test ./cmd/... ./internal/... ./modules/...

# Install dev dependencies
setup:
	go install github.com/a-h/templ/cmd/templ@latest
	go install github.com/air-verse/air@latest
	npm install -D tailwindcss daisyui
	@echo "Download htmx.min.js -> static/js/htmx.min.js"
	@echo "  curl -sL https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js -o static/js/htmx.min.js"
	@echo "Download alpine.min.js -> static/js/alpine.min.js"
	@echo "  curl -sL https://cdn.jsdelivr.net/npm/alpinejs@3.14.8/dist/cdn.min.js -o static/js/alpine.min.js"

# Clean generated files
clean:
	rm -rf bin/ static/dist/
	find . -name "*_templ.go" -delete
