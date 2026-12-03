<!-- translated from docs/ssr.md at 2767eb62b806 -->

# サーバーサイドレンダリング

これがなければ、初回訪問ではページオブジェクトと空の `<div id="app">` が返り、ページが表示されるのは、ブラウザーがスクリプトを読み込んでそれをレンダリングした後です。サーバーサイドレンダリングでは、ページの HTML がすでにレスポンスに入っています。検索エンジンやリンクのプレビューはそれを読み、ページはそのスクリプトが動く前に表示されます。その後、ブラウザーがそれをハイドレートします。React は、自分がほかの場所でレンダリングした HTML を引き継ぐことをこう呼んでいます。そこから先は、アプリはいつもどおりです。

Inertia は、サーバーでも同じコンポーネント、つまり React、Vue、Svelte のコンポーネントを使って、JavaScript でページをレンダリングするので、Node が必要です。tug はそれを、アプリと並んで、専用のプロセスとして動かします。これは任意の機能で、Node がないときのようにサーバーでレンダリングされなかったページは、この機能がないときと同じようにブラウザーでレンダリングされます。

## 有効にする

```sh
tug new -ssr blog          # または: tug new -auth -ssr blog
```

`-ssr` を付けて作ったアプリには、ほかのものに加えて次のものがあります。

- `resources/js/ssr.tsx`、Vue と Svelte では `ssr.ts`。サーバー側のアプリであり、Inertia の SSR サーバーです。ブラウザー側のアプリである `app.tsx` と同じように、どのアプリにもある `resources/js/inertia.tsx` の `createApp` でアプリを作ります。Vue のものは `vue/server-renderer` の `renderToString` を、Svelte のものは `svelte/server` の `render` を渡し、React のものは `react-dom/server` のものを渡します。
- `vite.config.ts` の `@inertiajs/vite`。開発サーバーを通じてページをレンダリングし、`vite build --ssr` で `ssr.tsx` をビルドします。`npm run build` は、その両方のビルドを実行します。
- `main.go` にある、`ssr/build` から埋め込む SSR のビルド、`inertia.Config.SSR` としての `ssr.Gateway`、そして Node を動かす `app.Go(server.Run)`。
- Node が入ったイメージを使う `Dockerfile`。

```tsx
// resources/js/ssr.tsx
const render = await createApp()
...
createServer((page) => render(page as Parameters<typeof render>[0], renderToString), {
  host: '127.0.0.1',
  port: Number(process.env.SSR_PORT) || 13714,
})
```

```go
// main.go
server := &ssr.Server{Bundle: bundle, Node: os.Getenv("SSR_NODE")}
pages, err := inertia.New(inertia.Config{
	...
	SSR: &ssr.Gateway{DevServer: assets.DevServer, Server: server, URL: os.Getenv("SSR_URL")},
})
...
if os.Getenv("TUG_DEV") == "" && os.Getenv("SSR_URL") == "" {
	app.Go(server.Run)
}
```

## ページがレンダリングされる仕組み

初回訪問では、これまでどおりページオブジェクトをレンダリングし、それを JSON として `Config.SSR` に渡します。その答えが、ページの head と body です。body は、ページオブジェクトと、ページの HTML が入った `<div id="app" data-server-rendered="true">` で、`{{ .Inertia }}` の場所に入ります。head は、ページの `<title>`、その `<Head>` が持つタグ、そしてそのハンドラーが渡した head で、`{{ .InertiaHead }}` の場所に入ります。リンクがクリックされた後のような、Inertia のクライアントからの訪問には、SSR がないときと同じく JSON が返ります。サーバーでレンダリングされるのは、初回訪問だけです。

ゲートウェイは、次のいずれかでページをレンダリングします。

- `tug dev` のもとのように、Vite の開発サーバーが動いている間は、それを通じて。`@inertiajs/vite` が `/__inertia_ssr` でソースから応答するので、ページはソースの変更に追従します。
- そうでなければ、`ssr.Server` が SSR のビルドからアプリと並んで動かす Node を通じて。
- あるいは `SSR_URL`、つまり `node ssr/build/ssr.mjs` を専用の `SSR_PORT` で動かすような、アプリとは別に動かす SSR サーバーを通じて。このときアプリは、自分では Node を動かしません。

レンダリングするものがないとき、つまりビルドがまだないとき、Node がないとき、Node が起動し直しているときは、ページは代わりに、SSR がないときと同じようにブラウザーでレンダリングされます。これはアプリの起動時に一度だけ伝えられ、ページごとに伝えられることはありません。サーバーでレンダリングに失敗したページや、2 秒より長くかかったページも、ブラウザーでレンダリングされ、その失敗は Inertia のヒントとともにログに書かれます。

