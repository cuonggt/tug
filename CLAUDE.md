# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

tug is a Go web framework for apps whose frontend is Inertia.js v3: Go
handlers render React, Vue or Svelte pages with props, with no API in
between. It is built in milestones, and `docs/roadmap.md` has the plan,
the decisions behind it and where it stands: M1 to M80 are done, which is
the HTTP core, Inertia pages with Vite, forms and validation, the rest of
the v3 protocol, the CLI, v0.1.0 (the auth starter and the guide), the
auth starter made whole (v0.2.0): email verification, remember me,
password confirmation, two-factor logins, settings, and a Tailwind and
shadcn/ui frontend, and background jobs (v0.3.0): package `queue`, which
the auth starter sends its mail with, jobs on a schedule (v0.4.0),
server-side rendering (v0.5.0): package `ssr`, with Node beside the app,
and `tug new -ssr`, tests of an app's pages (v0.6.0): package `tugtest`,
which the starters' tests use, cron in time zones and unique jobs
(v0.7.0), in package `queue`, passkeys (v0.8.0): `auth.Passkeys`, and in
the auth starter, Vue and Svelte starters (v0.9.0): `tug new -vue` and
`-svelte`, and a browser suite that drives the auth starter in each, and
the queue made whole (v0.10.0): jobs pushed in the app's own transaction,
a unique job at its latest push's time or one at a time, and the jobs
that failed listed and run again by the auth starter's `jobs` command,
files (v0.11.0): package `storage`, a local disk or S3, with signed
links, `validate`'s tags for uploads, `tugtest.File`, and the auth
starter's profile photo, Postgres and MySQL (v0.12.0): `tug new
-auth -postgres` and `-mysql`, the auth starter's SQL in a layer per
database, jobs claimed with `SKIP LOCKED`, and `tug.Generating`, and
throttles across instances (v0.13.0): `auth.ThrottleStore`, the auth
starter's throttles counted in its database, and `tug.Limit`, a limit
for a route, proxies and signed links (v0.14.0):
`middleware.TrustProxies` and `c.IP`, `Config.URL` from `APP_URL`, which
`tug dev` sets, `AbsoluteURL`, and `SignedURL` with `tug.Signed`,
languages (v0.15.0): package `lang`, what tug says, a form's errors among
it, and `c.T`, in the request's language, fields named by their `label`
tags or their keys in words, `validate.Rule`, and `tug lang`,
pagination (v0.16.0): `tug.Paginate`, `SimplePaginate` and
`CursorPaginate`, with the app's own queries, commands (v0.17.0):
`app.Command`, which `Run` runs in place of serving, as the auth
starter's `jobs`, cache and locks (v0.18.0): package `cache`, with
`cache.Remember`, and locks that hold across instances, and the auth
starter's cache in its database, and mail made whole (v0.19.0): copies,
a `Bcc` no one sees, replies to another address, files, the app's own
headers, and a link to unsubscribe in one click, in `mail.Message`, and
`mailtest.Outbox`, which the auth starter's tests use, and downloads and
streams (v0.20.0): `c.File` and `FileFS`, with ranges, `c.Download`, a
file to save by its name however it's written, `c.Stream` and
`StreamDownload`, a body made as it's sent, and `c.Events`, server-sent
events, which the app's shutdown ends, and encryption (v0.21.0):
package `crypt`, the app's own values sealed under a key for their
purpose alone, bound to their owner, with `Stale` for a rotation,
`auth.TwoFactor` sealing the same way, and `tug key`, and API tokens
(v0.22.0): `auth.AccessTokens`, kept as their hashes, `middleware.CORS`,
`CSRF`'s paths let through, and in the auth starter, a settings page of
tokens, and `/api`, which takes one in place of a login, and
broadcasting (v0.23.0): package `broadcast`, events on channels, to the
pages that follow them on every instance, through `c.Events`, carried by
the app's database, `NOTIFY` or a table, in its transaction or not at
all, and in the auth starter, the page that asks to verify the email
moving on once it's verified elsewhere, and the queue further (v0.24.0):
a kind's jobs so many at once, `queue.AtOnce`, or so many a time,
`queue.Rate`, through a `Limiter`, as `auth.Throttle`, on every instance
together, and `queue.OnFail`, when a job has failed for good, and
authorization (v0.25.0): `auth.NewAbility`, what a user may do with a
thing, whose no, an `auth.Denial`, tug answers with a 403 by its
`StatusCode`, and an `auth.Gate` asked first, and notifications
(v0.26.0): in the auth starter, each change to an account that could
hand it to someone else kept in its transaction, heard on the user's
channel by the header's bell, listed, and mailed, the old email told of a
new one, and `mailtest.Outbox`'s `NextTo`, and
security headers (v0.27.0): `middleware.Headers`, and `middleware.CSP`,
a Content-Security-Policy that runs the scripts with a nonce made for the
response, which inertia hands the root template as `.Nonce`, and Vite's
tags take first, and logs the reports it answers itself, and the
starters' pages under it, and migrations (v0.28.0): package `migrate`,
the database's tables made and changed by files of SQL in `migrations/`,
named for when they were made, run once each, in order, as the app
starts, and by the auth starter's `migrate` command, kept by name and a
hash of the SQL, through a Store in each database's layer, and `tug
migrate new`, and hooks for metrics (v0.29.0): `tug.RouteOf`, the route
that answered a request, for the app's middleware to label its metrics
by, which `middleware.Logger` logs, and `queue.Config`'s `Observe`, told
how each run of a job went, with the counting left to a client the app
picks, and Inertia's DevTools (v0.30.0): under `tug dev`, by `TUG_DEV`,
`Config.DevTools`, an entry of each request, kept in `.tug/devtools` for
the browser's panel, by its protocol, with the page's props, by their
types, and where they were shared, the route and the app's function that
answered, and where the page was rendered, and its secrets redacted, and
compressed assets (v0.31.0): the build's scripts and styles, as package
`vite` serves them, gzipped once each, to a browser that takes it, or the
build's own brotli, and typed forms (v0.32.0): `Route.Takes`, the struct
a route's handler binds, which `Bind` checks, and tug gen's `Inputs`, by
route name, and `form()`, a route's path and method as a form's action,
which the starters' forms take, typed by their input, and typed
flash (v0.33.0): `tug.Flash[T]`, a flash key declared with its value's
type, set through it, which `Ctx.Flash` checks, and tug gen's `FlashData`,
Inertia's `flashDataType`, in place of the starters' hand-kept `types.ts`,
and request IDs in jobs (v0.34.0): `queue.Carrier`, what a job takes from
the context it's pushed from and gives back to its run's, kept by a
`CarryStore`, and `middleware.CarryRequestID`, so the queue's lines of a
job have the ID of the request that pushed it, as the auth starter's
failed jobs, in its command, do, and a debug error page
(v0.35.0): with `APP_DEBUG` on, a server error as a page of the error and
what it wraps, a panic's stack, the app's frames open, with their source
around them, the rest folded, the route that answered and the lines that
added it, and the request, its secrets redacted, which Inertia's client
shows in its modal, with links to the editor `APP_EDITOR` names, and the
route list (v0.36.0): `tug routes`, every route of the app's, from tug
gen's run, by path, with the line that added it, and its handler as that
line has it, and Inertia 3.8 (v0.37.0): a page's head from Go, `c.Head`
and `inertia.WithHead`, elements written escaped and keyed, which the
client keeps with its `serverHead` option, and which a first visit's HTML
has too, its title by `Config.Title`, and `inertia.BigInt`, a whole number
that goes to the page as a JavaScript `BigInt`, `bigint` to tug gen, and
the development mailbox (v0.38.0): under tug dev, with no `MAIL_HOST`,
`mail.Mailbox`, the mail an app sends kept in `.tug/mail`, as a server
would take it, which the App shows at `/_tug/mail`, as a mail program
would, its HTML in a sandboxed frame whose links open a tab of their own,
and browser sessions (v0.39.0): `auth.LoginID`, a login's own ID, by
which the auth starter keeps a row of each login, which its session needs
at every request, lists the browsers an account is logged in from on its
security page, logs one out from another, and tells of a login from a
browser the account hasn't logged in from before, and built-in HTTPS
(v0.40.0): `Config.TLS`, which has `Run` serve HTTPS itself, and HTTP/2,
on :443, and HTTP on :80, which sends each request there, with a
certificate's files, read again as they change, or package
`letsencrypt`'s, from Let's Encrypt, by autocert, each asked for as the
app starts, which the starters take from `TLS_DOMAINS`, and passkey-only
accounts (v0.41.0): in the auth starter, registering with a passkey from
a link mailed to the email first, by `auth.Registrations`' tokens, into
an account verified, with no password, an empty hash, the password set
with no current one, or removed, an account keeping a way in, and a lost
passkey's account back in by a reset link, which sets a first password,
and security headers further (v0.42.0): a `Permissions-Policy`, from
`middleware.Headers`, which turns off the powerful features but those an
app allows, and `CSPConfig.StyleNonce`, a `<style>` by the response's
nonce, as a script, with style attributes as they were, the nonce handed
to Vite's client and Inertia's by `<meta property="csp-nonce">`, which
the starters turn on; and Trusted Types left for Inertia's client, and
notes for coding agents (v0.43.0): an `AGENTS.md` in every app tug new
makes, how to change it as tug has it done, the rules the code doesn't
show, and the commands that check a change, with a `CLAUDE.md` that
imports it, each path, script and name it gives checked to be the app's,
and sessions kept server-side (v0.44.0): `session.Keeper`, the sessions in
a store of the app's own, their cookie carrying an ID alone, which
`Rotate` and `Clear` change, and the auth starter's `sessions` table,
pruned every hour, a page's own language (v0.45.0):
`inertia.TemplateData.Locale`, from `WithLocale`, which the root templates
say, `<html lang>`, a page's own words (v0.46.0): the `texts` prop, a
language's whole file as a once prop, with `t()` and `choice()` in
`resources/js/tug/lang.ts`, which tug
gen writes with each of the app's languages' plural rules, `useLang` in
each frontend, and `tug lang` reading the pages' own literals beside the
Go's, the auth starter's words (v0.47.0): every page, layout and
component of all three frontends saying its own through `t()`, and
`text()` where a hook can't reach, the mail's language (v0.48.0): a
`locale` column on the account, written as it registers, which every mail
job says its words in, `a.words(u.Locale)`, and which a login puts in the
session, so the pages follow, dates and numbers (v0.49.0): what each
language puts between a number's thousands and before its fraction, for
`Words.Number` and `Decimal`, and for a text's `:count`, with
`Config.Zone` from `APP_TIMEZONE`, and `number()` and `date()` beside
`t()`, the browser's own `Intl`, whose `d()` is in the reader's zone once
the page is in their browser, a language's direction (v0.50.0):
`lang.Dir`, the languages written right to left and the scripts,
`TemplateData.Dir` beside the language, `<html dir>`, and the starters
laid out by the properties that name a start and an end, so a page
mirrors itself, presence on a channel (v0.51.0): `broadcast.Member` and
`PresenceStore`, `Hub.Enter`, which follows a channel and says who's
following it, `Here`, `presence.joined` and `presence.left`, a lease
`Run` says again, and the auth starter's security page saying which of
the account's browsers has a page open, what the client keeps (v0.52.0):
`tugtest`'s client holding the page it's on, a partial reload merged into
it by the page object's own rules, and once props kept and asked for
once, and uploads from the browser (v0.53.0): `storage.Uploader`'s
`UploadURL`, a link that takes one key's `PUT`, of the type it signs,
which the local disk gives as S3 does, with `Stater` and `Checked`, which
look at what landed, listing, copying and moving (v0.54.0): a `Disk`'s
`List`, a range over a directory, and `Copy` and `Move`, each disk its
own way, and upgrading an app (v0.55.0): `tug upgrade`, the starter as
the tug that made the app wrote it, by that tug's own `tug new`, and as
this tug writes it, the difference merged into the app's own changes by
git, from a clean tree, as one diff, a migration the starter changed
listed and never written, and `tug.json`, what the app was made from, and
the API settled (v0.56.0): a disk's links signed with a context, for a
disk that has to fetch what it signs with, gorelease in CI, which reports
what's changed of the API since the last release, and the rules, in the
conventions below, for a panic and for the stores an app writes, which
from v1.0 grow by interfaces beside them, and v1.0.0: the promise, in
Upgrading's Versions, of the Go API outside `internal/`, the CLI,
`tug.json`, the environment tug reads and tug gen's TypeScript, within
v1, with a break waiting for v2, gorelease's job a gate on the next
minor, and the starters' released migrations, which a test holds to
their hashes, so a later change to a table is a migration of its own,
and one machine, whole (v1.1.0): `Run` on the sockets a `.socket` unit
passes it, systemd's, which it holds as the app restarts, so a deploy
refuses no request, and the auth starter on SQLite backed up, by its
`backup` command, `VACUUM INTO` a new file while it serves, and every
night by its `backup-db` job, onto its disk, the newest `BACKUP_KEEP`
kept, and Inertia 3.11 (v1.2.0): `Router.Query`, a route of the `QUERY`
method, whose body `Bind` reads, and the paginators' page in it, whose
page the client reloads by `QUERY` with the same body, and live props,
`.Live(inertia.On(url, events...))`, the page object's `liveProps`,
refreshed by the client as an event comes on a route of `c.Events`,
through the transport tug gen writes, `resources/js/tug/live.ts`, with
`inertia.Event`'s `Carry` and `ToOthers`, tugtest's `Query` and `Hear`,
and the starters' bell, lists and verify page on them, in place of
`lib/broadcasts.ts`, and a request on a connection the app took as it
stopped answered, which Go's `Shutdown` hangs up on, and S3 on the
platform's keys (v1.3.0): `storage.KeySource`, the keys an S3 with none
of its own signs with, a role's, fetched again five minutes before they
expire, `InstanceRole`'s by IMDSv2, `ContainerRole`'s, ECS's and EKS's Pod
Identity's, and `WebIdentity`'s, EKS's IRSA, by STS, which `FromEnv` takes
from `RoleFromEnv`, where AWS's SDKs look, a link of a session's keys
signed as of when they were first had, and the auth starter's photo by a
link of the app's own, which redirects to the disk's, and translations,
checked (v1.4.0): `tug lang -check`, what's left to translate in each
language, or one, a text not there, one with no words, and a
placeholder lost or made up, failing CI till there's none, a text no
longer said a note, and an English file's placeholders alone checked,
and accounts, guarded (v1.5.0): the auth starter's codes counted by the
day too, ten an account, past which a recovery code or a passkey still
logs in, the owner told once a day that someone else has the password,
and with `CHECK_BREACHED_PASSWORDS`, a new password checked against
Pwned Passwords, `auth.PwnedPasswords`, told five characters of its
SHA-1 alone, and what an agent can see (v1.6.0): each app's `AGENTS.md`
pointing at what tug keeps under tug dev, a request's entry for the
DevTools, in `.tug/devtools`, with the props its page was sent, and the
mail, in `.tug/mail`, whose `.json` has its text, its links whole, and
`tug run`, one of the app's commands in development, with its `.env`
and `TUG_DEV`, under which an argument is always a command's, and the
auth starter's `account`, under tug dev alone, a verified account to log
in as, with a new password at each run, which it prints, and flash,
kept and forgotten (v1.7.0): `c.Location` handing the flash data on, as
a redirect does, to the page its full load fetches, or the one the
browser comes back to, and `c.ForgetFlash`, a declared key's `Forget`,
which takes a key back before the next page shown gets it, whichever
request flashed it, with tug's modules at their latest, and govulncheck
in CI, and a plain app's database (v1.8.0): `tug new -sqlite`,
`-postgres` and `-mysql` without `-auth`, the plain starter with the auth
starter's tables for what tug's packages keep, its migrations, jobs,
cache, sessions, throttles, broadcasts and presence, its commands and,
on SQLite, its backups, by its `database.go`, and none of its accounts,
the Go the two have alike in a layer of its own, `database/`, and
sessions written on change (v1.9.0): a session read as a handler first
asks for it, and its cookie, a Keeper's row with it, written as the
request changes it, flashes, or is shown a flash, and otherwise once the
cookie is a minute old, and never by a request whose handler didn't ask,
as the build's files', so a response answered after a newer cookie, a
login's, doesn't put the older back, and in the auth starter, a login
that has ended answered as a guest, its session passed, left as it came,
and examples on pkg.go.dev (v1.9.1): an `example_test.go` in each of the
26 packages an app imports, of its ways in, which `go test` runs and
holds to their output, but what needs the network, Node or a
`*testing.T`, compiled alone, and a test that a package has one, and an
app's own data (no release): the guide's Databases page, a table of
posts, its queries as the starters write theirs, a write with its job and
event in one transaction, its tests, and what Postgres and MySQL write
otherwise, whose files a test of the CLI's writes into a plain app on
SQLite and runs the tests of, and accessibility, checked (v1.9.2): the
auth starter's every page, and its forms' errors, dialogs, menu and
toasts, in each frontend, in light and in dark, held to WCAG 2.2's A and
AA by axe-core in the browser suite, and what it found fixed: the theme's
muted text and red a shade darker, and the user's menu named by the
name it shows, and not modal, and Routing, in four languages (no
release): the guide's Routing and handlers page in Spanish, Japanese,
Vietnamese and Simplified Chinese, its code as it is and its comments
in the language, which each one's index and Getting started link to,
and an English page shown in a language linking to a heading of a page
it has translated at the English, whose heading it names, and Pages, in
four languages (no release): the guide's Pages page in the same four,
which their Routing links to by its translated headings, and the
benchmarks, again (no release): `bench/results.json` measured on v1.9.2
where it was v0.39.0's, with what tug costs a request unchanged, 73 ns
over ServeMux, a lighter footprint, and a fifth fewer requests a second
over HTTP on the same machine, whose OS had moved on, which the tables'
setup lines and Benchmarks' Reading it now say a number is read by, and
social login (v1.10.0): `auth.Social`, OAuth 2.0's code flow with PKCE,
whose `Start` keeps a state and a verifier in the session and whose
`Finish` gives back the `Identity` the provider says logged in, `Google`
and `GitHub` written, an `id_token`'s claims read where it sends one and
never verified, and in the auth starter, a button on the login, register
and confirm pages, an `identities` table of the accounts a user logs in
with somewhere else, found by the provider's own subject, an account made
verified with no password for a verified email that has none, an email
that has one refused, and the linking and unlinking a security page
needs, each told of, and SSR, in four languages (no release): the
guide's Server-side rendering page in the same four, which their index,
Getting started and Pages link to, and chains and batches (no release
yet, v1.11.0 when cut): `queue.Step`, one job of a kind not yet pushed,
of which `NewChain` runs its steps in order, each pushed as the one
before it is done, in the same step as that one's `Done`, and `NewBatch`
pushes a set whose last job ends the batch and pushes its `Then`,
`Catch` or `Finally`, with `KeepGoing`, `Queue.FindBatch` and
`CancelBatch`, through a `ChainStore` and a `BatchStore`, the starters'
`next` and `batch_id` columns and their `batches` table, their `jobs`
command's `batches`, `batch` and `cancel`, and `prune-batches`.
`README.md` is the front door, and `docs/` the guide, a page per part of
tug. Change them with the behaviour. The website is the guide made into
pages by `site/`, which GitHub Pages serves, in English and in Spanish,
Japanese, Vietnamese and Simplified Chinese, whose translations of the
guide's pages are in `docs/<tag>/`: a translation says which English it
was made from, and the site says when that English has changed since, so
a change to a page needn't change its translations with it, though a
change to what the site itself says needs each language's words, in
`site/lang/`. And `bench/` measures tug,
over HTTP and beside ServeMux, for `docs/benchmarks.md`, the README and the
website's home page.

## Commands

```bash
go test -short ./...                       # a few seconds, no network or Node
go test ./...                              # also makes an app of each kind with tug new: needs npm
go test -race ./...                        # what CI runs; a server is concurrent
go test -run '^$' -bench . -benchmem .     # tug next to ServeMux alone; bench/ has the rest
go vet ./... && gofmt -l .
go run golang.org/x/exp/cmd/gorelease@v0.0.0-20261014143641-f0251eb4aa3e -base=v0.55.0  # what changed in the API since a release, as CI's api job reports; with everything committed
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...  # the known vulnerabilities in what tug calls, as CI's vuln job finds them
ADDR=127.0.0.1:8080 go run ./examples/api
```

Package storage's S3 tests run against a MinIO when `TUG_TEST_S3` names
one, as CI's does, and are skipped otherwise. MinIO's own images are
gone from Docker Hub, and Bitnami's last is kept:

```bash
docker run -d --rm --name tug-minio -p 127.0.0.1:9000:9000 -e MINIO_ROOT_USER=tug \
  -e MINIO_ROOT_PASSWORD=tug-secret-key bitnamilegacy/minio:2025.7.23-debian-12-r5
