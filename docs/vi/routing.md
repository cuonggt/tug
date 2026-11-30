<!-- translated from docs/routing.md at aeb025b11239 -->

# Định tuyến

Một ứng dụng là một `tug.App`: cấu hình, các route, và middleware bao
quanh chúng. Định tuyến dùng `ServeMux` của net/http, middleware có đúng
dạng của net/http, và một handler nhận một `*tug.Ctx` rồi trả về một lỗi:

```go
func main() {
	app := tug.New() // ADDR hoặc PORT, APP_DEBUG và APP_URL, từ biến môi trường
	app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

	app.Get("/posts/{id}", showPost).Name("posts.show")

	if err := app.Run(); err != nil { // cho đến khi nhận SIGINT hoặc SIGTERM
		log.Fatal(err)
	}
}
```

Một ứng dụng do `tug new` tạo ra cũng có dạng như vậy, kèm thêm các
trang: xem [getting-started.md](getting-started.md) và
[pages.md](../pages.md). [`examples/api`](../../examples/api/main.go) là
một JSON API hoàn chỉnh.

## Ứng dụng

`tug.New()` trả về một `App`, với `Config` được `tug.ConfigFromEnv` đọc
từ biến môi trường. Một `Config` được truyền vào sẽ được dùng nguyên như
vậy, nên hãy bắt đầu từ `ConfigFromEnv` để giữ những gì biến môi trường
quy định:

```go
cfg := tug.ConfigFromEnv()
cfg.ShutdownTimeout = 30 * time.Second
app := tug.New(cfg)
```

Mỗi trường đều có giá trị mặc định, nên một `Config` rỗng vẫn dùng được:

