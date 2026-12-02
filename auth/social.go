package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cuonggt/tug/session"
)

// Social logs users in with an account they have somewhere else: Google's,
// GitHub's, or another provider's, by OAuth 2.0's authorization code flow
// with PKCE.
//
// Logging in takes two requests. The first's Start keeps a state and a code
// verifier in the session, and returns the provider's own URL to send the
// browser to; the provider asks the person, and sends the browser back to
// RedirectURL with a code. The second's Finish checks the state the
// provider sent back against the session's, swaps the code for a token, and
// returns the Identity the provider says the token belongs to. A state is
// answered once, within Lifetime, and Login forgets one that wasn't.
//
// Whose account an identity is stays the app's to keep, as its users are.
// Identity.Subject is the provider's own name for the person, which
// outlives a change of their email, and is what an app finds them by; the
// email never is. An app that makes an account from an identity makes
// none for an email the provider doesn't call verified, and none for an
// email that has an account already, since a provider's word about an
// address its owner never showed this app is no way into the account that
// was made with it.
type Social struct {
	// Provider is the site people log in with: Google, GitHub, or an
	// app's own.
	Provider Provider

	// ClientID and ClientSecret are what the provider gave the app when it
	// was registered there.
	ClientID, ClientSecret string

	// RedirectURL is the app's own address the provider sends the browser
	// back to, which has to be one the app registered with it: the
	// absolute URL of the route Finish answers, as tug's
	// Routes.AbsoluteURL builds.
	RedirectURL string

	// Scopes are asked for in place of the Provider's own, for an app that
	// wants more of the provider than an identity.
	Scopes []string

	// Lifetime is how long a state waits for its answer: ten minutes
	// unless set, since the person reads the provider's page in between.
	Lifetime time.Duration

	// Client makes the requests to the provider: http.DefaultClient unless
	// set.
	Client *http.Client
}

// Provider is a site people log in with. Google and GitHub are written,
// and an app's own is a Provider of its own.
type Provider struct {
	// Name is the provider as the app names it, "google" or "github",
	// which it keeps beside each identity, and which Start keeps in the
	// session, so one provider's callback can't finish another's login.
	Name string

	// AuthURL is where the browser is sent to ask the person, and TokenURL
	// where the code is swapped for a token.
	AuthURL, TokenURL string

	// Scopes are asked for unless the Social asks for its own: enough for
	// an identity.
	Scopes []string

	// UserURL is the provider's own endpoint for who a token belongs to,
	// which Read fetches. A provider with OpenID Connect needs none, its
	// identity being in the id_token, and is read from it if it sends one
	// anyway.
	UserURL string

	// Read reads who the token belongs to, from claims, the id_token's,
	// when the provider sent one, and from whatever of its own endpoints
	// it needs, which get fetches with the token. Nil reads OpenID
	// Connect's own claims, from the id_token or from UserURL.
	Read func(ctx context.Context, p Provider, get Get, claims []byte) (Identity, error)
}

// Get fetches one of a provider's endpoints with the access token and
// returns its body, which a Provider's Read is given.
type Get func(url string) ([]byte, error)

// Identity is who a provider says logged in.
type Identity struct {
	// Provider is the Provider's Name.
	Provider string

	// Subject is the provider's own name for the person, and what an app
	// keeps: it outlives a change of their email or their username, which
	// neither does. It is never empty.
	Subject string

	// Email is the address the provider has for them, which can be empty,
	// and Verified whether the provider says it has been verified. An app
	// that makes accounts makes none for an identity that isn't verified,
	// nor one whose Email it can't see.
	Email    string
	Verified bool

	// Name is the person's name and Picture a link to their photo, each
	// whatever the provider gave, and either can be empty.
	Name, Picture string

	// Token is the access token the provider gave, for an app that asked
	// for scopes of its own and goes on to use them.
	Token string
}

// Google logs users in with their Google account, by OpenID Connect: the
// identity is in the id_token its token endpoint answers with, so no
// request of its own reads it.
var Google = Provider{
	Name:     "google",
	AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
	TokenURL: "https://oauth2.googleapis.com/token",
	Scopes:   []string{"openid", "email", "profile"},
}

