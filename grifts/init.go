package grifts

import (
	"go_buffalo_guestbook/actions"

	"github.com/gobuffalo/buffalo"
)

func init() {
	buffalo.Grifts(actions.App())
}
