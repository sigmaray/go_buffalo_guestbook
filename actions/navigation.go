package actions

import (
	"strings"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/plush/v5"
)

// adminToolsEnabled reports whether dev-only admin utilities are registered.
func adminToolsEnabled() bool {
	return ENV != "production"
}

// SetCurrentPath stores the current request path in template context.
func SetCurrentPath(next buffalo.Handler) buffalo.Handler {
	return func(c buffalo.Context) error {
		c.Set("current_path", normalizePath(c.Request().URL.Path))
		return next(c)
	}
}

func navLinkClass(targetPath string, hctx plush.HelperContext) string {
	currentPath, _ := hctx.Value("current_path").(string)
	if normalizePath(currentPath) == normalizePath(targetPath) {
		return "nav-link active"
	}
	return "nav-link"
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}

	trimmed := strings.TrimRight(path, "/")
	if trimmed == "" {
		return "/"
	}

	return trimmed
}