// GitHub logs users in with their GitHub account. It has no OpenID
// Connect, so the identity comes from its API, and the email from the
// addresses endpoint, an account's own being empty for one the person
// keeps private.
var GitHub = Provider{
	Name:     "github",
	AuthURL:  "https://github.com/login/oauth/authorize",
	TokenURL: "https://github.com/login/oauth/access_token",
	Scopes:   []string{"read:user", "user:email"},
	UserURL:  "https://api.github.com/user",
	Read:     githubIdentity,
}

const (
	// socialKey is the session key of the login with another site the
	// session started.
	socialKey = "tug.auth.social"

	// stateFor is how long a state waits for its answer, unless
	// Social.Lifetime says: longer than a passkey's challenge, since the
	// person reads the provider's page in between.
	stateFor = 10 * time.Minute

	// answerLimit is how much of a provider's answer is read.
	answerLimit = 1 << 20
)

// ErrDenied is the error of a Finish whose provider says the person said
// no: they pressed cancel on its page, or kept back what the app asked
// for. Nothing went wrong, so an app says nothing went wrong.
var ErrDenied = errors.New("auth: the person said no at the provider")

var (
	errNoState = errors.New("auth: no login with another site was started in this session, or it waited too long")

	errWrongState = errors.New("auth: the state the provider sent back isn't this session's")
)

// Start keeps a state and a code verifier in s, and returns the provider's
// URL to send the browser to, which asks the person to log in and sends
// them back to RedirectURL.
func (so *Social) Start(s *session.Session) (string, error) {
	if s == nil {
		panic("auth: Start needs a session; set tug's Config.Session")
	}
	if err := so.check(); err != nil {
		return "", err
	}
	u, err := url.Parse(so.Provider.AuthURL)
	if err != nil {
		return "", fmt.Errorf("auth: %s's AuthURL: %w", so.Provider.Name, err)
	}
	// The verifier is 43 characters, the shortest PKCE takes, and the
	// challenge its SHA-256: a provider that sees the challenge can't make
	// the verifier, so a code taken on its way back is no use without the
	// session that asked for it.
	verifier := b64url(randomBytes(32))
	sum := sha256.Sum256([]byte(verifier))
	state := rand.Text()
	s.Set(socialKey, map[string]any{
		"provider": so.Provider.Name,
		"state":    state,
		"verifier": verifier,
		"at":       now().Unix(),
	})
	scopes := so.Scopes
	if len(scopes) == 0 {
		scopes = so.Provider.Scopes
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", so.ClientID)
	q.Set("redirect_uri", so.RedirectURL)
	q.Set("scope", strings.Join(scopes, " "))
	q.Set("state", state)
	q.Set("code_challenge", b64url(sum[:]))
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Finish checks what the provider sent the browser back with, q, the
// callback's query, against what Start kept in s, swaps its code for a
// token, and returns who the provider says logged in. ErrDenied is the
// person saying no at the provider, and not a failure.
func (so *Social) Finish(ctx context.Context, s *session.Session, q url.Values) (Identity, error) {
	if err := so.check(); err != nil {
		return Identity{}, err
	}
	name := so.Provider.Name
	// Taken first, and whatever comes of it: a state answers once, so a
	// code that arrives twice is a code that fails the second time.
	state, verifier, err := takeState(s, name, so.lifetime())
	if err != nil {
		return Identity{}, err
	}
	if sent := q.Get("state"); subtle.ConstantTimeCompare([]byte(sent), []byte(state)) != 1 {
		return Identity{}, errWrongState
	}
	// A provider that refused says so in place of a code, with the state
	// it was given, which is why the error is read after it.
	if refused := q.Get("error"); refused != "" {
		if refused == "access_denied" {
			return Identity{}, ErrDenied
		}
		return Identity{}, fmt.Errorf("auth: %s refused the login: %q %q", name, refused, q.Get("error_description"))
	}
	code := q.Get("code")
	if code == "" {
		return Identity{}, fmt.Errorf("auth: %s sent the browser back with neither a code nor an error", name)
	}
	token, claims, err := so.exchange(ctx, code, verifier)
	if err != nil {
		return Identity{}, err
	}
	read := so.Provider.Read
	if read == nil {
		read = openIDIdentity
	}
	id, err := read(ctx, so.Provider, so.getter(ctx, token), claims)
	if err != nil {
		return Identity{}, err
	}
	if id.Subject == "" {
		return Identity{}, fmt.Errorf("auth: %s said who logged in without naming them", name)
	}
	id.Provider, id.Token = name, token
	return id, nil
}

// exchange swaps the code for an access token, and returns it with the
// claims of the id_token the provider sent, if it sent one.
func (so *Social) exchange(ctx context.Context, code, verifier string) (token string, claims []byte, err error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {so.RedirectURL},
		"client_id":     {so.ClientID},
		"client_secret": {so.ClientSecret},
		"code_verifier": {verifier},
	}
	name := so.Provider.Name
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, so.Provider.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", nil, fmt.Errorf("auth: asking %s for a token: %w", name, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// GitHub answers a form unless it's asked for JSON.
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "tug")
	resp, err := so.client().Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("auth: asking %s for a token: %w", name, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, answerLimit))
	if err != nil {
		return "", nil, fmt.Errorf("auth: reading %s's token: %w", name, err)
	}
	var answer struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return "", nil, fmt.Errorf("auth: reading %s's token, which answered %s: %w", name, resp.Status, err)
	}
	if answer.Error != "" {
		return "", nil, fmt.Errorf("auth: %s wouldn't swap the code for a token: %q %q", name, answer.Error, answer.Description)
	}
	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("auth: asking %s for a token: %s", name, resp.Status)
	}
	if answer.AccessToken == "" {
		return "", nil, fmt.Errorf("auth: %s answered the code with no access token", name)
	}
	if answer.IDToken != "" {
		if claims, err = claimsOf(answer.IDToken); err != nil {
			return "", nil, fmt.Errorf("auth: reading %s's id_token: %w", name, err)
		}
	}
	return answer.AccessToken, claims, nil
}

