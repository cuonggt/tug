package passkeytest_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/cuonggt/tug/auth"
	"github.com/cuonggt/tug/auth/passkeytest"
	"github.com/cuonggt/tug/session"
)

// An Authenticator answers a site's options as a phone's would, for a
// test to add a passkey and log in with it with no browser. In an app the
// options go to the page, and its answers come back in a request of their
// own; here one session has both.
func ExampleAuthenticator() {
	site := &auth.Passkeys{RPID: "example.com", Origin: "https://example.com", Name: "Blog"}
	phone := passkeytest.New("https://example.com")
	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}})
	if err != nil {
		panic(err)
	}
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.From(r.Context())

		user := auth.PasskeyUser{Handle: auth.NewPasskeyHandle(), Name: "ann@example.com", DisplayName: "Ann"}
		options, err := site.StartRegistration(s, user, nil)
		if err != nil {
			panic(err)
		}
		answer, err := phone.Create(options)
		if err != nil {
			panic(err)
		}
		added, err := site.FinishRegistration(s, answer)
		if err != nil {
			panic(err)
		}

		options, err = site.StartLogin(s, nil)
		if err != nil {
			panic(err)
		}
		if answer, err = phone.Get(options); err != nil {
			panic(err)
		}
		used, err := site.FinishLogin(s, answer, func(id []byte) (auth.Passkey, error) { return added, nil })
		if err != nil {
			panic(err)
		}
		fmt.Println(bytes.Equal(used.ID, added.ID), bytes.Equal(used.UserHandle, user.Handle))
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil))
	// Output: true true
}
