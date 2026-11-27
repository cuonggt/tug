package vite_test

import (
	"fmt"
	"testing/fstest"

	"github.com/cuonggt/tug/vite"
)

// Tags are what a page's head loads an entry with: from the build's
// manifest, its script, its styles and the chunks it imports, each with
// the response's nonce, which middleware.CSP makes; or from the dev
// server, while it runs.
func ExampleVite_Tags() {
	build := fstest.MapFS{".vite/manifest.json": {Data: []byte(`{
		"resources/js/app.tsx": {
			"file": "assets/app-4ed993c7.js",
			"src": "resources/js/app.tsx",
			"isEntry": true,
			"css": ["assets/app-5c8b1f2e.css"]
		}
	}`)}}
	assets, err := vite.New(vite.Config{Build: build})
	if err != nil {
		panic(err)
	}
	tags, err := assets.Tags("r4nd0m", "resources/js/app.tsx")
	if err != nil {
		panic(err)
	}
	fmt.Println(tags)
	// Output: <link rel="stylesheet" href="/build/assets/app-5c8b1f2e.css"><script type="module" src="/build/assets/app-4ed993c7.js" nonce="r4nd0m"></script>
}
