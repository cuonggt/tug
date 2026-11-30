<!-- translated from docs/pages.md at 6ae0901e9d41 -->

# ページ

ページは、Go のハンドラーが props を渡してレンダリングする React、Vue、Svelte のコンポーネントです。このガイドでは React のものを使います。初回訪問では、ページが埋め込まれた HTML が返り、その後は、Inertia のクライアントが各訪問を自分で行って、次のページを JSON として受け取ります。`inertia` パッケージは、そのプロトコルである Inertia v3 のサーバー側で、`vite` パッケージはフロントエンドを読み込みます。[`examples/inertia`](../../examples/inertia/main.go) は、このページにあるもののほとんどを使っています。

## セットアップ

`tug new` が作るアプリは、ページを `main.go` でセットアップします。

```go
//go:embed app.html
var rootTemplate string

func newApp(cfg tug.Config, build fs.FS, keys [][]byte) (*tug.App, error) {
	assets, err := vite.New(vite.Config{Build: build, HotFile: "public/hot"})
	if err != nil {
		return nil, err
	}
	pages, err := inertia.New(inertia.Config{
		Template: rootTemplate,
		Funcs:    assets.Funcs(),
		Version:  assets.Version(),
		Title:    pageTitle,
	})
	if err != nil {
		return nil, err
	}
	pages.Share("appName", "blog")
	sessions, err := session.New(session.Config{Keys: keys})
	if err != nil {
		return nil, err
	}

	cfg.Inertia, cfg.Session, cfg.ErrorPage = pages, sessions, "Error"
	app := tug.New(cfg)
	app.Get("/build/{path...}", tug.WrapHandler(assets))
	app.Get("/", home).Name("home")
	return app, nil
}
```

