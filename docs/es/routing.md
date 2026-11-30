<!-- translated from docs/routing.md at aeb025b11239 -->

# Enrutamiento

Una aplicación es una `tug.App`: su configuración, sus rutas y los
middleware que las rodean. El enrutamiento es el `ServeMux` de net/http,
los middleware tienen la forma propia de net/http, y un handler recibe un
`*tug.Ctx` y devuelve un error:

```go
func main() {
	app := tug.New() // ADDR o PORT, APP_DEBUG y APP_URL, del entorno
	app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

	app.Get("/posts/{id}", showPost).Name("posts.show")

	if err := app.Run(); err != nil { // hasta SIGINT o SIGTERM
		log.Fatal(err)
	}
}
```

Una aplicación creada con `tug new` tiene la misma forma, con páginas:
consulta [getting-started.md](getting-started.md) y
[pages.md](../pages.md). [`examples/api`](../../examples/api/main.go) es
una API JSON completa.

## La aplicación

`tug.New()` devuelve una `App`, con su `Config` leído del entorno por
`tug.ConfigFromEnv`. Un `Config` que se le pasa se usa tal cual, así que
parte de `ConfigFromEnv` para conservar lo que dice el entorno:

```go
cfg := tug.ConfigFromEnv()
cfg.ShutdownTimeout = 30 * time.Second
app := tug.New(cfg)
```

Cada campo tiene un valor por defecto, así que el valor cero de `Config`
funciona:

