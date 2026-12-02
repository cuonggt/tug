package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/cuonggt/tug/migrate"
)

func TestADotEnvIsReadAsLaravelWritesOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("# comment\n\nAPP_KEY=base64:abc=\nexport NAME=\"my app\"\nQUOTED='single'\n  SPACED = x  \n"), 0o600)
	vars, err := readDotEnv(path)
	want := []string{"APP_KEY=base64:abc=", "NAME=my app", "QUOTED=single", "SPACED=x"}
	if err != nil || !slices.Equal(vars, want) {
		t.Fatalf("got %q, %v; want %q", vars, err, want)
	}

	os.WriteFile(path, []byte("NOT A LINE\n"), 0o600)
	if _, err := readDotEnv(path); err == nil || !strings.Contains(err.Error(), ":1:") {
		t.Errorf("a bad line: %v", err)
	}
	if vars, err := readDotEnv(filepath.Join(t.TempDir(), "none")); err != nil || vars != nil {
		t.Errorf("no file: %v, %v", vars, err)
	}
}

func TestAReleaseIsATagNotABuildFromACheckout(t *testing.T) {
	for v, want := range map[string]bool{
		"v0.1.0":                               true,
		"v1.2.3-rc.1":                          true,
		"(devel)":                              false,
		"":                                     false,
		"v0.0.0-20260925051818-b571d11c4df5":   false,
		"v0.1.1-0.20260925051818-b571d11c4df5": false,
		"v0.1.0+dirty":                         false,
		"v0.0.0-20260925051818-b571d11c4df5+dirty": false,
	} {
		if got := release(v); got != want {
			t.Errorf("release(%q) = %v", v, got)
		}
	}
}

func TestTheWatcherSeesGoAndTemplatesButNotTheFrontend(t *testing.T) {
	root := t.TempDir()
	write := func(name string) {
		path := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(name+time.Now().String()), 0o644)
	}
	for _, f := range []string{"main.go", "go.mod", "app.html", "internal/x/x.go", "node_modules/p/p.go", ".tug/app.go", "public/build/a.html", "resources/js/app.tsx", "lang/vi.json", "package.json", "resources/js/lang/vi.json", "migrations/20261001093000_create_posts.sql", "db/schema.sql"} {
		write(f)
	}
	before := snapshot(root)
	var names []string
	for path := range before {
		rel, _ := filepath.Rel(root, path)
		names = append(names, filepath.ToSlash(rel))
	}
	slices.Sort(names)
	if want := []string{"app.html", "go.mod", "internal/x/x.go", "lang/vi.json", "main.go", "migrations/20261001093000_create_posts.sql"}; !slices.Equal(names, want) {
		t.Fatalf("watched %v, want %v", names, want)
	}

	time.Sleep(10 * time.Millisecond)
	write("main.go")
	os.Remove(filepath.Join(root, "app.html"))
	changed := diff(before, snapshot(root))
	if len(changed) != 2 {
		t.Errorf("changed %v, want main.go and app.html", changed)
	}
}

func TestDevTakesTheNextPortWhenItsOwnIsTaken(t *testing.T) {
	// Taken by the test, unless something else has it already, which
	// does as well.
	if ln, err := net.Listen("tcp", "127.0.0.1:8080"); err == nil {
		defer ln.Close()
	}

	var said string
	say := func(format string, a ...any) { said = format }
	addr, err := devAddr(nil, say)
	if err != nil || addr == "127.0.0.1:8080" || !strings.Contains(said, "taken") {
		t.Errorf("got %q, %v, and said %q", addr, err, said)
	}
	if _, err := devAddr([]string{"ADDR=127.0.0.1:8080"}, say); err == nil {
		t.Error("an ADDR someone else listens on was taken")
	}
}

func TestDevGivesTheAppTheAddressItShowsUnlessItHasOne(t *testing.T) {
	for _, tc := range []struct {
		env  []string
		want string
	}{
		{nil, "http://localhost:8081"},
		{[]string{"APP_URL=https://tunnel.example"}, "https://tunnel.example"},
		{[]string{"APP_URL="}, "http://localhost:8081"}, // as .env.example has it
		{[]string{"APP_URL=https://tunnel.example", "APP_URL="}, "http://localhost:8081"},
	} {
		env := devEnv(tc.env, "127.0.0.1:8081")
		if got := envValue(env, "APP_URL"); got != tc.want {
			t.Errorf("with %q: APP_URL %q, want %q", tc.env, got, tc.want)
		}
		if envValue(env, "ADDR") != "127.0.0.1:8081" || envValue(env, "TUG_DEV") != "1" {
			t.Errorf("with %q: %q", tc.env, env)
		}
	}
}

func TestDevLeavesADeploysHTTPSOutOfTheAppsEnvironment(t *testing.T) {
	env := []string{"TLS_DOMAINS=example.com", "TLS_CERT=/etc/certs/a.pem", "TLS_KEY=/etc/certs/a.key", "HTTP_ADDR=:80", "TLS_DOMAINSX=kept", "APP_KEY=base64:x"}
	if got := setDeployVars(env); !slices.Equal(got, []string{"TLS_DOMAINS", "TLS_CERT", "TLS_KEY", "HTTP_ADDR"}) {
		t.Errorf("said it leaves out %q", got)
	}
	got := devEnv(env, "127.0.0.1:8080")
	for _, k := range []string{"TLS_DOMAINS", "TLS_CERT", "TLS_KEY", "HTTP_ADDR"} {
		if v := envValue(got, k); v != "" {
			t.Errorf("the app has %s=%s, which would have it serve HTTPS", k, v)
		}
	}
	if envValue(got, "TLS_DOMAINSX") != "kept" || envValue(got, "APP_KEY") != "base64:x" {
		t.Errorf("the rest of the environment went too: %q", got)
	}
	if envValue(env, "TLS_DOMAINS") != "example.com" {
		t.Error("devEnv changed the environment it was given, which Vite has")
	}
	if got := setDeployVars([]string{"TLS_DOMAINS="}); len(got) != 0 {
		t.Errorf("an empty TLS_DOMAINS, as .env.example's, is said to be left out: %q", got)
	}
}

func TestDevShowsTheAppAtLocalhost(t *testing.T) {
	for addr, want := range map[string]string{
		"127.0.0.1:8080": "localhost:8080",
		"0.0.0.0:3000":   "0.0.0.0:3000",
		"[::1]:8080":     "[::1]:8080",
	} {
		if got := shown(addr); got != want {
			t.Errorf("%s is shown as %s, want %s", addr, got, want)
		}
	}
}

func TestPrefixedWritesWholeLinesUnderALabel(t *testing.T) {
	var b bytes.Buffer
	p := &prefixed{mu: &sync.Mutex{}, w: &b, label: "app │"}
	p.Write([]byte("one\ntw"))
	p.Write([]byte("o\n"))
	if b.String() != "app │ one\napp │ two\n" {
		t.Fatalf("got %q", b.String())
	}
}

// frontends are the frontends tug new makes an app with, and ownFiles the
// extension of the files that only an app with each has: its pages and
// components.
var (
	frontends = []string{"react", "vue", "svelte"}
	ownFiles  = map[string]string{"react": ".tsx", "vue": ".vue", "svelte": ".svelte"}
)

