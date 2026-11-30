<!-- translated from docs/pages.md at 6ae0901e9d41 -->

# 页面

页面是一个 React 组件，或者一个 Vue 或 Svelte 组件，由 Go 处理函数用 props 渲染；本指南中的页面都是 React 的。首次访问会得到一份其中含有页面的 HTML；此后，每次访问都由 Inertia 的客户端自己发出，并以 JSON 形式拿到下一个页面。`inertia` 包是这套协议（Inertia v3）的服务端部分，`vite` 包负责加载前端。[`examples/inertia`](../../examples/inertia/main.go) 用到了本页的大部分内容。

## 搭建页面

`tug new` 创建的应用在 `main.go` 中搭建它的页面：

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

`assets` 负责加载前端，来源是 `build` 或开发服务器：见 [Vite](#vite)。`inertia.Config` 有六个字段：

- `Template` 是根模板，采用 html/template 的语法。它为空或者无法解析时，`New` 会返回错误。
- `Funcs` 是模板中可用的函数，例如 `vite` 和 `viteReactRefresh`。
- `Version` 标识前端的构建（见[新的前端构建](#新的前端构建)）。
- `EncryptHistory` 见[历史记录加密](#历史记录加密)。
- `SSR` 设置之后，首次访问会在服务端渲染：见[服务端渲染](../ssr.md)。
- `Title` 在首次访问的 HTML 中用 Go 写出页面的标题，写法与客户端在浏览器中用 `title` 回调写出它的方式相同：见[页面的 head](#页面的-head)。

设置了 `Config.Inertia` 时，`c.Inertia` 和 `Page.Render` 就用它渲染，每个请求也都会经过它的中间件，这个中间件位于 App 自己的中间件里面。`Config.Session` 在重定向之后把 flash 数据和验证错误带到页面（见[表单与会话](../forms.md)）。根模板 `app.html`：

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

`{{ .Inertia }}` 放在 body 中：它就是页面对象，放在 `<script data-page="app" type="application/json">` 中，以及应用挂载到的那个 `<div id="app">`。encoding/json 会转义 `<`、`>` 和 `&`，所以任何 prop 都无法提前关闭这个 script 元素。`.Page` 是正在渲染的那个 `*inertia.Page`；这里 `vite` 会把它的组件的脚本和应用的脚本一起加载，所以首次访问会一次取回两者。放在 head 中的 `{{ .InertiaHead }}` 含有页面的处理函数交给它的 head，它的 `<title>` 在最前面，位于模板自己的标题之前，后者是为没有标题的页面准备的（见[页面的 head](#页面的-head)）。使用服务端渲染时，`<div id="app">` 中含有页面的 HTML，`{{ .InertiaHead }}` 中还含有页面 `<Head>` 的标签：见[服务端渲染](../ssr.md)。

`.Locale` 是页面所用的语言，也就是请求的语言（见[多语言](../languages.md#the-requests-language)），供页面外围的文档声明：浏览器按它断词、按它检查拼写，并用它朗读页面。页面自己的文字也是用这种语言显示的，因为 tug 用的是同一种语言。没有自己的语言时，比如应用没有语言文件时，它是 `en`。`.Dir` 是这种语言的书写方向，`rtl` 或 `ltr`，取自 `lang.Dir`，由文档在语言旁边一并声明：页面的布局会随它而变（见[语言的书写方向](../languages.md#a-languages-direction)）。

`.Nonce` 是该响应的 Content-Security-Policy nonce，由 `middleware.CSP` 生成（见[部署](../deployment.md#security-headers)），它的策略凭这个 nonce 运行脚本：`vite` 和 `viteReactRefresh` 的第一个参数就是它，供它们的脚本带上；模板自己的脚本也要带上它，写成 `<script nonce="{{ .Nonce }}">`，否则策略不会运行它。`{{ .InertiaHead }}` 中的脚本同样带着它：在浏览器中，Inertia 会把 `<Head>` 中的脚本加进页面本身，策略允许它运行；而在服务端渲染时，让它能运行的正是这个 nonce。没有 `CSP` 时，`.Nonce` 是 `""`，这些标签也就不带 nonce。

设置了 `CSPConfig.StyleNonce` 时，`<style>` 也要带上这个 nonce：模板自己的样式写成 `<style nonce="{{ .Nonce }}">`，`{{ .InertiaHead }}` 中的样式则和其中的脚本一样带上它。按 Vite 的约定，`<meta property="csp-nonce">` 把它交给在浏览器中注入样式的那些代码：`tug dev` 下，Vite 的客户端读取它，用于它注入的样式；脚手架的 `inertia.tsx` 读取它，交给 Inertia 的客户端，用于它进度条的样式：

```ts
const nonce = document.querySelector<HTMLMetaElement>('meta[property="csp-nonce"]')?.nonce
createInertiaApp({ defaults: { nonce }, ... })
```

混进页面的脚本能读到它，但它既然已经运行了，就说明它本来就带着这个 nonce；而混进页面的标记读不到它。

## 声明和渲染页面

```go
type PostsIndexProps struct {
	Posts []Post `json:"posts"`
}

var PostsIndex = tug.Page[PostsIndexProps]("Posts/Index")

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{Posts: store.List()})
}
```

`tug.Page[P]` 声明一个页面组件及其接收的 props，并返回一个 `tug.PageOf[P]`，它的 `Render` 只接受这些 props，别的都不接受。tug gen 会为这些 props 写出 TypeScript，所以接收 `PageProps<'Posts/Index'>` 的组件，是按同一份 props 检查的（见 [TypeScript](../typescript.md)）。页面要声明为包级变量：`app.Run` 启动时，tug gen 会读取它们。同一个组件用不同的 props 声明两次会 panic。没有 props 类型的页面则通过 `c.Inertia("About", tug.Props{"version": v})` 渲染，传入一个结构体，或者一个键为字符串的 map，此时 tug gen 不知道它的 props。

组件的名字就是它的文件在 `resources/js/pages` 下的路径，不带 `.tsx`（或 `.vue`、`.svelte`）：`"Posts/Index"` 就是 `resources/js/pages/Posts/Index.tsx`，脚手架 `resources/js/inertia.tsx` 中的 `resolve` 和根模板用的都是它。名字没有对应文件时，会得到一个指出该文件的错误。

首次访问，即浏览器整页加载时，会得到根模板的 HTML，其中含有页面对象：

```json
{"component":"Posts/Index","props":{"errors":{},"posts":[{"id":1,"title":"Hello, tug"}]},"url":"/posts","version":"c4b1e0…"}
```

之后的访问来自 Inertia 的客户端，带有 `X-Inertia: true`，拿到的只是以 JSON 形式发出的页面对象。`url` 是请求的路径和查询字符串，`errors` 则始终存在（见[表单与会话](../forms.md)）。中间件会给每个响应加上 `Vary: X-Inertia`，这样缓存绝不会用页面的 JSON 去回应一个索要页面 HTML 的请求。

## Props

props 是一个结构体，或者一个键为字符串的 map，按 encoding/json 的写法发出：结构体的字段按它们的 json 标签，`omitempty` 和 `json:"-"` 同样有效。唯一的区别是，无论在多深的地方，nil 的切片或 map 都会以 `[]` 或 `{}` 发出，绝不会是 `null`：页面的 TypeScript 写的是 `Post[]`，而对 null 调用 `posts.map()` 会让浏览器中的页面崩溃。传入的 props 本身不会被改动。

下面这些 prop 类型可以放在 props 中的任何位置：放在值能容纳它们的 map 中，例如 `tug.Props`，也可以放在类型中含有它们的结构体中，深度不限。客户端通过各自的路径认出它们，例如 `stats.visits`：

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

类型中不含任何 prop 类型的结构体，例如 `User`，就是数据：它会按 encoding/json 的写法整个发出，所以它自己的 `MarshalJSON` 照常有效。列表也是数据：放在切片中的 prop 类型不会被计算。

### 超出 JavaScript 范围的数字

JavaScript 的 number 能准确表示最大到 2^53 - 1 的整数，超出这个范围的整数，浏览器在读取页面时会把它四舍五入：雪花 ID `900719925474099988` 到达页面时会变成 `900719925474100000`。`inertia.BigInt` 会以 JavaScript 的 `BigInt` 形式发给页面，自 3.8.0 起，Inertia 的客户端就能读取它：

```go
type Order struct {
	ID    inertia.BigInt `json:"id"`
	Total int64          `json:"total"`
}
```

它以协议规定的 `{"$bigint": "900719925474099988"}` 形式发出，数值小的也一样，可以放在任何类型的 props 中，也可以放在 flash 数据中；它所在的页面会声明自己带有这样的值，即 `preserveBigIntegers`，客户端据此把每个这样的值变成 `BigInt`。tug gen 为它写出的类型是 `bigint`（见 [TypeScript](../typescript.md)）。不含这种值的页面照旧发出，对 3.8.0 之前的客户端也是如此。`int64` 按 encoding/json 的写法就是一个 `number`，超出安全范围时会被四舍五入；带有 `json:",string"` 标签时则是一个字符串，tug gen 为它写出的类型是 `string`。

客户端把 `BigInt` 以它的数字形式送回，`Bind` 会像读取 `int64` 那样，从 JSON、表单、查询字符串或路径中把它读入 `inertia.BigInt`；tugtest 从页面中读取它时，读到的就是它本来的数值（见[测试](../testing.md)）。

## 延后计算的 props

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

`Lazy`、`Optional` 和 `Defer` 接收一个返回值和错误的函数，只在这个 prop 要发出时才调用它；`Always` 接收的是值本身。完整访问指首次访问，或者客户端发出的、不是[局部重新加载](#局部重新加载)的访问：

| prop           | 完整访问                       | 索要它的局部重新加载           | 不索要它的局部重新加载   |
|----------------|--------------------------------|--------------------------------|--------------------------|
| 一个值         | 发出                           | 发出                           | 略去                     |
| `Lazy(fn)`     | 发出                           | 发出                           | 略去，不计算             |
| `Optional(fn)` | 略去，不计算                   | 发出                           | 略去，不计算             |
| `Always(v)`    | 发出                           | 发出                           | 发出                     |
| `Defer(fn)`    | 略去，但把它的名字告知客户端   | 发出                           | 略去，不计算             |

延迟 prop 让页面不必等它就能显示。页面对象会在 `deferredProps` 中按它所属的分组写出它的名字，这个分组默认是 `"default"`，除非给 `Defer` 指定了一个，例如 `inertia.Defer(fn, "sidebar")`；客户端会为每个分组各发一次局部重新加载去取它们，在此期间 `<Deferred data="stats" fallback={...}>` 显示它的 fallback。tug gen 把延迟 prop 和可选 prop 的类型都写成可选的：`stats?: Stats`。

并列的 props，无论是在最上层，还是在同一个 map 或结构体中，都是并发计算的，因为它们往往各自是一次查询；共用状态的函数需要自己加锁。函数返回错误或者 panic 时，渲染就会失败，例如 `inertia: prop "stats": database down`，处理函数把它返回，于是得到 500：panic 会变成一个错误，而不会让整个程序停下来。延迟 prop 上的 `.Rescue()` 让它的失败只影响自己：这个 prop 会被略去，并写在 `rescuedProps` 中，`<Deferred>` 显示它的 `rescue`，错误则通过 `slog.Default()` 记入日志。

## 合并与滚动加载

```go
func feed(c *tug.Ctx) error {
	return c.Inertia("Feed", tug.Props{
		"posts":    inertia.Merge(store.PostsAfter(c.Query("after")), inertia.MatchOn("id")),
		"activity": inertia.Lazy(store.Activity).Merge(inertia.Prepend()),
		"stats":    inertia.Defer(store.FeedStats).Merge(inertia.DeepMerge()),
	})
}
```

合并 prop 是局部重新加载时追加到客户端已有内容上、而不是替换它的 prop：列表会被追加，对象会拿到新的键，就像点击“More”按钮取回接下来的文章那样。完整访问仍然会整个替换它。`Lazy(fn).Merge(...)` 和 `Defer(fn).Merge(...)` 把这两种 prop 变成合并 prop。这些选项是函数而不是方法，所以每种 prop 类型只接收适用于它的那些：

- `Prepend()` 把新的项放在客户端已有的项前面。
- `DeepMerge()` 合并每一层的对象，以及其中的列表。
- `MatchOn("id")` 指定判断两个项是否为同一项的键，这样新的那份会就地替换旧的那份；对于位于 `data` 下的项，则写 `"data.id"`。
- `AppendAt("data")` 在 prop 内部的某个路径上合并，例如分页列表的 `data`；`PrependAt` 则把新的项放在前面。

被客户端重置的 prop，例如 `router.reload({ reset: ['posts'] })` 重置的那些，发出时不带它的合并标记，于是客户端会替换它已有的内容。

`Scroll` 是列表中的一页，供 Inertia 的 `<InfiniteScroll>` 使用：列表滚动时，它会索要这一页之后或之前的页。`examples/inertia` 就是这样为它的文章分页的：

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

这个函数返回客户端在 `page` 查询参数中索要的那一页，以及它所处的位置：[`tug.Paginate`](#分页) 会把两者都算出来；也可以用 `inertia.PageNumbers(page, more)` 说明按页码分页的某一页处于什么位置，或者自己构造一个游标的 `inertia.Paging`，没有对应页的地方留 nil，并用 `PageName` 指定另一个查询参数。这个 prop 以 `{"data": [...]}` 的形式发出，分页信息放在 `scrollProps` 中，供 `<InfiniteScroll data="posts">` 使用，并在 `data` 上合并：之后的页追加在后面，之前的页放在前面。`.MatchOn("id")` 避免两页都有的某一项显示两次，`.Defer()` 把这个列表排除在首次加载之外，重置则让它从头开始。

## 分页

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

// 应用自己的查询：tug 不含任何 SQL。
func (s *Store) CountPosts() (n int, err error) {
	err = s.db.QueryRow("SELECT count(*) FROM posts").Scan(&n)
	return n, err
}

func (s *Store) Posts(limit, offset int) ([]Post, error) {
	rows, err := s.db.Query("SELECT id, title FROM posts ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	// ... 然后把这些行扫描进 posts
}
```

`tug.Paginate(c, perPage, count, fetch)` 就是 `?page` 所索要的那一页：`count` 说明一共有多少项，`fetch` 则按传给它的 limit 和 offset 取回某一页的各项，这两个值就是 SQL 的 `LIMIT` 和 `OFFSET` 所接收的。`tug.Paginated[T]` 就是这一页，连同它所处的位置，使用的键与 Laravel 的分页器写出的相同，所以为 Laravel 写的分页导航也能读懂它：

| 键 | 说明 |
|-----|------------|
| `data` | 这一页的各项，没有时为 `[]`。 |
| `current_page`、`last_page` | 当前页的页码，以及最后一页的页码：列表中没有任何项时为 1。 |
| `per_page`、`total` | 每页有多少项，以及列表共有多少项。 |
| `from`、`to` | 这一页第一项和最后一项在列表中的位置，从 1 开始；这一页没有任何项时为 `null`。 |
| `first_page_url`、`last_page_url`、`prev_page_url`、`next_page_url` | 指向这些页的链接，后两个在没有对应页时为 `null`。 |
| `path` | 列表的路径，不带查询字符串。 |
| `links` | 分页导航的链接：当前页附近的每一页都是一个 `{url, label, active}`，被省略的那些页则是一个没有 URL 的 `"..."`。 |

这些链接都是路径，带着列表显示时所用的查询字符串，只改动其中的页码，这样它的筛选条件和排序也会跟着一起带过去：`/posts?page=3&status=draft`。总页数少于 14 时，`links` 中有每一页；否则是头两页、末两页，以及当前页两侧各三页，和 Laravel 的一样；但与 Laravel 不同，其中没有“Previous”和“Next”，因为那是页面必须当作 HTML 来显示的 HTML 实体：承担这个角色的是 `prev_page_url` 和 `next_page_url`。React 中的分页导航，就像 `examples/inertia` 中的那样：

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

不是数字的页码，或者小于 1 的页码，都是第一页，和 Laravel 一样。超出最后一页的页码，得到的是空的一页，并带有供分页导航使用的 `last_page`，而不是 404，因为列表可能在两次访问之间变短；`count` 先运行，所以无论某一页超出最后一页多远，`fetch` 都不会被要求去取一页没有任何项的内容。每页多少项只由应用决定：能自己挑选它的客户端，也就能挑选数据库要读多少数据。

另外还有两个，用于不适合计数的列表：

- `tug.SimplePaginate(c, perPage, fetch)` 返回一个 `tug.SimplePaginated[T]`，用于长得无法在每次访问时都计数的列表：`fetch` 会被要求比一页多取一项，以便知道是否还有下一页；这样的页没有 `last_page`、`total` 和 `links`，但有 `current_page_url`。
- `tug.CursorPaginate(c, perPage, fetch, cursor)` 返回一个 `tug.CursorPaginated[T]`，用于读取期间各项会增减的列表，比如动态流：`cursor` 说明某一项在查询的排序中处于什么位置，它是应用自己的值，例如该项的时间和 ID，`fetch` 则取回上一页最后一项之后的各项，第一页时为 `nil`。下一页的链接以 base64url 形式的 JSON 把它带在 `?cursor` 中，一同发出的还有 `data`、`next_cursor` 和 `next_page_url`。它没有签名，Laravel 的游标也没有：它只是说明从哪里开始，伪造的游标也只是从查询允许这个页面看到的内容中的别处开始；无法解码的游标就是第一页。游标只向前走：要取某一页之前的内容，就要把查询反过来运行，这要由应用自己来写。

```go
type PostCursor struct {
	At time.Time `json:"at"`
	ID int64     `json:"id"`
}

feed, err := tug.CursorPaginate(c, 20,
	func(after *PostCursor, limit int) ([]Post, error) { return store.PostsAfter(after, limit) },
	func(p Post) PostCursor { return PostCursor{At: p.CreatedAt, ID: p.ID} })
```

每一种页的 `Paging()` 都是它交给 `inertia.Scroll` 的位置信息，如上所示，所以一次查询既能支撑按页码分页，也能支撑 `<InfiniteScroll>`。`tug.PageName("comments_page")` 读取并链接另一个查询参数，用于同一个页面上的第二个列表，第一个列表的参数则保持不变。tug gen 像写出任何泛型结构体那样写出每一种页，例如 `Paginated_Post`，所以不带计数的那一种，它的 TypeScript 中就没有 `total`。

在由 `QUERY` 渲染的页面上（见[由 QUERY 渲染的页面](#由-query-渲染的页面)），客户端会把重新加载的数据放在请求体中发送，无限滚动要取的下一页也在其中，所以分页器先从请求体中读取 `page` 和 `cursor`，再读查询字符串。这种页面的链接是 GET 的链接，即 `?page=2`，它不会带上搜索发送的内容：所以它的分页导航改用 `router.reload({ data: { page } })` 来索要某一页，`examples/inertia` 的归档页在搜索过之后就是这样做的。

## 一次性 props

```go
func checkout(c *tug.Ctx) error {
	return c.Inertia("Checkout", tug.Props{
		"plans":     inertia.Once(store.Plans),
		"countries": inertia.Once(store.Countries, inertia.Until(time.Now().Add(24*time.Hour))),
	})
}
```

一次性 prop 是客户端拿到之后就会跨页面保留下来的 prop，例如国家列表。客户端在每次访问时写出它已有的那些，页面就会略去它们，也不去计算它们。重新发送它的情形有三种：它在 `Until` 指定的时间过期；`Fresh(true)` 强制重新发送，比如它背后的数据已经改变；以及局部重新加载索要它。`As("countries")` 指定客户端把它保留成什么名字，默认是它的路径，这样 props 名字不同的页面也能共用同一份。`Defer`、`Optional` 和 `Merge` prop 上的 `.Once(...)` 接收同样的选项：客户端已有的延迟一次性 prop 不会再被取回。

## 局部重新加载

局部重新加载只重新索要页面的一部分 props，例如 `router.reload({ only: ['stats'] })`。它会写出页面的组件，以及它要的 props（来自 `only`），或者它不要的 props（来自 `except`）；写出的是另一个组件时，它拿到的是整个页面。两种写法中的路径都可以指向嵌套的 props。以 [Props](#props) 中的 `DashboardProps` 为例：

- `only: ['stats']` 拿到 `stats` 的全部内容。
- `only: ['stats.visits']` 拿到的 `stats` 中含有 `visits` 和 `total`，但没有 `sales`：`stats` 只是路上经过的一层，所以会往里看，而不是整个发出。
- `except: ['stats.sales']` 拿到页面的其余内容。
- `only: ['user.name']` 拿到 `user` 的全部内容，因为 `User` 是数据。

无论是否被索要，`errors` 和最上层的 `Always` props 都会发出；位于 map 或结构体中的 `Always` prop，则在重新加载深入到那一层时发出，上面的 `total` 就是这样。prop 的函数返回的内容会整个发出；合并和一次性的元数据只跟着被索要的 props 一起发出，不会跟着路上经过的那些发出。

## 实时 props

```go
func dashboard(c *tug.Ctx) error {
	return c.Inertia("Dashboard", tug.Props{
		// 在本浏览器或别的浏览器中创建、修改或删除文章时，
		// 都会重新统计。
		"stats": inertia.Defer(store.Stats).Live(inertia.On("/posts/events", "created", "updated", "deleted")),
		"bell":  inertia.Lazy(unread).Live(inertia.On("/broadcasts", "notification"), inertia.Throttle(5*time.Second)),
	})
}
```

实时 prop 是事件到来时由客户端刷新的 prop，自 Inertia 3.11 起可用：客户端会用一个请求，对这个事件所涉及的 props 做一次局部重新加载，就像 `router.reload({ only })` 那样。`.Live(...)` 把 `Lazy`、`Always`、`Defer`、`Once` 或 `Optional` prop 变成实时的，它仍然是原来的类型，TypeScript 中也是如此：

- `inertia.On(url, events...)` 按路径指定应用中一条用 `c.Events` 发送事件的路由，例如 `/broadcasts`，也可以是由路由名字生成的路径，并指定这条路由上会刷新该 prop 的那些事件。这条路由自己决定谁可以关注它，就像任何页面的路由决定谁可以看到它一样（见[广播](../broadcasting.md#who-may-listen)）。一个 prop 可以关注多条路由。
- `inertia.Throttle(d)` 让这个 prop 最多每 `d` 刷新一次，无论它的事件来得多频繁；客户端自己的默认值是一秒，`0` 则每来一个事件就刷新一次。
- 实时的延迟 prop 要等客户端拿到它之后才会刷新，实时的可选 prop 则要等局部重新加载索要过它之后：客户端绝不会去索要它还没有加载过的 prop。
- 合并 prop 不能是实时的，因为每次刷新都会把它的全部内容再追加一遍：`Merge` 和 `Scroll` 没有 `Live`，而两者兼具的延迟 prop 会 panic。

页面对象的 `liveProps` 按路径写出每个实时 prop，连同它的路由和事件：不是局部重新加载的响应会写出每一个，包括它略去的那些，而局部重新加载写出的是它计算过的那些。客户端借助 tug gen 写出的传输层 `resources/js/tug/live.ts` 关注这些路由，脚手架的 `createInertiaApp` 接收的就是它：

```tsx
import { live } from '@/tug/live'

createInertiaApp({
  live,
  // ...
})
```

- 每条路由一个 `EventSource`，页面的 props 在这条路由上监听的所有事件共用它；它随第一个监听建立而打开，随最后一个监听结束而关闭，访问另一个页面就会让这些监听离开。
- 连接断开时，比如应用为部署而重启时，浏览器会重新连接，客户端随后会刷新每一个实时 prop，以补上它错过的事件。
- 每个页面都是一个独立的 socket，由它自己生成的 ID 标识，客户端会在每个请求中以 `X-Socket-Id` 发送它，供 `inertia.ToOthers` 使用（见[广播](../broadcasting.md#values-and-the-others)）。
- 页面自己的某次访问（例如表单的访问）正在进行时，它的实时 props 不会重新加载：期间到来的事件会等这次访问结束，而客户端此前为更早的事件安排好的重新加载则会被丢弃，因为这次访问的响应会重新带回整个页面。事件所说的变化可能正是这次访问造成的，它在提交时就发布出来，早于这次访问的响应到达：此时的重新加载会带着那个已被这次变化换掉的 cookie，比如新密码带来的那次登录换掉的 cookie，而它的响应晚于这次访问的响应到达，就会把那个旧 cookie 放回去。

有事件到来、涉及页面的某些 props 时，客户端会触发它的 `live` 事件，带上这些 props、这条路由，以及该事件的名字和数据；返回 `false` 的监听器会跳过这次重新加载：认证脚手架的验证页面改为整页重新加载，它的处理函数则用仪表盘页面来回应：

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

`useProp('stats')` 说明某个 prop 是否正在被取回，供需要显示某个 prop 正在刷新的页面使用。

## 由 QUERY 渲染的页面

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

`QUERY` 请求和 GET 一样安全，只是它的数据放在请求体中，自 Inertia 3.10 起可用：它用于大到或者嵌套得深到放不进查询字符串的搜索或筛选。`router.query(url, data)`、`<Form method="query">` 和 `<Link method="query">` 发送这样的请求，以 JSON 形式发送，带有文件时则作为 multipart 表单发送；`Router.Query` 添加这样一条路由，它的处理函数像绑定 POST 的请求体那样绑定它的请求体（见[表单与会话](../forms.md#a-search-by-query)）。

- 这个页面的 URL 就是它的路径，和 GET 的一样，其中不含搜索内容。客户端会保留渲染它的那个请求体，并把这个页面的每次重新加载都作为带着同一个请求体的 `QUERY` 发出：局部重新加载、延迟 prop、轮询、无限滚动和实时 prop 都是如此。
- 刷新、从别处过来的链接，以及由 multipart 表单渲染的页面的重新加载（客户端不保留这种页面的请求体），都用 GET 索要这个页面，不带请求体。这个路径也接收 GET，那是它自己的另一条路由，由上面的 `posts.archive` 用同一个处理函数回应，发出所有文章。
- `QUERY` 之后的重定向是 303，客户端会改用 GET 跟随它，而浏览器本会继续用 `QUERY` 发送：Inertia 的中间件会把 302 变成 303，`c.Redirect` 直接写出 303。
- 按协议的规定，前端构建不一致时的 409 只发给 GET：`QUERY` 的重定向之后的那个 GET 会收到它。

## 共享 props

认证脚手架（`tug new -auth`）与每个页面共享这些 props：

```go
// Auth 是每个页面共享的 auth prop：已登录的用户，
// 访客时为 null。
type Auth struct {
	User *User `json:"user"`
}

pages.Share("appName", appName)
pages.Share("auth", Auth{})  // 访客时的值，tug gen 也借此知道它的类型
pages.ShareFunc(a.shareAuth) // 为每个请求生成 inertia.Props{"auth": Auth{User: u}}
```

`Share` 给每个页面一个值。`ShareFunc` 给每个页面（包括错误页面）为每个请求计算出来的 props，例如已登录的用户；代价不小的 prop 可以用 `Lazy`，这样不索要它的局部重新加载就会跳过这部分工作。两者都用于搭建阶段，在应用开始提供服务之前调用。tug gen 会把用 `Share` 共享的 props 的 TypeScript 写进 `SharedProps`，它是每个页面 `PageProps` 的一部分。为每个请求计算出来的 prop，tug gen 看不出它的类型，所以脚手架会先共享一个同类型的值：这样 `auth.user` 在每个页面上都是 `User | null`（更多内容见 [TypeScript](../typescript.md)）。

中间件通过上下文与某一个请求的页面共享 props：

```go
// withTeam 与它下面的每个页面共享团队信息。
func withTeam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithProps(r.Context(), inertia.Props{"team": store.Team(r)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

页面自己的 props 优先于同名的共享 props。在共享 props 之间，来源越晚，它对这个请求知道得越多：`WithProps` 优先于 `ShareFunc`，`ShareFunc` 优先于 `Share`，每一种中后调用的也优先于先调用的。App 自己的中间件运行在会话中间件的外面，所以需要会话的中间件要放在路由组或路由上（见[路由](routing.md)）。

## 页面的 head

页面的 `<Head>` 在它的脚本运行之后，在浏览器中给它标题。而搜索引擎的爬虫，以及生成链接预览的程序，比如 Slack 或 iMessage 的，只读 HTML，不运行脚本：它们在每个页面上看到的都会是根模板的标题。处理函数可以从 Go 这边给它的页面提供 `<head>` 中的元素：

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

`inertia.Title` 是页面的标题；`inertia.Meta` 是一个按 name 指定的 meta 标签，例如描述；`inertia.Property` 是一个按 property 指定的 meta 标签，例如 Open Graph 的那些，链接预览就是由它们生成的；`inertia.Link` 则是一个按 rel 指定的链接，例如规范链接。它们会作为页面的 `head` prop 发出，开启 `serverHead` 选项后，Inertia 的客户端会把它们保留在文档的 head 中，脚手架的 `resources/js/inertia.tsx` 就是这样设置的：

```ts
createInertiaApp({
  title: (title) => (title ? `${title} · blog` : 'blog'),
  serverHead: true,
  // ...
})
```

在首次访问的 HTML 中，它们则通过 `{{ .InertiaHead }}` 出现在根模板自己的标题之前：

```html
<title>Hello, tug · blog</title>
<meta data-inertia="description" name="description" content="Pages rendered by React, with props from Go handlers.">
```

其中的标题来自 `inertia.Config.Title`，它写出标题的方式与客户端的回调相同：

```go
// pageTitle 写出页面标题的方式，与 resources/js/inertia.tsx 在浏览器中
// 写出标题的方式相同。
func pageTitle(title string) string {
	if title == "" {
		return "blog"
	}
	return title + " · blog"
}
```

- **已转义：** 客户端会把 `head` prop 中的字符串作为 HTML 放进页面，所以 tug 自己用各个部分写出每个元素，每一部分都按 `html/template` 转义文本的方式转义，并且不接受应用提供的任何 HTML：文章的内容无法变成脚本。搜索引擎和链接预览读取的是标题、meta 标签和链接；脚本，比如 JSON-LD 的结构化数据，不在其中。
- **带键：** 每个元素都带有 `data-inertia`，即它的键：`title`、meta 标签的 name 或 property，或者链接的 rel。客户端在页面之间按这个键匹配元素，而页面自己带有该 `head-key` 的 `<Head>` 元素优先于服务端的元素。同一个键的元素会替换它之前的那个，所以中间件用 `inertia.WithHead` 给每个页面提供站点自己的元素，处理函数的元素再替换它们；`Key` 给元素一个自己的键，第二个 `og:image` 就需要这样。首次访问的标题不带键：React 和 Vue 的适配器会用它们自己的、同样的标题替换不带键的标题，而 Svelte 把文档的标题放在那里的第一个 `<title>` 中，带键的标题会把它一起带走。
- **标题按客户端的写法写出：** 客户端通过它的 `title` 回调写出标题，就像它写出 `<Head title>` 那样。首次访问的 HTML 中还没有任何脚本运行过，它的标题由 `inertia.Config.Title` 写出，脚手架的 `pageTitle` 用同样的方式写出它，即 `Hello, tug · blog`；让两者保持一致是应用自己的事。
- **Svelte 的标题来自 `Head.svelte`：** Svelte 自己设置文档的标题，就放在那里的第一个 `<title>` 中；而访问离开这个页面时，它的适配器会把来自服务端的标题撤掉，连文档的标题一起撤掉。所以 Svelte 脚手架的 `serverHead` 是一个把标题排除在外的函数，页面（包括首页）的标题来自 `Head.svelte`，首次访问的 HTML 中则由 `pageTitle` 写出它。
- **页面自己的 head：** `head` 不是共享 prop，而共享 prop 会被瞬时访问带到下一个页面。页面自己名为 `head` 的 prop 优先，此时它的 HTML 中不含 tug 写出的任何内容。局部重新加载不索要它时就会略去它，因为重新加载同一个页面时，客户端会保留 head，并在访问去到另一个 URL 以及返回时同步它。错误页面拿到的是中间件给它的 head，而不是它的处理函数给那个本打算渲染的页面的 head。
- **使用 SSR 时：** 在服务端渲染的页面，它的 head 中已经有这些元素了，是客户端的代码放进去的，所以 tug 不再写出任何内容；SSR 没有渲染的页面则拿到 tug 写出的内容（见[服务端渲染](../ssr.md)）。

```go
// siteHead 给每个页面提供站点的卡片，页面自己的卡片会替换它。
func siteHead(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithHead(r.Context(), inertia.Property("og:image", "https://example.com/card.png"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

## 重定向与访问

`c.Redirect(to)` 在 GET 或 HEAD 之后用 302 回应，在其他请求之后用 303：303 会让浏览器和 Inertia 在 PUT、PATCH 或 DELETE 之后改用 GET 跟随重定向，而 302 可能会重复原来的方法。对于 Inertia 的客户端，中间件还会把 PUT、PATCH 或 DELETE 之后的 302 变成 303，这适用于自己写出重定向的处理函数。flash 数据会一并带过去（见[表单与会话](../forms.md)）。

客户端的 XHR 会跟随重定向，并期待终点是一个 Inertia 页面。要把浏览器送到另一个网站，或者送到应用中不是 Inertia 页面的某个页面，就用 `c.Location(url)` 让它整页加载这个 URL：Inertia 的客户端会得到一个 409，URL 放在 `X-Inertia-Location` 中，其他任何请求得到的则是一个重定向。flash 数据同样会一并带过去，留给浏览器接下来看到的那个应用页面：它加载的那个页面，或者它从另一个网站返回时回到的那个页面。`inertia.Location(w, r, url)` 为任何 net/http 处理函数做同样的事，但不带 flash 数据，因为它不知道会话。

来自 Inertia 客户端的访问，需要用一个页面、一个重定向或一个 `Location` 来回应。什么都没写就返回 nil 的处理函数，会像 net/http 那样回应一个没有响应体的 200，而客户端只能把它显示成一个空的对话框，就像它显示任何不是 Inertia 的响应那样：`return c.RedirectBack()` 会回到这次访问所来自的页面，并重新计算它的 props。

### 新的前端构建

部署之后，已经打开着页面的浏览器仍然运行着旧的前端，并在每次访问时用 `X-Inertia-Version` 发送它的版本。版本与应用的 `Version` 不一致的 GET 请求，会在处理函数运行之前得到一个 409，它自己的 URL 放在 `X-Inertia-Location` 中，客户端随即整页加载这个 URL，新的前端也就一起加载进来了。用旧前端发出的表单仍然能通过；它之后的 GET 会重新加载，flash 数据则等着这个 GET。这个 URL 是一个路径，而协议的示例中是完整的 URL：在终结 TLS 的代理之后，完整的 URL 只能去猜协议是什么。

### 片段

重定向到带有 `#fragment` 的 URL 时，Inertia 的客户端收到的是一个 409，URL 放在 `X-Inertia-Redirect` 中，客户端自己发出这次访问：否则它的 XHR 会跟随这个重定向，把片段丢掉。预取请求的重定向不作处理。重定向之前调用 `c.PreserveFragment()` 则是反过来：重定向之后的那个页面会告诉客户端，保留这次访问原有的片段，这样从 `/posts/1#comments` 发出的评论会回到评论那里。它和 flash 数据一样，需要 `Config.Session`。

## 下载与事件

下载用的是普通链接 `<a href>`，而不是 Inertia 的 `<Link>`，因为后者的访问索要的是一个页面，其他任何响应都会显示在对话框中。浏览器会按 `Content-Disposition` 的要求保存这个文件，并留在当前页面：

```tsx
<a href={route('posts.export')}>Download as CSV</a>
```

页面可以用一个 `EventSource` 关注服务器上的工作，例如导入的进度，这个 `EventSource` 连到一条 `c.Events` 的路由上（见[事件](routing.md#事件)），然后用 Inertia 的 `router.reload` 重新加载这项工作改变的 props：

```tsx
useEffect(() => {
  const events = new EventSource(route('imports.progress', { id }))
  events.addEventListener('progress', (e) => setDone(JSON.parse(e.data).done))
  events.addEventListener('done', () => {
    events.close() // 否则它会重新连接，就像流结束时那样
    router.reload({ only: ['posts'] })
  })
  return () => events.close()
}, [id])
```

别处发生的变化，由另一个人、在另一个实例上造成的变化，通过 `broadcast` 包到达页面（见[广播](../broadcasting.md)），由一条 `c.Events` 的路由转发出去，再由实时 prop 关注它：这个变化的事件到来时，客户端就重新加载它（见[实时 props](#实时-props)）。

`examples/inertia` 的归档页可以把它的文章导出成 CSV，由 `c.StreamDownload` 一行一行地生成；它那一页文章也是实时的，另一个浏览器中创建、修改或删除文章时就会更新。

## 错误页面

设置了 `Config.ErrorPage` 时，比如脚手架把它设为 `"Error"`，默认的 ErrorHandler 就用这个页面显示错误，并带上错误自己的状态码：处理函数返回的 `tug.NewHTTPError(http.StatusNotFound, "post not found")`、没有路由匹配的请求所得到的 404 或 405，或者 500。这个页面会拿到共享 props，以及 `tug.ErrorPageProps`，即 `status` 和 `message`，tug gen 会为它们写出 TypeScript：脚手架的 `resources/js/pages/Error.tsx` 接收 `PageProps<'Error'>`。

浏览器和 Inertia 的客户端得到的是这个页面；API 客户端，即 `Accept` 请求头把 JSON 放在首位的客户端，得到的是 `{"message":"post not found"}`。不是 `*tug.HTTPError` 的错误，是一个消息为“Internal Server Error”的 500，详细信息留在日志中；开启 `Config.Debug`（`APP_DEBUG=true`）时，500 会改为显示它的详细信息，显示在一个专门的页面上，Inertia 的客户端会把这个页面显示在模态框中（见[调试时](routing.md#调试时)）。没有错误页面时，错误就是纯文本，Inertia 的客户端会把它显示在对话框中。

这个页面由 `pages.RenderStatus(w, r, code, component, props)` 渲染，它就是换了状态码的 `Render`：无论状态码是什么，客户端都会显示 Inertia 的响应。你自己的 `Config.ErrorHandler` 也可以用它。在处理函数中配合 `c.Response()` 和 `c.Request()` 调用它时，它渲染出的页面不含 `c.Inertia` 交给页面的 flash 数据和验证错误，所以要返回某个错误状态码，就返回一个 `*tug.HTTPError`。

## 历史记录加密

客户端会把它显示过的每个页面连同 props 一起保存在浏览器的历史记录中。在 `inertia.Config` 中设置 `EncryptHistory: true` 后，它会加密这些页面，这样会话结束之后就读不出它们了。加密用的是 `window.crypto.subtle`，浏览器只在 HTTPS 和 localhost 上提供它；其他情况下，客户端会在控制台给出警告，并不加密地保存这些页面。`inertia.WithEncryptHistory(ctx, on)` 为某一个请求开启或关闭它，不论 Config 怎么设置：要为一组页面这样做，就放在像上面 `withTeam` 那样的中间件中。

`c.ClearHistory()` 让接下来显示的那个页面告诉客户端，清除它已经加密的历史记录，退出登录时就应该这样做。客户端会更换它的密钥，于是它加密过的那些页面都读不出来了，返回其中某个页面时会重新取回它。它和 flash 数据一样，在重定向之后到达页面。`encryptHistory` 和 `clearHistory` 只在为 true 时才出现在页面对象中。

## Vite

`vite.New` 接收一个 `vite.Config`。`Build` 是 Vite 的构建产物，其中含有 `.vite/manifest.json`：在脚手架中，它是 `main.go` 嵌入的 `public/` 目录下的 `public/build`，所以 `tug build` 生成的二进制文件中就含有前端（见[部署](../deployment.md)）。`Base` 是构建产物对外提供的 URL 路径，没有设置时为 `/build/`，它必须与 `vite.config.ts` 传给 `vite build` 的 `base` 一致。`HotFile` 是开发服务器运行期间写入自己地址的那个文件。

`vite` 的第一个参数是页面的 nonce，后面是各个入口，名字与 `vite.config.ts` 中的输入相同；`viteReactRefresh` 只接收那个 nonce。在 nonce 出现之前写的模板，第一个参数是入口，这会得到一个提示先传入 `.Nonce` 的错误。

hot 文件存在时，`vite` 会从开发服务器加载每个入口，放在它的客户端之后，那个客户端负责热更新；`viteReactRefresh` 则加上 `@vitejs/plugin-react` 需要的前导代码，Vue 和 Svelte 的插件不需要它，所以它们的应用的根模板中没有这一项。脚手架 `vite.config.ts` 中的一个插件，会在开发服务器启动时写入 `public/hot`，并在它停止时删除这个文件；`tug dev` 会把两者都运行起来（见[命令行工具](../cli.md)）。这个文件在每次渲染时都会读取，所以页面会自动切换过去，不需要重启。如果 Vite 没有干净退出，留下了 `public/hot`，页面就会被指向一个并不存在的开发服务器：把它删掉。

否则这些标签就来自构建产物的 manifest：每个入口的脚本、它自己的 CSS 以及它导入的各个 chunk 的 CSS，还有每个这样的 chunk 的 `modulepreload`，其中脚本和预加载都带着那个 nonce。manifest 中没有的入口会得到一个指出它的错误，完全没有构建产物也是如此，此时首次访问得到的是 500。`assets.Version()` 是 manifest 的哈希值，还没有构建时为 `""`：它正是 `inertia.Config.Version` 所需要的，因为每次构建都有自己的 manifest。

`ServeHTTP` 在 `Base` 下提供构建产物，脚手架用 `app.Get("/build/{path...}", tug.WrapHandler(assets))` 为它添加路由。Vite 写进 `assets/` 的文件，是按内容的哈希值命名的，所以它们会被缓存一年，带有 `Cache-Control: public, max-age=31536000, immutable`；manifest 以及任何以点开头的名字都不对外提供。

可以压缩的类型的文件，对 `Accept-Encoding` 接受 gzip 的浏览器会以 gzip 发出，带有 `Content-Encoding: gzip`，对不接受的浏览器则按原样发出，两者都带有 `Vary: Accept-Encoding`，因为应用就是单个二进制文件，前面没有 Web 服务器来压缩它发出的内容。每个文件在第一次被索要时压缩，并保留下来：认证脚手架的构建产物，640 KB 的脚本和样式，发出时是 205 KB，每次启动后压缩一次，用时 24 毫秒。JavaScript、CSS、SVG、JSON、HTML、纯文本、source map、WebAssembly，以及 TTF 和 OTF 字体都会压缩；图片、WOFF 字体、音频和视频已由它们各自的格式压缩过，按原样发出，gzip 压不小的文件也是如此。范围请求针对的是发出的字节。

如果构建产物中某个文件旁边有它自己的压缩副本，即 `name.br` 和 `name.gz`，比如由应用的 Vite 的某个压缩插件写出的那些，就优先用它们，brotli 优先于 gzip。brotli 能把脚手架的构建产物压到 178 KB，但 Go 的标准库没有它的编码器，所以这要由应用自己添加。页面和 JSON 不压缩：见[部署](../deployment.md#compression)。

## DevTools

[Inertia 的 DevTools](https://inertiajs.com/docs/v3/advanced/devtools) 是一个浏览器扩展，支持 Chrome 和 Firefox，它在浏览器开发者工具中的面板会列出页面的每个请求：客户端做了什么，旁边是应用对这个响应的说明，这些内容来自 tug 为每个请求保存的条目。一个条目中含有：路由，按它的路径和名字；应用中回应了这个请求的函数，以及它定义在哪里；页面是在哪里渲染的，以及组件的文件，tug 会在 `resources/js/pages` 中找它，脚手架的页面就放在那里，这是为了面板上那些打开编辑器的链接；每个 prop，按它的路径，连同客户端拿到的那个值、它的类型（例如 `defer` 或 `merge`）、它是不是共享的以及在哪里共享的；还有请求的请求头和请求体、响应的响应头和响应体、状态码，以及应用用了多长时间。每个请求都按它的种类命名，面板据此筛选它们：首次访问、访问、局部重新加载、延迟 prop 的取回、轮询、预取、Precognition 检查，或者普通 HTTP 请求，例如 `EventSource` 的请求。

`Config.DevTools` 开启它，`tug.ConfigFromEnv` 从 `TUG_DEV` 中读取它，而 `TUG_DEV` 由 `tug dev` 设置（见[命令行工具](../cli.md)），所以 `tug new` 创建的应用在 `tug dev` 下才有它，`tug build` 生成的二进制文件中绝不会有，因为这些条目保存了请求发送的内容。关闭时，它的任何部分都不会运行，也不会回应任何请求。

这些条目是 `.tug/devtools` 中的文件，每个条目一个文件，所以 `tug dev` 重新构建应用之后它们依然在：浏览器的每个标签页保留最新的 100 个，并且不保留超过一天的。面板在 `/_inertia/devtools/entries` 读取它们，最新的在前，并在 `/_inertia/devtools/entries/{id}` 读取其中某一个，App 会在它自己的中间件之前回应这些请求，所以它们不会出现在日志中，也不会用掉会话为下一个页面保留的 flash 数据。响应会在 `X-Inertia-Devtools-Id` 中写出它的条目，首次访问的页面则写在一个 `<script data-inertia-devtools-id type="application/json">` 中，它是数据，绝不会被运行，所以 Content-Security-Policy 不会管它。

密钥一类的内容保存为 `[REDACTED]`：`password`、`password_confirmation`、`current_password`、`token`、`access_token`、`refresh_token`、`secret`、`client_secret`、`api_key` 和 `recovery_codes` 这些键下面的值，无论它们位于 props 和请求体的哪一层，URL 的查询字符串中的也算，不分大小写，带不带下划线都算，例如 `accessToken` 和 `client-secret`；还有 `Cookie`、`Set-Cookie`、`Authorization`、`Proxy-Authorization`、`X-XSRF-Token` 和 `X-CSRF-Token` 这几个头部。请求体是文本且不超过 256,000 字节时才保存：JSON 和表单保存它们的各个值，页面保存它的页面对象，multipart 表单保存它的各个字段，其中每个文件只保存它的名字、大小和类型，绝不保存它的字节。其余的会被略去，并说明原因：流，例如 `c.Events` 发送的内容；不是文本或者更大的请求体；以及并非来自 Inertia 客户端的写请求的请求体，例如 HTML 表单或 `fetch` 的请求体。

回应了请求的函数，在处理函数渲染了页面或者发出了重定向时，就是这个处理函数；也可能是路由的某个包装函数替它回应，比如认证脚手架的 `usersOnly` 把访客重定向到登录页，用的是 Go 给它的名字，对于包装函数，那是它闭包的名字 `usersOnly.func1`。tug 替处理函数回应时，比如回应处理函数返回的错误时，它是调用了 `Bind`、`BindValid` 或 `Validate` 的那个函数；而处理函数什么都没读取时，它是路由的处理函数，并附上添加这条路由的那一行代码。中间件，无论是应用的还是 tug 的，都只是路上经过的一层，绝不会是回应了请求的那个函数。

记录条目绝不会让响应失败：无法保存的条目会被丢弃，日志会以 Debug 级别说明原因。

编程智能体把这些条目当作文件来读，脚手架的 `AGENTS.md` 就是这样要求的，这样它在 `tug dev` 提供服务时就能看到某个页面被发送了什么：每个条目都是 JSON，按它的 ID 命名，ID 按请求到来的时间排序，所以最新的在最后；它的 `__meta` 中含有请求的 `url`、`status` 和页面的 `component`，`propValues` 中是客户端拿到的那些 props，`route` 中是回应了请求的函数，无论这个请求来自浏览器还是 `curl`。

## 不配合 tug 使用 inertia 包

`inertia` 包不导入 tug 的任何内容，`vite` 包也不导入，所以它们可以配合 net/http 上的任何路由器使用。`Render` 渲染一个页面，`Middleware` 则包在那些渲染页面的处理函数外面：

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

tug 添加的是把它们连起来的那部分：`c.Inertia` 通过 `inertia.WithErrors` 和 `inertia.WithFlash`，把会话中的验证错误和 flash 数据交给每次渲染，并通过 `inertia.WithClearHistory` 和 `inertia.WithPreserveFragment`，把 `ClearHistory` 和 `PreserveFragment` 所要求的内容交给它；ErrorHandler 则把错误显示为一个页面。没有 tug 时，这些都由应用自己调用。`inertia.IsInertia(r)` 判断一次访问是否来自 Inertia 的客户端。Inertia 的 DevTools 只有 tug 才有，因为是它的 App 保存这些条目的。
