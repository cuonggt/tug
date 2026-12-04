# Roadmap

tug is built in milestones, each ending in something that runs. It targets
the Inertia.js v3 protocol (v3.0.0, March 2026, and what its client added
to 3.11.0, November 2026), written against
[the spec](https://inertiajs.com/the-protocol).

|     | Milestone                  | Status |
|-----|----------------------------|--------|
| M1  | HTTP core                  | done   |
| M2  | Inertia core + Vite        | done   |
| M3  | Forms and validation       | done   |
| M4  | The full v3 protocol       | done   |
| M5  | CLI                        | done   |
| M6  | v0.1.0                     | done   |
| M7  | The auth starter, whole    | done   |
| M8  | Background jobs            | done   |
| M9  | Scheduled jobs             | done   |
| M10 | Server-side rendering      | done   |
| M11 | Testing                    | done   |
| M12 | Time zones and unique jobs | done   |
| M13 | Passkeys                   | done   |
| M14 | Vue and Svelte starters    | done   |
| M15 | The queue, whole           | done   |
| M16 | Files                      | done   |
| M17 | Postgres and MySQL         | done   |
| M18 | Throttles across instances | done   |
| M19 | Proxies and signed links   | done   |
| M20 | Languages                  | done   |
| M21 | Pagination                 | done   |
| M22 | Commands                   | done   |
| M23 | Cache and locks            | done   |
| M24 | Mail, whole                | done   |
| M25 | Downloads and streams      | done   |
| M26 | Encryption                 | done   |
| M27 | API tokens                 | done   |
| M28 | Broadcasting               | done   |
| M29 | The queue, further         | done   |
| M30 | Authorization              | done   |
| M31 | Notifications              | done   |
| M32 | Security headers           | done   |
| M33 | Migrations                 | done   |
| M34 | Hooks for metrics          | done   |
| M35 | Inertia DevTools           | done   |
| M36 | Compressed assets          | done   |
| M37 | Typed forms                | done   |
| M38 | Typed flash                | done   |
| M39 | Request IDs in jobs        | done   |
| M40 | Debug error page           | done   |
| M41 | Route list                 | done   |
| M42 | Inertia 3.8                | done   |
| M43 | Development mailbox        | done   |
| M44 | Browser sessions           | done   |
| M45 | Built-in HTTPS             | done   |
| M46 | Passkey-only accounts      | done   |
| M47 | Security headers, further  | done   |
| M48 | Coding agents              | done   |
| M49 | Sessions kept server-side  | done   |
| M50 | A page's own language      | done   |
| M51 | A page's own words         | done   |
| M52 | The auth starter's words   | done   |
| M53 | The mail's language        | done   |
| M54 | Dates and numbers          | done   |
| M55 | A language's direction     | done   |
| M56 | Presence on a channel      | done   |
| M57 | What the client keeps      | done   |
| M58 | Uploads from the browser   | done   |
| M59 | Listing, copying, moving   | done   |
| M60 | Upgrading an app           | done   |
| M61 | The API, settled           | done   |
| M62 | v1.0.0                     | done   |
| M63 | One machine, whole         | done   |
| M64 | Inertia 3.11               | done   |
| M65 | S3 on the platform's keys  | done   |
| M66 | Translations, checked      | done   |
| M67 | Accounts, guarded          | done   |
| M68 | What an agent can see      | done   |
| M69 | Flash, kept and forgotten  | done   |
| M70 | A plain app's database     | done   |
| M71 | Sessions written on change | done   |
| M72 | Examples on pkg.go.dev     | done   |
| M73 | An app's own data          | done   |
| M74 | Accessibility, checked     | done   |
| M75 | Routing, in four languages | done   |
| M76 | Pages, in four languages   | done   |
| M77 | The benchmarks, again      | done   |
| M78 | A request's cost, watched  | done   |
| M79 | Social login               | done   |
| M80 | SSR, in four languages     | done   |
| M81 | Chains and batches         | done   |

M1 to M3 is the minimum usable version: a create, edit and delete app, end
to end.

## Why tug

[gonertia](https://github.com/romsar/gonertia) already implements much of
the protocol on net/http. What Go lacks is a Laravel-style framework built
around Inertia:

- **Types from Go to TypeScript:** prop structs become TypeScript types, and
  named routes a typed `route()` helper.
- **Already wired up:** sessions, flash messages, validation errors,
  Precognition, CSRF and auth all work with Inertia without setup.
- **One command, one binary:** `tug dev` runs Go and Vite together, and
  `tug build` embeds the frontend in the binary.
- **Plain Go underneath:** net/http, standard middleware, the standard
  library.

## M1 · HTTP core — done

The App (config from the environment, slog, graceful shutdown); a Router on
ServeMux (groups, middleware, named routes, URL building); Ctx (binding,
responses); one ErrorHandler for errors, panics, 404s and 405s; and the
RequestID, Logger, Recover and CSRF middleware. tug adds about 75 ns and one
allocation to a request over ServeMux alone, as
[the benchmarks](benchmarks.md#what-tug-adds-to-a-request) measure it.

## M2 · Inertia core + Vite — done

- Package `inertia`, usable with any router: `Render`, `Middleware`,
  `Location`. A first visit gets HTML with the page object in
  `<script data-page="app" type="application/json">`; a visit from the
  client gets it as JSON. `Vary: X-Inertia` goes on every response.
- A GET from another build gets a 409 with `X-Inertia-Location` and
  `X-Inertia-Version`, before the handler runs.
- Partial reloads, shared props (`Share`, `ShareFunc`, and `WithProps` for
  middleware, listed in `sharedProps`), and `Lazy`, `Optional`, `Always`
  and `Defer` props. The props that go out in one response are worked out
  concurrently, and a panic in one becomes an error.
- A 302 after PUT, PATCH or DELETE becomes a 303; `encryptHistory` and
  `clearHistory`, sent only when true.
- Nil slices and maps, at any depth, go out as `[]` and `{}`.
- Package `vite`: tags from the dev server (with the React refresh preamble)
  while `public/hot` exists, and from the manifest otherwise; the version is
  a hash of the manifest; `ServeHTTP` serves the build.
- `tug.Page[P]`, `Ctx.Inertia`, `Ctx.Location`; `Config.Inertia` puts the
  middleware around every route.
- `examples/inertia`: React pages, a deferred prop, a partial reload, a
  DELETE link, and Playwright tests in Chrome, which CI runs.

Choices made on the way:

- `X-Inertia-Location` is relative, where the spec's example is absolute:
  behind a proxy that ends TLS, an absolute URL would have to guess the
  scheme.
- The dev server announces itself in a file, as laravel-vite-plugin does,
  so `npm run dev` switches the Go server to it without a restart. The
  example's `vite.config.ts` has the ten-line plugin that writes it.
- The example keeps Laravel's layout: the build in `public/build`, served
  under `/build/`, and embedded with the rest of `public/`.
- The root template loads the page's own component chunk with the app's, so
  a first visit doesn't wait for one before fetching the other.
- The example resolves pages with `import.meta.glob` rather than
  `@inertiajs/vite`, which adds little without SSR. SSR will bring it in:
  its dev server answers at `/__inertia_ssr`.

## M3 · Forms and validation — done

- Package `session`: the session in a cookie, AES-256-GCM with a key derived
  (HKDF) from `APP_KEY`, which can be rotated with `APP_PREVIOUS_KEYS`, as
  Laravel names them. Flash data lasts one request (`Flash`, `Flashed`,
  `Reflash`, `Unflash`), and the cookie's expiry slides with each response.
- Package `validate`: go-playground/validator's tags, fields named by their
  json tags and dotted paths (`lines.1.quantity`), and messages in the
  style of the bind errors: "title must be at most 80 characters".
- `Ctx.BindValid` and `Ctx.Validate`, with checks of the handler's own, such
  as a title that's taken. A value that doesn't parse is a field error.
- A form that doesn't validate goes back to its Referer (on this site) with
  the errors flashed, under the error bag the client names; an API client
  gets a 422 with `message` and `errors`.
- Precognition requests are answered inside BindValid, 204 or 422, for the
  fields named in `Precognition-Validate-Only`, and the handler stops there.
- `Ctx.Flash` reaches the next page shown, in this request or after a
  redirect, and only that one; a 409 for another build keeps it for the
  reload. `Ctx.ClearHistory` survives a redirect the same way.
- The example creates, edits and deletes posts with Inertia's `<Form>`,
  checking each field as it's left, and shows a flash message after each.

Changed on the way:

- The Go minimum is 1.26, not 1.25. go-playground/validator and every
  current golang.org/x module require it, and x/crypto is one to keep up
  to date. It's also what Go supports, with 1.27.
- Dropped: sending the CSRF 403 through the ErrorHandler. With token-free
  CSRF, a real user never meets it: there's no token to expire, as there is
  behind Laravel's 419. Only a cross-site forgery does, and plain text is
  enough for that.
- Bind keeps a JSON body it has read, so a handler can bind twice, and binds
  every field it can after one that doesn't parse, so the checks after it
  see the rest.

## M4 · The full v3 protocol — done

Written against the spec and against inertia-laravel 3.3.4's
`PropsResolver`, the reference for what the spec leaves open, and checked
with Inertia's client in the example's browser tests.

- Props nest: prop types work inside maps, and inside structs that declare
  them, at any depth, with metadata under their dotted paths
  (`stats.visits`). A partial reload's paths reach inside, both ways:
  asking for `user.name` looks into `user`.
- `Merge(v, ...)` and `Lazy(fn).Merge(...)`, with `Prepend`, `DeepMerge`,
  `MatchOn`, `AppendAt` and `PrependAt`; `Defer(fn).Merge()`. A prop in
  `X-Inertia-Reset` goes out without a label, so the client replaces it.
- `Once(fn, As(key), Until(t), Fresh(when))`, and `.Once()` on Defer,
  Optional and Merge props: left out for a client whose
  `X-Inertia-Except-Once-Props` names it, but always sent to a partial
  reload that asks.
- `Scroll(fn)` for `<InfiniteScroll>`: `{"data": items}`, with
  `scrollProps`, and merged at `data`, appended or prepended as
  `X-Inertia-Infinite-Scroll-Merge-Intent` says; `PageNumbers` for numbered
  pages; `.Defer()` and `.MatchOn()`.
- `Defer(fn).Rescue()`: a failure, or a panic, leaves the prop out, names
  it in `rescuedProps`, and is logged.
- A redirect to a `#fragment` becomes a 409 with `X-Inertia-Redirect`,
  except for a prefetch; `Ctx.PreserveFragment` for the page after a
  redirect.
- `Config.ErrorPage`: errors are shown as an Inertia page with their own
  status, props `status` and `message`, to browsers and Inertia's client;
  API clients still get JSON, and Debug still shows a 500's details.
- `inertia.RenderStatus`, for pages with a status other than 200.
- The example's list scrolls, ten posts at a time, and it has an error page.

Choices made on the way:

- A plain struct in props is data: it goes out as encoding/json writes it,
  and a partial reload asking for a path inside it gets all of it. The
  client deep-merges the result, so it ends up the same, and custom
  MarshalJSON methods keep working.
- Laravel's top-level dot keys (`'user.name' => ...`) aren't copied: in Go
  a nested map or struct says the same thing.
- The prop options are functions (`Merge(v, MatchOn("id"))`,
  `.Once(Until(t))`) rather than chained methods, so each prop type gets
  the options that apply to it without the same method copied onto every
  type.
- Flash data carries on through a chain of redirects, as Laravel's adapter
  does: a page that only redirects shows nothing.

## M5 · CLI — done

- `tug gen` writes `resources/js/tug/pages.ts`, the props of every page that
  `tug.Page` declares, the shared props and a `PageProps<'Component'>`
  helper, and `routes.ts`, the named routes with a typed `route()`. A
  route name that isn't there, or a missing `{id}`, doesn't type-check.
- `tug new` makes an app from the starter in `cmd/tug/starter`: a page with
  a form that checks itself, an error page, tests, a Dockerfile for a
  distroless image, and a `.env` with a fresh APP_KEY. It installs the Go
  and npm packages and writes the types.
- `tug dev` reads `.env` and runs Vite and the app. On a change to Go,
  go.mod or a template it rebuilds, writes the types again, restarts the
  app and reloads the browser. It keeps the last good build running while
  a build fails, and takes the next free port when 8080 is taken.
- `tug build` writes the types, type-checks and builds the frontend, and
  builds one static, stripped binary with it inside.
- `examples/inertia` uses the written types and `route()`, and CI fails when
  they're out of date with the Go.

Measured on a Mac with warm caches: `tug new blog` takes 4 to 8 seconds,
`tug dev` serves in under a second after, and a rebuild after a change
takes under a second. The binary of the starter is 9.6 MB.

Choices made on the way:

- tug gen learns the app by running it, as Laravel's route tools boot the
  app, rather than by reading its source: route groups and prefixes only
  exist at run time. `tug.Page` is now a function that records each page
  and its props type, with the same call as before; `App.Run`, started
  with TUG_GEN set to a file, writes the TypeScript there instead of
  serving. Whatever main does before Run, it does for tug gen too.
- The TypeScript is written from reflection on the Go types, as
  encoding/json writes them: json tags, omitempty, embedded structs,
  pointers as `| null`, `time.Time` as a string, and the prop types as what
  they hold, deferred and optional ones as `?`.
- Props shared per request (ShareFunc) have no type tug can see: an app
  adds them to `SharedProps` in a file of its own.
- tug dev polls for changes rather than depending on fsnotify, and tells
  Vite to reload the browser through a file its plugin watches, which is
  ten lines in the app's vite.config.ts.
- The starter's templates use `[[ ]]`, so the `{{ }}` of the app's own
  html/template, and of JSX, stay as they are.
- A tug built from a checkout (its version is `(devel)` or a
  pseudo-version) makes apps that build against that checkout, with a
  `replace`; a release makes apps that require the release.

## M6 · v0.1.0 — done

- `tug new -auth` makes an app with accounts: register, log in, log out,
  a forgotten password reset by a mailed link, and a dashboard for users
  only. Every page gets `auth.user`. The users are in SQLite, through
  `database/sql`, and the handlers are the app's own code, in `auth.go`.
- Package `auth` has the parts of that where a slip is a security hole:
  `HashPassword` and `CheckPassword` (argon2id), `Login`, `Logout`,
  `UserID` and `Current` (who a session is logged in as, tied to the
  password), `Resets` (reset tokens), `Throttle` (tries at logging in), and
  `SetIntended`/`Intended` (back to the page after logging in).
- Package `mail` sends mail through SMTP, or writes it out in development,
  from the same variables Laravel's are.
- The guide, in [docs/](README.md): getting started, the CLI, routing,
  pages, forms, auth, TypeScript and deployment.
- A tug installed with `go install ...@version` makes apps that require
  that version, pseudo-versions included: the module's checksum says it
  came from the proxy.
- Fixed on the way, as the guide was checked against the code: `validate`
  names the fields of an anonymous input struct, `var in struct{...}`, as
  it does a named one's, where it had lost a nested field's first segment
  and panicked on `eqfield`; tug gen types a `[N]byte` as the numbers
  encoding/json writes; the starters' images listen on a platform's `PORT`,
  which their `ADDR` had hidden; and `tug new` takes its flags after the
  directory as well as before it.

Choices made on the way:

- Passwords are hashed with argon2id at OWASP's settings (19 MiB, two
  passes, about 30 ms), in the PHC string format that PHP's and other
  libraries' hashes are in, so users can move over from them. Hashes run
  one per CPU at most, which caps the memory a burst of logins takes.
- A login keeps the user's ID in the session and a fingerprint of their
  password hash, as Laravel's `AuthenticateSession` keeps the hash itself:
  a new password logs out every session made with the old one, which is
  the one way to end a login held in someone else's copy of a cookie.
- Reset tokens are signed rather than stored, as Django's are: made with
  the app's key for a user's password hash, so they work once, and expire
  after an hour. No table, and nothing to clean up.
- The reset form says the same thing whether the email has an account or
  not, and sends the mail without the request waiting for it, so neither
  the answer nor its timing tells who has one. A wrong login is checked
  against no hash at all when there's no user, which takes as long.
- Reset links are made from `APP_URL`, which the auth starter needs outside
  development: a link made from the request's `Host` could point to any
  site the request names.
- `Throttle.Try` checks and counts in one step, and the login counts a try
  before it checks the password: tries sent at the same moment can't all
  get in under the limit while each waits 30 ms for its hash.
- The auth starter encrypts the history the browser keeps for Back, and
  logging out clears it, so the next person at the browser can't go Back
  to the last one's dashboard. Where the browser can't encrypt, over plain
  HTTP other than localhost, Inertia's client keeps the history as it is.
- A route for users is a handler that takes the user, wrapped in
  `usersOnly`, rather than middleware: a handler that needs a user doesn't
  compile unwrapped, and the user needs no trip through the context. The
  auth prop is shared with `ShareFunc` so that error pages have it too, and
  with `Share("auth", Auth{})` besides, which is a guest's value and how
  tug gen learns its type.
- The starter's SQLite is modernc.org/sqlite, which is pure Go, so `tug
  build` still makes a static binary.
- tug new's two starters are one laid over the other: `starter-auth`'s
  files replace the plain starter's of the same name, and add the rest.

After v0.1: SSR through a Node or Bun process beside the binary, Vue and
Svelte starters, and passkeys. Background jobs are M8, and SSR, through
Node beside the binary, M10.

## M7 · The auth starter, whole — done

Enough of what an app with accounts needs to ship one, learnt from
Laravel's React starter kit, as it was in September 2026, but for passkeys.
Released as v0.2.0.

- Email verification: a link mailed at registering and at each new email,
  signed with `auth.Verifications` for the user and the email, and good
  for a day. `verified` keeps the dashboard and the security settings from
  users who haven't followed it, and a page asks them to, with "send
  another" once a minute.
- "Remember me": `session.Session.SetLifetime`, a lifetime of the
  session's own in place of the `Store`'s. A remembered login lasts a
  month without a visit.
- Asking for the password again: `auth.SetPasswordConfirmed` and
  `PasswordConfirmed`, and `passwordConfirmed`, which sends a user who last
  typed it over three hours ago to a page that asks, and back.
- Two-factor logins: `auth.TwoFactor` makes secrets and their `otpauth://`
  URLs, checks TOTP codes (RFC 6238) that work once, and seals secrets and
  recovery codes with a key derived from the app's; `StartTwoFactor` and
  `TwoFactorPending` hold a login back until the code comes. The security
  settings turn it on with a QR code and a code from the app, show the
  recovery codes, make new ones, and turn it off.
- Settings: the profile, with a new email verified again; the password,
  which ends every other login; deleting the account; and light, dark or
  the system's appearance.
- The frontend: Tailwind and shadcn/ui, lucide's icons, and sonner's
  toasts for flash messages; an app layout with a user menu, a card for the
  pages of `Auth/`, and the settings' own, picked by page name with
  Inertia v3's `layout` option and given titles with static layout props.
- The database changes with the app: migrations, run in order at start
  and counted in SQLite's `user_version`. `GET /up` answers health checks.
  Mail goes as text and HTML, and `main` waits for the mail still on its
  way as the app stops. An `https://` `APP_URL` makes the cookie secure.
- `Ctx.RedirectBack`, to the page a form was sent from. `auth.SetIntended`
  keeps, for a form sent while logged out or unconfirmed, the page it was
  on, by its `Referer`, where it kept nothing.
- `tug new -auth` leaves out the plain starter's files the auth starter has
  no use for: its `Layout.tsx`.

Choices made on the way:

- Tailwind and shadcn/ui are the auth starter's alone: the plain starter
  keeps its hand-written CSS and three npm packages. The shadcn components
  are the registry's, with `cn` pointed at `@/lib/utils` and no
  `"use client"`, as its CLI writes them with `components.json`'s
  `rsc: false`, so `npx shadcn add` fits them.
- Passkeys are left for later: WebAuthn is a lot of code where a slip is a
  security hole, CBOR, COSE keys and attestation, or a large dependency.
- "Remember me" is a longer-lived session, not a second cookie as
  Laravel's is: the whole session is in its cookie anyway, and a new
  password ends it as it ends any login.
- A verification link works without a login, in any browser: its token
  shows the email reaches the user, which is all verifying is. A password
  reset verifies the email too, for the same reason.
- The profile asks for the password again as well as the security
  settings, where Laravel's asks for the security settings alone: a new
  email decides who can reset the password. Logging in counts as typing
  it, so it rarely asks.
- A secret is kept in the session until a code from the app confirms it,
  so the database never has one that doesn't work. Secrets and recovery
  codes are sealed rather than hashed, so the codes can be shown again,
  behind the password, as Laravel and GitHub show them. As the app starts
  with more than one key, it seals them all again with the first: a
  rotated `APP_KEY` can go without taking anyone's second factor.
- A code works once: the time step of the last one that worked is stored,
  and the update only stores a later one, so of two logins with one code
  at once, one gets in. A password reset for a user with two-factor logins
  on goes on to the code: the mail is one factor.
- The appearance is the browser's, in `localStorage`, applied by a script
  in the root template before the page paints. Laravel keeps a cookie too,
  so its server renders the right one; with tug's SSR, which came in M10,
  the server renders the system's, and the page settles on the choice as
  it hydrates.
- The toasts listen for Inertia's `flash` event from the start of
  `app.tsx`, not in a component's effect, which would miss the flash of a
  page's first load, as after a link in mail.
- Inertia's `<Form>` sends a form as JSON with every value a string, `"on"`
  from a checkbox and `"42"` from a number input, which `encoding/json`
  won't put in a bool or a number. `Bind` reads such a string as it reads a
  form's value, times from date inputs too, and `""` leaves the field
  alone. It does so only for a body that fails to decode as it is, and
  finds fields by `encoding/json`'s own rules, so a JSON API's `true` and
  `42` bind as they always have, with no second reading.
- The migrations are the starter's own code, a list of SQL steps, as no
  ORM is in the core.

## M8 · Background jobs — done

Work a request starts and doesn't wait for, kept until it has run, and run
again when it fails: the auth starter's mail first, which a mail server
that was down, or a restart, used to lose. Released as v0.3.0.

- Package `queue`. `Handle` gives a queue the handler for a kind of job,
  by name, and returns a `Kind[T]`, whose `Push` and `PushAt` keep the
  value as JSON. `Run` runs jobs `Workers` at a time, woken by a push
  through the queue, or else by its `Poll`. A job that fails runs again
  after attempt⁴ seconds, 10 times over about four hours, and is then kept
  as failed, with its error; `Permanent` fails one at once, and a panic is
  a failed attempt. `Drain` runs what's due, for tests.
- `Store`: push, claim, done, retry and fail. A claim holds a job for the
  longest `Timeout` and a minute, and a late claim can't change a job a
  later one has taken. `queuetest.TestStore` checks that a Store keeps
  these promises, and `queuetest.Memory` is one in memory, for tests.
- `App.Go`: work beside the server, started with it, told to stop as it
  shuts down, and waited for. An error from it shuts the app down.
- The auth starter keeps its jobs in SQLite, in a `jobs` table its
  migrations make, and sends its mail by jobs. `QUEUE_WORKERS` is how many
  run at once, and 0 runs none. The forgotten-password form takes five
  asks a minute from an address.

Choices made on the way:

- The queue has no SQL: `Store` is an interface, and the auth starter's
  `jobs.go` is the SQLite one, as its users are its own code. tug has no
  database code anywhere; the starter counts its migrations in
  `user_version`, beside which a table of tug's would need migrations of
  its own; and SQL tested in tug would put a driver in its go.mod. What a
  slip in a Store costs, a job run twice or lost, `queuetest.TestStore`
  tests, so the starter's SQLite and anyone's Postgres run the same tests.
- A job runs at least once, not exactly once: one whose worker was killed
  runs again once its hold is up, so a handler is safe to run twice.
  Exactly once would need the job and what it does in one transaction,
  which a mail can't be in.
- The workers run in the app's binary, beside the server, as one binary is
  tug's point. With a database on a server of its own, instances share
  the work, and `QUEUE_WORKERS=0` keeps one out of it.
- The starter's mail jobs carry IDs, and make the mail, token and all, as
  they run: no reset or verification token waits in the database, and a
  mail sent late still has a fresh link.
- The forgotten-password form pushes a job whatever the email, and the job
  looks it up: pushed only for an account, the job would be a write only
  for an account, and how long the form took would say who has one.
- As the app stops, the jobs running get a grace period, then are
  canceled and put back, due at once, rather than left held until their
  hold runs out: a deploy doesn't hold them up for minutes.
- A queue with no handler for a kind runs it again later, rather than
  failing it: in a rolling deploy, an instance from before it may claim a
  kind that's new, and one from after runs it.
- The starter's claim reads before it writes, since SQLite has one writer,
  and an `UPDATE` that matches nothing still takes its lock.

## M9 · Scheduled jobs — done

Jobs that come round on their own, every night or every hour, and run
once however many instances of the app there are: the first of what M8
left out. Released as v0.4.0.

- `Kind.Schedule(s, v)` pushes a job of the kind, with `v`, at each time
  `s` names: `queue.Every(d)` at each multiple of `d`, and
  `queue.Cron(expr)` at the times of a cron expression, in UTC, parsed by
  tug: five fields, with ranges, lists, steps and names, and `@daily` and
  the like. An expression that isn't one, or that never comes round,
  panics as the app starts.
- `queue.ScheduleStore` is a Store that also keeps each schedule's run
  pushed last: `PushScheduled` pushes a run unless it, or a later one, is
  pushed already, and keeps the run and the job together.
  `queuetest.TestStore` checks it of a Store that is one, and `Memory` is.
- The auth starter keeps its schedules in a `schedules` table, and every
  night deletes the jobs that failed over a month ago, with `prune-jobs`.

Choices made on the way:

- A schedule's runs are pushed ahead, each as a job due at its time, once
  the one before it has come round. A run due while the app is down, as
  during a deploy, is already in the Store, so it runs as the app comes
  back: once, however many runs were missed. A new schedule waits for its
  next time, rather than running at once for one that has passed.
- Once across instances comes from the Store, not from electing one
  instance to run the schedules: every instance pushes each run, and the
  Store lets one push win, with an upsert that only moves a schedule
  forward, in a transaction with the job. There's no leader to lose and
  replace.
- `ScheduleStore` is an extra a Store may have, not a new method on
  `Store`: an app made with v0.3.0 has its own Store, in `jobs.go`, which
  still compiles, and `Schedule` panics as the app starts when the Store
  can't keep schedules.
- tug parses cron itself, as it stays on the standard library, and in
  UTC: time zones bring runs that a change of the clocks skips or
  repeats, which is for later.
- Unique jobs in general are left for later: a schedule's runs are unique
  by their schedule and time, which is all scheduling needs.

## M10 · Server-side rendering — done

A first visit's page rendered on the server, by Inertia's own SSR in Node,
which the app runs beside it: for search engines, link previews, and pages
that show before their scripts run. It's optional, as the decisions below
have it, and an app without it is as it was. Released as v0.5.0.

- `inertia.Config.SSR`, a `Renderer`, which a first visit asks for the
  page's head and body: the body where `{{ .Inertia }}` goes, and the head
  in `{{ .InertiaHead }}`. A page it doesn't render renders in the browser,
  and a failure is logged. `WithoutSSR` skips it for a request.
- Package `ssr`. `Gateway` renders through the Vite dev server's
  `/__inertia_ssr` while it runs, and otherwise through `SSR_URL`, or the
  Node that `Server` runs. `Server.Run`, for `App.Go`, runs the SSR build
  the binary embeds with Node, on a free port at 127.0.0.1, starts it again
  when it stops, and stops it with the app. `vite.Vite.DevServer` tells
  the gateway where the dev server is.
- `tug new -ssr`: `@inertiajs/vite`, `ssr.tsx`, a build of both bundles,
  the SSR build embedded, the wiring in `main.go`, and a Dockerfile on
  distroless Node. `tug dev` gives the app `TUG_DEV=1`, as Vite renders
  its pages then.
- Both starters make their app in `inertia.tsx`, which `app.tsx` and
  `ssr.tsx` call, and keep what needs a browser in `app.tsx`. The auth
  starter's dashboard formats its date the same on the server as in a
  browser, whose own language may differ.

Choices made on the way:

- The app runs Node itself, from the SSR build in its binary, which it
  writes to a directory of its own as it starts: `tug build` still makes
  one binary, and a deploy runs one command, with Node in the image.
  `SSR_URL` points at an SSR server run apart instead, as Laravel's
  `inertia:start-ssr` runs one.
- The SSR server is Inertia's own, and tug speaks its protocol, the page
  posted to `/render` and its head and body back, as inertia-laravel does.
  `ssr.tsx` starts it itself, where Laravel's kit has `@inertiajs/vite`
  wrap `app.tsx`: the plugin writes the port into the build, and the app
  picks a free one as it starts.
- A page that isn't rendered on the server renders in the browser, never
  as a 500: with no server there, without a word, and on a failure, with
  one in the log.
- The SSR build takes its packages with it, so none are installed where it
  runs; in development, Vite loads them from `node_modules`, as React's
  server build, which is CommonJS, needs.
- The SSR build has no source maps, which would be megabytes in every
  binary; errors in development map to the sources anyway.
- The build goes to `ssr/build`, beside a tracked `ssr/.gitkeep`, as
  `public/build` does, so `//go:embed all:ssr` compiles before a build.
- The root template has `{{ .InertiaHead }}` before its own `<title>`:
  browsers take the first, the page's, and a page without one has the
  app's.

## M11 · Testing — done

A test of an app's pages talks to it as Inertia's client does: visits with
`X-Inertia`, the session cookie kept from one to the next, and the page
object read back. The example and both starters each had a client of
their own for it, and dug props out of `map[string]any`, so every app
`tug new` made started with a copy to keep up. Package `tugtest` is that
client, in tug. Released as v0.6.0.

- `tugtest.New(t, app)` is a browser with the app open. `Get`, `Post`,
  `Put`, `Patch` and `Delete` are visits as Inertia's client makes them:
  with the version of the build it runs, the page it's on as the
  `Referer`, and the cookies the app has set. `FirstVisit` loads a page
  whole and reads the page object out of the HTML, and `Do` sends any
  other request.
- A `Response` has the page it shows, where it sends the client
  (`Location`), the validation errors it carries (`Errors`), and `Follow`,
  which follows its redirects as the browser does, the protocol's 409s
  included. It prints as the request and its answer: `POST /register: 303
  to /dashboard`.
- Props read into Go types: `tugtest.Props(r, Dashboard)` reads a page's
  props into the struct its `tug.Page` declares, and fails the test on
  another page; `tugtest.Prop[User](r, "auth.user")` reads one prop, by
  its path, and `tugtest.Flash` flash data.
- Partial reloads of the page the client is on, `Reload` with `Only`,
  `Except` and `Reset`; error bags; and Precognition, with `Validate`.
- `Client.Session` changes the client's session as a request would, to
  start a test logged in without the pages it takes.
- The example's tests, both starters' and the guide's use it, and
  [Testing](testing.md) is its page of the guide. The auth starter's 45
  tests are the same flows, on `tugtest`.

Choices made on the way:

- The client is a browser, not a mock of one: it sends the page it's on as
  the `Referer`, so a form that doesn't validate goes back to the page it
  was sent from, where the old clients sent the same `Referer` with every
  request. A test that wants another sets it with `tugtest.Header`.
- Redirects are followed only with `Follow`: where a response sends the
  client is as often what a test checks as the page after, as Laravel's
  tests don't follow them unless asked.
- A client that hasn't been shown a page takes the app's version from the
  409 its first visit gets, which the middleware already sent it in, and
  makes the visit again: a browser has the app open before its first
  visit, and a test shouldn't have to load the HTML to know the build.
- The fields of package inertia's prop types hold functions, which JSON
  can't bring back, so `Props` leaves them as they are, and `Prop` reads
  what went out for them. The prop types could have learnt to decode
  themselves, with a way to read the value back, but that's API on every
  app's props for the tests' sake alone.
- A test that asks the client for what isn't there, a prop the page
  doesn't have, or a redirect to follow from a response that isn't one,
  fails with `t.Fatalf`, and a message with the response: `GET /dashboard:
  302 to /verify-email, not the page Dashboard`. The test couldn't go on
  anyway, and the helpers would otherwise each return an error to check.
- The client keeps cookies by name, whatever their `Secure`, `Domain` or
  `Path`: it's one browser on one site, and the auth starter's session
  cookie is `Secure` for its `https://` `APP_URL` while its tests' requests
  are plain HTTP.
- It's package `tugtest`, not a part of package `inertia`: `Props` takes
  the `tug.PageOf` that has a page's props type, and `Session` takes
  package session's Store. Package tug's own tests keep a small client of
  their own, as they can't import a package that imports tug.

## M12 · Time zones and unique jobs — done

What M9 left for later: schedules on a time zone's clock, and jobs that
wait once however often they're pushed. Released as v0.7.0.

- `queue.CronIn(zone, expr)` is `Cron` on a zone's clock, the zone named
  as the IANA database names it, or `"Local"` for the server's own. Where
  the clock goes forward or back, it does as cron does: a fixed time, with
  no `*` in its minute or hour, runs as the clock goes forward over it,
  and the first time the clock shows it when it goes back; a time with
  `*` follows the clock, so every 15 minutes stays every 15 minutes. A
  zone that doesn't load panics as the app starts.
- `queue.Unique()` makes a kind's jobs unique by their value: while a job
  waits, a push of the same value does nothing, and the one that waits
  runs, at its own time. Once a worker has it, a push is pushed.
- `queue.UniqueStore` is a Store that keeps the keys: `PushUnique` pushes
  a job unless one of its kind and key waits, a claim lets the key go,
  and a unique kind's scheduled run is the job with its key that waits.
  `queuetest.TestStore` checks it of a Store that is one, and `Memory` is.
- The auth starter's `jobs` table keeps the key in a `unique_key` column,
  under a partial unique index, which the claim clears.

Choices made on the way:

- Where the clock changes, tug follows cron's own rule, Vixie cron's,
  which cronie keeps, rather than robfig/cron's, which Kubernetes'
  CronJobs use, and which skips a fixed time the clock skips: a nightly
  job shouldn't miss one night a year.
- Within one offset from UTC, a zone's clock runs as UTC's does, so
  `Next` searches each stretch of one offset in turn, with the offsets
  and the changes taken from the zone: Go's `time.Date` picks a side of a
  change without saying which. UTC keeps the search it had, so `Cron`'s
  times are what they were.
- `CronIn` takes a zone's name, not a `*time.Location`, so that a zone
  that doesn't load panics as the app starts, as an expression that isn't
  one does, and `"Local"` still names the server's. The `CRON_TZ=` some
  crons read inside the expression isn't read: one way to say it is
  enough.
- tug doesn't import `time/tzdata`, 450 KB in every binary: the starters'
  images have the zone database. An app whose instances run on different
  machines imports it, so that they all work out the same times.
- A job is unique while it waits, not until it's done: a push while it
  runs is kept, as the running job may have read what the push is about.
  Laravel's `ShouldBeUnique` holds until the job is done, and loses that
  push; tug's is its `ShouldBeUniqueUntilProcessing`.
- Jobs are the same when their values are: a job's key is its value's
  SHA-256, with no key to write, and `Unique` is one of `Handle`'s options.
  The first push wins, and keeps its time.
- A claim clears the job's key, so that "waits" is a column an index can
  see: "no claim holds it" depends on the time, which an index can't.
- `UniqueStore` is an extra a Store may have, as `ScheduleStore` is, and
  `Unique` panics as the app starts on a Store that isn't one: an app's
  own `jobs.go`, from v0.6.0, still compiles.
- Two runs of one value at once, and a push that moves a waiting job
  later, are left for later.

## M13 · Passkeys — done

Logging in with a passkey, which a phone, a laptop or a password manager
keeps, and unlocks with a PIN, a fingerprint or a face: what the auth
starter still lacked of Laravel's kit, left out of M7 as a lot of code
where a slip is a security hole. Released as v0.8.0.

- `auth.Passkeys`: WebAuthn, on the standard library. `StartRegistration`
  and `StartLogin` make the options of the browser's `navigator.credentials`,
  as JSON, and keep their challenge in the session; `FinishRegistration`
  and `FinishLogin` check the browser's answer: the challenge, answered
  once within five minutes, the site's origin and domain, the user there
  and the device unlocked, the signature, and a count that goes on. Keys
  are ES256, Ed25519 and RSA, as COSE keys, in CBOR, which a small, strict
  reader reads, fuzzed.
- `auth/passkeytest`, a passkey authenticator in software, for tests: real
  keys and real signatures, a `Clone` whose count goes back, and one that
  syncs, one the user doesn't unlock, and one on another origin.
- The auth starter: passkeys added, listed and removed on the security
  page; a login with one, from a button or the email field's autofill,
  with no email or password, which asks for no code from the phone; the
  password confirmed with one; and a mail when one is added. A `passkeys`
  table, and a random handle for each user.
- `tug dev` shows the app at `http://localhost`, where browsers make
  passkeys, as they don't for an IP address; it listens on 127.0.0.1 as it
  did.

Choices made on the way:

- A passkey stands for the password, not for a second factor after it:
  it's two factors on its own, the device and what unlocks it, and the
  options ask for it unlocked each time, so its login skips the code from
  the phone, and confirms the password too.
- WebAuthn is tug's own, on the standard library: `crypto/ecdsa`,
  `crypto/ed25519` and `crypto/rsa` check the signatures, and CBOR is read
  only as far as WebAuthn writes it, definite lengths and no tags or
  floats, rather than by a library that reads all of it. A general WebAuthn
  library would be the largest dependency tug has.
- Attestation isn't checked: the options ask for none, as most sites do,
  and an answer's attestation, whatever its format, is left alone. Which
  make of authenticator a user has is theirs to choose.
- A login's answer names its passkey, and the user by the handle kept with
  it: the login asks for no email, so nothing tells whether an email has
  an account. The handle is random, and never the user's ID or email, as
  the authenticator keeps it where anyone who has the device can read it.
- A passkey's count going back fails its login, as the passkey has been
  copied. A passkey that syncs counts nothing, and keeps 0, which is let
  be.
- The browser's side does its own base64url, rather than lean on the
  newest browsers' `PublicKeyCredential` JSON helpers.
- A new passkey sends a mail: it's a way into the account that lasts, and
  its owner should hear of one they didn't add.
- An account has ten passkeys at most: confirming with one allows only the
  user's own, whose IDs wait in the session, which has to fit in a cookie
  of about 4 KB.
- The site is `APP_URL`'s, or in development the request's, as the links
  in mail are, so passkeys made at `http://localhost:8080` work there.
- Tested end to end in Chrome, with its virtual authenticator standing in
  for a phone: adding a passkey, logging in with the autofill and with
  the button, and confirming with it.

## M14 · Vue and Svelte starters — done

The last of what v0.1 left for later, after SSR and passkeys: `tug new`
makes the same apps with Vue or Svelte in place of React, as Laravel's
starter kits come in all three. tug itself needed nothing for it: tug
gen's types extend `@inertiajs/core`, which Inertia's Vue and Svelte
adapters read as React's does; the React refresh preamble is a template
function an app calls or doesn't; the SSR gateway talks to Inertia's SSR
server, whichever framework it renders; tug dev watches only the Go and
the templates; and tug build runs whatever `npm run typecheck` is. The
work was in the starters. Released as v0.9.0.

- `tug new -vue` and `tug new -svelte`, with `-auth` and `-ssr` as they
  are: the plain app and the app with accounts, with pages rendered on the
  server or not. React stays the default, with no flag of its own, and
  `-vue` with `-svelte` is an error.
- Vue apps: Vue 3.5, pages as single-file components with
  `<script setup lang="ts">`, built by `@vitejs/plugin-vue` and checked by
  vue-tsc. The auth starter's components are shadcn-vue's, on Reka UI, with
  `@lucide/vue`'s icons, vue-sonner's toasts and qrcode.vue, as Laravel's
  Vue kit has them.
- Svelte apps: Svelte 5, with runes, built by
  `@sveltejs/vite-plugin-svelte` and checked by svelte-check. The auth
  starter's components are shadcn-svelte's, on Bits UI, with
  `@lucide/svelte`'s icons, svelte-sonner's toasts and `@svelte-put/qr`.
- The same app in each: the pages have the same names, props, labels and
  words, but for the frontend's own name and files where the landing page
  and the dashboard say them, so the Go is the same, and so are its
  tests. What isn't a component is written once: `lib/passkeys.ts`, the
  flash types in `types.ts`, the Tailwind theme in `app.css`, and the root
  template's script that picks light or dark before the page paints.
- Pages rendered on the server: an `ssr.ts` for each, on
  `@inertiajs/vue3/server` with Vue's `renderToString`, and on
  `@inertiajs/svelte/server` with Svelte's `render`. The bundle is still
  `ssr/build/ssr.mjs`, so `ssr.Server` and the Dockerfile are as they are.
- `cmd/tug/e2e`: one Playwright suite for the auth starter in every
  frontend, which makes an app of each with tug new and runs it as it's
  deployed, rendered on the server: registering and verifying the email
  by the mailed link, logging in and out, a forgotten password, two-factor
  logins with a code and a recovery code, passkeys from the email field's
  autofill and from the button, through Chrome's virtual authenticator,
  the settings, the appearance, and deleting the account. CI runs it.
- The guide: getting started and the CLI have the flags, TypeScript shows
  a page's props in Vue and Svelte, SSR no longer has them as not here
  yet, and Accounts has their frontends. Its other examples, and
  `examples/inertia`, stay React's, as the decisions put React first.

Choices made on the way:

- `tug new` lays up to four directories, each over the ones before, as it
  laid `starter-auth` over `starter`: `starter`, then the frontend's own,
  `react`, `vue` or `svelte`; with `-auth`, `starter-auth`, then
  `react-auth`, `vue-auth` or `svelte-auth`. React's files moved as they
  were, and its apps come out as they did, byte for byte. A file every
  frontend has, but for a line or two, takes a condition, as `-ssr`'s
  files do: `app.html` has the entry's extension, and `viteReactRefresh`
  for React alone, and `vite.config.ts` the frontend's plugin.
- The flags are `-vue` and `-svelte`, not `-frontend vue`: they read as
  `-auth` and `-ssr` do.
- The Vue and Svelte starters have TypeScript 6, where React's has 7,
  which is tsc rewritten in Go, and has no compiler API for other tools to
  call. vue-tsc and svelte-check are built on that API, and Vue's compiler
  reads a type imported from another file through it: with TypeScript 7,
  neither checker starts, and a Vue page whose props are tug gen's types
  doesn't build. As tried in September 2026, with vue-tsc 3.3,
  svelte-check 4.7 and Vue 3.5.
- A Vue page's props are `defineProps<Pages['Home'] & SharedProps>()`,
  not `defineProps<PageProps<'Home'>>()`. Vue's compiler turns the type
  into the component's runtime props, and can't work out `Pages[C]` for a
  type parameter, in 3.5 or in 3.6's release candidate: the page
  type-checks, and doesn't build. Spelled out, it builds, to the same
  props, and tug gen stays the same for every frontend. A Svelte page
  takes `PageProps<'Home'>` from `$props()`, as a React page takes it.
- The toasts are mounted once in the browser, on an element of their own
  beside the app, in Vue and in Svelte, where React's `withApp` puts them
  at the app's root: Vue's and Svelte's Inertia have no place there for a
  component, and in a layout they'd go as a flash arrives with a change of
  layout, as "You've logged out." does, on the landing page.
- Svelte's Inertia has no `Head`, and no title callback, so the Svelte
  starters' pages have a `Head.svelte` of their own, which gives the title
  as React's and Vue's do, with the app's name after it, through
  `<svelte:head>`.
- `lib/passkeys.ts` is a template for the one line that differs, the
  frontend's import of Inertia's router, rather than importing it from
  `@inertiajs/core`, which the apps don't install themselves.
- shadcn's components are as each registry has them, with shadcn/ui's
  changes made in each: the toaster takes the app's appearance. Where the
  registries' components differ, they differ: shadcn-vue's card titles are
  headings, and Bits UI doesn't hide the page behind a dialog from a
  screen reader as Radix does. Vue's input is changed too: Inertia's
  `Form` empties a field without the input event its `v-model` listens
  for, and it put a wrong password back.
- shadcn-svelte's CLI adds its newer styles by default, from 1.2, so the
  Svelte starter's components are from its classic registry, which look
  as React's and Vue's do, and the command its README gives for more
  names that registry in `COMPONENTS_REGISTRY_URL`.
- Inertia's Vue and Svelte `Form`, in 3.7.1, throw when a field's
  Precognition check, waiting out its 300ms, runs after the form is sent:
  once registering has logged the browser in, `guestsOnly` redirects it,
  which isn't Precognition's answer, and once the page has changed, they
  read a form that's gone. React's sets its timeout afresh as it renders,
  which drops the check, and checks for the form. The register page drops
  the check as the form is sent, and as it goes.
- The QR code for an authenticator app is qrcode.vue's in Vue, and
  `@svelte-put/qr`'s in Svelte, on Rich Harris's headless-qr: it renders
  the same SVG on the server as in the browser, where `qrcode`, the
  package every framework could share, is CommonJS, with yargs and pngjs.
- The browser suite runs the apps as they're deployed, rendered on the
  server, and fails a test whose page says anything in the console, where
  a page that doesn't hydrate as it was rendered says so. Chrome's virtual
  authenticator answers the login page's passkey autofill at once, as a
  person would pick their passkey from it, so the button's test turns
  autofill off.
- A new app of each kind is made and built, as before, but not every kind
  in every frontend: React keeps its four, and Vue and Svelte make two
  each, the plain app without SSR and the auth app with it, which builds
  each of their layers and both sides of `-ssr`. Eight apps, where every
  kind would be twelve. A change to one frontend is made to the three in
  the same commit, and the browser suite is what says they still match.

## M15 · The queue, whole — done

What the page on jobs still had as not here yet, left from M8 to M12: a
job pushed in the app's own transaction, so that it's kept with what the
request wrote or not at all; a push that moves a unique job; jobs of one
value that never run at once; and the jobs that failed, listed and run
again from the app's own binary. The first was a gap in what the starter
promised, not a feature: it added a passkey, then pushed the mail that
tells its owner, and a push that failed there left a way into the account
that no one heard of. Released as v0.10.0.

- **In the app's transaction.** `Kind.In(store)` is the kind, pushing to a
  Store the app gives it, as the auth starter's `jobs.in(tx)`, its jobs
  table written through the handler's `*sql.Tx`: the job is kept with what
  the transaction wrote as it commits, and with none of it as it rolls
  back. `q.Wake()`, after the commit, has it run at once, rather than at
  the next poll. The starter runs a handler's writes in `a.inTx`, with the
  stores made from its transaction, `a.users.in(tx)` and the rest, and
  pushes each mail in the transaction that writes what the mail is about:
  a new account and the link that verifies its email, a passkey and the
  mail to its owner, a new email and its link.
- **The latest push says when.** With `queue.Unique(queue.Latest())`, a
  push of a value whose job waits gives the job its own time, earlier or
  later, so a reindex pushed for a minute on at each edit runs a minute
  after the last. `queue.LatestStore` moves the job, with `PushLatest`.
- **One at a time.** With `queue.Unique(queue.OneAtATime())`, a job isn't
  claimed while another of its kind and value runs: it runs once that one
  is done, or has failed, or has lost its worker. A push while one runs is
  still kept, as M12 has it. A job of such a kind is pushed with
  `OneAtATime`, and a `queue.OneAtATimeStore` keeps its key for as long as
  it keeps the job, where the claim lets the unique key go.
- **Failed jobs.** `queue.FailedStore` lists the jobs that failed for
  good, with their errors and when, and puts one back to run from its
  first attempt: `Failed` and `RunAgain`. The auth starter's binary takes
  `jobs`: `./blog jobs` lists them, and `./blog jobs retry 42`, or
  `retry all`, runs them again, in place of the server, on its database.
  In its image, that's `docker exec <container> /server jobs`.
- **Stores.** `queuetest.Memory` has every extra, and so has the auth
  starter's SQLite, with an `alone_key` column and the claim's check of
  it, an upsert for `PushLatest`, and the list and the rerun of the jobs
  that failed; `queuetest.TestStore` checks each extra's promises of a
  Store that has it.
- **The guide:** Background jobs has pushing in a transaction, the jobs
  that failed and their command, `Latest` and `OneAtATime`, the new
  extras, and the starter's SQL for each; Accounts and Deployment have the
  starter's transactions and the command.

Choices made on the way:

- `Kind.In` takes a Store made from the transaction, not the transaction,
  so the queue stays without SQL, and any database's transaction works.
  Not a transaction carried in the context: tug keeps what a handler works
  with in its arguments, as `usersOnly` hands it the user.
- What a handler writes while its transaction is open goes through it.
  SQLite has one writer, and the starter's transactions take the lock as
  they begin, so a write outside one waits for it, until the busy
  timeout, and fails. So the tables' methods go through `dbtx`, the
  database or a transaction, each store has `in(tx)`, and registering
  hashes the password before its transaction begins: 30 ms of argon2id
  with SQLite's lock held would hold up every other write.
- A push through `In` doesn't wake the queue, whose claims can't see the
  job until the commit, where a wake would find nothing. `Wake` after the
  commit does, as `a.inTx` does; without it, the next poll finds the job.
- `Latest` gives the waiting job the push's time, earlier or later: the
  last push says when. A scheduled run doesn't move a job that waits: a
  schedule's time isn't a push's.
- One at a time is the claim's, not a lock's: the claim passes over a job
  whose kind and key a live claim holds, in the same query, and so does
  the read the starter's claim makes first, so a job waiting for another
  of its key costs no write at every poll. A job whose worker died lets
  the next go once its hold runs out, as any claim does.
- `OneAtATimeStore`'s method, `KeepsOneAtATime`, does nothing: its promise
  is in the Store's pushes and its claim, which already have methods, where
  each other extra adds a push of its own. It's how `Handle` knows.
- `Latest` and `OneAtATime` are options of `Unique`, which takes them as
  `Unique(opts ...UniqueOption)`: they mean something only for jobs of
  one value, and `Unique()` is as it was.
- Extras, not new methods, again: an option panics as the app starts on a
  Store that isn't the extra it needs, and `In` on one that isn't what the
  kind needs, and an app's own `jobs.go` from v0.9.0 compiles and runs as
  it did, as does its database, which a migration step gives `alone_key`.
- A command, not a page: a page needs someone who may see every user's
  jobs, and the starter's users are users. The command is the app's, in
  its `main.go` and `jobs.go`, not tug's: a deployed app runs as its
  binary, where tug isn't, with the database it's given. It needs no
  `APP_KEY`, only the database.
- The queue sets a job's `FailedAt` as it fails it; the starter's table
  keeps its own clock's, `CURRENT_TIMESTAMP`, as `prune-jobs` compares it
  with the database's.
- `TestStore` checks claims of one key at once, which SQLite, with one
  claim at a time, can't get wrong, but a Postgres Store, whose claims run
  at once, can: each takes a job of the key, as neither sees the other's
  hold until it commits. The page on jobs says so, without a recipe tug
  hasn't run.
- What `TestStore` can't check, as it knows no database, the starter's
  tests do: a transaction rolled back leaves no job, and a registration or
  a passkey whose mail can't be pushed leaves nothing written. A trigger
  turns the jobs table's inserts away, as a database can, while the
  queue's claims go on.

## M16 · Files — done

Uploads, from an Inertia form to where they're kept and back to the page:
what nearly every app needs, and where tug stopped halfway. `c.Bind` put an
uploaded file in a `*multipart.FileHeader` field, as Inertia's client
sends a form with one, but there was nowhere to keep it, no link to serve
it back by, public or private, nothing checked its size or its type, and a
test couldn't send one. Released as v0.11.0.

- **Package `storage`.** A `Disk` keeps files by key: `Put` streams one
  in from a reader, with its size and type, `Open` reads it back, `Delete`
  removes it, and `URL` is a link to it, which for a private disk lasts
  until an expiry. `storage.Local` is a directory, whose files the app
  serves at a route of its own, the disk itself, and `storage.S3` any
  service that speaks S3's API: AWS, Cloudflare R2, MinIO and the rest.
  `storage.PutUpload` keeps an upload under a new key of the app's.
  `storage.FromEnv` picks a disk by the variables Laravel's filesystem
  reads: `FILESYSTEM_DISK`, and `AWS_BUCKET`, `AWS_DEFAULT_REGION`,
  `AWS_ENDPOINT` and the rest for S3.
- **Private files by signed links.** A private local disk's link is signed
  as the links in mail are, with a key derived from the app's, over the
  route, the file and an expiry, and its route checks it; S3's are its own
  presigned links. A public disk's link is its base URL and the key: a
  CDN's, or the app's route.
- **Checking uploads.** `validate`'s `file_max` and `file_type`, the type
  read from the file's first bytes, not from its name or from what the
  browser says, as
  `validate:"required,file_max=2MB,file_type=image/png image/jpeg"`, with
  messages as the other tags have: "photo must be at most 2 MB", "photo
  must be a PNG or JPEG image".
- **tugtest.** A map body with a `tugtest.File` in it goes as multipart,
  as Inertia's client sends one, with its other values as form fields,
  written as the client writes them, so a test uploads as a browser does.
- **The auth starter.** A profile photo: uploaded on the profile page, with
  the upload's progress; kept on the app's disk, `files/`, which the image
  puts on its volume, `/data/files`, or S3; shown in the user menu in
  place of the initials; replaced, removed, and deleted with the account.
  In all three frontends, and in the browser suite.
- **The guide:** Files, a page for uploads, checks, disks, links and
  tests, and Forms, Routing, Testing, Deployment and Accounts where they
  meet them.

Choices made on the way:

- S3 is on the standard library. Its signatures, SigV4, are a chain of
  HMACs, and a disk needs four of its calls: an object's put, get and
  delete, and a presigned link. An AWS SDK would be tug's largest
  dependency by far. A put streams, signed as `UNSIGNED-PAYLOAD`, so a file
  is neither read twice to hash it nor held in memory. Every header a
  request has is signed, which is what lets the tests check the signer
  against each of AWS's published examples, the presigned link's among
  them.
- A small Disk: `Put`, `Open`, `Delete` and `URL`, where Laravel's has
  lists, copies, moves and visibility besides. What an app keeps per
  record, a user's photo or a post's attachment, it keeps by a key beside
  the record. `URL` takes no context: making a link is arithmetic, for
  both disks.
- Keys are the app's, never the upload's name: `PutUpload` makes a random
  one, 26 letters and digits in lower case, with the extension of the type
  it was checked as, so a name such as `../../app.db` or `photo.html`
  means nothing; the name the user gave is the record's, to show. A key is
  a path `fs.ValidPath` takes, with no backslash, on either disk, and a
  local disk opens every path through an `os.Root`.
- Types by what the file is: the check sniffs the file's first bytes, as
  `http.DetectContentType` does, and `internal/filetype`, which validate
  and storage share, knows what each type it tells is called and is
  named with. A tag naming a type it can't tell, such as `image/svg+xml`,
  panics, as it would turn every file away. An SVG is `text/xml`: a
  document, not a photo.
- What's served can't act as the app. A local disk's files go out with
  the type their bytes say, sniffed again as they're served, rather than a
  type kept beside them, with `X-Content-Type-Options: nosniff`, anything
  but an image as an attachment, and, besides what the plan had,
  `Content-Security-Policy: sandbox`, so that even a file a browser would
  render runs nothing. An S3 keeps a file's type, and anything but an
  image to be served as an attachment; its links are on the bucket's
  host, not the app's.
- The same key and expiry make the same link, so the browser keeps a
  photo cached from page to page, where a new link at every render would
  be fetched afresh. An S3 link is presigned for the seven days that end
  at its expiry, whenever it's made; the starter's links run to the end of
  the next day, in UTC, which is the same link all day, and "signed for a
  day" at the least.
- Whether the files are public is the app's to say, not the
  environment's: the S3 that `FromEnv` makes is public when the local
  disk it was given is.
- No resizing: the starter keeps a photo as sent, up to 2 MB, a size
  counted in 1024s, as Laravel counts a file's.
- Files and transactions: a disk has none, so the starter puts the file
  before the transaction that writes its key, and deletes it again if the
  transaction fails; the photo it replaces, or the one an account had, is
  deleted by a `delete-file` job pushed in the transaction that drops it,
  with M15's `In`. The key a job deletes is read in the transaction, not
  from the request's user, so two uploads at once leave no file behind.
- A file over its field's limit is that field's error; a body over
  `Config.BodyLimit` is still a 413.
- Multipart as Inertia's client sends it was already how `Bind` read one:
  lists as `tags[]`, booleans as `1` and `0`, a file input left empty as
  a file with no name, which leaves its field nil, and a nested object, as
  `user[name]`, unread. Its tests say so now. `validate` names a field by
  its `form` tag when it has no `json` one, so that an upload's field,
  `form:"photo"`, has its error where the form has the input.
- In the frontends, an avatar is keyed by the photo: one keeps the image
  it loaded after the image is gone, which in Vue left an empty circle
  where the initials should have come back.
- The tests: `storage`'s own, `Local` on a temporary directory, SigV4
  against AWS's published examples, with no network, and `S3` against a
  MinIO, which CI runs beside the tests. MinIO's own images are gone from
  Docker Hub, and quay.io's want a login, so it's Bitnami's last,
  `bitnamilegacy/minio`, pinned: MinIO all the same. The starter's photo
  in its Go tests with `tugtest.File`, and in the browser suite in all
  three frontends.

## M17 · Postgres and MySQL — done

The auth starter kept its users, passkeys and jobs in SQLite, which is
right for one machine, and where most apps start. Past one, SQLite was
what held the starter back: M16 put the files where several instances
can share them, in a bucket, and the database was what was left. And the
page on jobs warned that two claims at once in Postgres can each take a
job of one key, without a recipe, as tug had never run on one. `tug new`
asks which database, as `laravel new` does: SQLite, unless it's told
Postgres or MySQL. Released as v0.12.0.

- **`tug new -auth -postgres` and `-auth -mysql`.** The same app, with its
  users, passkeys and jobs in Postgres or in MySQL, through `database/sql`
  and a driver of the app's own: pgx for Postgres, go-sql-driver for
  MySQL, both pure Go, so the binary stays static. SQLite stays the
  default, and the plain starter, which has no database, takes neither.
- **A layer per database.** The starter's SQL moved out of the files that
  handle requests into a layer of its own, `sqlite/`, `postgres/` or
  `mysql/`, laid over the auth starter as a frontend's layer is: `db.go`,
  the connection and the migrations; `users_db.go`, `passkeys_db.go` and
  `jobs_db.go`, each table's SQL, the jobs' Store's among them; and
  `db_test.go`, the tests' databases. The handlers, and the types they
  share, are the same whichever it is, in `users.go`, `passkeys.go` and
  `jobs.go` as before.
- **Jobs on a database whose claims run at once.** Postgres's and MySQL's
  Stores claim with `FOR UPDATE SKIP LOCKED`, so the claims of several
  instances take different jobs without waiting on each other, and keep a
  `OneAtATime` kind's jobs of one key apart, which SQLite, with one
  writer, never had to. `queuetest.TestStore`, with its test of claims of
  one key at once, runs on each.
- **The connection, by Laravel's variables:** `DB_URL`, or `DB_HOST`,
  `DB_PORT`, `DB_DATABASE`, `DB_USERNAME` and `DB_PASSWORD`. The app has
  a `compose.yaml` that runs its database for development, which the
  `.env` that `tug new` writes names, and SQLite's `DB_PATH` stays as it
  is.
- **`tug.Generating`**, which the plan didn't have: tug gen runs `main` up
  to `app.Run`, and the starter's `main` opened its database, which for
  SQLite made `app.db` and for a server needed one running, so `tug new`,
  which writes the types, failed on Postgres and MySQL before anyone had
  run `docker compose up`, and so would `tug build` in CI. `main` leaves
  the database alone while `tug.Generating()` says tug gen started it, and
  `newApp` doesn't reseal the two-factor secrets then.
- **The guide:** Accounts, Background jobs, Deployment, Testing and the
  CLI, where they meet the databases, and the SQL of each Store, with how
  it keeps one at a time, in place of the warning.

Choices made on the way:

- **Chosen as the app is made, not by the environment.** The SQL is the
  app's own, written for one database, as its handlers are its own: no
  dialect layer or query builder, and no `DB_CONNECTION` to switch at run
  time. An app that moves to another database takes that layer's files.
  `main.go` is the same on each but for a comment, as it calls the
  layer's `dbFromEnv`, and the rest that differs is the configuration:
  `.env.example`, the Dockerfile, the ignore files and the README.
- **tug stays without SQL.** M8's decision holds: the Stores are the
  starter's, one in each layer, and the drivers are in the app's
  `go.mod`, not tug's. tug's own tests make an app on each database with
  `tug new`, writing its types with no database running, and run its
  tests on a server when one is named.
- **SQLite's layer is the SQL it had, moved.** Its migrations are the
  same steps, so an app made before carries on, and needs none of this.
- **Postgres is close to SQLite.** `RETURNING`, `ON CONFLICT` upserts,
  partial indexes, and steps that roll back whole all carry over. What
  changes: `$1` placeholders, identity columns, `timestamptz` and `bytea`,
  and an email that's unique whatever its case, by a unique index on
  `lower(email)`, which the queries compare with. `UPDATE OR IGNORE`
  became the unique violation it is, which ends the transaction it's in,
  as the handler rolls it back anyway. A photo's key is read `FOR UPDATE`,
  as SQLite's transaction held the one lock for writing from its start.
- **MySQL is further.** No `RETURNING`, so an insert reads its ID back,
  and the claim reads the job in the query that finds it; `ON DUPLICATE
  KEY UPDATE` for upserts; no partial indexes, where a unique index lets
  NULLs repeat anyway; `VARCHAR` for what's indexed, and `DATETIME(6)` in
  UTC, the time zone each connection sets. An email's column compares
  with `utf8mb4_0900_as_ci`: whatever its case, as SQLite's `NOCASE`, but
  not whatever its accents, as MySQL's default collation would, which
  makes `ann@example.com` and `ánn@example.com` one account. The other
  strings compare byte for byte, with `utf8mb4_0900_bin`, a kind's and a
  key's among them. MySQL sets an `UPDATE`'s columns in order, each from
  the row as the ones before left it, so the profile's update reads the
  old email before it sets the new one.
- **MySQL at `READ COMMITTED`,** which each connection sets, as Postgres
  reads: a claim's second look, once it has its key's lock, has to see
  the hold the claim before it committed, where `REPEATABLE READ` would
  see what was there as the transaction began, and it takes fewer locks
  on the gaps between rows, which the claims of a queue would otherwise
  meet in. And the driver writes a query's arguments into it, escaped for
  utf8mb4, so each goes in one round trip, rather than three: to prepare
  it, run it and close it.
- **MySQL's `PushLatest` isn't an upsert.** The plan had one, returning
  the job it met with `LAST_INSERT_ID(id)`, but an upsert locks the key's
  index before the job's row, and a claim the row before the index, so a
  push and a claim of the same job at once could each wait for the other.
  It finds the job by its key, then moves it by its ID, and looks again
  when a claim or another push got there first. A unique kind's push is a
  plain insert, whose error, 1062, the transaction goes on after.
- **Migrations,** counted in a table, `schema_version`, in place of
  SQLite's `user_version`. In Postgres, each step runs in a transaction
  with its count, which locks the count's row, so instances starting at
  once take turns; two that both make the table at the first start fail
  one, which leaves the table there all the same. MySQL commits each
  statement that changes a table on its own: each step is one statement,
  which MySQL 8's atomic DDL does whole or not at all, and instances take
  turns under `GET_LOCK`, named for the database and held on one
  connection for the whole run. `schema_version`'s `running` has the step
  under way: a crash in the instant between a step and its count leaves
  it, and the next start stops, saying which, rather than guess, as
  Laravel's migrations are on MySQL too. A step that fails did nothing,
  and is left to run again.
- **One at a time, under claims at once.** The claim of a `OneAtATime`
  job locks a row of its kind and key, in a `job_locks` table, before it
  checks that no other job of the key is held, and keeps the lock until
  it commits: a second claim of the key waits for the first, then sees
  its hold, and passes over the job, trying again for another. The lock is
  an upsert whose update changes nothing, which locks the row whether it
  makes it or finds it; in MySQL, an insert that met the row, then a lock
  taken on it, would lock it for reading first, which two claims could
  both hold. A row rather than an advisory lock: Postgres's last as long
  as the transaction, but MySQL's as long as the connection, which
  `database/sql` hands on to whoever's next. `prune-jobs` deletes the rows
  no job needs any more. Without the lock, `TestStore`'s claims of one key
  at once got two jobs, or all eight, in three of twenty runs on
  Postgres, and six on MySQL.
- **Tests on a server.** On Postgres or MySQL, the starter's tests each
  make a database of their own on the server `DB_URL` names, or else
  `compose.yaml`'s, named for the app and the test, as `blog_test_5f3a9c0e`,
  and drop it after; with no server they fail, saying to start one, where
  skipping would pass with nothing tested: `docker compose up -d`, then
  `go test ./...`. tug's CI runs a Postgres and a MySQL beside the tests,
  named by `TUG_TEST_POSTGRES` and `TUG_TEST_MYSQL`, and its tests of
  those apps are skipped without them, as `storage`'s S3 is without a
  MinIO. The browser suite stays on SQLite: the pages are the same.
- **Versions.** CI runs Postgres 18 and MySQL 8.4, the older of MySQL's
  two long-term releases, 9.7 being the newer, and the guide names those
  as what's tested. MariaDB isn't: its collations aren't MySQL's, and an
  app on it picks its email column's.
- **`compose.yaml`, for development only.** It runs the database, on
  127.0.0.1 with a volume, and nothing else: `tug dev` doesn't start it,
  as a database outlives a dev server. Its password is `secret`, and its
  user the database's own, `postgres` or `root`, who can make the tests'
  databases; its database is the app's name, as SQL takes one without
  quotes. A deployed app gets its `DB_URL` from its environment, with the
  driver's own settings in the URL's query, such as Postgres's `sslmode`.
- **The image.** On Postgres or MySQL, the Dockerfile's `/data` volume
  keeps the photos alone, and the database is wherever `DB_URL` says. The
  health check at `/up` pings it, as before.
- **Flags:** `-postgres` and `-mysql`, as `-vue` and `-svelte` are: one at
  most, and only with `-auth`.

## M18 · Throttles across instances — done

`auth.Throttle` counted tries in memory: each instance of the app counted
its own, and a restart forgot. With four instances, a login got 20 tries
a minute where it should get 5, and "Before going live" warned of it.
M17 made several instances on one database the way the starter runs past
one machine, which left the throttles as the last of its state that
wasn't shared, and it's the state that slows guessing a password. And tug
had no limit for a route, as Laravel's `throttle` middleware is. Released
as v0.13.0.

- **A store for the counts.** `auth.Throttle` has a `Store`, an
  `auth.ThrottleStore`: where the counts are kept, such as a table in the
  app's database, which every instance reads and writes. Without one, the
  counts are in memory, as before. A store's `Hit` counts a try, and says
  how many the key has had in its window and when the window ends, in one
  step, so tries at once, from any of the instances, can't all get in
  under `Max`; its `Tries` reads a key's count without adding to it, for
  `Wait`, and its `Clear` forgets it.
- **The auth starter's throttles, in its database.** A `throttles` table,
  with its SQL in each database's layer, `throttles_db.go`, for the five
  throttles the starter has, each named: `logins`, by email and address,
  `passwords`, of someone logged in, `codes`, of a login waiting for its
  second factor, `mails`, and `reset-asks`. A step at the end of each
  layer's migrations makes it, and `prune-throttles` empties it of the
  counts that count nothing any more, every hour.
- **`auth/throttletest`:** `TestStore`, a store's promises as tests, as
  `queuetest.TestStore` has a queue Store's, which `auth`'s tests run on
  the memory store and the starter's on its table, in each database.
- **A limit for a route.** `tug.Limit(limiter, key, handler)` counts a try
  for each request, by a key the app makes from it, such as the address it
  came from, and answers one over the limit with a 429, and
  `Retry-After`, through the app's `ErrorHandler`: an Inertia visit gets
  the error page, and an API's client JSON. `examples/api` limits its
  writes by address.
- **The guide:** Accounts, with a section on the starter's throttles and
  the store in package `auth`'s, Routing, for the limit, Deployment and
  Testing, and "Before going live" lost its warning.

Choices made on the way:

- **`Try`, `Wait` and `Clear` take a context and return an error.** A store
  can fail, as a database can, and a try that can't be counted is the
  handler's error to answer, not the throttle's to guess: let it in, and
  the throttle stops nothing while its store is down; turn it away, and a
  database that blinks locks everyone out. So the calls changed, the
  starter's and those of every app made from it, as
  `wait, err := a.logins.Try(c.Context(), key)`: the release's one change
  that breaks an app, which its notes say how to make. The starter's
  `checkPassword` takes a context for it, and a forgotten password asks
  the address's throttle, then the email's.
- **A throttle on a store has a name,** such as `logins`, which its keys
  are counted under: the starter's `passwords` and `codes` both count by
  user ID, and in one table would count as one. In memory, each throttle
  has its own counts, and needs none.
- **The store is given a hash, not the key:** the SHA-256 of the throttle's
  name, a NUL, and the key, 32 bytes. A key is an email, an address, or
  both, and a table of counts has no need to show whoever reads it who
  tried to log in, or from where. The column is `key_hash`, as `key` is
  MySQL's word, and in MySQL a `BINARY(32)`.
- **The window stays fixed,** from a key's first try, as before and as
  Laravel's `RateLimiter` has it: a store keeps a count and the time the
  window ends, which one statement moves.
- **Every try counts,** the ones turned away too, where the memory throttle
  left those out: the store's one step is to add one and read back, and
  the `Throttle` compares with `Max`, which the store needn't know. A try
  turned away changes nothing that shows, as the window's end doesn't
  move with it, which a test of the throttle now says in place of the one
  that counted the tries.
- **The app's clock,** which the `Throttle` hands the store, as a queue
  hands its Store the time it claims at: a store compares the times it's
  given, and a test gives the ones it wants.
- **The starter's table** has a row for each key, its hash, its tries, and
  when its window ends, `ends_at`, in Unix milliseconds, as the jobs'
  times are. In SQLite and Postgres, the count is an upsert with
  `RETURNING`: a new window where the old one is over, and one try more
  otherwise. MySQL has no `RETURNING`, and sets an `UPDATE`'s columns in
  order: its upsert sets the tries before the end, in a transaction that
  reads back what it wrote. No index but the key's: `prune-throttles`
  reads a table that holds an hour of counts at most.
- **All five of the starter's throttles go to the table,** on SQLite as
  well: a restart, as each deploy is, no longer gives a guesser a fresh
  minute, and the starter has one way to count, which its tests check on
  each database.
- **Pruning:** a count whose window is over is dead, and `prune-throttles`,
  every hour, `queue.Every(time.Hour)`, deletes those rows.
- **A limit is a wrapper, not middleware.** A refusal is an error for the
  app's `ErrorHandler`, as a 404 is, with its status, where middleware
  answers before the handler, with no `Ctx`, and could only write a
  response of its own, which an Inertia visit shows in a modal.
  `tug.Limit` wraps a `HandlerFunc`, as the starter's `usersOnly` does, and
  takes a `tug.Limiter`, the one method it calls, `Try`, which
  `*auth.Throttle` has, so the core imports no `auth`.
- **The key is the app's,** a function of the request's `Ctx`: an address,
  as the starter's `clientIP` reads it, or a user's ID. tug has no address
  of its own to offer: behind a proxy, the request's is the proxy's, which
  only the app knows to read past.
- **`Retry-After`, alone,** in whole seconds, rounded up, which HTTP has for
  a 429; not Laravel's `X-RateLimit-` headers, which aren't HTTP's. The
  error says how long: "too many requests: wait 30 seconds, and try
  again", or "1 second".
- **Tests:** `throttletest.TestStore` on the memory store, in `auth`'s own
  tests, and on the starter's table in each database, with 20 tries at
  once among them, which a store that reads and then writes fails; and in
  the starter, two instances of the app on one database, with a login's
  wrong passwords shared between them: five across the two, and the sixth
  waits. tug's CI runs them on its Postgres and MySQL, as it runs M17's.

## M19 · Proxies and signed links — done

Behind a proxy, a request comes from the proxy's address. The auth
starter's `clientIP` counted by it all the same, so behind a load
balancer every visitor was one: five wrong passwords for an email, from
anyone, made everyone wait, and five asks for a reset link a minute were
the whole site's. Deployment had each app paste in its own reading of
`X-Forwarded-For`, which is easy to get wrong: read from the wrong end,
and whoever writes the header picks the address a limit counts. Laravel
has `TrustProxies`, told which proxies to believe. And a link out of the
app, in mail or anywhere else, was made from `APP_URL` by the starter's
own `base` and `link`, while the links that mustn't be forged were each
signed their own way, reset and verification links by `auth`, and files
by `storage`: an app that mailed an invitation, or a link to
unsubscribe, had nothing to sign it with, where Laravel has
`URL::temporarySignedRoute` and its `signed` middleware. Released
as v0.14.0.

- **The client's address.** `middleware.TrustProxies(proxies...)` names
  the proxies the app believes, by address or range, as `10.0.0.0/8`, or
  `*` for whatever connects: a request from one has its `RemoteAddr`
  replaced by the client's, from `X-Forwarded-For`, so whatever reads it,
  a key for `tug.Limit` or the app's own log, gets the client. `c.IP()` is
  the address alone, in place of the starter's `clientIP` and
  `examples/api`'s `byAddress`. Both starters read the proxies from
  `TRUSTED_PROXIES`, and believe none without it, as before.
- **The app's address.** `Config.URL` is `APP_URL`, which `ConfigFromEnv`
  reads, and `app.AbsoluteURL(name, params...)` a named route's whole
  link, as `app.URL` is its path; `Ctx` has both. `tug dev` gives the app
  `APP_URL`, the address it shows, unless `.env` names one.
- **Signed links.** `app.SignedURL(name, expires, params...)` is a named
  route's whole link, with its expiry and a signature, made with
  `Config.Keys`, the app's keys, as `session.KeysFromEnv` reads them.
  `tug.Signed(h)` wraps a handler that only a link the app signed
  reaches: any other request is a 403 for the `ErrorHandler`, "this link
  has expired" or "this link isn't valid".
- **The auth starter** counts by `c.IP()`, behind the proxies
  `TRUSTED_PROXIES` names, and makes the links in its mail, and its
  passkeys' site, from `Config.URL`: `base` and `link` went, and so did
  the `Base` its mail jobs carried. It gives `Config.Keys` its keys, so an
  app made from it signs links with nothing more to wire.
- **The guide:** Deployment's "Behind a proxy" sets a variable where it
  had code to paste, Routing has the client's address and signed links,
  Accounts has the starter's, and the CLI `tug dev`'s `APP_URL`.

Choices made on the way:

- **The app names its proxies, and tug reads past them.** This changed a
  choice of M18's, that tug has no address to offer, as only the app
  knows what's in front of it. The app still says what is; but reading
  the header is a part where a slip is a security hole, and those are
  tug's to keep, as `auth` keeps the ones of accounts.
- **From the right.** Each proxy adds the address it saw to the end of
  `X-Forwarded-For`, so it's read from the end, back past the proxies the
  app names, to the first address that isn't one: the client, as far as
  the proxies can tell. What's before it, the client wrote. A request from
  an address that isn't a proxy keeps it, whatever its headers say.
- **`*` believes the peer alone,** as Laravel's does: for a platform
  whose proxy has no address the app can name, where only the proxy can
  reach the app. The client is then the address the proxy added. An app
  that anything else can reach names its proxies instead, as `*` takes the
  word of whatever connects.
- **The address alone.** Not `X-Forwarded-Proto` or `X-Forwarded-Host`:
  the scheme and host of the app's links are `APP_URL`'s, the cookie is
  `Secure` by `session.Config.Secure`, which the starters set from it,
  and the proxy passes `Host` on, as Deployment asks. Nor RFC 7239's
  `Forwarded`, which proxies don't set unless they're told to.
- **The header, as proxies write it:** an address with its port, which
  some add, and IPv4 written as IPv6, `::ffff:10.0.0.5`, read as IPv4 on
  both sides, so that `10.0.0.0/8` has it. An entry that isn't an address
  stops the walk, and the request keeps the last proxy's address: past a
  proxy that wrote nothing it could have seen, nothing can be believed.
- **`RemoteAddr`, rewritten,** rather than a value of tug's in the
  context: what's written for net/http finds the client where it always
  looks, and `middleware` still imports no tug. It keeps its form, an
  address and a port, the port 0, as the client's is the proxy's to know,
  on a copy of the request, so the caller's, as a test's, stays as it was.
- **A blank proxy is skipped,** so a list split from `TRUSTED_PROXIES`
  unset believes no one, and a proxy that isn't an address or a range
  panics as the app starts, as `CSRF`'s origins do: a mistyped setting
  stops the app, rather than leave it believing no one.
- **Links from `APP_URL` alone,** never from a request's `Host`, which can
  name any site, as M6 had the starter's mail. In development too: `tug
  dev` gives the app the address it shows, `http://localhost:8080` or the
  port it took, where the starter took the request's `Host`, and M13 took
  passkeys' site from it. It's the same address, made one way. `tug dev`'s
  takes the place of one that's set but empty, as `.env.example` has it.
- **The auth starter stops without `APP_URL`, but under tug gen,** which
  makes no links, where before it went on with `APP_DEBUG` on: `tug new`
  and `tug build` need no address, as they need no database.
- **The app's address is a scheme and a host,** `http` or `https`, and
  `New` panics on anything else, a path, a query or a user among them, as
  a mistyped `APP_URL` should stop the app as it starts; a slash after the
  host is dropped. tug's routes are at the root, so an address with a path
  would make links that miss them.
- **`app.URL` stays a path,** for redirects and the pages' own links,
  where the scheme and host a proxy answers on aren't the app's to know.
  A whole link is asked for by name: `AbsoluteURL` or `SignedURL`. Without
  `Config.URL`, either is an error that says to set `APP_URL`.
- **A signed link is whole,** `Config.URL` and its path: it's for
  somewhere else, a mail, a QR code or another service, and a page can
  show one all the same.
- **What's signed:** the link's path, escaped as it's sent, and its
  expiry, each part preceded by its length, with HMAC-SHA256 and a key
  derived from the app's for signed links alone, as `storage`'s links and
  `auth`'s tokens have their own. Unescaped, `/share/a%2Fb`, one value,
  and `/share/a/b`, two, are one path, and a link for the one mustn't open
  the other. The query has `expires` and `signature`, as a private disk's
  links do. A link is checked with each of the app's keys, so a rotated
  `APP_KEY` leaves the links made with the old one working until it's
  dropped.
- **Nothing may be added.** A query with anything else in it isn't the
  link that was signed, and fails: `Bind` would put what was added in the
  handler's struct.
- **Every link expires.** `expires` is a time, as a private disk's links
  take: a link in mail lasts as long as the mail, which can be forwarded,
  and one that has to work for years, as a link to unsubscribe, is given
  years. It works until then, as often as it's followed: what must happen
  once, as an invitation accepted, is the app's to record.
- **Only a real link is told it has expired:** the signature is checked
  first, so "this link has expired" is for a link the app made, and
  anything else "isn't valid". A route `Signed` wraps on an app with no
  keys is a 500, the app's mistake, rather than a 403 for every link.
- **A wrapper, not middleware,** as `tug.Limit` is: a refusal is an error
  for the `ErrorHandler`, so an Inertia visit gets the error page.
- **`auth`'s tokens stay.** A reset link works once, as its token is
  signed with the password hash the reset changes, which a signed link has
  no part in, and the starter's links carry their tokens in their paths
  already.
- **Jobs pushed before the release** carry a `base` the starter's jobs no
  longer read: JSON leaves it be, and the link is `APP_URL`'s, which is
  what `base` held outside development.
- **The plain starter** has `TrustProxies` too, a cookie that's `Secure`
  by an `https://` `APP_URL`, and its keys in `Config.Keys`, as the auth
  starter has, and both variables in its `.env.example`.
- **Tests:** the walk past the proxies, with a client that writes the
  header itself, one that writes a proxy's address, a chain of proxies,
  `*`, IPv6, IPv4 written as IPv6, an address with its port, and the
  header on two lines, and the requests it leaves alone; a signed link
  changed in its path, its expiry or its signature, one with a parameter
  added, one expired, one signed with a key since rotated, and one
  route's signature on another's path; `c.IP()`; `tug dev`'s `APP_URL`;
  `examples/api`'s writes counted by client through a proxy; and in the
  starter, on each database, logins behind a load balancer: a guesser
  waits, and the account's owner, from another address through it, logs
  in.

## M20 · Languages — done

Everything tug said to a person was in English: `validate`'s messages,
`Bind`'s, as "age must be a whole number", a 429's wait, and the status
on an error page, and an app could only say them otherwise by replacing
them. Nor could it add a rule to the tags, as `slug` or a phone number,
other than as a check in each handler, as `validate`'s validator is its
own; and a message named a field by its key, "first_name is required".
Laravel has all three: an app's own rules, the names people read, its
`attributes`, and every message in `lang/`, in the request's language,
with `__()` for the app's own words. Released as v0.15.0.

- **Package `lang`.** A language is a JSON file of texts, each under what
  it says in English, as Laravel's `lang/vi.json` is, in a directory the
  app embeds, `lang/`, which `lang.Load` reads into a `lang.Catalog`, with
  the app's default language. `catalog.In(locale)` is a language's
  `lang.Words`, whose `T(text, args...)` says a text, its `:name`
  placeholders filled from `args`, in pairs as slog takes them, and a
  text the language doesn't have says itself, in English.
  `Config.Lang` is the app's catalog.
- **The request's language.** `c.Locale()`: the app's choice for the
  request, `Config.Locale`, from what a user picked; or else the best of
  its languages for the browser's `Accept-Language`; or else its
  default. `c.T(text, args...)` says a text in it, for a flash message,
  and `app.Locale(r)` is the same for code with the request alone, as a
  props function every page shares.
- **tug says it in the request's language:** `BindValid`'s and
  `Validate`'s errors, `Bind`'s, a 429's wait, a signed link's, and an
  error page's status. A message names a field as a person would, by its
  `label` tag, or else by its key made into words, `first_name` and
  `firstName` as "first name", and in the language's words for that.
- **Rules of the app's.** `validate.Rule(name, check, message)` adds a
  tag, as `slug`, with its check of a field's value, as the value's own
  type, and its message in English, which a language's file translates.
- **Plurals,** as Laravel's `trans_choice` has them: `Choice(text, n)`
  says a text's form for a count, of those split by `|`, by the
  language's rules, or by the counts a form names, `{0}` or `[2,*]`, as
  tug's messages with a number pick theirs: "at most 1 character", "at
  most 80 characters".
- **`tug lang vi`** writes `lang/vi.json`, with every text tug says, the
  messages of the app's rules, its fields' names and the texts its Go
  gives `T` and `Choice` in quotes, in English, to be translated, and adds
  to a file that's there the texts it hasn't got.
- **The starters** have a `lang/`, empty but for its `.gitkeep`, embedded
  as `public/` is before a build, loaded in `newApp` with `APP_LOCALE`,
  the default, so tug's words in another language are a file an app adds.
- **The guide:** a page, Languages, and Forms, Routing, the CLI and the
  README where they meet it.

Choices made on the way:

- **JSON, keyed by the English,** as Laravel's `lang/*.json`: a file a
  translator edits without Go, which a frontend's i18n library can read
  as well, and the English stays in the code where it's said, so a text
  no one has translated still says something. Not a Go function per
  language, which only a programmer edits, nor `.po` files, which need a
  library to read. A text left empty, as `tug lang` writes one, isn't
  translated yet.
- **`:name` placeholders,** as Laravel's, filled by name, as a language
  puts them where its grammar has them: ":field is required", and "Vui
  lòng nhập :field". `:Field` fills with the value capitalized, as a
  sentence starts, and `:FIELD` in capitals, as Laravel's do. They're
  filled in one pass, so a value, a user's name, can't name another.
- **The app's choice is a function, `Config.Locale`,** where the plan
  had a middleware of the app's set it with `lang.WithLocale`: the
  session, where a choice is kept, is inside the App's middleware, which
  couldn't read it, and a 404's page, which no group's middleware runs
  for, would be in the browser's language. The function runs inside the
  session's middleware, for every request.
- **A language's words are `catalog.In(locale)`,** a `lang.Words`, where
  the plan had `T(locale, text, args...)`: the text is always `T`'s first
  argument, which `tug lang` reads from the source, and a job says all
  its texts in the one language it carries.
- **`Choice` for a count,** beside `T`, fills `:count` with it, as
  Laravel's `trans_choice` does; `T` says a text with forms as it's
  written.
- **Plural rules are Laravel's,** a switch of languages by how they
  count, written in Go, where CLDR's would bring `golang.org/x/text`. A
  text that falls back to English takes English's rules, so a language of
  one form doesn't say "5 comment".
- **The app's languages are its default and its files.** English is
  offered as the default, or with an `en.json`, so an app in Vietnamese
  alone answers a browser in English in Vietnamese. A text comes from the
  language, then its language without the region, `pt.json` for `pt-BR`,
  then `en.json`, which rewords tug's English for every language that
  hasn't words of its own, then the English itself.
- **`Accept-Language` is tug's to read,** with its weights, a region
  matched to its language, `vi-VN` to an app's `vi`, and a language to
  the one region the app has, `pt` to `pt-BR`, rather than by
  `golang.org/x/text/language`'s matcher, which is large for one header.
  It reads 32 languages at most, and one weighted 0, or with a weight
  that isn't one, is left out.
- **The app's choice first,** then the browser's: someone who picked a
  language keeps it on every browser. Where the choice is kept, a user's
  row or the session, is the app's.
- **Words for people, not for programmers.** What a person reads is
  translated: a form's errors, a 429, an error page. What a programmer
  reads isn't: the log, panics, and a misused call's errors, as "tug: no
  route is named ...". An `HTTPError`'s message is shown as it's given,
  which a handler says with `c.T`; without one, the status's text is
  said in the request's language.
- **Readable names change English messages:** "password_confirmation must
  match password" became "password confirmation must match password",
  which the release's notes say, for tests that compare messages. Keys
  split at underscores, dashes and a change of case, `userID` as "user
  id", `URLPath` as "url path". A value `Bind` can't parse is named the
  same way, its path's last part, "age must be a whole number" for
  `author.age`, where it had the whole path, as validate names a nested
  field; and by its `label` tag, found down a JSON error's path, which
  Go writes without the lists' indexes.
- **Rules can be added whenever, under a lock,** where the plan had one
  added after the first check panic: go-playground's validator takes a
  tag only before it checks anything, so `Rule` takes a lock that
  `Struct` reads under, and a rule added again replaces the one before.
  An app's tests make the app afresh, and add its rules again. A check
  takes the field's value as its type, as `func(s string, param string)
  bool`, not go-playground's `FieldLevel`, which stays behind `validate`,
  and a field of a type that isn't it, or of its kind, panics.
- **`tug lang` asks the app, and reads it:** tug's texts, and the app's
  rules' messages, come from the same run of the app as tug gen's, which
  writes them beside the types, so they're the app's tug's; the rest from
  the app's Go, but its tests and its dependencies' directories: `T` and
  `Choice` literals, the names of fields with validate, form, query or
  path tags, the fields eqfield compares with, and the file types
  file_type names, as "a PNG or JPEG image", a text too. It writes the
  file sorted, with `<` and `&` as they are, and only when it adds.
- **`tug dev` builds again** when a file in `lang/` changes, as the
  binary embeds them.
- **The frontend's words are the frontend's.** A page's own words are in
  its components, which the frontend's i18n library translates, from the
  same files if it likes, as `laravel-vue-i18n` reads Laravel's, and the
  app shares the request's language as a prop. tug translates what the
  server says.
- **The starters' own words stay English:** they're in three frontends,
  and making a starter ready for many languages, when most apps have one,
  is the app's to choose.
- **Tests:** the language from the app's choice, from the header with its
  weights and regions, and the default; tug's texts, translated and not,
  in a form's errors, a bind error by its label, a 429, a 404, a signed
  link and a body that isn't JSON; the texts tug gen's run writes; a rule
  of the app's, a rule added again, one on a field of another type, and
  one named as the validator's own; plurals in English, and in languages
  of one form and of three, and a form's own counts; the catalog's files,
  and what's wrong with them; and `tug lang`'s search of an app's Go, and
  its file, written and added to.

## M21 · Pagination — done

A list longer than a page is in most apps, and tug had `inertia.Scroll`,
for `<InfiniteScroll>`, and nothing for pages by number: each app read
`?page`, checked it, worked out the offset, counted the rows, and made
the links to the pages, and `examples/inertia` read `page` itself for its
scroll. Laravel's `paginate()`, `simplePaginate()` and `cursorPaginate()`
do it all, and give a page its list with where it sits, as JSON that
pagers read. tug does it without SQL: the app runs its query, with the
limit and offset it's given. Released as v0.16.0.

- **By number.** `tug.Paginate(c, perPage, count, fetch)` reads the page
  asked for from `?page`, calls `count` for how many there are, then
  `fetch` with that page's limit and offset, and returns a
  `tug.Paginated[T]`: the items, the page, the last page, how many in
  all, and links to the pages around it, the one before and the one
  after.
- **Without a count,** `tug.SimplePaginate(c, perPage, fetch)`, which
  fetches one more than a page, to know whether there's a next: for a
  list too long to count at each visit.
- **By cursor,** `tug.CursorPaginate(c, perPage, fetch, cursor)`: `cursor`
  is where an item sits, a value of the app's, such as its time and ID,
  and `fetch` takes the last item's, for the page after it.
- **Scrolling.** Each result's `Paging()` is where it sits for
  `inertia.Scroll`, so one query feeds numbered pages and
  `<InfiniteScroll>` alike.
- **`examples/inertia`** has its posts in numbered pages too, at
  `/posts`, with a pager, `Pager.tsx`, and its scroll fed by
  `tug.Paginate`, with a browser test of each.
- **The guide:** Pages, a section on pagination, and its scroll by
  `tug.Paginate`.

Choices made on the way:

- **Laravel's JSON,** `data`, `current_page`, `last_page`, `per_page`,
  `total`, `from`, `to`, `first_page_url`, `last_page_url`,
  `prev_page_url`, `next_page_url`, `path` and `links`, in Laravel's
  order, so a pager written for Laravel's reads tug's. `data` is `[]`,
  never `null`, for a page with none, as a JSON API's client gets it too,
  and `from` and `to` are `null` then.
- **`links` are Laravel's pager's pages,** every one when there are under
  14, and otherwise the first two and the last two, and three on each
  side of the page, with `"..."`, with no URL, for those left out, as its
  window has them. But not its "&laquo; Previous" and "Next &raquo;",
  HTML, which a page would have to render as HTML: `prev_page_url` and
  `next_page_url` are those.
- **A type for each,** `Paginated[T]`, `SimplePaginated[T]` and
  `CursorPaginated[T]`, which tug gen writes as it writes any generic
  struct, as `Paginated_Post`: a list without a count has no `total` in
  its TypeScript, where one type for all three would have it `null`. The
  simple one has Laravel's `current_page_url`, and no `links`; the cursor
  one `next_cursor` and `next_page_url`, and none of Laravel's
  `prev_cursor`, as its cursors go forward.
- **The page size is the app's,** not the query's: a client that could
  pick it would pick how much the database reads. One under 1 is the
  program's mistake, and panics.
- **A page that isn't a number, or is under 1, is the first,** as Laravel
  has it, and a page past the last is empty, with `last_page` for the
  pager, not a 404: a list can shrink between two visits. The count comes
  first, so a page past the last runs no query for its items, however far
  past it is. Without a count, a page so far on that its offset doesn't
  fit an `int` runs none either.
- **Links keep the query,** the filters and the order the list was shown
  with, and change `page` alone, where Laravel's keep it only when asked,
  with `withQueryString()`. They're paths, as tug's redirects are, with
  the query written as Go's `url.Values` writes it, its keys in order.
- **Functions, not a query builder:** `count` and `fetch` are the app's
  SQL, or anything else's, so tug stays without SQL, as M8 and M17 have
  it, and without an ORM. A `fetch` that brings more than it's asked for
  is cut to the page.
- **A cursor is the app's value,** as JSON, in base64url in the link, and
  isn't signed, as Laravel's aren't: it's only where to start, and one
  made up starts somewhere else within what the query lets the page see.
  One that doesn't decode is the first page.
- **Cursors go forward.** A page before one, by cursor, runs the query in
  the other order, which is the app's to write; an `<InfiniteScroll>`
  that starts in the middle of a list takes numbered pages. A cursor
  page's `Paging` has the cursor it was asked with as its current, and
  the next's.
- **`PageName`,** as `inertia.Paging` has it, for two lists on one page:
  `?comments_page=2`, an option of all three, whose default is `page`, and
  `cursor` for a cursor.
- **In `tug`, not `inertia`,** as it reads the request, through `Ctx`,
  and isn't the protocol's.
- **Tests:** the page asked for and its links, with the list's query;
  the first page for one that isn't a number, a page past the last, with
  no query for its items, and a list with none; Laravel's window, at each
  end and between; the JSON, key by key; one more than a page without a
  count, and a page past any offset; cursors there and back, one that
  doesn't decode, and one made up; `PageName`; `Paging` of each; a count
  that fails, and a page size of 0; and the TypeScript of each kind. In
  `examples/inertia`, the archive's pages in Go, and its pager, and the
  scroll, in the browser.

## M22 · Commands — done

An app's binary does more than serve: the auth starter's `./blog jobs`
lists the jobs that failed, and an app grows more, a fix to its data, an
import, a user made an admin. Each was `os.Args`, read by `main` before
anything else, as the starter's `command` read it, with one command,
whose error named it. Laravel's Artisan runs an app's own commands in the
app, with its routes, database and queue. The `tug` CLI can't be where
they run: a deployed app is its binary, where tug isn't. Released
as v0.17.0.

- **`app.Command(name, summary, run)`** adds a command, whose `run` takes
  a context and the arguments after its name. `Run`, given one, as in
  `./blog jobs retry 42`, runs it in place of serving, with a context
  canceled on SIGINT or SIGTERM, and returns its error; `./blog help`
  lists them, with their summaries, and a name that isn't a command is an
  error that says to ask `help`.
- **The starter's `jobs`** is one, which `newApp` adds, and `command` in
  its `main` went.
- **The guide:** Routing has commands, after `Run` and `Serve`, and
  Deployment, Background jobs and Accounts run one in the image. Jobs'
  example of a failed job lost the `base` its payload carried before M19.

Choices made on the way:

- **A command runs in the app `main` made,** with its routes, for the
  links it mails, its queue's kinds, for the jobs it pushes, and its
  database. This changed a choice of M15's, that `jobs` needs only the
  database, and no `APP_KEY`: a command needs the environment the server
  has, which it has in the image, where `docker exec` runs it.
- **The command alone:** neither the server nor what `Go` runs starts. A
  job it pushes runs on the instances that serve, as `jobs retry` has it.
- **The arguments are the command's,** to read with `flag` or by hand:
  tug parses none, as each command's flags are its own.
- **No commands of tug's** in an app's binary, but `help`, which lists
  the app's, as do `-h` and `--help`: the other names are the app's to
  choose. A name is a word of letters, digits and `:-_`, as
  `users:admin`, which a flag, starting with a dash, isn't; one taken, or
  `help`, panics, as a command added once the app is serving does.
- **An app with no commands serves,** whatever its arguments, as before;
  and under tug gen, `Run` writes the types, whatever they are.
- **A command's error is `Run`'s,** which `main` stops with, as it stops
  with the server's: `log.Fatal`'s time comes before it. What a command
  says, it writes itself, where it likes: the starter's `jobs`, to the
  standard output.
- **Tests:** a command run with its arguments, with what `Go` runs not
  started; its error; the list, by `help`, `-h` and `--help`; a name that
  isn't one; a context canceled by SIGINT, and an app without commands,
  given one, serving until it, on Unix, whose signals a test can send
  itself; tug gen's types whatever the arguments; the names that panic;
  and the starter's `jobs` run through `Run`, as its binary runs it.

## M23 · Cache and locks — done

An app that showed what was slow to work out, a dashboard's counts or a
feed from another service, worked it out at each visit, or kept it in a
map of its own, which each instance had apart and a restart emptied. And
work that mustn't run twice at once, an import or a report, had nothing
to hold across instances: a job had `OneAtATime`, and a command or a
handler nothing. Laravel's `Cache` keeps values in a store every
instance shares, the database among them, with `Cache::remember` and
`Cache::lock`. tug has it now as it has the queue and the throttles: an
interface for the store, and its SQL in the starter's layers. Released
as v0.18.0.

- **Package `cache`,** with no import of tug. A `cache.Cache` keeps
  values under keys, each until it expires, in its `Store`: `Set` keeps
  one, as JSON, `cache.Get` reads it into its type, and `Delete` drops
  it. Without a `Store`, they're in memory, as a `Throttle`'s counts are
  without one: for one instance, and for tests.
- **Remembering.** `cache.Remember(ctx, a.cache, "stats", time.Hour,
  a.stats)` returns the value kept under `"stats"`, or runs `a.stats`
  and keeps what it returns for an hour, of the type it returns.
- **Locks.** A cache's `Lock(name, ttl)` is a lock that every instance on
  its store shares: `Try` takes it if it's free, `Wait` waits for it
  until a context is done, and `Release` lets it go, only for whoever
  holds it. A holder that dies lets go when its time is up.
- **A store for them.** A `cache.Store` keeps a value under a key until a
  time, and has the two steps a lock needs, each in one statement: `Add`,
  which keeps a value only where there's none, or one that has expired,
  and `DeleteIf`, which deletes one only while it's the value given.
- **`cache/cachetest`:** `TestStore`, a store's promises as tests, as
  `throttletest.TestStore` has a throttle store's, which `cache`'s tests
  run on the memory store and the starter's on its table.
- **The auth starter's cache, in its database.** A `cache` table, with
  its SQL in each database's layer, `cache_db.go`, which a step at the
  end of each layer's migrations makes, and `prune-cache`, every hour,
  which deletes what has expired. `newApp` gives the app `a.cache`, which
  the starter keeps nothing in: it's there for the app, as Laravel's
  `cache` table is.
- **The guide:** a page, Cache, and Accounts, for the starter's table,
  Deployment, where the instances share it, and Background jobs, where a
  lock is for what isn't a job.

Choices made on the way:

- **A store the app's database keeps,** as M8's jobs and M18's throttles
  are, so tug stays without SQL: the interface is tug's, and the SQL the
  starter's, in each database. Not Redis, which a deploy would run beside
  the database for this alone: an app that has one writes a `Store` on
  it, of five methods.
- **The store is given a hash, not the key:** the SHA-256 of `value` or
  `lock`, a NUL, and the key or the lock's name, as a throttle's store is
  given one, 32 bytes for any key, which fit one index on each database,
  and keep an email in a key out of the table. The plan had a value's be
  of its key alone, which a value keyed `lock`, a NUL and a name would
  have shared with that lock.
- **Every value expires,** as every signed link does: a time to live of
  0 or less panics, as a page size under 1 does. A table of values no one
  asks for again only grows, and one that must last is given days.
- **JSON,** as the session's values and a job's payload are: readable in
  the table, and a value comes back as the type it's read into, where gob
  would tie the table to the Go types of the day. A value that isn't its
  type's JSON, as one an older build kept may not be once the type has
  changed, is none: `Get` says so, and `Remember` works it out again, in
  its place.
- **`Remember` runs its function once at a time for a key,** in an
  instance: callers that miss while it runs wait for its value, as
  `golang.org/x/sync`'s singleflight has it, written again in a few
  lines. The wait takes in the store's read too, so callers at once make
  one query, whether the value is there or not. Across instances, each
  may run it once; where that costs more than waiting, the function takes
  a lock.
- **Callers that waited for a run that failed work it out themselves,**
  rather than take its error, which may be the first caller's alone, as
  a client that went away; a run that panics lets them go too, and the
  panic is its caller's, as a handler's is. A caller whose own context is
  done stops waiting.
- **A value's time starts once it's worked out,** however long the
  function took.
- **A store that fails is a miss,** for `Remember`: it runs the function,
  returns its value, and logs the store's error, as the site works
  without its cache, only slower, where a throttle that guessed would
  stop nothing. It logs nothing for a context that's done, as a client
  that went away is no failure of the store's. `Get` and `Set` return the
  error, for an app that wants it, and a lock never guesses: one that
  can't be taken, for an error, returns it.
- **A lock's owner is a random value,** kept as the lock's value:
  `Release` deletes the lock only while it's the owner's, so a holder
  whose time ran out, and whose lock another took, can't let go of the
  other's; it says nothing of that, as the lock is the other's to hold. A
  lock lasts the time it's taken for, and work that may take longer asks
  for longer. A `Lock` that holds its lock can't take it again.
- **`Wait` asks again every 250 milliseconds,** as Laravel's `block`
  does, until the lock is taken or the context is done, whose error it
  returns: a store has no way to say it's free, and
  `context.WithTimeout` says how long to wait.
- **The queue keeps `OneAtATime`,** where a job waits its turn without
  holding a worker; a lock is for what isn't a job, as a command or a
  handler, or for part of one.
- **Throttles keep their store,** as M18 has it: a count is one step,
  `Hit`, which a cache's get and set would make two.
- **No counters, tags or prefixes,** which Laravel's cache has: counting
  is a throttle's, tags need a store that lists keys, and the table is
  the app's own, with no other app's keys to keep apart from.
- **The memory store sweeps what has expired** as it doubles, as a
  throttle's does, by the latest time a `Get` or an `Add` was given: `Set`
  is given none, and the wall clock isn't the app's, as a test's isn't.
- **The table:** a row for each key, its hash, the value, and when it
  expires, `expires_at`, in Unix milliseconds, as the throttles' times
  are, with no index but the key's. `Get` leaves out a value that has
  expired, so pruning is for room, and hourly will do. `Add` is an upsert
  whose update replaces only a value that has expired: in SQLite and
  Postgres, `ON CONFLICT DO UPDATE` with a `WHERE`, and in MySQL, `IF`s,
  the value's first, as it reads the time the second one changes, and a
  row left as it was counts as none affected, as the jobs' `PushScheduled`
  has it. MySQL's value is a `MEDIUMBLOB`, up to 16 MB, where a `BLOB`'s
  64 KB would fail a value of a megabyte, as a test's does.
- **Tests:** `cachetest.TestStore` on the memory store, and on the
  starter's table in each database, with 20 `Add`s at once among them, of
  which one keeps its value, and a megabyte of every byte; `Remember`
  with callers at once, in `testing/synctest`, whose clock waits for them,
  a run that fails, one that panics and a caller that stops waiting; a
  store that fails, and one that fails for a context that's done; a
  value past its time, one of another type, and one JSON can't hold;
  locks taken and released, one whose time ran out, one waited for and
  one given up on; the hashes a store is given; and in the starter, two
  caches on one database, as two instances have, which share a value and
  a lock, and the prune.

## M24 · Mail, whole — done

A `mail.Message` had who it's from and who it's to, a subject, and a
body in text and HTML: no copies, no address for replies, no files, and
no headers of the app's. An invoice goes as a PDF, a contact form's mail
replies to whoever filled it in, and mail sent in bulk says how to
unsubscribe in one click, which Gmail and Yahoo have asked of it since
2024. And each app's tests wrote a mailer that keeps what it's sent, as
the auth starter's `outbox` did. Laravel's mailables have copies,
replies, files and headers, and `Mail::fake()` keeps what's sent, for
tests. Released as v0.19.0.

- **More recipients.** `Cc`, `Bcc` and `ReplyTo`, each a list of
  addresses, written as `To` is. `Bcc` goes to the server with the rest,
  and in no header, so no one who gets the mail sees it.
- **Files.** `Attachments`, each a `mail.Attachment`, its name, its type
  and its bytes, which the mail carries in base64, after its text and
  HTML.
- **Headers of the app's,** as `X-Campaign`, in `Headers`.
- **Unsubscribing in one click.** `Unsubscribe` is a link that
  unsubscribes the recipient, which the mail carries as RFC 8058 has it,
  in `List-Unsubscribe` and `List-Unsubscribe-Post`, so the mail program
  shows a button that POSTs to it. A link `SignedURL` makes, to a route
  `tug.Signed` wraps, is one no one can forge, for a recipient who
  needn't log in.
- **`mail/mailtest`:** `Outbox`, a `Mailer` that keeps what it's sent, for
  a test to read mail by mail, waiting for the job that sends it, and
  that can be down for a number of mails, as a mail server can. The auth
  starter's tests use it, and their `outbox` went.
- **`Log`** writes the copies, the address for replies, the link to
  unsubscribe, the files' names and sizes, and `Bcc`, which the mail
  itself doesn't show.
- **The guide:** Accounts' Package mail, with an invoice, a contact
  form's reply and a newsletter's link to unsubscribe, and Testing, a
  section on mail.

Choices made on the way:

- **SMTP stays the one way to send:** SES, Postmark, Resend, Mailgun and
  SendGrid all take it. A provider's HTTP API is a `Mailer` of the app's,
  one method, where each would be a client in tug.
- **An address gets a mail once,** in however many of `To`, `Cc` and
  `Bcc` it is, whatever its case. A message to `Bcc` alone, as a list's
  often is, has no `To`; one to no one at all is still an error.
- **Files are bytes,** in memory, as the whole mail is before it's sent,
  of the type given, or else the one their first bytes say, as
  `http.DetectContentType` has it, with its charset, which a text file
  needs, where a disk's files go by `internal/filetype`'s, without. A job
  that mails a file reads it as it runs, from its disk or from where it's
  made. A file has a name, and one without is an error: it's what the
  recipient saves it as.
- **A file's name is written by `mime.FormatMediaType`,** which encodes a
  name with anything but printable ASCII, `filename*=utf-8''...`, as RFC
  2231 has it, so a name in Vietnamese reaches the recipient as it was,
  and a line break in one from a user can't end its header. The name is
  in its `Content-Type` too, as `name`, for the mail programs that look
  there.
- **`multipart/mixed` around the rest:** the text and the HTML, as
  `multipart/alternative`, then each file, in base64 in lines of 76, as
  MIME has them. No images inside the HTML, by `cid:`, which is
  `multipart/related` too: an image in a mail is a link to one of the
  app's, as mail sent in bulk has them, and each mail stays small.
- **`Headers` can't say what the message says,** `From`, `To`, `Bcc`,
  `Subject`, `List-Unsubscribe` and the rest, nor any `Content-` header,
  as the body's are the message's to say, nor have a line break in a
  value, as the subject can't: a value from a form can't add a
  recipient. A name is RFC 5322's, printable ASCII without a colon, and a
  value with more than ASCII in it is encoded, as the subject is. They're
  written in the order of their names.
- **`Unsubscribe` is an `https` link,** as RFC 8058 has it, with a host,
  and nothing that would end the angle brackets it goes in: a `<`, a
  `>`, a space or a line break. The app's route answers its POST, whose
  body is `List-Unsubscribe=One-Click`. The POST comes from the mail
  provider's servers, with no `Origin`, which `CSRF` lets through, as it
  does any request that isn't a browser's, so the signature is what
  guards it. And it's a POST, as a GET is what a scanner follows before
  anyone reads the mail: the link in the mail's own text goes to a page
  of the app's that asks.
- **DKIM is the provider's,** which signs what it sends with the domain's
  key. RFC 8058 asks that the signature cover both headers, which the
  `h=` of a sent mail's `DKIM-Signature` shows, as the guide says.
- **Mail goes by the app's jobs,** as the starter's does: a job carries
  IDs and makes its mail as it runs, as M8 has it. Not a queue of
  messages, which would keep whole mails, files and all, in the jobs
  table.
- **`mailtest.Outbox` is the starter's `outbox`, made tug's:** `Next`,
  the next mail, waiting five seconds for it, as a job sends it, and
  failing the test when none comes; `None`, that no more comes in 100
  milliseconds; `Down(n)`, the next n mails failing, with
  `mailtest.ErrDown`; and `Sent`, all of them. It keeps its mail in
  order, where the starter's channel of 20 held a send up once full, and
  refuses a message SMTP wouldn't send, as `Log` does, which it asks, so
  a mail that couldn't go in production fails its test. The starter's
  tests call it, `app.outbox.Next(t)`, where they had `mail` and
  `noMail` of their own.
- **`Log`'s sizes are 1,024 bytes a KB,** as `validate`'s `file_max` has
  them: 512 bytes, 48 KB, 1.5 MB.
- **Tests:** a message with copies, a `Reply-To` and files, read back by
  `net/mail` and `mime/multipart`, as a mail program reads it, with `Bcc`
  in the envelope and nowhere else, each address once, and `Bcc` alone;
  a file's name that isn't ASCII, one with a line break, a file with no
  name, and a type that isn't one; the app's headers, one not in ASCII,
  and the ones refused; the unsubscribe headers, and the links refused;
  SMTP's recipients through a fake server; `Log`; `mailtest.Outbox`,
  in `testing/synctest` for what waits, down and up, and a message it
  refuses; and the starter's tests on it.

## M25 · Downloads and streams — done

A handler wrote a body it had whole: `c.Blob` takes bytes, and anything
else was `c.Response()`, by hand. A file of the app's, an invoice made as
a PDF, or every post as CSV, went with a `Content-Disposition` each app
wrote itself, which is easy to get wrong: a name from a user, an
upload's, can end the header, and one in Vietnamese arrives garbled.
Nothing seeked, so a download that broke off started again, and a list
too long to hold was made whole before it was sent. And a page that
follows work as it goes, an import's progress, asked again and again.
Laravel's responses have `download()`, `streamDownload()`, `file()` and
`eventStream()`. Released as v0.20.0.

- **Files.** `c.File(path)` and `c.FileFS(fsys, name)` send a file of the
  app's, as its type, through `http.ServeContent`: with ranges, so a
  download that broke off goes on where it stopped, and with
  `If-Modified-Since`. A file that isn't there, or a directory, is a 404
  for the `ErrorHandler`.
- **Downloads.** `c.Download(name, content)` sends `content`, an
  `io.Reader`, as a file to save as `name`: a file, bytes, or what a
  disk's `Open` reads, under the name it was uploaded with. Content that
  seeks, a file or a `bytes.Reader`, has ranges too.
- **Streams.** `c.Stream(contentType, write)` sends a body as `write`
  makes it, a row at a time as the rows are read, without holding them
  all, and `c.StreamDownload(name, contentType, write)` has it saved as
  `name`: every post, as CSV.
- **Events.** `c.Events(fn)` is a stream of server-sent events, which the
  browser's `EventSource` reads: `fn` sends each, a `tug.Event`, with its
  name, its data as JSON and its ID, until the client goes or the app
  shuts down. A page follows work with one, and reloads a prop when an
  event says, with Inertia's `router.reload`.
- **`examples/inertia`** has its posts as CSV, streamed, at `/posts.csv`,
  linked from the archive, with a browser test of the file saved and its
  name.
- **The guide:** Routing, a section each on files and downloads, streams
  and events, and Pages, a download's plain link and events on a page.

Choices made on the way:

- **The name, as RFC 6266 has it:** `attachment` and the name, written by
  `mime.FormatMediaType`, which encodes a name with anything but
  printable ASCII, as `filename*`, in UTF-8 and percent escapes, which
  every browser reads: a name in Vietnamese arrives as it was, and a line
  break becomes `%0A`, never the end of the header. What's before a
  name's last `/` or `\` is dropped: the browser saves a name, not a
  path.
- **The type, as `ServeContent` finds it:** by the name's extension, or
  else by the first bytes, with `nosniff`. A stream's is the app's to
  give, as it has no bytes yet.
- **`c.File` is for the app's own files,** which it shows as what they
  are, HTML as a page: a file someone uploaded is sent by their disk's
  route, which sends it sandboxed, as M16 has it, or by `Download`, to be
  saved.
- **A name a request gives is `FileFS`'s:** one part of a path can carry
  a slash, as `%2F`, so `..%2Fapp.db` reaches a handler as `../app.db`,
  which `File` would open, and an `fs.FS`, as `os.DirFS`'s or an
  `os.Root`'s, turns away, as a name that isn't one: a 404, as for a file
  that isn't there. The guide says so, with the example.
- **Not `http.ServeFile`,** which lists a directory, and answers a path
  ending in `/index.html` with a redirect: `File` opens the file and
  hands it to `ServeContent`, and one that isn't there is tug's 404, with
  the app's error page.
- **What doesn't seek goes as it's read,** through `Stream`, as a
  download of a response from another service does, and a file of an
  `fs.FS` that can't seek, as a zip's: no ranges, and its type by its
  extension or else its first bytes, read ahead. Content with a `Stat`, as
  a file, has its time for `If-Modified-Since`.
- **The handler closes what it opened:** `Download` reads `content` to
  its end, and leaves it open, as the `Open` that made it was the
  handler's.
- **Each write of a stream goes as it's made,** flushed, so a client that
  reads as it comes, a `fetch` of lines, gets each one. A writer of many
  small writes is buffered by whoever makes them, as `csv.Writer` is. A
  stream that writes nothing is an empty body.
- **An error once the body has started can't be an error page:** it goes
  to the log, and the connection is cut, with `http.ErrAbortHandler`,
  which `adapt` passes on to net/http, so the browser says the download
  failed, where it would save half a file as the whole. Before the first
  write, it's the `ErrorHandler`'s, as any handler's error is, without the
  `Content-Disposition`, as the error page isn't a file to save. A client
  that went away is no failure, and isn't logged.
- **An event's data is JSON,** always, as props are, for the page's
  `JSON.parse`, with a data line for every event, `null` for none, as the
  browser drops an event without one. Its name and ID are text on one
  line, and one with a line break is `send`'s error, as is an ID with a
  NUL, which the browser drops.
- **The headers go at once,** flushed, so the page's `EventSource` opens
  before the first event.
- **A comment every 20 seconds,** `:` alone, keeps a quiet stream open
  through the proxies in front of the app, which close a connection idle
  for a minute, as nginx and AWS's load balancers do unless told
  otherwise. With `Cache-Control: no-cache`, and `X-Accel-Buffering: no`,
  so nginx doesn't hold the events back.
- **A stream ends as the app shuts down:** `Shutdown` waits for the
  requests in flight, and one that never ends would hold it for all of
  `ShutdownTimeout`. The app has a context of its own, done as `Serve`
  begins to shut down, beside the one what `Go` runs has, and `fn`'s is
  done with it; `send` fails once it is. The browser's `EventSource`
  connects again, to an instance that's up, with the last event's ID in
  `Last-Event-ID`, for the app to go on from. A server the app didn't
  start, which calls `ServeHTTP`, has no shutdown of tug's, and its
  streams end with their clients.
- **`fn`'s error is `Events`'**, for the `ErrorHandler`, which logs it, as
  the response has started, unless the client went away, or the app is
  shutting down, which is how a stream ends.
- **Events come from where the app has them:** tug has no way yet to send
  one instance's event to the pages open on another. That's
  broadcasting, a milestone of its own, which this is the ground for.
- **Not WebSockets:** events go one way, the server's, which is what a
  page that follows work needs, over plain HTTP, which every proxy
  passes; the page sends with Inertia, as it always does. And the
  standard library has no WebSockets.
- **A download is a plain link,** `<a href>`, not Inertia's `<Link>`,
  whose visit expects a page, and shows anything else in a dialog.
- **`examples/inertia`'s CSV quotes a formula:** a cell of a title that
  starts as one does, with `=`, `+`, `-` or `@`, would run as one when a
  spreadsheet opened the file, and a `'` before it keeps it text, as
  OWASP has it.
- **Tests:** a file with a range, `If-Modified-Since`, one that isn't
  there, and a directory; a file of an `fs.FS`, and a name with `..` in
  it, as `%2F` carries it; a download's name in Vietnamese, with quotes, a
  line break or a path in it; content that seeks, with its time, and
  content that doesn't; a stream read as it's written, through a real
  server, with a client that gives up rather than wait, so a stream that
  isn't flushed fails its test rather than hang it; one that fails before
  its first write and after; events as `EventSource` reads them; events
  that can't be sent; a quiet stream's comments, in `testing/synctest`;
  a client that goes, and a stream the app's shutdown ends, through
  `Serve`; and in `examples/inertia`, the CSV, in Go and saved by the
  browser.

## M26 · Encryption — done

`APP_KEY` encrypts the session's cookie, seals two-factor secrets, and
signs links and tokens, each with a key derived from it for that alone.
An app had nothing to encrypt its own with: a token for another service
that a user connects, kept in a column, is there for whoever reads a
copy of the database, such as a leaked backup, and the one sealer tug
had, `auth.TwoFactor`'s, is for two-factor secrets, with their key.
Laravel has `Crypt`, with `APP_PREVIOUS_KEYS` for a key being rotated,
and `key:generate` for a new one. Released as v0.21.0.

- **Package `crypt`,** with no import of tug. `crypt.New(keys, purpose)`
  is a `crypt.Box`, whose `Seal` encrypts a value for keeping, with a key
  derived from the app's for that purpose alone, and whose `Open`
  returns it. The first key seals and each opens, so what an old key
  sealed opens while it's in `APP_PREVIOUS_KEYS`, and `Stale` says what
  to seal again with the new one, as `auth.TwoFactor`'s does.
- **Where a value belongs.** `Seal` and `Open` can be given what a value
  belongs to, as its table and row, `"users", "42"`: one copied to
  another row doesn't open there.
- **`auth.TwoFactor` seals as `crypt` does,** through `internal/seal`, in
  the form it had, so every secret sealed before opens as it did.
- **`tug key`** prints a new key, `base64:` and 32 random bytes, as
  `APP_KEY` takes it, for a deploy's secrets or a rotation, where the
  guide had `head -c 32 /dev/urandom | base64`.
- **The guide:** a page, Encryption: the app's keys, what each one seals
  or signs, package `crypt`, and rotating the key, step by step; and
  Accounts, Forms, the CLI, Getting started and Deployment where they
  meet it.

Choices made on the way:

- **A purpose, always,** as tug's own keys each have one, `tug session`,
  `tug two-factor` and `tug signed link` among them: a key for each is
  derived from the app's with HKDF, so a value sealed for one purpose
  doesn't open as another's, and a derived key that leaks gives away no
  other. A `Box`'s is derived with `tug crypt ` and its purpose, which
  none of tug's own begins with, so an app's purpose can't name one of
  them, and seal what tug would open as its own.
- **One way to seal, `internal/seal`,** which `crypt` and
  `auth.TwoFactor` share: AES-256-GCM under a key HKDF derives from each
  of the app's with an info, the first sealing and each opening, the
  nonce first, in base64url. `TwoFactor`'s info is `tug two-factor`, as
  it was, and its form the same, which a secret sealed by its code before
  shows, in a test that opens it. The session's cookie seals the same
  way, with its name bound to it, and keeps its own code: moving it was
  no part of this.
- **AES-256-GCM,** with a random nonce for each value, as the session's
  cookie has it: the same value sealed twice is two texts, and a text
  changed by a byte doesn't open. A sealed value is base64url, for a
  column, a cookie or a link.
- **What a value belongs to is checked, not kept,** as the session's
  cookie is sealed with its name: GCM's additional data. Without it,
  whoever can write the table can copy one user's sealed token into
  their own row, and the app would use it as theirs. It's any number of
  parts, `"users", "42"`, each after its length and a colon, as tug signs
  its links' parts, so that `"users42"` and `"users4", "2"` are others; a
  value sealed with no owner opens with none.
- **An error, not a panic,** from `crypt.New` for no purpose, no keys, or
  a key that isn't 32 bytes, as `session.New` has it: keys come from the
  environment. `Open`'s error is `crypt.ErrOpen`, whatever the reason, and
  a value that doesn't open isn't `Stale`. `TwoFactor`, which panicked for
  no keys, panics for a key that isn't 32 bytes too, where it derived from
  any length: a shorter key is a weaker one, and `session.KeysFromEnv`'s
  are 32.
- **Bytes in, text out:** a value is bytes, and a struct is the app's
  JSON first, as a job's payload is.
- **Not Laravel's format,** JSON of an IV, the AES-CBC text and an HMAC:
  a value moved from a Laravel app is opened there, and sealed again.
- **Jobs carry IDs,** as M8 has the starter's: a secret a job needs, it
  reads, sealed, from where the app keeps it. Not Laravel's
  `ShouldBeEncrypted`, which seals a payload with the secret in it.
- **No cookies of tug's:** what the app keeps in a browser, sealed, is in
  the session, and a cookie of its own, as a theme a script reads, is
  `http.SetCookie`'s, as a script can't read a sealed one.
- **`tug key` prints, and writes nothing:** production's key is set where
  the platform keeps its secrets, and `.env`, development's, has the one
  `tug new` wrote, which `newKey` now makes for both. A rotation is a
  deploy: the new key in `APP_KEY`, the old one first in
  `APP_PREVIOUS_KEYS`, and the old one dropped once what it sealed has
  moved. `session.ErrNoKey`, and the starters' `.env.example`, say to
  run it where they had `head -c 32 /dev/urandom | base64`, which the
  guide keeps for CI, where there's no tug.
- **Moving to the new key is the app's,** by `Stale`, as the starter
  moves its two-factor secrets as it starts: tug can't know where an app
  keeps what it sealed.
- **Tests:** a value sealed and opened, twice as two texts, and opened
  with a key since rotated, which `Stale` finds, and not once it's
  dropped; one changed in each of its bytes, and text that isn't one; one
  sealed for another purpose, and for another owner, its parts run
  together among them; a `Box` named for two-factor secrets, which opens
  none; a `Box` without a purpose or keys, or with a short key; seals at
  once; a two-factor secret sealed by the code before, opening; and `tug
  key`'s key, as `session.ParseKey` reads it. The guide's CI example lost
  an `APP_DEBUG` it hasn't needed since M19.

## M27 · API tokens — done

An app with an API, for its mobile app, a script or another service, had
no way to let a caller in but the session's cookie, which only a browser
keeps. Laravel's Sanctum gives each user tokens they make and revoke,
each with what it may do, which a request sends in `Authorization:
Bearer`. A token is a password for the API, and made, kept and checked
where a slip is a security hole, in `auth`. And an API that another
site's pages call needs CORS, which tug had none of. Released as
v0.22.0.

- **Tokens:** `auth.AccessTokens` makes a token, random, after the app's
  prefix, as `blog_`, and the hash the app keeps in its place; `Hash`
  finds a token sent by its hash, and `auth.BearerToken(r)` reads one
  from `Authorization`.
- **What a token may do:** its abilities, as `posts:write`, kept with it,
  which a route checks, `auth.Abilities`'s `Can`, and `*` for everything.
- **CORS:** `middleware.CORS(origins...)` answers the browser's preflight,
  and says which sites' pages may call the app, and with what.
- **The auth starter:** an `access_tokens` table in each database's
  layer; a settings page, API tokens, where a user makes one, named, with
  its abilities and an expiry, shown once, sees when each was last used,
  and revokes one; and an `/api` group, whose routes take a token, never
  the session, with `GET /api/user`, the user a token is theirs.
- **The guide:** Accounts, a section on the starter's API tokens and one
  on package `auth`'s, Routing, CORS and `CSRF`'s paths, and Deployment,
  `CORS_ORIGINS`.

Choices made on the way:

- **Kept as a SHA-256, not argon2id:** a token is 32 random bytes, which
  no one guesses, so a fast hash is enough, and one lookup by it finds
  the token, where a password's slow hash is for a secret people choose.
  The database keeps no token a copy of it could use.
- **A prefix of the app's,** so a token pasted where it shouldn't be, in
  a repository or a log, says what it is, and a scanner of secrets can
  look for it. It's letters and digits, and `AccessTokens` panics on
  anything else; the starter's is its name in them, `myblog` for
  `my-blog`, `TokenPrefix` in `tug new`'s data.
- **Two-factor secrets' base32, in lower case:** 52 letters and digits,
  which a double click selects whole, where base64's `-` and `_` would cut
  it. `Hash` is nil for what can't be one of the app's, another prefix, a
  length or letters that aren't a token's, which no lookup needs to find.
- **Shown once,** in the flash, as the recovery codes are, and as GitHub
  shows its tokens: the app keeps the hash alone.
- **The token alone, never the session:** an `/api` route reads the
  token, and no cookie, so another site's page can't borrow a login.
  `CSRF` lets `/api/` through, as `http.CrossOriginProtection` can, and
  CORS says which sites' pages may call it. `CSRF` kept its signature: an
  entry that's a path, `CSRF("/api/")`, is a pattern of `ServeMux`'s whose
  requests pass unchecked, and the rest are origins, as before; one it
  can't take panics.
- **A preflight is answered before any route:** an API's routes have no
  `OPTIONS` of their own, and a group's middleware runs for its routes
  alone, so `CORS` is the app's, and answers an `OPTIONS` from a site it
  names with a 204, the method and headers the browser asked for, and an
  answer the browser keeps for two hours, the most Chrome does. A
  request from another site passes as it came. `Vary: Origin`, unless it's
  `*`, and `Retry-After` exposed, for a limit's 429.
- **No cookies across sites:** CORS never allows credentials, as the API
  takes tokens.
- **What the API says:** a 401 without a token, or with one that isn't
  the app's, has expired or was revoked, with `WWW-Authenticate: Bearer`,
  as RFC 6750 has it, and a 403 that names the ability the token lacks, as
  JSON to a client that asks for it, as tug's errors are.
- **Last used, once a minute at most,** so an API's every request isn't
  a write. The last use and the expiry are Unix milliseconds, as the jobs'
  times are, which compare as numbers in every database.
- **A new password leaves the tokens be:** they're the user's to revoke,
  one by one, as GitHub's are. Deleting the account deletes them, with
  the table's foreign key.
- **An expiry, if the user gives one:** 30 days, a year, or none, as
  Sanctum's `expiration` has it; 30 days unless they choose.
- **No ability chosen for them:** the page's checkboxes start empty, and
  a token needs one, so a token gets what its user gives it and no more,
  and one there isn't is refused.
- **The page posts what it has,** with `router.post`, as the passkeys'
  dialog does, where Inertia's `<Form>` would need an array's name for
  its checkboxes; the expiry is a `<select>`, styled as the inputs are, as
  the starters have no select of shadcn's.
- **Limits by token:** each has 60 requests a minute, counted in the
  `throttles` table by its ID, with the starter's other throttles.
- **Tests:** a token found by its hash, and not by another; what can't be
  a token; a prefix that isn't letters and digits; `Authorization` as
  sent, and abilities; `CSRF`'s paths, and one it can't take; CORS's
  preflight, for a site named and one that isn't, `*`, none, and an
  origin that isn't one; and in the starter, on each database, a token
  made on the page and sent alone, its hash kept, one expired, one
  revoked, another user's, one without the ability, one refused an
  ability there isn't, the 61st request, its last use, the account
  deleted, the page asking for the password again, and CORS; and in each
  frontend, a token made, used, shown once and revoked.

## M28 · Broadcasting — done

`c.Events` sent a page the events its own instance had, and nothing of
another's: a post one instance saved, the pages open on the others didn't
hear of. Laravel broadcasts an event on a channel, through Reverb or
Pusher, and every page listening on it hears it, through Echo. tug does
it with no server of its own: the app's database carries an event
between the instances, as it carries the jobs, and `c.Events` takes it
to the pages. Released as v0.23.0.

- **Package `broadcast`,** with no import of tug. A `broadcast.Hub`
  publishes an event on a channel, as `posts` or `users.42`, and every
  subscriber to the channel, on any instance, gets it: `Publish(ctx,
  channel, name, data)`, and `Subscribe(ctx, channels...)`, which a route
  of `c.Events` sends on; `In(store)` publishes in the app's own
  transaction, and `Run`, which the app runs with `App.Go`, listens.
- **A store for them,** a `broadcast.Store`, `Publish` and `Listen`,
  which carries what one instance publishes to the others: none, for one
  instance, `broadcasttest.Memory` for tests, and the starter's database,
  Postgres's `LISTEN` and `NOTIFY`, and in SQLite and MySQL a table of
  what's new. `broadcasttest.TestStore` checks a store's promises.
- **Who may listen** is the app's: a channel's route checks its user may,
  as the starter's `/broadcasts` is the user's own channel.
- **The auth starter:** the page that asks to verify the email moves on
  once it's verified, in another tab or on another device, by an event on
  the user's channel, in each frontend; and `a.broadcasts`, for an event
  in a handler's transaction.
- **`examples/inertia`:** a post made, changed or deleted in one browser
  shows in the others: the archive reloads its page, and the list its
  stats, with `useEvents`, a hook of its own.
- **The guide:** a page, Broadcasting, and Pages, where one listens,
  Routing's events, Accounts, Testing and Deployment.

Choices made on the way:

- **Over server-sent events, as M25 has them:** not WebSockets, nor a
  server of its own, as Reverb is. A page's requests carry what it says
  back.
- **At most once:** an event reaches the subscribers there are as it's
  published, and nothing is replayed. A page that wasn't following, or
  that connects again after it, reloads its props, which have what the
  event said: the starter's page and the example's reload as their
  `EventSource` opens again.
- **A subscriber that falls behind is closed,** with 16 events it hasn't
  taken, rather than hold the others up, or lose an event and go on: its
  stream ends, and its page connects again and reloads. When the store
  stops listening, as a connection drops, `Run` closes every subscriber,
  as each may have missed one, and listens again, after a second,
  doubling to a minute.
- **The app's database carries it,** as it carries the jobs: Postgres's
  `NOTIFY`, which every listening connection gets as the transaction that
  sent it commits, and elsewhere a table, which each instance reads every
  quarter of a second, from its newest row as it starts, and which a
  job, `prune-broadcasts`, rids of what's a minute old every minute. Not
  Redis.
- **With what it's about, or not at all:** `Hub.In` publishes through a
  store of the app's transaction, the starter's `a.broadcasts.in(tx)`, as
  `Kind.In` pushes a job in one: a `NOTIFY` goes as the transaction
  commits, and a row is there as it commits.
- **MySQL's IDs out of order:** MySQL hands out an ID as a row is written,
  not as it commits, a rolled-back row's never comes, and a server that
  counts by more than one, as one of several primaries, leaves some out.
  So an ID below the highest read is waited for, 10 seconds from when it
  was first missed, and then passed over, and each event is handed on
  once. SQLite writes a transaction at a time, and its `AUTOINCREMENT`
  keeps an ID from coming again once its row is pruned, so its IDs come
  in the order they commit.
- **An event says what changed, not the whole of it:** a `NOTIFY` holds
  8000 bytes, so the hub refuses an event over `MaxEvent`, 7000, its
  channel, name and data together, whatever the store, and a page
  reloads what it shows.
- **One listener an instance,** the hub's, which hands each event to its
  own subscribers, where a connection each would take one from the pool
  for every page open. Postgres's is a connection taken out of the pool
  as long as it listens, and dropped after, as one that `LISTEN`ed is no
  use to anything else.
- **Channels are names,** the app's, and a private one is a route that
  checks: no protocol of their own, as Echo's `/broadcasting/auth` is.
  The starter's `/broadcasts` takes no channel from the request: it's the
  user's own, `users.` and their ID.
- **The verify page's event is a nicety:** the email is verified whether
  the page hears or not, so a publish that fails is logged, not the
  request's error, and the page moves on as it's next reloaded.
- **The example's list is left as it is:** its pages, which scroll, merge
  by ID, so a reload would keep a post that's gone, and fetch the page in
  view where a new post goes on the last. The archive, whose page a
  reload replaces, shows a post where it falls, and the list reloads its
  stats.
- **Tests:** `broadcasttest.TestStore` on the memory store and the
  starter's, in each database: every listener hears, its own too, in
  order, nothing from before it listened, events published at once each
  once, one of `MaxEvent` bytes whole, and `Listen` ending with its
  context; the hub's channels, a subscriber that falls behind, one whose
  context ends, what it can't publish, an event the store carries that
  isn't one, and `Run` listening again; in the starter, an event in a
  transaction that rolls back, which no one hears, one that commits after
  a later one's, on Postgres and MySQL, two instances on one database,
  the verify page's event, a guest turned away, a user's stream that
  carries their channel alone, and the table pruned; the example's
  stream of posts made, changed and deleted; and in the browser, the
  starter's verification in another tab, in each frontend, and
  `examples/inertia`'s post in another browser.

## M29 · The queue, further — done

A kind's jobs shared the queue's workers, with nothing to hold them back
but one at a time for each value: a hundred photos to resize took every
worker, and a newsletter's ten thousand mails went as fast as the workers
took them, past what the mail provider allows a second. And a job that
failed for good was logged, with nothing else done about it, where a job
of Laravel's has a `failed` method, which marks what it was about.
Released as v0.24.0.

- **At most so many at once:** `queue.AtOnce(n)`, an option of a kind's:
  no more than n of its jobs run at once, on all the instances.
- **At most so many a time:** `queue.Rate(limiter)`, as `tug.Limit` takes
  one: a kind's jobs start no faster than the limiter lets them, as an
  `auth.Throttle` on the starter's table counts them on every instance.
- **When a job fails for good:** `queue.OnFail(fn)`, a kind's: `fn` gets
  the job's value and its error once the job is kept as failed, to mark
  what it was about, or to tell someone.
- **Stores:** `queue.AtOnceStore` and `queue.HoldBackStore`,
  `queuetest.TestStore`'s promises for them, and the starter's claims in
  each database.
- **The guide:** Background jobs.

Choices made on the way:

- **On all the instances:** a limit on each would grow with them, where
  a limit is what a resource, a CPU or a provider, can take.
- **The claim counts,** as it passes over a `OneAtATime` job while one of
  its value is held: a job of a kind with n held waits. The job carries
  its kind's limit, `Job.AtOnce`, in an `at_once` column, as a
  `OneAtATime` job carries its key, so the claim needs nothing but the
  job, and every held job of the kind counts, one pushed before the kind
  had a limit too. In Postgres and MySQL, a claim takes the kind's
  `job_locks` row before it counts, the row whose key is empty, as no
  job's is, after its key's row, as claims at once would otherwise each
  find room.
- **A rate through a `Limiter`,** the `Try` that `auth.Throttle` has, so
  the queue imports no `auth`, and counts where the throttles do: tried
  by the kind's name, for each job as it's claimed.
- **A job held back isn't an attempt:** it goes back as it was before its
  claim, through a `HoldBackStore`'s `HoldBack`, its attempt taken back
  and its key given back, due as it was, so it keeps its place. And its
  whole kind is held back until the limit lets one start, in a
  `held_kinds` table, which the claim checks: with the job alone held
  back, the newsletter's thousands would each be claimed and refused in
  turn, many a second on every instance, where now one is, each time the
  limit is up.
- **A limiter that fails holds the job back** for 10 seconds: the
  throttles' store is the database, which is down, and the job neither
  runs past the limit nor loses an attempt.
- **`OnFail` runs once,** after the store has kept the job as failed, on
  the instance that ran it, with a context of its own, done after the
  kind's `Timeout`; its own error, and a panic, go to the log. It's
  `OnFail[T]`, whose type `Handle` checks is the kind's, as an `Option`
  has none; a job that failed as its value didn't fit has none to give
  it, and it isn't run.
- **An `AtOnce` kind's job wakes the queue as it ends,** as a
  `OneAtATime` kind's now does too, where it waited for the next poll: the
  next of its kind, which the claims passed over, runs at once. Two at
  once of jobs of 200 ms run ten a second, not two.
- **`Drain` stops once its context is done:** a Store in memory ignores
  it, and a job held back again and again would have it claim for ever.
- **MySQL counts the kinds held back,** where the others say `NOT
  EXISTS`: MySQL makes a `NOT EXISTS` beside the claim's other conditions
  a join, whose jobs it sorts, locking every one it reads, so the claims
  beside it found them all locked. `TestStore`'s claims at once found it.
- **Not chains or batches,** as Laravel's `Bus` has: a job that pushes
  the next when it's done is a chain, and a batch needs a table of its
  own, with nothing yet asking for one.
- **Tests:** the limits on the memory store and the starter's, in each
  database, with claims at once, as from two instances: a kind held to
  its `AtOnce`, taking the next once one is done, put back, failed or
  lost, with other kinds beside it and a job without a limit counted; a
  job held back claimed again at its time as it was, its kind held and
  other kinds claimed, its key given back unless another has it, and a
  late hold back that leaves the job alone. In the queue, jobs at once up
  to `AtOnce`, the next as one ends with no poll to wake it, and other
  kinds beside; a rate that holds back, its limiter tried once a job, the
  attempts kept, on two instances, and a limiter that fails; `OnFail`
  with the value and the error, once, after the store kept the job, its
  error and its panic logged, a value that doesn't fit, and its type
  checked. In the starter, a rate through its throttles table, with the
  job's attempts and the kind's hold, and the held kinds pruned; a kind
  with neither, as before, in the rest.

## M30 · Authorization — done

tug said who's logged in, and nothing of what they may do: each app wrote
its checks its own way, and its own 403s, and a page that hid a button its
user might not press asked its handler for a flag of its own. Laravel's
gates say what a user may do with a thing, `authorize` turns a no into a
403, and an Inertia page gets what its user may do as props. And the auth
starter's users were all alike, so the jobs that failed for good were
listed by its binary's command alone: a page for them waited, in
Background jobs, for someone who may see every user's jobs. Released as
v0.25.0.

- **Abilities, in package `auth`:** `auth.NewAbility`, what a user may do
  with a thing, as edit a post: a check of the user and the thing that
  says yes, or no, and why not with `auth.Deny`. `Can` asks, and `Check`
  returns the no as an error, an `*auth.Denial`, "you may not edit this
  post", for the handler to return.
- **A no is a 403:** tug answers an error that says its status with it,
  and its message, as it does a `*tug.HTTPError`: the error page in a
  browser, and JSON for an API.
- **Before the abilities:** an `auth.Gate`, whose `Before` answers every
  ability made with it first, as an admin may do anything, or a suspended
  account nothing.
- **On the page:** what its user may do, in props of its own, `can`, so
  the page shows the buttons its user may press, and the handler checks
  again when one is.
- **The auth starter:** admins, whose `admin` column the `admins`
  command sets, `./blog admins add ann@example.com`, and a page for them,
  `/admin/failed-jobs`, of the jobs that failed for good, with their
  errors, which runs them again, as the `jobs` command does. They were
  taken out in v0.39.1, at the owner's ask ([Decisions](#decisions)).
- **The guide:** a page, Authorization; Accounts, the admins; Routing,
  the errors that say their status; and Background jobs, the page.

Choices made on the way:

- **In `auth`,** beside the logins, with no idea what a user is: an
  ability is generic over the app's user and the thing, both the app's
  own types, `*auth.Ability[*User, *Post]`, which the check's types say.
- **Abilities are values,** `var editPost = auth.NewAbility(...)`, used
  where they're checked, where Laravel's gates are names in strings: a
  mistyped one doesn't compile. `NewAbility`, as `Ability` is the type's
  name.
- **A check is `(bool, error)`:** most say yes or no, `p.Author ==
  u.ID`, and one that says why returns `false, auth.Deny("the post is
  locked")`; any other error is a failure, a 500, as a query that fails
  isn't a no. `Can` returns the failure as its error, and never counts
  it a yes.
- **Policies are the app's:** the abilities over one type are a struct of
  them, or a file of them; Go has no discovery by name to hang a
  convention on.
- **The no says why,** to the person who gets it: the check's reason when
  it gives one, or else "you may not" and what the ability is.
- **A guest may do nothing an ability names:** the zero user, a nil
  `*User`, is a no, with neither the gate nor the check asked, so a check
  reads its user without looking for nil.
- **By its status, not its type:** tug answers an error with a
  `StatusCode() int`, as auth's no has, so `auth` imports no tug, as the
  core imports no `auth`; from 500 up, with the status's text, as the
  error's own words may not be the client's.
- **The gate's `Before` is `(bool, error)` too:** true lets the user do
  anything, a `Deny` nothing, and false leaves it to the ability.
- **`can` is shared,** what's the app's as a whole, for the header's nav,
  worked out with `auth` as each page is rendered; what's one thing's
  goes in its page's props.
- **One admin column,** not tables of roles and permissions: an app with
  roles checks them in its abilities. The command is `admins`, with
  `add` and `remove`, and a list, as `jobs` is, rather than a `users`
  command of one verb.
- **The admins' page asks a verified email** too, as the dashboard does,
  and a job run again from it wakes the queue, where the command's waits
  for the next poll of the app that serves.
- **Tests:** an ability's yes, no and why, a reason left empty, the gate
  before it, a failure that isn't a no, and a guest, whom neither is
  asked; errors that say their status as text, JSON and the error page,
  wrapped too, and a server error's words kept back; and in the starter,
  the admins command, the page refused to a guest and a user, and not in
  their `can`, and an admin's, its list, a job run again, and again, and
  all of them; and in the browser, in each frontend, a user's 403 and an
  admin, made by the command, finding the page in the header.

## M31 · Notifications — done

An app tells its users what happened to their account or their work: a
passkey added, a report ready, a reply. The auth starter mailed the few it
had, so a user who didn't read the mail saw nothing in the app, and the
owner of an account whose email was changed heard nothing at the old
one. Laravel's notifications go by mail, into the database, where the app
lists them, and to the pages open, each by the channels it names. tug had
each part, mail, the queue, the database's stores and broadcasting, and
the auth starter puts them together. Released as v0.26.0.

- **Kept for the user:** a `notifications` table in each database's
  layer, of a notification's kind, its data as JSON, and when it was made
  and read, kept in the transaction that makes the change it tells of.
- **Told at once:** published on the user's channel as the transaction
  commits, so the header's bell counts it without a reload.
- **And mailed,** by a job pushed in the same transaction, made from the
  notification as it runs.
- **A bell and a list:** the header's bell, with the unread count, a
  shared prop, `bell`; a page of the user's notifications, the newest
  first, 20 at a time, each with its line and its link; and marking them
  read as the page shows them.
- **The account's changes:** a new password, in the settings or by a
  reset, a new email, told at the old one too, two-factor logins turned
  off, a passkey added and an API token made: each a notification and a
  mail, so the owner hears of a change they didn't make.
- **`mailtest.Outbox.NextTo`,** the next mail to an address, as a change
  that mails two addresses mails them in any order.
- **The guide:** Accounts, a section on notifications; Testing, `NextTo`;
  and Broadcasting.

Choices made on the way:

- **The app's code, not a package:** its kinds, their text and their
  channels are the app's, on tug's mail, queue and broadcast, as its mail
  is: `notices`, in `notifications.go`, a line, a page and a mail for
  each, and `a.notify`, what a handler calls.
- **Kept, then told:** in the transaction with the change, so a
  notification of a change that rolled back is never shown, mailed or
  heard. So the changes that wrote on their own now write in one: a new
  password, a reset, two-factor logins turned off, a token made.
- **One mail job for them all,** `notification-mail`, which carries the
  notification's ID, and makes the mail from it as it runs. The passkey's
  mail, a job of its own, is its notification's now, in the same words.
- **The line at read time,** from the kind and its data, in the reader's
  language, `c.T`: a notification outlasts the language it was made in.
  Its mail is in the app's words, as the rest of its mail is.
- **The old email hears of a new one,** as the address the owner may
  still read, with a link to log in; the new one gets its link to verify,
  as before.
- **Read as the list shows it,** by the range of the IDs it shows, which
  a notification made since is past: no button, as the bell's count drops
  as the page renders, and a dot says which were new to it.
- **A kind the version doesn't have is still shown,** with a line of its
  own, and marked read: left out, it would shorten a page, which
  `SimplePaginate` takes for the last, and stay in the bell for good.
- **The bell is shared as `bell`,** and the page's list is `list`, as a
  page's prop of a shared one's name would hide the shared.
- **One connection a page:** `listen`, in `resources/js/lib/broadcasts.ts`,
  shared by all three frontends, keeps one `EventSource` for whatever
  listens, the bell, the list and the verify page, and calls each
  listener as its event comes and as the connection is made again. The
  verify page reloads on `verified`, as its handler sends a verified user
  to the dashboard.
- **What comes in the flash, the page keeps:** the bell's reload is a
  visit, and empties the page's flash, and a token's own notification
  rings it: the new token showed for a moment, then went, as CI's browser
  suite caught. The tokens page and the recovery codes keep what came
  until the page is left, rather than the bell's count coming apart from
  the page's props.
- **The bell waits for a visit in flight,** since v0.31.1: a run of CI's
  browser suite caught it after v0.31.0, two toasts of "Two-factor logins
  are off.": the change notifies, and the bell's reload, when the event
  came as the form's visit was still loading the page it goes back to, ran
  beside it, as Inertia's reloads are async, so both read the session with
  the flash the form left, and both showed it. `listen` holds its
  listeners' reloads while a request of Inertia's is in flight, counted
  from the `inertia:start` and `inertia:finish` it fires on the document
  for each, and runs each once the last finishes. The flash can't be kept
  from it on the server: the two requests carry one cookie.
- **A partial reload leaves the flash,** since v0.33.1: the bell's wait
  is in its own tab, and a run of CI's browser suite caught it across
  two, after v0.33.0: a token made in one tab rang the bell of the
  other, whose reload, as the first tab's redirect loaded its page, read
  the session with the new token as that did, and showed it there. A
  partial reload of the page it renders shows none of the session's
  flash, or a form's errors, and `Session.Pass` writes no cookie for a
  request that changes nothing, so the flash is there for the page it
  was left for, whichever comes first, and shown once: a reload that
  kept it, by reflashing, would bring it back as the cookie it wrote
  came after the page's.
- **Kept a while:** a notification read over 90 days ago goes, by a
  scheduled job, `prune-notifications`, every night.
- **Not each user's choice of channels yet:** each kind has its own.
- **Tests read mail by address** where two can come at once: `NextTo`,
  which takes the next mail to an address, and leaves the others for
  `Next`. And a test that claims jobs of its own stops the app's queue
  first, `stopQueue`, as the admins' test of M30 didn't, and now and then
  lost its job to the queue, which runs beside it.
- **Tests:** each change's notification, in the list, the bell and the
  mail, the new email's at the old one; one whose change was rolled back,
  never kept; one heard on the user's channel; the list, the user's own,
  the newest first, a page at a time, marked read as shown, with a kind
  long gone; the prune, and its schedule; `NextTo`, taking one and
  leaving the rest; and in the browser, in each frontend, a token made in
  another tab ringing the bell, and the list showing it read, and a new
  token and the recovery codes still shown as it rings.

## M32 · Security headers — done

A page tug serves says nothing of what a browser may do with it: be put
in another site's frame, send its whole URL to the next site as the
Referer, or run a script it didn't bring. An escaping template stops most
injected scripts, and a Content-Security-Policy stops the rest, but only
once every script the app runs carries the response's nonce, which is
hard to add to an app that has grown. Rails sets the headers and helps an
app write a policy with a nonce; Laravel leaves both to packages.
Released as v0.27.0.

- **`middleware.Headers`:** the headers every response carries:
  `X-Content-Type-Options: nosniff`, a `Referrer-Policy`, a
  `Cross-Origin-Opener-Policy`, no framing by other sites, and
  `Strict-Transport-Security` over HTTPS.
- **A Content-Security-Policy with a nonce:** a new one for each
  response, which the root template's scripts carry, `{{ .Nonce }}`, as
  Vite's tags and the page's head from SSR do, so the app's own scripts
  run, and no others.
- **Report-only first:** the policy as
  `Content-Security-Policy-Report-Only`, with a route that logs what it
  would have blocked, for an app to see before it enforces.
- **The starters** send both, the appearance script in their `app.html`
  with the nonce, and `tug dev` lets Vite's dev server in.
- **The guide:** Deployment, a section on them; Pages, the root
  template's nonce; Routing, the two middlewares; and SSR, Files and
  Accounts, what's theirs.

Choices made on the way:

- **Middleware, as the rest is,** with no import of tug: two, `Headers`
  and `CSP`, each with a config of its own, as the policy has its nonce,
  its reports and its sources, and an app may send the headers without
  it.
- **The nonce in the request's context,** which inertia hands the
  template: in `internal/nonce`, which `CSP` sets and inertia reads, as
  neither imports the other, the way `internal/rw` is shared;
  `middleware.NonceFrom` is the app's.
- **Scripts by nonce, with `'strict-dynamic'`,** as the modules Vite's
  entry loads carry none; not hashes, as a template's scripts change.
- **Vite's tags take the nonce first,** `{{ vite .Nonce
  "resources/js/app.tsx" }}` and `{{ viteReactRefresh .Nonce }}`, as a
  template's function can't see the request. A template from before,
  whose first argument is an entry, is an error that says to pass
  `.Nonce` first, rather than tags that load nothing; an app without a
  policy passes `""`, and its tags have no nonce. The styles' links carry
  none, as `style-src` takes none.
- **Styles as they are:** shadcn's components and Inertia's progress bar
  set styles inline, and an injected style does little a script can't;
  `style-src` allows them.
- **Reports by `report-uri`,** which every browser sends as it happens,
  answered by `CSP` itself, before any route and `CSRF`, as `CORS`
  answers a preflight, and logged as a warning, leaving out what the
  browser left empty; not `report-to`, which Chrome alone sends, batched,
  and to HTTPS alone.
- **The policy, beyond the plan:** `data:` images and fonts, as the
  starters' favicon and Vite's small fonts are, and `blob:` images, for a
  photo shown from the file chosen; `object-src 'none'`; `base-uri
  'none'`, as a `<base>` would send the paths of the scripts that carry
  the nonce to another site; `form-action 'self'`; and `frame-ancestors
  'self'`, with `X-Frame-Options` for a policy that's report-only.
  `Sources` adds to a directive, as a payment provider's frames.
- **The headers:** `Referrer-Policy: strict-origin-when-cross-origin`,
  the origin alone to another site; `Cross-Origin-Opener-Policy:
  same-origin`; and HSTS for a year, without preload, a promise to the
  browsers that's slow to take back, and without `includeSubDomains`, one
  about hosts not the app's. It goes when the app says it's served over
  HTTPS, as an https:// `APP_URL` says in the starters, as the session
  cookie's `Secure` does, behind a proxy that ends TLS.
- **The SSR head's scripts get the nonce,** as a `<Head>`'s script runs in
  the browser, where Inertia makes it from a script with the nonce: in
  the page the server rendered, the nonce alone lets it run. The page
  object is data, and runs as no script.
- **The starters enforce the policy,** as their scripts all carry the
  nonce, and report to `/csp-reports`; report-only is for an app that has
  grown. `tug dev` needs nothing of its own: the policy asks Vite's
  `DevServer`, at each request, as the tags do.
- **Images from the app's disk:** S3's origin, when the files are there,
  as the auth starter's photos are links to it: `(*storage.S3).Origin()`,
  the address its links are at, added to `img-src`.
- **`examples/inertia`** sends both too, and its test finds the header's
  nonce on its scripts.
- **Not yet:** a `Permissions-Policy`, Trusted Types, or styles by nonce.
- **Tests:** each header, on every status, HSTS only when asked for, and
  a handler's own; a nonce for each response, which `NonceFrom` reads;
  the policy's directives, report-only, the sources added, and the dev
  server's; a report logged, in either mode, and what isn't one turned
  away; the settings `CSP` can't send, which panic; the template's nonce,
  and the scripts of the head from SSR, but not the page object; Vite's
  tags, built and from the dev server, with the nonce, and a template
  from before refused; S3's origin; a page, JSON, a file, an error and a
  404 through tug, with the headers; the example's scripts with its
  header's nonce; each SSR app `tug new` makes, served, its scripts with
  the nonce; and in the browser, in each frontend, the headers on a page
  and a 404, a script the page didn't bring blocked, its report in the
  app's log, and every other test's pages with nothing blocked.

## M33 · Migrations — done

The auth starter's tables are a list of SQL steps in its `db.go`, one list
for each database, which the app runs as it starts, counted in SQLite's
`user_version`, or a `schema_version` table. An app adds a table of its
own as a step at the end of the list, in Go; two branches that each add
one both make the next step, and a database that ran one branch's counts
it as run, whichever step takes its place in the merge; and nothing says
which steps a database has, or makes the next one. Laravel's migrations
are files, named for when they were made, which `make:migration` writes,
`migrate` runs, and `migrate:status` lists; Rails' are too. Released as
v0.28.0.

- **Migrations are files:** `migrations/`, a `.sql` file each, named for
  when it was made, as `20261001093000_create_posts.sql`, embedded in the
  binary, as `lang/` is, and each run once, in its name's order.
- **Package `migrate`:** runs the files that haven't run, with no import
  of tug, and no SQL: a Store, the app's, keeps which have run, takes the
  lock that has instances take turns, and runs a file and records it
  together, where its database can. `migratetest.TestStore` has a Store's
  promises as tests, as the other packages have theirs.
- **The commands:** `tug migrate new create_posts` writes a new file, and
  the app's binary runs what hasn't run, `./blog migrate`, and lists what
  has, `./blog migrate status`, commands the starter adds with
  `app.Command`.
- **Undoing the last one:** a file may end with a part that undoes it,
  after a `-- down` line, which `./blog migrate down` runs, for the file
  just written that isn't right yet.
- **The starter's own** are files: each step its layers have in `db.go`
  now, in the order they have them; and each layer has a Store, in its
  database's SQL. An app made before carries on: the steps its
  `user_version` or `schema_version` counts are the files it has run.
  Since v0.39.1, a file for each table, and no count taken over
  ([Decisions](#decisions)).
- **Still as the app starts,** as now, and by the command for a deploy
  that runs them first, and for a person to see where a database is.
- **The guide:** a page, Migrations; Accounts, the database; Deployment;
  the CLI, `tug migrate`; and the READMEs.

Choices made on the way:

- **M6's choice reopened, at the owner's ask:** the migrations were the
  starter's own code, a list in `db.go`; they're files an app adds, which
  a package of tug's runs. M17's holds: tug has no SQL, and a Store in
  each database's layer keeps what's run, as the jobs' Store does.
- **Files of SQL, not Go:** a migration is SQL, which a person and the
  database's own tools read. A change of data that SQL can't make is a
  job, or a command of the app's.
- **Named for when they were made,** to the second, in UTC, so two
  branches' files don't take one number: each runs, in its name's order,
  whether a later one ran first or not, as Laravel's and Rails' do. The
  starter's own are named for the commits that added their steps, and
  Postgres's and MySQL's first five, from M17's, a second apart.
- **What's run is kept by name and a hash of its SQL,** the part before
  `-- down`, with its lines ending as Unix's, so a file saved on Windows
  is the same: a file changed after it ran stops the next run, before any
  runs, and says which. One that ran but that the files don't have, as a
  newer version's, is left alone, as an old instance of a deploy runs
  beside the new ones.
- **A file is one transaction,** where the database has them for changes
  to tables, SQLite and Postgres, with its record, and a Store's `Run`
  looks again there whether it has run, as SQLite has no lock for the
  instances to take turns under. MySQL commits each such statement on its
  own, so its Store runs a file a statement at a time, split where a line
  ends in `;`, and keeps the one under way, as `schema_version`'s
  `running` did: a crash, or a later statement that failed, stops the
  next run, saying which; a first statement that failed did nothing, and
  leaves nothing. Postgres's instances take turns under an advisory lock,
  MySQL's under `GET_LOCK`, each on one connection.
- **Down for the last one alone,** the name that comes last, when its file
  says how: a step just written is put right, and run again. A migration
  that ran long ago is changed by the next one. The starter's own have no
  down part.
- **The migrate command runs them itself,** where every other run of the
  binary, the server and the other commands, runs them as it starts:
  `main` leaves them to it, `migrating`, so `./blog migrate` in a deploy
  says what it ran, and a new database's status says none has.
- **The count of an app made before is taken over** under the lock, as
  the first start of the new version: the files it counted recorded as
  run, and the count dropped. More counted than there are files is an
  app's own steps, which go in files of their own first.
- **Opening waits its turn,** found by the test of instances starting at
  once: SQLite's `busy_timeout` comes before its `journal_mode`, and a
  new file, whose log the first open makes, is opened again while SQLite
  turns an instance away, as two making it at once can't each wait for
  the other; SQLite's migrations table is made in a transaction that
  takes the lock first, as a statement that reads, then writes, fails at
  once when another wrote meanwhile. Postgres's and MySQL's `openDB`
  connects, so a server that isn't there is said as the app starts, with
  compose's hint, as the migrations' first query said it before.
- **`tug dev` builds again** when a migration is written, which the app
  runs as it starts; a file with no SQL yet stops it, saying which.
- **Tests:** the files loaded in order, split at their down part, and a
  name or a file refused; the run in order, under the lock, a changed
  file stopping it before any runs, a newer version's left alone, a
  failure stopping the rest; down, the last by name, and none that can't;
  the status, and the command; `tug migrate new`'s file, in UTC, a taken
  second, and no `migrations/`; `TestStore`, on each database's table; the
  starter's migrations run once, beside a newer version's, and by four
  instances at once; eight instances opening a new SQLite file at once;
  an app made before, at this version and three steps before, and with
  its own steps not in files; on MySQL, a later statement that failed, a
  migration stopped in its down part, and a step of an app made before
  under way; the command; and the binary's `migrate`, on a new database,
  which runs them itself, and its `jobs`, which runs them as it starts.

## M34 · Hooks for metrics — done

A deployed app's metrics, how many requests it answers, how slowly, and
which fail, by route, and how its jobs go, by kind, are counted by a
client of its monitor's, Prometheus's own Go client, OpenTelemetry's, or
a platform's agent, from what the app sees. Two things it can't see from
outside tug. Which route answered: `ServeMux` keeps the pattern on the
request it's handed, a copy the middleware in between made, so the app's
own middleware, around the router, never has it, and `middleware.Logger`
logs the path, which has as many values as the app has posts. And how
each job went: a handler the app wraps sees its own error, not what the
queue made of it, whether the job runs again, failed for good, or was
held back by its kind's rate, nor how long it waited to run. tug gives
the app both, and leaves the counting to the client it picks: Phoenix
emits events for its reporters to count, and Laravel's Pulse is a
package of its own. Released as v0.29.0.

- **The route that answered:** `tug.RouteOf(r)`, the route that answered
  `r`, as `GET /posts/{id}`, for the app's own middleware, around the
  router, to read once the handler has run: a request's label, with as
  many values as the app has routes.
- **In the log:** `middleware.Logger` logs the route beside the path.
- **How each job went:** `queue.Config`'s `Observe`, a function the
  queue tells as each run of a job ends, a `queue.Ran`: its kind and
  attempt, whether it's done, runs again, failed for good, or was held
  back by its kind's rate, how long it ran, and how long it waited past
  its time.
- **The guide:** Deployment, a section on metrics, with the two hooks
  counted by Prometheus's own Go client in the app, the requests by route
  and the jobs by kind; Routing, `tug.RouteOf`; and Background jobs,
  `Observe`.

Choices made on the way:

- **Hooks, not a package of metrics:** counting, and the format a monitor
  reads, are a client's of the app's choosing, which tug has nothing to
  add to, and an app that takes Prometheus's, with its modules, does so
  in its own `go.mod`, not tug's. Each hook is of use without metrics
  too: the log has the route, and a trace both.
- **`RouteOf`, not `Route`,** which is already the type of a route. It
  says the route as its `String` does, as it was added, `ANY` for a route
  of any method, and without the `{$}` tug adds to a path that ends in a
  slash, which `String` now leaves out too.
- **The route by context, where it's needed:** as a request reaches an
  App with middleware of its own, before it, tug puts a place for the
  route in its context, which the router fills in, so that middleware
  reads it after the handler, whatever copies of the request were made in
  between. That's a copy of the request, and the place, one allocation, a
  context of its own: 2 allocations and about 90 ns a request, which an
  App with no middleware, as the benchmark's, doesn't pay, as only
  middleware outside the router needs it. Inside the router, `RouteOf`
  reads the place, or with none, the pattern `ServeMux` keeps.
- **A route answers as it's matched,** before its own middleware and its
  group's, so a redirect to log in that a group's middleware sends is the
  route's.
- **A miss has no route:** a 404, a 405, or a redirect to the path
  without its trailing slash, which the catch-all answers, has "", for a
  metric to count as it likes. An app's own route of everything is a
  route.
- **What the queue made of it:** `Done`; `Retried`, after its backoff, as
  a job stopped with the queue is too; `Failed`, at its last attempt or
  by a `Permanent` error; or `HeldBack` by its kind's rate, which isn't an
  attempt, and is the attempt it would have been. `Took` is the
  handler's time alone, not the rate's check before it, and `Waited` is
  from the job's time to its claim, which a job held back waits through
  too. An `Outcome`'s `String` is a metric's label: `done`, `retried`,
  `failed`, `held back`.
- **Told once the Store has kept it,** in the worker that ran the job, so
  `Observe` is quick, as a client's counter is, and `queue` imports
  nothing of a monitor's. A run the Store couldn't keep isn't told: the
  job runs again, and that run is. A panic of `Observe`'s goes to the
  log, as `OnFail`'s does, and the worker goes on.
- **The starters change nothing** but what their log lines have: a route
  of `/metrics`, and its token, would be in every app made, for a monitor
  the app may not have.
- **Tests:** the route read by the App's middleware once the handler has
  run, and not before, through a middleware that copies the request, for
  the home page, a path ending in a slash, a route of any method, HEAD of
  a GET route, a group's own page and its routes, and a route whose own
  middleware answers; none for a 404, a 405 and a redirect to the path
  without its slash, nor for a request that came through no App; a
  handler's own route, with and without the App's middleware, and in the
  ErrorHandler of a miss, none; an app's route of everything; the log
  line's route, and none when no route answered or the request came
  through no App; and each way a job's run goes, told once with its kind,
  attempt, error, and the times it ran and waited, a run held back, a run
  the Store couldn't keep, not told, and an `Observe` that panics.

## M35 · Inertia DevTools — done

An Inertia page's props come from the server, and the browser can't say
which were shared, deferred, merged or kept once, nor which route and
handler rendered the page, and where. Inertia's DevTools, a panel of the
browser's own, as an extension, records each visit, the client's side of
it paired with what the server says of it, by a protocol each server
adapter implements, Laravel's being the reference. tug's adapter is its
own, so the server's side is tug's to write, for `tug dev`, where an app
is made. Released as v0.30.0, and with the route's action made right,
as v0.30.1.

- **Recorded under `tug dev`:** each response says its entry's ID and
  batch, `X-Inertia-Devtools-Id` and `X-Inertia-Devtools-Parent-Out`, and
  a first visit's page carries the ID in a tag, for the panel to find
  before any visit; the request's tab, visit, batch, and whether it's a
  deferred prop's or a poll's, come in the extension's own headers.
- **An entry:** the request's kind, as the protocol names them
  (`initial`, `navigate`, `partial`, `deferred`, `poll`, `prefetch`,
  `precognition` or `http`), its method, URL, status, redirect and time;
  its headers and bodies, the page object for an Inertia response; each
  prop's type, as the protocol has it, `defer` with its group, `merge` and
  `scroll` with their direction, `once`, `optional`, `always`, shared or
  not, and where, and rescued; the props' values; the route, its path and
  name, and the app's function that answered, and where it's defined;
  where the page was rendered, and the page's file.
- **The panel's two endpoints:** `GET /_inertia/devtools/entries`, the
  newest first, by component and kind, a part at a time, and
  `GET /_inertia/devtools/entries/{id}`, as the protocol has them.
- **The guide:** Pages, a section on the DevTools; Routing, `DevTools` in
  the Config; Deployment, `TUG_DEV`, to leave unset; and the CLI, `tug
  dev` and `.tug`.

Choices made on the way:

- **In development alone:** on when `tug dev` runs the app, by
  `TUG_DEV`, through `Config.DevTools`, which `ConfigFromEnv` sets; off in
  the binary a deploy runs, where nothing is recorded, no header is sent
  and the endpoints aren't there, and each hook is a nil check, so the
  benchmark of a request is as it was, three allocations. No gate for a
  deployed app's developers, which would need the app's own logins.
- **Kept in files:** `.tug/devtools`, which git leaves out, and `tug
  dev`'s watcher too, as it does every directory starting with a dot; an
  entry each, written aside and renamed, named by its ID, as `tug dev`
  builds the app again at each change, which an instance's memory would
  forget, and an index of their `__meta`s, read from the files at the
  first use. The newest 100 of each tab, and of the requests with none, as
  from a browser without the extension, for a day at most, as Laravel's
  are by default, pruned every five minutes as an entry is kept.
- **Answered before the App's middleware,** as `middleware.CSP` answers
  its reports: the session's flash isn't taken by the panel's fetch, which
  can come between a form's redirect and the page it leads to, the
  endpoints' own requests aren't recorded, and the rest are recorded as
  they went out, the session's cookie and all.
- **Secrets never kept:** values under Laravel's keys, as `password`,
  `token` and `secret`, and `recovery_codes`, which the auth starter's
  flash carries, matched in any case and without their underscores and
  hyphens, as Go's and JavaScript's names are `accessToken` as often as
  `access_token`, in the props, the bodies and the URL's query; and the
  headers of logins, as `Cookie` and `Authorization`; all kept as
  `[REDACTED]`. An upload as its name, size and type, from the form
  `Bind` read; a body that isn't text, is a stream, or is over 256,000
  bytes, left out, saying why, by the protocol's reasons; and the body of
  a write that didn't come from Inertia's client, as Laravel's is.
- **A body as it was read:** the request's, as the handler read it
  through the request, and then what it left, up to the limit, as
  net/http reads it before the connection's next request, so a handler
  that only redirects has its body too: but not from a client that asked
  for a 100-continue, which hasn't sent what wasn't read, nor from a
  connection taken over. An empty body is empty before it's anything
  else, as a redirect's.
- **The function that answered, from the stack:** the auth starter wraps
  nearly every route's handler, as `a.guestsOnly(loginPage)`, so the
  route's own handler is a closure of the wrapper's, `guestsOnly.func1`,
  which says nothing of the page. The action is instead the app's
  function on the stack as the response's status is written, inside the
  route's handler: the first frame that's neither tug's, its tests and
  examples aside, nor the standard library's, before the frame of tug's
  adapter of the handler, whose function's start the adapter records
  (`devtools.Here`). That's the handler that rendered the page or
  redirected, or a wrapper that answered for it, as `guestsOnly` sends one
  who has logged in to the dashboard, with where the function is defined,
  as Laravel's action is the controller's method; one the compiler
  inlined, whose start the runtime doesn't keep, is where it is. A
  response tug wrote for the handler, as for the errors it returned, once
  it had returned, names the function that read the request, which `Bind`
  and `Validate` record, and with none, the route's own handler, without
  a method value's `-fm`, and the line that added the route, as Go keeps
  no line of a method value of its own.
- **tug's frames by their files:** v0.30.0 walked past the handler, to
  the Recorder's frame, and told tug's frames by their functions' names;
  its own sample, a failed login in the auth starter, named
  `main.newApp.Headers.func7.1`, the closure of `middleware.Headers`,
  which the compiler had inlined into `newApp`, so it took the app's
  name, in tug's file, and would have named any middleware of the app's
  that was on the way. A frame is now tug's by its file too, under the
  directory of tug's own, and the standard library's by the directory of
  `net/http`'s, where the build names them; a package's path is the
  rest, a first element with no dot the standard library's, unless it's
  the app's own module's, as `tug new`'s `blog`, from the build's info.
  The walk stops at the adapter, and the frames before it are the
  handler's.
- **Where else it was, from Go:** where `c.Inertia` was called, by the
  same walk of the stack; where `Share` or `ShareFunc` was called, kept as
  they're called, a prop shared by a function at the function's, as the
  page got that one; `errors`, tug's own, shared, with no place; and the
  page's file, `resources/js/pages/<name>`, by each extension a starter's
  page has, when it's there.
- **Inertia's part in package `inertia`,** which imports no tug: the
  resolver tells a hook of each prop as it goes out, a plain value at the
  top, and a prop of a type at any depth; the values are read from the
  page as JSON has it, as the client gets it. A deferred prop is `defer`,
  with its group, on its own fetch, which the extension's
  `X-Inertia-Devtools-Deferred` says, and on a partial reload is as any
  prop, as Laravel's; `scroll` keeps its group when deferred; a merge
  prepends when it's `Prepend`, prepends at a path with none appended, or
  is a scroll's page before, and deep-merges when it's `DeepMerge` or
  matched on a key. A first visit's tag is a 200's alone, as the protocol
  has it, of JSON, which a page's Content-Security-Policy leaves alone,
  as it doesn't run. tug's part, the request, the route and the
  endpoints, meets it in the request's context, as the route's place
  does.
- **Recording never fails a response:** an entry that can't be made or
  kept is dropped, and the log says why, at Debug.
- **IDs as the protocol's,** ULIDs, made on the standard library,
  monotonic within a millisecond, which order the list; an ID that isn't
  one is a 404 before any file is read.
- **Tests:** each response's ID and batch, a prefetch's its own; each
  kind of request; a first visit's tag, and none on a visit after or an
  error's page; each kind of prop, shared or not, by `Share` and by a
  function, where, deferred on its fetch, optional on a partial reload,
  and rescued; the route's action, the function that rendered, a wrapper
  that answered for it, and the route's own for an error tug answered;
  where the page was rendered, and its file; secrets redacted, in props,
  bodies, the query and headers; an upload summarized; bodies left out by
  their reasons, and one the handler didn't read kept; the endpoints,
  their filters, a 404 and a 405, the panel's requests neither recorded
  nor seen by the App's middleware, and no flash taken; the files, their
  limit by tab, their day, and another run reading them; an entry that
  can't be kept leaving the response alone; nothing recorded, sent or
  served outside `tug dev`; which frames are the app's; and the auth
  starter, made by `tug new` and run as `tug dev` runs it, answering the
  panel with its login page's entry.

## M36 · Compressed assets — done

A deployed tug app is one binary that serves its own frontend, the build
Vite made, which `vite.ServeHTTP` sent as it is: nothing in tug
compressed a response, where Laravel's app sits behind a web server that
does. The auth starter's build is 37 files of JavaScript and CSS, 640 KB,
which gzip makes 205 KB, so a first visit downloaded three times what it
needed to, unless a proxy or a CDN in front compressed it. tug sends the
build compressed itself. Released as v0.31.0.

- **The build, gzipped:** `vite.ServeHTTP` sends a file of a type that
  compresses as gzip, `Content-Encoding: gzip`, to a browser whose
  `Accept-Encoding` takes it, and as it is to one that doesn't, both with
  `Vary: Accept-Encoding`, so a cache between keeps them apart, and the
  year's `Cache-Control` the assets had.
- **Brotli, when the build has it:** a file's own compressed copies beside
  it in the build, `app.js.br` and `app.js.gz`, as a compression plugin
  of the app's Vite writes them, go first, to a browser that takes them.
- **Nothing for an app to change:** the starters' route of the build,
  `app.Get("/build/{path...}", tug.WrapHandler(assets))`, stays, and an
  app made before gets it with the new tug.
- **The guide:** Pages, what the Vite section says `ServeHTTP` sends;
  Deployment, a section on compression, what's compressed, and what's
  left to a proxy; and the README.

Choices made on the way:

- **As it's served, not as it's built:** the starters' Dockerfile builds
  with `npm run build` and `go build`, not `tug build`, as an app's own
  pipeline may, so files compressed by `tug build` would have missed most
  deploys. Compressed as it's served, a file the first time it's asked
  for, every pipeline gets it, and the binary carries no second copy. It
  costs the compressed copies in memory, 205 KB for the starter's build,
  kept for the life of the process, which only a file the build has adds
  to, as each is looked for first; and the time to compress each once a
  start: 24 ms for the whole build, 12 ms for its largest file, 371 KB.
  The requests for a file at once compress it once, under its own
  `sync.Once`.
- **gzip, from the standard library:** brotli makes the starter's build
  178 KB, 13% less than gzip, but Go's standard library has no encoder for
  it, and tug stays on that: an app that wants brotli adds a plugin to its
  Vite, and tug serves what it writes. The starters add none, as gzip is
  most of the gain.
- **The build's copies, as they are:** `name.br` and `name.gz` aren't
  checked against the file, and the build's `.gz` takes the place of
  tug's own.
- **By the file's extension:** JavaScript, CSS, SVG, JSON, HTML, plain
  text, source maps, WebAssembly, and fonts not compressed already, TTF
  and OTF. An image, a WOFF or WOFF2 font, audio and video go as they are,
  as their formats compress them, and so does a file gzip doesn't make
  smaller, as the React starter's smallest chunk, an icon of 164 bytes,
  which gzip makes 184, without `Vary`, as it's the same for every
  browser.
- **The file's own type and length:** a compressed copy goes with the
  type the file has as it is, by its extension, or else its first bytes,
  as `http.ServeFileFS` finds it, not what its compressed bytes look
  like. `http.ServeContent` leaves the length out under a
  `Content-Encoding`, for a writer that compresses as it goes, so
  `ServeHTTP` sets it, as its copies are compressed already; a range sets
  its own, and one past the end is refused without it.
- **`Accept-Encoding` by its weights:** `gzip;q=0` refuses gzip, `*`
  takes it, a coding named outweighs `*`, `x-gzip` is gzip, and a weight
  that isn't a number refuses. Of the encodings taken, the build's brotli
  first, then gzip, then none, which `identity;q=0` doesn't make a 406: a
  browser gets the file.
- **A range is of what's sent:** a `Range` of a compressed file is of its
  compressed bytes, the representation sent, as RFC 9110 has it and
  nginx's `gzip_static` serves it.
- **Pages and JSON as they are:** compressing a response that holds a
  secret beside text an attacker can have it say tells the secret by the
  response's size, BREACH. tug's CSRF puts no token in a page, but a
  page's props can hold what's private, as a new API token, and which
  responses do is the app's to know. The build holds nothing secret. A
  proxy or a CDN in front compresses pages when the app chooses, as it
  can terminate TLS; Laravel leaves both to its web server.
- **Only the build:** `c.File`, `c.Download` and storage's files are the
  app's and its users', mostly images and documents, and stay as they
  are.
- **Tests:** a script gzipped for a browser that takes it, by each way of
  saying so, its length, type, `Vary` and year's caching, and as it is,
  with `Vary`, for one that doesn't, or refuses gzip; an image, and a
  script gzip doesn't shrink, as they are, without `Vary`; a range of the
  compressed bytes, one past the end, and HEAD; the build's `.br` and
  `.gz` first, by the browser's weights, in the file's own type; requests
  at once reading a file once; the 404s as before; the auth starter, and
  each starter with `-ssr`, made by `tug new` and built as its Dockerfile
  builds it, sending the first script its page loads gzipped; and in the
  browser suite, each frontend's login page working, its scripts and
  styles over a kilobyte gzipped.

## M37 · Typed forms — done

tug gen typed what a page gets, its props, and where it can go, its
routes, but not what a form sends: the starters' forms name their fields
as text, `name="email"`, and read `errors.email` from errors of any
string's, so a field renamed in Go left its form sending what the handler
no longer read, and its error unshown, with nothing to say so. Inertia's
own types can say it: React's `<Form>` takes the type of what it sends,
`<Form<LoginInput>>`, and then only that type's keys for `errors`,
`resetOnError` and `clearErrors`; `useForm` does in all three frontends;
and a form's `action` takes a route's path and method together. tug gen
writes both from the Go. Released as v0.32.0.

- **A route says what it takes:** `Takes` on a route, as the starter's
  login's `.Name("login.store").Takes(LoginInput{})`, declares the struct
  its handler binds, which the wrapper around the handler,
  `a.guestsOnly(a.login)`, keeps tug from seeing.
- **`Inputs`, by route name:** tug gen writes the inputs' interfaces, and
  `Inputs` in `routes.ts`, each named route's input by its name, for
  `<Form<Inputs['login.store']>>` and `useForm<Inputs['login.store']>`.
- **`form()`:** a named route as a form's action, its path, filled in as
  `route()` fills it, and its method, `{ url, method }`, which `<Form
  action>` and `useForm` take, so a form's method can't come apart from
  its route's.
- **The starters' forms typed:** their 16 routes that bind input take it,
  each form's action is `form()`'s, and React's forms take their route's
  input. Vue's and Svelte's `<Form>` take no type in Inertia 3.7.1, so
  theirs take the action, and their errors stay of any string. In
  v0.41.0, they were typed too, by `createForm`, which Inertia had had all
  along.
  `examples/inertia`'s post form is typed too.
- **The guide:** TypeScript, a section on forms; Forms, its example with
  `Takes` and `form()`; Routing, `Takes`; and the README.

Choices made on the way:

- **Declared on the route, not by the handler's type:** a handler is a
  `func(*tug.Ctx) error` behind its wrappers, as the starter's
  `a.guestsOnly(a.login)`, whose input tug can't see, and a handler that
  tug bound and validated for, `func(c *tug.Ctx, in LoginInput) error`,
  wouldn't fit the starter's `usersOnly`, whose handlers take the user.
- **Named first, as it's called:** a route needs its name before it takes
  an input, `Name(...).Takes(...)`, as `Inputs` is by name, and `Takes`
  panics there, as the app adds its routes, not when it starts serving:
  `freeze` runs in a `sync.Once` at the first request, which a panic would
  leave half done.
- **Checked as it's bound:** a declaration that has drifted from its
  handler would type the form against a struct the handler no longer
  reads, which is what typing it is for. `bind`, under `Bind` and
  `BindValid`, fails, as a 500 whose error names both, a struct other
  than the route's that has a field read from the body, one with a form
  name and no path or query tag, so the drift shows at its first request,
  in the app's tests. A struct of query or path fields alone, as a list's
  filters, or the example's `postID` beside its `PostInput`, is let
  through, and a route that takes nothing is checked for nothing. A
  handler gets its route on its `Ctx`, from `adapt`.
- **Inputs of their own, in `routes.ts`:** an input's keys are the names
  `validate` gives its errors, a field's json name, else its form name,
  else its own, where `pages.ts` keys a struct as encoding/json writes it,
  so a struct that's a page's props and a route's input could be two
  interfaces; the inputs are a generator of their own, writing to the
  file of the routes. A field whose form or query tag names it otherwise
  is an error tug gen stops on, as its data and its errors would have two
  names. A path field is the route's, in `form()`'s params.
- **A file as a `File`:** a `*multipart.FileHeader` field is `File |
  null`, and a list of them `File[]`, as Inertia sends a `File` as
  multipart, which `Bind` reads.
- **The method as a literal:** `routes` is `as const`, so `form()`'s
  method is the route's own, `'put'` for `posts.update`, which Inertia's
  `Method` takes, and a route of `OPTIONS` can't be a form's action.
- **React's alone typed whole:** Vue's `<Form>` is a component of fixed
  props, and Svelte's hands its slot props of no type, in Inertia 3.7.1,
  so neither takes a type; `useForm` does in both, and their forms get
  `form()`. When theirs take one, the starters follow. They did take one,
  by `createForm<T>()`, a `<Form>` of `T`, in 3.7.1 already, which was
  missed: the starters' Vue and Svelte forms were typed by it in v0.41.0,
  but for the Svelte register page's, whose `bind:this` calls
  `validator()`, which the typed one's type leaves out.
- **The starters' every route that binds:** the three of passkeys too,
  whose browser side is `fetch`, not a form, as their inputs are what
  the app's own code would send. The Vue and Svelte register pages' form,
  which they hold to drop a waiting Precognition check, is `registration`
  now, `form` being the helper's name, and in Vue its template ref's key
  too, which a binding of the setup of that name would take.
- **Names, not attributes:** an uncontrolled input's `name="email"` is
  text TypeScript doesn't read, so a typo there is the form's own tests'
  to catch, not the types'.
- **Tests:** tug gen's `Inputs` and `form()` for routes that take inputs,
  with a file, a list of files, an embedded struct, a field with no tags,
  a field left out, and a path field left to the params, and none for a
  route that takes nothing; a field whose form or query tag names it
  otherwise refused; `Takes` on a route with no name, and of a string,
  panicking; a pointer to a struct taken as it; `Bind` failing a handler
  that binds another struct, the error in the log naming both, and
  letting a struct of query fields through, and a route that takes
  nothing; `examples/inertia` typechecking with its form typed, as
  `errors.titel` doesn't; and the starters, made by `tug new`,
  typechecking with their forms typed, passing their own tests, whose
  forms bind what their routes take, and their browser suite.

## M38 · Typed flash — done

tug gen typed a page's props, its routes, and what its forms send, but
not the flash data a handler leaves for the next page, as a toast's
message: the starters typed it by hand, in `resources/js/types.ts`, as
`flashDataType: { success?: string; error?: string; recoveryCodes?:
string[]; token?: string }` in the auth starter, the keys its handlers
flash with `c.Flash`, so a key added, or a value of another type, left
the file behind, with nothing to say so. Inertia types `usePage().flash`
and the flash event by `InertiaConfig`'s `flashDataType`, as it types the
shared props by `sharedPageProps`, which tug gen writes already.
Released as v0.33.0.

- **A flash key declared in Go:** `tug.Flash[T](key)`, as
  `var Success = tug.Flash[string]("success")`, declares a key and the
  type of its value, as `tug.Page[P]` declares a page, and returns a
  `FlashOf[T]`, whose `Set(c, v)` flashes it, as `c.Flash(key, v)` does,
  with a value of its type alone.
- **`FlashData`, from the keys:** tug gen writes an interface of the keys
  declared, each optional, and `flashDataType: FlashData` beside
  `sharedPageProps` in `pages.ts`'s `InertiaConfig`, so
  `usePage().flash.success` is a `string | undefined`, and a key no
  handler declares is a type error: `Property 'sucess' does not exist on
  type 'FlashData'. Did you mean 'success'?`
- **`c.Flash` checked:** a declared key flashed by `c.Flash` with a value
  of another type panics, as the frontend's type would say otherwise; a
  key not declared flashes as before.
- **The starters' keys declared:** in `flash.go`, `success`, `error`,
  `token` and `recoveryCodes` in the auth starter, and `success` in the
  plain one, each set through its declaration where they flash, 28
  places in the auth starter and one in the plain, and their hand-kept
  `types.ts` gone, as `examples/inertia`'s is.
- **The guide:** Forms, flash messages by a declared key; TypeScript, a
  section on flash data; Getting started and Accounts, `flash.go` in
  place of `types.ts`; and the README.

Choices made on the way:

- **A declaration of the key, as of a page:** a handler's `c.Flash`
  takes a key and a value of any type, which tug can't read the types of
  without running the handler; a declaration, made once, as the app's
  pages are, is what tug gen reads, in the run it reads the pages in,
  from a registry of the process's, as the pages' is.
- **Written once there's a key:** an app that declares none keeps its own
  `flashDataType`, as one made before has in its `types.ts`: tug gen's
  beside it would be two declarations of one property, a type error. An
  app that declares a key drops its own.
- **Every key optional:** a page shows the flash of the request before
  it, some keys or none.
- **A value as JSON writes it:** the flash goes through the session as
  JSON, and to the page as JSON, so its type is written as encoding/json
  writes it, as props are, and a struct's interface is one of the
  props'.
- **One type a key:** a key declared twice, of two types, panics as the
  app starts, as the types tug gen writes would say one of them wrongly;
  twice of one type is the same key.
- **The check, for a declared key alone:** `c.Flash` of a declared key
  panics for a value whose type isn't the key's, or doesn't implement it
  when it's an interface, as `Flash[any]` takes anything; nil is any
  type's. A key flashed once, with no declaration, still flashes,
  untyped.
- **The auth starter's names:** `Success`, `Failure` for the key `error`,
  as `Error` would read as Go's own, `RecoveryCodes`, and `NewToken` for
  `token`, the key its pages read.
- **Two brackets in a template:** `tug.Flash[[]string]` in the auth
  starter's `flash.go.tmpl` began an action of tug new's templates, whose
  delimiters are `[[ ]]`, and failed to make the app, as the browser
  suite's setup found; it's written with the placeholder, `[[ "[[" ]]`,
  as `OptionalProp[[]string]` is.
- **Tests:** tug gen's `FlashData` and `flashDataType` for keys of a
  string, a list and a struct, each optional, and neither for an app that
  declares none; a key declared twice of two types panicking, and of one
  type not; `Set` flashing a string and a list for the page after a
  redirect; `c.Flash` of a declared key with a value of another type a
  500 whose log names both, and of a key of any, nil, and a key not
  declared, flashing as before; `examples/inertia` typechecking with no
  `types.ts`, as `flash.sucess` doesn't; and the starters, made by `tug
  new`, typechecking with no `types.ts`, and their toasts, the tokens
  page and the recovery codes in the browser suite as before.

## M39 · Request IDs in jobs — done

A request's ID, which `middleware.RequestID` gives it and
`middleware.Logger` logs, went no further than the request: a job its
handler pushed, as the auth starter's mail, ran later, on any instance,
and its log lines, and tug's of how it went, said nothing of where it
came from, so a job that failed for good couldn't be traced back to the
request that pushed it. Laravel's Context carries what a request had into
the jobs it dispatches, and OpenTelemetry's propagators carry a trace the
same way. A job takes what the context it's pushed from carries, and the
context it runs in gets it back. Released as v0.34.0.

- **`queue.Carrier`:** a value a job takes from the context it's pushed
  from, and gives back to the context it runs in: `Carry(ctx, into
  map[string]string)` and `Restore(ctx, from map[string]string)
  context.Context`, the shape of OpenTelemetry's propagators, which an
  app's trace adapts to in a few lines, as the guide shows.
  `queue.Config.Carry` lists them.
- **`Job.Carried`:** what a job took, by name, which a Store keeps beside
  the job, and gives back with its claim, its retries, and a failed job's
  listing.
- **The request's ID carried:** `middleware.CarryRequestID`, the Carrier
  of the ID `RequestID` put in the context, by `request_id`, and
  `middleware.WithRequestID`, which puts one in a context, so that
  `RequestIDFrom` reads it in the job's run, and tug's log lines of the
  job, a failure's among them, say it: `a job failed, and will run again
  kind=verify-mail job=6 attempt=1 ... request_id=SCK2WDZAHS33MHC2HQCFU7KWMK`,
  beside the request's own line, of the same ID.
- **The auth starter's queue carries it:** its jobs table keeps what a job
  carried, in a `carried` column, in each database, by a migration, and
  its `jobs` command and its admin page of failed jobs show the request
  each came from: `42  verify-mail, which failed at ... after 10 attempts,
  pushed by request SCK2WDZAHS33MHC2HQCFU7KWMK`.
- **The guide:** Background jobs, a section on what a job carries, with a
  Carrier of OpenTelemetry's propagator, and the starter's `carried`
  column; Deployment, a job's log lines matched to its request's; Routing
  and Accounts, where the ID goes; and the README.

Choices made on the way:

- **Carriers, not the request's ID alone:** the queue imports nothing of
  tug's middleware, and a trace's parent, or a tenant's ID, travels the
  same way, so the queue carries what the app lists, and the request's
  ID is middleware's Carrier, as the queue's `Limiter` is auth's
  `Throttle`. Middleware doesn't import the queue either: its
  `CarryRequestID` is a Carrier by its methods alone.
- **An extra a Store may have:** `CarryStore`, as `UniqueStore` and the
  rest are, with a marker method, `KeepsCarried`, as `KeepsAtOnce` is, as
  the promise is in its pushes, claims and listing. A Store that doesn't
  keep what a job carries runs the job as before, without it, so an
  app's own Store, as a starter's made before, keeps working as it is,
  and `queuetest.TestStore` checks the carried values only of a Store
  that says it keeps them. A push to such a Store takes nothing from its
  context, rather than take what it would lose.
- **Text, by name, kept as JSON:** what's carried is a few strings, as a
  header's values are, kept as JSON in a column of the jobs table, as the
  payload is, NULL for nothing, and a push whose carried values come to
  more than 4 KB as JSON fails, as a header that size would.
- **Carried however it's pushed:** `Push`, `PushAt`, `PushUnique` and
  `PushLatest`, and in a handler's transaction through `In`, each from
  the context it's given. A schedule's runs, which the queue pushes,
  carry nothing, and a job run again from the failed keeps what it
  carried.
- **A job's own push's:** a unique push that finds its job waiting
  pushes nothing, and a latest one moves the job that waits, and either
  way the job keeps what its own push carried, as it keeps its payload:
  the job is that push's, moved. The tables' upserts leave the column as
  it was, and `TestStore` checks a second latest push leaves it.
- **Given back before anything of the job's runs:** a `Rate`'s limiter
  and the handler have what the job carried in their context, and so
  does `OnFail`, whose context is its own, without the job's deadline,
  but with its values.
- **What comes back is checked:** what's carried has been in the
  database, so `CarryRequestID` gives back only an ID as plain as
  `RequestID` keeps one, as it ends up in logs and in the headers of what
  the job sends on.
- **In tug's log lines of a job:** each line the queue writes of a job,
  as one that failed for good, has what it carried, by name, after its
  kind, ID and the rest, so the line says which request pushed the job.
  The app's own lines in the handler have the context, and
  `RequestIDFrom`. `Observe`'s `Ran` leaves it out, as a request's ID is
  no label for a metric.
- **The migration has no down part:** as the starter's own have none
  (M33), `add_carried_to_jobs` only adds the column, and `migrate down`
  leaves it, as the starter's test of the command found.
- **On the failed jobs page, a line of its own words:** ", pushed by
  request" and the ID, in each frontend, after the attempts; Vue's is on
  the line it follows, as a line break in its template would be a space.
- **Tests:** a job pushed from a request's context run with the ID back
  in its own, by `RequestIDFrom`, and in the queue's log line of its
  failure, and in `OnFail`'s context; each way of pushing carrying, and a
  schedule's runs not; a retry and a run again keeping what was carried;
  a second latest push leaving the first's; a Store that keeps nothing
  carried running the job as before; carried values past the limit
  failing the push; an ID that isn't plain not given back; `TestStore`
  on the memory store, and on each of the auth starter's databases,
  after its migration; and in the auth starter, a request's ID, sent as
  `X-Request-ID`, in the claim of the mail it pushed, and the failed
  jobs showing the request, in its command and on its page.

## M40 · Debug error page — done

With `APP_DEBUG` on, a server error's response was the error as plain
text, with a panic's stack after it as `debug.Stack` writes it: a page of
text in a browser, and the same text in the modal Inertia's client opens
for a visit that failed. Laravel shows Ignition's page, and Rails and
Phoenix a page of their own: the error, the app's code where it happened,
and the request. tug has each of them: the error and what it wraps, a
panic's stack, which of its frames are the app's, the route that
answered, and where the app added it. Released as v0.35.0.

- **A page for a server error, while debugging:** under `Config.Debug`,
  `DefaultErrorHandler` answers a 5xx with an HTML page, in place of the
  text, to a client that takes HTML, as a browser and Inertia's client
  do: the status, the error's message, and each error it wraps, with its
  type, those `errors.Join` joins a level further in. Inertia's client
  shows it in its modal.
- **A panic's stack, the app's frames open:** from the frame that
  panicked, each frame's function, file and line, the app's with the
  lines of source around it and its own marked, and the frames of tug,
  the standard library and the app's dependencies folded between them,
  "27 frames of tug and the standard library".
- **Where a returned error came from:** an error a handler returns has no
  stack, so the page shows the route that answered, its name, its
  handler's function by the name Go gives it, and the lines of source
  where the app added it, which name the handler as the app wrote it.
- **The request:** its method, path and query, the route's values, its
  ID, and its headers, the secrets among them `[REDACTED]`, as DevTools
  keeps them.
- **Links to the editor:** with `APP_EDITOR` naming one, `vscode`,
  `cursor`, `zed`, `goland` or `sublime`, or a link with `{file}` and
  `{line}` in it, each frame's file and line are a link that opens them
  there. `Config.Editor` is it.
- **JSON and text too:** a client that asks for JSON first gets the
  error, what it wraps, a panic's frames and the route as JSON, and one
  that takes no HTML, as curl, the text, as before.
- **The guide:** Routing, a section on the page, While debugging, and
  `Editor`; Pages, Deployment and Getting started, what `APP_DEBUG` shows;
  and the README.

Choices made on the way:

- **Under Debug alone:** with `Config.Debug` off, a server error is the
  ErrorPage, or its status's words, as before: the page shows the app's
  source and its request's headers.
- **HTML and CSS, no script:** Inertia's client shows a response that
  isn't a page in a sandboxed frame of the page's own document, under its
  Content-Security-Policy. In a browser, under the starters' policy, a
  script in such a frame ran only with the nonce of the page the visit
  left, and the page's one `<style>`, which carries the response's nonce
  for a policy that asks for one, styled it. `<details>` folds the frames,
  and nothing is loaded from elsewhere.
- **Checked by hand in a browser:** a starter's app, with a route that
  panics and one that returns an error, as no suite has one, shown as a
  page and in Inertia's modal. The browser pane draws no sandboxed frame
  in its screenshots, so the modal's styles were read by a script in the
  frame, given the page's nonce.
- **The stack as the runtime gives it:** `adapt` keeps a panic's program
  counters, `runtime.Callers`', beside the text, for the page's frames,
  from past `runtime.gopanic`'s and the runtime's on the way to it, as a
  nil map's `mapassign` is, to the frame that panicked. A `PanicError`
  an app makes, with no counters, shows its `Stack` as text.
- **Whose a frame is, shared:** DevTools' test of a frame moved to
  `internal/frames`, an `Owner` of four, as DevTools counts a
  dependency's frame as the app's, where the page folds it: the app's,
  `main` or a package of its module, as its build says it, or tug's tests
  and examples; tug's; the standard library's; and a dependency's.
- **Source from the disk:** the lines around a frame are read from its
  file as the page is made, where the app was built; a file that isn't
  there, as in a build with `-trimpath`, leaves its frame without them.
- **Where a route was added, under Debug too:** a route keeps its caller
  under `Config.Debug`, as it does under DevTools.
- **HTML for a client that takes it:** an `Accept` with `text/html`, as a
  browser's and Inertia's client's have; curl's `*/*` gets the text, as
  the log's line does, which reads better in a terminal.
- **A link to an editor is a `template.URL`:** `html/template` lets
  through only the web's schemes in a link; each editor's link is made by
  its own function, as VS Code's takes the path after `file`, with a slash
  first for a Windows path, and an app's own by its `{file}` and
  `{line}`.
- **Go's types shown:** the page is for the app's developer, who reads
  them, where an error's words are for the person who gets it.
- **A handler's errors and panics:** what `DefaultErrorHandler` answers.
  A panic in middleware is `middleware.Recover`'s, which knows nothing of
  tug, and answers as it did. An app's own ErrorHandler that hands
  `DefaultErrorHandler` what it doesn't answer itself gets the page for
  those.
- **Not the body:** the handler has read it, and DevTools' panel shows
  what Inertia's client sent, under `tug dev`.
- **Tests:** a returned error's page, with its message, what it wraps and
  each one's type, the route, its name, and the lines where it was added;
  a panic's, with its value, the app's frames open with their lines and
  their own marked, and tug's and the standard library's folded; the
  request with `Cookie`, `Authorization` and a `token` in the query
  `[REDACTED]`; no `<script>` in it, and its `<style>` with the nonce
  under `middleware.CSP`; the editors' links, by name and by a link of
  the app's; a frame whose file isn't there, without lines; the causes of
  a joined error, and of a panic's value; a `PanicError` without its
  frames; JSON for a client that asks for it, and the text for one that
  takes no HTML; with Debug off, nothing of it; and each frame's owner,
  in `internal/frames`.

## M41 · Route list — done

An app's routes were the lines its `newApp` adds them on, and tug gen
wrote the named ones into `routes.ts`, but nothing listed them: which
handler answers `POST /login`, what it takes, which routes a path has,
and where each was added. Laravel's `route:list` and Rails' `routes`
print them. tug's router has each route's method and path, its name, the
struct it takes, and where the app added it, and the line that added it
names the handler as the app wrote it, wrappers and all. Released as
v0.36.0.

- **`tug routes`:** builds the app and runs it as tug gen does, and
  prints its routes, one a line, in columns: the method, the path, the
  name, the struct the route takes, the file and line that added it,
  `main.go:392` in an app made by `tug new -auth`, and the handler, as
  that line has it, `a.guestsOnly(a.login)`.
- **Every route of the app's:** named or not, as `/up`, a group's, and
  one of any method, as `ANY`; not tug's catch-all for the misses, or
  DevTools' endpoints, which aren't the app's.
- **A filter:** `tug routes login` lists the routes whose path or name
  has `login` in it, in any case; one that lists none is an error.
- **`-json`:** the same as JSON, with the handler's function, as Go
  names it, beside its expression, for a script.
- **The guide:** CLI, `tug routes`; Routing, a pointer to it; and the
  README.

Choices made on the way:

- **From the app's own run:** routes are added as `main` runs, some by
  its environment, as the auth starter's `/files` by its disk; the run
  tug gen makes, with the app's `.env`, lists them as the app has them,
  without the database, which `Generating` leaves out. The app writes
  them, `RouteList`, beside its types and texts, so tug gen, tug lang
  and tug routes make the same run.
- **The handler as the app wrote it:** a route's function is often a
  wrapper's closure, `main.newApp.(*app).guestsOnly.func15`, which says
  nothing of the handler inside it; the line that added the route says
  it, so tug routes reads the call there with `go/parser`, and prints the
  expression the app gave as the handler, on one line, as
  `types.ExprString` writes one, a function literal without its body.
- **The innermost of the router's calls over the line:** the runtime
  gives a call over several lines its first, in a starter's app, and the
  call is found by the lines it takes in, of `Get` to `Any`, and
  `Handle`, whose handler comes third, so a route added over three lines
  is read whole.
- **A variable is the helper's:** a handler that's a variable of the
  function around the call, a parameter or one it declares, as a helper
  of the app's that adds routes has, says nothing, so the route is
  listed by its function's name, at the helper's line.
- **Where it was added, under tug gen too:** a route keeps its caller in
  tug gen's run, as under DevTools and Debug.
- **By path, then method:** a path's routes, and a prefix's, go
  together, its reads before its writes, and a route of any method last;
  the order they were added in is the `ADDED` column's.
- **The handler last:** its width varies most, as a wrapper's handler is
  long, so the columns before it stay narrow, and the line reads as a
  file's line, then what's on it.
- **Not the middleware:** the starters' guards are wrappers of the
  handler, which its expression shows, and a middleware is a function
  value whose name, a constructor's closure, says less than the line that
  added it.
- **Tests:** the handler's expression read from a call on one line, one
  over several from each of its lines, one chained with `Name` and
  `Takes`, a group's, `Handle`'s, a function literal's, and a helper's,
  and a line that adds none, which fall back to the function's name, as
  a file that isn't there does; the routes' order, and those of a text,
  by path or name, in any case; the table, a column each and the handler
  last; package tug's run writing every route, named or not, with where
  it was added and what it takes; and the auth starter, made by `tug
  new`, listing `POST /login` as `login.store`, taking `LoginInput`,
  added in `main.go`, by `a.guestsOnly(a.login)`.

## M42 · Inertia 3.8 — done

tug spoke Inertia's protocol as v3.0.0 had it, in March, and the client
was at 3.8.0, which the starters' `^3.7.1` installed. Two of the things
that came since ask something of the server. A page's head, its title,
its description and the tags a link's preview is made from, can come
from the server, as a prop the client keeps in the head, `serverHead`,
since 3.5.0. And a whole number past JavaScript's safe range, which
ends at 2^53 - 1, can go to the page as a `BigInt`, since 3.8.0, where
it was rounded on the way: a snowflake ID, `900719925474099988`, arrived
as `900719925474100000`. tug has each page's props, the HTML of its
first visit, which it writes without Node, and the Go type of each
value, which tug gen says in TypeScript. Released as v0.37.0.

- **A page's head, from Go:** `c.Head(...)` gives the page the request
  renders the elements of its `<head>`: `inertia.Title`; `inertia.Meta`,
  by name, as the description; `inertia.Property`, Open Graph's, as
  `og:image`; and `inertia.Link`, as the canonical one. They go out as
  the page's `head` prop, which the client, with `serverHead`, keeps in
  the head as it shows the page, until a visit to another page replaces
  them. `inertia.WithHead` is the same for any router, and for
  middleware, as a site's own image on every page.
- **In the first visit's HTML, without SSR:** a search engine's crawler,
  and what makes a link's preview, as Slack and iMessage do, read the
  HTML and run no script. With the head in it, through the root
  template's `{{ .InertiaHead }}`, they see each page's own title and
  description, as with SSR, and no Node.
- **Big integers:** `inertia.BigInt`, an `int64`, goes out as the
  protocol's `{"$bigint": "…"}`, which the client makes a `BigInt`: in
  props, deferred, merged and the rest, and in flash data, on a page that
  says so, `preserveBigIntegers`. tug gen types it `bigint`. The client
  sends one back as its digits, which `Bind` reads, from JSON, a form,
  the query or the path, and tugtest reads one from a page as the number
  it is.
- **The starters, on 3.8:** Inertia at `^3.8.0`, `serverHead` on,
  `{{ .InertiaHead }}` in every root template, not only an SSR one's, and
  the home page's title and description from its handler, in all three
  frontends, with accounts and without. `examples/inertia`'s post page
  has its title and words from its handler.
- **The guide:** Pages, a section on a page's head, and one on numbers
  past the safe range; TypeScript, `bigint`; Testing, a BigInt read back;
  SSR, the head with it and without; the roadmap's first lines; and the
  README.

Choices made on the way:

- **Elements, not HTML:** the client puts the `head` prop's strings in
  the page as HTML, so a description taken from a post, written into
  one, would be a script a stranger wrote. tug writes each element from
  its parts, each value through `template.HTMLEscapeString`, and takes no
  HTML from the app. A title, a meta tag by name or by property, and a
  link are what search engines and previews read; JSON-LD's structured
  data, a script, waits for an app that asks.
- **Keyed as the client keys them:** each element carries `data-inertia`,
  its key: `title`, the meta's name or property, the link's rel. The
  client matches elements by it across visits, so a description replaces
  the one before, and a page's `<Head>` element with that `head-key` wins
  over the server's. Two elements of one key are one, the later, in the
  earlier's place; `Key` gives one its own, for a second `og:image`.
- **For the response, not in the props struct:** a head is made from
  what the handler loaded, as the post's title, and the site's from
  middleware; a field in each page's props would be one more for every
  page to carry, and for tug gen to type. `head` is the client's default
  name, a prop of tug's own, as `errors` is: a page's own `head` wins,
  with none of tug's in its HTML, and tug gen leaves it out of the types,
  as the client reads it, not the page.
- **Not shared:** the head isn't in the page's `sharedProps`, whose props
  the client takes on to the next page in an instant visit, and a shared
  prop named `head` gives way to the request's.
- **A partial reload leaves it out, unless it asks:** the head follows
  the page's props, as Laravel's does. The client syncs the head only as
  a visit goes to another URL, or back, and a reload of the page keeps
  the one it has.
- **The title as the client says it:** the client says a title through
  its `title` callback, `Welcome · blog` in the starters, which a first
  visit without SSR doesn't run, so `inertia.Config.Title` says it the
  same way in Go, for the HTML tug writes, as the starters' `pageTitle`
  does, and a page with no title from Go keeps the template's own
  `<title>`. The two are the app's to keep alike, as the root template's
  and the callback's app name were.
- **The first visit's title has no key, nor the template's:** React's
  and Vue's adapters replace a title without one with their own, the
  same, as the client has since 3.0.1. Svelte puts the document's title
  in the first `<title>` there, and its adapter's head takes away a keyed
  one that isn't the next page's, as a visit leaves a page, the
  document's title with it: the browser suite caught Svelte's login page
  with no title, after the home page.
- **Svelte's title from `Head.svelte`:** Svelte's adapter puts a title
  from the server in as it comes, with no callback, and takes it away,
  as above, after Svelte has put the next page's title in it. The plan
  had Svelte's starters say it in a `title` callback, which Svelte's
  adapter doesn't call. Their `serverHead` is a function that leaves the
  title out, and a page, the home page too, has its title from
  `Head.svelte`, which `pageTitle` says the same way in a first visit's
  HTML; React's and Vue's home pages have theirs from Go alone.
- **With SSR, the client's head:** a page rendered on the server has the
  head from Go in its head already, as the client's own code put it
  there, so tug adds none; a page SSR didn't render, as `WithoutSSR`'s,
  or one whose render failed, gets tug's.
- **An error page, without the handler's:** the head a handler gave the
  page it meant to render, as a post's title, isn't its error's; the
  error page keeps middleware's.
- **Big integers by type, not by value:** inertia-laravel, when it's on,
  sends any integer past the safe range as a BigInt, as PHP's integers
  have no type to tell, so a field's TypeScript would have to be
  `number | bigint`. tug goes by the Go type: an `inertia.BigInt` always
  goes as one, a small one too, and is `bigint`, and an `int64` is a
  `number`, rounded past the safe range, as before, or a string with
  encoding/json's `,string`, which tug gen types `string`.
- **The flag only where there's one:** `preserveBigIntegers` goes on a
  page whose JSON has a BigInt's marker, `{"$bigint":`, which a string's
  escaped quotes can't make, in its props or its flash data: the page is
  written again with it. Every other page's JSON is as it was, for a
  client before 3.8 too.
- **An int64:** a snowflake ID, a count of nanoseconds and a 64-bit
  column are int64s, and Go's arithmetic on one stays an int64's. A
  `uint64` past 2^63, and `big.Int`, are left out: rarer, and not IDs.
- **Read as an int64:** the client sends a BigInt in a request as its
  digits, which Bind reads into an `inertia.BigInt` as it reads an int64:
  a string of them in JSON, as a form sent as JSON, and a form, the query
  and the path by its kind, with "order must be a whole number" for what
  isn't one. It has no `UnmarshalJSON` of its own: CI's Go 1.27.1 caught
  that encoding/json, from 1.27, gives the error of one no field, where
  1.26 gave it the field's path, which Bind names. A page's marker is
  tugtest's to read.
- **tugtest reads the number:** a page that says it has a BigInt is read
  with each marker the number it is, so `Prop[int64]` and `json.Number`
  read one, as `Props` reads an `inertia.BigInt`.
- **The starters' home page from Go:** the landing page is the one a
  search engine sees, so its handler gives it a title and a description;
  a page behind a login keeps its `<Head>`, as no crawler sees it.
- **The example's post:** `examples/inertia`'s post page has its title
  and words from its handler, its first visit's head tested without Node,
  against the fake manifest, and in the browser, on its lock's 3.7.1,
  which has `serverHead`.
- **Tests:** in package inertia, each element written escaped, with its
  key; a later element of a key replacing the earlier; the head out of
  `sharedProps`, over a shared prop, and a page's own `head` winning;
  a partial reload leaving it out unless it asks; the first visit's HTML
  with the head, its title through `Config.Title` without a key; none of
  tug's beside SSR's, and tug's for a page SSR failed or was skipped; a
  BigInt as the marker in props, nested, in a list, lazy and deferred,
  and in flash data, with the page's flag, and a page without one, a
  string with the marker's text in it too, without it. In package tug, a
  handler's head over
  middleware's, and an error page with middleware's alone; Bind reading
  a BigInt from JSON, a form, the query and the path, and a 400 for one
  that isn't one. tug gen's `bigint`, in props, a list, a pointer, flash
  data and a route's input; tugtest reading one into each type; the
  starters' home page's first visit, in an app of each kind made by `tug
  new`, its title and description once each, rendered on the server or
  not; and in the browser suite, the home page's title and description
  in each frontend, the login page's own title and none after a visit,
  and the home page's again, back.

## M43 · Development mailbox — done

Under `tug dev`, with no `MAIL_HOST`, the mail an app sent was written
out to the terminal, as `mail.Log` writes it: who it's from and to, its
subject, and its text, with the link that verifies an email among it, to
copy into the browser. Its HTML, which a person's mail program shows,
wasn't seen, nor its files, nor the message a mail server would take.
Phoenix keeps the mail its app sends in a mailbox at `/dev/mailbox`,
Rails' letter_opener opens each one in the browser, and Laravel's Sail
and Herd run Mailpit beside the app. tug has each mail as a server takes
it, which package `mail` builds, a place under `.tug`, where DevTools
keeps its entries, and an App that answers DevTools' endpoints before its
own routes under `tug dev`. Released as v0.38.0.

- **A mailbox under tug dev:** with no `MAIL_HOST`, and `TUG_DEV` set, as
  `tug dev` sets it, `mail.FromEnv` returns a `mail.Mailbox`, which keeps
  each mail it's sent in `.tug/mail`, as a mail server would take it, and
  writes a line to the log for each: who it's to, its subject, and the
  link to it in the mailbox. Without `TUG_DEV`, as a deploy, a test and
  the browser suite run, it's `Log`, as before.
- **A page of the mail:** `/_tug/mail`, which the App answers under
  `Config.DevTools`, before its own middleware and routes, as it does
  DevTools' endpoints: the mail kept, newest first, each with when it
  came, whom it's to and its subject. A mail's own page,
  `/_tug/mail/{id}`, has its headers, its Bcc, which no header has, its
  HTML, as a mail program shows it, its text, its links each a link, its
  files, to download, and its source.
- **The HTML in a frame of its own:** `/_tug/mail/{id}/html`, sandboxed,
  so nothing in it runs, and its links open in a tab of their own, as the
  link that verifies an email does, into the app, in the browser the
  developer is logged in with.
- **The guide:** Accounts, the mail while developing, and package mail's
  `Mailbox`; CLI, what `TUG_DEV` turns on; Deployment, `MAIL_HOST` and
  `TUG_DEV`; Getting started; and the README.

Choices made on the way:

- **Under tug dev alone:** a deploy with no `MAIL_HOST` writes its mail
  out, as before, where its platform's log keeps it; the mailbox is for
  the machine the app is made on, which `TUG_DEV` says, as
  `Config.DevTools` reads it. A `MAIL_HOST`, as a Mailpit's, gets the
  mail, under `tug dev` too.
- **A Mailer in package mail, and a page of the App's:** `mail.Mailbox`
  is a Mailer, as `Log` is, with no import of tug. The App serves the
  page from what it kept, through `internal/mailbox`, which both use: the
  files, their names, and their order. Its mail is named by ULIDs, as
  DevTools' entries are, whose maker moved from `internal/devtools` to
  `internal/ulid`, which both use.
- **As a server takes it:** each mail is kept as `build` writes it for
  SMTP, in an `.eml`, with a `.json` beside it of the rest, the Bcc
  among it, written last, so a mail is listed once it's whole. The page
  shows what a mail program would get, its parts read back with the
  standard library's `mime/multipart`, whose reader reads a
  quoted-printable part itself, and base64. A mail SMTP wouldn't send
  fails here too, as with `Log`.
- **One line in the log:** the mail is on its page, so the log has a line
  for it, not the mail: whom it's to, Bcc too, its subject, and its link,
  from `APP_URL`, which `tug dev` sets, after
  `mail, kept in the mailbox (MAIL_HOST isn't set):`.
- **On the app's address:** the page is at the app's own, `/_tug/mail`,
  beside DevTools' `/_inertia/devtools`, so the mail's links lead into
  the app as the browser has it. Answered before DevTools and the App's
  middleware, it's no request of the app's for DevTools to keep, has no
  session, CSRF or policy of the app's, and sends a policy of its own:
  its style, and the mail's frame, from the app, and no script.
- **No script:** HTML and CSS, in the debug page's look, and a reload
  shows the mail that came since. The text's links are made links on the
  server, so the link that verifies an email is followed from the text
  too. The mail's HTML is in an `<iframe>`, sent with a
  Content-Security-Policy of `sandbox`, with `allow-popups` and
  `allow-popups-to-escape-sandbox`, and with a `<base target="_blank">`,
  so its links open in a tab of their own, which runs the app's scripts,
  and nothing in the mail runs.
- **The base after the head, or the html, or the doctype:** a starter's
  mail has no `<head>`, from which the browser makes one, and a `<base>`
  before the doctype would have the frame render in quirks mode.
- **Its files as downloads:** each at `/_tug/mail/{id}/files/{n}`, as an
  attachment, by its name, with `nosniff`, so no file is shown as a page;
  and its source, `/_tug/mail/{id}/source`, as text.
- **Kept as DevTools' entries are:** the newest 100, and the rest deleted
  as mail comes, with no limit of time, as last week's mail is still
  worth a look. `.tug` is git-ignored, and outlives the app's restarts,
  which `tug dev` makes as the app changes. A mail is read by a ULID
  alone, and a path with `..` in it is cleaned, out of the mailbox, by
  its ServeMux.
- **Not previews:** Rails renders a mail without sending it, from a
  preview class of the app's; a tug app sends one to the mailbox from a
  command or a test of its own.
- **Checked by hand in a browser:** an app made by `tug new -auth`, run
  under `TUG_DEV`, a mail sent by registering, its list and its page, and
  its HTML, which renders as a mail program shows it. The browser pane
  draws no sandboxed frame, so the HTML was looked at by its own path,
  and its button followed: the app's log had the link's request, from a
  window of its own, which the pane opens no tab for.
- **Tests:** in `internal/mailbox`, mail kept and listed newest first,
  read back by its ID alone, and the newest 100 kept; a message read as a
  mail program reads it, its encoded subject, its quoted-printable text
  and HTML, and its base64 file, and a text alone; in package mail,
  `Mailbox` keeping a message as it's built, with no Bcc header and its
  Bcc beside it, its line in the log, and refusing what `Log` refuses,
  and `FromEnv` picking it under `TUG_DEV` without `MAIL_HOST`; in
  package tug, through a `Mailbox`, the list, a mail's page with its
  headers, Bcc, frame, linked text, file and source, and no script, its
  HTML's response with its sandbox and its base, its file as a download,
  its source with no Bcc, a 404 for a mail that isn't kept, and none of
  it without `Config.DevTools`, and where the base goes in a mail's HTML;
  and in an app made by `tug new -auth`, run under `TUG_DEV`, the mail
  registering sends listed in its mailbox, with the link that verifies
  the email in its HTML.

## M44 · Browser sessions — done

A login of the auth starter's lived in its browser's cookie, and nowhere
else: the guide's list of what the starter leaves out had "a list of the
sessions logged in", as there was nothing to list. A new password ended
every login but the browser's that set it, so a login on a lost laptop,
which "Remember me" keeps for 30 days, ended only with the password.
Laravel's Jetstream lists the browsers an account is logged in from, with
Laravel's sessions in the database, and logs out the others; GitHub and
Google list them too, and mail the owner of a login from a new one. tug
has the login, `auth.Login`, the user's every request, `a.user`, a
database in three layers, and notifications, in the app and by mail.
Released as v0.39.0.

- **Each login kept:** `auth.Login` gives each login an ID of its own,
  random, in the session, which `auth.LoginID` reads, and the auth
  starter keeps a row of it in a `logins` table: the user, the hash of
  the ID, the browser, as its User-Agent says, the address, `c.IP()`'s,
  when it began, when it was last seen, written at most once a minute, as
  an API token's last use is, and when it ends.
- **A login ended, at its next request:** `a.user` reads the login's row
  after the user, and a session whose login has no row is logged out, as
  one with an old password is.
- **The logins listed:** the security page lists the browsers the
  account is logged in from, "Chrome on macOS", their addresses, when
  each logged in and was last seen, this browser's first, and logs one
  out, or all the others, without a new password, in all three
  frontends.
- **A login from a new browser:** a login from a browser the account
  hasn't logged in from before is a notification, in the bell and by
  mail, as the other changes that could hand the account to someone else
  are: "A new login, from Chrome on macOS".
- **The guide:** Accounts, the browsers, their page and their
  notification, package auth's `LoginID`, and the logins before going
  live, with the line of what the starter leaves out gone; and the
  README.

Choices made on the way:

- **In the database, beside the cookie:** the session stays in its
  cookie, as `session` keeps it, and the table has a row a login can be
  ended by, which a cookie alone can't be. The row is read at each
  request of a logged-in user, after the user, a read of its own, by the
  user's ID and the login's hash, `stillLoggedIn`: a join would have
  changed each layer's `users.byID`, which the API's tokens, the mail's
  jobs and a passkey's login read a user by too.
- **The ID, auth's; the table, the starter's:** `Login` makes it with
  `rand.Text`, 26 characters, as it keeps the password's fingerprint, under
  `tug.auth.login`; what an app keeps of a login, and where, is its own.
  The table keeps the ID's SHA-256, as an API token's is kept, and so does
  `browsers`, a browser's.
- **A login from before, with no ID, ends:** a session from an app that
  didn't keep its logins has no row, and logs in again, once.
- **Its end, as the session's:** a session lasts its lifetime from its
  last response, so a row keeps that lifetime, which `Session.Lifetime`,
  new, says: its own, as `SetLifetime` set it, or else the Store's. Its
  end is its last sight and that lifetime, which a sight moves on. The
  page lists the logins whose end hasn't come, and `prune-logins` deletes,
  every hour, those that ended over a minute ago, as a row's last sight
  is up to a minute behind its session's.
- **A new password, as before:** it ends every other login by its
  fingerprint, and every row of the account's goes with it, in its
  transaction; the browser that set it logs in again, with a row of its
  own. A hash made again with newer settings, at a login, is a new hash
  too, and ends the rows as it ends the logins.
- **Logging out, ending the row:** `logout` deletes its row, then empties
  the session, and deleting the account deletes its rows, by their key.
- **The others, after the password:** `DELETE /settings/logins/{id}`,
  `logins.destroy`, and `/settings/logins`, `logins.destroy-others`,
  behind `passwordConfirmed`, as the security page is. A login of another
  account's, or this browser's own, which logging out ends, is a 404, as
  one that isn't there.
- **A new browser, by a cookie of its own:** `tug_browser`, an ID from
  `rand.Text`, HttpOnly, `SameSite=Lax`, and Secure by an `https://`
  `APP_URL`, given again at each login, for a year, and `browsers`, the
  hashes of the IDs each account has logged in from, with when each was
  last seen, which `prune-logins` deletes after a year. A login from a
  browser with no such cookie, or one the account hasn't had, is new; the
  same browser on a new address isn't. Registering, a reset and a new
  password are no logins to tell of; a reset that goes on to a second
  factor marks the session, `reset-login`, so the login its code finishes
  isn't either, and a login with the password unmarks it, as a reset left
  at its code began no login of the password's.
- **Told of in the login's transaction:** the row, the browser and the
  notification are written in one transaction, which the notification's
  mail is pushed in, so a login that can't be told of, as with the jobs
  table gone, isn't made: its browser gets an error, and its session,
  with no row, is no login. The notifications' test that takes the jobs
  table away logs in again from its own browser, which is told of
  nothing.
- **The browser's name from its User-Agent:** `browserName`, a few lines,
  with no dependency, and no place from the address; the row keeps the
  User-Agent as it came, its first 512 bytes. One it doesn't know is "a
  browser on Linux", or "a browser", in lower case, as the notification's
  line and the flash say it in a sentence, and the page writes a name
  with a capital.
- **Its names:** the type is `Browser`, the security page's prop
  `browsers`, and the store `a.browsers`, as `Login` is the login page's,
  and `a.logins` the throttle of logins already.
- **An event stream, as it is:** a browser whose login ends keeps its
  `/broadcasts` stream until it connects again, but each reload an event
  starts is a request, which finds no login.
- **Looked at in each frontend:** the security page, with a second
  browser, a Firefox on Windows by its User-Agent, listed, at a desktop's
  width and a phone's, and the notification's line, in screenshots of the
  apps the browser suite makes.
- **Tests:** in package session, a session's `Lifetime`, the Store's, its
  own, and the Store's again after `Clear`; in package auth, a login's ID
  new at each `Login`, and gone at `Logout`; in the starter's tests, each
  login a row, listed with this browser's first, one ended logging its
  browser out at its next request, the others ended, this browser's left,
  a new password ending the others' rows, a login from a new browser told
  of, in the bell and by mail, and one from a known browser not, nor one a
  reset began, but one with the password after a reset left at its code,
  a login with no row logged out, the last sight written once a minute,
  `prune-logins` deleting the logins ended and the browsers long unseen,
  and browsers' names by their User-Agents, on SQLite, Postgres and MySQL;
  and in the browser suite, in each frontend, a second browser logging in,
  told of in the first's bell, then logged out from the first's security
  page, and sent to the login page at its next visit.

## M45 · Built-in HTTPS — done

`Run` served plain HTTP, and the guide's Deployment had TLS end in front
of the app: at a proxy, a load balancer, or the platform. On one machine,
as the starters' SQLite runs, that was a server of its own beside the
binary that's meant to be the whole app: Caddy or nginx, set up with its
certificates, or kamal-proxy. Rails 8 puts Thruster, a Go program, in
front of Puma for it, with certificates from Let's Encrypt; Caddy gets
its own; and Go's `golang.org/x/crypto/acme/autocert` does, in the module
tug has for argon2id. Over HTTPS, Go's server speaks HTTP/2 too, which
lifts the six connections a browser opens to a site over HTTP/1.1, of
which each page's event stream, as the auth starter's bell, holds one.
tug had `Run` and `Serve`, its `Config` from the environment, `APP_URL`,
and the session cookie's `Secure` and HSTS from it. Released as
v0.40.0.

- **Certificates from Let's Encrypt:** package `letsencrypt`, whose
  `Manager` an app's `main` gives its `Config.TLS.Certificates`, as the
  starters' does: with `TLS_DOMAINS` set, as
  `example.com,www.example.com`, `Run` serves HTTPS on `:443`, and
  HTTP/2, with a certificate for each domain from Let's Encrypt, by
  autocert, kept, and renewed before it runs out.
- **Port 80, for the challenges and the way in:** `:80` answers Let's
  Encrypt's HTTP-01 challenges, and sends every other request to its path
  over HTTPS.
- **A certificate of the app's own:** `TLS_CERT` and `TLS_KEY`, files, in
  place of Let's Encrypt's, as Cloudflare's origin certificates or a
  company's own CA's are, read again as they change.
- **`Config.TLS`:** a `tug.TLS`, the same for an app that makes its own
  `Config`: `CertFile` and `KeyFile`, or `Certificates`, a source of
  certificates, `tug.Certificates`, as `letsencrypt`'s, and `HTTPAddr`;
  `letsencrypt.Config` has the domains, where the certificates are kept,
  and the CA.
- **The starters:** their `main` gives the `Config` what
  `letsencrypt.FromEnv` makes; their images keep the certificates in
  `/data/certs`, on their volume, which the plain starter's gained, and
  say how to run them with HTTPS; `.env.example` has the variables, and
  `.gitignore` and `.dockerignore` leave `certs` out.
- **The guide:** Deployment, HTTPS on its own, beside Behind a proxy, its
  ports below 1024, a certificate of the app's own, and its variables;
  Routing's `Config.TLS`, `Run` and `Serve`, and their log; the CLI's
  `tug dev`; and the README.

Choices made on the way:

- **autocert, not an ACME of tug's own:** ACME, RFC 8555, is an account
  key, signed requests and their nonces, orders, challenges, a CSR and a
  chain, and renewal, which the Go team keeps in
  `x/crypto/acme/autocert`, in the module tug has; it brings `x/net`'s
  `idna`, for domain names, a module of theirs too, which `letsencrypt`
  reads `TLS_DOMAINS` with as autocert does, and with it x/text's Unicode
  tables, from a module tug has already, through the validator.
- **In a package of its own:** autocert, with what it brings, adds about
  1 MB to a stripped binary, the plain starter's 10.7 MB on Linux, on Go
  1.26. Package `letsencrypt` imports it, and package tug adds only what
  needs `Run`, on the standard library, in `tls.go`: both ports, their
  shutdown, and the files, with any source of certificates `Config.TLS`
  is given. An app that doesn't import `letsencrypt` doesn't build
  autocert, as a test of package tug's dependencies says; the starters
  do, as one machine is where they're meant to run.
- **A source of certificates by its methods:** `tug.Certificates` is
  `GetCertificate`, as `tls.Config`'s, and `Run` looks for more, as the
  queue looks for a Store's extras: `Hosts`, the names, for `:80`'s
  redirect and `APP_URL`'s check; `HTTPHandler`, which `:80` answers
  through; `TLSConfig`, whose `NextProtos` the handshake offers, as
  `acme-tls/1`; and `Run`, which runs beside the server once both ports
  listen. The middle two are `autocert.Manager`'s own, so an app's own
  Manager is a source as it is. A nil source is none, so the nil Manager
  `letsencrypt.FromEnv` returns without `TLS_DOMAINS` goes straight into
  `Config.TLS.Certificates`, as the starters put it, rather than serve
  HTTPS with no certificates.
- **In Run, from the environment:** `ConfigFromEnv` reads `TLS_CERT`,
  `TLS_KEY` and `HTTP_ADDR`, and `letsencrypt.FromEnv` reads
  `TLS_DOMAINS`, `CERTS_PATH` and `ACME_URL`, and makes none without
  `TLS_DOMAINS`. With neither, nothing changes: `Run` serves HTTP on
  `ADDR`. With either, `Run` serves HTTPS on `ADDR`, `:443` by default,
  and HTTP on `HTTP_ADDR`, `:80`, and shuts both down together, through
  `serveAll`, `Serve`'s loop for more than one server. What doesn't add
  up, a certificate without its key, files beside a source, files that
  don't load, or an `APP_URL` that isn't one of the domains, is an error
  `Run` returns, not a panic of `New`'s, so the app's commands, and tug
  gen, which don't serve, run as they did. `Serve` serves the listener
  it's given, as before, which its doc says of a TLS one.
- **Only the domains named:** a certificate is asked for only for
  `TLS_DOMAINS`, by `autocert.HostWhitelist`. A name in them that Let's
  Encrypt can't check, an address, a wildcard, or one with no dot, as
  `localhost`, is an error of `New`'s. `APP_URL`'s host is one of them,
  by `Hosts`, which `Run` checks, or the app doesn't start.
- **Asked for as the app starts:** `Manager.Run` asks for each domain's
  certificate, all at once, once both ports listen, by a hello that
  offers ECDSA, as a browser's does, and logs how each went, "a
  certificate is ready" or "couldn't get a certificate". It returns once
  each has been asked for, or as the app stops, nil either way, so an
  order under way, which autocert has no way to stop, doesn't hold the
  shutdown up, and a domain that failed is asked for at its first
  handshake.
- **Both challenges:** autocert tries TLS-ALPN-01, on `:443`, before
  HTTP-01, on `:80`, so `:443` offers `acme-tls/1` beside `h2` and
  `http/1.1`, from `Manager.TLSConfig`.
- **Kept on the disk:** the account's key and the certificates are in
  `CERTS_PATH`, `certs/` by default, through `autocert.DirCache`, which
  writes them for the app's user alone. The images set it to
  `/data/certs`, on their volume. `letsencrypt.Config`'s `Cache` takes any
  `autocert.Cache`. The guide says to empty it after a try on the
  staging, as autocert serves a certificate it has kept, whoever's CA's.
- **The way in:** `:80`'s `toHTTPS` sends a request for one of the
  domains, or of the names the files' certificate is for, by its
  `VerifyHostname`, a wildcard's too, to `https://`, with its host, the
  HTTPS port when that isn't 443, path and query, by a 308, and one for
  any other host to `APP_URL`'s, or else the domains' first, or the
  certificate's first name that isn't a wildcard, or with none, a 421. A
  source without `Hosts` has every host sent to itself.
- **Let's Encrypt's terms:** autocert's `AcceptTOS`; setting
  `TLS_DOMAINS` is the operator accepting them, which the guide says,
  with the link. No email.
- **The CA's address:** Let's Encrypt's, or `ACME_URL`, an `https://`
  address, as `letsencrypt.StagingURL`.
- **A certificate's files, read again:** `certFiles` reads them as the
  app starts, and again at a handshake once a minute has passed since it
  last looked, when either's modification time has changed; a pair that
  doesn't load leaves the last in use, logged as a warning, and isn't read
  again until a file changes once more.
- **HTTP/2 by ALPN:** `Run`'s TLS offers `h2` and `http/1.1` itself, so
  Go's server agrees on HTTP/2 in the handshake, and `c.Events` flushes
  through it, as a test has. Shutting down with HTTP/2 connections open
  takes up to a second more, as Go's server gives a client a second to
  go after its GOAWAY.
- **The handshakes that fail, at Debug:** the `http.Server`'s own log,
  `serverLog`, has a failed handshake at Debug, as a server on `:443`
  sees scanners all day, and the rest at Warn, as before. A source's
  failure for one of its own names, as a renewal Let's Encrypt refused,
  is logged as a warning by `getCertificate`, "no certificate for a
  handshake".
- **The request's scheme and address:** over HTTPS in the app, a
  request's `TLS` is set, so the session cookie is `Secure` by itself,
  and `c.IP()` is the browser's, with no `TRUSTED_PROXIES`.
- **tug dev and the tests, as before:** `tug dev` leaves `TLS_DOMAINS`,
  `TLS_CERT`, `TLS_KEY` and `HTTP_ADDR` out of the app's environment, and
  says so; tests use `ServeHTTP` or `Serve`.
- **Ports below 1024:** Docker gives the right to listen on them in a
  container, where the images' nonroot user listens on them as it is; on
  a machine of its own, systemd's `AmbientCapabilities=CAP_NET_BIND_SERVICE`
  does, which the guide shows.
- **Not on demand, and no wildcards:** a certificate for a domain a
  customer points at the app, and `*.example.com`, which takes DNS-01,
  are left to a proxy, or a later milestone.
- **Pebble, with what Let's Encrypt sends:** Pebble, Let's Encrypt's CA
  for tests, leaves the order's address out of its answer to a finalize,
  which Let's Encrypt sends, and the ACME client waits for the
  certificate at; the tests' transport, `asLetsEncrypt`, puts it in. CI
  runs Pebble on the runner, as `go install`'s, with
  `pebble-challtestsrv` as its DNS, every name at 127.0.0.1, as a
  service's container would check its own ports.
- **Tests:** in package tug, HTTPS with a certificate the test makes: a
  request answered over HTTP/2, the session cookie `Secure`, an event
  stream's first event sent while it's open, the files read again a
  minute after they change, and not before, and a pair that doesn't load
  leaving the last; `:80`'s 308, with its path, query and method, to the
  request's host, and another host's to `APP_URL`'s, or the
  certificate's; a source asked for its challenges, its protocol, its
  `Run` once both ports listen, a handshake it can't answer for its own
  name a warning, and the rest at Debug; what doesn't add up stopping the
  app, an `APP_URL` that isn't one of the domains among it;
  `ConfigFromEnv`'s variables, none of them serving HTTP as before; and
  package tug's dependencies, by `go list -deps`, with no autocert in
  them. In package `letsencrypt`: the names it takes, `FromEnv`'s
  variables, a challenge's path answered for the domains alone,
  `acme-tls/1` offered, a handshake for another name asking the CA for
  nothing, `Run` logging a domain it couldn't get, and returning as the
  app stops; against Pebble, when `TUG_TEST_ACME` names one, a
  certificate got as the app starts, kept in its directory, and served,
  ECDSA's, at a browser's handshake without another order, and one got by
  TLS-ALPN-01 alone, with nothing on `:80`. In the CLI, `tug dev` leaving
  the variables out.

## M46 · Passkey-only accounts — done

An account of the auth starter's had a password, whatever else it had:
registering took one, and passkeys came after, which the guide's list of
what the starter leaves out said. A passkey stood for the password
already, since M13, logging in and confirming it's the user, with no code
from the phone, but the password stayed beside it, a way into the account
that can be guessed, phished, or leaked from another site, as a passkey
can't be. tug had `auth.Passkeys`, the `passkeys` table and each user's
random handle, confirming with a passkey, reset links signed over the
password's hash, which a new one ends, the throttles, and mail by jobs.
Released as v0.41.0.

- **Registering with a passkey:** the register page, in each frontend,
  offers a passkey in place of the password, where the browser makes
  them: the name and the email, then a link mailed to the email, whose
  page makes the passkey and the account, its email verified, with no
  password, and logs in.
- **An account with no password:** a password login fails for it, as for
  a wrong password, and as slowly; its passkeys log in, as before.
- **The password, set and removed:** on the security page, an account
  with no password sets one, with no current one to type, and one with a
  password and a passkey removes it. Each ends the account's other
  logins, as a new password does, and is a notification, in the bell and
  by mail.
- **A way in, kept:** an account keeps a password or a passkey: the last
  passkey of an account with no password can't be removed, nor the
  password of one with no passkey.
- **Confirming it's them, with no password:** the page that asks for the
  password again asks such an account for a passkey alone, and deleting
  it asks for a passkey in the password's place.
- **A lost passkey:** the forgotten password page is for a lost passkey
  too. Its link sets a password, as for one forgotten, and the account
  goes on with it, its passkeys kept.
- **Package auth:** `Registrations`, the tokens of the links that finish
  registering with a passkey, signed with a key for their purpose alone,
  over the email, the name and their expiry, as `Resets`' and
  `Verifications`' are.
- **The guide:** Accounts: Registering, with a passkey, Passkeys, Asking
  for the password again, Settings, A forgotten password, or a lost
  passkey, Notifications, Throttles, and package auth's Registration
  tokens, with the line of what the starter leaves out gone; and the
  README.

Choices made on the way:

- **The email first, for a passkey:** the account and its passkey are
  made from the link mailed to the email, not as the form is sent, as a
  password's account is. An account made with a passkey before its email
  is shown to be the registrant's would let someone register another's
  email, wait for its owner to verify it or reset its password, and log
  in after with their own passkey, which no reset ends, where a new
  password ends a registrant's old one: account pre-hijacking. From the
  link, the account starts verified, by `users.addWithPasskey`, new in
  each layer, which inserts the email verified, the handle, and `''` for
  the password, and no verification mail follows. An account with a
  password registers as before.
- **The link, signed, not kept:** `/register/passkey/{token}?email=…&name=…`,
  the token `Registrations`', over the email and the name, for a day, as
  a verification link lasts. `registration` checks a link for the page,
  its options and its passkey alike: one changed or expired goes back to
  register, and once its email has an account, to log in, so what a link
  makes, it makes once. No table of registrations waiting.
- **The routes:** `POST /register/passkey`, `register.passkey`, which
  `Takes` `PasskeyRegistrationInput`; the link's page,
  `register.passkey.create`, `Auth/RegisterPasskey`; its options,
  `register.passkey.options`, which reads the email and the name from
  its query, as the browser's `optionsFrom` posts no body; and the
  passkey, `register.passkey.store`, which `Takes`
  `RegisterPasskeyInput`; each `guestsOnly`.
- **One form, its action switched:** the register page's "Use a passkey
  instead" keeps its form, and switches its action to `register.passkey`,
  with the password's fields gone and "Mail me a link" for its button.
  Inertia's `<Form>` reads its URL as each Precognition check goes, in all
  three adapters, so the email's check as it's left goes to the route the
  form will be sent to; and as no form unmounts, the Vue and Svelte
  pages' dropping of a waiting check stays as it was.
- **Asked for as a reset link is:** the form refuses a taken email, as
  the password's does, as the field is left too, and the mail goes by a
  job, `registration-mail`, which sends nothing to an email that has an
  account by then. An email gets one mail a minute, by the `mails`
  throttle, and an address five asks a minute, by `registration-asks`.
- **The handle, made with the options:** the passkey's handle is made as
  its options are, random, and kept in the session's ceremony, as before,
  from which `FinishRegistration` gives it for the account. The passkey is
  named by `browserName`, as "Chrome on macOS", with a capital
  (`capitalized`), as "A browser" for one it doesn't know.
- **No password, as an empty hash:** `password_hash` is `''`, not `NULL`,
  so no migration changes the column, in three databases:
  `CheckPassword` checks a password against its decoy for it, `Current`'s
  fingerprint is of `''`, and a reset token is over `''`, which a first
  password ends. `User` has `Password`, `password` in its JSON, whether
  the account has one, which the pages read. Package auth's docs say so
  of `Login` and `CheckPassword`.
- **The password, removed as a new one is set:** `newPassword`, which a
  new password, a first, and none share, stores the hash, ends every
  login and its row, notifies, and logs this browser in again.
  `PasswordInput`'s `current_password` has no tag: the handler asks for
  it of an account with one.
- **A way in, always:** "Add a password or another passkey first: an
  account needs a way in." for the last passkey, and "Add a passkey
  first: …" for the password, each a flash. A reset link is how back in
  for a lost passkey, as for a forgotten password: it was a way in for
  whoever has the email already, and isn't one more.
- **Two-factor logins, as they are:** a code after a password, and after
  a reset link, whether the account has a password or not, so for one
  without, it guards the link that would set one.
- **A passkey checked as a password is:** `checkPasskey`, which confirming
  with a passkey and deleting an account with no password share, counts
  in the `passwords` throttle, and says "try again" to an account with no
  password, without "or type your password". Deleting sends the passkey's
  answer to the options `password.confirm.passkey.options` makes, as
  `credential`, beside `password`, neither tagged.
- **The words:** the forgotten password page is "Forgotten your password,
  or lost your passkey?", the login page's link to it "Forgotten it?" as
  before, and the confirm page "Confirm it's you", in all three. The
  reset mail of an account with no password says "Set a password", and
  its flash "Your password is set."
- **The notifications:** `password-set` and `password-removed`, in the
  bell and by mail, as `password-changed` is, the second's mail linking to
  the forgotten password page. Registering with a passkey tells of
  nothing, and its passkey is no `passkey-added`. The other kinds' mails
  still said to change the password, which an account with no password
  sets; in v0.42.0, they tell it to remove the passkeys it doesn't know
  (`secureIt`), and the mail of two-factor logins turned off, that a link
  to set a password takes no code.
- **Tests:** in package auth, `Registrations`' tokens, made and checked,
  for another email or name, split another way, expired, and under a key
  rotated out; in the starter's `passwordless_test.go`, with passkeytest's
  authenticator: the passkey path mailing its link, no account before it,
  a taken email refused, a mail a minute, the link's page, a link changed,
  expired or not the app's, the passkey made into a verified account
  with no password, logged in, telling of nothing, and the link again;
  an email registered since; a password login of such an account failing
  as a wrong one does; the password set with no current one, and
  removed, each ending the other logins, and told of; the last way in
  kept; the confirm page and deleting with a passkey; and a reset link
  setting a first password, its passkeys kept, with two-factor's code
  after it. In the browser suite, `passwordless.spec.ts`, in each
  frontend, with Chrome's virtual authenticator: registering with a
  passkey from the mailed link, logging out and in with it, the password
  set and removed, and an account back in by a reset link.

## M47 · Security headers, further — done

M32 had every response say what a browser may do with it, and a
Content-Security-Policy that runs the scripts carrying the response's
nonce alone, and left three things for later: a `Permissions-Policy`,
Trusted Types, and styles by nonce. A page of the app's could still ask
for the camera, the microphone or the browser's location, as a script
that got into it would, and its policy let any inline style in, as
shadcn's components and Inertia's progress bar set them, so a `<style>`
that got into a page, as in a person's text that an escape missed,
restyled the page itself, by its selectors: it hid a warning, or showed
what was hidden, where a style attribute styles only the markup that
carries it; what it loads is the app's own, by `img-src` and `font-src`.
tug had `middleware.Headers`, `middleware.CSP`, a nonce for each response
in its context, which the root template has as `.Nonce`, and the
starters' browser suite, which fails a test whose page says anything in
the console, as a blocked style does. Released as v0.42.0.

- **A Permissions-Policy:** `middleware.Headers` sends one, which turns
  off the powerful features no page of the app's uses: the camera, the
  microphone, the browser's location, payments, USB, serial ports, HID,
  MIDI, capturing the screen, and the Topics API.
  `HeadersConfig.Permissions` allows one, as `{"camera": "self"}`.
- **Styles by nonce:** `CSPConfig.StyleNonce`: `style-src` takes the
  response's nonce in place of `'unsafe-inline'`, for `<style>` elements,
  and a `style-src-attr 'unsafe-inline'` keeps style attributes as they
  were. The root template has `<meta property="csp-nonce" nonce="{{
  .Nonce }}">`, Vite's way of handing its client the nonce for the styles
  it injects, and Inertia's client is given it, for its progress bar's
  style and its error dialog's.
- **The starters:** send both, styles by nonce in all three frontends,
  and `examples/inertia` too.
- **The guide:** Deployment, Security headers, with why Trusted Types
  wait; Routing, the two middlewares; and Pages, the root template's
  nonce, in its meta and on its styles.

Choices made on the way:

- **The Permissions-Policy, in Headers, always:** as nosniff is: a page
  that uses one of the features is the app's to allow, and every other
  page is safer for it off. Off is `feature=()`, for `permissionsOff`,
  the features Chrome knows on every system, as it logs an error for a
  name it doesn't, on each page: `camera`, `microphone`, `geolocation`,
  `payment`, `usb`, `serial`, `hid`, `midi`, `display-capture` and
  `browsing-topics`. `bluetooth` was among them, until CI's browser suite,
  in Chromium on Linux, which has no Bluetooth, found every page logging
  it as unrecognized, as the suite fails on any error in the console.
  Passkeys' `publickey-credentials-get` and `-create` are left at their
  default, the app's own pages, as are `fullscreen` and `autoplay`.
  Firefox and Safari ignore the header, or the features they don't have.
- **A feature allowed, by its allowlist:** `Permissions` is a feature's
  allowlist, `self`, `*`, or origins in quotes, `quotedOrigin`'s, space
  separated, in place of the default's `()`, written as `(self ...)`, or
  `*` alone as `feature=*`; a feature the default hasn't is added after
  them, in order. A name or an allowlist the header can't carry panics,
  as `CSP`'s sources do.
- **Style elements by nonce, attributes as before:** a nonce goes on a
  `<style>`, not on an attribute, which the component libraries set, and
  the server writes into an SSR app's first visit; and a browser ignores
  `'unsafe-inline'` beside a nonce in the same directive. So with
  `StyleNonce`, `style-src` is the nonce and `'self'`, the nonce first as
  in `script-src`, and `style-src-attr` `'unsafe-inline'`, by a
  `directive`'s own `nonce`, as script-src's is. A style set through the
  CSSOM, as React, Vue and Svelte set theirs, is no attribute the policy
  sees.
- **Opt-in, as `StyleNonce`:** a library of an app's that injects a
  `<style>` with no nonce would lose its styles, so the default stays
  `'unsafe-inline'`, and the starters turn it on.
- **The nonce, to whoever injects a style:** Vite's client reads
  `meta[property=csp-nonce]` for the CSS it injects under `tug dev`,
  which was looked at by hand in a `tug dev` of the React auth starter,
  every `<style>` with the nonce and its sheet; the build's CSS is files.
  Inertia's client reads its `nonce` setting, which each frontend's
  `inertia.tsx` (`.ts`) passes in `createInertiaApp`'s `defaults`, read
  from the meta, and none on the server. The auth starter's `app.html`
  has a `<style>` of its own, the page's colour before it paints, which
  takes the nonce, as its script does; and inertia's `nonced` gives the
  styles of a head from SSR the nonce, as its scripts.
- **Radix's dialogs:** react-remove-scroll keeps the page from scrolling
  under a dialog with a `<style>`, whose nonce it takes from `get-nonce`,
  so the React auth starter calls its `setNonce`, with `get-nonce` among
  its packages, as react-remove-scroll's README says to. reka-ui and
  bits-ui inject a `<style>` only for their Splitter and PIN input, which
  the starters don't use.
- **The toasts:** vue-sonner's styles are a stylesheet the Vue starter
  imports, and svelte-sonner's are compiled with its components. React's
  sonner, 2.0.8, injects a `<style>` as it's imported, with no nonce and
  no setting for one, so `components/ui/sonner.tsx` imports
  `sonner/dist/styles.css`, and the React auth starter's `vite.config.ts`
  has `sonnerStyles`, a plugin that turns sonner's call to inject into an
  expression that does nothing, with sonner out of `optimizeDeps`, as the
  dev server's bundle of a package passes by the plugins.
- **tug's own pages, as they are:** the debug page's style carries the
  nonce already, and the mailbox's pages have a policy of their own.
- **Trusted Types, not yet:** Vue's runtime and Svelte's make policies of
  their own, `vue` and `svelte-trusted-html`, but Inertia's client writes
  `innerHTML` in three places, with none: each visit's head elements
  (`Renderer.buildDOMElement`), its progress bar's template, and its
  error dialog's page, and React DOM writes it for
  `dangerouslySetInnerHTML`. Enforced, every visit with a head would
  fail, and a default policy that let Inertia's strings through would let
  any through. So they wait for Inertia's client to make a policy of its
  own; the guide says so.
- **The example's suite:** `examples/inertia`'s suite doesn't fail on what
  a page says in the console, as the starters' does, so a test of its own
  collects the policy's errors across a visit, with the progress bar's
  style loaded.
- **Tests:** in package middleware, the Permissions-Policy, its features
  off, one allowed, one added, `*`, and a bad name or allowlist
  panicking; with `StyleNonce`, `style-src` with the response's nonce,
  `'self'`, the sources added and the dev server's, and no
  `'unsafe-inline'`, and `style-src-attr`, and without it, the policy as
  before; in package inertia, a style of the head from SSR with the
  nonce; in `examples/inertia`, the template's meta with the response's
  nonce, and in its suite, nothing blocked, the progress bar's style
  loaded; in the starters' browser suite, in each frontend, the headers,
  a `<style>` the page didn't bring blocked and reported to the app's
  log, as the script is, Inertia's progress bar's style loaded and a
  toast styled, and every other test's pages saying nothing in the
  console, the dialogs' among them.

## M48 · Coding agents — done

With no page generator, an app's pages, forms and tables are written by
its people, or by their coding agents, which read the code around a change
and write what it has. What the code didn't show, they couldn't know: that
`resources/js/tug` is tug gen's, written again from the Go; that a route
that binds input `Takes` it, and a flash key is declared; that the app's
policy blocks an inline script, an event handler's attribute, and a
`<style>` without the response's nonce, as an agent's quick fix often is
one; and in the auth starter, that a migration that has run isn't changed,
as the app stops at one whose SQL has, and that a handler's writes go in
`a.inTx`, and its mail by a job pushed in it. Nor which commands check a
change: tug gen, `npm run typecheck` and `go test`. An app's README says
what's where, for a person. Most coding agents read an `AGENTS.md` at the
root of the repository they work in, as Claude Code does where there's no
`CLAUDE.md`. Released as v0.43.0.

- **`AGENTS.md`, in every app `tug new` makes:** how to change it, as tug
  has it done, in steps: a page, a form and a test, and in the auth
  starter, a route for users, a table, its migration and its SQL, and a
  job; the rules the code doesn't show; and the checks an agent runs
  before it says a change is done.
- **`CLAUDE.md`, `@AGENTS.md`:** Claude Code's import of it, as Claude
  Code's documentation suggests for a file shared with other agents.
- **Kept true:** the CLI's tests check that each path, `npm run` script
  and name of the app's own an app's `AGENTS.md` gives is the app's, in
  every kind of app.
- **The guide:** Getting started, What's in the app; CLI, `tug new`;
  Accounts, the auth starter's files; the README; and the starters'
  READMEs.

Choices made on the way:

- **One file, for every agent:** `AGENTS.md`, which most coding agents
  read, and a `CLAUDE.md` of `@AGENTS.md` alone, in the plain starter,
  which the auth starter keeps. Claude Code reads `AGENTS.md` itself only
  where there's no `CLAUDE.md`, so one added later, as Claude Code's
  `/init` writes, would hide it; with the import, Claude's own notes go
  under it. Not a symlink, which Claude Code's edits won't write through,
  and a checkout on Windows can make a file of text.
- **How to change the app, not what's where:** the README says what each
  file is, for a person, and `AGENTS.md` points to it, and says how tug
  has a thing done, in steps an agent follows, each with the Go it writes,
  the page `Posts/Index`, its form and its test, and what it mustn't do.
  It's in an agent's context at every turn, so it's short, about 125 lines
  in the plain starter and 195 in the auth starter, and leaves to the code
  what the code shows by itself. The README points back to it.
- **The rules the code doesn't show:** `resources/js/tug` is never edited,
  and a type that's wrong is changed in the Go, then written again; a
  route that binds input `Takes` it, and its form's action is `form()`'s;
  a flash key is declared with `tug.Flash`; no inline script, event
  handler's attribute, or `<style>` without the page's nonce, and no
  `'unsafe-inline'` added to the policy, as a library that injects a style
  is handed the nonce, from the page's meta, as the React auth starter's
  Radix is, and what's blocked, the browser's console says, and the app's
  log; an error is said for the person who gets it, and a text through
  `c.T`, for tug lang; and with SSR, a component runs on the server too,
  with no `window` at a module's top.
- **And the auth starter's:** a user's route is behind `usersOnly` and
  `verified`, and what could hand the account to someone else behind
  `passwordConfirmed` too; a page's props never have a password's hash or
  a secret; a handler's writes are in `a.inTx`, with the jobs about them,
  and no slow work; mail goes by a job; and a migration that has run isn't
  changed, but a new one written, by `tug migrate new`. Its recipes are
  the plain starter's for a user, the handler a method of `*app`'s, handed
  the user, and a table's, as `users.go` and `users_db.go` are, its SQL in
  the app's database's own, `?` or `$1`; and its test is a verified
  user's, `newTestApp` and `verifiedUser`, with the mail from the test's
  outbox.
- **The checks, the agent's own:** `tug gen`, `npm run typecheck`,
  `go vet ./...` and `go test ./...`, with `docker compose up -d` first on
  Postgres or MySQL; `tug routes`, to see the routes, and `tug build`, as
  a deploy builds. Not a browser: the app's tests visit its pages as
  Inertia's client does, by `tugtest`.
- **By the app `tug new` made:** a template for each starter,
  `starter/AGENTS.md.tmpl` and `starter-auth/`'s, which replaces it,
  filled in by the frontend (its files' extension, Vue's props by
  `Pages['Name'] & SharedProps`, Svelte's title by `Head.svelte`, the
  forms by `createForm` in Vue and Svelte, and the layout whose `nav`
  lists the app's pages, `AppLayoutFile`), by the database
  (`DatabaseName`, its placeholders, and compose's server) and by SSR.
  Once made, it's the app's, for its people to change as it grows, and tug
  doesn't write it again.
- **The guide at the app's tug:** its link is to the guide at the version
  the app's `go.mod` requires (`Guide`): a release's tag, the commit a
  pseudo-version names, which go install fetched and is published, and
  main for an app of a checkout's.
- **Kept true by tests:** `notesProblems` reads a made app's `AGENTS.md`,
  outside its blocks of code, which are examples: each span in backticks
  that's a path, a file by its extension, a directory by its slash, or
  anything in `resources/`, is a file or directory of the app's, but what
  tug gen writes as `tug new` installs, and one with a part to fill in, as
  `<Name>`, is an example; each `npm run` script is in its `package.json`;
  and each name of the app's own in backticks by itself, a word in camel
  case, as `usersOnly`, or `a.inTx`, is declared in its package main, or
  is in its frontend, as React's `setNonce`. It runs on every kind
  `writeStarter` makes, with `-short`, and on each app the CLI's tests
  make with `tug new`, where the types are there too.
- **Not tug's own `CLAUDE.md`:** that one is for working on tug, and an
  app's for working on the app.
- **Not skills, or an MCP server:** more than an app's ways need, where
  `AGENTS.md` is text every agent reads, and the commands are the CLI's,
  which an agent runs as a person does.
- **Tried on an agent, after v0.43.0:** a headless Claude Code, in an app
  `tug new -auth` made, asked for a user's posts, read its notes by
  `CLAUDE.md`, wrote the table by `tug migrate new` and its SQL in a
  `_db.go`, the routes behind `usersOnly` and `verified`, the input
  `Takes`, the page in the app's layout and its `nav`, and a test as a
  verified user, and ran the checks, `tug routes` and `tug build` by
  itself. It found what the notes couldn't say, which v0.43.1 fixed: the
  migrate command's test took the starter's own migrations for the newest,
  so an app's first of its own, with a down part, failed it, which now
  goes by the newest's down part, and `growsAMigration` checks; the binary
  `tug build` writes, named for the app, wasn't in `.gitignore` or
  `.dockerignore`; and it left Go that gofmt would change, so the checks
  have `go fmt ./...`. shadcn's CLI, in its 4.x registry, now imports `cn`
  from shadcn's own `cn` package, where the starter's components take the
  app's, from `@/lib/utils`, so the auth starter's notes say, since
  v0.43.2, to change a new component's import, and take the package out.
- **And on Vue with Postgres:** a second agent, the same ask, wrote the
  table in Postgres's SQL, `$1` and `timestamptz`, started its database by
  compose, as the notes' checks say there, and the page with
  `defineProps<Pages['Posts/Index'] & SharedProps>()`, `createForm`, Vue's
  `Head` and the nav in `AppLayout.vue`: each line the notes write per
  frontend and per database held, and shadcn-vue's CLI takes `cn` from the
  app's `@/lib/utils`, so that rule's "if" is React's CLI alone. It ran
  out of turns, where the first had turns to spare, on seeing the app
  itself once its checks had passed: `tug dev`, which serves until it's
  stopped and so answered nothing, and its own binary on `:8080`. The
  notes say, since v0.43.3, that the tests are how a page is checked, and
  that a binary run by hand takes `ADDR=127.0.0.1:8080`.
- **Tests:** `AGENTS.md` and `CLAUDE.md` in each kind of app, each
  frontend plain and with SSR, and with accounts on each database and with
  SSR, with no placeholder left, the guide linked at the version, the
  app's database named, the frontend's forms, compose's database started
  only where there's one, and SSR's rule only with SSR, and each path,
  script and name it gives the app's; the guide's link for a release, a
  pseudo-version and a checkout; and `notesProblems` on notes of its own,
  which finds a script, a file, a directory and a name that aren't the
  app's, and passes over a path with a part to fill in, a page's name,
  what tug gen writes, and a block of code.

## M49 · Sessions kept server-side — done

A session travelled in its cookie, the whole of it, encrypted and
authenticated: tug kept nothing on the server for it, and an app set
nothing up. The price was its size, the 4 KB or so a browser keeps in one
cookie, which is why an account's passkeys are ten at most, whose IDs wait
in the session while it confirms the user, and why a session that outgrew
it wasn't saved at all: the response went out without the cookie, what the
request changed was lost, and the log said to keep less in it. The guide's
answer, IDs in the session and the rest in a database, was the app's own to
write, and left it a session it couldn't grow. Laravel keeps sessions in a
table, a cache or Redis, the cookie carrying the session's ID alone, as
Rails and Django do. tug had the cookie, a database in three layers, the
stores of its own packages, and each store's promises as tests. Released as
v0.44.0.

- **Package session:** `Config.Keeper`, where the sessions are kept. With
  one, the cookie carries the session's ID alone, `rand.Text`'s, as a
  login's is, and the session itself, its values and its flash, goes to
  the Keeper under the SHA-256 of that ID, sealed as the cookie is, its
  additional data the cookie's name and the ID. With none, nothing
  changed.
- **`Keeper`:** `Get`, `Set` and `Delete`, a key of 32 bytes, bytes for a
  value, an expiry, and the clock passed in, as `cache.Store`'s are, which
  satisfies it, as a test spells out. A session the keeper hasn't, or
  whose time has passed, is a new one, as a cookie that doesn't open is,
  and the cookie goes, so the browser stops sending an ID that's no
  session.
- **A new ID for a login:** `Session.Rotate`, which `auth.Login` calls:
  the session keeps its values under an ID of its own, the row of the old
  one deleted once the new one is written, so a session fixed in the
  browser by someone else isn't the one that ends up logged in. `Clear`
  rotates too, so the ID a browser came with is no session once it has
  logged out. With no Keeper there's no ID, and both do nothing.
- **Written once a minute:** a request that changes nothing, flashes
  nothing, and was flashed nothing writes no row while the row it read was
  written less than a minute ago, as a login's last sight is written, and
  an API token's last use; the cookie goes out all the same, so the
  browser's own expiry is exact, and the row's is a minute past the
  cookie's, so it never goes first. One that was flashed something writes,
  since the row holds that flash until a write leaves it out: a test of a
  page that shows a message and changes nothing else, and the page after
  it, which was shown the message again.
- **A keeper that fails:** the request has no session and the log says so,
  and the response writes nothing, so a database that blinks doesn't log
  out every user, or empty the sessions it still holds.
- **The cookies' own sessions, kept:** an app that sets a Keeper over
  sessions already in cookies reads one last time from the cookie and
  writes what it holds to the Keeper under a new ID, so the change logs
  nobody out. The other way round does, which the guide says.
- **`sessiontest`:** `TestStore`, a Keeper's promises as tests, which the
  starter's layers run on their table, as `cachetest`'s and
  `throttletest`'s are run, and `Memory`, a Keeper in memory for an app's
  tests, as `queuetest`'s and `broadcasttest`'s are.
- **The auth starter:** a `sessions` table in each layer (`sessions_db.go`,
  the hash of the ID, the sealed session, and when it expires in Unix
  milliseconds, as the cache's rows are), `prune-sessions` every hour, and
  `SESSION_STORE`, `cookie` by default and `database` for the table, so no
  app made with the starter reads a row for a request that didn't ask for
  one. `sessions_test.go` runs the suite on each layer's table, and the
  app's pages once through the table and once through their cookies, so
  the switch is checked end to end. The plain starter, which has no
  database, keeps the cookie.
- **The guide:** Forms and sessions, Kept on the server; Accounts, The
  sessions; Deployment's environment, `SESSION_STORE`; and the README.
- **Beside it:** the plain starter answers `/up` too, the health check
  only the auth starter had, and the guide's index no longer says the
  roadmap has what comes next, which it has only while something is
  planned.

Choices made on the way:

- **A Keeper of its own, not the cache:** sessions could have gone in the
  cache the starter has in every layer already, which would have needed no
  SQL at all, and `Config.Keeper` takes a `cache.Store` as it is. But a
  cache is cleared, and a cache may throw values out to make room; either
  would log out every user of the app. The starter got a table of its own,
  which nothing clears, and an app that would rather have no table hands
  over its cache knowing both.
- **Three methods, not five:** `Keeper` leaves out `cache.Store`'s `Add`
  and `DeleteIf`, which take a lock, so an app that writes one writes no
  SQL for a lock no session takes; a `cache.Store` satisfies it all the
  same.
- **The ID sealed in the cookie:** the cookie holds the ID inside the
  AES-GCM the whole session was in, under the same keys and with the
  cookie's name as its additional data, so one path reads both kinds of
  cookie, and a cookie made under a key since rotated out is a new
  session, as it was before.
- **The row's key is the ID's hash, its value sealed:** as a login's row
  keeps the hash of its `auth.LoginID`, and an access token its own, so a
  database read out gives up no session and no ID to send as one; the
  seal's additional data is the cookie's name and the ID, so a row moved
  to another ID doesn't open.
- **A new ID when the session is cleared, too:** `Clear` rotates as
  `Rotate` does, which the starter's test found the need for: logging out
  empties the session and then flashes a message for the page it goes back
  to, so the session isn't empty and its row stays. It's a new session's
  row now, holding a message and nothing else, and the ID the browser came
  with is gone, as Laravel's `invalidate` leaves none.
- **Nothing for the app to call:** no `Save`, no `Regenerate` beyond
  `Rotate`, and no error returned where there was none: the Keeper is read
  as the session loads and written as the response starts, where the
  cookie is written, and a Keeper that fails is a log line, as a session
  too large for its cookie is.

## M50 · A page's own language — done

A page said what it said in the request's language, since M20: tug's texts
and the app's, a form's errors among them, through `c.T` and `c.Choice`,
in the language `Config.Locale` chose, or the browser asked for, or the
app defaulted to. The document around it said English. `TemplateData`,
which the root template is rendered with, had the page, its props, the
head and the nonce, and no language, so `app.html` could only write
`lang="en"`, as both starters' and the example's did: a Vietnamese page
told the browser it was English, which hyphenates by it, spell-checks by
it, and reads it aloud in an English voice. The way round was for the app
to share the language as a prop and read it from `.Page.Props`, which is
what the guide said, for want of anything better. tug picks the language
once a request, `App.Locale`, and makes a page's render context in one
place, `pageRequest`, which the error pages go through too. Released as
v0.45.0.

- **`TemplateData.Locale`:** the request's language, for the root
  template: `<html lang="{{ .Locale }}">`.
- **`inertia.WithLocale`:** the language in the request's context, as
  `WithHead` and `WithClearHistory` are, which `RenderStatus` reads
  (`localeFrom`), so an app on package inertia alone says it too, from
  `lang.Catalog.Match` or wherever it keeps the language. Without one,
  `Locale` is "en", which is what the templates said.
- **tug sets it:** `pageRequest` adds `c.Locale()`, so every page, and
  every error page, has the language the texts in it are said in, picked
  once a request as `c.T` picks it.
- **The starters and the example:** `app.html`'s `<html lang="{{ .Locale }}">`,
  in all three frontends, with and without SSR, where a page rendered on
  the server has the root template's `<html>` all the same.
- **`dir` is the app's:** a language's direction isn't in package lang,
  which knows a tag, not a script.
- **The guide:** Pages' root template, `.Locale` beside `.Nonce`;
  Languages' The request's language, with "The page's own `lang`" gone
  from what's not here yet, and a language's direction in its place.
- **Tests:** the template's language from `WithLocale`, and "en" without
  it, in package inertia; a first visit's HTML in the request's language,
  by `Accept-Language`, for a page and for the error page of a request
  that has none, in package tug; the example's first visit, whose
  `app.html` is a real one; and a made app of each kind, run as it's
  deployed with a language of its own, `showsItsHead` and
  `rendersOnTheServer`.

Choices made on the way:

- **A context helper, not a `Config` hook:** `inertia.Config` could take a
  `func(*http.Request) string`, as `Config.Locale` does for tug, but the
  Inertia is made before the App that would answer it (`tug.New` takes
  `cfg.Inertia`), so the starters would wire it the long way round, as the
  guide's `ShareFunc` example has to. The context is where inertia keeps
  what a request renders with already.
- **Not the nonce's way:** the nonce reaches inertia through
  `internal/nonce`, which `middleware.CSP` writes, because both are tug's
  and neither imports the other. An internal package would have done here
  too, and needed no new exported name, but an app on inertia alone
  couldn't write it, and it's the one that most needs to say its own
  language.
- **"en" with nothing set:** a document has to say something, and `lang=""`
  says nothing a browser can use. tug's own apps always set it, since
  `App.Locale` falls back to `Config.Lang`'s default, which is "en" for an
  app with no languages at all.
- **Not a shared prop of tug's own:** tug could share the language with
  every page, which would put it in the props the root template reads and
  in every page's TypeScript. The template needs it, not the page; an app
  that wants it in its pages shares it itself, as the guide shows.
- **A language file for `APP_LOCALE`, in the test:** an app whose default
  language has no file doesn't start, as `lang.Load` says which is
  missing, so the test that runs a made app in Vietnamese writes
  `lang/vi.json` first, which the binary embeds as it's built.
- **The app's own tests don't render the root template:** a first visit
  needs the frontend's build, which `go test` runs before, so the
  starters' tests visit as Inertia's client does, and their `app.html` is
  checked by the CLI's tests, which build an app of each kind and run it
  as it's deployed. The example's own tests render its template against a
  manifest of their own, and check the language there.

## M51 · A page's own words — done

What tug says was in the request's language, since M20, and so was what the
app said from Go, `c.T` and `c.Choice`, a form's errors among it. A page's
own words weren't: they were in its component, in one language, which the
guide's list of what's not here yet had said since. An app in Vietnamese
showed Vietnamese errors beside English buttons, and the starters' pages
were English whatever `APP_LOCALE` said. Its way out was a library of the
frontend's own, react-i18next, vue-i18n or svelte-i18n, with its own files
to keep beside `lang/vi.json`, and its own rules for plurals and
placeholders: two sets of texts, and two ways of saying the same thing.
tug had the catalog, one file a language keyed by the English, once props,
which the client keeps across visits, tug gen, which keeps the TypeScript
in step with the Go, and `tug lang`, which finds the texts the app says.
Released as v0.46.0.

- **The language's texts, shared once:** both starters share the request
  language's texts, `lang.Words.Texts`, as `inertia.Once(...,
  inertia.As("texts:" + locale))`, so a first visit carries them, the
  client keeps them across visits, and a language it hasn't got is a new
  key, sent once. `Share("texts", lang.Texts{})` says their type, as the
  starters' `auth` and `bell` say theirs, and `inertia.LocaleFrom`, now
  exported, is how the ShareFunc knows the language, where it has the
  request and not the App.
- **`t()` and `choice()`, written by tug gen:** `resources/js/tug/lang.ts`,
  beside `pages.ts` and `routes.ts`: the lookup a `lang.Words` does, its
  placeholders (`:name`, and `:Name` and `:NAME` for their cases), the
  forms a text splits by `|`, a form's own counts first (`{0}`, `[2,*]`),
  and the form each of the app's languages gives a count, from
  `lang.PluralIndex`, now exported, so the browser picks the form
  `c.Choice` picks.
- **A hook for each frontend:** `resources/js/lib/lang.ts`, `useLang`,
  React's and Vue's over `usePage`, Svelte's over its `page`, which hand
  the page's texts to that core. A component that isn't a page uses it as
  a page does.
- **`tug lang` reads the frontend too:** the text a `t()` or a `choice()`
  takes first, in the files of `resources/js` by their extension, into the
  same `lang/<tag>.json` as the Go's, so one file is a language, both
  sides of it. It passes over `resources/js/tug`, which tug gen writes,
  and `node_modules`; a text made as the page runs, of a variable or a
  template with a `${}` in it, is the translator's to add, as in Go.
- **The starters:** the plain starter's home page says its own words with
  `t()`, in all three frontends, as the pattern to follow, and its README
  and `AGENTS.md` say how. The auth starter's pages stay English: its
  words are a few hundred, in three frontends, and a step of their own.
- **The guide:** Languages' A page's own words, in place of The frontend,
  which said to use a library; TypeScript's three files; the CLI's `tug
  gen` and `tug lang`; and the line in what's not here yet gone.

Choices made on the way:

- **Shared once, not fetched or built in:** a route that serves the texts
  would be another request, and a page that renders before it has them;
  Vite importing `lang/*.json` would put every language in the build, or,
  as chunks, load the right one after the first render, and need a build
  for a translation. A once prop is there for the first render, SSR's too,
  and costs the page object nothing after it.
- **Rules written by tug gen, not ported by hand:** a plural table in
  TypeScript would drift from `lang/plural.go`, which is Laravel's by
  language; generating it is how tug keeps the TypeScript in step with the
  Go everywhere else, and the browser then can't disagree with the server
  about a count. A table is a digit for each count below 100 and each from
  100 up, as every rule goes by the count, its last digit or its last two,
  and the counts they name are below 100: so the form a count of 100 or
  more takes is the one 100 + count % 100 takes. A digit holds them all,
  as the most forms any language has is six, Arabic's, which a test of
  every language with more than two checks.
- **Which language's rules a text's words take:** `lang.Texts` has `From`,
  the language a text's words are in where that isn't the request's, as
  `lookup` gives `choose` the language it found the words in, not the one
  asked for: a text from `en.json` takes English's forms on the page as it
  does on the server, and a text with no words at all takes them too.
- **A hook, not a module that keeps the texts:** `t()` could read a
  module-level copy, set as each page renders, which would need nothing of
  the frontends. Under SSR one Node process renders for every request, and
  Vue's and Svelte's renders await, so two pages in two languages could
  read each other's texts. The page's props are per render, and a hook
  reads them: `usePage()` in React and Vue, and in Svelte the adapter's
  `page`, which is not a store but an object its components read, as they
  read `page.props.appName`.
- **The whole file, tug's own texts in it:** the texts a page says and
  those the server says are one file, so the browser gets a few kilobytes
  it has no use for, once a language. Sharing only the frontend's own
  would mean telling the Go which texts the frontend says, which only tug
  gen knows, and a generated Go file to say it; the file is small, and the
  app can share less itself.
- **Not a library:** react-i18next, vue-i18n and svelte-i18n each do more
  than this, ICU messages among it, and each does it its own way, with
  files of its own. One file a language, read from Go and from the page,
  is the point; an app that wants ICU can still add one.
- **A group for each quote:** `tug lang` finds a page's texts with a
  regexp, where Go's has no backreference to say "the quote it opened
  with", so each of the three reads with a group of its own, and the one
  that took part is the text. The character before the name keeps
  `format(` and `obj.t(` out, which a test checks along with the quotes,
  the escapes and the files it passes over.

## M52 · The auth starter's words — done

M51 gave a page its own words in the request's language, `t()` and
`choice()` over the same file the server says its texts from, and the
plain starter's home page said two of its words that way. The starter
people build on didn't: every word of the auth starter's pages was English
in its components, whatever `APP_LOCALE` said, so an app that started from
it showed Vietnamese form errors beside English labels, buttons and titles
— the very thing M51 set out to end. It shipped `useLang` and the texts
prop, and used neither. There were about 110 texts a frontend, in about
150 places, and the three frontends say the same words, as they're one app
word for word. Released as v0.47.0.

- **Every page, component and layout:** `useLang`, and `t()` where the
  words are: in the markup, in the attributes a person reads, a
  placeholder and an `aria-label` among them, in a page's title,
  `<Head title={t('Log in')} />`, which the auth starter's pages give
  themselves, and in what a handler says, as a passkey's
  "Your browser didn't use a passkey". 26 components in React took the
  hook, 27 in Vue and 27 in Svelte.
- **`text()`, for a word a hook can't reach:** new in the TypeScript tug
  gen writes, it says a text as it is, for `tug lang` to find, and what
  reads it says it with `t()`: a page's static `layout` title and
  description, the nav's and the settings pages' names, the error page's
  statuses, and the home page's cards, each an array the page keeps
  outside its markup.
- **A count, after all:** the bell's label is the one text the starter has
  with a count in it, "Notifications, 1 unread|Notifications, :count
  unread", which `choice()` says, so a language gives it the forms it has.
  The plan said there were none.
- **Left in English:** the app's own name, an example address, the names of
  files and the code the dashboard's hint cards and the home page's footer
  show, whose sentences are woven through `<code>` elements, and the
  components the shadcn registry wrote, which an app takes as they come.
- **Nothing reads differently until there's a file:** with no
  `lang/<tag>.json`, every text says itself, so the pages read as they did
  and the browser suite, which finds them by their words, passes
  unchanged.
- **Checked by a language, not by the wrapping:** a text that says itself
  looks right whether or not it ever reached the catalog, so
  `tug_test.go`'s `withLanguage` writes a `lang/vi.json` with words for
  what a made app's home page says, and `rendersOnTheServer` reads them
  back out of the HTML Node rendered, for every kind with `-ssr`: the auth
  app's "Log in" and "Accounts", and the plain one's "Say hello".
- **The three say the same words:** `tug lang`'s `pageTexts` over the
  frontends' own sources, as a test, says that React's, Vue's and Svelte's
  texts are one set, but for a frontend's own name and the home page's
  title, which Svelte alone says in its page.
- **The guide:** Accounts, what the starter says and what stays English;
  Languages, `text()` and where it's read.

Choices made on the way:

- **The mail isn't in it:** the starter's mail is English in its Go,
  `"Verify your email for "` and the rest, and it isn't a request's to
  say: a mail is made by a job, which would have to carry the language it
  was pushed from, as `middleware.CarryRequestID` carries an ID, or read
  one the user picked from a column the starter hasn't got. Its own
  milestone, after this.
- **The English is the key:** a text is its own key, as the catalog has it
  since M20, so a page says the words it reads and a translation is keyed
  by them. No `auth.login.submit` to look up, and no file of keys to keep
  beside the pages.
- **Said where it's read, not handed down:** a component could take its
  words as props from the page that uses it, which would keep `useLang` to
  the pages. The starter's components are the words' own place — a
  button's label belongs to the button — and `tug lang` finds them
  wherever they are.
- **A sentence of parts stays parts:** a sentence woven through an element,
  as "Added :date, last used :date" is through a date, is a text for each
  part, each with its own placeholders, rather than one text for every
  combination of them. A translator sees the parts in order in the file.
  Where a sentence has two states, as the dashboard's two-factor line, it
  is a whole text for each, so a language can put it in its own order.
- **The hook goes after the imports:** in Vue and Svelte it sat at the end
  of the script, which read well until an error page's derived title said
  a word before it: Svelte's checker calls that a variable used before its
  declaration. It goes above what uses it now.
- **No translation shipped:** tug ships no `lang/vi.json`, here or
  anywhere, as `tug lang` writes one for whoever wants a language, with
  every text empty. The starter's `lang/` stays empty but for its
  `.gitkeep`.

## M53 · The mail's language — done

M51 and M52 left one seam: an app in Vietnamese showed Vietnamese pages and
sent English mail. Every text the auth starter mailed was English in its Go
— `"Verify your email for "`, the greeting its template wrote, the line
about the button that didn't work — and a mail isn't a request's to say:
it's made by a job, which has no `Ctx`, no `Accept-Language`, and nothing
to ask. tug had the catalog, `lang.Catalog.In`, which is there for exactly
this, `Config.Locale`, which the guide already told an app to read a user's
row with, and jobs that carry what they're pushed with. Released as
v0.48.0.

- **A language on the account:** a `locale` column in the `users` table of
  each layer, in the type each database has for a tag (`TEXT`, `text`, and
  MySQL's `VARCHAR(35)`), empty for the app's default, written from
  `c.Locale()` by both ways an account is made: the password's `add` and
  the passkey's `addWithPasskey`.
- **The mail is in its reader's language:** `a.words(locale)`, the app's
  catalog `In` a language, and every mail job says its texts with it,
  `w.T("Verify your email for :app", "app", appName)` and the rest — 51 of
  them, the eight notices' among them, which take the words as their first
  argument now, as `secureIt` does. `message.Words` carries them, and
  `Greeting` and `Fallback` are the template's own words said in them.
- **The one mail with no account yet:** the passkey registration's, whose
  `RegistrationMail` carries a `Locale`, `c.Locale()`'s at the push.
- **The pages follow it too:** `logIn` puts the account's language in the
  session, and `Config.Locale` reads it, so someone who registered in
  Vietnamese sees Vietnamese pages on any browser they log in from, and
  their mail says the same words.
- **`env.Words`:** the `fs.FS` the languages load from is one of `newApp`'s
  env, so the app's own tests can give it a language:
  `newTestAppSaying(t, "vi", words)`. Its tests couldn't before, which is
  why M50's and M52's are checked by the CLI's instead.
- **Tests, in the app:** an account keeps the language it registered in,
  and its mail greets in it; a reset someone else asks for in English is
  still mailed in the account's; a page's `texts` prop is the account's
  language whatever the browser asks; and the registration mail is in the
  language of the browser that asked.
- **The guide:** Languages, what a job says and how it knows; Accounts, The
  mail's language.

Choices made on the way:

- **The reader's language, not the request's:** a `queue.Carrier` could
  hand every job the language it was pushed from, as
  `middleware.CarryRequestID` hands it the request's ID, and for a mail
  that would be wrong: mail about an account goes to its owner, who often
  isn't the browser that caused it — a login from a browser they don't
  know, an email change told at the old address, a reset someone else
  asked for. The owner's language is theirs to keep, and a request's is
  whoever is asking. Only the mail with no account to read takes the
  request's, in its payload, where it's plain to see.
- **The session carries it, the column keeps it:** `Config.Locale` runs
  for every request, so reading the column there would be a query a
  request. The column is the account's, and the session is the copy a
  login takes, which `Clear` drops with the rest when it logs out.
- **In the users table's own file:** the column went into
  `create_users.sql`, as M33's decision has it, since no app made with the
  starter runs in production yet.
- **The catalog reaches the app after it's loaded:** `newApp` makes the
  app before it loads the languages, so `a.lang` is set after, not in the
  literal. A nil catalog says everything in English, which is what the
  first run of the tests showed, and nothing else.
- **No picker:** a language the user chooses from a list is another
  settings page in three frontends, and the column already follows the
  browser that registered. The guide says an app that wants one writes the
  column from it.
- **Still no translation shipped:** the mail says English until there's a
  `lang/<tag>.json`, as everything else does.

## M54 · Dates and numbers — done

M50 to M53 put every word in the reader's language and left the figures in
English. A Vietnamese app wrote 21 Oct 2026, in American order, with a
literal UTC after it: the three starters said every date with
`toLocaleDateString('en-US', { dateStyle: 'medium', timeZone: 'UTC' })`,
in fifteen places, the locale written in though the page had carried its
own since M51's texts prop. Go was no better off: `Choice` filled `:count`
with `fmt.Sprint`, so ":count bài viết" said 1234 where Vietnamese writes
1.234. The browser has all of this right in `Intl`, and the Node that
renders a first visit has the same ICU; Go has `strconv` and no table of
what a language does. Released as v0.49.0.

- **Numbers in `lang`:** `number.go`, a `group` and a `point` for
  forty-six languages and for Mexican Spanish, whose numbers aren't
  Spain's, as CLDR has them, with `Words.Number(n)` and
  `Words.Decimal(n, digits)` by them, for the numbers Go says itself: a
  mail, a log line, a command's output. A language the table doesn't name
  says its numbers as English does.
- **The count, which is a quantity:** `Choice` says `:count` through
  `Number`, and a page's `choice()` through the `number()` beside it, so
  the two still say a count alike. The other values a text names are
  `fmt.Sprint`'s still: a year, a port, an ID or a version isn't a
  quantity, and 2.026 would be wrong.
- **The zone the app names:** `Config.Zone`, an IANA name, which
  `ConfigFromEnv` reads from `APP_TIMEZONE` and `New` checks with
  `time.LoadLocation`, as it checks `URL`; empty is UTC, which is what the
  apps showed before. `lang.Texts` carries it, `Zone`, which the starters
  fill in beside the words, in the once prop the pages already get.
- **Dates and numbers in the page:** tug gen writes `number()` and
  `date()` into `resources/js/tug/lang.ts`, `Intl.NumberFormat`'s and
  `Intl.DateTimeFormat`'s of the page's own locale, with their own
  options, and `DateLike`, what a page can say a time from: a `Date`, the
  milliseconds, or the string a Go `time.Time` is in JSON.
- **The reader's own zone, once the page is mounted:** each frontend's
  `useLang()` hands back `n()` and `d()`, and `d()` gives `date()` the
  reader's zone once the page is in their browser, and the app's until
  then, which is what the server rendered: React keeps it in `useState`,
  from an effect; Vue in a `ref` of the module, from `onMounted`, as every
  page is in the one browser; and Svelte in a `$state`, in
  `lib/zone.svelte.ts`, as a rune outside a component needs a `.svelte.ts`
  module of its own.
- **The fifteen places:** the dashboard's "since", the logins' and the
  passkeys' last use, the tokens' dates and the notifications' times, five
  pages in each of React, Vue and Svelte, which are one app word for word.
  Each page's helper is an arrow now, `d(at, { dateStyle: 'medium' })`,
  where the hook reaches it, and the notifications page's time says the
  name of the zone it's in where it said a written-in UTC.
- **Tests:** `lang`'s numbers in each shape the table has, a count a
  thousand apart, and a value of the app's own written as it comes;
  typegen's, for what it writes; tug's, for the zone read from the
  environment and a name that isn't one; the CLI's, that a served app's
  page carries the zone, in every kind of app it makes; and the browser
  suite's `dates.spec.ts`, in a browser in Ho Chi Minh, which sees the
  zone's own name where the server rendered UTC.
- **The guide:** Languages, Dates and numbers, with the zone and what's
  left for an app; Deployment, `APP_TIMEZONE` in its table.

Choices made on the way:

- **`Intl` in the page, a table in Go:** the other way was Go formatting
  and the page taking a string, as an inertia-laravel app's Carbon does. A
  string can't be said again another way, the reader's zone is the
  browser's to know, and the Node that renders a first visit has the ICU
  the browser has, so a page is where a date belongs. Go says what has no
  browser to say it.
- **Not `golang.org/x/text`:** its `number` and `message` are CLDR for
  every language, and they would be in every app's build, as `lang` is a
  package tug itself imports — unlike autocert, which only package
  `letsencrypt` has. Of all CLDR holds, two fields are what a number
  needs. An app that wants the rest takes `x/text` itself, as the starters
  take their database drivers.
- **Two fields, so some languages wait:** left out of the table are the
  languages whose digits aren't the Latin ones Go writes, as Arabic's, and
  those whose thousands go in twos past the first three, as Hindi's lakh,
  which a separator alone can't say. They say their numbers as English
  does in Go, and right in a page, where `Intl` has every language's way.
- **Dates in Go still wait for a mail that says one:** nothing tug or the
  starters mail says a date, and a date needs more than two fields: an
  order for each language, and month names, which would be texts in the
  catalog for `tug lang` to ask for. `Config.Zone` is there for it, and
  the zone's own files, which the distroless images carry and an app on
  `scratch` adds with `time/tzdata`.
- **The time's parts, not its styles:** `Intl` throws for `dateStyle` or
  `timeStyle` beside a part of its own, `timeZoneName` among them, so the
  notifications page, which wants the zone's name with its time, names the
  parts it wants instead: the day, the month, the year, the hour, the
  minute, and the zone, short.
- **No date in the CLI's served pages:** the plan had one read out of a
  page's HTML. The pages that show a date are behind a login, which those
  tests' first visit can't do, and the plain starter's home page has none,
  so they check the zone reaches the page instead, and the browser suite
  checks the date, where a browser logs in and the console the suite
  watches fails a page that says a hydration mismatch.
- **Vue's hook, straightened:** M52's insertion left `import { useLang }`
  and the hook indented by two spaces in twenty-seven Vue files, where a
  `<script setup>` block has none. Five of them were open for their dates;
  the rest went the same way.
- **Money and sorting stay the app's:** a currency's symbol, where it goes
  and how many digits it keeps is the deep end of CLDR, and sorting in a
  language's order is `x/text/collate`'s. The guide says both are the
  app's, as it says a language's own words are its file's.

## M55 · A language's direction — done

M50 to M54 made an app say everything in the reader's language: its words,
its pages' own, its mail's, and its figures. An app in Arabic or Hebrew got
all of that and a page laid out backwards. The document said
`<html lang="ar">` and no more, so the browser left the page left to
right: each sentence read right to left, as bidi has it, and everything
around the sentences — the menus, what was padded on which side, the
chevron that points at a submenu — stayed where an English page has it.
The starters had fifty-two utilities that named a physical side, and one
icon that points. Released as v0.50.0.

- **A table in `lang`:** `dir.go`, the eighteen languages written right to
  left, Arabic to Yiddish, and the nine scripts, with `Dir(locale)`,
  "rtl" or "ltr", as `PluralIndex` is a function of a tag, and
  `Words.Dir()` beside it. A tag that names its script is written the
  script's way, whatever the language usually is: `ar-Latn` is left to
  right, and `pa-Arab` right to left.
- **The document says it:** `inertia.TemplateData.Dir`, which `WithDir`
  carries as `WithLocale` carries the language and `DirFrom` reads, "ltr"
  for a context that has none; tug fills it in beside the language, from
  `lang.Dir(c.Locale())`, and both starters' `app.html` is
  `<html lang="{{ .Locale }}" dir="{{ .Dir }}">`. Package inertia keeps no
  table of its own, as it imports no lang.
- **The pages know it too:** `lang.Texts` carries `Dir`, which `Texts()`
  fills in from the language itself, unlike `Zone`, which is the app's to
  say, and each frontend's `useLang()` hands it back as `dir`.
- **The starters mirror:** forty-nine utilities became the logical one —
  `ms-` and `me-`, `ps-` and `pe-`, `text-start`, `start-` and `end-`,
  `rounded-e-` — across twenty-four files, `components/ui`'s among them,
  and the submenu's chevron flips with `rtl:rotate-180`. The plain
  starter's own CSS takes `border-inline-start`.
- **The menus open from the right way:** every kit takes the direction as
  a prop of the menu's root and defaults it to "ltr" — Radix's, reka-ui's
  and bits-ui's alike — so each starter's user menu is
  `<DropdownMenu dir={dir}>`, from the hook.
- **Tests:** `lang`'s directions, with a region, a script and a language
  it doesn't name; inertia's root template, which says both now; the
  CLI's served pages, in Arabic, `<html lang="ar" dir="rtl">` in every
  kind of app it makes; and the browser suite's `direction.spec.ts`, in a
  browser that asks for Arabic, where the document says it and the button
  that shows a password sits at the field's left.
- **The guide:** Languages, a language's direction; Pages, the root
  template's `.Dir`; and both starters' notes, in Tailwind's words for the
  auth one and in CSS's for the plain one, which has no Tailwind.

Choices made on the way:

- **A table, not a tag's script:** a BCP 47 tag doesn't say which script
  it's written in, and asking for one, `ar-Arab`, is no app's habit. The
  languages written right to left are few and don't change, so a set of
  them is the whole table; a tag that does name a script is written that
  script's way, which is the one case the languages alone would get
  wrong.
- **M50's line, redrawn:** that milestone left the direction to the app —
  "a tag doesn't say its script" — and said so in `TemplateData.Locale`'s
  own doc. The table answers it: `lang` knows which languages are written
  which way, so tug can say it, and an app that had to write its own
  `dir` no longer does. Package inertia still holds no table: it carries
  what it's given.
- **Logical properties, not `rtl:` on everything:** Tailwind has both, and
  a logical property mirrors by itself, in every language, with no variant
  to forget. `rtl:` is for what a side can't say: an icon that points.
  shadcn-svelte's own components were already written that way, which is
  why Svelte had eight of the fifty-two and React and Vue twenty-two
  each.
- **Centring stays as it was:** `left-[50%]` with a shift of half the
  element's own width is the middle either way, and `start-[50%]` would
  put a dialog off to one side in Arabic. Three of the fifty-two were
  that, and they kept their left.
- **The direction follows the language:** not a setting of the user's own,
  as the zone follows the app. A language is written one way, and an app
  that wants the choice writes `dir` itself.
- **A prop, not a provider:** the plan had each frontend's `inertia.tsx`
  wrap the app in its kit's direction provider. React has one, and Vue's
  reka-ui a `ConfigProvider`, but neither starter's app mounts anywhere a
  wrapper could go — Vue's and Svelte's mount through Inertia's own setup,
  with their toasts beside the app — and bits-ui has no provider at all,
  only a `dir` on each menu. The menu's own prop is what all three have in
  common, so all three pass it, and `useLang()` says it once.
- **Still no translation shipped:** an Arabic app says English until
  there's a `lang/ar.json`, as everything else does. The direction doesn't
  wait for one: the browser suite's apps have an empty file, so Arabic is
  a language they know, and every word in those tests is still English.

## M56 · Presence on a channel — done

M23 gave an app events on channels, carried to the pages open on every
instance, and left the question those pages ask next: who else is here?
The auth starter knew the browsers an account had logged in from, M39's
`logins`, and listed them on its security page, but couldn't say which of
them was open right now, as nothing kept who was listening. A hub knows
its own subscribers and no more: the rest are on instances of their own,
and the database is what they share. Released as v0.51.0.

- **Who's here, in package `broadcast`:** `presence.go`, with `Member`, an
  ID the app picks and whatever the pages should know of them, and
  `PresenceStore` — `Enter`, `Keep`, `Leave` and `Here` — which keeps who's
  on a channel with no idea where it's kept. `Hub.Presence` takes one, and
  without it a hub keeps them in itself, as a hub with no Store delivers in
  place.
- **Entering is subscribing:** `Hub.Enter(ctx, member, channel)` follows
  the channel as `Subscribe` does and keeps the member on it while that
  subscription lives, under a key of its own, so a member's second page is
  a second connection and not a second member. `Hub.Here` is who's on a
  channel, each member once, and the hub publishes `presence.joined` as a
  member arrives that wasn't there and `presence.left` as the last page of
  one goes.
- **A lease, not a goodbye:** `Hub.Lease`, a minute by default, which
  `Run` says again for this instance's members every third of it, in one
  query for however many it has. A page whose instance died is gone within
  a lease, which `prune-presence` deletes, every minute.
- **The starter's layer:** `presences_db.go` in each of SQLite, Postgres
  and MySQL, over a `presences` table of the channel, the connection's
  key, the member, its data and when its lease ends. Postgres moves the
  leases with `conn_key = ANY($2)`, one array of this instance's keys;
  MySQL, which has no RETURNING, reads whose a connection was in the
  transaction that deletes it.
- **The starter shows it:** its pages enter the user's own channel, with
  the login as the member, by the hex of the hash its row has, so the
  security page says which of the account's browsers has a page open, and
  reloads that list as one comes or goes. Two tabs of one login are one
  browser, open once.
- **Tests:** `broadcasttest.TestPresenceStore`, a store's promises, run on
  the hub's own presence and on each of the three layers; the hub's, for
  entering, the second page, the last page going, and a lease said again,
  in `testing/synctest`; the starter's, for two instances seeing each
  other's members, the prune, and the security page, which reads a live
  stream from a second login and watches the list say it's open and then
  that it isn't; and the browser suite's `presence.spec.ts`, where a
  second browser logs in and the first page says so without being asked.
- **The guide:** Broadcasting, presence, with the lease, the store and who
  may see who; Accounts, the browsers that are open now.

Choices made on the way:

- **A table of its own, not the cache:** the starters have a
  `cache.Store`, and presence could live in it, keyed by channel. A cache
  is cleared, and evicts what it likes when it's full, which would say
  nobody is here; presence is the app's own state, as M49 decided for
  sessions, so it's a table with a lease.
- **The app says who a member is:** package `broadcast` knows nothing of
  users, as it knows nothing of where events are kept. A `Member` is an ID
  the app picks — the starter's is the hex of the login's hash, so the
  page can match it to a row and the hash itself never leaves the server —
  and data the app writes, which `Here` gives back as the JSON it was kept
  as.
- **Enter looks before it writes:** the other way round, two pages of one
  member entering at once could each see the other's row and neither say
  the member arrived, which would leave a page showing nobody. Looking
  first can say it twice instead, which is an event too many, and the
  pages that hear it read who's here again.
- **`Here` picks the members in Go:** `DISTINCT ON` is Postgres's alone,
  and a GROUP BY over a blob isn't portable, so each layer reads the
  channel's rows in order and takes the first of each member. One
  channel's rows are few, and the Go is the same in all three.
- **The lease is Run's to say again:** a goroutine for each connection
  would write once a connection; `Run` writes once a tick for all of
  them, as it already holds the one Listen of the instance.
- **That line's words, said at last:** the browsers list read
  "logged in <date>, last seen <date>" as plain text in all three
  frontends, which M52 had left out of `t()`. Saying "open now" there
  meant saying the rest too, so the line is three texts of its own now,
  and `tug lang` finds them.
- **Authorization stays the app's:** presence says who is where, which is
  the app's to allow: its route decides who may enter, as the starter's
  `/broadcasts` is behind `usersOnly` and enters the user's own channel
  alone. tug doesn't learn to authorize a channel.
- **Still no whispers:** an event from a page is a request the app
  publishes, as broadcasting.md says. Presence was the one of the three
  gaps that needed the app to keep something; the other two are as they
  were.

## M57 · What the client keeps — done

M12 gave tugtest a browser with the app open, and it forgot the page
between visits: each Response was what the app sent, and no more. That was
fine until a test had to read a page the browser builds from more than one
answer, which the milestones since had made the common case. A partial
reload carries the props it asked for — M56's security page reloads
`browsers` alone — so a test of one got a page of a single prop where the
browser has the whole page with that prop changed. A once prop goes out
once: M51's `texts`, the words a page says, so a client's second visit had
none unless the test sent `X-Inertia-Except-Once-Props` itself, which
testing.md told it to. And `examples/inertia`'s infinite scroll asked for
page three of its posts and read five, where the browser holds every page
it has asked for. The page object said all of it already. Released as
v0.52.0.

- **The client keeps its page:** its props as they came, beside the
  component, the address and the version it kept already. `Props`, `Prop`
  and `Has` read that page, so a test reads what a browser would show, and
  `Page` is still the answer itself, for the tests that are about the
  protocol.
- **A partial reload merges:** the props the answer carried go over the
  ones the client had, by their top-level name, as Inertia's client has
  it, so the rest of the page stays as it was. `merge.go` is the whole of
  it: `at` and `put` walk the dotted paths the page object names, and
  write the objects back as they go.
- **The props with rules of their own:** `mergeProps` appends,
  `prependProps` prepends, `deepMergeProps` merges each key at every
  depth, and `matchPropsOn` makes an item the same item by a field, so one
  that comes again takes the other's place rather than sitting beside it.
  A prop being `Reset` has no label, so it replaces.
- **Once props kept, and asked for once:** the client holds each by the
  key `onceProps` gives it, with its expiry, says the keys it holds in
  `X-Inertia-Except-Once-Props`, and puts the values back where the page
  object says they go. One past its `Until` is dropped and asked for
  again, and `FirstVisit` keeps none of them: the document is loaded
  afresh.
- **Tests:** tugtest's own app pages through now, with a prop for each way
  one merges and two once props, one stale as it's sent; its tests cover a
  reload merged and what the answer carried, the four merge rules, a once
  prop sent once and kept, one asked for again, and a first visit holding
  nothing. The example's list test reads the pages it has asked for,
  fifteen posts with the third page's after the first's, and its stats
  reload says both what came and what the page still has.
- **The guide:** Testing, what the client keeps, beside Partial reloads,
  and the first of its What's not here yet gone; the README's tests
  bullet.

Choices made on the way:

- **The merge is a reload's own:** the labels say how to put an answer
  together with the page the client has, which only a partial reload is.
  A visit that carries the page whole is the page, labels or not — the
  other way round, a plain visit to a list would append it to itself, and
  the app would have to say `Reset` to stop it.
- **The page object says where a once prop goes:** a prop left out because
  the client has it is still labelled, `collectOnce` runs either way, so
  the answer says which once props the page has and the path each sits
  at. The client puts its own copy there, rather than keeping a path from
  the visit it first came on, so a page that wants it gets it and one that
  doesn't is left alone.
- **`Props` reads the page, and `Page` the answer:** the two part company
  only for a partial reload, which is where the merge is. The tests that
  were about the protocol said `r.Page.Props` already, and the ones about
  the page read better now: `r.Has("posts")` after a reload of the stats
  is true, as it is in a browser.
- **The message says what the page has:** `Prop`'s failure lists the props
  of the page it looked in, the client's, not the answer's, which is what
  a test would go looking for.
- **No frontend, still:** what the pages do with their props stays the
  browser suite's, as testing.md's one remaining gap says.

## M58 · Uploads from the browser — done

A file a browser sent went through the app: `Bind` read the multipart
form, validate checked its size and what it really was by its tags, and
`storage.PutUpload` kept it under a random key. That's right for a photo
and wrong for a video. The app holds the bytes while they arrive, its
request has a body limit, and whatever stands in front of it has another,
so a big file was a request that couldn't be made. files.md had said so
since M11: no uploads straight to a bucket, with a presigned `PUT`, and no
multipart uploads for files over 5 GB. Released as v0.53.0.

- **A link to upload to:** `storage.Uploader`, which a Disk may be:
  `UploadURL(key, expires, Conditions)`, a link that takes a `PUT` of that
  key alone, until it expires, of the type the conditions name and no more
  than their size. `UploadKey` names the file before it exists, a random
  name under a directory with the type's extension, as `PutUpload` names
  what comes through the app.
- **S3's own:** `presign` signs the method, which it didn't — GET was
  written into it — so a link to read can't be turned into one to write,
  and each header a link names goes into the signature and into
  `X-Amz-SignedHeaders`, which is how `content-type` becomes a condition
  S3 itself keeps.
- **The local disk's own:** its route answers a `PUT` whose link is signed
  for that key and that method, holds it to the type the link names, and
  refuses a body longer than the size as it writes, so the same page works
  under tug dev with no bucket. `Allow` is `GET, HEAD, PUT` now.
- **What landed is looked at:** `storage.Stater`, which a Disk may be,
  says a file's size and the type its first bytes have — S3 by a `HEAD`
  and a read of the first 512, the local disk by reading them — and
  `storage.Checked` deletes a file bigger than the app allows, or of a
  type it doesn't take, and says which it was.
- **The app's part, in the guide:** Files has the route that makes a link,
  the `PUT` the page makes, the handler that checks the key, and what this
  gives up: a file uploaded and never named is the app's to sweep up,
  progress is the browser's, and 5 GB is the most one `PUT` carries.
- **The starters stay as they are:** a profile photo is 2 MB, goes through
  the app, and shows validate's upload tags, which is the right way for a
  small file.
- **Tests:** storage's own, for the method and the conditions a link
  signs, a `PUT` of another type, of more bytes, of another key, by a link
  to read, by one that expired, and one that doesn't say how big it is;
  `Checked` on a file that's right, one too big, one of the wrong type and
  a disk that can't say; and against a MinIO, a real presigned `PUT` from
  a client with no credentials of the app's, and `Stat` on a file kept as
  one type whose bytes are another.
- **The guide:** Files, uploads from the browser; Deployment, a bucket's
  CORS, which the `PUT` needs; the README's files bullet.

Choices made on the way:

- **A promise about the request, not the bytes:** a presigned link can pin
  the key, the method, the expiry and the headers, and nothing can pin
  what the bytes are: a client that says `image/png` can send anything. So
  the app looks afterwards, as it does for a file that came through it,
  and a disk that can't say what landed can't be uploaded to this way —
  `Checked` says so rather than letting it pass.
- **The key is the app's to pick:** the link is for one key, which
  `UploadKey` makes random and under a directory of its own. Letting the
  browser choose would let one person write over another's file, and a key
  from a form would have to be checked as a path anyway.
- **The size is the local disk's to keep, and the bucket's to miss:** a
  presigned `PUT` has no way to say how big a file may be — that's a POST
  policy's trick, which is a form upload of another shape — so `MaxSize`
  is what the local route refuses as it writes and what `Checked` catches
  on either. The guide says which is which rather than pretending both
  hold it.
- **A read link's signature didn't change:** the local disk signs the
  route, the key and the expiry as it did, and an upload link signs the
  method and the conditions after them. So the links already in pages and
  mail keep working, and a link of either kind is no good as the other.
- **Stat reads the start, not the metadata:** S3 keeps the type the upload
  gave it, which is the one thing not worth believing, so Stat asks for
  the first 512 bytes as well as the HEAD: two requests for the answer
  that matters.
- **Multipart uploads stay out:** one `PUT` carries 5 GB, which is the
  file this is for; past that, and for an upload that carries on after a
  dropped connection, S3 wants create, part and complete. Nothing is
  asking for it yet.
- **The MinIO command waits now:** CLAUDE.md's snippet ran the tests the
  moment the container started, and every S3 test failed on an EOF from a
  MinIO that wasn't listening yet. It waits for its health endpoint.

## M59 · Listing, copying, moving — done

M58 took a file straight from the browser to the disk and left a line the
app couldn't act on: files.md said a file uploaded and never named was the
app's to sweep up, and a `Disk` was `Put`, `Open`, `Delete` and `URL`, so
there was nothing to sweep with. Nor was there a way to put a file that
had been checked anywhere else: `Open` into `Put` into `Delete` sends
every byte through the process, which is what uploading straight to the
bucket was for. S3 copies server-side with `x-amz-copy-source` and lists
with `ListObjectsV2`, and a local file moves with one rename; none of the
three was reachable. Released as v0.54.0.

- **Three more on `Disk`:** `List`, `Copy` and `Move`, on the interface
  itself rather than beside it as M58's `Uploader` and `Stater` are, since
  both of tug's disks do all three and a `Move` behind a type assertion is
  ceremony at every call.
- **A listing is a range over a directory:** `List(ctx, prefix)
  iter.Seq2[Entry, error]`, an `Entry` of the key, its size and when it
  last changed, and the first iterator tug returns. A bucket answers a
  page of a thousand keys and is asked for the one after it as the range
  reaches it, a local disk walks as it goes, and breaking out of the range
  asks for no more.
- **A prefix is a directory, not a string:** `"photos"` lists what's under
  `photos/` and nothing of `photos-old/`, on both disks, and a prefix with
  nothing under it lists nothing rather than failing. A slash at its end
  is the same directory, a file of its name is no directory, and a local
  disk whose directory isn't made yet lists nothing at all.
- **Each disk copies and moves its own way:** S3 copies with
  `x-amz-copy-source`, so not a byte goes through the app, and moves by
  copying and then deleting, as a bucket has no move; the local disk moves
  with `os.Root.Rename`, one call to the operating system, and copies
  through a temp file and a rename, as `Put` does. Both put the file in
  place of what was at the key, and both fail with `fs.ErrNotExist` for a
  source that isn't there.
- **The one request about the bucket:** `bucketRequest`, as every S3
  request before it was a key's, with its query written as SigV4 signs
  one, as `presign` writes a link's, so a continuation token's own `+`,
  `/` and `=` reach S3 escaped the way the signature has them; and
  `maxKeys`, unexported, as `now` is, so a test pages a listing without
  putting a thousand files.
- **A copy S3 answers 200 and calls a failure:** it starts one before it
  knows how it goes, as a big copy takes longer than it can hold an answer
  open for, and says in the body that it didn't work. `copyFailure` reads
  that, so a copy that failed isn't a move that deletes.
- **A file still arriving is no file to list:** `Put` writes it under a
  name of its own, `.put-`, and renames it into place, and a listing
  passes those over, as a bucket shows nothing of a `PUT` that hasn't
  finished — so a sweep reading a listing can't delete an upload on its
  way. Nor does a listing give what isn't a regular file, as `Open`
  doesn't open one.
- **`Stat` says a time too:** `Info` gained `At`, S3's `Last-Modified` and
  the local file's `ModTime`, both there for nothing, so a handler looking
  at one upload sees the age a listing shows. `Entry` stays a type of its
  own: a bucket's listing says nothing about what a file is, and an `Info`
  whose `ContentType` is empty would be a trap.
- **The starters stay as they are:** nothing they keep needs a listing —
  a photo's key is in its row, and the one it replaces goes by a job — so
  this is for an app that keeps files of its own.
- **Tests:** `theDisksPromises`, one table the local disk runs and an S3
  against a MinIO runs: a listing of a directory, of the whole disk, with
  a slash at its end, of four prefixes that name no directory, its sizes
  and times, and one broken out of partway; a copy that leaves the file
  where it was, a move that doesn't, both over a key that's taken, both
  from a key with no file, and both onto themselves; and keys and a prefix
  that aren't. The local disk's own for a file being put and for a disk
  with no files yet, and S3's for a listing over three pages, by `maxKeys`.
- **The guide:** Files, listing, copying and moving, with the upload moved
  out of the directory it landed in, and the sweep of what's left there;
  the interface as the guide prints it; its What's not here yet, a line
  shorter; the README's files bullet.

Choices made on the way:

- **A range, not a callback:** `iter.Seq2` is the first in tug, which
  elsewhere takes a function, as `Session` and `cache.Remember` do, and
  `fs.WalkDir`'s shape would have worked. The call site is why: a sweep
  reads as a loop, `break` stops a bucket's paging by itself, and
  `slices.Collect` is there for an app that wants the keys in hand. The
  cost is that a caller who passes over the error reads a listing cut
  short as one that ended, which `List`'s own comment says, as
  `bufio.Scanner`'s `Err` does.
- **On `Disk`, not beside it:** optional interfaces, a `Lister` and a
  `Mover`, with a `storage.Move` falling back to open, put and delete,
  would have left a Disk an app has written working as it was. Each of
  tug's disks already does one of copy and move natively and the other by
  hand, so "this disk can't" never comes up, and a fallback that quietly
  sends a 5 GB file through the app is what M58 was for ending. An app
  with a Disk of its own gains three methods, which is a break, and before
  v1.0 is when to take it.
- **A key onto itself does nothing:** S3 refuses a copy onto the same key,
  so a `Move` that copied and then deleted would have deleted the file it
  was asked to keep. An error would say the app has a bug, and doing
  nothing says what's true: the file is where it was asked to be.
- **No order promised:** a bucket lists in the key's byte order and a walk
  goes directory by directory, and promising the bucket's would have the
  local disk read everything and sort it, which is the one thing a listing
  is trying not to do. An app that wants an order collects and sorts.
- **Empty directories are left behind:** a local move out of a directory
  leaves it there, and a bucket has no directories at all; a listing
  yields files, so an empty one is nothing either way, and deleting them
  would race a `Put` making them.
- **One disk at a time:** a copy from the local disk to a bucket has to
  stream through the app, which is `Open` into `Put`, three lines the
  guide says are the app's, so `Copy` is a key to a key on the disk it's
  called on.
- **Nothing deletes a directory:** a sweep deletes what it lists, key by
  key. S3's delete of up to a thousand at once is another request, with
  its own XML and its own half-failures, and a sweep is a job with all
  night.
- **The promises are the package's own tests, not a `storagetest`:** every
  other package's promises are in a test package of their own because an
  app writes the Store — a database's table, a cache, a presence. Both
  disks here are tug's, an app that writes a third is rare, and storage's
  tests are one package already, so the table is in `disk_test.go` and
  nothing new is exported.

## M60 · Upgrading an app — done

An app `tug new` makes is the starter's code, copied, and from then on
the app's own: nothing brought it what the starter gained after.
Seventeen of tug's sixty-one releases had said, in their notes on GitHub,
which files to take from an app made now, and no page of the guide said
how to upgrade. An app with accounts in React on SQLite is 126 of the
starter's files, and 39 of them were new or changed between v0.47.0 and
v0.54.0, six days apart. v0.48.0 put a `locale` column in
`create_users.sql`, which an app that has run it can't take, as
`migrate.Up` stops at a migration whose hash has changed, so its notes
said to write that migration by hand. No app made with `-auth` runs in
production yet, so this had cost no one; the first that did would have
paid it at every release after. Released as v0.55.0.

- **`tug upgrade`, in the app's directory:** the starter as the tug that
  made the app wrote it, and as this tug writes it, with the app's name
  and flags, and the difference between the two laid over the app, file
  by file, as git merges a branch (`upgradeFiles`): a file the app left
  as it was takes the new one, one the app changed has the starter's
  change merged into it, and where both changed the same lines, it's
  marked as git marks a conflict. What the starter never had isn't
  touched. From v0.47.0's auth starter to v0.54.0's, that's 38 files
  updated or added and `create_users.sql` listed, the 39 counted above,
  and to this one's, `README.md` too, which now says what `tug.json` is.
- **The old side is the old tug's own:** `oldStarter` runs `go run
  github.com/cuonggt/tug/cmd/tug@v0.47.0 new -no-install`, with the app's
  module and flags, into a directory of its own, and the go command
  builds that tug once and keeps it: v0.47.0's wrote its starter in under
  four seconds. The new side is `starterFiles`, the map `writeStarter`
  writes, which the upgrade merges from without writing it anywhere.
- **`tug.json`, what the app was made from:** `starterFiles` adds it,
  the tug whose starter it is, the app's name, which 55 of the templates
  write and the directory needn't keep, and its flags, as
  `starterData.flags` writes them. `tug upgrade` reads them back with
  `starterFlags`, tug new's own flags, which the two now share, and
  writes the file again with this tug's version. An app made before has
  none, and names the tug that made it once, `tug upgrade -from v0.47.0`,
  its flags read from its files (`madeFromFiles`): `auth.go`, the driver
  its `db.go` imports, the adapter its `package.json` has, and
  `resources/js/ssr.tsx` or `ssr.ts`, with the name its `package.json`
  has. With neither, it stops and names the likely tug (`likelyFrom`):
  the one its `AGENTS.md` links the guide at, or else its `go.mod`'s.
- **The app's migrations are never changed,** as `Up` stops at one whose
  hash has changed, and tug can't tell which have run where. One new in
  the starter is added, under its own name, which `Up` runs wherever it
  sorts, as it runs every one that hasn't; one the starter changed, as
  v0.48.0 did `create_users.sql`, is left as the app has it, and listed
  with the starter's diff (`starterDiff`, git's), as a migration for the
  app to write with `tug migrate new`.
- **What isn't merged** (`neverMerged`): `.env`, which has the app's own
  key and values, while `.env.example`, which is merged, shows what's new
  in it; `go.mod`, whose tug and `go` lines `requireTug` sets with `go
  mod edit`, a checkout's `replace` with them or none, and `go mod tidy`
  the rest, as tidying moved the starter's one `require` into a block,
  where a merge finds no line of its; and `tug.json`. The lockfiles and
  `resources/js/tug` aren't the starter's, and the install writes them
  again.
- **Deleted on either side:** a file the starter deleted goes, where the
  app left it as it was, and stays, listed, where it didn't; a file the
  app deleted stays deleted, listed where the starter has changed it
  since; and a file new in the starter, where the app has its own of that
  name, is merged with it over nothing, so where they differ is marked.
- **A clean tree, so the upgrade is one diff:** `tug upgrade` stops
  outside a git work tree, or in one with changes not committed
  (`committed`), so `git diff` is everything it did, and `git checkout .`
  with `git clean -fd` undoes it; its merges are `git merge-file`'s.
- **Forward only, from a tug the go command fetches** (`upgradable`): a
  release, a pseudo-version that isn't `+dirty`, or a commit. A starter
  of `v0.0.0`, a checkout's, stops it, as does one newer than this tug,
  by the releases' numbers (`compareReleases`, so `v0.10.0` comes after
  `v0.9.0`), and one that's this tug's already says so. An upgrade to a
  checkout, a tug built from one or `-tug-dir`'s, has no version to
  compare with.
- **What it says, and what it runs after:** each file and what it did,
  updated, merged, marked, added, deleted or kept, and the migrations to
  write, each with its diff; then `go mod tidy`, the install with the
  app's package manager, and `tug gen` (`settleApp`), as `tug new` runs
  after writing, unless a file is marked, as the Go needn't build until
  it's put right; then it says what to run. With a file marked, or a
  migration to write, it exits 1.
- **The release notes' Upgrading paragraph is tug's API's:** what
  changed for the app's own code, as a Disk of its own gaining M59's
  three methods; what the starter gained comes by `tug upgrade`, and the
  notes stop listing files to take.
- **Tests:** `upgradeFiles` as one table of a file's three sides, the
  starter as it was, as it is, and the app's, and what's written: each
  case above, a migration changed, one added, one the starter dropped and
  one of the app's own by a new one's name, and `.env`, `go.mod` and
  `tug.json` left alone. `runUpgrade` on an app the starter wrote, with
  an older starter of this one's, a line of `main.go` another, the users
  without their locale, a file since left out and one since added, given
  by a function in `oldStarter`'s place, so none of it needs the network;
  its refusals, outside a git work tree and with a change not committed;
  the likely `-from` of an app with no `tug.json`, by its `AGENTS.md` and
  then its `go.mod`; the flags of each kind read from its files, in a
  directory renamed since; `upgradable`'s table; and `tug.json`'s flags
  read back into the starter they came from. In the full suite, an app
  with accounts that v0.47.0's own `tug new` made, the go command fetching
  it, upgraded to this checkout, the `locale` migration it lists written
  as v0.48.0's notes said to, passes `go vet`, its own tests, `npm run
  typecheck` and `npm run build`, and its `AGENTS.md` is the app's.
- **The guide:** a page, Upgrading, after Deployment: how an app follows
  tug, from a clean tree through `tug upgrade`, the marks and the
  migrations it lists, to the tests, what it does to each file, an app
  made before `tug.json`, and every release's Upgrading paragraph, from
  v0.2.0's, newest first, brought from GitHub into the repo; the index,
  and its translations', which list the parts in the English's order;
  the CLI's `tug upgrade`, and `tug new`'s `tug.json`; Getting started's
  tree of the app, and its line that tug doesn't write `AGENTS.md` again,
  which it now does, with the four translations of both; the README's
  CLI bullet; and both starters' `AGENTS.md`, which say to upgrade by
  it, as the first upgrade brings them, and `README.md`, which says what
  `tug.json` is.

Choices made on the way:

- **Each tug writes its own starter:** the go command could fetch the
  templates of the tug that made the app, and this tug could fill them
  in itself, with nothing built. But how they're laid over each other is
  code too, which layers there are, `notInAuth` and `onlySSR`, and what
  fills them, `starterData`, has changed with it, so v0.40.0's templates
  laid out by today's `writeStarter` needn't come out as v0.40.0 wrote
  them, where v0.40.0's own `tug new` does, for a build the go command
  keeps. Every release since v0.1.0 has `-no-install` and `-module`.
- **A file, not a guess:** `go.mod` says which tug the app builds
  against, not which starter it has, as every release's notes say to `go
  get` first, so taking its version for the old side would quietly skip
  what changed in between. The flags can be read from the files, as an
  app made before has to have them, but the version can't, and one small
  file says both.
- **The database by its driver's import:** a tidied `go.mod` requires the
  driver too, but `db.go` imports it from the moment `tug new` writes it,
  tidied or not, and it's the layer's own file.
- **Git's merge, not tug's:** the standard library has no diff, so a
  merge of tug's own would be a diff3 to write and keep, where `git
  merge-file` is on the machine an app is worked on, and its marks are
  the ones an editor, and a coding agent, know. It's given `--diff3`, as
  the person's `merge.conflictStyle` would otherwise pick how a mark
  looks, and what the starter had between them is what shows what it
  changed. The clean tree is the other half: an upgrade that can't be
  read as one diff, or undone by git, would want a copy of the app put
  aside first.
- **This tug is the one it upgrades to:** as `tug new` makes an app of
  the tug it is, `tug upgrade` has no `-to`: an app moves to a version by
  that version's tug, and never back, so a starter newer than this tug
  stops it. `-tug-dir` is there as `tug new`'s is, for an app to try a
  checkout.
- **Migrations listed, not written:** a column the starter added to a
  table's file is an `ALTER TABLE` in each database's SQL, and tug
  writing it would be a diff of schemas in three dialects. The starter
  adding a column to its table's own file, as it has since v0.39.1, is
  what makes it the common case; whether the starter's next column comes
  in a migration of its own is a question for before v1.0, and not this
  milestone's.
- **Installing with a migration still to write:** the Go builds without
  the migration, which only the database misses, so the upgrade installs
  the packages and writes the types, and exits 1 all the same, so the
  migration isn't forgotten. A file marked is another matter, as its Go
  needn't build.
- **The flags stay as they were:** turning `-ssr` on, the old side
  written without it and the new with it, is the same merge, and is left
  for after, as `-auth` and the frontend can't change that way.
- **The notes as they were:** the sixty paragraphs went into the page as
  GitHub has them, with "Upgrading:" dropped and their lines wrapped,
  their links still at their own version, as each says what was true of
  its release.

## M61 · The API, settled — done

v1.0, when it comes, is a promise about what an app calls: after it, a
name that changes, or an interface of the app's that gains a method,
breaks every app that has one, and waits for a v2. Before it, a break
costs a minor version and a line in the release's notes, as M59's three
methods on `Disk` did. tug's 26 packages outside `internal/` export 281
names at their top level, as `go doc -short` lists them, and 392
functions and methods, and nothing said, as a change was made, whether
it broke one; a review read them once, while a break is still cheap.
Asked first whether anything should come out, the owner kept all of it,
as the decisions below say. Released as v0.56.0.

- **What the review found:** every exported name has a doc comment but
  the `Error` and `Unwrap` methods of the error types and the methods of
  the test packages' `Memory` stores, which implement interfaces that
  have theirs; nothing is deprecated, so nothing waited to be removed;
  and the names that look alike are for different things, as `Lazy`, a
  prop worked out whenever it goes out, and `Optional`, one that goes out
  only when a partial reload names it.
- **A context for a link:** every method of an interface that can reach
  out took a context, or as `GetCertificate` does, a TLS hello that
  carries one, but `Disk.URL` and `Uploader.UploadURL`, which sign a link
  where they're called, as both of tug's disks do. An S3 that takes its
  credentials from the platform, which files.md lists as not here yet,
  fetches them as they expire, and can't sign without them; after v1.0, a
  context added to either would have broken every Disk. So both take one,
  `URL(ctx, key, expires)`, which `Local` and `S3` take and leave alone,
  as `Local.Delete` does its own, and which the auth starter's
  `withPhoto` had to hand.
- **An interface of the app's grows beside it:** of the 26 interfaces,
  eight are a store an app writes itself: `auth.ThrottleStore`,
  `broadcast.Store` and `PresenceStore`, `cache.Store`, `migrate.Store`,
  `queue.Store`, `session.Keeper` and `storage.Disk`. From v1.0 none gains
  a method: what tug needs of a store later is an interface of its own
  beside it, which tug looks for as it needs it, as queue's eight extras
  are, and storage's `Uploader` and `Stater`. CLAUDE.md's conventions say
  so. Read once more for what they lacked while adding was free, none
  lacked what tug does with it: what the guide's lists leave for later
  that would need more of one, a lock that lasts longer while it's held,
  a chain of jobs, the events a page missed sent again, an upload in
  parts, comes, if it comes, as an interface beside it.
- **The panics are the code's:** `tug.New` panics on a `Config` it can't
  take, as `Handle` does on a pattern, where `inertia.New`,
  `session.New` and `vite.New` return errors. That's the rule, kept, and
  written in CLAUDE.md's conventions beside the error text's: a mistake
  in the app's own code panics where it's made, and what the environment
  gets wrong, a key, a manifest, a server, is an error.
- **gorelease in CI:** a job of its own, `api`, runs
  `golang.org/x/exp/cmd/gorelease`, pinned to x/exp's commit of 14
  October, as CI pins Pebble, against the last release, `git describe`'s,
  and puts its report in the run's summary, for the release's Upgrading
  paragraph. Before v1.0 a break is a minor version, which gorelease
  suggests without failing, so what fails the job is what's wrong with
  the module itself; from v1.0 it fails on any incompatible change.
- **mimetype's v1.4.15, retracted:** gorelease's first run failed on a
  requirement no one had looked at: go-playground's validator brings in
  mimetype, and the v1.4.15 tug required was retracted by its author for
  spending quadratic time on CDF files made to, as GHSA-jjmc-jx7j-hp68
  has it. tug requires v1.4.16, and so does `bench/`, and an app made by
  `tug new` gets it from tug's `go.mod`.
- **Tests:** the storage tests' links with a context, `Local`'s and S3's,
  S3's presigned as SigV4's published examples have them; the auth
  starter's photo link, in every app the CLI's tests make; and the job's
  script, run on this branch, which reported this milestone's break and
  nothing else, six methods and v0.56.0 suggested, the one it's there to
  catch.
- **The guide:** Files, the interface as the guide prints it, its links'
  calls, and why a link takes a context; CLAUDE.md's conventions, the two
  rules above, and gorelease among its commands.

Choices made on the way:

- **gorelease, not a file of the API:** a committed listing of every
  exported name, which a test checks the packages against, as Go keeps
  its own in `api/`, would be the standard library alone, and show each
  change in a diff. But it can't tell an addition that's safe from one
  that isn't: a method added to an interface an app implements reads as
  one line more, and breaks every implementation. gorelease, apidiff's
  rules over the module and its last release, tells them apart, at the
  cost of a tool from x/exp, run in CI alone, as Pebble and MinIO are.
- **A context now, not a credential kept fresh:** an S3 could keep its
  credentials fresh beside the app, from a `Run` that `app.Go` starts,
  as `letsencrypt.Manager` keeps its certificates, so `URL` never waits.
  It would still need the first ones before the first link, and a disk
  of the app's own that signs with something it fetches, a CDN's key,
  say, would be in the same place; a context costs every call site an
  argument it already has.
- **What fails the job:** a report alone would have let the retraction
  by, as no one reads the summary of a run that passes. gorelease's own
  failures, which are the module's, not the API's, fail it, and a break,
  before v1.0, doesn't. A requirement retracted later fails a push that
  changed nothing, which is when to hear of it.
- **The `FromEnv`s stay as they are:** `tug.ConfigFromEnv` returns a
  `Config`, for `New`, where `mail.FromEnv`, `storage.FromEnv` and
  `letsencrypt.FromEnv` return the thing they make, with the error
  reading it can have, and `session.KeysFromEnv` the keys. Named alike,
  they'd hide what each gives back.
- **Everything outside `internal/` is in the promise:** no package is
  marked experimental, as a module has one version for all of them, and
  a package kept out of it would need a module of its own. `tugtest`,
  which follows Inertia's client, changes with it as fixes do.
- **No more than the review found:** a pass over 392 functions for names
  that could be better would rename what apps already call, for no
  behaviour of theirs; a name changes only where it says something
  untrue, and none did.

## M62 · v1.0.0 — done

M61 read the API once and wrote down how it may change: a store an app
writes gains no method, a method that may have to fetch takes a context,
and gorelease says, at each push, what's changed since the last release.
What was left was the promise itself, and saying it: within v1, an app
that builds and passes its tests on one release does on every later one,
and a break waits for v2. M60's `tug upgrade` is how an app follows the
starter across those releases, and asked how the starter changes a table
it already has from v1.0, the owner chose a migration of its own, as the
decisions below say. Released as v1.0.0.

- **What v1 promises:** Upgrading's new Versions says it: the Go API of
  the 26 packages outside `internal/`, as the guide and each package's
  documentation say it behaves; the CLI's commands and flags,
  `tug.json`, and the files it reads and writes in an app,
  `resources/js/tug`, `lang/<lang>.json` and `migrations/`, by their
  names and a migration's `-- down`, with `.tug/` tug's own; the
  environment tug reads, as Deployment and the CLI's page list it; and
  the TypeScript tug gen writes, its names, `Pages` to `date`, and how a
  Go type becomes one. A minor release adds, and a patch fixes.
- **What it leaves out:** the starters' code once written, which is the
  app's, and `tug upgrade`'s to bring what they gain to; the text of
  errors and of the log, and the pages tug shows while debugging;
  DevTools' entries, which are Inertia's protocol's; `internal/`;
  behaviour the guide calls a bug; and the versions of tug's own
  dependencies, as v0.56.0 moved mimetype's.
- **Go and Inertia:** Go's two newest releases, as Go supports them, a
  minor free to raise tug's go line as one goes out of support, and
  Inertia's v3 protocol, with each 3.x client.
- **Deprecated, then v2:** a name that's to go is marked
  `// Deprecated:`, with what to use instead, and stays until v2, at
  `github.com/cuonggt/tug/v2`. CLAUDE.md's conventions say so.
- **gorelease, a gate:** the api job asks gorelease of the next minor
  after the last release, as `-version`, worked out from `git
  describe`'s tag: from v1.0, it refuses a version too low for a break,
  so a break fails CI, where a v0's minor takes any change, as before.
- **A starter's migration, once released, never changes:** a later
  change to one of the starters' tables is a migration of its own, which
  `tug upgrade` adds to an app as it is and a new app runs after its
  table's file. `cmd/tug/migrations.sha256` has each of the 43 the
  database layers have shipped, 14 for SQLite, 14 for Postgres and 15
  for MySQL, as `shasum -a 256` writes them, and
  `TestAReleasedMigrationIsNeverChanged` fails on one that's changed, on
  one that's gone, and on a new one not in it yet, saying the line to
  add.
- **Status:** the README's "early" says v1, and what it promises, with
  a link to Versions.
- **Tests:** the record's test on the 43 files as they are, which it
  passes, on `create_users.sql` with a line added, which it fails, and
  on a migration it hasn't seen, which it fails with the line to add;
  and the api job's next minor, worked out for v0.56.0, v1.0.0, v1.4.2
  and v1.0.0-rc.1.
- **The guide:** Upgrading's Versions, and its Migrations, that an
  upgrade within v1 writes no SQL by hand; Migrations and Accounts, the
  starter's migrations, a file for each table as it was at v1.0 and one
  for each change since; the README's status; and CLAUDE.md's
  conventions, a break that waits for v2, and a released migration that
  never changes, with where the record is.

Choices made on the way:

- **The TypeScript is in the promise:** an app's pages import what tug
  gen writes, and a name it renames fails `npm run typecheck` in every
  app, as surely as a Go name fails `go build`. Leaving it out would let
  a minor release break every page, so its names and how a Go type maps
  stay, and what's new in it comes beside them.
- **The starters aren't:** once made, a starter is the app's code, which
  the app changes as it grows. A release changes the starter as it
  likes, a page's look or a handler's check, and `tug upgrade` brings it
  to the apps that want it, merged into what they've done, which a
  promise that froze the starter would have no room for.
- **Go's two newest, and a minor may raise the floor:** a release that
  needs a Go that's no longer supported isn't one an app should be on,
  and holding v1's go line at 1.26 for good would keep tug from what Go
  adds. The cost is that an app on an old Go can't take a new minor
  until it moves, which `go get` says.
- **Gated by `-version`, not by reading the suggestion:** gorelease
  refuses a version that's too low for the changes, which is the check;
  reading its "Suggested version" line would break with its wording. The
  gate can't be tried until a v1 is out: against v0.56.0, gorelease takes
  any version, a patch with a break among them, so it's tried against
  v1.0.0 once that's tagged, with a break of an interface on a branch
  that's thrown away.
- **A record of the migrations, not a rule alone:** v0.48.0 changed
  `create_users.sql` in place because nothing stopped it, and a rule in
  CLAUDE.md is one a hurried change can miss. A test that fails is the
  rule kept. The plan counted 46 files, by a listing that had a header
  line for each directory; there are 43.
- **Hashes, not copies:** a copy of each released migration would show
  what had changed in one, which git already does. A hash is the check,
  in the format `shasum -a 256 -c` checks too, from a shell, with no Go.
- **Now, not at an app's first deploy:** no app made with `-auth` runs
  in production yet, so the promise is made before it's been leaned on.
  But an app goes to production on a framework that promises not to
  break under it, and waiting for the first would wait on itself: M60
  gave apps a way to follow tug, M61 read what they'd follow, and v1.0
  is what was left.

## M63 · One machine, whole — done

M45 had the app serve HTTPS itself, for a machine of its own with no
proxy in front, under systemd as the guide's unit had it, and the auth
starter keeps its accounts in SQLite, a file on that machine. Two things
that machine needed, tug didn't do. `Run` listened itself, on `:443` and
`:80`, so a restart for a deploy refused every connection from the
moment the old process let go of its ports until the new one had run its
migrations and taken them, and the binary needed the right to listen
below 1024 for good, which the unit's `AmbientCapabilities` gave it. And
nothing backed SQLite up, where a copy made by `cp` while the app writes
can be torn. Released as v1.1.0.

- **Sockets from systemd:** `Run` takes the sockets a `.socket` unit
  passes it, by systemd's own variables (`passedSockets`, in
  `sockets.go`): `LISTEN_PID`, which has to be the process's, `LISTEN_FDS`,
  how many, from descriptor 3, and `LISTEN_FDNAMES`, their names. With
  `Config.TLS`, the one named `https` serves HTTPS and the one named
  `http` HTTP, a name deciding for both, or else the first and the
  second (`httpsAndHTTP`), and without it, the one there is
  (`plainHTTP`). It keeps a copy of each, `net.FileListener`'s, which
  closes as the program execs another, closes the descriptors systemd
  passed, and unsets the variables, so what it starts, the SSR's Node,
  isn't handed them; the log's `listening` line says `from=systemd`. A
  count that doesn't fit, one socket for HTTPS and HTTP, or two without
  TLS, is an error that says what it takes, and another process's
  `LISTEN_PID`, a parent's handed down, leaves them all alone.
- **A restart that refuses nothing:** systemd holds the sockets across a
  restart of the service, so the connections that come while the old
  process finishes its requests and the new one starts wait in the
  kernel's queue, and are answered, where without them they're refused.
  And systemd binds the ports below 1024 itself, so the app runs with no
  right to, and the unit gives it none.
- **Nothing an app calls changes:** an app started without systemd's
  sockets listens as it did, and one made before needs only its units.
- **SQLite backed up:** the auth starter on SQLite has `backup.go`, with
  a `backup` command, `./blog backup <file>`, `VACUUM INTO` a new file,
  the database as it was at a moment, made while the app runs and
  writes, which a copy of the file can't be, and never over a file
  that's there; the binary run as it runs no migrations as it starts
  (`backingUp`), so a deploy's new binary backs the tables up as the old
  one left them. And a `backup-db` job, every night at midnight UTC,
  which makes the copy in a directory of its own beside the database,
  puts it on the app's disk, `backups/<date>.db`, off the machine with
  S3, and keeps the newest `BACKUP_KEEP`, seven unless it says, by
  listing what's there: the files named by a date, the job's own, and
  not one of another name. `BACKUP_KEEP=0` makes none.
- **Postgres and MySQL:** theirs are the server's, `pg_dump` and
  `mysqldump`, or a managed database's own, which the guide names.
- **Tests:** the app runs in a child, the test binary again, whose
  `TestMain` runs it when `TUG_TEST_SOCKETS_APP` says, handed the
  test's sockets by `exec.Cmd`'s `ExtraFiles`, at 3 and 4, its
  `LISTEN_PID` its own through `sh -c 'export LISTEN_PID=$$ && exec
  "$0"'`: HTTPS on the one named `https` and HTTP on `http`, passed http
  first, the redirect naming HTTPS's port, and the variables gone from
  the app's environment; then the app restarted on its socket under a
  stream of requests, each on a connection of its own, the slowest
  waiting a second through the restart, none refused; one whose
  `LISTEN_PID` is another's, which listens itself; and the counts that
  don't fit. In the starter on SQLite, `backup`'s copy, opened, with
  every table and row, and no file written over; `backup-db`'s run onto
  a disk in a test's directory, the oldest of eight gone, a copy made by
  hand left, and nothing left beside the database; and the job on the
  schedule, but with `BACKUP_KEEP=0`.
- **The guide:** Deployment's Restarts, the `.socket` unit, a name for
  each of two units' sockets by `FileDescriptorName`, and the service
  without its capability, and its Backups, the command, the job, a
  restore, which is the app stopped and the file put in place, with the
  database's `-wal` and `-shm` gone, and Postgres's and MySQL's own;
  `BACKUP_KEEP` and systemd's variables in its tables; Accounts' SQLite;
  Routing's `Addr`; and the starter's README.

Choices made on the way:

- **systemd's sockets, not a handover of the app's own:** a binary that
  hands its sockets to the next one, by a signal and an exec, as some
  servers do, would restart with no gap at all, the new process
  answering before the old one stops. But that's a second process
  manager inside the app, at odds with systemd's over which process the
  service is. systemd's sockets are a few lines here and the rest is the
  unit's, and the gap is a wait, not a refusal.
- **Not `SO_REUSEPORT`:** two processes on one port, the new one started
  before the old one stops, would also restart with no gap, but
  systemd's restart is a stop, then a start, so it would take a deploy of
  the app's own to start the second, and a request can land on the old
  one as it stops.
- **One unit in the guide, in its order:** one `.socket` with two
  `ListenStream` lines is one file, whose sockets systemd passes in the
  order the lines list them; two units, named, are for a machine that
  has its own reasons, and the names are what keep them apart, as two
  units' order isn't kept.
- **`VACUUM INTO`, not the backup API or Litestream:** SQLite's online
  backup copies page by page through the driver's own connection,
  outside `database/sql`; Litestream streams each change to a bucket,
  from a process beside the app, the app's to add, which the guide
  points at for a loss of seconds rather than a night's. `VACUUM INTO`
  is one statement, through the driver the starter has, and its copy is
  compacted.
- **On by default, on the app's disk:** a backup that has to be turned
  on is one an app finds it didn't have. On the local disk, seven copies
  sit beside the database, which is for a mistake, not a lost machine;
  with `FILESYSTEM_DISK=s3` they're off it, which the guide says first.
  `BACKUP_KEEP=0` is for an app whose database is backed up some other
  way, as by Litestream.
- **No restore command:** a restore replaces the database under every
  instance and every request, which is the app stopped and a file put in
  place, a step the guide shows, not one a command can make safe while
  the app serves.
- **The copy beside the database:** `VACUUM INTO` needs a file, made
  before it goes on the disk; the machine's temporary directory may be a
  container's own layer, or memory, where the database's directory, the
  image's volume, has room for one already.
- **Ten minutes for the job:** a large database's copy, sent to S3
  above all, outlasts a job's minute. A claim is held for the longest
  `Timeout` of any kind, so a job of an app that was killed runs again
  11 minutes later rather than 2, which the guide says, and which a mail
  can wait.
- **No migrations for the command:** a backup taken by a deploy's new
  binary, before the restart that runs its migrations, should be of the
  tables before them, so the binary run as `backup` leaves them, as it
  does as `migrate`, which runs them itself.

## M64 · Inertia 3.11 — done

tug spoke Inertia's protocol as its client had it at 3.8.0, and the
starters' `^3.9.1` installed 3.11.0, as a caret takes each minor. Two
things that came since ask something of the server. A page can be
rendered by a `QUERY`, since 3.10.0: a request as safe as a GET, with a
body, for a search or a filter too big or too nested for a query string.
The client sends its data as JSON, or as a multipart form with files,
remembers it, and sends every reload of that page, partial, deferred,
polled or scrolled, as a `QUERY` with it again. And a prop can be live,
since 3.11.0: the page object's `liveProps` says which events on which
channels refresh it, and the client, given a transport to hear them on,
reloads the props an event touches in one partial reload, or writes in
the values the event carries. tug had the channels already, package
`broadcast`'s, which a page follows through a route of `c.Events`, and
the starters' `lib/broadcasts.ts`, which heard them and reloaded by hand
what live props now reload by the protocol. inertia-laravel 3.6.0 and
3.7.0 are the server's side. Released as v1.2.0.

- **QUERY routes:** `Router.Query(path, h)`, a route of the `QUERY`
  method, which a 405's `Allow` probes for, and tug routes lists among
  the reads, after GET's. `Bind` reads its body as a POST's: JSON and
  multipart, as before, and a urlencoded one, which Go's `ParseForm`
  reads for POST, PUT and PATCH alone (`postForm`). The paginators read
  their page and cursor from a QUERY's body first (`pageParam`,
  `bodyParam`), where infinite scroll on a page a `QUERY` rendered sends
  them, the body read once and kept on the `Ctx` (`readBody`), so `Bind`
  and `Paginate` both see it. Inertia's middleware turns a 302 after a
  `QUERY` into a 303, as inertia-laravel 3.6.0 does, as the client would
  send a redirect on as a `QUERY`; the 409 for another build stays a
  GET's, as the protocol has it. tug gen gives a `QUERY` route's
  `form()` `method: 'query'`, which `<Form>` takes from 3.10.
- **A page that answers GET too:** a page a `QUERY` rendered has its URL
  in the browser, which a refresh asks for by GET, with no body, as do
  the reloads of a page a multipart `QUERY` rendered, whose body the
  client doesn't keep: the guide's search, and `examples/inertia`'s, takes
  both with one handler, the GET's search empty.
- **Live props:** `.Live(...)` on `Lazy`, `Always`, `Defer`, `Once` and
  `Optional`, as Laravel's `->live()`, which returns the prop as it was,
  of its own type, with what refreshes it: `inertia.On(url, events...)`,
  a route of the app's that sends events with `c.Events`, and the events
  on it that refresh the prop, and `inertia.Throttle(d)`, in `live.go`.
  The page object's `liveProps` has each by its path, `LiveMeta`, its
  listeners grouped by route with each event once: in a response that
  isn't a partial reload, every live prop of the page's, those it left
  out included, deferred, optional or held once, and in a partial reload,
  those it resolved (`collectLive`), which the client merges with what it
  has.
- **A channel is a route:** a live prop's channel is the path of the
  app's route that sends it, as `/broadcasts`, of the type `public`, and
  the route says who may follow it, as M28 settled.
- **The transport, by tug gen:** `resources/js/tug/live.ts`, `live`,
  which the app hands `createInertiaApp`: one `EventSource` for each
  route the page's live props name, shared by each of its events, opened
  with the first and closed with the last, each event's data handed on as
  JSON; its status, so the client refreshes every live prop when a
  connection comes back; and a socket ID of the page's own, random, which
  the client sends as `X-Socket-Id`. Its types are its own, of the shape
  of Inertia's `LiveTransport`, so it imports nothing.
- **Values in an event, and to others:** `inertia.Event(data, opts...)`,
  `LiveEvent`, an event's data with the protocol's `__inertia` beside
  its fields, for `hub.Publish`, in `event.go`: `inertia.Carry(props)`,
  values the client writes into the props that listen, worked out as a
  page's are, whatever their type, with no rule of a partial reload's
  or a first load's (`carried`), and `inertia.ToOthers(r)`, the
  request's `X-Socket-Id`, when it's one a client could have made, as
  the event's `socketId`, which the client drops the event on. A carried
  value that holds a BigInt is left to its prop's reload.
- **DevTools:** a live prop's entry says `"live": true`, as
  inertia-laravel 3.7.0's does.
- **tugtest:** `Client.Query`; the client keeps the JSON a `QUERY`
  rendered its page with (`queriedBy`), the page at the address it was
  sent to and with no errors, and its `Reload` sends it as a `QUERY`
  again; and `Client.Hear(url, event)`, the reload the client makes as an
  event comes, of the page's live props that listen for it there and
  that the page has, from the live props it keeps, a partial reload's
  over the page's (`liveOf`).
- **The starters, on 3.11:** Inertia at `^3.11.0`, `live` handed to
  `createInertiaApp` in each frontend, and `lib/broadcasts.ts` gone,
  which `tug upgrade` takes from an app that hasn't changed it: the bell
  live on `/broadcasts`' `notification`, by `onUserChannel`, for a user;
  the notifications page's list, live on it too; the security page's
  browsers, worked out lazily, live on `presence.joined` and
  `presence.left`; and the verify page's `verified`, live on `verified`,
  whose `live` event the page answers by reloading whole, which its
  handler answers with the dashboard. `examples/inertia`'s archive and
  stats are live on `/posts/events`, in place of `useEvents.ts`, its
  changes are published to others, and its archive has a search by
  `QUERY`, whose pager asks for a page in the body.
- **A request as the app stops:** each server's listener closed first,
  keep-alives off, and the requests in flight, and those of the
  connections that have said nothing yet, waited for by the server's
  `ConnState`, up to `ShutdownTimeout`, before Go's `Shutdown`, which
  reads a request that comes once it has begun and hangs up on it; a
  connection silent 5 seconds, which Go's own takes for idle, closed
  then (`shutDown`, `conns`).
- **Tests:** in package inertia, `liveProps` on a first visit, a visit
  and one with once props held, and partial reloads, for each prop that
  can be live, nested, throttled, left out and included, the panics,
  `Event`'s JSON, what it carries and leaves out, and its socket ID, and
  a `QUERY`'s 303; in package tug, a `QUERY` route and its `Allow`, its
  body bound as JSON, urlencoded and multipart, a page and a cursor read
  from a `QUERY`'s body with `Bind` reading it too, and a redirect after
  one, and a request a connection sends as the app shuts down answered,
  an HTTP/2 one in flight too, and a connection that says nothing waited
  for its grace alone; DevTools' `live`; tug gen's `'query'` and
  `live.ts`; tugtest's `QUERY` reload and `Hear`; the starter's bell,
  list, browsers and verify page by `Hear`; and in the browser, the
  starters' suite on live props, in each frontend, and
  `examples/inertia`'s search, its second page, gone back to and
  refreshed, its archive and stats live in another browser, and its
  form's request carrying its socket ID.
- **The guide:** Pages, live props, a page a `QUERY` renders, and its
  Pagination's page from a body; Broadcasting, live props in place of a
  page's own `EventSource`, values and others; Accounts, the starter's
  pages on live props; Routing, `Query`; Forms, a search by `QUERY`;
  Testing, `Query` and `Hear`; TypeScript and the CLI's page, `live.ts`
  and `'query'`; Deployment's Shutting down, a request as the app stops;
  the roadmap's first lines, at 3.11.0; and the README.

Choices made on the way:

- **A channel is the app's route, not a name to authorize:** Echo's
  channels are names, which a page asks the server's
  `/broadcasting/auth` to let it follow. M28 made the route that sends a
  channel the place the app says who may follow it, and a live prop
  names that route, so the page opens what the app already guards. A
  route that follows two of the hub's channels sends both on one stream,
  told apart by the events' names alone, which is what the client
  subscribes to anyway.
- **The transport is tug gen's:** it speaks tug's half of the protocol,
  the events a route of `c.Events` sends and the page's socket ID, so it
  changes with tug, which a file of the starter's, the app's own,
  wouldn't, and an npm package would be a second release to keep in
  step with the Go one. tug gen writes it as it writes `lang.ts`, and
  only when the app's tug has one, so a newer CLI writes no empty file
  for an app on an older tug.
- **To others by the page's own ID, which the client drops:** a hub that
  left a connection out would have to know which subscription is which
  page, and carry the ID through the `Store`, which gains nothing in v1.
  The client drops an event whose `__inertia.socketId` is its own,
  whatever the transport, so the page makes its ID and the event carries
  it, as Action Cable's transport has it. The ID is the page's from the
  start, as the client takes the transport's as it's configured, not as
  a connection opens.
- **`.Live` on the prop, not a wrapper:** a `Live(prop)` around another
  would be a type of its own for tug gen to look through, and would take
  a `Merge` as it takes the rest; a method that returns the prop as it
  was keeps each type's TypeScript, and leaves `Merge` and `Scroll`
  without one. A deferred prop has both `Merge` and `Live`, so one that's
  both panics, as inertia-laravel throws.
- **A QUERY's body read once:** a body is read once, and `Paginate`
  reading `?page` alone would lose infinite scroll's page on a page a
  `QUERY` rendered. It's kept on the `Ctx` as it's first read, up to
  `BodyLimit`, for `Bind` and the paginators both. A urlencoded body is
  read for a `QUERY`, as Go reads one for a POST, and a DELETE's is left
  as Go leaves it.
- **A guest's bell isn't live:** a guest's page would follow
  `/broadcasts`, which sends a guest to log in, and the browser would try
  it again, and again.
- **The verify page reloads whole:** its prop's own reload, a partial
  one, would be answered with a redirect to another page, which the
  client's async reload needn't take as a visit; the `live` event, which
  the page returns false from, has it make the visit itself, as before.
- **The bell's test of a visit in flight is a real one:** the old
  `listen` waited while any request of Inertia's was in flight, which the
  suite tested by the client's events; the client now waits for a
  request that has the prop, and a partial reload leaves the flash to
  the visit it was left for, so the test makes a change in its own tab,
  and counts one toast.
- **One milestone:** the two are a minor of the client apart, both
  change what a route and tugtest send, and the starters moved to 3.11
  once.
- **The upgrade test's commit runs no maintenance:** a commit starts
  git's maintenance in the background past its thresholds, which the
  starter's files crossed, and which wrote in the repository as the
  test's directory was taken away.
- **A request as the app stops is answered:** CI's restart on systemd's
  socket lost a request on Linux: its connection was taken by the old
  process a moment before it stopped, and its request came once Go's
  `Shutdown` had begun, which reads such a request and hangs up on it,
  and a client can't tell that from a request that failed, so doesn't
  send it again. Closing the listener first, and waiting, before
  `Shutdown`, for each connection that has said nothing to send its
  request answers it, at the cost of tracking the connections' states,
  which Go keeps to itself. A connection that has said nothing for 5
  seconds, a browser's spare one, is closed by tug then, as Go takes it
  for idle by whole seconds of the clock, and waits up to one more.
- **Keep-alives off first, and `Serve` waited for, since v1.9.0:** CI's
  run of v1.9.0's docs commit answered the test's request, sent once the
  listener had closed, with its connection kept: the request came
  between the listener's close and keep-alives going off, on the next
  line, as a pause put between the two had it every time. Turned off
  first, they're off for any request a client sends once the listener
  has closed, which is answered with its connection closed after it, as
  Deployment says. The run after hung up on the request: the listener
  hands the test its connection a moment before Go's accept loop hands
  it to the server, which `conns` learns of only then, and the shutdown
  had gone on to Go's `Shutdown` in between. `Serve` returns once its
  listener is closed, having handed the server each connection it took,
  so `shutDown` waits for that before it looks at the connections, which
  a listener that pauses between the two, `slowToHand`, holds it to.
- **An event during the page's own visit waits for it, since v1.8.1:** a
  new password's notification, published as its transaction commits,
  reached the security page before the change's answer, and the client
  reloaded the page's live props 32 ms later, with the cookie the change
  replaced: answered as a session whose login had ended, and after the
  change's own answer, it put that cookie back, and the browser that
  changed its password was logged out, now and then, as the starters'
  browser suite showed in Vue. The client waits only for a request of its
  own to the page's address, and a form's goes elsewhere, so tug's
  transport holds a channel's events while a visit of the page's own is
  in flight, counted by the `inertia:start` and `inertia:finish` events
  Inertia dispatches on `document`, but its async reloads and its
  prefetches, and hands them on as it finishes, once the browser has the
  answer's cookie. And it drops a reload of live props that starts then,
  by Inertia's cancelable `inertia:before`, as the client may have
  planned one already, of an event before, throttled to the second, as
  CI showed the first time the release's commit ran: the visit's answer
  brings the page anew. The suite's test of a new password holds the
  answer half a second and counts the reloads meanwhile, which a
  transport without the hold fails every time.
  Another tab's page has no visit in flight, and can still reload in that
  moment, with the cookie as it was: a race that wants the session's
  cookie written only as it changes, which is left for later.

## M65 · S3 on the platform's keys — done

An S3 signed with the keys it was given, `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY`, with `AWS_SESSION_TOKEN` for temporary ones,
read once as the app started. On AWS those were an IAM user's keys,
which never expire, kept in the app's environment, which AWS advises
against: an app on EC2, ECS or EKS runs as a role, whose keys the
platform hands it, temporary, and the next ones before they expire.
AWS's SDKs look for them where each platform puts them when the
environment has no keys, and Laravel's S3 takes them that way, through
the SDK: a web identity's token, as EKS gives a pod's service account,
the container's endpoint, as ECS gives a task and EKS's Pod Identity a
pod, and the instance's metadata, as EC2 gives an instance. M61 gave
`URL` and `UploadURL` a context for it, as a disk that fetches what it
signs with needs one. The catch was the links: a link presigned with
temporary keys dies with them, whatever its own expiry says, within
hours, and the next keys sign another, so the auth starter's photo, a
link to the end of the next day that was the same all day, would have
broken as the keys turned over. Released as v1.3.0.

- **Keys from a source:** `storage.Keys`, an access key ID, its secret,
  a session token and when they expire, and `storage.KeySource`, whose
  `Keys(ctx)` an S3 asks each time it signs, an interface, so a source
  of the app's own, as a vault's, is one too. `S3.KeySource` is where an
  S3 with no `AccessKeyID` gets its keys, `keys`, which `request` and
  `bucketRequest` get with a request, and `URL` and `UploadURL` for a
  link, and `do`, `sign`, `presign` and `signature` take, so a request
  is signed by the keys it was made with; with an `AccessKeyID`, or half
  a pair, it signs with its fields, as before, and with neither, a
  request or a link is an error that says so.
- **The platform's three:** `storage.WebIdentity`, a role assumed by the
  token in a file, with STS's `AssumeRoleWithWebIdentity`, a call no
  keys sign, the file read again at each, for STS's hour, at the
  endpoint of its `Region`, or the global one; `storage.ContainerRole`,
  the keys of a container's endpoint, ECS's at `169.254.170.2`, or
  another's, as EKS's Pod Identity's, with the `Authorization` it takes
  from `Token` or `TokenFile`, read again at each fetch, and over plain
  HTTP only at the machine itself, `169.254.170.2`, `169.254.170.23` or
  `fd00:ec2::23`, by each address a name has, as AWS's SDKs have it; and
  `storage.InstanceRole`, the instance's, by IMDSv2: a token from a
  `PUT` of `/latest/api/token`, the role's name under
  `/latest/meta-data/iam/security-credentials/`, then its keys, and
  never IMDSv1. The container's and the instance's requests take no
  proxy, `localClient`'s, waiting two seconds and one. An error names
  where the source looked, and what it was told: "storage: no keys from
  the instance's metadata at http://169.254.169.254: the instance has no
  role".
- **Fetched as they're needed:** `fetched` keeps a source's keys until
  five minutes before they expire, by when EC2 has the next ones, as it
  promises, and the signing that finds them so fetches the next, one
  fetch at a time; meanwhile a signing with keys that work signs with
  them, and one with none waits for the fetch, or its context. A fetch
  that fails while the keys work is logged, and they're used until they
  don't, with the next fetch five seconds on, as is one that gave keys
  due already; one that fails with none left is the request's error, and
  one its signing gave up on isn't the source's failing.
- **From the environment, where AWS's SDKs look:** `FromEnv` with no
  `AWS_ACCESS_KEY_ID` or `AWS_SECRET_ACCESS_KEY` takes
  `storage.RoleFromEnv()`'s source, in the SDKs' order: a web
  identity's, by `AWS_WEB_IDENTITY_TOKEN_FILE` and `AWS_ROLE_ARN`, with
  `AWS_ROLE_SESSION_NAME` or a name of tug's, and STS in `AWS_REGION`,
  or `AWS_DEFAULT_REGION`, or at `AWS_ENDPOINT_URL_STS`; the
  container's, by `AWS_CONTAINER_CREDENTIALS_RELATIVE_URI`, or
  `AWS_CONTAINER_CREDENTIALS_FULL_URI` with
  `AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE` or
  `AWS_CONTAINER_AUTHORIZATION_TOKEN`; and else the instance's, at
  `AWS_EC2_METADATA_SERVICE_ENDPOINT`, or IPv6's by
  `AWS_EC2_METADATA_SERVICE_ENDPOINT_MODE`, unless
  `AWS_EC2_METADATA_DISABLED` is `true`, which leaves an error that says
  so. An app on a role sets `FILESYSTEM_DISK=s3`, `AWS_BUCKET` and its
  region, and nothing secret; half a pair of keys is an error, as
  before.
- **A link as long as its keys:** S3 ends a link with the keys that
  signed it, so `URL` signs one with a session's keys, those with a
  token, as of when the process first had them, `firstHad`'s, when
  that's later than seven days before it expires: the same keys and
  expiry make the same link, and a browser keeps a file cached until the
  keys turn over. An IAM user's keys make the links they made before. A
  link asked for past its keys' expiry isn't refused, as an app on a
  role can't have keys that last longer: it works until they expire.
- **The starter's photo, by a link of the app's:** `withPhoto` gives a
  page a link of the app's own, `photos.show`, `/photos/{name}`, signed
  with `SignedURL` to the end of the next day, the same all day, at the
  page's own address, whatever `APP_URL`'s host, and `showPhoto`, behind
  `tug.Signed`, redirects it to the disk's link for the same expiry,
  made as it's followed, in a redirect with `Cache-Control: no-store`. A
  page in the browser's history, or open for hours, holds a link that
  works as long as it says, whatever the disk's keys do, and the
  bucket's link it leads to stays the same until they turn over, so the
  browser keeps the photo cached. On the local disk it leads to
  `/files`, one route for both, and the bucket's `Origin` was in
  `img-src` already. `tug upgrade` brings it to an app.
- **Tests:** in package storage, `fetched`'s keys kept until five
  minutes before they expire, one fetch for ten signings at once, keys
  that work signing while the next are fetched, a fetch that fails
  logged and theirs used, then with none left the error and the next
  fetch a few seconds on, a signing that gives up, keys that expired
  before they came, and keys due already; each source against a server
  of the test's own: STS's XML and its refusal, the token file read
  again, a session's name, and the region's endpoint; the container's
  JSON, its token file read again, a refusal said, the addresses it may
  be at over plain HTTP, and one elsewhere never asked; IMDSv2's token
  and role, an instance with no role, one with IMDSv1 alone, never asked
  by a plain `GET`, and none at all; `RoleFromEnv`'s order, and what
  doesn't add up; `FromEnv` taking a role with no keys, and none with
  the metadata off; an S3 asking its source at each signing, its token
  in a header that's signed, and the source's error its own; a session's
  token signed into a request and a link; a link signed as of its keys'
  arrival, the same for the same keys and expiry, and another for the
  next keys; against a MinIO, an S3 on temporary keys from its STS's
  `AssumeRole`, which its root user can ask for, a put, a read, a
  listing, a link and a link to upload to; the starter's photo, its link
  the app's, redirecting, not to be kept, to the disk's, refused
  unsigned, for another photo and expired; and in the browser, the
  avatar by the app's link, in each frontend.
- **The guide:** Files: In S3, its keys or a role's; On a role's keys,
  the three sources, how they fetch, and `RoleFromEnv`; From the
  environment, the role's variables, in their order; Links, a link on
  temporary keys ending with them, and a link of the app's own that
  redirects, for a page that keeps one; What's not here yet, `~/.aws`.
  Deployment: A bucket's keys, the role's policy, ECS's task role, EKS's
  IRSA or Pod Identity, and EC2's, whose IMDSv2 answers a container on
  the instance only with a hop limit of 2. Accounts: the photo's route
  and link. The README.

Choices made on the way:

- **Where AWS's SDKs look, on a server:** the three places a platform
  puts a role's keys, in the SDKs' order, as Laravel's S3 takes them
  through the SDK, and not `~/.aws`'s profiles, SSO, a
  `credential_process`, or a role assumed with another's keys: those are
  a developer's machine's, where keys in the environment, or a MinIO's,
  do, and each is a format, or a program, of its own to follow.
- **IMDSv2 alone:** IMDSv1 answers a plain `GET`, which a server tricked
  into fetching a URL makes for whoever tricked it. AWS's SDKs fall back
  to it once v2 fails, but the newest, Kotlin's and Rust's, don't, and
  tug follows them.
- **On the standard library:** each source is a request or two, and JSON
  or XML, beside SigV4, which `storage` signs with already; AWS's SDK
  for Go would be tug's largest dependency, for three calls.
- **Fetched by the signing that needs them, not ahead:** a disk has no
  `Run` to refresh its keys in the background; a fetch is a request to
  the machine itself, or STS's once an hour, and only a signing with no
  keys that work waits for it.
- **A link as long as its keys, not refused:** an app on a role can't
  have keys that outlast the platform's, so a link that says it lasts
  longer works until they expire, as S3 has it, rather than not at all;
  the starter's photo, which a page keeps, goes by a link of the app's
  own, which lasts as long as it says.
- **Signed as of the keys' arrival:** seven days before the link
  expires, as one is signed otherwise, can be before a role's session
  began, which there's no reason to count on S3 taking; when the keys
  came is after it, and the same for every link they sign, so the links
  stay the same until the keys turn over.
- **The photo by a redirect, not the app's bytes or a link at each
  render:** a link made at each render changes as the keys turn over,
  and one in the browser's history dies with them; the app sending the
  photo itself would serve an upload from its own origin, which the
  bucket's host is there to keep it from.
- **When the keys came, the process's:** an S3 is a struct an app may
  copy, which a lock in it would have `go vet` refuse, so the time a
  session's keys were first had is kept by the process, by their access
  key ID, which no two sessions share, and forgotten after a week, as no
  session lasts that long.
- **An error that says where it looked, as it is:** a source's error
  names it and the address it asked, which the S3 returns as it's given,
  rather than wrapping it in another "no keys", which would say it
  twice.
- **A token for each fetch:** keys are fetched an hour or more apart, so
  IMDSv2's token is asked for at each, for five minutes, rather than
  kept for six hours, which would be a second thing to expire for a
  request more an hour.
- **`AWS_ENDPOINT_URL_STS` too:** the SDKs' variable for STS at an
  address of its own, as a partition other than AWS's main one has, or a
  test's, which the plan left out, and which `RoleFromEnv` reads with
  the rest.
- **The photo's two links, one expiry:** the disk's link expires when
  the app's does, so a local disk's, and a bucket's on keys that don't
  expire, are the links they were, and a browser's cache of a photo with
  them.

## M66 · Translations, checked — done

`tug lang vi` wrote every text the app says into `lang/vi.json`, each
with no words until a translator wrote them, and said how many it added.
A text left empty was said in English, quietly, and nothing listed the
ones still empty, or counted them: the last line of the Languages page's
What's not here yet. A translation that lost a placeholder, as `:count`,
said the text without its value, which nothing checked either, and a
text the app no longer said stayed in the file, said nowhere. M66 added
`tug lang -check`, which reads them all, writes nothing, and fails, as
`gofmt -l` fails a CI run, until every text the app says is translated.
Released as v1.4.0.

- **`tug lang -check`:** with a language, `tug lang -check vi`, its
  file, and with none, every file in `lang/` named for a language
  (`langFiles`). It gathers the texts as `tug lang` does, building and
  running the app as tug gen does and reading its Go and its pages, and
  writes nothing. For each file, by the English, in its order
  (`checkTexts`): a text the app says that the file hasn't, which `tug
  lang vi` adds; one with no words, which the app says in English; and a
  translation that loses a placeholder its English has, which it says
  without the value, or has one the English hasn't, which it says as
  written (`placeholdersOf`), by placeholders as package lang's `fill`
  reads them (`placeholders`), `:name`, `:Name` and `:NAME` one, and a
  choice's `:count`, which `Choice` fills, the translation's to say
  whether or not its English does; and, as notes, the texts the file has
  that the app no longer says. A line a file ends it (`checkLanguages`),
  `lang/vi.json: 2 of 96 texts to translate, and 1 to fix`, or `every
  text translated, 96 of them`; the problems are tug's error, `tug: 2
  texts to translate, and 1 to fix`, status 1, and a note isn't.
- **An English file, its placeholders:** `en.json`, and a region's of
  English, words only what it would have the app say otherwise, as
  package lang falls back to it, then to the English, so a text it
  hasn't, or leaves empty, is the English, and its placeholders alone
  are checked.
- **Nothing to check, or nothing there:** with no file in `lang/`, it
  says the app has no languages and passes, before it builds the app, as
  the starters' `lang/` has a `.gitkeep` until a language comes; a
  language named that has no file is an error, `lang/ja.json isn't
  there: tug lang ja makes it`.
- **The starters' notes:** their `AGENTS.md`, where it says `tug lang
  vi` writes a page's words to translate, says `tug lang -check` lists
  what's left, and that a change is done before its translation is, so
  it isn't among the commands that check one. tug's usage, and its
  package's comment, list it.
- **An event as a page enters a channel:** `Hub.Enter` follows the
  channel before the `PresenceStore` keeps the member, and stops
  following it when the store fails, so an event published as the store
  writes reaches the page, which has its stream already.
- **Tests:** the check of a file, by files of the test's own: a text not
  there, one empty, a placeholder lost and one made up, both at once,
  two lost, `:Name` as `:name` and `:COUNT` as `:count`, a choice's own
  `:count`, a URL and a time with none, a text no longer said as a note,
  and the counts; an English file's, and a region's, placeholders alone;
  the files, every one named for a language, one, and one that isn't
  there; what the check says, a line a problem and a file, and its
  error; and in the CLI's suite, the plain starter's app, with no
  languages, which passes, with the file `tug lang vi` wrote, which
  fails for every text, every language, with the Arabic of no texts it
  had for its head, which fails for both, Vietnamese translated whole,
  which passes, and a language with no file; and the starters' notes, by
  `notesProblems`, as before.
- **The guide:** Languages: `tug lang`, and a translation checked, and
  What's not here yet without how much is translated; the CLI: the
  usage, and `tug lang -check`, what it says, and an English file's; and
  the starters' `AGENTS.md`.

Choices made on the way:

- **A check of `tug lang`'s, not a command of its own:** it gathers what
  `tug lang` gathers, by the same build and the same readers, so a text
  one finds, the other does; `-check` is to `tug lang` what `gofmt -l`
  is to `gofmt -w`.
- **Empty fails:** a text left empty is said in English, which is right
  for a few, as a name, which a translator writes as it is; a check that
  let an empty text pass would pass a file nobody has translated.
- **A text no longer said is a note:** it's said nowhere, so it does no
  harm, and `tug lang` keeps it, as a text can come back, or be renamed
  by a word; the translator deletes it, which the note says.
- **Placeholders by name, not forms by count:** a placeholder lost is a
  value lost, in every language; a choice's forms are picked by the
  language's rules, and an interval form, `[2,*]`, stands for many
  counts, so how many forms a translation has isn't checked.
- **Writes nothing:** a check that added the texts it found missing
  would change the tree CI checks; `tug lang vi` adds them, as the check
  says.
- **Every language, or one:** with none named, CI checks every file, and
  a translator names their own.
- **An English file by its placeholders alone:** which the plan left
  out. An app's `en.json` rewords a few of its English texts, and
  package lang falls back to it, and to the English, so checked as a
  translation it would fail every app that has one, for every text it
  leaves as it is.
- **Files named for a language:** every file of `lang/` that the check
  reads is one whose name is a language's tag, as package lang loads
  them, so a file of another kind there isn't read as a language.
- **The status by tug's own error:** the last line is the error tug
  says, status 1, as `tug upgrade` says what it left to do, so a script
  reads the check by its status, and a person by its last line.
- **The channel followed before the member is kept:** the release's CI
  caught the auth starter's verify page, in Vue, staying where it was as
  the link was followed in another tab: `c.Events` sends the stream's
  headers as it starts, so the page listened, while `Enter` kept the
  member in SQLite, whose write waited for the verify's transaction, and
  followed the channel after it, once `verified` had come and gone. A
  page that missed an event hears it never, so the hub follows first,
  and an event that comes before the member is kept is the page's too.

## M67 · Accounts, guarded — done

The auth starter took five codes a minute after the password, which is
7,200 a day: someone who had an account's password, each code about
three in a million to be right, got past its second factor in a few
weeks, and nobody heard of it, as Accounts said. And Laravel's starter
had a guard tug's hadn't: a new password checked against those leaked in
breaches, by Have I Been Pwned's Pwned Passwords, whose range API is
told the first five characters of the password's SHA-1, never the
password. M67 counts the codes by the day too, tells the account's owner
when the code keeps failing after the right password, and checks a new
password against the breaches, when the app says to. Released as v1.5.0.

- **Codes counted by the day:** `codesToday`, a throttle of the app's
  codes, `codes-today`, ten a day an account, beside the five a minute,
  counted as the minute's are, before a code is checked. Past it, the
  challenge turns the app's codes away, the right one too, with
  `tooManyToday`, which says a recovery code or a passkey still logs in:
  a recovery code, ten random letters and digits, which no guess
  reaches, is taken still, and a passkey has no code to give, so the
  owner keeps a way in that whoever has the password hasn't. A code
  that's right, a recovery code that logs in, and a new password, in the
  settings or by a reset, clear the day's count, which the old
  password's codes made.
- **The owner told:** the first code turned away in a day calls
  `codesFailing`, which notifies the account, `codes-failing`, in the
  bell and by mail, once a day by a throttle of its own, `codesTold`,
  from the address the codes came from: wrong codes were entered after
  its password, so someone else has it, and the mail links to changing
  it, and says a recovery code or a passkey still logs in.
- **Breached passwords, when the app says:** `auth.PwnedPasswords`, in
  package auth, whose `Seen(ctx, password)` is how many times Pwned
  Passwords has the password among its breaches: the first five
  characters of its SHA-1, in upper case, sent with `Add-Padding: true`
  and a user agent, the rest compared in the app, either case, and
  padding, of a count of 0, none. The auth starter's `main`, with
  `CHECK_BREACHED_PASSWORDS=true`, hands `newApp` one in the env's
  `Breaches`, and `breached` asks it of a password that registering, a
  reset or the settings set, once their checks have passed, so a
  Precognition check, as a field is left, never does: one seen is the
  field's error, and an answer that doesn't come lets the password
  through, logged. Without the variable, nothing is asked, and another
  value than true or false stops the app.
- **Tests:** package auth's `PwnedPasswords` against a server of the
  test's own: the prefix in the path, the header and a user agent, a
  password found and its count in either case, one not, its own hash as
  padding, and an answer that isn't one, a count that isn't one, and no
  service; the starter's codes, ten wrong in a day at no more than five
  a minute, a minute's ended by hand in the throttles' table
  (`aMinutePasses`), the right one refused past them, a recovery code
  taken still, which starts the day again, the owner told once for two
  codes turned away, in the bell and by mail, and a reset's new password
  clearing the day; and with the check on, a breached password refused
  in each of the three forms, one that isn't taken, a Precognition check
  asking nothing, the service down letting it through, and no check
  asking nothing.
- **The guide:** Accounts: the codes' day in Two-factor logins, the
  notification, the throttles, eight now, Breached passwords, a part of
  its own, the security notes on guessing a code and on passwords, and
  package auth's Pwned Passwords; Deployment's configuration,
  `CHECK_BREACHED_PASSWORDS`.

Choices made on the way:

- **A day's cap on the app's codes, not on recovery codes:** a recovery
  code is no code to guess, so it stays the owner's way in for the day
  that whoever has the password has spent; capping it too would leave
  the owner nothing but to wait.
- **Ten a day:** a person mistypes a code once or twice; ten wrong in a
  day is someone else, and at ten a day, three in a million each, a
  guess takes ninety years, on average, where five a minute takes weeks.
- **Told once a day:** a mail for each refusal would be whoever has the
  password's to send; once a day says it, and the bell keeps it.
- **A new password clears the day:** the codes that failed were tried
  with the old one, which whoever tried them hasn't any more.
- **The breach check is the app's to turn on:** it asks an outside
  service each time a password is set, which an app may not want to
  depend on, though it's told five characters of a hash alone; Laravel's
  starter checks in production, and tug's leaves it to
  `CHECK_BREACHED_PASSWORDS`.
- **It lets a password through when the service doesn't answer:** a
  check that refused registering while the service was down would make
  the service part of the app's uptime.
- **As the form is sent, not as the field is left:** Precognition checks
  a field as it's left, and asking the service each time would tell it a
  prefix of every password tried on the way to the one kept.
- **No rules of composition:** mixed case, numbers and symbols, which
  Laravel's starter asks in production, NIST's guidance for passwords
  advises against; length, which tug's 8 to 200 asks, and the breaches
  are what it asks for.
- **In package auth, not a validate tag:** a tag's check runs with no
  context, and this one asks a service.
- **The service in the env, not its address in the environment:** the
  tests hand the app a Pwned Passwords of their own, as `env` takes what
  `main` makes, so the environment has one variable, true or false, and
  no address an app has no use for.
- **A minute ended in the table:** the tests can't wait a minute between
  five codes and the next, so they end the minute's counts in the
  throttles' table, every other throttle of the starter's being a minute
  long, and leave the day's.
- **The address the codes came from, in the notification:** as a new
  login's says its browser and address, so the owner can tell where
  whoever has the password is trying from.
- **Cleared before the password changes, since v1.5.1:** v1.5.0 cleared
  the day's count once a new password was kept, so a failure to clear it
  left the browser logged out with the rest, the old login's row gone
  and no new one; cleared first, a failure changes nothing.

## M68 · What an agent can see — done

An app's `AGENTS.md` says the tests are how a page is checked, and that
`tug dev` serves until it's stopped, so it answers nothing in a script.
But an agent that runs a command in the background, as Claude Code does,
can keep `tug dev` running, and look at the app with a browser of its
own, or with `curl`: how a page looks, and a flow through it. Under
`tug dev`, the app keeps what it would need in files the notes never
mention: each request's entry for Inertia's DevTools, in
`.tug/devtools`, with the page's component and the props it was sent,
and the auth starter's mail, in `.tug/mail`, the link that verifies an
email among it, in a message as a server takes it, quoted-printable, its
`=` as `=3D` and a long link broken over lines. A page behind
`usersOnly` and `verified` takes registering and that link. And none of
an app's commands runs in development: the app never reads `.env`, whose
`APP_KEY` every run of the binary needs, and `tug dev` runs it with no
arguments, as a server. M68 points the notes at the files, keeps a
mail's text as it reads, adds `tug run`, which runs one of the app's
commands as `tug dev` runs the app, and gives the auth starter a command
of development's alone, `account`, which makes a verified account to log
in as. Released as v1.6.0.

- **`tug run <command>`:** runs one of the app's commands, built into
  `.tug/app` as `tug gen` builds it, with the environment `tug dev`
  gives the app: `.env` read, `TUG_DEV=1`, `APP_URL`, unless it's set,
  at the port of `ADDR` or `PORT`, or 8080, and a deploy's HTTPS left
  out. The arguments after the command's name are its own, and its
  output and its exit status are the command's:
  `tug run migrate status`, `tug run jobs retry all`, and on SQLite
  `tug run backup <file>`. The app is given `tug run` as its name,
  `os.Args[0]`, so its `help` and its messages say
  `tug run migrate down`, not `.tug/app`'s. A mail a command sends is
  kept in the mailbox, as the server's is under `tug dev`. Without a
  command, it says what it's for, and that `tug dev` serves the app.
- **An argument under DevTools is a command's:** `Run` given an
  argument, with `Config.DevTools`, which `TUG_DEV` turns on, runs the
  command it names, or says the app has none of that name, where an app
  without commands serves whatever its arguments, and so would serve
  `tug run`'s. `tug dev` runs the app with no arguments.
- **`account`, the auth starter's, under `tug dev` alone:** `newApp`
  adds it with `Config.DevTools`, and `tug run account` makes a verified
  account to log in as, `test@example.com`, named Test User, unless it's
  given another address, or takes the account an address has already,
  and prints its password, made at each run: its email verified, the
  password new, which ends its other logins as a new password does, and
  two-factor logins off. The binary a deploy runs has no such command,
  and its `help` lists none.
- **A mail's text, as it reads:** the mailbox keeps a mail's plain text
  in its `.json` too, as `text`, beside who it's `to` and its `subject`,
  so a link in it is whole, as the app wrote it. The `.eml` is as it
  was, the message as a server takes it, which the mail's page reads.
- **The notes:** each starter's `AGENTS.md` says how to see the app
  running, in a few lines, as they're in an agent's context at every
  turn: `tug dev` in the background, at the address it prints, built
  again as a file changes, with the app's log in its output; and each
  request's entry, a file in `.tug/devtools` named by when it came, so
  the newest is last, whose `__meta` has its `url`, its `status` and the
  page's `component`, `propValues` the props the page was sent, and
  `route` the function that answered. The auth starter's add the mail,
  in `.tug/mail`, each a `.json` with its `text`, and `tug run account`,
  the account to log in as, by the login page, or by `curl` with a
  cookie jar, as not every agent has a browser. The tests are still how
  a change is checked.
- **Kept true:** `notesProblems` checks that each command the notes run
  by `tug run` is one the app's Go adds with `app.Command`, as it checks
  each `npm run` script is in `package.json`. A path in `.tug/`, which
  tug writes as the app runs, it passes over already, as it does every
  span that starts with a dot, and an entry's keys, as DevTools'
  protocol names them, `propValues` among them, it takes as the
  protocol's, not as names the app's Go declares.
- **Tests:** `Run` under DevTools, given an argument, with no commands,
  an error, and without DevTools serving, as before; `tug run` without a
  command an error that says what it's for, and the environment it gives
  the app, `.env`'s with `TUG_DEV` and `APP_URL`, without a deploy's
  HTTPS; in the full suite, in the auth app `tug new` made,
  `tug run help` listing `account`, and `tug run account` printing a
  password that logs in to the app as it serves, and in a plain app,
  `tug run` of a name saying it has no commands; the starter's
  `account`: `test@example.com` made verified, logging in with the
  password printed, a second run's password new and the first refused,
  two-factor logins off, an address given, an account registered and not
  verified, verified, and no such command outside development; the
  mailbox's `text`, a long link in it whole, which the `.eml` has
  quoted-printable; and each kind's notes naming `.tug/devtools`, and
  the auth starter's `.tug/mail` and `tug run account`, with
  `notesProblems` finding a `tug run` of a command the app hasn't.
- **Tried on an agent:** as v0.43.0's notes were, a headless Claude Code
  in an app `tug new -auth` made, asked to change a page behind the
  login and to see it running: what it trips on, the notes say before
  the release.
- **The guide:** CLI: `tug run`, `.tug`'s mail, and the notes `tug new`
  writes; Accounts: the `account` command, and the mailbox's `text`;
  Pages: DevTools' entries read as files; Migrations and Jobs: their
  commands in development, by `tug run`; the README; and the starters'
  READMEs.

Choices made on the way:

- **Files, as tug keeps them, and commands, as a person runs them:** an
  agent reads a file and runs a command, as `AGENTS.md` has it do
  already, so the notes say where tug keeps what it shows a person: not
  an MCP server or skills, which M48 weighed, nor a command of tug's
  that prints an entry, which is a file of JSON already. DevTools'
  endpoints answer the same entries over HTTP, for the browser's panel.
- **The tests still check a change:** seeing the app run is for what a
  test can't show, as how a page looks, and the notes keep saying that
  the tests are how a change is checked, as they have since v0.43.3.
- **The mail's text kept as it reads:** an agent that read the `.eml`
  would follow a link with its `=3D` and its broken lines in it; the
  text, as the app wrote it, has the link whole, and the `.eml` stays
  what a server takes, for the mail's page.
- **`tug run`, as the app never reads `.env`:** a deployed app takes its
  settings from its environment, as it has; tug reads `.env` for it in
  development, as `tug dev`, `tug gen` and `tug build` do, and now for
  its commands, which had no way to run in development but with `.env`'s
  variables set by hand, `APP_KEY` among them. With `TUG_DEV`, a command
  is in development as the server `tug dev` runs is, its mail kept in
  the mailbox, and `account` there; and built as `tug gen` builds the
  app, into `.tug/app`, which a `tug dev` that's serving goes on running
  from, as it does while `tug gen` writes its types.
- **A command, not a route that logs in:** a route that logged a browser
  in with no password, under `tug dev`, would be acting as a user, which
  Decisions leave to packages, and any page the developer opened could
  send their browser to it; a command is run by whoever has the
  checkout, and its account logs in as any does, by the login page and
  its password.
- **Under `tug dev` alone:** an account made with no mail is a way past
  verifying an email, which a deploy's people have no use for, and
  making a deploy's accounts by hand is account administration, which
  Decisions leave to packages; `newApp` adds `account` only with
  DevTools, as tug's own mailbox and DevTools are on only then, so
  `./blog account`, deployed, isn't a command.
- **A password made at each run, and printed:** Laravel's starter seeds
  `test@example.com` with the password `password`, which a development
  database copied to a server takes with it, a verified account anyone
  can log in to; a password made at each run, by `rand.Text`, is the
  developer's and their agent's alone, and a second run makes another,
  which ends the logins of the first, as a new password does.
- **`test@example.com`, Test User:** Laravel's starter's; example.com is
  for examples, and takes no mail, so what the app mails the account
  reaches no one.
- **Verified, with two-factor logins off, at every run, and its owner
  not told:** it's a way in, which a code from an authenticator the
  agent hasn't got would stop, and an address given is the developer's
  own account, verified as its link would have verified it; a new
  password's notification tells an owner that someone changed it, where
  this is the developer's own run, in development.
- **`help`, under DevTools, the commands alone:** `./blog help` says
  that without a command the binary serves, which `tug run` doesn't, as
  it says what it's for without one, so under DevTools, as `tug run`
  runs the app, `help` begins "The app's commands:".
- **The day's codes as they were:** a new password clears the day's
  wrong codes, as they were the old one's, but `account` turns
  two-factor logins off, so the count asks nothing until they're on
  again, and the command takes the database alone, as `backup` does, and
  no throttle.
- **Its first login told of:** logging in as the account from a browser
  it hasn't had tells it so, `new-login`, as any login does, which the
  mailbox keeps, to example.com; `account` itself tells nothing.
- **Whether a deploy has it, the suite's to check:** the starter's tests
  make the app as a deploy does, without DevTools, so the CLI's full
  suite checks it in an app `tug new` made: `tug run help` lists
  `account`, the binary's own `help` doesn't, and `tug run account`'s
  password logs in by a form, as the notes' `curl` does, to the
  dashboard, whose entry, in `.tug/devtools`, has the account's email in
  its `propValues`.
- **An entry kept as its response has gone out:** DevTools keeps an
  entry once the handler is done, a moment after the client has the
  answer, so the suite waits for the file; an agent that reads it by a
  command of its own, after `curl`'s, has it.
- **Tried on an agent, before the release:** a headless Claude Code, in
  an app `tug new -auth` made from the checkout, asked to show the
  unread notifications on the dashboard, and to make sure it works in
  the running app too, logged in, read its notes by `CLAUDE.md`, made
  the change and its test, ran the checks, then `tug dev` in the
  background, `tug run account`, logged in by the notes' `curl`, read
  the dashboard's entry in `.tug/devtools`, its `bell` among its
  `propValues`, and stopped `tug dev`: 43 turns, three minutes. It asked
  for the page object too, by `curl` with `X-Inertia`, as Inertia's
  client does, and saw the count its login had made, a `new-login` from
  a browser the account hadn't had. Nothing of tug's stopped it: its
  session's own rules kept it from a headless Chrome, to see the page
  drawn, so the notes stay as they were.

## M69 · Flash, kept and forgotten — done

A handler leaves flash data for the next page shown, and a request that
shows no page hands it on: a redirect does, through a chain of them, and
so does the 409 that reloads a browser for a new build. inertia-laravel,
tug's reference where the spec says nothing, changed four things of
flash data in its 3.8.0, on 23 November. One tug has had since M3: its
409 for a new build goes out before the handler runs, with the flash
kept for the page the reload fetches. Two it hasn't. `c.Location`, which
sends the browser to a URL with a full page load, shows no page either,
and drops what the request before flashed, where `c.Redirect` carries
it: a message that meets a `Location` on its way to a page is never
shown. And a handler can flash a key, but not take back one the request
before left, for a page that shouldn't show it. The fourth is of a rule
tug hasn't got, Laravel's redirect back for an action that returns
nothing, and tug stays without it. M69 has `c.Location` carry the flash,
as a redirect does, and adds `Forget`, which drops a key before the next
page shown gets it. Released as v1.7.0.

- **`c.Location` carries the flash:** it hands on what the request
  before flashed, with what its own handler has, the later of a key
  winning, as `c.Redirect` does, and `ClearHistory`'s and
  `PreserveFragment`'s marks with it, whichever way it answers: the 409
  with `X-Inertia-Location`, which Inertia's client follows by loading
  the URL whole, or a redirect, for a request that isn't the client's.
  The page that load fetches shows it, once, in its HTML's page object,
  as a first visit shows any flash.
- **`Forget`, a key taken back:** `c.ForgetFlash(keys...)` drops the
  keys from the flash data the next page shown gets, both what the
  request before left and what this one has flashed, and a declared key
  has `Forget(c)`, as it has `Set`: `Success.Forget(c)`. The page the
  request renders doesn't show them, nor does the page after its
  redirect or its `Location`; the other keys go on as they would have,
  shown once. A key flashed again after it's forgotten is shown, as the
  later of two flashes is, and a key that isn't there, or no key at all,
  changes nothing.
- **With the release:** tug's own modules at their latest, validator
  v10.30.6, golang.org/x/crypto v0.59.0 and golang.org/x/net v0.63.0,
  and what they bring, each on Go 1.26, so the go line stays; CI running
  govulncheck, v1.10.0, on each push, a job beside gorelease's, which
  fails for a known vulnerability in what tug calls; and the guide's
  index naming `tug run` among the CLI's commands, which M68 left out of
  that line, in each language's.
- **Tests:** a flash that meets a `Location` after a redirect, shown on
  the page after it, once, by Inertia's client's 409 and by a browser's
  redirect; a flash of the `Location`'s own handler beside it, the later
  of a key winning; `ClearHistory` reaching the page the same way; a
  `Location` with no session answering as before; in tugtest, `Follow`
  past a `Location` reading the flash it carried; a key the request
  before flashed, forgotten, not on the page the request renders, nor on
  the one after its redirect or its `Location`, with the other keys
  there, and none a request later; a key the handler flashed itself,
  forgotten; one flashed again after, shown; a declared key's `Forget`;
  a key that isn't there, and no key, changing nothing; a form's errors
  left as they were; with no session, a key of the handler's own
  forgotten all the same; and a partial reload whose handler forgets,
  leaving the flash for the visit it was left for.
- **The guide:** Forms, flash messages: a `Location` among what a flash
  goes on through, and forgetting a key; Pages, redirects and visits:
  the flash going along with a `Location`, and what answers a visit, a
  page, a redirect or a `Location`, where a handler that answers nothing
  leaves the client an empty dialog, and `c.RedirectBack()` goes back;
  Upgrading, v1.7.0's entry; and the index's `tug run`.

Choices made on the way:

- **Two of the four:** inertia-laravel 3.8.0 keeps flash data across the
  reload for a new build, across `Inertia::location()` and across the
  redirect back it makes of an empty response, and adds
  `Inertia::forgetFlashed()`. Its page had read the flash from the
  session before its middleware saw the build was another, so the first
  is a fix of its own: tug's middleware answers that 409 before the
  handler runs, and `keepFlashOnReload` has kept the flash for the
  reloaded page since M3, which a test holds. `Location` and forgetting
  are M69's.
- **A handler that answers nothing, as it was:** a Laravel controller's
  action may return nothing, and inertia-laravel has long turned that
  empty 200, for Inertia's client, into a redirect back, which 3.8.0 has
  carry the flash. A tug handler returns an error or nil, and one that
  returns nil having written nothing answers a 200 with no body, as
  net/http has it, which Inertia's client shows as an empty dialog. A
  redirect back in its place would change what such a handler answers,
  and fail an app's test that asks for its 200, which within v1 waits
  for v2; and `return c.RedirectBack()` says it in a line, and carries
  the flash already. The guide says what a visit needs for an answer.
- **Carried by `c.Location`, as `c.Redirect` carries:** the guide has
  flash data left for the next page shown, a request that shows none
  handing it on, and a `Location` shows none: the client follows it with
  a visit, a full one, as it follows a redirect with one of its own.
  Dropping it was the one way a message was lost on its way, so carrying
  it is a fix, with nothing an app calls changed. Package `inertia`'s
  `Location`, which knows no session, is as it was, as is a redirect a
  handler writes itself, by `http.Redirect`: the carrying is `Ctx`'s, as
  it has been since M4.
- **A site left, and come back to:** a `Location` to another site, as a
  payment's, leaves the flash in the session for the next page of the
  app the browser is shown, as what its own handler flashes before
  leaving has always waited there: a message for the page the payment
  comes back to, for as long as the session lasts.
- **No error without a session:** `c.Redirect` fails, with a 500, for a
  handler that flashes with no `Config.Session`, rather than lose the
  message, and has since before v1.0. `c.Location` never has, and an app
  that flashes and leaves that way answers as it did: there's no session
  to carry anything in, and a 500 where it had a 409 would be a break.
- **`Forget`, the reference's word:** the session's `Unflash` takes back
  what this request flashed, where the key may be the request before's,
  which `Forget` drops too, so it has a name of its own,
  inertia-laravel's: `ForgetFlash` on a `Ctx`, as `Flash` is, and
  `Forget` on a declared key, as `Set` is.
- **What's left ages as it would have:** forgetting flashes nothing
  again. The keys left are shown by the page the request renders and
  gone after it, or handed on by its redirect, as inertia-laravel's puts
  back what's left without flashing it, so it still lasts one page.
- **The keys named, and no more:** it takes the keys to drop, as
  `forgetFlashed` does, with no form that drops them all; and a form's
  errors, flashed beside the flash data, are no key of it: they go back
  to the form's page as they did.
- **A partial reload, as before:** a partial reload of a page neither
  shows nor takes the session's flash, and leaves the session as it
  came, whatever its handler forgets: the visit the flash was left for
  runs the handler too, and forgets it there.
- **Nothing of the starters':** none of their handlers flashes on the
  way to a `Location`, or has a key to take back, so `tug upgrade`
  brings an app nothing of M69, and tugtest's `Follow` follows a
  `Location` already, by a first visit, whose page has the flash.
- **govulncheck on each push, with Go's stable alone:** it reads Go's
  vulnerability database as it runs, so a push can fail for what was
  published since the one before, which is when to know of it: before a
  tag. It fails only for what tug's code reaches, where an update that
  fixes nothing tug calls waits for a release, as Upgrading's Versions
  has the dependencies move. An app takes its drivers' latest as
  `tug new` makes it, by `go mod tidy`, so they aren't tug's to check.
- **The request's own, out of its flash, and the request before's, by
  name:** a key the handler flashed itself is taken out of what it has
  flashed, at once, so a later flash of it is shown with no more to do;
  the request before's can't be taken out of the session, which a
  partial reload leaves as it came, so the request keeps the keys it
  has forgotten, and the page it renders, and what its redirect or its
  `Location` hands on, leave them out.
- **An emptied flash, out of the session:** a handler that flashes a
  key and forgets it has nothing for the next page, and its flash comes
  out of the session with it: an empty one would begin a session for a
  browser that has none, or have the next request write a cookie to say
  it's gone.
- **With no session, the handler's own:** a page shows what its own
  request flashed with no `Config.Session`, and forgetting takes that
  back all the same; there's no request before's to forget.
- **What the three brought:** locales v0.14.2, universal-translator
  v0.18.2, golang.org/x/sys v0.50.0 and golang.org/x/text v0.44.0, each
  its latest, which `bench/`'s `go.mod` names too, and tidying leaves
  `site/`'s as it was.
- **The index's translations, still current:** each language's index
  takes `tug run` in its line, a command's name in any language, and
  names the English it was made from by its new blob, so the site says
  none is behind.
- **Each test shown to fail:** with `c.Location`'s carrying taken out,
  the tests of it fail, tugtest's among them, and so do those of
  forgetting with the page's leaving out, the redirect's, or the
  emptied flash's.

## M70 · A plain app's database — done

An app `tug new` makes without `-auth` has no database: no table to keep
anything in, and none of what tug's packages keep in one. Package
`migrate` and package `queue` each take a store, which the auth
starter's layers, `sqlite/`, `postgres/` and `mysql/`, have, each a
table's SQL beside the accounts' own. A plain app that wants a table
made by a migration, or a job that outlives a restart, writes its store
first, or copies the auth starter's, or starts with `-auth` and takes
the accounts out. And `tug new -postgres` without `-auth` is refused:
"without -auth, the app has no database". M70 has `tug new -sqlite`,
`-postgres` and `-mysql` make the plain app with its database: the auth
starter's tables for what tug's packages keep, its migrations, jobs,
cache, sessions, throttles, broadcasts and presence, and its commands,
without its accounts. Released as v1.8.0.

- **`tug new -sqlite`, `-postgres` and `-mysql`, without `-auth`:** the
  plain app, in its frontend, with its database's layer but the
  accounts' files: SQLite in `app.db`, or wherever `DB_PATH` says, and
  Postgres or MySQL at `DB_URL`, with the `compose.yaml` that runs one in
  development, as `-auth` has them. `-sqlite` is new, and with `-auth` it
  says what `-auth` does already; `tug.json` keeps it, for `tug upgrade`.
- **The tables tug's packages keep things in:** the migrations table,
  and the `migrate` command, the migrations run as the app starts, as
  the auth starter's are; the jobs, run beside the server by
  `QUEUE_WORKERS`, with the `jobs` command; the cache, a `cache.Cache` on
  its table; the sessions, kept in theirs with `SESSION_STORE=database`;
  the throttles, for an `auth.Throttle` of the app's, as `tug.Limit`
  takes, counted on every instance; and the broadcasts and presence, a
  `broadcast.Hub` run beside the server, for `c.Events` and live props on
  every instance. Each table is pruned by a job, as the auth starter's
  are.
- **On SQLite, its backups:** the `backup` command, and the nightly
  `backup-db` job, keeping `BACKUP_KEEP`, onto the app's disk, which an
  app with a database on SQLite has, `storage.FromEnv`'s, `files/` or a
  bucket, as the auth starter has.
- **The same files:** each table's migration is the auth starter's, by
  its name and its SQL, which `migrations.sha256` holds; and the Go
  that's the same on every database, `jobs.go` and `migrations.go`, moves
  from `starter-auth/` to a layer both apps take, `database/`, with the
  tests of the stores, whose tests of the accounts are in them still,
  for an auth app alone.
- **The plain starter's own files, a database's where they differ:** its
  `main.go`, opening the database, but under `tug gen`, and wiring the
  stores and the commands; its `Dockerfile`, the database on the volume
  on SQLite, or `DB_URL`; its `.gitignore` and `.dockerignore`; and its
  `README.md` and `AGENTS.md`: the database, a migration made by
  `tug migrate new` and run by the app, and the commands by `tug run`,
  which `notesProblems` checks are the app's.
- **Tests:** `tug new`'s flags: `-sqlite`, `-postgres` and `-mysql`
  without `-auth` a plain app with its database, `-auth -sqlite` the
  same as `-auth`, two databases refused, and `tug.json`'s flags,
  `-sqlite` for a plain app's and none for an auth app's, as before;
  each kind's starter: the database's files and none of the accounts',
  its migrations the auth starter's, and its notes kept true; in the
  full suite, an app `tug new -sqlite` made, whose own tests pass,
  whose `migrate` command makes a new database, whose binary serves,
  and whose `tug run migrate status` lists its migrations, and one
  each made with `-postgres` and `-mysql` on the servers the suite
  has; and in the app, each store's promises on its table, the
  migrations of a new database, the `jobs` command, and on SQLite its
  backups.
- **The guide:** Getting started and the CLI, `tug new`'s flags;
  Migrations, Jobs, Cache, Forms' sessions and Broadcasting, the tables
  an app with a database has, where they named the auth starter's alone;
  Deployment, the database on the volume, and its backups; Upgrading,
  v1.8.0's entry; and the README.

Choices made on the way:

- **A flag, not the default:** `tug new` alone stays the app with no
  database, which a site of pages and forms has no need of, and which
  `tug upgrade` keeps as it was made: a database by default would come
  to every plain app at its next upgrade. Laravel's new app has SQLite
  unless told otherwise; tug's has it by `-sqlite`.
- **`-sqlite` of its own:** `-auth` takes SQLite unless told Postgres or
  MySQL, as accounts need a database; a plain app is told it wants one
  at all, by the one it wants, and SQLite needs no server.
- **Every store the auth starter keeps, not `migrate`'s and `queue`'s
  alone:** those two have nothing without a store, where the cache,
  throttles, sessions and broadcasts work in memory on one instance; but
  more than one instance is what a database is for, and with the tables,
  each of tug's packages works across them as soon as the app uses it.
  Each is written and tested already, and one the app never uses is a
  table it never writes. The narrower app, the migrations and the jobs
  alone, is the other way, with the rest added by hand.
- **The released migrations, unmoved:** a plain app's tables are the
  auth starter's, so a later change to one is one migration for both,
  and each layer stays one directory per database, the accounts' files
  left out of a plain app by a list, as `notInAuth` and `onlySSR` leave
  files out, since `migrations.sha256` keys each migration by its path.
- **Shared, not copied, and an auth app as it was, byte for byte:** the
  Go the two apps have alike is in one layer, `database/`, laid before
  the database's own, and so are the tests of the stores, each file by
  its own name, its tests of the accounts in it still, under
  `[[ if .Auth ]]`, with the imports only they use, placed so that an
  auth app's file renders as it did. Moving a store's tests to files of
  their own, as the plan had it, would have brought every auth app a
  change at its next upgrade, and conditions bring it none: `tug upgrade`
  brings an auth app nothing of M70. The plain starter's files take a
  database under `[[ if .Database ]]` the same way, so a plain app with
  none renders as it did. Every kind of app `tug new` made before, the 24
  of them, written before the change and after, is the same.
- **A disk for SQLite's backups:** the nightly copy is to leave the
  database's volume, for a bucket, or `files/` by default, so a plain
  app on SQLite has `storage.FromEnv`'s disk, where on Postgres and MySQL
  the backups are the server's own, as in the auth starter.
- **Nothing else of the auth starter's:** no mail, no `APP_URL`
  required, and no table of the app's own: its home page and form are as
  they were, the queue runs the jobs that prune the tables until the app
  pushes its own, and the hub carries nothing until it publishes. A
  first table is the app's, by `tug migrate new create_posts`, as
  Migrations has it.
- **One app more on each database in the suite:** React's, made with
  `-sqlite`, and on the servers `-postgres` and `-mysql`, as a frontend
  changes nothing of the database; the suite's time grows by those.
- **`database.go`, the plain app's own:** a `database`, the database and
  what tug's packages keep in it, `newApp`'s last argument, `data`, which
  `databaseFromEnv` makes in `main` and `newDatabase` in the tests, with
  `use`, the jobs that prune the tables and the commands, `keeper`,
  `SESSION_STORE`'s, `run`, the queue and the hub beside the server,
  `up`, and `inTx`, as the auth starter's `a.inTx`. The plain `main.go`
  gains a few lines for it, where the auth starter's wires the same
  inline, in an `app` its handlers are methods of: a plain app's
  handlers are functions, which take what they use as their closures.
- **`dbtx` twice:** the interface the tables write through, which
  `jobs.go` takes, is in the auth starter's `users.go`, and a plain app's
  is in its `database.go`, which an auth app leaves out, as moving it
  would have changed `users.go`.
- **The health check, the database's too:** as the auth starter's, a
  plain app's `/up` pings its database, and answers 503 when it doesn't
  answer, so a load balancer takes an instance that can't reach it out.
- **Its tests, by the starter's own:** `newTestApp` and `startApp` of the
  auth starter's shape, so the stores' tests are one file for both; the
  sessions table's by the home page's form, whose answer is the session's
  until the page has shown it; and a backup's copy checked by a value of
  the cache's, where the auth starter's registers a user.
- **The disk, the backups' alone:** `storage.FromEnv` of `files/` with no
  keys, as nothing links to a backup.
- **`tug.json` read from the files too:** with none, `tug upgrade` reads
  a plain app's database from its `db.go`, its driver, SQLite's
  `-sqlite`, as tug.json says it.
- **`-sqlite` with `-auth`:** said by `-auth` already, so it's taken, and
  `tug.json` keeps no flag for it, as before.
- **`.env.example`, not yet:** the plan had the plain starter's list the
  database's variables, and in v1.8.0 it lists none of them. Each has its
  default, which [Deployment](deployment.md#configuration) lists, and the
  `.env` `tug new` writes has `DB_URL` on Postgres or MySQL. A later
  release adds them.

## M71 · Sessions written on change — done

A session's cookie is written with every response that has a session,
which is what slides its expiry: `session.Config.Lifetime` says each
response starts it again. So a request sent with an older cookie,
answered after a newer one has come, writes the older back. v1.8.1 met
it as a race: a new password's login, undone by the security page's
reload of a live prop, which went with the cookie the change replaced
and was answered after the change. The transport now holds a page's
reloads while its own visit is in flight, but another tab of the
browser, which has no visit, can still do it, and so can any request
beside one that logs in or out: a page's scripts and styles among them,
as `/build/` answers under the session too, each with a `Set-Cookie`, as
the trace CI kept showed. M71 writes the cookie as the session changes,
and to slide its expiry at most once a minute, as a Keeper's rows are
written already; not at all for a response whose handler never looked
at the session, as a static file's; and has the auth starter leave a
session whose login has ended as it came, rather than empty it.
Released as v1.9.0.

- **Written as it changes:** a response writes the session's cookie when
  the request changed it, by `Set`, `Delete`, `Clear`, `SetLifetime` or
  `Rotate`, flashed something, or showed what the request before
  flashed; and otherwise, to move its expiry, once the cookie was
  written a minute ago or more, `refresh`, as a Keeper's row was, or
  half the session's lifetime ago, for one shorter than two minutes. The
  cookie says when it was written, in its payload's `w`, which a Keeper's
  row had alone. A session in use lasts; one left alone ends its lifetime
  after its last write, a minute at most before its last request.
- **Not by a response that never looked at it, nor read for it:** a
  handler that never asks for the session, by `session.From` or
  `c.Session()`, as a static file's, `/build/`'s, or a health check's,
  gets a response with no `Set-Cookie`, however long since the last. The
  session is read as a handler first asks for it, by `From`, once, so
  such a request reads neither the cookie nor a Keeper's row either.
- **With a Keeper, the cookie the same, and the row with it:** the
  cookie of the session's ID goes out by the same rule, where it went
  with every response, and the row with it each time, held a minute
  longer, so it still outlasts the cookie.
- **A login that has ended, left as it came, in the auth starter:**
  `a.user`, finding a session whose password has changed since its
  login, or whose login's row is gone, answers as a guest and passes the
  session, `Pass`, writing nothing, where `auth.Logout` emptied it, which,
  answered after a newer login of the browser's own, deleted that. And
  `usersOnly` keeps the page asked for, by `SetIntended`, for a guest
  with no login in the session alone. A stale login logs nobody in, by
  its password's fingerprint or its ended row, and goes as a login
  replaces it or its cookie expires.
- **`auth.Current`'s advice:** its documentation says a session that
  isn't current is answered as a guest, and passed, where it said to log
  it out, and so does the package's example.
- **Tests:** in package session, each way a session is kept, in its
  cookie and by a Keeper: a response whose handler never looks at the
  session writing no cookie, an hour on, and reading no row; one that
  changes nothing writing none within a minute of the last write, and
  one at the minute, its expiry moved; each change, a flash, a flash
  shown, a reflash, `Clear` and `Rotate` writing at once; a session of
  thirty seconds kept by requests twenty seconds apart; `Pass` as
  before; with a Keeper, the row with the cookie, outlasting it at each
  write; the session asked for by eight goroutines at once, read once;
  and two requests with one cookie, one that logs in and one that only
  reads, answered in that order, the second writing nothing and the
  login standing. A rotated key's sessions move to the new one at their
  write a minute on, and a session in a cookie to a Keeper; a session the
  Keeper has lost drops its cookie once it's a minute old. In tug, a
  route of the build's and a health check, under `Config.Session`,
  answering a cookie that doesn't open with no `Set-Cookie`, where a
  page drops it. In the auth starter, a login another browser's new
  password ended: its page, and the home page, answered as a guest's,
  with no `Set-Cookie`, logging in again, and starting at the dashboard,
  the page asked for not kept, where a guest's is; and the remember-me
  test reading the session's `Lifetime` after the next visit. In the
  browser suite, another tab's page, whose reload of the bell goes with
  the cookie a password change replaced and is answered after the
  change's own answer, both held for it, leaving the browser logged in,
  which v1.8.1's tug fails every time.
- **The guide:** Forms' sessions, When it's written, a section of its
  own, `Lifetime` and `SetLifetime`, a key's rotation, and a Keeper's row;
  Deployment, a CDN keeping `/build/`'s files, which go with no
  `Set-Cookie`, health checks writing none, and rotating `APP_KEY`;
  Accounts, a login that has ended answered as a guest; Upgrading,
  v1.9.0's entry; and the README.

Choices made on the way:

- **A minute, as the rows:** the cookie's expiry slides by a write at
  most a minute old, where it slid with each response, so a session left
  alone ends up to a minute before its lifetime after its last request,
  as a Keeper's sessions do already, whose rows are written so. A
  session in use doesn't end.
- **Within v1, a fix:** `session.Config.Lifetime` says each response
  starts a session's lifetime again, and from v1.9.0 a write does.
  Upgrading's Versions leave out behaviour the guide calls a bug, and
  this does: a response that writes back a session it didn't change,
  answered after a newer one, undoes it. The plan had an app's own tests
  unable to tell the two, as `tugtest`'s client keeps cookies as a
  browser does, and the Store's clock is its own; the auth starter's own
  `TestRememberMeKeepsTheLoginForAMonth` can, as it read the month from
  the cookie of the visit after the login. It reads the session's
  `Lifetime` now, by `tugtest`'s `Session`, and an app made with `-auth`
  before fails its own on v1.9.0 until `tug upgrade` brings it, which
  Upgrading's entry says. It's the only test of the starters' that does,
  run as an app made with v1.8.1 has them, on this tug.
- **Untouched is unwritten:** a handler that never asked for the
  session can't have changed it, and its response is the one most often
  beside a request that does, as a page's scripts are. Refreshing on any
  response a minute after the last would leave a window, at each minute,
  in which a stylesheet's answer puts back a cookie a login replaced.
- **Left as it came, not emptied:** a stale login emptied deletes the
  cookie, which is a newer login's when that's on its way. Left, it
  costs a lookup of the user and the login at each request, until a
  login replaces it or it expires, and logs nobody in. The browser's own
  logout empties it still, as `logout` does by `Clear`.
- **The page asked for, a guest's alone:** keeping it writes the
  session, which for a stale login is the write to leave out; after a
  login, a stale login's browser starts at the dashboard.
- **tug's, not the starter's alone:** the race is any app's whose
  session is in its cookie, or whose cookie is a Keeper's ID, so the
  session package decides when to write, and the starter only how a
  stale login is answered.
- **Read as it's asked for:** "never asked for" is a session `From`
  never loaded, by a `sync.Once`, which props resolving at once share,
  and `save` knows it by an `atomic.Bool`. So a page's scripts cost no
  decryption, and with a Keeper no row's read, where each was a query, a
  dozen as a page loads.
- **Half a short lifetime:** a session whose lifetime is under two
  minutes is written again at half of it, as a minute's wait would let
  it expire between two requests of a page in use.
- **The row with its cookie, each time:** a Keeper's row went unwritten
  for a minute while nothing changed, the cookie's expiry moving on, and
  a row's own sealed expiry, the cookie's at its write, read as expired
  once it passed, which a lifetime under a minute could reach already,
  and half a short lifetime did. As the cookie is written once a minute
  at most now, the row goes with it each time.
- **An empty session's cookie, dropped by the same rule:** a cookie that
  doesn't open, or whose row is gone, is dropped by a request that asks
  for the session once the cookie is a minute old, where the first one
  did: a row can be gone because a login beside the request gave the
  session a new ID, whose cookie dropping it then would delete.
- **The minute's own moment, left:** a request that asks for a session
  and changes nothing writes it at the minute, so can still put back a
  cookie a login beside it replaced, if it's sent before the login's
  answer and answered after. The requests that ask beside a login are a
  page's partial reloads, which pass it, and in the auth starter a login
  that has ended, passed too, so what's left is a full visit in another
  tab, at the minute.
- **A stale login's flash, shown again:** a session passed keeps its
  flash, so one that went stale between a flash and its page shows it on
  each page until a login replaces it, which is rare, and writing it
  away would be the write to leave out.

## M72 · Examples on pkg.go.dev — done

The guide's index sends a reader to pkg.go.dev for the detail of each
package, and pkg.go.dev, where a Go developer looks first, shows tug's
26 packages with their documentation and not one example: the
repository has no `Example` function. M72 adds them to each package an
app imports, runnable: the few lines of a way in, as an app writes
them, which `go test` runs and holds to what they print, so a release's
documentation shows code that works with it. Nothing an app calls
changes. Released as v1.9.1.

- **A package's ways in, an example each:**
  - `tug`: an app answering a route, served through `httptest`, the
    package's own; a typed page, by `tug.Page` and `Render`; `Bind` and
    `BindValid`, a form's input and its errors; `Flash` through a
    redirect, with sessions; a `Group` with middleware; `Limit`;
    `SignedURL` and `Signed`; `Paginate`; and `Events`.
  - `inertia`: a page on a plain `ServeMux`, its first visit's HTML and
    a visit's JSON, and a partial reload of its props, `Defer`,
    `Optional` and `Merge` among them.
  - `session`: a value set in one request and read in the next, and a
    flash, by the cookie the first answer sets.
  - `validate`: a struct's tags and the errors they make, in English and
    in another language, and `Rule`, a tag of the app's own.
  - `lang`: a catalog from files, `T` with a placeholder, `Choice` by a
    count, `Number` and `Decimal` in four languages, one with no file,
    so English, and `Dir`.
  - `crypt`: a value sealed for its owner, opened, and not opened for
    another.
  - `storage`: a file on the local disk, put, listed, opened and moved,
    and a signed link to it, which its route lets through, where the
    bare path is refused; and `FromEnv`'s disk, an S3's or the local's.
  - `vite`: the tags a build's manifest gives an entry.
  - `middleware`: the headers `Headers` adds, `CSP`'s policy,
    `TrustProxies`' client address, and `CORS`' answer to a preflight.
  - `auth`: a password hashed and checked, a `Throttle`'s tries, an
    ability's yes and no, an access token and its hash, and a login in a
    session.
  - `mail`: a message `Log` writes out, and `SMTP`'s; and
    `mailtest.Outbox`'s `Sent`, and its `Next` in a test.
  - `queue`: a kind handled, pushed and drained, on `queuetest.Memory`,
    and the next runs of an `Every` and a `Cron`; and in `queuetest`, a
    unique kind's push of a value that waits doing nothing.
  - `cache`: `Remember` working a value out once, and a lock held and let
    go.
  - `broadcast`: an event published to a subscriber, and who's on a
    channel.
  - `migrate`: migrations loaded from files, by their names, split at
    their `-- down` line.
  - `passkeytest`: a passkey added and logged in with, by an
    `auth.Passkeys` and the authenticator, in one session; and
    `sessiontest`'s `Memory`, a session kept on the server.
  - `ssr` and `letsencrypt`: an app rendering its first visits by Node,
    and one serving HTTPS by Let's Encrypt's certificates.
- **Run, and held to their output:** each has an `// Output:` comment,
  which `go test` checks, but those that need what a test can't reach:
  S3, SMTP, Let's Encrypt, `ssr`'s Node, and the helpers of tests that
  take a `*testing.T`, `tugtest.New`, `mailtest`'s `Next`, and each
  `TestStore`, `sessiontest`'s, `cachetest`'s, `throttletest`'s,
  `migratetest`'s, `queuetest`'s and `broadcasttest`'s, whose examples
  are a test's body, compiled and not run: 43 examples run, of 56.
- **As an app writes them:** in each package's `example_test.go`, an
  external test package, `package tug_test`, so an example has the
  import path and the exported API alone, as an app does, and
  pkg.go.dev shows it beside what it's named for, `ExampleCtx_Bind`
  beside `Ctx.Bind`, which `go vet` checks is there.
- **Nothing that changes from run to run:** an example prints a status,
  a body, a header or a value's shape, and never a time, a nonce, a
  random ID or what's made from one, so `go test` holds it every time.
- **Each package held to one:** `TestEachPackageHasAnExample`, in
  package tug, walks the module for its packages outside `internal/`,
  `cmd/` and `examples/`, and fails for one without an `example_test.go`
  of the external test package with an example in it, as
  `migrations.sha256` holds the released migrations, so a package added
  later has one too.
- **Tests:** the examples themselves, run twice over, and the test that
  each package has one, which fails with a package's examples taken out.
- **The guide:** its index, that pkg.go.dev has each package's
  documentation and examples that run; CLAUDE.md's conventions, where a
  package's examples are and that they run; and the README, a line.

Choices made on the way:

- **A patch, v1.9.1:** no API, behaviour or starter changes, which
  gorelease says too, and pkg.go.dev shows a release's own examples, so
  they show once one has them. The next minor would leave them unseen
  until it comes.
- **Run where they can be:** an example that runs is one `go test`
  checks, and one compiled alone can drift from what it says, so only
  what needs the network, Node or a `*testing.T` is compiled alone.
- **A package's ways in, not every name:** the guide tells the whole
  story, and an example the few lines of one thing. An example of every
  exported name would be hundreds, most of them a call and a print.
- **External test packages:** an example inside its package could use
  what an app can't, and pkg.go.dev would show it so.
- **A test helper by a test's body:** `testing.T` has nothing an example
  can make one with, so an example of `tugtest.New(t, app)` has a `var t
  *testing.T`, named for the test it would be in, and is compiled, which
  an example with no output only is, so its `t` is never nil in a run.
- **Not `examples/`, `cmd/tug` or `internal/`:** `examples/` are apps,
  which the guide leads through; `cmd/tug` is a command, whose page is
  its doc comment, and [the CLI](cli.md) its guide; `internal/` isn't on
  pkg.go.dev.
- **`passkeytest`'s run:** the plan had its authenticator take a
  `*testing.T`, and it takes the site's origin alone, so its example
  adds a passkey and logs in with it, where it would have been compiled.
- **The pages' registry, the tests':** a package's examples and its own
  tests are one test binary, so an example's page can't be a component a
  test declares with other props, which `tug.Page` panics for:
  `Articles/Show`, where package tug's tests have `Posts/Show`.
- **A language by its file:** a catalog answers in English for a
  language it has no file of, so `Number`'s example loads empty files
  for the languages it writes in, and names one it hasn't, which is
  English.
- **`Log`'s mail, whole:** what it writes has no date or ID, so its
  example prints it all, where the plan had a few of its lines.
- **The walk, not `go list`:** the guard reads the module's directories,
  leaving out a module of its own, as `bench/` and `site/` are, and wants
  26 packages found at least, so a walk that missed some fails too; `go
  list` would need the go command as the test runs.

## M73 · An app's own data — done

Since v1.8.0, `tug new -sqlite`, `-postgres` and `-mysql` make a plain
app with a database, and the guide says how it makes a table of its own,
by a migration, and stops there: no page says how the app reads and
writes that table, as the starters do their own, in a transaction with
the jobs and events about it, or tests it, on each database. M73 is that
page, Databases, with Getting started's four translations brought
current, a paragraph behind since v1.8.0. Nothing of tug's code or the
starters changes, so there's no release: the guide is published from
main, as the website is.

- **A page, Databases:** `docs/databases.md`, after Accounts and before
  Migrations, which follows it in the index:
  - **The database:** what `tug new` makes with one, SQLite's file at
    `DB_PATH`, or a server's at `DB_URL`, with the `compose.yaml` that
    runs it in development; `db.go`'s `openDB`; and what holds it, the
    plain app's `database`, in `database.go`, or the auth starter's
    `app`.
  - **A table of the app's own:** a migration, by `tug migrate new
    create_posts`, which the app runs as it starts
    ([Migrations](migrations.md)).
  - **Its queries, as the starters write theirs:** a type for the table,
    `posts`, over `dbtx`, the database or a transaction, with a method a
    query, its context first; a row that isn't there the app's own
    error, which a handler answers with a 404; `in(tx)`, the same
    queries in a transaction; times as the starters keep them, in Unix
    milliseconds, alike on the three databases; and the handlers given
    the table by `newApp`, as their closures in a plain app, where the
    auth starter's are methods of its `app`.
  - **A list in pages:** `tug.Paginate` over the table's count and a page
    of it.
  - **A write with its jobs and events:** `inTx`, the app's own
    transaction, a job pushed by `Kind.In(data.jobs.in(tx))` and an event
    published by `data.hub.In(data.broadcasts.in(tx))`, kept with what it
    wrote or not at all, and the queue woken once it commits; and no slow
    work inside it.
  - **Its tests:** `testDB`, a database of the test's own, a new file on
    SQLite, and on a server one made on `DB_URL`'s or compose's and
    dropped after; `newTestApp`; `execSQL`, for a test to change a table
    behind the app's back; and `DB_URL=... go test ./...`.
  - **On each database:** what the app's SQL writes differently: a
    placeholder, `?` or `$1`; a new row's ID, by `RETURNING` or
    `LastInsertId`; an upsert, `ON CONFLICT` or `ON DUPLICATE KEY
    UPDATE`; a unique index's error, which `taken` reads; and SQLite's
    one writer, whose transactions take the lock as they begin.
  - **What's not here:** an ORM, which the Decisions leave out of the
    core, though an app can take one, or sqlc, or sqlx, over the same
    `*sql.DB`.
- **The index, in every language:** the page among the parts, Migrations
  and those after it a number on, and each translated index the same, in
  its words, linking to the English page, as they do each part but
  Getting started.
- **Getting started's translations, current:** the paragraph of `tug new
  -sqlite`, which v1.8.0 added, in Spanish, Japanese, Vietnamese and
  Chinese, each translation's comment at the English it's made from.
- **The page's code, held to an app:** each block of the page that's a
  file, by the name its first line gives, written into an app `tug new
  -sqlite` makes, whose tests, the page's own among them, pass: a test of
  the CLI's, as `growsAMigration` adds a table to the auth app.
- **Tests:** that one, `holdsTheDatabasesPage`, which writes the page's
  migration, `posts.go`, `posts_db.go`, `posts_pages.go` and
  `posts_test.go` into the plain app on SQLite, and `addPosts(app,
  data)` into its `newApp`, and runs its vet and tests; one that the page
  has those five files, its migration one `migrate.Load` reads, with a
  down part, which runs with `-short`; and the site's check: each link
  and heading of the page's, the index's parts in order in every
  language, and the translations current.

Choices made on the way:

- **A page of its own, before Migrations:** Migrations is how the tables
  are made and changed; this page is the data in them, which the app
  reads and writes at each request, so it comes first. Accounts keeps
  the auth starter's own tables.
- **The starters' way, not a library's:** the page writes queries as the
  starters write theirs, `database/sql` and the app's own SQL, as the
  Decisions keep an ORM out of the core, and says an app may take one.
- **SQLite's SQL, and what the servers write differently:** a plain app
  is made with one database, so the page shows SQLite's, the default,
  and says beside it what Postgres and MySQL write otherwise, rather
  than each query three times.
- **The page's code run, not only shown:** a page of queries whose code
  doesn't build, or whose SQL fails, teaches the wrong thing, and a test
  that writes its files as the page names them keeps the two together.
- **No release:** the guide is published from main, so the page is on
  the website once it's pushed, and tug's code and the starters stay as
  they are.
- **A table in two files, as the starters' are:** `posts.go`, what's the
  same on any database, and `posts_db.go`, its SQL, with SQLite's
  `taken` there, which Postgres's and MySQL's `db.go` have already; and
  the pages in a third, `posts_pages.go`, so each block of the page is a
  file a reader takes whole.
- **In `growsAMigration`'s place, for the plain app:** the page's table
  is `posts`, as `growsAMigration`'s is, so the two can't both be the
  app's; the page's is a migration of the app's own, newer than the
  starter's, and the app's tests run with it, which is what
  `growsAMigration` checked, and the auth app keeps it.
- **A slug that's taken, by its index:** the form's error comes from
  the unique index's, `taken`, rather than a look first, which two posts
  sent at once could both pass.
- **The servers' SQL from the starters':** Postgres's and MySQL's
  differences on the page are what their layers write, which CI runs; the
  page's own run is on SQLite, as no server's image was on the machine
  it was written on, and a download of one wants the owner's yes.
- **Getting started names the page:** its paragraph of `-sqlite` says
  Databases has how the app reads and writes its table, and the four
  translations, made current, say it too; their indexes list the page
  among the parts, in their words.

## M74 · Accessibility, checked — done

The auth starter's pages are every app's that `tug new -auth` makes, in
three frontends, and nothing checks that a person who can't see the
screen, or uses no mouse, can use them: the browser suite drives them by
their roles and labels, which keeps the forms named, and no more. M74
has the suite check every page, in each frontend, against WCAG 2.2's A
and AA rules, by axe-core, the checker browsers' own tools run, and
fixes what it finds, in all three alike. Nothing of tug's own API
changes; the fixes are the starters', which `tug upgrade` brings an app.
Released as v1.9.2.

- **Every page, checked:** the welcome page, logging in, registering,
  with a password and with a passkey, a forgotten password and its
  reset, the page that asks to verify the email, the second factor's,
  confirming the password, the dashboard, the notifications, each
  settings page, profile, security, appearance and tokens, and the
  error page, a 404's.
- **In light and in dark:** each page twice, the browser's color scheme
  emulated, as the starters follow it until the appearance page picks
  one, since a contrast that passes on white can fail on the dark
  background.
- **And as they change:** a form with its errors, as a wrong password
  and a registration that doesn't validate show them; a dialog open,
  adding a passkey and deleting the account; the user menu open; and a
  toast shown, as a change says it's saved.
- **By axe-core, in the suite alone:** `@axe-core/playwright`, a
  development dependency of `cmd/tug/e2e`, which no app has, run on the
  page as it is, with WCAG 2.2's A and AA tags, `wcag2a`, `wcag2aa`,
  `wcag21a`, `wcag21aa`, `wcag22aa`; a check fails on any violation,
  saying the rule, what it's about, and the elements, as axe has them,
  for the starter's markup to be fixed.
- **Fixed in the starters, all three alike:** what the checks found,
  three things: the user's menu, named "Your account" where it shows the
  user's name, which WCAG's label in name refuses, in all three, now
  named by the name it shows and "Your account" after it, for a screen
  reader, its avatar hidden from one; the theme's muted text, 4.34:1 on
  a muted background, and its red, 4.36:1 as an error's text on its own
  tint, both in light, now a shade darker, `oklch(0.53 0 0)` and
  Tailwind's red-700, once for the three in `app.css`; and Radix's and
  Reka's menu, modal, which hid the page from a screen reader with its
  links still focusable, now not modal, as bits-ui's isn't.
- **Tests:** `accessibility.spec.ts`, each page and state above in
  light and dark, in every frontend: thirty tests, of 162 checks, 27 a
  frontend and a scheme, of which v1.9.1's starters failed 24, all but
  the guest pages'.
- **The guide:** Accounts, that the starter's pages are checked, what
  for, and what's left to try by hand; the starter's `AGENTS.md`, a rule:
  the pages keep WCAG 2.2's A and AA, a control named by its text, text
  at 4.5:1, and Lighthouse's audit checks a page; and Upgrading, v1.9.2's
  entry, which says what `tug upgrade` brings.

Choices made on the way:

- **WCAG 2.2, A and AA:** the laws that require accessibility point at
  WCAG 2.1's AA, as EN 301 549, the European Accessibility Act's, and
  the ADA's rule for public bodies do, and 2.2's AA is that and a few
  criteria more, which a page made now should keep; what axe checks of
  them is the suite's. AAA, and axe's best practices that no criterion
  requires, stay out, as a page can't keep all of AAA.
- **axe-core, not a check of tug's own:** it's the engine Chrome's
  Lighthouse and the browsers' own tools run, kept by Deque, MPL-2.0
  licensed, and its rules are what auditors check against. It's the
  suite's, which runs on a developer's machine and in CI, so it's no
  dependency of tug's or an app's: the convention that tug stays on the
  standard library is about what a binary carries. Installing it is a
  download, which the build asks before.
- **A rule turned off for an element, never for a page:** where a
  library's markup can't be made to pass, Radix's or bits-ui's, the
  check leaves that element out, by a selector, with why beside it, and
  every other rule still runs on it.
- **The auth starter's pages alone:** the suite makes no plain app, and
  the plain starter's one page, its home page and form, is the welcome
  page's kind, by the same components; three more apps for it would
  double the suite's time.
- **A patch, v1.9.2:** a page a screen reader can't use is a bug in the
  starter, as the guide would call it, so its fix is a patch's, and
  `tug upgrade` merges it into an app's own changes.
- **Not automated alone:** axe finds about half of what fails WCAG, by
  its own reckoning; what it can't, as whether a page reads in order
  with a screen reader, is the starters' to keep by hand, and the guide
  says so rather than claim a page is accessible.
- **Settled before it's checked:** the first run's lowest contrasts,
  1.1:1 to 3.9:1, were dialogs, menus and toasts fading in, and a badge
  changing its colours, as axe reads a color as it is; the check waits
  for the page's animations to end first, but one that never does, as a
  spinner's.
- **No rule turned off:** the plan left room to leave a library's
  element out of a rule; none needed it, as the modal menu was the
  starter's choice, which `modal={false}` unmade.
- **A registration's errors, the server's:** an empty form is the
  browser's to refuse, its fields being required, so the check sends a
  password too short, which only the server holds to a length.
- **A rule in `AGENTS.md`, not the spec:** an app has no copy of tug's
  browser suite, so its notes say what its pages keep, and how a page is
  checked in the browser, where the plan had them add a page to the
  spec.

## M75 · Routing, in four languages — done

The website is in English, Spanish, Japanese, Vietnamese and Simplified
Chinese, and in the four, the guide is its index and Getting started:
the next page a reader opens, Routing and handlers, is the English, and
every page after it. M75 translates Routing and handlers into the four,
the guide's second part, as Getting started was: the page whole, its
words in the language and its code as it is. Nothing of tug's code or
the starters changes, so there's no release: the guide is published
from main.

- **The page, in each language:** `docs/es/routing.md`,
  `docs/ja/routing.md`, `docs/vi/routing.md` and `docs/zh-CN/routing.md`,
  each starting with the comment that says which English it was made
  from, `<!-- translated from docs/routing.md at aeb025b11239 -->`: its
  prose, its headings, and the comments in its code in the language,
  twenty headings and twenty-four blocks of code each, as the English
  has; its code, names, paths, commands and output as they are, and what
  tug says, "this link has expired" and "request failed", in English, in
  quotes, as Getting started's "title is required" is.
- **Each language's words, as its pages have them:** the terms the
  index and Getting started already use, a handler, a route, middleware
  and the rest, the same in the new page, so a reader meets one word for
  one thing; and a word each for what they hadn't needed, a limit, a
  throttle, a graceful shutdown, server-sent events, live props, a load
  balancer, a trailing slash, for the pages after it to keep. Spanish
  keeps "path" for a URL's, as a "ruta" is a route; Japanese says what's
  flushed is sent to the client at once, as フラッシュ is the flash;
  Vietnamese keeps HTTP's a "method" and calls Go's a "phương thức"; and
  Chinese calls slog's handler 处理器, apart from 处理函数, a route's.
- **Links, where they lead on GitHub:** a link to a page that isn't
  translated goes to the English, `../pages.md#...`, by its English
  heading; one to Getting started, to the language's own; the page's
  links to its own headings, by their translated anchors, as `#errores`
  and `#エラー`; the example's file, `../../examples/api/main.go`; and the
  index's and Getting started's links to Routing, in each language, to
  the new page, `routing.md`, where they went to the English.
- **The site, and the English's links into a translation:** it shows
  each translation in its language's place, its menu of languages has
  the four, its search finds their sections, and a page whose English
  has moved on says it may be out of date, as the site does already; and
  an English page shown in a language, whose links lead to that
  language's pages, links to a heading of one the language has
  translated at the English page, whose heading it names, as the
  translation's headings have IDs in its own words: the eighteen links
  of Accounts, Deployment, Pages and the rest into Routing's headings,
  and Databases' into Getting started's, in each language
  (`showEnglish`, which makes such a page again for the language).
- **Tests:** the site's check, each link and heading of the four, their
  links to what isn't translated, and every translation current, with no
  problem and no note; one that, in a language that has translated a
  page, an English page's link to one of its headings goes to the
  English, and elsewhere stays in the language; and each page compared
  with the English, section by section, by a script: its headings, its
  code line by line but for the comments, and each section's inline
  code, links, paragraphs, list items and table rows, which found
  nothing left out; and sections of each read against the English, the
  client's address, the route that answered, events, binding and errors,
  which found nothing wrong.

Choices made on the way:

- **Routing first:** the part a reader comes to after Getting started,
  where an app's handlers begin; the parts after it follow, a page a
  milestone, as the owner picks them.
- **The page whole:** a translation that leaves part of the English out
  sends its reader to the English for it anyway; a page translated whole
  is one they read, and the site says when its English has changed.
- **Code as it is, its comments translated:** as Getting started's
  translations have it: a comment is prose, and the code, its names and
  its output are what the reader types and sees.
- **Headings translated, their anchors with them:** the page's own
  links follow its translated headings; the English pages' links into
  Routing go on to the English.
- **No release:** the guide is published from main, so the pages are on
  the website once pushed.
- **The English's links to the English, which the site hadn't done:**
  the plan had the English pages' links into Routing go on to the
  English, but the site sent each to the page in the language it's shown
  in, the translation once there's one, where `#commands` isn't a
  heading, and Databases' link into Getting started had landed so since
  M73. A link to a heading now goes to the English, and one to the page
  alone still to the translation. Sending it to the translation's
  heading, by its place among the headings, would keep the reader in
  their language, but goes wrong once the English gains or loses a
  heading, which the site lets a translation be behind on.
- **The title, the English's:** each page's title says Routing, as the
  English's does, and the index's part keeps its name, Routing and
  handlers, in each language; the Spanish is Enrutamiento, as Rutas is
  the page's section on routes.

## M76 · Pages, in four languages — done

The website is in English, Spanish, Japanese, Vietnamese and Simplified
Chinese, and in the four, the guide is its index, Getting started and
Routing and handlers: the next page a reader opens, Pages, is the
English, and every page after it. M76 translates Pages into the four,
the guide's third part, as Routing was: the page whole, its words in the
language and its code as it is. Nothing of tug's code or the starters
changes, so there's no release: the guide is published from main.

- **The page, in each language:** `docs/es/pages.md`, `docs/ja/pages.md`,
  `docs/vi/pages.md` and `docs/zh-CN/pages.md`, each starting with the
  comment that says which English it was made from, `<!-- translated
  from docs/pages.md at 6ae0901e9d41 -->`: its prose, its headings, and
  the comments in its code in the language, thirteen lines of them;
  twenty-three headings and twenty-nine blocks of code each, as the
  English has, its code, names, paths, commands and output as they are,
  and what tug or an app says in English, in quotes, "Internal Server
  Error", and a pager's "Previous" and "Next", which are Laravel's keys'
  values, as Routing's translations have it.
- **Each language's words, as its pages have them:** the terms the
  index, Getting started and Routing use, a page, a prop, a handler, the
  root template, live props and the rest, the same in the new page, so a
  reader meets one word for one thing; and a word each for what they
  hadn't needed, a merged prop, a once prop, a partial reload, a full
  visit, scrolling, history encryption, for the pages after it to keep.
  Each language left `Props`, `Vite` and `DevTools` as headings in
  English, so their anchors are the English's, and `head` as the
  element's name, Spanish because a `cabecera` is an HTTP header
  already; Vietnamese keeps a cursor a `cursor`, as a `con trỏ` is a
  pointer in its Routing; and where the English says both paginator and
  pager, Japanese, Vietnamese and Chinese have a word for each, the
  thing that pages and the links a page draws, while Spanish has one for
  the two.
- **Its links, where they lead on GitHub:** a link to a page that isn't
  translated goes to the English, `../forms.md#...`, by its English
  heading; its three to Routing, to the language's own, `routing.md`,
  events and while debugging by their headings as the translation has
  them; the page's links to its own headings, by their translated
  anchors; and the example's file, `../../examples/inertia/main.go`.
- **The links into it, in each language:** the index's, Getting
  started's and Routing's eleven links to Pages, which went to the
  English, `../pages.md`, now to the new page, `pages.md`, and Routing's
  four to a heading of it, live props, a page a `QUERY` renders,
  downloads and events, and DevTools, to the same heading of the
  translation, `pages.md#ライブ-props` and the rest, by the heading in its
  place among the page's, which a translation keeps. The English pages'
  twenty-six links to Pages' headings, shown in a language, go on to the
  English, as M75 had the site do, so the site needed no change.
- **Tests:** the site's check, each link and heading of the four, their
  links to what isn't translated and to the English of what is, and
  every translation current, with no problem and no note; and each page
  compared with the English, section by section, by a script: its
  headings, its code line by line but for the comments, and each
  section's inline code, links, paragraphs, list items and table rows,
  which found nothing left out; and sections of each read against the
  English, among them the shared props, a page's head, the nonce a
  script is run by, and live props' cookie, which found nothing wrong.

Choices made on the way:

- **Pages next:** the part a reader comes to after Routing, where the
  handlers' pages begin; the parts after it follow, a page a milestone,
  as the owner picks them.
- **As Routing was:** the page whole, its code as it is and its comments
  in the language, its headings translated with their anchors; a
  language an agent, each with the same brief, and the same checks after,
  as M75's found nothing left out that way.
- **A translation links to a translation:** once Pages is translated, a
  link of Routing's or Getting started's to the English Pages is one the
  site's check refuses, so each goes to the language's own page, at the
  same section, by its heading as that page has it. The anchors are
  worked out from the heading's place among the page's, which a
  translation keeps, so they needn't be read off the page by hand; the
  four translators each named the same ones.
- **The English left as it is:** three of its prose lines run past the
  file's own width, 120, 80 and 77 columns, from an edit that didn't
  rewrap. Rewrapping them changes nothing a reader sees but changes the
  page's blob, which every translation names, so all four would say they
  may be out of date until their comments were bumped with it; it waits
  for a change to the page's words.
- **No release:** the guide is published from main, so the pages are on
  the website once pushed.

## M77 · The benchmarks, again — done

`bench/results.json` was measured on 5 October 2026, on tug
v0.39.0-10-ge286336 with Go 1.26.1, and the README's two tables,
Benchmarks' four, and the website's home page say what it holds. tug is
v1.9.2 now, on Go 1.27.4, and what a request does has changed since:
v1.9.0 stopped writing the session's cookie with every response, which
the bench app, an app `tug new` makes, does on every visit, and v0.40.0
to v1.9.2 added TLS, server-side sessions, a page's own language and
words, live props, compressed assets, the DevTools hooks and the rest,
each of them work the app now carries. So the numbers on the front page
are a measurement of code that isn't there. M77 measures tug again and
writes what it finds, nothing else: no code of tug's changes, and
there's no release.

- **Measured again, all three**, on 1 December 2026, on the machine
  October's run used, an Apple M1 Max of 10 cores, with the same Go,
  1.26.1, so what moved is tug's and the machine's, not the toolchain's:
  `go run . go`, `http` and `footprint`, at October's settings.
- **What tug does per request didn't move:** routing a request 233.05 ns
  in October and 233.5 ns now, where ServeMux takes 157.8 and 160.55, so
  what the App adds is 75 ns and then 73; rendering a page 7359 ns and
  7332; a first visit 10308.5 ns and 9984.5. It allocates a little more
  on the App's path, 38 allocations a visit and now 43, 52 a first visit
  and now 57, some 420 bytes, which is what the milestones since put in
  a request: the place for the route that answered, M29's, and the
  request's language and direction, M45's and M50's.
- **Lighter at rest:** it starts in 14 ms where it took 15, holds 5.9 MB
  started where it held 6.4, and 18.7 MB under load and after, where it
  held 19.9 and 19.3; its binary is 9.7 MB where it was 9.6.
- **Fewer requests a second over HTTP, and not for anything tug does:**
  47,137 visits a second where October measured 60,061, and 44,114 first
  visits where it measured 56,146, their p99 5.54 ms and 6.43 where it
  was 4.38 and 5.09. It isn't one noisy round: the load ran twice, ten
  minutes apart, three rounds each, and the two runs' medians are 48,304
  and 47,137 visits, 46,238 and 44,114 first visits, every round of the
  six between 44,086 and 49,923. What it isn't is tug's own work, which
  the `go` benchmarks measure in one process and which is unchanged.
  What else changed on the machine, whose macOS went from 27.0.1 to
  27.2.1 between the runs, this milestone doesn't say: it measures tug,
  and tug's request path is where it would have shown.
- **What the numbers are of:** the tug of the commit it's run on, said
  by `versions.sh` as the setup lines have it, v1.9.2-5-gf393075 where
  October's said v0.39.0-10-ge286336, and the Go that builds it, so a
  reader knows which tug answered that many requests.
- **Written where they're published:** `results.json`, then
  `writeDocs`, which puts each between the `<!-- bench:... -->` comments
  it belongs to: four tables and three notes of what they were measured
  on in `docs/benchmarks.md`, and two tables and one note in the README;
  and the home page's How fast, in each of the site's five languages,
  from the same file.
- **What's said about them, as true as the numbers:** Benchmarks' prose
  of what each measures holds as it was, a visit's cookies among it,
  which v1.9.0 only made truer, and its Reading it gains the bullet this
  run earned: a table is of one machine on one day, which its setup line
  names, and a number is read against that line rather than against an
  older table.
- **Tests:** `bench/`'s own, `go test ./...` there, which check that
  ServeMux and tug answer alike and that the load's reader reads an
  answer as the servers write it; `go run . check`, the app's page,
  props and all, before any load, which answered both requests with it;
  and the site's check and tests, the home page's numbers in each
  language among them.

Choices made on the way:

- **Measure, don't tune:** the milestone writes down what tug does
  today. The numbers are published as measured, the slower ones too, and
  nothing of tug's was changed to make them better.
- **The same setup as October's:** 64 connections, 10 s of warmup, 3
  rounds of 10 s, 10 runs of each Go benchmark, 5 cold starts, and the
  same Go, so the two runs can be read against each other; a machine of
  its own is the one thing that can't be held equal, and the setup lines
  say which it was.
- **The load measured twice before it was believed:** a fifth fewer
  requests a second is the kind of number to check, so it ran again
  rather than go out on three rounds. Both runs agree, and the roadmap
  has them both.
- **The second run's numbers, not the kinder first:** the two runs are
  of one setup, so the tables hold the one the file ended with rather
  than the better of the two, and this entry says what the other
  measured.
- **Not chased past tug's own request path:** the `go` benchmarks say
  what tug costs a request, and they didn't move, so there's nothing in
  tug to find. Why the same binary answers fewer requests a second on
  this machine than it did in October is the machine's question, and
  would want the same tug measured on both its OS versions, which this
  one can't be put back to.
- **tug alone:** no other framework, and what tug adds measured over
  ServeMux, Go's own, as the Decisions and `bench/`'s notes have it.
- **No release:** nothing of tug's code changes, and the website is
  published from main, so the numbers are up once pushed.

## M78 · A request's cost, watched — done

M77 measured tug again and found its request path unchanged, which is
the only reason the fifth fewer requests a second it also found could be
said not to be tug's. Nothing but that run says so: CI's bench job runs
`go vet` and the tests, which check that ServeMux and tug answer alike,
and never runs a benchmark, so what a request costs is known when
someone measures it by hand on a quiet machine, two months apart. What
such a run can say for certain is the allocations: across those two
months, two macOS versions and fourteen milestones, three of the six
cases allocated exactly what they had, and the two that moved were
tug's App gaining the route that answered and the request's language and
direction. M78 holds those counts to a file, in CI, so a milestone that
puts an allocation in every request says so on its own push.

- **A baseline, committed:** `bench/cost.json`, each of the benchmarks'
  six cases with the allocations and the bytes a request takes, under
  the platform they were measured on, written by the run that changes
  them, so the cost of a change is a line of its diff. It holds the two
  platforms tug is measured on, `darwin/arm64 go1.26` and CI's
  `linux/amd64 go1.26`, which agree on every count, and those are what
  M77 published: 2 allocations a request through ServeMux and 3 through
  tug's App, 43 and 35 for a visit, 57 and 49 for a first visit. Their
  bytes differ by a few hundredths of a percent, which is the fiftieth's
  reason over again.
- **A test that holds them:** `bench/cost_test.go`'s
  `TestWhatARequestCosts`, which measures each case through
  `testing.Benchmark` over `routers()`, `adapters()` and `serve`, the
  benchmarks' own, so it watches what the published tables measure;
  allocations are held exactly, and bytes within a fiftieth, since a
  byte count moves with a string's length where a count doesn't. A case
  whose cost isn't the file's fails, naming it, what the file has and
  what it measured, and saying to run the test with `-update` when the
  change is meant.
- **Not under the race detector:** `-race` allocates of its own, so the
  file is `//go:build !race` and CI's bench job runs `go test -run Cost`
  without it, beside the race run it has; a guard that compiles away
  under the flag CI happens to use would watch nothing.
- **The platform it was written on:** an entry is keyed by its
  `GOOS/GOARCH` and the Go's minor, since either can move a count, and
  the test skips where the file has no entry, having measured and logged
  the counts first, so a platform tug isn't developed on is added from
  its own log rather than guessed at. CI's step runs with `-v`, since
  `go test` keeps a passing or skipped test's log to itself, and the
  counts would otherwise be measured and thrown away, as its first run
  did.
- **Times measured, never gated:** the test logs each case's
  nanoseconds for a reader, and holds nothing to them: a shared runner
  can't keep a rate still, as M77's own numbers show, and the load and
  the footprint stay a run on a quiet machine, by hand.
- **Said where it matters:** Benchmarks, that the counts are held in CI
  and the times aren't; `bench/`'s commands in CLAUDE.md, how to update
  the file; and a convention, that a change which costs a request an
  allocation says so in its diff.
- **Tests:** `cost_guard_test.go`, what the guard says of a count that
  moved, bytes inside a fiftieth and past it, a case that's new and one
  that's gone, the platform key's shape, that a platform the file hasn't
  fails only in CI, that every platform it holds agrees on the counts,
  and that it measures the six cases the benchmarks do; and the guard
  itself, proven end to end by
  giving tug's route an allocation that escapes, at which it failed with
  "Router/tug allocates 5 times a request, where cost.json has 3", and
  passing twice in a row once it was taken out.

Choices made on the way:

- **Allocations, not time:** a count is the same on every run of the
  same build, and a rate isn't. M77's run is the evidence: `tug` routing
  3 allocations in October and 3 now, its inertia 35 and 35 for a visit,
  49 and 49 for a first, on two macOS versions two months apart, while
  the rate fell a fifth.
- **In `bench/`, not the root module:** the harness, the page it
  renders and the tables it writes are there, and CI runs that module on
  every push, so the guard sits with what it measures rather than beside
  the code it watches.
- **A baseline updated by hand, deliberately:** the test says to run it
  with `-update`, so a request's new cost is a number a reviewer reads
  in the diff, not something a run quietly writes.
- **Six cases, tug's and ServeMux's:** the reference cases are held
  too, so a count that moves because Go changed shows as Go's, not
  tug's.
- **A count that falls fails too**, where the plan had only a rise do:
  a file that says more than a request costs is as untrue as one that
  says less, and a later rise back to it would pass unseen. The message
  says which way it moved, and `-update` takes either.
- **Bytes with a fiftieth of room, and the reason for it:** writing the
  first entry showed the bytes a request allocates moving a few between
  runs where the counts didn't, 6,209 and then 6,210 for a visit, so
  they're held loosely and the counts exactly. That's the whole design
  in one line: hold what the build decides, report what the machine
  does.
- **Measured before the platform is looked for:** so a run with no
  entry to hold still says what it measured. CI is `linux/amd64`, which
  tug isn't developed on, so its first run logged its counts and held
  them to nothing, and the entry that makes the gate bite there was
  added from that log.
- **A skip everywhere but CI:** a platform the file hasn't is a
  developer's machine, which skips until it has an entry, and in CI it's
  a failure (`inCI`, by `CI`, which every runner sets), since a guard
  that skips where it's meant to gate watches nothing. That's the same
  mistake as building it under `-race`, which the plan already named, so
  it's shut the same way: the one place it must bite, it must find its
  counts.
- **No release:** nothing of tug's own code changes.

## M79 · Social login — done

The auth starter has every way into an account but the one almost every
app with accounts offers. A password, since M7; a passkey, since M13,
which logs in and confirms it's the user; an account with no password at
all, since M46, registered from a link mailed to its email; a code from
the phone after either, and a recovery code when the phone has gone; a
reset link; an API token, for `/api`; and since M44 a row of each login,
which the security page lists as the browsers the account is logged in
from. There was no "Continue with Google". tug had what the flow needs
underneath and nothing of the flow itself: a session that keeps a
ceremony's challenge for `auth.Passkeys`, answered once and dropped by
`Login`; M46's landing place, an account verified with no password, an
empty hash, which `addWithPasskey` makes in each layer; `a.logIn`, which
writes the login's row, the browser's, and the `new-login` notification
of a browser the account hasn't used; the `locale` column, written as an
account is made; the throttles counted in the app's database; and
`storage`, for the photo. M79 adds the flow to package `auth`, and to
the starter the buttons, an `identities` table, and the linking and
unlinking a security page needs.

- **The flow, in package auth:** `Social`, the authorization code with
  PKCE, as `Passkeys` is the ceremony: `Start`, which keeps the state
  and the verifier in the session and gives back the URL to send the
  browser to, and `Finish`, which takes the state and the code and gives
  back an `Identity` — the provider's own subject, which outlives a
  change of email, the email, whether the provider says it is verified,
  the name, and a picture. A `Provider` is its two endpoints, its scopes
  and how it reads an identity, by a `Read` the provider's own `Get`
  fetches for; `Google` needs none, OpenID Connect putting the identity
  in the `id_token`, and `GitHub` has one, since it keeps the addresses
  apart from the account and an account's own is empty for one the
  person hides. An app's own provider is a `Provider` of its own.
- **The ceremony, once:** the state and the verifier go in the session
  under `tug.auth.social`, answered once within `Social.Lifetime`, ten
  minutes, and dropped by `Login`. `Finish` takes the state out and
  forgets it before it reads anything the provider sent, and checks it
  before the `error` parameter, so a code sent twice, a state that isn't
  the session's, a callback with no ceremony behind it, and a forged
  refusal carrying someone else's state each fail before an account is
  looked for.
- **One route for both:** `GET /auth/{provider}` and its `/callback`, a
  provider taking one address to send the browser back to.
  What the callback does is what the browser is: a guest logs in, a user
  links. The button is a plain link, not a visit of Inertia's, since the
  browser leaves the app for the provider's page.
- **Logging in:** the callback logs in the account the identity belongs
  to through `a.logIn`, with its row, its browser and its notification,
  as every other way in does, and asks for the code from the phone after
  it when the account has one, as a reset link does. An account whose
  identity is another account's is turned away.
- **An account made:** an identity the provider says is verified, whose
  email has no account, makes one, verified, with no password, by
  `addWithIdentity` in each layer, as `addWithPasskey` does, in the
  asking browser's language, and logs in; the identity is its first. A
  provider that gave no name is read as the email's local part, and a
  name longer than the app's own forms allow is cut to it.
- **An email that has an account:** the callback doesn't log in and
  doesn't link. It says to log in and link the provider on the security
  page, so no account is handed over on a provider's word about an email
  its owner never proved to this app.
- **Linking, on the security page:** beside the passkeys and the
  browsers, each provider the account has linked, with the address it has
  and when it was last used; one added by the same flow, behind
  `passwordConfirmed`, as the page's other changes are; and one
  removed, but the last way into an account with no password and no
  passkey, which is M46's rule again. An account linked to one can
  remove its password, as one with a passkey can.
- **An account with neither password nor passkey:** a provider is the
  only thing that can confirm it's its owner, so getting into one it's
  linked to again is that confirmation, as a passkey login is, and the
  page that asks offers the providers it's linked to. The ask lets such
  an account through unconfirmed, and the callback confirms before it
  links anything new, so whoever finds the browser can't give themselves
  a way in. Deleting the account takes nothing typed either, where it
  took a password or a passkey.
- **Told of:** `identity-added` and `identity-removed`, in the bell and
  by mail, kept in `a.notify`'s transaction, as `passkey-added` is,
  since either changes who can get into the account. A mail to an
  account with no password now says to remove the passkeys and linked
  accounts it doesn't know, where it said the passkeys alone.
- **The providers an app has:** `env.Providers`, from
  `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, `GITHUB_`'s, and the
  redirect `AbsoluteURL` builds from the callback's route, with none set
  up being none, as `Breaches` is nil without `CHECK_BREACHED_PASSWORDS`:
  an app with no provider shows no button, and every one of its routes is
  a 404. Half a pair stops the app as it starts, rather than leave a
  button that can't work. A plain app has none of it, as it has no
  accounts.
- **Throttled:** the asks and the callbacks counted together by
  `c.IP()`, ten a minute, in the database, as `logins` is, so neither is
  somewhere to hammer.
- **The guide:** Accounts gained Logging in with Google or GitHub, what
  a provider needs and what the starter does with an identity, and its
  Settings, Notifications, Throttles and database say the rest; package
  auth's page has `Social`, `Provider` and `Identity`; and the README's
  line of what the starter has.
- **Tests:** in package auth, against a provider in the test's own
  server: the URL `Start` builds, its state and challenge, which isn't
  the verifier; `Finish` on a code, and on one sent twice, a state that
  isn't the session's, a ceremony expired, a provider that answers an
  error, and an identity with no subject; and each written provider's
  reading of its own answer, `email_verified` as a boolean and as a
  string. In the starter's `social_test.go`: an account made verified
  with no password, logged in, told of nothing; the identity logging it
  in from another browser, with the row, the browser and the
  notification; an email that has an account refused, with its flash; an
  identity the provider doesn't call verified refused; the code from the
  phone asked for after it; the linking and unlinking, each told of; the
  ask behind a password confirmed, and confirming coming back to it; an
  account with neither password nor passkey confirming by its provider;
  the last way in kept; the throttle; an app with no provider answering
  none; and half a pair of variables. In the browser suite,
  `social.spec.ts`, in each frontend, against a provider the suite runs
  itself, `provider.ts`, whose page says who logged in: registering,
  logging out and in, linking, logging in with it from another browser,
  unlinking, and the two refusals; and `accessibility.spec.ts` checks the
  security page with an account linked.
- **A migration of its own:** `create_identities` in each layer, as the
  passkeys' table is — the user, the provider, the subject under a
  unique index of the two, the email, and when it was made and last used
  — never touching a released file, with its three lines added to
  `migrations.sha256`, so `tug upgrade` lists it for an app as it is.

Choices made on the way:

- **In package auth, not a package of its own:** auth is the parts of
  accounts where a slip is a security hole, which this is, and it
  already owns the `tug.auth.*` keys the ceremony needs and already
  fetches, as `PwnedPasswords` does. An `Identity` is no more a user
  than a passkey is, so auth still has no idea what one is.
- **No JWT, and no key fetch:** an `id_token` that comes straight back
  from the provider's token endpoint, over TLS, to a client that sent
  its secret, is read for its claims and never verified, which OIDC
  allows for exactly that case, so nothing has to parse JWS or fetch a
  provider's keys; a provider with no `id_token`, as GitHub, is read
  from its userinfo endpoint instead. The claims of a token that arrived
  any other way are never read: `claimsOf` is the one thing that reads
  one.
- **No `golang.org/x/oauth2`:** the flow is a redirect, a POST and a
  GET. The library doesn't do the OIDC half, so it would save less code
  than configuring it costs, and tug stays on the standard library.
- **An unverified email is refused, not mailed a link:** Google and
  GitHub both say whether the email is verified, so the refusal is rare,
  and M46's mailed link is already how someone proves an email to this
  app. If it turns out to be worth it, the link is where it goes.
- **The subject, not the email, is the identity:** a provider's email
  changes and can be reassigned; its subject doesn't. The email is kept
  beside it for the page to show, written again at each login, and is
  never what the row is found by.
- **A provider's endpoints from the environment too:** `GOOGLE_AUTH_URL`,
  `GOOGLE_TOKEN_URL` and `GITHUB_USER_URL` put an instance of a
  provider's own in place of the written one, as GitHub Enterprise is,
  which is also what lets the browser suite run a provider of its own
  and drive the whole flow in a browser.
- **The photo, left alone:** a provider's picture isn't fetched. A job
  that put it on the app's disk would fetch a URL out of a provider's
  answer, and the profile page already takes a photo its owner chose;
  `Identity.Picture` is there for an app that wants one.
- **Released as v1.10.0:** `Social`, `Provider` and `Identity` are
  added, nothing changes, so gorelease's job reports a minor.

## M80 · SSR, in four languages — done

The website is in English, Spanish, Japanese, Vietnamese and Simplified
Chinese, and in the four, the guide is its index, Getting started,
Routing and handlers, and Pages: the next page a reader opens,
Server-side rendering, is the English, and every page after it. M80
translates it into the four, the guide's fourth part, as Pages was: the
page whole, its words in the language and its code as it is. Nothing of
tug's code or the starters changes, so there's no release: the guide is
published from main.

- **The page, in each language:** `docs/es/ssr.md`, `docs/ja/ssr.md`,
  `docs/vi/ssr.md` and `docs/zh-CN/ssr.md`, each starting with the
  comment that says which English it was made from, `<!-- translated
  from docs/ssr.md at 2767eb62b806 -->`: its prose, its nine headings,
  and the eight comments in its code in the language, package `ssr`'s
  two structs' seven fields among them; its seven blocks of code, with
  their names, paths, commands and output as they are, the
  `// resources/js/ssr.tsx` and `// main.go` that say which file a block
  is, and the WARN line with Inertia's hint in it, which is what an app
  logs. Spanish and Vietnamese wrap their prose as the English wraps
  its, 254 and 250 lines to its 231; Japanese and Chinese write a
  paragraph a line, 131 each.
- **Each language's words, as its pages have them:** the terms the
  index, Getting started, Routing and Pages use, a first visit, the page
  object, a prop, the root template, the dev server, a page's head and
  the nonce a script carries, the same in the new page, so a reader
  meets one word for one thing; and a word each for what they hadn't
  needed: hydrating is hidratar, ハイドレート and 水合, and `hydrate` in
  Vietnamese; the SSR build la compilación de SSR, SSR のビルド, bản
  build SSR and SSR 构建产物; a renderer un renderizador, レンダラー,
  bủ render and 渲染器; streaming el streaming, ストリーミング, stream
  and 流式发送, each on the word its Routing has for `c.Stream`'s; and
  the workers a `cluster` forks the English word but for Japanese's
  ワーカー, as their queue's workers are, with the primary el primario,
  プライマリ, tiến trình chính and 主进程. The gateway is la pasarela,
  ゲートウェイ and 网关, where Vietnamese says `Gateway`, the type's
  own name, rather than a `cổng vào` that says less. Spanish and
  Vietnamese keep handler for a Go handler alone and say los
  manejadores de eventos and các hàm xử lý sự kiện for the browser's,
  as Chinese says effect 和事件处理程序 for the same reason.
- **Its two links, where they lead on GitHub:** to Pages, which is
  translated, so the language's own `pages.md`, at A page's head by the
  heading as that page has it, `#el-head-de-una-página`,
  `#ヘージの-head`, `#phần-head-của-một-trang` and `#页面的-head`; and
  to Deployment, which isn't, so the English
  `../deployment.md#security-headers`, by its English heading, its text
  in the language, which is Vietnamese's first name for that heading,
  Header bảo mật, for its Deployment to keep.
- **The links into it, in each language:** five, none of them to a
  heading — the index's fourth part, Getting started's, and Pages'
  three — which went to the English, `../ssr.md`, now to the language's
  own page, `ssr.md`. The English pages' seven, shown in a language, go
  on to the English, as M75 had the site do, so the site needed no
  change.
- **Tests:** the site's check, each link and heading of the four, their
  links to what isn't translated and to the English of what is, and
  every translation current, with no problem and no note; and each page
  compared with the English, section by section, by a script: its
  headings and their levels, its code line by line with the comments
  masked and the log line character for character, and each section's
  inline code, links, paragraphs, list items, table rows and bold
  lead-ins, which found nothing left out; and sections of each read
  against the English, the opening's hydrating, the head with both its
  links, and streaming and the workers a `cluster` forks, which found
  nothing wrong.

Choices made on the way:

- **SSR next:** the part a reader comes to after Pages, as M76 left the
  parts after it to follow, a page a milestone; it's the shortest of
  them, a fifth of Pages, and the part before Forms and sessions, which
  every app needs.
- **As Pages was:** the page whole, its code as it is and its comments
  in the language, its headings translated; a language an agent, each
  with the same brief, and the same checks after, as M75's and M76's
  found nothing left out that way.
- **Its headings' anchors are its own:** no page links to a heading of
  Server-side rendering, in any language, so each heading is the
  language's own words, with none left in English for an anchor's sake,
  as Pages kept `Props`, `Vite` and `DevTools`; `ssr` stays the
  package's name in Package ssr, which all four write without
  backticks, as the English heading has none.
- **A translation links to a translation:** once the page is translated,
  each of the five links to the English `../ssr.md` is one the site's
  check refuses, so each goes to the language's own.
- **Nothing of the English left waiting:** its prose is all within the
  file's width, the four long lines code and output, so it needed none
  of the rewrapping M76 left parked on Pages, which would change the
  blob every translation names.
- **No release:** the guide is published from main, so the pages are on
  the website once pushed.

## M81 · Chains and batches — done

The queue ran each job on its own. A kind's jobs waited their turn, so
many at once, at a rate, one at a time for each value, and a job that
failed for good was logged, listed and run again by a command. What it
hadn't was a job that waits for another to finish, or an end to a set of
them. An app that imports a file, resizes what it made and then mails the
owner wrote each handler knowing the next, so the order was spread through
three kinds and a step inserted later changed two of them; and an app that
sends a newsletter's ten thousand mails counted the rows itself to know
when they had gone, which two instances finishing at once both saw at the
same moment. M29 left both out, a chain as a job that pushes the next and
a batch as a table with nothing yet asking for one; this was that ask.

- **A step:** `Kind[T].Step(v)`, one job of a kind with the value it would
  be pushed with, a `queue.Step`, which a chain's links and a batch's jobs
  and callbacks are all made of, so each keeps its own type where a
  chain's steps are of several kinds.
- **A chain:** `queue.NewChain(steps...)`, with `Catch`, `In`, `Push` and
  `PushAt`. The first step is pushed with the chain and the rest ride with
  it; each one after it is pushed as the one before is done, in the same
  step as that one's `Done`, so nothing between them can lose it. A step
  that fails for good drops the steps after it and pushes the chain's
  `Catch`.
- **A batch:** `queue.NewBatch(steps...)`, a `*PendingBatch` with `Name`,
  `Then`, `Catch`, `Finally`, `KeepGoing`, `In`, `Push` and `PushAt`,
  which give back a `queue.BatchID`: the batch and its jobs are kept
  together, each job counts off as it's done or fails for good, and the
  last of them ends the batch and pushes its callbacks, on the one
  instance the store says ended it.
- **A batch, looked at and stopped:** `Queue.FindBatch`, a `*queue.Batch`
  of its name, counts, times and whether it was cancelled, and
  `Queue.CancelBatch`, which drops the jobs of it that wait, runs no
  `Then`, and leaves the jobs a claim holds to run to the end.
- **Stores:** `queue.ChainStore` (`DoneAndPush`) and `queue.BatchStore`
  (`PushBatch`, `BatchDone`, `BatchFailed`, `FindBatch`, `Batches`,
  `CancelBatch`, `PruneBatches`) beside the others, `queuetest.Memory`'s
  own, `queuetest.TestStore`'s promises for both, and the starters' tables
  in each database: a `next` column on `jobs` for the steps a chain hasn't
  pushed, a `batch_id` column, and a `batches` table, each a migration of
  its own, in `cmd/tug/migrations.sha256`.
- **The commands:** the starters' `jobs` command grew `jobs batches`,
  `jobs batch <id>` and `jobs cancel <id>`, and `prune-batches` runs every
  night beside `prune-jobs`.
- **The guide:** Background jobs' Chains and batches.
- **Tests:** the stores' promises on the memory store and on the starters'
  in each of SQLite, Postgres and MySQL — a chain's next job pushed as the
  one before is done and not before, a job keeping the rest of its chain
  through a retry, a late `DoneAndPush` pushing nothing; a batch and its
  jobs pushed together, counted off once each, `Batches` listing those
  still running, a failure dropping the rest or `KeepGoing` keeping them,
  a cancel dropping what waits and leaving what runs, a late `BatchDone`,
  the batches pruned, and eight workers ending a batch's last jobs at once
  with exactly one of them given the batch. In the queue, a chain's steps
  in order with their values, one on the queue at a time, a step that
  fails dropping the rest and running the `Catch`, a chain with no `Catch`
  stopping where it failed, the steps carrying what the push carried, a
  chain of one, and the panics; a batch's jobs all run and then its
  `Then`, a failure ending it in its `Catch`, `KeepGoing`, a cancel
  running no `Then` but its `Finally`, cancelling twice ending it once, a
  batch that isn't there, and the panics. In the starters, the `jobs`
  command's batches, one cancelled through it, and an app of each kind
  made with `tug new` whose own tests pass.

Choices made on the way:

- **A callback is a step, not a closure:** a batch ends on whichever
  instance counts off its last job, maybe days later and after a deploy,
  so a function closed over the request that made it has nowhere left to
  run. Laravel serializes its closures, where a step is a job of a kind
  the app already has, which the queue runs as it runs any other, with its
  own attempts, timeout, `Carried` and `OnFail`, and which fails and is
  listed as any other does.
- **A chain carries its rest, and needs no table:** the steps that haven't
  been pushed ride with the job that's running, in a `next` column, as
  `at_once`, `alone_key` and `carried` ride with it, so a chain is one row
  at a time and no claim need tell a chain's job from any other. Only the
  push of the next and the `Done` of the one before have to happen
  together, which is a `ChainStore`'s one transaction.
- **A batch needs one,** as M29 said: its counts are what the app asks
  after, and what decides which instance pushes `Then`, and that is a row
  being updated. `ended_at` is set by the one call that finds nothing left
  to run, which is the call that pushes the callbacks, so they run once
  however many workers end its last jobs at the same moment.
- **The limits stay the kind's:** a batch of ten thousand mails of a kind
  with `Rate` goes at that rate, and `AtOnce` and `OneAtATime` count its
  jobs with every other of their kind. A batch says what its jobs belong
  to, not how fast they run, so an app needs no second set of limits and
  the claims need no second count.
- **A retry isn't a failure:** a job counts against its batch once it's
  done or has failed for good, so a batch whose jobs are all retrying is
  still running, and its `Then` waits for them.
- **A claim can't be taken back,** so a cancel deletes what waits and
  leaves what runs: a job halfway through sending a mail is better
  finished than abandoned, and the batch's `Finally` waits for it. A job
  whose hold ran out is left too, to be claimed again, as its worker may
  yet come back.
- **A step of a `Unique` kind panics,** in a chain or a batch, which the
  plan hadn't settled: such a push does nothing while a job of its value
  waits, which would leave a chain with nothing to run and nothing to wait
  for, and a batch waiting for a job that was never pushed. It's a mistake
  in the app's own code, so it panics where it's made, as a bad route
  pattern does.
- **A chain is not a batch's job,** and a batch's job is not a chain's:
  each is a set of plain steps. A batch of chains would have the store
  count chains rather than jobs, which neither the API nor the tables say
  anything about yet; `NewBatch` takes steps, and nothing offers the
  other.
- **`Finally` runs beside the `Then` or the `Catch`,** not after: ordering
  them would mean pushing a chain, which would make every `BatchStore` a
  `ChainStore` too. A step that must follow them is a chain of its own,
  which the guide says.
- **`Chain` and `Batch` are made by `NewChain` and `NewBatch`,** where the
  plan wrote `queue.Chain(...)` and `queue.Batch(...)`: `Batch` is the
  type a `BatchStore` keeps and `FindBatch` gives back, so the builder is
  `NewBatch`, returning a `*PendingBatch`, and `NewChain` follows it.
  `FindBatch` and `CancelBatch` are the Queue's methods, not the package's,
  as package queue holds no queue of its own.
- **`BatchStore` lists its batches,** `Batches`, which the plan hadn't:
  `FindBatch` needs an ID, and an operator looking at a stuck newsletter
  has none, so the `jobs` command couldn't have listed them.
- **A store's `CancelBatch` says both things plainly,** `(ended *Batch,
  found bool, err error)`: whether there was a batch, and the batch only
  when this call ended it, so a second cancel finds it and pushes no
  second `Finally`.
- **Two bugs the promises caught, before any app ran:** SQLite's rowids
  are the table's largest and one, so deleting the job that ran and then
  inserting the chain's next gave the new job the old one's id, where a
  late `Done` of the old claim would have deleted it — the insert goes
  first now; and Postgres couldn't infer the type of a parameter inside a
  bare `CASE`, which needed `$3::bigint`. Both were found by
  `TestStore`'s new promises on the starters' tables, not by a test
  written for them.
- **No release yet:** `Step`, `Chain`, `NewChain`, `PendingBatch`,
  `NewBatch`, `Batch`, `BatchID`, `ChainStore`, `BatchStore`,
  `Queue.FindBatch`, `Queue.CancelBatch` and `Job`'s `Next` and `Batch`
  are added, and the stores an app writes gain no method, so gorelease
  reports a minor: v1.11.0 when it's cut.

## Decisions

- tug has its own Inertia adapter. gonertia and inertia-laravel are
  references, not dependencies: typed pages, sessions and Precognition need
  to hook deep into it.
- Handlers are `func(*tug.Ctx) error`; middleware is
  `func(http.Handler) http.Handler`.
- React 19 and TypeScript first. The core works with any frontend Inertia
  supports.
- No ORM in the core; apps use whatever database library they like.
- SSR comes after v0.1 and stays optional, since it needs a JavaScript
  runtime beside the binary.
- Go 1.26 at least: `http.CrossOriginProtection` needs 1.25, and the
  current golang.org/x modules need 1.26.
- No account administration in the auth starter: a page of the users,
  suspending an account and acting as a user, built after migrations, was
  too much for a core framework, and every app made with `-auth` would
  carry it; Laravel leaves both to packages. The work is on the branch
  `account-administration`.
- No admins in the auth starter either, for now: M30's, an `admin`
  column that the `admins` command set, and their page of the jobs that
  failed, went in v0.39.1, at the owner's ask, as a core framework's
  starter needn't carry them, and the starter's users are all alike
  again. The `jobs` command lists the jobs that failed, and runs them
  again; package `auth`'s abilities and gate stay, for an app's own.
- The auth starter's migrations are a file for each table, with all its
  columns, named for the commit that made the table, since v0.39.1, at
  the owner's ask: no app made with it runs in production yet, so each of
  M33's steps that added a column went into its table's file, and the
  starter no longer takes over the count of an app made before its
  migrations were files. From v1.0, asked before M62, the owner chose a
  migration of its own for each later change to a table: one released is
  never changed, as an app that has run it stops at a file whose SQL has,
  and `tug upgrade` adds a new one to an app as it is, where an edited
  table's file is one it can only list, for the app to write its own.
- No feature flags: which users get a feature is the app's to decide, and
  needs nothing of tug's internals, as a page gets flags as it gets `can`,
  a shared prop, and a share of the users is a hash of the flag's name and
  the user's ID. Many apps that need more use a service; Laravel ships
  Pennant apart from the framework.
- No page generator: a page is a struct of its props, a `tug.Page`, a
  handler, a route and a component, which the guide and the starters'
  READMEs show, and tug gen keeps the TypeScript in step with the Go, so
  a page's props, its route's name and its form's fields that don't match
  fail `npm run typecheck`, and its handler `go test`. A coding agent
  writes the five as the app around them has them, and checks them by
  those, where a generator, as was planned after M47, would guess at an
  app's `newApp`, guards, test helpers and layouts, which drift from the
  starter's as it grows, and be templates in three frontends to keep.
- Nothing comes out before v1.0: asked before M61, the owner kept all of
  what a review of M1 to M48 had listed, on 12 October, as what a core
  framework might do without: the auth starter whole, its API tokens,
  notifications, browser sessions, broadcasts and presence, photo and
  cache table among it, on MySQL as well as SQLite and Postgres; the
  queue's extras, `Latest`, `OneAtATime`, `AtOnce`, `Rate` and
  `Carrier`; and in core, auth's passkeys and access tokens, DevTools and
  the development mailbox. Each costs most in the starter, written for
  three frontends and three databases, and every app made with `-auth`
  carries it, which `tug upgrade` now keeps current.