// othersFiles are the files in root that are another frontend's than
// frontend: a .vue file in React's app, say.
func othersFiles(t *testing.T, root, frontend string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		for f, ext := range ownFiles {
			if err == nil && f != frontend && strings.HasSuffix(path, ext) {
				rel, _ := filepath.Rel(root, path)
				found = append(found, rel)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// reader returns what reads the files of the app in root, failing the test
// on one that isn't there.
func reader(t *testing.T, root string) func(name string) string {
	return func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
}

// formatted fails the test for each Go file of the app in root that isn't
// as gofmt writes it, naming the file and the first line gofmt changes. A
// slip in a template, as a struct's comments aligned by hand, is in every
// app made from it, whose gofmt -l, or editor, shows it to its owner as a
// change of their own. The tests that make each kind with writeStarter
// check it, with no npm: an app's Go is all the starter's, and installing
// adds its modules, packages and types.
func formatted(t *testing.T, root string) {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(path) == ".go" {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root, path)
		gofmt, err := format.Source(src)
		switch {
		case err != nil:
			t.Errorf("%s isn't Go that gofmt reads: %v", rel, err)
		case !bytes.Equal(src, gofmt):
			line, was, is := firstDifference(src, gofmt)
			t.Errorf("%s isn't as gofmt writes it, from line %d: %q, which gofmt writes %q", rel, line, was, is)
		}
	}
}

// firstDifference is the number of the first line where a and b differ,
// and that line of each.
func firstDifference(a, b []byte) (int, string, string) {
	as, bs := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for i := range max(len(as), len(bs)) {
		var x, y string
		if i < len(as) {
			x = as[i]
		}
		if i < len(bs) {
			y = bs[i]
		}
		if x != y {
			return i + 1, x, y
		}
	}
	return 0, "", ""
}

func TestNewFillsInTheStarter(t *testing.T) {
	for _, frontend := range frontends {
		t.Run(frontend, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "blog")
			data := starterData{Name: "blog", Module: "example.com/blog", TugVersion: "v0.0.0", TugDir: "/src/tug", Frontend: frontend}
			if err := writeStarter(root, data); err != nil {
				t.Fatal(err)
			}
			formatted(t, root)
			read := reader(t, root)
			if mod := read("go.mod"); !strings.HasPrefix(mod, "module example.com/blog\n") || !strings.Contains(mod, "replace github.com/cuonggt/tug => /src/tug") {
				t.Errorf("go.mod:\n%s", mod)
			}
			html := read("app.html")
			if !strings.Contains(html, "<title>blog</title>") || !strings.Contains(html, "{{ .Inertia }}") {
				t.Errorf("app.html should have the name, and keep its own template: %s", html)
			}
			// The head a page's handler gives it, which a page rendered in
			// the browser has too, before its own title.
			if head := strings.Index(html, "{{ .InertiaHead }}"); head < 0 || head > strings.Index(html, "<title>blog</title>") {
				t.Errorf("app.html hasn't the page's head before its title: %s", html)
			}
			if want := `{{ vite .Nonce "resources/js/app.` + data.Script() + `" (printf "resources/js/pages/%s.` + data.Component() + `" .Page.Component) }}`; !strings.Contains(html, want) {
				t.Errorf("app.html doesn't load the app and its page from %s's files: %s", data.Framework(), html)
			}
			if strings.Contains(html, "viteReactRefresh") != data.React() {
				t.Errorf("app.html has React's refresh preamble in a %s app, or not in React's: %s", data.Framework(), html)
			}
			for _, f := range []string{"main.go", "main_test.go", "package.json", "vite.config.ts", "README.md", "resources/js/app." + data.Script(), "resources/js/pages/Home." + data.Component(), ".gitignore", "public/.gitkeep"} {
				if strings.Contains(read(f), "[[") {
					t.Errorf("%s has a placeholder left", f)
				}
			}
			if !strings.Contains(read("package.json"), `"`+data.Adapter()+`"`) {
				t.Errorf("package.json doesn't have %s, Inertia for %s", data.Adapter(), data.Framework())
			}
			if others := othersFiles(t, root, frontend); len(others) > 0 {
				t.Errorf("a %s app has another frontend's files: %v", data.Framework(), others)
			}
			if _, err := os.Stat(filepath.Join(root, "main.go.tmpl")); err == nil {
				t.Error("a .tmpl file was copied as it was")
			}
			for _, f := range []string{"auth.go", "db.go", "database.go", "migrations"} {
				if _, err := os.Stat(filepath.Join(root, f)); err == nil {
					t.Errorf("an app without -auth or a database has %s", f)
				}
			}
			for _, f := range onlySSR(data) {
				if _, err := os.Stat(filepath.Join(root, f)); err == nil {
					t.Errorf("an app without -ssr has %s", f)
				}
			}
			if strings.Contains(read("main.go"), "ssr") || strings.Contains(read("package.json"), "--ssr") {
				t.Error("an app without -ssr renders on the server")
			}
			// The binary tug build writes, named for the app's directory.
			if !strings.HasPrefix(read(".gitignore"), "/blog\n") || !strings.HasPrefix(read(".dockerignore"), "blog\n") {
				t.Error("the binary tug build writes isn't ignored")
			}
			env := read(".env")
			key, _, _ := strings.Cut(strings.SplitAfter(env, "APP_KEY=base64:")[1], "\n")
			if k, err := base64.StdEncoding.DecodeString(key); err != nil || len(k) != 32 {
				t.Errorf("the .env's key %q isn't 32 bytes of base64", key)
			}
		})
	}
}

func TestNewWithAuthLaysTheAuthStarterOverThePlainOne(t *testing.T) {
	for _, frontend := range frontends {
		t.Run(frontend, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "blog")
			data := starterData{Name: "blog", Module: "blog", TugVersion: "v0.1.0", Frontend: frontend, Auth: true, Database: "sqlite"}
			if err := writeStarter(root, data); err != nil {
				t.Fatal(err)
			}
			formatted(t, root)
			read := reader(t, root)
			if main := read("main.go"); !strings.Contains(main, "usersOnly") || !strings.Contains(main, `const appName = "blog"`) {
				t.Errorf("main.go isn't the auth starter's:\n%s", main)
			}
			for _, f := range []string{"auth.go", "users.go", "jobs.go", "db.go", "users_db.go", "throttles_db.go", "cache_db.go", "tokens_db.go", "broadcasts.go", "broadcasts_db.go", "notifications.go", "notifications_db.go", "migrations.go", "migrations_db.go", "resources/js/pages/Auth/Login." + data.Component(), "resources/js/pages/Dashboard." + data.Component(), "resources/js/app." + data.Script()} {
				if strings.Contains(read(f), "[[ ") {
					t.Errorf("%s has a placeholder left", f)
				}
			}
			if !strings.Contains(read("settings.go"), "inertia.OptionalProp[[]string]") {
				t.Error("settings.go's two brackets, which a placeholder writes, didn't come out as Go's")
			}
			// Passkeys in the browser are one file for every frontend, with
			// Inertia's router from the frontend's own package.
			if !strings.Contains(read("resources/js/lib/passkeys.ts"), "import { router } from '"+data.Adapter()+"'") {
				t.Errorf("lib/passkeys.ts doesn't take the router from %s", data.Adapter())
			}
			if read("go.mod") == "" || read("public/.gitkeep") != "" {
				t.Error("the plain starter's files didn't come along")
			}
			for _, f := range notInAuth(data) {
				if _, err := os.Stat(filepath.Join(root, f)); err == nil {
					t.Errorf("the plain starter's %s came along, which the auth starter's layouts replace", f)
				}
			}
			if others := othersFiles(t, root, frontend); len(others) > 0 {
				t.Errorf("a %s app has another frontend's files: %v", data.Framework(), others)
			}
			if !strings.Contains(read(".gitignore"), "/app.db") {
				t.Error("the database isn't ignored")
			}
			if !strings.HasPrefix(read(".gitignore"), "/blog\n") || !strings.HasPrefix(read(".dockerignore"), "blog\n") {
				t.Error("the binary tug build writes isn't ignored")
			}
			if !strings.Contains(read("db.go"), `"modernc.org/sqlite"`) || strings.Contains(read(".env"), "DB_URL") {
				t.Error("the app's database isn't SQLite")
			}
			if _, err := os.Stat(filepath.Join(root, "compose.yaml")); err == nil {
				t.Error("an app on SQLite has a compose.yaml, for a database it hasn't")
			}
		})
	}
}