| Campo             | Por defecto           | Qué es |
|-------------------|-----------------------|--------|
| `Addr`            | `":8080"`, o con `TLS`, `":443"` | Dónde escucha `Run`, salvo que systemd le pase los sockets de una unidad `.socket`. Consulta [Reinicios](../deployment.md#restarts). |
| `TLS`             | ninguno: HTTP sin cifrar | Hace que `Run` sirva HTTPS por sí mismo, con certificados de archivos o de Let's Encrypt, y junto a él HTTP sin cifrar, que envía cada petición a HTTPS. Consulta [HTTPS servido por la propia aplicación](../deployment.md#https-on-its-own). |
| `Debug`           | `false`               | Muestra un error del servidor con sus detalles: una página del error, la pila de un panic con el código fuente de la aplicación alrededor, la ruta que respondió y la petición. Es para desarrollo: en producción, su sitio es solo el log. Consulta [Durante la depuración](#durante-la-depuración). |
| `Editor`          | ninguno               | El editor en el que la página de `Debug` abre el archivo de un frame: `vscode`, `cursor`, `zed`, `goland` o `sublime`, o un enlace con `{file}` y `{line}`. |
| `ErrorHandler`    | `DefaultErrorHandler` | Responde a los errores que devuelven los handlers, y a los 404 y 405 de las peticiones que no acepta ninguna ruta. Consulta [Errores](#errores). |
| `BodyLimit`       | 32 MiB                | El cuerpo de petición más grande que lee `Bind`; uno mayor es un 413. |
| `ShutdownTimeout` | 10 segundos           | Cuánto espera `Run` a las peticiones en curso después de SIGINT o SIGTERM. |
| `Inertia`         | ninguno               | Renderiza las páginas de la aplicación. Consulta [pages.md](../pages.md). |
| `ErrorPage`       | ninguno               | La página de Inertia con la que se muestran los errores. Consulta [pages.md](../pages.md). |
| `Session`         | ninguno               | Guarda la sesión de cada visitante, que lleva los datos flash y los errores de validación a la página siguiente. Consulta [forms.md](../forms.md). |
| `URL`             | ninguno               | La dirección propia de la aplicación, como `https://example.com`, con la que empiezan los enlaces que salen de la aplicación. Consulta [Enlaces absolutos y firmados](#enlaces-absolutos-y-firmados). |
| `Keys`            | ninguno               | Las claves de la aplicación, que firman los enlaces que crea `SignedURL`. |
| `Lang`            | ninguno: inglés       | Los idiomas de la aplicación, en los que se dicen los textos de tug y los de `c.T`. Consulta [Idiomas](../languages.md). |
| `Locale`          | ninguno               | El idioma que la aplicación ha elegido para una petición, como el de un usuario, antes que el `Accept-Language` del navegador. Consulta [Idiomas](../languages.md#the-requests-language). |
| `DevTools`        | `false`               | Guarda una entrada de cada petición para las DevTools de Inertia, un panel del navegador. Es para desarrollo, como cuando `tug dev` ejecuta la aplicación. Consulta [pages.md](../pages.md#devtools). |

`ConfigFromEnv` lee `ADDR`, la dirección en la que escuchar, como
`127.0.0.1:8080`; o si no, `PORT`, que definen plataformas como Cloud Run
y Fly.io, así que `PORT=3000` es `:3000`; `APP_DEBUG`, donde `true` o `1`
activa `Debug`; `APP_URL`, la dirección de la aplicación; `TLS_CERT` y
`TLS_KEY`, los archivos de un certificado, y `HTTP_ADDR`, para `TLS`;
`APP_EDITOR`, el `Editor`; y `TUG_DEV`, que define `tug dev`, y que activa
`DevTools`. La dirección por defecto, `:8080`, escucha en todas las
interfaces. `tug.New` provoca un panic con una `URL` que no sea un esquema
y un host, ya que una `APP_URL` mal escrita debe detener la aplicación al
arrancar. [deployment.md](../deployment.md) tiene más sobre el entorno en
producción.

### `Run` y `Serve`

`app.Run()` escucha en `Addr`, devolviendo el error si no puede, y sirve
hasta que el proceso recibe SIGINT o SIGTERM. Entonces se apaga de forma
ordenada: deja de aceptar conexiones y espera hasta `ShutdownTimeout` a
las peticiones en curso. Si terminan a tiempo, devuelve nil; si no, cierra
sus conexiones y devuelve un error que lo dice. `app.Serve(ctx, ln)` hace
lo mismo con un listener propio, hasta que se cancela `ctx`, y cierra el
listener. El servidor que arranca cualquiera de los dos tiene un
`ReadHeaderTimeout` de 10 segundos, para que un cliente que envía sus
cabeceras byte a byte no pueda retener una conexión todo el tiempo que
quiera.

Con `Config.TLS`, `Run` sirve HTTPS en `Addr`, y con él HTTP/2, y HTTP sin
cifrar en `TLS.HTTPAddr`, `:80`, que envía cada petición a HTTPS, y apaga
los dos a la vez: [deployment.md](../deployment.md#https-on-its-own)
explica cómo, con certificados de Let's Encrypt mediante el paquete
`letsencrypt`. `Serve` sirve el listener que recibe tal como es: un
listener TLS sirve HTTPS, y HTTP/2 si su `tls.Config` ofrece `h2` en
`NextProtos`, que `http.Server` añade solo para `ServeTLS`.

El trabajo que no es una petición, como los workers de una cola de tareas,
se ejecuta junto al servidor con `app.Go`:

```go
app.Go(q.Run) // el de una cola de tareas: func(ctx context.Context) error
```

`Run` y `Serve` lo arrancan al empezar a servir, con un contexto que se
cancela cuando la aplicación se apaga, y esperan a que termine antes de
terminar ellos. Un error que devuelva antes de eso apaga la aplicación, y
`Run` lo devuelve, ya que una aplicación cuyas tareas se han detenido no
debe seguir como si no lo hubieran hecho. `ServeHTTP` no arranca nada, ni
tampoco `tug gen`, y `Go` provoca un panic una vez que la aplicación está
sirviendo.
[jobs.md](../jobs.md) explica la cola de tareas.

`Run` es también la forma en que `tug gen` conoce la aplicación: la
ejecuta con `TUG_GEN` definida, y `Run` escribe el TypeScript de la
aplicación en lugar de servir. Así que añade todas las rutas antes de
llamar a `Run`; lo que `main` haga antes, lo hace también para `tug gen`.
Consulta [typescript.md](../typescript.md).

Una `App` es un `http.Handler`, así que puede servirla un `http.Server`
configurado a mano, sin las señales y el apagado de `Run`. Una prueba no
necesita ningún servidor: llama a `app.ServeHTTP` con un
`httptest.NewRecorder()`, como hacen las pruebas de `examples/api`.

### Comandos

```go
app.Command("users:admin", "make a user an admin: users:admin <email>", func(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("users:admin takes the user's email")
	}
	return users.MakeAdmin(ctx, args[0])
})
```

El binario de una aplicación hace más que servir: un arreglo de sus datos,
una importación, un usuario al que hacer administrador, y el `jobs` del kit
de inicio de autenticación, que lista las tareas que fallaron.
`app.Command(name, summary, run)` añade uno, y `Run`, si recibe su nombre
como primer argumento del binario, lo ejecuta en lugar de servir, con los
argumentos que siguen al nombre y un contexto que se cancela con SIGINT o
SIGTERM, y devuelve su error, con el que se detiene `main`:

```
$ ./blog users:admin ann@example.com
$ ./blog help
Without a command, ./blog serves. Its commands:

  ./blog users:admin  make a user an admin: users:admin <email>
  ./blog help         list these commands
```

Un comando se ejecuta en la aplicación que creó `main`, con sus rutas, para
los enlaces que crea, su cola, para las tareas que encola, y su base de
datos, y necesita el mismo entorno que el servidor. No arrancan ni el
servidor ni lo que ejecuta `Go`: una tarea que encola un comando se ejecuta
en las instancias que sirven. Sus argumentos son suyos, para leerlos con el
paquete `flag` o a mano; tug no interpreta ninguno. Un nombre que no es el
de un comando es un error que remite a `help`.

Una aplicación desplegada es su binario, donde no está tug, así que sus
comandos se ejecutan con él: en un contenedor, `docker exec <container>
/server users:admin ann@example.com`. En desarrollo,
`tug run users:admin ann@example.com` ejecuta uno con el `.env` de la
aplicación, como `tug dev` ejecuta la aplicación
([CLI](../cli.md#tug-run)), y su `help` los lista como comandos de
`tug run`. Una aplicación sin comandos sirve, sean cuales sean sus
argumentos, pero con `Config.DevTools`, como con `tug dev` y `tug run`, un
argumento es siempre el de un comando, y uno que la aplicación no tiene es
un error; y con `tug gen`, `Run` escribe los tipos, sean cuales sean. El
nombre de un comando es una palabra de letras, dígitos y `:-_`, y `Command`
provoca un panic con uno que ya está ocupado, con `help`, y una vez que la
aplicación está sirviendo.

## Rutas

```go
app.Get("/posts", index)
app.Post("/posts", store)
app.Get("/posts/{id}", show)
app.Put("/posts/{id}", update)
app.Delete("/posts/{id}", destroy)
```

`Get`, `Post`, `Put`, `Patch`, `Delete` y `Options` añaden una ruta para su
método, y `Any`, una para todos los métodos. `Handle(method, path, h)`
recibe el método como string, donde `""` es todos los métodos. Una ruta
`Get` responde también a las peticiones HEAD. `Query` añade una ruta del
método `QUERY`, una petición tan segura como un GET cuyos datos van en su
cuerpo, como envía el cliente de Inertia una búsqueda demasiado grande
para una query string, cuya página acepta también un GET, en una ruta
propia ([Páginas](../pages.md#a-page-a-query-renders)).

Los paths son patrones de `ServeMux`. `{id}` es un segmento: `/posts/{id}`
acepta `/posts/42`, y `c.Param("id")` es `"42"`. `{path...}`, al final, es
el resto del path: `/files/{path...}` acepta `/files/docs/a.txt`, y
`c.Param("path")` es `"docs/a.txt"`. Cuando dos rutas aceptan una petición,
gana la más específica: `/posts/latest` frente a `/posts/{id}`.

Los paths coinciden de forma exacta. `/posts` es `/posts` y nada por debajo
de él, y `/` es solo la página de inicio. Por sí solo, un patrón que
termina en barra haría que `ServeMux` aceptara todos los paths por debajo
de él, así que tug le añade `{$}`: `/tags/` pasa a ser `/tags/{$}`, que es
solo `/tags/`. Para aceptar todo lo que hay por debajo de un path,
termínalo con un comodín `{name...}`. `app.Any("/{path...}", h)` acepta
todas las peticiones que no acepta ninguna otra ruta, y
`app.Get("/{path...}", h)`, todos los GET, lo que deja a los demás métodos
con un 405.

Una petición que no acepta ninguna ruta se responde de una de tres
maneras:

- Si su path termina en barra y una ruta aceptaría la petición sin ella, se
  redirige allí con un 307, con su query string incluida, ya que
  `/posts/?page=2` es muy probablemente un enlace a `/posts?page=2`. Para
  una ruta cuyo path termina en barra, `ServeMux` hace lo contrario:
  `/tags` recibe un 307 a `/tags/`.
- Si hay rutas que aceptan su path con otros métodos, es un 405, con una
  cabecera `Allow` que los lista, como `GET, HEAD, POST`.
- Si no, es un 404.

El 405 y el 404 van al `ErrorHandler` como `*tug.HTTPError`, así que se
ven como los demás errores de la aplicación: JSON para un cliente de una
API, y la página de error para un navegador, si la aplicación tiene una.

Los errores de programación provocan un panic en la llamada en la que se
cometen, así que detienen la aplicación al arrancar en lugar de aparecer
más tarde: un path de ruta o un prefijo de grupo que no empieza por `/`,
un patrón que `ServeMux` no sabe interpretar, como `/posts/{id`, y una
ruta que entra en conflicto con otra añadida antes. Dos rutas entran en
conflicto cuando aceptan las mismas peticiones, como `/posts/{slug}` y
`/posts/{id}`, o cuando las dos aceptan alguna petición y ninguna es más
específica: `Any("/posts/latest", h)` entra en conflicto con
`Get("/posts/{id}", h)`, ya que una tiene el path más específico y la otra
el método más específico.

La primera petición fija las rutas y los middleware, como también lo hace
`Serve` al arrancar: añadir después una ruta, un grupo, un middleware o un
nombre de ruta provoca un panic. Es entonces cuando tug monta los
middleware de cada ruta, y por eso el `Use` de un grupo después de sus
rutas también las envuelve.

`tug routes` lista las rutas de la aplicación, por path: el método de cada
una, su nombre, el struct que recibe, la línea de la aplicación que la
añadió y su handler tal como lo escribe esa línea, `a.guestsOnly(a.login)`
([La CLI](../cli.md#tug-routes)).

## Rutas con nombre

```go
app.Get("/posts/{id}", show).Name("posts.show")
app.Get("/files/{path...}", file).Name("files")

path, err := app.URL("posts.show", 42)           // "/posts/42"
path, err = app.URL("files", "docs/read me.txt") // "/files/docs/read%20me.txt"
```

`Name` da nombre a una ruta, para que su path se pueda construir en lugar
de escribirlo entero. Un nombre pertenece a una sola ruta: dar el mismo
nombre a una segunda ruta provoca un panic.

`App.URL(name, params...)` llena los comodines de la ruta con `params`, en
orden, cada uno escrito con `fmt.Sprint` y escapado; un comodín
`{name...}` conserva las barras de su valor. Devuelve un error para un
nombre que no tiene ninguna ruta, para demasiados o demasiado pocos
valores, y para un valor vacío en un comodín `{name}`. En un handler,
`c.URL` construye un path de la misma manera, como hace `examples/api` para
una cabecera `Location`, y `c.RedirectRoute` redirige a uno: el handler de
un formulario suele terminar con
`return c.RedirectRoute("posts.show", post.ID)`.

`tug gen` escribe también las rutas con nombre en TypeScript, con un
`route()` que construye los mismos paths en el frontend:
`route('posts.show', { id: 42 })`. Consulta
[typescript.md](../typescript.md).

`Takes` dice qué struct llena el handler de una ruta con nombre, con un
valor de ese struct, para que `tug gen` dé tipo a partir de él a los
formularios de la ruta, ya que, detrás de un wrapper del handler, no puede
verlo por sí mismo:

```go
app.Post("/posts", createPost).Name("posts.store").Takes(PostInput{})
```

Una ruta necesita su nombre antes de declarar lo que recibe, y lo que
recibe es un struct: si no, `Takes` provoca un panic. `Bind` hace fallar,
con un 500, a un handler que llena con campos del cuerpo un struct
distinto del que recibe su ruta, para que `Takes` no pueda desviarse de su
handler sin que se note. Consulta [typescript.md](../typescript.md#forms).

### Enlaces absolutos y firmados

```go
cfg := tug.ConfigFromEnv() // APP_URL, la dirección de la aplicación, como https://example.com
cfg.Keys = keys            // las de session.KeysFromEnv, de APP_KEY
app := tug.New(cfg)

app.Get("/invitations/{id}", tug.Signed(acceptInvitation)).Name("invitations.accept")

link, err := app.AbsoluteURL("posts.show", 42) // "https://example.com/posts/42"
link, err = app.SignedURL("invitations.accept", time.Now().Add(72*time.Hour), invite.ID)
// "https://example.com/invitations/7?expires=1790000000&signature=..."
```

Un path basta para un enlace dentro de la aplicación, y es lo que usan las
redirecciones y las páginas: la aplicación no tiene por qué saber el
esquema y el host en los que responde un proxy. Un enlace que sale de la
aplicación, en un correo, un código QR u otro servicio, es absoluto:
`AbsoluteURL(name, params...)` es el path de la ruta con nombre precedido
de `Config.URL`, la dirección propia de la aplicación, que `ConfigFromEnv`
lee de `APP_URL`. Nunca se toma del `Host` de la petición, que puede
nombrar cualquier sitio, así que un enlace creado a partir de él podría
llevar a su lector a cualquier parte. Sin `Config.URL`, es un error que
dice que se defina `APP_URL`. `tug dev` la define con la dirección en la
que muestra la aplicación, salvo que `.env` indique otra.

`SignedURL(name, expires, params...)` es un enlace absoluto que solo la
aplicación podría haber creado, hasta que caduca: su query string tiene
`expires`, un tiempo Unix, y `signature`, una firma del path del enlace y
de su caducidad, con una clave derivada de la primera de `Config.Keys`
solo para los enlaces firmados. `tug.Signed(h)` envuelve un handler al que
solo llega un enlace así: cualquier otra petición es un 403 para el
`ErrorHandler`, "this link has expired" para uno que creó la aplicación y
cuyo plazo ha pasado, y "this link isn't valid" para el resto, un enlace
cambiado en cualquier parte de su path, su caducidad o su firma, o con
cualquier otra cosa en su query string, que `Bind` le daría al handler. Es
un wrapper, como `tug.Limit`, así que una visita de Inertia recibe la
página de error.

Un enlace se comprueba con cada una de las claves, así que uno creado con
una clave que se ha movido a `APP_PREVIOUS_KEYS` funciona hasta que se
retira la clave. Todo enlace caduca, y a uno que tiene que funcionar
durante años, como un enlace para darse de baja, se le dan años. Funciona
hasta entonces, tantas veces como se siga: lo que debe ocurrir una sola
vez, como aceptar una invitación, lo tiene que anotar la aplicación.
`c.AbsoluteURL` y `c.SignedURL` crean los mismos enlaces en un handler; una
tarea, sin petición, los crea con la `*tug.App`, como hace el correo del
kit de inicio de autenticación.

## Grupos y middleware

```go
app.Use(middleware.RequestID(), middleware.Logger(), middleware.Recover(), middleware.CSRF())

admin := app.Group("/admin", requireAdmin)
admin.Get("/", dashboard).Name("admin")        // /admin
admin.Get("/users", users).Name("admin.users") // /admin/users
admin.Post("/users/{id}/ban", ban, audit)      // requireAdmin, y luego audit

account := app.Group("", requireLogin) // sin prefijo: solo el middleware
account.Get("/settings", settings)
```

`Group(prefix, mw...)` devuelve un `*tug.Router` para las rutas bajo el
prefijo, que empieza por `/`. La página propia de un grupo, su `/`, es el
propio prefijo: `/admin`, no `/admin/`. Los grupos se anidan, y sus
prefijos y middleware se suman.

Un middleware tiene la forma propia de net/http,
`func(http.Handler) http.Handler`, que en tug se llama `tug.Middleware`,
así que los middleware escritos para net/http funcionan tal cual. En la
App, con `app.Use`, envuelve todas las peticiones, también las que no
acepta ninguna ruta, así que ve también las redirecciones, los 405 y los
404, lo que viene bien para los logs y para recuperarse de los panics. En
un grupo, como argumentos de `Group` o con el `Use` del grupo, envuelve las
rutas del grupo, también las añadidas antes del `Use`, pero no una
petición bajo el prefijo que no acepta ninguna ruta. En una ruta, como
últimos argumentos de `Get`, `Post` y los demás, envuelve solo esa ruta.

Una petición los atraviesa de fuera hacia dentro, cada uno en el orden en
que se añadió:

1. Los middleware de la App.
2. El middleware de sesión, si `Config.Session` está definido.
3. El middleware de Inertia, si `Config.Inertia` está definido.
4. Los middleware de los grupos de la ruta, primero los del grupo más
   externo.
5. Los middleware propios de la ruta, y luego el handler.

Los middleware de la App están fuera de los demás, así que ven todas las
peticiones, y cada respuesta tal como sale finalmente: `Logger` registra
el estado que recibe el cliente. También se ejecutan antes de que haya una
sesión: `session.From` no encuentra nada ahí. El middleware de sesión está
fuera del de Inertia para que los datos flash sobrevivan a la recarga que
pide el middleware de Inertia cuando un navegador tiene una compilación
antigua del frontend. Los middleware de grupo y de ruta se ejecutan dentro
de ambos, así que pueden leer la sesión, como hace una comprobación de que
alguien ha iniciado sesión, y sus redirecciones se corrigen para el
cliente de Inertia igual que las de un handler: un 302 después de un PUT
pasa a ser un 303. Así que un middleware que necesita la sesión va en un
grupo, aunque sea uno con el prefijo vacío, en lugar de en la App.

`tug.WrapHandler` pone en una ruta un `http.Handler`, como un servidor de
archivos. Responde por sí mismo: sus 404 son suyos, no del `ErrorHandler`.

```go
app.Get("/static/{path...}", tug.WrapHandler(http.StripPrefix("/static", http.FileServerFS(static))))
```

### La ruta que respondió

```go
app.Use(func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		route := tug.RouteOf(r) // "GET /posts/{id}", una vez que se ha ejecutado el handler
		// ...
	})
})
```

`tug.RouteOf(r)` es la ruta que respondió a `r`, tal como la dice su
`String`: su método y su path tal como se añadieron, `GET /posts/{id}`, o
`ANY /files/{path...}` para una ruta de cualquier método. Los middleware
de la App, fuera del enrutador, la leen una vez que se ha ejecutado el
handler, como la etiqueta de las métricas de una petición, que tiene
tantos valores como rutas tiene la aplicación, mientras que su path tiene
tantos como entradas haya ([Métricas](../deployment.md#metrics)); `Logger`
la registra. Una ruta responde en cuanto coincide con la petición, así que
una redirección que envían los middleware de su grupo, para iniciar
sesión, por ejemplo, es de la ruta. Una petición a la que no respondió
ninguna ruta, un 404, un 405 o una redirección a su path sin la barra
final, tiene `""`.

Una App con middleware propios pone en el contexto de cada petición, cuando
llega, un hueco para la ruta, que el enrutador rellena, sean cuales sean
las copias de la petición que hagan los middleware intermedios. Dentro del
enrutador, el `RouteOf(c.Request())` de un handler lo lee o, en una App sin
middleware, que no crea ningún hueco, lee el patrón que `ServeMux` guarda
en la petición.

### El paquete `middleware`

El paquete `middleware` tiene ocho, cada uno un simple
`func(http.Handler) http.Handler` que funciona con cualquier enrutador. El
orden de `app.Use` de arriba es el habitual: `RequestID` primero, para que
cada línea del log lleve el ID, y `Logger` antes que `Recover`, para que un
panic se registre como el 500 que `Recover` hace de él. Detrás de un proxy,
`TrustProxies` va antes que todos. `Headers` y `CSP` van después de
`Recover`, y `CORS`, para una API a la que llaman las páginas de otro
sitio, antes de `CSRF`, como los tienen los kits de inicio:

```go
app.Use(
	middleware.TrustProxies(strings.Split(os.Getenv("TRUSTED_PROXIES"), ",")...),
	middleware.RequestID(), middleware.Logger(), middleware.Recover(),
	middleware.Headers(middleware.HeadersConfig{HSTS: strings.HasPrefix(cfg.URL, "https://")}),
	middleware.CSP(middleware.CSPConfig{ReportPath: "/csp-reports", DevServer: assets.DevServer, StyleNonce: true}),
	middleware.CSRF(),
)
```

- `TrustProxies(proxies...)` da a una petición que llegó a través de los
  proxies de la aplicación, como un balanceador de carga, la dirección del
  cliente del que vino, en `RemoteAddr`, donde tenía la del proxy.
  Consulta [La dirección del cliente](#la-dirección-del-cliente).
- `RequestID()` da a cada petición un ID: el `X-Request-ID` con el que
  llegó, ya que un proxy situado delante puede definir uno, si es corto y
  simple (hasta 64 letras, dígitos y `-_.:+/=`), o si no, uno nuevo y
  aleatorio. El ID vuelve en el `X-Request-ID` de la respuesta, y va al
  contexto de la petición, donde lo encuentra
  `middleware.RequestIDFrom(ctx)`, y lo recibe una tarea que encola la
  petición, a través de una cola que lleva `middleware.CarryRequestID`
  ([Tareas en segundo plano](../jobs.md#what-a-job-carries)).
- `Logger()` registra una línea por cada petición mediante
  `slog.Default()`: su método, path, estado, tamaño y duración, su `route`,
  si le respondió una ruta (`tug.RouteOf`, más arriba), y su `request_id`
  si antes se ejecutó `RequestID`. Un 5xx se registra con nivel Error, un
  4xx con Warn y el resto con Info. El path se registra sin su query
  string, que puede llevar tokens.
- `Recover()` responde a un panic con un 500 y lo registra con su pila. tug
  ya recupera los panics de un handler y se los pasa al `ErrorHandler`;
  `Recover` es para el resto, como un panic en un middleware, que se
  ejecuta fuera del handler. Una respuesta que ya ha empezado se deja como
  está.
- `CSRF(trustedOrigins...)` rechaza una petición que un navegador envió
  desde otro origen, con un 403 en texto plano, salvo que sea un GET, HEAD
  u OPTIONS, que nunca deben cambiar nada. Es el `CrossOriginProtection` de
  net/http, que lee la cabecera `Sec-Fetch-Site` que envían los
  navegadores, o si no, compara `Origin` con `Host`, así que no hay tokens
  que poner en los formularios. Una petición sin ninguna de las dos
  cabeceras, como una de curl, pasa, y también una de un origen de
  confianza, como `"https://admin.example.com"`. `CSRF` provoca un panic
  con un origen de confianza que no es un origen, como `admin.example.com`
  sin su esquema, para que un ajuste mal escrito detenga la aplicación al
  arrancar. Un argumento que es un path, como `"/api/"`, es un patrón de
  `ServeMux` cuyas peticiones pasan sin comprobarse: rutas que reciben un
  token, nunca la cookie de la sesión, que la página de otro sitio no puede
  tomar prestada, como las de la API del kit de inicio de autenticación.
  Consulta [forms.md](../forms.md).
- `CORS(origins...)` deja que las páginas de los sitios indicados, como
  `"https://app.example.com"`, o `"*"` para cualquiera, llamen a la
  aplicación desde el navegador, como llaman las páginas de otro sitio a
  una API. Una petición de uno de ellos recibe
  `Access-Control-Allow-Origin`, y a la petición preflight del navegador,
  un `OPTIONS` que pregunta antes, se le responde con un 204 y los métodos
  y cabeceras que pidió, antes que cualquier ruta, ya que las rutas de una
  API no tienen un `OPTIONS` propio. Una petición de otro sitio pasa tal
  como llegó, y su navegador no deja que su página vea la respuesta. Las
  credenciales, las cookies de la aplicación, nunca se permiten: una API a
  la que llaman las páginas de otro sitio recibe tokens, que una página
  envía por sí misma. Se expone `Retry-After`, para el 429 de un límite.
  Un origen en blanco se omite, y uno que no es un origen provoca un
  panic, como los de `CSRF`.
- `Headers(cfg)` dice qué puede hacer un navegador con cada respuesta:
  `X-Content-Type-Options: nosniff`, `Referrer-Policy:
  strict-origin-when-cross-origin`, `Cross-Origin-Opener-Policy:
  same-origin` y `X-Frame-Options: SAMEORIGIN`, una `Permissions-Policy`
  que desactiva las funciones potentes, como la cámara, salvo las que
  permite `Permissions`, y con `HSTS`, `Strict-Transport-Security` durante
  un año. Un handler que necesita otro valor define el suyo. Provoca un
  panic con una función o una lista de permitidos que no puede poner en la
  cabecera.
- `CSP(cfg)` envía una Content-Security-Policy, que ejecuta los scripts que
  llevan un nonce creado para la respuesta, y lo que estos cargan, y deja
  que una página cargue solo lo propio de la aplicación.
  `middleware.NonceFrom(ctx)` lee el nonce, que el paquete `inertia` pasa a
  la plantilla raíz como `.Nonce`. `ReportOnly` la envía como
  `Content-Security-Policy-Report-Only`, `ReportPath` es adonde el
  navegador informa de lo que bloquea, informes a los que `CSP` responde
  por sí mismo y que registra, `Sources` amplía sus directivas,
  `DevServer` deja entrar al servidor de desarrollo de Vite, y `StyleNonce`
  hace que un `<style>` también lleve el nonce. Provoca un panic con una
  fuente o un path que no puede poner en la cabecera. Consulta
  [deployment.md](../deployment.md#security-headers).

### La dirección del cliente

```go
app.Use(middleware.TrustProxies("10.0.0.0/8"), middleware.RequestID(), middleware.Logger())

func search(c *tug.Ctx) error {
	slog.Info("a search", "from", c.IP()) // "203.0.113.9", la del cliente, no la del balanceador de carga
	...
}
```

`c.IP()` es la dirección de la que vino una petición, sin su puerto. Detrás
de un proxy, un balanceador de carga, una CDN o el enrutador de una
plataforma, esa es la del proxy, y todos los clientes vienen de ella: un
límite por dirección los cuenta a todos como uno.
`middleware.TrustProxies(proxies...)` indica los proxies en los que confía
la aplicación, cada uno una dirección o un rango, como `10.0.0.5` o
`10.0.0.0/8`, y da a una petición de uno de ellos la dirección del
cliente, en `RemoteAddr`, donde la encuentran `c.IP()` y cualquier otra
cosa escrita para net/http. Los kits de inicio leen los proxies de
`TRUSTED_PROXIES`, separados por comas, y sin ella no confían en ninguno.

Cada proxy añade la dirección que vio al final de `X-Forwarded-For`, así
que la cabecera se lee desde el final, hacia atrás, pasando los proxies
indicados, hasta la primera dirección que no es uno de ellos: el cliente,
hasta donde pueden saber los proxies. Lo que viene antes lo escribió el
propio cliente, y podría ser cualquier cosa, y por eso leer la cabecera
desde el principio, como hace la forma fácil, deja que cualquiera elija la
dirección que cuenta un límite. Una petición de una dirección que no es un
proxy conserva la suya, digan lo que digan sus cabeceras.

`*` confía en lo que se conecte, y solo en ello: el cliente es la
dirección que añadió ese proxy. Es para una plataforma cuyo proxy no tiene
una dirección que la aplicación pueda indicar, donde nada más que el proxy
puede llegar a la aplicación. Una aplicación a la que puede llegar
cualquier otra cosa indica sus proxies: con `*`, lo que se conecte elige
su propia dirección. `TrustProxies` provoca un panic con un proxy que no
es una dirección ni un rango, como el nombre de un host, para que un
ajuste mal escrito detenga la aplicación al arrancar, en lugar de dejarla
sin confiar en nadie.

Solo lee la dirección, no `X-Forwarded-Proto` ni `X-Forwarded-Host`: los
enlaces de la aplicación son los de `APP_URL`, su cookie es `Secure` por
`session.Config.Secure`, y el proxy le pasa `Host` (consulta
[Despliegue](../deployment.md#behind-a-proxy)).

### Un límite para una ruta

```go
searches := &auth.Throttle{Name: "searches", Max: 30, Window: time.Minute}
app.Get("/search", tug.Limit(searches, (*tug.Ctx).IP, search)).Name("search")
```

`tug.Limit(limiter, key, handler)` cuenta un intento por cada petición,
según la clave que la función crea a partir de ella, y una que supera el
límite no llega al handler: es un 429 para el `ErrorHandler`, como lo es
un 404, con `Retry-After`, la espera en segundos, redondeada hacia arriba,
y "too many requests: wait 30 seconds, and try again". Así que una visita
de Inertia recibe la página de error, y el cliente de una API, JSON. Un
error del limitador, como cuando la base de datos que lleva la cuenta no
responde, es como si lo hubiera devuelto el handler.

Es un wrapper alrededor de un handler, como el `usersOnly` del kit de
inicio de autenticación, en lugar de un middleware: un middleware responde
antes que el handler, sin `Ctx`, y solo podría escribir una respuesta
propia, que una visita de Inertia muestra en un modal. El limitador es
cualquier cosa con `Try`, un `tug.Limiter`, como lo es un `auth.Throttle`
([Cuentas](../auth.md#throttle)): en memoria, con los recuentos propios de
este proceso, o con un `Store`, con recuentos que comparten todas las
instancias de la aplicación.

La clave la crea la aplicación a partir de la petición: la dirección de la
que vino, `c.IP()`, que detrás de un proxy necesita `TrustProxies`
(consulta [La dirección del cliente](#la-dirección-del-cliente)), o el ID
de un usuario, para un límite por cuenta. Un limitador usado en más de una
ruta cuenta sus peticiones juntas, salvo que la clave diga de qué ruta se
trata.

## Handlers y `Ctx`

```go
func show(c *tug.Ctx) error {
	id := c.Param("id")   // "42" para /posts/42, en "/posts/{id}"
	tab := c.Query("tab") // "comments" para ?tab=comments
	return c.String(http.StatusOK, "post "+id+", tab "+tab)
}
```

Un handler es un `tug.HandlerFunc`, `func(c *tug.Ctx) error`. Escribe su
respuesta mediante `c`, o devuelve un error, al que responde el
`ErrorHandler`: un handler dice qué ha ido mal, y nunca escribe él mismo
una página de error. Un `Ctx` pertenece a su petición, así que no lo
guardes después de que termine el handler, como haría una goroutine que
sobreviva al handler.

| Método        | Devuelve |
|---------------|----------|
| `Request()`   | El `*http.Request`. |
| `Response()`  | El `http.ResponseWriter`, para las cabeceras, o para escribir una respuesta a mano. |
| `Context()`   | El contexto de la petición, que se cancela cuando el cliente se va. |
| `Param(name)` | El valor del comodín del path `{name}`. |
| `Query(name)` | El primer valor del parámetro `name` de la query string. |
| `IP()`        | La dirección de la que vino la petición, sin su puerto: la del cliente, detrás de los proxies que indica `TrustProxies`. |
| `Locale()`    | El idioma de la petición, como `"vi"`: el que la aplicación ha elegido para ella, o si no, el del navegador, o si no, el idioma por defecto de la aplicación. `c.T` y `c.Choice` dicen textos en él ([Idiomas](../languages.md)). |
| `Written()`   | Si la respuesta ha empezado. A partir de ahí, su estado y sus cabeceras no pueden cambiar. |

Las respuestas fijan el estado y el `Content-Type`, y escriben el cuerpo.
Cada una devuelve un error, así que un handler puede terminar con
`return c.JSON(...)`.

| Método                       | Escribe |
|------------------------------|---------|
| `JSON(code, v)`              | `v` como JSON. Un valor que `encoding/json` no puede codificar es un error, que se devuelve antes de escribir nada. |
| `String(code, s)`            | `s` como texto plano. |
| `HTML(code, html)`           | `html` como una página, exactamente como se da: lo que haya en él que venga de un usuario debe estar ya escapado. |
| `Blob(code, contentType, b)` | `b`, con el tipo de contenido dado. |
| `NoContent(code)`            | Un estado sin cuerpo, como 204. |

`c.Redirect(to)` envía al cliente a otra URL: con 302 Found después de un
GET o HEAD, y 303 See Other después de cualquier otra cosa. Un 303 hace que
los navegadores, e Inertia, sigan un PUT, PATCH o DELETE con un GET, donde
un 302 puede repetir el método. `c.RedirectRoute(name, params...)` redirige
a una ruta con nombre, y `c.RedirectBack()`, a la página de la que vino la
petición, según su `Referer`, si es una página de esta aplicación, y si
no, a `/`, ya que un `Referer` puede nombrar cualquier sitio. Es para un
formulario que está en más de una página, que vuelve a aquella desde la
que se envió, como hace el "send the link again" del kit de inicio de
autenticación.

Un `Ctx` tiene más para las páginas, como `Inertia` y `Location`, en
[pages.md](../pages.md), y para los formularios, como `BindValid`,
`Session` y `Flash`, en [forms.md](../forms.md).

### Archivos y descargas

```go
app.Get("/terms", func(c *tug.Ctx) error {
	return c.File("legal/terms.pdf") // se muestra en el navegador, como se muestra un PDF
})

app.Get("/invoices/{id}", func(c *tug.Ctx) error {
	pdf, err := a.invoicePDF(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Download("invoice-"+c.Param("id")+".pdf", bytes.NewReader(pdf))
})
```

- `c.File(path)` envía uno de los archivos de la aplicación, que se muestra
  según su tipo: un PDF como un PDF, el HTML como una página. Lo envía
  `http.ServeContent`, con rangos, para que una descarga que se cortó
  continúe donde se detuvo, y con `If-Modified-Since`, para la caché del
  navegador. Un archivo que no existe, o un directorio, es un 404 para el
  `ErrorHandler`.
- `path` es de la aplicación, nunca de una petición. `c.File("reports/" +
  c.Param("name"))` enviaría `app.db` a una petición de
  `/reports/..%2Fapp.db`, ya que una parte de un path puede llevar una
  barra, como `%2F`. `c.FileFS(fsys, name)` envía un archivo de un `fs.FS`,
  como `os.DirFS("reports")`, o el `FS` de un `os.Root`, que además
  mantiene dentro los enlaces simbólicos, donde un nombre que saldría de él
  no existe: un 404. Así se envía también un archivo incrustado.
- `c.Download(name, content)` envía `content`, un `io.Reader`, como un
  archivo que guardar como `name`: el navegador lo guarda en lugar de
  mostrarlo. El nombre va en `Content-Disposition` se escriba como se
  escriba, en vietnamita, con comillas o con un salto de línea, que no
  puede terminar la cabecera, y lo que hay antes de su última `/` o `\` se
  descarta, ya que el navegador guarda un nombre, no un path. Su tipo es el
  de la extensión de su nombre, o si no, el que digan sus primeros bytes.
  El contenido con acceso aleatorio, un archivo o un `bytes.Reader`, tiene
  rangos, y un archivo, su fecha para `If-Modified-Since`; el resto del
  contenido, como una respuesta de otro servicio, se envía a medida que se
  lee. Cerrarlo le corresponde al handler.
- Un archivo que alguien subió va por la ruta de su disco
  ([Archivos](../files.md#links)), que lo envía como lo que son sus bytes,
  o por `Download`, con el nombre con el que se subió: `File` mostraría el
  HTML como una página de la aplicación.

### Streams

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

`c.Stream(contentType, write)` envía un cuerpo según lo va creando
`write`, para uno demasiado largo para retenerlo, que se crea mientras se
lee: todas las entradas en CSV, una fila cada vez, a medida que las
devuelve la consulta. `c.StreamDownload(name, contentType, write)` lo
envía como un archivo que guardar, con el nombre que le pondría
`Download`. Cada escritura va al cliente en cuanto se hace, con un flush,
así que un cliente que lee a medida que llega, un `fetch` de líneas,
recibe cada una; muchas escrituras pequeñas las acumula en un buffer quien
las hace, como hace `csv.Writer`.

Un error de `write` antes de su primera escritura es del handler, para el
`ErrorHandler`, como cualquier otro. Una vez que ha empezado el cuerpo, no
hay página de error que mostrar: el error va al log y se corta la
conexión, así que el navegador dice que la descarga falló, donde habría
guardado medio archivo como si fuera entero. Un stream tarda lo que tarde,
ya que el servidor no tiene límite de tiempo para una respuesta, y el
apagado de la aplicación lo espera, hasta `ShutdownTimeout`, como espera a
cualquier petición.

### Eventos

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

`c.Events(fn)` envía server-sent events, que una página lee con el
`EventSource` del navegador ([Páginas](../pages.md#downloads-and-events)):
el progreso de una importación, o un cambio que una página debe mostrar.
`fn` envía cada uno, un `tug.Event`: su `Name`, que escucha la página, su
`ID` y su `Data`, como JSON, que la página lee con `JSON.parse`. Un nombre
o un ID con un salto de línea, o unos datos que JSON no puede contener, es
un error de `send`, y no se envía.

- El stream dura lo que dure `fn`. El contexto de `fn` se cancela cuando el
  cliente se va, y cuando la aplicación se apaga, ya que `Serve` espera a
  las peticiones en curso, que un stream retrasaría; `send` falla una vez
  que se ha cancelado.
- Un `EventSource` vuelve a conectarse cuando termina su stream, también
  cuando termina por el apagado de la aplicación, a una instancia que esté
  en marcha, y envía el ID del último evento en `Last-Event-ID`, que tiene
  `c.Request().Header`, para que la aplicación siga desde ahí. Una página
  que ya tiene lo que esperaba cierra su `EventSource`.
- Un stream sin actividad envía un comentario cada 20 segundos, que el
  navegador pasa por alto, para que los proxies que hay delante de la
  aplicación, que cierran una conexión que pasa un minuto sin decir nada,
  no la cierren. El stream tiene `Cache-Control: no-cache`, y
  `X-Accel-Buffering: no`, para que nginx no retenga los eventos.
- El error de `fn` se registra, ya que la respuesta ha empezado; un cliente
  que se fue, o el apagado de la aplicación, no es un error.
- Los eventos son de la propia instancia: una página en una instancia no
  oye un evento que tiene otra instancia. El paquete `broadcast` envía uno
  a todas las páginas que siguen un canal, estén en la instancia que estén
  ([Difusión de eventos](../broadcasting.md)).
- Las props en vivo de una página siguen una ruta de eventos por su path,
  con el transporte que escribe tug gen, y el cliente las recarga a medida
  que llegan los eventos que nombran ([Páginas](../pages.md#live-props)).

## Binding

```go
type UpdatePost struct {
	ID    int64    `path:"id"`     // el {id} de "/posts/{id}"
	Draft bool     `query:"draft"` // ?draft=1
	Title string   `json:"title"`  // el cuerpo, JSON o un formulario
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

`c.Bind(&in)` llena un struct con la petición. Las etiquetas de cada campo
dicen de dónde viene su valor:

| Etiqueta       | De dónde |
|----------------|----------|
| `path:"id"`    | El comodín del path `{id}`. |
| `query:"page"` | La query string. |
| `json:"title"` | Un cuerpo JSON, mediante `encoding/json`. En un formulario, es la clave del campo si no hay etiqueta `form`. |
| `form:"title"` | Un cuerpo de formulario, urlencoded o multipart. |

El cuerpo se lee según su `Content-Type`. El JSON, `application/json` o
cualquier tipo `+json`, pasa por `encoding/json`. Un formulario,
`application/x-www-form-urlencoded` o `multipart/form-data`, llena un campo
según su etiqueta `form`, o si no, el nombre de su etiqueta `json`, o si
no, su nombre. `form:"-"` deja un campo fuera de un formulario, como hace
`json:"-"` con un campo sin etiqueta `form`. Un cuerpo de cualquier otro
tipo es un 415.

Primero se hace el binding del cuerpo, luego el de la query string y luego
el del path, y cada uno sobrescribe al anterior donde tiene un valor. Así
que gana la URL, y un cuerpo no puede cambiar el `{id}` que hay en ella.
Un cuerpo sí puede llenar un campo `query` o `path` para el que la URL no
tiene valor: `examples/api` mantiene un cuerpo lejos de su ID con
`` ID int64 `path:"id" json:"-"` ``.

En una query string o en un formulario, una clave que se repite, o que
termina en `[]`, llena un slice: `tags=a&tags=b`, o `tags[]=a&tags[]=b`.
Un valor vacío deja su campo como está, ya que un campo del formulario
vacío significa que no hay valor, no un cero. Los archivos de un
formulario multipart van a campos de tipo `*multipart.FileHeader`, o
`[]*multipart.FileHeader` para varios, y un campo de archivo que se deja
vacío, que se envía como un archivo sin nombre, deja su campo en nil.
Hasta 32 MiB de archivos se guardan en memoria, y el resto en archivos
temporales, que net/http elimina después de la petición. El cliente de
Inertia envía un formulario que tiene un archivo como un formulario
multipart, con los elementos de una lista bajo `tags[]`, y true y false
como `1` y `0`, que el binding lee, y los valores de un objeto anidado
bajo `user[name]`, que no lee: un formulario con un archivo mantiene sus
campos planos. Consulta [Archivos](../files.md).

Los valores del path, la query string y los formularios llenan strings,
bools, ints, uints, floats, `[]byte`, `time.Time`, cualquier tipo con un
método `UnmarshalText`, como `netip.Addr`, y punteros y slices de ellos.
Un bool acepta `1`, `true`, `on` o `yes`, y `0`, `false`, `off` o `no`, así
que el `on` de una casilla de verificación llena su campo. Un valor de
tiempo acepta RFC 3339, o lo que envían los campos `date` y
`datetime-local` de HTML, como UTC. Los campos de un struct incrustado sin
etiqueta se llenan como los del propio struct exterior, igual que los
promueve `encoding/json`. Un campo de un tipo que `Bind` no puede llenar,
como un map, es un error del programa y no del cliente: cuando llega un
valor para él, `Bind` devuelve un error simple, un 500.

El `<Form>` de Inertia envía un formulario como JSON, con todos los valores
como strings, como los tiene el `FormData` del navegador: `"on"` de una
casilla marcada, `"42"` de un campo numérico, `"2026-09-25"` de un campo de
fecha, y `""` de uno que se deja vacío. `encoding/json` no acepta ninguno
de ellos para un bool, un número o un `time.Time`, así que un cuerpo JSON
que no se puede decodificar se vuelve a leer, con cada uno de esos strings
leído como se leería el valor del formulario: `"on"` es `true`, `"42"` es
`42`, una fecha es una en UTC, y `""` deja su campo como está o, en una
lista, se omite. Eso vale para campos a cualquier profundidad, en structs,
listas y maps anidados, encontrados según las propias reglas de
`encoding/json` sobre qué campo llena una clave. Un string que aun así no
se puede interpretar es el error que era: "age must be a whole number". Un
cuerpo que se decodifica tal cual, como el `true` y el `42` de un cliente
de una API, llena el struct exactamente como lo hace `encoding/json`, y un
campo que lee su propio JSON o texto, como `netip.Addr`, o uno con la
etiqueta `json:",string"`, recibe el string tal como llegó.

Un valor que no se puede interpretar es un 400 cuyo mensaje nombra el
campo: "age must be a whole number", o "author.age must be a whole number"
de un cuerpo JSON. El error es un `*HTTPError` que envuelve un
`*BindError`. Los campos que le siguen se llenan igualmente, y el primero
de esos errores es el que se devuelve. Un valor del path que no se puede
interpretar es un 404, aunque haya otros errores, ya que `/posts/abc` es
una página que no existe. Un JSON que no se puede interpretar en absoluto
es un 400, "invalid JSON", y un cuerpo que supera `Config.BodyLimit` es un
413.

Un handler puede hacer el binding más de una vez, como uno que lee el
`{id}` para encontrar una entrada y luego lee el formulario: un cuerpo JSON
se conserva después de la primera lectura.

`c.BindValid(&in)` hace el binding como `Bind`, luego comprueba las
etiquetas `validate` del struct, y un valor que no se puede interpretar
pasa a ser uno de los errores del formulario en lugar de un 400. Consulta
[forms.md](../forms.md).

## Errores

```go
func show(c *tug.Ctx) error {
	post, err := db.FindPost(c.Context(), c.Param("id"))
	if errors.Is(err, db.ErrNotFound) {
		return tug.NewHTTPError(http.StatusNotFound, "post not found")
	}
	if err != nil {
		return err // un 500, con los detalles en el log
	}
	return c.JSON(http.StatusOK, post)
}
```

El error de un handler va al `ErrorHandler` de la aplicación, que lo
convierte en la respuesta. `tug.NewHTTPError(code, message...)` devuelve un
`*HTTPError`, que elige el estado; sin mensaje, dice el texto del estado,
así que `NewHTTPError(http.StatusNotFound)` es un 404 que dice "Not Found".
Un `HTTPError` tiene tres campos. `Message` se muestra al cliente, así que
dice qué ha ido mal en sus términos. `Err` es la causa, que es para el log:
se registra con un error del servidor, y solo lo muestra `Debug`.

```go
return &tug.HTTPError{Code: http.StatusBadGateway, Message: "the payment service didn't answer", Err: err}
```

Un `*HTTPError` en cualquier punto de la cadena de un error cuenta, así que
`fmt.Errorf("loading post: %w", tug.NewHTTPError(http.StatusNotFound))`
sigue siendo un 404. Otros dos tipos llegan al `ErrorHandler`: un
`*BindError`, que `Bind` devuelve dentro de un `*HTTPError`, con el
`Field`, el `Reason` ("must be a whole number") y el error de
interpretación, `Err`; y un `*PanicError`, el panic de un handler que
recuperó la aplicación, con su `Value` y su `Stack`. Un panic con
`http.ErrAbortHandler`, la forma que tiene net/http de descartar una
respuesta a propósito, no se recupera.

`DefaultErrorHandler` les responde así:

- Un `*HTTPError` elige el estado y el mensaje. También lo hace un error
  que dice su estado, con un método `StatusCode() int`, como la negativa
  del paquete `auth` ([Autorización](../authorization.md#a-no-is-a-403)),
  con sus propias palabras como mensaje por debajo de 500, y el texto del
  estado de 500 en adelante, ya que sus palabras pueden no ser para el
  cliente. Cualquier otra cosa es un 500 que dice "Internal Server Error".
- Los errores de 500 en adelante se registran mediante `slog.Default()`
  como "request failed", con el método, el path y el error, y la pila de
  un panic. Con `Debug` activado, la respuesta también los muestra:
  consulta [Durante la depuración](#durante-la-depuración).
- El cuerpo es JSON, `{"message":"post not found"}`, si la cabecera
  `Accept` de la petición pide JSON en primer lugar, como hacen los
  clientes de una API, y texto plano si no.
- Un error después de que la respuesta haya empezado no puede cambiarla:
  se registra, y la respuesta sale tal como empezó.
- Los `validate.Errors` de `BindValid` vuelven al formulario, o a un
  cliente de una API como un 422. Consulta [forms.md](../forms.md).
- Con `Config.ErrorPage` definido, los navegadores y el cliente de Inertia
  ven los errores como una página de Inertia, salvo que `Debug` esté
  mostrando los detalles de un error del servidor. Consulta
  [pages.md](../pages.md).

Un `ErrorHandler` propio recibe todos estos, y los 404 y 405 de las
peticiones que no acepta ninguna ruta, como `*HTTPError`. Ocúpate de los
errores que son tuyos, y pasa el resto a `DefaultErrorHandler`:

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

Uno que escribe él mismo una respuesta comprueba antes `c.Written()`: una
vez que una respuesta ha empezado, solo queda el log.

### Durante la depuración

Con `Debug` activado, como lo activa `APP_DEBUG=true`, que tiene el `.env`
de `tug new`, `DefaultErrorHandler` responde a un error del servidor con lo
que sabe de él, en lugar de "Internal Server Error". Un navegador recibe
una página con ello, y también el cliente de Inertia, que la muestra en su
modal, sobre la página de la que salió la visita:

- **El error**, y cada error que envuelve, con su tipo de Go:
  `fmt.Errorf("loading post: %w", err)` es un `*fmt.wrapError`, y luego
  `err`, y los errores que une `errors.Join` están cada uno un nivel más
  adentro.
- **La pila de un panic**, desde el frame que provocó el panic: los frames
  de la aplicación abiertos, cada uno con las líneas de su código fuente
  alrededor y la suya marcada, y los de tug, la biblioteca estándar y las
  dependencias de la aplicación plegados entre ellos.
- **La ruta que respondió**, su nombre, su handler y las líneas de la
  aplicación que la añadieron, `app.Get("/posts/{id}", a.show)`. Un error
  que devuelve un handler no tiene pila, así que eso dice de dónde vino.
- **La petición**: su método, su URL, los valores de la ruta, su ID y sus
  cabeceras, con `Cookie`, `Authorization` y los tokens y contraseñas de su
  query string como `[REDACTED]`, como los guardan las DevTools de Inertia.

Un cliente que pide JSON en primer lugar recibe lo mismo como JSON,
`{"message", "errors": [{"type", "message"}], "stack": [{"function",
"file", "line"}], "route"}`, y uno que no acepta HTML, como curl, el error
y la pila de un panic como texto.

`APP_EDITOR` convierte el archivo de cada frame en un enlace que lo abre en
el editor, en su línea: `vscode`, `cursor`, `zed`, `goland` o `sublime`, o
un enlace del editor con `{file}` y `{line}`, como
`myeditor://open?file={file}&line={line}`.

La página no ejecuta ningún script: el modal de Inertia la muestra bajo la
Content-Security-Policy de la página de la que salió la visita, cuyo nonce
no es el de la respuesta de error. Lee el código fuente de la aplicación
donde se compiló, como con `tug dev`; un frame cuyo archivo no existe, como
en una compilación con `-trimpath`, se muestra sin sus líneas. Una
aplicación desplegada deja `Debug` desactivado, ya que la página muestra el
código fuente de la aplicación y las cabeceras de sus peticiones.

## Logs

tug escribe sus logs mediante `slog.Default()` y nunca lo define: el
handler, el formato y el nivel los decide la aplicación. Para líneas JSON,
por ejemplo, defínelo en `main`, antes de `Run`:

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
```

`Run` y `Serve` registran "listening", con la dirección, y "shutting down",
y envían allí los propios errores del `http.Server` con nivel Warn, salvo
un handshake TLS que falló, con nivel Debug, ya que la mayoría son cosa de
un cliente, de un escáner o de uno que desistió; un certificado que la
aplicación no pudo obtener para un handshake de uno de sus propios
dominios es una advertencia, "no certificate for a handshake". El paquete
`letsencrypt` registra el certificado de cada dominio al arrancar la
aplicación, "a certificate is ready", o "couldn't get a certificate", con
nivel Error. `DefaultErrorHandler` registra "request failed" para los
errores del servidor. En el paquete `middleware`, `Logger` registra una
línea "request" por cada petición, y `Recover` registra "panic". Una línea
sobre una petición se registra con el contexto de la petición, así que un
`slog.Handler` propio de la aplicación puede añadirle
`middleware.RequestIDFrom(ctx)`. El paquete `queue` registra una tarea que
falló, con su tipo y su ID, y lo que llevaba de la petición que la encoló,
entre ello su ID
([Tareas en segundo plano](../jobs.md#what-a-job-carries)).
