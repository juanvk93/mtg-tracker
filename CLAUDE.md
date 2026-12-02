# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Tracker de partidas de Magic: The Gathering (Draft mensual) para un grupo de amigos. Backend Go (solo stdlib `net/http`), HTML renderizado en servidor con `html/template`, CSS puro + Mana Font, PostgreSQL en Supabase, deploy en Render vía Docker. Versión actual: ver `internal/version`.

## ⚠️ Pendiente del usuario (recordárselo al empezar cada sesión hasta que confirme que está hecho)

- **Render: que no despliegue si el CI falla.** En el servicio: *Settings → Build & Deploy → Auto-Deploy → "After CI Checks Pass"*. Si no aparece esa opción, resolverlo de otra forma (p. ej. desactivar el auto-deploy y desplegar con un Deploy Hook desde el workflow de CI tras pasar los checks). Cuando el usuario confirme que está hecho, borrar este punto.
- **⚠️ Supabase pausa la BD: crear la variable `APP_URL` en GitHub.** Supabase gratis pausa la base de datos tras 7 días sin actividad. Antes lo evitaba el ping continuo del keep-alive; ahora que el keep-alive solo se enciende durante las sesiones (v1.16.0), con un draft al mes la BD se pausaría entre sesiones. Para evitarlo está `.github/workflows/despertar.yml`, que llama a `/healthz` cada 3 días: despierta la app unos 15 min (gasto mínimo) y, si falla, GitHub avisa por email. **Para que funcione** hay que crear la variable en el repo: *Settings → Secrets and variables → Actions → Variables → New repository variable*, nombre `APP_URL`, valor `https://<app>.onrender.com`. Sin ella el workflow no hace nada. Probarlo con *Actions → Despertar BD → Run workflow*. (Sustituye al antiguo punto de UptimeRobot: un monitor cada 5 min mantendría el servicio siempre despierto, justo lo que se quiere evitar.) Cuando el usuario confirme que está hecho, borrar este punto.

Cuando no quede ningún punto, borrar esta sección entera.

## Comandos

```bash
# go.sum YA está commiteado (el Dockerfile lo copia y lo exige). Si cambias dependencias,
# ejecuta go mod tidy y commitea go.mod + go.sum antes de push/deploy, o el build de Render falla.
go mod tidy

go build ./...
go vet ./...
go test ./...                 # tests de funciones puras (rachas, Elo, gráficas, validaciones) + carga de todas las plantillas

# Ejecutar en local (necesita una BD PostgreSQL accesible):
DATABASE_URL="postgresql://localhost:5432/mtg_tracker?sslmode=disable" \
ADMIN_PASSWORD=admin \
go run ./cmd/server           # sirve en :8080 (PORT lo cambia)

docker build -t mtg-tracker . # multistage, binario estático (CGO_ENABLED=0), imagen Alpine final
```

`DATABASE_URL` es obligatoria (la app hace `log.Fatal` sin ella). `ADMIN_PASSWORD` por defecto es `admin`. El esquema se crea/actualiza solo al arrancar (`aplicarEsquema`): `CREATE TABLE IF NOT EXISTS` + `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` idempotentes. Para añadir una columna, agrega un `ALTER ... IF NOT EXISTS` a esa lista (no hay sistema de migraciones versionadas).

## Arquitectura

Servidor web clásico renderizado en servidor. Sin ORM, sin router externo, sin framework JS.

