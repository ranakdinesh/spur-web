package shell

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/ranakdinesh/spur-web/internal/registry"
)

// SetHTMXTitle updates the browser title after htmx fragment navigation.
func SetHTMXTitle(w http.ResponseWriter, title string) {
	payload, err := json.Marshal(map[string]map[string]string{
		"spur:setTitle": {
			"title": title,
		},
	})
	if err != nil {
		return
	}
	w.Header().Set("HX-Trigger", asciiHeaderValue(string(payload)))
}

func asciiHeaderValue(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			b.WriteString(`\u`)
			for shift := 12; shift >= 0; shift -= 4 {
				nibble := (r >> shift) & 0xf
				if nibble < 10 {
					b.WriteByte(byte('0' + nibble))
				} else {
					b.WriteByte(byte('a' + nibble - 10))
				}
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// groupLabel returns a display label for a nav group key.
func groupLabel(group string) string {
	labels := map[string]string{
		"core":     "Core",
		"business": "Business",
		"general":  "General",
		"settings": "Settings",
	}
	if l, ok := labels[group]; ok {
		return l
	}
	return group
}

// hasGroup returns true if any module belongs to the given group.
func hasGroup(modules []registry.WebModule, group string) bool {
	for _, m := range modules {
		g := m.Group
		if g == "" {
			g = "general"
		}
		if g == group {
			return true
		}
	}
	return false
}

// modulesInGroup returns modules matching a group, sorted by their order.
func modulesInGroup(modules []registry.WebModule, group string) []registry.WebModule {
	var result []registry.WebModule
	for _, m := range modules {
		g := m.Group
		if g == "" {
			g = "general"
		}
		if g == group {
			result = append(result, m)
		}
	}
	return result
}

// colorBg returns a background class for a stat card color.
func colorBg(color string) string {
	switch color {
	case "primary":
		return "bg-primary/15"
	case "secondary":
		return "bg-secondary/15"
	case "success":
		return "bg-success/15"
	case "warning":
		return "bg-warning/15"
	case "error":
		return "bg-error/15"
	default:
		return "bg-base-200"
	}
}

// colorText returns a text class for a stat card color.
func colorText(color string) string {
	switch color {
	case "primary":
		return "text-primary"
	case "secondary":
		return "text-secondary"
	case "success":
		return "text-success"
	case "warning":
		return "text-warning"
	case "error":
		return "text-error"
	default:
		return "text-base-content"
	}
}

func authMethodClass(current string, tab string) string {
	if current == "" {
		current = "password"
	}
	base := "flex min-h-20 flex-col items-center justify-center gap-2 rounded-lg border px-3 py-4 text-center text-sm font-semibold transition-colors"
	if current == tab {
		switch tab {
		case "otp":
			return base + " border-primary bg-primary text-primary-content shadow-sm"
		case "magic":
			return base + " border-accent bg-accent text-accent-content shadow-sm"
		default:
			return base + " border-secondary bg-secondary text-secondary-content shadow-sm"
		}
	}
	switch tab {
	case "otp":
		return base + " border-primary/20 bg-primary/10 text-base-content hover:border-primary/50 hover:bg-primary/15"
	case "magic":
		return base + " border-accent/20 bg-accent/10 text-base-content hover:border-accent/50 hover:bg-accent/15"
	default:
		return base + " border-secondary/20 bg-secondary/10 text-base-content hover:border-secondary/50 hover:bg-secondary/15"
	}
}

func loginFlowURL(flow string, returnTo string) string {
	values := url.Values{}
	if flow != "" && flow != "password" {
		values.Set("flow", flow)
	}
	if returnTo != "" {
		values.Set("return_to", returnTo)
	}
	if encoded := values.Encode(); encoded != "" {
		return "/login?" + encoded
	}
	return "/login"
}