func TestNewWithPostgresOrMySQLLaysItsSQLOverTheAuthStarter(t *testing.T) {
	for _, c := range []struct{ database, driver, image, placeholder, devURL string }{
		{"postgres", `"github.com/jackc/pgx/v5/stdlib"`, "image: postgres:18", "WHERE id = $1", "postgres://postgres:secret@127.0.0.1:5432/my_blog?sslmode=disable"},
		{"mysql", `"github.com/go-sql-driver/mysql"`, "image: mysql:8.4", "WHERE id = ?", "mysql://root:secret@127.0.0.1:3306/my_blog"},
	} {
		t.Run(c.database, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "my-blog")
			data := starterData{Name: "my-blog", Module: "blog", TugVersion: "v0.1.0", Frontend: "react", Auth: true, Database: c.database}
			if err := writeStarter(root, data); err != nil {
				t.Fatal(err)
			}
			formatted(t, root)
			read := reader(t, root)
			if db := read("db.go"); !strings.Contains(db, c.driver) || strings.Contains(db, "sqlite") {
				t.Errorf("db.go isn't %s's:\n%s", c.database, db)
			}
			if !strings.Contains(read("users_db.go"), c.placeholder) {
				t.Errorf("users_db.go has no %q", c.placeholder)
			}
			// The database's name is the app's, as SQL takes it without quotes.
			if compose := read("compose.yaml"); !strings.Contains(compose, c.image) || !strings.Contains(compose, ": my_blog\n") {
				t.Errorf("compose.yaml:\n%s", compose)
			}
			if !strings.Contains(read(".env"), "\nDB_URL="+c.devURL+"\n") || !strings.Contains(read(".env.example"), "\nDB_URL="+c.devURL+"\n") {
				t.Errorf("the .env and .env.example don't name compose.yaml's database, %s", c.devURL)
			}
			if !strings.Contains(read("db_test.go"), `"`+c.devURL+`"`) {
				t.Error("the tests don't make their databases on compose.yaml's, without DB_URL")
			}
			for _, f := range []string{"main.go", "db.go", "users_db.go", "passkeys_db.go", "jobs_db.go", "throttles_db.go", "cache_db.go", "tokens_db.go", "broadcasts_db.go", "notifications_db.go", "migrations_db.go", "db_test.go", "compose.yaml", "Dockerfile", "README.md", ".env.example", ".gitignore"} {
				if got := read(f); strings.Contains(got, "[[") || strings.Contains(got, "app.db") || strings.Contains(got, "DB_PATH") {
					t.Errorf("%s has a placeholder left, or SQLite's file:\n%s", f, got)
				}
			}
		})
	}
	for name, want := range map[string]string{"blog": "blog", "My Blog!": "my_blog", "2048": "app_2048", "---": "app", strings.Repeat("b", 50): strings.Repeat("b", 40)} {
		if got := (starterData{Name: name}).DBName(); got != want {
			t.Errorf("%q's database is %q, want %q", name, got, want)
		}
	}
}

// TestNewWithADatabaseLaysItsLayerOverThePlainStarter makes a plain app
// with each database: it has the database's layer, and the Go the auth
// starter has alike, but none of the accounts', and its migrations are the
// auth starter's own files, but the accounts' tables'.
func TestNewWithADatabaseLaysItsLayerOverThePlainStarter(t *testing.T) {
	for _, database := range []string{"sqlite", "postgres", "mysql"} {
		t.Run(database, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "blog")
			data := starterData{Name: "blog", Module: "blog", TugVersion: "v0.1.0", Frontend: "react", Database: database}
			if err := writeStarter(root, data); err != nil {
				t.Fatal(err)
			}
			formatted(t, root)
			read := reader(t, root)
			if main := read("main.go"); !strings.Contains(main, "databaseFromEnv()") || !strings.Contains(main, "app.Get(\"/up\", data.up)") || strings.Contains(main, "usersOnly") {
				t.Errorf("main.go isn't the plain starter's, with its database:\n%s", main)
			}
			for _, f := range []string{"main.go", "main_test.go", "database.go", "db.go", "db_test.go", "jobs.go", "jobs_db.go", "jobs_test.go", "migrations.go", "migrations_db.go", "cache_db.go", "throttles_db.go", "sessions_db.go", "broadcasts_db.go", "presences_db.go", "README.md", "AGENTS.md", "Dockerfile", ".gitignore"} {
				if strings.Contains(read(f), "[[") {
					t.Errorf("%s has a placeholder left", f)
				}
			}
			for _, f := range []string{"auth.go", "users.go", "users_db.go", "passkeys_db.go", "tokens_db.go", "notifications_db.go", "logins_db.go", "broadcasts.go", "account.go", "mail.go"} {
				if _, err := os.Stat(filepath.Join(root, f)); err == nil {
					t.Errorf("a plain app with a database has the accounts' %s", f)
				}
			}

			// Its migrations, and the Go both apps have, are the auth
			// starter's own files, as are its tables.
			withAccounts := data
			withAccounts.Auth = true
			auth, err := starterFiles(withAccounts)
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for rel := range auth {
				if strings.HasPrefix(rel, "migrations/") && !accountsOnly(rel) {
					want = append(want, rel)
				}
			}
			entries, err := os.ReadDir(filepath.Join(root, "migrations"))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, e := range entries {
				got = append(got, "migrations/"+e.Name())
			}
			slices.Sort(want)
			if !slices.Equal(got, want) || len(got) == 0 {
				t.Errorf("the migrations are %q, want the auth starter's but the accounts', %q", got, want)
			}
			for _, rel := range append(got, "jobs.go", "migrations.go", "jobs_db.go", "cache_db.go", "migrations_db.go") {
				if read(rel) != string(auth[rel]) {
					t.Errorf("%s isn't the auth starter's", rel)
				}
			}

			_, compose := os.Stat(filepath.Join(root, "compose.yaml"))
			_, backups := os.Stat(filepath.Join(root, "backup.go"))
			if data.SQLite() {
				if !strings.Contains(read(".gitignore"), "/app.db") || !strings.Contains(read("Dockerfile"), "ENV DB_PATH=/data/app.db") || strings.Contains(read(".env"), "DB_URL") {
					t.Error("SQLite's file isn't the app's, out of git and on the image's volume")
				}
				if compose == nil || backups != nil {
					t.Error("an app on SQLite has a compose.yaml, or no backups")
				}
			} else {
				if !strings.Contains(read(".env"), "\nDB_URL="+data.DevURL()+"\n") || strings.Contains(read("Dockerfile"), "DB_PATH") || !strings.Contains(read("Dockerfile"), "-e DB_URL=...") {
					t.Errorf("the app's database isn't DB_URL's, %s in development", data.DevURL())
				}
				if compose != nil || backups == nil {
					t.Error("an app on a server has no compose.yaml, or SQLite's backups")
				}
			}
			var m made
			if err := json.Unmarshal([]byte(read(madeFile)), &m); err != nil || !slices.Equal(m.Flags, []string{"-" + database}) {
				t.Errorf("tug.json's flags are %q, %v", m.Flags, err)
			}
		})
	}
}

