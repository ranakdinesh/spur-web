package registry

import (
	"context"

	"github.com/go-chi/chi/v5"

	"github.com/ranakdinesh/spur-web/internal/auth"
)

// NavItem represents a single navigation entry in the sidebar.
type NavItem struct {
	Label              string
	Path               string
	Icon               string // icon key matching icons.templ
	Badge              string // optional badge text (e.g. "3", "new")
	RequiredPermission string
	Children           []NavItem
}

// Permission describes one permission exposed by a module.
type Permission struct {
	Key         string
	Description string
}

// ModuleManifest is the shell-visible manifest that can be synced into Identity.
type ModuleManifest struct {
	Code        string
	Name        string
	Description string
	Group       string
	Permissions []Permission
}

// WebModule defines what a UI module must provide to integrate with the shell.
type WebModule struct {
	Code               string
	Name               string
	Description        string
	Group              string // "core", "business", "settings", etc.
	BasePath           string
	Icon               string
	Order              int // sort order within group (lower = higher)
	RequiredPermission string
	Permissions        []Permission
	NavItems           []NavItem
	Mount              func(r chi.Router)
}

var registered []WebModule

// Register adds a module to the shell.
func Register(m WebModule) {
	registered = append(registered, m)
}

// All returns all registered modules sorted by Order.
func All() []WebModule {
	sorted := make([]WebModule, len(registered))
	copy(sorted, registered)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].Order < sorted[j-1].Order; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	return sorted
}

// Manifests returns every registered module with permissions discovered from
// explicit declarations and protected navigation entries.
func Manifests() []ModuleManifest {
	modules := All()
	manifests := make([]ModuleManifest, 0, len(modules))
	for _, module := range modules {
		code := module.Code
		if code == "" {
			code = codeFromBasePath(module.BasePath)
		}
		if code == "" {
			code = module.Name
		}
		permissions := dedupePermissions(module.Permissions)
		if module.RequiredPermission != "" {
			permissions = appendPermission(permissions, Permission{
				Key:         module.RequiredPermission,
				Description: "Open " + module.Name + " module.",
			})
		}
		permissions = collectNavPermissions(module.Name, module.NavItems, permissions)
		manifests = append(manifests, ModuleManifest{
			Code:        code,
			Name:        module.Name,
			Description: module.Description,
			Group:       module.Group,
			Permissions: permissions,
		})
	}
	return manifests
}

func collectNavPermissions(moduleName string, items []NavItem, permissions []Permission) []Permission {
	for _, item := range items {
		if item.RequiredPermission != "" {
			permissions = appendPermission(permissions, Permission{
				Key:         item.RequiredPermission,
				Description: "Open " + moduleName + " " + item.Label + ".",
			})
		}
		permissions = collectNavPermissions(moduleName, item.Children, permissions)
	}
	return permissions
}

func dedupePermissions(items []Permission) []Permission {
	permissions := make([]Permission, 0, len(items))
	for _, item := range items {
		permissions = appendPermission(permissions, item)
	}
	return permissions
}

func appendPermission(permissions []Permission, item Permission) []Permission {
	if item.Key == "" {
		return permissions
	}
	for i, existing := range permissions {
		if existing.Key == item.Key {
			if permissions[i].Description == "" {
				permissions[i].Description = item.Description
			}
			return permissions
		}
	}
	return append(permissions, item)
}

func codeFromBasePath(basePath string) string {
	code := ""
	for _, r := range basePath {
		if r == '/' {
			if code != "" && code[len(code)-1] != '-' {
				code += "-"
			}
			continue
		}
		code += string(r)
	}
	for len(code) > 0 && code[len(code)-1] == '-' {
		code = code[:len(code)-1]
	}
	return code
}

// VisibleForContext returns modules and nav entries the current Identity user can access.
func VisibleForContext(ctx context.Context) []WebModule {
	user, _ := auth.CurrentUserFromContext(ctx)
	return VisibleFor(user)
}

func VisibleFor(user *auth.CurrentUser) []WebModule {
	modules := All()
	visible := make([]WebModule, 0, len(modules))
	for _, module := range modules {
		if !auth.HasPermission(user, module.RequiredPermission) {
			continue
		}
		items := make([]NavItem, 0, len(module.NavItems))
		for _, item := range module.NavItems {
			if auth.HasPermission(user, item.RequiredPermission) {
				item.Children = visibleChildren(user, item.Children)
				items = append(items, item)
			}
		}
		if len(module.NavItems) > 0 && len(items) == 0 {
			continue
		}
		module.NavItems = items
		visible = append(visible, module)
	}
	return visible
}

func visibleChildren(user *auth.CurrentUser, children []NavItem) []NavItem {
	if len(children) == 0 {
		return nil
	}
	visible := make([]NavItem, 0, len(children))
	for _, child := range children {
		if !auth.HasPermission(user, child.RequiredPermission) {
			continue
		}
		child.Children = visibleChildren(user, child.Children)
		visible = append(visible, child)
	}
	return visible
}

// GroupOrder defines the display order for groups in the sidebar.
var GroupOrder = []string{"core", "business", "general", "settings"}

// Grouped returns modules keyed by group, each slice sorted by Order.
func Grouped() map[string][]WebModule {
	groups := make(map[string][]WebModule)
	for _, m := range All() {
		g := m.Group
		if g == "" {
			g = "general"
		}
		groups[g] = append(groups[g], m)
	}
	return groups
}

// MountAll mounts every registered module's routes under its BasePath.
func MountAll(r chi.Router) {
	for _, m := range registered {
		r.Route(m.BasePath, m.Mount)
	}
}
