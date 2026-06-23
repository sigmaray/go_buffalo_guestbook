package actions

import "net/http"

func (as *ActionSuite) Test_AdminIndex_RedirectsToEntries() {
	res := as.HTML("/admin/").Get()

	as.Equal(http.StatusFound, res.Code)
	as.Equal("/admin/entries", res.Header().Get("Location"))
}
