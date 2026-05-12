# AGENTS.md — spur-web

## What this is
spur-web is the modular frontend for the Spur platform. Built with Go, chi, templ, htmx, Tailwind CSS (daisyUI), and Alpine.js.

## Architecture rules — do not violate

1. **No frontend frameworks.** No React, Vue, Svelte, Next.js. The UI is server-rendered templ + htmx for interactions + Alpine.js for client state only.

2. **Module isolation.** Each module lives in `modules/<name>/`. A module has:
   - `module.go` — calls `registry.Register()` in `init()`, defines chi routes
   - `*.templ` — templ components for pages and fragments
   - No cross-module imports. Modules never import from other modules.

3. **Shell is the layout.** `internal/shell/` owns the HTML document, sidebar, topbar. Modules render page content that gets wrapped by the shell layout on full page loads, or returned as fragments on htmx requests.

4. **htmx partial rendering pattern.** Every handler must check `HX-Request` header:
   - If htmx request → return just the templ fragment
   - If full page load → wrap fragment in `shell.Layout()` using `templ.WithChildren()`

5. **No npm at runtime.** Tailwind is a build-time tool. htmx and Alpine are vendored minified JS files in `static/js/`. No node_modules in production.

6. **API consumption.** Modules call Spur backend APIs (JSON over HTTP) internally. Module handlers fetch data from the backend API, then render templ templates with that data. htmx endpoints return HTML fragments, not JSON.

7. **Styling.** Use Tailwind utility classes and daisyUI components. No custom CSS files per module. Theme customization goes in `tailwind.config.js`.

## File structure
```
spur-web/
├── cmd/server/main.go        ← entry point, imports modules
├── internal/
│   ├── shell/                 ← layout, sidebar, topbar, common pages
│   ├── registry/              ← module registration system
│   └── middleware/            ← HTTP middleware
├── modules/<name>/            ← UI modules (one per backend module)
│   ├── module.go              ← init() + route registration
│   └── *.templ                ← pages and fragments
├── components/                ← shared web components (if any)
├── static/
│   ├── css/input.css          ← tailwind source
│   ├── js/                    ← vendored htmx, alpine
│   └── dist/                  ← built CSS (gitignored)
├── tailwind.config.js
├── Makefile
└── .air.toml                  ← hot reload config
```

## Commands
- `make setup` — install dev deps
- `make dev` — run with hot reload (air)
- `make run` — generate + build + run
- `make build` — produce binary at bin/spur-web
- `make templ` — regenerate templ files
- `make css` — rebuild tailwind

## Adding a new module
1. Create `modules/<name>/module.go` with `init()` calling `registry.Register()`
2. Create `modules/<name>/pages.templ` with page components
3. Add blank import `_ "github.com/ranakdinesh/spur-web/modules/<name>"` to `cmd/server/main.go`
4. Run `make dev`

## Port
Default: 8085 (set via PORT env var)
