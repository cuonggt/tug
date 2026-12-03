<!-- translated from docs/ssr.md at 2767eb62b806 -->

# 服务端渲染

没有它时，首次访问拿到的是页面对象和一个空的 `<div id="app">`，页面要等浏览器加载完脚本并把它渲染出来才会显示。使用服务端渲染时，页面的 HTML 已经在响应里了：搜索引擎和链接预览能读到它，页面在它的脚本运行之前就能显示。随后浏览器会对它进行水合，也就是 React 所说的接管自己在别处渲染出的 HTML，从此之后，应用就和平常一样了。

Inertia 在服务端用的是同样的组件，React、Vue 或 Svelte 的组件，并用 JavaScript 渲染它们，所以它需要 Node：tug 把 Node 作为一个单独的进程运行在应用旁边。它是可选的，没有在服务端渲染的页面，比如没有 Node 时，就会像不使用服务端渲染那样在浏览器中渲染。

## 开启它

```sh
tug new -ssr blog          # 或者：tug new -auth -ssr blog
```

用 `-ssr` 创建的应用，除了其余内容之外还有：

- `resources/js/ssr.tsx`，Vue 和 Svelte 中则是 `ssr.ts`：服务端的应用，也就是 Inertia 的 SSR 服务器。它和浏览器中的应用 `app.tsx` 一样，用每个应用都有的 `resources/js/inertia.tsx` 中的 `createApp` 创建应用。Vue 的那个交给它的是 Vue 自己的 `renderToString`，来自 `vue/server-renderer`；Svelte 的那个交给它的是 Svelte 自己的 `render`，来自 `svelte/server`；而 React 的那个用的是 `react-dom/server` 的。
- `vite.config.ts` 中的 `@inertiajs/vite`，它通过开发服务器渲染页面，并用 `vite build --ssr` 构建 `ssr.tsx`：`npm run build` 会运行这两次构建。
- `main.go` 中，从 `ssr/build` 嵌入的 SSR 构建产物、作为 `inertia.Config.SSR` 的一个 `ssr.Gateway`，以及运行 Node 的 `app.Go(server.Run)`。
- 一个镜像中带有 Node 的 `Dockerfile`。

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

## 页面是怎么渲染的

首次访问照常渲染出页面对象，并把它以 JSON 形式交给 `Config.SSR`，后者的回答就是页面的 head 和 body。body，即页面对象，以及含有页面 HTML 的 `<div id="app" data-server-rendered="true">`，放在 `{{ .Inertia }}` 的位置；head，即页面的 `<title>`、它的 `<Head>` 中的标签，以及它的处理函数交给它的 head，放在 `{{ .InertiaHead }}` 的位置。来自 Inertia 客户端的访问，比如点击链接之后的那次访问，拿到的是 JSON，和不使用 SSR 时一样：只有首次访问才在服务端渲染。

网关会这样渲染页面：

- Vite 的开发服务器运行期间，通过它来渲染，`tug dev` 下就是这样：`@inertiajs/vite` 在 `/__inertia_ssr` 上用源码回应，所以页面会随源码的改动而跟着变；
- 否则通过 Node，`ssr.Server` 会用 SSR 构建产物把它运行在应用旁边；
- 或者通过 `SSR_URL`，即一个在应用之外单独运行的 SSR 服务器，比如带着自己的 `SSR_PORT` 运行的 `node ssr/build/ssr.mjs`，此时应用自己不运行任何 Node。

没有任何东西能渲染页面时，比如还没有构建产物、没有 Node，或者 Node 正在重新启动，页面就改在浏览器中渲染，和不使用 SSR 时一样。这一点只在应用启动时说一次，不会每个页面都说一遍。在服务端渲染失败的页面，或者渲染超过两秒的页面，同样在浏览器中渲染，失败则连同 Inertia 的提示一起记入日志：

