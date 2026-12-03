<!-- translated from docs/ssr.md at 2767eb62b806 -->

# Render phía máy chủ

Khi không có nó, một lượt truy cập đầu nhận đối tượng trang cùng một
`<div id="app">` rỗng, và trang chỉ hiện ra khi trình duyệt đã tải các
script rồi render nó. Với render phía máy chủ, HTML của trang đã có sẵn
trong phản hồi: công cụ tìm kiếm và bản xem trước của một liên kết đọc được
nó, và trang hiện ra trước khi các script của nó chạy. Sau đó trình duyệt
hydrate nó, như cách React gọi việc tiếp quản HTML mà chính nó đã render ở
nơi khác, và từ đó trở đi ứng dụng vẫn như mọi khi.

Inertia render các trang trên máy chủ bằng chính những component đó, của
React, của Vue hay của Svelte, trong JavaScript, nên nó cần Node: tug chạy
Node cạnh ứng dụng, dưới dạng một tiến trình riêng. Đây là tính năng tùy
chọn, và một trang không được render trên máy chủ, như khi không có Node, sẽ
render trong trình duyệt đúng như khi không có SSR.

## Bật nó lên

```sh
tug new -ssr blog          # hoặc: tug new -auth -ssr blog
```

Một ứng dụng được tạo với `-ssr` có thêm những thứ sau, ngoài những gì mọi
ứng dụng đều có:

- `resources/js/ssr.tsx`, hay `ssr.ts` trong Vue và Svelte: ứng dụng trên
  máy chủ, tức máy chủ SSR của Inertia. Như `app.tsx`, ứng dụng trong trình
  duyệt, nó tạo ứng dụng bằng `createApp` từ `resources/js/inertia.tsx`, thứ
  mà mọi ứng dụng đều có. Bản của Vue trao cho nó `renderToString` của Vue,
  từ `vue/server-renderer`, còn bản của Svelte trao cho nó `render` của
  Svelte, từ `svelte/server`, trong khi bản của React dùng hàm của
  `react-dom/server`.
- `@inertiajs/vite` trong `vite.config.ts`, thứ render các trang qua máy chủ
  phát triển, và build `ssr.tsx` bằng `vite build --ssr`: `npm run build`
  chạy cả hai lần build.
- Trong `main.go`, bản build SSR được nhúng từ `ssr/build`, một
  `ssr.Gateway` làm `inertia.Config.SSR`, và `app.Go(server.Run)`, thứ chạy
  Node.
- Một `Dockerfile` mà image của nó có Node.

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

## Một trang được render ra sao

Một lượt truy cập đầu render đối tượng trang như mọi khi, rồi trao nó, dưới
dạng JSON, cho `Config.SSR`, thứ trả lời bằng phần head và phần body của
trang. Phần body, gồm đối tượng trang cùng
`<div id="app" data-server-rendered="true">` với HTML của trang ở trong đó,
đi vào nơi có `{{ .Inertia }}`, còn phần head, gồm `<title>` của trang và
các thẻ mà `<Head>` của nó có, cùng phần head mà handler của nó đã trao cho
nó, đi vào nơi có `{{ .InertiaHead }}`. Một lượt truy cập từ client của
Inertia, như sau khi một liên kết được nhấp, nhận JSON, đúng như khi không
có SSR: chỉ các lượt truy cập đầu mới được render trên máy chủ.

Gateway render một trang:

- qua máy chủ phát triển của Vite, trong khi nó còn chạy, như khi chạy
  `tug dev`: `@inertiajs/vite` trả lời tại `/__inertia_ssr`, từ mã nguồn,
  nên một trang đi theo mã nguồn mỗi khi mã đó thay đổi;
- nếu không thì qua Node, thứ mà `ssr.Server` chạy cạnh ứng dụng từ bản
  build SSR;
- hoặc qua `SSR_URL`, một máy chủ SSR chạy riêng, tách khỏi ứng dụng, chẳng
  hạn `node ssr/build/ssr.mjs` với `SSR_PORT` riêng của nó, và khi đó ứng
  dụng không chạy Node nào của mình.

Một trang sẽ render trong trình duyệt thay vào đó, đúng như khi không có
SSR, khi không có gì render nó: chưa có bản build, không có Node, hoặc một
Node đang khởi động lại. Điều đó được nói một lần, khi ứng dụng khởi động,
chứ không nói cho từng trang. Một trang thất bại trên máy chủ, hoặc mất hơn
hai giây, cũng render trong trình duyệt, và thất bại đó được ghi log, kèm
lời gợi ý của Inertia:

```
2026/09/26 16:37:20 WARN inertia: a page wasn't rendered on the server, so it renders in the browser component=Dashboard err="ssr: window is not defined, at resources/js/pages/Dashboard.tsx:12:3. The global window object doesn't exist in Node.js. Wrap browser-specific code in a onMounted/useEffect/onMount lifecycle hook, or check \"typeof window !== 'undefined'\" before using it."
```

