<!-- translated from docs/pages.md at 6ae0901e9d41 -->

# Páginas

Una página es un componente de React, o uno de Vue o de Svelte, que un
handler de Go renderiza con props; los de esta guía son de React. Una
primera visita recibe el HTML con la página dentro; a partir de ahí, el
cliente de Inertia hace cada visita por sí mismo y recibe la página
siguiente como JSON. El paquete `inertia` es el lado del servidor de ese
protocolo, Inertia v3, y el paquete `vite` carga el frontend.
[`examples/inertia`](../../examples/inertia/main.go) usa casi todo lo que
hay aquí.

## Configuración inicial

Una aplicación creada con `tug new` monta sus páginas en `main.go`:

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

`assets` carga el frontend, desde `build` o desde el servidor de
desarrollo: consulta [Vite](#vite). `inertia.Config` tiene seis campos:

- `Template` es la plantilla raíz, con la sintaxis de html/template. `New`
  falla cuando está vacía o cuando no se puede interpretar.
- `Funcs` son sus funciones, como `vite` y `viteReactRefresh`.
- `Version` nombra la compilación del frontend
  ([Una compilación nueva](#una-compilación-nueva)).
- `EncryptHistory` está en
  [Cifrado del historial](#cifrado-del-historial).
- `SSR` renderiza las primeras visitas en el servidor, cuando está
  definido: [ssr.md](../ssr.md).
- `Title` dice el título de una página desde Go en el HTML de una primera
  visita, como lo dice en el navegador el callback `title` del cliente:
  [El head de una página](#el-head-de-una-página).

Con `Config.Inertia` definido, `c.Inertia` y `Page.Render` renderizan con
él, y todas las peticiones pasan por su middleware, dentro de los de la
propia App. `Config.Session` lleva los datos flash y los errores de
validación a la página después de una redirección
([forms.md](../forms.md)). La plantilla raíz, `app.html`:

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

`{{ .Inertia }}` va en el body: es el objeto de la página, en un
`<script data-page="app" type="application/json">`, y el `<div id="app">`
en el que se monta la aplicación. encoding/json escapa `<`, `>` y `&`, así
que ninguna prop puede cerrar antes de tiempo el elemento script. `.Page`
es la `*inertia.Page` que se está renderizando; aquí `vite` carga el
script de su componente junto con el de la aplicación, así que una primera
visita obtiene los dos a la vez. `{{ .InertiaHead }}`, en el head, tiene
el head que le dio el handler de la página, su `<title>` primero, antes
del de la propia plantilla, que es para una página que no tiene ninguno
([El head de una página](#el-head-de-una-página)). Con el renderizado en
el servidor, el `<div id="app">` lleva dentro el HTML de la página, y
`{{ .InertiaHead }}`, también las etiquetas de su `<Head>`:
[ssr.md](../ssr.md).

`.Locale` es el idioma en el que está la página, el de la petición
([languages.md](../languages.md#the-requests-language)), para que lo diga
el documento que la rodea: un navegador divide las palabras con guiones
según él, revisa la ortografía según él y lee la página en voz alta en él.
Es el idioma en el que se dicen las palabras propias de la página, ya que
tug dice las suyas en el mismo. Sin un idioma propio, como en una
aplicación sin catálogo, es `en`. `.Dir` es en qué dirección se escribe ese
idioma, `rtl` o `ltr`, tal como lo dice `lang.Dir`, para que el documento
lo diga junto al idioma: la disposición de una página lo sigue
([La dirección de un idioma](../languages.md#a-languages-direction)).

`.Nonce` es el nonce de la Content-Security-Policy de la respuesta, que
crea `middleware.CSP` ([deployment.md](../deployment.md#security-headers))
y con el que su política ejecuta un script: `vite` y `viteReactRefresh` lo
reciben en primer lugar, para que lo lleven sus scripts, y un script de la
propia plantilla lo lleva también, como `<script nonce="{{ .Nonce }}">`, o
la política no lo ejecuta. Los scripts de `{{ .InertiaHead }}` lo llevan
igualmente: en el navegador, Inertia añade el script de un `<Head>` a la
propia página, que la política deja ejecutar, y renderizado en el
servidor, es el nonce el que lo consigue. Sin `CSP`, `.Nonce` es `""`, y
las etiquetas no llevan ninguno.

Con `CSPConfig.StyleNonce`, un `<style>` lleva también el nonce: un estilo
de la propia plantilla, `<style nonce="{{ .Nonce }}">`, y los estilos de
`{{ .InertiaHead }}`, como sus scripts. `<meta property="csp-nonce">` se
lo pasa a lo que inyecta un estilo en el navegador, según la convención de
Vite: el cliente de Vite lo lee para los estilos que inyecta con
`tug dev`, y el `inertia.tsx` de los kits de inicio lo lee para el cliente
de Inertia, para el estilo de su barra de progreso:

```ts
const nonce = document.querySelector<HTMLMetaElement>('meta[property="csp-nonce"]')?.nonce
createInertiaApp({ defaults: { nonce }, ... })
```

Un script que haya logrado entrar en la página podría leerlo, pero ya se
habría ejecutado gracias al nonce; un marcado que logre entrar no puede.

## Declarar y renderizar páginas

```go
type PostsIndexProps struct {
	Posts []Post `json:"posts"`
}

var PostsIndex = tug.Page[PostsIndexProps]("Posts/Index")

func index(c *tug.Ctx) error {
	return PostsIndex.Render(c, PostsIndexProps{Posts: store.List()})
}
```

`tug.Page[P]` declara el componente de una página y las props que recibe,
y devuelve un `tug.PageOf[P]`, cuyo `Render` acepta esas props y ninguna
otra. tug gen escribe su TypeScript, así que el componente, que recibe
`PageProps<'Posts/Index'>`, se comprueba contra esas mismas props
([typescript.md](../typescript.md)). Declara las páginas como variables a
nivel de paquete: tug gen las lee cuando arranca `app.Run`. Un componente
declarado dos veces con props distintas provoca un panic. Una página sin
un tipo de props pasa por `c.Inertia("About", tug.Props{"version": v})`,
con un struct o un map con claves string, y tug gen no conoce sus props.

El nombre de un componente es el path de su archivo bajo
`resources/js/pages`, sin `.tsx` (`.vue`, `.svelte`): `"Posts/Index"` es
`resources/js/pages/Posts/Index.tsx`, para el `resolve` del
`resources/js/inertia.tsx` del kit de inicio y para la plantilla raíz. Un
nombre que no tiene archivo es un error que nombra el archivo.

Una primera visita, un navegador que carga la página entera, recibe el
HTML de la plantilla raíz con el objeto de la página dentro:

```json
{"component":"Posts/Index","props":{"errors":{},"posts":[{"id":1,"title":"Hello, tug"}]},"url":"/posts","version":"c4b1e0…"}
```

Las visitas siguientes vienen del cliente de Inertia, con
`X-Inertia: true`, y reciben solo el objeto de la página, como JSON. `url`
es el path y la query string de la petición, y `errors` está siempre ahí
([forms.md](../forms.md)). El middleware añade `Vary: X-Inertia` a todas
las respuestas, así que una caché no responde nunca con el JSON de una
página a una petición de su HTML.

## Props

Las props son un struct o un map con claves string, y salen como las
escribe encoding/json: los campos de un struct por sus etiquetas json, con
`omitempty` y `json:"-"`. La única diferencia es que un slice o un map nil,
a cualquier profundidad, sale como `[]` o `{}`, nunca como `null`: el
TypeScript de la página dice `Post[]`, y un `posts.map()` sobre un null es
un fallo en el navegador. Las props que se pasan no se modifican.

Los tipos de prop que vienen a continuación van en cualquier parte de las
props: en maps cuyos valores pueden contenerlos, como `tug.Props`, y en
structs cuyo tipo tiene uno dentro, a cualquier profundidad. El cliente
conoce cada uno por su path, como `stats.visits`:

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

Un struct cuyo tipo no tiene ningún tipo de prop dentro, como `User`, son
datos: sale entero, como lo escribe encoding/json, así que su propio
`MarshalJSON` sigue funcionando. Una lista también: un tipo de prop que
está en un slice no se calcula.

### Números más allá de los de JavaScript

Un número de JavaScript contiene todos los números enteros hasta 2^53 - 1,
y el navegador redondea uno mayor al leer la página: un ID de snowflake,
`900719925474099988`, llega como `900719925474100000`. Un `inertia.BigInt`
llega a la página como un `BigInt` de JavaScript, que el cliente de
Inertia lee desde la 3.8.0:

```go
type Order struct {
	ID    inertia.BigInt `json:"id"`
	Total int64          `json:"total"`
}
```

Sale como el `{"$bigint": "900719925474099988"}` del protocolo, también
uno pequeño, en props de cualquier tipo y en los datos flash, y su página
dice que tiene uno, `preserveBigIntegers`, para que el cliente convierta
cada uno en un `BigInt`. tug gen le da el tipo `bigint`
([typescript.md](../typescript.md)). Una página que no tiene ninguno sale
como salía, también para un cliente anterior a la 3.8.0. Un `int64` es un
`number`, como lo escribe encoding/json, redondeado más allá del rango
seguro, o un string con `json:",string"`, al que tug gen da el tipo
`string`.

El cliente devuelve un `BigInt` como sus dígitos, que `Bind` lee en un
`inertia.BigInt` desde JSON, un formulario, la query string o el path,
igual que lee un `int64`, y tugtest lee uno de una página como el número
que es ([testing.md](../testing.md)).

## Props que se calculan más tarde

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

`Lazy`, `Optional` y `Defer` reciben una función que devuelve el valor y un
error, y la llaman solo cuando la prop sale; `Always` recibe el valor. Una
visita completa es una primera visita, o una visita del cliente que no es
una [recarga parcial](#recargas-parciales):

| Prop           | Una visita completa                 | Una recarga parcial que la pide | Una que no la pide      |
|----------------|-------------------------------------|---------------------------------|-------------------------|
| un valor       | se envía                            | se envía                        | se omite                |
| `Lazy(fn)`     | se envía                            | se envía                        | se omite, no se calcula |
| `Optional(fn)` | se omite, no se calcula             | se envía                        | se omite, no se calcula |
| `Always(v)`    | se envía                            | se envía                        | se envía                |
| `Defer(fn)`    | se omite, se nombra para el cliente | se envía                        | se omite, no se calcula |

Una prop diferida permite que la página se muestre sin esperarla. El
objeto de la página la nombra en `deferredProps` bajo su grupo, `"default"`
salvo que se le dé uno a `Defer`, como en `inertia.Defer(fn, "sidebar")`, y
el cliente obtiene cada grupo con una recarga parcial propia, mientras
`<Deferred data="stats" fallback={...}>` muestra el fallback. tug gen da a
las props diferidas y a las opcionales el tipo de una prop opcional:
`stats?: Stats`.

Las props que están una al lado de la otra, en el nivel superior o en un
mismo map o struct, se calculan a la vez, ya que cada una suele ser una
consulta propia; las funciones que comparten algún estado tienen que
protegerlo. Una función que devuelve un error o provoca un panic hace
fallar el renderizado, como `inertia: prop "stats": database down`, y el
handler lo devuelve para un 500: un panic se convierte en un error en
lugar de tumbar el programa. El `.Rescue()` de una prop diferida se guarda
su fallo para sí: la prop se omite y se nombra en `rescuedProps`,
`<Deferred>` muestra su `rescue`, y el error se registra mediante
`slog.Default()`.

## Fusión y desplazamiento

```go
func feed(c *tug.Ctx) error {
	return c.Inertia("Feed", tug.Props{
		"posts":    inertia.Merge(store.PostsAfter(c.Query("after")), inertia.MatchOn("id")),
		"activity": inertia.Lazy(store.Activity).Merge(inertia.Prepend()),
		"stats":    inertia.Defer(store.FeedStats).Merge(inertia.DeepMerge()),
	})
}
```

Una prop que se fusiona es una que una recarga parcial añade a lo que ya
tiene el cliente, en lugar de reemplazarlo: a una lista se le añade al
final, y un objeto recibe las claves nuevas, como cuando un botón "More"
obtiene las entradas siguientes. Una visita completa la reemplaza
igualmente. `Lazy(fn).Merge(...)` y `Defer(fn).Merge(...)` hacen que esas
props se fusionen también. Las opciones son funciones y no métodos, así
que cada tipo de prop acepta las que le corresponden:

- `Prepend()` pone los elementos nuevos antes de los que ya tiene el
  cliente.
- `DeepMerge()` fusiona los objetos a cualquier profundidad, y las listas
  que hay en ellos.
- `MatchOn("id")` nombra la clave que hace que dos elementos sean el
  mismo, para que una copia nueva reemplace a la antigua en su sitio;
  `"data.id"` para los elementos que están en `data`.
- `AppendAt("data")` fusiona en un path de dentro de la prop, como el
  `data` de una lista paginada; `PrependAt` pone los elementos nuevos
  primero.

Una prop que el cliente reinicia, como hace
`router.reload({ reset: ['posts'] })`, sale sin su etiqueta de fusión, así
que el cliente reemplaza lo que tiene.

`Scroll` es una página de una lista para el `<InfiniteScroll>` de Inertia,
que pide las páginas que vienen después, o antes, a medida que la lista se
desplaza. Así pagina `examples/inertia` sus entradas:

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

La función devuelve la página que pide el cliente, en el parámetro `page`
de la query string, y el lugar que ocupa:
[`tug.Paginate`](#paginación) calcula los dos, o
`inertia.PageNumbers(page, more)` dice el lugar que ocupa una página
numerada, y un `inertia.Paging` de cursores el de una por cursores, nil
donde no hay ninguno, con `PageName` para otro parámetro de la query
string. La prop sale como `{"data": [...]}`, con su paginación en
`scrollProps`, para `<InfiniteScroll data="posts">`, y se fusiona en
`data`: añadida al final para una página posterior, y al principio para
una anterior. `.MatchOn("id")` evita que un elemento que está en dos
páginas se muestre dos veces, `.Defer()` deja la lista fuera de la primera
carga, y un reinicio la empieza de nuevo.

## Paginación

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

// Las consultas propias de la aplicación: tug no tiene SQL.
func (s *Store) CountPosts() (n int, err error) {
	err = s.db.QueryRow("SELECT count(*) FROM posts").Scan(&n)
	return n, err
}

func (s *Store) Posts(limit, offset int) ([]Post, error) {
	rows, err := s.db.Query("SELECT id, title FROM posts ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	// ... y las filas, leídas en posts
}
```

`tug.Paginate(c, perPage, count, fetch)` es la página de una lista que
pide `?page`: `count` dice cuántos elementos hay, y `fetch` obtiene los de
una página, según el límite y el offset que recibe, tal como los toman el
`LIMIT` y el `OFFSET` de SQL. Un `tug.Paginated[T]` es la página, con el
lugar que ocupa, bajo las claves que escriben los paginadores de Laravel,
así que un paginador escrito para los suyos lo lee:

| Clave | Qué es |
|-------|--------|
| `data` | Los elementos de la página, `[]` si no hay ninguno. |
| `current_page`, `last_page` | El número de la página, y el de la última: 1 para una lista sin elementos. |
| `per_page`, `total` | Cuántos tiene una página, y cuántos tiene la lista. |
| `from`, `to` | El lugar que ocupan en la lista el primer elemento y el último, desde 1, o `null` para una página sin ninguno. |
| `first_page_url`, `last_page_url`, `prev_page_url`, `next_page_url` | Los enlaces a esas páginas; los dos últimos, `null` cuando no hay ninguna. |
| `path` | El path de la lista, sin la query string. |
| `links` | Los enlaces del paginador: `{url, label, active}` por cada página de alrededor de esta, y `"..."`, sin URL, para las que se omiten. |

Los enlaces son paths, con la query string con la que se mostró la lista y
solo el número de la página cambiado, para que sus filtros y su orden
vayan con ella: `/posts?page=3&status=draft`. `links` tiene todas las
páginas cuando hay menos de 14, y si no, las dos primeras y las dos
últimas, y tres a cada lado de esta, como las de Laravel; a diferencia de
las de Laravel, no lleva dentro "Previous" ni "Next", que son entidades
HTML que una página tendría que mostrar como HTML: para eso están
`prev_page_url` y `next_page_url`. Un paginador en React, como el de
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

Una página que no es un número, o que es menor que 1, es la primera, como
lo tiene Laravel. Una página más allá de la última está vacía, con
`last_page` para el paginador, en lugar de un 404, ya que una lista puede
reducirse entre dos visitas; `count` se ejecuta primero, así que no se le
pide a `fetch` una página que no tiene elementos, por lejos que esté más
allá de la última. El tamaño de la página es cosa solo de la aplicación:
un cliente que pudiera elegirlo elegiría cuánto lee la base de datos.

Hay dos más, para las listas a las que no les conviene un recuento:

- `tug.SimplePaginate(c, perPage, fetch)` es un `tug.SimplePaginated[T]`,
  para una lista demasiado larga para contarla en cada visita: se le pide
  a `fetch` un elemento más que una página, para saber si hay una
  siguiente, y la página no tiene `last_page`, `total` ni `links`, pero sí
  `current_page_url`.
- `tug.CursorPaginate(c, perPage, fetch, cursor)` es un
  `tug.CursorPaginated[T]`, para una lista cuyos elementos llegan y se van
  mientras se lee, como los de un feed: `cursor` es el lugar que ocupa un
  elemento en el orden de la consulta, un valor propio de la aplicación,
  como su fecha y su ID, y `fetch` obtiene los elementos que vienen
  después del último, `nil` para la primera página. El enlace de la página
  siguiente lo lleva, como JSON en base64url, bajo `?cursor`, junto con
  `data`, `next_cursor` y `next_page_url`. No va firmado, como no van los
  de Laravel: es solo por dónde empezar, y uno inventado empieza en otro
  sitio dentro de lo que la consulta deja ver a la página; uno que no se
  puede decodificar es la primera página. Los cursores van hacia delante:
  una página anterior a uno ejecuta la consulta al revés, y eso le
  corresponde escribirlo a la aplicación.

```go
type PostCursor struct {
	At time.Time `json:"at"`
	ID int64     `json:"id"`
}

feed, err := tug.CursorPaginate(c, 20,
	func(after *PostCursor, limit int) ([]Post, error) { return store.PostsAfter(after, limit) },
	func(p Post) PostCursor { return PostCursor{At: p.CreatedAt, ID: p.ID} })
```

El `Paging()` de cada página es el lugar que ocupa para `inertia.Scroll`,
como más arriba, así que una misma consulta alimenta tanto las páginas
numeradas como `<InfiniteScroll>`. `tug.PageName("comments_page")` lee y
enlaza otro parámetro de la query string, para una segunda lista en una
misma página, y deja el de la primera como está. tug gen escribe cada tipo
como escribe cualquier struct genérico, como `Paginated_Post`, así que una
página sin recuento no tiene `total` en su TypeScript.

En una página que renderizó un `QUERY`
([Una página que renderiza un QUERY](#una-página-que-renderiza-un-query)),
el cliente envía los datos de una recarga en su cuerpo, entre ellos la
página siguiente del desplazamiento infinito, y los paginadores leen
`page` y `cursor` primero del cuerpo y después de la query string. Los
enlaces de una página así son los de un GET, `?page=2`, que irían sin lo
que envió la búsqueda: su paginador pide una página con
`router.reload({ data: { page } })` en su lugar, como hace el archivo de
`examples/inertia` una vez que se ha buscado en él.

## Props de una sola vez

```go
func checkout(c *tug.Ctx) error {
	return c.Inertia("Checkout", tug.Props{
		"plans":     inertia.Once(store.Plans),
		"countries": inertia.Once(store.Countries, inertia.Until(time.Now().Add(24*time.Hour))),
	})
}
```

Una prop de una sola vez es una que el cliente conserva en cuanto la
tiene, de una página a otra, como una lista de países. El cliente nombra
en cada visita las que tiene, y la página las omite, sin calcularlas. Una
se vuelve a enviar cuando caduca, en el momento que indica `Until`; cuando
`Fresh(true)` lo fuerza, como después de que hayan cambiado los datos que
hay detrás; y cuando una recarga parcial la pide. `As("countries")` nombra
cómo la conserva el cliente, cuando eso no es su path, para que páginas
cuyas props tienen nombres distintos puedan compartir una misma copia.
`.Once(...)` acepta las mismas opciones en las props `Defer`, `Optional` y
`Merge`: una prop diferida de una sola vez que el cliente ya tiene no se
vuelve a obtener.

## Recargas parciales

Una recarga parcial vuelve a pedir algunas de las props de una página,
como hace `router.reload({ only: ['stats'] })`. Nombra el componente de la
página, y las props que quiere, con `only`, o las que no quiere, con
`except`; una que nombra otro componente recibe la página entera. Los
paths llegan hasta las props anidadas, en los dos casos. Con el
`DashboardProps` de [Props](#props):

- `only: ['stats']` recibe todo `stats`.
- `only: ['stats.visits']` recibe `stats` con `visits` y `total` dentro,
  no `sales`: `stats` está de camino, así que se mira dentro de él, no se
  envía entero.
- `except: ['stats.sales']` recibe el resto de la página.
- `only: ['user.name']` recibe todo `user`, ya que `User` son datos.

`errors` y las props `Always` del nivel superior salen tanto si se piden
como si no; una prop `Always` que está dentro de un map o de un struct
sale cuando la recarga llega hasta ahí, como le pasa a `total` más arriba.
Lo que devuelve la función de una prop sale entero, y los metadatos de
fusión y de una sola vez solo van con las props que se piden, no con las
que están de camino.

## Props en vivo

```go
func dashboard(c *tug.Ctx) error {
	return c.Inertia("Dashboard", tug.Props{
		// Se vuelven a contar cuando se crea, se cambia o se elimina una
		// entrada, aquí o en otro navegador.
		"stats": inertia.Defer(store.Stats).Live(inertia.On("/posts/events", "created", "updated", "deleted")),
		"bell":  inertia.Lazy(unread).Live(inertia.On("/broadcasts", "notification"), inertia.Throttle(5*time.Second)),
	})
}
```

Una prop en vivo es una que el cliente actualiza a medida que llega un
evento, desde Inertia 3.11: una recarga parcial de las props a las que
afecta el evento, en una sola petición, como la que hace
`router.reload({ only })`. `.Live(...)` pone en vivo una prop `Lazy`,
`Always`, `Defer`, `Once` u `Optional`, y sigue siendo de su tipo, también
en su TypeScript:

- `inertia.On(url, events...)` nombra una ruta de la aplicación que envía
  eventos con `c.Events`, por su path, como `/broadcasts`, o por el path
  que crea el nombre de una ruta, y los eventos de esa ruta que actualizan
  la prop. La ruta dice quién puede seguirla, como la de cualquier página
  dice quién puede verla
  ([Difusión de eventos](../broadcasting.md#who-may-listen)). Una prop
  puede seguir más de una.
- `inertia.Throttle(d)` actualiza la prop como mucho una vez cada `d`, por
  a menudo que lleguen sus eventos; el valor por defecto del propio
  cliente es un segundo, y `0` la actualiza a medida que llega cada uno.
- Una prop en vivo diferida se actualiza en cuanto el cliente la tiene,
  como una opcional en cuanto una recarga parcial la ha pedido: el cliente
  no pide ninguna prop que no haya cargado.
- Una prop que se fusiona no puede estar en vivo, ya que cada
  actualización volvería a añadirla entera: `Merge` y `Scroll` no tienen
  `Live`, y una prop diferida que sea las dos cosas provoca un panic.

El `liveProps` del objeto de la página nombra cada prop en vivo por su
path, con sus rutas y sus eventos: una respuesta que no es una recarga
parcial nombra todas, también las que omitió, y una recarga parcial, las
que calculó. El cliente sigue las rutas con el transporte que escribe tug
gen, `resources/js/tug/live.ts`, que recibe el `createInertiaApp` de los
kits de inicio:

```tsx
import { live } from '@/tug/live'

createInertiaApp({
  live,
  // ...
})
```

- Un `EventSource` por cada ruta, compartido por todos los eventos que las
  props de la página escuchan en ella, que se abre con el primero y se
  cierra con el último, como cuando una visita a otra página los deja.
- El navegador vuelve a conectarse cuando uno se cae, como cuando la
  aplicación se reinicia por un despliegue, y entonces el cliente
  actualiza todas las props en vivo, por los eventos que se perdió.
- Cada página es un socket propio, con un ID que ella misma crea, que el
  cliente envía con cada petición en `X-Socket-Id`, para
  `inertia.ToOthers`
  ([Difusión de eventos](../broadcasting.md#values-and-the-others)).
- Mientras una visita de la propia página está en curso, como la de un
  formulario, sus props en vivo no se recargan: un evento que llega
  mientras tanto espera a que la visita termine, y una recarga que el
  cliente ya tenía prevista, por un evento anterior, se descarta, ya que
  la respuesta de la visita trae la página de nuevo. El cambio del que
  habla un evento puede ser el de la propia visita, publicado al
  confirmarse, antes de que haya llegado su respuesta: una recarga
  entonces iría con la cookie que ese cambio reemplazó, como el inicio de
  sesión de una contraseña nueva, y su respuesta, que llegaría después de
  la de la visita, volvería a poner esa cookie.

Cuando llega un evento para las props de una página, el cliente lanza su
evento `live`, con las props, la ruta y el nombre y los datos del evento,
y un listener que devuelve `false` se salta la recarga: la página de
verificación del kit de inicio de autenticación se recarga entera, y su
handler responde a eso con el panel de control:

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

`useProp('stats')` dice si una prop se está obteniendo, para una página
que muestra que se está actualizando.

## Una página que renderiza un QUERY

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

Un `QUERY` es una petición tan segura como un GET, cuyos datos van en su
cuerpo, desde Inertia 3.10: para una búsqueda, o un filtro, demasiado
grande o demasiado anidado para una query string.
`router.query(url, data)`, `<Form method="query">` y
`<Link method="query">` envían uno, como JSON, o como un formulario
multipart si lleva un archivo, y `Router.Query` añade una ruta de ese
método, cuyo handler hace el binding del cuerpo como el de un POST
([Formularios](../forms.md#a-search-by-query)).

- La URL de la página es su path, como lo sería la de un GET, sin la
  búsqueda dentro. El cliente conserva el cuerpo que la renderizó, y envía
  cada recarga de la página como un `QUERY` con él otra vez: lo mismo una
  recarga parcial, una prop diferida, un sondeo, el desplazamiento
  infinito y una prop en vivo.
- Una recarga del navegador, un enlace que viene de otro sitio y las
  recargas de una página que renderizó un formulario multipart, del que el
  cliente no conserva ningún cuerpo, piden la página con un GET, sin
  cuerpo. El path acepta también un GET, en una ruta propia, a la que
  responde el `posts.archive` de arriba, con el mismo handler, con todas
  las entradas.
- Una redirección después de un `QUERY` es un 303, que el cliente sigue
  con un GET, donde un navegador la seguiría con otro `QUERY`: el
  middleware de Inertia convierte un 302 en uno, y `c.Redirect` escribe
  uno.
- El 409 por otra compilación va solo a un GET, como lo tiene el
  protocolo: lo recibe el GET que viene después de la redirección de un
  `QUERY`.

## Props compartidas

El kit de inicio de autenticación (`tug new -auth`) comparte estas con
todas las páginas:

```go
// Auth es la prop auth que comparten todas las páginas: el usuario que
// ha iniciado sesión, o null para un invitado.
type Auth struct {
	User *User `json:"user"`
}

pages.Share("appName", appName)
pages.Share("auth", Auth{})  // el valor de un invitado, y cómo tug gen conoce el tipo
pages.ShareFunc(a.shareAuth) // inertia.Props{"auth": Auth{User: u}} en cada petición
```

`Share` da un valor a todas las páginas. `ShareFunc` da a todas las
páginas, también a las de error, props que se calculan en cada petición,
como el usuario que ha iniciado sesión; una que cuesta algo puede ser
`Lazy`, así que una recarga parcial que no la pide se ahorra el trabajo.
Los dos son para la puesta en marcha, antes de que la aplicación empiece a
servir. tug gen escribe en `SharedProps`, que es parte del `PageProps` de
todas las páginas, el TypeScript de las props que se comparten con
`Share`. Una prop que se calcula en cada petición no tiene ningún tipo que
tug gen pueda ver, así que el kit de inicio comparte un primer valor del
mismo tipo: `auth.user` es un `User | null` en todas las páginas
([typescript.md](../typescript.md) tiene más).

Un middleware comparte props con las páginas de una petición a través del
contexto:

```go
// withTeam comparte el equipo con todas las páginas que hay debajo.
func withTeam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithProps(r.Context(), inertia.Props{"team": store.Team(r)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

Las props propias de una página ganan a las compartidas que tienen el
mismo nombre. Entre las compartidas, cuanto más tarde llega una fuente,
más sabe de la petición: `WithProps` gana a `ShareFunc`, que gana a
`Share`, y una llamada posterior de cada uno gana a una anterior. Los
middleware propios de la App se ejecutan fuera del de sesión, así que un
middleware que necesita la sesión va en un grupo o en una ruta
([routing.md](routing.md)).

## El head de una página

El `<Head>` de una página le da su título en el navegador, una vez que se
han ejecutado sus scripts. El rastreador de un buscador, y la aplicación
que crea la vista previa de un enlace, como la de Slack o la de iMessage,
leen el HTML y no ejecutan ningún script: verían el título de la plantilla
raíz en todas las páginas. Un handler le da a su página los elementos de
su `<head>` desde Go:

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

`inertia.Title` es su título; `inertia.Meta`, una etiqueta meta por su
nombre, como la descripción; `inertia.Property`, una por su propiedad,
como las de Open Graph, con las que se crea la vista previa de un enlace;
y `inertia.Link`, un enlace por su rel, como el canónico. Salen como la
prop `head` de la página, que el cliente de Inertia mantiene en el head
del documento con su opción `serverHead` activada, como la tiene el
`resources/js/inertia.tsx` de los kits de inicio:

```ts
createInertiaApp({
  title: (title) => (title ? `${title} · blog` : 'blog'),
  serverHead: true,
  // ...
})
```

y en el HTML de una primera visita, a través de `{{ .InertiaHead }}`,
antes del título de la propia plantilla raíz:

```html
<title>Hello, tug · blog</title>
<meta data-inertia="description" name="description" content="Pages rendered by React, with props from Go handlers.">
```

donde su título es el de `inertia.Config.Title`, que lo dice como lo dice
el callback del cliente:

```go
// pageTitle dice el título de una página como lo dice
// resources/js/inertia.tsx en el navegador.
func pageTitle(title string) string {
	if title == "" {
		return "blog"
	}
	return title + " · blog"
}
```

- **Escapado:** el cliente pone los strings de la prop `head` en la página
  como HTML, así que tug escribe cada elemento por sí mismo, a partir de
  sus partes, cada una escapada como `html/template` escapa el texto, y no
  acepta HTML de la aplicación: las palabras de una entrada no pueden ser
  un script. Un título, las etiquetas meta y los enlaces son lo que leen
  los buscadores y las vistas previas; un script, como los datos
  estructurados de JSON-LD, no es una de esas cosas.
- **Con clave:** cada elemento lleva `data-inertia`, su clave: `title`, el
  nombre o la propiedad de la etiqueta meta, o el rel del enlace. El
  cliente empareja los elementos por ella de una página a otra, y el
  elemento `<Head>` propio de una página que tiene ese `head-key` gana al
  del servidor. Un elemento reemplaza al anterior que tiene la misma
  clave, así que un middleware da a todas las páginas los propios del
  sitio con `inertia.WithHead`, y los de un handler los reemplazan; `Key`
  le da a un elemento una clave propia, como necesita un segundo
  `og:image`. El título de una primera visita no tiene ninguna: los
  adaptadores de React y de Vue reemplazan un título sin clave por el
  suyo, que es el mismo, y Svelte pone el título del documento en el
  primer `<title>` que hay allí, que uno con clave se llevaría consigo.
- **El título tal como lo dice el cliente:** el cliente dice un título a
  través de su callback `title`, como dice un `<Head title>`. El HTML de
  una primera visita, en el que no se ha ejecutado ningún script, lo dice
  a través de `inertia.Config.Title`, que el `pageTitle` de los kits de
  inicio dice de la misma manera, `Hello, tug · blog`; mantener los dos
  iguales le corresponde a la aplicación.
- **El título de Svelte, de `Head.svelte`:** Svelte define el título del
  documento por sí mismo, en el primer `<title>` que hay allí, y su
  adaptador se llevaría un título que viene del servidor, y con él el del
  documento, cuando una visita deja la página. Así que el `serverHead` de
  los kits de inicio de Svelte es una función que deja el título fuera, y
  una página, también la de inicio, tiene su título de `Head.svelte`, como
  lo dice `pageTitle` en el HTML de la primera visita.
- **El de la propia página:** `head` no es una prop compartida, que una
  visita instantánea se llevaría a la página siguiente. Una prop propia de
  una página llamada `head` gana, y su HTML no lleva nada de lo de tug.
  Una recarga parcial lo omite salvo que lo pida, ya que el cliente
  conserva el head en una recarga de la página, y lo sincroniza cuando una
  visita va a otra URL, y vuelve. Una página de error tiene el head que le
  dio un middleware, no el que su handler le dio a la página que iba a
  renderizar.
- **Con SSR:** una página renderizada en el servidor ya tiene el head en
  el suyo, puesto allí por el código del cliente, así que tug no escribe
  ninguno; una que SSR no renderizó recibe el de tug
  ([ssr.md](../ssr.md)).

```go
// siteHead da a cada página la tarjeta del sitio, a la que gana la propia.
func siteHead(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inertia.WithHead(r.Context(), inertia.Property("og:image", "https://example.com/card.png"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

## Redirecciones y visitas

`c.Redirect(to)` responde con un 302 después de un GET o un HEAD, y con un
303 después de cualquier otra cosa: un 303 hace que los navegadores e
Inertia sigan un PUT, PATCH o DELETE con un GET, donde un 302 puede
repetir el método. Para el cliente de Inertia, el middleware convierte
también en un 303 un 302 posterior a un PUT, PATCH o DELETE, para los
handlers que escriben el suyo. Los datos flash van con ella
([forms.md](../forms.md)).

El XHR del cliente sigue una redirección, esperando una página de Inertia
al final. Para enviar el navegador a otro sitio, o a una página de la
aplicación que no es una página de Inertia, `c.Location(url)` hace que
cargue la URL entera: el cliente de Inertia recibe un 409 con la URL en
`X-Inertia-Location`, y cualquier otra petición, una redirección. Los
datos flash van también con ella, para la página siguiente de la
aplicación que se le muestre al navegador: la que carga, o aquella a la
que vuelve desde otro sitio. `inertia.Location(w, r, url)` hace lo mismo
en cualquier handler de net/http, sin los datos flash, ya que no conoce
ninguna sesión.

Una visita del cliente de Inertia necesita como respuesta una página, una
redirección o un `Location`. Un handler que devuelve nil sin haber escrito
nada responde un 200 sin cuerpo, como hace net/http, que el cliente solo
puede mostrar como un diálogo vacío, igual que muestra cualquier respuesta
que no es de Inertia: `return c.RedirectBack()` vuelve a la página de la
que venía la visita, con sus props recién calculadas.

### Una compilación nueva

Después de un despliegue, un navegador que tiene una página abierta sigue
ejecutando el frontend antiguo, y envía su versión con cada visita, en
`X-Inertia-Version`. Un GET de una compilación distinta de la `Version` de
la aplicación recibe un 409 antes de que se ejecute el handler, con su
propia URL en `X-Inertia-Location`, y el cliente carga esa URL entera, y
con ella la compilación nueva. Un formulario enviado desde la compilación
antigua pasa igualmente; el GET que viene después recarga, y los datos
flash lo esperan. La URL es un path, donde el ejemplo del protocolo tiene
una URL completa: detrás de un proxy que termina el TLS, una URL completa
tendría que adivinar el esquema.

### Fragmentos

Una redirección a una URL con un `#fragment` llega al cliente de Inertia
como un 409, con la URL en `X-Inertia-Redirect`, y el cliente hace la
visita por sí mismo: su XHR seguiría la redirección y perdería el
fragmento. La redirección de un prefetch se deja como está.
`c.PreserveFragment()` antes de una redirección funciona al contrario: la
página que viene después le dice al cliente que conserve el fragmento que
tenía la visita, así que un comentario enviado desde `/posts/1#comments`
vuelve a los comentarios. Como los datos flash, eso necesita
`Config.Session`.

## Descargas y eventos

Una descarga es un enlace normal, `<a href>`, no el `<Link>` de Inertia,
cuya visita pide una página y muestra cualquier otra cosa en un diálogo.
El navegador guarda el archivo, como dice `Content-Disposition`, y se
queda en la página:

```tsx
<a href={route('posts.export')}>Download as CSV</a>
```

Una página sigue el trabajo que se hace en el servidor, como el progreso
de una importación, con un `EventSource` sobre una ruta de `c.Events`
([Enrutamiento](routing.md#eventos)), y recarga las props que ese trabajo
cambió con el `router.reload` de Inertia:

```tsx
useEffect(() => {
  const events = new EventSource(route('imports.progress', { id }))
  events.addEventListener('progress', (e) => setDone(JSON.parse(e.data).done))
  events.addEventListener('done', () => {
    events.close() // o se vuelve a conectar, como hace al terminar un stream
    router.reload({ only: ['posts'] })
  })
  return () => events.close()
}, [id])
```

Un cambio hecho en otro sitio, por otra persona, en otra instancia, llega
a la página a través del paquete `broadcast`
([Difusión de eventos](../broadcasting.md)), que una ruta de `c.Events`
transmite, y que sigue una prop en vivo: el cliente la recarga a medida
que llega el evento del cambio ([Props en vivo](#props-en-vivo)).

El archivo de `examples/inertia` tiene sus entradas en CSV, creadas una
fila cada vez con `c.StreamDownload`, y su página de entradas en vivo, a
medida que se crea, se cambia o se elimina una, también en otro navegador.

## Páginas de error

Con `Config.ErrorPage` definido, como lo define el kit de inicio con
`"Error"`, el ErrorHandler por defecto muestra los errores como esa
página, con su propio estado:
`tug.NewHTTPError(http.StatusNotFound, "post not found")` desde un
handler, el 404 o el 405 de una petición que no acepta ninguna ruta, o
un 500. La página recibe las props compartidas, y `tug.ErrorPageProps`,
`status` y `message`, cuyo TypeScript escribe tug gen: el
`resources/js/pages/Error.tsx` del kit de inicio recibe
`PageProps<'Error'>`.

Los navegadores y el cliente de Inertia reciben la página; un cliente de
una API, cuya cabecera `Accept` pide JSON en primer lugar, recibe
`{"message":"post not found"}`. Un error que no es un `*tug.HTTPError` es
un 500 cuyo mensaje es "Internal Server Error", con los detalles en el
log, y con `Config.Debug` activado (`APP_DEBUG=true`) un 500 muestra sus
detalles en su lugar, en una página propia, que el cliente de Inertia
muestra en su modal
([Durante la depuración](routing.md#durante-la-depuración)). Sin una
página de error, los errores son texto plano, que el cliente de Inertia
muestra en un diálogo.

La página se renderiza con
`pages.RenderStatus(w, r, code, component, props)`, que es `Render` con
otro estado: el cliente muestra una respuesta de Inertia sea cual sea su
estado. Un `Config.ErrorHandler` propio puede usarlo también. Desde un
handler, con `c.Response()` y `c.Request()`, renderiza sin los datos flash
ni los errores de validación que `c.Inertia` le da a una página, así que
para un estado de error, devuelve un `*tug.HTTPError`.

## Cifrado del historial

El cliente guarda en el historial del navegador cada página que muestra,
con sus props y todo. Con `EncryptHistory: true` en el `inertia.Config`,
las cifra, para que no se puedan volver a leer después de que termine la
sesión. Lo hace con `window.crypto.subtle`, que los navegadores solo
tienen en HTTPS y en localhost; en cualquier otro sitio el cliente avisa
en la consola y guarda las páginas sin cifrar.
`inertia.WithEncryptHistory(ctx, on)` lo activa o lo desactiva para una
petición, diga lo que diga el `Config`: para un grupo de páginas, en un
middleware como el `withTeam` de arriba.

`c.ClearHistory()` hace que la página siguiente que se muestre le diga al
cliente que borre el historial que ha cifrado, como debe hacer cerrar la
sesión. El cliente cambia su clave, así que las páginas que cifró no se
pueden leer, y volver a una de ellas la obtiene de nuevo. Como los datos
flash, llega a la página después de una redirección. `encryptHistory` y
`clearHistory` están en el objeto de la página solo cuando son true.

## Vite

`vite.New` recibe un `vite.Config`. `Build` es la salida de la compilación
de Vite, con su `.vite/manifest.json`: en el kit de inicio, `public/build`
del directorio `public/` que incrusta `main.go`, así que el binario que
crea `tug build` lleva el frontend dentro
([deployment.md](../deployment.md)). `Base` es el path de la URL bajo el
que se sirve la compilación, `/build/` salvo que se defina, que tiene que
ser el `base` que `vite.config.ts` le da a `vite build`. `HotFile` es el
archivo en el que el servidor de desarrollo escribe su dirección mientras
está en marcha.

`vite` recibe primero el nonce de la página, y después sus entradas, tal
como `vite.config.ts` nombra sus inputs; `viteReactRefresh`, solo el
nonce. Una plantilla escrita antes del nonce, cuyo primer argumento es una
entrada, es un error que dice que se pase `.Nonce` primero.

Mientras el archivo hot está ahí, `vite` carga cada entrada desde el
servidor de desarrollo, después de su cliente, que es el que hace la
recarga en caliente, y `viteReactRefresh` añade el preámbulo que necesita
`@vitejs/plugin-react`, que los plugins de Vue y de Svelte no necesitan,
así que las plantillas raíz de sus aplicaciones lo dejan fuera. Un plugin
del `vite.config.ts` del kit de inicio escribe `public/hot` cuando arranca
el servidor de desarrollo y lo elimina cuando se detiene; `tug dev`
ejecuta los dos ([cli.md](../cli.md)). El archivo se lee en cada
renderizado, así que las páginas cambian de uno a otro sin reiniciar nada.
Un `public/hot` que ha dejado atrás un Vite que no terminó limpiamente las
deja apuntando a un servidor de desarrollo que no está ahí: elimínalo.

Si no, las etiquetas vienen del manifiesto de la compilación: el script de
cada entrada, su CSS y el de los chunks que importa, y un `modulepreload`
por cada uno de esos chunks, con los scripts y los preloads llevando el
nonce. Una entrada que el manifiesto no tiene es un error que la nombra,
como lo es no tener ninguna compilación, y entonces una primera visita es
un 500. `assets.Version()` es un hash del manifiesto, `""` antes de una
compilación: es lo que quiere `inertia.Config.Version`, ya que cada
compilación tiene su propio manifiesto.

`ServeHTTP` sirve la compilación bajo `Base`, y el kit de inicio la enruta
con `app.Get("/build/{path...}", tug.WrapHandler(assets))`. Los archivos
que Vite escribe en `assets/` llevan el nombre de un hash de su contenido,
así que se guardan en caché durante un año, con
`Cache-Control: public, max-age=31536000, immutable`; el manifiesto, y
cualquier nombre que empiece por un punto, no se sirven.

Un archivo de un tipo que se comprime va comprimido con gzip, con
`Content-Encoding: gzip`, a un navegador cuyo `Accept-Encoding` lo acepta,
y tal como es a uno que no, los dos con `Vary: Accept-Encoding`, ya que la
aplicación es un único binario, sin ningún servidor web delante que
comprima lo que envía. Cada archivo se comprime la primera vez que se
pide, y se conserva: la compilación del kit de inicio de autenticación,
640 KB de scripts y estilos, va como 205 KB, comprimidos en 24 ms una vez
por arranque. JavaScript, CSS, SVG, JSON, HTML, el texto plano, los source
maps, WebAssembly y las fuentes TTF y OTF se comprimen; una imagen, una
fuente WOFF, el audio y el vídeo ya los comprimen sus formatos, y van tal
como son, igual que un archivo al que gzip no hace más pequeño. Un rango
es de los bytes que se envían.

Las copias comprimidas que un archivo tiene junto a él en la compilación,
`name.br` y `name.gz`, tal como las escribe un plugin de compresión del
Vite de la aplicación, van primero, brotli antes que gzip. Brotli deja la
compilación del kit de inicio en 178 KB, pero la biblioteca estándar de Go
no tiene ningún codificador para él, así que añadirlo le corresponde a la
aplicación. Las páginas y el JSON no se comprimen: consulta
[deployment.md](../deployment.md#compression).

## DevTools

[Las DevTools de Inertia](https://inertiajs.com/docs/v3/advanced/devtools)
son una extensión del navegador, para Chrome y Firefox, cuyo panel en las
herramientas de desarrollo del navegador lista cada petición de la página:
lo que hizo el cliente y, junto a ello, lo que la aplicación dice de la
respuesta, a partir de una entrada que tug guarda de cada petición. Una
entrada tiene la ruta, por su path y su nombre, la función de la
aplicación que respondió y dónde está definida; dónde se renderizó la
página, y el archivo del componente, que tug busca en
`resources/js/pages`, donde los kits de inicio guardan sus páginas, para
los enlaces del panel que abren el editor; cada prop, por su path, con su
valor tal como lo recibió el cliente, su tipo, como `defer` o `merge`, y
si se compartió, y dónde; y las cabeceras y los cuerpos de la petición y
de la respuesta, el estado y cuánto tardó la aplicación. Cada petición
lleva el nombre de su clase, tal como las filtra el panel: una primera
visita, una visita, una recarga parcial, la obtención de una prop
diferida, un sondeo, un prefetch, una comprobación de Precognition, o HTTP
sin más, como la de un `EventSource`.

`Config.DevTools` lo activa, y `tug.ConfigFromEnv` lo lee de `TUG_DEV`,
que define `tug dev` ([cli.md](../cli.md)), así que una aplicación creada
con `tug new` lo tiene con `tug dev`, y nunca en el binario que crea
`tug build`, ya que las entradas guardan lo que enviaron las peticiones.
Desactivado, nada de eso se ejecuta ni responde.

Las entradas son archivos en `.tug/devtools`, uno por cada una, así que
sobreviven a las veces que `tug dev` vuelve a compilar la aplicación: las
100 más recientes de cada pestaña del navegador, y ninguna de más de un
día. El panel las lee en `/_inertia/devtools/entries`, las más recientes
primero, y cada una en `/_inertia/devtools/entries/{id}`, a las que la App
responde antes que sus propios middleware, así que no están en su log y no
gastan los datos flash que la sesión guarda para la página siguiente. Una
respuesta nombra su entrada en `X-Inertia-Devtools-Id`, y la página de una
primera visita, en un
`<script data-inertia-devtools-id type="application/json">`, que son
datos, que nunca se ejecutan, así que una Content-Security-Policy los deja
en paz.

Los secretos se guardan como `[REDACTED]`: los valores que están bajo las
claves `password`, `password_confirmation`, `current_password`, `token`,
`access_token`, `refresh_token`, `secret`, `client_secret`, `api_key` y
`recovery_codes`, a cualquier profundidad de las props y de los cuerpos, y
en la query string de la URL, en mayúsculas o en minúsculas, y con sus
guiones bajos o sin ellos, como lo son `accessToken` y `client-secret`; y
las cabeceras `Cookie`, `Set-Cookie`, `Authorization`,
`Proxy-Authorization`, `X-XSRF-Token` y `X-CSRF-Token`. Un cuerpo se
guarda mientras sea texto, hasta 256.000 bytes: el JSON y un formulario
como sus valores, una página como su objeto de página, y un formulario
multipart como sus campos, con cada archivo como su nombre, su tamaño y su
tipo, nunca sus bytes. El resto se omite, diciendo por qué: un stream,
como los que envía `c.Events`, un cuerpo que no es texto o que es más
grande, y el de una escritura que no vino del cliente de Inertia, como el
de un formulario HTML o el de un `fetch`.

La función que respondió es el handler, cuando él renderizó la página o
redirigió, o un wrapper de la ruta que respondió por él, como el
`usersOnly` del kit de inicio de autenticación redirige a un invitado a
iniciar sesión, por el nombre que le da Go, que para un wrapper es el de
su closure, `usersOnly.func1`. Cuando tug respondió por el handler, como
hace con los errores que devolvió el handler, es la función que llamó a
`Bind`, `BindValid` o `Validate`; y cuando el handler no leyó nada, el
handler de la ruta, con la línea que añadió la ruta. Los middleware, los
de la aplicación o los de tug, solo están de camino, y nunca son la
función que respondió.

Grabar nunca hace fallar una respuesta: una entrada que no se puede
guardar se descarta, y el log dice por qué, con nivel Debug.

Un agente de código lee las entradas como archivos, como le indica el
`AGENTS.md` de los kits de inicio, para ver qué se le envió a una página
mientras `tug dev` sirve la aplicación: cada una es JSON, con el nombre de
su ID, que ordena según cuándo llegó la petición, así que la más reciente
es la última, con el `url` y el `status` de la petición y el `component` de
la página en su `__meta`, las props tal como las recibió el cliente en
`propValues`, y la función que respondió en `route`, tanto si la petición
vino de un navegador como si vino de `curl`.

## El paquete inertia sin tug

El paquete `inertia` no importa nada de tug, y tampoco lo hace `vite`, así
que funcionan con cualquier enrutador sobre net/http. `Render` renderiza
una página, y `Middleware` rodea a los handlers que lo hacen:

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

Lo que añade tug es el pegamento: `c.Inertia` le da a cada renderizado los
errores de validación y los datos flash de la sesión, mediante
`inertia.WithErrors` y `inertia.WithFlash`, y lo que pidieron
`ClearHistory` y `PreserveFragment`, mediante `inertia.WithClearHistory` y
`inertia.WithPreserveFragment`; y el ErrorHandler muestra los errores como
una página. Sin tug, una aplicación llama a eso por sí misma.
`inertia.IsInertia(r)` dice si una petición es una visita del cliente de
Inertia. Las DevTools de Inertia son solo de tug, ya que es su App la que
guarda las entradas.
