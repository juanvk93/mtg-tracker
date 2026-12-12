package colecciones

import (
	"regexp"
	"strings"
	"testing"

	"mtg-tracker/internal/reglamento"
)

func TestCatalogoBienFormado(t *testing.T) {
	if len(catalogo) < 100 {
		t.Fatalf("el catálogo tiene %d colecciones; se esperan más de 100 (de 2002 a hoy)", len(catalogo))
	}
	ids := map[string]bool{}
	for _, e := range reglamento.Todas() {
		ids[e.ID] = true
	}
	reCodigo := regexp.MustCompile(`^[A-Z0-9]{3,5}$`)
	vistos := map[string]bool{}
	nombres := map[string]bool{}
	for i, c := range catalogo {
		if !reCodigo.MatchString(c.Codigo) {
			t.Errorf("%q: código mal formado", c.Codigo)
		}
		if vistos[c.Codigo] {
			t.Errorf("%q: código repetido", c.Codigo)
		}
		vistos[c.Codigo] = true
		if strings.TrimSpace(c.Nombre) == "" || nombres[strings.ToLower(c.Nombre)] {
			t.Errorf("%q: nombre vacío o repetido %q", c.Codigo, c.Nombre)
		}
		nombres[strings.ToLower(c.Nombre)] = true
		if c.Anio < 2002 || c.Anio > 2100 {
			t.Errorf("%q: año %d fuera de rango", c.Codigo, c.Anio)
		}
		if i > 0 && c.Anio > catalogo[i-1].Anio {
			t.Errorf("%q: el catálogo va de la colección más reciente a la más antigua", c.Codigo)
		}
		repetida := map[string]bool{}
		for _, id := range c.Mecanicas {
			if !ids[id] {
				t.Errorf("%q: la mecánica %q no es una ficha del reglamento", c.Codigo, id)
			}
			if repetida[id] {
				t.Errorf("%q: la mecánica %q está repetida", c.Codigo, id)
			}
			repetida[id] = true
		}
	}
}

func TestNormalizar(t *testing.T) {
	casos := map[string]string{
		"":      "",
		"   ":   "",
		"dsk":   "DSK",
		" DSK ": "DSK",
		"DSK — Duskmourn: House of Horror (2024)": "DSK",
		"duskmourn: house of horror":              "DSK",
		"Cubo":                                    "Cubo",
		"  Cubo   de   Ana ":                      "Cubo de Ana",
		"XYZ — algo":                              "XYZ — algo",
	}
	for entrada, quiero := range casos {
		if got := Normalizar(entrada); got != quiero {
			t.Errorf("Normalizar(%q) = %q, quiero %q", entrada, got, quiero)
		}
	}
	largo := strings.Repeat("ñ", LargoMaximo+10)
	if got := Normalizar(largo); len([]rune(got)) != LargoMaximo {
		t.Errorf("un texto largo se recorta a %d letras (sin partir ninguna): llegan %d", LargoMaximo, len([]rune(got)))
	}
}

func TestVista(t *testing.T) {
	v := VistaDe("DSK")
	if v.Codigo != "DSK" || v.Etiqueta != "Duskmourn: House of Horror" || v.Anio != 2024 {
		t.Errorf("VistaDe(DSK) = %+v", v)
	}
	if len(v.Mecanicas) == 0 {
		t.Error("Duskmourn debería enlazar a sus mecánicas del reglamento (manifestar miedo, delirio…)")
	}
	if v.TextoFormulario() != "DSK — Duskmourn: House of Horror (2024)" {
		t.Errorf("TextoFormulario = %q", v.TextoFormulario())
	}
	if Etiqueta("DSK") != "Duskmourn: House of Horror" {
		t.Errorf("Etiqueta(DSK) = %q", Etiqueta("DSK"))
	}

	libre := VistaDe("Cubo")
	if libre.Codigo != "" || libre.Etiqueta != "Cubo" || len(libre.Mecanicas) != 0 || libre.TextoFormulario() != "Cubo" {
		t.Errorf("VistaDe(Cubo) = %+v", libre)
	}
}
