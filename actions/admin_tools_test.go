package actions

import (
	"math/rand"
	"net/http"
	"time"
)

func (as *ActionSuite) Test_AdminTools_RequiresAuth() {
	res := as.HTML("/admin/tools").Get()

	as.Equal(http.StatusFound, res.Code)
	as.Equal("/auth/new", res.Header().Get("Location"))
}

func (as *ActionSuite) Test_CreateGeneratedEntries() {
	tcases := []struct {
		countValue    string
		expectedCount int
	}{
		{countValue: "10", expectedCount: 10},
		{countValue: "100", expectedCount: 100},
	}

	for _, tcase := range tcases {
		as.Run(tcase.countValue, func() {
			err := as.DB.RawQuery("delete from entries").Exec()
			as.NoError(err)

			count := mustAtoi(tcase.countValue)
			generator := rand.New(rand.NewSource(time.Now().UnixNano()))
			err = createGeneratedEntries(as.DB, generator, count)
			as.NoError(err)

			total, err := as.DB.Count("entries")
			as.NoError(err)
			as.Equal(tcase.expectedCount, total)
		})
	}

	err := as.DB.RawQuery("delete from entries").Exec()
	as.NoError(err)

	generator := rand.New(rand.NewSource(time.Now().UnixNano()))
	err = createGeneratedEntries(as.DB, generator, 50)
	as.EqualError(err, "unsupported entry count: 50")

	total, countErr := as.DB.Count("entries")
	as.NoError(countErr)
	as.Equal(0, total)
}

func mustAtoi(value string) int {
	switch value {
	case "10":
		return 10
	case "100":
		return 100
	default:
		return 0
	}
}
