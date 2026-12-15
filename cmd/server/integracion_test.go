package main

// Pruebas de extremo a extremo contra un PostgreSQL real: esquema, consultas SQL,
// handlers y plantillas a través del mismo router que usa la web. Cubren lo que los
// tests unitarios no ven: un SQL mal escrito o una plantilla que parsea bien pero falla
// al ejecutarse con datos reales (un campo mal escrito da un 500 solo en producción).
//
// Solo se ejecutan si MTG_TEST_DATABASE_URL apunta a una BD de pruebas, y esa BD SE
// VACÍA en cada test: por seguridad, el nombre de la base debe contener "test".
// En local:  ./scripts de pg_up (ver CLAUDE.md) y
//   MTG_TEST_DATABASE_URL="postgresql://postgres@localhost:54329/mtg_test?sslmode=disable" go test ./cmd/server
// En el CI corren con un PostgreSQL de servicio (.github/workflows/ci.yml).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/handlers"
	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
	"mtg-tracker/internal/version"
)

const claveAdminTest = "clave-de-pruebas"

// IDs de la temporada de prueba (las tablas se vacían con RESTART IDENTITY)
const (
	idAna, idBeto, idCarla, idDani, idEva = 1, 2, 3, 4, 5 // Dani está inactivo
	idTemp2025, idTemp2026                = 1, 2
	idSesionVieja, idDraft1               = 1, 2
)

// bdPruebas conecta con la BD de pruebas (o salta el test), aplica el esquema y la deja
// con la temporada de prueba.
func bdPruebas(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("MTG_TEST_DATABASE_URL")
	if dsn == "" {
		// En el CI la BD de servicio debe existir: si falta, que falle en vez de dar un
		// verde engañoso con todas las pruebas de integración saltadas
		if os.Getenv("CI") == "true" {
			t.Fatal("en el CI falta MTG_TEST_DATABASE_URL (ver .github/workflows/ci.yml)")
		}
		t.Skip("sin MTG_TEST_DATABASE_URL: se omiten las pruebas de integración")
	}
	if u, err := url.Parse(dsn); err != nil || !strings.Contains(strings.ToLower(u.Path), "test") {
		t.Fatalf("MTG_TEST_DATABASE_URL debe apuntar a una base cuyo nombre contenga \"test\" (se vacía entera): %q", dsn)
	}
	d, err := db.Inicializar(dsn)
	if err != nil {
		t.Fatalf("conectar con la BD de pruebas: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.ResetearTodo(d); err != nil {
		t.Fatalf("vaciar la BD de pruebas: %v", err)
	}
	sembrar(t, d)
	return d
}

// sembrar carga una temporada 2025 cerrada y una 2026 activa. En 2026 (activos): Ana 6V-2D,
// Beto 4V-4D, Carla 1V-7D, Eva 1V-2D; Dani (inactivo) 3V-0D. Eva tiene el avatar antiguo
// ms-snow para probar su corrección.
func sembrar(t *testing.T, d *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`INSERT INTO jugadores (nombre, color, avatar, activo) VALUES
			('Ana', '#e63946', 'ms-planeswalker', true), ('Beto', '#457b9d', 'ms-ability-flying', true),
			('Carla', '#2a9d8f', 'ms-creature', true), ('Dani', '#f4a261', 'ms-ability-trample', false),
			('Eva', '#9b5de5', 'ms-snow', true)`,
		`INSERT INTO temporadas (anio, estado) VALUES (2025, 'cerrada'), (2026, 'activa')`,
		`INSERT INTO sesiones (temporada_id, fecha, descripcion, enfrentamiento_unico) VALUES
			(1, '2025-06-01', 'Draft viejo', false), (2, '2026-03-01', 'Draft 1', true),
			(2, '2026-04-01', 'Draft 2', true), (2, '2026-05-01', 'Draft 3', true)`,
		// r1-2: sesión 1 · r3-6: draft 1 · r7-10: draft 2 · r11-13: draft 3
		`INSERT INTO resultados (sesion_id, jugador_id, notas) VALUES
			(1,1,''), (1,2,''),
			(2,1,'Elfos'), (2,2,''), (2,3,''), (2,4,''),
			(3,1,'Elfos'), (3,2,'Control'), (3,3,''), (3,5,''),
			(4,1,'Tokens'), (4,2,''), (4,3,'')`,
		`INSERT INTO victorias (resultado_id, rival_id) VALUES
			(1,2),
			(3,2), (3,3), (6,1), (6,2), (6,3), (4,3),
			(7,2), (7,3), (7,5), (8,3), (10,2), (9,5),
			(12,1), (11,3), (12,3)`,
		`INSERT INTO colores_jugados (resultado_id, color) VALUES
			(3,'G'), (3,'W'), (7,'G'), (11,'G'), (4,'U'), (8,'U'), (8,'B'), (12,'U'),
			(5,'R'), (9,'R'), (13,'R'), (13,'G'), (10,'B')`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatalf("sembrar la BD de pruebas: %v\n%s", err, q)
		}
	}
}

// router monta la web completa (plantillas + handlers + rutas) sobre la BD dada.
func router(t *testing.T, d *sql.DB) http.Handler {
	t.Helper()
	irARaiz(t)
	t.Setenv("ADMIN_PASSWORD", claveAdminTest)
	return nuevoRouter(handlers.NuevoAppHandlers(d, cargarTemplates()))
}

