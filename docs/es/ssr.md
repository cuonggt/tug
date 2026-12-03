<!-- translated from docs/ssr.md at 2767eb62b806 -->

# Renderizado en el servidor

Sin él, una primera visita recibe el objeto de la página y un
`<div id="app">` vacío, y la página se ve en cuanto el navegador ha cargado
los scripts y la ha renderizado. Con el renderizado en el servidor, el HTML
de la página ya viene en la respuesta: los buscadores y las vistas previas
de los enlaces lo leen, y la página se ve antes de que se ejecuten sus
scripts. El navegador la hidrata después, que es como llama React a hacerse
cargo de un HTML que renderizó en otro sitio, y a partir de ahí la
aplicación es la de siempre.

Inertia renderiza las páginas en el servidor con los mismos componentes, los
de React, los de Vue o los de Svelte, en JavaScript, así que necesita Node:
tug lo ejecuta junto a la aplicación, como un proceso propio. Es opcional, y
una página que no se renderiza en el servidor, como cuando Node no está ahí,
se renderiza en el navegador igual que lo haría sin él.

## Activarlo

```sh
tug new -ssr blog          # o: tug new -auth -ssr blog
```

Una aplicación creada con `-ssr` tiene, además de todo lo demás:

- `resources/js/ssr.tsx`, o `ssr.ts` en Vue y en Svelte: la aplicación en el
  servidor, el servidor de SSR de Inertia. Como `app.tsx`, la aplicación en
  el navegador, monta la aplicación con el `createApp` de
  `resources/js/inertia.tsx`, que tienen todas las aplicaciones. El de Vue
  le pasa el `renderToString` de Vue, de `vue/server-renderer`, y el de
  Svelte, el `render` de Svelte, de `svelte/server`, donde el de React tiene
  el de `react-dom/server`.
- `@inertiajs/vite` en `vite.config.ts`, que renderiza las páginas a través
  del servidor de desarrollo y compila `ssr.tsx` con `vite build --ssr`:
  `npm run build` ejecuta las dos compilaciones.
- En `main.go`, la compilación de SSR incrustada desde `ssr/build`, un
  `ssr.Gateway` como `inertia.Config.SSR`, y `app.Go(server.Run)`, que
  ejecuta Node.
- Un `Dockerfile` cuya imagen tiene Node.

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

## Cómo se renderiza una página

Una primera visita renderiza el objeto de la página como siempre, y se lo
pasa, como JSON, a `Config.SSR`, cuya respuesta es el head y el body de la
página. El body, el objeto de la página y el
`<div id="app" data-server-rendered="true">` con el HTML de la página
dentro, va donde está `{{ .Inertia }}`, y el head, el `<title>` de la página
y las etiquetas de su `<Head>`, y el head que le dio su handler, donde está
`{{ .InertiaHead }}`. Una visita del cliente de Inertia, como la que viene
después de hacer clic en un enlace, recibe JSON, como sin SSR: solo las
primeras visitas se renderizan en el servidor.

La pasarela renderiza una página:

- a través del servidor de desarrollo de Vite, mientras está en marcha, como
  con `tug dev`: `@inertiajs/vite` responde en `/__inertia_ssr`, a partir
  del código fuente, así que una página lo sigue a medida que cambia;
- si no, a través del Node que `ssr.Server` ejecuta junto a la aplicación a
  partir de la compilación de SSR;
- o a través de `SSR_URL`, un servidor de SSR que se ejecuta aparte de la
  aplicación, como `node ssr/build/ssr.mjs` con su propio `SSR_PORT`, en
  cuyo caso la aplicación no ejecuta ningún Node propio.

En su lugar, una página se renderiza en el navegador, igual que lo haría sin
SSR, cuando no hay nada que la renderice: todavía no hay compilación, no hay
Node, o hay un Node que está arrancando de nuevo. Eso se dice una vez,
cuando arranca la aplicación, no en cada página. Una página que falla en el
servidor, o que tarda más de dos segundos, se renderiza también en el
navegador, y el fallo se registra, con la pista que da Inertia:

```
2026/09/26 16:37:20 WARN inertia: a page wasn't rendered on the server, so it renders in the browser component=Dashboard err="ssr: window is not defined, at resources/js/pages/Dashboard.tsx:12:3. The global window object doesn't exist in Node.js. Wrap browser-specific code in a onMounted/useEffect/onMount lifecycle hook, or check \"typeof window !== 'undefined'\" before using it."
```

