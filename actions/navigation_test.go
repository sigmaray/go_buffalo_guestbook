package actions

import (
	"net/http"
)

func (as *ActionSuite) Test_ApplicationLayout_AuthenticatedNavigation() {
	u, err := as.createUser()
	as.NoError(err)
	as.Session.Set("current_user_id", u.ID)

	res := as.HTML("/entries").Get()
	as.Equal(http.StatusOK, res.Code)
	as.Contains(res.Body.String(), `href="/entries"`)
	as.Contains(res.Body.String(), `href="/admin/entries"`)
	as.Contains(res.Body.String(), `href="/welcome"`)
	as.Contains(res.Body.String(), `href="/entries" class="nav-link active"`)
}
