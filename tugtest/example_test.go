package tugtest_test

import (
	"net/http"
	"testing"

	"github.com/cuonggt/tug"
	"github.com/cuonggt/tug/inertia"
	"github.com/cuonggt/tug/tugtest"
)

// A test of an app's pages: New makes a client of the app, as Inertia's in
// a browser is, which keeps its cookies, the page it's on and its props,
// and Prop reads a prop into its Go type.
func ExampleNew() {
	// The test's own, as in func TestHomePage(t *testing.T).
	var t *testing.T

	pages, err := inertia.New(inertia.Config{Template: `<body>{{ .Inertia }}</body>`, Version: "1"})
	if err != nil {
		t.Fatal(err)
	}
	app := tug.New(tug.Config{Inertia: pages})
	app.Get("/", func(c *tug.Ctx) error {
		return c.Inertia("Home", inertia.Props{"title": "Hello"})
	})

	c := tugtest.New(t, app)
	r := c.Get("/")
	if r.Code != http.StatusOK || r.Page.Component != "Home" || tugtest.Prop[string](r, "title") != "Hello" {
		t.Errorf("the home page: %v", r)
	}
}