func TestNewTakesOneDatabase(t *testing.T) {
	checkout, _ := filepath.Abs("../..")
	for _, c := range []struct {
		flags []string
		want  string
	}{
		{[]string{"-auth", "-postgres", "-mysql"}, "-postgres or -mysql, not both"},
		{[]string{"-sqlite", "-mysql"}, "-sqlite or -mysql, not both"},
		{[]string{"-sqlite", "-postgres", "-mysql"}, "-sqlite, -postgres or -mysql, not all three"},
	} {
		dir := filepath.Join(t.TempDir(), "blog")
		err := runNew(append([]string{"-no-install", "-tug-dir", checkout, dir}, c.flags...))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v", c.flags, err)
		}
		if _, err := os.Stat(dir); err == nil {
			t.Errorf("%v: tug new made the app", c.flags)
		}
	}
}

func TestNewTakesItsFlagsBeforeAndAfterTheDirectory(t *testing.T) {
	checkout, _ := filepath.Abs("../..")
	dir := filepath.Join(t.TempDir(), "mixed")
	if err := runNew([]string{"-no-install", dir, "-module", "example.com/mixed", "-tug-dir", checkout}); err != nil {
		t.Fatal(err)
	}
	if mod, _ := os.ReadFile(filepath.Join(dir, "go.mod")); !strings.HasPrefix(string(mod), "module example.com/mixed\n") {
		t.Errorf("the flag after the directory was dropped: go.mod is\n%s", mod)
	}
	two := []string{filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")}
	if err := runNew(two); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("two directories: %v", err)
	}
}

func TestNewMakesAnAppWithOneFrontend(t *testing.T) {
	checkout, _ := filepath.Abs("../..")
	dir := filepath.Join(t.TempDir(), "both")
	err := runNew([]string{"-no-install", "-vue", "-svelte", "-tug-dir", checkout, dir})
	if err == nil || !strings.Contains(err.Error(), "-vue or -svelte, not both") {
		t.Errorf("-vue with -svelte: %v", err)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("tug new made an app with two frontends")
	}
}

func TestNewWithSSRAddsTheAppOnTheServer(t *testing.T) {
	for _, frontend := range frontends {
		for _, auth := range []bool{false, true} {
			name := frontend
			if auth {
				name += " auth"
			}
			t.Run(name, func(t *testing.T) {
				root := filepath.Join(t.TempDir(), "blog")
				data := starterData{Name: "blog", Module: "blog", TugVersion: "v0.1.0", Frontend: frontend, Auth: auth, SSR: true}
				if auth {
					data.Database = "sqlite"
				}
				if err := writeStarter(root, data); err != nil {
					t.Fatal(err)
				}
				formatted(t, root)
				read := reader(t, root)
				for _, f := range onlySSR(data) {
					read(f)
				}
				for f, want := range map[string]string{
					"main.go":        "ssr.Gateway{DevServer: assets.DevServer",
					"package.json":   `"build": "vite build && vite build --ssr"`,
					"vite.config.ts": "input: 'resources/js/ssr." + data.Script() + "'",
					"app.html":       "{{ .InertiaHead }}",
					"Dockerfile":     "FROM gcr.io/distroless/nodejs24-debian12",
					".gitignore":     "/ssr/build/",
					".dockerignore":  "ssr/build",
					".env.example":   "SSR_URL=",
				} {
					if got := read(f); !strings.Contains(got, want) || strings.Contains(got, "[[") {
						t.Errorf("%s has no %q, or a placeholder left:\n%s", f, want, got)
					}
				}
			})
		}
	}
}

// TestANewAppBuildsAndPassesItsOwnTests makes an app of each kind as a
// person would, with its Go modules and npm packages, and runs what it
// comes with, the frontend's build included: type-checking doesn't run the
// Vite and Tailwind plugins a build goes through.
func TestANewAppBuildsAndPassesItsOwnTests(t *testing.T) {
	if testing.Short() {
		t.Skip("installs the new app's packages")
	}
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("needs npm")
	}
	checkout, _ := filepath.Abs("../..")
	for _, kind := range []struct {
		name  string
		flags []string
	}{
		{"plain", nil},
		{"auth", []string{"-auth"}},
		{"plain with SQLite", []string{"-sqlite"}},
		{"plain with SSR", []string{"-ssr"}},
		{"auth with SSR", []string{"-auth", "-ssr"}},
		// Vue's and Svelte's apps have the same Go as React's, so two
		// kinds of each build each of their layers, and both sides of
		// -ssr, rather than every kind again.
		{"Vue", []string{"-vue"}},
		{"Vue auth with SSR", []string{"-vue", "-auth", "-ssr"}},
		{"Svelte", []string{"-svelte"}},
		{"Svelte auth with SSR", []string{"-svelte", "-auth", "-ssr"}},
	} {
		t.Run(kind.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "blog")
			if err := runNew(append([]string{dir, "-tug-dir", checkout}, kind.flags...)); err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{"resources/js/tug/pages.ts", "resources/js/tug/routes.ts", "go.sum", "node_modules"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Errorf("tug new didn't make %s", f)
				}
			}
			for _, c := range [][]string{{"go", "vet", "./..."}, {"go", "test", "./..."}, {"npm", "run", "typecheck"}, {"npm", "run", "build"}} {
				cmd := exec.Command(c[0], c[1:]...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("%s: %v\n%s", strings.Join(c, " "), err, out)
				}
			}
			// What the app's AGENTS.md gives is the app's, the types tug gen
			// wrote among it.
			notesHold(t, dir, reader(t, dir)("AGENTS.md"))
			// Where the Go server looks for the build.
			if _, err := os.Stat(filepath.Join(dir, "public/build/.vite/manifest.json")); err != nil {
				t.Errorf("the build has no manifest where the server reads it: %v", err)
			}
			// The home page's title, which its handler gives it, with the
			// app's name after it.
			title := "Home · blog"
			if slices.Contains(kind.flags, "-auth") {
				title = "Welcome · blog"
			}
			if slices.Contains(kind.flags, "-ssr") {
				rendersOnTheServer(t, dir, title, saysItsWordsInVietnamese(slices.Contains(kind.flags, "-auth")))
			} else {
				showsItsHead(t, dir, title)
			}
			if kind.name == "plain" {
				writesItsTexts(t, dir)
				saysItHasNoCommands(t, dir)
			}
			if kind.name == "auth" {
				migratesByItsCommand(t, dir)
				answersTheDevTools(t, dir)
				listsItsRoutes(t, dir)
				runsItsCommands(t, dir)
				growsAMigration(t, dir)
			}
			if kind.name == "plain with SQLite" {
				migratesByItsCommand(t, dir)
				runsItsDatabasesCommands(t, dir)
				// The guide's table of posts is a migration of the app's
				// own, as growsAMigration's is, with the app's tests of it.
				holdsTheDatabasesPage(t, dir, checkout)
			}
		})
	}
}

