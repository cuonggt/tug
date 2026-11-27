package ssr_test

import (
	"io/fs"
	"log"

	"github.com/cuonggt/tug"
	"github.com/cuonggt/tug/inertia"
	"github.com/cuonggt/tug/ssr"
)

// A Server runs the app's SSR bundle with Node, beside the app, and a
// Gateway, an inertia.Renderer, has each first visit's page rendered by it:
// by Vite's dev server instead, while it runs, and by none, so in the
// browser, before the first build.
func ExampleServer() {
	// The build's bundle, embedded, as the starters' //go:embed all:ssr.
	var bundle fs.FS

	server := &ssr.Server{Bundle: bundle}
	pages, err := inertia.New(inertia.Config{
		Template: `<html><head>{{ .InertiaHead }}</head><body>{{ .Inertia }}</body></html>`,
		SSR:      &ssr.Gateway{Server: server},
	})
	if err != nil {
		log.Fatal(err)
	}
	app := tug.New(tug.Config{Inertia: pages})
	app.Go(server.Run) // Node starts with the app, and stops with it
	log.Fatal(app.Run())
}
