# STATUS.md — Agent Handoff Tracker

> **Every AI agent MUST read this file before starting work and update it after completing work.**
> This is how agents hand off context to each other across tools and sessions.

## Last Updated
- **Date:** 2026-05-10
- **Agent:** Codex
- **Session:** Polished shell navigation with Administration and Messaging parent menus

## Current Sprint

### Goal
Build production-quality Citual-themed shell, then identity UI module

### In Progress
- [ ] Identity integration — continue identity UI module as backend user/tenant APIs are completed
- [ ] Messaging integration — wire API-backed screens after module permissions are registered in Identity

### Blocked
- [ ] Super-admin tenant admin list and tenant drilldown need backend endpoints
- [ ] "Created by me" user filtering needs `created_by_user_id` backend support
- [ ] Sessions screens need implemented backend handlers
- [ ] Browser verification for Messaging needs Identity service running at `localhost:9090`

## Completed

### 2026-05-07 — Status Alignment Pass (Codex)
- [x] Verified shell code includes grouped navigation, ordering, badges, mobile drawer, sidebar collapse, theme persistence, and icon system
- [x] Regenerated templ outputs from current `.templ` source
- [x] Aligned `go.mod`/`go.sum` with installed templ generator/runtime and chi versions
- [x] Removed undeclared Alpine `x-collapse` plugin usage from grouped nav
- [x] Updated Makefile to find Go-installed `templ`/`air` tools and added scoped `make test`
- [x] Verified `make build` and scoped Go tests pass

### 2026-05-07 — Shell Polish: Active Nav State (Codex)
- [x] Added active navigation highlighting for full page loads, htmx navigation, and browser history changes
- [x] Added `aria-current="page"` to the active nav link

### 2026-05-07 — Shell Polish: Browser Verification + htmx Titles (Codex)
- [x] Verified mobile drawer opens/closes and updates expanded state
- [x] Verified Citual day/night theme toggle persists after reload
- [x] Verified grouped nav collapse/expand behavior
- [x] Added accessible labels and expanded states for shell icon controls
- [x] Added htmx fragment title updates for dashboard, example/identity placeholders, and theme pages
- [x] Verified htmx navigation updates URL, active nav, and browser title

### 2026-05-07 — Shell Polish: Loading Indicator + Collapsed Nav Hardening (Codex)
- [x] Added global htmx loading bar at the top of the shell
- [x] Wired shell htmx links to the global loading indicator
- [x] Added accessible labels to icon-only nav links for collapsed mode
- [x] Added hover/focus tooltips for collapsed dashboard and module nav links
- [x] Verified htmx navigation still updates URL and browser title after indicator wiring

### 2026-05-07 — Citual Theme Baseline (Codex)
- [x] Added Citual logo asset at `static/brand/citual-logo.avif`
- [x] Added reference client theme package at `themes/citual/`
- [x] Added Citual light/dark daisyUI themes from the provided `DESIGN.md`
- [x] Updated shell branding from Spur text to Citual logo
- [x] Added theme-management backlog for future client logo + `DESIGN.md` imports

### 2026-05-07 — Theme Package Generator (Codex)
- [x] Added `scripts/apply-theme.mjs` to parse client `DESIGN.md` front matter and apply `logo.avif`
- [x] Generated Tailwind/daisyUI theme config from theme package tokens
- [x] Generated Go brand constants for shell logo, theme names, and page titles
- [x] Wired `make theme`, `make css`, `make build`, `make run`, and `make test` through the theme generator

### 2026-05-07 — Theme Management Screen (Codex)
- [x] Added `modules/theme/` settings module at `/theme`
- [x] Added theme package, logo, semantic color, and component previews
- [x] Added page-level day/night controls
- [x] Documented future Identity permission key `theme.manage`

### 2026-05-07 — Theme Logo Variants (Codex)
- [x] Added optional `logo-light.avif` and `logo-dark.avif` support to the theme generator
- [x] Generated stable runtime logo paths for day and night themes
- [x] Updated shell logo and theme preview logo to switch with day/night mode
- [x] Added adaptive logo backing so the current logo remains readable across themes

### 2026-05-07 — Active Theme Persistence (Codex)
- [x] Added `themes/active.json` as the persisted active client theme record
- [x] Updated the theme generator to reuse `themes/active.json` when `CLIENT_THEME` is not supplied
- [x] Kept `CLIENT_THEME=<client>` as an explicit override that also updates the persisted selection
- [x] Surfaced the active client package on the theme management screen

