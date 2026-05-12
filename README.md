# spur-web

Modular frontend for the Spur platform.

**Stack:** Go · chi · templ · htmx · Alpine.js · Tailwind CSS · daisyUI

## Quick Start

```bash
# Install tools
make setup

# Download vendored JS (run once)
curl -sL https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js -o static/js/htmx.min.js
curl -sL https://cdn.jsdelivr.net/npm/alpinejs@3.14.8/dist/cdn.min.js -o static/js/alpine.min.js

# Run with hot reload
make dev

# Open http://localhost:8085
```

## Adding a Module

See `modules/example/` for the reference pattern.

Each module registers itself via `init()` → sidebar nav and routes appear automatically.

## Frontend is Optional

spur-web is one consumer of the Spur backend APIs. Build your own frontend in React, Flutter, or anything else by coding against the OpenAPI specs.