until curl -fsS http://127.0.0.1:9000/minio/health/live; do sleep 1; done # it answers a second or two later
TUG_TEST_S3=http://tug:tug-secret-key@127.0.0.1:9000 go test ./storage
```

Package letsencrypt's tests get certificates from a Pebble, Let's
Encrypt's CA for tests, when `TUG_TEST_ACME` names one, as CI's does, and
skip them otherwise. Pebble checks the challenges on 127.0.0.1's ports
5001 and 5002, which the tests listen on, and pebble-challtestsrv is its
DNS, with every name at 127.0.0.1:

```bash
go install github.com/letsencrypt/pebble/v2/cmd/pebble@v2.10.1 github.com/letsencrypt/pebble/v2/cmd/pebble-challtestsrv@v2.10.1
pebble-challtestsrv -defaultIPv6 "" -http01 "" -https01 "" -tlsalpn01 "" -doh "" &
(cd "$(go mod download -json github.com/letsencrypt/pebble/v2@v2.10.1 | jq -r .Dir)" && PEBBLE_VA_NOSLEEP=1 \
  PEBBLE_AUTHZREUSE=0 pebble -config test/config/pebble-config.json -dnsserver 127.0.0.1:8053 &)
TUG_TEST_ACME=https://127.0.0.1:14000/dir go test ./letsencrypt
```

The CLI's tests make the auth starter on Postgres and on MySQL, and run
its tests on the servers `TUG_TEST_POSTGRES` and `TUG_TEST_MYSQL` name,
as CI's do, and skip them otherwise. Ports of their own, as this machine
may have a MySQL on 3306:

```bash
docker run -d --rm --name tug-postgres -p 127.0.0.1:55432:5432 -e POSTGRES_PASSWORD=secret postgres:18
docker run -d --rm --name tug-mysql -p 127.0.0.1:53306:3306 -e MYSQL_DATABASE=tug -e MYSQL_ROOT_PASSWORD=secret mysql:8.4
TUG_TEST_POSTGRES='postgres://postgres:secret@127.0.0.1:55432/postgres?sslmode=disable' \
  TUG_TEST_MYSQL=mysql://root:secret@127.0.0.1:53306/tug go test -run OnPostgresOrMySQL ./cmd/tug