// claimsOf returns an id_token's claims, as JSON. The token came straight
// back from the provider's own token endpoint, over TLS, to a client that
// sent its secret, so checking its signature would say nothing the
// exchange hasn't: OpenID Connect asks for none of a token had that way,
// and tug reads the claims of a token had no other way.
func claimsOf(idToken string) ([]byte, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, errors.New("it isn't a JWT")
	}
	claims, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil, fmt.Errorf("its claims aren't base64url: %w", err)
	}
	return claims, nil
}

// getter returns the Get a Provider's Read is given: one of the provider's
// endpoints, fetched with the token.
func (so *Social) getter(ctx context.Context, token string) Get {
	return func(endpoint string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("auth: asking %s who logged in: %w", so.Provider.Name, err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "tug")
		resp, err := so.client().Do(req)
		if err != nil {
			return nil, fmt.Errorf("auth: asking %s who logged in: %w", so.Provider.Name, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("auth: asking %s who logged in: %s", so.Provider.Name, resp.Status)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, answerLimit))
		if err != nil {
			return nil, fmt.Errorf("auth: reading who %s says logged in: %w", so.Provider.Name, err)
		}
		return body, nil
	}
}

// openIDIdentity reads OpenID Connect's claims, from the id_token or, for
// a provider that sent none, from its UserURL.
func openIDIdentity(_ context.Context, p Provider, get Get, claims []byte) (Identity, error) {
	if len(claims) == 0 {
		if p.UserURL == "" {
			return Identity{}, fmt.Errorf("auth: %s sent no id_token, and has no UserURL to read who logged in from", p.Name)
		}
		var err error
		if claims, err = get(p.UserURL); err != nil {
			return Identity{}, err
		}
	}
	var c struct {
		Subject  string   `json:"sub"`
		Email    string   `json:"email"`
		Verified saidTrue `json:"email_verified"`
		Name     string   `json:"name"`
		Picture  string   `json:"picture"`
	}
	if err := json.Unmarshal(claims, &c); err != nil {
		return Identity{}, fmt.Errorf("auth: reading who %s says logged in: %w", p.Name, err)
	}
	return Identity{
		Subject:  c.Subject,
		Email:    c.Email,
		Verified: bool(c.Verified),
		Name:     c.Name,
		Picture:  c.Picture,
	}, nil
}