```
2026/09/26 16:37:20 WARN inertia: a page wasn't rendered on the server, so it renders in the browser component=Dashboard err="ssr: window is not defined, at resources/js/pages/Dashboard.tsx:12:3. The global window object doesn't exist in Node.js. Wrap browser-specific code in a onMounted/useEffect/onMount lifecycle hook, or check \"typeof window !== 'undefined'\" before using it."
```

`inertia.WithoutSSR(ctx)` 让某一个请求的页面在浏览器中渲染，适用于用不上 SSR 的页面：比如登录之后才能看到的页面，搜索引擎看不到它们。

## 应用旁边的 Node

`ssr.Server.Run` 把 SSR 构建产物写进一个自己的目录，并在它上面运行 Node，`SSR_PORT` 设为 127.0.0.1 上的一个空闲端口。它的服务器开始回应 `/health` 之后，页面就在那里渲染。Node 停止时，它会重新启动它，先等一秒，再等两秒，只要它一直停止，就这样一直加到一分钟。应用关闭时，`Run` 会停止 Node，那个目录也随之消失。在 Linux 上，即使应用被杀死、来不及停止 Node，Node 也会停止。

- `SSR_NODE` 是要运行的 Node，例如 `/nodejs/bin/node`。默认为 `PATH` 上的 `node`。
- `SSR_URL` 是一个单独运行的 SSR 服务器，例如 `http://127.0.0.1:13714`：应用把页面发到那里，自己不运行任何 Node。
- `TUG_DEV` 由 `tug dev` 设置，它会把 Node 排除在外：由开发服务器渲染。

没有构建产物时，比如第一次 `tug build` 之前，或者没有 Node 时，`Run` 会说明原因并返回：应用照样提供它的页面。

## 编写能在服务端渲染的页面

组件先在 Node 中渲染，而那里没有浏览器：

