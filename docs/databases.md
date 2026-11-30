# Databases

An app made with `-sqlite`, `-postgres` or `-mysql`, or with `-auth`, has
a database. It keeps what tug's packages keep, the background jobs, the
cache, the sessions with `SESSION_STORE=database`, the throttles' counts
and the events between the app's instances, a table each, and it keeps
the app's own. This page is the app's own: a table of posts, from its
migration to its tests, written as the starters write their tables, in
the plain app on SQLite. What Postgres and MySQL write otherwise is at
the end.

## The database

SQLite is one file, `app.db`, or wherever `DB_PATH` says, made as the app
first opens it. Postgres and MySQL are the server `DB_URL` names, as the
`.env` `tug new` writes it, with the `compose.yaml` that runs one in
development:

```sh
docker compose up -d
```

`db.go` opens it, `openDB`: SQLite's with a write-ahead log, so pages
read while a form writes, a write waiting its turn for five seconds
rather than fail, and each transaction taking the lock for writing as it
begins; a server's as a pool of connections. As the app starts, `main`
opens it and runs the migrations that haven't run, and hands it to
`newApp` as `data`, the `database` of `database.go`, which holds it,
`data.db`, beside what runs on it: the queue, `data.queue`, the hub that
carries events between the instances, `data.hub`, and the cache,
`data.cache`. The auth starter holds the same in `main.go`'s `app`, its
handlers' receiver.

## A table of the app's own

A table is made by a migration, a file of SQL in `migrations/`, which
`tug migrate new` names for when it's made:

```sh
tug migrate new create_posts
```

```sql
-- migrations/20261130093000_create_posts.sql

CREATE TABLE posts (
    id INTEGER PRIMARY KEY,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    body TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

-- down

DROP TABLE posts;
```

The app runs it as it next starts, as `tug dev` does at once, and
`./blog migrate` runs it on a deploy's database
([Migrations](migrations.md)).

## Its queries

The starters keep a table's SQL in a file of its own, `_db.go`, beside
the Go that's the same on any database, as `users.go` and `users_db.go`
are. An app is on one database, and keeps the split all the same: the
SQL is in one place, and the rest reads without it.

```go
// posts.go

package main

import (
	"database/sql"
	"errors"
	"time"
)

// Post is a post on the blog, as the posts table keeps it.
type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

// errNoPost is a post that isn't there.
var errNoPost = errors.New("no such post")

// posts is the posts table, a method a query, through dbtx: the database,
// or a transaction in it. Its SQL is in posts_db.go.
type posts struct {
	db dbtx
}

// in is the posts as tx reads and writes them, for a handler that writes
// in one transaction: see inTx.
func (ps *posts) in(tx *sql.Tx) *posts {
	return &posts{db: tx}
}
```

`dbtx` is `database.go`'s, the methods `*sql.DB` and `*sql.Tx` both
have, so the same queries run on the database and in a transaction.
Each takes the request's context, which ends a query the client has
gone from. A row that isn't there is the table's own error, `errNoPost`,
for a handler to answer with a 404 rather than an error page; and a time
is kept as Unix milliseconds, an integer, which reads back the same on
the three databases, as the starters' tables of tokens, notifications
and logins keep theirs.

