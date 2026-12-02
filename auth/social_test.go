package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cuonggt/tug/session"
)

// provider is a site people log in with, in software: its token endpoint,
// and the endpoints a Read fetches.
type provider struct {
	*httptest.Server

	idToken  string            // what its token endpoint sends as an id_token
	answers  map[string]string // what each of its endpoints answers
	refuse   string            // an error its token endpoint answers instead
	asJSON   bool              // whether the token endpoint says it's JSON
	form     url.Values        // the form of the last exchange
	asked    []string          // the endpoints a Read fetched, in order
	bearer   string            // the Authorization of the last fetch
	accepted string            // its Accept
}

func newProvider(t *testing.T) *provider {
	p := &provider{answers: map[string]string{}, asJSON: true}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		p.form, p.accepted = r.PostForm, r.Header.Get("Accept")
		if p.asJSON {
			w.Header().Set("Content-Type", "application/json")
		}
		if p.refuse != "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":%q,"error_description":"it said no"}`, p.refuse)
			return
		}
		answer := map[string]any{"access_token": "an-access-token", "token_type": "Bearer"}
		if p.idToken != "" {
			answer["id_token"] = p.idToken
		}
		json.NewEncoder(w).Encode(answer)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.asked = append(p.asked, r.URL.Path)
		p.bearer = r.Header.Get("Authorization")
		body, ok := p.answers[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body)
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

// social logs in with p, through read.
func (p *provider) social(read func(context.Context, Provider, Get, []byte) (Identity, error)) *Social {
	return p.with(Provider{
		Name:     "a-provider",
		AuthURL:  p.URL + "/authorize",
		TokenURL: p.URL + "/token",
		Scopes:   []string{"email"},
		UserURL:  p.URL + "/user",
		Read:     read,
	})
}

// with logs in with one of the written providers, at p's address.
func (p *provider) with(written Provider) *Social {
	written.AuthURL, written.TokenURL = p.URL+"/authorize", p.URL+"/token"
	if written.UserURL != "" {
		written.UserURL = p.URL + "/user"
	}
	return &Social{
		Provider:     written,
		ClientID:     "an-id",
		ClientSecret: "a-secret",
		RedirectURL:  "https://example.com/auth/callback",
	}
}

// idToken is a JWT of claims, signed with nothing: tug never checks the
// signature of a token the token endpoint handed it.
func idToken(claims string) string {
	return "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".a-signature"
}

// start sends the browser to the provider and returns the URL it was sent
// to, with what Start kept in the session.
func start(t *testing.T, b *browser, so *Social) (sent string, kept map[string]any) {
	t.Helper()
	b.request("GET", "/auth/"+so.Provider.Name, func(s *session.Session, _ *http.Request) {
		var err error
		if sent, err = so.Start(s); err != nil {
			t.Fatal(err)
		}
		kept, _ = s.Get(socialKey).(map[string]any)
	})
	return sent, kept
}

// back is the browser coming back from the provider, with the state it
// carried and a code, changed by change.
func back(t *testing.T, b *browser, so *Social, sent string, change func(url.Values)) (Identity, error) {
	t.Helper()
	u, err := url.Parse(sent)
	if err != nil {
		t.Fatal(err)
	}
	q := url.Values{"state": {u.Query().Get("state")}, "code": {"a-code"}}
	if change != nil {
		change(q)
	}
	var id Identity
	b.request("GET", "/auth/callback?"+q.Encode(), func(s *session.Session, r *http.Request) {
		id, err = so.Finish(r.Context(), s, q)
	})
	return id, err
}

// logIn is both requests of a login that goes through.
func logIn(t *testing.T, b *browser, so *Social) (Identity, error) {
	t.Helper()
	sent, _ := start(t, b, so)
	return back(t, b, so, sent, nil)
}

func TestALoginWithAnotherSiteAsksTheProviderWithPKCE(t *testing.T) {
	p := newProvider(t)
	p.answers["/user"] = `{"sub":"1234","email":"ann@example.com","email_verified":true,"name":"Ann"}`
	so := p.social(nil)
	sent, kept := start(t, newBrowser(t), so)

	u, err := url.Parse(sent)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if got, want := u.Path, "/authorize"; got != want {
		t.Errorf("sent the browser to %q, not %q", got, want)
	}
	for _, c := range []struct{ key, want string }{
		{"response_type", "code"},
		{"client_id", "an-id"},
		{"redirect_uri", "https://example.com/auth/callback"},
		{"scope", "email"},
		{"code_challenge_method", "S256"},
	} {
		if got := q.Get(c.key); got != c.want {
			t.Errorf("asked with %s=%q, not %q", c.key, got, c.want)
		}
	}
	// The challenge the provider sees is the hash of the verifier, which
	// stays in the session: a code taken on the way back is no use without
	// the browser that asked for it.
	verifier, _ := kept["verifier"].(string)
	if len(verifier) < 43 {
		t.Fatalf("kept a verifier of %d characters, where PKCE's shortest is 43", len(verifier))
	}
	sum := sha256.Sum256([]byte(verifier))
	if got, want := q.Get("code_challenge"), b64url(sum[:]); got != want {
		t.Errorf("the challenge is %q, not the verifier's hash %q", got, want)
	}
	if q.Get("code_challenge") == verifier {
		t.Error("the challenge is the verifier itself")
	}
	if state, _ := kept["state"].(string); q.Get("state") != state || state == "" {
		t.Errorf("asked with state %q, where the session kept %q", q.Get("state"), state)
	}
}

func TestALoginWithAnotherSiteReadsWhoComesBack(t *testing.T) {
	p := newProvider(t)
	p.answers["/user"] = `{"sub":"1234","email":"ann@example.com","email_verified":true,"name":"Ann","picture":"https://example.com/ann.jpg"}`
	so := p.social(nil)

	id, err := logIn(t, newBrowser(t), so)
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{
		Provider: "a-provider", Subject: "1234", Email: "ann@example.com", Verified: true,
		Name: "Ann", Picture: "https://example.com/ann.jpg", Token: "an-access-token",
	}
	if id != want {
		t.Errorf("read %+v, not %+v", id, want)
	}
	// The exchange proves the app, and the browser, and asks for nothing
	// the person didn't come back with.
	for _, c := range []struct{ key, want string }{
		{"grant_type", "authorization_code"},
		{"code", "a-code"},
		{"client_id", "an-id"},
		{"client_secret", "a-secret"},
		{"redirect_uri", "https://example.com/auth/callback"},
	} {
		if got := p.form.Get(c.key); got != c.want {
			t.Errorf("swapped the code with %s=%q, not %q", c.key, got, c.want)
		}
	}
	if p.form.Get("code_verifier") == "" {
		t.Error("swapped the code without the verifier")
	}
	if p.accepted != "application/json" {
		t.Errorf("asked for the token as %q, where a provider answers a form without JSON asked for", p.accepted)
	}
	if p.bearer != "Bearer an-access-token" {
		t.Errorf("read who logged in with %q", p.bearer)
	}
}

func TestAStateIsAnsweredOnceWithinItsLifetime(t *testing.T) {
	defer func() { now = time.Now }()
	p := newProvider(t)
	p.answers["/user"] = `{"sub":"1234","email":"ann@example.com","email_verified":true}`
	so, b := p.social(nil), newBrowser(t)

	sent, _ := start(t, b, so)
	if _, err := back(t, b, so, sent, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := back(t, b, so, sent, nil); !errors.Is(err, errNoState) {
		t.Errorf("the same callback twice: %v", err)
	}

	// A state of someone else's, and none at all.
	sent, _ = start(t, b, so)
	if _, err := back(t, b, so, sent, func(q url.Values) { q.Set("state", "a state of another session's") }); !errors.Is(err, errWrongState) {
		t.Errorf("a state that isn't the session's: %v", err)
	}
	sent, _ = start(t, b, so)
	if _, err := back(t, b, so, sent, func(q url.Values) { q.Del("state") }); !errors.Is(err, errWrongState) {
		t.Errorf("a callback with no state: %v", err)
	}

	// One that waited too long, and one inside the lifetime.
	begin := time.Now()
	now = func() time.Time { return begin }
	sent, _ = start(t, b, so)
	now = func() time.Time { return begin.Add(stateFor) }
	if _, err := back(t, b, so, sent, nil); !errors.Is(err, errNoState) {
		t.Errorf("a callback ten minutes on: %v", err)
	}
	now = func() time.Time { return begin }
	sent, _ = start(t, b, so)
	now = func() time.Time { return begin.Add(stateFor - time.Second) }
	if _, err := back(t, b, so, sent, nil); err != nil {
		t.Errorf("a callback just inside ten minutes: %v", err)
	}

	// A provider the session never started a login with.
	sent, _ = start(t, b, so)
	now = time.Now
	other := p.social(nil)
	other.Provider.Name = "another-provider"
	if _, err := back(t, b, other, sent, nil); !errors.Is(err, errNoState) {
		t.Errorf("another provider's callback: %v", err)
	}
}

func TestLoginForgetsALoginWithAnotherSiteThatWasStarted(t *testing.T) {
	p := newProvider(t)
	p.answers["/user"] = `{"sub":"1234"}`
	so, b := p.social(nil), newBrowser(t)

	sent, _ := start(t, b, so)
	b.request("POST", "/login", func(s *session.Session, _ *http.Request) {
		Login(s, "7", "a password hash")
	})
	if _, err := back(t, b, so, sent, nil); !errors.Is(err, errNoState) {
		t.Errorf("a callback after a login of its own: %v", err)
	}
}

func TestAPersonSayingNoAtTheProviderIsNoFailure(t *testing.T) {
	p := newProvider(t)
	so, b := p.social(nil), newBrowser(t)

	sent, _ := start(t, b, so)
	if _, err := back(t, b, so, sent, func(q url.Values) {
		q.Del("code")
		q.Set("error", "access_denied")
	}); !errors.Is(err, ErrDenied) {
		t.Errorf("the person pressing cancel: %v", err)
	}

	// Any other refusal is the app's to log, and names what was said.
	sent, _ = start(t, b, so)
	_, err := back(t, b, so, sent, func(q url.Values) {
		q.Del("code")
		q.Set("error", "invalid_scope")
	})
	if err == nil || !strings.Contains(err.Error(), "invalid_scope") {
		t.Errorf("a provider that refused: %v", err)
	}
	if errors.Is(err, ErrDenied) {
		t.Error("a refusal that isn't the person's reads as the person's")
	}

	// A refusal carrying a state that isn't the session's is no refusal to
	// act on: the state is checked first.
	sent, _ = start(t, b, so)
	if _, err := back(t, b, so, sent, func(q url.Values) {
		q.Del("code")
		q.Set("error", "access_denied")
		q.Set("state", "someone else's")
	}); !errors.Is(err, errWrongState) {
		t.Errorf("a refusal of another session's: %v", err)
	}

	// Neither a code nor an error.
	sent, _ = start(t, b, so)
	if _, err := back(t, b, so, sent, func(q url.Values) { q.Del("code") }); err == nil || !strings.Contains(err.Error(), "neither a code") {
		t.Errorf("a callback with nothing in it: %v", err)
	}
}

func TestAProviderThatWontSwapTheCodeIsAnError(t *testing.T) {
	p := newProvider(t)
	so, b := p.social(nil), newBrowser(t)

	p.refuse = "invalid_grant"
	_, err := logIn(t, b, so)
	if err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Errorf("a code the provider wouldn't swap: %v", err)
	}

	// An answer that isn't JSON at all says what the provider said.
	p.refuse, p.asJSON = "", false
	p.answers["/token"] = "not JSON"
	if _, err := logIn(t, b, so); err == nil {
		t.Error("a token endpoint answering nonsense went through")
	}
}

func TestAnIdentityIsTheProvidersOwnNameForThePerson(t *testing.T) {
	p := newProvider(t)
	so, b := p.with(Google), newBrowser(t)

	// Google's identity is in the id_token, so nothing of its own is read.
	p.idToken = idToken(`{"sub":"1234","email":"ann@example.com","email_verified":true,"name":"Ann"}`)
	id, err := logIn(t, b, so)
	if err != nil {
		t.Fatal(err)
	}
	if id.Provider != "google" || id.Subject != "1234" || id.Email != "ann@example.com" || !id.Verified {
		t.Errorf("read %+v from the id_token", id)
	}
	if len(p.asked) != 0 {
		t.Errorf("read %v of the provider's, where the id_token said who it was", p.asked)
	}

	// An email the provider doesn't call verified, or says nothing of, is
	// not verified: an app makes no account from it.
	for _, said := range []string{`"email_verified":false`, `"email_verified":"false"`, `"name":"Ann"`} {
		p.idToken = idToken(`{"sub":"1234","email":"ann@example.com",` + said + `}`)
		if id, err := logIn(t, b, so); err != nil || id.Verified {
			t.Errorf("with %s: verified %v, %v", said, id.Verified, err)
		}
	}
	// And one it says is, however it writes it.
	p.idToken = idToken(`{"sub":"1234","email":"ann@example.com","email_verified":"true"}`)
	if id, err := logIn(t, b, so); err != nil || !id.Verified {
		t.Errorf(`with "true" as a string: verified %v, %v`, id.Verified, err)
	}

	// A provider that names nobody.
	p.idToken = idToken(`{"email":"ann@example.com"}`)
	if _, err := logIn(t, b, so); err == nil || !strings.Contains(err.Error(), "without naming them") {
		t.Errorf("an identity with no subject: %v", err)
	}

	// An id_token that isn't one.
	p.idToken = "not a JWT"
	if _, err := logIn(t, b, so); err == nil || !strings.Contains(err.Error(), "id_token") {
		t.Errorf("an id_token that isn't a JWT: %v", err)
	}
}

func TestGitHubReadsItsOwnAnswerForTheAddressesItKeepsApart(t *testing.T) {
	p := newProvider(t)
	so, b := p.with(GitHub), newBrowser(t)
	// GitHub's own email is empty for one the person keeps private, and
	// its name for an account that never set one.
	p.answers["/user"] = `{"id":1234,"login":"ann","name":"","email":null,"avatar_url":"https://example.com/ann.png"}`
	p.answers["/user/emails"] = `[{"email":"other@example.com","primary":false,"verified":true},
		{"email":"ann@example.com","primary":true,"verified":true},
		{"email":"new@example.com","primary":false,"verified":false}]`

	id, err := logIn(t, b, so)
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{
		Provider: "github", Subject: "1234", Email: "ann@example.com", Verified: true,
		Name: "ann", Picture: "https://example.com/ann.png", Token: "an-access-token",
	}
	if id != want {
		t.Errorf("read %+v, not %+v", id, want)
	}
	if got, want := p.asked, []string{"/user", "/user/emails"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("read %v, not %v", got, want)
	}

	// A name it has is the name, and the subject is the ID either way: a
	// login the person can change isn't who they are.
	p.answers["/user"] = `{"id":1234,"login":"ann-again","name":"Ann"}`
	if id, err := logIn(t, b, so); err != nil || id.Name != "Ann" || id.Subject != "1234" {
		t.Errorf("read %+v after a rename, %v", id, err)
	}

	// With no verified address, there's no address: an app makes no
	// account, and finds one by the subject alone.
	p.answers["/user/emails"] = `[{"email":"ann@example.com","primary":true,"verified":false}]`
	if id, err := logIn(t, b, so); err != nil || id.Email != "" || id.Verified {
		t.Errorf("read %+v where nothing was verified, %v", id, err)
	}
}

func TestAProviderWithNeitherAnIdTokenNorAnEndpointIsAnError(t *testing.T) {
	p := newProvider(t)
	so := p.social(nil)
	so.Provider.UserURL = ""
	if _, err := logIn(t, newBrowser(t), so); err == nil || !strings.Contains(err.Error(), "UserURL") {
		t.Errorf("a provider that says nothing of who logged in: %v", err)
	}
}

func TestSocialSaysWhatTheAppGotWrong(t *testing.T) {
	p := newProvider(t)
	for _, c := range []struct {
		wrong  string
		break_ func(*Social)
	}{
		{"Provider", func(so *Social) { so.Provider.Name = "" }},
		{"AuthURL", func(so *Social) { so.Provider.AuthURL = "" }},
		{"ClientID", func(so *Social) { so.ClientID = "" }},
		{"ClientSecret", func(so *Social) { so.ClientSecret = "" }},
		{"RedirectURL", func(so *Social) { so.RedirectURL = "" }},
	} {
		so := p.social(nil)
		c.break_(so)
		b := newBrowser(t)
		var err error
		b.request("GET", "/auth", func(s *session.Session, _ *http.Request) { _, err = so.Start(s) })
		if err == nil {
			t.Errorf("Start with no %s went through", c.wrong)
		}
		b.request("GET", "/auth/callback", func(s *session.Session, r *http.Request) {
			_, err = so.Finish(r.Context(), s, url.Values{})
		})
		if err == nil {
			t.Errorf("Finish with no %s went through", c.wrong)
		}
	}
}

func TestStartNeedsASession(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Start with no session didn't panic")
		}
	}()
	newProvider(t).social(nil).Start(nil)
}