// holdsTheDatabasesPage writes into the plain app in dir each file the
// guide's Databases page has, and the line newApp gains, and runs the
// app's vet and tests, the page's among them, so the page's code is code
// that builds and passes, its table's migration newer than the starter's,
// as one of the app's own is. checkout is tug's, whose docs/ has the page,
// by its whole path, as the checks before may have moved the test into the
// app.
func holdsTheDatabasesPage(t *testing.T, dir, checkout string) {
	t.Helper()
	files := databasesPageFiles(t, checkout)
	for name, content := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mainGo := filepath.Join(dir, "main.go")
	read, err := os.ReadFile(mainGo)
	if err != nil {
		t.Fatal(err)
	}
	const returns = "\treturn app, nil\n}"
	if strings.Count(string(read), returns) != 1 {
		t.Fatalf("main.go doesn't return the app once, as newApp's end, for the page's line to go before")
	}
	if err := os.WriteFile(mainGo, []byte(strings.Replace(string(read), returns, "\taddPosts(app, data)\n"+returns, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]string{{"go", "vet", "./..."}, {"go", "test", "./..."}} {
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s, with the Databases page's files: %v\n%s", strings.Join(c, " "), err, out)
		}
	}
}

// databasesPageFiles are the files of the checkout's docs/databases.md,
// each a block of Go or SQL whose first line names it, as // posts.go, by
// that name.
func databasesPageFiles(t *testing.T, checkout string) map[string]string {
	t.Helper()
	page, err := os.ReadFile(filepath.Join(checkout, "docs", "databases.md"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, block := range regexp.MustCompile("(?ms)^```(?:go|sql)\n(.*?)^```$").FindAllStringSubmatch(string(page), -1) {
		first, _, _ := strings.Cut(block[1], "\n")
		for _, comment := range []string{"// ", "-- "} {
			if name, ok := strings.CutPrefix(first, comment); ok && !strings.Contains(name, " ") && (strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".sql")) {
				files[name] = block[1]
			}
		}
	}
	return files
}

func TestTheDatabasesPageHasItsFiles(t *testing.T) {
	files := databasesPageFiles(t, "../..")
	var names []string
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	want := []string{"migrations/20261130093000_create_posts.sql", "posts.go", "posts_db.go", "posts_pages.go", "posts_test.go"}
	if !slices.Equal(names, want) {
		t.Fatalf("the page's files are %q, want %q, which holdsTheDatabasesPage writes into an app", names, want)
	}
	for name, content := range files {
		if strings.HasSuffix(name, ".go") && !strings.Contains(content, "\npackage main\n") {
			t.Errorf("%s isn't of package main, the app's", name)
		}
	}
	// Its migration is one the app's migrations read, by its name, as tug
	// migrate new makes them, with a down part.
	ms, err := migrate.Load(fstest.MapFS{path.Base(want[0]): {Data: []byte(files[want[0]])}})
	if err != nil || len(ms) != 1 || ms[0].Down == "" {
		t.Errorf("the page's migration: %v, %+v", err, ms)
	}
}

// runsItsDatabasesCommands runs tug run in the plain app in dir, whose
// commands are its database's: migrate, jobs and backup, and no account,
// which is the auth starter's, and migrate status, which lists the
// database's migrations and no account's.
func runsItsDatabasesCommands(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer
	if err := runRun([]string{"help"}, &stdout, &stderr); err != nil {
		t.Fatalf("tug run help: %v\n%s", err, stderr.String())
	}
	for _, command := range []string{"migrate", "jobs", "backup"} {
		if !strings.Contains(stdout.String(), "\n  tug run "+command+" ") {
			t.Errorf("tug run help doesn't list %s:\n%s", command, stdout.String())
		}
	}
	if strings.Contains(stdout.String(), "account") {
		t.Errorf("tug run help lists the auth starter's account:\n%s", stdout.String())
	}
	stdout.Reset()
	if err := runRun([]string{"migrate", "status"}, &stdout, &stderr); err != nil || !strings.Contains(stdout.String(), "_create_jobs") || strings.Contains(stdout.String(), "_create_users") {
		t.Errorf("tug run migrate status: %v\n%s%s", err, stdout.String(), stderr.String())
	}
}

// growsAMigration writes the app in dir a migration of its own, as tug
// migrate new does, with a down part, and runs the app's tests of its
// migrations again, which mustn't take the starter's own for the newest,
// as they did until a coding agent added a table by AGENTS.md.
func growsAMigration(t *testing.T, dir string) {
	t.Helper()
	path, err := newMigration(filepath.Join(dir, "migrations"), "create_posts", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL);\n\n-- down\nDROP TABLE posts;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-run", "Migrat", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("the app's tests, with a migration of its own: %v\n%s", err, out)
	}
}

// listsItsRoutes runs tug routes in the app in dir, for its routes of
// logging in, and checks the one that logs a person in is listed as the
// line of main.go that added it has it.
func listsItsRoutes(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	var out strings.Builder
	if err := runRoutes([]string{"login"}, &out); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^POST +/login +login\.store +LoginInput +main\.go:\d+ +a\.guestsOnly\(a\.login\)$`).MatchString(out.String()) {
		t.Errorf("tug routes login doesn't list POST /login as main.go adds it:\n%s", out.String())
	}
	if strings.Contains(out.String(), "/register") {
		t.Errorf("tug routes login lists a route that isn't login's:\n%s", out.String())
	}
}

// writesItsTexts runs tug lang in the app in dir, and checks the file has
// tug's texts, from the app's run, and the name of the starter's form's
// field, from its Go; and tug lang -check, of the app with no languages,
// with the file it wrote, which has no words, and with it translated.
func writesItsTexts(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	// The app has Arabic, of no texts, which showsItsHead gave it: put
	// aside, it has no languages, and nothing to check.
	arabic := filepath.Join(dir, "lang", "ar.json")
	if err := os.Rename(arabic, arabic+".aside"); err != nil {
		t.Fatal(err)
	}
	if err := runLang([]string{"-check"}); err != nil {
		t.Fatalf("checking an app with no languages: %v", err)
	}
	if err := os.Rename(arabic+".aside", arabic); err != nil {
		t.Fatal(err)
	}
	if err := runLang([]string{"vi"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "lang", "vi.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]string
	if err := json.Unmarshal(data, &texts); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{":field is required", "Not Found", "name"} {
		if _, ok := texts[want]; !ok {
			t.Errorf("lang/vi.json hasn't %q", want)
		}
	}
	if err := runLang([]string{"-check", "vi"}); err == nil || err.Error() != fmt.Sprintf("%d texts to translate", len(texts)) {
		t.Errorf("checking a file with no words: %v, of %d texts", err, len(texts))
	}
	// Every language: Vietnamese's texts, with no words, and Arabic's, none
	// there.
	if err := runLang([]string{"-check"}); err == nil || err.Error() != fmt.Sprintf("%d texts to translate", 2*len(texts)) {
		t.Errorf("checking every language: %v, of %d texts each", err, len(texts))
	}
	// Each text said as its English says it, its placeholders and all, which
	// translates it as far as the check can tell.
	for text := range texts {
		texts[text] = text
	}
	data, _ = json.Marshal(texts)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runLang([]string{"-check", "vi"}); err != nil {
		t.Errorf("checking a file translated whole: %v", err)
	}
	if err := runLang([]string{"-check", "ja"}); err == nil || err.Error() != "lang/ja.json isn't there: tug lang ja makes it" {
		t.Errorf("checking a language with no file: %v", err)
	}
}

// TestANewAppOnPostgresOrMySQLPassesItsOwnTests makes an app on each of
// the databases on a server as a person would, with accounts and without,
// which writes its types with none running, and runs its tests on the
// server TUG_TEST_POSTGRES or TUG_TEST_MYSQL names, as CI's do, or else
// skips them. Its frontend is the one the test above builds on SQLite.
func TestANewAppOnPostgresOrMySQLPassesItsOwnTests(t *testing.T) {
	if testing.Short() {
		t.Skip("installs the new app's packages")
	}
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("needs npm")
	}
	checkout, _ := filepath.Abs("../..")
	for _, db := range []struct{ name, server string }{
		{"postgres", "TUG_TEST_POSTGRES"}, {"mysql", "TUG_TEST_MYSQL"},
		{"plain postgres", "TUG_TEST_POSTGRES"}, {"plain mysql", "TUG_TEST_MYSQL"},
	} {
		t.Run(db.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "blog")
			flags := []string{"-auth", "-" + db.name}
			if database, plain := strings.CutPrefix(db.name, "plain "); plain {
				flags = []string{"-" + database}
			}
			if err := runNew(append([]string{dir, "-tug-dir", checkout}, flags...)); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dir, "resources/js/tug/pages.ts")); err != nil {
				t.Errorf("tug new didn't write the types: %v", err)
			}
			vet := exec.Command("go", "vet", "./...")
			vet.Dir = dir
			if out, err := vet.CombinedOutput(); err != nil {
				t.Fatalf("go vet: %v\n%s", err, out)
			}
			server := os.Getenv(db.server)
			if server == "" {
				t.Skipf("%s names no server for the app's tests to make their databases on", db.server)
			}
			test := exec.Command("go", "test", "./...")
			test.Dir = dir
			test.Env = append(os.Environ(), "DB_URL="+server)
			if out, err := test.CombinedOutput(); err != nil {
				t.Errorf("go test: %v\n%s", err, out)
			}
		})
	}
}

// migratesByItsCommand builds the auth app in dir, and runs its migrate
// command on a new database: the command runs the migrations itself, where
// every other run of the app has run them as it started.
func migratesByItsCommand(t *testing.T, dir string) {
	t.Helper()
	build := exec.Command("go", "build", "-o", "app", ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	vars, err := readDotEnv(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	// app runs the app's binary with args, on the SQLite database at db.
	app := func(db string, args ...string) string {
		t.Helper()
		cmd := exec.Command(filepath.Join(dir, "app"), args...)
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), vars...), "APP_URL=http://localhost:8080", "DB_PATH="+db)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("./app %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	db := filepath.Join(t.TempDir(), "app.db")
	if out := app(db, "migrate", "status"); !strings.Contains(out, "not run yet") || strings.Contains(out, "each of them run") {
		t.Errorf("migrate status of a new database:\n%s", out)
	}
	if out := app(db, "migrate"); !strings.Contains(out, "Ran ") {
		t.Errorf("migrate:\n%s", out)
	}
	if out := app(db, "migrate", "status"); !strings.Contains(out, "each of them run") {
		t.Errorf("migrate status once they've run:\n%s", out)
	}
	// Another command, as jobs, runs them as the app starts.
	if out := app(filepath.Join(t.TempDir(), "app.db"), "jobs"); !strings.Contains(out, "ran a migration") || !strings.Contains(out, "No job has failed for good.") {
		t.Errorf("jobs on a new database:\n%s", out)
	}
}

// answersTheDevTools runs the auth app in dir, which migratesByItsCommand
// built, as tug dev runs it, and reads a page's entry as Inertia's DevTools
// do: the function that rendered it, inside the wrapper of its route, and
// where, the page's file, and a shared prop, by where main.go shares it.
func answersTheDevTools(t *testing.T, dir string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	vars, err := readDotEnv(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	app := exec.Command(filepath.Join(dir, "app"))
	app.Dir = dir
	app.Env = append(append(os.Environ(), vars...), "ADDR="+addr, "APP_URL=http://"+addr, "TUG_DEV=1",
		"DB_PATH="+filepath.Join(t.TempDir(), "app.db"))
	app.Stdout, app.Stderr = &out, &out
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		app.Process.Signal(os.Interrupt)
		app.Wait()
	}()

	get := func(path string) (*http.Response, string) {
		resp, err := http.Get("http://" + addr + path)
		if err != nil {
			return nil, ""
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}
	var resp *http.Response
	var page string
	for deadline := time.Now().Add(30 * time.Second); resp == nil; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the app didn't serve /login; it said\n%s", out.String())
		}
		resp, page = get("/login")
	}
	id := resp.Header.Get("X-Inertia-Devtools-Id")
	if id == "" || !strings.Contains(page, `<script data-inertia-devtools-id type="application/json">"`+id+`"</script>`) {
		t.Fatalf("under tug dev, /login names no entry: %v\n%s", resp.Header, page)
	}
	sendsItsBuildGzipped(t, "http://"+addr, page)

	resp, body := get("/_inertia/devtools/entries/" + id)
	var e struct {
		Meta struct {
			Component   string `json:"component"`
			RequestType string `json:"requestType"`
		} `json:"__meta"`
		Route struct {
			Name, URI, Action string
			ActionSource      struct{ File string }
		}
		RenderSource  struct{ File string }
		ComponentPath string
		Props         map[string]struct {
			Shared      bool
			ShareSource struct{ File string }
		}
	}
	if resp == nil || resp.StatusCode != 200 || json.Unmarshal([]byte(body), &e) != nil {
		t.Fatalf("the entry %s: %v\n%s", id, resp, body)
	}
	if e.Meta.Component != "Auth/Login" || e.Meta.RequestType != "initial" {
		t.Errorf("the entry's meta %+v", e.Meta)
	}
	if e.Route.Name != "login" || e.Route.URI != "/login" || e.Route.Action != "main.(*app).loginPage" || filepath.Base(e.Route.ActionSource.File) != "auth.go" {
		t.Errorf("the entry's route %+v", e.Route)
	}
	if filepath.Base(e.RenderSource.File) != "auth.go" || !strings.HasSuffix(e.ComponentPath, filepath.Join("resources", "js", "pages", "Auth", "Login.tsx")) {
		t.Errorf("rendered in %q, the page's file %q", e.RenderSource.File, e.ComponentPath)
	}
	if auth := e.Props["auth"]; !auth.Shared || filepath.Base(auth.ShareSource.File) != "main.go" {
		t.Errorf("the shared prop auth %+v", auth)
	}

	// A login that fails is answered by tug, once the handler has returned
	// its errors, through the app's middleware: the handler is named, not a
	// closure of the middleware's, which the compiler may inline into
	// newApp, nor guestsOnly's around it.
	stay := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err = stay.Post("http://"+addr+"/login", "application/x-www-form-urlencoded", strings.NewReader("email=ann%40example.com&password=wrong"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("a failed login got %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, body = get("/_inertia/devtools/entries/" + resp.Header.Get("X-Inertia-Devtools-Id"))
	var failed struct{ Route struct{ Action string } }
	if resp == nil || json.Unmarshal([]byte(body), &failed) != nil || failed.Route.Action != "main.(*app).login" {
		t.Errorf("a failed login's entry: %v\n%s", resp, body)
	}

	// The mail the app sends, with no MAIL_HOST, is kept in its mailbox,
	// as registering's, which a job sends, with the link that verifies the
	// email in its HTML.
	form := "name=Ann+Lee&email=ann%40example.com&password=correct+horse+battery&password_confirmation=correct+horse+battery"
	resp, err = stay.Post("http://"+addr+"/register", "application/x-www-form-urlencoded", strings.NewReader(form))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("registering got %d", resp.StatusCode)
	}
	var kept string
	for deadline := time.Now().Add(30 * time.Second); !strings.Contains(kept, "Verify your email for blog"); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the mailbox has no mail that verifies the email:\n%s", kept)
		}
		_, kept = get("/_tug/mail")
	}
	_, after, _ := strings.Cut(kept, `<a href="/_tug/mail/`)
	id, _, _ = strings.Cut(after, `"`)
	_, page = get("/_tug/mail/" + id + "/html")
	link := regexp.MustCompile(`href="(http://` + regexp.QuoteMeta(addr) + `/verify-email/[^"]+)"`).FindStringSubmatch(page)
	if link == nil {
		t.Fatalf("the mail %s's HTML has no link that verifies the email:\n%s", id, page)
	}
	// And in its .json, for a coding agent that reads the mail as a file,
	// the text, with the link whole, on a line of its own, where the
	// message has it quoted-printable.
	data, err := os.ReadFile(filepath.Join(dir, ".tug", "mail", id+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var mail struct{ Text string }
	if err := json.Unmarshal(data, &mail); err != nil || !strings.Contains(mail.Text, "\n"+link[1]+"\n") {
		t.Errorf("the mail %s's .json hasn't the link %s whole: %v\n%s", id, link[1], err, data)
	}
}

// runsItsCommands runs the commands of the auth app in dir as tug run
// does, in development, with its .env, as AGENTS.md has an agent do: tug
// run help lists account, which the binary a deploy runs hasn't, and tug
// run account makes an account whose password logs the app in, served as
// tug dev serves it, from curl, to its dashboard, whose entry DevTools
// keeps.
func runsItsCommands(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer
	if err := runRun([]string{"help"}, &stdout, &stderr); err != nil || !strings.Contains(stdout.String(), "\n  tug run account ") {
		t.Fatalf("tug run help: %v\n%s%s", err, stdout.String(), stderr.String())
	}
	vars, err := readDotEnv(".env")
	if err != nil {
		t.Fatal(err)
	}
	deployed := exec.Command(filepath.Join(dir, "app"), "help") // as migratesByItsCommand built it
	deployed.Env = append(append(os.Environ(), vars...), "APP_URL=http://localhost:8080", "DB_PATH="+filepath.Join(t.TempDir(), "app.db"))
	if out, err := deployed.CombinedOutput(); err != nil || !strings.Contains(string(out), "app migrate ") || strings.Contains(string(out), "account") {
		t.Errorf("./app help, deployed: %v\n%s", err, out)
	}

	stdout.Reset()
	if err := runRun([]string{"account"}, &stdout, &stderr); err != nil {
		t.Fatalf("tug run account: %v\n%s", err, stderr.String())
	}
	said := regexp.MustCompile(`^test@example\.com logs in with the password (\S+): `).FindStringSubmatch(stdout.String())
	if said == nil {
		t.Fatalf("tug run account said %q", stdout.String())
	}
	base, out := serveApp(t, dir, "TUG_DEV=1")
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var resp *http.Response
	for deadline := time.Now().Add(30 * time.Second); resp == nil; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the app didn't serve; it said\n%s", out.String())
		}
		resp, _ = client.PostForm(base+"/login", url.Values{"email": {"test@example.com"}, "password": {said[1]}})
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/dashboard" {
		t.Fatalf("logging in with the password tug run account said: %d to %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, err = client.Get(base + "/dashboard"); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	// The entry is kept as the response has gone out, a moment after.
	id := resp.Header.Get("X-Inertia-Devtools-Id")
	data, err := os.ReadFile(filepath.Join(".tug", "devtools", id+".json"))
	for deadline := time.Now().Add(5 * time.Second); err != nil && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		data, err = os.ReadFile(filepath.Join(".tug", "devtools", id+".json"))
	}
	if resp.StatusCode != http.StatusOK || err != nil {
		t.Fatalf("the dashboard: %d, its entry %q: %v", resp.StatusCode, id, err)
	}
	var entry struct {
		Meta       struct{ Component string } `json:"__meta"`
		PropValues struct {
			Auth struct{ User struct{ Email string } }
		}
	}
	if err := json.Unmarshal(data, &entry); err != nil || entry.Meta.Component != "Dashboard" || entry.PropValues.Auth.User.Email != "test@example.com" {
		t.Errorf("the dashboard's entry, %v:\n%s", err, data)
	}
}

// saysItHasNoCommands runs tug run in the plain app in dir, which has no
// commands, and which says so, rather than serve.
func saysItHasNoCommands(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer
	err := runRun([]string{"jobs"}, &stdout, &stderr)
	if status, ok := err.(exitStatus); !ok || status != 1 || !strings.Contains(stderr.String(), `the app has no commands, so none is named "jobs"`) {
		t.Errorf("tug run jobs, in an app with no commands: %v\n%s%s", err, stdout.String(), stderr.String())
	}
}

// serveApp builds the app in dir, and runs it as it runs deployed until
// the test ends, at the address it returns, writing what it says to out.
func serveApp(t *testing.T, dir string, env ...string) (base string, out *bytes.Buffer) {
	t.Helper()
	build := exec.Command("go", "build", "-o", "app", ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	vars, err := readDotEnv(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	out = &bytes.Buffer{}
	app := exec.Command(filepath.Join(dir, "app"))
	app.Dir = dir
	// Its address, as a deployed app has one, and tug dev gives it: the
	// auth starter's links, and its passkeys, need it.
	app.Env = append(append(append(os.Environ(), vars...), "ADDR="+addr, "APP_URL=http://"+addr), env...)
	app.Stdout, app.Stderr = out, out
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		app.Process.Signal(os.Interrupt)
		app.Wait()
	})
	return "http://" + addr, out
}

// firstVisit gets the home page of the app at base, as a browser's first
// visit does, until the page has want in it.
func firstVisit(t *testing.T, base string, out *bytes.Buffer, want string) (string, http.Header) {
	t.Helper()
	var page string
	var header http.Header
	for deadline := time.Now().Add(30 * time.Second); !strings.Contains(page, want); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("no first visit came back with %s in it; the last was\n%s\nand the app said\n%s", want, page, out.String())
		}
		if resp, err := http.Get(base + "/"); err == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			page, header = string(b), resp.Header
		}
	}
	return page, header
}