| Trường            | Mặc định              | Ý nghĩa |
|-------------------|-----------------------|---------|
| `Addr`            | `":8080"`, hoặc với `TLS` là `":443"` | Nơi `Run` lắng nghe, trừ khi systemd trao cho nó các socket của một unit `.socket`. Xem [Khởi động lại](../deployment.md#restarts). |
| `TLS`             | không có: HTTP thường | Khiến `Run` tự phục vụ HTTPS, với chứng chỉ từ tệp hoặc từ Let's Encrypt, cùng HTTP thường bên cạnh, thứ chuyển mỗi request sang HTTPS. Xem [HTTPS do chính ứng dụng phục vụ](../deployment.md#https-on-its-own). |
| `Debug`           | `false`               | Hiện một lỗi máy chủ kèm chi tiết của nó: một trang về lỗi, stack của một panic cùng mã nguồn của ứng dụng xung quanh, route đã trả lời và request. Nó dành cho lúc phát triển: khi ứng dụng đã triển khai, những chi tiết đó chỉ nên nằm trong log. Xem [Khi gỡ lỗi](#khi-gỡ-lỗi). |
| `Editor`          | không có              | Trình soạn thảo mà trang của `Debug` dùng để mở tệp của một frame: `vscode`, `cursor`, `zed`, `goland` hoặc `sublime`, hoặc một liên kết có `{file}` và `{line}` trong đó. |
| `ErrorHandler`    | `DefaultErrorHandler` | Trả lời các lỗi mà handler trả về, cùng các lỗi 404 và 405 của những request không route nào nhận. Xem [Lỗi](#lỗi). |
| `BodyLimit`       | 32 MiB                | Body lớn nhất của request mà `Bind` đọc; một body lớn hơn là lỗi 413. |
| `ShutdownTimeout` | 10 giây               | Thời gian `Run` chờ các request đang xử lý sau SIGINT hoặc SIGTERM. |
| `Inertia`         | không có              | Render các trang của ứng dụng. Xem [pages.md](../pages.md). |
| `ErrorPage`       | không có              | Trang Inertia dùng để hiện lỗi. Xem [pages.md](../pages.md). |
| `Session`         | không có              | Giữ session của từng người truy cập, thứ mang dữ liệu flash và lỗi kiểm tra hợp lệ sang trang tiếp theo. Xem [forms.md](../forms.md). |
| `URL`             | không có              | Địa chỉ của chính ứng dụng, như `https://example.com`, phần mở đầu của những liên kết dùng bên ngoài ứng dụng. Xem [Liên kết tuyệt đối và liên kết có chữ ký](#liên-kết-tuyệt-đối-và-liên-kết-có-chữ-ký). |
| `Keys`            | không có              | Các khóa của ứng dụng, dùng để ký những liên kết mà `SignedURL` tạo ra. |
| `Lang`            | không có: tiếng Anh   | Các ngôn ngữ của ứng dụng, ngôn ngữ của những gì tug nói và của `c.T`. Xem [Đa ngôn ngữ](../languages.md). |
| `Locale`          | không có              | Ngôn ngữ mà ứng dụng đã chọn cho một request, như ngôn ngữ của một người dùng, được ưu tiên trước `Accept-Language` của trình duyệt. Xem [Đa ngôn ngữ](../languages.md#the-requests-language). |
| `DevTools`        | `false`               | Giữ một bản ghi của mỗi request cho DevTools của Inertia, một panel của trình duyệt. Nó dành cho lúc phát triển, khi `tug dev` chạy ứng dụng. Xem [pages.md](../pages.md#devtools). |

`ConfigFromEnv` đọc `ADDR`, địa chỉ để lắng nghe, chẳng hạn
`127.0.0.1:8080`; nếu không có thì đọc `PORT`, do các nền tảng như Cloud
Run và Fly.io đặt, nên `PORT=3000` nghĩa là `:3000`; `APP_DEBUG`, với
`true` hoặc `1` để bật `Debug`; `APP_URL`, địa chỉ của ứng dụng;
`TLS_CERT` và `TLS_KEY`, các tệp của một chứng chỉ, cùng `HTTP_ADDR`, cho
`TLS`; `APP_EDITOR`, cho `Editor`; và `TUG_DEV`, do `tug dev` đặt, để bật
`DevTools`. Địa chỉ mặc định, `:8080`, lắng nghe trên mọi giao diện mạng.
`tug.New` panic khi `URL` không gồm một scheme và một host, vì một
`APP_URL` gõ sai nên làm ứng dụng dừng ngay khi khởi động.
[deployment.md](../deployment.md) nói thêm về biến môi trường của một ứng
dụng đã triển khai.

### `Run` và `Serve`

`app.Run()` lắng nghe trên `Addr`, trả về lỗi khi không lắng nghe được,
và phục vụ cho đến khi tiến trình nhận SIGINT hoặc SIGTERM. Khi đó nó tắt
một cách an toàn: ngừng nhận kết nối và chờ tối đa `ShutdownTimeout` cho
các request đang xử lý. Khi chúng xong kịp lúc, nó trả về nil; nếu
không, nó đóng các kết nối của chúng và trả về một lỗi nói rõ điều đó.
`app.Serve(ctx, ln)` làm điều tương tự trên một listener của riêng bạn,
cho đến khi `ctx` kết thúc, rồi đóng listener đó. Máy chủ mà một trong
hai hàm này khởi động có `ReadHeaderTimeout` là 10 giây, để một client
gửi header từng byte một không thể giữ một kết nối lâu bao nhiêu tùy
thích.

Với `Config.TLS`, `Run` phục vụ HTTPS trên `Addr`, kèm HTTP/2, và HTTP
thường trên `TLS.HTTPAddr`, `:80`, thứ chuyển mỗi request sang HTTPS, rồi
tắt cả hai cùng lúc: [deployment.md](../deployment.md#https-on-its-own)
trình bày cách làm, với chứng chỉ từ Let's Encrypt qua gói `letsencrypt`.
`Serve` phục vụ listener được trao cho nó đúng như nó là: một listener
TLS phục vụ HTTPS, và cả HTTP/2 khi `tls.Config` của nó có `h2` trong
`NextProtos`, thứ mà `http.Server` chỉ tự thêm vào cho `ServeTLS`.

Những việc không phải request, chẳng hạn các worker của một hàng đợi tác
vụ, chạy cạnh máy chủ bằng `app.Go`:

```go
app.Go(q.Run) // của một hàng đợi tác vụ: func(ctx context.Context) error
```

`Run` và `Serve` khởi động nó khi bắt đầu phục vụ, với một context kết
thúc khi ứng dụng tắt, và chờ nó kết thúc trước khi chính chúng trả về.
Một lỗi nó trả về trước lúc đó sẽ làm ứng dụng tắt, và `Run` trả về lỗi
đó, vì một ứng dụng có các tác vụ đã dừng thì không nên tiếp tục như thể
chúng vẫn chạy. `ServeHTTP` không khởi động gì cả, `tug gen` cũng vậy, và
`Go` panic khi ứng dụng đã đang phục vụ.
[jobs.md](../jobs.md) trình bày hàng đợi tác vụ.

`Run` cũng là cách `tug gen` tìm hiểu ứng dụng: nó chạy ứng dụng với
`TUG_GEN` được đặt, và `Run` sinh mã TypeScript của ứng dụng thay vì
phục vụ. Vì vậy, hãy thêm mọi route trước khi gọi `Run`; bất cứ việc gì
`main` làm trước đó, nó cũng làm cho `tug gen`. Xem
[typescript.md](../typescript.md).

Một `App` là một `http.Handler`, nên một `http.Server` thiết lập bằng tay
cũng phục vụ được nó, khi đó không có phần xử lý tín hiệu và tắt máy chủ
của `Run`. Một test thì không cần máy chủ nào: nó gọi `app.ServeHTTP` với
một `httptest.NewRecorder()`, như các test của `examples/api` vẫn làm.

### Lệnh

```go
app.Command("users:admin", "make a user an admin: users:admin <email>", func(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("users:admin takes the user's email")
	}
	return users.MakeAdmin(ctx, args[0])
})
```

Binary của một ứng dụng làm được nhiều hơn việc phục vụ: sửa dữ liệu,
nhập dữ liệu, đưa một người dùng lên làm admin, và lệnh `jobs` của
starter auth, liệt kê các tác vụ đã thất bại.
`app.Command(name, summary, run)` thêm một lệnh, và `Run`, khi nhận tên
của lệnh làm đối số đầu tiên của binary, sẽ chạy lệnh đó thay vì phục
vụ, với các đối số sau tên lệnh và một context bị hủy khi nhận SIGINT
hoặc SIGTERM, rồi trả về lỗi của lệnh, để `main` dừng lại với lỗi đó:

```
$ ./blog users:admin ann@example.com
$ ./blog help
Without a command, ./blog serves. Its commands:

  ./blog users:admin  make a user an admin: users:admin <email>
  ./blog help         list these commands
```

Một lệnh chạy trong ứng dụng mà `main` đã tạo, với các route của nó, cho
những liên kết lệnh tạo ra, hàng đợi của nó, cho những tác vụ lệnh đẩy
vào, cùng cơ sở dữ liệu của nó, và cần những biến môi trường như máy
chủ. Cả máy chủ lẫn những gì `Go` chạy đều không khởi động: một tác vụ do
lệnh đẩy vào sẽ chạy trên các instance đang phục vụ. Đối số là của riêng
lệnh, để đọc bằng gói `flag` hoặc bằng tay; tug không parse đối số nào.
Một tên không phải lệnh là một lỗi, kèm lời nhắc hãy hỏi `help`.

Một ứng dụng đã triển khai là binary của nó, ở nơi không có tug, nên các
lệnh của nó chạy bằng chính binary đó: trong một container,
`docker exec <container> /server users:admin ann@example.com`. Khi phát
triển, `tug run users:admin ann@example.com` chạy một lệnh với `.env` của
ứng dụng, như `tug dev` chạy ứng dụng ([CLI](../cli.md#tug-run)), và
`help` của nó liệt kê các lệnh dưới dạng lệnh của `tug run`. Một ứng dụng
không có lệnh nào sẽ phục vụ dù đối số là gì, nhưng với
`Config.DevTools`, như khi chạy bằng `tug dev` và `tug run`, một đối số
luôn là của một lệnh, và một lệnh mà ứng dụng không có là một lỗi; còn
khi chạy bằng `tug gen`, `Run` sinh các kiểu, dù đối số là gì. Tên của
một lệnh là một từ gồm chữ cái, chữ số và `:-_`, và `Command` panic với
một tên đã được dùng, với `help`, và khi ứng dụng đã đang phục vụ.

## Route

```go
app.Get("/posts", index)
app.Post("/posts", store)
app.Get("/posts/{id}", show)
app.Put("/posts/{id}", update)
app.Delete("/posts/{id}", destroy)
```

`Get`, `Post`, `Put`, `Patch`, `Delete` và `Options` thêm một route cho
method tương ứng, còn `Any` thêm một route cho mọi method.
`Handle(method, path, h)` nhận method dưới dạng chuỗi, trong đó `""` là
mọi method. Một route `Get` cũng trả lời các request HEAD. `Query` thêm
một route của method `QUERY`, một request an toàn như GET nhưng có dữ
liệu nằm trong body, như khi client của Inertia gửi một tìm kiếm quá lớn
so với một query string, và trang của nó cũng nhận GET, qua một route
riêng ([Trang](../pages.md#a-page-a-query-renders)).

Đường dẫn là các pattern của `ServeMux`. `{id}` là một đoạn đường dẫn:
`/posts/{id}` nhận `/posts/42`, và `c.Param("id")` là `"42"`.
`{path...}`, ở cuối, là phần còn lại của đường dẫn: `/files/{path...}`
nhận `/files/docs/a.txt`, và `c.Param("path")` là `"docs/a.txt"`. Khi
hai route cùng nhận một request, route cụ thể hơn sẽ thắng:
`/posts/latest` thắng `/posts/{id}`.

Đường dẫn khớp chính xác. `/posts` là `/posts` và không gì bên dưới nó,
còn `/` chỉ là trang chủ. Nếu để nguyên, một pattern kết thúc bằng dấu
gạch chéo sẽ khiến `ServeMux` nhận mọi đường dẫn bên dưới nó, nên tug
thêm `{$}` vào pattern đó: `/tags/` thành `/tags/{$}`, tức là chỉ
`/tags/`. Để nhận mọi thứ bên dưới một đường dẫn, hãy kết thúc nó bằng
một wildcard `{name...}`. `app.Any("/{path...}", h)` nhận mọi request mà
không route nào khác nhận, còn `app.Get("/{path...}", h)` nhận mọi GET,
để các method khác nhận lỗi 405.

Một request không route nào nhận sẽ được trả lời theo một trong ba cách:

- Khi đường dẫn của nó kết thúc bằng dấu gạch chéo, và một route sẽ nhận
  request đó nếu bỏ dấu gạch chéo đi, request được chuyển hướng đến đó
  bằng mã 307, giữ nguyên cả query, vì `/posts/?page=2` nhiều khả năng là
  một liên kết đến `/posts?page=2`. Với một route có đường dẫn kết thúc
  bằng dấu gạch chéo, `ServeMux` làm ngược lại: `/tags` nhận mã 307 đến
  `/tags/`.
- Khi có các route nhận đường dẫn của nó với những method khác, đó là lỗi
  405, kèm một header `Allow` liệt kê các method đó, chẳng hạn
  `GET, HEAD, POST`.
- Nếu không, đó là lỗi 404.

Lỗi 405 và 404 được chuyển đến `ErrorHandler` dưới dạng `*tug.HTTPError`,
nên trông giống các lỗi khác của ứng dụng: JSON cho một client API, và
trang lỗi cho trình duyệt, khi ứng dụng có trang lỗi.

Những sai sót gây panic ngay tại lời gọi mắc phải chúng, để chúng làm ứng
dụng dừng ngay khi khởi động thay vì lộ ra về sau: một đường dẫn route
hay tiền tố nhóm không bắt đầu bằng `/`, một pattern mà `ServeMux` không
parse được, chẳng hạn `/posts/{id`, và một route xung đột với một route
đã thêm trước nó. Các route xung đột khi chúng nhận cùng những request,
như `/posts/{slug}` và `/posts/{id}`, hoặc khi cả hai cùng nhận một
request nào đó mà không route nào cụ thể hơn: `Any("/posts/latest", h)`
xung đột với `Get("/posts/{id}", h)`, vì một route có đường dẫn cụ thể
hơn còn route kia có method cụ thể hơn.

Request đầu tiên cố định các route và middleware, `Serve` cũng vậy khi
nó bắt đầu: thêm một route, một nhóm, middleware hay một tên route sau
thời điểm đó sẽ gây panic. Đó là lúc tug ghép middleware của từng route
lại, nên `Use` của một nhóm gọi sau các route của nhóm vẫn bọc được
chúng.

`tug routes` liệt kê các route của ứng dụng, theo đường dẫn: method, tên,
struct mà route nhận, dòng mã của ứng dụng đã thêm route, và handler của
nó đúng như dòng đó viết, `a.guestsOnly(a.login)`
([CLI](../cli.md#tug-routes)).

## Route có tên

```go
app.Get("/posts/{id}", show).Name("posts.show")
app.Get("/files/{path...}", file).Name("files")

path, err := app.URL("posts.show", 42)           // "/posts/42"
path, err = app.URL("files", "docs/read me.txt") // "/files/docs/read%20me.txt"
```

`Name` đặt tên cho một route, để đường dẫn của nó được tạo ra thay vì
phải viết tay. Một tên chỉ thuộc về một route: đặt cùng tên cho route thứ
hai sẽ gây panic.

`App.URL(name, params...)` điền các wildcard của route bằng `params`,
theo thứ tự, mỗi giá trị được viết bằng `fmt.Sprint` rồi escape; một
wildcard `{name...}` giữ nguyên các dấu gạch chéo trong giá trị của nó.
Nó trả về lỗi khi không route nào có tên đó, khi có quá ít hay quá nhiều
giá trị, và khi một wildcard `{name}` nhận giá trị rỗng. Trong một
handler, `c.URL` tạo đường dẫn theo cùng cách, như `examples/api` làm cho
header `Location`, và `c.RedirectRoute` chuyển hướng đến đường dẫn đó:
một handler cho form thường kết thúc bằng
`return c.RedirectRoute("posts.show", post.ID)`.

`tug gen` cũng sinh các route có tên sang TypeScript, với một hàm
`route()` tạo ra cùng những đường dẫn đó ở frontend:
`route('posts.show', { id: 42 })`. Xem [typescript.md](../typescript.md).

`Takes` cho biết handler của một route có tên bind gì, bằng một giá trị
của kiểu đó, để `tug gen` dựa vào đó sinh kiểu cho các form của route,
điều mà tự nó không thấy được khi handler nằm sau một lớp bọc:

```go
app.Post("/posts", createPost).Name("posts.store").Takes(PostInput{})
```

Một route cần có tên trước khi nhận đầu vào, và đầu vào phải là một
struct: nếu không, `Takes` sẽ panic. Khi một handler bind một struct có
các trường lấy từ body mà không phải struct route của nó nhận, `Bind`
thất bại với một lỗi 500, để `Takes` không thể âm thầm lệch khỏi handler
của nó. Xem [typescript.md](../typescript.md#forms).

### Liên kết tuyệt đối và liên kết có chữ ký

```go
cfg := tug.ConfigFromEnv() // APP_URL, địa chỉ của ứng dụng, như https://example.com
cfg.Keys = keys            // do session.KeysFromEnv đọc từ APP_KEY
app := tug.New(cfg)

app.Get("/invitations/{id}", tug.Signed(acceptInvitation)).Name("invitations.accept")

link, err := app.AbsoluteURL("posts.show", 42) // "https://example.com/posts/42"
link, err = app.SignedURL("invitations.accept", time.Now().Add(72*time.Hour), invite.ID)
// "https://example.com/invitations/7?expires=1790000000&signature=..."
```

Một đường dẫn là đủ cho một liên kết bên trong ứng dụng, và đó là thứ mà
các chuyển hướng và các trang dùng: scheme và host mà một proxy nhận
request không phải là điều ứng dụng biết được. Một liên kết dùng bên
ngoài ứng dụng, trong email, mã QR hay một dịch vụ khác, phải là liên
kết tuyệt đối: `AbsoluteURL(name, params...)` là đường dẫn của route có
tên, đặt sau `Config.URL`, địa chỉ của chính ứng dụng, mà `ConfigFromEnv`
đọc từ `APP_URL`. Nó không bao giờ được lấy từ `Host` của request, thứ
có thể là tên của bất kỳ trang web nào, nên một liên kết tạo từ đó có
thể đưa người đọc đến bất cứ đâu. Không có `Config.URL`, đó là một lỗi
bảo hãy đặt `APP_URL`. `tug dev` đặt nó thành địa chỉ mà nó hiển thị cho
ứng dụng, trừ khi `.env` chỉ định một địa chỉ khác.

`SignedURL(name, expires, params...)` là một liên kết tuyệt đối mà chỉ
ứng dụng mới có thể tạo ra, có hiệu lực cho đến khi hết hạn: query của
nó có `expires`, một thời điểm Unix, và `signature`, chữ ký trên đường
dẫn và thời hạn của liên kết, bằng một khóa được dẫn xuất từ khóa đầu
tiên trong `Config.Keys`, chỉ dành riêng cho liên kết có chữ ký.
`tug.Signed(h)` bọc một handler mà chỉ một liên kết như vậy mới đến
được: mọi request khác là một lỗi 403 cho `ErrorHandler`, "this link has
expired" với một liên kết do ứng dụng tạo nhưng đã quá hạn, và "this link
isn't valid" với những trường hợp còn lại, tức một liên kết bị thay đổi ở
bất cứ đâu trong đường dẫn, thời hạn hay chữ ký, hoặc có thêm bất cứ thứ
gì khác trong query, thứ mà `Bind` sẽ trao cho handler. Nó là một lớp
bọc, như `tug.Limit`, nên một lượt truy cập Inertia sẽ nhận trang lỗi.

Một liên kết được kiểm tra với từng khóa, nên một liên kết tạo bằng một
khóa đã chuyển sang `APP_PREVIOUS_KEYS` vẫn dùng được cho đến khi khóa
đó bị bỏ. Mọi liên kết đều hết hạn, và một liên kết phải dùng được trong
nhiều năm, như liên kết hủy đăng ký, thì được cho thời hạn nhiều năm. Nó
dùng được cho đến lúc đó, dù được mở bao nhiêu lần: những gì chỉ nên xảy
ra một lần, như một lời mời được chấp nhận, là việc của ứng dụng phải
ghi lại. `c.AbsoluteURL` và `c.SignedURL` tạo cùng những liên kết đó
trong một handler; một tác vụ, vốn không có request, tạo chúng bằng
`*tug.App`, như email của starter auth vẫn làm.

## Nhóm route và middleware

```go
app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

admin := app.Group("/admin", requireAdmin)
admin.Get("/", dashboard).Name("admin")        // /admin
admin.Get("/users", users).Name("admin.users") // /admin/users
admin.Post("/users/{id}/ban", ban, audit)      // requireAdmin, rồi đến audit

account := app.Group("", requireLogin) // không có tiền tố: chỉ có middleware
account.Get("/settings", settings)
```

`Group(prefix, mw...)` trả về một `*tug.Router` cho các route dưới tiền
tố đó, tiền tố này bắt đầu bằng `/`. Trang của chính nhóm, `/` của nó, là
chính tiền tố: `/admin`, không phải `/admin/`. Các nhóm lồng được vào
nhau, và tiền tố cùng middleware của chúng được cộng dồn.

Middleware có đúng dạng của net/http, `func(http.Handler) http.Handler`,
mà tug đặt tên là `tug.Middleware`, nên middleware viết cho net/http dùng
được nguyên như vậy. Đặt trên App, bằng `app.Use`, nó bọc mọi request,
kể cả những request không route nào nhận, nên nó thấy cả các chuyển
hướng, lỗi 405 và 404, rất hợp cho việc ghi log và recover panic. Đặt
trên một nhóm, làm đối số của `Group` hoặc qua `Use` của nhóm, nó bọc các
route của nhóm, kể cả những route đã thêm trước lời gọi `Use`, nhưng
không bọc một request dưới tiền tố mà không route nào nhận. Đặt trên một
route, làm các đối số cuối cùng của `Get`, `Post` và các hàm còn lại, nó
chỉ bọc riêng route đó.

Một request đi qua chúng từ ngoài vào trong, mỗi middleware theo thứ tự
được thêm vào:

1. Middleware của App.
2. Middleware của session, khi `Config.Session` được đặt.
3. Middleware của Inertia, khi `Config.Inertia` được đặt.
4. Middleware của các nhóm chứa route, nhóm ngoài cùng trước.
5. Middleware riêng của route, rồi đến handler.

Middleware của App nằm ngoài tất cả các lớp còn lại, nên nó thấy mọi
request, và mọi phản hồi ở đúng dạng cuối cùng khi được gửi đi: `Logger`
ghi log mã trạng thái mà client nhận được. Nó cũng chạy trước khi có
session: `session.From` không tìm thấy gì ở đó. Middleware của session
nằm ngoài middleware của Inertia để dữ liệu flash còn nguyên qua lần tải
lại mà middleware của Inertia yêu cầu khi trình duyệt đang có một bản
build cũ của frontend. Middleware của nhóm và của route chạy bên trong cả
hai, nên chúng đọc được session, như một bước kiểm tra xem ai đó đã đăng
nhập chưa, và các chuyển hướng của chúng được chỉnh lại cho client của
Inertia giống như của handler: một mã 302 sau một PUT trở thành 303. Vì
vậy, middleware cần session nên đặt trên một nhóm, kể cả một nhóm có
tiền tố rỗng, thay vì trên App.

`tug.WrapHandler` đặt một `http.Handler` lên một route, chẳng hạn một máy
chủ tệp. Nó tự trả lời: các lỗi 404 của nó là của riêng nó, không phải
của `ErrorHandler`.

```go
app.Get("/static/{path...}", tug.WrapHandler(http.StripPrefix("/static", http.FileServerFS(static))))
```

### Route đã trả lời request

```go
app.Use(func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		route := tug.RouteOf(r) // "GET /posts/{id}", sau khi handler đã chạy
		// ...
	})
})
```

`tug.RouteOf(r)` là route đã trả lời `r`, đúng như `String` của nó viết:
method và đường dẫn như lúc được thêm vào, `GET /posts/{id}`, hoặc
`ANY /files/{path...}` với một route nhận mọi method. Middleware của App,
nằm ngoài router, đọc nó sau khi handler đã chạy, làm nhãn cho metric của
một request, một nhãn có số giá trị bằng số route của ứng dụng, trong
khi đường dẫn của request có số giá trị bằng số bài viết của ứng dụng
([Metric](../deployment.md#metrics)); `Logger` ghi log nó. Một route trả
lời ngay khi được khớp, nên một chuyển hướng do middleware của nhóm nó
gửi, chẳng hạn đến trang đăng nhập, là của route đó. Một request không
route nào trả lời, một lỗi 404, một lỗi 405, hay một chuyển hướng đến
đường dẫn của nó khi bỏ dấu gạch chéo ở cuối, có giá trị `""`.

Một App có middleware riêng sẽ đặt sẵn một chỗ cho route trong context
của mỗi request khi request đến, và router điền vào chỗ đó, dù middleware
ở giữa có tạo ra bao nhiêu bản sao của request. Bên trong router,
`RouteOf(c.Request())` của một handler đọc chỗ đó, hoặc, trong một App
không có middleware, vốn không tạo chỗ nào, đọc pattern mà `ServeMux`
lưu trên request.

### Gói `middleware`

Gói `middleware` có tám middleware, mỗi cái là một
`func(http.Handler) http.Handler` thuần, dùng được với mọi router. Thứ
tự trong `app.Use` ở trên là thứ tự thông thường: `RequestID` đứng đầu,
để mọi dòng log đều mang ID, và `Logger` trước `Recover`, để một panic
được ghi log như lỗi 500 mà `Recover` tạo ra từ nó. Khi ứng dụng ở sau
một proxy, `TrustProxies` đứng trước tất cả. `Headers` và `CSP` đứng sau
`Recover`, còn `CORS`, cho một API mà các trang của trang web khác gọi
đến, đứng trước `CSRF`, như các starter vẫn sắp xếp:

```go
app.Use(
	middleware.TrustProxies(strings.Split(os.Getenv("TRUSTED_PROXIES"), ",")...),
	middleware.RequestID(), middleware.Logger(), middleware.Recover(),
	middleware.Headers(middleware.HeadersConfig{HSTS: strings.HasPrefix(cfg.URL, "https://")}),
	middleware.CSP(middleware.CSPConfig{ReportPath: "/csp-reports", DevServer: assets.DevServer, StyleNonce: true}),
	middleware.CSRF(),
)
```

- `TrustProxies(proxies...)` trao cho một request đi qua các proxy của
  ứng dụng, chẳng hạn một bộ cân bằng tải, địa chỉ của client đã gửi nó,
  trong `RemoteAddr`, nơi trước đó là địa chỉ của proxy. Xem
  [Địa chỉ của client](#địa-chỉ-của-client).
- `RequestID()` gán cho mỗi request một ID: `X-Request-ID` mà request
  mang theo, vì một proxy phía trước có thể đặt nó, khi ID đó ngắn và
  đơn giản (tối đa 64 chữ cái, chữ số và `-_.:+/=`), nếu không thì một ID
  ngẫu nhiên mới. ID được gửi lại trong `X-Request-ID` của phản hồi, và
  được đặt vào context của request, nơi `middleware.RequestIDFrom(ctx)`
  tìm thấy nó, và một tác vụ do request đẩy vào sẽ mang nó theo, qua một
  hàng đợi mang `middleware.CarryRequestID`
  ([Tác vụ nền](../jobs.md#what-a-job-carries)).
- `Logger()` ghi một dòng log cho mỗi request qua `slog.Default()`:
  method, đường dẫn, mã trạng thái, kích thước và thời gian xử lý, `route`
  của nó, khi có một route trả lời nó (`tug.RouteOf`, ở trên), và
  `request_id` của nó khi `RequestID` đã chạy trước. Một lỗi 5xx được ghi
  ở mức Error, 4xx ở mức Warn, và còn lại ở mức Info. Đường dẫn được ghi
  mà không kèm query string, vì nó có thể mang token.
- `Recover()` trả lời một panic bằng lỗi 500 và ghi log nó kèm stack. tug
  vốn đã recover các panic của handler và chuyển chúng cho `ErrorHandler`;
  `Recover` dành cho phần còn lại, chẳng hạn một panic trong middleware,
  vốn chạy bên ngoài handler. Một phản hồi đã bắt đầu thì được để nguyên.
- `CSRF(trustedOrigins...)` từ chối một request mà trình duyệt gửi từ một
  origin khác, bằng lỗi 403 dạng văn bản thuần, trừ khi đó là GET, HEAD
  hoặc OPTIONS, những request không bao giờ được thay đổi gì. Nó là
  `CrossOriginProtection` của net/http, đọc header `Sec-Fetch-Site` mà
  trình duyệt gửi, hoặc nếu không có thì so sánh `Origin` với `Host`, nên
  không có token nào phải đặt vào form. Một request không có cả hai
  header, chẳng hạn từ curl, được cho qua, và một request từ một origin
  tin cậy cũng vậy, chẳng hạn `"https://admin.example.com"`. `CSRF` panic
  với một origin tin cậy mà thực ra không phải origin, chẳng hạn
  `admin.example.com` thiếu scheme, để một thiết lập gõ sai làm ứng dụng
  dừng ngay khi khởi động. Một mục là đường dẫn, chẳng hạn `"/api/"`, là
  một pattern của `ServeMux` mà các request khớp với nó được cho qua không
  kiểm tra: những route nhận một token, không bao giờ nhận cookie của
  session, một token mà trang của trang web khác không mượn được, như các
  route API của starter auth. Xem [forms.md](../forms.md).
- `CORS(origins...)` cho phép các trang của những trang web được chỉ
  định, như `"https://app.example.com"`, hoặc `"*"` cho mọi trang web, gọi
  ứng dụng từ trình duyệt, như các trang của một trang web khác gọi một
  API. Một request từ một trong số đó nhận `Access-Control-Allow-Origin`,
  và preflight của trình duyệt, một `OPTIONS` hỏi trước, được trả lời bằng
  mã 204 cùng các method và header mà nó hỏi, trước mọi route, vì các
  route của một API không có `OPTIONS` riêng. Một request từ trang web
  khác được cho qua nguyên như khi đến, và trình duyệt không để trang của
  nó đọc phản hồi. Thông tin xác thực, tức các cookie của ứng dụng, không
  bao giờ được cho phép: một API mà trang của trang web khác gọi đến nhận
  token, thứ mà trang tự gửi đi. Trang đọc được `Retry-After`, cho mã 429
  của một giới hạn. Một origin để trống được bỏ qua, còn một giá trị không
  phải origin thì gây panic, như với `CSRF`.
- `Headers(cfg)` cho trình duyệt biết được làm gì với mỗi phản hồi:
  `X-Content-Type-Options: nosniff`, `Referrer-Policy:
  strict-origin-when-cross-origin`, `Cross-Origin-Opener-Policy:
  same-origin` và `X-Frame-Options: SAMEORIGIN`, một `Permissions-Policy`
  tắt các tính năng mạnh, như camera, trừ những tính năng mà `Permissions`
  cho phép, và với `HSTS`, `Strict-Transport-Security` trong một năm. Một
  handler cần giá trị khác thì tự đặt giá trị của mình. Nó panic với một
  tính năng hay một danh sách cho phép mà nó không thể đặt vào header.
- `CSP(cfg)` gửi một Content-Security-Policy, chỉ cho chạy những script
  mang một nonce được tạo cho phản hồi đó, cùng những gì chúng tải, và chỉ
  cho một trang tải những gì của chính ứng dụng.
  `middleware.NonceFrom(ctx)` đọc nonce, thứ mà gói `inertia` trao cho
  template gốc dưới dạng `.Nonce`. `ReportOnly` gửi nó dưới dạng
  `Content-Security-Policy-Report-Only`, `ReportPath` là nơi trình duyệt
  báo cáo những gì nó chặn, mà `CSP` tự trả lời và ghi log, `Sources` bổ
  sung vào các directive của nó, `DevServer` cho máy chủ phát triển của
  Vite đi qua, và `StyleNonce` khiến cả `<style>` cũng mang nonce. Nó
  panic với một nguồn hay một đường dẫn mà nó không thể đặt vào header.
  Xem [deployment.md](../deployment.md#security-headers).

### Địa chỉ của client

```go
app.Use(middleware.TrustProxies("10.0.0.0/8"), middleware.RequestID(), middleware.Logger())

func search(c *tug.Ctx) error {
	slog.Info("a search", "from", c.IP()) // "203.0.113.9", của client, không phải của bộ cân bằng tải
	...
}
```

`c.IP()` là địa chỉ mà một request đến từ đó, không kèm cổng. Khi đứng
sau một proxy, một bộ cân bằng tải, một CDN hay router của một nền tảng,
đó là địa chỉ của proxy, và mọi client đều đến từ nó: một giới hạn theo
địa chỉ sẽ đếm tất cả như một. `middleware.TrustProxies(proxies...)` chỉ
định các proxy mà ứng dụng tin, mỗi proxy là một địa chỉ hoặc một dải
địa chỉ, như `10.0.0.5` hay `10.0.0.0/8`, và trao cho một request từ một
trong số đó địa chỉ của client, trong `RemoteAddr`, nơi `c.IP()`, cùng
mọi thứ khác viết cho net/http, tìm thấy nó. Các starter đọc danh sách
proxy từ `TRUSTED_PROXIES`, phân cách bằng dấu phẩy, và không tin proxy
nào khi không có biến này.

Mỗi proxy thêm địa chỉ mà nó thấy vào cuối `X-Forwarded-For`, nên header
được đọc từ cuối, lùi qua các proxy đã chỉ định, đến địa chỉ đầu tiên
không phải proxy: đó là client, trong chừng mực các proxy có thể biết.
Những gì đứng trước nó là do client tự viết, và có thể là bất cứ thứ gì,
nên việc đọc header từ đầu, như cách làm dễ dãi vẫn làm, cho phép bất kỳ
ai chọn địa chỉ mà một giới hạn đếm. Một request từ một địa chỉ không
phải proxy giữ nguyên địa chỉ của nó, dù các header của nó nói gì.

`*` tin bất cứ thứ gì kết nối đến, và chỉ riêng nó: client là địa chỉ
mà proxy đó đã thêm vào. Nó dành cho một nền tảng có proxy không mang
địa chỉ nào mà ứng dụng có thể chỉ định, nơi ngoài proxy ra không gì
khác đến được ứng dụng. Một ứng dụng mà những thứ khác cũng đến được thì
phải chỉ định proxy của mình: với `*`, bất cứ thứ gì kết nối đến cũng tự
chọn được địa chỉ của nó. `TrustProxies` panic với một proxy không phải
địa chỉ hay dải địa chỉ, chẳng hạn tên của một host, để một thiết lập gõ
sai làm ứng dụng dừng ngay khi khởi động, thay vì để nó không tin ai cả.

Nó chỉ đọc địa chỉ, không đọc `X-Forwarded-Proto` hay
`X-Forwarded-Host`: các liên kết của ứng dụng lấy từ `APP_URL`, cookie
của nó là `Secure` theo `session.Config.Secure`, và proxy chuyển tiếp
`Host` (xem [Triển khai](../deployment.md#behind-a-proxy)).

### Giới hạn cho một route

```go
searches := &auth.Throttle{Name: "searches", Max: 30, Window: time.Minute}
app.Get("/search", tug.Limit(searches, (*tug.Ctx).IP, search)).Name("search")
```

`tug.Limit(limiter, key, handler)` đếm một lượt thử cho mỗi request, theo
khóa mà hàm được truyền vào tạo ra từ request đó, và một request vượt quá
giới hạn sẽ không đến được handler: nó là một lỗi 429 cho `ErrorHandler`,
như một lỗi 404, kèm `Retry-After`, thời gian chờ tính bằng giây, làm
tròn lên, và "too many requests: wait 30 seconds, and try again". Nhờ
vậy, một lượt truy cập Inertia nhận trang lỗi, còn client của một API
nhận JSON. Một lỗi của limiter, chẳng hạn khi cơ sở dữ liệu dùng để đếm
không hoạt động, được xử lý như thể handler đã trả về nó.

Nó là một lớp bọc quanh handler, như `usersOnly` của starter auth, chứ
không phải middleware: middleware trả lời trước handler, không có `Ctx`,
và chỉ có thể tự viết một phản hồi của riêng nó, thứ mà một lượt truy
cập Inertia sẽ hiện trong một modal. Limiter là bất cứ thứ gì có `Try`,
một `tug.Limiter`, như `auth.Throttle` ([Tài khoản](../auth.md#throttle)):
trong bộ nhớ, với số đếm của riêng tiến trình này, hoặc với một `Store`,
số đếm mà mọi instance của ứng dụng cùng chia sẻ.

Khóa là thứ ứng dụng tự tạo từ request: địa chỉ mà request đến từ đó,
`c.IP()`, thứ mà khi đứng sau proxy thì cần đến `TrustProxies` (xem
[Địa chỉ của client](#địa-chỉ-của-client)), hoặc ID của một người dùng,
cho một giới hạn theo từng tài khoản. Một throttle dùng trên nhiều route
sẽ đếm chung các route đó, trừ khi khóa cho biết route nào.

## Handler và `Ctx`

```go
func show(c *tug.Ctx) error {
	id := c.Param("id")   // "42" với /posts/42, trên "/posts/{id}"
	tab := c.Query("tab") // "comments" với ?tab=comments
	return c.String(http.StatusOK, "post "+id+", tab "+tab)
}
```

Một handler là một `tug.HandlerFunc`, `func(c *tug.Ctx) error`. Nó viết
phản hồi qua `c`, hoặc trả về một lỗi để `ErrorHandler` trả lời: một
handler nói điều gì đã sai, và không bao giờ tự viết một trang lỗi. Một
`Ctx` thuộc về request của nó, nên đừng giữ nó sau khi handler trả về,
như một goroutine sống lâu hơn handler sẽ làm.

| Phương thức   | Trả về |
|---------------|--------|
| `Request()`   | `*http.Request`. |
| `Response()`  | `http.ResponseWriter`, để đặt header, hoặc để viết phản hồi bằng tay. |
| `Context()`   | Context của request, bị hủy khi client rời đi. |
| `Param(name)` | Giá trị của wildcard `{name}` trong đường dẫn. |
| `Query(name)` | Giá trị đầu tiên của tham số query `name`. |
| `IP()`        | Địa chỉ mà request đến từ đó, không kèm cổng: của client, khi đứng sau các proxy mà `TrustProxies` chỉ định. |
| `Locale()`    | Ngôn ngữ của request, như `"vi"`: ngôn ngữ mà ứng dụng chọn cho request, nếu không có thì của trình duyệt, nếu không nữa thì ngôn ngữ mặc định của ứng dụng. `c.T` và `c.Choice` nói các văn bản bằng ngôn ngữ này ([Đa ngôn ngữ](../languages.md)). |
| `Written()`   | Phản hồi đã bắt đầu hay chưa. Sau khi bắt đầu, mã trạng thái và header của nó không thể thay đổi. |

Các phương thức phản hồi đặt mã trạng thái và `Content-Type`, rồi viết
body. Mỗi phương thức trả về một lỗi, nên một handler có thể kết thúc
bằng `return c.JSON(...)`.

| Phương thức                  | Ghi ra |
|------------------------------|--------|
| `JSON(code, v)`              | `v` dưới dạng JSON. Một giá trị mà `encoding/json` không encode được là một lỗi, được trả về trước khi ghi ra bất cứ thứ gì. |
| `String(code, s)`            | `s` dưới dạng văn bản thuần. |
| `HTML(code, html)`           | `html` dưới dạng một trang, đúng như được truyền vào: mọi thứ đến từ người dùng trong đó phải được escape từ trước. |
| `Blob(code, contentType, b)` | `b`, với content type đã cho. |
| `NoContent(code)`            | Một mã trạng thái và không có body, chẳng hạn 204. |

`c.Redirect(to)` đưa client đến một URL khác: bằng mã 302 Found sau một
GET hoặc HEAD, và 303 See Other sau mọi request khác. Mã 303 khiến trình
duyệt, và Inertia, tiếp nối một PUT, PATCH hay DELETE bằng một GET, trong
khi mã 302 có thể lặp lại method cũ. `c.RedirectRoute(name, params...)`
chuyển hướng đến một route có tên, còn `c.RedirectBack()` chuyển hướng về
trang mà request được gửi từ đó, theo `Referer` của nó, khi đó là một
trang của ứng dụng này, và về `/` trong trường hợp ngược lại, vì một
`Referer` có thể là bất kỳ trang web nào. Nó dành cho một form có mặt
trên nhiều trang, cần quay về đúng trang mà nó được gửi từ đó, như form
"send the link again" của starter auth.

Một `Ctx` còn có thêm các phương thức cho trang, như `Inertia` và
`Location`, trong [pages.md](../pages.md), và cho form, như `BindValid`,
`Session` và `Flash`, trong [forms.md](../forms.md).

### Tệp và tải xuống

```go
app.Get("/terms", func(c *tug.Ctx) error {
	return c.File("legal/terms.pdf") // hiện trong trình duyệt, như mọi tệp PDF
})

app.Get("/invoices/{id}", func(c *tug.Ctx) error {
	pdf, err := a.invoicePDF(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Download("invoice-"+c.Param("id")+".pdf", bytes.NewReader(pdf))
})
```

- `c.File(path)` gửi một tệp của ứng dụng, được hiển thị theo loại của
  nó: PDF như một PDF, HTML như một trang. `http.ServeContent` gửi tệp,
  có hỗ trợ range, để một lượt tải xuống bị ngắt giữa chừng tiếp tục từ
  chỗ nó dừng, và có `If-Modified-Since`, cho cache của trình duyệt. Một
  tệp không tồn tại, hoặc một thư mục, là lỗi 404 cho `ErrorHandler`.
- `path` là của ứng dụng, không bao giờ là của một request.
  `c.File("reports/" + c.Param("name"))` sẽ gửi `app.db` cho một request
  đến `/reports/..%2Fapp.db`, vì một phần của đường dẫn có thể chứa dấu
  gạch chéo, dưới dạng `%2F`. `c.FileFS(fsys, name)` gửi một tệp của một
  `fs.FS`, chẳng hạn `os.DirFS("reports")`, hoặc `FS` của một `os.Root`,
  thứ cũng giữ các liên kết tượng trưng ở bên trong, và ở đó một tên muốn
  thoát ra ngoài sẽ bị coi là không tồn tại, tức lỗi 404. Đó cũng là cách
  gửi một tệp được nhúng.
- `c.Download(name, content)` gửi `content`, một `io.Reader`, như một tệp
  để lưu với tên `name`: trình duyệt lưu nó thay vì hiển thị. Tên được
  đưa vào `Content-Disposition` dù được viết thế nào, bằng tiếng Việt, có
  dấu ngoặc kép hay có ký tự xuống dòng, thứ không thể kết thúc header,
  và phần đứng trước dấu `/` hoặc `\` cuối cùng của nó bị bỏ đi, vì trình
  duyệt lưu một tên, không phải một đường dẫn. Loại của nó là loại theo
  phần mở rộng của tên, nếu không thì theo những gì các byte đầu tiên cho
  biết. Nội dung có thể seek, như một tệp hay một `bytes.Reader`, hỗ trợ
  range, và một tệp còn có thời gian sửa đổi của nó cho
  `If-Modified-Since`; nội dung khác, như phản hồi từ một dịch vụ khác,
  được gửi đi trong lúc được đọc. Việc đóng nó là việc của handler.
- Một tệp do ai đó tải lên thì được gửi qua route của đĩa chứa nó
  ([Tệp](../files.md#links)), route này gửi tệp theo đúng loại mà các byte
  của nó cho thấy, hoặc qua `Download`, với tên mà nó được tải lên: `File`
  sẽ hiển thị HTML như một trang của ứng dụng.

### Stream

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

`c.Stream(contentType, write)` gửi một body trong lúc `write` tạo ra nó,
cho một body quá dài để giữ trọn trong bộ nhớ, được tạo ra trong lúc
được đọc: mọi bài viết dưới dạng CSV, từng hàng một, khi truy vấn trả
chúng về. `c.StreamDownload(name, contentType, write)` gửi nó như một tệp
để lưu, được đặt tên theo cách `Download` đặt tên. Mỗi lần ghi được flush
đến client ngay khi được tạo ra, nên một client đọc dữ liệu ngay khi nó
đến, như một `fetch` đọc từng dòng, nhận được từng lần ghi; còn nhiều lần
ghi nhỏ thì do bên tạo ra chúng tự đệm lại, như `csv.Writer` vẫn làm.

Lỗi của `write` trước lần ghi đầu tiên là lỗi của handler, được chuyển
cho `ErrorHandler`, như mọi lỗi khác. Khi body đã bắt đầu, không còn trang
lỗi nào để hiện: lỗi được ghi vào log, và kết nối bị cắt, để trình duyệt
báo rằng lượt tải xuống đã thất bại, thay vì lưu một nửa tệp như thể đó
là cả tệp. Một stream kéo dài bao lâu cũng được, vì máy chủ không có
timeout cho phản hồi, và khi ứng dụng tắt, nó chờ stream, tối đa
`ShutdownTimeout`, như với mọi request.

### Sự kiện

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

`c.Events(fn)` gửi server-sent events, mà một trang đọc bằng
`EventSource` của trình duyệt ([Trang](../pages.md#downloads-and-events)):
tiến độ của một lần nhập dữ liệu, hay một thay đổi mà trang nên hiện ra.
`fn` gửi từng sự kiện, một `tug.Event`: `Name` của nó, thứ mà trang lắng
nghe, `ID` của nó, và `Data` của nó, dưới dạng JSON, mà trang đọc bằng
`JSON.parse`. Một tên hay ID có ký tự xuống dòng, hoặc dữ liệu mà JSON
không chứa được, là lỗi của `send`, và không được gửi đi.

- Stream kéo dài chừng nào `fn` còn chạy. Context của `fn` kết thúc khi
  client rời đi, và khi ứng dụng tắt, vì `Serve` chờ các request đang xử
  lý, và một stream sẽ khiến việc chờ đó bị kéo dài; `send` thất bại kể
  từ khi context kết thúc.
- Một `EventSource` kết nối lại khi stream của nó kết thúc, kể cả khi do
  ứng dụng tắt, đến một instance đang chạy, và gửi ID của sự kiện cuối
  cùng trong `Last-Event-ID`, có trong `c.Request().Header`, để ứng dụng
  tiếp tục từ đó. Một trang đã có thứ nó chờ thì đóng `EventSource` của
  mình.
- Một stream im lặng gửi một dòng chú thích mỗi 20 giây, thứ mà trình
  duyệt bỏ qua, để các proxy đứng trước ứng dụng, vốn đóng một kết nối im
  lặng suốt một phút, không đóng stream. Stream có
  `Cache-Control: no-cache`, và `X-Accel-Buffering: no`, để nginx không
  giữ các sự kiện lại.
- Lỗi của `fn` được ghi vào log, vì phản hồi đã bắt đầu; một client đã
  rời đi, hay việc ứng dụng tắt, không phải là lỗi.
- Các sự kiện là của riêng instance: một trang trên một instance không
  nghe được sự kiện mà một instance khác có. Gói `broadcast` gửi một sự
  kiện đến mọi trang theo dõi một kênh, dù trang đó ở trên instance nào
  ([Phát sự kiện](../broadcasting.md)).
- Live props của một trang theo dõi một route sự kiện qua đường dẫn của
  route đó, bằng lớp truyền tải mà tug gen sinh ra, và client tải lại
  chúng khi những sự kiện mà chúng chỉ định đến
  ([Trang](../pages.md#live-props)).

## Bind request

```go
type UpdatePost struct {
	ID    int64    `path:"id"`     // {id} trong "/posts/{id}"
	Draft bool     `query:"draft"` // ?draft=1
	Title string   `json:"title"`  // body, JSON hoặc form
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

`c.Bind(&in)` điền một struct từ request. Các tag của mỗi trường cho biết
giá trị của nó đến từ đâu:

| Tag            | Lấy từ |
|----------------|--------|
| `path:"id"`    | Wildcard `{id}` trong đường dẫn. |
| `query:"page"` | Query string. |
| `json:"title"` | Một body JSON, qua `encoding/json`. Trong một form, nó là khóa của trường khi không có tag `form`. |
| `form:"title"` | Một body form, urlencoded hoặc multipart. |

Body được đọc theo `Content-Type` của nó. JSON, `application/json` hoặc
bất kỳ loại `+json` nào, đi qua `encoding/json`. Một form,
`application/x-www-form-urlencoded` hoặc `multipart/form-data`, điền một
trường theo tag `form` của nó, nếu không có thì theo tên trong tag
`json`, nếu không nữa thì theo tên của trường. `form:"-"` bỏ một trường
ra khỏi form, như `json:"-"` làm với một trường không có tag `form`. Một
body thuộc loại khác là lỗi 415.

Body được bind trước, rồi đến query, rồi đến đường dẫn, và mỗi phần ghi
đè phần trước ở những chỗ nó có giá trị. Vì vậy URL thắng, và một body
không thể thay đổi `{id}` trong URL. Một body vẫn có thể điền một trường
`query` hay `path` mà URL không có giá trị: `examples/api` giữ body tránh
xa ID của nó bằng `` ID int64 `path:"id" json:"-"` ``.

Trong một query hay một form, một khóa lặp lại, hoặc kết thúc bằng `[]`,
sẽ điền một slice: `tags=a&tags=b`, hoặc `tags[]=a&tags[]=b`. Một giá
trị rỗng để nguyên trường của nó, vì một input rỗng nghĩa là không có
giá trị chứ không phải số 0. Các tệp của một form multipart đi vào các
trường kiểu `*multipart.FileHeader`, hoặc `[]*multipart.FileHeader` cho
nhiều tệp, và một input tệp để trống, được gửi như một tệp không có tên,
để trường của nó là nil. Tối đa 32 MiB tệp được giữ trong bộ nhớ, phần
còn lại nằm trong các tệp tạm, mà net/http xóa đi sau request. Client
của Inertia gửi một form có tệp dưới dạng form multipart, với các phần
tử của một danh sách dưới `tags[]`, true và false dưới dạng `1` và `0`,
những thứ bind được, và các giá trị của một object lồng nhau dưới
`user[name]`, thứ không bind được: một form có tệp giữ các trường của nó
phẳng. Xem [Tệp](../files.md).

Giá trị từ đường dẫn, query và form điền được vào string, bool, int,
uint, float, `[]byte`, `time.Time`, mọi kiểu có phương thức
`UnmarshalText`, chẳng hạn `netip.Addr`, cùng con trỏ và slice của
những kiểu này. Một bool nhận `1`, `true`, `on` hoặc `yes`, và `0`,
`false`, `off` hoặc `no`, nên giá trị `on` của một checkbox bind được.
Một giá trị thời gian nhận RFC 3339, hoặc những gì các input `date` và
`datetime-local` của HTML gửi, theo UTC. Các trường của một struct nhúng
không có tag được bind như trường của chính struct bên ngoài, như cách
`encoding/json` đưa chúng lên. Một trường thuộc kiểu mà `Bind` không
điền được, chẳng hạn một map, là sai sót của chương trình chứ không phải
của client: khi có giá trị gửi đến cho nó, `Bind` trả về một lỗi thông
thường, tức một lỗi 500.

`<Form>` của Inertia gửi một form dưới dạng JSON, với mọi giá trị là một
chuỗi, đúng như `FormData` của trình duyệt có: `"on"` từ một checkbox
được đánh dấu, `"42"` từ một input số, `"2026-09-25"` từ một input ngày,
và `""` từ một input để trống. `encoding/json` không nhận chuỗi nào trong
số đó cho một bool, một số hay một `time.Time`, nên một body JSON không
decode được sẽ được đọc lại, với mỗi chuỗi đó được đọc như giá trị của
form: `"on"` là `true`, `"42"` là `42`, một ngày là một ngày theo UTC,
và `""` để nguyên trường của nó, hoặc, trong một danh sách, thì bị bỏ
đi. Điều đó áp dụng cho các trường ở mọi độ sâu, trong struct lồng nhau,
danh sách và map, được tìm theo chính các quy tắc của `encoding/json` về
việc một khóa điền vào trường nào. Một chuỗi vẫn không parse được thì
vẫn là lỗi như cũ: "age must be a whole number". Một body decode được
nguyên như vậy, như `true` và `42` của một client API, được bind đúng
như `encoding/json` xử lý, và một trường tự đọc JSON hay văn bản của nó,
chẳng hạn `netip.Addr`, hoặc một trường có tag `json:",string"`, sẽ nhận
chuỗi đúng như khi nó đến.

Một giá trị không parse được là một lỗi 400 với thông báo nêu tên
trường: "age must be a whole number", hoặc "author.age must be a whole
number" từ một body JSON. Lỗi đó là một `*HTTPError` bọc một
`*BindError`. Các trường sau nó vẫn được bind, và lỗi đầu tiên như vậy
là lỗi được trả về. Một giá trị trong đường dẫn không parse được là lỗi
404, bất kể còn gì sai khác, vì `/posts/abc` là một trang không tồn tại.
JSON hoàn toàn không parse được là lỗi 400, "invalid JSON", và một body
vượt quá `Config.BodyLimit` là lỗi 413.

Một handler có thể bind nhiều lần, như một handler đọc `{id}` để tìm bài
viết rồi mới bind form: một body JSON được giữ lại sau lần đọc đầu tiên.

`c.BindValid(&in)` bind như `Bind`, rồi kiểm tra các tag `validate` của
struct, và một giá trị không parse được sẽ thành một trong các lỗi của
form thay vì một lỗi 400. Xem [forms.md](../forms.md).

## Lỗi

```go
func show(c *tug.Ctx) error {
	post, err := db.FindPost(c.Context(), c.Param("id"))
	if errors.Is(err, db.ErrNotFound) {
		return tug.NewHTTPError(http.StatusNotFound, "post not found")
	}
	if err != nil {
		return err // một lỗi 500, với chi tiết trong log
	}
	return c.JSON(http.StatusOK, post)
}
```

Lỗi của một handler được chuyển đến `ErrorHandler` của ứng dụng, nơi
biến nó thành phản hồi. `tug.NewHTTPError(code, message...)` trả về một
`*HTTPError`, thứ quyết định mã trạng thái; không có thông báo, nó nói
văn bản của mã trạng thái đó, nên `NewHTTPError(http.StatusNotFound)` là
một lỗi 404 nói "Not Found". Một `HTTPError` có ba trường. `Message` được
hiện cho client, nên nó nói điều gì đã sai bằng những từ mà họ hiểu.
`Err` là nguyên nhân, dành cho log: nó được ghi log cùng một lỗi máy chủ,
và chỉ `Debug` mới hiện nó.

```go
return &tug.HTTPError{Code: http.StatusBadGateway, Message: "the payment service didn't answer", Err: err}
```

Một `*HTTPError` ở bất cứ đâu trong chuỗi lỗi đều được tính, nên
`fmt.Errorf("loading post: %w", tug.NewHTTPError(http.StatusNotFound))`
vẫn là lỗi 404. Còn hai kiểu nữa đến được `ErrorHandler`: một
`*BindError`, mà `Bind` trả về bên trong một `*HTTPError`, với `Field`,
`Reason` ("must be a whole number") và lỗi parse, `Err`; và một
`*PanicError`, một panic của handler được ứng dụng recover, với `Value`
và `Stack` của nó. Một panic với `http.ErrAbortHandler`, cách của
net/http để chủ động bỏ một phản hồi, thì không được recover.

`DefaultErrorHandler` trả lời chúng như sau:

- Một `*HTTPError` quyết định mã trạng thái và thông báo. Một lỗi tự cho
  biết mã trạng thái của nó, bằng một phương thức `StatusCode() int`, cũng
  vậy, như lời từ chối của gói `auth`
  ([Phân quyền](../authorization.md#a-no-is-a-403)), với chính lời của nó
  làm thông báo khi mã dưới 500, và văn bản của mã trạng thái từ 500 trở
  lên, vì lời của nó có thể không dành cho client. Mọi lỗi khác là một lỗi
  500 nói "Internal Server Error".
- Các lỗi từ 500 trở lên được ghi log qua `slog.Default()` với nội dung
  "request failed", kèm method, đường dẫn và lỗi, cùng stack của một
  panic. Khi bật `Debug`, phản hồi cũng hiện những thông tin đó: xem
  [Khi gỡ lỗi](#khi-gỡ-lỗi).
- Body là JSON, `{"message":"post not found"}`, khi header `Accept` của
  request ưu tiên JSON trước, như các client API vẫn làm, và là văn bản
  thuần trong trường hợp còn lại.
- Một lỗi xảy ra sau khi phản hồi đã bắt đầu thì không thể thay đổi phản
  hồi: lỗi được ghi log, và phản hồi được gửi đi như lúc nó bắt đầu.
- `validate.Errors` của `BindValid` quay về form, hoặc đến client API
  dưới dạng lỗi 422. Xem [forms.md](../forms.md).
- Khi `Config.ErrorPage` được đặt, trình duyệt và client của Inertia thấy
  lỗi dưới dạng một trang Inertia, trừ khi `Debug` đang hiện chi tiết của
  một lỗi máy chủ. Xem [pages.md](../pages.md).

Một `ErrorHandler` của riêng bạn nhận tất cả những lỗi này, cùng các lỗi
404 và 405 của những request không route nào nhận, dưới dạng
`*HTTPError`. Hãy xử lý những lỗi thuộc về bạn, và chuyển phần còn lại
cho `DefaultErrorHandler`:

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

Một handler như vậy mà tự viết phản hồi thì kiểm tra `c.Written()`
trước: khi phản hồi đã bắt đầu, chỉ còn lại log.

### Khi gỡ lỗi

Khi bật `Debug`, bằng `APP_DEBUG=true`, như `.env` của `tug new` vẫn có,
`DefaultErrorHandler` trả lời một lỗi máy chủ bằng những gì nó biết về
lỗi đó, thay cho "Internal Server Error". Trình duyệt nhận một trang về
lỗi, client của Inertia cũng vậy, và hiện trang đó trong modal của nó,
đè lên trang mà lượt truy cập vừa rời đi:

- **Lỗi**, và từng lỗi mà nó bọc, kèm kiểu Go của chúng:
  `fmt.Errorf("loading post: %w", err)` là một `*fmt.wrapError`, rồi đến
  `err`, và mỗi lỗi mà `errors.Join` gộp lại nằm sâu thêm một cấp.
- **Stack của một panic**, từ frame đã panic: các frame của ứng dụng được
  mở ra, mỗi frame kèm những dòng mã nguồn xung quanh, dòng của chính nó
  được đánh dấu, còn các frame của tug, của thư viện chuẩn và của các
  dependency của ứng dụng được thu gọn ở giữa.
- **Route đã trả lời request**, tên của nó, handler của nó, và những dòng
  mã của ứng dụng đã thêm nó, `app.Get("/posts/{id}", a.show)`. Một lỗi
  mà handler trả về không có stack, nên đây là nơi cho biết nó đến từ đâu.
- **Request**: method, URL, các giá trị của route, ID, và các header của
  nó, với `Cookie`, `Authorization`, cùng các token và mật khẩu trong
  query đều là `[REDACTED]`, như DevTools của Inertia lưu chúng.

Một client ưu tiên JSON nhận cùng nội dung đó dưới dạng JSON, `{"message",
"errors": [{"type", "message"}], "stack": [{"function", "file", "line"}],
"route"}`, còn một client không nhận HTML, như curl, nhận lỗi và stack
của panic dưới dạng văn bản.

`APP_EDITOR` biến tệp của mỗi frame thành một liên kết mở tệp đó trong
trình soạn thảo, tại đúng dòng của nó: `vscode`, `cursor`, `zed`,
`goland` hoặc `sublime`, hoặc một liên kết của trình soạn thảo có
`{file}` và `{line}` trong đó, như
`myeditor://open?file={file}&line={line}`.

Trang này không chạy script nào: modal của Inertia hiện nó dưới
Content-Security-Policy của trang mà lượt truy cập vừa rời đi, có nonce
không phải là nonce của phản hồi lỗi. Nó đọc mã nguồn của ứng dụng ở nơi
ứng dụng được build, như khi chạy bằng `tug dev`; một frame có tệp không
tồn tại, như trong một bản build với `-trimpath`, được hiện mà không kèm
các dòng mã. Một ứng dụng đã triển khai để `Debug` tắt, vì trang này hiện
mã nguồn của ứng dụng và header của các request.

## Ghi log

tug ghi log qua `slog.Default()` và không bao giờ đặt nó: handler, định
dạng và mức log là do ứng dụng quyết định. Chẳng hạn, để có các dòng
JSON, hãy đặt nó trong `main`, trước `Run`:

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
```

`Run` và `Serve` ghi log "listening", kèm địa chỉ, và "shutting down", và
gửi các lỗi của chính `http.Server` vào đó ở mức Warn, trừ một TLS
handshake thất bại, ở mức Debug, vì phần lớn là do client gây ra, của
một công cụ quét hay của một client đã bỏ cuộc; một chứng chỉ mà ứng dụng
không lấy được cho một handshake với một trong các tên miền của chính nó
là một cảnh báo, "no certificate for a handshake". Gói `letsencrypt` ghi
log chứng chỉ của từng tên miền khi ứng dụng khởi động, "a certificate is
ready", hoặc "couldn't get a certificate", ở mức Error.
`DefaultErrorHandler` ghi log "request failed" cho các lỗi máy chủ. Trong
gói `middleware`, `Logger` ghi một dòng "request" cho mỗi request, còn
`Recover` ghi "panic". Một dòng log về một request được ghi kèm context
của request, nên một `slog.Handler` của riêng ứng dụng có thể thêm
`middleware.RequestIDFrom(ctx)` vào đó. Gói `queue` ghi log một tác vụ
đã thất bại, kèm loại và ID của nó, cùng những gì nó mang theo từ request
đã đẩy nó vào, trong đó có ID của request
([Tác vụ nền](../jobs.md#what-a-job-carries)).
