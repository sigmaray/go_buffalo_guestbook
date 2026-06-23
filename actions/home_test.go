package actions

import "net/http"

func (as *ActionSuite) Test_HomeHandler() {
	res := as.HTML("/").Get()

	as.Equal(http.StatusOK, res.Code)
	as.Contains(res.Body.String(), "Welcome to Buffalo")
}

func (as *ActionSuite) Test_HomeHandler_Production() {
	original := ENV
	ENV = "production"
	defer func() { ENV = original }()

	res := as.HTML("/").Get()

	as.Equal(http.StatusFound, res.Code)
	as.Equal("/entries", res.Header().Get("Location"))
}
