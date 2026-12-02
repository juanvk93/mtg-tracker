package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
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
		"tv.html", "changelog.html", "resumen_temporada.html", "dado.html", "vidas.html",
		"login.html", "panel.html", "resultados.html", "editar_jugador.html", "importar.html"} {
		if tmpl.Lookup(nombre) == nil {
			t.Errorf("falta la plantilla %q", nombre)
		}
	}
}