// hasItsHead checks page has the head the home page's handler gave it, its
// title and its description, once each, beside the root template's title
// for a page without one.
func hasItsHead(t *testing.T, page, title string) {
	t.Helper()
	if strings.Count(page, ">"+title+"</title>") != 1 || strings.Count(page, `name="description"`) != 1 {
		t.Errorf("the home page hasn't its title, %s, and its description, once each:\n%s", title, page)
	}
}

// showsItsHead runs the app in dir, as it runs deployed, and checks a first
// visit has the home page's head in its HTML, for what reads a page
// without running its scripts.
func showsItsHead(t *testing.T, dir, title string) {
	t.Helper()
	// In a language and a zone of its own, which the document around the
	// page says, and the texts it carries: Arabic, which is written right
	// to left, so the document says that too. Its words are the browser's
	// to say, which this test hasn't got: a page rendered on the server
	// says them, in rendersOnTheServer.
	withLanguage(t, dir, "ar", nil)
	base, out := serveApp(t, dir, "APP_LOCALE=ar", "APP_TIMEZONE=Asia/Ho_Chi_Minh")
	page, _ := firstVisit(t, base, out, "</html>")
	hasItsHead(t, page, title)
	hasItsLanguage(t, page, "ar", "rtl")
	hasItsZone(t, page, "Asia/Ho_Chi_Minh")
}

