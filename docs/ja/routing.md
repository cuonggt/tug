<!-- translated from docs/routing.md at aeb025b11239 -->

# ルーティング

アプリは `tug.App` で、その設定、ルート、そしてルートを囲むミドルウェアからなります。ルーティングには net/http の `ServeMux` を使い、ミドルウェアは net/http そのままの形をしています。ハンドラーは `*tug.Ctx` を受け取り、エラーを返します。

```go
func main() {
	app := tug.New() // ADDR か PORT、APP_DEBUG と APP_URL を環境変数から読む
	app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

	app.Get("/posts/{id}", showPost).Name("posts.show")

	if err := app.Run(); err != nil { // SIGINT か SIGTERM を受けるまで
		log.Fatal(err)
	}
}
```

`tug new` が作るアプリも同じ形で、そこにページが加わります。[getting-started.md](getting-started.md) と [pages.md](../pages.md) を参照してください。[`examples/api`](../../examples/api/main.go) は、JSON API をまるごと 1 つ実装した例です。

## アプリ

`tug.New()` は `App` を返します。その `Config` は、`tug.ConfigFromEnv` が環境変数から読み込んだものです。`Config` を渡すと、それがそのまま使われるので、環境変数の設定を生かすには `ConfigFromEnv` から始めます。

```go
cfg := tug.ConfigFromEnv()
cfg.ShutdownTimeout = 30 * time.Second
app := tug.New(cfg)
```

どのフィールドにもデフォルト値があるので、ゼロ値の `Config` でも動きます。

