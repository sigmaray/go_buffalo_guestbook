package actions

import (
	"net/http"

	"github.com/gobuffalo/buffalo"
)

// RootHandler redirects the site root to the public guestbook.
func RootHandler(c buffalo.Context) error {
	return c.Redirect(http.StatusFound, "/entries")
}

// WelcomeHandler serves the Buffalo welcome page.
func WelcomeHandler(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.HTML("home/index.plush.html"))
}
