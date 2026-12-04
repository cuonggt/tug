# tug

A web framework for Go apps whose frontend is [Inertia.js](https://inertiajs.com):
React pages rendered with props straight from Go handlers, with no API in
between, and the whole app shipped as one binary.

The name: a tugboat is small, and moves ships many times its size.

**Status: v1.** Within v1, an app that builds and passes its tests on one
release does on every later one, as [Upgrading](docs/upgrading.md#versions)
says. v1.11.0 is the latest release: the framework, its CLI,
background jobs, on a schedule in any time zone too, pushed in the app's
own transactions, and so many at once or a second across the instances,
server-side rendering, tests of an app's pages, uploads kept on the app's
disk or in S3, limits on routes and on guessing passwords, counted across
the app's instances, the client's address behind its proxies, signed
links, what tug and the app say in the request's language, a page's own
words among it, which the document around it says it's in, the mail an
account gets in the language it keeps, a date and a number written as that
language writes them, a time in the reader's own zone, a page in a
language written right to left laid out that way, lists in
pages, the app's own commands, a cache and locks across the instances,
mail with copies, files and a link to unsubscribe, downloads, streams and
server-sent events, the app's own values encrypted, events broadcast to
the pages open on every instance, and who's on a channel, what a user may
do with a thing,
headers that say what a browser may do with a page, and which of its
powerful features none may use, a Content-Security-Policy that runs its
own scripts and styles alone, the database's
tables made and changed by files of SQL, each run once, the route that
answered each request and how each job ran, for the app's metrics, each
request under `tug dev` kept for Inertia's DevTools, the frontend's build
sent gzipped by the app itself, forms typed by the structs their routes'
handlers bind, flash data typed by its declared keys, jobs whose log
lines say which request pushed them, a server error shown while
debugging on a page of where it came from, in the app's source, the
app's routes listed, each with the line that added it, a page's title
and description given from Go, which a first visit's HTML has too,
whole numbers past JavaScript's safe range sent as BigInts, the mail an
app sends under `tug dev` kept in a mailbox it shows as a mail program
would, HTTPS served by the app itself, with its certificates from Let's
Encrypt, sessions kept on the server where they hold more than a cookie
takes, and starters in React, Vue or Svelte, whose notes tell a coding
agent how to change them, one with accounts, from
registering to two-factor logins, passkeys, in place of a password too,
logging in with a Google or GitHub account, a profile photo, API tokens,
notifications in the app and by mail, and the browsers an account is
logged in from, each to log out, in SQLite, Postgres or MySQL.
[The guide](docs/README.md) covers all of it, each package's
documentation on [pkg.go.dev](https://pkg.go.dev/github.com/cuonggt/tug)
has examples that run, and [docs/roadmap.md](docs/roadmap.md) has how it
was built.

```sh
go install github.com/cuonggt/tug/cmd/tug@latest
tug new blog                                        # a new app, in ./blog; -auth for accounts, -sqlite for a database
cd blog
tug dev                                             # http://localhost:8080, rebuilt and reloaded as it changes
```

```go
type PostsIndexProps struct {
	Posts []Post                   `json:"posts"`
	Stats inertia.DeferProp[Stats] `json:"stats"` // fetched after the page shows
}

var PostsIndex = tug.Page[PostsIndexProps]("Posts/Index") // resources/js/pages/Posts/Index.tsx

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{
		Posts: store.List(),
		Stats: inertia.Defer(store.Count),
	})
}

type PostInput struct {
	Title string `json:"title" validate:"required,max=80"`
	Body  string `json:"body" validate:"required"`
}

func create(c *tug.Ctx) error {
	var in PostInput
	if err := c.BindValid(&in); err != nil {
		return err // back to the form with its errors; a field being filled in is checked here too
	}
	post := store.Add(in)
	c.Flash("success", "Post created") // usePage().flash on the next page
	return c.RedirectRoute("posts.show", post.ID)
}
```

[`examples/inertia`](examples/inertia/main.go) is the whole app: React
pages, a deferred prop, forms that check each field as it's left, flash
messages, posts that show in every browser open as they're made, the Vite
dev server with hot reload, and the frontend embedded in the binary for
production. Handlers that aren't pages look like this:

```go
func main() {
	app := tug.New() // ADDR or PORT, and APP_DEBUG, from the environment
	app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

	app.Get("/posts/{id}", showPost).Name("posts.show")

	if err := app.Run(); err != nil { // graceful shutdown on SIGINT and SIGTERM
		log.Fatal(err)
	}
}

func showPost(c *tug.Ctx) error {
	var in struct {
		ID int64 `path:"id"`
	}
	if err := c.Bind(&in); err != nil {
		return err // /posts/abc is a 404
	}
	post, ok := posts[in.ID]
	if !ok {
		return tug.NewHTTPError(http.StatusNotFound, "post not found")
	}
	return c.JSON(http.StatusOK, post)
}
```

[`examples/api`](examples/api/main.go) is a complete JSON API.

## What's here

- **The CLI**, `tug`: `tug new` makes an app, ready to run, with a .env
  and a fresh APP_KEY, and a frontend of React, or with `-vue` or
  `-svelte`, of Vue or Svelte. `tug upgrade` brings it what the starter has
  gained since, merged into its own changes, with what clashes marked, and
  the migrations the starter changed listed for it to write. `tug dev` runs
  it with Vite: Go is rebuilt and restarted as it changes, and the browser
  reloaded, and `tug run` runs one of its commands with its `.env`, as
  `tug run migrate status`. `tug gen` writes the
  TypeScript of each page's props and of the named routes, with a typed
  `route()`, of what each route's form sends, the struct its handler binds,
  with a `form()` of its path and method, and of the flash data's keys, so
  the frontend, its forms and flash among it, is checked against the Go.
  `tug routes` lists the app's routes, each with the line that added it,
  and its handler as that line has it. `tug build` makes one static
  binary with the frontend in it, which sends its scripts and styles
  gzipped, and the app comes with a Dockerfile for a distroless image, and
  an `AGENTS.md`, for a coding agent: how to add a page, a form, a table or
  a test as tug has it done, the rules the code doesn't show, the
  commands that check a change, and how to see it running, by the files
  tug keeps of each request's page and props, and of the mail, with an
  account to log in as, `tug run account`.
- **Inertia pages** (package `inertia`), to the whole v3 protocol: a first
  visit gets HTML with the page object, later visits get JSON.
  `tug.Page[Props]` ties a component to the props it takes, and props nest
  at any depth.
  - **Loading:** `Lazy`, `Optional`, `Always` and `Defer` props, worked
    out concurrently. `Defer(...).Rescue()` turns a failure into Inertia's
    rescue slot rather than a failed page.
  - **Merging:** `Merge` props, prepended or deep-merged, and matched on a
    key. `Scroll` pages a list for `<InfiniteScroll>`.
  - **Pagination:** `tug.Paginate` is the page of a list `?page` asks for,
    from the app's own count and query, with where it sits and a pager's
    links, under the keys Laravel's paginators write; `SimplePaginate`
    without a count, and `CursorPaginate` by cursor. Each feeds `Scroll`
    too.
  - **Once:** `Once` props stay on the client until they expire.
  - **Partial reloads** reach nested props by path.
  - **Live props:** `.Live(inertia.On(url, events...))` has the client
    refresh a prop as an event comes on a route of `c.Events`, through the
    transport tug gen writes, `live.ts`; `inertia.Event` carries values,
    which spare the reload, and leaves out the page that made the change.
  - **QUERY:** `Router.Query` takes a search in a request's body, which
    `Bind` and the paginators read, and whose page the client reloads by
    `QUERY` with the same body.
  - **Redirects:** a browser running an old build reloads. A 302 after a
    PUT, PATCH, DELETE or QUERY becomes a 303, and a redirect to a
    `#fragment` keeps it.
  - **Error pages:** errors show as a page (`Config.ErrorPage`) with their
    own status.
  - **Empty lists:** nil slices go out as `[]`, never `null`.
  - **A page's head:** `c.Head` gives a page its title, its description
    and the tags a link's preview is made from, from Go, each escaped,
    which the client keeps in the document's head, and a first visit's
    HTML has too, for search engines and previews, without SSR.
  - **Big integers:** `inertia.BigInt` goes to the page as a JavaScript
    `BigInt`, past the safe range of a number too, and is a `bigint` in
    TypeScript.
  - **DevTools:** under `tug dev`, each request is kept for Inertia's
    DevTools, the browser's panel: its route and the function that
    answered, where the page was rendered, each prop with its type and
    value, and the headers and bodies, with secrets redacted, in a file
    of JSON a coding agent reads too.
- **Server-side rendering** (package `ssr`), when an app wants it, as
  `tug new -ssr` makes one: a first visit's page comes with its HTML, for
  search engines and pages that show before their scripts run, rendered by
  Inertia's own SSR in Node, which the app runs beside it, from the SSR
  build it embeds. Without Node, pages render in the browser, as they
  would anyway.
- **Forms**: `c.BindValid` binds and checks a request by `validate` tags
  (package `validate`, go-playground/validator's rules, and the app's own,
  with `validate.Rule`) and checks of the handler's own. A form that
  doesn't validate goes back with its errors in the `errors` prop, under an
  error bag when the form names one; an API client gets a 422. A message
  names a field as a person reads it, "first name is required", by its
  `label` tag or its key made into words. Precognition, a form checking
  each field as it's left, is answered without running the rest of the
  handler.
- **Languages** (package `lang`): what tug says to a person, a form's
  errors, a 429, an error page's status, and what the app says with `c.T`,
  in the request's language: the app's choice, or else the browser's
  `Accept-Language`, from a JSON file for each language, keyed by the
  English, as Laravel's `lang/vi.json` is, with plurals by each language's
  rules. A page says its own words in the language too, `t('Say hello')`
  and `choice()` over the same file, which tug gen writes the TypeScript
  of. `tug lang vi` writes the file, with every text the app and its pages
  say, and the root template says the language a page is in,
  `<html lang="{{ .Locale }}">`. Mail has no request to ask: a job says
  its words in the reader's own language, `lang.Catalog.In`'s, which the
  auth starter keeps in a column of the account. A date and a number are
  written the language's way too: `n()` and `d()` in a page, the browser's
  own `Intl`, and `Words.Number` in Go, which a text's `:count` goes
  through. A time is in the app's zone, `APP_TIMEZONE`'s, and in the
  reader's own once the page is in their browser. A language written right
  to left says so, `<html dir="rtl">`, as `lang.Dir` has it, and the
  starters' pages mirror themselves, laid out by what names a start and an
  end.
- **Encryption** (package `crypt`): the app's own values, as a token for
  another service kept in a column, sealed with AES-256-GCM, under a key
  for their purpose alone, derived from `APP_KEY`, bound to their row if
  the app likes, and moved to a new key after a rotation, as tug's own
  are. `tug key` makes a key.
- **Sessions** (package `session`): in an encrypted cookie, keyed by
  `APP_KEY`, with flash data, written as they change and once a minute
  while they're in use, so a page's scripts, or another tab's reload,
  never put back a cookie a login replaced. `c.Flash` reaches the next
  page shown, after a redirect, a `c.Location` or neither, and only that
  one, and `c.ForgetFlash` takes a key back.
- **Files** (package `storage`): uploads, from an Inertia form with its
  progress, kept in a directory the app serves, or in S3 or any service
  that speaks its API, Cloudflare R2 and MinIO among them, with S3's
  signatures on the standard library, by keys or the role an app on AWS
  runs as. `validate` checks an upload's size
  and what it is, from its first bytes rather than its name, and a page
  gets a link to it, public or signed until it expires. What's served
  can't run as the app: its type is its bytes', and anything but an image
  is a download. A file too big to go through the app goes straight to the
  disk by a signed link, `UploadURL`, which holds the upload to one key,
  one method and the type it says it is, and `Checked` looks at what
  landed before the app keeps it. A disk says what it holds, `List`, a
  page of a bucket's keys at a time, and moves a file about inside
  itself, `Copy` and `Move`, which a bucket does itself, so no byte of it
  goes through the app.
- **Accounts**: `tug new -auth` makes an app where people register and
  verify their email, or register with a passkey from a link mailed to
  them, with no password at all, log in, with a code from an
  authenticator app too once they turn that on, or with a passkey, or
  with an account they have somewhere else, Google's or GitHub's, which
  they link on their security page, reset
  a forgotten password, or get back in having lost their passkey, by
  email, change their profile and photo, password, set or removed, and
  appearance in settings, see the browsers they're logged in from and
  log one out, and make API tokens, for a script or another service to
  call the app's API with, hear of each change to their account that
  could hand it to someone else, a login from a new browser too, at once
  in the app, by its bell, and by mail, the old email too, with the users
  in SQLite, backed up every night onto the app's disk, or with
  `-postgres` or `-mysql`, in Postgres or MySQL, and a
  frontend of Tailwind and shadcn's components, as Laravel's starter kits
  have, in React, Vue or Svelte. Its handlers are the app's own code, on package
  `auth`, which has the parts where a slip is a security hole: argon2id
  password hashes, logins that end when the password changes, each with
  an ID of its own, by which the app ends one from another browser, signed
  tokens for reset, verification and registration links, two-factor codes
  and recovery codes kept encrypted, passkeys, WebAuthn's checks on the standard
  library, logins with another site, OAuth 2.0's code flow with PKCE,
  asking for the password again, API tokens kept as their hashes,
  throttles on guessing, whose counts every instance of the app shares,
  and abilities, what a user may do with a thing, whose no is a 403 that
  says why.
- **Migrations** (package `migrate`): the database's tables, made and
  changed by files of SQL, named for when they were made, which `tug
  migrate new` writes, each run once, in order, as the app starts, and by
  its binary's `migrate` command, which lists them and undoes the last.
  What ran is kept with a hash of its SQL, so a file changed after it ran
  is caught, and instances starting at once take turns. The auth
  starter's tables are its migrations, one for each, in SQLite, Postgres
  or MySQL, and a plain app made with `-sqlite`, `-postgres` or `-mysql`
  has the same, but the accounts', for its jobs, cache and sessions.
- **Mail** (package `mail`): through an SMTP server, or under `tug dev`
  kept in a mailbox the app shows at `/_tug/mail`, each mail as a mail
  program would show it, with copies, a `Bcc` no one sees, replies to
  another address, files, and a link to unsubscribe in one click, as
  Gmail and Yahoo ask of mail sent in bulk.
  `mailtest.Outbox` keeps what an app sends, for its tests, which read it
  in order, or by who it went to.
- **Background jobs** (package `queue`): work a request starts and doesn't
  wait for, such as a mail, kept by a store such as a table in the app's
  database, so a failure or a restart doesn't lose it. A job that fails
  runs again after a wait that grows, and the workers run beside the
  server with `app.Go`, finishing what they have as the app stops. Jobs
  run on a schedule too, with `Every` or a cron expression, on UTC's
  clock or a time zone's, through its daylight saving as cron goes, once
  across all instances. A unique kind keeps one job waiting for each
  value, however often it's pushed, at the latest push's time if it likes,
  and runs them one at a time if it likes. A kind runs so many at once at
  most, or starts so many a second, counted on all the instances, and
  says, with `OnFail`, when a job has failed for good, and with `Observe`,
  how each run went, for the app's metrics. A job pushed in the app's own
  transaction is kept with what else it writes, or not at all. A job
  carries what the app lists from the context it was pushed from, and
  runs with it: the ID of the request that pushed it, which the queue's
  lines of it say, or a trace. Jobs that must run in order are a chain,
  each step pushed as the one before it is done, so one is on the queue
  at a time, and a set whose end is itself something to do is a batch,
  whose last job runs its `Then`, on the one instance that ends it.
  The auth starter sends its mail this way, with its jobs in its
  database, where on Postgres or MySQL the claims of several instances
  skip each other's jobs rather than wait for them, and its binary lists
  the jobs that failed for good, with the request each came from, and
  runs them again, and says where its batches stand: `./blog jobs`.
- **Cache** (package `cache`): what's slow to work out, kept for a while
  where every instance of the app finds it, such as a table in its
  database, as the auth starter has, with `cache.Remember`, which works a
  value out once however many ask for it at once, and locks that hold
  across the instances, for an import or a command that mustn't run twice
  at once.
- **Broadcasting** (package `broadcast`): events on channels, as `posts`
  or `users.42`, to the pages that follow them on every instance of the
  app, through `c.Events`, carried by its database, as the auth starter
  has it: Postgres's `NOTIFY`, or a table in SQLite and MySQL, and in the
  transaction that makes the change, or not at all. A post made in one
  browser shows in the others, and the auth starter's page that asks to
  verify the email moves on once the link is followed on the phone.
  `Enter` says who's following a channel, presence: those on it hear as a
  member comes or goes, `Here` is who's there, and the starter's security
  page says which of the account's browsers has a page open.
- **Tests** (package `tugtest`): Inertia's client, for Go's tests of an
  app's pages, which need no browser or frontend build. Its visits keep
  the cookies the app sets and follow its redirects, upload files as the
  browser does, and a page's props read into the struct its `tug.Page`
  declares: `tugtest.Props(r, Dashboard).User`. It keeps the page it's on,
  as a browser does: a partial reload merges into it, a list that pages
  through appends, and a once prop is kept and asked for once. The
  starters' tests use it.
- **Vite** (package `vite`): tags from the dev server while it runs, with
  the React refresh preamble, and from the build's manifest otherwise, with
  CSS and preloads, the scripts with the page's nonce. The built files are
  served, and cached for a year.
- **Routing** on net/http's `ServeMux`: method routes, groups with their own
  middleware, and named routes with `app.URL("posts.show", 42)`. Paths match
  exactly, so `/` is only the home page, and `{name...}` takes everything
  under a path. A trailing slash redirects to the route without it, and a
  wrong method is a 405 with `Allow`. Links that leave the app, as in
  mail, are whole, from `APP_URL`, never the request's `Host`, and
  `app.SignedURL` makes ones only the app could have, until they expire,
  for a route `tug.Signed` wraps. `tug.Limit` puts a limit on a route, by
  address or user: a 429, with `Retry-After`, past it. `tug.RouteOf` says
  which route answered a request, `GET /posts/{id}`, for the app's
  middleware to label its metrics by, and `Logger` logs it.
- **Handlers return errors.** `tug.NewHTTPError(404, "post not found")`
  picks the status. Any other error is a 500 whose details stay in the log,
  or, with `APP_DEBUG=true`, show on a page of the error, a panic's stack
  with the app's source around it, the route that answered and the
  request, which Inertia's client shows in its modal. A panic is a 500
  with its stack in the log. Errors are JSON for a client that asks for
  JSON.
- **Files, downloads and streams:** `c.File` sends one of the app's
  files, with ranges, `c.Download` a file to save, its name however it's
  written, Vietnamese, quotes and all, `c.StreamDownload` a CSV made a row
  at a time, and `c.Events` server-sent events, for a page to follow work
  as it goes, ended as the app shuts down.
- **`c.Bind`** fills a struct from path values, the query, and a JSON or
  form body, files included, by struct tags. A value that doesn't parse is
  a 400 that names the field, "age must be a whole number"; a bad path value
  is a 404.
- **Middleware** is `func(http.Handler) http.Handler`: `RequestID`, `Logger`
  (through slog), `Recover`, `CSRF`, which is Go's
  `http.CrossOriginProtection`, so there are no tokens, `CORS`, for an API
  other sites' pages call,
  `TrustProxies`, which reads the client's address past the app's load
  balancers, from the end of `X-Forwarded-For`, for `c.IP()`, `Headers`,
  which says what a browser may do with a response, as be framed by
  another site, or use the camera, the microphone and the other powerful
  features no page asks for, and holds it to HTTPS, and `CSP`, a
  Content-Security-Policy that runs only the scripts that carry a nonce
  made for the response, which the root template gives Vite's tags and its
  own, and the styles too, with `StyleNonce`, and logs what browsers report
  it blocked.
- **`app.Run`** listens on `ADDR` or `PORT`, and on SIGTERM stops taking
  connections and lets the requests in flight finish. With `TLS_DOMAINS`,
  on a machine of its own, it serves HTTPS itself, and HTTP/2, on `:443`,
  with a certificate for each domain from Let's Encrypt (package
  `letsencrypt`), asked for as it starts, kept, and renewed, and `:80`
  sends each request to HTTPS; or with `TLS_CERT` and `TLS_KEY`, a
  certificate of the app's own, read again as it's renewed. Under
  systemd, it serves on the sockets a `.socket` unit hands it, which
  systemd holds as the app restarts, so a deploy refuses no request. Given
  one of the app's commands, as `./blog jobs`, which `app.Command` adds,
  it runs that in place of serving, in the app as `main` made it.

tug needs Go 1.26. Its dependencies are go-playground/validator, for
package `validate`, and golang.org/x/crypto, for argon2id in package `auth`
and autocert in package `letsencrypt`, with golang.org/x/net, for the
domain names autocert reads; the rest is the standard library.

## Benchmarks

An Inertia page, a post and its comments, served by an app as `tug new`
makes one, with its session, CSRF and Content-Security-Policy, in one
process that uses every core:

<!-- bench:http -->

| | Visits a second | p99 | First visits a second | p99 |
|---|--:|--:|--:|--:|
| **tug** | 47,137 | 5.54 ms | 44,114 | 6.43 ms |

<!-- /bench:http -->

<!-- bench:footprint -->

| | Start | Memory, started | Memory, under load | Memory, after | Size |
|---|--:|--:|--:|--:|--:|
| **tug** | 14 ms | 5.9 MB | 18.7 MB | 18.7 MB | 9.7 MB |

<!-- /bench:footprint -->

<!-- bench:http-machine -->

Measured 2026-12-01 on Apple M1 Max, 10 cores, 32 GB, macOS 27.2.1.

<!-- /bench:http-machine -->

[docs/benchmarks.md](docs/benchmarks.md) has how these were measured, what
tug adds to a request over ServeMux, Go's own router, the time it takes to
render a page, and how to run them.

## Development

```sh
go test -race ./...
go test -run '^$' -bench . -benchmem .    # tug next to ServeMux alone; bench/ has the rest
ADDR=127.0.0.1:8080 go run ./examples/api
```

The Inertia example, from `examples/inertia`:

```sh
npm install
npm run dev                               # the Vite dev server
ADDR=127.0.0.1:8080 go run .              # in another terminal
npm run build && npx playwright test      # end to end, in Chrome
```
