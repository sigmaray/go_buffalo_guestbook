package actions

import (
	"net/http"

	"github.com/gobuffalo/buffalo"
)

// HomeHandler serves the Buffalo welcome page outside production and redirects
// to the guestbook when GO_ENV is production.
func HomeHandler(c buffalo.Context) error {
	if ENV == "production" {
		return c.Redirect(http.StatusFound, "/entries")
	}
	return c.Render(http.StatusOK, r.HTML("home/index.plush.html"))
}