// pedir lanza una petición contra el router y devuelve la respuesta grabada.
func pedir(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(h http.Handler, ruta string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", ruta, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return pedir(h, req)
}

func post(h http.Handler, ruta string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", ruta, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return pedir(h, req)
}

func TestIntegracionPaginasPublicas(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)

	casos := []struct {
		ruta      string
		estado    int
		contiene  []string
		noContien []string
	}{
		{"/", 200, []string{`rk-lider-nombre">Ana<`, "2 victorias por delante de Beto", "Rey de la mesa", `<div class="rk-kpis">`, "<span>Último draft</span>"}, []string{"Dani", `href="/tv?temporada=`}},
		{fmt.Sprintf("/?temporada=%d", idTemp2025), 200, []string{"Temporada cerrada", "Campeón de la temporada"}, nil},
		{"/historial", 200, []string{"Draft 3"}, nil},
		{fmt.Sprintf("/sesion/%d", idDraft1), 200, []string{"Draft 1", "Dani"}, nil},
		{"/sesion/9999", 404, nil, nil},
		{"/estadisticas", 200, []string{"Carrera por los títulos"}, nil},
		{fmt.Sprintf("/estadisticas?j1=%d&j2=%d", idAna, idBeto), 200, nil, nil},
		{fmt.Sprintf("/jugador/%d", idAna), 200, []string{"#1", `class="carta marco`, "Criatura legendaria", "Evolución del Elo", "Contra cada rival", `class="rivales-nombre"`}, nil},
		{fmt.Sprintf("/jugador/%d", idDani), 200, []string{"fuera del ranking"}, []string{`class="carta marco`}},
		{"/jugador/9999", 404, nil, nil},
		{"/logros", 200, []string{"Rey de la mesa", "Las cartas de la temporada", "Provisional"}, nil},
		{fmt.Sprintf("/logros?temporada=%d", idTemp2025), 200, []string{"Palmarés de la temporada"}, nil},
		{"/tv", 200, []string{`rk-lider-nombre">Ana<`}, []string{"Dani"}},
		{"/changelog", 200, []string{version.Version}, nil},
		{fmt.Sprintf("/temporada/%d/resumen", idTemp2026), 200, []string{"Clasificación final", "Carrera por los títulos"}, nil},
		{fmt.Sprintf("/temporada/%d/resumen", idTemp2025), 200, []string{"Palmarés"}, nil},
		{"/temporada/9999/resumen", 404, nil, nil},
		{"/dado", 200, []string{`class="nav-admin" aria-label="Admin"`, `aria-label="Extras`, `href="/tv" class="nav-menu-tile"`, `href="/vidas" class="nav-menu-tile"`, `href="/reglamento" class="nav-menu-tile"`}, nil},
		{"/reglamento", 200, []string{`id="toque-mortal"`, "Deathtouch", `id="e14"`, `id="rg-q"`, `id="pertrechar"`, `data-tipo="palabra"`, `id="e37"`, `data-tipo="draft"`, `id="teletransportar"`, `id="e71"`, `id="tramar"`, `id="e101"`, `id="profetizar"`, `id="nevado"`, `id="e138"`, `data-tipo="commander"`, `id="planeswalker"`, `id="e168"`, `id="velo"`, `id="e209"`, `id="prestigio"`, `id="e235"`, `id="heroismo"`, `id="e248"`, `id="milagro"`, `id="e260"`, `id="amparar"`, `id="e276"`, `id="bushido"`, `id="e294"`, `id="lanzar"`, `id="e325"`, `id="e345"`}, nil},
		{"/reglamento?q=scry", 200, []string{`id="adivinar"`}, nil},
		{"/reglamento?q=sideboard", 200, []string{`id="banquillo"`}, nil},
		{"/reglamento?q=devoid", 200, []string{`id="vacio"`}, nil},
		{"/reglamento?q=undying", 200, []string{`id="resiliencia"`}, nil},
		{"/reglamento?q=partner", 200, []string{`id="camarada"`}, nil},
		{"/reglamento?q=exert", 200, []string{`id="espolear"`}, nil},
		{"/reglamento?q=rally", 200, []string{`id="alianza"`}, nil},
		{"/reglamento?q=outlast", 200, []string{`id="supervivencia"`}, nil},
		{"/reglamento?q=miracle", 200, []string{`id="milagro"`}, nil},
		{"/reglamento?q=splice", 200, []string{`id="empalmar"`}, nil},
		{"/reglamento?q=split+second", 200, []string{`id="fraccion-de-segundo"`}, nil},
		{"/reglamento?modo=cartas&q=rogar", 200, []string{`data-modo="cartas"`, `id="rg-cartas"`, `/static/js/cartas.js?v=`}, nil},
		{"/reglamento", 200, []string{`id="rg-btn-test"`, `id="rg-test"`, `/static/js/test-reglas.js?v=`, `id="rg-duda-form"`, `action="/reglamento/duda"`, `name="web" class="rg-trampa"`}, nil},
		{"/vidas", 200, []string{`href="/commander"`}, nil},
		{"/commander", 200, []string{`id="cmd-tpl"`, `/static/js/commander.js?v=`, `href="/vidas"`}, nil},
		{"/healthz", 200, []string{"ok"}, nil},
		{"/version", 200, []string{version.Version}, nil},
		{"/sw.js", 200, []string{"CACHE"}, nil},
		{"/static/css/main.css", 200, []string{".rk-tabla"}, nil},
		{"/no-existe", 404, nil, nil},
	}
	for _, c := range casos {
		rec := get(h, c.ruta)
		cuerpo := rec.Body.String()
		if rec.Code != c.estado {
			t.Errorf("GET %s: %d, quiero %d\n%s", c.ruta, rec.Code, c.estado, recortar(cuerpo))
			continue
		}
		if strings.Contains(cuerpo, "Error al renderizar") {
			t.Errorf("GET %s: la plantilla falla al ejecutarse", c.ruta)
		}
		for _, s := range c.contiene {
			if !strings.Contains(cuerpo, s) {
				t.Errorf("GET %s: no contiene %q", c.ruta, s)
			}
		}
		for _, s := range c.noContien {
			if strings.Contains(cuerpo, s) {
				t.Errorf("GET %s: contiene %q y no debería", c.ruta, s)
			}
		}
	}
}