// withLanguage gives the app in dir a language of its own, as tug lang
// writes one, for APP_LOCALE to name: a language the catalog hasn't got is
// an error as the app starts. words are its words for the texts the app
// says, tug's own and its pages', which a page rendered on the server
// says in it. The binary embeds lang/, so the file goes in before serveApp
// builds it.
func withLanguage(t *testing.T, dir, locale string, words map[string]string) {
	t.Helper()
	if words == nil {
		words = map[string]string{} // an object of no texts, not null
	}
	file, err := json.Marshal(words)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lang", locale+".json"), file, 0o644); err != nil {
		t.Fatal(err)
	}
}

// saysItsWordsInVietnamese is the words a made app's home page says, and
// what it says them as, for a language of its own: the Go's, which the
// page gets as a prop, and the page's own, which it says with t().
func saysItsWordsInVietnamese(auth bool) map[string]string {
	if auth {
		// The auth starter's home page, in its layout: the links a guest
		// has, and a card of what the starter comes with.
		return map[string]string{"Log in": "ĐĂNG NHẬP", "Accounts": "TÀI KHOẢN"}
	}
	return map[string]string{"Say hello": "CHÀO", "What's your name?": "TÊN BẠN LÀ GÌ?"}
}

// hasItsLanguage checks the document around the page says the language the
// app is in, APP_LOCALE's, and which way it's written: a page in another
// language shouldn't tell a browser it's English, and one in Arabic
// shouldn't be laid out as English is.
func hasItsLanguage(t *testing.T, page, locale, dir string) {
	t.Helper()
	if want := `<html lang="` + locale + `" dir="` + dir + `">`; !strings.Contains(page, want) {
		t.Errorf("the page's document doesn't say %s:\n%.200s", want, page)
	}
}

