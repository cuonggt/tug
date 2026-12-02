package auth_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"github.com/cuonggt/tug/auth"
	"github.com/cuonggt/tug/session"
)

// HashPassword hashes a password with argon2id, at OWASP's settings, in
// the form a database keeps; CheckPassword checks one against it.
func ExampleHashPassword() {
	hash := auth.HashPassword("correct horse battery")
	fmt.Println(strings.HasPrefix(hash, "$argon2id$"))
	fmt.Println(auth.CheckPassword(hash, "correct horse battery"), auth.CheckPassword(hash, "wrong"))
	// Output:
	// true
	// true false
}

// A Throttle counts tries by a key, an email or an address, and says how
// long to wait once there are too many in its window.
func ExampleThrottle() {
	logins := &auth.Throttle{Name: "logins", Max: 3, Window: time.Minute}
	for range 4 {
		wait, err := logins.Try(context.Background(), "ann@example.com")
		if err != nil {
			panic(err)
		}
		fmt.Println(wait > 0)
	}
	// Output:
	// false
	// false
	// false
	// true
}

// An Ability is what a user may do with a thing: Can says yes or no, and
// Check's no is a *Denial, which tug answers with a 403 in its words.
func ExampleNewAbility() {
	type User struct{ ID int }
	type Post struct{ AuthorID int }
	edit := auth.NewAbility(nil, "edit this post", func(ctx context.Context, u User, p Post) (bool, error) {
		return u.ID == p.AuthorID, nil
	})

	ctx := context.Background()
	post := Post{AuthorID: 1}
	fmt.Println(edit.Can(ctx, User{ID: 1}, post))
	fmt.Println(edit.Check(ctx, User{ID: 2}, post))
	fmt.Println(edit.Can(ctx, User{}, post)) // a guest
	// Output:
	// true <nil>
	// you may not edit this post
	// false <nil>
}

// AccessTokens makes API tokens, the app's prefix and random letters,
// shown once to their owner, and kept as their hashes alone.
func ExampleAccessTokens() {
	tokens := &auth.AccessTokens{Prefix: "blog"}
	token, hash := tokens.New()
	fmt.Println(strings.HasPrefix(token, "blog_"), len(token))
	fmt.Println(bytes.Equal(tokens.Hash(token), hash))
	// Output:
	// true 57
	// true
}

// Login keeps a user's login in their session, with a fingerprint of their
// password hash, so a new password ends it: Current says whether it was
// made with the hash the user has now.
func ExampleLogin() {
	hash := auth.HashPassword("correct horse battery")
	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}})
	if err != nil {
		panic(err)
	}
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.From(r.Context())
		if r.URL.Path == "/login" {
			auth.Login(s, "42", hash)
			return
		}
		id, ok := auth.UserID(s)
		fmt.Println(id, ok, auth.Current(s, hash), auth.Current(s, auth.HashPassword("a new one")))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("POST", "/login", nil))
	req := httptest.NewRequest("GET", "/dashboard", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	// Output:
	// 42 true true false
}

// Social logs users in with an account they have somewhere else, by OAuth
// 2.0's authorization code flow with PKCE: Start sends the browser to the
// provider, and Finish reads who the provider says came back. Whose
// account an identity is stays the app's to keep, by its Subject.
func ExampleSocial() {
	// The provider, which an app has as auth.Google or auth.GitHub. This
	// one answers the code with an id_token, as Google does.
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"1234","email":"ann@example.com","email_verified":true,"name":"Ann"}`))
		fmt.Fprintf(w, `{"access_token":"a-token","id_token":"header.%s.signature"}`, claims)
	}))
	defer provider.Close()

	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}})
	if err != nil {
		panic(err)
	}
	google := &auth.Social{
		Provider: auth.Provider{
			Name:     "google",
			AuthURL:  provider.URL + "/authorize",
			TokenURL: provider.URL + "/token",
			Scopes:   []string{"openid", "email", "profile"},
		},
		ClientID:     "an-id",
		ClientSecret: "a-secret",
		RedirectURL:  "https://example.com/auth/google/callback",
	}

	var sent string
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.From(r.Context())
		if r.URL.Path == "/auth/google" {
			// In a handler, where the app redirects the browser to sent.
			if sent, err = google.Start(s); err != nil {
				panic(err)
			}
			return
		}
		id, err := google.Finish(r.Context(), s, r.URL.Query())
		if err != nil {
			panic(err)
		}
		fmt.Println(id.Provider, id.Subject, id.Email, id.Verified, id.Name)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/google", nil))

	// The provider asks the person, and sends the browser back to the app
	// with the state it was given and a code.
	asked, err := url.Parse(sent)
	if err != nil {
		panic(err)
	}
	back := httptest.NewRequest("GET", "/auth/google/callback?code=a-code&state="+asked.Query().Get("state"), nil)
	for _, c := range rec.Result().Cookies() {
		back.AddCookie(c)
	}
	handler.ServeHTTP(httptest.NewRecorder(), back)
	// Output:
	// google 1234 ann@example.com true Ann
}