func TestIntegracionAvatarNieveCorregido(t *testing.T) {
	d := bdPruebas(t)
	// El esquema se aplica en cada arranque: la corrección de ms-snow debe hacerse sola
	if _, err := db.Inicializar(os.Getenv("MTG_TEST_DATABASE_URL")); err != nil {
		t.Fatal(err)
	}
	var avatar string
	if err := d.QueryRow(`SELECT avatar FROM jugadores WHERE id = $1`, idEva).Scan(&avatar); err != nil {
		t.Fatal(err)
	}
	if avatar != "ms-s" {
		t.Errorf("avatar de Eva tras arrancar: %q, quiero ms-s", avatar)
	}
}

func TestIntegracionRankingYDatosDeLogros(t *testing.T) {
	d := bdPruebas(t)

	ranking, err := db.ObtenerRanking(d, idTemp2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranking) == 0 || ranking[0].Jugador.Nombre != "Ana" || ranking[0].Victorias != 6 || ranking[0].Derrotas != 2 {
		t.Fatalf("líder del ranking: %+v", ranking[0])
	}
	for _, f := range ranking {
		if f.Jugador.Activo != (f.Jugador.ID != idDani) {
			t.Errorf("%s: Activo = %v en el ranking", f.Jugador.Nombre, f.Jugador.Activo)
		}
	}

	// Los datos del cálculo de logros cuadran con el ranking y con el Elo
	datos, err := db.ObtenerDatosLogros(d, idTemp2026)
	if err != nil {
		t.Fatal(err)
	}
	v, dd := map[int]int{}, map[int]int{}
	for _, s := range datos.Sesiones {
		presentes := map[int]bool{}
		for _, p := range s.Participaciones {
			presentes[p.JugadorID] = true
		}
		for _, p := range s.Participaciones {
			v[p.JugadorID] += len(p.Victorias)
			for _, r := range p.Victorias {
				if presentes[r] {
					dd[r]++
				}
			}
		}
	}
	for _, f := range ranking {
		if f.Victorias != v[f.Jugador.ID] || f.Derrotas != dd[f.Jugador.ID] {
			t.Errorf("%s: ranking %d-%d, logros %d-%d", f.Jugador.Nombre, f.Victorias, f.Derrotas, v[f.Jugador.ID], dd[f.Jugador.ID])
		}
	}
	elo, err := db.ObtenerElo(d, idTemp2026)
	if err != nil {
		t.Fatal(err)
	}
	for id, r := range elo {
		if datos.EloFinal[id] != r.Rating {
			t.Errorf("Elo del jugador %d: logros %v, ranking %v", id, datos.EloFinal[id], r.Rating)
		}
	}

	// Y el palmarés sale de esos datos: Ana es Rey de la mesa; Dani (inactivo) no opta
	res := logros.Calcular(datos)
	for _, tit := range res.Titulos {
		if tit.Clave == "rey-mesa" && (len(tit.Ganadores) != 1 || tit.Ganadores[0].Jugador.ID != idAna) {
			t.Errorf("rey de la mesa: %+v", tit.Ganadores)
		}
	}
	if res.VitrinaDe(idDani) != nil {
		t.Error("Dani (inactivo) tiene vitrina")
	}
}

// login entra como admin y devuelve la cookie de sesión.
func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	if rec := post(h, "/admin/login", url.Values{"password": {"mala"}}); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Contraseña incorrecta") {
		t.Fatalf("login con contraseña mala: %d", rec.Code)
	}
	rec := post(h, "/admin/login", url.Values{"password": {claveAdminTest}})
	if rec.Code != http.StatusFound {
		t.Fatalf("login: %d, quiero 302", rec.Code)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "admin_auth" {
			return c
		}
	}
	t.Fatal("el login no devuelve la cookie admin_auth")
	return nil
}