`inertia.WithoutSSR(ctx)` render trang của một request trong trình duyệt,
dành cho những trang chẳng được lợi gì từ SSR: chẳng hạn những trang nằm sau
một lần đăng nhập, thứ mà không công cụ tìm kiếm nào thấy.

## Node chạy cạnh ứng dụng

`ssr.Server.Run` ghi bản build SSR vào một thư mục riêng của nó, rồi chạy
Node trên thư mục đó, với `SSR_PORT` được đặt thành một cổng trống trên
127.0.0.1. Khi máy chủ của nó trả lời `/health`, các trang được render ở đó.
Nếu Node dừng, nó được khởi động lại, sau một giây, rồi hai giây, và cứ thế
đến một phút trong khi nó vẫn còn dừng. Khi ứng dụng tắt, `Run` dừng Node,
và thư mục đó mất đi. Trên Linux, Node dừng kể cả khi ứng dụng bị kill và
không thể dừng nó.

- `SSR_NODE` là Node sẽ được chạy, chẳng hạn `/nodejs/bin/node`. Mặc định là
  `node` trong `PATH`.
- `SSR_URL` là một máy chủ SSR chạy riêng, chẳng hạn
  `http://127.0.0.1:13714`: ứng dụng gửi các trang đến đó, và không chạy máy
  chủ nào của mình.
- `TUG_DEV`, biến mà `tug dev` đặt, bỏ Node ra: máy chủ phát triển render
  các trang.

Khi không có bản build, như trước lần `tug build` đầu tiên, hoặc không có
Node, `Run` cho biết vì sao, rồi trả về: ứng dụng vẫn phục vụ các trang của
nó như thường.

## Viết trang render được trên máy chủ

Một component được render trước tiên trong Node, nơi không có trình duyệt:

- **Không dùng `window`, `document` hay `localStorage` trong lúc render**,
  hay ở đầu một module mà ứng dụng import: chúng thuộc về các effect và các
  hàm xử lý sự kiện, thứ mà máy chủ không chạy. `app.tsx` của starter auth
  giữ phần mã chỉ dành cho trình duyệt, gồm các toast cho thông báo flash và
  giao diện đi theo giao diện của hệ thống, ở ngoài `inertia.tsx`, thứ mà
  máy chủ import.
- **Giống nhau ở cả hai phía.** Lần render đầu trong trình duyệt phải khớp
  với HTML của máy chủ, nếu không React sẽ bỏ nó đi và render lại cả trang,
  kèm lỗi #418 trong console. Một ngày được viết theo ngôn ngữ hay múi giờ
  của chính trình duyệt thì khác với của máy chủ, và bất cứ gì ngẫu nhiên,
  hay được đọc từ trình duyệt, cũng vậy. Dashboard của starter auth viết
  ngày của nó theo `en-US` và UTC, còn hook giao diện của nó đọc
  `localStorage` qua `useSyncExternalStore`, thứ có snapshot phía máy chủ là
  `'system'`, nên trang hydrate đúng như máy chủ đã render nó rồi mới hiện
  lựa chọn của trình duyệt.