- **`cmd/server/main.go`** — entrada. Registra rutas con el router de `net/http` de Go 1.22 (patrones `"GET /sesion/{id}"`, se leen con `r.PathValue("id")`). Aquí vive `cargarTemplates()` con **todas las funciones de template** (`formatFecha`, `nombreColor`, `emojiColor`, `renderAvatar`, `iconosJugador`, `mulPct`, `colorHex`, `seq`, `add1`, etc.). Si una plantilla necesita una función nueva, se añade aquí.
- **`internal/handlers/`** — `publico.go` (vistas sin auth: inicio/ranking, historial, detalle de sesión, estadísticas, **perfil de jugador** `/jugador/{id}`, **modo TV** `/tv`, **dado** `/dado` (d6/d12/d20) y **contador de vidas** `/vidas` (2 jugadores cara a cara; panel ⚙ con vida inicial 20/25/30, veneno, energía, monarca (una sola corona, `estado.monarca` = 0/1/null), día/noche (botón en la barra central) y relojes de turno tipo ajedrez que guardan la hora de inicio, no un contador (se activan y pausan desde el panel; la fila de veneno/reloj va pegada a la barra central); Wake Lock para no apagar la pantalla; estado en `localStorage` como objeto, que acepta también el formato antiguo de array; autónoma y forzada a oscuro como `tv.html`); ambas todo en el cliente y enlazadas desde el desplegable "Extras" del nav, `/healthz`, changelog, resumen de temporada; incluye el helper `resolverTemporada`), `admin.go` (auth + CRUD + activar/desactivar jugadores + operaciones destructivas), `graficas.go` (geometría SVG de las gráficas de evolución y win rate, precalculada en Go), `logros.go` (pestaña **Logros** `/logros` y el helper `logrosTemporada`, que usan también Estadísticas, el perfil y el resumen), `backup_handler.go` (export/import JSON). Todo cuelga de `AppHandlers{DB, Templates, KeepAlive}`; se renderiza con el helper `renderizar()`, que ejecuta a un buffer antes de escribir (evita HTML a medias si el template falla).
- **`internal/db/`** — única capa que toca SQL. `db.go` (conexión pgx + esquema/migraciones), `queries.go` (CRUD, ranking, rachas, ganador de sesión, KPIs de color), `stats.go` (estadísticas avanzadas por jugador, historial de drafts, evolución por sesión, matriz head-to-head, meta de colores y resúmenes de temporada), `logros.go` (`ObtenerDatosLogros`: carga una temporada para el cálculo de logros con 4 consultas fijas, más el Elo al inicio de cada sesión), `backup.go` (serialización JSON completa, formato `VersionBackup`; al añadir una columna, inclúyela en el export y en el import. El import nunca deja dos temporadas activas y empareja sesiones por temporada + fecha + descripción sin fusionar dos drafts del mismo día).
- **`internal/logros/`** — cálculo puro (sin SQL) de los títulos e insignias de temporada; ver la sección "Logros de temporada".
- **`internal/models/`** — structs de dominio + helpers de Magic (`NombreColor`, `EmojiColor`, `IconosJugador`).
- **`internal/version/`** — `Version` (const) y `Changelog()` (lista de cambios que alimenta `/changelog`).

### Sistema de plantillas (importante)

**Cada página es una plantilla independiente con su HTML completo.** No hay layout base que envuelva a las páginas: cada archivo es `{{define "inicio.html"}}<!DOCTYPE html>…</html>{{end}}` e incluye la barra de navegación con `{{template "nav" .}}`. `base.html` **solo** define partials (ninguna página). Todo se carga en un único `*template.Template` con tres `ParseGlob` (base primero, para registrar `nav`), y `renderizar(w, "inicio.html", datos)` ejecuta la plantilla por su nombre de archivo. No hay colisión de bloques porque las páginas no comparten `{{define}}` con el mismo nombre (cada página ES su propio template). Al crear una página nueva: `{{define "archivo.html"}}` + incluir `{{template "nav" .}}` + añadir su ruta y handler.