`inertia.WithoutSSR(ctx)` renderiza en el navegador la página de una
petición, para las páginas que no ganan nada con SSR: las que están detrás
de un inicio de sesión, por ejemplo, que no ve ningún buscador.

## Node junto a la aplicación

`ssr.Server.Run` escribe la compilación de SSR en un directorio propio y
ejecuta Node sobre él, con `SSR_PORT` definida como un puerto libre de
127.0.0.1. En cuanto su servidor responde en `/health`, las páginas se
renderizan ahí. Si Node se detiene, arranca de nuevo, al cabo de un segundo,
luego de dos, y así hasta un minuto mientras siga deteniéndose. Cuando la
aplicación se apaga, `Run` detiene Node, y el directorio desaparece. En
Linux, Node se detiene incluso cuando matan la aplicación, que entonces no
puede detenerlo.

- `SSR_NODE` es el Node que hay que ejecutar, como `/nodejs/bin/node`. Por
  defecto, el `node` que está en el `PATH`.
- `SSR_URL` es un servidor de SSR que se ejecuta aparte, como
  `http://127.0.0.1:13714`: la aplicación le envía las páginas y no ejecuta
  ninguno propio.
- `TUG_DEV`, que define `tug dev`, deja Node fuera: renderiza el servidor de
  desarrollo.

Sin una compilación, como antes del primer `tug build`, o sin Node, `Run`
dice por qué y termina: la aplicación sirve sus páginas igualmente.

## Escribir páginas que se renderizan en el servidor

Un componente se renderiza primero en Node, que no tiene navegador:

- **Nada de `window`, `document` ni `localStorage` mientras se renderiza**,
  ni en el nivel superior de un módulo que la aplicación importa: su sitio
  son los efectos y los manejadores de eventos, que el servidor no ejecuta.
  El `app.tsx` del kit de inicio de autenticación deja fuera de
  `inertia.tsx`, que es el que importa el servidor, el código que es solo
  del navegador: los toasts de los mensajes flash y la apariencia que sigue
  a la del sistema.
- **Lo mismo en los dos lados.** El primer renderizado del navegador tiene
  que coincidir con el HTML del servidor, o React lo descarta y renderiza la
  página de nuevo, con el error #418 en la consola. Una fecha formateada en
  el idioma o en la zona horaria del propio navegador no es la del servidor,
  y tampoco lo es nada que sea aleatorio o que se lea del navegador. El
  panel de control del kit de inicio de autenticación formatea su fecha en
  `en-US` y en UTC, y su hook de la apariencia lee `localStorage` a través
  de `useSyncExternalStore`, cuya instantánea en el servidor es `'system'`,
  así que la página se hidrata tal como la renderizó el servidor y después
  muestra lo que ha elegido el navegador.