- **Phần head.** Các thẻ `<Head>` của một trang đi trong
  `{{ .InertiaHead }}`, với `<title>` của nó trước, cùng phần head mà
  handler đã trao cho nó từ Go, thứ mà mã của client đặt vào đó bằng tùy
  chọn `serverHead` của nó, như nó vẫn làm trong trình duyệt
  ([Phần head của một trang](pages.md#phần-head-của-một-trang)): tug không
  thêm phần nào của mình. Một trang mà máy chủ không render, như một trang
  dưới `WithoutSSR`, hay một trang render thất bại, vẫn có phần head từ Go ở
  đó, do tug viết ra. `<title>` của chính template gốc đứng sau, dành cho
  một trang không có tiêu đề riêng. Một script trong số đó mang nonce của
  phản hồi, vì policy của trang dựa vào nonce để cho nó chạy trong trình
  duyệt, nơi Inertia thêm nó vào chính trang
  ([Header bảo mật](../deployment.md#security-headers)).

## Khi phát triển

Khi chạy `tug dev`, máy chủ phát triển của Vite render các trang, từ mã
nguồn, với các liên kết đến stylesheet nằm trong head, nên một trang không
hiện ra khi chưa có style trong lúc các script của nó đang tải. Một trang
render thất bại thì nói ra điều đó trong đầu ra của Vite, kèm một lời gợi ý,
và render trong trình duyệt. `tug dev` trao cho ứng dụng `TUG_DEV=1`, nên
ứng dụng không khởi động Node nào của mình.

## Build và triển khai

`npm run build`, thứ mà `tug build` chạy, là
`vite build && vite build --ssr`: lần thứ hai build `ssr.tsx` vào
`ssr/build`, với các gói của nó ở trong đó, nên nó chạy mà không cần
`node_modules`, và không có source map, thứ sẽ làm binary lớn thêm vài
megabyte. Binary nhúng nó vào, như nó nhúng `public/build`.

Binary vẫn là binary tĩnh, như khi không có SSR, nhưng Node phải có ở nơi nó
chạy. `Dockerfile` của một ứng dụng có SSR dựa trên
`gcr.io/distroless/nodejs24-debian12`, với `SSR_NODE=/nodejs/bin/node`:

```dockerfile
FROM gcr.io/distroless/nodejs24-debian12
ENV SSR_NODE=/nodejs/bin/node
COPY --from=server /server /server
...
ENTRYPOINT ["/server"]
```

Một lệnh `docker stop` dừng ứng dụng, thứ sẽ dừng Node. Node chiếm khoảng
45 MB bộ nhớ bên cạnh phần bộ nhớ của chính ứng dụng, khi render các trang
của starter auth.

## Gói ssr

```go
type Gateway struct {
	DevServer func() string // DevServer của vite.Vite: máy chủ phát triển, trong khi nó còn chạy
	URL       string        // một máy chủ SSR chạy riêng
	Server    *Server       // máy chủ SSR mà ứng dụng tự chạy
	Timeout   time.Duration // thời gian cho một trang render; mặc định 2 giây
}

type Server struct {
	Bundle fs.FS  // những gì `vite build --ssr` đã build
	Entry  string // tệp trong đó khởi động máy chủ; mặc định "ssr.mjs"
	Node   string // mặc định "node", trong PATH
}
```

`Gateway` là một `inertia.Renderer`, thứ duy nhất mà `inertia.Config.SSR`
nhận:

```go
type Renderer interface {
	Render(ctx context.Context, page []byte) (inertia.Rendered, error)
}
```

Một `Rendered` không có body và không có lỗi là một trang mà nó đã không
render, trang đó render trong trình duyệt mà không có lời nào; một lỗi thì
được ghi log, và trang cũng render trong trình duyệt. Gói `inertia` không hề
biết đó là Node.

## Những gì chưa có

- **Stream**, một trang được gửi đi trong lúc nó đang được render: SSR của
  Inertia không phải như vậy. Máy chủ của nó render trang bằng
  `renderToString` của adapter rồi trả lời bằng một đối tượng JSON duy nhất,
  gồm các thẻ của phần head và phần body, tức là những gì `inertia.Rendered`
  chứa. Gửi một trang từng phần một sẽ cần một máy chủ Node của riêng tug,
  một cái cho mỗi frontend, thay cho máy chủ của Inertia, và sẽ phải từ bỏ
  cả các thẻ của phần head, thứ đi ra trước phần body mà chúng thuộc về, lẫn
  việc quay về render trong trình duyệt, thứ cần một lần render thất bại
  trọn vẹn. Props của một trang đã có trong đối tượng trang rồi, nên một
  stream sẽ không có gì phải chờ.
- **Nhiều hơn một Node dưới ứng dụng**: tug chạy một. Một ứng dụng mà các
  lượt truy cập đầu vượt quá sức của nó có thể đặt `cluster: true` cho
  `createServer` trong `resources/js/ssr.tsx`, nơi máy chủ của chính Inertia
  fork một worker cho mỗi CPU, và các worker đó dùng chung cổng của nó; tug
  không cần gì cho việc đó, vì tiến trình mà nó chạy trở thành tiến trình
  chính, còn các worker trả lời trên `SSR_PORT`. Có hai điều cần biết trước:
  Inertia không khởi động lại một worker khi worker đó chết, còn tug hỏi máy
  chủ về sức khỏe của nó khi khởi động và không hỏi lần nào nữa, nên một
  pool đang nhỏ dần thì không ai hay, trong khi một Node đơn lẻ dừng lại thì
  được khởi động lại; và SIGTERM, năm giây của nó, cùng việc chết theo ứng
  dụng trên Linux chỉ đến được tiến trình chính, nên một worker có thể bị để
  lại, trên một cổng mà lần chạy sau sẽ không lấy được. `SSR_URL` là cách
  còn lại: một máy chủ chạy riêng, hoặc vài máy chủ đứng sau một địa chỉ,
  được khởi động và dừng bởi bất cứ thứ gì chạy chúng. Dù theo cách nào,
  cũng chỉ các lượt truy cập đầu được render trên máy chủ, và một bộ render
  không theo kịp chỉ có nghĩa là một trang được render trong trình duyệt khi
  đến `Timeout`, chứ không phải một thất bại.