- `base.html` define los partials `nav` (barra + botón de tema), `selectorTemporada`, `eloDelta`, `logroTitulo` / `logroInsignia` (tarjetas de logros) y `head` (meta theme-color, `<link rel="manifest">`, icono y script anti-parpadeo del tema). Cada página, tras su `<title>`, incluye `{{template "head" .}}`; las que tienen barra incluyen `{{template "nav" .}}`. `tv.html` y `vidas.html` son autónomas (sin nav, forzadas a oscuro; no usan el partial `head` porque su script aplicaría el tema guardado).
- **Mana Font**: los símbolos de color y los avatares son iconos de la fuente Mana Font (`<i class="ms ms-...">`), no emojis. El CSS se carga por CDN **dentro del partial `nav`** (y en `tv.html`, que no lo usa), con **versión fija (`mana-font@1.18.0`) y hash SRI**: si subes de versión, actualiza el `integrity` en los dos sitios. `models.EmojiColor` devuelve `template.HTML` con el `<i>`; `renderAvatar` (en `main.go`) hace fallback a emoji para avatares antiguos que no empiezan por `ms-`.
- **La versión aparece en DOS sitios**: `internal/version/version.go` (`Version` + changelog) y **hardcodeada** en el texto del enlace de `templates/base.html` (p. ej. `v1.7.0`). Al publicar una versión hay que actualizar ambos y añadir una entrada al `Changelog()`.
- **Sistema de diseño (CSS)**: todo el estilo vive en `static/css/main.css` con tokens en `:root` (y sus overrides oscuros). Paleta fría con acento turquesa `--brand` (+ `--brand-bg`/`--brand-glow` para los difuminados), podio metálico `--oro`/`--plata`/`--bronce`, `--shadow`/`--shadow-hover`, y `--font-display` (Cinzel, para titulares/números; body en Inter). Convenciones: tarjeta-héroe del MVP `.mvp-hero` en el ranking; KPIs destacados con `.stat-card.kpi-hero`; fila del líder `tr.fila-lider` y posiciones `.rank-1/2/3`; win rate como píldora `.win-rate.alta/media/baja`; puntos de maná por jugador `.manas .m-{W,U,B,R,G}` (los colores los aporta `FilaRanking.Colores`). El MVP (líder de victorias y win rate) se muestra en la tarjeta-héroe cuando es el mismo jugador; si difieren, salen dos `kpi-hero` en la parrilla (lógica en `inicio.html`).
- **Selector de temporada**: las vistas públicas resuelven la temporada con `resolverTemporada` (`?temporada=ID` → activa → más reciente) y ese `<select>` reutilizable vive en `{{define "selectorTemporada"}}` de `base.html`. Al añadir una vista que dependa de temporada, usa el helper y pásale `Temporadas` + `Temporada`.
- **Tema claro/oscuro**: por defecto sigue `prefers-color-scheme`; el botón ◐ del nav (`toggleTema` en `main.js`) fija `data-theme` en `localStorage`. El CSS override vive en `:root[data-theme="dark"]` y el `@media` oscuro está guardado con `:root:not([data-theme="light"])`. El script del partial `head` lo aplica antes de pintar.
- **PWA**: `static/manifest.webmanifest` + `static/sw.js` (se sirve en **`/sw.js`** desde `main.go`, porque desde `/static/` su ámbito no cubriría las páginas; network-first con 4 s de espera antes de usar la copia guardada; solo guarda estáticos, `/vidas` y `/dado`, nunca el admin; si cambias lo que se guarda, sube la versión de `CACHE`) + `static/icon.svg`; el service worker se registra en `main.js`.

### Modelo de datos y reglas de dominio

Jerarquía: `temporadas` (un año) → `sesiones` (un draft, con fecha) → `resultados` (un jugador en una sesión) → `victorias` + `colores_jugados` (hijos de un resultado, borrado en cascada).