func TestIntegracionAdmin(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)

	// Sin sesión, el admin redirige al login
	if rec := get(h, "/admin"); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin sin sesión: %d → %q", rec.Code, rec.Header().Get("Location"))
	}
	ck := login(t, h)

	// Las páginas del admin se pintan
	for _, ruta := range []string{"/admin", "/admin/importar", fmt.Sprintf("/admin/sesion/%d/resultados", idDraft1),
		fmt.Sprintf("/admin/jugador/%d/editar", idAna)} {
		if rec := get(h, ruta, ck); rec.Code != 200 || strings.Contains(rec.Body.String(), "Error al renderizar") {
			t.Errorf("GET %s: %d\n%s", ruta, rec.Code, recortar(rec.Body.String()))
		}
	}

	// En el panel, "Nueva sesión" (lo más usado) va antes que "Nueva temporada"
	if panel := get(h, "/admin", ck).Body.String(); !antesQue(panel, ">Nueva sesión<", ">Nueva temporada<") {
		t.Error("en el panel de admin, \"Nueva sesión\" debe ir antes que \"Nueva temporada\"")
	}
	// La tarjeta «Versión» enseña la versión desplegada y enlaza al changelog
	if panel := get(h, "/admin", ck).Body.String(); !strings.Contains(panel, `<span class="admin-version-num">v`+version.Version+`</span>`) || !strings.Contains(panel, `href="/changelog" class="admin-version-enlace"`) {
		t.Error("el panel de admin debe enseñar la versión y el enlace al changelog")
	}

	// Protección CSRF: un POST desde otra web se rechaza
	req := httptest.NewRequest("POST", "/admin/jugador/crear", strings.NewReader("nombre=Intruso"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://otra-web.example")
	req.AddCookie(ck)
	if rec := pedir(h, req); rec.Code != http.StatusForbidden {
		t.Errorf("POST con Origin ajeno: %d, quiero 403", rec.Code)
	}

	// Crear una sesión nueva en 2026
	rec := post(h, "/admin/sesion/crear", url.Values{"temporada_id": {fmt.Sprint(idTemp2026)}, "fecha": {"2026-06-01"}, "descripcion": {"Draft 4"}}, ck)
	if rec.Code != http.StatusFound || !strings.HasPrefix(rec.Header().Get("Location"), "/admin/sesion/") {
		t.Fatalf("crear sesión: %d → %q\n%s", rec.Code, rec.Header().Get("Location"), recortar(rec.Body.String()))
	}
	var nueva int
	fmt.Sscanf(rec.Header().Get("Location"), "/admin/sesion/%d/resultados", &nueva)

	// Victorias cruzadas en modo "cada pareja una vez": se rechaza sin guardar nada
	rec = post(h, fmt.Sprintf("/admin/sesion/%d/resultados", nueva), url.Values{
		"fecha": {"2026-06-01"}, "descripcion": {"Draft 4"}, "enfrentamiento_unico": {"on"},
		"jugadores_sesion":                {fmt.Sprintf("%d,%d", idAna, idBeto)},
		fmt.Sprintf("victoria_%d", idAna): {fmt.Sprint(idBeto)}, fmt.Sprintf("victoria_%d", idBeto): {fmt.Sprint(idAna)},
	}, ck)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("victoria cruzada: %d, quiero 400", rec.Code)
	}
	if n := contar(t, d, `SELECT COUNT(*) FROM resultados WHERE sesion_id = $1`, nueva); n != 0 {
		t.Errorf("tras un envío rechazado hay %d resultados guardados", n)
	}

	// Guardar resultados: Ana gana a Beto y a Carla (con colores y notas)
	rec = post(h, fmt.Sprintf("/admin/sesion/%d/resultados", nueva), url.Values{
		"fecha": {"2026-06-01"}, "descripcion": {"Draft 4"}, "enfrentamiento_unico": {"on"},
		"jugadores_sesion":                {fmt.Sprintf("%d,%d,%d", idAna, idBeto, idCarla)},
		fmt.Sprintf("victoria_%d", idAna): {fmt.Sprint(idBeto), fmt.Sprint(idCarla)},
		fmt.Sprintf("color_%d", idAna):    {"G", "W"},
		fmt.Sprintf("notas_%d", idAna):    {"Elfos"},
	}, ck)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != fmt.Sprintf("/sesion/%d", nueva) {
		t.Fatalf("guardar resultados: %d → %q\n%s", rec.Code, rec.Header().Get("Location"), recortar(rec.Body.String()))
	}
	ranking, _ := db.ObtenerRanking(d, idTemp2026)
	if ranking[0].Jugador.ID != idAna || ranking[0].Victorias != 8 {
		t.Errorf("tras guardar, el líder es %s con %d victorias; quiero Ana con 8", ranking[0].Jugador.Nombre, ranking[0].Victorias)
	}
	if rec := get(h, fmt.Sprintf("/sesion/%d", nueva)); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Elfos") {
		t.Errorf("detalle de la sesión nueva: %d", rec.Code)
	}

	// Jugadores: crear, duplicado y desactivar
	if rec := post(h, "/admin/jugador/crear", url.Values{"nombre": {"Fran"}, "color": {"#123456"}, "avatar": {"ms-s"}}, ck); rec.Code != http.StatusFound {
		t.Errorf("crear jugador: %d", rec.Code)
	}
	if rec := post(h, "/admin/jugador/crear", url.Values{"nombre": {"Fran"}}, ck); rec.Code != http.StatusBadRequest {
		t.Errorf("crear jugador duplicado: %d, quiero 400", rec.Code)
	}
	if rec := post(h, "/admin/jugador/toggle", url.Values{"id": {fmt.Sprint(idBeto)}, "activo": {"false"}}, ck); rec.Code != http.StatusFound {
		t.Errorf("desactivar jugador: %d", rec.Code)
	}
	if body := get(h, "/").Body.String(); strings.Contains(body, "Beto") {
		t.Error("Beto, recién desactivado, sigue en el ranking")
	}

	// Borrar la sesión: con contraseña mala no, con la buena sí
	ruta := fmt.Sprintf("/admin/sesion/%d/borrar", nueva)
	if rec := post(h, ruta, url.Values{"password": {"mala"}}, ck); rec.Code != http.StatusUnauthorized {
		t.Errorf("borrar sesión con contraseña mala: %d, quiero 401", rec.Code)
	}
	if rec := post(h, ruta, url.Values{"password": {claveAdminTest}}, ck); rec.Code != http.StatusFound {
		t.Errorf("borrar sesión: %d", rec.Code)
	}
	if n := contar(t, d, `SELECT COUNT(*) FROM sesiones WHERE id = $1`, nueva); n != 0 {
		t.Error("la sesión sigue existiendo tras borrarla")
	}
}

func TestIntegracionBackupIdaYVuelta(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	ck := login(t, h)

	antes, _ := db.ObtenerRanking(d, idTemp2026)
	if _, err := d.Exec(`UPDATE sesiones SET coleccion = 'DSK', rondas_sugeridas = true WHERE id = $1`, idDraft1); err != nil {
		t.Fatal(err)
	}

	rec := get(h, "/admin/exportar", ck)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("exportar: %d (%q)", rec.Code, rec.Header().Get("Content-Disposition"))
	}
	backup := rec.Body.Bytes()
	if !json.Valid(backup) {
		t.Fatal("el backup no es JSON válido")
	}

	// Vaciar la BD e importar el backup por el formulario del admin
	if err := db.ResetearTodo(d); err != nil {
		t.Fatal(err)
	}
	var cuerpo bytes.Buffer
	mw := multipart.NewWriter(&cuerpo)
	fw, _ := mw.CreateFormFile("backup_file", "backup.json")
	io.Copy(fw, bytes.NewReader(backup))
	mw.Close()
	req := httptest.NewRequest("POST", "/admin/importar", &cuerpo)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(ck)
	if rec := pedir(h, req); rec.Code != 200 || strings.Contains(rec.Body.String(), "Error al importar") {
		t.Fatalf("importar: %d\n%s", rec.Code, recortar(rec.Body.String()))
	}

	// El ranking (victorias, derrotas, Elo, estado activo) queda igual que antes. El
	// avatar sale normalizado: el ms-snow antiguo de Eva se importa ya como ms-s
	despues, err := db.ObtenerRanking(d, idTemp2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(despues) != len(antes) {
		t.Fatalf("ranking tras importar: %d filas, antes %d", len(despues), len(antes))
	}
	for i := range antes {
		a, b := antes[i], despues[i]
		if a.Jugador.Nombre != b.Jugador.Nombre || a.Victorias != b.Victorias || a.Derrotas != b.Derrotas ||
			a.Elo != b.Elo || a.Jugador.Activo != b.Jugador.Activo || models.NormalizarAvatar(a.Jugador.Avatar) != b.Jugador.Avatar {
			t.Errorf("fila %d: antes %+v, después %+v", i+1, a, b)
		}
	}
	// La colección de la sesión también vuelve
	if n := contar(t, d, `SELECT COUNT(*) FROM sesiones WHERE coleccion = 'DSK'`); n != 1 {
		t.Errorf("tras importar hay %d sesiones con la colección DSK, quiero 1", n)
	}
	// Y las rondas sugeridas de esa sesión
	if n := contar(t, d, `SELECT COUNT(*) FROM sesiones WHERE rondas_sugeridas`); n != 1 {
		t.Errorf("tras importar hay %d sesiones con rondas sugeridas, quiero 1", n)
	}
	// Y la web sigue funcionando con los datos importados
	if rec := get(h, "/logros"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Rey de la mesa") {
		t.Errorf("/logros tras importar: %d", rec.Code)
	}
}

