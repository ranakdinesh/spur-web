package example

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"github.com/ranakdinesh/spur-web/internal/registry"
	"github.com/ranakdinesh/spur-web/internal/shell"
	"github.com/ranakdinesh/spur-web/internal/theme"
)

func init() {
	registry.Register(registry.WebModule{
		Code:        "example",
		Name:        "Example",
		Description: "Development example module used to demonstrate shell integration.",
		Group:       "general",
		BasePath:    "/example",
		Icon:        "layout",
		Order:       100,
		NavItems: []registry.NavItem{
			{Label: "Overview", Path: "/example", Icon: "layout"},
			{Label: "Reports", Path: "/example/reports", Icon: "bar-chart", Badge: "3"},
			{Label: "Settings", Path: "/example/settings", Icon: "settings"},
		},
		Mount: mountRoutes,
	})
}

func mountRoutes(r chi.Router) {
	r.Get("/", handlePage("Overview", "Example module overview — delete this module once you have real ones."))
	r.Get("/reports", handlePage("Reports", "Example reports page with a badge indicator."))
	r.Get("/settings", handlePage("Settings", "Example settings page."))
}

func handlePage(title, description string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := placeholderPage(title, description)
		pageTitle := theme.PageTitle(title)
		if r.Header.Get("HX-Request") == "true" {
			shell.SetHTMXTitle(w, pageTitle)
			page.Render(r.Context(), w)
			return
		}
		ctx := templ.WithChildren(r.Context(), page)
		shell.Layout(pageTitle, registry.VisibleForContext(r.Context())).Render(ctx, w)
	}
}

func placeholderHandler(title, description string) http.HandlerFunc {
	return handlePage(title, description)
}