```go
// posts_db.go

package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// add writes a new post, and gives it its ID and when it was made, kept in
// Unix milliseconds, as the starters' tables keep times.
func (ps *posts) add(ctx context.Context, p *Post) error {
	p.CreatedAt = time.Now()
	return ps.db.QueryRowContext(ctx,
		"INSERT INTO posts (title, slug, body, created_at) VALUES (?, ?, ?, ?) RETURNING id",
		p.Title, p.Slug, p.Body, p.CreatedAt.UnixMilli()).Scan(&p.ID)
}

// bySlug returns the post with this slug, or errNoPost.
func (ps *posts) bySlug(ctx context.Context, slug string) (*Post, error) {
	var p Post
	var created int64
	err := ps.db.QueryRowContext(ctx, "SELECT id, title, slug, body, created_at FROM posts WHERE slug = ?", slug).
		Scan(&p.ID, &p.Title, &p.Slug, &p.Body, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errNoPost
	}
	if err != nil {
		return nil, err
	}
	p.CreatedAt = time.UnixMilli(created)
	return &p, nil
}

// count is how many posts there are.
func (ps *posts) count(ctx context.Context) (int, error) {
	var n int
	err := ps.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&n)
	return n, err
}

// newest is a page of the posts, newest first, limit of them after offset.
func (ps *posts) newest(ctx context.Context, limit, offset int) ([]Post, error) {
	rows, err := ps.db.QueryContext(ctx,
		"SELECT id, title, slug, body, created_at FROM posts ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Post
	for rows.Next() {
		var p Post
		var created int64
		if err := rows.Scan(&p.ID, &p.Title, &p.Slug, &p.Body, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = time.UnixMilli(created)
		list = append(list, p)
	}
	return list, rows.Err()
}

// taken says whether err is a write that a unique index turned away, as a
// post's slug that's another's. Postgres's and MySQL's db.go have one.
func taken(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
```

A list is ordered by something unique, `id` after `created_at`, so two
posts made in one millisecond don't trade places between pages.

## Its pages

A plain app's handlers are functions, which take what they use of the
database as their closures, where the auth starter's are methods of its
`app`. `newApp` gains a line, before it returns the app:

```go
addPosts(app, data)
```

```go
// posts_pages.go

package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/cuonggt/tug"
	"github.com/cuonggt/tug/inertia"
	"github.com/cuonggt/tug/queue"
	"github.com/cuonggt/tug/validate"
)

type PostsIndexProps struct {
	Posts tug.Paginated[Post] `json:"posts"`
}

type PostsShowProps struct {
	Post Post `json:"post"`
}

var (
	PostsIndex = tug.Page[PostsIndexProps]("Posts/Index")
	PostsShow  = tug.Page[PostsShowProps]("Posts/Show")
)

// PostInput is what the form of a new post sends.
type PostInput struct {
	Title string `json:"title" validate:"required,max=200"`
	Slug  string `json:"slug" validate:"required,max=100"`
	Body  string `json:"body" validate:"required"`
}

// addPosts adds the posts' routes to the app, each handler given what it
// uses of data, the database, as a closure.
func addPosts(app *tug.App, data *database) {
	ps := &posts{db: data.db}
	// A job of the app's own, run beside the server once a post is made: an
	// app sends the post to its subscribers here, say.
	announce := queue.Handle(data.queue, "announce-post", func(ctx context.Context, id int64) error {
		slog.InfoContext(ctx, "announcing a post", "id", id)
		return nil
	})
	app.Get("/posts", listPosts(ps)).Name("posts.index")
	app.Get("/posts/{slug}", showPost(ps)).Name("posts.show")
	app.Post("/posts", createPost(data, ps, announce)).Name("posts.store").Takes(PostInput{})
}

func listPosts(ps *posts) tug.HandlerFunc {
	return func(c *tug.Ctx) error {
		page, err := tug.Paginate(c, 10,
			func() (int, error) { return ps.count(c.Context()) },
			func(limit, offset int) ([]Post, error) { return ps.newest(c.Context(), limit, offset) })
		if err != nil {
			return err
		}
		return PostsIndex.Render(c, PostsIndexProps{Posts: page})
	}
}

func showPost(ps *posts) tug.HandlerFunc {
	return func(c *tug.Ctx) error {
		p, err := ps.bySlug(c.Context(), c.Param("slug"))
		if errors.Is(err, errNoPost) {
			return tug.NewHTTPError(http.StatusNotFound, c.T("post not found"))
		}
		if err != nil {
			return err
		}
		c.Head(inertia.Title(p.Title))
		return PostsShow.Render(c, PostsShowProps{Post: *p})
	}
}

func createPost(data *database, ps *posts, announce *queue.Kind[int64]) tug.HandlerFunc {
	return func(c *tug.Ctx) error {
		var in PostInput
		if err := c.BindValid(&in); err != nil {
			return err
		}
		p := &Post{Title: in.Title, Slug: in.Slug, Body: in.Body}
		// The post, the job that announces it, and the event that tells the
		// pages open on the posts, are kept together, as the transaction
		// commits, or not at all.
		err := data.inTx(c.Context(), func(tx *sql.Tx) error {
			if err := ps.in(tx).add(c.Context(), p); err != nil {
				return err
			}
			if err := announce.In(data.jobs.in(tx)).Push(c.Context(), p.ID); err != nil {
				return err
			}
			return data.hub.In(data.broadcasts.in(tx)).Publish(c.Context(), "posts", "created", map[string]any{"slug": p.Slug})
		})
		if taken(err) {
			return validate.Errors{"slug": c.T("That slug is another post's.")}
		}
		if err != nil {
			return err
		}
		Success.Set(c, c.T("Post published."))
		return c.RedirectRoute("posts.show", p.Slug)
	}
}
```