// antesQue indica si a aparece en s antes que b (y ambos aparecen).
func antesQue(s, a, b string) bool {
	ia, ib := strings.Index(s, a), strings.Index(s, b)
	return ia >= 0 && ib >= 0 && ia < ib
}

// TestIntegracionRondasSugeridas: la opción se apunta al crear la sesión y en Registrar
// resultados, solo cuenta con «cada pareja se enfrenta una sola vez» y, activa, la página
// pública de la sesión trae el botón «Sugerir emparejamientos» con los datos que necesita.
func TestIntegracionRondasSugeridas(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	ck := login(t, h)
	rondasDe := func(id int) bool {
		var r bool
		if err := d.QueryRow(`SELECT rondas_sugeridas FROM sesiones WHERE id = $1`, id).Scan(&r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	crear := func(form url.Values) int {
		form.Set("temporada_id", fmt.Sprint(idTemp2026))
		form.Set("fecha", "2026-06-01")
		rec := post(h, "/admin/sesion/crear", form, ck)
		var id int
		fmt.Sscanf(rec.Header().Get("Location"), "/admin/sesion/%d/resultados", &id)
		if id == 0 {
			t.Fatalf("crear sesión: %d %s", rec.Code, recortar(rec.Body.String()))
		}
		return id
	}

	// La casilla está en Nueva sesión, justo después de «una sola vez»
	if panel := get(h, "/admin", ck).Body.String(); !antesQue(panel, `name="enfrentamiento_unico" checked`, `name="rondas_sugeridas" class="rondas-sugeridas"`) {
		t.Error("en Nueva sesión falta la casilla de rondas sugeridas después de «una sola vez»")
	}
	// Sin «una sola vez» no se guarda aunque llegue marcada
	if id := crear(url.Values{"rondas_sugeridas": {"on"}}); rondasDe(id) {
		t.Error("sin «una sola vez» las rondas sugeridas no deben guardarse")
	}
	id := crear(url.Values{"enfrentamiento_unico": {"on"}, "rondas_sugeridas": {"on"}})
	if !rondasDe(id) {
		t.Fatal("con «una sola vez» las rondas sugeridas deben guardarse")
	}
	// Registrar resultados: casilla marcada en los dos formularios, pero sin emparejamientos
	cuerpo := get(h, fmt.Sprintf("/admin/sesion/%d/resultados", id), ck).Body.String()
	if strings.Count(cuerpo, `class="rondas-sugeridas" data-form=`) != 2 || strings.Count(cuerpo, `name="rondas_sugeridas" class="rondas-sugeridas" data-form="form-resultados" checked`) != 1 {
		t.Error("Registrar resultados debe traer la casilla de rondas sugeridas, marcada, en los dos formularios")
	}
	if strings.Contains(cuerpo, `id="rondas"`) || strings.Contains(cuerpo, "rondas.js") {
		t.Error("los emparejamientos van en la página de la sesión, no en Registrar resultados")
	}
	sesion := func() string { return get(h, fmt.Sprintf("/sesion/%d", id)).Body.String() }
	if strings.Contains(sesion(), `id="btn-emparejar"`) {
		t.Error("sin resultados guardados no hay nada que emparejar")
	}
	// Guardar sin «una sola vez» la desactiva; guardar con las dos la vuelve a activar
	base := url.Values{"fecha": {"2026-06-01"}, "jugadores_sesion": {fmt.Sprintf("%d,%d", idAna, idBeto)}}
	form := url.Values{"rondas_sugeridas": {"on"}}
	for k, v := range base {
		form[k] = v
	}
	if rec := post(h, fmt.Sprintf("/admin/sesion/%d/resultados", id), form, ck); rec.Code != http.StatusFound || rondasDe(id) {
		t.Errorf("guardar sin «una sola vez»: %d, rondas sugeridas = %v (quiero false)", rec.Code, rondasDe(id))
	}
	if strings.Contains(sesion(), `id="btn-emparejar"`) {
		t.Error("sin «una sola vez» la sesión no debe ofrecer emparejamientos")
	}
	// Guardar con las dos (aunque falten enfrentamientos) lleva a la página de la sesión, que
	// ofrece el botón, el script y, en cada jugador, a quién venció
	form.Set("enfrentamiento_unico", "on")
	form.Set("jugadores_sesion", fmt.Sprintf("%d,%d,%d", idAna, idBeto, idCarla))
	form.Set(fmt.Sprintf("victoria_%d", idAna), fmt.Sprint(idBeto))
	rec := post(h, fmt.Sprintf("/admin/sesion/%d/resultados", id), form, ck)
	if rec.Code != http.StatusFound || !rondasDe(id) || rec.Header().Get("Location") != fmt.Sprintf("/sesion/%d", id) {
		t.Errorf("guardar con las dos: %d → %q, rondas sugeridas = %v", rec.Code, rec.Header().Get("Location"), rondasDe(id))
	}
	pagina := sesion()
	if !strings.Contains(pagina, `id="btn-emparejar"`) || !antesQue(pagina, "/static/js/rondas.js", "/static/js/main.js") ||
		!strings.Contains(pagina, fmt.Sprintf(`data-jug="%d" data-vence="%d"`, idAna, idBeto)) || !antesQue(pagina, `id="btn-emparejar"`, `class="resultado-card"`) {
		t.Error("la página de la sesión debe traer el botón antes de los resultados, rondas.js antes que main.js y a quién venció cada jugador")
	}
	// Sin la casilla, no hay botón
	if _, err := d.Exec(`UPDATE sesiones SET rondas_sugeridas = false WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sesion(), `id="btn-emparejar"`) {
		t.Error("sin la casilla «Rondas sugeridas» la sesión no debe ofrecer emparejamientos")
	}
}

func TestIntegracionDadoHistorialVisible(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	// El historial va entre el dado y el botón TIRAR (al final de la página lo tapaba la
	// barra inferior del móvil)
	cuerpo := get(h, "/dado").Body.String()
	if !antesQue(cuerpo, `id="dado-zona"`, `id="dado-historial"`) || !antesQue(cuerpo, `id="dado-historial"`, `id="dado-tirar"`) {
		t.Error("en /dado el historial debe ir entre el dado y el botón TIRAR")
	}
}

// TestIntegracionColeccion: la colección de un draft se apunta desde el admin (se reconoce
// por código, por la sugerencia o por el nombre), se ve en el historial y en la sesión con
// sus mecánicas del reglamento, y Estadísticas la resume.
func TestIntegracionColeccion(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	ck := login(t, h)
	coleccionDe := func(id int) string {
		var c string
		if err := d.QueryRow(`SELECT coleccion FROM sesiones WHERE id = $1`, id).Scan(&c); err != nil {
			t.Fatal(err)
		}
		return c
	}

	// Crear una sesión escribiendo el código en minúsculas: se guarda el código
	rec := post(h, "/admin/sesion/crear", url.Values{"temporada_id": {fmt.Sprint(idTemp2026)}, "fecha": {"2026-06-01"},
		"descripcion": {"Draft 4"}, "coleccion": {"dsk"}}, ck)
	var nueva int
	fmt.Sscanf(rec.Header().Get("Location"), "/admin/sesion/%d/resultados", &nueva)
	if nueva == 0 || coleccionDe(nueva) != "DSK" {
		t.Fatalf("crear sesión con colección: %d, guardada %q", rec.Code, coleccionDe(nueva))
	}
	// El formulario de resultados la muestra como la sugerencia completa, en los dos formularios
	cuerpo := get(h, fmt.Sprintf("/admin/sesion/%d/resultados", nueva), ck).Body.String()
	if !strings.Contains(cuerpo, `name="coleccion" class="form-input" list="lista-colecciones" autocomplete="off" value="DSK — Duskmourn: House of Horror (2024)"`) ||
		!strings.Contains(cuerpo, `<input type="hidden" name="coleccion" value="DSK — Duskmourn: House of Horror (2024)">`) ||
		!strings.Contains(cuerpo, `<datalist id="lista-colecciones"><option value="TRK — Star Trek (2026)">`) {
		t.Error("el formulario de resultados no rellena la colección o le faltan las sugerencias")
	}

	// Guardar los resultados de un draft con el nombre de la colección, y otro con texto libre
	if rec := post(h, fmt.Sprintf("/admin/sesion/%d/resultados", idDraft1), url.Values{
		"fecha": {"2026-03-01"}, "descripcion": {"Draft 1"}, "coleccion": {"Duskmourn: House of Horror"},
		"enfrentamiento_unico": {"on"}, "jugadores_sesion": {"1,2"}, "victoria_1": {"2"},
	}, ck); rec.Code != http.StatusFound {
		t.Fatalf("guardar resultados: %d %s", rec.Code, recortar(rec.Body.String()))
	}
	if c := coleccionDe(idDraft1); c != "DSK" {
		t.Errorf("por el nombre se guarda el código: %q", c)
	}
	if _, err := d.Exec(`UPDATE sesiones SET coleccion = 'Cubo de Ana' WHERE id = 3`); err != nil {
		t.Fatal(err)
	}

	if cuerpo := get(h, "/historial").Body.String(); !strings.Contains(cuerpo, `class="col-chip" title="Duskmourn: House of Horror">DSK</span>`) ||
		!strings.Contains(cuerpo, `class="col-chip" title="Cubo de Ana">Cubo de Ana</span>`) {
		t.Error("el historial no muestra la colección de los drafts")
	}
	cuerpo = get(h, fmt.Sprintf("/sesion/%d", idDraft1)).Body.String()
	if !strings.Contains(cuerpo, "Mecánicas de Duskmourn: House of Horror en el reglamento") || !strings.Contains(cuerpo, `class="col-mecanica"`) {
		t.Error("la sesión no enlaza a las mecánicas de su colección")
	}
	cuerpo = get(h, "/estadisticas").Body.String()
	if !strings.Contains(cuerpo, "Por colección") || !strings.Contains(cuerpo, "Cubo de Ana") {
		t.Error("Estadísticas no resume los drafts por colección")
	}
}

// TestIntegracionProximoDraft: el admin apunta el próximo draft, la portada lo muestra con su
// tarjeta (también sin temporadas) y el .ics lo da como hora local; al quitarlo desaparece.
func TestIntegracionProximoDraft(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	ck := login(t, h)

	// Sin fecha: ni tarjeta ni .ics
	if strings.Contains(get(h, "/").Body.String(), `id="proximo-draft"`) {
		t.Error("sin próximo draft no debe salir la tarjeta")
	}
	if rec := get(h, "/proximo-draft.ics"); rec.Code != http.StatusNotFound {
		t.Errorf("/proximo-draft.ics sin fecha: %d, quiero 404", rec.Code)
	}
	if rec := post(h, "/admin/proximo", url.Values{"cuando": {"mañana"}}, ck); rec.Code != http.StatusBadRequest {
		t.Errorf("fecha no válida: %d, quiero 400", rec.Code)
	}

	// Apuntarlo (en el futuro lejano, para que el test no caduque)
	if rec := post(h, "/admin/proximo", url.Values{"cuando": {"2099-01-09T18:00"}}, ck); rec.Code != http.StatusFound {
		t.Fatalf("guardar el próximo draft: %d %s", rec.Code, recortar(rec.Body.String()))
	}
	cuerpo := get(h, "/").Body.String()
	if !strings.Contains(cuerpo, `id="proximo-draft" data-cuando="2099-01-09T18:00"`) ||
		!strings.Contains(cuerpo, "viernes 9 de enero de 2099 · 18:00") || !strings.Contains(cuerpo, `href="/proximo-draft.ics"`) ||
		!strings.Contains(cuerpo, "/static/js/proximo.js?v=") {
		t.Error("la portada no muestra la tarjeta del próximo draft")
	}
	if strings.Contains(get(h, fmt.Sprintf("/?temporada=%d", idTemp2025)).Body.String(), `id="proximo-draft"`) {
		t.Error("mirando una temporada cerrada no debe salir el próximo draft")
	}
	if cuerpo := get(h, "/admin", ck).Body.String(); !strings.Contains(cuerpo, `name="cuando" class="form-input" value="2099-01-09T18:00"`) {
		t.Error("el panel de admin no rellena la fecha del próximo draft")
	}
	rec := get(h, "/proximo-draft.ics")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/calendar") ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), `filename="draft-2099-01-09.ics"`) ||
		!strings.Contains(rec.Body.String(), "\r\nDTSTART:20990109T180000\r\n") {
		t.Errorf("/proximo-draft.ics: %d %q\n%s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}

	// Cambiarlo sustituye la fecha (una sola fila)
	post(h, "/admin/proximo", url.Values{"cuando": {"2099-02-06T17:30"}}, ck)
	if n := contar(t, d, `SELECT COUNT(*) FROM proximo_draft`); n != 1 {
		t.Errorf("hay %d filas de próximo draft, quiero 1", n)
	}
	if !strings.Contains(get(h, "/").Body.String(), `data-cuando="2099-02-06T17:30"`) {
		t.Error("al cambiar la fecha la portada no muestra la nueva")
	}

	// Quitarlo
	if rec := post(h, "/admin/proximo/borrar", url.Values{}, ck); rec.Code != http.StatusFound {
		t.Fatalf("quitar el próximo draft: %d", rec.Code)
	}
	if strings.Contains(get(h, "/").Body.String(), `id="proximo-draft"`) {
		t.Error("tras quitarlo sigue saliendo la tarjeta")
	}

	// Sin sesión de admin no se puede apuntar
	if rec := post(h, "/admin/proximo", url.Values{"cuando": {"2099-01-09T18:00"}}); rec.Code == http.StatusFound && contar(t, d, `SELECT COUNT(*) FROM proximo_draft`) != 0 {
		t.Error("sin sesión de admin se ha podido apuntar el próximo draft")
	}

	// Farewell (ResetearTodo) también lo borra, y sin temporadas la tarjeta se sigue viendo
	post(h, "/admin/proximo", url.Values{"cuando": {"2099-03-06T18:00"}}, ck)
	if err := db.ResetearTodo(d); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, d, `SELECT COUNT(*) FROM proximo_draft`); n != 0 {
		t.Errorf("ResetearTodo deja %d filas de próximo draft", n)
	}
	if err := db.GuardarProximoDraft(d, time.Date(2099, 3, 6, 18, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get(h, "/").Body.String(), `data-cuando="2099-03-06T18:00"`) {
		t.Error("sin temporadas la portada también debe mostrar el próximo draft")
	}
}

// TestIntegracionSalonDeLaFama: la sección de Logros junta todas las temporadas (también
// mirando otra), con la en curso como provisional y los inactivos incluidos (es historia).
func TestIntegracionSalonDeLaFama(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	for _, ruta := range []string{"/logros", fmt.Sprintf("/logros?temporada=%d", idTemp2025)} {
		cuerpo := get(h, ruta).Body.String()
		i := strings.Index(cuerpo, `id="salon"`)
		if i < 0 {
			t.Errorf("%s: falta el salón de la fama", ruta)
			continue
		}
		salon := cuerpo[i:]
		for _, quiero := range []string{
			`href="#salon"`, // el enlace de arriba de la página
			"Campeones", "Récords", "Clasificación histórica",
			// 2026 en curso: Ana, Beto y Dani (inactivo, pero es historia)
			`2026 <span class="salon-prov">en curso</span>`, "Dani",
			// 2025 cerrada: campeona Ana con 1V–0D
			`<div class="salon-anio">2025</div>`, "1V–0D",
			"Más victorias en una temporada", "Más drafts jugados",
		} {
			if !strings.Contains(salon, quiero) && !strings.Contains(cuerpo, quiero) {
				t.Errorf("%s: al salón le falta %q", ruta, quiero)
			}
		}
	}
}

// TestIntegracionDudas: cualquiera envía una duda desde el reglamento (nombre opcional), caben
// 10 pendientes y la 11.ª se descarta avisando; el admin las resuelve o borra.
func TestIntegracionDudas(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	ck := login(t, h)
	enviar := func(texto, autor string, extra map[string]string) *httptest.ResponseRecorder {
		form := url.Values{"texto": {texto}, "autor": {autor}}
		req := httptest.NewRequest("POST", "/reglamento/duda", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		for k, v := range extra {
			if k == "web" {
				form.Set("web", v)
				req = httptest.NewRequest("POST", "/reglamento/duda", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				req.Header.Set("Accept", "application/json")
			} else {
				req.Header.Set(k, v)
			}
		}
		return pedir(h, req)
	}
	respuesta := func(rec *httptest.ResponseRecorder) (bool, string) {
		var r struct {
			OK      bool   `json:"ok"`
			Mensaje string `json:"mensaje"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
			t.Fatalf("respuesta no JSON (%d): %s", rec.Code, rec.Body.String())
		}
		return r.OK, r.Mensaje
	}
	pendientes := func() int { return contar(t, d, `SELECT COUNT(*) FROM dudas WHERE NOT resuelta`) }

	if rec := enviar("¿El daño de comandante cuenta con infectar?", "  Ana  ", nil); rec.Code != 200 {
		t.Fatalf("enviar una duda: %d %s", rec.Code, rec.Body.String())
	} else if ok, _ := respuesta(rec); !ok {
		t.Error("la duda debería aceptarse")
	}
	var autor string
	d.QueryRow(`SELECT autor FROM dudas ORDER BY id LIMIT 1`).Scan(&autor)
	if autor != "Ana" {
		t.Errorf("el nombre se guarda sin espacios de más: %q", autor)
	}
	if rec := enviar("   ", "", nil); rec.Code != 400 {
		t.Errorf("duda vacía: %d, quiero 400", rec.Code)
	}
	if rec := enviar(strings.Repeat("a", 501), "", nil); rec.Code != 400 {
		t.Errorf("duda de 501 caracteres: %d, quiero 400", rec.Code)
	}
	if rec := enviar("Desde otra web", "", map[string]string{"Origin": "https://otra.example"}); rec.Code != 403 {
		t.Errorf("duda desde otra web: %d, quiero 403", rec.Code)
	}
	if rec := enviar("Soy un bot", "", map[string]string{"web": "http://spam"}); rec.Code != 200 || pendientes() != 1 {
		t.Errorf("el campo trampa no debe guardar nada: %d, %d pendientes", rec.Code, pendientes())
	}

	// Hasta 10 pendientes; la 11.ª se descarta y se avisa de que la bandeja está llena
	for i := 2; i <= 10; i++ {
		if rec := enviar(fmt.Sprintf("Duda %d", i), "", nil); rec.Code != 200 {
			t.Fatalf("duda %d: %d", i, rec.Code)
		}
	}
	rec := enviar("La undécima", "Beto", nil)
	if ok, msg := respuesta(rec); rec.Code != http.StatusConflict || ok || !strings.Contains(msg, "bandeja de dudas está llena") {
		t.Errorf("la 11.ª: %d %v %q", rec.Code, ok, msg)
	}
	if n := pendientes(); n != 10 {
		t.Errorf("hay %d pendientes, quiero 10", n)
	}

	// El admin las ve, y al resolver una deja sitio
	cuerpo := get(h, "/admin", ck).Body.String()
	if !strings.Contains(cuerpo, "Dudas de la mesa · 10 de 10") || !strings.Contains(cuerpo, "La bandeja está llena") ||
		!strings.Contains(cuerpo, "¿El daño de comandante cuenta con infectar?") {
		t.Error("el panel de admin no muestra las dudas")
	}
	var id int
	d.QueryRow(`SELECT id FROM dudas ORDER BY id LIMIT 1`).Scan(&id)
	if rec := post(h, fmt.Sprintf("/admin/duda/%d/resolver", id), url.Values{}, ck); rec.Code != http.StatusFound {
		t.Fatalf("resolver: %d", rec.Code)
	}
	if rec := enviar("Ahora sí cabe", "", nil); rec.Code != 200 {
		t.Errorf("tras resolver una debería caber otra: %d", rec.Code)
	}
	if rec := post(h, fmt.Sprintf("/admin/duda/%d/borrar", id), url.Values{}, ck); rec.Code != http.StatusFound || contar(t, d, `SELECT COUNT(*) FROM dudas WHERE id = $1`, id) != 0 {
		t.Errorf("borrar: %d", rec.Code)
	}
	if rec := post(h, "/admin/duda/99999/borrar", url.Values{}, ck); rec.Code != http.StatusNotFound {
		t.Errorf("borrar una duda que no existe: %d, quiero 404", rec.Code)
	}
	// Sin JavaScript (sin Accept JSON) se vuelve al reglamento
	req := httptest.NewRequest("POST", "/reglamento/duda", strings.NewReader(url.Values{"texto": {"x"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := pedir(h, req); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/reglamento" {
		t.Errorf("sin JavaScript: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// Farewell también las borra
	if err := db.ResetearTodo(d); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, d, `SELECT COUNT(*) FROM dudas`); n != 0 {
		t.Errorf("ResetearTodo deja %d dudas", n)
	}
}

// TestIntegracionComprimido: con el router real, las páginas llegan en gzip si el navegador
// lo acepta (el reglamento pesa más de 1 MB sin comprimir) y se descomprimen completas.
func TestIntegracionComprimido(t *testing.T) {
	d := bdPruebas(t)
	h := router(t, d)
	for _, ruta := range []string{"/reglamento", "/", "/static/css/main.css"} {
		req := httptest.NewRequest("GET", ruta, nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		rec := pedir(h, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
			t.Errorf("%s: quiero 200 comprimido, llega %d con Content-Encoding %q", ruta, rec.Code, rec.Header().Get("Content-Encoding"))
			continue
		}
		cuerpo := descomprimir(t, rec)
		if ruta == "/reglamento" && (!strings.Contains(cuerpo, `id="e294"`) || !strings.HasSuffix(strings.TrimSpace(cuerpo), "</html>")) {
			t.Error("/reglamento descomprimido llega incompleto")
		}
	}
}

func contar(t *testing.T, d *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := d.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// recortar deja el principio de un cuerpo de respuesta para los mensajes de error.
func recortar(s string) string {
	if len(s) > 400 {
		return s[:400] + "…"
	}
	return s
}
