package actions

import (
	"net/http"
	"sync"

	"go_buffalo_guestbook/locales"
	"go_buffalo_guestbook/models"
	"go_buffalo_guestbook/public"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/buffalo-pop/v3/pop/popmw"
	"github.com/gobuffalo/envy"
	"github.com/gobuffalo/middleware/csrf"
	"github.com/gobuffalo/middleware/forcessl"
	"github.com/gobuffalo/middleware/i18n"
	"github.com/gobuffalo/middleware/paramlogger"
	"github.com/unrolled/secure"
)

// ENV is used to help switch settings based on where the
// application is being run. Default is "development".
var ENV = envy.Get("GO_ENV", "development")

var (
	app     *buffalo.App
	appOnce sync.Once
	T       *i18n.Translator
)

// App is where all routes and middleware for buffalo
// should be defined. This is the nerve center of your
// application.
//
// Routing, middleware, groups, etc... are declared TOP -> DOWN.
// This means if you add a middleware to `app` *after* declaring a
// group, that group will NOT have that new middleware. The same
// is true of resource declarations as well.
//
// It also means that routes are checked in the order they are declared.
// `ServeFiles` is a CATCH-ALL route, so it should always be
// placed last in the route declarations, as it will prevent routes
// declared after it to never be called.
func App() *buffalo.App {
	appOnce.Do(func() {
		app = buffalo.New(buffalo.Options{
			Env:         ENV,
			SessionName: "_go_buffalo_guestbook_session",
		})

		// Redirect HTTP to HTTPS in production when FORCE_SSL is enabled (default).
		if forceSSLEnabled() {
			app.Use(forceSSL())
		}

		// Log request parameters (filters apply).
		app.Use(paramlogger.ParameterLogger)

		// Protect against CSRF attacks. https://www.owasp.org/index.php/Cross-Site_Request_Forgery_(CSRF)
		// Remove to disable this.
		app.Use(csrf.New)

		// Wraps each request in a transaction.
		//   c.Value("tx").(*pop.Connection)
		// Remove to disable this.
		app.Use(popmw.Transaction(models.DB))
		// Setup and use translations:
		app.Use(translations())

		app.Use(SetCurrentUser)
		app.Use(SetCurrentPath)

		entries := EntriesResource{}
		app.GET("/", entries.List)
		app.GET("/welcome", WelcomeHandler)
		app.GET("/entries/new", entries.New)
		app.POST("/entries", entries.Create)
		app.GET("/entries/{entry_id}", entries.Show)

		// NOTE: this block should go before any resources
		// that need to be protected by buffalo-goth!
		//AuthMiddlewares
		app.Use(Authorize)

		app.Middleware.Skip(
			Authorize,
			entries.List,
			entries.New,
			entries.Create,
			entries.Show,
		)

		app.GET("/admin/", AdminIndexHandler)
		if adminToolsEnabled() {
			app.GET("/admin/tools", AdminToolsIndexHandler)
			app.POST("/admin/tools/entries", AdminToolsCreateEntriesHandler)
			app.POST("/admin/tools/entries/delete-all", AdminToolsDeleteAllEntriesHandler)
		}
		app.Resource("/admin/entries", AdminEntriesResource{})

		//Routes for Auth
		auth := app.Group("/auth")
		auth.GET("/", AuthLanding)
		auth.GET("/new", AuthNew)
		auth.POST("/", AuthCreate)
		auth.DELETE("/", AuthDestroy)
		auth.Middleware.Skip(Authorize, AuthLanding, AuthNew, AuthCreate)

		//Routes for User registration (disabled in production)
		if ENV != "production" {
			users := app.Group("/users")
			users.GET("/new", UsersNew)
			users.POST("/", UsersCreate)
			users.Middleware.Remove(Authorize)
		}

		app.ServeFiles("/", http.FS(public.FS())) // serve files from the public directory
	})

	return app
}

// translations will load locale files, set up the translator `actions.T`,
// and will return a middleware to use to load the correct locale for each
// request.
// for more information: https://gobuffalo.io/en/docs/localization
func translations() buffalo.MiddlewareFunc {
	var err error
	if T, err = i18n.New(locales.FS(), "en-US"); err != nil {
		app.Stop(err)
	}
	return T.Middleware()
}

// forceSSLEnabled reports whether production should redirect HTTP to HTTPS.
func forceSSLEnabled() bool {
	return ENV == "production" && envy.Get("FORCE_SSL", "true") == "true"
}

// forceSSL will return a middleware that will redirect an incoming request
// if it is not HTTPS. "http://example.com" => "https://example.com".
// This middleware does **not** enable SSL. for your application. To do that
// we recommend using a proxy: https://gobuffalo.io/en/docs/proxy
// for more information: https://github.com/unrolled/secure/
func forceSSL() buffalo.MiddlewareFunc {
	return forcessl.Middleware(secure.Options{
		SSLRedirect:     true,
		SSLProxyHeaders: map[string]string{"X-Forwarded-Proto": "https"},
	})
}
