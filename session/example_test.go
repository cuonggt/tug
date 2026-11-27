package session_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/cuonggt/tug/session"
)

// A session travels in an encrypted cookie: a value set in one request is
// there in each after it that sends the cookie back, as a browser does,
// and a flash in the next one alone.
func Example() {
	// An app's keys come from APP_KEY, by KeysFromEnv.
	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}})
	if err != nil {
		panic(err)
	}
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.From(r.Context())
		if r.URL.Path == "/login" {
			s.Set("user_id", 42)
			s.Flash("status", "Welcome back")
			return
		}
		fmt.Println(s.Get("user_id"), s.Flashed("status"))
	}))

	// The browser keeps the cookie each answer sets.
	jar := map[string]*http.Cookie{}
	send := func(path string) {
		req := httptest.NewRequest("GET", path, nil)
		for _, c := range jar {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		for _, c := range rec.Result().Cookies() {
			jar[c.Name] = c
		}
	}
	send("/login")
	send("/dashboard")
	send("/dashboard")
	// Output:
	// 42 Welcome back
	// 42 <nil>
}