```

An app made with `-postgres` or `-mysql` runs its own tests on the
server its `DB_URL` names, `DB_URL=... go test ./...` in the app.

The CLI, from a checkout, and in `examples/inertia`:

```bash
go build -o /tmp/tug ./cmd/tug            # not -trimpath: tug new finds this checkout by its own path
/tmp/tug new /tmp/blog && cd /tmp/blog && /tmp/tug dev    # -auth for the starter with accounts
go run ../../cmd/tug gen                  # write resources/js/tug again, after changing Go types
go run ../../cmd/tug dev                  # Vite and the app, rebuilt as it changes
npm install
npm run typecheck && npm run build
npx playwright test                        # after a build; uses the installed Chrome
```

The browser suite of the auth starter, in `cmd/tug/e2e`, which makes an
app of each frontend with tug new and runs it as it's deployed:

```bash
npm install && npx playwright test                           # minutes the first time: it makes three apps
TUG_E2E_DIR=/tmp/tug-e2e FRONTENDS=vue npx playwright test   # keeps the apps for the next run; one frontend
```

The website, in `site/`, a module of its own, which CI builds and, from
main, publishes:

```bash
go run . -serve 127.0.0.1:8090            # made again as docs/ or the site changes
go test ./... && go run . -check          # every link is there, translations' too, and each language's words
```

The benchmarks, in `bench/`, a module of its own, whose numbers are
`results.json`, which a run writes, with the tables in
`docs/benchmarks.md` and the README; measure on a machine with nothing
else running:

```bash
go run . go                               # tug beside ServeMux, and its Inertia, by go test
go run . setup && go run . http           # tug's app under load: needs Go alone
go run . footprint                        # the app's memory, startup and size
go test ./...                             # what CI runs: ServeMux and tug answer alike, and the load's reader
go test -run Cost ./...                   # what a request allocates, held to cost.json, as CI's bench job holds it
go test -run Cost -update ./...           # cost.json again, for this platform, when a change is meant to cost more
```

Manual runs should set `ADDR=127.0.0.1:...`: the default `:8080` listens on
every interface, which sets off the macOS firewall prompt. A `public/hot`
left behind by a Vite that didn't exit cleanly points the Go server at a
dev server that isn't there: delete it.

## Architecture

- `tug`, the root package:
  - `app.go`: `Config` (`ConfigFromEnv` reads ADDR, PORT, APP_DEBUG,
    APP_URL, TLS_CERT, TLS_KEY and HTTP_ADDR, for `TLS`, APP_EDITOR, for
    `Editor`, APP_TIMEZONE, for `Zone`, the app's own, which its pages
    write their times in, and TUG_DEV, for `DevTools`; `New` panics on a
    `URL` that `appURL`, in links.go, doesn't take, and on a `Zone` that
    `time.LoadLocation` doesn't), `App`, `Run` and `Serve` with
    graceful shutdown, through `serveAll`, which serves more than one
    `listening` server and shuts them down together, each by `shutDown`,
    in shutdown.go, its log saying
    `from=systemd` for a socket systemd passed (`from`, in sockets.go),
    and misses. At
    the first request, `freeze` adds `/` as a catch-all, unless a route
    already takes every path under every method. The catch-all answers
    trailing-slash redirects itself, with a 307, and 405s (probing the mux
    with the other methods for `Allow`) and 404s through the ErrorHandler.
    `Go` adds work to run beside the server (`background`): `Serve` starts
    it with a context canceled as shutdown begins, waits for it, and shuts
    down when it fails first; `stopped` drops its `context.Canceled`.
    `stopping`, the App's own context, is done as `Serve` shuts down, for
    the event streams, which `Shutdown` would otherwise wait for.
    `Generating` says tug gen started the app (`TUG_GEN`), for `main` to
    leave out what only serving needs, as the auth starter's database.
    `gen` writes the types, tug's texts, and `listed`, every route the app
    added (`listedRoute`: its method, path, name, function, what it
    `Takes`, and where it was `added`), for tug routes.
    `ServeHTTP` puts a place for the route that answers a request in its
    context, through `internal/route`, when the App has middleware of its
    own (`placeRoutes`), which alone, outside the router, needs it. Under
    `Config.DevTools`, it answers through `devtools`, the
    `internal/devtools` Recorder `New` makes, keeping its entries in
    `.tug/devtools`, around `serve`, the App's middleware and routes, so
    the panel's endpoints are answered before them, and every other
    request is recorded as it went out; `adapt` records where it starts
    (`Handling`, `devtools.Here`), whose frame bounds the handler's on the
    stack. Off, each hook of it is a nil check.
  - `tls.go`: `TLS`, `Config.TLS`, which has `Run` serve HTTPS itself
    (`runTLS`, `serveTLS`): HTTPS on `Addr`, `:443` by default, offering
    `h2`, `http/1.1` and what a source's `TLSConfig` adds, as `acme-tls/1`,
    and HTTP on `HTTPAddr`, `:80`, `toHTTPS`, a 308 to the request's own
    host when it's the certificates' (`ours`), and else to `home`,
    `Config.URL`'s, or the certificates' first name, through a source's
    `HTTPHandler`, both through `serveAll`, with a source's `Run` beside
    them once both listen. A nil source is none (`source`), as
    `letsencrypt.FromEnv`'s nil Manager. `certificates` checks it as
    `Run` starts, `APP_URL`'s host among a source's `Hosts`, and makes
    `certFiles`, a certificate's files, read again at a handshake a minute
    after they were last looked at, when their times have changed
    (`reload`).
    `Certificates` is a source, `GetCertificate`, with `Hosts`,
    `HTTPHandler`, `TLSConfig` and `Run` looked for, the middle two
    autocert's own; `getCertificate` logs a failure for one of its own
    hosts; `serverLog` is an `http.Server`'s log, a failed handshake at
    Debug. Package tug doesn't import autocert, which a test checks by
    `go list -deps`.
  - `sockets.go`: the sockets systemd passes the app by socket activation,
    which `Run` serves on in place of listening: `passedSockets`, by
    `LISTEN_PID`, the process's own or none are, `LISTEN_FDS`, from
    descriptor 3, and `LISTEN_FDNAMES`, each a `passed`, a copy by
    `net.FileListener`, whose original it closes, unsetting the variables,
    so the SSR's Node isn't handed them; `httpsAndHTTP`, with TLS, by the
    names `https` and `http`, or else in order, and `plainHTTP`, the one
    there is, each an error, which says what it takes, for a count that
    doesn't fit. Its tests, `sockets_unix_test.go`, run the app in a child,
    the test binary again, by `TestMain` under `TUG_TEST_SOCKETS_APP`,
    handed the sockets by `ExtraFiles` through `sh`, whose `exec` keeps
    `LISTEN_PID`'s process, and restart it on them under a stream of
    requests.
  - `shutdown.go`: `shutDown`, a server's graceful shutdown, which Go's
    `Shutdown` alone isn't, as it reads a request that comes on a
    connection once it has begun and hangs up on it: keep-alives off
    first, so a request read once the listener has closed has its
    connection closed after it, then the listener closed (`closeOnce`,
    as `Shutdown` closes it again), and `Serve`'s return waited for
    (`listening.returned`), by which it has handed the server each
    connection the listener took, then, until `ShutdownTimeout`, the
    requests in flight and each new
    connection's first waited for, by `conns`, the server's `ConnState`
    (an HTTP/2 connection's its own, Active and Idle by its streams), a
    connection silent `newConnGrace`, 5 s, closed (`closeSilent`), and
    then `Shutdown`. `shutdown_test.go` sends a request once the app is
    shutting down, and on a connection its listener took a moment
    before the server was handed it (`slowToHand`).
  - `router.go`: `Router`, `Route`, `URL`. `Query` adds a route of the
    `QUERY` method (`methodQuery`), which `allowedMethods`, in app.go,
    probes for a 405's `Allow`. A route goes into the ServeMux
    when it's added, so a bad or clashing pattern panics at the call that
    added it. Middleware chains are put together in `freeze`, so a group's
    `Use` after its routes still wraps them; after that, adding anything
    panics. Paths match exactly: `Handle` adds `{$}` to a path ending in
    `/`, and a group's `/` is the prefix itself. App middleware wraps the
    whole mux, so it sees 404s; group and route middleware wrap the route.
    Each route's handler in the mux records the route as it's matched,
    `shown`, its `String`, with no `{$}`, before its middleware, which
    `RouteOf` reads, or, with no place, `shownPattern` of `r.Pattern`,
    where `/` is the misses' catch-all, and none. Under DevTools, Debug,
    or tug gen's run, a route keeps where the app added it (`added`, from
    `devtools.Caller`), and under DevTools
    records itself in the request's Recording as it's matched
    (`Route.devtools`: its path, name, and handler, by the function's name
    without a method value's `-fm`). `Takes` keeps the struct a route's
    handler binds (`input`), for tug gen, panicking on a route not yet
    named; `adapt` hands each request's `Ctx` its route (`route`).
  - `ctx.go`: `Ctx`, the responses, `Param`, `Query` and `IP` (the
    RemoteAddr's address, which `middleware.TrustProxies` has made the
    client's), `Locale` (`App.Locale`'s, in app.go: `Config.Locale`, the
    app's choice, then `Accept-Language`, then `Config.Lang`'s default;
    kept once picked), `T` and `Choice` (through `words`), and
    `Redirect`, which is a 302 after GET and a 303 after anything else, as
    Inertia needs; `RedirectBack` goes to the Referer when it's this
    site's (`back`, in forms.go).
  - `bind.go`: `Bind` reads the body (JSON, urlencoded, multipart), then the
    query, then path values, so the URL wins. The body is read once and
    kept (`readBody`, held to `BodyLimit` by `limitBody`), so a handler
    binds it more than once, and a paginator reads it beside `Bind`
    (`bodyParam`); a `QUERY`'s urlencoded body, which Go's `ParseForm`
    reads for a POST, a PUT or a PATCH alone, is read into its `PostForm`
    (`postForm`). A value that doesn't parse is
    a `*BindError` inside an `*HTTPError`: 400, or 404 for a path value. A
    field Bind can't fill at all is a plain error, a 500. A JSON body that
    fails to decode is read again by `jsonAsForm` (`jsonform.go`), with its
    strings for bools, numbers and times parsed as form values, as
    Inertia's `<Form>` sends every value as a string; it finds fields by
    `encoding/json`'s rules (`jsonFieldsOf`), and `bindJSON` restores `dst`
    before the second decode. `Bind` says its messages in the request's
    language (`said`, `bindMessage`: ":field " and one of `bindReasons`),
    naming the field by its `label` tag (`field.label`, or `jsonLabel`
    down a JSON error's path, which leaves out indexes) or its key's last
    part in words. Under DevTools, a multipart form it read is recorded,
    for the entry to say its files by their names, sizes and types, and
    `Bind`, as `Validate` in forms.go, records the app's function that
    called it (`bound`), the route's action when tug answers for it.
    `bind` fails, with an error that names both, a struct other than the
    one the route `Takes`, when it has a field read from the body
    (`takes`, `readsBody`: one with a form name, and no path or query
    tag), so a declaration that has drifted from its handler shows.
  - `texts.go`: `texts`, what tug says to a person, in English, with
    validate's, which `App.gen` writes beside the types, for tug lang.
  - `errors.go`: `HTTPError`, `BindError`, `PanicError`,
    `DefaultErrorHandler`, which answers a `statusError`, an error with a
    `StatusCode`, as auth's `Denial`, with its status, and its words under
    500, and `errorPage`, which renders
    `Config.ErrorPage` with `RenderStatus` for browsers and Inertia's
    client, unless Debug is showing a 500's details, through `debugError`.
    `adapt` in app.go recovers handler panics into `*PanicError`, with
    their program counters (`pcs`) beside the text, and re-panics
    `http.ErrAbortHandler`.
  - `debugpage.go`: under Debug, `debugError` answers a 5xx with the page
    `debugpage.html` makes, to a client that `takesHTML`, JSON to one that
    `wantsJSON`, and the text otherwise: `debugPage`, the error's `causes`
    (each it wraps, by `Unwrap`, those joined a level in, and a panic's
    value that isn't an error), `panicOf` (its frames from the one that
    panicked, `fromThePanic`, in groups of the app's, by
    `internal/frames`, with their lines from `sources`, and the others',
    `folded`), the route (`funcName`, and the lines where it was `added`),
    and `requestOf`, through DevTools' redaction; `editorLink` makes a
    `template.URL` by `Config.Editor`, one of `editors` or a link of the
    app's. The page has no script, as Inertia's modal runs it under the
    page's own policy; its style carries the response's nonce.
  - `mailbox.go`: under `Config.DevTools`, the mail `mail.Mailbox` kept,
    at `/_tug/mail` (`mailboxPages`, which `ServeHTTP` in app.go answers
    when it `serves` the path, before DevTools and the App's middleware,
    on a ServeMux of its own): the list, newest first, and a mail's page,
    `mailbox.html`'s, of its headers, its Bcc, its HTML in a frame, its
    text, `linked`, its links each a link, its files and its source, with
    no script and a policy of their own (`mailboxPolicy`); the HTML at
    its own path, with `mailPolicy`'s sandbox, and `withBase` putting
    `<base target="_blank">` in its head, so its links open a tab of their
    own; a file as a download (`attachment`), and the source as text; and
    `gone`, a 404, for a mail past the newest 100.
  - `commands.go`: `Command` adds one of the app's commands (`command`,
    in the App's `commands`), which `Run` runs in place of serving
    (`runCommand`) when it has any, or under `Config.DevTools`, as tug
    run runs it, and the binary has an argument, with the rest and
    `Run`'s signal context; `help` lists them (`listCommands`), as tug
    run's under DevTools, and a name that isn't one is an error, in an
    app with none too. What `Go` runs doesn't start, and tug gen's run
    writes the types first.
  - `limit.go`: `Limit`, a HandlerFunc wrapper, not middleware, so a
    refusal is a 429 `*HTTPError` for the ErrorHandler, with
    `Retry-After`; it takes a `Limiter`, the `Try` `*auth.Throttle` has,
    so the core imports no auth.
  - `links.go`: links that leave the app. `AbsoluteURL` is `Config.URL`,
    never the request's Host, and `URL`'s path; `SignedURL` adds
    `expires` and `signature` (`signLink`: HMAC-SHA256 with an HKDF key,
    "tug signed link", from the first of `Config.Keys`, over the escaped
    path and the expiry, each after its length, as storage's links are);
    `Signed`, a wrapper like `Limit`, lets only such a link through
    (`checkSigned`: each key, then the expiry; a query with anything else
    in it fails, as Bind would read it), and is a 500 with no keys.
  - `paginate.go`: `Paginate`, `SimplePaginate` and `CursorPaginate`,
    over the app's own count and fetch (limit and offset), or its
    cursor, as JSON in base64url, and the three types they return, with
    Laravel's keys; `pageNumber` reads `?page` (1 unless more), through
    `pageParam`, a `QUERY`'s body first, as infinite scroll on a page a
    `QUERY` rendered sends it there, as does `CursorPaginate`'s cursor,
    `pageLinks` makes paths with the request's query and the page
    changed, and `pageWindow` Laravel's pager window, three on each side;
    `span` is `from` and `to`, and the items never nil; `Paging` of each
    is where it sits for `inertia.Scroll`; `PageName` names another
    parameter.
  - `files.go`: `File` and `FileFS` (`serveFile`: `http.ServeContent`,
    with nosniff; `missing` is a 404 for a file that isn't there, or a
    name that isn't one, and a directory is too), and `Download`
    (`attachment`, the Content-Disposition, by `mime.FormatMediaType`, of
    `baseName`, the name after its last slash or backslash; content that
    seeks goes by `ServeContent`, with its `Stat`'s time, and the rest by
    `sendAll`, typed by `typeOf`: the extension, or else the first bytes).
  - `stream.go`: `Stream` (`streamWriter` flushes each write; an error
    before the first is the handler's, with the Content-Disposition
    dropped, after it a log line and `http.ErrAbortHandler`, unless the
    client went), `StreamDownload`, and `Events` (headers flushed at once,
    `send` through `Event.encode`, a data line always, a comment every
    `keepAlive`, 20 s, from a goroutine, both through one lock, and a
    context done by the client, fn's end, or the App's `stopping`; fn's
    error is returned unless that context was done).
  - `pages.go`: `Page[P]`, which declares a component with its props
    type in the registry tug gen reads (`declare`, `declaredPages`) and
    returns a `PageOf[P]` that renders only those props, `Ctx.Inertia`
    (which, under DevTools, records where the app rendered the page),
    `Ctx.Head`, the elements of the page's head, which `pageRequest`, in
    forms.go, gives the page through `inertia.WithHead`, after
    middleware's, and `errorPage` drops, and `Ctx.Location`, which hands
    the flash on first, as `Redirect` does, by `carryFlash`, in forms.go.
    `Config.Inertia` puts the Inertia middleware inside the App's own.
  - `flash.go`: `Flash[T]`, which declares a flash key and its value's
    type in the registry tug gen reads (`declareFlash`,
    `declaredFlashes`), panicking for a key of two types, and returns a
    `FlashOf[T]`, whose `Set` flashes it, and whose `Forget` takes it
    back; `checkFlash`, which `Ctx.Flash` runs, panics for a declared
    key's value of another type.
  - `forms.go`: `BindValid`/`Validate` (tags, then the handler's checks;
    a Precognition request is answered in `precognition` and returns
    `errAnswered`, which `adapt` keeps from the ErrorHandler),
    `answerInvalid` (flash the errors and go `back`, or a 422), and the
    glue between sessions and pages: `Flash`, `ForgetFlash`, which takes
    keys back from what the next page shown gets, the request's own, out
    of its `flash`, and with it the session's, once it's empty, and the
    request before's, by `forgotten`, `ClearHistory`,
    `PreserveFragment`, and `pageRequest`, which puts the request's
    language and its direction in the context, `inertia.WithLocale` and
    `WithDir` of `lang.Dir`, and hands a render the errors
    and flash data from the session (`tug.errors`, `tug.flash`,
    `tug.clear_history`, `tug.preserve_fragment`) and unflashes what it
    shows; a partial reload of the page it renders shows none of the
    session's, and `Pass`es the session, so the flash is for the visit it
    was left for, as a reload, as the bell's, can come beside it with one
    cookie, from another tab too. `carryFlash` sends them on, but the
    keys forgotten, when `Ctx.Redirect` redirects again, or
    `Ctx.Location` leaves, which shows no page either;
    `keepFlashOnReload` reflashes before the 409 for another build.
    `Config.Session` puts the session middleware outside Inertia's.
- `inertia`: the v3 protocol for any net/http router, with no import of
  tug. `live.go`: live props, `.Live(...)` on `Lazy`, `Always`, `Defer`,
  `Once` and `Optional` (`withLive`, a `behavior`'s `live` listeners and
  `throttle`; `Merge` and `Scroll` have none, and a prop both merged and
  live panics, `mergedLive`), `On(url, events...)`, a route of the app's
  by its path, and `Throttle`; `collectLive` names each in the page
  object's `liveProps`, `LiveMeta`, a listener a route with each event
  once (`liveMeta`), the channel's type `public`: every one, those left
  out of a first load too (`leftOutOfFirstLoad`), in a response that
  isn't a partial reload, and in one those it resolved (`labeled`, an
  always prop's, or one inside a prop resolved whole). `event.go`:
  `Event`, a `LiveEvent`, an event's data with the protocol's `__inertia`
  beside its fields, `Carry`'s props, `carried`, worked out by a
  `resolver` with no partial or first load's rules, a BigInt's left out,
  and `ToOthers`' socket ID, the request's `X-Socket-Id` when it's
  `plainSocketID`. `inertia.go` renders (HTML first visit, JSON after, `RenderStatus`
  for other statuses; a first visit asks `Config.SSR`, a `Renderer`, for
  the page's head and body, and keeps the browser's when it has none or
  fails, which it logs; `WithoutSSR` skips it; `TemplateData.Nonce` is
  the context's nonce, `internal/nonce`'s, which `nonced` gives the scripts and styles
  of the head from SSR; `encode` writes the page object, and again with
  `PreserveBigIntegers` when it has `bigIntMarker` in it), and holds the
  middleware (Vary, the 409 for another
  build, and `redirects`: 302 → 303 after a PUT, PATCH, DELETE or QUERY,
  and a redirect to a #fragment → 409
  with X-Inertia-Redirect) and the context helpers;
  `TemplateData.Locale` and `Dir`, from `WithLocale` and `WithDir`, are
  what the document around a page says of its language, `<html lang>` and
  `dir`, and it keeps no table of either. `props.go` has the
  prop types: generic structs, each with its `behavior` (first load,
  always, deferred group, rescue, merge, once, scroll) behind the
  unexported interface `prop`, and function options (`MergeOption`,
  `OnceOption`). Its `resolver` follows inertia-laravel's `PropsResolver`,
  which is the reference when the spec is unclear. `level` walks one
  level of the props, `pathWanted` is the two-way partial-reload match,
  `labeled` decides which props get metadata, `leftOutOfFirstLoad`
  handles optional, deferred and once props, and `collect*` gathers the
  page's metadata. Props nest in maps and in structs whose type holds
  props (`holdsProps`); other values are data for encoding/json. Siblings
  resolve concurrently. `empty.go` copies whatever holds a nil slice or map
  so it goes out as `[]` or `{}`, caching which types can't hold one.
  `head.go`: a page's head, the client's `serverHead`: `HeadElement`
  (`Title`, `Meta`, `Property`, `Link`, each keyed, its `data-inertia`,
  and `Key`), written by `html`, each value through
  `template.HTMLEscapeString`; `WithHead` keeps them in the context, a
  later one of a key in the earlier's place; `page` makes them the `head`
  prop (`headProp`), unless the page has its own, out of `sharedProps`
  and in the place of a shared one, and keeps them in `Page.head`, which
  `RenderStatus` writes as `InertiaHead` (`headHTML`, the title through
  `Config.Title`, with no key, which React's and Vue's adapters replace,
  and a keyed one Svelte's would take away with the document's title)
  when SSR didn't render the page. `bigint.go`: `BigInt`, an int64 that
  marshals as the protocol's `{"$bigint": "digits"}` (`bigIntMarker`),
  and reads as an int64 does, with no `UnmarshalJSON` or `UnmarshalText`
  of its own: Bind reads the client's digits, in JSON as a form sent as
  JSON, and the rest by its kind, naming the field of an error, which
  encoding/json, from Go 1.27, leaves out of the error of a type's own
  `UnmarshalJSON`; tugtest reads a page's marker.
  `protocol_test.go` has a test for each rule M4 added. Under tug's
  DevTools, the request's context has a `devtools.Recording`, which `page`
  hands the page (`record`): each prop's metadata, by its path, as the
  resolver's `saw` is told of each that goes out (`devtoolsProp`: the
  protocol's type, `defer` only on the deferred prop's own fetch, the
  merge's direction, once), the top's shared or not, and where
  (`shareSources` and `funcSources`, which `Share` and `ShareFunc` keep
  from their `caller`), and the values, as JSON reads the page
  (`lookup`); `RenderStatus` adds a 200 first visit's
  `data-inertia-devtools-id` tag, of JSON, which no policy blocks.
- `session`: the cookie store, with no import of tug. AES-256-GCM with a
  key derived by HKDF from each of `Config.Keys`, the first encrypting;
  the cookie name is the AAD. With a `Config.Keeper`, the session is kept
  on the server instead and the cookie carries a sealed ID alone: the
  `payload` under a key the Keeper has (`keyOf`, the ID hashed), written
  with the cookie (`keep`), and outlasting it by `refresh`, `Rotate` for
  a new ID, which `Clear` does too, and `forget` as it goes. Package
  `sessiontest` has `TestStore`, a Keeper's promises, and `Memory`.
  `Middleware` puts a `Session` of the request in its context, which
  `From` reads (`load`, once, by `loading`, and `asked`), so a request
  whose handler never asks for it, as a static file's, reads no cookie
  and no row, and `save` writes nothing of it. `cookieWriter` sets the
  cookie when the response starts, and `save` writes it only when the
  request changed the session (`changed`), flashed (`next`) or was shown
  a flash (`now`), or once the cookie is `refresh`, a minute, old, or
  half a lifetime shorter than two (`fresh`, by the payload's `w`, when
  it was written, `sent`): every response writing it put an older cookie
  back over a newer one, a login's, when it was answered after it. An
  emptied session drops its cookie by the same rule. Flash: `next` is
  what this request flashes, `now` what the one before did; values go
  through JSON. `SetLifetime` gives one session a lifetime of its own,
  kept in the payload (`l`), which `Clear` drops; `Lifetime` says it, or
  else the Store's (`base`). `Pass` leaves the cookie as it came,
  unwritten, when the request changes nothing (`changed`, set by `Set`,
  `Delete`, `Clear`, `SetLifetime` and `Rotate`) and flashes nothing,
  however old the cookie, and else reflashes what it had.
- `validate`: `Struct` over one go-playground validator that names fields
  by json tag, or else form tag; `path` turns its namespace into dotted
  paths, and `message` its tags into sentences, in the `lang.Words`
  `Struct` is given, or English: its texts are `plain`, `valued` and
  `bounds` (a text's characters, a list's items, a number), with a form
  for one and for more; the field is named by `internal/label`
  (`fieldName`, `sibling` for eqfield's other, both through
  `structField`). `Rule[T]` registers a tag of the app's under `mu`,
  which `Struct` reads under, as go-playground takes one only before it
  checks; `rules` keeps their messages, and `Texts` lists them all.
  `Errors` is `map[string]string`, first message per field. Two tags are
  tug's own, for a `*multipart.FileHeader` (`uploaded`): `file_max`
  (`sizeLimit` reads `2MB` as `2` and `MB`) and `file_type`, the type by
  the file's first bytes; a type sniffing can't tell, a size that isn't
  one, or a field that isn't an upload panics.
- `lang`: an app's languages, with no import of tug. `lang.go`: `Load`
  reads a JSON file per language, keyed by the English (`canonical`
  tags, `validTag`), into a `Catalog` whose languages are the default and
  the files; `Find` resolves a tag (exact, its language, a region of it),
  `Match` an `Accept-Language` (`accepted`, by weight); `In` is a
  language's `Words`, whose `T` and `Choice` `lookup` the text in the
  language, its language without the region, `en.json`, or else say the
  English, and `fill` its `:name` placeholders (`value`, with `:Name` and
  `:NAME`) in one pass. `plural.go`: `choose` a form of `|` for a count,
  a form's own counts (`interval`, `{0}`, `[2,*]`) first, then
  `pluralIndex`, Laravel's rules by language (`pluralRules`), which
  `PluralIndex` exports for tug gen's tables. `number.go`: what each
  language puts between a number's thousands and before its fraction
  (`numberRules`, CLDR's, by language, with a region's own over it), for
  `Words.Number` and `Decimal`, and for `Choice`'s `:count`, which is a
  quantity; a language the table doesn't name writes its numbers as
  English does, as do those whose digits aren't Latin or whose thousands
  go in twos. `dir.go`: `Dir`, which way a language is written, from the
  languages written right to left and the scripts (`rightToLeft`,
  `rightToLeftScripts`), a tag's own script deciding when it names one,
  and `Words.Dir`. `Texts` is everything a language says, for a page to
  say its own words too: its words, where each came from, the direction,
  and the app's `Zone`, which the app fills in. A nil Catalog, and the
  zero Words, are English.
- `crypt`: the app's own values, sealed, with no import of tug. `New`
  makes a `Box` for a purpose, whose key is derived with the info `tug
  crypt ` and the purpose, so none is one of tug's own; `Seal`, `Open`
  (`ErrOpen`) and `Stale` take an owner, whose parts, each after its
  length and a colon (`ad`), are the AEAD's additional data.
- `internal/seal`: AES-256-GCM under a key HKDF derives from each of the
  app's with an info, the first sealing and each opening (`Open` says
  which), the nonce first, in base64url; `crypt` and `auth.TwoFactor`
  seal with it.
- `internal/label`: how a message names a field: `Of`, its label tag or
  `Readable`, its key in words (`first_name` and `firstName` as "first
  name", `URLPath` as "url path"), which validate, Bind and tug lang
  share.
- `storage`: files, with no import of tug. `storage.go`: `Disk` (`Put`,
  `Open`, `Delete`, `URL`, whose context is for a disk that fetches what
  it signs with, `List`, `Copy` and `Move`), `checkKey` (an
  `fs.ValidPath`, no backslash),
  `PutUpload`, which keeps an upload under a random key with its sniffed
  type's extension, and `exactly`, which fails a put whose bytes don't all
  come. `local.go`: `Local`, a directory, through an `os.Root`, put by a
  temp file, synced and renamed; its `ServeHTTP` is the route, which checks
  a private link's signature (`sign`, HMAC with an HKDF key over the
  route's path, the key and the expiry, like auth's tokens) and serves the
  file as its sniffed type, with nosniff, `Content-Security-Policy:
  sandbox`, and anything but an image as an attachment. `s3.go`: `S3`,
  SigV4 on the standard library (`sign`, the Authorization header, every
  header signed; `presign`, the query), a put streamed as
  UNSIGNED-PAYLOAD, `failure` reading S3's XML errors; a private link is
  presigned for the seven days that end at its expiry, so the same expiry
  makes the same link, and one of a session's keys, with a token, as of
  when the process first had them (`firstHad`, in keys.go, by their
  access key ID), when that's later, as a link signed before the session
  began may not be taken; `Origin` is the address its links are at, for a
  page's policy. The keys it signs with are `keys`': its `AccessKeyID`
  and `SecretAccessKey`, or without them, its `KeySource`'s, which
  `request` and `bucketRequest` get with a request, and `URL` and
  `UploadURL` for a link, and `do`, `sign`, `presign` and `signature`
  take. `keys.go`: `Keys` and `KeySource`, and `fetched`, a source's keys
  and its fetch: kept until `fetchBefore`, five minutes before they
  expire, then fetched by the signing that finds them so, one fetch at a
  time, the others signing with the keys that work meanwhile or waiting;
  a fetch that fails while they work logged and they used, the next
  `fetchAgainAfter`, five seconds, on, and one that fails with none the
  error; keys due already kept until then too. `roles.go`: the places AWS's
  platforms put a role's keys: `WebIdentity`, STS's
  `AssumeRoleWithWebIdentity`, unsigned, with the token file read at each,
  in the `Region`'s endpoint; `ContainerRole`, an endpoint's JSON, with
  its `Authorization` from `Token` or `TokenFile`, read at each, and over
  plain HTTP only the machine itself, ECS's or EKS's address
  (`containerEndpoint`, each address a name has); `InstanceRole`, IMDSv2's
  token by a PUT, the role's name and its keys, never IMDSv1; the
  container's and the instance's by `localClient`, which takes no proxy;
  each error names where it looked (`answered`); `keysOf`, a role's keys
  whole; and `RoleFromEnv`, the SDKs' variables in their order, the
  instance's last unless `AWS_EC2_METADATA_DISABLED`. `upload.go`: uploads a browser makes itself, with no app
  in between: `Uploader`, which a Disk may be, whose `UploadURL` is a
  link that takes one key's `PUT` until it expires, of what its
  `Conditions` say (S3 signs the `content-type` into it, and the local
  disk's route checks it and refuses a body past the `MaxSize` as it
  writes); `UploadKey`, the key the app picks, never the page; `Stater`,
  which says a file's size and the type its first bytes have, an `Info`
  (S3 by a HEAD and a ranged read, Local by reading them); and `Checked`,
  which deletes what came in bigger than the app allows or isn't a type
  it takes, since a link can hold an upload to what it says it is and
  nothing can hold it to what the bytes are. `presign` signs the method,
  so a link to read is no link to write, and `Local.sign` signs the
  method and the conditions after the key and the expiry, leaving a link
  to read as it was. `env.go`: `FromEnv`, Laravel's variables, and with
  no keys, `RoleFromEnv`'s source. Its tests check SigV4 against AWS's
  published examples (`sigv4_test.go`), each source against a server of
  the test's own (`roles_test.go`), and run against a MinIO (`minio` in
  `s3_test.go`) when `TUG_TEST_S3` names one, with temporary keys from its
  STS too (`assumeRole`).
- `internal/filetype`: what a file is by its first 512 bytes, as
  `http.DetectContentType` says, without parameters (`Sniff`, `Of`), and
  what's known of each type it tells (`kinds`): its name for a message
  (`Names`: "a PNG or JPEG image"), its extension, and whether it's an
  image a browser shows. validate and storage share it.
- `vite`: dev-server tags while the hot file exists (read on each render),
  manifest tags otherwise, `Version` from the manifest's hash, `ServeHTTP`
  for the build, and `DevServer`, the dev server's URL, for package ssr
  and `middleware.CSP`. `ServeHTTP` sends a file of a type that compresses
  (`compressible`, by its extension) by its `encodings`, made once a file
  (`encoding.make`, under its `sync.Once`, in `encoded`): the build's own
  `name.br` and `name.gz`, or else `gzipped`'s, when smaller, picked by
  the request's `Accept-Encoding` (`pick`, `takes`, `weight`), brotli
  first, with `Vary`, the file's own type, and the length, which
  `ServeContent` leaves out under a `Content-Encoding`. No import of tug or inertia; it meets them through
  template funcs, `vite` and `viteReactRefresh`, which take the page's
  nonce first (`Tags`, `ReactRefresh`; `isNonce` refuses an entry, as a
  template from before names first), for the scripts and preloads to
  carry (`nonceAttr`).
- `internal/nonce`: the response's Content-Security-Policy nonce in the
  request's context, which `middleware.CSP` sets and inertia reads,
  neither importing the other.
- `internal/route`: the route that answered a request, in its context:
  `Into`, a `place`, a context of its own with the route, an atomic
  pointer, in one allocation; `Answered`, which the router calls; and
  `Of`, which `tug.RouteOf` and `middleware.Logger` read.
- `internal/rw`: the ResponseWriter wrapper that records status and size,
  and keeps Flush, Hijack, ReadFrom and `Unwrap`.
- `internal/devtools`: the server's side of Inertia's DevTools, by their
  protocol, whose reference is inertia-laravel's. `recorder.go`:
  `Recorder.Serve`, around the App's middleware: the panel's endpoints,
  `/_inertia/devtools/entries` and an entry by its ID (`serveEntries`,
  `filtered`), and every other request through `next`, with a `Recording`
  (devtools.go) in its context, which tug and inertia fill in, its ID and
  batch in the response's headers (a prefetch's batch is its own), the
  response seen as it went out (`sent`, in capture.go: its status,
  headers, text up to `bodyLimit`, whether it streamed, and `by`, the
  app's function that answered, from `answerer` as the status is
  written, which stops at the frame of tug's adapter of the route's
  handler, `rec`'s `handler`),
  and the request's body as it was read (`read`, and its `rest` once the
  handler is done, unless it expected a 100-continue); `keep` drops what
  can't be kept, saying so at Debug. `entry.go`: `entryOf`, the
  protocol's JSON: `requestType`, `requestBody` (only Inertia's writes),
  `responseBody`, `componentPath` (in `resources/js/pages`), and the
  route's action, `by`'s, or else `bound`'s, the function that read the
  request, where it's `defined`, over the router's own. `caller.go`:
  `Caller`, the app's frame on the stack, before `Serve`'s, and `apps`,
  the app's or a dependency's, as `internal/frames` tells them.
  `redact.go`: `[REDACTED]` for the values of secret keys
  (`plainKey`: in any case, without `_` or `-`), at any depth, and of the
  query, and secret headers, which `RedactHeaders` and `RedactQuery` do
  for the debug page too. `store.go`: an entry per file, named by its
  ULID (`internal/ulid`'s `Maker`, monotonic in a millisecond), an index
  of their metas read at the first use, the newest `keepPerTab` of each
  tab, and none older than `keepFor`, pruned every `pruneEvery`.
- `internal/ulid`: ULIDs, which sort as they were made (`Maker.Next`,
  `Valid`), which DevTools' entries and the mailbox's mail are named by.
- `internal/mailbox`: the mail an app keeps under tug dev, which
  `mail.Mailbox` writes and the App's pages read: `Store` (`Keep`, an
  `.eml` of the message as built and a `.json` of the rest, its `Mail`,
  the text as the app wrote it among it, for a coding agent that reads
  the mail as a file, each written beside its place and renamed, the `.json` last, and the
  newest `keep`, 100, kept; `List`, newest first; and `Get`, by a ULID
  alone), `Dir`, `.tug/mail`, and `Path`, `/_tug/mail`; `Parse`, a
  message read back for its page (its headers in order, their encoded
  words read, and its parts, `part`, multipart's in turn, quoted-printable
  as `multipart`'s reader reads it and base64, a file by its disposition),
  and `Size`, which `mail`'s `Log` says a file's size with too.
- `internal/frames`: whose a frame is (`Of`, an `Owner`): tug's, by its
  package or by its file under `TugDir`, as a closure of tug's inlined
  into the app's has the app's name, though tug's `_test.go` files and
  `examples/` are apps; the standard library's, by its file under
  `StdDir`, or a package whose path's first element has no dot, unless
  it's the app's `Module`'s; the app's, `main` or its module's; and else
  a dependency's. DevTools and the debug page share it.
- `internal/typegen`: TypeScript from reflect.Type, as encoding/json writes
  values, and `live.ts` (`live.go`'s `liveTS`), the transport of live
  props, the same for every app, of the shape of Inertia's
  `LiveTransport`, importing nothing: an `EventSource` a route, shared by
  its events, the connection's status, a socket ID of the page's own,
  and an event that comes while a visit of the page's own is in flight,
  as a form's, held till it finishes (`visiting`, `held`, counted by
  Inertia's `inertia:start` and `inertia:finish` on `document`, but its
  async reloads and prefetches), and a reload of live props Inertia had
  planned already dropped then, by its cancelable `inertia:before`
  (`liveReload`: async, `only`, `preserveErrors`, and not a deferred
  prop's, a poll's or a scroll's), as the change an event tells of can be
  the visit's own, whose answer brings the cookie a reload should go with:
  `pages.ts` (an interface per named struct, `SharedProps`,
  `Pages`, `PageProps`, `FlashData`, the keys `tug.Flash` declares, each
  optional, and the `InertiaConfig` augmentation, with `flashDataType`
  only when there's a key, so an app's own doesn't clash) and
  `routes.ts` (the inputs' interfaces, the route table, `Params`,
  `Inputs`, each route's `Takes` by its name, `route()`, and `form()`, a
  route's path and method as a form's action). The inputs are a `gen` of
  their own (`newGen(true)`, `inputFields`): keyed as validate names
  errors, json, else form, else the field's name, with a path field left
  out, an upload `File`, and a field whose form or query tag says another
  name an error `Generate` returns, and `lang.ts` (`lang.go`): `Texts`,
  the texts prop's type, `t()`, `text()` and `choice()`, which say a
  page's own words as `Words.T` and `Choice` say the app's, over a table
  of the form each count takes in each of the app's languages, from
  `lang.PluralIndex` (`counts`, two hundred digits a language), and
  `number()` and `date()`, the browser's own `Intl` of the page's locale
  and the app's zone. The prop types are found by package
  path and generic name (`propOf`), and `inertia.BigInt`, a `bigint`, by
  its name (`isBigInt`). The app runs it: see
  `App.gen` in app.go, reached from Run when TUG_GEN names a file, and the
  page registry `declare`d by `tug.Page` in pages.go.
- `cmd/tug`: the CLI, on the stdlib flag package. `gen.go` builds the app
  into `.tug/app` and runs it with TUG_GEN (`runForGen`, which reads back
  the types, tug's texts and the routes, `generated`), and writes
  `live.ts` only when the app's tug has one; `routes.go` is tug
  routes: `listRoutes` (by a text, in any case, by path, then
  `methodOrder`), `printRoutes` (a tabwriter's columns, the handler
  last), and `sources.handler`, the handler as the line that added the
  route has it, `handlerAt`'s, the innermost call of the router's
  (`routerMethods`) whose lines take in the line, written by
  `types.ExprString`, or the function's name for a variable the
  function around it `declares`, as a helper's; `lang.go` is tug lang: tug's
  texts from that run, the app's own from its Go (`appTexts`: `T` and
  `Choice` literals, and `fieldTexts`, the names of fields with validate,
  form, query or path tags, eqfield's others, and file_type's names), and
  its pages' own from their markup (`pageTexts`, `saidInPages`: what
  `t`, `text` and `choice` are given in `resources/js`, by the quotes
  around it, `unquoteJS`), added to `lang/<lang>.json` (`addTexts`,
  sorted, only when it adds, and a file of `null` is as an empty one),
  or with `-check`, writing nothing, of `langFiles`, the one named or
  every one by its tag, `checkLanguages`, a line a problem or a note, and
  a file's count, and the problems its error, for status 1: `checkTexts`,
  a text not there, one with no words, and `placeholdersOf`, a
  translation's `placeholders`, as package lang's `fill` reads them, not
  its English's, a choice's `:count` its own, as problems, and a text no
  longer said a note, an English file's placeholders alone;
  `run.go` is tug run: the app built as tug gen builds it, `buildApp`,
  and run with a command and its arguments, its `os.Args[0]` `tug run`,
  in `runEnv`, tug dev's environment (`devEnv`) at tug dev's address,
  without its look for a free port, its exit status tug's
  (`exitStatus`, which `main` exits with, saying nothing), a SIGTERM
  handed on, and Ctrl-C the app's own, in the terminal's group;
  `key.go` is tug key, which prints `newKey`, as `tug new`'s `.env` has
  one; `migrate.go` is tug migrate new, which writes a migration's file
  (`newMigration`, named in UTC, the next second when one's taken,
  `migrationWords`), and `migrations.sha256` is every migration of the
  database layers' a release has shipped, by its SHA-256, which
  `migrate_test.go` holds them to; `upgrade.go` is tug upgrade: `madeBefore`, what the
  app's starter was made from, `tug.json`'s (`made`), or `-from`'s with
  the flags its files show (`madeFromFiles`), and the likely tug named
  without either (`likelyFrom`); `upgradable`, forward only, from a tug
  the go command fetches (`compareReleases`); `committed`, a clean git
  work tree; `oldStarter`, that tug's own `tug new -no-install`, by `go
  run`; `upgradeFiles`, what changed from its starter to `starterFiles`'
  laid over the app, a file the app left taking the new one, one it
  changed merged by `git merge-file --diff3` (`mergeFile`), a migration
  never written but listed with git's diff (`starterDiff`), and
  `neverMerged`'s `.env`, `go.mod`, which `requireTug` sets, and
  `tug.json`; then `settleApp`, unless a file is marked, and `left`, an
  error while something's left to do, for status 1. The tests put
  functions of their own in `oldStarter`'s and `settleApp`'s places; the
  full suite upgrades an app v0.47.0's `tug new` made. `dev.go` runs Vite and the app
  as processes in their own groups (`proc`, `proc_unix.go`), polls for
  changes (`watch`, `snapshot`), touches `.tug/reload` for the starter's
  Vite plugin to reload the browser, and shows 127.0.0.1 as localhost
  (`shown`), where browsers make passkeys, which is the app's `APP_URL`
  unless it has one (`devEnv`), leaves a deploy's HTTPS out of the app's
  environment (`deployVars`, which it says, `setDeployVars`), and
  rebuilds on `lang/*.json` and `migrations/*.sql` too (`watched`); `build.go`; `new.go`
  (`writeStarter`, which writes `starterFiles`' map and `.env`, the map
  with `tug.json`, by `starterData.flags`, the flags `starterFlags` adds
  to tug new's, and tug upgrade's reading of `tug.json`) lays directories
  over each other, a later one's files
  replacing an earlier one's of the same name: `starter/`, the Go and what
  every frontend uses, then the frontend's own, `react/`, `vue/` or
  `svelte/` (`-vue`, `-svelte`); with `-auth`, `starter-auth/`, then
  `react-auth/`, `vue-auth/` or `svelte-auth/`; and with a database,
  which `-auth` always has, `database/`, the Go that's the same on each,
  `jobs.go`, `migrations.go` and the tests of the stores, and the plain
  app's own `database.go`, then the database's, `sqlite/`, `postgres/` or
  `mysql/` (`-sqlite`, `-postgres`, `-mysql`), whose conditions are
  `[[ if .SQLite ]]` and the rest, and of which a plain app leaves out the
  accounts' files and migrations (`accountsOnly`). A file the two apps
  share has their differences under `[[ if .Auth ]]`, as the store
  tests' account tests, and the plain starter's under `[[ if .Database ]]`,
  each placed so that an app without the other renders as it did, which
  `tug upgrade` would otherwise bring it; `DBName` is the app's
  name as SQL takes it, and `DevURL` compose.yaml's database, which the
  `.env` tug new writes names. The `.tmpl` files are
  filled in with `starterData` between `[[ ]]` (two brackets in Go, as
  `OptionalProp[[]string]`, are written by a placeholder, `[[ "[[" ]]`,
  and a bracket before an action, as `plugins: [react()`, by trimming the
  space between them, `[ [[- .Frontend ]]()`); `notInAuth` lists the plain
  starter's files an auth app leaves out, its `Layout` and `database.go`,
  and `onlySSR` those only an app
  with `-ssr` has, by the frontend's extensions (`Script`, `Component`).
  `-ssr` is `[[ if .SSR ]]` in the templates, and a frontend
  `[[ if .Vue ]]`, written `[[- if ]]` before an indented line, as `-]]`
  would eat its indent. Each starter has an `AGENTS.md.tmpl`, for a coding
  agent, the auth starter's replacing the plain one's, and the plain
  starter a `CLAUDE.md`, `@AGENTS.md`, which the auth starter keeps;
  `Guide`, the guide's link at the tug the app requires, a release's tag,
  a pseudo-version's commit or main, `DatabaseName` and `AppLayoutFile`
  fill it in, and `agents_test.go`'s `notesProblems` finds a path, an
  `npm run` script, a command `tug run` runs that the app's Go doesn't
  add (`appCommands`), or a name of the app's own in backticks by itself,
  but a DevTools entry's key (`devtoolsKeys`), that the app hasn't, in
  every kind `writeStarter` makes, and in each app `tug_test.go` makes
  with tug new, whose auth app runs `tug run account` and logs in with
  its password to a page whose entry it reads (`runsItsCommands`), and
  whose plain app says it has no commands (`saysItHasNoCommands`). A shared file that differs between frontends by a
  line takes a condition, as `app.html` (`viteReactRefresh` is React's
  alone) and `vite.config.ts` do; one that's a frontend's own is in its
  layer.
  `tug dev` gives the app `TUG_DEV=1`, so an SSR app leaves rendering to
  Vite, and the app records its requests for Inertia's DevTools. An app requires the tug that made it when that's a release or was
  fetched by the go command (`release`, `fetched`: the build's module
  checksum), and otherwise `replace`s it with the checkout it was built
  from (`checkoutDir`). The starters' Go files are `.tmpl` so the go tool
  doesn't build them in place; `tug_test.go` makes a real app of each
  kind, React's four and two each of Vue's and Svelte's, and runs each
  one's binary (`serveApp`, `firstVisit`), for its home page's title and
  description from Go, once each (`hasItsHead`), in the HTML tug writes
  (`showsItsHead`), or an SSR one's page rendered on the server
  (`rendersOnTheServer`), and the auth one's
  `migrate` command on a new database (`migratesByItsCommand`), and its
tests again with a migration of its own (`growsAMigration`), and reads
  a page's entry for the DevTools from it under `TUG_DEV`
  (`answersTheDevTools`), and the mail registering sends from its mailbox, its link whole in the mail's `.json`, and checks that one, and each SSR one, sends the
  build's scripts gzipped (`sendsItsBuildGzipped`), and the plain one on
  SQLite with the guide's Databases page written into it, each block of
  the page's that's a file by the name its first line gives
  (`databasesPageFiles`), and `addPosts` in its `newApp`, and its vet and
  tests run (`holdsTheDatabasesPage`), and one on each of
  Postgres and MySQL, which writes its types with no database running. Every starter makes its
  app in `resources/js/inertia.tsx` (`.ts` in Vue and Svelte:
  `createApp`), which `app.tsx`, the browser's, and `ssr.tsx`, the
  server's, call, handing `createInertiaApp` tug gen's `live`, the
  transport of live props, which the server's side leaves alone. React's
  and Vue's have `serverHead: true`, a title
  from the server said through their `title` callback, as `pageTitle` in
  `main.go` says it in a first visit's HTML; Svelte's `serverHead` leaves
  the title out, as Svelte puts the document's title in the first
  `<title>`, which its adapter's head would take away as a visit leaves
  the page, so a Svelte page, the home page too, has its title from
  `Head.svelte`, and the root templates' fallback `<title>` has no key.
  The home page's handler gives it its title and description with
  `c.Head`. Vue and Svelte are on TypeScript 6, as vue-tsc and
  svelte-check need its compiler API, which 7 hasn't; a Vue page's props
  are `defineProps<Pages['Name'] & SharedProps>()`, as Vue's compiler
  can't resolve `PageProps<'Name'>`. `e2e/` is one Playwright suite for
  the auth starter in every frontend (`setup.ts` makes the apps with tug
  new and runs them, their mail in `app.log`, which CI keeps with a
  failed test's trace, as an artifact, `e2e-starters`; `apps.ts` has the ports and
  `dotEnv`; `provider.ts` is the site the apps log people in with, which
  the suite runs beside them, as Google, its `/authorize` a page that
  says who logged in and its `/token` an `id_token` of their claims; the apps render on the server, so a spec that clicks as a page
  opens goes there by `helpers.ts`' `opened`, which waits for its live
  connection, `/broadcasts`, the sign the client has hydrated it, as a
  click on the server's markup before then is lost;
  `tests/accessibility.spec.ts` holds every page, and a form's errors, a
  dialog, the user's menu and a toast, to WCAG 2.2's A and AA by axe-core,
  `@axe-core/playwright`, the suite's own dependency and no app's, in
  light and in dark, the color scheme emulated, once the page's
  animations have ended, as a dialog fading in has colors it never stays
  at): the three are one
  app, word for word, so a change to one
  frontend is made to all three. The starters declare their flash keys in
  `flash.go`, the auth starter's `Success`, `Failure` (`error`),
  `RecoveryCodes` and `NewToken` (`token`), and set them through it, with
  no `types.ts` of their own. Each route of the starters' that binds input `Takes`
  it, and their forms take their action from `form()`, typed by their
  route's input: React's `<Form<Inputs['login.store']>>`, and Vue's and
  Svelte's a `<Form>` of `createForm<Inputs['login.store']>()`, as
  `LoginForm`, but for Svelte's register page, whose `bind:this` calls
  `validator()`, a method the typed one's type leaves out. The auth
  starter's handlers are in `auth.go.tmpl`
  (who's logged in, and the wrappers `usersOnly`, `verified`,
  `passwordConfirmed` and `guestsOnly`, and `breached`, a new password
  among those leaked in breaches, as registering, a reset and the
  settings ask once their checks have passed, by `a.breaches`, the env's
  `Breaches`, `CHECK_BREACHED_PASSWORDS`'s, nil without it, letting a
  password through, logged, when the service doesn't answer),
  `verify.go.tmpl`, `twofactor.go.tmpl` (the challenge, five codes a
  minute, `codes`, and of the app's, ten a day, `codesToday`, past which
  `tooManyToday` says a recovery code or a passkey still logs in, and
  `codesFailing` tells the owner once a day, by `codesTold`; a code that's
  right, a recovery code that logs in and a new password clear the day),
  `passkeys.go.tmpl` (the `passkeys` table, and the
  handlers of adding them, but the last of an account with no password,
  logging in and confirming with them, `checkPasskey`, which deleting an
  account with no password shares too, on `auth.Passkeys`, whose site is
  `APP_URL`'s (`passkeySite`), as mail's links are; and registering with
  one: `registerWithPasskey`, which mails the link by the
  `registration-mail` job, `registration`, which checks a link, its
  `Auth/RegisterPasskey` page, its options, which read the email and the
  name from the query, and `registerPasskey`, which makes the account,
  verified, with no password, by each layer's `users.addWithPasskey`, and
  its passkey, named `capitalized(browserName(...))`; the browser's side is
  `resources/js/lib/passkeys.ts`), `passwordless_test.go.tmpl` and
  `e2e/tests/passwordless.spec.ts` testing those of an account with no
  password, whose `User.Password` is false, its `PasswordHash` `''`,
  `social.go.tmpl` (logging in with an account somewhere else, on
  `auth.Social`: `providersFromEnv`, the `written` providers the
  environment sets up, `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` or
  `GITHUB_`'s, with `_AUTH_URL`, `_TOKEN_URL` and `_USER_URL` for an
  instance of a provider's own, half a pair an error, and `newApp` giving
  each its `RedirectURL`, `social.callback`'s `AbsoluteURL`; `offered`,
  as the login, register and confirm pages show them, `linkedTo`, the
  ones an account is linked to, which confirm it's its owner, and
  `label`, `github` as GitHub; `socialAsk`, which `Start`s the ceremony
  and redirects, behind `passwordConfirmed` for a user with another way
  in, and `socialCallback`, which `Finish`es it and then `logInWith`,
  `linkIdentity`, `registerWithIdentity`, by each layer's
  `users.addWithIdentity`, or refuses, with `otherWaysIn` deciding what
  confirms it's the owner and what can be unlinked; `removeIdentity`;
  and the `identities` table, found by the provider's subject, with
  `Identity` as the security page lists it, and `a.socialTries`, the asks
  and the callbacks, ten a minute by address; `social_test.go.tmpl` and
  `e2e/tests/social.spec.ts`, against a provider of their own, the
  suite's in `e2e/provider.ts`, test it),
  `settings.go.tmpl` (`newPassword`, a new password's hash, a first's or
  `''`, which `updatePassword` and `removePassword` share, ending the other
  logins), and `photos.go.tmpl` (a user's photo, on the disk
  `main` makes with `storage.FromEnv`: `files/`, or `FILES_PATH`, served
  at `/files` by its own route, or S3; `updatePhoto` puts the file before
  the transaction that names it, and deletes it when that fails, and the
  photo it replaces goes by a `delete-file` job pushed in that
  transaction; `withPhoto`, which `a.user` calls, gives each page's user a
  link of the app's own, `photos.show`, `/photos/{name}`, signed with
  `SignedURL` to the end of the next day, the same all day, for the
  browser's cache, as the page's own address (`RequestURI`), and
  `showPhoto`, behind `tug.Signed`, redirects it, `no-store`, to the
  disk's link for the same expiry, made then, as a bucket's on a role's
  keys dies with them), its mail in `mail.go.tmpl`,
  and its users in the database its layer has, SQLite
  (modernc.org/sqlite), Postgres (pgx) or MySQL (go-sql-driver), all pure
  Go. `users.go.tmpl`, `passkeys.go.tmpl`, `social.go.tmpl` and
  `database/`'s `jobs.go.tmpl` have the types and the Go that's the same
  on each, and
  every layer the same
  files of SQL: `db.go.tmpl` (`dbFromEnv`, from `DB_PATH` or `DB_URL`,
  `openDB`, which opens and connects, SQLite's trying again while `busy`,
  as instances opening a new file at once can't each wait for the other
  to make its log, and `taken`, a unique index's error),
  `migrations_db.go.tmpl` (`migrationsTable`, the migrations table, a
  `migrate.Store`: SQLite's each migration in a transaction that takes the
  lock for writing and looks again, Postgres's under an advisory lock
  held on one connection, and MySQL's under `GET_LOCK`, a statement at a
  time, `statements`, with `running` for the one under way, which
  `stopped` names), the layer's `migrations/`, a file for each table,
  with all its columns, named for the commit that made the table,
  `users_db.go.tmpl`, `passkeys_db.go.tmpl`, `identities_db.go.tmpl`,
  `jobs_db.go.tmpl`,
  `db_test.go.tmpl` (`testDB`, on a server a database per test, made on
  `DB_URL`'s or compose's and dropped, `newDB`, an empty one to open as
  often as a test likes, `jobsDown`, `failedDaysAgo`, and `execSQL`, for
  a test to change a table behind the app's back), on SQLite,
  `backup.go.tmpl` (`backupDB`, `VACUUM INTO` a new file; `backupCommand`,
  the `backup` command, which `newApp` adds, and which `main` runs no
  migrations for, `backingUp`; and `backups`, the `backup-db` job every
  night, by `BACKUP_KEEP`, 7, or 0 for none, with a 10 minute `Timeout`,
  whose copy is made `beside` the database, by `pragma_database_list`,
  then put on the app's disk as `backups/<date>.db`, and whose `prune`
  deletes the dated files but the newest, by listing them, leaving a
  file of another name; `backup_test.go.tmpl` tests them), and on a
  server, `compose.yaml.tmpl`. `account.go.tmpl` is `accountCommand`,
  the `account` command, which `newApp` adds under `Config.DevTools`
  alone, as tug dev and tug run run the app: a verified account to log
  in as, `testAccount`, `test@example.com`, Test User, or the account of
  the address it's given, made when there's none, with a password made
  by `rand.Text` at each run, which it prints, its other logins ended,
  and two-factor logins off, its owner told nothing; `account_test.go.tmpl`
  tests it. The jobs
  are in the same database: `jobs_db.go.tmpl` is a `queue.ScheduleStore`
  and a `queue.UniqueStore`, which `jobs_test.go.tmpl` runs
  `queuetest.TestStore` on, and a `queue.ChainStore` and `BatchStore`
  (`DoneAndPush`, which inserts the chain's next job before deleting the
  one that ran, as SQLite would otherwise hand the new row the id the old
  one gave up; `PushBatch`, `BatchDone`, `BatchFailed`, `FindBatch`,
  `Batches`, `CancelBatch` and `PruneBatches`, over a `batches` table and
  the jobs' `next` and `batch_id` columns, with `takeOff`, which sets
  `ended_at` in the one call that finds nothing of the batch left, so its
  callbacks run once — Postgres needs `$3::bigint` for it, as a bare
  `CASE` gives a parameter no type, and MySQL, which has no `RETURNING`,
  takes the row `FOR UPDATE` and reads it back — and `dropWaiting`, the
  jobs of a batch no claim holds, which a cancel drops and a failure
  drops unless the batch keeps going), with a `schedules` table whose
  upsert only moves forward, in a transaction with the job, and a
  `unique_key` column under a unique index, which the claim clears, and an `alone_key`
  column, a `OneAtATime` job's key for its whole life, which `claimable`,
  the claim's condition, checks no held job of its kind has. Postgres's
  and MySQL's claims are transactions, `FOR UPDATE SKIP LOCKED`, and lock
  a `job_locks` row of a `OneAtATime` job's key, then look again
  (`claim`, `again`); MySQL's connections are `READ COMMITTED` in UTC
  (`config`), and its `PushLatest` moves a job by its ID, not by an
  upsert, for its locks' order. It's an `AtOnceStore` too (`KeepsAtOnce`
  in `jobs.go.tmpl`): an `at_once` column, which `claimable` compares with
  a count of its kind's held jobs, by the `jobs_held` index, and which
  Postgres's and MySQL's claims count again under the kind's own
  `job_locks` row, its key empty, after a key's; and a `HoldBackStore`:
  `HoldBack` upserts the kind's `held_kinds` row, only later, which
  `claimable` checks, then takes the claim's attempt back, and gives the
  key back, unless another job has it (SQLite's one statement, or the
  others' `taken` fallback). MySQL's `claimable` counts the held kinds, as
  a `NOT EXISTS` there becomes a join whose sort locks every job it reads.
  And a `CarryStore` (`KeepsCarried`): a `carried` column, of what a job
  carried as JSON (`carriedOf`, `carriedFrom`, in `jobs.go.tmpl`), which
  the inserts write, an upsert's leaving the waiting job's, and the claims
  and `Failed` read; `main`'s queue, and the tests', carry
  `middleware.CarryRequestID`, which the `jobs` command shows
  (`fromRequest`).
  `prune` deletes the held kinds whose time has passed, and
  `pruneBatches`, the `prune-batches` job every night, the batches that
  ended a day ago. `jobs.in(tx)` is the Store that pushes in
  a handler's transaction, and `jobsCommand` the `jobs` command, which
  `newApp` adds with `app.Command`, for `Run` to run in place of the
  server: the jobs that failed, `retry`, and `batches`, `batch <id>` and
  `cancel <id>` (`batchStanding`, where one stands), which it's given the
  queue for, as cancelling pushes the batch's `Finally`.
  `migrations.go.tmpl` embeds `migrations/` (`migrations`, through
  `migrate.Load`), and has `upToDate`, which `main` runs as the app
  starts, unless `migrating`, the binary run as the `migrate` command,
  which `newApp` adds, `migrate.Command`'s, or on SQLite `backingUp`, as
  the `backup` command; the tests' `testDB` runs it,
  and `migrations_test.go` runs `migratetest.TestStore` on each
  database's table, and tests instances at once, a newer version's
  migration left alone, and the command.
  Under tug gen, `main` opens no database, and `env.DB` is nil. `a.inTx` runs a handler's writes in one
  transaction, through the stores' `in(tx)` (the tables' methods go
  through `dbtx`, the database or a transaction), and wakes the queue
  after the commit: registering, adding a passkey and a new email push
  their mail in the transaction that writes what it's about;
  `prune-jobs` runs every night and deletes jobs that failed a month ago.
  Its eight `auth.Throttle`s, each named, count in the database: every
  layer's `throttles_db.go` is `throttles`, an `auth.ThrottleStore` (an
  upsert with `RETURNING`, or in MySQL a transaction that reads back),
  whose `prune` runs every hour as `prune-throttles`; `throttles_test.go`
  runs `throttletest.TestStore` on it, and two instances on one database
  share a login's count. Every layer's `cache_db.go` is `cacheTable`, a
  `cache.Store` (`Add` an upsert that replaces only a value that has
  expired: `ON CONFLICT ... DO UPDATE ... WHERE`, or MySQL's `IF`s, whose
  row unchanged counts as none affected), which `newApp` gives the app as
  `a.cache`, keeping nothing in it itself, and whose `prune` runs every
  hour as `prune-cache`; `cache_test.go` runs `cachetest.TestStore` on
  it, and two caches on one database share a value and a lock. Every
  layer's `tokens_db.go` is the `access_tokens` table's (`apiTokens`,
  whose Go is in `tokens.go.tmpl`: a token's hash, whose, its name, its
  abilities, space separated, and its last use and expiry in Unix
  milliseconds, `unixMilli`, `fromUnixMilli`; `used` writes at most once
  a minute): the settings page `Settings/Tokens` makes a token
  (`createToken`, shown once in the flash's `token`), lists and revokes
  them, and `a.tokenUsers(ability, h)` makes a route of `/api`, which
  reads the token alone (`sentToken`), 401 without one, 403 without the
  ability, 60 a minute by the token's ID (`apiRequests`); `tokenPrefix` is
  `starterData.TokenPrefix`, the app's name in letters and digits, and
  `abilities` lists what the page offers, `user:read`, which `/api/user`
  asks for. `tokens_test.go` and `e2e/tests/tokens.spec.ts` test it.
  `notifications.go.tmpl` has the `notifications` table's Go (each
  layer's `notifications_db.go`: a user's notifications, their kind,
  `noticeData` as JSON, and times in Unix milliseconds): `notices`, each
  kind's line, made as it's read with `c.T`, its page, and its mail, which
  `mailNotification` sends by the `notification-mail` job (`someKind` for
  a kind the version has none of), saying what to do beside, `secureIt`:
  change the password, or remove the passkeys an account with none
  doesn't know; `a.notify`, which a handler calls in
  its transaction, keeping the notification, publishing `notification`
  on the user's channel, and pushing the mail; `Notifications`, the page
  at `/notifications`, `SimplePaginate`d, which marks read what it shows
  (`markRead`, by the IDs' range); and `Bell`, shared as `bell`, the
  unread count. A new password, in the settings or by a reset, a new
  email, told at the old one, two-factor logins off, a passkey added (its
  own mail's job gone), a token made, a login from a new browser, and
  wrong codes after the password, once a day, `codes-failing`, notify;
  `prune-notifications`
  deletes what was read 90 days ago. The browser's side: each layout's
  bell, `bell`, live for a user, the list, and the security page's
  browsers, each a live prop on `/broadcasts` by `onUserChannel`, in
  `broadcasts.go.tmpl`, which the client follows through the transport
  tug gen writes, one connection a page, and refreshes as its event comes
  and as it connects again, once a request of Inertia's in flight that
  has the prop is done; and the verify page's `verified`, whose `live`
  event the page answers by `router.reload()`, which `verifyEmailPage`
  answers with the dashboard. A guest's bell is a plain value, as a
  guest's page follows no channel. The list is worked out in the
  handler, which marks it read, before the bell, shared, counts.
  A reload is a visit, and empties the page's flash, so the tokens page
  and the recovery codes keep, in their own state, what came in it.
  `notifications_test.go` and `e2e/tests/notifications.spec.ts` test it.
  `logins.go.tmpl` has the browsers a user is logged in from, `a.browsers`
  (each layer's `logins_db.go`, `browsers`, over two tables: `logins`, a
  row of each login by the SHA-256 of its `auth.LoginID` (`hashOf`), with
  its User-Agent, its address, its session's lifetime, `Lifetime`'s, and
  times in Unix milliseconds, its end its last sight and that lifetime;
  and `browsers`, the hashes of the browsers' own IDs, the `tug_browser`
  cookie's (`browserID`), each account has logged in from): `a.logIn`,
  which every way in calls, `auth.Login`, then the row and the browser in
  one transaction, and with `tell`, a `new-login` notification of a
  browser the account hasn't had (`known`), but not at registering, a
  reset, whose second factor's login `reset-login` marks, which a login
  with the password unmarks, or a new password; `stillLoggedIn`, which
  `a.user` calls, a session whose login has no row a guest's, passed, as
  one whose user has gone or set a new password is, left as it came,
  since a request sent with it can be answered after the browser has
  logged in again, whose cookie emptying it would delete, and only a
  guest with no login in the session has `usersOnly` keep the page asked
  for, and its last sight written once a minute at most (`seenEvery`),
  which moves its end on; `endLogin` and `endOtherLogins`, at `DELETE
  /settings/logins/{id}` and `/settings/logins`, behind
  `passwordConfirmed`; `browserName`, a User-Agent's browser and system,
  in lower case for one it doesn't know, which the pages capitalize; and
  `prune`, `prune-logins`, every hour. `logout` deletes its row, and a new
  password, a reset and a hash made again every row of the account's. Each
  frontend's security page lists them, its `login-settings.tsx`,
  `LoginSettings.vue` or `LoginSettings.svelte`, and says which have a
  page open now: every page enters the user's own channel while it
  listens, with the login as the member, by `memberOf`, the hex of the
  hash its row has, which `a.openNow` matches to the rows, and the list
  reloads as `presence.joined` or `presence.left` comes. Every layer's
  `presences_db.go` is `presences`, a `broadcast.PresenceStore` over a
  table of the channel, the connection's key, the member and when its
  lease ends, whose `prune` runs every minute as `prune-presence`.
  `logins_test.go`, `presences_test.go`, `e2e/tests/logins.spec.ts` and
  `e2e/tests/presence.spec.ts` test it.
  Every layer's `sessions_db.go` is `sessionTable`, a `session.Keeper`
  over a `sessions` table of the ID's hash, the payload and when it
  expires, which `newApp` gives `session.Config` as its `Keeper` when
  `SESSION_STORE` is `database`, so a session is kept there and its
  cookie carries an ID alone; `cookie`, the default, leaves the session
  in its cookie and reads no row, and another value is an error as the
  app starts. Moving to the table logs nobody out, and moving back logs
  everyone out. Its `prune` runs every hour as `prune-sessions`.
  Every layer's `broadcasts_db.go` is `broadcasts`, a `broadcast.Store`,
  which `main` gives the `broadcast.Hub` it runs with `app.Go`, and
  `newApp` the app as `a.hub`, with `a.broadcasts` for `in(tx)`: in
  Postgres a `pg_notify` on `tug_broadcasts`, which `Listen` hears on a
  connection it takes from the pool (`Raw`, pgx's `WaitForNotification`)
  and discards (`driver.ErrBadConn`); in SQLite and MySQL a `broadcasts`
  table read every `pollEvery`, 250 ms, past the last ID read, from its
  `MAX(id)` as it starts, which `prune` empties of what's a minute old
  every minute as `prune-broadcasts` (not in Postgres); MySQL's IDs
  can commit out of order, so an ID below the `highest` read is
  `missing`, waited for `gapWait`, 10 s, from when it was first missed,
  then passed over, and `seen` hands each on once. `broadcasts.go.tmpl`
  is the user's own channel, `userChannel`, `users.` and the ID, at
  `/broadcasts` (`userEvents`), which `verifyEmail` publishes `verified`
  on, and each frontend's `Auth/VerifyEmail` follows with `EventSource`,
  visiting the dashboard as it hears it, and reloading as it connects
  again; `broadcasts_test.go` runs `broadcasttest.TestStore` on it, and
  `e2e/tests/accounts.spec.ts` follows the link in another tab. The
  throttles count by `c.IP()`, behind the proxies `TRUSTED_PROXIES`
  names, which both starters hand `TrustProxies`; the links in mail are
  `a.routes.AbsoluteURL`'s, and `newApp` stops without `APP_URL`, but
  under tug gen. Both starters send `middleware.Headers`, HSTS by an
  https:// `APP_URL`, and `middleware.CSP`, enforced, `StyleNonce` on,
  reporting to `/csp-reports`, with Vite's `DevServer`, and the auth
  starter's bucket's `Origin` in `img-src`; their `app.html`'s scripts and
  style, and Vite's tags, carry `.Nonce`, and its `<meta
  property="csp-nonce">` hands it to Vite's client and, read by each
  frontend's `inertia.tsx` (`.ts`), Inertia's, `defaults: { nonce }`. The
  React auth starter hands it Radix's dialogs too, `get-nonce`'s
  `setNonce`, for react-remove-scroll's `<style>`, and takes sonner's
  styles from `sonner/dist/styles.css`, as its `vite.config.ts`'s
  `sonnerStyles` takes out the `<style>` sonner injects with no nonce,
  with sonner out of `optimizeDeps` for the dev server to run the plugin
  on it. `e2e/tests/headers.spec.ts` checks the headers, a script and a
  style the page didn't bring blocked, and reported to the app's log,
  Inertia's progress bar's style and a toast styled, and the build's
  scripts and styles gzipped in the browser, and
  `tug_test.go`'s `rendersOnTheServer` a served page's scripts' nonce.
  Both starters' `main` gives `Config.TLS` the `Certificates`
  `letsencrypt.FromEnv` makes, nil without `TLS_DOMAINS`, which
  `TLS.source` takes as none, and
  their images keep `CERTS_PATH`, `/data/certs`, on `/data`, a volume,
  the plain starter's too, with `certs` out of `.gitignore` and
  `.dockerignore`;
  `e2e/tests/head.spec.ts` checks the home page's title and description
  from Go, once, and the login page's own after a visit, and back.
  Both starters embed `lang/` (a
  `.gitkeep` until there's a file) and load it in `newApp`, with
  `APP_LOCALE` for the default, and `env.Words` so a test can give the
  app a language of its own. They share the language's whole file with
  their pages as `texts`, a once prop keyed `texts:<locale>`, with the
  app's `Zone`, `APP_TIMEZONE`'s, in it: each frontend's
  `resources/js/lib/lang.ts` is `useLang`, whose `t()` and `choice()` say
  a page's own words, `n()` and `d()` a number and a time the way the
  language writes them — `d()` in the app's zone while the page is
  rendered and the reader's own once it's in their browser, which React
  keeps in a module and seeds state from, Vue in a `ref` from
  `onMounted`, and Svelte in a `$state` in `lib/zone.svelte.ts` — and
  `dir`, which way the language is written, for a kit that lays itself
  out, as the user menu's `<DropdownMenu dir>`. The root templates say
  both, `<html lang="{{ .Locale }}" dir="{{ .Dir }}">`, and the auth
  starter's pages are laid out by the properties that name a start and an
  end, `ms-`, `pe-`, `text-start`, `start-` and `end-`, with
  `rtl:rotate-180` for an icon that points, so a page in Arabic mirrors
  itself; `e2e/tests/direction.spec.ts` asks in Arabic and checks it.
  The theme, `app.css`, the same file in each frontend, has its muted
  text and its red a shade darker than shadcn/ui's, for 4.5:1 on what
  they're on, and the user's menu (`user-menu.tsx`, `UserMenu.vue`,
  `UserMenu.svelte`) is named by the name it shows, its avatar hidden from
  a screen reader and "Your account" after it, and not modal, so it
  doesn't hide the page with its links focusable.
  `tug lang vi` writes the pages' own texts beside the Go's.
  The mail goes by jobs (`VerifyMail` in `verify.go.tmpl`, `ResetMail` in
  `auth.go.tmpl`) that carry IDs and make the mail, token and all, as they
  run, each in its reader's own language: a `locale` column on the
  account, written from `c.Locale()` as it registers, which `a.words(u.Locale)`
  says every text with, the template's greeting among them,
  `message.Words`, and which `logIn` puts in the session for
  `Config.Locale` to read, so the pages follow the account; only the
  passkey registration's mail, which goes before there's an account,
  carries the asking browser's language in its payload; `main` runs the
  queue with `app.Go`, unless `QUEUE_WORKERS` is 0,
  and the tests on their own, with a `mailtest.Outbox` for the mail,
  which can be down. Its frontend is Tailwind and shadcn/ui: the
  registry's components in `components/ui`, layouts picked by page name
  in `inertia.tsx`, toasts from the flash event. Vue's and Svelte's are
  shadcn-vue's and shadcn-svelte's (its classic registry,
  `COMPONENTS_REGISTRY_URL`, as the CLI's default is its newer styles),
  with the toasts mounted by `app.ts` beside the app, as their Inertia
  has no `withApp` for a component; Vue's Input.vue takes the value
  Inertia's Form sets, and both register pages drop a waiting
  Precognition check as the form is sent, as `guestsOnly`
  redirects it once registering has logged the browser in, and as they
  go, as their Form, in 3.7.1, reads the form that's gone. An avatar is
  keyed by the user's photo, in all three, as an avatar keeps the image it
  loaded once the image is gone.
- `middleware`: plain `func(http.Handler) http.Handler`, with no import of
  tug: `Headers` (`headers.go`: nosniff, `Referrer-Policy`,
  `Cross-Origin-Opener-Policy`, `X-Frame-Options`, `Permissions-Policy`,
  `permissionsPolicy`'s, `permissionsOff` each `=()` but as `Permissions`
  allows, by an allowlist of `self`, `*` and `quotedOrigin`s, and the
  features it adds, and HSTS when its config says), `CSP` (`csp.go`:
  `policy`, the directives, which `Sources` adds to, each `directive`
  saying whether it takes the nonce, script-src's, and with `StyleNonce`
  style-src's, in place of `'unsafe-inline'`, which `style-src-attr` keeps
  for attributes; a nonce, `rand.Text`, for each response, in its
  context through `internal/nonce`, which `NonceFrom` reads, the dev
  server's sources, `devSources`, from `DevServer` at each request, and
  `logReport`, which answers a POST to `ReportPath`, report-uri's, before
  any route; `ReportOnly` sends it as `-Report-Only`), `RequestID`
  (`requestid.go`: `WithRequestID`, and `CarryRequestID`, a
  `queue.Carrier` by its shape alone, of the ID as `request_id`, given
  back only when it's a `plainID`),
  `Logger` (with the `route`, `internal/route`'s), `Recover`, `CSRF` (an
  entry that's a path is
  `CrossOriginProtection`'s bypass, `bypass`, and the rest trusted
  origins), `CORS` (`cors.go`: `isOrigin`; a preflight from an origin
  named answered with a 204 before any route; credentials never), and
  `TrustProxies`
  (`proxies.go`), which rewrites a copy of the request's `RemoteAddr` to
  the client's, port 0, read from the end of `X-Forwarded-For` past the
  ranges named (`trusted.client`); `*` believes the peer alone, an entry
  that isn't an address stops the walk at the last proxy, and IPv4 in
  IPv6 is unmapped on both sides.
- `auth`: the parts of accounts where a slip is a security hole, with no
  import of tug and no idea what a user is. `password.go`: argon2id at
  OWASP's settings, PHC strings, a check against a decoy when there's no
  hash, and `hashing`, which runs one hash per CPU. `auth.go`: the login
  in the session (`tug.auth.id`, `tug.auth.check`, a fingerprint of the
  password hash that `Current` compares, and `tug.auth.login`, the
  login's own ID, `rand.Text`'s, new at each `Login`, which `LoginID`
  reads), the intended page, the time
  the password was last confirmed (`tug.auth.confirmed`), and a login held
  back for its second factor (`tug.auth.pending`), which `Login` drops.
  `tokens.go`: tokens for links in mail, signed with an HKDF key for their
  purpose alone, over the expiry and their parts; `reset.go` (the ID and
  the password hash, `''` for a user with none), `verify.go` (the ID and
  the email) and `register.go` (`Registrations`: the email and the name,
  for a link that finishes a registration before the account is made)
  use it.
  `twofactor.go`: TOTP (RFC 6238, the last step used kept by the app),
  secrets and recovery codes sealed by `internal/seal` (`box`, with the
  info `tug two-factor`, as before it, so what it sealed opens), and
  `Stale` for rotation. `throttle.go`: `Throttle`, whose `Try`, `Wait`
  and `Clear` take a context and return the store's error, over a
  `ThrottleStore` (`Hit` counts and reads back in one step, `Tries`,
  `Clear`), given the SHA-256 of the throttle's `Name` and the key
  (`hash`), and the app's clock; without a `Store`, `memoryThrottles`, a
  map swept as it doubles. Every try counts, the refused too: the store
  needn't know `Max`. `throttletest`: `TestStore`, which auth's own
  tests run on the memory store (`export_test.go`). `access.go`:
  `AccessTokens`, a token (`New`: the `Prefix`, letters and digits, `_`,
  and 32 random bytes in `b32`, lower case) and its SHA-256 (`Hash`, nil
  for what can't be one), `BearerToken` and `Abilities`. `ability.go`:
  `Ability[U, T]` (`NewAbility`, `Can`, `Check`), what a user may do with
  a thing, whose check's false, or `Deny`'s `*Denial`, is a no in its words
  or "you may not" and what (`no`), with `StatusCode` 403, and whose other
  errors are failures; a `Gate`'s `Before` is asked first, and the zero
  user, a guest, is a no with neither asked (`reflect`'s `IsZero`); `None`
  is the thing of an ability of none. `passkeys.go`:
  WebAuthn, the options as JSON, the challenge in the session
  (`tug.auth.passkey`, answered once within five minutes, which `Login`
  drops), and the checks of an answer (`checkClientData`,
  `checkAuthData`, the signature, the count); `cose.go`, the keys
  (ES256, Ed25519, RSA) and their signatures; `cbor.go`, a strict reader
  of the CBOR WebAuthn writes, fuzzed.
  `passkeytest`: an authenticator in software, for tests, with its own
  CBOR writer. `social.go`: `Social`, OAuth 2.0's authorization code flow
  with PKCE, `Start` (the state, the verifier and the provider's name in
  the session, `tug.auth.social`, answered once within `Lifetime`, which
  `Login` drops) and `Finish` (`takeState`, which takes it and forgets it
  before it reads the provider's query, and checks it before the `error`
  there, so a forged refusal with someone else's state is `errWrongState`,
  then `exchange`, the code for a token, and the `Provider`'s `Read`);
  `Provider`, its endpoints, scopes, `UserURL` and `Read`, with `Google`
  (OpenID Connect: `claimsOf` reads the `id_token`'s claims and never its
  signature, which OIDC allows for a token had straight from the token
  endpoint) and `GitHub` (`githubIdentity`, its API, and the addresses
  endpoint, an account's own being empty for one the person hides)
  written; `Identity`, the provider's `Subject`, which outlives a change
  of email, the email and whether it's `Verified` (`saidTrue`, a boolean
  or a string), the name, the picture and the token; `ErrDenied`, the
  person saying no; and `Get`, which fetches a provider's endpoint with
  the token, so an app's own `Read` has the limits and the errors too.
  `pwned.go`: `PwnedPasswords`, whose `Seen` is how many
  times Pwned Passwords has a password among its breaches, by the range
  API, told the first five characters of its SHA-1 alone, with
  `Add-Padding`, the rest compared in the app, padding none, and an error
  the service's, for the app to let the password through.
- `mail`: `Message` (with `Cc`, `Bcc`, `ReplyTo`, `Attachments`,
  `Headers` and `Unsubscribe`), `SMTP` on net/smtp (STARTTLS, TLS on 465,
  deadlines from the context), `Mailbox`, which keeps mail in
  `internal/mailbox`'s store under tug dev, its text in the `.json` as
  the app wrote it, with a line in the log of its link at `URL`, `Log`, which writes mail out, and `FromEnv`, a `Mailbox`
  with no `MAIL_HOST` under `TUG_DEV`, its `URL` `APP_URL`'s. `build` writes a message as a server takes it, and returns
  its envelope: the headers, the app's among them, which `checkHeader`
  refuses when they're a name the fields set (`ownHeaders`, and any
  `Content-`) or have a line break; `List-Unsubscribe` and
  `List-Unsubscribe-Post`, RFC 8058's, for an `https` `Unsubscribe`; the
  recipients, To, Cc and Bcc, each address once, Bcc in no header; and
  the body, `writeBody`: `writeText`'s quoted-printable text, with the
  HTML as `multipart/alternative`, inside `multipart/mixed` with each
  file, in base64 in lines of 76 (`writeBase64`), its type and name
  written by `mime.FormatMediaType` (`Attachment.header`), its type
  sniffed when it has none. `mailtest`: `Outbox`, a Mailer for tests,
  whose `Next` waits for a mail (`next`, on `arrived`, the first `read`
  isn't set for that it `wants`), `NextTo`, the next to an address, which
  leaves the rest for `Next`, `None`, `Down` (`ErrDown`) and `Sent`; it
  refuses what `Log` does.
- `ssr`: server-side rendering through Inertia's own SSR, with no import of
  tug. `ssr.go`: `Gateway`, an `inertia.Renderer`: the dev server's
  `/__inertia_ssr` while it runs, otherwise `URL` (SSR_URL) or `Server`'s
  `/render`; no server, or a dev server still loading (`null`), renders
  nothing, and Inertia's error JSON becomes the error (`failure`).
  `server.go`: `Server.Run`, for `App.Go`, copies the embedded bundle to a
  temp dir, runs Node with `SSR_PORT` on a free port, waits for `/health`,
  starts it again with a growing wait, and stops it with the app;
  `proc_linux.go` has Linux stop it if the app dies. Its tests run a fake
  bundle in real Node.
- `letsencrypt`: certificates from Let's Encrypt, for
  `Config.TLS.Certificates`, with no import of tug: `Manager`, over an
  `autocert.Manager` (`AcceptTOS`, `HostWhitelist` of the domains, a
  `DirCache`, `certs` by default, and an `acme.Client` of `Config.CA`,
  Let's Encrypt's or `StagingURL`), `New` (`domain`: lower case, by idna,
  and no address, wildcard or name without a dot), `FromEnv`
  (`TLS_DOMAINS`, `CERTS_PATH`, `ACME_URL`; nil without the first),
  `Hosts`, `GetCertificate`, `TLSConfig`, `HTTPHandler`, and `Run`, which
  asks for each domain's certificate by a hello that offers ECDSA, as a
  browser's does (`ask`), logs how each went, and returns as its context
  is done. Its tests get certificates from a Pebble when `TUG_TEST_ACME`
  names one (`pebble`), whose answer to a finalize `asLetsEncrypt` gives
  the Location Let's Encrypt's has.
- `queue`: background jobs, with no import of tug and no idea where jobs
  are kept. `store.go`: `Job` and `Store`, whose Done, Retry and Fail act
  only for the claim that holds a job, told apart by its `Attempts`. A
  unique kind's `Job` has a `Key`, its payload's SHA-256 (`keyOf`), which a
  `UniqueStore` keeps while the job waits and lets go at the claim. The
  other extras a Store may have, each checked for as the kind that needs it
  is handled (`handler.needs`): `LatestStore` (`PushLatest`, which moves
  the job that waits to the push's time), `OneAtATimeStore` (a job pushed
  with `OneAtATime` keeps its key all its life, and a claim passes over it
  while a held job of its kind has the key; `KeepsOneAtATime` is a marker),
  `AtOnceStore` (a job's `AtOnce`, and a claim passes over it while as
  many of its kind are held; `KeepsAtOnce`), `HoldBackStore` (`HoldBack`,
  for `Rate`: the claim undone, and its kind held until a time),
  `FailedStore` (`Failed` and `RunAgain`, for an app's command),
  `ChainStore` (`DoneAndPush`, a chain's next job pushed with the one
  before's `Done`), `BatchStore` (`PushBatch`, `BatchDone`, `BatchFailed`,
  `FindBatch`, `Batches`, `CancelBatch`, `PruneBatches`; a batch's
  `ended_at` is set by the one call that finds nothing of it left, so its
  callbacks run once) and
  `CarryStore` (a job's `Carried`, through its claims, retries and
  listing; `KeepsCarried`). `carry.go`: `Carrier`, which `Config.Carry`
  lists; `carried`, what they take from a push's context, only for a
  `CarryStore`, refused past `maxCarried`, 4 KB as JSON; `restore`, which
  `run` calls before the rate's `Limiter`, the handler and `OnFail`; and
  `about`, the attrs of the queue's log lines of a job, its kind and ID,
  and what it carried, by name. A schedule's runs carry nothing.
  `queue.go`: `Run`, one goroutine that claims while a worker slot is free,
  woken by a push through the Queue (`poke`, `wake`) or else by `Poll`;
  stopping gives the jobs running `Grace`, then cancels their context, and
  `run` puts them back. `run` records how a job went: Done, Retry after its
  `backoff` (attempt⁴ seconds), or Fail after its last attempt or a
  `Permanent` error, then the kind's `OnFail` (`handler.failed`); before
  the handler, `held` tries a `Rate` kind's `Limiter` and holds back what
  it refuses, or for `heldOnError` when it fails, and an `AtOnce` or
  `OneAtATime` kind's job pokes Run as it ends. Once the Store has kept
  how it went, `tell` (observe.go) tells `Config.Observe`, a `Ran`: its
  kind, attempt, `Outcome` (`Done`, `Retried`, `Failed`, `HeldBack`), its
  error, `Took`, the handler's time, and `Waited`, past its `RunAt`, as
  claimed; a panic of Observe's goes to the log. `hold` is how long a
  claim holds a job, the longest Timeout and a minute. `Drain` runs what's due in the caller, until its
  context is done. `Wake` pokes
  Run, for jobs pushed in a transaction of the app's, once it has
  committed. `pushScheduled`, at the top of `Run`'s loop, pushes each
  schedule's next run once the one pushed last has come round; every
  instance does, and `ScheduleStore.PushScheduled` (store.go) lets one win.
  `chain.go`: `Step`, one job of a kind with its value, which `Kind.Step`
  makes and a chain or a batch pushes when its turn comes (`stepWire`, as
  a Store keeps it); `Chain` and `NewChain`, whose `Push` puts the first
  step on the queue with the rest in its `Job.Next` (`chainWire`, the
  steps left and the `Catch`), and `Queue.done`, which pushes the next in
  the same step as the one before's `Done`, through a `ChainStore`'s
  `DoneAndPush`, and `caught`, which pushes the `Catch` of a chain whose
  step failed for good; `chainable` panics for a step of a `Unique` kind,
  whose push would do nothing, or of a kind with no handler, and `jobFor`
  makes a step's job with its kind's flags.
  `batch.go`: `BatchID`, `Batch` (what a `BatchStore` keeps: `Total`,
  `Pending`, `Failed`, `KeepGoing`, `Cancelled`, `Callbacks`, `EndedAt`,
  and `Ended`), `NewBatch` and `PendingBatch` (`Name`, `Then`, `Catch`,
  `Finally`, `KeepGoing`, `In`, `Push`, `PushAt`), `Queue.FindBatch` and
  `CancelBatch`, `batchDone` and `fail`, which count a batch's job off as
  it's done or fails, and `ended`, which pushes the callbacks of a batch
  that just ended, the `Then` only when none failed and it wasn't
  cancelled; a batch's job is never a chain's, and neither nests in the
  other.
  `kind.go`: `Handle`, `Kind[T]` with `Push` and `PushAt` (the value as
  JSON; `PushUnique` for a `Unique` kind, `PushLatest` for a `Latest` one),
  `Step` and `Schedule`, `In` (the kind pushing to a Store the app made
  from its transaction, which doesn't poke), and the options, `Unique`'s own
  `UniqueOption`s among them (`Latest`, `OneAtATime`), `AtOnce`, `Rate`,
  with `Limiter`, and `OnFail[T]`, whose type `Handle` checks is the
  kind's (`onFailType`). `schedule.go`:
  `Schedule`, `Every` (time.Truncate's multiples), `Cron` (UTC, fields as
  bitsets, `clockAfter` searching from the month down) and `CronIn`, whose
  `nextIn` searches each stretch of one offset from UTC in turn, found with
  `ZoneBounds`, as cron has it: a fixed time, no `*` in minute or hour
  (`minuteStar`, `hourStar`), runs as the clock goes forward over it and
  the first time when it goes back; a time with `*` follows the clock.
  `queuetest`: `Memory`, and `TestStore`, the Store's promises as tests,
  which every Store's own tests run. `queue_test.go` is an external
  package, for `Memory`, with `export_test.go` for the clock.
- `cache`: values kept for a while, and locks, with no import of tug and
  no idea where they're kept. `cache.go`: `Cache` (`Set`, `Get`, `Delete`,
  and `Remember`, which works a key's value out once at a time in the
  process, the callers meanwhile waiting on its `flight`, and takes a
  store that fails for no value, which `logFailure` logs unless the
  context is done) and `Store` (`Get`, `Set`, `Add`, `Delete` and
  `DeleteIf`), given `hash`: the SHA-256 of `value` or `lock`, a NUL, and
  the key; `mustLive` panics for a time to live of 0 or less. `lock.go`:
  `Lock`, whose `owner` is random, `Try` (`Add`), `Wait` (`Try` every
  `retry`, 250 ms) and `Release` (`DeleteIf`). `memory.go`: `memoryStore`,
  a Cache's without a Store, swept as it doubles, by the latest time a
  `Get` or an `Add` was given. `cachetest`: `TestStore`, which `cache`'s
  own tests run on the memory store (`export_test.go`); the tests of what
  waits run in `testing/synctest`.
- `migrate`: an app's migrations, files of SQL in `migrations/`, with no
  import of tug and no SQL. `migrate.go`: `Migration` (`Name`, `Up`,
  `Down`, and `Hash`, the SHA-256 of `Up`), `Load` (`migrationName`, the
  UTC time to the second and what it does; `split` at the `-- down` line,
  with lines ending as Unix's; `hasSQL`), `Store` (`Lock`, `Ran`, `Run`,
  which does nothing for a migration that has run, as another instance's
  may have, and `Undo`) and `Ran`, and `Up` (a file changed since it ran,
  `changed`, stops it before any runs; one that ran with no file, a newer
  version's, is left alone), `Down` (the migration whose name is last, by
  its down part, not changed, and in the files) and `Status` (`State`).
  `command.go`: `Command`, the app's `migrate`, `status` and `down`.
  `migratetest`: `TestStore`, with SQL every database takes, which each of
  the auth starter's layers runs on its own; the package's own tests run
  on a Store in memory (`memory`).
- `broadcast`: events on channels between an app's instances, with no
  import of tug and no idea where they're carried. `broadcast.go`:
  `Hub` (`Publish`, `Subscribe`, `In`, which returns a `Publisher`
  through another `Store`, and `Run`) and `Store` (`Publish`, `Listen`);
  an event goes to the store as `wire`, JSON of its channel, name and
  data, `MaxEvent` bytes at most, and `deliver` hands it to the
  `subscriber`s of its channel, a buffer of 16 each, and `drop`s one
  that's full; without a Store, `publish` delivers in place. `Run` calls
  `Listen` again after it fails, `listenAgain`, a second, doubling to a
  minute, having dropped every subscriber. `presence.go`: who's on a
  channel, a `Member` the app names and whatever the pages should know of
  them; `Hub.Enter` follows a channel as `Subscribe` does, first, so an
  event that comes as the store writes reaches the page, and keeps the
  member on it while that subscription lives, under a connection's key of
  its own, so a second page is no second member, and publishes
  `presence.joined` as one arrives that wasn't there and `presence.left`
  as the last page of one goes; `Hub.Here` is who's there. A
  `PresenceStore` keeps it between the instances (`Enter`, `Keep`,
  `Leave`, `Here`), and without one a `localPresence` keeps it here; a
  member stays until its lease ends, `Hub.Lease`, which `Run` says again
  for this instance's every third of it, in one query, so an instance
  that stopped leaves nobody for long. `broadcasttest`: `Memory`, and
  `TestStore`, whose `listen` sends `probe` events until one comes back,
  as a store listens from a moment after `Listen` is called, and
  `TestPresenceStore`, a presence store's own promises; the hub's own
  tests run them on `Memory` and on its `LocalPresence`, and those of
  what waits in `testing/synctest`.
- `tugtest`: Inertia's client for an app's Go tests, a browser with the
  app open. `tugtest.go`: `Client`, whose visits (`Visit`, and `Get` to
  `Delete`) send X-Inertia, the `Version` it runs, and the page it's on as
  the Referer; `FirstVisit` and `Do`; the cookies it keeps (`keep`), by
  name alone; and `Session`, which runs a function on the session through
  a `session.Store`. A client not yet shown a page takes the app's version
  from the 409 its first visit gets (`send`), which tug's Inertia
  middleware sends the version in. It keeps the page it's on, its props as
  they came, and the once props it has been sent, each by the key the page
  object gives it (`hold`, `holding`, and `merge.go`): a partial reload's
  props go over the ones it has, by their top-level name, the props the
  page object labels merge at the paths it names (`join` for a list,
  appended or prepended, with `matchPropsOn` saying when an item is the
  same item, and `deepMerged` for a map), and a once prop the answer left
  out is put back where the page says it goes (`restore`), its keys going
  out in `X-Inertia-Except-Once-Props`, as a browser's client sends them;
  `FirstVisit` keeps none of it, as the document is loaded afresh. It
  keeps the JSON a `QUERY` rendered its page with (`queried`,
  `queriedBy`: a `QUERY`'s, the page at the address it went to, with no
  errors), which `Reload` sends as a `QUERY` again, and the page's live
  props (`live`, `liveOf`: a partial reload's over the page's), which
  `Hear(url, event)` reloads, those that listen for `event` on the route
  at `url` (`listens`) and that the page has; `Query` visits by `QUERY`.
  `response.go`: `Response`, with
  `Location`, `Follow` (redirects and the protocol's 409s) and `Errors`,
  and `Props`, `Prop` and `Flash`, which read the page the client is on
  into Go types, where `Page` is the answer as it came, for a test about
  the protocol; `valuesOnly` drops what went out for inertia's prop
  types, which hold functions, so a page's own props struct takes the rest; a page that
  says `preserveBigIntegers` is read `numbered`, each BigInt's marker the
  number it is (`revive`), for an int64 or a `json.Number`. It fails
  the test itself, with t.Fatalf, when asked for what isn't there. Package
  tug's own tests can't use it, as it imports tug. `upload.go`: `File`,
  which makes a map body a multipart form (`multipartBody`), written as
  Inertia's client's objectToFormData writes one (`writeForm`).
- `examples/api`: a JSON API on the core, its writes limited by address
  with `tug.Limit`. Its tests are the end to end check.
- `examples/inertia`: React pages on tug, its post routes `Takes`
  `PostInput`, and `PostForm.tsx` a `<Form<Inputs['posts.store']>>` of
  `form()`'s action. A post's page has its title and words from its
  handler, `c.Head`, which `app.tsx`'s `serverHead` keeps, its title said
  by `Config.Title` as `app.tsx`'s callback says it. `main.go` embeds `app.html` and
  `public/` (the build lands in `public/build`; `.gitkeep` lets it compile
  before one). `main_test.go` runs on tugtest without Node, against a fake
  manifest; `e2e/` drives the real build in a browser, in order: the later
  tests change the posts. The list's scroll and the archive, `/posts`, in
  numbered pages with `Pager.tsx`, are both `tug.Paginate` of the posts,
  and `/posts.csv` is every post as CSV, `c.StreamDownload`'s (`export`),
  with `cell` putting a quote before one that would run as a formula.
  A post made, changed or deleted is an event on the posts channel of a
  `broadcast.Hub` in memory (`changed`), published `inertia.ToOthers`,
  which `/posts/events` sends on (`events`), and which the archive's page
  of posts and the list's stats follow as live props (`postEvents`). The
  archive is searched by `QUERY` (`posts.search`, `SearchInput`, its
  titles by `titled`), the same handler as its GET, whose pager, with
  `go`, asks for a page in the body by `router.reload({ data })`.
  `resources/js/tug` is written by tug gen and committed (CI checks it's
  current); its flash key, `Success`, is declared with `tug.Flash`.
- `site/`: the website, a module of its own, for goldmark and chroma,
  which tug has no need of, and tug's own package `lang`, from the
  checkout (`replace ../`), for the site's words;
  `.github/workflows/site.yml` builds it on a change to the guide or to
  `lang/`, and publishes it on GitHub Pages from main. It's in English, at
  the root, and in each of `siteLanguages`' others, under its tag in lower
  case (`Path`, as `zh-cn/`). `languages.go`: a `language` says the site's
  words from `lang/<tag>.json`, under the English, as an app's are (`t`,
  and `tHTML` for a text with markup, the values that fill it escaped),
  writes numbers its way (`thousands`, `decimal`: Vietnamese's and
  Spanish's 60.000 and 19,9), and has the guide's pages translated into it
  in `docs/<tag>/`, each in its English's place, and the English where
  there's none (`pages`, `translated`). `build.go`: `load` reads
  `docs/*.md`, with each page's git blob ID (`blobID`), the README's
  latest release, and each language's translations (`loadTranslations`),
  each starting with the comment that names the English it was made from,
  by its file and its blob's ID (`translatedFrom`, `fromComment`), and
  `Behind` once that English has changed; `check` finds a link to a page
  or a heading that isn't there, a page the index doesn't list, a
  translation that doesn't say its English, a link of a translation's to
  a page by its name that isn't translated, or to one that is as the
  English, `../forms.md` (`linkProblems`: a translation's links lead where
  they do on GitHub), and a translated index whose parts aren't the
  English's, in its order, and notes a translation that's behind, with
  the `git diff` of what changed; once the site is written,
  `wordProblems` finds a text a language's file has no words for, of what
  the site said in it (`said`: as it wrote it, and each literal a template
  hands `t` or `tHTML`, `templateTexts`, as a note that shows only once a
  translation is behind), and notes the words a file has that the site
  doesn't say. `-check` fails on problems, not notes. `write` puts each
  language's pages under its path: each page at `docs/<name>/`, the index
  at `docs/`, the home page, and `search.json` (each page's sections, the
  roadmap's cut short, so search finds the guide first, and its paths
  under the language's), and once `404.html`, English, as GitHub Pages
  has one, whose menu leads to each language's home, and, with `-url`, the
  sitemap, each language's home and its translations, in a directory it
  empties only when it wrote it (`marker`). `place` gives a page its link
  in each language, for the menu of languages, where it's edited on
  GitHub, or for a page that isn't translated, GitHub's page for a new
  file of its translation, started with its comment, and, with `-url`,
  its canonical address, the English's for a page that isn't translated,
  and its `hreflang` alternates, the languages it's translated into. A
  page that isn't translated is the English, `lang="en"`, with a note
  that says so (`Fallback`), and one whose English has changed says it
  may be out of date. `markdown.go`: `convert` gives a heading the ID
  GitHub gives it (`githubSlug`, `uniqueSlug`), so the guide's links to
  headings work on both, and makes a link to a page of `docs/` a relative
  one (`relative`), to the page in the language it's shown in, so the
  English is one page in every language, but for its links to a heading
  of a page the language has translated, whose heading IDs are in its own
  words, which go to the English page (`english`, for which `showEnglish`,
  in build.go, makes the English again in that language), and to a file
  of the checkout's GitHub's (`rewrite`); the index's numbered list is
  the guide's parts (`partsOf`), the sidebar's and the cards'; a
  heading's link and a code block's button say their words in the page's
  language (`blocks`).
  `highlight.go`: code as chroma's tokens, in a few classes
  (`tokenClass`). `templates/`, `assets/` (`site.css`, its colors tokens,
  light and dark, and the system's fonts for Chinese and Japanese, and a
  taller line for big headings in them and Vietnamese; `site.js`, the menu
  of languages, search, the drawer, copying, and the heading the reader
  is at, which says its words, `t('...')`, in those the page hands it, as
  JSON, `scriptTexts`) and `snippets/`, the home page's code, are read
  from the directory it runs in. `bench.go`: `readBenchResults` reads
  `bench/results.json` for the home page's How fast, tug's own numbers
  and no other framework's, said in each language (`benchOf`): its
  visits a second and its
  memory under load in the headline, and a `stat` each of its visits and
  first visits a second, its memory, startup and size, and what its App
  adds to a request over ServeMux (`addedToRequest`); with no results,
  the page has no section of them. The home page's Why Go, before them,
  says Go's strengths, with no table. `benchmarks` is a page the
  index needn't list as a part, as the roadmap is.
- `bench/`: tug measured, a module of its own; nothing in it, nor in the
  docs, the README or the site, compares tug with another framework, and
  what tug adds is measured over ServeMux, Go's own. `page/`: the page the
  app serves, `page.json`'s post and comments as `Posts/Show` (`For`, the
  props with the route's ID). `routers_test.go`: one route through
  ServeMux and through tug's App, as `New` makes it (`routers`, `serve`,
  with `discard`, a writer that keeps nothing); `inertia_test.go`: the
  page through tug's App and its `inertia` package on ServeMux
  (`adapters`), a visit and a first visit, read back by `pageOf`.
  `cost_test.go`: what a request allocates, held to `cost.json`
  (`TestWhatARequestCosts`, `costCases` over the benchmarks' own routers,
  adapters and requests, through `testing.Benchmark`; `moved`, a count
  that isn't the file's, or bytes past a fiftieth of it; `platform`, the
  `GOOS/GOARCH` and the Go's minor a count is kept under, which the test
  skips for when the file has none, having logged what it measured, so
  CI's own are added from its log, though in CI (`inCI`) that's a
  failure; `-update` writes them), with
  `cost_guard_test.go`, its own tests; `//go:build !race` on both, as the
  detector allocates of its own, which is why CI's bench job runs
  `go test -run Cost` without the flag beside its race run.
  `main.go`: the commands, `setup`, `check`, `go`, `http`, `footprint` and
  `docs`, each run's results in place of the last's. `gobench.go`:
  `runGo`, `go test -bench` `-count` times, its lines read
  (`parseBenchLine`, a name's underscores spaces again) and each one's
  `median`. `apps.go`: `apps`, tug's alone, in `apps/tug`, with its
  `setup.sh`, `start.sh`, given `PORT`, and `versions.sh`; a `server` is
  one started in a process group of its own, and `requests` checks its
  page, props and all, by `page.For`, in its script element
  (`pageScript`), and makes the requests the load sends, a first visit's
  with no cookies, and a visit's with the version and the cookies the
  first visit set. `load.go`: `load`, `conns` connections kept alive, each
  a `worker` sending its next request as its answer comes, a warmup, then
  counting; `readResponse` reads an answer no further than its length or
  its chunks say; `histogram` keeps the times in buckets a 64th of a power
  of two wide. `footprint.go`: `footprint`, the app's size (`size`, the
  files of its `Deployed` paths), its `startup`, from starting it to its
  first answer, asked for every 5 ms, the median of cold starts, and its
  memory around a load, of its `processes`, those in its group
  (`memoryOf`: `footprint`'s total on macOS, Activity Monitor's memory,
  and the PSS on Linux). `results.go`: `results.json` (`goResults`,
  `httpResults`, the round with the median requests a second of each
  page, `footprintResults`), `thisMachine`, and the tables, which
  `writeDocs` puts between a doc's `<!-- bench:name -->` and
  `<!-- /bench:name -->` (`replaceRegion`), in `docs/benchmarks.md` and
  the README. `apps/tug` is an app as `tug new` makes one, its sessions
  and middleware, without a frontend.

tug logs through `slog.Default()` and never sets it; that's the app's call.

## Conventions

- **Comments say why**, and name the thing that went wrong when there was
  one. Test names are sentences about behaviour.
- **Error text is for the person who gets it**: "age must be a whole
  number", "post not found". No Go types, and no raw errors from deep down;
  details that aren't theirs go to the log.
- **From v1.0, a break waits for v2**, which is
  `github.com/cuonggt/tug/v2`: within v1, what Upgrading's Versions
  promises only grows. A name that's to go is marked `// Deprecated:`,
  with what to use instead, and stays; CI's api job, gorelease asked of
  the next minor, fails a push that breaks.
- **A starter's released migration never changes.** A later change to
  one of its tables is a migration of its own, which `tug upgrade` adds
  to an app as it is. `cmd/tug/migrations.sha256` has each one a release
  has shipped, as `shasum -a 256` writes it, which
  `TestAReleasedMigrationIsNeverChanged` holds them to, and a new one is
  a line added to it.
- **A panic is a mistake in the app's own code**, where it's made: a
  route's pattern, a `Config` that `tug.New` can't take, a flash key of two
  types. What the environment gets wrong, a key, a manifest, a server
  that's down, is an error, as `inertia.New`, `session.New` and `vite.New`
  return.
- **An interface an app implements doesn't grow.** From v1.0, a store an
  app writes, `auth.ThrottleStore`, `broadcast.Store` and `PresenceStore`,
  `cache.Store`, `migrate.Store`, `queue.Store`, `session.Keeper` or
  `storage.Disk`, gains no method, as that breaks every app's own: what
  tug needs of one later is an interface of its own beside it, which tug
  looks for as it needs it, as queue's extras are, and storage's
  `Uploader` and `Stater`. A method of one that may have to fetch
  something takes a context.
- **tug stays on the standard library.** A dependency needs a reason; the
  ones so far are go-playground/validator, behind package `validate`,
  which is also why Go 1.26 is the minimum, golang.org/x/crypto, for
  argon2id, and in package `letsencrypt`, autocert, with
  golang.org/x/net's idna, which package tug doesn't import. The starters' apps can have their own, as the auth starter's
  database drivers and its npm packages (Tailwind, shadcn/ui's Radix,
  lucide, sonner, qrcode.react) are.
- **The decisions in `docs/roadmap.md` are settled.** Ask before reopening
  one.
- **Each package an app imports has examples**, pkg.go.dev's, in its
  `example_test.go`, an external test package, of its ways in, with an
  `// Output:` that `go test` holds them to, but those that need the
  network, Node or a `*testing.T`, which are compiled alone; what they
  print never changes from run to run. `TestEachPackageHasAnExample`, in
  `packages_test.go`, fails for a package outside `internal/`, `cmd/`
  and `examples/` without one.
- **A request's allocations are watched.** `bench/cost.json` has what
  each of the benchmarks' cases allocates, by the platform and the Go it
  was measured on, and `bench/cost_test.go` holds them: counts exactly,
  bytes within a fiftieth, times not at all. A change that costs a
  request an allocation fails CI's bench job until `go test -run Cost
  -update ./...` writes the new count, so the cost is a line of its diff.
  The file is `//go:build !race`, as `-race` allocates of its own, and a
  platform the file hasn't skips on a developer's machine but fails in
  CI, so the guard can't quietly stop guarding.
- **Commit subjects are one line**, imperative.
