# spur-web — Agent Guidelines

## Agent Handoff Protocol (READ FIRST)

**Before starting ANY work:**
1. Read `STATUS.md` — it tracks what is done, in progress, blocked, and pending
2. Check the "Notes for Next Agent" section for immediate context
3. Check the "Decision Log" for architectural decisions you must respect

**After completing work:**
1. Update `STATUS.md` — move completed items to "Completed", update "In Progress", add new issues found
2. Update "Last Updated" with today's date, the agent name, and a one-line summary
3. Add any architectural decisions to the "Decision Log"
4. Add unresolved problems to "Known Issues"
5. Write "Notes for Next Agent" with context the next agent would need

**This protocol ensures continuity when switching between Junie, Antigravity, Claude Code, or any other agent.**

---

## Project Overview

spur-web is the modular frontend for the Spur platform — a composable Go backend where each module is an independent repo with pure Go + OpenAPI spec. This repo is the optional, theme-based admin UI that consumes those backend APIs.

**Owner:** Dinesh Ranak (@ranakdinesh) — 23+ years in tech, primary languages Go, Python, TypeScript, .NET.

## Tech Stack

- **Language:** Go 1.23+
- **Router:** chi/v5
- **Templating:** templ (server-rendered HTML)
- **Interactivity:** htmx 2.x (HTML-over-the-wire, no JSON endpoints for UI)
- **Client state:** Alpine.js 3.x (dropdowns, toggles, modals — UI state only)
- **Styling:** Tailwind CSS v3 + daisyUI v4
- **Dev tools:** air (hot reload), Make
- **Port:** 8085 (configurable via PORT env var)

## Enabled Technologies

Go, HTML, CSS, JavaScript (Alpine.js only), Tailwind CSS

## Architecture Rules

### Module System

Every UI module lives in `modules/<name>/` with exactly two concerns:

1. `module.go` — calls `registry.Register()` inside `init()`, defines chi routes via a `Mount` function
2. `*.templ` — page components and HTML fragments

Modules MUST NOT import from other modules. Each module is self-contained.

When a module is added:
- Its directory is created under `modules/<name>/`
- A blank import `_ "github.com/ranakdinesh/spur-web/modules/<name>"` is added to `cmd/server/main.go`
- The `init()` function registers the module — sidebar nav items appear automatically

### Registry Fields

```go
type WebModule struct {
    Name     string    // display name
    Group    string    // "core", "business", "general", "settings"
    BasePath string    // e.g. "/identity"
    Icon     string    // icon key matching internal/shell/icons.templ
    Order    int       // sort priority within group (lower = higher)
    NavItems []NavItem // sidebar entries
    Mount    func(r chi.Router) // route registration
}

type NavItem struct {
    Label    string
    Path     string
    Icon     string
    Badge    string    // optional, e.g. "3" or "new"
    Children []NavItem
}
```

### htmx Partial Rendering (CRITICAL PATTERN)

Every HTTP handler MUST check the `HX-Request` header to decide between fragment and full-page rendering:

```go
func handleSomething(w http.ResponseWriter, r *http.Request) {
    page := somePage()
    if r.Header.Get("HX-Request") == "true" {
        // htmx request: return only the fragment
        page.Render(r.Context(), w)
        return
    }
    // full page load: wrap in shell layout
    ctx := templ.WithChildren(r.Context(), page)
    shell.Layout("Page Title — Spur", registry.All()).Render(ctx, w)
}
```

Do NOT use `templ.Handler()` with `templ.WithChildren()` as an option — use the two-step pattern above.

### API Consumption

Module handlers call the Spur backend (default `http://localhost:9090`) over HTTP, parse the JSON response, and render templ templates with that data. The htmx endpoints always return HTML fragments, never JSON.

### Styling

- Use Tailwind utility classes and daisyUI component classes exclusively
- Use daisyUI semantic color tokens: `base-content`, `base-200`, `base-300`, `primary`, `secondary`, `success`, `warning`, `error`
- No custom CSS files per module — all styling is inline via Tailwind
- Theme support is via daisyUI's `data-theme` attribute on `<html>`

## File Structure

```
spur-web/
├── cmd/server/main.go           ← entry point, module blank imports
├── internal/
│   ├── shell/
│   │   ├── layout.templ         ← responsive sidebar, topbar, theme toggle
│   │   ├── pages.templ          ← dashboard home page
│   │   ├── icons.templ          ← 18 inline SVG icon components (Lucide-style)
│   │   └── helpers.go           ← template helper functions
│   ├── registry/registry.go     ← module registration, grouping, ordering
│   └── middleware/middleware.go  ← request logger, htmx header detection
├── modules/<name>/              ← one directory per UI module
│   ├── module.go                ← init() + Mount routes
│   └── *.templ                  ← pages and fragments
├── components/                  ← shared web components (future)
├── static/
│   ├── css/input.css            ← Tailwind source
│   ├── js/                      ← vendored htmx.min.js, alpine.min.js
│   └── dist/                    ← compiled CSS (gitignored)
├── tailwind.config.js
├── Makefile
└── .air.toml
```

## Build and Run Commands