```
2026/09/26 16:37:20 WARN inertia: a page wasn't rendered on the server, so it renders in the browser component=Dashboard err="ssr: window is not defined, at resources/js/pages/Dashboard.tsx:12:3. The global window object doesn't exist in Node.js. Wrap browser-specific code in a onMounted/useEffect/onMount lifecycle hook, or check \"typeof window !== 'undefined'\" before using it."
```

`inertia.WithoutSSR(ctx)` は、そのリクエストのページをブラウザーでレンダリングさせます。SSR から何も得られないページ、たとえば検索エンジンが見ることのない、ログインの先にあるページのためのものです。

## アプリと並んで動く Node

`ssr.Server.Run` は、SSR のビルドを専用のディレクトリに書き出し、`SSR_PORT` に 127.0.0.1 の空いているポートを設定して、その上で Node を動かします。そのサーバーが `/health` に応答するようになると、ページはそこでレンダリングされます。Node が止まると、1 秒後、次は 2 秒後と、止まり続ける間は 1 分まで間隔を広げながら起動し直します。アプリのシャットダウンとともに `Run` は Node を止め、ディレクトリは消えます。Linux では、アプリが強制終了されて Node を止められないときでも、Node は止まります。

- `SSR_NODE` は、`/nodejs/bin/node` のような、動かす Node です。デフォルトは `PATH` にある `node` です。
- `SSR_URL` は、`http://127.0.0.1:13714` のような、別に動かす SSR サーバーです。アプリはページをそこへ送り、自分では Node を動かしません。
- `tug dev` が設定する `TUG_DEV` は、Node を使いません。開発サーバーがレンダリングします。

最初の `tug build` より前のようにビルドがないとき、または Node がないときは、`Run` はその理由を伝えて戻ります。アプリは、それでもページを配信します。

## サーバーでレンダリングされるページを書く

コンポーネントは、まずブラウザーのない Node でレンダリングされます。