### 2026-05-08 — Identity Login Gate (Codex)
- [x] Checked spur-identity auth routes and OpenID/OAuth discovery contract
- [x] Added standalone Citual login page without the application sidebar
- [x] Added identity API client helper for `/auth/login` and `/auth/me`
- [x] Require both `access_token` and `refresh_token` from login before accepting a session
- [x] Store access and refresh tokens in HttpOnly cookies
- [x] Protect dashboard and registered modules behind backend `/auth/me` validation
- [x] Added htmx-aware redirects to `/login` for protected fragments
- [x] Verified unauthenticated dashboard redirect, login page render, backend discovery, and invalid-login error behavior

### 2026-05-08 — Identity Login Happy Path (Codex)
- [x] Verified login succeeds against the running identity backend with a real test account
- [x] Verified web login returns `302` to `/`
- [x] Verified `spur_access_token` and `spur_refresh_token` HttpOnly cookies are both set
- [x] Verified dashboard returns `200` with the issued cookies
- [x] Verified browser login lands on `Dashboard — Citual`

### 2026-05-08 — Identity Login Methods (Codex)
- [x] Updated password login to send `identifier` + `password` only, matching backend email/mobile auto-detection
- [x] Added login tabs for Password, OTP, and Magic link
- [x] Wired frontend routes to `/auth/otp/request`, `/auth/otp/resend`, `/auth/otp/verify`, and `/auth/magic-link/request`
- [x] Added frontend magic-link verify route for token callbacks when backend returns a token pair
- [x] Verified password login still sets both token cookies and opens Dashboard
- [x] Verified OTP and Magic link screens render in the in-app browser
- [ ] Backend OTP HTTP handlers currently return `not implemented`; frontend route is ready once backend handlers return token pairs

### 2026-05-08 — Login Design Polish (Codex)
- [x] Enlarged the login card and method selectors
- [x] Replaced small tab styling with color-coded Password, OTP, and Magic link choices using the theme palette
- [x] Removed real email/mobile values from the identifier placeholder
- [x] Added mobile-number guidance: include country code and plus sign
- [x] Rechecked password login still redirects and sets access/refresh cookies

### 2026-05-08 — Public Registration Flow (Codex)
- [x] Checked backend `/auth/register` contract: `company_name`, `first_name`, `last_name`, `email`, optional `mobile`, `password`
- [x] Added `/register` page using the Citual auth layout
- [x] Added login-page link to create a new workspace/account
- [x] Added web registration POST route that creates the tenant/user, then signs the user in when token login succeeds
- [x] Added neutral examples and mobile country-code guidance to registration
- [x] Verified registration page renders in the in-app browser
- [x] Verified validation errors render without creating a backend account

### 2026-05-08 — Forgot Password Flow (Codex)
- [x] Confirmed identity backend implements `POST /auth/password/reset/request` and `POST /auth/password/reset/confirm`
- [x] Updated login page to use the same green/secondary auth styling as registration
- [x] Added `Forgot password?` link to password login
- [x] Added `/forgot-password` email form
- [x] Added `/reset-password` token + new password form
- [x] Wired reset request and reset confirm through the identity API client
- [x] Verified forgot/reset pages render in the in-app browser
- [x] Verified password reset request returns the safe success message

### 2026-05-08 — Forgot Password Flow Polish (Codex)
- [x] After reset request, move directly to the reset-password form instead of leaving the user on the email page
- [x] Added "I have a token" link on forgot-password page
- [x] Added guidance to paste only the token after `PASSWORD_RESET_TOKEN:`
- [x] Verified reset request response renders token + new password fields

### 2026-05-08 — Identity Users First Slice (Codex)
- [x] Replaced the example Identity stub with a real `modules/identity/` module
- [x] Added `/identity/users` using the available backend `/users/` endpoint
- [x] Added authenticated user metrics, search, and directory table
- [x] Added tenant-context user creation through backend `POST /users/`
- [x] Added lock/unlock and password-reset actions where the current backend tenant context can support them
- [x] Added Roles and Sessions pending pages instead of fake CRUD
- [x] Surfaced pending backend work for tenant admins, tenant drilldown, deactivate, created-by filtering, roles, permissions, and sessions
- [x] Browser verified `/identity/users` after login