| フィールド        | デフォルト            | 説明 |
|-------------------|-----------------------|------------|
| `Addr`            | `":8080"`、`TLS` があれば `":443"` | `Run` が待ち受けるアドレス。systemd が `.socket` ユニットのソケットを渡すときは、そのソケットを使います。[再起動](../deployment.md#restarts)を参照してください。 |
| `TLS`             | なし：HTTP のみ       | `Run` 自身に HTTPS を提供させる設定。証明書はファイルか Let's Encrypt から得ます。あわせて HTTP も提供し、そこに来たリクエストはすべて HTTPS へ送ります。[アプリ自身が提供する HTTPS](../deployment.md#https-on-its-own) を参照してください。 |
| `Debug`           | `false`               | サーバーエラーを、その詳細とともに表示します。エラーのページに、前後のアプリのソースコードを添えたパニックのスタック、応答したルート、リクエストが表示されます。開発のための設定で、本番環境では、こうした詳細はログにだけ残すものです。[デバッグ中](#デバッグ中)を参照してください。 |
| `Editor`          | なし                  | `Debug` のページで、フレームのファイルを開くエディター。`vscode`、`cursor`、`zed`、`goland`、`sublime` のいずれか、または `{file}` と `{line}` を含むリンクです。 |
| `ErrorHandler`    | `DefaultErrorHandler` | ハンドラーが返すエラーと、どのルートも受け付けないリクエストの 404 と 405 に応答します。[エラー](#エラー)を参照してください。 |
| `BodyLimit`       | 32 MiB                | `Bind` が読み込むリクエストボディの最大サイズ。これより大きいものは 413 になります。 |
| `ShutdownTimeout` | 10 秒                 | SIGINT か SIGTERM を受けた後、`Run` が処理中のリクエストを待つ時間。 |
| `Inertia`         | なし                  | アプリのページをレンダリングします。[pages.md](../pages.md) を参照してください。 |
| `ErrorPage`       | なし                  | エラーの表示に使う Inertia のページ。[pages.md](../pages.md) を参照してください。 |
| `Session`         | なし                  | 訪問者ごとのセッションを保持します。セッションは、フラッシュデータとバリデーションエラーを次のページへ運びます。[forms.md](../forms.md) を参照してください。 |
| `URL`             | なし                  | `https://example.com` のような、アプリ自身のアドレス。アプリの外へ出るリンクは、これで始まります。[絶対 URL と署名付きリンク](#絶対-url-と署名付きリンク)を参照してください。 |
| `Keys`            | なし                  | アプリのキー。`SignedURL` が作るリンクの署名に使います。 |
| `Lang`            | なし：英語            | アプリの言語。tug の文言と `c.T` の文言は、これらの言語で表示されます。[多言語対応](../languages.md)を参照してください。 |
| `Locale`          | なし                  | アプリがリクエストのために選んだ言語（ユーザーが設定した言語など）。ブラウザーの `Accept-Language` より優先されます。[多言語対応](../languages.md#the-requests-language)を参照してください。 |
| `DevTools`        | `false`               | ブラウザーのパネルである Inertia の DevTools のために、リクエストごとの記録を残します。`tug dev` がアプリを実行するときのような、開発のための設定です。[pages.md](../pages.md#devtools) を参照してください。 |

`ConfigFromEnv` は、待ち受けるアドレスである `ADDR`（`127.0.0.1:8080` など）、それがなければ Cloud Run や Fly.io などのプラットフォームが設定する `PORT`（`PORT=3000` なら `:3000`）、`true` か `1` で `Debug` を有効にする `APP_DEBUG`、アプリのアドレスである `APP_URL`、`TLS` のための、`TLS_CERT` と `TLS_KEY`（証明書のファイル）および `HTTP_ADDR`、`Editor` になる `APP_EDITOR`、そして `tug dev` が設定し、`DevTools` を有効にする `TUG_DEV` を読みます。デフォルトのアドレス `:8080` は、すべてのネットワークインターフェースで待ち受けます。`tug.New` は、スキームとホストからなるものではない `URL` に対してパニックを起こします。`APP_URL` の打ち間違いは、起動の時点でアプリを止めるべきだからです。本番環境での環境変数については、[deployment.md](../deployment.md) に詳しく書かれています。

### `Run` と `Serve`

`app.Run()` は `Addr` で待ち受け（待ち受けられなければそのエラーを返します）、プロセスが SIGINT か SIGTERM を受けるまでリクエストを処理します。その後、グレースフルにシャットダウンします。接続の受け付けをやめ、処理中のリクエストを最大 `ShutdownTimeout` まで待ちます。時間内に終われば nil を返し、終わらなければそれらの接続を閉じて、そのことを伝えるエラーを返します。`app.Serve(ctx, ln)` は、自分で用意したリスナーで `ctx` が終了するまで同じことを行い、リスナーを閉じます。どちらが起動するサーバーも `ReadHeaderTimeout` は 10 秒なので、ヘッダーを 1 バイトずつ送るクライアントが、接続をいつまでも占有することはできません。

`Config.TLS` があると、`Run` は `Addr` で HTTPS を、あわせて HTTP/2 を提供し、`TLS.HTTPAddr`（`:80`）で HTTP を提供して、そこに来たリクエストをすべて HTTPS へ送ります。シャットダウンは両方まとめて行います。その方法は、`letsencrypt` パッケージによる Let's Encrypt の証明書とあわせて、[deployment.md](../deployment.md#https-on-its-own) にあります。`Serve` は、渡されたリスナーをそのまま使います。TLS のリスナーなら HTTPS を提供し、その `tls.Config` が `NextProtos` で `h2` を提示していれば HTTP/2 も提供します。`http.Server` が `h2` を加えるのは、`ServeTLS` のときだけです。

ジョブキューのワーカーのような、リクエストではない処理は、`app.Go` でサーバーと並べて実行します。

```go
app.Go(q.Run) // ジョブキューの Run：func(ctx context.Context) error
```

`Run` と `Serve` は、リクエストの処理を始めるときに、アプリのシャットダウンとともに終了するコンテキストを渡してこの処理を起動し、自分が戻る前に、それが戻るのを待ちます。それより前にこの処理がエラーを返すと、アプリはシャットダウンし、`Run` はそのエラーを返します。ジョブが止まったアプリが、止まっていないかのように動き続けるべきではないからです。`ServeHTTP` は何も起動せず、`tug gen` も同じです。アプリがリクエストの処理を始めた後に `Go` を呼ぶと、パニックを起こします。ジョブキューについては [jobs.md](../jobs.md) にあります。

`tug gen` がアプリを知るのも `Run` を通じてです。`tug gen` は `TUG_GEN` を設定してアプリを実行し、`Run` はリクエストを処理する代わりに、アプリの TypeScript を書き出します。ですから、ルートはすべて `Run` を呼ぶ前に追加してください。`main` が `Run` の前に行うことは、`tug gen` のときにも行われます。[typescript.md](../typescript.md) を参照してください。

`App` は `http.Handler` なので、自分で設定した `http.Server` で、`Run` のシグナル処理とシャットダウンなしに動かすこともできます。テストには、サーバーはまったく要りません。`examples/api` のテストのように、`httptest.NewRecorder()` を渡して `app.ServeHTTP` を呼び出します。

### コマンド

```go
app.Command("users:admin", "make a user an admin: users:admin <email>", func(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("users:admin takes the user's email")
	}
	return users.MakeAdmin(ctx, args[0])
})
```

アプリのバイナリにできるのは、リクエストの処理だけではありません。データの修正、インポート、ユーザーを管理者にする操作、そして失敗したジョブを一覧表示する、認証スターターの `jobs` などもそうです。`app.Command(name, summary, run)` は、そうしたコマンドを 1 つ追加します。バイナリの最初の引数にその名前が渡されると、`Run` はリクエストを処理する代わりに、名前の後の引数と、SIGINT か SIGTERM でキャンセルされるコンテキストを渡してコマンドを実行し、そのエラーを返します。`main` はそのエラーで終了します。

```
$ ./blog users:admin ann@example.com
$ ./blog help
Without a command, ./blog serves. Its commands:

  ./blog users:admin  make a user an admin: users:admin <email>
  ./blog help         list these commands
```

コマンドは、`main` が作ったアプリの中で動きます。そこには、コマンドが作るリンクのためのルート、投入するジョブのためのキュー、そしてデータベースがあり、サーバーと同じ環境変数が必要です。サーバーも、`Go` で実行するものも起動しません。コマンドが投入したジョブは、リクエストを処理しているインスタンスで実行されます。引数はコマンド自身のもので、`flag` パッケージか自前のコードで読みます。tug は引数をまったく解析しません。コマンドではない名前は、`help` を見るよう伝えるエラーになります。

デプロイしたアプリはバイナリだけで、そこに tug はないので、コマンドはバイナリで実行します。コンテナなら `docker exec <container> /server users:admin ann@example.com` です。開発中は、`tug run users:admin ann@example.com` が、`tug dev` がアプリを実行するのと同じように、アプリの `.env` を使ってコマンドを実行します（[CLI](../cli.md#tug-run)）。このときアプリの `help` は、コマンドを `tug run` のコマンドとして一覧表示します。コマンドのないアプリは、引数が何であってもリクエストを処理します。ただし、`tug dev` や `tug run` のもとのように `Config.DevTools` が有効なら、引数は常にコマンドのものとして扱われ、アプリにないコマンドはエラーになります。また、`tug gen` のもとでは、引数が何であっても `Run` は型を書き出します。コマンドの名前は、英字、数字、`:-_` からなる 1 語です。`Command` は、すでに使われている名前や `help` に対して、またアプリがリクエストの処理を始めた後には、パニックを起こします。

## ルート

```go
app.Get("/posts", index)
app.Post("/posts", store)
app.Get("/posts/{id}", show)
app.Put("/posts/{id}", update)
app.Delete("/posts/{id}", destroy)
```

`Get`、`Post`、`Put`、`Patch`、`Delete`、`Options` は、それぞれのメソッドのルートを追加し、`Any` はすべてのメソッドのルートを追加します。`Handle(method, path, h)` はメソッドを文字列で受け取り、`""` はすべてのメソッドを表します。`Get` のルートは HEAD リクエストにも応答します。`Query` は `QUERY` メソッドのルートを追加します。`QUERY` は、GET と同じく安全で、データをボディに入れて送るリクエストです。Inertia のクライアントは、クエリ文字列には大きすぎる検索をこれで送ります。その検索のページは、別のルートとして GET も受け付けます（[ページ](../pages.md#a-page-a-query-renders)）。

パスは `ServeMux` のパターンです。`{id}` はパスの 1 セグメントにあたります。`/posts/{id}` は `/posts/42` を受け付け、`c.Param("id")` は `"42"` になります。末尾の `{path...}` は、パスの残り全体にあたります。`/files/{path...}` は `/files/docs/a.txt` を受け付け、`c.Param("path")` は `"docs/a.txt"` になります。2 つのルートが同じリクエストを受け付けるときは、より具体的なほうが優先されます。`/posts/{id}` より `/posts/latest` が優先される、といった具合です。

パスは完全に一致する必要があります。`/posts` は `/posts` だけで、その下のパスは含みません。`/` もトップページだけです。何もしなければ、スラッシュで終わるパターンでは、`ServeMux` がその下のすべてのパスを受け付けてしまうので、tug はそうしたパターンに `{$}` を付けます。`/tags/` は `/tags/{$}` になり、`/tags/` だけを受け付けます。あるパスの下をすべて受け付けるには、パスの最後を `{name...}` のワイルドカードにします。`app.Any("/{path...}", h)` は、ほかのどのルートも受け付けないリクエストをすべて受け付けます。`app.Get("/{path...}", h)` はすべての GET を受け付け、ほかのメソッドは 405 になります。

どのルートも受け付けないリクエストには、次の 3 通りのいずれかで応答します。

- パスがスラッシュで終わり、スラッシュがなければ受け付けるルートがあるときは、クエリも含めて、307 でそこへリダイレクトします。`/posts/?page=2` は、おそらく `/posts?page=2` へのリンクのつもりだからです。パスがスラッシュで終わるルートについては、`ServeMux` がその逆を行います。`/tags` は 307 で `/tags/` へリダイレクトされます。
- ほかのメソッドでそのパスを受け付けるルートがあるときは 405 になり、`Allow` ヘッダーに、`GET, HEAD, POST` のようにそのメソッドが並びます。
- それ以外は 404 になります。

405 と 404 は `*tug.HTTPError` として `ErrorHandler` に渡されるので、アプリのほかのエラーと同じように見えます。API クライアントには JSON で応答し、ブラウザーには、アプリにエラーページがあればそのページを表示します。

間違いは、それを含む呼び出しの時点でパニックを起こします。そのため、後になって表に出るのではなく、起動の時点でアプリが止まります。`/` で始まらないルートのパスやグループのプレフィックス、`/posts/{id` のように `ServeMux` が解析できないパターン、そして先に追加したルートと衝突するルートがそうです。ルートが衝突するのは、`/posts/{slug}` と `/posts/{id}` のように同じリクエストを受け付けるときと、両方が受け付けるリクエストがあり、どちらもより具体的とは言えないときです。`Any("/posts/latest", h)` は `Get("/posts/{id}", h)` と衝突します。一方はパスが、もう一方はメソッドがより具体的だからです。

最初のリクエストで、ルートとミドルウェアは確定します。`Serve` が始まったときも同じです。その後にルート、グループ、ミドルウェア、ルート名を追加すると、パニックを起こします。tug が各ルートのミドルウェアを組み立てるのはこの時点なので、グループの `Use` をそのルートの後に呼んでも、ミドルウェアはそれらのルートを囲みます。

`tug routes` は、アプリのルートをパスの順に一覧表示します。各ルートのメソッド、名前、受け取る構造体、そのルートを追加したアプリのコードの行、そしてその行に書かれたとおりのハンドラー（`a.guestsOnly(a.login)` など）です（[CLI](../cli.md#tug-routes)）。

## 名前付きルート

```go
app.Get("/posts/{id}", show).Name("posts.show")
app.Get("/files/{path...}", file).Name("files")

path, err := app.URL("posts.show", 42)           // "/posts/42"
path, err = app.URL("files", "docs/read me.txt") // "/files/docs/read%20me.txt"
```

`Name` はルートに名前を付け、パスを書き出す代わりに組み立てられるようにします。名前は 1 つのルートだけのものです。2 つ目のルートに同じ名前を付けると、パニックを起こします。

`App.URL(name, params...)` は、ルートのワイルドカードを `params` で順に埋めます。各値は `fmt.Sprint` で文字列にして、エスケープします。`{name...}` のワイルドカードでは、値の中のスラッシュはそのまま残ります。どのルートにもない名前、多すぎるか少なすぎる値、`{name}` のワイルドカードへの空の値に対しては、エラーを返します。ハンドラーの中では、`c.URL` が同じようにパスを組み立てます。`examples/api` は、これで `Location` ヘッダーを作っています。`c.RedirectRoute` は、名前付きルートへリダイレクトします。フォームのハンドラーは、たいてい `return c.RedirectRoute("posts.show", post.ID)` で終わります。

`tug gen` は名前付きルートを TypeScript にも書き出し、フロントエンドで同じパスを組み立てる `route()` を用意します。`route('posts.show', { id: 42 })` のように使います。[typescript.md](../typescript.md) を参照してください。

`Takes` は、名前付きルートのハンドラーがバインドするものを、その値で示します。`tug gen` は、これを使ってそのルートのフォームに型を付けます。ハンドラーがラッパーで包まれていると、`tug gen` は自分ではそれを見られないからです。

```go
app.Post("/posts", createPost).Name("posts.store").Takes(PostInput{})
```

ルートには、入力を受け取る前に名前を付けておく必要があり、入力は構造体でなければなりません。そうでなければ、`Takes` はパニックを起こします。ハンドラーが、ルートの受け取るものとは別の、ボディのフィールドを持つ構造体をバインドすると、`Bind` は 500 として失敗します。そのため、`Takes` が気付かれないままハンドラーとずれていくことはありません。[typescript.md](../typescript.md#forms) を参照してください。

### 絶対 URL と署名付きリンク

```go
cfg := tug.ConfigFromEnv() // APP_URL：https://example.com のような、アプリのアドレス
cfg.Keys = keys            // session.KeysFromEnv が APP_KEY から読んだキー
app := tug.New(cfg)

app.Get("/invitations/{id}", tug.Signed(acceptInvitation)).Name("invitations.accept")

link, err := app.AbsoluteURL("posts.show", 42) // "https://example.com/posts/42"
link, err = app.SignedURL("invitations.accept", time.Now().Add(72*time.Hour), invite.ID)
// "https://example.com/invitations/7?expires=1790000000&signature=..."
```

アプリの中のリンクならパスで十分で、リダイレクトやページもパスを使います。プロキシがどのスキームとホストで応答しているかは、アプリが知ることではないからです。メール、QR コード、ほかのサービスなど、アプリの外へ出るリンクは絶対 URL にします。`AbsoluteURL(name, params...)` は、アプリ自身のアドレスである `Config.URL` の後に、名前付きルートのパスを続けたものです。`ConfigFromEnv` は、`Config.URL` を `APP_URL` から読みます。リクエストの `Host` から取ることは決してありません。`Host` はどのサイトでも名乗れるので、そこから作ったリンクは、読んだ人をどこへでも送れてしまうからです。`Config.URL` がなければ、`APP_URL` を設定するよう伝えるエラーになります。`tug dev` は、`.env` が別のアドレスを指定していなければ、アプリを表示しているアドレスを `APP_URL` に設定します。

`SignedURL(name, expires, params...)` は、有効期限までは、アプリにしか作れなかったとわかる絶対 URL です。そのクエリには、Unix 時刻である `expires` と、リンクのパスと有効期限に対する署名 `signature` が入ります。署名には、`Config.Keys` の最初のキーから、署名付きリンク専用に導出したキーを使います。`tug.Signed(h)` はハンドラーを包み、そうしたリンクからしか届かないようにします。それ以外のリクエストは `ErrorHandler` への 403 になり、アプリが作ったものの期限を過ぎたリンクには「this link has expired」、残りには「this link isn't valid」と伝えます。残りとは、パス、有効期限、署名のどこかが変えられたリンクや、クエリにほかのものが入ったリンクです。クエリのほかのものは、`Bind` がハンドラーに渡してしまいます。`tug.Limit` と同じくラッパーなので、Inertia の訪問にはエラーページが表示されます。

リンクはキーを 1 つずつ使って確かめられるので、`APP_PREVIOUS_KEYS` に移したキーで作ったリンクも、そのキーを外すまでは使えます。どのリンクにも有効期限があり、配信停止のリンクのように何年も使えなければならないリンクには、何年もの期限を与えます。リンクはその期限まで、何度たどっても使えます。招待の承諾のように一度だけ起こるべきことは、アプリが記録します。ハンドラーの中では、`c.AbsoluteURL` と `c.SignedURL` が同じリンクを作ります。リクエストのないジョブでは、認証スターターのメールがしているように、`*tug.App` で作ります。

## グループとミドルウェア

```go
app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

admin := app.Group("/admin", requireAdmin)
admin.Get("/", dashboard).Name("admin")        // /admin
admin.Get("/users", users).Name("admin.users") // /admin/users
admin.Post("/users/{id}/ban", ban, audit)      // requireAdmin、次に audit

account := app.Group("", requireLogin) // プレフィックスなし：ミドルウェアだけ
account.Get("/settings", settings)
```

`Group(prefix, mw...)` は、プレフィックスの下のルートのための `*tug.Router` を返します。プレフィックスは `/` で始めます。グループ自身のページ、つまりグループの `/` は、プレフィックスそのものです。`/admin/` ではなく `/admin` になります。グループは入れ子にでき、プレフィックスとミドルウェアは積み重なります。

ミドルウェアは net/http そのままの形、`func(http.Handler) http.Handler` で、tug はこれを `tug.Middleware` と呼びます。そのため、net/http 向けに書かれたミドルウェアがそのまま使えます。`app.Use` で App に付けたミドルウェアは、どのルートも受け付けないものも含めて、すべてのリクエストを囲みます。リダイレクトや 405、404 も見ることになるので、ログやパニックからの回復に向いています。`Group` の引数やグループの `Use` でグループに付けたミドルウェアは、`Use` より前に追加したものも含めて、そのグループのルートを囲みます。ただし、プレフィックスの下でも、どのルートも受け付けないリクエストは囲みません。`Get` や `Post` などの最後の引数としてルートに付けたミドルウェアは、そのルートだけを囲みます。

リクエストは、外側から内側へ、それぞれ追加された順に、これらを通ります。

1. App のミドルウェア。
2. `Config.Session` が設定されていれば、セッションのミドルウェア。
3. `Config.Inertia` が設定されていれば、Inertia のミドルウェア。
4. ルートが属するグループのミドルウェア。いちばん外側のグループのものから。
5. ルート自身のミドルウェア、そしてハンドラー。

App のミドルウェアはほかのすべての外側にあるので、すべてのリクエストと、最終的に送り出されるときのすべてのレスポンスを見ます。`Logger` がログに書くのは、クライアントが受け取るステータスです。また、App のミドルウェアはセッションができる前に動くので、そこでは `session.From` は何も見つけません。セッションのミドルウェアが Inertia のミドルウェアの外側にあるのは、ブラウザーが古いビルドのフロントエンドを持っているときに Inertia のミドルウェアが求める再読み込みの間も、フラッシュデータを残すためです。グループとルートのミドルウェアはその両方の内側で動くので、ログインしているかどうかのチェックのように、セッションを読めます。また、そのリダイレクトは、ハンドラーのリダイレクトと同じく、Inertia のクライアント向けに直されます。PUT の後の 302 は 303 になります。ですから、セッションを必要とするミドルウェアは、App ではなく、プレフィックスが空であってもグループに付けます。

`tug.WrapHandler` は、ファイルサーバーのような `http.Handler` をルートに載せます。これは自分で応答するので、その 404 は `ErrorHandler` のものではなく、それ自身のものです。

```go
app.Get("/static/{path...}", tug.WrapHandler(http.StripPrefix("/static", http.FileServerFS(static))))
```

### リクエストに応答したルート

```go
app.Use(func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		route := tug.RouteOf(r) // ハンドラーの実行後なら "GET /posts/{id}"
		// ...
	})
})
```

`tug.RouteOf(r)` は、`r` に応答したルートを、その `String` が表す形で返します。追加したときのメソッドとパスで、`GET /posts/{id}` のようになり、どのメソッドも受け付けるルートなら `ANY /files/{path...}` になります。ルーターの外側にある App のミドルウェアは、ハンドラーの実行後にこれを読み、リクエストのメトリクスのラベルにします。このラベルが取る値はアプリのルートの数だけですが、パスなら、アプリにある投稿の数だけの値を取りえます（[メトリクス](../deployment.md#metrics)）。`Logger` もこれをログに書きます。ルートは一致した時点で応答したことになるので、グループのミドルウェアが送るリダイレクト（たとえばログインへのリダイレクト）も、そのルートのものです。どのルートも応答しなかったリクエスト、つまり 404、405、末尾のスラッシュを除いたパスへのリダイレクトでは、`""` になります。

独自のミドルウェアを持つ App は、リクエストが届いた時点で、そのコンテキストにルートを入れる場所を用意し、ルーターがそこを埋めます。間にあるミドルウェアがリクエストをどのようにコピーしても同じです。ルーターの内側では、ハンドラーの `RouteOf(c.Request())` がそれを読みます。ミドルウェアのない App は場所を用意しないので、その場合は、`ServeMux` がリクエストに残すパターンを読みます。

### `middleware` パッケージ

`middleware` パッケージには 8 つのミドルウェアがあり、どれもただの `func(http.Handler) http.Handler` なので、どのルーターでも使えます。上の `app.Use` の順番が一般的です。すべてのログの行に ID が付くよう `RequestID` を最初に、パニックが `Recover` の作る 500 としてログに残るよう `Logger` を `Recover` の前に置きます。プロキシの背後では、`TrustProxies` をそのすべての前に置きます。スターターと同じく、`Headers` と `CSP` は `Recover` の後に、ほかのサイトのページが呼び出す API のための `CORS` は `CSRF` の前に置きます。

```go
app.Use(
	middleware.TrustProxies(strings.Split(os.Getenv("TRUSTED_PROXIES"), ",")...),
	middleware.RequestID(), middleware.Logger(), middleware.Recover(),
	middleware.Headers(middleware.HeadersConfig{HSTS: strings.HasPrefix(cfg.URL, "https://")}),
	middleware.CSP(middleware.CSPConfig{ReportPath: "/csp-reports", DevServer: assets.DevServer, StyleNonce: true}),
	middleware.CSRF(),
)
```

- `TrustProxies(proxies...)` は、ロードバランサーのような、アプリのプロキシを通ってきたリクエストの `RemoteAddr` に、プロキシのアドレスに代えて、送り元のクライアントのアドレスを入れます。[クライアントのアドレス](#クライアントのアドレス)を参照してください。
- `RequestID()` は、各リクエストに ID を付けます。前段のプロキシが付けることもある、リクエストに付いてきた `X-Request-ID` が、短く単純なもの（英字、数字、`-_.:+/=` からなる 64 文字まで）ならそれを使い、そうでなければ新しいランダムな ID を作ります。ID はレスポンスの `X-Request-ID` で返され、リクエストのコンテキストにも入ります。コンテキストからは `middleware.RequestIDFrom(ctx)` で取り出せ、`middleware.CarryRequestID` を運ぶキューを通じて、リクエストが投入したジョブにも引き継がれます（[バックグラウンドジョブ](../jobs.md#what-a-job-carries)）。
- `Logger()` は、`slog.Default()` を通じて、リクエストごとに 1 行のログを書きます。メソッド、パス、ステータス、サイズ、所要時間、ルートが応答したならその `route`（上の `tug.RouteOf`）、そして先に `RequestID` が動いていればその `request_id` です。5xx は Error、4xx は Warn、それ以外は Info のレベルで書きます。パスは、トークンを含むこともあるクエリ文字列を除いて書きます。
- `Recover()` は、パニックに 500 で応答し、そのスタックとともにログに書きます。ハンドラーのパニックは tug がすでに回復して `ErrorHandler` に渡しているので、`Recover` はそれ以外、たとえばハンドラーの外で動くミドルウェアのパニックのためのものです。すでに始まったレスポンスには手を加えません。
- `CSRF(trustedOrigins...)` は、ブラウザーがほかのオリジンから送ったリクエストを、プレーンテキストの 403 で拒否します。ただし、決して何も変更してはならない GET、HEAD、OPTIONS は除きます。中身は net/http の `CrossOriginProtection` で、ブラウザーが送る `Sec-Fetch-Site` ヘッダーを読むか、なければ `Origin` と `Host` を比べるので、フォームに入れるトークンはありません。curl から送ったもののように、どちらのヘッダーもないリクエストは通ります。`"https://admin.example.com"` のような、信頼するオリジンからのリクエストも通ります。スキームのない `admin.example.com` のように、信頼するオリジンとして渡したものがオリジンになっていなければ、`CSRF` はパニックを起こします。設定の打ち間違いで、起動の時点でアプリが止まるようにするためです。`"/api/"` のようにパスである項目は `ServeMux` のパターンで、それに一致するリクエストはチェックなしで通ります。セッションの Cookie は決して受け取らず、ほかのサイトのページが借りることのできないトークンを受け取るルートのためのもので、認証スターターの API のルートがそうです。[forms.md](../forms.md) を参照してください。
- `CORS(origins...)` を使うと、`"https://app.example.com"` のように指定したサイト（`"*"` ならどのサイトでも）のページが、ブラウザーからアプリを呼び出せます。ほかのサイトのページが API を呼び出す、という使い方です。指定したサイトからのリクエストには `Access-Control-Allow-Origin` が付きます。ブラウザーのプリフライト、つまり先に問い合わせる `OPTIONS` には、どのルートよりも先に、204 と、求められたメソッドとヘッダーで応答します。API のルートには、それ自身の `OPTIONS` がないからです。それ以外のサイトからのリクエストはそのまま通りますが、そのブラウザーは、レスポンスをページに渡しません。資格情報、つまりアプリの Cookie は決して許可しません。ほかのサイトのページが呼び出す API はトークンを受け取り、トークンはページが自分で送ります。レート制限の 429 のために、`Retry-After` は公開されます。空のオリジンは無視し、オリジンになっていないものには、`CSRF` と同じくパニックを起こします。
- `Headers(cfg)` は、ブラウザーが各レスポンスで何をしてよいかを伝えます。`X-Content-Type-Options: nosniff`、`Referrer-Policy: strict-origin-when-cross-origin`、`Cross-Origin-Opener-Policy: same-origin`、`X-Frame-Options: SAMEORIGIN`、カメラのような強力な機能を、`Permissions` が許可するものを除いてオフにする `Permissions-Policy`、そして `HSTS` があれば、1 年間の `Strict-Transport-Security` です。別の値が必要なハンドラーは、自分で設定します。ヘッダーに入れられない機能や許可リストに対しては、パニックを起こします。
- `CSP(cfg)` は Content-Security-Policy を送ります。このポリシーのもとでは、レスポンスのために作られた nonce を持つスクリプトと、それらが読み込むものが実行され、ページが読み込めるのはアプリ自身のものだけになります。nonce は `middleware.NonceFrom(ctx)` で読め、`inertia` パッケージはそれを `.Nonce` としてルートテンプレートに渡します。`ReportOnly` はポリシーを `Content-Security-Policy-Report-Only` として送ります。`ReportPath` は、ブラウザーがブロックしたものを報告する先で、`CSP` 自身がそれに応答してログに書きます。`Sources` はディレクティブにソースを加え、`DevServer` は Vite の開発サーバーを許可し、`StyleNonce` は `<style>` にも nonce を持たせます。ヘッダーに入れられないソースやパスに対しては、パニックを起こします。[deployment.md](../deployment.md#security-headers) を参照してください。

### クライアントのアドレス

```go
app.Use(middleware.TrustProxies("10.0.0.0/8"), middleware.RequestID(), middleware.Logger())

func search(c *tug.Ctx) error {
	slog.Info("a search", "from", c.IP()) // "203.0.113.9"：ロードバランサーではなく、クライアントのアドレス
	...
}
```

`c.IP()` は、リクエストの送り元のアドレスを、ポートを除いて返します。ロードバランサー、CDN、プラットフォームのルーターといったプロキシの背後では、それはプロキシのアドレスで、すべてのクライアントがそこから来ることになります。アドレスごとのレート制限は、すべてのクライアントを 1 つとして数えてしまいます。`middleware.TrustProxies(proxies...)` は、アプリが信頼するプロキシを、`10.0.0.5` や `10.0.0.0/8` のようにアドレスか範囲で指定し、それらから来たリクエストの `RemoteAddr` にクライアントのアドレスを入れます。`c.IP()` も、net/http 向けに書かれたほかのコードも、そこでそのアドレスを見つけます。スターターはプロキシを `TRUSTED_PROXIES` からカンマ区切りで読み、これがなければどのプロキシも信頼しません。

各プロキシは、自分が見たアドレスを `X-Forwarded-For` の末尾に加えます。そのため、このヘッダーは末尾から、指定されたプロキシを越えてさかのぼり、プロキシではない最初のアドレスまで読みます。それが、プロキシにわかる限りでのクライアントです。それより前にあるものはクライアント自身が書いたもので、何でもありえます。安易な方法のようにヘッダーを先頭から読むと、レート制限が数えるアドレスを誰でも選べてしまうのはそのためです。プロキシではないアドレスから来たリクエストは、ヘッダーに何が書かれていても、自分のアドレスのままです。

`*` は、接続してきたものを何であれ信頼し、信頼するのはそれだけです。クライアントは、そのプロキシが加えたアドレスになります。これは、アプリが指定できるアドレスをプロキシが持たず、プロキシ以外にはアプリに届く手段がないプラットフォームのためのものです。ほかのものも届くアプリでは、プロキシを指定します。`*` では、接続してきたものが自分のアドレスを選べてしまうからです。ホスト名のように、アドレスでも範囲でもないプロキシに対しては、`TrustProxies` はパニックを起こします。設定の打ち間違いで、誰も信頼しないまま動き続けるのではなく、起動の時点でアプリが止まるようにするためです。

読むのはアドレスだけで、`X-Forwarded-Proto` や `X-Forwarded-Host` は読みません。アプリのリンクは `APP_URL` によるもので、Cookie は `session.Config.Secure` で `Secure` になり、`Host` はプロキシがそのまま渡すからです（[デプロイ](../deployment.md#behind-a-proxy)を参照してください）。

### ルートのレート制限

```go
searches := &auth.Throttle{Name: "searches", Max: 30, Window: time.Minute}
app.Get("/search", tug.Limit(searches, (*tug.Ctx).IP, search)).Name("search")
```

`tug.Limit(limiter, key, handler)` は、リクエストごとに、関数がリクエストから作るキーで、1 回の試行を数えます。制限を超えたリクエストはハンドラーに届かず、404 と同じように `ErrorHandler` への 429 になります。`Retry-After` には待つべき秒数が切り上げで入り、メッセージは「too many requests: wait 30 seconds, and try again」です。ですから、Inertia の訪問にはエラーページが、API のクライアントには JSON が返ります。数えているデータベースが落ちているときのようなリミッターのエラーは、ハンドラーがそのエラーを返したのと同じように扱われます。

これは、ミドルウェアではなく、認証スターターの `usersOnly` と同じく、ハンドラーを包むラッパーです。ミドルウェアはハンドラーより前に、`Ctx` なしで応答するので、自前のレスポンスを書くことしかできず、Inertia の訪問はそれをモーダルで表示してしまいます。リミッターは `Try` を持つもの、つまり `tug.Limiter` なら何でもよく、`auth.Throttle` もその 1 つです（[アカウント](../auth.md#throttle)）。メモリ上ならこのプロセスだけの回数を、`Store` があればアプリのすべてのインスタンスが共有する回数を数えます。

キーは、アプリがリクエストから作るものです。送り元のアドレスである `c.IP()`（プロキシの背後では `TrustProxies` が必要です。[クライアントのアドレス](#クライアントのアドレス)を参照してください）や、アカウントごとの制限ならユーザーの ID などです。複数のルートで使ったスロットルは、キーでルートを区別しない限り、それらをまとめて数えます。

## ハンドラーと `Ctx`

```go
func show(c *tug.Ctx) error {
	id := c.Param("id")   // "/posts/{id}" のルートで /posts/42 なら "42"
	tab := c.Query("tab") // ?tab=comments なら "comments"
	return c.String(http.StatusOK, "post "+id+", tab "+tab)
}
```

ハンドラーは `tug.HandlerFunc`、つまり `func(c *tug.Ctx) error` です。`c` を通じてレスポンスを書くか、`ErrorHandler` に応答させるエラーを返します。ハンドラーは何が問題だったかを伝えるだけで、エラーページを自分で書くことはありません。`Ctx` はそのリクエストのものなので、ハンドラーが戻った後まで持ち続けないでください。ハンドラーより長く生きるゴルーチンで使うと、そうなってしまいます。

| メソッド      | 返すもの |
|---------------|---------|
| `Request()`   | `*http.Request`。 |
| `Response()`  | ヘッダーを設定したり、レスポンスを手で書いたりするための `http.ResponseWriter`。 |
| `Context()`   | リクエストのコンテキスト。クライアントが去るとキャンセルされます。 |
| `Param(name)` | パスのワイルドカード `{name}` の値。 |
| `Query(name)` | クエリパラメーター `name` の最初の値。 |
| `IP()`        | リクエストの送り元のアドレス（ポートを除く）。`TrustProxies` が指定するプロキシの背後では、クライアントのアドレスです。 |
| `Locale()`    | `"vi"` のような、リクエストの言語。アプリがそのリクエストに選んだ言語、なければブラウザーの言語、それもなければアプリのデフォルトの言語です。`c.T` と `c.Choice` は、この言語で文言を表示します（[多言語対応](../languages.md)）。 |
| `Written()`   | レスポンスが始まったかどうか。始まった後は、ステータスとヘッダーを変えられません。 |

レスポンスのメソッドは、ステータスと `Content-Type` を設定し、ボディを書きます。どれもエラーを返すので、ハンドラーは `return c.JSON(...)` で終われます。

| メソッド                     | 書くもの |
|------------------------------|--------|
| `JSON(code, v)`              | JSON にした `v`。`encoding/json` がエンコードできない値はエラーになり、何かを書く前に返されます。 |
| `String(code, s)`            | プレーンテキストとしての `s`。 |
| `HTML(code, html)`           | 渡されたとおりの、ページとしての `html`。ユーザーから来たものを含むなら、すでにエスケープされていなければなりません。 |
| `Blob(code, contentType, b)` | 指定したコンテンツタイプの `b`。 |
| `NoContent(code)`            | 204 のような、ボディのないステータス。 |

`c.Redirect(to)` は、クライアントを別の URL へ送ります。GET か HEAD の後なら 302 Found、それ以外の後なら 303 See Other です。303 なら、ブラウザーも Inertia も、PUT、PATCH、DELETE の後に GET でたどります。302 では、同じメソッドが繰り返されることがあります。`c.RedirectRoute(name, params...)` は名前付きルートへリダイレクトします。`c.RedirectBack()` は、`Referer` が示すリクエストの送り元のページがこのアプリのページならそこへ、そうでなければ `/` へリダイレクトします。`Referer` はどのサイトでも名乗れるからです。これは、複数のページにあるフォームのためのもので、認証スターターの「send the link again」のように、フォームを送信したページへ戻ります。

`Ctx` には、ページのための `Inertia` や `Location` など（[pages.md](../pages.md)）と、フォームのための `BindValid`、`Session`、`Flash` など（[forms.md](../forms.md)）もあります。

### ファイルとダウンロード

```go
app.Get("/terms", func(c *tug.Ctx) error {
	return c.File("legal/terms.pdf") // PDF として、ブラウザーに表示される
})

app.Get("/invoices/{id}", func(c *tug.Ctx) error {
	pdf, err := a.invoicePDF(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Download("invoice-"+c.Param("id")+".pdf", bytes.NewReader(pdf))
})
```

- `c.File(path)` は、アプリのファイルを 1 つ送り、その種類に応じて表示させます。PDF なら PDF として、HTML ならページとしてです。送るのは `http.ServeContent` で、範囲リクエストに対応するので、途切れたダウンロードは止まったところから続けられます。ブラウザーのキャッシュのための `If-Modified-Since` にも対応します。存在しないファイルやディレクトリは、`ErrorHandler` への 404 になります。
- `path` はアプリが決めるもので、決してリクエストから取ってはいけません。`c.File("reports/" + c.Param("name"))` は、`/reports/..%2Fapp.db` へのリクエストに `app.db` を送ってしまいます。パスの 1 つの部分に、`%2F` としてスラッシュを入れられるからです。`c.FileFS(fsys, name)` は、`os.DirFS("reports")` や、シンボリックリンクもその中にとどめる `os.Root` の `FS` のような、`fs.FS` のファイルを送ります。そこから外へ出ようとする名前は存在しないものとして、404 になります。埋め込んだファイルも、これで送ります。
- `c.Download(name, content)` は、`io.Reader` である `content` を、`name` という名前で保存するファイルとして送ります。ブラウザーはそれを表示するのではなく、保存します。名前はどう書かれていても `Content-Disposition` に入ります。ベトナム語でも、引用符や改行を含んでいてもかまわず、改行でヘッダーが終わってしまうこともありません。ブラウザーが保存するのはパスではなく名前なので、最後の `/` か `\` より前は除かれます。種類は名前の拡張子から、なければ先頭のバイトから決まります。ファイルや `bytes.Reader` のようにシークできる内容は範囲リクエストに対応し、ファイルならその時刻を `If-Modified-Since` に使います。ほかのサービスからのレスポンスのような、それ以外の内容は、読みながら送ります。閉じるのはハンドラーの役目です。
- 誰かがアップロードしたファイルは、そのバイトが示すとおりの種類で送るディスクのルート（[ファイル](../files.md#links)）か、アップロードされたときの名前で `Download` によって送ります。`File` では、HTML がアプリのページとして表示されてしまいます。

### ストリーム

```go
app.Get("/posts.csv", func(c *tug.Ctx) error {
	return c.StreamDownload("posts.csv", "text/csv; charset=utf-8", func(w io.Writer) error {
		out := csv.NewWriter(w)
		err := a.posts.each(c.Context(), func(p Post) error {
			return out.Write([]string{strconv.FormatInt(p.ID, 10), p.Title})
		})
		out.Flush()
		return cmp.Or(err, out.Error())
	})
})
```

`c.Stream(contentType, write)` は、`write` が作るそばからボディを送ります。メモリに保持するには長すぎ、読まれながら作られるボディのためのもので、たとえば、クエリが返すそばから、すべての投稿を 1 行ずつ CSV にする場合です。`c.StreamDownload(name, contentType, write)` は、それを保存するファイルとして送り、名前は `Download` と同じように付けます。各書き込みは、作られるとすぐにクライアントへ送り出されるので、行を `fetch` するクライアントのように届いたそばから読むクライアントは、1 つずつ受け取れます。小さな書き込みがたくさんあるなら、`csv.Writer` のように、書き込む側がバッファーします。

最初の書き込みより前の `write` のエラーは、ほかのエラーと同じく、ハンドラーのエラーとして `ErrorHandler` に渡されます。ボディが始まった後は、表示するエラーページがありません。エラーはログに書かれ、接続は切られます。そのため、ブラウザーはダウンロードが失敗したと伝えます。そうしなければ、半分のファイルを完全なものとして保存してしまうところです。サーバーにはレスポンスのタイムアウトがないので、ストリームは必要なだけ時間をかけられます。アプリのシャットダウンは、ほかのリクエストと同じく、最大 `ShutdownTimeout` までストリームを待ちます。

### イベント

```go
app.Get("/imports/{id}/progress", func(c *tug.Ctx) error {
	return c.Events(func(ctx context.Context, send func(tug.Event) error) error {
		for p := range a.imports.progress(ctx, c.Param("id")) {
			if err := send(tug.Event{Name: "progress", Data: p}); err != nil {
				return err
			}
		}
		return send(tug.Event{Name: "done"})
	})
})
```

`c.Events(fn)` はサーバー送信イベントを送ります。ページはそれを、ブラウザーの `EventSource` で読みます（[ページ](../pages.md#downloads-and-events)）。インポートの進み具合や、ページが表示すべき変化などです。`fn` は各イベントを `tug.Event` として送ります。ページが待ち受ける `Name`、`ID`、そしてページが `JSON.parse` で読む、JSON にした `Data` です。改行を含む名前や ID、JSON にできないデータは `send` のエラーになり、送られません。

- ストリームは `fn` が続く間だけ続きます。`fn` のコンテキストは、クライアントが去ったときと、アプリがシャットダウンするときに終了します。`Serve` は処理中のリクエストを待つので、ストリームが続くとシャットダウンが進まないからです。コンテキストが終了すると、`send` は失敗します。
- `EventSource` は、アプリのシャットダウンによるものも含めて、ストリームが終わると、動いているインスタンスにもう一度接続し、最後のイベントの ID を `Last-Event-ID` で送ります。これは `c.Request().Header` にあり、アプリはそこから続けられます。待っていたものを受け取ったページは、`EventSource` を閉じます。
- 静かなストリームは、20 秒ごとにコメントを送ります。ブラウザーはこれを読み飛ばしますが、1 分間何も流れない接続を閉じる、アプリの前段のプロキシは、これで接続を閉じずにおきます。ストリームには `Cache-Control: no-cache` と、nginx がイベントを溜め込まないよう `X-Accel-Buffering: no` が付きます。
- レスポンスはすでに始まっているので、`fn` のエラーはログに書かれます。クライアントが去ったことや、アプリのシャットダウンはエラーではありません。
- イベントはそのインスタンスだけのものです。あるインスタンスにつながったページには、別のインスタンスのイベントは届きません。`broadcast` パッケージは、どのインスタンスにつながっていても、チャンネルを購読しているすべてのページにイベントを送ります（[ブロードキャスト](../broadcasting.md)）。
- ページのライブ props は、tug gen が書き出すトランスポートを使い、イベントのルートをそのパスで購読します。クライアントは、ライブ props が指定するイベントが届くと、それらを再読み込みします（[ページ](../pages.md#live-props)）。

## バインド

```go
type UpdatePost struct {
	ID    int64    `path:"id"`     // "/posts/{id}" の {id}
	Draft bool     `query:"draft"` // ?draft=1
	Title string   `json:"title"`  // ボディ：JSON かフォーム
	Tags  []string `json:"tags"`
}

func update(c *tug.Ctx) error {
	var in UpdatePost
	if err := c.Bind(&in); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, in)
}
```

`c.Bind(&in)` は、リクエストから構造体を埋めます。各フィールドのタグが、その値をどこから取るかを示します。

| タグ           | 取得元 |
|----------------|------|
| `path:"id"`    | パスのワイルドカード `{id}`。 |
| `query:"page"` | クエリ文字列。 |
| `json:"title"` | `encoding/json` による JSON のボディ。フォームでは、`form` タグがなければ、これがフィールドのキーになります。 |
| `form:"title"` | urlencoded か multipart のフォームのボディ。 |

ボディは、その `Content-Type` に従って読みます。JSON（`application/json` か、任意の `+json` の種類）は `encoding/json` を通ります。フォーム（`application/x-www-form-urlencoded` か `multipart/form-data`）は、フィールドを `form` タグで、なければ `json` タグの名前で、それもなければフィールド名で埋めます。`form:"-"` はフィールドをフォームから除外します。`form` タグのないフィールドなら、`json:"-"` も同じ働きをします。ほかの種類のボディは 415 になります。

まずボディ、次にクエリ、最後にパスの順にバインドし、値があれば前のものを上書きします。ですから URL が優先され、ボディが URL の中の `{id}` を変えることはできません。それでも、URL に値のない `query` や `path` のフィールドなら、ボディでも埋められます。`examples/api` は、`` ID int64 `path:"id" json:"-"` `` として、ボディが ID を埋められないようにしています。

クエリやフォームでは、繰り返されるキーや、`[]` で終わるキーがスライスを埋めます。`tags=a&tags=b` や `tags[]=a&tags[]=b` です。空の値はフィールドをそのままにします。空の入力は、ゼロではなく値がないことを意味するからです。multipart のフォームのファイルは `*multipart.FileHeader` 型のフィールドに、複数なら `[]*multipart.FileHeader` 型のフィールドに入ります。空のままのファイル入力は名前のないファイルとして送られ、フィールドは nil のままです。ファイルは 32 MiB までメモリに保持され、残りは一時ファイルに置かれます。一時ファイルは、リクエストの後に net/http が削除します。Inertia のクライアントは、ファイルを含むフォームを multipart のフォームとして送ります。リストの要素は `tags[]` に、true と false は `1` と `0` として送られ、これらはバインドできます。入れ子のオブジェクトの値は `user[name]` に送られ、これはバインドできません。ファイルを含むフォームでは、フィールドを入れ子にしないでください。[ファイル](../files.md)を参照してください。

パス、クエリ、フォームの値で埋められるのは、文字列、bool、int、uint、float、`[]byte`、`time.Time`、`netip.Addr` のように `UnmarshalText` メソッドを持つ任意の型、そしてこれらのポインターとスライスです。bool は `1`、`true`、`on`、`yes` と、`0`、`false`、`off`、`no` を受け付けるので、チェックボックスの `on` もバインドできます。時刻は RFC 3339 か、HTML の `date` と `datetime-local` の入力が送る形式を受け付け、UTC として読みます。タグのない埋め込み構造体のフィールドは、`encoding/json` が昇格させるのと同じように、外側の構造体のフィールドとしてバインドされます。マップのように `Bind` が埋められない型のフィールドは、クライアントではなくプログラムの間違いです。そこに値が来ると、`Bind` は普通のエラー、つまり 500 を返します。

Inertia の `<Form>` は、フォームを JSON として送ります。値はすべて、ブラウザーの `FormData` と同じく文字列です。チェックの入ったチェックボックスからは `"on"`、数値の入力からは `"42"`、日付の入力からは `"2026-09-25"`、空のままの入力からは `""` が送られます。`encoding/json` は、これらのどれも bool、数値、`time.Time` としては受け付けません。そのため、デコードできない JSON のボディはもう一度読み、それらの文字列をフォームの値と同じように読みます。`"on"` は `true`、`"42"` は `42`、日付は UTC の日付になり、`""` はフィールドをそのままにします（リストの中なら除かれます）。これは、入れ子の構造体、リスト、マップの中など、どの深さのフィールドにも当てはまり、キーがどのフィールドを埋めるかは、`encoding/json` 自身の規則で決まります。それでも解析できない文字列は、元のとおりのエラー、「age must be a whole number」になります。API クライアントが送る `true` や `42` のように、そのままデコードできるボディは、`encoding/json` のとおりにバインドされます。また、`netip.Addr` のように自分で JSON やテキストを読むフィールドや、`json:",string"` のタグが付いたフィールドには、届いたとおりの文字列が渡されます。

解析できない値は、そのフィールドの名前を挙げるメッセージの 400 になります。「age must be a whole number」、JSON のボディなら「author.age must be a whole number」のようなメッセージです。エラーは `*BindError` を包んだ `*HTTPError` です。その後のフィールドもバインドされ、返されるのは、そうしたエラーの最初のものです。解析できないパスの値は、ほかに何が間違っていても 404 になります。`/posts/abc` は存在しないページだからです。まったく解析できない JSON は「invalid JSON」の 400 に、`Config.BodyLimit` を超えるボディは 413 になります。

ハンドラーは、`{id}` を読んで投稿を探してからフォームをバインドするハンドラーのように、複数回バインドできます。JSON のボディは、最初に読んだ後も保持されます。

`c.BindValid(&in)` は、`Bind` と同じようにバインドしてから、構造体の `validate` タグで検証します。解析できない値は、400 ではなく、フォームのエラーの 1 つになります。[forms.md](../forms.md) を参照してください。

## エラー

```go
func show(c *tug.Ctx) error {
	post, err := db.FindPost(c.Context(), c.Param("id"))
	if errors.Is(err, db.ErrNotFound) {
		return tug.NewHTTPError(http.StatusNotFound, "post not found")
	}
	if err != nil {
		return err // 500。詳細はログに残る
	}
	return c.JSON(http.StatusOK, post)
}
```

ハンドラーのエラーはアプリの `ErrorHandler` に渡され、`ErrorHandler` がそれをレスポンスにします。`tug.NewHTTPError(code, message...)` は、ステータスを決める `*HTTPError` を返します。メッセージがなければステータスのテキストになるので、`NewHTTPError(http.StatusNotFound)` は「Not Found」と伝える 404 です。`HTTPError` には 3 つのフィールドがあります。`Message` はクライアントに表示されるので、何が問題だったかを、相手にわかる言葉で伝えます。`Err` は原因で、ログのためのものです。サーバーエラーのときにログに書かれ、表示されるのは `Debug` が有効なときだけです。

```go
return &tug.HTTPError{Code: http.StatusBadGateway, Message: "the payment service didn't answer", Err: err}
```

エラーのチェーンのどこかに `*HTTPError` があれば、それが使われます。ですから、`fmt.Errorf("loading post: %w", tug.NewHTTPError(http.StatusNotFound))` も 404 です。`ErrorHandler` に届く型は、ほかに 2 つあります。1 つは `*BindError` で、`Bind` が `*HTTPError` の中に入れて返し、`Field`、`Reason`（「must be a whole number」）、そして解析のエラーである `Err` を持ちます。もう 1 つは `*PanicError` で、アプリが回復したハンドラーのパニックであり、その `Value` と `Stack` を持ちます。レスポンスを意図的に破棄するための net/http の方法である、`http.ErrAbortHandler` でのパニックは回復しません。

`DefaultErrorHandler` は、これらに次のように応答します。

- `*HTTPError` は、ステータスとメッセージを決めます。`auth` パッケージの拒否のように、`StatusCode() int` メソッドで自分のステータスを示すエラーも同じです（[認可](../authorization.md#a-no-is-a-403)）。メッセージは、500 未満ならそのエラー自身の言葉、500 以上ならステータスのテキストです。そのエラーの言葉が、クライアントに向けたものとは限らないからです。それ以外は「Internal Server Error」と伝える 500 になります。
- 500 以上のエラーは、`slog.Default()` を通じて、メソッド、パス、エラー、パニックならそのスタックとともに、「request failed」としてログに書かれます。`Debug` が有効なら、レスポンスにもそれらが表示されます。[デバッグ中](#デバッグ中)を参照してください。
- ボディは、API クライアントのように、リクエストの `Accept` ヘッダーが JSON を最優先で求めていれば `{"message":"post not found"}` という JSON、そうでなければプレーンテキストです。
- レスポンスが始まった後のエラーは、レスポンスを変えられません。エラーはログに書かれ、レスポンスは始まったとおりに送られます。
- `BindValid` の `validate.Errors` はフォームに戻されるか、API クライアントには 422 として返されます。[forms.md](../forms.md) を参照してください。
- `Config.ErrorPage` が設定されていれば、`Debug` がサーバーエラーの詳細を表示している場合を除いて、ブラウザーと Inertia のクライアントには、エラーが Inertia のページとして表示されます。[pages.md](../pages.md) を参照してください。

独自の `ErrorHandler` は、これらすべてと、どのルートも受け付けないリクエストの 404 と 405 を、`*HTTPError` として受け取ります。自分のエラーは自分で処理し、残りは `DefaultErrorHandler` に渡します。

```go
cfg := tug.ConfigFromEnv()
cfg.ErrorHandler = func(c *tug.Ctx, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		err = tug.NewHTTPError(http.StatusNotFound)
	}
	tug.DefaultErrorHandler(c, err)
}
app := tug.New(cfg)
```

自分でレスポンスを書く `ErrorHandler` は、まず `c.Written()` を確かめます。レスポンスが始まった後に残っているのは、ログだけです。

### デバッグ中

`Debug` が有効なとき（`APP_DEBUG=true` で有効になり、`tug new` が書く `.env` にもあります）、`DefaultErrorHandler` はサーバーエラーに、「Internal Server Error」の代わりに、そのエラーについてわかっていることで応答します。ブラウザーはそれをページとして受け取ります。Inertia のクライアントも同じで、遷移元のページの上にモーダルで表示します。

- **エラー**と、それが包んでいる各エラー。それぞれの Go の型も示します。`fmt.Errorf("loading post: %w", err)` なら `*fmt.wrapError`、次に `err` と続き、`errors.Join` がまとめたエラーは、それぞれ 1 段深いところに並びます。
- **パニックのスタック**。パニックを起こしたフレームから始まります。アプリのフレームは開いた状態で、それぞれ前後のソースコードの行とともに、そのフレーム自身の行に印を付けて表示されます。tug、標準ライブラリ、アプリの依存パッケージのフレームは、その間に折りたたまれます。
- **応答したルート**。その名前、ハンドラー、そしてそのルートを追加したアプリのコードの行（`app.Get("/posts/{id}", a.show)`）です。ハンドラーが返すエラーにはスタックがないので、これがエラーの出どころを示します。
- **リクエスト**。メソッド、URL、ルートの値、ID、ヘッダーです。Inertia の DevTools が残すときと同じく、`Cookie`、`Authorization`、クエリの中のトークンとパスワードは `[REDACTED]` になります。

JSON を最優先で求めるクライアントは、同じ内容を JSON（`{"message", "errors": [{"type", "message"}], "stack": [{"function", "file", "line"}], "route"}`）で受け取ります。curl のように HTML を受け付けないクライアントは、エラーとパニックのスタックをテキストで受け取ります。

`APP_EDITOR` を設定すると、各フレームのファイルが、エディターでそのファイルをその行で開くリンクになります。値は `vscode`、`cursor`、`zed`、`goland`、`sublime` のいずれか、または `myeditor://open?file={file}&line={line}` のように `{file}` と `{line}` を含む、エディターのリンクです。

このページはスクリプトを実行しません。Inertia のモーダルは、遷移元のページの Content-Security-Policy のもとでこのページを表示し、その nonce はエラーのレスポンスのものではないからです。ページは、`tug dev` のときのように、アプリをビルドした場所でアプリのソースコードを読みます。`-trimpath` を付けたビルドのように、ファイルが存在しないフレームは、ソースコードの行なしで表示されます。このページはアプリのソースコードとリクエストのヘッダーを見せてしまうので、デプロイしたアプリでは `Debug` を無効のままにします。

## ログ

tug は `slog.Default()` を通じてログを書き、それを設定することはありません。ログのハンドラー、形式、レベルは、アプリが決めることです。たとえば JSON の行にするなら、`main` で `Run` の前に設定します。

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
```

`Run` と `Serve` は、アドレスとともに「listening」を、そして「shutting down」をログに書き、`http.Server` 自身のエラーを Warn のレベルでそこへ送ります。ただし、失敗した TLS ハンドシェイクは Debug のレベルです。そのほとんどは、スキャナーや途中で諦めたクライアントなど、クライアント側の事情によるものだからです。アプリ自身のドメインのハンドシェイクで証明書を得られなかったときは、「no certificate for a handshake」という警告になります。`letsencrypt` パッケージは、アプリの起動時に各ドメインの証明書について、「a certificate is ready」か、Error のレベルで「couldn't get a certificate」をログに書きます。`DefaultErrorHandler` は、サーバーエラーで「request failed」をログに書きます。`middleware` パッケージでは、`Logger` がリクエストごとに「request」の行を、`Recover` が「panic」をログに書きます。リクエストについての行はリクエストのコンテキストとともに書かれるので、アプリ独自の `slog.Handler` で `middleware.RequestIDFrom(ctx)` を加えられます。`queue` パッケージは、失敗したジョブを、その種類と ID、そしてジョブを投入したリクエストから運んできたもの（リクエストの ID もその 1 つ）とともにログに書きます（[バックグラウンドジョブ](../jobs.md#what-a-job-carries)）。