```bash
make setup       # install templ, air, tailwind, daisyui
make dev         # hot reload via air (generates templ + CSS, then runs)
make run         # one-shot: generate + build + run
make build       # produce binary at bin/spur-web
make templ       # regenerate *_templ.go files
make css         # rebuild Tailwind CSS
make css-watch   # watch mode for Tailwind
```

## Testing

- Run `go vet ./...` before committing
- Run `go build ./...` to verify compilation
- After modifying any `.templ` file, run `templ generate` before building
- Test UI manually at `http://localhost:8085`

## Code Conventions

### Go

- Use standard Go formatting (`gofmt` / `goimports`)
- Error handling: return errors explicitly, no panics in handlers
- Handler functions should be unexported unless needed by other packages
- Use `http.HandlerFunc` return pattern for handler factories:
  ```go
  func handlePage(title string) http.HandlerFunc {
      return func(w http.ResponseWriter, r *http.Request) { ... }
  }
  ```

### templ

- Component names use PascalCase: `HomePage()`, `StatCard()`
- Fragment components (for htmx responses) are lowercase: `userRow()`, `settingsForm()`
- Always pass data as function parameters, not global state
- Use `templ.SafeURL()` for dynamic href values

### Naming

- Module directories: lowercase, singular (`identity`, `grc`, `messaging`)
- templ files: descriptive (`pages.templ`, `forms.templ`, `fragments.templ`)
- Route paths: lowercase, hyphenated (`/identity/user-roles`)
- Icon keys: lowercase, hyphenated, matching `icons.templ` switch cases

## Explicit Prohibitions

- Do NOT use React, Vue, Svelte, Next.js, or any SPA framework — this decision is final
- Do NOT create shared-type packages or module registries — modules import only stdlib and third-party packages
- Do NOT add npm dependencies to the runtime — Tailwind is build-time only, JS libraries are vendored as minified files in `static/js/`
- Do NOT create separate CSS files per module
- Do NOT use Tailwind v4 — pinned to v3 with daisyUI v4
- Do NOT suggest over-engineered abstractions — prefer direct, simple code
- Do NOT modify `internal/shell/` without explicit instruction — it is the shared foundation
- Do NOT use `templ.Handler()` with `templ.WithChildren()` as a handler option — use `templ.WithChildren(r.Context(), component)` then `.Render(ctx, w)`
- Do NOT bump major versions of dependencies without discussion
- Do NOT change database schema without a corresponding migration file

## Advanced UI Widgets

For interactive components beyond what htmx + Alpine provide, use standalone JS libraries vendored in `static/js/`:

| Need | Library | Integration |
|---|---|---|
| Searchable select | Tom Select | Alpine `x-init` |
| Date picker | Flatpickr | Alpine `x-init` |
| Rich text editor | Tiptap or Quill | Alpine wrapper |
| Drag and drop | SortableJS | htmx `hx-trigger="end"` |
| Data tables | Tabulator | Alpine component |
| Charts | Chart.js or ApexCharts | Alpine component |
| File upload | FilePond | Standalone + htmx |

## Spur Platform Context

### Related Repositories

| Repo | Purpose |
|---|---|
| `github.com/ranakdinesh/spur-cli` | CLI: `spur new`, `spur add module`, `spur status` |
| `github.com/ranakdinesh/spur-template` | Project template, module registry in `.spur/modules.json` |
| `github.com/ranakdinesh/spur-identity` | Auth module: users, roles, sessions, JWT, OAuth2 |
| `github.com/ranakdinesh/spur-web` | This repo — modular frontend |

### Key Architecture Decisions

- Each backend module is an independent GitHub repo with pure Go + OpenAPI spec
- No frontend code lives in backend repos
- spur-web is optional — anyone can build their own UI against the OpenAPI specs
- Dev ports: PostgreSQL 5433, backend 9090, frontend 8085
- All modules compose into a single binary via chi router

## Current State

### Completed

- Project scaffold with module registry, grouped navigation, ordering, badges
- Responsive shell: collapsible sidebar, mobile drawer, dark/light theme toggle
- Icon system with 18 Lucide-style inline SVGs
- Dashboard home page with stat cards
- Example module demonstrating the full integration pattern
- htmx partial rendering pattern established
- Makefile workflow with air hot reload

### Next Tasks (in order)

1. Identity UI module — users list, roles, sessions (consumes spur-identity API at :9090)
2. GRC/Compliance module — asset register, risk register, policy library, control mapping, task tracker
3. CMS/Blog page engine module — markdown pages with AI content generation
4. Migrate Citual website (www.citual.in) onto the Spur platform

## Business Context

This platform is being dogfooded for Citual (www.citual.in), a digital marketing agency transitioning to cybersecurity services (GRC/Compliance, SOC, VA/Pentesting, Cloud Security). Target market: Indian SMBs in EdTech and Healthcare. GRC is the entry service — the module should support ISO 27001 gap assessments, risk registers, policy management, and compliance task tracking.

## Working Style Preferences

- Prefer direct, executable code over lengthy explanations
- Build iteratively — one feature at a time, verify it works, then move to the next
- Use GoLand's semantic refactoring capabilities when renaming or restructuring
- Run `make dev` after changes to verify compilation and rendering
- Keep commits focused — one logical change per commit