### 2026-05-08 — Identity Users Layout Polish (Codex)
- [x] Moved user creation out of the directory page into `/identity/users/new`
- [x] Added Create User to the Identity navigation and added local Directory/Create User tabs
- [x] Kept the Users page focused on metrics, search, and the directory table
- [x] Added profile update routing using the available backend update endpoint
- [x] Moved lock/unlock and reset password under a row-level Actions menu
- [x] Rebuilt and browser verified the cleaned Users and Create User screens

### 2026-05-08 — Identity User Edit + Reset Password (Codex)
- [x] Added focused edit-user route at `/identity/users/{id}/edit`
- [x] Added focused reset-password route at `/identity/users/{id}/reset-password`
- [x] Moved reset password out of the dropdown form and into its own screen
- [x] Updated the user row Actions menu to link to Update Profile and Reset Password
- [x] Added explicit unavailable-action copy for protected rows such as super admin accounts
- [x] Rebuilt and browser verified the updated directory action state

### 2026-05-08 — Identity Roles List + Create Role (Codex)
- [x] Added Identity API client support for roles, permissions, tenant permissions, and tenant role templates
- [x] Replaced the Roles pending page with a real `/identity/roles` directory
- [x] Added role metrics, search, system/custom badges, tenant scope display, and role metadata table
- [x] Added `/identity/roles/new` with custom role fields and permission selection grouped by module
- [x] Added module role-template instantiation route for tenants where templates are available
- [x] Added Create Role to Identity navigation and local Identity tabs
- [x] Verified Go tests and production build pass
- [x] Browser verified the updated Roles and Create Role pages on `http://127.0.0.1:18086`

### 2026-05-10 — Administration Tenants, Modules, and Modal Actions (Codex)
- [x] Removed separate Create User and Create Role entries from the Administration sidebar
- [x] Kept user creation inside the Users page as a modal action
- [x] Added `/identity/tenants` with the same compact list, counters, search, and row-action style as Users
- [x] Added tenant module assignment modal backed by Identity tenant-module APIs
- [x] Added `/identity/modules` with detected module list and module row actions
- [x] Moved role creation into the Roles page as a modal action
- [x] Confirmed the live Identity backend has `TENANT_ADMIN`
- [x] Registered `spur-messaging` in the live Identity backend and enabled it for a tenant through the new UI
- [x] Verified Go tests and production build pass
- [x] Browser verified Users, Tenants, Modules, and Roles on `http://127.0.0.1:18097`

### 2026-05-10 — Module Manifest and Permission Sync (Codex)
- [x] Added local module manifests to the web registry so modules declare code, description, and permissions
- [x] Removed manual module registration from the Modules page
- [x] Added automatic module and permission sync from detected local manifests into Identity
- [x] Added explicit Sync modules action for super-admin refresh
- [x] Declared Identity, Messaging, and Theme permission manifests
- [x] Updated Permissions to list backend permissions grouped by module after sync
- [x] Updated Create Role modal to show module-wise permission groups
- [x] Verified Go tests and production build pass
- [x] Browser verified Modules, Permissions, and Create Role on `http://127.0.0.1:18098`

### 2026-05-11 — Tenant Creation Flow Cleanup (Codex)
- [x] Changed Create Tenant to collect tenant name plus first tenant-admin profile
- [x] Wired Create Tenant through Identity tenant registration so tenant and TENANT_ADMIN are created together
- [x] Removed Tenant Admin creation from Users create modal and direct create-user page
- [x] Verified Go tests and production build pass

### 2026-05-09 — Messaging Module Foundation (Codex)
- [x] Inspected local `spur-messaging` module, `spur.json`, authenticated routes, provider/template/contact/campaign/message/analytics surfaces, and permission comments
- [x] Added permission fields to web registry modules and nav items
- [x] Added Identity permission checks for protected frontend routes
- [x] Updated shell rendering to filter module navigation from the current Identity user's permission claims
- [x] Added `modules/messaging/` as a business module with Overview, Providers, Templates, Contacts, Campaigns, Messages, and Analytics screens
- [x] Protected Messaging screens with the matching `messaging:*` permission strings from the backend route comments
- [x] Added Messaging to server module registration
- [x] Verified Go tests and production build pass
- [ ] Browser verification is blocked until the Identity service is running again on `localhost:9090`

