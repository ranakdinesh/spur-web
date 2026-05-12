package theme

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"github.com/ranakdinesh/spur-web/internal/registry"
	"github.com/ranakdinesh/spur-web/internal/shell"
	appTheme "github.com/ranakdinesh/spur-web/internal/theme"
)

const manageThemePermission = "theme.manage"

func init() {
	registry.Register(registry.WebModule{
		Code:        "theme",
		Name:        "Settings",
		Description: "Client theme packages, brand assets, and day/night appearance controls.",
		Group:       "settings",
		BasePath:    "/theme",
		Icon:        "settings",
		Order:       900,
		Permissions: []registry.Permission{
			{Key: manageThemePermission, Description: "Manage tenant theme packages and brand appearance."},
		},
		NavItems: []registry.NavItem{
			{Label: "Theme", Path: "/theme", Icon: "settings"},
		},
		Mount: mountRoutes,
	})
}

func mountRoutes(r chi.Router) {
	r.Get("/", handleTheme)
}

func handleTheme(w http.ResponseWriter, r *http.Request) {
	page := managementPage(manageThemePermission)
	pageTitle := appTheme.PageTitle("Theme")
	if r.Header.Get("HX-Request") == "true" {
		shell.SetHTMXTitle(w, pageTitle)
		page.Render(r.Context(), w)
		return
	}
	ctx := templ.WithChildren(r.Context(), page)
	shell.Layout(pageTitle, registry.VisibleForContext(r.Context())).Render(ctx, w)
}