- **Solo puede haber UNA temporada activa.** `CrearTemporada` y `ReabrirTemporada` cierran cualquier otra activa dentro de una transacción.
- **Jugadores inactivos** (`jugadores.activo`): se desactivan sin borrarlos. **Siguen en el ranking y en el histórico**, pero **se ocultan de Estadísticas** (fichas por jugador, gráficas de evolución, matriz de dominancia, selects de head-to-head y también como verdugo/víctima de otros — ver el filtrado por `.Activo` en el handler `Estadisticas` y en `ObtenerVerdugoYVictima`). Los cálculos históricos (p. ej. posición media) sí cuentan a los inactivos que participaron. Tampoco optan a los logros (ver "Logros de temporada"). Los formularios de resultados usan `ObtenerJugadoresActivos` **más** los que ya participaron en esa sesión (para poder editar sesiones antiguas).
- **Notas por resultado** (`resultados.notas`): arquetipo/comentario libre de cada jugador en cada draft; se guarda en `GuardarResultadosSesion` (campo `notas_<id>` del formulario) y se muestra en la sesión y en el perfil.
- **Las derrotas NO se almacenan.** Solo se guarda a quién venció cada jugador (`victorias.rival_id`). Una "derrota" de X se deriva contando las victorias de otros *sobre X en la misma sesión*. Todo cálculo de win/loss sigue esta lógica (ver `ObtenerRanking`, `ObtenerDetalleSesion`); no inventes una tabla de derrotas.
- **Win rate por color = victorias/(victorias+derrotas)** (normalizado, nunca supera 100%). `ObtenerEstadisticasColores` lo calcula en UNA consulta y devuelve `Veces` (nº de drafts con el color) y `Partidas` (V+D).
- **Elo por temporada** (`internal/db/elo.go`): se calcula en Go a partir de las victorias (`ObtenerElo` → función pura `calcularElo`), sin guardar nada en la BD. Todos empiezan en 1500 con K=32. Las partidas de una misma sesión se calculan con los ratings del inicio de la sesión y se aplican juntas, así que el resultado no depende del orden en que se guardaron. `ObtenerRanking` rellena `FilaRanking.Elo`/`EloDelta` (variación del último draft); se muestra con el partial `eloDelta` de `base.html`. El orden del ranking sigue siendo por victorias.
- **Logros de temporada** (`internal/logros`, pestaña `/logros`): 28 títulos ("el que más X") y 11 insignias (desbloqueables), calculados al vuelo en Go como el Elo, sin tablas. `db.ObtenerDatosLogros` carga la temporada y `logros.Calcular` (función pura) lo resuelve todo. Reglas:
  - Solo optan los jugadores **activos** con algún draft; las partidas contra inactivos cuentan en las cifras de los demás, pero un inactivo nunca recibe nada ni aparece como rival (Bestia negra, Rivalidad, Todos caen). Si se desactiva a alguien, el palmarés se recalcula (decisión del usuario).
  - "Ganar un draft" = ser quien más victorias tuvo en la sesión (empates incluidos). Las rachas (En llamas/Gafe) son V>D / D>V, como la racha récord del perfil.
  - Un título es para quien lidera; los valores se comparan redondeados como se muestran; solo hay desempate donde es natural (campo `desempate`), si no se comparte. Si empatan todos los candidatos queda desierto (salvo `eventoUnico`: Primera sangre, Broche de oro). Los títulos de porcentaje/media exigen haber jugado el 50 % de los drafts.
  - Quien no se lleva ningún título recibe una **mención especial** con su mejor puesto real (nunca un título `broma` ni de pareja). El título principal de cada jugador es el primero del catálogo que no sea de broma.
  - La **rareza** de una insignia no es fija: sale de cuántos jugadores la consiguen (`rarezaPorReparto`).
  - Con la temporada abierta todo se muestra como "provisional" (carrera, con quién le sigue); cerrada, como palmarés.
  - Añadir un logro = añadir una entrada a `catalogoTitulos`/`catalogoInsignias` en `catalogo.go` (y, si hace falta una cifra nueva, calcularla en `perfil.go`) + test en `logros_test.go`.
- **Ranking y rachas se calculan en Go**, no en SQL: `ObtenerRanking` trae todos los resultados de la temporada en UNA consulta y agrega en memoria; la racha se calcula con el helper puro `calcularRacha` (historial en orden fecha desc). `ObtenerDetalleSesion` usa un nº fijo de consultas y deriva las derrotas en memoria. Orden del ranking: victorias desc, luego win rate desc.
- Colores fijos `W U B R G`. `db.ColorHex` da el hex (para lógica/estilos) y Mana Font el símbolo (para mostrar).
- Al guardar resultados (`AdminGuardarResultados`), **toda la sesión se reescribe en UNA transacción** (`GuardarResultadosSesion`: descripción + modo, borrado de los resultados de la sesión y reinserción de cada participante). Si algo falla no se guarda nada y se muestra un error. Antes de escribir, el handler valida en servidor: victorias solo contra participantes, nunca contra uno mismo y sin repetidos (`victoriasValidas`), colores solo WUBRG sin repetidos (`coloresValidos`), y el modo de enfrentamiento único (`victoriaCruzada`).
- **Sesiones**: la fecha se edita en el formulario de resultados (campo `fecha`, que se guarda junto al resto) y `POST /admin/sesion/{id}/borrar` (`AdminBorrarSesion`) borra la sesión entera pidiendo la contraseña, igual que borrar una temporada.
- La vista detallada y la matriz del formulario de resultados son dos `<form>` distintos que envían a la misma URL: al alternar, `main.js` copia el estado de la vista visible a la otra (`copiarDetalladaAMatriz` / `copiarMatrizADetallada`). Si añades campos al formulario, añádelos también a esa copia.
- **Errores en handlers admin**: usa `errorBD(w, err, acción, msgNoExiste, msgDuplicado)` → 404 si `sql.ErrNoRows`, 400 si `db.EsDuplicado` (UNIQUE), 500 en el resto sin mostrar el SQL. Los `UPDATE` de un solo registro pasan por `unaFila` para devolver `sql.ErrNoRows` si no existe. Colores de jugador con `models.NormalizarColor`.
- **Desempates deterministas**: nunca dependas del orden de un `map` ni de un `ORDER BY fecha` sin `, id` (dos sesiones pueden tener la misma fecha).
- **Avatares**: se validan al guardar e importar con `models.NormalizarAvatar` y se pintan con `models.RenderAvatar` (función de template `renderAvatar`), que nunca inserta una clase sin validar.