- **El head.** Las etiquetas del `<Head>` de una página vienen en
  `{{ .InertiaHead }}`, su `<title>` primero, y también el head que le dio
  su handler desde Go, que es el código del cliente el que lo pone ahí con
  su opción `serverHead`, como lo hace en el navegador
  ([El head de una página](pages.md#el-head-de-una-página)): tug no añade
  ninguno propio. Una página que el servidor no renderizó, como una que va
  con `WithoutSSR`, o cuyo renderizado falló, tiene ahí igualmente el head
  que viene de Go, tal como lo escribe tug. El `<title>` de la propia
  plantilla raíz viene después, para una página que no tiene ninguno. Un
  script que esté entre ellos lleva el nonce de la respuesta, ya que la
  política de la página es la que lo ejecuta en el navegador, donde Inertia
  lo añade a la propia página
  ([Cabeceras de seguridad](../deployment.md#security-headers)).

## Desarrollo

Con `tug dev`, es el servidor de desarrollo de Vite el que renderiza las
páginas, a partir del código fuente, con los enlaces de las hojas de estilo
en el head, así que una página no se ve sin estilos mientras cargan sus
scripts. Una página que no llega a renderizarse lo dice en la salida de
Vite, con una pista, y se renderiza en el navegador. `tug dev` le da a la
aplicación `TUG_DEV=1`, así que no arranca ningún Node propio.

## Compilar y desplegar

`npm run build`, que es lo que ejecuta `tug build`, es
`vite build && vite build --ssr`: la segunda compila `ssr.tsx` en
`ssr/build`, con sus paquetes dentro, para que funcione sin `node_modules`,
y sin source maps, que harían el binario megabytes más grande. El binario
incrusta esa compilación, igual que incrusta `public/build`.

El binario es estático, como sin SSR, pero Node tiene que estar donde se
ejecute. El `Dockerfile` de una aplicación con SSR está sobre
`gcr.io/distroless/nodejs24-debian12`, con `SSR_NODE=/nodejs/bin/node`:

```dockerfile
FROM gcr.io/distroless/nodejs24-debian12
ENV SSR_NODE=/nodejs/bin/node
COPY --from=server /server /server
...
ENTRYPOINT ["/server"]
```

Un `docker stop` detiene la aplicación, que detiene Node. Node ocupa unos
45 MB de memoria además de los de la propia aplicación, renderizando las
páginas del kit de inicio de autenticación.

## El paquete ssr

```go
type Gateway struct {
	DevServer func() string // el DevServer de vite.Vite: el servidor de desarrollo, mientras está en marcha
	URL       string        // un servidor de SSR que se ejecuta aparte
	Server    *Server       // el servidor de SSR que ejecuta la propia aplicación
	Timeout   time.Duration // para que se renderice una página; por defecto, 2 segundos
}

type Server struct {
	Bundle fs.FS  // lo que compiló `vite build --ssr`
	Entry  string // el archivo de dentro que arranca el servidor; por defecto, "ssr.mjs"
	Node   string // por defecto, "node", en el PATH
}
```

`Gateway` es un `inertia.Renderer`, que es lo único que acepta
`inertia.Config.SSR`:

```go
type Renderer interface {
	Render(ctx context.Context, page []byte) (inertia.Rendered, error)
}
```

Un `Rendered` sin body y sin error es una página que no renderizó, que se
renderiza en el navegador sin decir nada; un error se registra, y la página
se renderiza también en el navegador. El paquete `inertia` no tiene ni idea
de que al otro lado haya Node.

## Lo que todavía no hay

- **El streaming**, una página que se envía a medida que se renderiza: el
  SSR de Inertia no es eso. Su servidor renderiza la página con el
  `renderToString` del adaptador y responde con un único objeto JSON, las
  etiquetas del head y el body, que es lo que lleva un `inertia.Rendered`.
  Enviar una página a trozos necesitaría un servidor de Node propio de tug,
  uno por cada frontend, en lugar del de Inertia, y renunciaría tanto a las
  etiquetas del head, que salen antes del body al que pertenecen, como a
  recurrir al navegador, que necesita que un renderizado que falla falle
  entero. Las props de una página ya están en el objeto de la página, así
  que un stream no tendría nada que esperar.
- **Más de un Node debajo de la aplicación**: tug ejecuta uno. Una
  aplicación a la que un solo Node se le quede corto para sus primeras
  visitas puede definir el `cluster: true` de `createServer` en
  `resources/js/ssr.tsx`, donde el propio servidor de Inertia crea un worker
  por CPU, que comparten su puerto; tug no necesita nada para eso, ya que el
  proceso que ejecuta pasa a ser el primario y los workers responden en
  `SSR_PORT`. Dos cosas que conviene saber antes: Inertia no arranca de
  nuevo un worker cuando muere, y tug le pregunta al servidor por su salud
  cuando arranca y nunca más, así que un conjunto de procesos que se reduce
  pasa desapercibido, donde un único Node que se detiene se arranca de
  nuevo; y el SIGTERM, sus cinco segundos y lo de morir con la aplicación en
  Linux llegan solo al primario, así que un worker puede quedarse atrás, en
  un puerto que la siguiente ejecución no podrá tomar. `SSR_URL` es la otra
  manera: un servidor que se ejecuta aparte, o varios detrás de una misma
  dirección, arrancados y detenidos por lo que sea que los ejecute. De una
  manera o de la otra, solo las primeras visitas se renderizan en el
  servidor, y un renderizador que no da abasto significa una página
  renderizada en el navegador al llegar al `Timeout`, no un fallo.
