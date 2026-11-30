<!-- translated from docs/routing.md at aeb025b11239 -->

# 路由

应用就是一个 `tug.App`：它的配置、它的路由，以及包在路由外面的中间件。路由由 net/http 的 `ServeMux` 完成，中间件采用 net/http 自己的形式，处理函数接收一个 `*tug.Ctx`，返回一个错误：

```go
func main() {
	app := tug.New() // 从环境变量读取 ADDR 或 PORT、APP_DEBUG 和 APP_URL
	app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

	app.Get("/posts/{id}", showPost).Name("posts.show")

	if err := app.Run(); err != nil { // 一直运行，直到收到 SIGINT 或 SIGTERM
		log.Fatal(err)
	}
}
```

`tug new` 创建的应用也是这个结构，只是多了页面：见[快速上手](getting-started.md)和[页面](../pages.md)。[`examples/api`](../../examples/api/main.go) 是一个完整的 JSON API。

## 应用

`tug.New()` 返回一个 `App`，它的 `Config` 由 `tug.ConfigFromEnv` 从环境变量中读取。传入的 `Config` 会原样使用，所以要从 `ConfigFromEnv` 开始修改，才能保留环境变量中的设置：

```go
cfg := tug.ConfigFromEnv()
cfg.ShutdownTimeout = 30 * time.Second
app := tug.New(cfg)
```

每个字段都有默认值，所以零值的 `Config` 也能用：

