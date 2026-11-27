package tug_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/cuonggt/tug"
	"github.com/cuonggt/tug/auth"
	"github.com/cuonggt/tug/inertia"
	"github.com/cuonggt/tug/session"
)

// An App is its routes, and an http.Handler: Run serves it, and a test, or
// another server, hands it a request.
func Example() {
	app := tug.New()
	app.Get("/hello/{name}", func(c *tug.Ctx) error {
		return c.String(http.StatusOK, "Hello, "+c.Param("name"))
	})

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest("GET", "/hello/Ann", nil))
	fmt.Println(rec.Code, rec.Body)
	// Output: 200 Hello, Ann
}

// A page is declared with the type of its props, which tug gen writes as
// TypeScript for its component, so the two agree; Render takes props of
// that type alone.
func ExamplePage() {
	type ArticleProps struct {
		Title string `json:"title"`
	}
	show := tug.Page[ArticleProps]("Articles/Show")

	pages, err := inertia.New(inertia.Config{Template: `<body>{{ .Inertia }}</body>`, Version: "1"})
	if err != nil {
		panic(err)
	}
	app := tug.New(tug.Config{Inertia: pages})
	app.Get("/articles/{id}", func(c *tug.Ctx) error {
		return show.Render(c, ArticleProps{Title: "Hello"})
	})

	// A visit from Inertia's client, which gets the page as JSON.
	req := httptest.NewRequest("GET", "/articles/1", nil)
	req.Header.Set("X-Inertia", "true")
	req.Header.Set("X-Inertia-Version", "1")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	var page inertia.Page
	json.Unmarshal(rec.Body.Bytes(), &page)
	fmt.Println(page.Component, page.Props["title"])
	// Output: Articles/Show Hello
}