- **渲染期间不要用 `window`、`document` 或 `localStorage`**，应用导入的模块的顶层也不要用：它们属于 effect 和事件处理程序，服务端不会运行这些。认证脚手架的 `app.tsx` 把只在浏览器中运行的代码，即 flash 消息的 toast 和跟随系统的外观，留在它自己这里，不放进服务端会导入的 `inertia.tsx`。
- **两边要一致。** 浏览器的首次渲染必须与服务端的 HTML 一致，否则 React 会把它丢掉，重新渲染这个页面，并在控制台中给出 #418 错误。按浏览器自己的语言或时区格式化出来的日期，与服务端的不一致；任何随机的内容，或者从浏览器中读到的内容，也是如此。认证脚手架的仪表盘用 `en-US` 和 UTC 格式化它的日期，它的外观 hook 则通过 `useSyncExternalStore` 读取 `localStorage`，后者在服务端的快照是 `'system'`，这样页面会按服务端渲染的样子水合，然后再显示浏览器中的选择。
- **head。** 页面 `<Head>` 中的标签会出现在 `{{ .InertiaHead }}` 中，它的 `<title>` 在最前面，处理函数从 Go 这边交给它的 head 也在其中，这些都是客户端的代码通过它的 `serverHead` 选项放进去的，和它在浏览器中的做法一样（见[页面的 head](pages.md#页面的-head)）：tug 自己不添加任何内容。服务端没有渲染的页面，比如 `WithoutSSR` 下的页面，或者渲染失败的页面，那里同样有来自 Go 的 head，由 tug 写出。根模板自己的 `<title>` 排在后面，供没有标题的页面使用。其中的脚本带着该响应的 nonce，因为页面的策略是在浏览器中运行它的，而 Inertia 在浏览器中会把它加进页面本身（见[安全响应头](../deployment.md#security-headers)）。

## 开发时

`tug dev` 下，由 Vite 的开发服务器用源码渲染页面，head 中带着样式表的链接，这样页面在它的脚本加载期间就不会显示成没有样式的样子。渲染失败的页面会在 Vite 的输出中说明这一点，并给出提示，然后在浏览器中渲染。`tug dev` 会给应用 `TUG_DEV=1`，所以应用自己不启动 Node。

## 构建与部署

`tug build` 运行的 `npm run build` 就是 `vite build && vite build --ssr`：后者把 `ssr.tsx` 构建到 `ssr/build`，它用到的包也一并打包在其中，所以它不需要 `node_modules` 就能运行；它不含 source map，否则二进制文件会大出好几 MB。二进制文件会像嵌入 `public/build` 那样嵌入它。

二进制文件是静态的，和不使用 SSR 时一样，但它运行的地方必须有 Node。使用 SSR 的应用，它的 `Dockerfile` 基于 `gcr.io/distroless/nodejs24-debian12`，并带有 `SSR_NODE=/nodejs/bin/node`：

```dockerfile
FROM gcr.io/distroless/nodejs24-debian12
ENV SSR_NODE=/nodejs/bin/node
COPY --from=server /server /server
...
ENTRYPOINT ["/server"]
```

`docker stop` 会停止应用，应用随即停止 Node。渲染认证脚手架的页面时，Node 在应用自身的内存之外还要占用约 45 MB。

## ssr 包

```go
type Gateway struct {
	DevServer func() string // vite.Vite 的 DevServer：开发服务器，在它运行期间
	URL       string        // 单独运行的 SSR 服务器
	Server    *Server       // 应用自己运行的 SSR 服务器
	Timeout   time.Duration // 渲染一个页面的时限；默认 2 秒
}

type Server struct {
	Bundle fs.FS  // `vite build --ssr` 的构建产物
	Entry  string // 其中启动服务器的那个文件；默认为 "ssr.mjs"
	Node   string // 默认为 PATH 上的 "node"
}
```

`Gateway` 是一个 `inertia.Renderer`，而 `inertia.Config.SSR` 只接受这个：

```go
type Renderer interface {
	Render(ctx context.Context, page []byte) (inertia.Rendered, error)
}
```

既没有 body 也没有错误的 `Rendered`，表示它没有渲染这个页面，这个页面会在浏览器中渲染，不留下任何说明；返回错误时，错误会记入日志，页面同样在浏览器中渲染。`inertia` 包并不知道那边是 Node。

## 还没有的东西

- **流式发送**，即一边渲染一边把页面发出去：Inertia 的 SSR 不是这样的。它的服务器用适配器的 `renderToString` 渲染整个页面，然后用一个 JSON 对象回应，其中是 head 的标签和 body，也就是 `inertia.Rendered` 所保存的内容。要一段一段地把页面发出去，就需要 tug 自己的 Node 服务器来取代 Inertia 的，而且每个前端各要一个；还要放弃两样东西：head 的标签，它们要在所属的 body 之前发出；以及回退到浏览器渲染，它要求渲染是整个失败的。页面的 props 本来就在页面对象中，所以流式发送没有什么可等的。
- **应用之下运行多个 Node**：tug 只运行一个。首次访问多到一个 Node 撑不住的应用，可以在 `resources/js/ssr.tsx` 中为 `createServer` 设置 `cluster: true`，此时 Inertia 自己的服务器会为每个 CPU fork 出一个 worker，这些 worker 共用它的端口；这不需要 tug 做什么，因为它运行的那个进程会成为主进程，由各个 worker 在 `SSR_PORT` 上回应。但有两点要先知道：worker 死掉时，Inertia 不会重新启动它，而 tug 只在服务器启动时问一次它的健康状况，之后就不再问了，所以 worker 池变小了也无人察觉，而停止的单个 Node 是会被重新启动的；另外，SIGTERM、它的五秒钟，以及 Linux 上随应用一起死掉这件事，都只到达主进程，所以可能会有 worker 被遗留下来，占着下次运行无法使用的端口。`SSR_URL` 是另一条路：一个单独运行的服务器，或者一个地址后面的若干个服务器，由运行它们的那个东西负责启动和停止。无论哪条路，只有首次访问才在服务端渲染，而渲染器跟不上，意味着页面会在 `Timeout` 时改在浏览器中渲染，而不是失败。