`assets` は、`build` か開発サーバーからフロントエンドを読み込みます（[Vite](#vite)）。`inertia.Config` には 6 つのフィールドがあります。

- `Template` はルートテンプレートで、html/template の構文で書きます。空のとき、または解析できないときは `New` が失敗します。
- `Funcs` は、`vite` や `viteReactRefresh` のような、そのテンプレートの関数です。
- `Version` は、フロントエンドのビルドを示します（[新しいビルド](#新しいビルド)）。
- `EncryptHistory` については[履歴の暗号化](#履歴の暗号化)にあります。
- `SSR` を設定すると、初回訪問のページをサーバーでレンダリングします（[ssr.md](../ssr.md)）。
- `Title` は、クライアントの `title` コールバックがブラウザーで表示するのと同じように、初回訪問の HTML でページのタイトルを Go から表示します（[ページの head](#ページの-head)）。

`Config.Inertia` を設定すると、`c.Inertia` と `Page.Render` はそれを使ってレンダリングし、すべてのリクエストは、App 自身のミドルウェアの内側にあるそのミドルウェアを通ります。`Config.Session` は、リダイレクトの後、フラッシュデータとバリデーションエラーをページへ運びます（[forms.md](../forms.md)）。ルートテンプレートである `app.html` は次のとおりです。

```html
<!doctype html>
<html lang="{{ .Locale }}" dir="{{ .Dir }}">
  <head>
    <meta charset="utf-8">
    <meta property="csp-nonce" nonce="{{ .Nonce }}">
    {{ .InertiaHead }}
    <title>blog</title>
    {{ viteReactRefresh .Nonce }}
    {{ vite .Nonce "resources/js/app.tsx" (printf "resources/js/pages/%s.tsx" .Page.Component) }}
  </head>
  <body>
    {{ .Inertia }}
  </body>
</html>
```

`{{ .Inertia }}` は body に置きます。これは、`<script data-page="app" type="application/json">` の中のページオブジェクトと、アプリがマウントする `<div id="app">` です。`encoding/json` は `<`、`>`、`&` をエスケープするので、どの props も script 要素を途中で閉じることはできません。`.Page` は、レンダリング中の `*inertia.Page` です。ここでは `vite` が、そのコンポーネントのスクリプトをアプリのスクリプトとあわせて読み込むので、初回訪問では両方が一度に取得されます。head にある `{{ .InertiaHead }}` には、そのページのハンドラーが渡した head が入ります。その `<title>` が先に来て、テンプレート自身の `<title>` はその後ろです。テンプレートのものは、タイトルを持たないページのためのものです（[ページの head](#ページの-head)）。サーバーサイドレンダリングでは、`<div id="app">` の中にページの HTML が入り、`{{ .InertiaHead }}` にはページの `<Head>` のタグも入ります（[ssr.md](../ssr.md)）。

`.Locale` は、ページがどの言語で書かれているか、つまりリクエストの言語です（[多言語対応](../languages.md#the-requests-language)）。ページを囲む文書がこれを示すことで、ブラウザーはその言語に従って行末のハイフネーションを行い、綴りをチェックし、ページをその言語で読み上げます。これは、ページ自身の文言が表示される言語でもあります。tug の文言も同じ言語で表示されるからです。アプリにカタログがない場合のように、ページ自身の言語がないときは `en` になります。`.Dir` は、`lang.Dir` が示すとおりの、その言語を書く向きで、`rtl` か `ltr` です。文書が言語とあわせてこれを示すことで、ページが並べるものはこの向きに従います（[言語の向き](../languages.md#a-languages-direction)）。

`.Nonce` は、`middleware.CSP` が作る（[deployment.md](../deployment.md#security-headers)）、そのレスポンスの Content-Security-Policy の nonce で、ポリシーはこれを持つスクリプトを実行します。`vite` と `viteReactRefresh` は、自分が書き出すスクリプトに持たせるために、これを最初に受け取ります。テンプレート自身のスクリプトも、`<script nonce="{{ .Nonce }}">` としてこれを持ちます。そうでなければ、ポリシーはそれを実行しません。`{{ .InertiaHead }}` の中のスクリプトも、同じようにこれを持ちます。ブラウザーでは、Inertia が `<Head>` のスクリプトをページ自身に追加するので、ポリシーはそれを実行し、サーバーでレンダリングされたときは、nonce がそれを実行させます。`CSP` がなければ `.Nonce` は `""` で、タグは nonce を持ちません。

`CSPConfig.StyleNonce` を設定すると、`<style>` も nonce を持ちます。テンプレート自身のスタイルは `<style nonce="{{ .Nonce }}">` となり、`{{ .InertiaHead }}` の中のスタイルも、そのスクリプトと同じように nonce を持ちます。`<meta property="csp-nonce">` は、Vite の慣習に従って、ブラウザーでスタイルを注入するものに nonce を渡します。Vite のクライアントは、`tug dev` のもとで自分が注入するスタイルのためにこれを読み、スターターの `inertia.tsx` は、Inertia のクライアントのために、その進捗バーのスタイルのためにこれを読みます。

```ts
const nonce = document.querySelector<HTMLMetaElement>('meta[property="csp-nonce"]')?.nonce
createInertiaApp({ defaults: { nonce }, ... })
```

ページに入り込んだスクリプトはこれを読めますが、そのスクリプトは、すでに nonce によって実行されているはずです。入り込んだマークアップは、これを読めません。

## ページの宣言とレンダリング

```go
type PostsIndexProps struct {
	Posts []Post `json:"posts"`
}

var PostsIndex = tug.Page[PostsIndexProps]("Posts/Index")

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{Posts: store.List()})
}
```

`tug.Page[P]` は、ページのコンポーネントと、それが受け取る props を宣言し、`tug.PageOf[P]` を返します。その `Render` が受け取るのは、その props だけです。tug gen がその TypeScript を書き出すので、`PageProps<'Posts/Index'>` を受け取るコンポーネントも、同じ props に照らしてチェックされます（[typescript.md](../typescript.md)）。ページは、パッケージレベルの変数として宣言してください。tug gen は、`app.Run` が起動したときにそれらを読みます。同じコンポーネントを別の props で 2 回宣言すると、パニックを起こします。props の型を持たないページは、構造体か、文字列をキーとするマップを渡す `c.Inertia("About", tug.Props{"version": v})` を通ります。この場合、tug gen はその props を知りません。

コンポーネントの名前は、`resources/js/pages` の下でのそのファイルのパスから、`.tsx`（`.vue`、`.svelte`）を除いたものです。`"Posts/Index"` は `resources/js/pages/Posts/Index.tsx` であり、スターターの `resources/js/inertia.tsx` にある `resolve` と、ルートテンプレートがこれを使います。ファイルのない名前は、そのファイルを挙げるエラーになります。

初回訪問、つまりブラウザーがページ全体を読み込むときは、ページオブジェクトが入ったルートテンプレートの HTML が返ります。

```json
{"component":"Posts/Index","props":{"errors":{},"posts":[{"id":1,"title":"Hello, tug"}]},"url":"/posts","version":"c4b1e0…"}
```

それ以降の訪問は Inertia のクライアントからのもので、`X-Inertia: true` が付き、JSON としてページオブジェクトだけが返ります。`url` はリクエストのパスとクエリで、`errors` は常にあります（[forms.md](../forms.md)）。ミドルウェアはすべてのレスポンスに `Vary: X-Inertia` を付けるので、キャッシュが、ページの HTML を求めるリクエストにその JSON を返すことはありません。

## Props

props は、構造体か、文字列をキーとするマップで、`encoding/json` が書き出すとおりに送られます。構造体のフィールドは json タグに従い、`omitempty` と `json:"-"` も効きます。1 つだけ違うのは、どの深さにあっても、nil のスライスやマップが `[]` か `{}` として送られ、決して `null` にはならないことです。ページの TypeScript は `Post[]` と言っているので、null に対する `posts.map()` は、ブラウザーでのクラッシュになります。渡された props そのものは、変更されません。

以下の props の型は、props のどこにでも置けます。`tug.Props` のように値がそれらを保持できるマップの中にも、その型がそれらを含む構造体の中にも、どの深さにでも置けます。クライアントは、それぞれを `stats.visits` のようなパスで区別します。

```go
type DashboardProps struct {
	User  User `json:"user"`
	Stats struct {
		Visits inertia.DeferProp[int]  `json:"visits"`
		Sales  inertia.DeferProp[int]  `json:"sales"`
		Total  inertia.AlwaysProp[int] `json:"total"`
	} `json:"stats"`
}
```

`User` のように、その型が props の型を含まない構造体はデータです。`encoding/json` が書き出すとおりに丸ごと送られるので、その構造体独自の `MarshalJSON` もそのまま働きます。リストも同じです。スライスの中にある props の型は、計算されません。

### JavaScript の範囲を超える数値

JavaScript の数値が保持できる整数は 2^53 - 1 までで、それを超える値は、ブラウザーがページを読む時点で丸められます。snowflake ID の `900719925474099988` は、`900719925474100000` として届きます。`inertia.BigInt` は、JavaScript の `BigInt` としてページに渡されます。Inertia のクライアントは、3.8.0 以降これを読めます。

```go
type Order struct {
	ID    inertia.BigInt `json:"id"`
	Total int64          `json:"total"`
}
```

値が小さいときも含めて、プロトコルの `{"$bigint": "900719925474099988"}` として送られます。どの型の props の中でも、フラッシュデータの中でも同じです。そして、それを含むページは `preserveBigIntegers` でそのことを示し、クライアントはそれぞれを `BigInt` にします。tug gen は、これに `bigint` の型を付けます（[typescript.md](../typescript.md)）。これを含まないページは以前のとおりに送られるので、3.8.0 より前のクライアントでも動きます。`int64` は、`encoding/json` が書き出すとおりの `number` で、安全な範囲を超えると丸められます。`json:",string"` を付ければ文字列になり、tug gen は `string` の型を付けます。

クライアントは `BigInt` を数字の列として送り返します。`Bind` は、`int64` を読むときと同じように、JSON、フォーム、クエリ、パスからそれを `inertia.BigInt` に読み込みます。また、`tugtest` は、ページにあるそれを、そのままの数値として読みます（[testing.md](../testing.md)）。

## 後から計算される props

```go
func show(c *tug.Ctx) error {
	post, err := store.Find(c)
	if err != nil {
		return err
	}
	return c.Inertia("Posts/Show", tug.Props{
		"post":     post,
		"comments": inertia.Lazy(func() ([]Comment, error) { return store.Comments(post.ID) }),
		"edits":    inertia.Optional(func() ([]Edit, error) { return store.Edits(post.ID) }),
		"readers":  inertia.Always(store.Readers(post.ID)),
		"stats":    inertia.Defer(func() (Stats, error) { return store.Stats(post.ID) }),
	})
}
```

`Lazy`、`Optional`、`Defer` は、値とエラーを返す関数を受け取り、その props が送られるときにだけそれを呼び出します。`Always` は値そのものを受け取ります。完全な訪問とは、初回訪問か、[部分的な再読み込み](#部分的な再読み込み)ではないクライアントの訪問です。

| props          | 完全な訪問                             | それを求める部分的な再読み込み | 求めない再読み込み       |
|----------------|----------------------------------------|--------------------------------|--------------------------|
| 値             | 送られる                               | 送られる                       | 送られない               |
| `Lazy(fn)`     | 送られる                               | 送られる                       | 送られず、計算もされない |
| `Optional(fn)` | 送られず、計算もされない               | 送られる                       | 送られず、計算もされない |
| `Always(v)`    | 送られる                               | 送られる                       | 送られる                 |
| `Defer(fn)`    | 送られず、クライアントのために挙げられる | 送られる                       | 送られず、計算もされない |

遅延 props があると、ページはそれを待たずに表示できます。ページオブジェクトは、それをグループごとに `deferredProps` に挙げます。グループは、`inertia.Defer(fn, "sidebar")` のように `Defer` に渡さなければ `"default"` です。クライアントは各グループを、それぞれ専用の部分的な再読み込みで取得し、その間 `<Deferred data="stats" fallback={...}>` はフォールバックを表示します。tug gen は、遅延 props と `Optional` の props に、`stats?: Stats` のようにオプショナルな型を付けます。

トップレベルでも、1 つのマップや構造体の中でも、並んでいる props は並行して計算されます。それぞれが別のクエリであることが多いからです。状態を共有する関数は、その状態にロックを付ける必要があります。エラーを返すかパニックを起こす関数は、`inertia: prop "stats": database down` のようにレンダリングを失敗させ、ハンドラーはそれを 500 のためのエラーとして返します。パニックは、プログラムを落とすのではなくエラーになります。遅延 props に `.Rescue()` を付けると、その失敗はその props の中にとどまります。その props は送られずに `rescuedProps` に挙げられ、`<Deferred>` はその `rescue` を表示し、エラーは `slog.Default()` を通じてログに書かれます。

## マージとスクロール

```go
func feed(c *tug.Ctx) error {
	return c.Inertia("Feed", tug.Props{
		"posts":    inertia.Merge(store.PostsAfter(c.Query("after")), inertia.MatchOn("id")),
		"activity": inertia.Lazy(store.Activity).Merge(inertia.Prepend()),
		"stats":    inertia.Defer(store.FeedStats).Merge(inertia.DeepMerge()),
	})
}
```

マージする props は、部分的な再読み込みが、クライアントの持っているものを置き換えるのではなく、そこに加える props です。リストには末尾に追加され、オブジェクトには新しいキーが入ります。「More」のボタンが次の投稿を取得する場合などです。完全な訪問では、やはり全体が置き換えられます。`Lazy(fn).Merge(...)` と `Defer(fn).Merge(...)` は、それらをマージする props にします。オプションはメソッドではなく関数なので、props の型ごとに、それに当てはまるものだけを受け取れます。

- `Prepend()` は、新しい項目を、クライアントが持っている項目の前に置きます。
- `DeepMerge()` は、どの深さのオブジェクトも、その中のリストもマージします。
- `MatchOn("id")` は、2 つの項目が同じ項目であることを決めるキーを示します。これで、新しいほうが古いほうを、その位置で置き換えます。項目が `data` にあるなら `"data.id"` です。
- `AppendAt("data")` は、ページネーションされたリストの `data` のように、その props の中のパスでマージします。`PrependAt` は、新しい項目を先頭に置きます。

`router.reload({ reset: ['posts'] })` のようにクライアントがリセットする props は、マージの印なしで送られるので、クライアントは持っているものを置き換えます。

`Scroll` は、Inertia の `<InfiniteScroll>` のための、リストの 1 ページです。`<InfiniteScroll>` は、リストがスクロールされるにつれて、そのページより後ろのページや前のページを求めます。`examples/inertia` は、投稿を次のようにページに分けています。

```go
type PostsIndexProps struct {
	Posts inertia.ScrollProp[Post] `json:"posts"`
}

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{
		Posts: inertia.Scroll(func() ([]Post, inertia.Paging, error) {
			page, err := tug.Paginate(c, 10, store.CountPosts, store.Posts)
			return page.Data, page.Paging(), err
		}).MatchOn("id"),
	})
}
```

この関数は、クライアントが `page` クエリパラメーターで求めるページと、そのページがどこに位置するかを返します。[`tug.Paginate`](#ページネーション) はその両方を計算します。番号で数えるページなら `inertia.PageNumbers(page, more)` が位置を示し、カーソルなら、カーソルの `inertia.Paging` がそれを示します。位置がなければ nil で、別のクエリパラメーターを使うなら `PageName` を渡します。この props は `{"data": [...]}` として送られ、その位置は `<InfiniteScroll data="posts">` のために `scrollProps` に入ります。マージは `data` で行われ、後ろのページなら末尾に、前のページなら先頭に加えられます。`.MatchOn("id")` は、2 つのページが両方とも持っている項目が二重に表示されるのを防ぎます。`.Defer()` はこのリストを最初の読み込みから外し、リセットすればリストは最初から始まります。

## ページネーション

```go
type PostsArchiveProps struct {
	Posts tug.Paginated[Post] `json:"posts"`
}

func archive(c *tug.Ctx) error {
	posts, err := tug.Paginate(c, 20, store.CountPosts, store.Posts)
	if err != nil {
		return err
	}
	return PostsArchive.Render(c, PostsArchiveProps{Posts: posts})
}

// アプリ自身のクエリ。tug に SQL はありません。
func (s *Store) CountPosts() (n int, err error) {
	err = s.db.QueryRow("SELECT count(*) FROM posts").Scan(&n)
	return n, err
}

func (s *Store) Posts(limit, offset int) ([]Post, error) {
	rows, err := s.db.Query("SELECT id, title FROM posts ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	// ... そして各行を posts にスキャンする
}
```

`tug.Paginate(c, perPage, count, fetch)` は、`?page` が求めるリストの 1 ページです。`count` は項目が全部で何件あるかを返し、`fetch` は、渡された limit と offset で 1 ページ分の項目を取得します。これらは、SQL の `LIMIT` と `OFFSET` が受け取るとおりの値です。`tug.Paginated[T]` が、そのページと、そのページがどこに位置するかを表します。キーは Laravel のページネーターが書き出すものと同じなので、Laravel 向けに書かれたページャーでもそのまま読めます。

| キー | 内容 |
|-----|------------|
| `data` | そのページの項目。なければ `[]`。 |
| `current_page`、`last_page` | そのページの番号と、最後のページの番号。項目のないリストでは 1。 |
| `per_page`、`total` | 1 ページの件数と、リスト全体の件数。 |
| `from`、`to` | そのページの最初と最後の項目が、リストの何件目にあたるか（1 から数えます）。項目のないページでは `null`。 |
| `first_page_url`、`last_page_url`、`prev_page_url`、`next_page_url` | それらのページへのリンク。後ろの 2 つは、そのページがなければ `null`。 |
| `path` | クエリを除いた、リストのパス。 |
| `links` | ページャーのリンク。このページの前後の各ページについて `{url, label, active}` が並び、省かれたページは、URL のない `"..."` になります。 |

リンクはパスで、リストが表示されたときのクエリをそのまま持ち、ページの番号だけが変わります。これで、絞り込みや並び順もそのまま引き継がれます。`/posts?page=3&status=draft` のようになります。`links` には、ページが 14 未満ならすべてのページが、そうでなければ Laravel と同じように、最初の 2 ページ、最後の 2 ページ、そしてこのページの両側 3 ページずつが入ります。Laravel と違うのは、「Previous」と「Next」が入らないことです。それらは、ページが HTML として表示しなければならない HTML の実体参照だからです。これらにあたるのは `prev_page_url` と `next_page_url` です。React のページャーは、`examples/inertia` のように書きます。

```tsx
<nav aria-label="Pages">
  {posts.prev_page_url && <Link href={posts.prev_page_url}>Previous</Link>}
  {posts.links.map((link, i) =>
    link.url === null ? (
      <span key={i}>{link.label}</span>
    ) : (
      <Link key={i} href={link.url} aria-current={link.active ? 'page' : undefined}>
        {link.label}
      </Link>
    ),
  )}
  {posts.next_page_url && <Link href={posts.next_page_url}>Next</Link>}
</nav>
```

数値ではないページや、1 未満のページは、Laravel と同じく最初のページになります。最後のページより後ろのページは、404 ではなく、ページャーのための `last_page` を持つ空のページです。リストは、2 回の訪問の間に縮むことがあるからです。`count` が先に動くので、最後のページよりどれだけ後ろであっても、項目のないページのために `fetch` が呼ばれることはありません。1 ページの件数は、アプリだけが決めます。クライアントがこれを選べるなら、データベースが読む量をクライアントが選べてしまいます。

件数を数えることが向かないリストのために、さらに 2 つあります。

- `tug.SimplePaginate(c, perPage, fetch)` は `tug.SimplePaginated[T]` を返し、訪問ごとに数えるには長すぎるリストのためのものです。次のページがあるかを知るために、`fetch` は 1 ページより 1 件多く求められます。そのページには `last_page`、`total`、`links` がなく、代わりに `current_page_url` があります。
- `tug.CursorPaginate(c, perPage, fetch, cursor)` は `tug.CursorPaginated[T]` を返し、フィードのように、読んでいる間にも項目が増えたり消えたりするリストのためのものです。`cursor` は、クエリの並び順の中でその項目がどこに位置するかを表す、時刻と ID のようなアプリ自身の値です。`fetch` は、最後の項目のカーソルより後ろの項目を取得し、最初のページでは `nil` を受け取ります。次のページへのリンクが、`?cursor` として、base64url の JSON でそのカーソルを運び、`data`、`next_cursor`、`next_page_url` が入ります。Laravel のものと同じく、カーソルには署名がありません。カーソルはどこから始めるかを示すだけで、作り出されたカーソルは、そのクエリがそのページに見せる範囲の中の、別のどこかから始まります。デコードできないカーソルは、最初のページになります。カーソルは前へ進むものです。あるカーソルより前のページは、クエリを逆向きに実行することになり、それはアプリが書くことです。

```go
type PostCursor struct {
	At time.Time `json:"at"`
	ID int64     `json:"id"`
}

feed, err := tug.CursorPaginate(c, 20,
	func(after *PostCursor, limit int) ([]Post, error) { return store.PostsAfter(after, limit) },
	func(p Post) PostCursor { return PostCursor{At: p.CreatedAt, ID: p.ID} })
```

どのページの `Paging()` も、上で見たとおり、`inertia.Scroll` のためにそのページの位置を表します。ですから、1 つのクエリが、番号で数えるページにも `<InfiniteScroll>` にも同じように使えます。`tug.PageName("comments_page")` は、1 つのページにある 2 つ目のリストのために、別のクエリパラメーターを読み、リンクにもそれを使い、1 つ目のリストのパラメーターはそのままにします。tug gen は、どの種類も、ジェネリックな構造体を書き出すときと同じように `Paginated_Post` として書き出すので、件数を持たないページの TypeScript には `total` がありません。

`QUERY` がレンダリングしたページ（[QUERY がレンダリングするページ](#query-がレンダリングするページ)）では、クライアントは再読み込みのデータをボディで送り、無限スクロールの次のページもその中に入ります。そのため、ページネーターは `page` と `cursor` を、まずボディから、次にクエリから読みます。そうしたページのリンクは `?page=2` という GET のリンクで、検索が送ったものを持たずに移動してしまいます。そこで、そのページャーは代わりに `router.reload({ data: { page } })` でページを求めます。`examples/inertia` のアーカイブも、検索された後はそうしています。

## 一度だけの props

```go
func checkout(c *tug.Ctx) error {
	return c.Inertia("Checkout", tug.Props{
		"plans":     inertia.Once(store.Plans),
		"countries": inertia.Once(store.Countries, inertia.Until(time.Now().Add(24*time.Hour))),
	})
}
```

一度だけの props は、国の一覧のように、クライアントが一度受け取ったら、ページをまたいで持ち続ける props です。クライアントは訪問ごとに、自分が持っているものを挙げ、ページはそれらを計算せず、送りもしません。もう一度送られるのは、`Until` が渡した時刻で期限が切れたとき、その元になるデータが変わった後などに `Fresh(true)` で強制したとき、そして部分的な再読み込みがそれを求めたときです。`As("countries")` は、クライアントがそれを何として保持するかを、パスとは別の名前で示します。これで、props の名前が違うページでも、1 つの写しを共有できます。`.Once(...)` は、`Defer`、`Optional`、`Merge` の props でも同じオプションを受け取ります。クライアントが持っている、一度だけの遅延 props は、もう一度取得されることはありません。

## 部分的な再読み込み

部分的な再読み込みは、`router.reload({ only: ['stats'] })` のように、ページの props の一部をもう一度求めます。再読み込みは、ページのコンポーネントと、`only` で求める props か、`except` で求めない props を示します。別のコンポーネントを示す再読み込みには、ページ全体が返ります。パスは、どちらの指定でも入れ子の props の中に届きます。[Props](#props) の `DashboardProps` を例にすると、次のようになります。

- `only: ['stats']` は `stats` の全体を取得します。
- `only: ['stats.visits']` は、`visits` と `total` が入った `stats` を取得し、`sales` は入りません。`stats` は途中にあるので、丸ごと送られるのではなく、中を見られます。
- `except: ['stats.sales']` は、ページの残りを取得します。
- `only: ['user.name']` は、`User` がデータなので、`user` の全体を取得します。

`errors` と、トップレベルの `Always` の props は、求められていても求められていなくても送られます。マップや構造体の中にある `Always` の props は、上の `total` のように、再読み込みがそこまで届いたときに送られます。props の関数が返したものは丸ごと送られ、マージと一度だけの props のメタデータは、求められた props にだけ付き、途中にある props には付きません。

## ライブ props

```go
func dashboard(c *tug.Ctx) error {
	return c.Inertia("Dashboard", tug.Props{
		// このブラウザーでも別のブラウザーでも、投稿が作成、変更、削除された
		// ときにもう一度数え直します。
		"stats": inertia.Defer(store.Stats).Live(inertia.On("/posts/events", "created", "updated", "deleted")),
		"bell":  inertia.Lazy(unread).Live(inertia.On("/broadcasts", "notification"), inertia.Throttle(5*time.Second)),
	})
}
```

ライブ props は、Inertia 3.11 以降、イベントが届いたときにクライアントが再読み込みする props です。その再読み込みは、そのイベントが関わる props についての、1 回のリクエストでの部分的な再読み込みで、`router.reload({ only })` が作るものと同じです。`.Live(...)` は、`Lazy`、`Always`、`Defer`、`Once`、`Optional` の props をライブにします。props の型はそのままで、その TypeScript も変わりません。

- `inertia.On(url, events...)` は、`c.Events` でイベントを送るアプリのルートを、`/broadcasts` のようなパスか、ルート名から組み立てたパスで示し、そのルートで届く、その props を再読み込みするイベントを挙げます。どのページのルートも誰がそのページを見てよいかを決めるのと同じように、このルートも誰がそれを購読してよいかを決めます（[ブロードキャスト](../broadcasting.md#who-may-listen)）。1 つの props が、複数のルートを購読することもできます。
- `inertia.Throttle(d)` は、イベントがどれだけ頻繁に届いても、その props を `d` に 1 回までしか再読み込みしません。クライアント自身のデフォルトは 1 秒で、`0` なら届くたびに再読み込みします。
- ライブな遅延 props が再読み込みされるのは、クライアントがそれを受け取った後です。`Optional` の props も、部分的な再読み込みがそれを求めた後に再読み込みされます。クライアントは、まだ読み込んでいない props を求めません。
- マージする props はライブにできません。再読み込みのたびに、その全体がもう一度加えられてしまうからです。`Merge` と `Scroll` に `Live` はなく、その両方になる遅延 props はパニックを起こします。

ページオブジェクトの `liveProps` は、各ライブ props をそのパスで挙げ、そのルートとイベントも示します。部分的な再読み込みではないレスポンスは、送らなかったものも含めてすべてを挙げ、部分的な再読み込みは、計算したものを挙げます。クライアントは、tug gen が書き出すトランスポートである `resources/js/tug/live.ts` を通じてそれらのルートを購読します。スターターの `createInertiaApp` は、これを受け取ります。

```tsx
import { live } from '@/tug/live'

createInertiaApp({
  live,
  // ...
})
```

- `EventSource` はルートごとに 1 つで、ページの props がそのルートで待ち受けるすべてのイベントが、それを共有します。最初のイベントの購読とともに開かれ、最後の購読が外れるとともに閉じられます。別のページへの訪問は、それらの購読を外します。
- デプロイでアプリが再起動したときのように接続が切れると、ブラウザーはもう一度接続します。クライアントはそのときすべてのライブ props を再読み込みします。受け取れなかったイベントのためです。
- どのページも、自分で作った ID による、それ自身のソケットです。クライアントは、`inertia.ToOthers` のために、この ID を各リクエストで `X-Socket-Id` として送ります（[ブロードキャスト](../broadcasting.md#values-and-the-others)）。
- フォームの送信のように、そのページ自身の訪問が処理中の間は、ライブ props は再読み込みされません。その間に届いたイベントは、訪問が終わるのを待ち、それより前のイベントのためにクライアントがすでに予定していた再読み込みは破棄されます。訪問の応答が、ページを新しく持ってくるからです。イベントが伝える変化は、その訪問自身によるもので、コミットの時点で公開され、応答が返る前に届くことがあります。そのときの再読み込みは、新しいパスワードでのログインのように、その変化が置き換えた Cookie を付けて送られてしまい、その応答は訪問の応答より後に返るので、古い Cookie を書き戻してしまいます。

ページの props に関わるイベントが届くと、クライアントは自身の `live` イベントを発火し、その props、ルート、イベントの名前とデータを渡します。`false` を返すリスナーは、再読み込みを行いません。認証スターターのメールアドレス確認のページは、代わりにページ全体を再読み込みし、そのハンドラーはダッシュボードで応答します。

```tsx
useEffect(
  () =>
    router.on('live', (event) => {
      if (event.detail.event !== 'verified') return
      router.reload()
      return false
    }),
  [],
)
```

`useProp('stats')` は、その props が取得中かどうかを示します。再読み込み中であることを表示するページのためのものです。

## `QUERY` がレンダリングするページ

```go
app.Get("/posts", posts.archive).Name("posts.archive")
app.Query("/posts", posts.archive).Name("posts.search").Takes(SearchInput{})
```

```tsx
<Form<Inputs['posts.search']> action={form('posts.search')}>
  <input name="term" />
  <button type="submit">Search</button>
</Form>
```

`QUERY` は、Inertia 3.10 以降使える、GET と同じく安全で、データをボディに入れて送るリクエストです。クエリ文字列には大きすぎる、あるいは入れ子が深すぎる検索や絞り込みのためのものです。`router.query(url, data)`、`<Form method="query">`、`<Link method="query">` がこれを、JSON として、またファイルを含むなら multipart のフォームとして送ります。`Router.Query` はそのルートを追加し、そのハンドラーは、POST のボディと同じようにボディをバインドします（[フォーム](../forms.md#a-search-by-query)）。

- ページの URL は、GET のときと同じそのパスで、検索の内容は入りません。クライアントは、そのページをレンダリングしたボディを保持し、ページの再読み込みをすべて、そのボディを付けた `QUERY` として送ります。部分的な再読み込み、遅延 props、ポーリング、無限スクロール、ライブ props のどれも同じです。
- 再表示、ほかの場所からのリンク、そしてクライアントがボディを保持しない、multipart のフォームがレンダリングしたページの再読み込みは、ボディなしの GET でページを求めます。そのパスは、別のルートとして GET も受け付けます。上の `posts.archive` が、同じハンドラーで、すべての投稿を返して応答します。
- `QUERY` の後のリダイレクトは 303 で、クライアントはこれを GET でたどります。ブラウザーなら、同じ `QUERY` で送り直すところです。Inertia のミドルウェアは 302 を 303 に変え、`c.Redirect` も 303 を書きます。
- 別のビルドのための 409 は、プロトコルのとおり、GET にだけ返します。`QUERY` のリダイレクトの後の GET が、それを受け取ります。

## 共有 props

認証スターター（`tug new -auth`）は、次のものをすべてのページと共有します。

```go
// Auth は、すべてのページが共有する auth の props です。ログインしている
// ユーザー、ゲストなら null です。
type Auth struct {
	User *User `json:"user"`
}

pages.Share("appName", appName)
pages.Share("auth", Auth{})  // ゲストの値であり、tug gen が型を知る手段
pages.ShareFunc(a.shareAuth) // リクエストごとの inertia.Props{"auth": Auth{User: u}}
```

`Share` は、すべてのページに 1 つの値を渡します。`ShareFunc` は、エラーページも含めたすべてのページに、ログインしているユーザーのような、リクエストごとに計算される props を渡します。計算にコストのかかるものは `Lazy` にできるので、それを求めない部分的な再読み込みでは、その計算が行われません。どちらも、アプリがリクエストを処理し始める前の、セットアップのためのものです。tug gen は、`Share` で共有された props の TypeScript を `SharedProps` に書き出します。これは、どのページの `PageProps` にも含まれます。リクエストごとに計算される props には、tug gen が見られる型がないので、スターターは同じ型の最初の値を共有しています。そのため、`auth.user` はどのページでも `User | null` になります（詳しくは [typescript.md](../typescript.md)）。

ミドルウェアは、コンテキストを通じて、1 つのリクエストのページと props を共有します。

```go
// withTeam は、その下のすべてのページとチームを共有します。
func withTeam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithProps(r.Context(), inertia.Props{"team": store.Team(r)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

ページ自身の props は、同じ名前の共有 props より優先されます。共有 props の中では、後から渡されるものほど、そのリクエストについて多くを知っています。`WithProps` は `ShareFunc` より、`ShareFunc` は `Share` より優先され、それぞれ後の呼び出しが前の呼び出しより優先されます。App 自身のミドルウェアはセッションのミドルウェアの外側で動くので、セッションを必要とするミドルウェアは、グループかルートに付けます（[routing.md](routing.md)）。

## ページの head

ページの `<Head>` は、スクリプトが実行された後に、ブラウザーでそのページのタイトルを設定します。検索エンジンのクローラーや、Slack や iMessage のようにリンクのプレビューを作るアプリは、HTML を読むだけでスクリプトを実行しないので、どのページでもルートテンプレートのタイトルを見ることになります。ハンドラーは、ページの `<head>` の要素を Go から渡せます。

```go
func show(c *tug.Ctx) error {
	post, err := store.Find(c.Param("id"))
	if err != nil {
		return err
	}
	canonical, err := c.AbsoluteURL("posts.show", post.ID)
	if err != nil {
		return err
	}
	c.Head(
		inertia.Title(post.Title),
		inertia.Meta("description", post.Summary),
		inertia.Property("og:image", post.ImageURL),
		inertia.Link("canonical", canonical),
	)
	return PostsShow.Render(c, PostsShowProps{Post: post})
}
```

`inertia.Title` はそのページのタイトルです。`inertia.Meta` は、description のような、名前で指定する meta タグ、`inertia.Property` は、リンクのプレビューの元になる Open Graph のような、property で指定する meta タグ、そして `inertia.Link` は、canonical のような、rel で指定するリンクです。これらはページの `head` props として送られ、Inertia のクライアントは、`serverHead` オプションが有効なら、これらを文書の head に保ちます。スターターの `resources/js/inertia.tsx` は、次のようにそれを有効にしています。

```ts
createInertiaApp({
  title: (title) => (title ? `${title} · blog` : 'blog'),
  serverHead: true,
  // ...
})
```

初回訪問の HTML では、ルートテンプレート自身のタイトルより前に、`{{ .InertiaHead }}` を通じて次のように書き出されます。

```html
<title>Hello, tug · blog</title>
<meta data-inertia="description" name="description" content="Pages rendered by React, with props from Go handlers.">
```

ここでのタイトルは `inertia.Config.Title` によるもので、クライアントのコールバックと同じように表示します。

```go
// pageTitle は、resources/js/inertia.tsx がブラウザーで表示するのと
// 同じように、ページのタイトルを表示します。
func pageTitle(title string) string {
	if title == "" {
		return "blog"
	}
	return title + " · blog"
}
```

- **エスケープされます。** クライアントは `head` props の文字列を HTML としてページに入れるので、tug は各要素を、その部品から自分で書き出します。部品はそれぞれ、`html/template` がテキストをエスケープするのと同じようにエスケープされ、アプリから HTML を受け取ることはありません。投稿の文章がスクリプトになることはできません。検索エンジンとプレビューが読むのは、タイトル、meta タグ、リンクです。JSON-LD の構造化データのようなスクリプトは、その 1 つではありません。
- **キーが付きます。** 各要素は、そのキーを `data-inertia` として持ちます。キーは、`title`、meta タグの name か property、リンクの rel です。クライアントはページからページへ、このキーで要素を対応付け、同じ `head-key` を持つページ自身の `<Head>` の要素は、サーバーのものより優先されます。要素は、同じキーの前の要素を置き換えるので、ミドルウェアが `inertia.WithHead` ですべてのページにサイト共通のものを渡し、ハンドラーのものがそれを置き換える、という使い方ができます。`Key` は、2 つ目の `og:image` のように必要なときに、要素に独自のキーを与えます。初回訪問のタイトルにキーはありません。React と Vue のアダプターは、キーのないタイトルを、同じ内容の自分のタイトルで置き換えます。また、Svelte は文書のタイトルをそこにある最初の `<title>` に入れるので、キーの付いたタイトルは、文書のタイトルごと取り去られてしまいます。
- **タイトルはクライアントと同じように表示します。** クライアントは、`<Head title>` を表示するのと同じく、`title` コールバックを通じてタイトルを表示します。スクリプトが実行されていない初回訪問の HTML では、`inertia.Config.Title` を通じて表示し、スターターの `pageTitle` も同じように、`Hello, tug · blog` と表示します。この 2 つを一致させておくのは、アプリの役目です。
- **Svelte のタイトルは `Head.svelte` から来ます。** Svelte は、文書のタイトルを、そこにある最初の `<title>` で自分で設定します。そして Svelte のアダプターは、訪問がそのページを離れるときに、サーバーから来たタイトルを、文書のタイトルごと取り去ってしまいます。そのため、Svelte のスターターの `serverHead` はタイトルを除く関数で、トップページも含めてどのページも、タイトルを `Head.svelte` から得ます。初回訪問の HTML では、`pageTitle` がそれを表示します。
- **ページ自身のものです。** `head` は共有 props ではありません。共有 props なら、次のページへ移る訪問にそのまま引き継がれてしまいます。`head` という名前のページ自身の props があれば、それが優先され、その HTML には tug のものが入りません。部分的な再読み込みは、それを求めない限り `head` を送りません。クライアントは、同じページの再読み込みでは head をそのまま保ち、訪問が別の URL へ移るときと戻るときに、それを合わせるからです。エラーページの head は、ミドルウェアが渡したもので、本来レンダリングするつもりだったページにハンドラーが渡したものではありません。
- **SSR のとき。** サーバーでレンダリングされたページには、クライアントのコードが置いた head がすでに含まれているので、tug は何も書き出しません。SSR がレンダリングしなかったページには、tug のものが書き出されます（[ssr.md](../ssr.md)）。

```go
// siteHead は、すべてのページにサイトのカードを渡します。ページ自身のものが置き換えます。
func siteHead(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithHead(r.Context(), inertia.Property("og:image", "https://example.com/card.png"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

## リダイレクトと訪問

`c.Redirect(to)` は、GET か HEAD の後なら 302、それ以外の後なら 303 で応答します。303 なら、ブラウザーも Inertia も、PUT、PATCH、DELETE の後に GET でたどります。302 では、同じメソッドが繰り返されることがあります。Inertia のクライアント向けには、ミドルウェアも、PUT、PATCH、DELETE の後の 302 を 303 に変えます。自分でリダイレクトを書くハンドラーのためです。フラッシュデータも一緒に運ばれます（[forms.md](../forms.md)）。

クライアントの XHR はリダイレクトをたどり、その先に Inertia のページがあることを期待します。ブラウザーをほかのサイトへ、あるいは Inertia のページではないアプリのページへ送るには、`c.Location(url)` を使います。これは、その URL を丸ごと読み込ませます。Inertia のクライアントには、`X-Inertia-Location` に URL が入った 409 が返り、それ以外のリクエストにはリダイレクトが返ります。フラッシュデータもこれと一緒に運ばれ、ブラウザーに次に表示されるアプリのページ、つまり読み込むページか、ほかのサイトから戻ってきたページに渡されます。`inertia.Location(w, r, url)` は、net/http のどのハンドラーでも同じことを行います。セッションを知らないので、フラッシュデータは運びません。

Inertia のクライアントからの訪問には、応答としてページ、リダイレクト、`Location` のいずれかが必要です。何も書かずに nil を返したハンドラーは、net/http のとおり、ボディのない 200 で応答します。クライアントは、Inertia のものではない応答をすべてそうするように、これを空のダイアログとしてしか表示できません。`return c.RedirectBack()` なら、訪問の送り元のページへ、その props を新しくして戻ります。

### 新しいビルド

デプロイの後も、ページを開いているブラウザーは古いフロントエンドを動かし続け、訪問ごとにそのバージョンを `X-Inertia-Version` で送ります。アプリの `Version` とは別のビルドから来た GET には、ハンドラーが動く前に、`X-Inertia-Location` に自分自身の URL が入った 409 が返り、クライアントはその URL を丸ごと、新しいビルドも一緒に読み込みます。古いビルドから送られたフォームは、そのまま通ります。その後の GET で再読み込みが起こり、フラッシュデータはそれを待ちます。この URL はパスです。プロトコルの例では完全な URL になっていますが、TLS を終端するプロキシの背後では、完全な URL にするとスキームを推測することになってしまうからです。

### フラグメント

`#fragment` の付いた URL へのリダイレクトは、`X-Inertia-Redirect` にその URL が入った 409 として Inertia のクライアントに届き、クライアントは自分でその訪問を行います。XHR がリダイレクトをたどると、フラグメントが失われてしまうからです。プリフェッチのリダイレクトは、そのままにします。リダイレクトの前に呼ぶ `c.PreserveFragment()` は、その逆の働きをします。その後のページがクライアントに、その訪問が持っていたフラグメントを保つよう伝えるので、`/posts/1#comments` から送られたコメントは、コメントの位置に戻ってきます。フラッシュデータと同じく、これには `Config.Session` が必要です。

## ダウンロードとイベント

ダウンロードは、Inertia の `<Link>` ではなく、ただのリンク、`<a href>` にします。`<Link>` の訪問はページを求め、それ以外のものはダイアログで表示してしまいます。ブラウザーは、`Content-Disposition` が示すとおりにファイルを保存し、そのページにとどまります。

```tsx
<a href={route('posts.export')}>Download as CSV</a>
```

ページは、インポートの進み具合のように、サーバーでの処理を、`c.Events` のルートにつないだ `EventSource` で追いかけ（[ルーティング](routing.md#イベント)）、その処理が変えた props を Inertia の `router.reload` で再読み込みします。

```tsx
useEffect(() => {
  const events = new EventSource(route('imports.progress', { id }))
  events.addEventListener('progress', (e) => setDone(JSON.parse(e.data).done))
  events.addEventListener('done', () => {
    events.close() // そうしないと、ストリームが終わったときと同じようにもう一度接続する
    router.reload({ only: ['posts'] })
  })
  return () => events.close()
}, [id])
```

別の場所で、別の人によって、別のインスタンスで行われた変更は、`broadcast` パッケージを通じてページに届きます（[ブロードキャスト](../broadcasting.md)）。`c.Events` のルートがそれを送り出し、ライブ props がそれを購読します。クライアントは、その変更のイベントが届くとその props を再読み込みします（[ライブ props](#ライブ-props)）。

`examples/inertia` のアーカイブは、`c.StreamDownload` で 1 行ずつ作る CSV として投稿を提供し、その投稿のページをライブ props にしているので、別のブラウザーで投稿が作成、変更、削除されると更新されます。

## エラーページ

スターターが `"Error"` を設定しているように `Config.ErrorPage` が設定されていると、デフォルトの `ErrorHandler` は、エラーをそのページとして、それぞれのステータスとともに表示します。ハンドラーからの `tug.NewHTTPError(http.StatusNotFound, "post not found")`、どのルートも受け付けないリクエストの 404 か 405、そして 500 がそうです。このページは、共有 props と、`status` と `message` を持つ `tug.ErrorPageProps` を受け取ります。tug gen がその TypeScript を書き出すので、スターターの `resources/js/pages/Error.tsx` は `PageProps<'Error'>` を受け取ります。

ブラウザーと Inertia のクライアントにはこのページが返り、`Accept` ヘッダーが JSON を最優先で求める API クライアントには `{"message":"post not found"}` が返ります。`*tug.HTTPError` ではないエラーは、メッセージが「Internal Server Error」の 500 になり、詳細はログに残ります。`Config.Debug` が有効なとき（`APP_DEBUG=true`）は、代わりに 500 が専用のページでその詳細を表示し、Inertia のクライアントはそれをモーダルで表示します（[デバッグ中](routing.md#デバッグ中)）。エラーページがなければ、エラーはプレーンテキストになり、Inertia のクライアントはそれをダイアログで表示します。

このページは `pages.RenderStatus(w, r, code, component, props)` でレンダリングされます。これは、別のステータスで行う `Render` です。クライアントは、ステータスが何であっても Inertia のレスポンスを表示します。独自の `Config.ErrorHandler` も、これを使えます。ハンドラーから `c.Response()` と `c.Request()` を渡して呼ぶと、`c.Inertia` がページに渡すフラッシュデータとバリデーションエラーなしでレンダリングされるので、エラーのステータスで応答するには `*tug.HTTPError` を返してください。

## 履歴の暗号化

クライアントは、表示した各ページを、props も含めてブラウザーの履歴に保持します。`inertia.Config` で `EncryptHistory: true` にすると、クライアントはそれらを暗号化するので、セッションが終わった後に読み返されることはありません。暗号化には `window.crypto.subtle` を使います。ブラウザーがこれを提供するのは HTTPS と localhost だけなので、それ以外では、クライアントはコンソールに警告を出し、ページを暗号化せずに保持します。`inertia.WithEncryptHistory(ctx, on)` は、`Config` の設定にかかわらず、1 つのリクエストについてこれを有効または無効にします。上の `withTeam` のようなミドルウェアで、ページのグループに対して使います。

`c.ClearHistory()` は、次に表示されるページに、暗号化した履歴を消すようクライアントへ伝えさせます。ログアウトのときにそうすべきです。クライアントは鍵を変えるので、暗号化したページは読めなくなり、そのページに戻ると、ページはもう一度取得されます。フラッシュデータと同じく、これはリダイレクトの後のページに届きます。`encryptHistory` と `clearHistory` は、true のときだけページオブジェクトに入ります。

## Vite

`vite.New` は `vite.Config` を受け取ります。`Build` は、`.vite/manifest.json` を含む Vite のビルドの出力です。スターターでは、`main.go` が埋め込む `public/` ディレクトリの中の `public/build` なので、`tug build` が作るバイナリにフロントエンドが入ります（[deployment.md](../deployment.md)）。`Base` は、ビルドを配信する URL のパスで、設定しなければ `/build/` です。これは、`vite.config.ts` が `vite build` に渡す `base` と同じでなければなりません。`HotFile` は、開発サーバーが動いている間、自分の URL を書き込むファイルです。

`vite` は、最初にページの nonce を、次に、`vite.config.ts` が入力として挙げているエントリを受け取ります。`viteReactRefresh` は nonce だけを受け取ります。nonce より前に書かれたテンプレート、つまり最初の引数がエントリであるテンプレートは、まず `.Nonce` を渡すよう伝えるエラーになります。

ホットファイルがある間、`vite` は各エントリを、ホットリロードを行う開発サーバーのクライアントの後に、開発サーバーから読み込みます。また、`viteReactRefresh` は、`@vitejs/plugin-react` が必要とするプリアンブルを加えます。Vue と Svelte のプラグインはこれを必要としないので、それらのアプリのルートテンプレートにはこれがありません。スターターの `vite.config.ts` にあるプラグインが、開発サーバーの起動時に `public/hot` を書き込み、停止時に削除します。`tug dev` はその両方を実行します（[cli.md](../cli.md)）。このファイルはレンダリングのたびに読まれるので、ページは再起動なしで切り替わります。きれいに終了しなかった Vite が残した `public/hot` は、存在しない開発サーバーをページに指し示します。削除してください。

ホットファイルがなければ、タグはビルドのマニフェストから作られます。各エントリのスクリプト、その CSS と、そのエントリが import するチャンクの CSS、そしてそれらのチャンクごとの `modulepreload` で、スクリプトとプリロードには nonce が付きます。マニフェストにないエントリは、そのエントリを挙げるエラーになり、ビルドがまったくない場合も同じで、そのときの初回訪問は 500 になります。`assets.Version()` はマニフェストのハッシュで、ビルドの前は `""` です。ビルドごとに専用のマニフェストがあるので、これが `inertia.Config.Version` が求める値です。

`ServeHTTP` は、`Base` の下でビルドを配信し、スターターは `app.Get("/build/{path...}", tug.WrapHandler(assets))` でそのルートを追加します。Vite が `assets/` に書き出すファイルは、その内容のハッシュで名前が付くので、`Cache-Control: public, max-age=31536000, immutable` を付けて 1 年間キャッシュさせます。マニフェストと、ドットで始まる名前のファイルは配信しません。

圧縮が効く種類のファイルは、`Accept-Encoding` がそれを受け付けるブラウザーには `Content-Encoding: gzip` を付けて gzip で送り、受け付けないブラウザーにはそのまま送ります。どちらにも `Vary: Accept-Encoding` を付けます。アプリはバイナリ 1 つで、送るものを圧縮する Web サーバーが前段にないからです。各ファイルは、最初に求められたときに圧縮され、そのまま保持されます。認証スターターのビルドは、スクリプトとスタイルが 640 KB で、205 KB として送られ、圧縮にかかるのは、起動ごとに 1 回の 24 ms です。JavaScript、CSS、SVG、JSON、HTML、プレーンテキスト、ソースマップ、WebAssembly、TTF と OTF のフォントは圧縮します。画像、WOFF のフォント、音声、動画は、その形式自体が圧縮されているのでそのまま送り、gzip で小さくならないファイルも同じです。範囲リクエストは、送るバイトに対するものです。

アプリの Vite の圧縮プラグインが書き出す `name.br` と `name.gz` のように、ビルドの中でファイルの隣にその圧縮済みの写しがあれば、そちらが優先され、gzip より Brotli が先です。Brotli なら、スターターのビルドは 178 KB になりますが、Go の標準ライブラリにはそのエンコーダーがないので、追加するのはアプリの役目です。ページと JSON は圧縮しません。[deployment.md](../deployment.md#compression) を参照してください。

## DevTools

[Inertia の DevTools](https://inertiajs.com/docs/v3/advanced/devtools) は Chrome と Firefox のブラウザー拡張で、ブラウザーの開発者ツールにあるそのパネルは、ページのリクエストを 1 つずつ一覧表示します。クライアントが行ったことと、その隣に、tug がリクエストごとに残す記録から、アプリがそのレスポンスについて示すことが並びます。各記録にあるのは、ルートのパスと名前、応答したアプリの関数と、その関数が定義されている場所、ページがレンダリングされた場所と、コンポーネントのファイル（tug は、スターターがページを置く `resources/js/pages` でこれを探します。パネルがエディターを開くリンクのためです）、各 props のパス、クライアントが受け取ったとおりのその値、`defer` や `merge` といったその種類、共有されたものかどうかとその場所、そしてリクエストとレスポンスのヘッダーとボディ、ステータス、アプリがかけた時間です。パネルが種類で絞り込めるよう、各リクエストにはその種類の名前が付きます。初回訪問、訪問、部分的な再読み込み、遅延 props の取得、ポーリング、プリフェッチ、Precognition のチェック、そして `EventSource` のような、ただの HTTP です。

`Config.DevTools` がこれを有効にし、`tug.ConfigFromEnv` は、`tug dev` が設定する `TUG_DEV` からこれを読みます（[cli.md](../cli.md)）。ですから、`tug new` が作るアプリでは、`tug dev` のもとでこれが有効になり、`tug build` が作るバイナリでは決して有効になりません。記録は、リクエストが送ったものを保持するからです。無効なときは、その処理も応答も一切ありません。

記録は `.tug/devtools` のファイルで、1 件ごとに 1 つのファイルなので、`tug dev` がアプリをビルドし直しても残ります。ブラウザーのタブごとに新しい 100 件が残り、1 日より古いものは残りません。パネルは、`/_inertia/devtools/entries` で新しいものから順にそれらを読み、各記録を `/_inertia/devtools/entries/{id}` で読みます。App はこれらに自身のミドルウェアより先に応答するので、これらはそのログに残らず、セッションが次のページのために保持しているフラッシュデータを消費することもありません。レスポンスは、自分の記録を `X-Inertia-Devtools-Id` で示し、初回訪問のページは `<script data-inertia-devtools-id type="application/json">` で示します。これはデータであって決して実行されないので、Content-Security-Policy はこれをそのままにします。

秘密の値は `[REDACTED]` として残ります。`password`、`password_confirmation`、`current_password`、`token`、`access_token`、`refresh_token`、`secret`、`client_secret`、`api_key`、`recovery_codes` というキーの値は、props とボディのどの深さにあっても、また URL のクエリにあっても、大文字小文字を問わず、`accessToken` や `client-secret` のようにアンダースコアがあってもなくても、こうなります。ヘッダーの `Cookie`、`Set-Cookie`、`Authorization`、`Proxy-Authorization`、`X-XSRF-Token`、`X-CSRF-Token` も同じです。ボディは、テキストであれば 256,000 バイトまで残ります。JSON とフォームはその値として、ページはそのページオブジェクトとして、multipart のフォームはそのフィールドとして残り、ファイルは名前、サイズ、種類として残って、そのバイトは決して残りません。それ以外は、理由を示して残しません。`c.Events` が送るようなストリーム、テキストではないかそれより大きいボディ、そして HTML のフォームや `fetch` のように、Inertia のクライアントから来たのではない書き込みのボディです。

応答した関数は、ページをレンダリングしたかリダイレクトしたときはハンドラーで、認証スターターの `usersOnly` がゲストをログインへリダイレクトするように、ハンドラーに代わって応答したときは、そのルートのラッパーです。名前は Go が付けるとおりのもので、ラッパーならそのクロージャーの名前、`usersOnly.func1` になります。ハンドラーが返したエラーのように、tug がハンドラーに代わって応答したときは、`Bind`、`BindValid`、`Validate` を呼び出した関数になり、ハンドラーが何も読まなかったときは、ルートのハンドラーと、そのルートを追加した行になります。アプリのものも tug のものも、ミドルウェアは途中にあるだけで、応答した関数になることはありません。

記録を残すことが、レスポンスを失敗させることはありません。残せない記録は破棄され、その理由が Debug のレベルでログに書かれます。

コーディングエージェントは、スターターの `AGENTS.md` が指示するとおり、`tug dev` がアプリを動かしている間にページへ何が送られたかを見るために、記録をファイルとして読みます。各記録は JSON で、その ID が名前になります。ID はリクエストが届いた順に並ぶので、いちばん新しいものが最後です。`__meta` にはリクエストの `url`、`status`、ページの `component` が、`propValues` にはクライアントが受け取ったとおりの props が、`route` には応答した関数が入ります。リクエストがブラウザーから来たか `curl` から来たかにかかわらず、同じです。

## tug なしで使う inertia パッケージ

`inertia` パッケージは tug のものを何も import せず、`vite` パッケージも同じなので、net/http のどのルーターでも使えます。`Render` がページをレンダリングし、`Middleware` は、ページをレンダリングするハンドラーを囲みます。

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/cuonggt/tug/inertia"
	"github.com/cuonggt/tug/vite"
)

const root = `<!doctype html>
<html>
  <head>{{ viteReactRefresh .Nonce }}{{ vite .Nonce "resources/js/app.tsx" }}</head>
  <body>{{ .Inertia }}</body>
</html>`

func main() {
	assets, err := vite.New(vite.Config{Build: os.DirFS("public/build"), HotFile: "public/hot"})
	if err != nil {
		log.Fatal(err)
	}
	pages, err := inertia.New(inertia.Config{Template: root, Funcs: assets.Funcs(), Version: assets.Version()})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /build/", assets)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := pages.Render(w, r, "Home", inertia.Props{"greeting": "Hello"}); err != nil {
			log.Print(err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", pages.Middleware(mux)))
}
```

tug が加えるのは、その接着部分です。`c.Inertia` は、レンダリングのたびに、`inertia.WithErrors` と `inertia.WithFlash` を通じてセッションのバリデーションエラーとフラッシュデータを、`inertia.WithClearHistory` と `inertia.WithPreserveFragment` を通じて `ClearHistory` と `PreserveFragment` が求めたものを渡します。そして `ErrorHandler` が、エラーをページとして表示します。tug がなければ、アプリが自分でこれらを呼び出します。`inertia.IsInertia(r)` は、Inertia のクライアントからの訪問かどうかを示します。Inertia の DevTools は tug だけのもので、その App が記録を残します。
