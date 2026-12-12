package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"mtg-tracker/internal/reglamento"
)

var (
	raizUna sync.Once
	raizErr error
)

// irARaiz cambia al directorio raíz del repositorio (donde está go.mod), una sola vez
// por ejecución: cargarTemplates y los estáticos usan rutas relativas a la raíz.
func irARaiz(t *testing.T) {
	t.Helper()
	raizUna.Do(func() {
		dir, err := os.Getwd()
		if err != nil {
			raizErr = err
			return
		}
		for {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				raizErr = os.Chdir(dir)
				return
			}
			padre := filepath.Dir(dir)
			if padre == dir {
				raizErr = os.ErrNotExist
				return
			}
			dir = padre
		}
	})
	if raizErr != nil {
		t.Fatalf("no encuentro la raíz del repositorio: %v", raizErr)
	}
}

// Las plantillas se parsean al arrancar con template.Must: un error de sintaxis en
// cualquiera de ellas tumbaría el servidor en Render. Este test lo detecta antes.
func TestCargarTemplates(t *testing.T) {
	irARaiz(t)
	tmpl := cargarTemplates()
	for _, nombre := range []string{"nav", "head", "selectorTemporada", "eloDelta", "logroTitulo", "logroInsignia", "cartaTemporada",
		"inicio.html", "historial.html", "sesion.html", "estadisticas.html", "logros.html", "perfil_jugador.html",
		"tv.html", "changelog.html", "resumen_temporada.html", "dado.html", "vidas.html", "commander.html", "reglamento.html",
		"login.html", "panel.html", "resultados.html", "editar_jugador.html", "importar.html"} {
		if tmpl.Lookup(nombre) == nil {
			t.Errorf("falta la plantilla %q", nombre)
		}
	}
}

// El reglamento no necesita BD: se ejecuta la plantilla con el contenido real para que un
// campo mal escrito (500 en producción) o un enlace #id roto fallen aquí.
func TestPlantillaReglamento(t *testing.T) {
	irARaiz(t)
	var b strings.Builder
	if err := cargarTemplates().ExecuteTemplate(&b, "reglamento.html", reglamento.Pagina()); err != nil {
		t.Fatalf("reglamento.html falla al ejecutarse: %v", err)
	}
	html := b.String()

	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`<details class="rg-ficha[^"]*" id="([^"]+)"`).FindAllStringSubmatch(html, -1) {
		ids[m[1]] = true
	}
	if len(ids) != len(reglamento.Todas()) {
		t.Errorf("la página tiene %d fichas y el contenido %d", len(ids), len(reglamento.Todas()))
	}
	for _, m := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(html, -1) {
		if !ids[m[1]] {
			t.Errorf("enlace a #%s, que no es ninguna ficha", m[1])
		}
	}
	for _, quiero := range []string{
		`id="toque-mortal"`, `lang="en">Deathtouch<`, `data-clave="adivinar scry`,
		`<span class="rg-etq">E1</span>`, `class="ms ms-2 ms-cost"`, `<span class="rg-ref">(702.2b)</span>`,
		`href="/reglamento" class="nav-menu-tile"`, `id="rg-q"`, reglamento.VersionReglas,
		`data-tipo="palabra"`, `id="pertrechar"`, `lang="en">Station<`, `<span class="rg-ref">(ruling oficial)</span>`,
		// Tanda 3: grupo Draft, citas de las MTR y nombres sacados del artículo oficial de Wizards
		`data-tipo="draft"`, `id="booster-draft"`, `<span class="rg-ref">(MTR 7.7)</span>`, reglamento.VersionMTR,
		`id="teletransportar"`, `nombre del artículo oficial de Wizards «Mecánicas de El Confín de la Eternidad»`, `id="e71"`,
		`<span class="rg-sec-tit">Reglas</span>MTR 7.7`, `<span class="rg-sec-tit">Reglas Completas</span>702.2<`,
		// Tanda 4: grupo de conceptos ampliado, icono de energía y escenarios hasta E101
		`id="final-del-turno"`, `class="ms ms-e ms-cost"`, `<span class="rg-etq">E101</span>`,
		// Tanda 5: icono de nevado, Commander (Trasfondo) y escenarios hasta E138 (el de emerger enlazado)
		`id="nevado"`, `class="ms ms-s ms-cost"`, `id="elegir-un-trasfondo"`, `lang="en">Choose a Background<`,
		`<span class="rg-etq">E138</span>`, `<a href="#e138">escenario E138</a>`,
		// Tanda 6: grupo Commander, híbridos con icono y escenarios hasta E168
		`data-tipo="commander"`, `id="impuesto-de-comandante"`, `class="ms ms-rg ms-cost"`, `<span class="rg-etq">E168</span>`,
		// Tanda 7: variantes multijugador en el grupo Commander y escenarios hasta E209
		`id="gigante-de-dos-cabezas"`, `id="espolear"`, `<span class="rg-etq">E209</span>`,
		// Tanda 8: icono {C} en el nombre del maná incoloro y escenarios hasta E235
		`id="mana-incoloro"`, `class="ms ms-c ms-cost"`, `id="capas"`, `<span class="rg-etq">E235</span>`,
		// Tanda 9: extorsionar con su híbrido {W/B} y escenarios hasta E248
		`id="extorsionar"`, `class="ms ms-wb ms-cost"`, `<span class="rg-etq">E248</span>`,
		// Tanda 10: maná pirexiano con icono y escenarios hasta E260
		`id="mana-pirexiano"`, `class="ms ms-up ms-cost"`, `<span class="rg-etq">E260</span>`,
		`id="empalmar"`, `id="estirpe"`, `class="ms ms-2g ms-cost"`, `<span class="rg-etq">E276</span>`,
		`id="fraccion-de-segundo"`, `id="se-desvanece"`, `<span class="rg-etq">E294</span>`,
		// Modo «Cartas»: conmutador, panel, módulo y los dos mapas en JSON (como objetos, no texto)
		`id="parkour"`, `id="salir-de-fase"`, `<span class="rg-etq">E325</span>`,
		`data-modo="cartas"`, `id="rg-cartas"`, `/static/js/cartas.js?v=`,
		`var CLAVES = {"`, `"miracle":{"id":"milagro","nombre":"Milagro"}`, `var SIMBOLOS = {"`,
	} {
		if !strings.Contains(html, quiero) {
			t.Errorf("reglamento.html no contiene %q", quiero)
		}
	}
	// Las comillas del texto impreso no deben salir escapadas dos veces
	if strings.Contains(html, "&amp;#34;") || strings.Contains(html, "&amp;lt;") {
		t.Error("reglamento.html tiene texto escapado dos veces")
	}
}
