package actions

import (
	"net/http"

	"github.com/gobuffalo/buffalo"
)

// WelcomeHandler serves the Buffalo welcome page.
func WelcomeHandler(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.HTML("home/index.plush.html"))
}