// Bind fills a struct from the request: its body, then its query, then its
// path, so the URL wins.
func ExampleCtx_Bind() {
	type Search struct {
		Category string `path:"category"`
		Query    string `query:"q"`
		Page     int    `query:"page"`
	}
	app := tug.New()
	app.Get("/posts/{category}", func(c *tug.Ctx) error {
		var s Search
		if err := c.Bind(&s); err != nil {
			return err
		}
		return c.String(http.StatusOK, fmt.Sprintf("%+v", s))
	})

	for _, target := range []string{"/posts/news?q=go&page=2", "/posts/news?page=two"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	// Output:
	// 200 {Category:news Query:go Page:2}
	// 400 page must be a whole number
}

// BindValid binds the request and checks it by its validate tags. A form
// that doesn't pass goes back to its page with the errors, by the session;
// an API's client, or an app without sessions, gets a 422 that lists them.
func ExampleCtx_BindValid() {
	type PostInput struct {
		Title string `json:"title" validate:"required,max=20"`
	}
	app := tug.New()
	app.Post("/posts", func(c *tug.Ctx) error {
		var in PostInput
		if err := c.BindValid(&in); err != nil {
			return err
		}
		return c.String(http.StatusCreated, "made "+in.Title)
	})

	for _, body := range []string{`{"title":"Hello"}`, `{"title":""}`} {
		req := httptest.NewRequest("POST", "/posts", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	// Output:
	// 201 made Hello
	// 422 {"errors":{"title":"title is required"},"message":"title is required"}
}

// A flash key declared with its value's type, which tug gen gives the
// frontend, is shown by the next page: the one a redirect leads to, here,
// as the session carries it there.
func ExampleFlash() {
	success := tug.Flash[string]("success")

	pages, err := inertia.New(inertia.Config{Template: `<body>{{ .Inertia }}</body>`, Version: "1"})
	if err != nil {
		panic(err)
	}
	// An app's keys come from APP_KEY, by session.KeysFromEnv.
	sessions, err := session.New(session.Config{Keys: [][]byte{make([]byte, 32)}})
	if err != nil {
		panic(err)
	}
	app := tug.New(tug.Config{Inertia: pages, Session: sessions})
	app.Post("/posts", func(c *tug.Ctx) error {
		success.Set(c, "Post created")
		return c.Redirect("/posts/1")
	})
	app.Get("/posts/1", func(c *tug.Ctx) error { return c.Inertia("Posts/One", nil) })

	visit := func(method, target string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, nil)
		req.Header.Set("X-Inertia", "true")
		req.Header.Set("X-Inertia-Version", "1")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		return rec
	}
	posted := visit("POST", "/posts", nil)
	fmt.Println(posted.Code, posted.Header().Get("Location"))
	var page inertia.Page
	json.Unmarshal(visit("GET", "/posts/1", posted.Result().Cookies()).Body.Bytes(), &page)
	fmt.Println(page.Flash)
	// Output:
	// 303 /posts/1
	// map[success:Post created]
}

// A group is a prefix and middleware of its own, which wraps its routes
// alone.
func ExampleRouter_Group() {
	adminsOnly := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Admin") != "yes" {
				http.Error(w, "admins only", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	app := tug.New()
	app.Get("/", func(c *tug.Ctx) error { return c.String(http.StatusOK, "home") })
	admin := app.Group("/admin", adminsOnly)
	admin.Get("/users", func(c *tug.Ctx) error { return c.String(http.StatusOK, "the users") })

	for _, req := range []*http.Request{
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRequest("GET", "/admin/users", nil),
		func() *http.Request {
			r := httptest.NewRequest("GET", "/admin/users", nil)
			r.Header.Set("X-Admin", "yes")
			return r
		}(),
	} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	// Output:
	// 200 home
	// 403 admins only
	// 200 the users
}

// Limit counts each request a try, by a key of it, here the address it
// came from, and answers those over the limit with a 429, Retry-After
// saying when to try again.
func ExampleLimit() {
	searches := &auth.Throttle{Name: "searches", Max: 2, Window: time.Minute}
	app := tug.New()
	app.Get("/search", tug.Limit(searches, (*tug.Ctx).IP, func(c *tug.Ctx) error {
		return c.String(http.StatusOK, "results")
	}))

	for range 3 {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", "/search", nil))
		fmt.Println(rec.Code, rec.Header().Get("Retry-After") != "")
	}
	// Output:
	// 200 false
	// 200 false
	// 429 true
}

// SignedURL makes a link that only the app could have, until it expires,
// and Signed lets only such a link through to its route, as an
// invitation's mailed to someone.
func ExampleSigned() {
	app := tug.New(tug.Config{URL: "https://example.com", Keys: [][]byte{make([]byte, 32)}})
	app.Get("/invitations/{id}", tug.Signed(func(c *tug.Ctx) error {
		return c.String(http.StatusOK, "invitation "+c.Param("id"))
	})).Name("invitations.accept")

	link, err := app.SignedURL("invitations.accept", time.Now().Add(time.Hour), 7)
	if err != nil {
		panic(err)
	}
	for _, target := range []string{link, "https://example.com/invitations/7", strings.Replace(link, "/7?", "/8?", 1)} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		fmt.Println(rec.Code)
	}
	// Output:
	// 200
	// 403
	// 403
}

// Paginate is a page of a list, by ?page, from the app's own count and
// fetch, as SQL's COUNT and LIMIT and OFFSET would answer them.
func ExamplePaginate() {
	posts := []string{"one", "two", "three", "four", "five"}
	app := tug.New()
	app.Get("/posts", func(c *tug.Ctx) error {
		page, err := tug.Paginate(c, 2,
			func() (int, error) { return len(posts), nil },
			func(limit, offset int) ([]string, error) { return posts[offset:min(offset+limit, len(posts))], nil })
		if err != nil {
			return err
		}
		fmt.Println(page.Data, page.CurrentPage, page.LastPage, *page.NextPageURL)
		return c.JSON(http.StatusOK, page)
	})

	app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/posts?page=2", nil))
	// Output: [three four] 2 3 /posts?page=3
}

// Events answers with server-sent events, each as the handler sends it,
// until it returns, the client goes, or the app shuts down.
func ExampleCtx_Events() {
	app := tug.New()
	app.Get("/progress", func(c *tug.Ctx) error {
		return c.Events(func(ctx context.Context, send func(tug.Event) error) error {
			for _, done := range []int{50, 100} {
				if err := send(tug.Event{Name: "progress", Data: done}); err != nil {
					return err
				}
			}
			return nil
		})
	})

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest("GET", "/progress", nil))
	fmt.Println(rec.Header().Get("Content-Type"))
	fmt.Print(rec.Body)
	// Output:
	// text/event-stream
	// event: progress
	// data: 50
	//
	// event: progress
	// data: 100
}