- **レンダリング中に `window`、`document`、`localStorage` を使わないこと。** アプリが import するモジュールのトップレベルでも同じです。これらは、サーバーが実行しないエフェクトやイベントハンドラーに置くものです。認証スターターの `app.tsx` は、ブラウザーだけのコード、つまりフラッシュメッセージのトーストと、システムに従う外観を、サーバーが import する `inertia.tsx` の外に置いています。
- **両側で同じになること。** ブラウザーの最初のレンダリングは、サーバーの HTML と一致しなければなりません。一致しなければ、React はそれを捨ててページをもう一度レンダリングし、コンソールにはエラー #418 が出ます。ブラウザー自身の言語やタイムゾーンで書式を整えた日付は、サーバーのものとは違ってきます。ランダムなものや、ブラウザーから読んだものも同じです。認証スターターのダッシュボードは、日付を `en-US` と UTC で書式を整え、その外観のフックは `useSyncExternalStore` を通じて `localStorage` を読みます。そのサーバー側のスナップショットは `'system'` なので、ページはサーバーがレンダリングしたとおりにハイドレートし、その後でブラウザーの選択を表示します。
- **head。** ページの `<Head>` のタグは `{{ .InertiaHead }}` に入ります。その `<title>` が先に来て、ハンドラーが Go から渡した head も入ります。これらは、ブラウザーでそうするのと同じように、クライアントのコードが `serverHead` オプションでそこに置くものです（[ページの head](pages.md#ページの-head)）。tug は自分では何も加えません。`WithoutSSR` のもとにあるページや、レンダリングに失敗したページのように、サーバーがレンダリングしなかったページでも、Go から渡された head は、tug が書き出すとおりにそこに入ります。ルートテンプレート自身の `<title>` はその後ろに来ます。タイトルを持たないページのためのものです。その中のスクリプトは、そのレスポンスの nonce を持ちます。ブラウザーでは、Inertia がそれをページ自身に追加し、ページのポリシーがそれを実行するからです（[セキュリティヘッダー](../deployment.md#security-headers)）。

## 開発中

`tug dev` のもとでは、Vite の開発サーバーがソースからページをレンダリングし、head にはスタイルシートへのリンクが入るので、スクリプトを読み込んでいる間にページがスタイルなしで表示されることはありません。レンダリングに失敗したページは、そのことをヒントとともに Vite の出力に伝え、ブラウザーでレンダリングされます。`tug dev` はアプリに `TUG_DEV=1` を渡すので、アプリは自分では Node を起動しません。

## ビルドとデプロイ

`tug build` が実行する `npm run build` は `vite build && vite build --ssr` です。2 つ目のビルドが `ssr.tsx` を `ssr/build` にビルドします。パッケージもその中に入るので `node_modules` なしで動き、ソースマップは入りません。入れば、バイナリが何メガバイトも大きくなるからです。バイナリは、`public/build` と同じようにこれを埋め込みます。

バイナリは、SSR がないときと同じく静的バイナリですが、それを動かす場所に Node が必要です。SSR のあるアプリの `Dockerfile` は `gcr.io/distroless/nodejs24-debian12` を使い、`SSR_NODE=/nodejs/bin/node` を設定します。

```dockerfile
FROM gcr.io/distroless/nodejs24-debian12
ENV SSR_NODE=/nodejs/bin/node
COPY --from=server /server /server
...
ENTRYPOINT ["/server"]
```

`docker stop` はアプリを止め、アプリが Node を止めます。認証スターターのページをレンダリングする Node は、アプリ自身のメモリに加えて約 45 MB を使います。

## ssr パッケージ

```go
type Gateway struct {
	DevServer func() string // vite.Vite の DevServer：動いている間の開発サーバー
	URL       string        // 別に動かす SSR サーバー
	Server    *Server       // アプリ自身が動かす SSR サーバー
	Timeout   time.Duration // ページがレンダリングされるまで待つ時間。デフォルトは 2 秒
}

type Server struct {
	Bundle fs.FS  // `vite build --ssr` がビルドしたもの
	Entry  string // その中で、サーバーを起動するファイル。デフォルトは "ssr.mjs"
	Node   string // デフォルトは PATH にある "node"
}
```

`Gateway` は `inertia.Renderer` であり、`inertia.Config.SSR` が受け取るのはこれだけです。

```go
type Renderer interface {
	Render(ctx context.Context, page []byte) (inertia.Rendered, error)
}
```

body もエラーもない `Rendered` は、レンダリングしなかったページを表し、そのページは何も言わずにブラウザーでレンダリングされます。エラーはログに書かれ、そのページもブラウザーでレンダリングされます。`inertia` パッケージは、それが Node であることをまったく知りません。

## まだないもの

- **ストリーミング**、つまりレンダリングしながら送るページ。Inertia の SSR はそういうものではありません。そのサーバーは、アダプターの `renderToString` でページをレンダリングし、head のタグと body からなる 1 つの JSON オブジェクトで応答します。`inertia.Rendered` が持つのは、それです。ページを少しずつ送るには、Inertia のものに代えて、tug 自身の Node サーバーを、フロントエンドごとに 1 つ用意することになります。そして、head のタグと、ブラウザーへのフォールバックの両方を諦めることになります。head のタグは、それが属する body より前に送り出されるものであり、ブラウザーへのフォールバックは、レンダリングが丸ごと失敗することを前提にしているからです。ページの props はすでにページオブジェクトに入っているので、ストリームには待つものがありません。
- **アプリの下で動く複数の Node**。tug が動かすのは 1 つです。初回訪問がそれで足りなくなったアプリは、`resources/js/ssr.tsx` で `createServer` に `cluster: true` を設定できます。すると、Inertia 自身のサーバーが CPU ごとに 1 つのワーカーをフォークし、ワーカーはそのポートを共有します。tug の側に必要なものはありません。tug が動かすプロセスがプライマリになり、ワーカーが `SSR_PORT` で応答するからです。先に知っておくべきことが 2 つあります。1 つは、Inertia はワーカーが死んでもそれを起動し直さず、tug がサーバーに状態を尋ねるのは起動時だけで、それより後は尋ねないので、止まった 1 つの Node なら起動し直されるところを、減っていくワーカーのプールは気付かれないままになることです。もう 1 つは、SIGTERM、その 5 秒、そして Linux でアプリとともに死ぬことが、プライマリにしか届かないので、ワーカーが、次の実行では取れないポートの上に残ってしまうことがあることです。もう一方の方法は `SSR_URL` です。別に動かすサーバー、または 1 つのアドレスの背後にある複数のサーバーで、それを動かすものが起動も停止も行います。どちらにしても、サーバーでレンダリングされるのは初回訪問だけで、追いつけないレンダラーは、失敗ではなく、`Timeout` の時点でブラウザーでレンダリングされるページを意味します。
