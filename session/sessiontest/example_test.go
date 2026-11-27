package sessiontest_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cuonggt/tug/session"
	"github.com/cuonggt/tug/session/sessiontest"
)

// Memory is a Keeper in memory, for an app's tests: the sessions are kept
// on the server, and the cookie carries a session's ID alone.
func ExampleMemory() {
	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}, Keeper: &sessiontest.Memory{}})
	if err != nil {
		panic(err)
	}
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.From(r.Context())
		if r.URL.Path == "/login" {
			s.Set("user_id", 42)
			return
		}
		fmt.Println(s.Get("user_id"))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("POST", "/login", nil))
	req := httptest.NewRequest("GET", "/dashboard", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	// Output: 42
}

// TestStore runs the promises a Keeper makes, as tests, on one of the
// app's own: a table in its database, say, on a database of the test's.
func ExampleTestStore() {
	// The test's own, as in func TestSessionTable(t *testing.T).
	var t *testing.T

	sessiontest.TestStore(t, func(t *testing.T) session.Keeper {
		return &sessiontest.Memory{} // the app's Keeper, as the starters' sessionTable
	})
}
