# Client Theme Packages

Client themes live in `themes/<client>/` and use these source files:

- `DESIGN.md` — brand tokens, color palette, typography, spacing, shape, and component guidance
- `logo.avif` — fallback brand logo for the shell
- `logo-light.avif` — optional day theme logo override
- `logo-dark.avif` — optional night theme logo override

If only `logo.avif` is present, the same logo is used for day and night. If both logo override files are present, the shell and theme preview switch logos with the active theme.

The current reference package is `themes/citual/`. The shell is wired to the Citual baseline theme today; the remaining theme-management work is to persist theme selection and later protect management actions through identity roles and permissions.

Apply a package with:

```bash
make theme CLIENT_THEME=citual
```

This generates the Tailwind/daisyUI theme module, Go brand constants, the runtime logo under `static/brand/`, and the persisted active package record at `themes/active.json`.

After a package has been applied once, plain `make theme`, `make build`, `make run`, and `make test` reuse the persisted `themes/active.json` selection unless `CLIENT_THEME` is passed again.