### 2026-05-10 — Shell Navigation Redesign (Codex)
- [x] Reviewed the attached SmartHR HTML template sidebar pattern for menu titles, parent menu rows, arrows, and indented child links
- [x] Changed the shell sidebar from flat module links to parent menus with nested child links
- [x] Renamed the Identity shell module to Administration so Users, Roles, Permissions, and Sessions live under one base menu
- [x] Added `/identity/permissions` as a grouped permission registry screen
- [x] Kept Citual theme colors while shifting the sidebar toward the cleaner light admin-menu treatment from the reference
- [x] Kept Messaging as a parent menu with Providers, Templates, Contacts, Campaigns, Messages, and Analytics beneath it
- [x] Removed page-level tab strips from Administration and Messaging screens so each function is a separate page reached from the sidebar
- [x] Verified Go tests and production build pass
- [x] Browser verified Administration and Messaging menu structure on `http://127.0.0.1:18088`

### 2026-05-07 — Project Scaffold (Claude, claude.ai)
- [x] Initialized Go module, directory structure, Makefile
- [x] Module registry with grouping, ordering, badges
- [x] Responsive shell layout: collapsible sidebar, mobile drawer, dark/light theme
- [x] Icon system — 18 Lucide-style inline SVGs in icons.templ
- [x] Dashboard home page with stat cards
- [x] Example module demonstrating integration pattern (includes Identity stub)
- [x] htmx partial rendering pattern established and tested
- [x] Air hot reload config, Tailwind v3 + daisyUI v4
- [x] AGENTS.md and AGENTS-updated.md created

## Backlog (in priority order)

### Phase 0 — Theme Management
- [x] Create initial Citual theme from provided logo and `DESIGN.md`
- [x] Define client theme package convention (`logo` + `DESIGN.md`)
- [x] Support optional day/night logo variants in client theme packages
- [x] Build theme parser/mapper for `DESIGN.md` color, type, spacing, and radius tokens
- [x] Add theme preview/management screen
- [x] Persist selected tenant/client theme
- [ ] Add theme validation for contrast and missing tokens

### Phase 1 — Shell Polish
- [x] Verify mobile responsive behavior (sidebar drawer, overlay)
- [x] Test Citual day/night theme toggle persistence
- [ ] Test sidebar collapse → icon-only mode with tooltips _(parked; return after current auth integration)_
- [x] Test grouped nav with collapsible sections
- [x] Active nav item highlighting based on current URL
- [x] Loading indicator for htmx navigation (hx-indicator)
- [ ] Keyboard shortcut ⌘K for search (wire up Alpine)
- [ ] Breadcrumb component
- [ ] Toast/notification component (Alpine-based)
- [ ] Empty state component (reusable across modules)
- [ ] Confirm dialog component (Alpine-based, for delete actions)

### Phase 2 — Identity UI Module
- [x] Create `modules/identity/` scaffold
- [x] Users list page using current backend `/users/`
- [x] htmx search refresh for users list
- [x] Users list redesigned with compact table actions and modal create flow
- [x] Users list row actions show real actions plus pending-action messages for future work
- [x] Create tenant-scoped user form
- [x] User creation available from the Users page modal
- [x] Super-admin Create User flow separates administration users, tenant admins, and tenant users
- [x] Tenant admin creation moved to Create Tenant flow with tenant details
- [x] User update screen backed by current list data
- [x] Separate Reset Password screen
- [x] Tenant-context lock/unlock and password reset actions
- [x] Tenants list page
- [x] Tenant module assignment UI
- [x] Auto-detected module registry/list page
- [x] Sync detected modules and permissions into Identity
- [x] Tenant Admin role visible in role directory
- [ ] Users list page with backend pagination
- [ ] User detail/edit page
- [x] Roles list and create role
- [ ] Role edit/delete and permission updates
- [ ] Assign/remove roles on users
- [ ] Sessions list with revoke action
- [ ] Super-admin tenant admin list
- [ ] Super-admin tenant drilldown to users
- [ ] Backend support for super-admin creating users inside a selected tenant (`POST /users/` currently overwrites `tenant_id` from token context)
- [ ] Backend support for adding/promoting another TENANT_ADMIN inside an existing tenant (`CreateUser` currently rejects manual `TENANT_ADMIN`)
- [ ] Tenant-admin "created by me" filter
- [ ] User deactivate/activate action

