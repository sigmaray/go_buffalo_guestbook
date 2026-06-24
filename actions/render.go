package actions

import (
	"time"

	"go_buffalo_guestbook/public"
	"go_buffalo_guestbook/templates"

	"github.com/gobuffalo/buffalo/render"
)

func formatTimeUTC(t time.Time) string {
	return t.UTC().Format("02 Jan 2006 15:04 UTC")
}

var r *render.Engine

func init() {
	r = render.New(render.Options{
		// HTML layout to be used for all HTML requests:
		HTMLLayout: "application.plush.html",

		// fs.FS containing templates
		TemplatesFS: templates.FS(),

		// fs.FS containing assets
		AssetsFS: public.FS(),

		// Add template helpers here:
		Helpers: render.Helpers{
			// for non-bootstrap form helpers uncomment the lines
			// below and import "github.com/gobuffalo/helpers/forms"
			// forms.FormKey:     forms.Form,
			// forms.FormForKey:  forms.FormFor,
		},
	})

	// Keep Buffalo default helpers (linkTo, formFor, etc.) and add our custom helper.
	r.Helpers["navLinkClass"] = navLinkClass
	r.Helpers["adminToolsEnabled"] = func() bool { return adminToolsEnabled() }
	r.Helpers["formatTimeUTC"] = formatTimeUTC
}
