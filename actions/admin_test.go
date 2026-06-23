package actions

import (
	"net/http"
)

func (as *ActionSuite) Test_AdminIndex_RequiresAuth() {
	res := as.HTML("/admin/").Get()

	as.Equal(http.StatusFound, res.Code)
	as.Equal("/auth/new", res.Header().Get("Location"))
}

func (as *ActionSuite) Test_AdminEntries_RequiresAuth() {
	res := as.HTML("/admin/entries").Get()

	as.Equal(http.StatusFound, res.Code)
	as.Equal("/auth/new", res.Header().Get("Location"))
}