// hasItsZone checks the page carries the app's own time zone,
// APP_TIMEZONE's, with the words it says its texts in: a page writes a time
// in that zone until it's open in a browser, whose own it then takes.
func hasItsZone(t *testing.T, page, zone string) {
	t.Helper()
	if want := `"zone":"` + zone + `"`; !strings.Contains(html.UnescapeString(page), want) {
		t.Errorf("the page doesn't carry the app's zone, %s:\n%.400s", zone, page)
	}
}

// rendersOnTheServer runs the app in dir, as it runs deployed, and checks a
// first visit comes back rendered on the server, by Node, with the home
// page's head, whose title is title, and its words in the language the app
// is in: words are what its language says them as.
func rendersOnTheServer(t *testing.T, dir, title string, words map[string]string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "ssr/build/ssr.mjs")); err != nil {
		t.Fatalf("the build has no SSR bundle where the server embeds it: %v", err)
	}
	withLanguage(t, dir, "vi", words)
	base, out := serveApp(t, dir, "APP_LOCALE=vi")
	page, header := firstVisit(t, base, out, `data-server-rendered="true"`)
	hasItsLanguage(t, page, "vi", "ltr")
	// The page says its own words in the request's language, as the server
	// says its own: the texts it gives t() are the language's here, so the
	// HTML it rendered has them.
	for text, said := range words {
		if !strings.Contains(page, said) {
			t.Errorf("the page doesn't say %q as %q, which its language has:\n%.400s", text, said, page)
		}
	}

	// The page says what a browser may do with it, and its scripts carry
	// the nonce its policy runs scripts by: the template's, Vite's, and
	// those from the server's head. The page object is data, not a script.
	policy := header.Get("Content-Security-Policy")
	_, nonce, _ := strings.Cut(policy, "'nonce-")
	nonce, _, _ = strings.Cut(nonce, "'")
	if nonce == "" || header.Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("the page's policy is %q, and its headers %v", policy, header)
	}
	scripts := 0
	for _, after := range strings.Split(page, "<script")[1:] {
		tag, _, _ := strings.Cut(after, ">")
		if strings.Contains(tag, `type="application/json"`) {
			continue
		}
		scripts++
		if !strings.Contains(tag, ` nonce="`+nonce+`"`) {
			t.Errorf("<script%s> hasn't the page's nonce, %s", tag, nonce)
		}
	}
	if scripts == 0 {
		t.Errorf("the page runs no scripts:\n%s", page)
	}
	// The head is the one the client's own code put there, on the server.
	hasItsHead(t, page, title)
	sendsItsBuildGzipped(t, base, page)
}

// sendsItsBuildGzipped fetches the first of the build's scripts page loads,
// from the app at base, as a browser does, and checks it comes gzipped, and
// whole once it's unzipped.
func sendsItsBuildGzipped(t *testing.T, base, page string) {
	t.Helper()
	_, after, ok := strings.Cut(page, `src="/build/assets/`)
	if !ok {
		t.Fatalf("the page loads none of the build's scripts:\n%s", page)
	}
	file, _, _ := strings.Cut(after, `"`)
	req, err := http.NewRequest("GET", base+"/build/assets/"+file, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	// Go's client unzips what it asked for itself, unless told not to ask.
	resp, err := (&http.Client{Transport: &http.Transport{DisableCompression: true}}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	vary := strings.Join(resp.Header.Values("Vary"), ", ")
	if resp.StatusCode != 200 || resp.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(vary, "Accept-Encoding") {
		t.Fatalf("%s came %d, as %q, varying by %q", file, resp.StatusCode, resp.Header.Get("Content-Encoding"), vary)
	}
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	whole, err := io.ReadAll(zr)
	if err != nil || len(whole) <= len(body) {
		t.Errorf("%s: %d bytes gzipped, %d unzipped: %v", file, len(body), len(whole), err)
	}
}
