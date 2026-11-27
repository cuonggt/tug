package migrate_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/cuonggt/tug/migrate"
)

// Load reads the app's migrations, a file each, named for when it was made
// and what it does, as tug migrate new names one, in the order of their
// names, each split at its -- down line into the change and what takes it
// back. Up runs those that haven't run, through a Store, as the starters'
// tables are.
func ExampleLoad() {
	migrations, err := migrate.Load(fstest.MapFS{
		"20261127090000_create_posts.sql":      {Data: []byte("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL);\n\n-- down\n\nDROP TABLE posts;\n")},
		"20261127093000_add_slug_to_posts.sql": {Data: []byte("ALTER TABLE posts ADD COLUMN slug TEXT;\n")},
		".gitkeep":                             {},
	})
	if err != nil {
		panic(err)
	}
	for _, m := range migrations {
		down := strings.TrimSpace(m.Down)
		if down == "" {
			down = "(none)"
		}
		fmt.Printf("%s\n  up: %s\n  down: %s\n", m.Name, strings.TrimSpace(m.Up), down)
	}
	// Output:
	// 20261127090000_create_posts
	//   up: CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
	//   down: DROP TABLE posts;
	// 20261127093000_add_slug_to_posts
	//   up: ALTER TABLE posts ADD COLUMN slug TEXT;
	//   down: (none)
}
