<!-- translated from docs/pages.md at 6ae0901e9d41 -->

# Trang

Một trang là một component React, Vue hoặc Svelte mà một handler Go
render với props; các trang trong hướng dẫn này là của React. Lượt truy
cập đầu nhận HTML có trang ở trong đó; sau đó, client của Inertia tự
thực hiện từng lượt truy cập và nhận trang tiếp theo dưới dạng JSON. Gói
`inertia` là phía máy chủ của giao thức đó, Inertia v3, còn gói `vite`
tải frontend. [`examples/inertia`](../../examples/inertia/main.go) dùng
gần hết những gì có ở đây.

## Thiết lập

Một ứng dụng do `tug new` tạo ra thiết lập các trang của nó trong
`main.go`:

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

`assets` tải frontend, từ `build` hoặc từ máy chủ phát triển: xem
[Vite](#vite). `inertia.Config` có sáu trường:

- `Template` là template gốc, theo cú pháp của html/template. `New` thất
  bại khi nó rỗng hoặc không parse được.
- `Funcs` là các hàm của template đó, chẳng hạn `vite` và
  `viteReactRefresh`.
- `Version` cho biết bản build của frontend
  ([Một bản build mới](#một-bản-build-mới)).
- `EncryptHistory` được trình bày trong
  [Mã hóa lịch sử](#mã-hóa-lịch-sử).
- `SSR` render các lượt truy cập đầu trên máy chủ, khi nó được đặt:
  [ssr.md](../ssr.md).
- `Title` nói tiêu đề của một trang từ Go trong HTML của lượt truy cập
  đầu, như callback `title` của client nói nó trong trình duyệt:
  [Phần head của một trang](#phần-head-của-một-trang).

Khi `Config.Inertia` được đặt, `c.Inertia` và `Page.Render` render bằng
nó, và mọi request đi qua middleware của nó, bên trong middleware của
chính App. `Config.Session` mang dữ liệu flash và lỗi kiểm tra hợp lệ
sang trang sau một lần chuyển hướng ([forms.md](../forms.md)). Template
gốc, `app.html`:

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

`{{ .Inertia }}` nằm trong body: đó là đối tượng trang, trong
`<script data-page="app" type="application/json">`, cùng
`<div id="app">` nơi ứng dụng được mount vào. encoding/json escape `<`,
`>` và `&`, nên không prop nào có thể đóng phần tử script sớm. `.Page`
là `*inertia.Page` đang được render; ở đây `vite` tải script của
component của trang cùng với script của ứng dụng, nên lượt truy cập đầu
lấy cả hai cùng lúc. `{{ .InertiaHead }}`, trong head, chứa phần head mà
handler của trang đã trao cho nó, với `<title>` của nó trước, đứng trước
`<title>` của chính template, thứ dành cho một trang không có tiêu đề
riêng ([Phần head của một trang](#phần-head-của-một-trang)). Với render
phía máy chủ, `<div id="app">` có HTML của trang ở trong đó, và
`{{ .InertiaHead }}` cũng có các thẻ `<Head>` của trang:
[ssr.md](../ssr.md).

`.Locale` là ngôn ngữ của trang, ngôn ngữ của request
([languages.md](../languages.md#the-requests-language)), để tài liệu bao
quanh trang nói ra: trình duyệt ngắt từ theo nó, kiểm tra chính tả theo
nó, và đọc trang lên theo nó. Đó là ngôn ngữ mà những từ của chính trang
được nói bằng, vì tug cũng nói chúng bằng ngôn ngữ đó. Khi trang không
có ngôn ngữ riêng, như với một ứng dụng không có catalog, nó là `en`.
`.Dir` là chiều viết của ngôn ngữ đó, `rtl` hoặc `ltr`, theo `lang.Dir`,
để tài liệu nói ra cạnh ngôn ngữ: cách bố trí của một trang theo chiều
đó ([Chiều viết của một ngôn ngữ](../languages.md#a-languages-direction)).

`.Nonce` là nonce Content-Security-Policy của phản hồi, thứ mà
`middleware.CSP` tạo ra
([deployment.md](../deployment.md#security-headers)), và là thứ mà
policy của nó dựa vào để cho một script chạy: `vite` và
`viteReactRefresh` nhận nó trước, để các script của chúng mang theo, và
một script của chính template cũng mang nó, dưới dạng
`<script nonce="{{ .Nonce }}">`, nếu không policy sẽ không cho nó chạy.
Các script trong `{{ .InertiaHead }}` cũng mang nó: trong trình duyệt,
Inertia thêm script của một `<Head>` vào chính trang, thứ mà policy cho
chạy, còn khi được render trên máy chủ thì nonce mới là thứ cho nó chạy.
Không có `CSP`, `.Nonce` là `""`, và các thẻ không mang nonce nào.

Với `CSPConfig.StyleNonce`, một `<style>` cũng mang nonce: một style của
chính template, `<style nonce="{{ .Nonce }}">`, và các style trong
`{{ .InertiaHead }}`, như các script của nó.
`<meta property="csp-nonce">` trao nonce cho những gì chèn style trong
trình duyệt, theo quy ước của Vite: client của Vite đọc nó cho các style
mà nó chèn khi chạy `tug dev`, và `inertia.tsx` của các starter đọc nó
cho client của Inertia, cho style của thanh tiến trình:

```ts
const nonce = document.querySelector<HTMLMetaElement>('meta[property="csp-nonce"]')?.nonce
createInertiaApp({ defaults: { nonce }, ... })
```

Một script lọt được vào trang thì đọc được nonce, nhưng khi đó nó đã
chạy nhờ nonce rồi; còn markup lọt vào thì không đọc được.

## Khai báo và render trang

```go
type PostsIndexProps struct {
	Posts []Post `json:"posts"`
}

var PostsIndex = tug.Page[PostsIndexProps]("Posts/Index")

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{Posts: store.List()})
}
```

`tug.Page[P]` khai báo một component trang cùng props mà nó nhận, và trả
về một `tug.PageOf[P]`, với `Render` chỉ nhận đúng props đó. tug gen
sinh TypeScript của chúng, nên component, thứ nhận
`PageProps<'Posts/Index'>`, được kiểm tra theo cùng những props ấy
([typescript.md](../typescript.md)). Hãy khai báo các trang dưới dạng
biến ở cấp package: tug gen đọc chúng khi `app.Run` khởi động. Một
component được khai báo hai lần với props khác nhau sẽ gây panic. Một
trang không có kiểu props thì đi qua
`c.Inertia("About", tug.Props{"version": v})`, với một struct hoặc một
map có khóa là chuỗi, và tug gen không biết props của nó.

Tên của một component là đường dẫn tệp của nó dưới `resources/js/pages`,
không kèm `.tsx` (`.vue`, `.svelte`): `"Posts/Index"` là
`resources/js/pages/Posts/Index.tsx`, cho `resolve` trong
`resources/js/inertia.tsx` của starter và cho template gốc. Một tên
không có tệp tương ứng là một lỗi nêu tên tệp đó.

Lượt truy cập đầu, khi trình duyệt tải trọn cả trang, nhận HTML của
template gốc với đối tượng trang ở trong đó:

```json
{"component":"Posts/Index","props":{"errors":{},"posts":[{"id":1,"title":"Hello, tug"}]},"url":"/posts","version":"c4b1e0…"}
```

Những lượt truy cập sau đến từ client của Inertia, với `X-Inertia: true`,
và chỉ nhận đối tượng trang, dưới dạng JSON. `url` là đường dẫn và query
của request, còn `errors` thì luôn có ([forms.md](../forms.md)).
Middleware thêm `Vary: X-Inertia` vào mọi phản hồi, nên một cache không
bao giờ trả lời một request xin HTML của trang bằng JSON của trang đó.

## Props

Props là một struct hoặc một map có khóa là chuỗi, và được gửi đi đúng
như encoding/json viết chúng: các trường của struct theo tag json của
chúng, kể cả `omitempty` và `json:"-"`. Khác biệt duy nhất là một slice
hay map nil, ở bất kỳ độ sâu nào, được gửi đi dưới dạng `[]` hoặc `{}`,
không bao giờ là `null`: TypeScript của trang nói `Post[]`, và
`posts.map()` trên một null là một lỗi làm sập trang trong trình duyệt.
Props được truyền vào thì không bị thay đổi.

Các kiểu prop dưới đây đặt được ở bất cứ đâu trong props: trong các map
mà giá trị có thể chứa chúng, chẳng hạn `tug.Props`, và trong các struct
có kiểu chứa một kiểu prop, ở bất kỳ độ sâu nào. Client nhận biết từng
prop theo đường dẫn của nó, như `stats.visits`:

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

Một struct có kiểu không chứa kiểu prop nào, chẳng hạn `User`, là dữ
liệu: nó được gửi đi nguyên vẹn, đúng như encoding/json viết nó, nên
`MarshalJSON` của riêng nó vẫn hoạt động. Một danh sách cũng vậy: một
kiểu prop nằm trong slice sẽ không được tính.

### Số vượt quá giới hạn của JavaScript

Một số trong JavaScript chứa được mọi số nguyên đến 2^53 - 1, và trình
duyệt làm tròn số vượt quá mức đó khi đọc trang: một ID dạng snowflake,
`900719925474099988`, đến nơi thành `900719925474100000`. Một
`inertia.BigInt` đi đến trang dưới dạng một `BigInt` của JavaScript, thứ
mà client của Inertia đọc được từ bản 3.8.0:

```go
type Order struct {
	ID    inertia.BigInt `json:"id"`
	Total int64          `json:"total"`
}
```

Nó được gửi đi dưới dạng `{"$bigint": "900719925474099988"}` của giao
thức, kể cả với một số nhỏ, trong props thuộc kiểu nào cũng vậy và trong
dữ liệu flash, và trang của nó cho biết nó có một số như vậy,
`preserveBigIntegers`, để client biến mỗi số đó thành một `BigInt`. tug
gen sinh kiểu `bigint` cho nó ([typescript.md](../typescript.md)). Một
trang không có số nào như vậy thì vẫn đi như trước, kể cả đến một client
trước bản 3.8.0. Một `int64` là một `number`, đúng như encoding/json
viết nó, bị làm tròn khi vượt quá khoảng an toàn, hoặc là một chuỗi với
`json:",string"`, thứ mà tug gen sinh kiểu `string`.

Client gửi một `BigInt` trở lại dưới dạng các chữ số của nó, thứ mà
`Bind` đọc vào một `inertia.BigInt` từ JSON, từ một form, từ query hay
từ đường dẫn, như cách nó đọc một `int64`, còn tugtest đọc một `BigInt`
từ một trang thành đúng con số của nó ([testing.md](../testing.md)).

## Props được tính sau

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

`Lazy`, `Optional` và `Defer` nhận một hàm trả về giá trị cùng một lỗi,
và chỉ gọi hàm đó khi prop được gửi đi; `Always` nhận trực tiếp giá trị.
Một lượt truy cập đầy đủ là lượt truy cập đầu, hoặc một lượt truy cập
của client mà không phải là [lượt tải lại một phần](#tải-lại-một-phần):

| Prop           | Lượt truy cập đầy đủ                    | Lượt tải lại một phần có xin prop | Lượt không xin prop             |
|----------------|-----------------------------------------|-----------------------------------|---------------------------------|
| một giá trị    | được gửi                                | được gửi                          | không được gửi                  |
| `Lazy(fn)`     | được gửi                                | được gửi                          | không được gửi, không được tính |
| `Optional(fn)` | không được gửi, không được tính         | được gửi                          | không được gửi, không được tính |
| `Always(v)`    | được gửi                                | được gửi                          | được gửi                        |
| `Defer(fn)`    | không được gửi, được nêu tên cho client | được gửi                          | không được gửi, không được tính |

Một prop trì hoãn cho phép trang hiện ra mà không phải chờ nó. Đối tượng
trang nêu tên prop đó trong `deferredProps`, dưới nhóm của nó, là
`"default"` trừ khi `Defer` được cho một nhóm khác, như trong
`inertia.Defer(fn, "sidebar")`, và client lấy từng nhóm bằng một lượt
tải lại một phần riêng, trong khi
`<Deferred data="stats" fallback={...}>` hiện phần fallback. tug gen
sinh kiểu cho các prop trì hoãn và prop tùy chọn dưới dạng tùy chọn:
`stats?: Stats`.

Các prop đứng cạnh nhau, ở cấp cao nhất hay trong cùng một map hoặc
struct, được tính đồng thời, vì mỗi prop thường là một truy vấn riêng;
những hàm dùng chung trạng thái thì phải tự bảo vệ trạng thái đó. Một
hàm trả về lỗi hoặc gây panic sẽ làm việc render thất bại, chẳng hạn
`inertia: prop "stats": database down`, và handler trả về lỗi đó thành
một lỗi 500: một panic trở thành một lỗi thay vì làm sập cả chương
trình. `.Rescue()` trên một prop trì hoãn giữ riêng thất bại của prop
đó: prop không được gửi và được nêu tên trong `rescuedProps`,
`<Deferred>` hiện phần `rescue` của nó, còn lỗi thì được ghi log qua
`slog.Default()`.

## Gộp và cuộn

```go
func feed(c *tug.Ctx) error {
	return c.Inertia("Feed", tug.Props{
		"posts":    inertia.Merge(store.PostsAfter(c.Query("after")), inertia.MatchOn("id")),
		"activity": inertia.Lazy(store.Activity).Merge(inertia.Prepend()),
		"stats":    inertia.Defer(store.FeedStats).Merge(inertia.DeepMerge()),
	})
}
```

Một prop gộp là prop mà một lượt tải lại một phần cộng thêm vào những gì
client đang có, thay vì thay thế: một danh sách được nối thêm, và một
object nhận các khóa mới, như khi một nút "More" lấy các bài viết tiếp
theo. Một lượt truy cập đầy đủ vẫn thay thế toàn bộ như cũ.
`Lazy(fn).Merge(...)` và `Defer(fn).Merge(...)` biến chúng thành prop
gộp. Các tùy chọn là hàm chứ không phải phương thức, nên mỗi kiểu prop
chỉ nhận những tùy chọn áp dụng được cho nó:

- `Prepend()` đặt các phần tử mới trước những phần tử client đang có.
- `DeepMerge()` gộp các object ở mọi độ sâu, cùng các danh sách trong
  chúng.
- `MatchOn("id")` cho biết khóa nào khiến hai phần tử là cùng một phần
  tử, để một bản mới thay thế bản cũ ngay tại chỗ của nó; dùng
  `"data.id"` cho các phần tử nằm ở `data`.
- `AppendAt("data")` gộp tại một đường dẫn bên trong prop, chẳng hạn
  `data` của một danh sách đã phân trang; `PrependAt` đặt các phần tử
  mới lên trước.

Một prop mà client đặt lại, như `router.reload({ reset: ['posts'] })`
làm, được gửi đi mà không kèm nhãn gộp của nó, nên client thay thế những
gì nó đang có.

`Scroll` là một trang của một danh sách, dành cho `<InfiniteScroll>` của
Inertia, thứ xin các trang sau nó, hoặc trước nó, khi danh sách được
cuộn. Như cách `examples/inertia` phân trang các bài viết của nó:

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

Hàm này trả về trang mà client xin, qua tham số query `page`, cùng vị
trí của trang đó: [`tug.Paginate`](#phân-trang) tính cả hai, hoặc
`inertia.PageNumbers(page, more)` cho biết vị trí của một trang được
đánh số, còn một `inertia.Paging` gồm các cursor, nil ở nơi không có,
với `PageName` cho một tham số query khác. Prop được gửi đi dưới dạng
`{"data": [...]}`, với phần phân trang của nó trong `scrollProps`, dành
cho `<InfiniteScroll data="posts">`, và gộp tại `data`: nối thêm với một
trang sau, và thêm lên trước với một trang trước. `.MatchOn("id")` giữ
cho một phần tử mà cả hai trang đều có không hiện ra hai lần,
`.Defer()` để danh sách không có trong lần tải đầu, còn một lần đặt lại
sẽ bắt đầu lại từ đầu.

## Phân trang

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

// Truy vấn của riêng ứng dụng: tug không có SQL.
func (s *Store) CountPosts() (n int, err error) {
	err = s.db.QueryRow("SELECT count(*) FROM posts").Scan(&n)
	return n, err
}

func (s *Store) Posts(limit, offset int) ([]Post, error) {
	rows, err := s.db.Query("SELECT id, title FROM posts ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	// ... và các hàng, được scan vào posts
}
```

`tug.Paginate(c, perPage, count, fetch)` là trang của một danh sách mà
`?page` xin: `count` cho biết có bao nhiêu phần tử, còn `fetch` lấy các
phần tử của một trang, theo limit và offset được truyền cho nó, đúng như
`LIMIT` và `OFFSET` của SQL nhận chúng. Một `tug.Paginated[T]` là trang
đó, kèm vị trí của nó, dưới những khóa mà các bộ phân trang của Laravel
viết ra, nên một thanh phân trang viết cho Laravel vẫn đọc được nó:

| Khóa | Ý nghĩa |
|------|---------|
| `data` | Các phần tử của trang, `[]` khi không có phần tử nào. |
| `current_page`, `last_page` | Số của trang này, và của trang cuối: là 1 với một danh sách không có phần tử nào. |
| `per_page`, `total` | Một trang có bao nhiêu phần tử, và cả danh sách có bao nhiêu. |
| `from`, `to` | Vị trí của phần tử đầu và phần tử cuối trong danh sách, tính từ 1, hoặc `null` với một trang không có phần tử nào. |
| `first_page_url`, `last_page_url`, `prev_page_url`, `next_page_url` | Liên kết đến những trang đó, hai khóa cuối là `null` ở nơi không có trang tương ứng. |
| `path` | Đường dẫn của danh sách, không kèm query. |
| `links` | Các liên kết của thanh phân trang: `{url, label, active}` cho từng trang quanh trang này, và `"..."`, không có URL, cho những trang bị bỏ qua. |

Các liên kết là đường dẫn, kèm query mà danh sách được hiện ra với nó,
và chỉ số trang được thay đổi, để các bộ lọc cùng thứ tự của danh sách
đi theo nó: `/posts?page=3&status=draft`. `links` có mọi trang khi có
dưới 14 trang, nếu không thì có hai trang đầu, hai trang cuối, và ba
trang mỗi bên của trang này, như của Laravel; khác với Laravel, nó không
có "Previous" và "Next" trong đó, vốn là các HTML entity mà một trang sẽ
phải hiện dưới dạng HTML: `prev_page_url` và `next_page_url` chính là
hai liên kết đó. Một thanh phân trang trong React, như của
`examples/inertia`:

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

Một số trang không phải là số, hoặc nhỏ hơn 1, được coi là trang đầu,
như Laravel vẫn làm. Một trang vượt quá trang cuối thì rỗng, kèm
`last_page` cho thanh phân trang, chứ không phải lỗi 404, vì một danh
sách có thể ngắn lại giữa hai lượt truy cập; `count` chạy trước, nên
`fetch` không bị hỏi về một trang không có phần tử nào, dù trang đó vượt
quá trang cuối bao nhiêu. Số phần tử mỗi trang là chuyện của riêng ứng
dụng: một client chọn được số đó sẽ chọn được cơ sở dữ liệu phải đọc bao
nhiêu.

Còn hai hàm nữa, cho những danh sách mà việc đếm không phù hợp:

- `tug.SimplePaginate(c, perPage, fetch)` là một
  `tug.SimplePaginated[T]`, cho một danh sách dài đến mức không nên đếm
  ở mỗi lượt truy cập: `fetch` được hỏi nhiều hơn một trang đúng một
  phần tử, để biết có trang tiếp theo hay không, và trang đó không có
  `last_page`, `total` hay `links`, nhưng có `current_page_url`.
- `tug.CursorPaginate(c, perPage, fetch, cursor)` là một
  `tug.CursorPaginated[T]`, cho một danh sách mà các phần tử đến và đi
  trong lúc nó được đọc, như một bảng tin: `cursor` là vị trí của một
  phần tử theo thứ tự của truy vấn, một giá trị của riêng ứng dụng,
  chẳng hạn thời gian và ID của phần tử, còn `fetch` lấy các phần tử sau
  phần tử cuối, với `nil` cho trang đầu. Liên kết của trang tiếp theo
  mang nó, dưới dạng JSON trong base64url, qua `?cursor`, cùng `data`,
  `next_cursor` và `next_page_url`. Nó không được ký, như của Laravel:
  nó chỉ cho biết bắt đầu từ đâu, và một cursor bịa ra chỉ bắt đầu ở một
  chỗ khác trong phạm vi mà truy vấn cho trang đó thấy; một cursor không
  decode được thì thành trang đầu. Các cursor đi về phía trước: một
  trang trước một cursor nào đó cần chạy truy vấn theo chiều ngược lại,
  và đó là việc ứng dụng phải tự viết.

```go
type PostCursor struct {
	At time.Time `json:"at"`
	ID int64     `json:"id"`
}

feed, err := tug.CursorPaginate(c, 20,
	func(after *PostCursor, limit int) ([]Post, error) { return store.PostsAfter(after, limit) },
	func(p Post) PostCursor { return PostCursor{At: p.CreatedAt, ID: p.ID} })
```

`Paging()` của mỗi trang là vị trí của trang đó dành cho
`inertia.Scroll`, như ở trên, nên một truy vấn phục vụ được cả các trang
được đánh số lẫn `<InfiniteScroll>`. `tug.PageName("comments_page")` đọc
và tạo liên kết theo một tham số query khác, cho một danh sách thứ hai
trên cùng một trang, và để nguyên tham số của danh sách thứ nhất. tug
gen sinh kiểu cho từng loại như cách nó sinh cho mọi struct generic,
thành `Paginated_Post`, nên một trang không có phần đếm thì không có
`total` trong TypeScript của nó.

Trên một trang do một `QUERY` render ([Trang do một QUERY
render](#trang-do-một-query-render)), client gửi dữ liệu của một lượt
tải lại trong body, trong đó có trang tiếp theo của cuộn vô hạn, và các
bộ phân trang đọc `page` cùng `cursor` từ body trước, rồi mới đến query.
Các liên kết của một trang như vậy là liên kết của một GET, `?page=2`,
thứ sẽ đi mà không mang theo những gì lượt tìm kiếm đã gửi: thay vào đó,
thanh phân trang của nó xin một trang bằng `router.reload({ data: { page
} })`, như trang lưu trữ của `examples/inertia` vẫn làm sau khi được tìm
kiếm.

## Prop một lần

```go
func checkout(c *tug.Ctx) error {
	return c.Inertia("Checkout", tug.Props{
		"plans":     inertia.Once(store.Plans),
		"countries": inertia.Once(store.Countries, inertia.Until(time.Now().Add(24*time.Hour))),
	})
}
```

Một prop một lần là prop mà client giữ lại sau khi đã có, qua các trang,
chẳng hạn một danh sách các quốc gia. Client nêu tên những prop nó đang
có ở mỗi lượt truy cập, và trang bỏ chúng ra, không tính chúng nữa. Một
prop được gửi lại khi nó hết hạn, vào thời điểm mà `Until` chỉ định; khi
`Fresh(true)` buộc gửi lại, chẳng hạn sau khi dữ liệu đằng sau nó đã
thay đổi; và khi một lượt tải lại một phần xin nó. `As("countries")` cho
biết client giữ nó dưới tên nào, khi tên đó không phải đường dẫn của
prop, để các trang có props khác tên nhau dùng chung được một bản.
`.Once(...)` nhận đúng những tùy chọn đó trên các prop `Defer`,
`Optional` và `Merge`: một prop một lần kiểu trì hoãn mà client đã có
thì không được lấy lại.

## Tải lại một phần

Một lượt tải lại một phần xin lại một số props của trang, như
`router.reload({ only: ['stats'] })` làm. Nó nêu tên component của
trang, cùng những props nó muốn, qua `only`, hoặc những props nó không
muốn, qua `except`; một lượt tải lại nêu tên một component khác sẽ nhận
cả trang. Đường dẫn vươn được vào các props lồng nhau, theo cả hai cách.
Với `DashboardProps` ở [Props](#props):

- `only: ['stats']` nhận toàn bộ `stats`.
- `only: ['stats.visits']` nhận `stats` với `visits` và `total` ở trong
  đó, không có `sales`: `stats` nằm trên đường đi, nên nó được xem vào
  bên trong chứ không được gửi nguyên vẹn.
- `except: ['stats.sales']` nhận phần còn lại của trang.
- `only: ['user.name']` nhận toàn bộ `user`, vì `User` là dữ liệu.

`errors` và các prop `Always` ở cấp cao nhất đều được gửi, dù có được
xin hay không; một prop `Always` nằm trong một map hay struct chỉ được
gửi khi lượt tải lại đi đến chỗ đó, như `total` ở trên. Những gì hàm của
một prop trả về đều được gửi nguyên vẹn, còn metadata về gộp và về prop
một lần chỉ đi cùng những props được xin, không đi cùng những props nằm
trên đường đi.

## Live props

```go
func dashboard(c *tug.Ctx) error {
	return c.Inertia("Dashboard", tug.Props{
		// Được đếm lại khi một bài viết được tạo, sửa hoặc xóa, ở đây hay
		// trong một trình duyệt khác.
		"stats": inertia.Defer(store.Stats).Live(inertia.On("/posts/events", "created", "updated", "deleted")),
		"bell":  inertia.Lazy(unread).Live(inertia.On("/broadcasts", "notification"), inertia.Throttle(5*time.Second)),
	})
}
```

Một live prop là prop mà client làm mới khi một sự kiện đến, có từ
Inertia 3.11: một lượt tải lại một phần của những props mà sự kiện đó
chạm đến, trong một request duy nhất, đúng như
`router.reload({ only })` tạo ra. `.Live(...)` làm cho một prop `Lazy`,
`Always`, `Defer`, `Once` hay `Optional` trở thành live, và nó vẫn giữ
nguyên kiểu của mình, kể cả trong TypeScript:

- `inertia.On(url, events...)` chỉ định một route của ứng dụng gửi sự
  kiện bằng `c.Events`, theo đường dẫn của route đó, như `/broadcasts`,
  hoặc đường dẫn mà tên của một route tạo ra, cùng những sự kiện trên
  route đó làm mới prop. Route quyết định ai được theo dõi nó, như route
  của một trang quyết định ai được xem trang đó
  ([Phát sự kiện](../broadcasting.md#who-may-listen)). Một prop theo dõi
  được nhiều route.
- `inertia.Throttle(d)` làm mới prop nhiều nhất một lần mỗi `d`, dù các
  sự kiện của nó đến dày đến đâu; mặc định của chính client là một giây,
  còn `0` làm mới prop ngay khi từng sự kiện đến.
- Một live prop trì hoãn chỉ được làm mới khi client đã có nó, như một
  prop tùy chọn chỉ được làm mới khi một lượt tải lại một phần đã xin
  nó: client không xin prop nào mà nó chưa tải.
- Một prop gộp không thể là live, vì mỗi lần làm mới sẽ cộng thêm toàn
  bộ prop đó một lần nữa: `Merge` và `Scroll` không có `Live`, và một
  prop trì hoãn vừa gộp vừa live sẽ gây panic.

`liveProps` của đối tượng trang nêu tên từng live prop theo đường dẫn
của nó, kèm các route và sự kiện của nó: một phản hồi không phải là lượt
tải lại một phần sẽ nêu tên mọi live prop, kể cả những prop nó không
gửi, còn một lượt tải lại một phần nêu tên những prop nó đã tính. Client
theo dõi các route đó qua lớp truyền tải mà tug gen sinh ra,
`resources/js/tug/live.ts`, thứ mà `createInertiaApp` của các starter
nhận:

```tsx
import { live } from '@/tug/live'

createInertiaApp({
  live,
  // ...
})
```

- Một `EventSource` cho mỗi route, dùng chung cho mọi sự kiện mà các
  props của trang lắng nghe trên route đó, được mở cùng prop đầu tiên và
  đóng cùng prop cuối cùng, như khi một lượt truy cập sang trang khác
  rời khỏi chúng.
- Trình duyệt kết nối lại khi một kết nối bị mất, như khi ứng dụng khởi
  động lại để triển khai, và khi đó client làm mới mọi live prop, cho
  những sự kiện nó đã bỏ lỡ.
- Mỗi trang là một socket riêng, theo một ID mà nó tạo ra, thứ mà client
  gửi kèm mỗi request trong `X-Socket-Id`, dành cho `inertia.ToOthers`
  ([Phát sự kiện](../broadcasting.md#values-and-the-others)).
- Trong khi một lượt truy cập của chính trang đang trên đường, như lượt
  truy cập của một form, các live props của trang không được tải lại:
  một sự kiện đến trong lúc đó sẽ chờ lượt truy cập kết thúc, và một
  lượt tải lại mà client đã dự định trước đó, cho một sự kiện trước, sẽ
  bị bỏ, vì phản hồi của lượt truy cập mang trang về mới nguyên. Thay
  đổi mà một sự kiện nói đến có thể là thay đổi của chính lượt truy cập
  đó, được phát ra khi nó commit, trước khi phản hồi của nó về: một lượt
  tải lại khi ấy sẽ đi kèm cookie mà thay đổi đó đã thay thế, như cookie
  của lần đăng nhập sau một mật khẩu mới, và phản hồi của nó, về sau
  phản hồi của lượt truy cập, sẽ đặt cookie cũ trở lại.

Khi một sự kiện đến cho các props của một trang, client phát sự kiện
`live` của nó, kèm các props, route cùng tên và dữ liệu của sự kiện, và
một listener trả về `false` sẽ bỏ qua lượt tải lại: trang xác minh của
starter auth tải lại cả trang thay cho điều đó, và handler của nó trả
lời bằng dashboard:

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

`useProp('stats')` cho biết một prop có đang được lấy hay không, dành
cho một trang muốn hiện prop đang được làm mới.

## Trang do một QUERY render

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

Một `QUERY` là một request an toàn như GET nhưng có dữ liệu nằm trong
body, có từ Inertia 3.10: cho một lượt tìm kiếm, hay một bộ lọc, quá lớn
hoặc quá nhiều tầng so với một query string. `router.query(url, data)`,
`<Form method="query">` và `<Link method="query">` gửi một request như
vậy, dưới dạng JSON, hoặc dưới dạng form multipart khi có tệp trong đó,
còn `Router.Query` thêm một route của method đó, với handler bind body
như bind body của một POST
([Form và session](../forms.md#a-search-by-query)).

- URL của trang là đường dẫn của nó, như URL của một GET, không có phần
  tìm kiếm trong đó. Client giữ lại body đã render trang, và gửi mỗi
  lượt tải lại trang dưới dạng một `QUERY` kèm body đó: tải lại một
  phần, một prop trì hoãn, một lượt hỏi định kỳ, cuộn vô hạn và một live
  prop đều vậy.
- Một lần tải lại trang của trình duyệt, một liên kết từ nơi khác, và
  các lượt tải lại của một trang do form multipart render, trang mà
  client không giữ body, đều xin trang bằng GET, không có body. Đường
  dẫn cũng nhận GET, qua một route riêng, mà `posts.archive` ở trên trả
  lời, bằng cùng handler, với mọi bài viết.
- Một chuyển hướng sau một `QUERY` là mã 303, thứ mà client tiếp nối
  bằng một GET, trong khi trình duyệt sẽ gửi lại dưới dạng một `QUERY`:
  middleware của Inertia biến một mã 302 thành 303, và `c.Redirect`
  cũng viết ra mã 303.
- Mã 409 cho một bản build khác chỉ được gửi cho một GET, như giao thức
  quy định: GET đi sau chuyển hướng của một `QUERY` sẽ nhận nó.

## Props dùng chung

Starter auth (`tug new -auth`) dùng chung những props sau với mọi trang:

```go
// Auth là prop auth mà mọi trang dùng chung: người dùng đang đăng nhập,
// hoặc null với một khách.
type Auth struct {
	User *User `json:"user"`
}

pages.Share("appName", appName)
pages.Share("auth", Auth{})  // giá trị của một khách, và là cách tug gen biết kiểu
pages.ShareFunc(a.shareAuth) // inertia.Props{"auth": Auth{User: u}} cho mỗi request
```

`Share` trao cho mọi trang một giá trị. `ShareFunc` trao cho mọi trang,
kể cả các trang lỗi, những props được tính cho từng request, chẳng hạn
người dùng đang đăng nhập; một prop tốn kém thì có thể là `Lazy`, để một
lượt tải lại một phần không xin nó sẽ bỏ qua phần việc đó. Cả hai đều
dành cho lúc thiết lập, trước khi ứng dụng phục vụ. tug gen sinh
TypeScript của những props dùng chung qua `Share` vào `SharedProps`, một
phần của `PageProps` của mọi trang. Một prop được tính cho từng request
thì không có kiểu nào mà tug gen thấy được, nên starter dùng chung một
giá trị đầu tiên cùng kiểu: `auth.user` là một `User | null` trên mọi
trang ([typescript.md](../typescript.md) nói thêm).

Middleware dùng chung props với các trang của một request qua context:

```go
// withTeam dùng chung team với mọi trang bên dưới nó.
func withTeam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithProps(r.Context(), inertia.Props{"team": store.Team(r)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

Props của riêng một trang thắng các props dùng chung cùng tên. Trong số
các props dùng chung, nguồn nào đến sau thì biết nhiều hơn về request:
`WithProps` thắng `ShareFunc`, thứ thắng `Share`, và một lời gọi sau của
mỗi cách thắng một lời gọi trước. Middleware của chính App chạy bên
ngoài middleware của session, nên middleware cần session thì đặt trên
một nhóm hoặc một route ([routing.md](routing.md)).

## Phần head của một trang

`<Head>` của một trang trao cho trang tiêu đề của nó trong trình duyệt,
sau khi các script của trang đã chạy. Bộ thu thập dữ liệu của một công
cụ tìm kiếm, và ứng dụng tạo bản xem trước của một liên kết, như của
Slack hay iMessage, đọc HTML và không chạy script nào: chúng sẽ thấy
tiêu đề của template gốc trên mọi trang. Một handler trao cho trang của
nó các phần tử của `<head>` từ Go:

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

`inertia.Title` là tiêu đề của trang; `inertia.Meta` là một thẻ meta
theo name của nó, như phần description; `inertia.Property` là một thẻ
meta theo property của nó, như của Open Graph, thứ dùng để tạo bản xem
trước của một liên kết; còn `inertia.Link` là một liên kết theo rel của
nó, như liên kết canonical. Chúng được gửi đi dưới dạng prop `head` của
trang, thứ mà client của Inertia giữ trong head của tài liệu khi tùy
chọn `serverHead` của nó được bật, như `resources/js/inertia.tsx` của
các starter vẫn làm:

```ts
createInertiaApp({
  title: (title) => (title ? `${title} · blog` : 'blog'),
  serverHead: true,
  // ...
})
```

và trong HTML của lượt truy cập đầu, qua `{{ .InertiaHead }}`, trước
tiêu đề của chính template gốc:

```html
<title>Hello, tug · blog</title>
<meta data-inertia="description" name="description" content="Pages rendered by React, with props from Go handlers.">
```

trong đó tiêu đề là tiêu đề của `inertia.Config.Title`, thứ nói nó như
callback của client nói:

```go
// pageTitle nói tiêu đề của một trang như resources/js/inertia.tsx nói
// nó trong trình duyệt.
func pageTitle(title string) string {
	if title == "" {
		return "blog"
	}
	return title + " · blog"
}
```

- **Được escape:** client đặt các chuỗi của prop `head` vào trang dưới
  dạng HTML, nên tug tự viết từng phần tử, từ các phần của nó, mỗi phần
  được escape như `html/template` escape văn bản, và không nhận HTML nào
  từ ứng dụng: lời của một bài viết không thể trở thành một script. Tiêu
  đề, các thẻ meta và các liên kết là những gì công cụ tìm kiếm và bản
  xem trước đọc; một script, như dữ liệu có cấu trúc của JSON-LD, không
  nằm trong số đó.
- **Có khóa:** mỗi phần tử mang `data-inertia`, khóa của nó: `title`,
  name hay property của thẻ meta, hoặc rel của liên kết. Client dựa vào
  khóa đó để khớp các phần tử từ trang này sang trang khác, và một phần
  tử `<Head>` của riêng trang có `head-key` đó sẽ thắng phần tử của máy
  chủ. Một phần tử thay thế phần tử cùng khóa đứng trước nó, nên
  middleware trao cho mọi trang các phần tử của riêng trang web bằng
  `inertia.WithHead`, và các phần tử của một handler thay thế chúng;
  `Key` cho một phần tử một khóa riêng, như một `og:image` thứ hai cần.
  Tiêu đề của lượt truy cập đầu thì không có khóa: adapter của React và
  của Vue thay một tiêu đề không khóa bằng tiêu đề của chúng, vẫn tiêu
  đề đó, còn Svelte đặt tiêu đề của tài liệu vào `<title>` đầu tiên
  trong head, thứ mà một tiêu đề có khóa sẽ mang đi cùng nó.
- **Tiêu đề đúng như client nói nó:** client nói một tiêu đề qua callback
  `title` của nó, như cách nó nói một `<Head title>`. HTML của lượt truy
  cập đầu, nơi chưa script nào chạy, nói tiêu đề qua
  `inertia.Config.Title`, thứ mà `pageTitle` của các starter nói theo
  đúng cách đó, `Hello, tug · blog`; giữ cho hai bên nói giống nhau là
  việc của ứng dụng.
- **Tiêu đề của Svelte từ `Head.svelte`:** Svelte tự đặt tiêu đề của tài
  liệu, vào `<title>` đầu tiên trong đó, và adapter của nó sẽ mang một
  tiêu đề từ máy chủ đi, mang theo cả tiêu đề của tài liệu, khi một lượt
  truy cập rời khỏi trang. Vì vậy `serverHead` của các starter Svelte là
  một hàm bỏ tiêu đề ra, và một trang, kể cả trang chủ, lấy tiêu đề của
  nó từ `Head.svelte`, như `pageTitle` nói nó trong HTML của lượt truy
  cập đầu.
- **Của riêng trang:** `head` không phải là một prop dùng chung, thứ mà
  một lượt truy cập tức thì mang theo sang trang tiếp theo. Một prop của
  riêng trang tên `head` sẽ thắng, và HTML của trang không có phần head
  nào của tug. Một lượt tải lại một phần bỏ nó ra, trừ khi nó xin phần
  head, vì client giữ phần head qua một lượt tải lại trang, và đồng bộ
  lại khi một lượt truy cập sang một URL khác, rồi quay về. Một trang
  lỗi có phần head mà middleware đã trao cho nó, không phải phần head mà
  handler của nó đã trao cho trang nó định render.
- **Với SSR:** một trang được render trên máy chủ đã có phần head trong
  head của chính nó, do mã của client đặt vào đó, nên tug không viết gì;
  còn một trang mà SSR không render thì nhận phần head của tug
  ([ssr.md](../ssr.md)).

```go
// siteHead trao thẻ của trang web cho mọi trang, thứ mà trang tự thay thế.
func siteHead(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithHead(r.Context(), inertia.Property("og:image", "https://example.com/card.png"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

## Chuyển hướng và lượt truy cập

`c.Redirect(to)` trả lời bằng mã 302 sau một GET hoặc HEAD, và mã 303
sau mọi request khác: mã 303 khiến trình duyệt và Inertia tiếp nối một
PUT, PATCH hay DELETE bằng một GET, trong khi mã 302 có thể lặp lại
method cũ. Với client của Inertia, middleware cũng biến một mã 302 sau
một PUT, PATCH hay DELETE thành 303, cho những handler tự viết chuyển
hướng của mình. Dữ liệu flash đi theo ([forms.md](../forms.md)).

XHR của client đi theo một chuyển hướng, và chờ một trang Inertia ở
cuối. Để đưa trình duyệt sang một trang web khác, hoặc sang một trang
của ứng dụng mà không phải trang Inertia, `c.Location(url)` khiến trình
duyệt tải trọn URL đó: client của Inertia nhận mã 409 với URL trong
`X-Inertia-Location`, còn mọi request khác nhận một chuyển hướng. Dữ
liệu flash cũng đi theo nó, cho trang tiếp theo của ứng dụng mà trình
duyệt được hiện: trang nó tải, hoặc trang nó quay về từ một trang web
khác. `inertia.Location(w, r, url)` làm điều tương tự cho mọi handler
net/http, nhưng không có dữ liệu flash, vì nó không biết session nào.

Một lượt truy cập từ client của Inertia cần một trang, một chuyển hướng
hoặc một `Location` làm phản hồi. Một handler trả về nil mà chưa viết gì
sẽ trả lời mã 200 không có body, như net/http vẫn làm, và client chỉ có
thể hiện nó trong một hộp thoại rỗng, như nó hiện mọi phản hồi không
phải của Inertia: `return c.RedirectBack()` quay về trang mà lượt truy
cập được gửi từ đó, với props mới.

### Một bản build mới

Sau một lần triển khai, một trình duyệt đang mở trang vẫn chạy frontend
cũ, và gửi phiên bản của nó kèm mỗi lượt truy cập, trong
`X-Inertia-Version`. Một GET từ một bản build khác với `Version` của
ứng dụng sẽ nhận mã 409 trước khi handler chạy, với URL của chính nó
trong `X-Inertia-Location`, và client tải trọn URL đó, mang theo cả bản
build mới. Một form gửi từ bản build cũ thì vẫn qua được; GET đi sau nó
mới tải lại, và dữ liệu flash chờ GET đó. URL ở đây là một đường dẫn,
trong khi ví dụ của giao thức dùng một URL đầy đủ: khi đứng sau một
proxy kết thúc TLS, một URL đầy đủ sẽ phải đoán scheme.

### Fragment

Một chuyển hướng đến một URL có `#fragment` đến client của Inertia dưới
dạng mã 409, với URL trong `X-Inertia-Redirect`, và client tự thực hiện
lượt truy cập: XHR của nó sẽ đi theo chuyển hướng và làm mất fragment.
Chuyển hướng của một lượt tải trước thì được để nguyên.
`c.PreserveFragment()` trước một chuyển hướng làm điều ngược lại: trang
sau chuyển hướng bảo client giữ lại fragment mà lượt truy cập đã có, để
một bình luận gửi từ `/posts/1#comments` quay về đúng phần bình luận.
Như dữ liệu flash, điều đó cần `Config.Session`.

## Tải xuống và sự kiện

Một lượt tải xuống là một liên kết thường, `<a href>`, không phải
`<Link>` của Inertia, thứ mà lượt truy cập của nó xin một trang, và hiện
mọi thứ khác trong một hộp thoại. Trình duyệt lưu tệp, theo những gì
`Content-Disposition` nói, và vẫn ở lại trang:

```tsx
<a href={route('posts.export')}>Download as CSV</a>
```

Một trang theo dõi công việc trên máy chủ, như tiến độ của một lần nhập
dữ liệu, bằng một `EventSource` trên một route của `c.Events`
([Định tuyến](routing.md#sự-kiện)), và tải lại những props mà công việc
đó đã thay đổi bằng `router.reload` của Inertia:

```tsx
useEffect(() => {
  const events = new EventSource(route('imports.progress', { id }))
  events.addEventListener('progress', (e) => setDone(JSON.parse(e.data).done))
  events.addEventListener('done', () => {
    events.close() // nếu không, nó kết nối lại, như khi một stream kết thúc
    router.reload({ only: ['posts'] })
  })
  return () => events.close()
}, [id])
```

Một thay đổi xảy ra ở nơi khác, do người khác, trên một instance khác,
đến được trang qua gói `broadcast`
([Phát sự kiện](../broadcasting.md)), thứ mà một route của `c.Events`
gửi tiếp đi, và một live prop theo dõi: client tải lại prop đó khi sự
kiện của thay đổi đến ([Live props](#live-props)).

Trang lưu trữ của `examples/inertia` có các bài viết của nó dưới dạng
CSV, được tạo từng hàng một bằng `c.StreamDownload`, và trang bài viết
của nó là live, khi một bài được tạo, sửa hoặc xóa, kể cả trong một
trình duyệt khác.

## Trang lỗi

Khi `Config.ErrorPage` được đặt, như starter đặt nó thành `"Error"`,
ErrorHandler mặc định hiện các lỗi dưới dạng trang đó, với mã trạng thái
của riêng chúng:
`tug.NewHTTPError(http.StatusNotFound, "post not found")` từ một
handler, lỗi 404 hay 405 của một request không route nào nhận, hoặc một
lỗi 500. Trang nhận các props dùng chung, cùng `tug.ErrorPageProps`, gồm
`status` và `message`, thứ mà tug gen sinh TypeScript cho:
`resources/js/pages/Error.tsx` của starter nhận `PageProps<'Error'>`.

Trình duyệt và client của Inertia nhận trang; một client API, với header
`Accept` ưu tiên JSON trước, nhận `{"message":"post not found"}`. Một
lỗi không phải `*tug.HTTPError` là một lỗi 500 với thông báo "Internal
Server Error", kèm chi tiết trong log, và khi bật `Config.Debug`
(`APP_DEBUG=true`), một lỗi 500 hiện chi tiết của nó thay vào đó, trên
một trang riêng, thứ mà client của Inertia hiện trong modal của nó
([Khi gỡ lỗi](routing.md#khi-gỡ-lỗi)). Không có trang lỗi, các lỗi là
văn bản thuần, thứ mà client của Inertia hiện trong một hộp thoại.

Trang được render bằng `pages.RenderStatus(w, r, code, component,
props)`, tức `Render` với một mã trạng thái khác: client hiện một phản
hồi Inertia dù mã trạng thái của nó là gì. Một `Config.ErrorHandler` của
riêng bạn cũng dùng được hàm này. Khi gọi từ một handler, với
`c.Response()` và `c.Request()`, nó render mà không có dữ liệu flash và
lỗi kiểm tra hợp lệ mà `c.Inertia` trao cho một trang, nên để có một mã
trạng thái lỗi, hãy trả về một `*tug.HTTPError`.

## Mã hóa lịch sử

Client giữ từng trang nó hiện ra, cùng toàn bộ props, trong lịch sử của
trình duyệt. Với `EncryptHistory: true` trong `inertia.Config`, nó mã
hóa các trang đó, để chúng không đọc lại được sau khi session kết thúc.
Nó làm vậy bằng `window.crypto.subtle`, thứ mà trình duyệt chỉ có trên
HTTPS và localhost; ở những nơi khác, client cảnh báo trong console và
giữ các trang không mã hóa. `inertia.WithEncryptHistory(ctx, on)` bật
hoặc tắt việc này cho một request, bất kể Config nói gì: dành cho một
nhóm trang, trong middleware như `withTeam` ở trên.

`c.ClearHistory()` khiến trang được hiện ra tiếp theo bảo client xóa
phần lịch sử nó đã mã hóa, như việc đăng xuất nên làm. Client thay khóa
của nó, nên các trang nó đã mã hóa không đọc được nữa, và khi quay lại
một trang trong số đó thì trang được lấy lại. Như dữ liệu flash, nó đến
được trang sau một lần chuyển hướng. `encryptHistory` và `clearHistory`
chỉ có trong đối tượng trang khi chúng là true.

## Vite

`vite.New` nhận một `vite.Config`. `Build` là đầu ra build của Vite, có
`.vite/manifest.json`: trong starter, đó là `public/build` lấy từ thư
mục `public/` mà `main.go` nhúng vào, nên binary do `tug build` tạo ra
có frontend ở trong ([deployment.md](../deployment.md)). `Base` là đường
dẫn URL mà bản build được phục vụ dưới đó, là `/build/` khi không được
đặt, và phải trùng với `base` mà `vite.config.ts` truyền cho
`vite build`. `HotFile` là tệp mà máy chủ phát triển ghi địa chỉ của nó
vào trong lúc chạy.

`vite` nhận nonce của trang trước, rồi đến các entry, đúng những tên mà
`vite.config.ts` đặt cho các input của nó; `viteReactRefresh` chỉ nhận
nonce. Một template viết từ trước khi có nonce, với đối số đầu tiên là
một entry, là một lỗi bảo hãy truyền `.Nonce` trước.

Trong khi tệp hot còn đó, `vite` tải từng entry từ máy chủ phát triển,
sau client của máy chủ đó, thứ lo việc hot reload, và `viteReactRefresh`
thêm phần mở đầu mà `@vitejs/plugin-react` cần, thứ mà plugin của Vue và
của Svelte không cần, nên template gốc của các ứng dụng đó bỏ nó ra. Một
plugin trong `vite.config.ts` của starter ghi `public/hot` khi máy chủ
phát triển khởi động và xóa tệp đó khi nó dừng; `tug dev` chạy cả hai
([cli.md](../cli.md)). Tệp được đọc ở mỗi lần render, nên các trang
chuyển qua chuyển lại mà không cần khởi động lại. Một `public/hot` còn
sót lại do một Vite không kết thúc gọn gàng sẽ trỏ các trang đến một máy
chủ phát triển không còn ở đó: hãy xóa nó.

Nếu không, các thẻ đến từ manifest của bản build: script của từng entry,
CSS của entry đó và của các chunk mà nó import, cùng một `modulepreload`
cho mỗi chunk trong số đó, với các script và các preload mang nonce. Một
entry mà manifest không có là một lỗi nêu tên entry đó, và việc không có
bản build nào cũng vậy, khi đó lượt truy cập đầu là một lỗi 500.
`assets.Version()` là một hash của manifest, là `""` khi chưa có bản
build: đó chính là thứ `inertia.Config.Version` cần, vì mỗi bản build có
manifest riêng của nó.

`ServeHTTP` phục vụ bản build dưới `Base`, và starter gắn nó vào route
bằng `app.Get("/build/{path...}", tug.WrapHandler(assets))`. Các tệp mà
Vite ghi vào `assets/` được đặt tên theo một hash của nội dung, nên
chúng được cache một năm, với
`Cache-Control: public, max-age=31536000, immutable`; còn manifest, cùng
mọi tên bắt đầu bằng dấu chấm, thì không được phục vụ.

Một tệp thuộc loại nén được thì đi dưới dạng gzip, với `Content-Encoding:
gzip`, đến một trình duyệt mà `Accept-Encoding` của nó nhận dạng đó, và
đi nguyên như nó là đến một trình duyệt không nhận, cả hai đều kèm
`Vary: Accept-Encoding`, vì ứng dụng là một binary duy nhất, không có
web server nào đứng trước để nén những gì nó gửi. Mỗi tệp được nén ở lần
đầu tiên nó được xin, rồi được giữ lại: bản build của starter auth, 640
KB script và style, đi dưới dạng 205 KB, nén trong 24 ms một lần cho mỗi
lần khởi động. JavaScript, CSS, SVG, JSON, HTML, văn bản thuần, source
map, WebAssembly, cùng font TTF và OTF thì nén được; một ảnh, một font
WOFF, âm thanh và video đã được nén bởi chính định dạng của chúng nên đi
nguyên như chúng là, cũng như một tệp mà gzip không làm nhỏ hơn được.
Một range là range của các byte được gửi đi.

Các bản nén của chính một tệp nằm cạnh nó trong bản build, `name.br` và
`name.gz`, như một plugin nén của Vite trong ứng dụng ghi ra, được ưu
tiên trước, brotli trước gzip. Brotli làm bản build của starter còn 178
KB, nhưng thư viện chuẩn của Go không có bộ nén brotli, nên đó là việc
ứng dụng phải tự thêm. Các trang và JSON không được nén: xem
[deployment.md](../deployment.md#compression).

## DevTools

[DevTools của Inertia](https://inertiajs.com/docs/v3/advanced/devtools)
là một tiện ích mở rộng của trình duyệt, cho Chrome và Firefox, với một
panel trong công cụ phát triển của trình duyệt liệt kê từng request của
trang: client đã làm gì, và bên cạnh đó là những gì ứng dụng nói về phản
hồi, từ một bản ghi mà tug lưu cho mỗi request. Một bản ghi có route,
theo đường dẫn và tên của nó, hàm của ứng dụng đã trả lời, cùng nơi hàm
đó được định nghĩa; nơi trang được render, và tệp của component, thứ mà
tug tìm trong `resources/js/pages`, nơi các starter đặt các trang của
chúng, cho những liên kết của panel mở trình soạn thảo; từng prop, theo
đường dẫn của nó, kèm giá trị của nó đúng như client đã nhận, kiểu của
nó, chẳng hạn `defer` hay `merge`, và nó có được dùng chung hay không,
cùng ở đâu; và các header cùng body của request và của phản hồi, mã
trạng thái, và ứng dụng đã mất bao lâu. Mỗi request được đặt tên theo
loại của nó, để panel lọc chúng: một lượt truy cập đầu, một lượt truy
cập, một lượt tải lại một phần, một lượt lấy prop trì hoãn, một lượt hỏi
định kỳ, một lượt tải trước, một lượt kiểm tra Precognition, hoặc HTTP
thường, như của một `EventSource`.

`Config.DevTools` bật nó, và `tug.ConfigFromEnv` đọc nó từ `TUG_DEV`,
biến mà `tug dev` đặt ([cli.md](../cli.md)), nên một ứng dụng do `tug
new` tạo ra có nó khi chạy bằng `tug dev`, và không bao giờ có trong
binary mà `tug build` tạo ra, vì các bản ghi lưu lại những gì các request
đã gửi. Khi tắt, không phần nào của nó chạy hay trả lời.

Các bản ghi là các tệp trong `.tug/devtools`, mỗi bản ghi một tệp, nên
chúng sống lâu hơn những lần `tug dev` build lại ứng dụng: 100 bản ghi
mới nhất của từng tab của trình duyệt, và không bản nào cũ hơn một ngày.
Panel đọc chúng tại `/_inertia/devtools/entries`, mới nhất trước, và đọc
từng bản tại `/_inertia/devtools/entries/{id}`, những đường dẫn mà App
trả lời trước middleware của chính nó, nên chúng không có trong log của
ứng dụng, và không dùng hết dữ liệu flash mà session giữ cho trang tiếp
theo. Một phản hồi nêu tên bản ghi của nó trong `X-Inertia-Devtools-Id`,
còn trang của một lượt truy cập đầu nêu trong một `<script
data-inertia-devtools-id type="application/json">`, thứ là dữ liệu,
không bao giờ được chạy, nên một Content-Security-Policy để nó yên.

Các thông tin mật được lưu dưới dạng `[REDACTED]`: giá trị của các khóa
`password`, `password_confirmation`, `current_password`, `token`,
`access_token`, `refresh_token`, `secret`, `client_secret`, `api_key` và
`recovery_codes`, ở mọi độ sâu của props và của các body, cùng trong
query của URL, viết hoa thường thế nào cũng vậy, có hay không có dấu
gạch dưới cũng vậy, như `accessToken` và `client-secret`; và các header
`Cookie`, `Set-Cookie`, `Authorization`, `Proxy-Authorization`,
`X-XSRF-Token` và `X-CSRF-Token`. Một body được lưu khi nó là văn bản,
tối đa 256.000 byte: JSON và một form được lưu theo các giá trị của
chúng, một trang được lưu dưới dạng đối tượng trang của nó, và một form
multipart được lưu theo các trường của nó, mỗi tệp chỉ gồm tên, kích
thước và loại, không bao giờ gồm các byte của nó. Phần còn lại không
được lưu, kèm lý do: một stream, như `c.Events` gửi, một body không phải
văn bản hoặc lớn hơn mức đó, và body của một thao tác ghi không đến từ
client của Inertia, chẳng hạn của một form HTML hay của một `fetch`.

Hàm đã trả lời là handler, khi chính nó render trang hoặc chuyển hướng,
hoặc là một lớp bọc của route đã trả lời thay cho handler, như
`usersOnly` của starter auth chuyển hướng một khách đến trang đăng nhập,
theo tên mà Go đặt cho nó, với một lớp bọc thì là tên của closure,
`usersOnly.func1`. Khi tug trả lời thay cho handler, như nó vẫn làm với
những lỗi mà handler trả về, đó là hàm đã gọi `Bind`, `BindValid` hay
`Validate`; còn khi handler không đọc gì cả, đó là handler của route,
kèm dòng mã đã thêm route đó. Middleware, của ứng dụng hay của tug, chỉ
nằm trên đường đi, và không bao giờ là hàm đã trả lời.

Việc ghi lại không bao giờ làm một phản hồi thất bại: một bản ghi không
lưu được thì bị bỏ, và log cho biết vì sao, ở mức Debug.

Một agent lập trình đọc các bản ghi dưới dạng tệp, như `AGENTS.md` của
các starter chỉ dẫn, để biết một trang đã được gửi những gì trong lúc
`tug dev` phục vụ ứng dụng: mỗi bản ghi là JSON, được đặt tên theo ID
của nó, thứ sắp xếp theo thời điểm request đến, nên bản mới nhất nằm
cuối, với `url`, `status` của request và `component` của trang trong
`__meta`, các props đúng như client đã nhận trong `propValues`, và hàm
đã trả lời trong `route`, dù request đến từ một trình duyệt hay từ
`curl`.

## Gói inertia khi không có tug

Gói `inertia` không import gì của tug, `vite` cũng vậy, nên chúng dùng
được với mọi router trên net/http. `Render` render một trang, còn
`Middleware` bao quanh những handler làm việc đó:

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

Những gì tug thêm vào là phần kết nối: `c.Inertia` trao cho mỗi lần
render các lỗi kiểm tra hợp lệ và dữ liệu flash của session, qua
`inertia.WithErrors` và `inertia.WithFlash`, cùng những gì
`ClearHistory` và `PreserveFragment` đã yêu cầu, qua
`inertia.WithClearHistory` và `inertia.WithPreserveFragment`; và
ErrorHandler hiện các lỗi dưới dạng một trang. Không có tug, ứng dụng tự
gọi những hàm đó. `inertia.IsInertia(r)` cho biết một request có phải là
lượt truy cập từ client của Inertia hay không. DevTools của Inertia chỉ
có ở tug, vì App của tug mới là nơi lưu các bản ghi.