// githubIdentity reads GitHub's own answer, which is no OpenID Connect's.
func githubIdentity(_ context.Context, p Provider, get Get, _ []byte) (Identity, error) {
	body, err := get(p.UserURL)
	if err != nil {
		return Identity{}, err
	}
	var account struct {
		// The ID, never the login, which the person can change.
		ID     json.Number `json:"id"`
		Login  string      `json:"login"`
		Name   string      `json:"name"`
		Avatar string      `json:"avatar_url"`
	}
	if err := json.Unmarshal(body, &account); err != nil {
		return Identity{}, fmt.Errorf("auth: reading who %s says logged in: %w", p.Name, err)
	}
	id := Identity{Subject: account.ID.String(), Name: account.Name, Picture: account.Avatar}
	if id.Name == "" {
		id.Name = account.Login // an account that never set a name
	}
	// GitHub keeps the addresses apart from the account, and the account's
	// own is empty for one the person keeps private, so the verified
	// address comes from the endpoint that lists them.
	if body, err = get(strings.TrimSuffix(p.UserURL, "/") + "/emails"); err != nil {
		return Identity{}, err
	}
	var addresses []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.Unmarshal(body, &addresses); err != nil {
		return Identity{}, fmt.Errorf("auth: reading the addresses %s says are theirs: %w", p.Name, err)
	}
	for _, a := range addresses {
		if a.Verified && (a.Primary || id.Email == "") {
			id.Email, id.Verified = a.Email, true
			if a.Primary {
				break
			}
		}
	}
	return id, nil
}

// saidTrue is a provider's email_verified, which is a boolean in OpenID
// Connect and a string in some providers' answers, and false in neither
// when it's missing: a refusal is better than a wrong account.
type saidTrue bool

func (t *saidTrue) UnmarshalJSON(b []byte) error {
	switch s := strings.Trim(string(b), `"`); s {
	case "true":
		*t = true
	case "false", "null", "":
		*t = false
	default:
		return fmt.Errorf("%s is no yes or no", s)
	}
	return nil
}

// takeState returns the state and the verifier Start kept in s for
// provider, and forgets them: a state is answered once, rightly or not.
func takeState(s *session.Session, provider string, lifetime time.Duration) (state, verifier string, err error) {
	if s == nil {
		return "", "", errNoState
	}
	kept, _ := s.Get(socialKey).(map[string]any)
	s.Delete(socialKey)
	at, ok := unixTime(kept["at"])
	if kept["provider"] != provider || !ok || now().Sub(at) >= lifetime {
		return "", "", errNoState
	}
	state, _ = kept["state"].(string)
	verifier, _ = kept["verifier"].(string)
	if state == "" || verifier == "" {
		return "", "", errNoState
	}
	return state, verifier, nil
}

// check says what the app got wrong before any request goes out.
func (so *Social) check() error {
	switch {
	case so.Provider.Name == "":
		return errors.New("auth: Social needs a Provider, such as auth.Google")
	case so.Provider.AuthURL == "" || so.Provider.TokenURL == "":
		return fmt.Errorf("auth: provider %q needs an AuthURL and a TokenURL", so.Provider.Name)
	case so.ClientID == "" || so.ClientSecret == "":
		return fmt.Errorf("auth: %s needs the ClientID and ClientSecret it gave the app", so.Provider.Name)
	case so.RedirectURL == "":
		return fmt.Errorf("auth: %s needs a RedirectURL, the app's own address it sends the browser back to", so.Provider.Name)
	}
	return nil
}

func (so *Social) lifetime() time.Duration {
	if so.Lifetime > 0 {
		return so.Lifetime
	}
	return stateFor
}

func (so *Social) client() *http.Client {
	if so.Client != nil {
		return so.Client
	}
	return http.DefaultClient
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}
