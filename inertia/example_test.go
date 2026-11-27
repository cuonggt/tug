package inertia_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/cuonggt/tug/inertia"
)

// Pages on a plain ServeMux: a first visit gets the root template's HTML,
// with the page object in it for the client to start from, and each visit
// after it, made by Inertia's client, the page object alone, as JSON.
func Example() {
	pages, err := inertia.New(inertia.Config{Template: `<body>{{ .Inertia }}</body>`, Version: "1"})
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /posts", pages.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages.Render(w, r, "Posts/Index", inertia.Props{"posts": []string{"Hello"}})
	})))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/posts", nil))
	fmt.Println(rec.Body)

	req := httptest.NewRequest("GET", "/posts", nil)
	req.Header.Set("X-Inertia", "true")
	req.Header.Set("X-Inertia-Version", "1")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	fmt.Println(rec.Body)
	// Output:
	// <body><script data-page="app" type="application/json">{"component":"Posts/Index","props":{"errors":{},"posts":["Hello"]},"url":"/posts","version":"1"}</script><div id="app"></div></body>
	// {"component":"Posts/Index","props":{"errors":{},"posts":["Hello"]},"url":"/posts","version":"1"}
}

// A first visit leaves out a deferred prop, which the client asks for as
// soon as the page is shown, and an optional one, which it asks for by
// name alone; a partial reload gets the props it names and no other. A
// merged prop is one the client adds to what it has, as a list a page
// loads more of.
func Example_partialReload() {
	pages, err := inertia.New(inertia.Config{Template: `<body>{{ .Inertia }}</body>`, Version: "1"})
	if err != nil {
		panic(err)
	}
	handler := pages.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages.Render(w, r, "Dashboard", inertia.Props{
			"user":   "Ann",
			"stats":  inertia.Defer(func() (int, error) { return 42, nil }),
			"report": inertia.Optional(func() (string, error) { return "a long report", nil }),
			"posts":  inertia.Merge([]string{"one", "two"}),
		})
	}))
	visit := func(only string) inertia.Page {
		req := httptest.NewRequest("GET", "/dashboard", nil)
		req.Header.Set("X-Inertia", "true")
		req.Header.Set("X-Inertia-Version", "1")
		if only != "" {
			req.Header.Set("X-Inertia-Partial-Component", "Dashboard")
			req.Header.Set("X-Inertia-Partial-Data", only)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var page inertia.Page
		json.Unmarshal(rec.Body.Bytes(), &page)
		return page
	}

	first := visit("")
	fmt.Println(first.Props, first.DeferredProps, first.MergeProps)
	fmt.Println(visit("stats").Props)
	fmt.Println(visit("report").Props)
	// Output:
	// map[errors:map[] posts:[one two] user:Ann] map[default:[stats]] [posts]
	// map[errors:map[] stats:42]
	// map[errors:map[] report:a long report]
}