### Auth admin

No hay sesiones ni hashing: `MiddlewareAdmin` compara la cookie `admin_auth` directamente con `ADMIN_PASSWORD` (la contraseña en claro es el valor de la cookie). Es deliberado para un tracker privado tras el HTTPS de Render. La cookie es `HttpOnly`, `SameSite=Lax` y `Secure` cuando la petición llega por HTTPS (`cookieAdmin`). Además, `MiddlewareAdmin` rechaza con 403 cualquier petición no-GET cuyo `Origin`/`Referer` no sea la propia web (`mismoOrigen`; acepta `Host`, `X-Forwarded-Host` y el host de `RENDER_EXTERNAL_URL`), como protección CSRF. Las operaciones destructivas piden re-confirmar la contraseña: `AdminBorrarTemporada` (borra una temporada y sus datos) y `AdminFarewell` (borra **todo** vía `TRUNCATE ... RESTART IDENTITY CASCADE`; exige además el texto literal `FAREWELL`).

## Gotchas importantes

- **`go.sum` debe estar commiteado** (ya lo está): el Dockerfile hace `COPY go.mod go.sum`. Si cambias dependencias, `go mod tidy` + commitear `go.sum` o el build de Render falla.
- **pgx en modo Simple Protocol**: `db.go` fija `cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol`. Es obligatorio con el pooler de Supabase (modo Transaction): sin ello aparece `prepared statement already exists` (SQLSTATE 42P05). No lo quites.
- **pgx no admite múltiples sentencias por `Exec`**: por eso `aplicarEsquema` ejecuta cada `CREATE TABLE`/`ALTER`/`INDEX` por separado. Mantén una sentencia por string. Las columnas nuevas se añaden con `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` (idempotente) en esa misma lista.
- Pool limitado a propósito (`MaxOpenConns(5)`) por el free tier de Supabase.
- **Keep-alive bajo demanda** (`keepAlive` en `main.go` + `internal/handlers/keepalive.go`): **solo actúa si el admin lo enciende** desde el panel (`POST /admin/keepalive`, duración de `HorasKeepAlive`, se apaga solo al vencer). Mientras está activo, cada 2 min hace `db.Ping` y un GET a `$RENDER_EXTERNAL_URL/healthz` (variable que Render define sola) para que el plan free no duerma el servicio; llamar a localhost no serviría, Render solo cuenta el tráfico que entra por su proxy. El estado vive en memoria (`AppHandlers.KeepAlive`): un reinicio lo apaga, a propósito. Apagado, Render duerme el servicio a los 15 min sin visitas. Para que Supabase no pause la BD (7 días sin actividad), `.github/workflows/despertar.yml` llama a `/healthz` cada 3 días (necesita la variable de repo `APP_URL`).
- **Modo enfrentamiento único** (`sesiones.enfrentamiento_unico`): cada pareja juega una vez, así que no puede haber A→B y B→A. El JS (`aplicarBloqueoInverso` en `main.js`) bloquea en rojo la casilla inversa en la vista detallada y en la matriz; `victoriaCruzada` en `admin.go` lo valida en servidor.
- **CI** (`.github/workflows/ci.yml`): en cada push/PR a `main` comprueba `gofmt`, que `go.mod`/`go.sum` estén al día (`go mod tidy`), `go vet`, `go test`, el build y `docker build`. Render debe tener *Auto-Deploy → "After CI Checks Pass"* para no desplegar si falla. Un error de sintaxis en una plantilla lo detecta `TestCargarTemplates` (`cmd/server`); si creas una plantilla nueva, añádela a su lista.
- Deploy (`render.yaml`): servicio Docker en Render. Variables a configurar a mano: `DATABASE_URL` y `ADMIN_PASSWORD` (`PORT` viene por defecto a 8080).