| 字段              | 默认值                | 说明 |
|-------------------|-----------------------|------------|
| `Addr`            | `":8080"`，有 `TLS` 时为 `":443"` | `Run` 监听的地址，除非 systemd 把一个 `.socket` 单元的套接字交给它。见[重启](../deployment.md#restarts)。 |
| `TLS`             | 无：普通 HTTP         | 让 `Run` 自己提供 HTTPS，证书来自文件或 Let's Encrypt，并在旁边提供普通 HTTP，把每个请求重定向到 HTTPS。见[由应用自身提供的 HTTPS](../deployment.md#https-on-its-own)。 |
| `Debug`           | `false`               | 显示服务器错误及其详细信息：一个关于该错误的页面、panic 的调用栈及其周围的应用源码、响应了请求的路由，以及请求本身。它用于开发：在生产环境中，这些信息只应出现在日志里。见[调试时](#调试时)。 |
| `Editor`          | 无                    | `Debug` 的页面用哪个编辑器打开栈帧所在的文件：`vscode`、`cursor`、`zed`、`goland` 或 `sublime`，或者一个含有 `{file}` 和 `{line}` 的链接。 |
| `ErrorHandler`    | `DefaultErrorHandler` | 回应处理函数返回的错误，以及没有路由匹配的请求所得到的 404 和 405。见[错误](#错误)。 |
| `BodyLimit`       | 32 MiB                | `Bind` 读取的请求体的最大大小；更大的请求体会得到 413。 |
| `ShutdownTimeout` | 10 秒                 | 收到 SIGINT 或 SIGTERM 后，`Run` 等待正在处理的请求的时长。 |
| `Inertia`         | 无                    | 渲染应用的页面。见[页面](../pages.md)。 |
| `ErrorPage`       | 无                    | 用来显示错误的 Inertia 页面。见[页面](../pages.md)。 |
| `Session`         | 无                    | 保存每个访客的会话，flash 数据和验证错误靠它带到下一个页面。见[表单与会话](../forms.md)。 |
| `URL`             | 无                    | 应用自己的地址，例如 `https://example.com`，用在应用之外的链接都以它开头。见[绝对链接与签名链接](#绝对链接与签名链接)。 |
| `Keys`            | 无                    | 应用的密钥，用来为 `SignedURL` 生成的链接签名。 |
| `Lang`            | 无：英语              | 应用的语言，tug 的文字和 `c.T` 都用这些语言显示。见[多语言](../languages.md)。 |
| `Locale`          | 无                    | 应用为某个请求选定的语言，例如用户自己的语言，优先于浏览器的 `Accept-Language`。见[多语言](../languages.md#the-requests-language)。 |
| `DevTools`        | `false`               | 为 Inertia 的 DevTools（浏览器中的一个面板）记录每个请求的条目。它用于开发，`tug dev` 运行应用时就会开启它。见[页面](../pages.md#devtools)。 |

`ConfigFromEnv` 读取这些变量：`ADDR`，要监听的地址，例如 `127.0.0.1:8080`；没有它时读取 `PORT`，Cloud Run 和 Fly.io 等平台会设置它，所以 `PORT=3000` 就是 `:3000`；`APP_DEBUG`，为 `true` 或 `1` 时开启 `Debug`；`APP_URL`，应用的地址；`TLS_CERT` 和 `TLS_KEY`，即证书的文件，以及 `HTTP_ADDR`，三者用于 `TLS`；`APP_EDITOR`，即 `Editor`；还有 `TUG_DEV`，由 `tug dev` 设置，它会开启 `DevTools`。默认地址 `:8080` 会监听所有网络接口。`URL` 不是由协议和主机组成时，`tug.New` 会 panic，因为写错的 `APP_URL` 应该在应用启动时就让它停下来。关于生产环境中的环境变量，详见[部署](../deployment.md)。

### `Run` 与 `Serve`

`app.Run()` 监听 `Addr`，无法监听时返回错误，然后一直提供服务，直到进程收到 SIGINT 或 SIGTERM。随后它会优雅关闭：不再接受新的连接，并最多等待 `ShutdownTimeout`，让正在处理的请求完成。如果它们按时完成，它返回 nil；否则它会关闭这些请求的连接，并返回一个说明这一点的错误。`app.Serve(ctx, ln)` 在你自己的监听器上做同样的事，直到 `ctx` 结束，并会关闭这个监听器。两者启动的服务器都设有 10 秒的 `ReadHeaderTimeout`，所以一个字节一个字节地发送请求头的客户端，无法想占用连接多久就占用多久。

设置了 `Config.TLS` 时，`Run` 在 `Addr` 上提供 HTTPS，同时支持 HTTP/2，并在 `TLS.HTTPAddr`（默认为 `:80`）上提供普通 HTTP，把每个请求重定向到 HTTPS，关闭时两者一起关闭：具体做法见[部署](../deployment.md#https-on-its-own)，其中包括用 `letsencrypt` 包从 Let's Encrypt 获取证书。`Serve` 则按原样服务交给它的监听器：TLS 监听器提供 HTTPS，当它的 `tls.Config` 在 `NextProtos` 中提供 `h2` 时，还会提供 HTTP/2，而 `http.Server` 只会为 `ServeTLS` 自己加上 `h2`。

不属于请求的工作，例如任务队列的 worker，用 `app.Go` 在服务器旁边运行：

```go
app.Go(q.Run) // 任务队列的 Run：func(ctx context.Context) error
```

`Run` 和 `Serve` 会在开始提供服务时启动它，传给它一个在应用关闭时结束的上下文，并在自己返回之前等它返回。如果它在此之前返回了错误，应用就会关闭，`Run` 会返回这个错误，因为任务已经停止的应用，不应该像什么都没发生一样继续运行。`ServeHTTP` 什么也不启动，`tug gen` 也一样；应用开始提供服务之后，再调用 `Go` 会 panic。任务队列见[后台任务](../jobs.md)。

`tug gen` 也是通过 `Run` 了解应用的：它在设置了 `TUG_GEN` 的情况下运行应用，`Run` 就会写出应用的 TypeScript，而不是提供服务。所以要在调用 `Run` 之前添加所有路由；`main` 在调用它之前做的事，在 `tug gen` 运行时也都会做。见 [TypeScript](../typescript.md)。

`App` 是一个 `http.Handler`，所以手动配置的 `http.Server` 也能服务它，只是没有 `Run` 的信号处理和关闭流程。测试则根本不需要服务器：用 `httptest.NewRecorder()` 调用 `app.ServeHTTP` 即可，`examples/api` 的测试就是这样做的。

### 命令

```go
app.Command("users:admin", "make a user an admin: users:admin <email>", func(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("users:admin takes the user's email")
	}
	return users.MakeAdmin(ctx, args[0])
})
```

应用的二进制文件不只用来提供服务，还能做别的事：修正数据、导入数据、把某个用户设为管理员，还有认证脚手架的 `jobs`，它会列出失败的任务。`app.Command(name, summary, run)` 添加一条命令。二进制文件的第一个参数是命令的名字时，`Run` 会运行这条命令，而不是提供服务，传给它名字后面的参数，以及一个在收到 SIGINT 或 SIGTERM 时取消的上下文，并返回它的错误，`main` 随即以这个错误退出：

```
$ ./blog users:admin ann@example.com
$ ./blog help
Without a command, ./blog serves. Its commands:

  ./blog users:admin  make a user an admin: users:admin <email>
  ./blog help         list these commands
```

命令运行在 `main` 创建的应用中，带着应用的路由（命令生成链接时要用）、队列（命令推送任务时要用）和数据库，所以需要和服务器相同的环境变量。服务器不会启动，`Go` 运行的工作也不会：命令推送的任务，在提供服务的实例上运行。参数归命令自己，可以用 `flag` 包读取，也可以手动读取；tug 不解析任何参数。不是命令的名字会得到一个错误，提示去运行 `help`。

部署后的应用就是它的二进制文件，那里没有 tug，所以命令也由这个二进制文件运行：在容器中，就是 `docker exec <container> /server users:admin ann@example.com`。开发时，`tug run users:admin ann@example.com` 会像 `tug dev` 运行应用那样，带着应用的 `.env` 运行一条命令（见[命令行工具](../cli.md#tug-run)），此时应用的 `help` 会把命令列成 `tug run` 的命令。没有命令的应用，不管参数是什么都会提供服务；但设置了 `Config.DevTools` 时（`tug dev` 和 `tug run` 下就是如此），参数总是被当作命令，应用没有的命令就是错误；而在 `tug gen` 下，不管参数是什么，`Run` 都会写出类型。命令的名字是由字母、数字和 `:-_` 组成的一个词；名字已被占用、名字是 `help`，或者应用已经开始提供服务时，`Command` 会 panic。

## 路由

```go
app.Get("/posts", index)
app.Post("/posts", store)
app.Get("/posts/{id}", show)
app.Put("/posts/{id}", update)
app.Delete("/posts/{id}", destroy)
```

`Get`、`Post`、`Put`、`Patch`、`Delete` 和 `Options` 为各自的方法添加路由，`Any` 则添加一条接收所有方法的路由。`Handle(method, path, h)` 以字符串形式接收方法，其中 `""` 表示所有方法。`Get` 路由也会响应 HEAD 请求。`Query` 添加一条 `QUERY` 方法的路由：这种请求和 GET 一样安全，只是数据放在请求体中，Inertia 的客户端就用它发送大到放不进查询字符串的搜索；这样的页面也接收 GET，那是它自己的另一条路由（见[页面](../pages.md#a-page-a-query-renders)）。

路径是 `ServeMux` 的模式。`{id}` 是一个路径段：`/posts/{id}` 匹配 `/posts/42`，`c.Param("id")` 为 `"42"`。放在末尾的 `{path...}` 是路径的其余部分：`/files/{path...}` 匹配 `/files/docs/a.txt`，`c.Param("path")` 为 `"docs/a.txt"`。两条路由都匹配一个请求时，更具体的那条胜出：`/posts/latest` 胜过 `/posts/{id}`。

路径是精确匹配的。`/posts` 就是 `/posts`，不包括它下面的任何路径；`/` 只是首页。按 `ServeMux` 本身的规则，以斜杠结尾的模式会让它匹配该路径下的所有路径，所以 tug 会给这样的模式加上 `{$}`：`/tags/` 变成 `/tags/{$}`，只匹配 `/tags/` 本身。要匹配某个路径下的所有内容，就让它以 `{name...}` 通配符结尾。`app.Any("/{path...}", h)` 匹配其他路由都不匹配的所有请求，`app.Get("/{path...}", h)` 则匹配所有 GET 请求，其他方法会得到 405。

没有路由匹配的请求，会以下面三种方式之一得到回应：

- 如果它的路径以斜杠结尾，而去掉这个斜杠后有路由会匹配这个请求，它就会以 307 重定向过去，查询字符串也一并带上，因为 `/posts/?page=2` 多半是一个指向 `/posts?page=2` 的链接。对于路径以斜杠结尾的路由，`ServeMux` 的做法正好相反：`/tags` 会得到一个指向 `/tags/` 的 307。
- 如果有路由以其他方法匹配它的路径，就是 405，并带有一个列出这些方法的 `Allow` 响应头，例如 `GET, HEAD, POST`。
- 否则就是 404。

405 和 404 会以 `*tug.HTTPError` 的形式交给 `ErrorHandler`，所以它们看起来和应用的其他错误一样：对 API 客户端是 JSON，对浏览器则是错误页面（如果应用有的话）。

写错的地方会在出错的那次调用处 panic，这样它们会在应用启动时就让应用停下来，而不是以后才暴露出来：不以 `/` 开头的路由路径或路由组前缀、`ServeMux` 无法解析的模式（例如 `/posts/{id`），以及与之前添加的路由冲突的路由。两条路由匹配相同的请求时就会冲突，例如 `/posts/{slug}` 和 `/posts/{id}`；两条路由都匹配某个请求，却没有哪一条更具体时也会冲突：`Any("/posts/latest", h)` 与 `Get("/posts/{id}", h)` 冲突，因为一条的路径更具体，另一条的方法更具体。

第一个请求会把路由和中间件固定下来，`Serve` 启动时也会：此后再添加路由、路由组、中间件或路由名字都会 panic。tug 正是在这时把每条路由的中间件组装起来的，所以路由组在添加路由之后调用的 `Use`，依然会包住这些路由。

`tug routes` 按路径列出应用的路由：每条路由的方法、名字、它接收的结构体、应用中添加它的那一行代码，以及那一行中写的处理函数，例如 `a.guestsOnly(a.login)`（见[命令行工具](../cli.md#tug-routes)）。

## 命名路由

```go
app.Get("/posts/{id}", show).Name("posts.show")
app.Get("/files/{path...}", file).Name("files")

path, err := app.URL("posts.show", 42)           // "/posts/42"
path, err = app.URL("files", "docs/read me.txt") // "/files/docs/read%20me.txt"
```

`Name` 为路由命名，这样它的路径就可以生成出来，而不必手写。一个名字只属于一条路由：给第二条路由起同样的名字会 panic。

`App.URL(name, params...)` 按顺序用 `params` 填充路由的通配符，每个值都用 `fmt.Sprint` 写出并转义；`{name...}` 通配符会保留其值中的斜杠。名字不属于任何路由、值太少或太多，或者 `{name}` 通配符的值为空时，它返回错误。在处理函数中，`c.URL` 以同样的方式生成路径，`examples/api` 就是这样生成 `Location` 响应头的；`c.RedirectRoute` 则重定向到这样的路径：处理表单的处理函数通常以 `return c.RedirectRoute("posts.show", post.ID)` 结尾。

`tug gen` 还会把命名路由写成 TypeScript，并提供一个在前端生成相同路径的 `route()`：`route('posts.show', { id: 42 })`。见 [TypeScript](../typescript.md)。

`Takes` 用一个值说明命名路由的处理函数绑定的是什么，`tug gen` 据此为这条路由的表单生成类型；处理函数外面包了一层包装函数时，`tug gen` 自己是看不出来的：

```go
app.Post("/posts", createPost).Name("posts.store").Takes(PostInput{})
```

路由要先有名字，才能声明它接收的输入，而且输入必须是结构体：否则 `Takes` 会 panic。如果处理函数绑定的结构体含有请求体字段，却不是它的路由所声明的那个，`Bind` 会让它以 500 失败，这样 `Takes` 就不会在无人察觉的情况下与处理函数脱节。见 [TypeScript](../typescript.md#forms)。

### 绝对链接与签名链接

```go
cfg := tug.ConfigFromEnv() // APP_URL，即应用的地址，如 https://example.com
cfg.Keys = keys            // session.KeysFromEnv 从 APP_KEY 读取的密钥
app := tug.New(cfg)

app.Get("/invitations/{id}", tug.Signed(acceptInvitation)).Name("invitations.accept")

link, err := app.AbsoluteURL("posts.show", 42) // "https://example.com/posts/42"
link, err = app.SignedURL("invitations.accept", time.Now().Add(72*time.Hour), invite.ID)
// "https://example.com/invitations/7?expires=1790000000&signature=..."
```

应用内部的链接只需要路径，重定向和页面用的也都是路径：代理以什么协议和主机对外提供服务，不是应用该知道的。用在应用之外的链接，比如邮件、二维码或另一个服务中的链接，则是绝对链接：`AbsoluteURL(name, params...)` 就是在 `Config.URL` 后面接上命名路由的路径；`Config.URL` 是应用自己的地址，`ConfigFromEnv` 从 `APP_URL` 中读取它。它绝不取自请求的 `Host`，因为 `Host` 可以是任何网站，用它生成的链接可能把读者带到任何地方。没有 `Config.URL` 时，它会返回一个错误，提示设置 `APP_URL`。`tug dev` 会把它设为自己显示的应用地址，除非 `.env` 中指定了别的地址。

`SignedURL(name, expires, params...)` 是一个在过期之前只有应用自己才能生成的绝对链接：它的查询字符串中有 `expires`，即一个 Unix 时间，还有 `signature`，即对链接的路径和过期时间的签名，所用的密钥由 `Config.Keys` 中的第一个密钥专门为签名链接派生而来。`tug.Signed(h)` 包装一个只有这种链接才能到达的处理函数：其他任何请求都会成为交给 `ErrorHandler` 的 403；应用生成的链接已经过期时，消息是“this link has expired”，其余情况则是“this link isn't valid”，包括路径、过期时间或签名的任何地方被改动过的链接，以及查询字符串中还带有其他任何内容的链接，因为 `Bind` 会把这些内容交给处理函数。它和 `tug.Limit` 一样是一个包装函数，所以 Inertia 的访问会得到错误页面。

检查链接时会逐一尝试每个密钥，所以用一个已经移到 `APP_PREVIOUS_KEYS` 的密钥生成的链接，在这个密钥被删掉之前都有效。每个链接都会过期；需要多年有效的链接，比如退订链接，就给它多年的有效期。在过期之前，无论被打开多少次，它都有效：只应发生一次的事情，比如接受邀请，要由应用自己记录。`c.AbsoluteURL` 和 `c.SignedURL` 在处理函数中生成同样的链接；后台任务没有请求，就用 `*tug.App` 生成它们，认证脚手架的邮件就是这样做的。

## 路由组与中间件

```go
app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

admin := app.Group("/admin", requireAdmin)
admin.Get("/", dashboard).Name("admin")        // /admin
admin.Get("/users", users).Name("admin.users") // /admin/users
admin.Post("/users/{id}/ban", ban, audit)      // 先 requireAdmin，再 audit

account := app.Group("", requireLogin) // 没有前缀：只有中间件
account.Get("/settings", settings)
```

`Group(prefix, mw...)` 返回一个 `*tug.Router`，用于添加该前缀下的路由，前缀以 `/` 开头。路由组自己的页面，即它的 `/`，就是前缀本身：`/admin`，而不是 `/admin/`。路由组可以嵌套，它们的前缀和中间件会逐层叠加。

中间件就是 net/http 自己的形式 `func(http.Handler) http.Handler`，tug 把它命名为 `tug.Middleware`，所以为 net/http 编写的中间件可以直接使用。用 `app.Use` 加在 App 上时，它包住每个请求，包括没有路由匹配的请求，所以它也能看到那些重定向、405 和 404，适合用来记录日志和从 panic 中恢复。作为 `Group` 的参数，或用路由组的 `Use` 加在路由组上时，它包住该组的路由，包括在调用 `Use` 之前添加的路由，但不包括该前缀下没有路由匹配的请求。作为 `Get`、`Post` 等方法的最后几个参数加在路由上时，它只包住那一条路由。

请求从外到内依次经过它们，每一层中的中间件按添加的顺序执行：

1. App 的中间件。
2. 会话中间件，在设置了 `Config.Session` 时。
3. Inertia 中间件，在设置了 `Config.Inertia` 时。
4. 路由所在各个路由组的中间件，最外层路由组的在前。
5. 路由自己的中间件，然后是处理函数。

App 的中间件位于其他各层的外面，所以它能看到每个请求，以及最终发出的每个响应：`Logger` 记录的是客户端实际收到的状态码。它也在会话出现之前运行：在那里，`session.From` 什么也找不到。会话中间件位于 Inertia 中间件的外面，这样当浏览器用的是旧版本的前端构建、Inertia 中间件要求重新加载时，flash 数据能一直保留到重新加载之后。路由组和路由的中间件在这两者里面运行，所以它们可以读取会话，检查用户是否已登录的中间件就要这样做；它们发出的重定向也会像处理函数的重定向一样，为 Inertia 的客户端做修正：PUT 之后的 302 会变成 303。因此，需要会话的中间件要放在路由组上，哪怕是前缀为空的路由组，而不是放在 App 上。

`tug.WrapHandler` 把一个 `http.Handler`（例如文件服务器）放到路由上。它自己负责回应：它的 404 是它自己的，而不是 `ErrorHandler` 的。

```go
app.Get("/static/{path...}", tug.WrapHandler(http.StripPrefix("/static", http.FileServerFS(static))))
```

### 响应了请求的路由

```go
app.Use(func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		route := tug.RouteOf(r) // 处理函数运行之后，就是 "GET /posts/{id}"
		// ...
	})
})
```

`tug.RouteOf(r)` 是响应了 `r` 的路由，写法与它的 `String` 相同：添加时的方法和路径，例如 `GET /posts/{id}`；对于接收任意方法的路由，则是 `ANY /files/{path...}`。位于路由器外面的 App 中间件，在处理函数运行之后读取它，作为请求指标的标签：这个标签的取值和应用的路由一样多，而请求路径的取值则和应用的文章一样多（见[指标](../deployment.md#metrics)）；`Logger` 也会记录它。路由一被匹配就算作在响应请求，所以它所在路由组的中间件发出的重定向，比如重定向到登录页，也算这条路由的。没有路由响应的请求，即 404、405，或者重定向到去掉末尾斜杠的路径的请求，得到的是 `""`。

有自己中间件的 App，会在每个请求进来时，在它的上下文中为路由留出一个位置，由路由器填写，无论中间的中间件为请求做了多少份副本。在路由器内部，处理函数中的 `RouteOf(c.Request())` 读取的就是它；在没有中间件的 App 中，不会留出这个位置，读取的则是 `ServeMux` 保存在请求上的模式。

### `middleware` 包

`middleware` 包有八个中间件，每个都是普通的 `func(http.Handler) http.Handler`，可以用于任何路由器。上面 `app.Use` 中的顺序就是常用的顺序：`RequestID` 放在最前面，这样每一行日志都带有请求 ID；`Logger` 放在 `Recover` 之前，这样它记录的是 `Recover` 把 panic 变成的那个 500。在代理之后时，`TrustProxies` 放在所有这些中间件之前。`Headers` 和 `CSP` 放在 `Recover` 之后；`CORS` 用于被其他网站的页面调用的 API，要放在 `CSRF` 之前。脚手架中就是这样排列的：

```go
app.Use(
	middleware.TrustProxies(strings.Split(os.Getenv("TRUSTED_PROXIES"), ",")...),
	middleware.RequestID(), middleware.Logger(), middleware.Recover(),
	middleware.Headers(middleware.HeadersConfig{HSTS: strings.HasPrefix(cfg.URL, "https://")}),
	middleware.CSP(middleware.CSPConfig{ReportPath: "/csp-reports", DevServer: assets.DevServer, StyleNonce: true}),
	middleware.CSRF(),
)
```

- `TrustProxies(proxies...)` 让经由应用的代理（例如负载均衡器）到达的请求，在 `RemoteAddr` 中拿到发出它的客户端的地址，而原本那里是代理的地址。见[客户端地址](#客户端地址)。
- `RequestID()` 给每个请求一个 ID：如果请求带来的 `X-Request-ID`（前面的代理可能会设置它）简短且只含普通字符（最多 64 个，由字母、数字和 `-_.:+/=` 组成），就用它，否则生成一个新的随机 ID。这个 ID 会放回响应的 `X-Request-ID` 中，并放进请求的上下文，`middleware.RequestIDFrom(ctx)` 可以在那里找到它；通过带有 `middleware.CarryRequestID` 的队列，请求推送的任务也会带上它（见[后台任务](../jobs.md#what-a-job-carries)）。
- `Logger()` 通过 `slog.Default()` 为每个请求记录一行日志：方法、路径、状态码、大小和耗时；有路由响应它时，还有它的 `route`（即上文的 `tug.RouteOf`）；`RequestID` 在它之前运行过时，还有它的 `request_id`。5xx 以 Error 级别记录，4xx 以 Warn 级别记录，其余以 Info 级别记录。记录的路径不带查询字符串，因为查询字符串中可能带有令牌。
- `Recover()` 用 500 回应 panic，并连同调用栈一起记录下来。tug 本身已经会从处理函数的 panic 中恢复，并把它们交给 `ErrorHandler`；`Recover` 用于其余情况，例如中间件中的 panic，因为中间件运行在处理函数之外。已经开始发送的响应会保持原样。
- `CSRF(trustedOrigins...)` 以纯文本的 403 拒绝浏览器从其他源发来的请求，GET、HEAD 和 OPTIONS 请求除外，这些请求绝不应该改变任何东西。它就是 net/http 的 `CrossOriginProtection`：读取浏览器发送的 `Sec-Fetch-Site` 请求头，没有这个请求头时比较 `Origin` 和 `Host`，所以不需要在表单里放令牌。两个请求头都没有的请求（例如来自 curl 的请求）会通过，来自受信任源（例如 `"https://admin.example.com"`）的请求也会通过。如果受信任源其实不是一个源，例如缺少协议的 `admin.example.com`，`CSRF` 会 panic，这样写错的设置会让应用在启动时就停下来。路径形式的条目，例如 `"/api/"`，是一个 `ServeMux` 模式，匹配它的请求不经检查直接通过：这适用于接收令牌、从不使用会话 cookie 的路由，令牌是其他网站的页面无法借用的，认证脚手架的 API 路由就是这样。见[表单与会话](../forms.md)。
- `CORS(origins...)` 允许指定网站的页面从浏览器中调用应用，例如 `"https://app.example.com"`，或者用 `"*"` 表示任意网站，就像其他网站的页面调用 API 那样。来自这些网站的请求会得到 `Access-Control-Allow-Origin`；浏览器的预检请求，即事先询问的 `OPTIONS` 请求，会在任何路由之前得到一个 204，并附上它所询问的方法和请求头，因为 API 的路由没有自己的 `OPTIONS`。来自其他网站的请求按原样通过，但它的浏览器不会把响应交给发出请求的页面。凭据，即应用的 cookie，永远不被允许：被其他网站的页面调用的 API 接收令牌，令牌由页面自己发送。`Retry-After` 会暴露给页面，供限流的 429 使用。空白的源会被跳过，不是源的条目会 panic，和 `CSRF` 的受信任源一样。
- `Headers(cfg)` 规定浏览器可以如何对待每个响应：`X-Content-Type-Options: nosniff`、`Referrer-Policy: strict-origin-when-cross-origin`、`Cross-Origin-Opener-Policy: same-origin` 和 `X-Frame-Options: SAMEORIGIN`；一个关闭强大功能（例如摄像头）的 `Permissions-Policy`，`Permissions` 允许的功能除外；以及设置了 `HSTS` 时，为期一年的 `Strict-Transport-Security`。需要其他值的处理函数可以自己设置。遇到无法写进响应头的功能或允许列表时，它会 panic。
- `CSP(cfg)` 发送一个 Content-Security-Policy：只运行带有为该响应生成的 nonce 的脚本及其加载的内容，并且只允许页面加载应用自己的资源。`middleware.NonceFrom(ctx)` 读取这个 nonce，`inertia` 包会把它作为 `.Nonce` 交给根模板。`ReportOnly` 把策略作为 `Content-Security-Policy-Report-Only` 发送；`ReportPath` 是浏览器报告其拦截内容的地址，`CSP` 会自己回应这些报告并记入日志；`Sources` 向策略的指令中添加来源；`DevServer` 放行 Vite 的开发服务器；`StyleNonce` 让 `<style>` 也带上 nonce。遇到无法写进响应头的来源或路径时，它会 panic。见[部署](../deployment.md#security-headers)。

### 客户端地址

```go
app.Use(middleware.TrustProxies("10.0.0.0/8"), middleware.RequestID(), middleware.Logger())

func search(c *tug.Ctx) error {
	slog.Info("a search", "from", c.IP()) // "203.0.113.9"，是客户端的地址，而不是负载均衡器的
	...
}
```

`c.IP()` 是请求来源的地址，不带端口。在代理之后，比如负载均衡器、CDN 或平台的路由器之后，这个地址就是代理的，所有客户端都从它而来：按地址限流时，会把它们全部算作一个。`middleware.TrustProxies(proxies...)` 指定应用信任的代理，每个代理是一个地址或地址范围，如 `10.0.0.5` 或 `10.0.0.0/8`；来自这些代理的请求，会在 `RemoteAddr` 中拿到客户端的地址，`c.IP()` 以及其他为 net/http 编写的代码都在那里读取它。脚手架从 `TRUSTED_PROXIES` 中读取以逗号分隔的代理，没有设置时不信任任何代理。

每个代理都会把它看到的地址加到 `X-Forwarded-For` 的末尾，所以要从这个请求头的末尾往前读，越过指定的代理，直到第一个不是代理的地址：就代理所能判断的而言，那就是客户端。它前面的内容是客户端自己写的，可能是任何东西；所以像图省事的做法那样从开头读这个请求头，就会让任何人都能自己挑选限流时统计的地址。来自非代理地址的请求保留它自己的地址，不管它的请求头怎么写。

`*` 信任任何连接上来的一方，而且只信任它：客户端就是这个代理加上的地址。它适用于这样的平台：平台的代理没有应用能够指定的地址，而且除了这个代理，没有任何东西能连到应用。其他东西也能连到的应用，要指定它的代理：用 `*` 时，任何连接上来的一方都能自己挑选自己的地址。代理既不是地址也不是地址范围时，例如是主机名时，`TrustProxies` 会 panic，这样写错的设置会让应用在启动时就停下来，而不是让它谁也不信任。

它只读取地址，不读取 `X-Forwarded-Proto` 或 `X-Forwarded-Host`：应用的链接来自 `APP_URL`，它的 cookie 是否为 `Secure` 由 `session.Config.Secure` 决定，代理则会把 `Host` 原样传过来（见[部署](../deployment.md#behind-a-proxy)）。

### 为路由限流

```go
searches := &auth.Throttle{Name: "searches", Max: 30, Window: time.Minute}
app.Get("/search", tug.Limit(searches, (*tug.Ctx).IP, search)).Name("search")
```

`tug.Limit(limiter, key, handler)` 为每个请求计一次尝试，按函数从请求生成的键分别计数；超出限额的请求不会到达处理函数：它会像 404 一样，成为交给 `ErrorHandler` 的 429，带有 `Retry-After`，即需要等待的秒数（向上取整），消息是“too many requests: wait 30 seconds, and try again”。所以 Inertia 的访问会得到错误页面，API 的客户端则得到 JSON。限流器的错误，比如负责计数的数据库宕机时，会被当作处理函数返回的错误。

它是包在处理函数外面的包装函数，和认证脚手架的 `usersOnly` 一样，而不是中间件：中间件在处理函数之前回应，没有 `Ctx`，只能自己写出一个响应，而 Inertia 的访问会把这样的响应显示在模态框中。限流器可以是任何带有 `Try` 方法的东西，即 `tug.Limiter`，`auth.Throttle` 就是一个（见[账户](../auth.md#throttle)）：它在内存中时，计数只属于本进程；带有 `Store` 时，计数由应用的所有实例共享。

键由应用根据请求生成：可以是请求来源的地址 `c.IP()`，在代理之后需要配合 `TrustProxies` 使用（见[客户端地址](#客户端地址)）；也可以是用户的 ID，用于按账户限流。同一个限流器用在多条路由上时，会把这些路由合在一起计数，除非键中注明了是哪条路由。

## 处理函数与 `Ctx`

```go
func show(c *tug.Ctx) error {
	id := c.Param("id")   // 在 "/posts/{id}" 上，/posts/42 得到 "42"
	tab := c.Query("tab") // ?tab=comments 得到 "comments"
	return c.String(http.StatusOK, "post "+id+", tab "+tab)
}
```

处理函数是一个 `tug.HandlerFunc`，即 `func(c *tug.Ctx) error`。它通过 `c` 写出响应，或者返回一个错误，交给 `ErrorHandler` 回应：处理函数只说明出了什么问题，从不自己写错误页面。`Ctx` 属于它的请求，所以不要在处理函数返回之后继续持有它，比处理函数活得更久的 goroutine 就会这样。

| 方法          | 返回 |
|---------------|---------|
| `Request()`   | `*http.Request`。 |
| `Response()`  | `http.ResponseWriter`，用于设置响应头，或者手动写出响应。 |
| `Context()`   | 请求的上下文，客户端离开时它会被取消。 |
| `Param(name)` | 路径通配符 `{name}` 的值。 |
| `Query(name)` | 查询参数 `name` 的第一个值。 |
| `IP()`        | 请求来源的地址，不带端口：在 `TrustProxies` 指定的代理之后，就是客户端的地址。 |
| `Locale()`    | 请求的语言，例如 `"vi"`：应用为它选定的语言，没有时是浏览器的语言，再没有时是应用的默认语言。`c.T` 和 `c.Choice` 用这种语言显示文字（见[多语言](../languages.md)）。 |
| `Written()`   | 响应是否已经开始。开始之后，它的状态码和响应头就不能再改了。 |

下面这些响应方法会设置状态码和 `Content-Type`，并写出响应体。每个都返回一个错误，所以处理函数可以以 `return c.JSON(...)` 结尾。

| 方法                         | 写出 |
|------------------------------|--------|
| `JSON(code, v)`              | 以 JSON 写出 `v`。`encoding/json` 无法编码的值是一个错误，会在写出任何内容之前返回。 |
| `String(code, s)`            | 以纯文本写出 `s`。 |
| `HTML(code, html)`           | 把 `html` 作为页面原样写出：其中来自用户的任何内容都必须已经转义。 |
| `Blob(code, contentType, b)` | 以给定的内容类型写出 `b`。 |
| `NoContent(code)`            | 只有状态码、没有响应体，例如 204。 |

`c.Redirect(to)` 把客户端送往另一个 URL：GET 或 HEAD 之后用 302 Found，其他请求之后用 303 See Other。303 会让浏览器和 Inertia 在 PUT、PATCH 或 DELETE 之后改用 GET 跟随重定向，而 302 可能会重复原来的方法。`c.RedirectRoute(name, params...)` 重定向到一个命名路由；`c.RedirectBack()` 按 `Referer` 重定向回请求所来自的页面，前提是那是本应用的页面，否则重定向到 `/`，因为 `Referer` 可以是任何网站。它适用于出现在多个页面上的表单，表单从哪个页面发出就回到哪个页面，认证脚手架的“重新发送链接”就是这样。

`Ctx` 还有更多用于页面的方法，例如 `Inertia` 和 `Location`，见[页面](../pages.md)；以及用于表单的方法，例如 `BindValid`、`Session` 和 `Flash`，见[表单与会话](../forms.md)。

### 文件与下载

```go
app.Get("/terms", func(c *tug.Ctx) error {
	return c.File("legal/terms.pdf") // 在浏览器中显示，PDF 一般都是这样
})

app.Get("/invoices/{id}", func(c *tug.Ctx) error {
	pdf, err := a.invoicePDF(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Download("invoice-"+c.Param("id")+".pdf", bytes.NewReader(pdf))
})
```

- `c.File(path)` 发送应用的一个文件，按它的类型显示：PDF 显示为 PDF，HTML 显示为页面。它由 `http.ServeContent` 发送，支持范围请求，所以中断的下载可以从停下的地方继续；还支持 `If-Modified-Since`，供浏览器缓存使用。不存在的文件或目录，会成为交给 `ErrorHandler` 的 404。
- `path` 来自应用，绝不能来自请求。`c.File("reports/" + c.Param("name"))` 会在收到对 `/reports/..%2Fapp.db` 的请求时发出 `app.db`，因为路径的一个段可以带有写成 `%2F` 的斜杠。`c.FileFS(fsys, name)` 发送一个 `fs.FS` 中的文件，例如 `os.DirFS("reports")`，或者 `os.Root` 的 `FS`（它连符号链接也限制在内部）；在这样的文件系统中，会跑到外面去的名字是不存在的，即 404。嵌入的文件也是这样发送的。
- `c.Download(name, content)` 把 `content`（一个 `io.Reader`）作为要保存为 `name` 的文件发送：浏览器会保存它，而不是显示它。名字无论怎么写，比如用越南语写、带引号或者带换行符，都能放进 `Content-Disposition`，其中的换行符也无法结束这个响应头；名字中最后一个 `/` 或 `\` 之前的部分会被去掉，因为浏览器保存的是名字，而不是路径。它的类型由名字的扩展名决定，否则由它开头的字节决定。可以 seek 的内容，比如文件或 `bytes.Reader`，支持范围请求，文件还会带上它的时间，以支持 `If-Modified-Since`；其他内容，比如来自另一个服务的响应，则边读边发。关闭它是处理函数的事。
- 别人上传的文件，要么通过它所在磁盘的路由发送（见[文件](../files.md#links)），这个路由会按文件字节的实际类型发送它；要么用 `Download`，以上传时的名字发送：`File` 会把 HTML 显示成应用自己的页面。

### 流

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

`c.Stream(contentType, write)` 在 `write` 生成响应体的同时把它发送出去，适用于太长而无法整个保存在内存中、边读边生成的响应体：比如把所有文章写成 CSV，查询返回一篇就写一行。`c.StreamDownload(name, contentType, write)` 把它作为要保存的文件发送，命名方式与 `Download` 相同。每次写入都会立即 flush，发送给客户端，所以边收边读的客户端（比如逐行读取的 `fetch`）能逐一收到；大量的小写入由写入方自己缓冲，`csv.Writer` 就是这样做的。

`write` 在第一次写入之前返回的错误，就是处理函数的错误，和其他任何错误一样交给 `ErrorHandler`。响应体一旦开始发送，就没有错误页面可显示了：错误会记录到日志中，连接会被切断，于是浏览器会提示下载失败，否则它会把半个文件当作完整的文件保存下来。流需要多久就持续多久，因为服务器没有为响应设置超时；应用关闭时会等待它，最多等 `ShutdownTimeout`，就像对待任何请求一样。

### 事件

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

`c.Events(fn)` 发送服务器发送事件（server-sent events），页面用浏览器的 `EventSource` 读取它们（见[页面](../pages.md#downloads-and-events)）：比如导入的进度，或者页面应该显示的变化。`fn` 逐个发送事件，每个事件是一个 `tug.Event`：它的 `Name`，页面监听的就是这个名字；它的 `ID`；以及它的 `Data`，以 JSON 发送，页面用 `JSON.parse` 读取。带换行符的名字或 ID，或者 JSON 无法表示的数据，都会成为 `send` 的错误，不会被发送。

- 流持续的时间与 `fn` 相同。客户端离开时，以及应用关闭时，`fn` 的上下文都会结束，后者是因为 `Serve` 要等待正在处理的请求，而流会拖住它；上下文结束后，`send` 就会失败。
- 流结束时（包括因应用关闭而结束），`EventSource` 会重新连接到一个正在运行的实例，并在 `Last-Event-ID` 中发送最后一个事件的 ID，`c.Request().Header` 中就有它，应用可以从那里接着发。已经等到所需内容的页面，会关闭它的 `EventSource`。
- 安静的流每 20 秒发送一条注释，浏览器会忽略它；这样，应用前面那些会关闭一分钟内毫无数据的连接的代理，就不会关闭这个流。流带有 `Cache-Control: no-cache` 和 `X-Accel-Buffering: no`，所以 nginx 不会把事件扣下不发。
- `fn` 的错误会记录到日志中，因为此时响应已经开始；客户端离开或应用关闭都不算错误。
- 事件只属于本实例：一个实例上的页面，收不到另一个实例上的事件。`broadcast` 包会把事件发给关注某个频道的每个页面，无论页面连在哪个实例上（见[广播](../broadcasting.md)）。
- 页面的实时 props 借助 tug gen 写出的传输层，按路径关注一条事件路由；它们指定的事件到来时，客户端会重新加载它们（见[页面](../pages.md#live-props)）。

## 请求绑定

```go
type UpdatePost struct {
	ID    int64    `path:"id"`     // "/posts/{id}" 中的 {id}
	Draft bool     `query:"draft"` // ?draft=1
	Title string   `json:"title"`  // 请求体，JSON 或表单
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

`c.Bind(&in)` 用请求填充一个结构体。每个字段的标签说明它的值从哪里来：

| 标签           | 来源 |
|----------------|------|
| `path:"id"`    | 路径通配符 `{id}`。 |
| `query:"page"` | 查询字符串。 |
| `json:"title"` | JSON 请求体，通过 `encoding/json` 读取。在表单中，没有 `form` 标签时，它就是字段的键。 |
| `form:"title"` | 表单请求体，urlencoded 或 multipart 格式。 |

请求体按它的 `Content-Type` 读取。JSON，即 `application/json` 或任何 `+json` 类型，通过 `encoding/json` 读取。表单，即 `application/x-www-form-urlencoded` 或 `multipart/form-data`，按字段的 `form` 标签填充字段，没有时按 `json` 标签中的名字，再没有时按字段名。`form:"-"` 把字段排除在表单之外，对于没有 `form` 标签的字段，`json:"-"` 也起同样的作用。其他任何类型的请求体都会得到 415。

先绑定请求体，再绑定查询字符串，最后绑定路径，每一步都会在自己有值的地方覆盖前一步。所以 URL 优先，请求体无法改变 URL 中的 `{id}`。但对于 URL 中没有值的 `query` 或 `path` 字段，请求体仍然可以填充：`examples/api` 用 `` ID int64 `path:"id" json:"-"` `` 让请求体碰不到它的 ID。

在查询字符串或表单中，重复出现或以 `[]` 结尾的键会填充切片：`tags=a&tags=b`，或 `tags[]=a&tags[]=b`。空值不会改动它的字段，因为空的输入框表示没有值，而不是零。multipart 表单中的文件会填入类型为 `*multipart.FileHeader` 的字段，多个文件则填入 `[]*multipart.FileHeader`；留空的文件输入框会作为一个没有名字的文件发送，它的字段保持为 nil。最多 32 MiB 的文件内容保存在内存中，其余的放在临时文件中，net/http 会在请求结束后删除它们。Inertia 的客户端会把带有文件的表单作为 multipart 表单发送：列表的各项放在 `tags[]` 下，true 和 false 写成 `1` 和 `0`，这些都能绑定；嵌套对象的值则放在 `user[name]` 下，这些无法绑定：所以带文件的表单要让它的字段保持扁平。见[文件](../files.md)。

来自路径、查询字符串和表单的值，可以填充字符串、布尔值、整数、无符号整数、浮点数、`[]byte`、`time.Time`、任何带有 `UnmarshalText` 方法的类型（例如 `netip.Addr`），以及这些类型的指针和切片。布尔值接受 `1`、`true`、`on` 或 `yes`，以及 `0`、`false`、`off` 或 `no`，所以复选框的 `on` 可以绑定。时间接受 RFC 3339，或者 HTML 的 `date` 和 `datetime-local` 输入框发送的格式，按 UTC 解释。没有标签的嵌入结构体，它的字段会作为外层结构体自己的字段绑定，就像 `encoding/json` 提升它们那样。类型为 `Bind` 无法填充的字段（例如 map），是程序的错误，而不是客户端的错误：有值传给它时，`Bind` 返回一个普通错误，即 500。

Inertia 的 `<Form>` 以 JSON 发送表单，每个值都是字符串，与浏览器的 `FormData` 中一样：勾选的复选框是 `"on"`，数字输入框是 `"42"`，日期输入框是 `"2026-09-25"`，留空的输入框是 `""`。对于布尔值、数字或 `time.Time`，`encoding/json` 一个都不接受，所以无法解码的 JSON 请求体会被重新读取一次，其中的这些字符串会像表单中的值那样解析：`"on"` 是 `true`，`"42"` 是 `42`，日期按 UTC 解释，`""` 不改动它的字段，在列表中则会被略去。这适用于任意深度的字段，包括嵌套的结构体、列表和 map 中的字段，键填充哪个字段，按 `encoding/json` 自己的规则来确定。仍然无法解析的字符串，还是原来的错误：“age must be a whole number”。能按原样解码的请求体，比如 API 客户端发送的 `true` 和 `42`，就完全按 `encoding/json` 的方式绑定；而自己读取 JSON 或文本的字段（例如 `netip.Addr`），或者带有 `json:",string"` 标签的字段，会拿到原样传来的字符串。

无法解析的值会得到 400，消息中会指出是哪个字段：“age must be a whole number”，来自 JSON 请求体时则是“author.age must be a whole number”。这个错误是一个包装了 `*BindError` 的 `*HTTPError`。它后面的字段仍会继续绑定，返回的是第一个这样的错误。无法解析的路径值是 404，无论还有什么别的问题，因为 `/posts/abc` 是一个不存在的页面。完全无法解析的 JSON 是 400，即“invalid JSON”；超过 `Config.BodyLimit` 的请求体是 413。

处理函数可以多次绑定，比如先读取 `{id}` 找到文章、再绑定表单的处理函数：JSON 请求体在第一次读取之后会被保留下来。

`c.BindValid(&in)` 像 `Bind` 一样绑定，然后检查结构体的 `validate` 标签，无法解析的值会成为表单的错误之一，而不是 400。见[表单与会话](../forms.md)。

## 错误

```go
func show(c *tug.Ctx) error {
	post, err := db.FindPost(c.Context(), c.Param("id"))
	if errors.Is(err, db.ErrNotFound) {
		return tug.NewHTTPError(http.StatusNotFound, "post not found")
	}
	if err != nil {
		return err // 500，详细信息在日志中
	}
	return c.JSON(http.StatusOK, post)
}
```

处理函数的错误会交给应用的 `ErrorHandler`，由它转换成响应。`tug.NewHTTPError(code, message...)` 返回一个 `*HTTPError`，由它决定状态码；没有消息时，它显示状态码的文本，所以 `NewHTTPError(http.StatusNotFound)` 是一个显示“Not Found”的 404。`HTTPError` 有三个字段。`Message` 会显示给客户端，所以要用对方能理解的话说明出了什么问题。`Err` 是原因，是给日志看的：遇到服务器错误时它会被记录下来，并且只有 `Debug` 会显示它。

```go
return &tug.HTTPError{Code: http.StatusBadGateway, Message: "the payment service didn't answer", Err: err}
```

错误链中任何位置的 `*HTTPError` 都算数，所以 `fmt.Errorf("loading post: %w", tug.NewHTTPError(http.StatusNotFound))` 仍然是 404。另有两种类型会到达 `ErrorHandler`：一种是 `*BindError`，`Bind` 把它放在 `*HTTPError` 中返回，带有 `Field`、`Reason`（“must be a whole number”）和解析错误 `Err`；另一种是 `*PanicError`，即应用从处理函数中恢复的 panic，带有 `Value` 和 `Stack`。以 `http.ErrAbortHandler` 引发的 panic，即 net/http 有意丢弃响应的方式，不会被恢复。

`DefaultErrorHandler` 是这样回应它们的：

- `*HTTPError` 决定状态码和消息。通过 `StatusCode() int` 方法说明自己状态码的错误也是如此，比如 `auth` 包的拒绝（见[授权](../authorization.md#a-no-is-a-403)）：状态码低于 500 时，消息是它自己的话；500 及以上时，则是状态码的文本，因为它的话未必是说给客户端听的。其他任何错误都是显示“Internal Server Error”的 500。
- 500 及以上的错误会通过 `slog.Default()` 记录为“request failed”，带有方法、路径和错误，以及 panic 的调用栈。开启 `Debug` 时，响应中也会显示它们：见[调试时](#调试时)。
- 当请求的 `Accept` 请求头把 JSON 放在首位时（API 客户端就是这样），响应体是 JSON，即 `{"message":"post not found"}`；否则是纯文本。
- 响应开始发送之后出现的错误无法再改变它：错误会被记录到日志中，响应则按开始时的样子发出。
- `BindValid` 的 `validate.Errors` 会回到表单，或者以 422 返回给 API 客户端。见[表单与会话](../forms.md)。
- 设置了 `Config.ErrorPage` 时，浏览器和 Inertia 的客户端看到的错误是一个 Inertia 页面，除非 `Debug` 正在显示服务器错误的详细信息。见[页面](../pages.md)。

你自己的 `ErrorHandler` 会收到所有这些错误，以及没有路由匹配的请求的 404 和 405，它们都是 `*HTTPError`。处理属于你自己的错误，把其余的交给 `DefaultErrorHandler`：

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

自己写出响应的 `ErrorHandler` 要先检查 `c.Written()`：响应一旦开始发送，就只剩下日志了。

### 调试时

开启 `Debug` 时（`APP_DEBUG=true` 会开启它，`tug new` 写出的 `.env` 中就有这一项），`DefaultErrorHandler` 会用它所知道的关于服务器错误的一切来回应，而不是只说“Internal Server Error”。浏览器会得到一个关于这个错误的页面，Inertia 的客户端也一样，它会把这个页面显示在模态框中，盖在这次访问离开的页面上面：

- **错误本身**，以及它包装的每个错误，连同各自的 Go 类型：`fmt.Errorf("loading post: %w", err)` 是一个 `*fmt.wrapError`，接着是 `err`；`errors.Join` 连接起来的各个错误，则各自再往里一层。
- **panic 的调用栈**，从引发 panic 的那一帧开始：应用的栈帧是展开的，每一帧都带着周围的几行源码，并标出它自己的那一行；tug、标准库和应用依赖的栈帧则折叠在它们之间。
- **响应了请求的路由**：它的名字、它的处理函数，以及应用中添加它的那几行代码，例如 `app.Get("/posts/{id}", a.show)`。处理函数返回的错误没有调用栈，所以从这里就能看出它来自哪里。
- **请求本身**：它的方法、URL、路由的值、它的 ID 和它的请求头，其中 `Cookie`、`Authorization` 以及查询字符串中的令牌和密码都显示为 `[REDACTED]`，与 Inertia 的 DevTools 保存它们的方式相同。

把 JSON 放在首位的客户端，会以 JSON 形式得到同样的内容，即 `{"message", "errors": [{"type", "message"}], "stack": [{"function", "file", "line"}], "route"}`；不接受 HTML 的客户端（例如 curl）则会以文本形式得到错误和 panic 的调用栈。

`APP_EDITOR` 会把每个栈帧的文件变成一个链接，在编辑器中打开该文件，并定位到对应的行：可以是 `vscode`、`cursor`、`zed`、`goland` 或 `sublime`，也可以是编辑器自己的、含有 `{file}` 和 `{line}` 的链接，例如 `myeditor://open?file={file}&line={line}`。

这个页面不运行任何脚本：Inertia 的模态框是在这次访问离开的那个页面的 Content-Security-Policy 之下显示它的，而那个页面的 nonce 并不是这个错误响应的 nonce。它从构建应用的地方读取应用的源码，`tug dev` 下就是这样；文件不在那里的栈帧（例如用 `-trimpath` 构建时）会显示出来，但不带源码行。部署的应用要关闭 `Debug`，因为这个页面会显示应用的源码及其请求的请求头。

## 日志

tug 通过 `slog.Default()` 记录日志，但从不设置它：用什么处理器、什么格式、什么级别，都由应用决定。比如要输出 JSON 格式的日志行，就在 `main` 中、`Run` 之前设置它：

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
```

`Run` 和 `Serve` 会记录带有地址的“listening”以及“shutting down”，`http.Server` 自己的错误也由它们以 Warn 级别记录下来；但失败的 TLS 握手以 Debug 级别记录，因为它们大多是客户端造成的：扫描器，或者中途放弃的客户端；应用为自己的某个域名握手时拿不到证书，则是一条警告：“no certificate for a handshake”。`letsencrypt` 包会在应用启动时记录每个域名的证书：“a certificate is ready”，或者以 Error 级别记录“couldn't get a certificate”。`DefaultErrorHandler` 会为服务器错误记录“request failed”。在 `middleware` 包中，`Logger` 为每个请求记录一行“request”，`Recover` 记录“panic”。关于某个请求的日志行，会带着该请求的上下文记录，所以应用自己的 `slog.Handler` 可以把 `middleware.RequestIDFrom(ctx)` 加进去。`queue` 包会记录失败的任务，带有它的种类和 ID，以及它从推送它的请求中带来的内容，其中包括那个请求的 ID（见[后台任务](../jobs.md#what-a-job-carries)）。