The list is `tug.Paginate`'s, ten posts a page by `?page`, over the
table's count and a page of it, as [Pagination](pages.md#pagination)
has it. A post that isn't there is a 404, which the app's error page
shows. A slug that's another post's is a form's error, as a check of the
handler's own is ([Forms](forms.md#checks-of-the-handlers-own)): the
unique index decides, as two posts sent at once can't both pass a look
first. The components, `Posts/Index` and `Posts/Show`, are pages as
[Getting started](getting-started.md#add-a-page) adds one, typed by the
props `tug gen` writes.

## A write, with its jobs and events

`data.inTx` runs a function in one transaction, commits it, and then
wakes the queue. What the function writes through a table's `in(tx)`,
the jobs it pushes about it with `Kind.In(data.jobs.in(tx))`, and the
events it publishes with `data.hub.In(data.broadcasts.in(tx))`, are kept
together, or not at all: a post whose job of announcing it is lost, or
whose page is told of a post that never was, can't happen. The auth
starter's is `a.inTx`, as registering pushes its mail.

Inside it, the function writes through `tx` alone, as a write outside it
waits for it, and does nothing slow, a request to another service say:
the transaction holds what it writes until it ends, and on SQLite, which
has one writer, it holds every other write too. A slow step is a job,
which runs once the transaction has committed.

## Its tests

```go
// posts_test.go

package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/cuonggt/tug/tugtest"
)

func TestAPostIsMadeAndShownBySlug(t *testing.T) {
	c := newClient(t)
	r := c.Post("/posts", map[string]any{"title": "Hello", "slug": "hello", "body": "The first post."})
	if r.Location() != "/posts/hello" {
		t.Fatalf("making a post: %v", r)
	}
	r = r.Follow()
	if post := tugtest.Props(r, PostsShow).Post; post.Title != "Hello" || r.Page.Flash["success"] != "Post published." {
		t.Errorf("the post's page shows %+v, with the flash %v", post, r.Page.Flash)
	}
}

func TestAPostsSlugIsItsOwn(t *testing.T) {
	c := newClient(t)
	c.Get("/posts")
	post := map[string]any{"title": "Hello", "slug": "hello", "body": "The first post."}
	c.Post("/posts", post)
	if errs := c.Post("/posts", post).Follow().Errors(); errs["slug"] != "That slug is another post's." {
		t.Errorf("a second post with the slug: errors %v", errs)
	}
}

func TestAPostThatIsntThereIsNotFound(t *testing.T) {
	if r := newClient(t).Get("/posts/nope"); r.Code != http.StatusNotFound {
		t.Errorf("a post that isn't there: %v", r)
	}
}

func TestThePostsAreListedNewestFirstTenAPage(t *testing.T) {
	app := newTestApp(t)
	// Twelve posts, written straight to the table, as a test can.
	ps := &posts{db: app.db}
	for i := range 12 {
		if err := ps.add(t.Context(), &Post{Title: fmt.Sprint("Post ", i), Slug: fmt.Sprint("post-", i), Body: "..."}); err != nil {
			t.Fatal(err)
		}
	}
	c := app.client()
	first := tugtest.Props(c.Get("/posts"), PostsIndex).Posts
	if len(first.Data) != 10 || first.Data[0].Slug != "post-11" || first.Total != 12 {
		t.Errorf("the first page has %d of %d, the newest %q", len(first.Data), first.Total, first.Data[0].Slug)
	}
	second := tugtest.Props(c.Get("/posts?page=2"), PostsIndex).Posts
	if len(second.Data) != 2 || second.Data[1].Slug != "post-0" {
		t.Errorf("the second page has %+v", second.Data)
	}
}

func TestAPostIsToldOfAsItsMade(t *testing.T) {
	app := newTestApp(t)
	events := app.hub.Subscribe(t.Context(), "posts")
	app.client().Post("/posts", map[string]any{"title": "Hello", "slug": "hello", "body": "The first post."})
	select {
	case e := <-events:
		if e.Name != "created" || string(e.Data) != `{"slug":"hello"}` {
			t.Errorf("told %s %s", e.Name, e.Data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the pages open on the posts weren't told of the new one")
	}
}
```

Each test has a database of its own, `testDB`'s, with every migration
run, the app's own among them: on SQLite a new file, and on a server a
database made for the test, on `DB_URL`'s server or `compose.yaml`'s,
and dropped once it ends, so a test's rows are its own. `newTestApp` is
the app on it, with its jobs and its events running, and `newClient` a
browser with the app open
([Testing](testing.md)). A test writes rows straight to the table, as the
list's does, and `execSQL` changes one behind the app's back, as to have
time pass. On a server, the tests take its URL:

```sh
DB_URL='postgres://postgres:secret@127.0.0.1:5432/postgres?sslmode=disable' go test ./...
```

## On each database

The page's SQL is SQLite's. A plain app is made with one database, and on
Postgres or MySQL, the table and its queries change in a few places:

- **The table:** an ID is `bigint GENERATED ALWAYS AS IDENTITY PRIMARY
  KEY` on Postgres, and `BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY` on
  MySQL, where a column with an index is a `VARCHAR`, `slug VARCHAR(100)
  NOT NULL UNIQUE`, as MySQL indexes no whole `TEXT`.
- **A placeholder** is `?` on SQLite and MySQL, and `$1`, `$2` on
  Postgres.
- **A new row's ID** is `RETURNING id` on SQLite and Postgres. MySQL has
  no `RETURNING`, so `add` reads it from the write:

  ```go
  res, err := ps.db.ExecContext(ctx,
  	"INSERT INTO posts (title, slug, body, created_at) VALUES (?, ?, ?, ?)",
  	p.Title, p.Slug, p.Body, p.CreatedAt.UnixMilli())
  if err != nil {
  	return err
  }
  p.ID, err = res.LastInsertId()
  return err
  ```

- **A unique index's error:** Postgres's and MySQL's `db.go` have
  `taken`, which the starters' tables share, and `posts_db.go` leaves
  its own out.
- **An upsert**, a row written whether it's there or not, is `INSERT ...
  ON CONFLICT (slug) DO UPDATE SET ...` on SQLite and Postgres, and
  `INSERT ... ON DUPLICATE KEY UPDATE ...` on MySQL.
- **Writes at once:** SQLite has one writer, so a transaction takes the
  lock for writing as it begins, and the others wait their turn; Postgres
  and MySQL lock the rows a transaction writes, and MySQL's connections
  are `READ COMMITTED`, in UTC, as `db.go` sets them.

## What's not here

- **An ORM**, which tug's core leaves out, as the starters' tables have
  no need of one. An app can take one, GORM say, or sqlc's queries made
  from its SQL, or sqlx, over the same `*sql.DB`, `data.db`, and the
  starters' tables go on as they are.
- **Seeds and factories:** a test writes the rows it needs, as the list's
  test does, and development data is a command of the app's, which `tug
  run` runs ([the CLI](cli.md#tug-run)).