### Phase 3 — Messaging UI Module
- [x] Add Messaging module shell to `spur-web`
- [x] Gate Messaging navigation and routes with Identity permissions
- [x] Register `spur-messaging` module in Identity backend
- [x] Register `spur-messaging` module permissions in Identity backend
- [ ] Register `spur-messaging` module role templates in Identity backend
- [ ] Confirm permission slug convention for OAuth scopes, currently using `messaging:resource:action`
- [ ] Add API client for `spur-messaging`
- [ ] Build Providers screen
- [ ] Build Templates and Email Templates screens
- [ ] Build Contacts, Segments, Consent, and Suppression screens
- [ ] Build Campaigns and execution controls
- [ ] Build Messages send/log screens
- [ ] Build Analytics dashboard
- [x] Login page (standalone layout, no sidebar)
- [x] API client helper for calling spur-identity at :9090
- [x] Validate successful login with real credentials and confirm access/refresh cookies are set
- [x] Add login UI modes for email/mobile password, OTP, and magic-link flows
- [x] Add public tenant/user registration page
- [x] Add forgot/reset password pages

### Phase 3 — GRC/Compliance Module
- [ ] Asset register — CRUD, import, classification
- [ ] Risk register — likelihood × impact matrix, heat map
- [ ] Policy library — versioned documents, review workflow
- [ ] Control mapping — ISO 27001 Annex A controls
- [ ] Compliance task tracker — recurring tasks, evidence upload
- [ ] Dashboard — posture overview, overdue items, risk heat map

### Phase 4 — CMS/Blog Module
- [ ] Page engine — markdown content, slug, metadata
- [ ] Admin UI — create/edit pages with rich text (Tiptap)
- [ ] AI content generation endpoint (LLM integration)
- [ ] Blog listing with pagination
- [ ] Public-facing page renderer with theme templates

### Phase 5 — Citual Migration
- [ ] Recreate www.citual.in on Spur platform
- [ ] Service pages (GRC, SOC, VA/PT, Cloud Security)
- [ ] Contact form with htmx submission
- [ ] SEO metadata per page

## Decision Log

> Architectural decisions made during development. Agents should respect these.

| Date | Decision | Reason |
|---|---|---|
| 2026-05-07 | Go + templ + htmx + Alpine over Next.js | Eliminate frontend framework complexity; Go-all-the-way; CLI-driven modularity impossible with filesystem routing |
| 2026-05-07 | Tailwind v3 + daisyUI v4, NOT v4 | daisyUI compatibility; v4 has different CSS-based config |
| 2026-05-07 | Vendor JS libs (no npm runtime) | htmx and Alpine as static files; no node_modules in production |
| 2026-05-07 | templ.WithChildren(ctx, component) pattern | templ v0.3+ API; do NOT use templ.Handler with WithChildren option |
| 2026-05-07 | daisyUI semantic colors only | All colors via base-content, primary, etc. — enables theme switching |
| 2026-05-07 | Module registration via init() | Auto-discovery; no manual wiring except blank import in main.go |

## Known Issues

- `go test ./...` and `go mod tidy` walk the root `node_modules/` directory when it exists. Use `make test` or `go test ./cmd/... ./internal/... ./modules/...` unless the frontend dependency layout changes.

## Notes for Next Agent

- The shell mobile drawer, Citual day/night persistence, grouped nav, active nav, htmx title updates, and loading indicator have been browser verified. Desktop sidebar collapse has source-level hardening for labels/tooltips but still needs a wide-viewport browser pass.
- Desktop sidebar collapse verification is intentionally parked while identity integration is active.
- Login now uses `SPUR_IDENTITY_URL` / `IDENTITY_API_URL`, defaulting to `http://localhost:9090`; `/auth/login` must return both `access_token` and `refresh_token`, and protected app routes validate `spur_access_token` against `/auth/me`. Happy-path login is verified.
- The frontend OTP routes are wired, but the current `spur-identity` HTTP handlers for OTP still return `not implemented`. The service methods exist below the handler layer.
- Backend `/auth/refresh` currently exists in routes but returns `not implemented`, so refresh-token renewal is not wired yet.
- The example module in `modules/example/` registers TWO modules (Example + Identity stub) to demonstrate grouping. Delete the example module once real identity module is built.
- Active nav highlighting, htmx title updates, and loading indicator are implemented; next shell polish should start with desktop sidebar collapse verification in a wide viewport or keyboard shortcut search.
- Search bar in sidebar is placeholder — not wired to anything.
- Theme management is currently a Citual baseline, not a generic client import flow yet. The intended client package is `DESIGN.md` plus `logo.avif`, with optional `logo-light.avif` and `logo-dark.avif`. The active package is persisted in `themes/active.json`.
- Theme management screen is not yet permission-gated; Identity should enforce `theme.manage` once roles/permissions are wired.
- `make build` passed with `GOCACHE=/private/tmp/spur-web-go-cache` in the Codex sandbox; binding the local server port was blocked by sandbox permissions.
