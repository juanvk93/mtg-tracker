package reglamento

import (
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var (
	reID          = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	reIDEscenario = regexp.MustCompile(`^e[1-9][0-9]*$`)
	reReglaSola   = regexp.MustCompile(`^(\d{3}\.\d+[a-z]?(–[a-z])?|Glosario)$`)
	reCarta       = regexp.MustCompile(`^.+ \([A-Z0-9]{3,5}\)$`)
	reParentesis  = regexp.MustCompile(`\(([^()]*)\)`)
)

// textos devuelve todos los textos de una entrada que se muestran en la página.
func textos(e Entrada) []string {
	ts := []string{e.Nombre, e.Impreso}
	for _, s := range e.Secciones {
		ts = append(ts, s.Texto)
		ts = append(ts, s.Lista...)
	}
	return ts
}

func porID() map[string]Entrada {
	m := map[string]Entrada{}
	for _, e := range contenido {
		m[e.ID] = e
	}
	return m
}

func TestEntradasBienFormadas(t *testing.T) {
	vistos := map[string]bool{}
	primera := map[Tipo]string{Habilidad: "Qué hace", Accion: "Qué hace", Concepto: "Qué es", Escenario: "Solución"}
	titulos := map[Tipo][]string{
		Habilidad: {"Qué hace", "Detalles", "Ojo"},
		Accion:    {"Qué hace", "Detalles", "Ojo"},
		Concepto:  {"Qué es", "Cómo funciona", "Detalles", "Ojo"},
		Escenario: {"Solución", "Por qué"},
	}
	for _, e := range contenido {
		if !reID.MatchString(e.ID) {
			t.Errorf("%q: ID mal formado (minúsculas, cifras y guiones)", e.ID)
		}
		if vistos[e.ID] {
			t.Errorf("%q: ID repetido", e.ID)
		}
		vistos[e.ID] = true
		if _, ok := primera[e.Tipo]; !ok {
			t.Errorf("%q: tipo desconocido %q", e.ID, e.Tipo)
			continue
		}
		if strings.TrimSpace(e.Nombre) == "" {
			t.Errorf("%q: sin nombre", e.ID)
		}
		if len(e.Secciones) == 0 || e.Secciones[0].Titulo != primera[e.Tipo] {
			t.Errorf("%q: la primera sección debe ser %q", e.ID, primera[e.Tipo])
		}
		// Títulos permitidos, en su orden y sin repetir
		pos := -1
		for _, s := range e.Secciones {
			i := indice(titulos[e.Tipo], s.Titulo)
			if i < 0 {
				t.Errorf("%q: sección %q no permitida en un %s", e.ID, s.Titulo, e.Tipo)
			} else if i <= pos {
				t.Errorf("%q: sección %q fuera de orden o repetida", e.ID, s.Titulo)
			}
			pos = i
			if strings.TrimSpace(s.Texto) == "" {
				t.Errorf("%q: sección %q vacía", e.ID, s.Titulo)
			}
		}

		if e.Tipo == Escenario {
			if !reIDEscenario.MatchString(e.ID) {
				t.Errorf("%q: un escenario se llama e1, e2…", e.ID)
			}
			if len(e.Secciones) != 2 {
				t.Errorf("%q: un escenario lleva «Solución» y «Por qué»", e.ID)
			}
			if e.Ingles != "" || e.Reglas != "" || e.Impreso != "" || e.Carta != "" || e.Habitual {
				t.Errorf("%q: un escenario no lleva nombre en inglés, reglas ni carta (las reglas van en «Por qué»)", e.ID)
			}
			if len(e.Relacionadas) == 0 {
				t.Errorf("%q: un escenario debe enlazar a alguna ficha", e.ID)
			}
			continue
		}

		if strings.TrimSpace(e.Ingles) == "" {
			t.Errorf("%q: falta el nombre en inglés", e.ID)
		}
		if e.Reglas == "" {
			t.Errorf("%q: faltan las reglas", e.ID)
		}
		for _, r := range strings.Split(e.Reglas, ", ") {
			if !reReglaSola.MatchString(r) {
				t.Errorf("%q: regla mal escrita %q en %q", e.ID, r, e.Reglas)
			}
		}
		familia := map[Tipo]string{Habilidad: "702.", Accion: "701."}[e.Tipo]
		if familia != "" && !strings.HasPrefix(e.Reglas, familia) {
			t.Errorf("%q: una %s está en la regla %s…, no en %q", e.ID, e.Tipo, familia, e.Reglas)
		}
		// Método anti-invención: o el nombre sale impreso en una carta (y se guarda cuál)
		// o se marca como término habitual
		if e.Habitual {
			if e.Impreso != "" || e.Carta != "" {
				t.Errorf("%q: un término habitual no lleva carta", e.ID)
			}
			if e.Tipo == Habilidad || e.Tipo == Accion {
				t.Errorf("%q: las habilidades y acciones salen impresas: busca la carta", e.ID)
			}
		} else {
			if e.Impreso == "" || !reCarta.MatchString(e.Carta) {
				t.Errorf("%q: falta el texto impreso o la carta «Nombre (COL)» (o marcarlo Habitual)", e.ID)
			}
		}
		if e.Nota != "" && !e.Habitual {
			t.Errorf("%q: la nota es para aclarar un término habitual", e.ID)
		}
	}
}

func indice(xs []string, x string) int {
	for i, v := range xs {
		if v == x {
			return i
		}
	}
	return -1
}

func TestEnlacesEntreFichas(t *testing.T) {
	m := porID()
	for _, e := range contenido {
		vistos := map[string]bool{}
		for _, id := range e.Relacionadas {
			if _, ok := m[id]; !ok {
				t.Errorf("%q: relacionada %q no existe", e.ID, id)
			}
			if id == e.ID {
				t.Errorf("%q: se enlaza a sí misma", e.ID)
			}
			if vistos[id] {
				t.Errorf("%q: relacionada %q repetida", e.ID, id)
			}
			vistos[id] = true
		}
		for _, txt := range textos(e) {
			for _, ref := range reEscenario.FindAllStringSubmatch(txt, -1) {
				if _, ok := m["e"+ref[1]]; !ok {
					t.Errorf("%q: cita el escenario E%s, que no existe", e.ID, ref[1])
				}
			}
		}
	}
}

// Cada ficha cita al menos una regla en su texto, y todo paréntesis que empieza por una
// cifra es una lista de reglas bien escrita (así una errata como "(702.2 b)" no pasa).
func TestReferenciasAReglas(t *testing.T) {
	for _, e := range contenido {
		cita := false
		for _, txt := range textos(e)[2:] { // nombre e impreso no citan reglas
			for _, p := range reParentesis.FindAllStringSubmatch(txt, -1) {
				dentro := p[1]
				if dentro == "" || !(unicode.IsDigit(rune(dentro[0])) || strings.HasPrefix(dentro, "Glosario")) {
					continue
				}
				cita = true
				for _, r := range strings.Split(dentro, ", ") {
					if !reReglaSola.MatchString(r) {
						t.Errorf("%q: referencia mal escrita %q en %q", e.ID, r, p[0])
					}
				}
				if !reRefs.MatchString(p[0]) {
					t.Errorf("%q: Formatear no reconocería la referencia %q", e.ID, p[0])
				}
			}
		}
		if !cita {
			t.Errorf("%q: no cita ninguna regla", e.ID)
		}
	}
}

func TestSimbolosConocidos(t *testing.T) {
	for _, e := range contenido {
		for _, txt := range textos(e) {
			for _, m := range reSimbolo.FindAllStringSubmatch(txt, -1) {
				if _, ok := simbolos[m[1]]; !ok {
					t.Errorf("%q: símbolo {%s} sin icono en simbolos", e.ID, m[1])
				}
			}
		}
	}
}

func TestNormalizar(t *testing.T) {
	casos := map[string]string{
		"Vínculo Vital":        "vinculo vital",
		"  Daña   dos veces  ": "dana dos veces",
		"State-based actions":  "state based actions",
		"«Escruta 1.»":         "escruta 1",
		"MAREO DE INVOCACIÓN":  "mareo de invocacion",
		"702.19b":              "702 19b",
		"−3/−3":                "3 3",
		"":                     "",
	}
	for in, quiero := range casos {
		if got := Normalizar(in); got != quiero {
			t.Errorf("Normalizar(%q) = %q, quiero %q", in, got, quiero)
		}
	}
}

// El navegador normaliza con normalize('NFD'), que reduce cualquier letra con tilde a su
// letra base. Normalizar (Go) usa una tabla: toda letra no ASCII del contenido debe estar
// en ella o el buscador del navegador y el texto precalculado no coincidirían.
func TestNormalizarCubreElContenido(t *testing.T) {
	vistas := map[rune]bool{}
	for _, e := range contenido {
		todo := append(textos(e), e.Ingles, e.Nota)
		todo = append(todo, e.Alias...)
		for _, txt := range todo {
			for _, r := range strings.ToLower(txt) {
				if r > unicode.MaxASCII && unicode.IsLetter(r) && !vistas[r] {
					vistas[r] = true
					if n := Normalizar(string(r)); len(n) != 1 {
						t.Errorf("%q: la letra %q no está en sinAcento", e.ID, r)
					}
				}
			}
		}
	}
}

// encuentra replica la parte principal del buscador de reglamento.html: cada palabra de la
// búsqueda debe ser el principio de alguna palabra de la clave.
func encuentra(busqueda, clave string) bool {
	for _, p := range strings.Fields(Normalizar(busqueda)) {
		if !strings.Contains(" "+clave, " "+p) {
			return false
		}
	}
	return true
}

func TestBuscadorBilingue(t *testing.T) {
	m := porID()
	// Toda ficha se encuentra por su nombre en español (con o sin tildes) y en inglés
	for _, e := range contenido {
		if e.Tipo == Escenario {
			continue
		}
		for _, q := range []string{e.Nombre, sinAcento.Replace(strings.ToLower(e.Nombre)), e.Ingles} {
			if !encuentra(q, e.Clave()) {
				t.Errorf("buscar %q no encuentra %q", q, e.ID)
			}
		}
	}
	// Alias y términos habituales de la mesa
	casos := map[string]string{
		"scry": "adivinar", "surveil": "escrutar", "mill": "moler", "fight": "luchar",
		"pelear": "luchar", "ward": "rebatir", "hexproof": "antimaleficio", "trample": "arrolla",
		"arrollar": "arrolla", "deathtouch": "toque-mortal", "first strike": "dana-primero",
		"doble daño": "dana-dos-veces", "volar": "vuela", "lifelink": "vinculo-vital",
		"summoning sickness": "mareo-de-invocacion", "mareo": "mareo-de-invocacion", "stack": "pila",
		"en respuesta": "pila", "token": "ficha", "legend rule": "regla-de-legendarios",
		"sba": "acciones-basadas-en-estado", "counter": "contrarrestar", "clue": "investigar",
		"pista": "investigar", "aura": "encantar", "equipo": "equipar", "exilio": "exiliar",
		"mano inicial": "mulligan", "lethal damage": "dano-letal",
		"tramp": "arrolla", // se busca mientras se escribe: vale el principio de la palabra
	}
	for q, id := range casos {
		if !encuentra(q, m[id].Clave()) {
			t.Errorf("buscar %q no encuentra %q", q, id)
		}
	}
	// Los escenarios se encuentran por el nombre (en los dos idiomas) de sus fichas
	for _, q := range []string{"trample", "deathtouch", "arrolla"} {
		if !encuentra(q, m["e1"].Texto(m)) {
			t.Errorf("buscar %q no encuentra el escenario E1", q)
		}
	}
	// Y por su etiqueta
	if !encuentra("E13", m["e13"].Clave()) {
		t.Error("buscar E13 no encuentra el escenario E13")
	}
}

func TestFormatear(t *testing.T) {
	got := string(Formatear(`Basta con **1** (702.19b). Paga {2} y {T} o {Q}. (normalmente un color) (702.16b–f) (Glosario, 704.5g). Ver escenario E2. <b>`))
	for _, quiero := range []string{
		"<strong>1</strong>",
		`<span class="rg-ref">(702.19b)</span>`,
		`<span class="rg-sim"><i class="ms ms-2 ms-cost" role="img" aria-label="2"></i></span>`,
		`<span class="rg-sim"><i class="ms ms-tap ms-cost" role="img" aria-label="girar"></i></span>`,
		`<span class="rg-sim"><i class="ms ms-untap ms-cost" role="img" aria-label="enderezar"></i>.</span>`,
		`<span class="rg-ref">(702.16b–f)</span>`,
		`<span class="rg-ref">(Glosario, 704.5g)</span>`,
		`<a href="#e2">escenario E2</a>`,
		"(normalmente un color)",
		"&lt;b&gt;",
	} {
		if !strings.Contains(got, quiero) {
			t.Errorf("Formatear: falta %q en\n%s", quiero, got)
		}
	}
	if strings.Contains(got, `rg-ref">(normalmente`) {
		t.Error("Formatear marca como regla un paréntesis que no lo es")
	}
}

func TestPagina(t *testing.T) {
	p := Pagina()
	if p.Total != len(contenido) {
		t.Errorf("la página tiene %d fichas y el contenido %d", p.Total, len(contenido))
	}
	if len(p.Grupos) != len(Tipos) {
		t.Fatalf("%d grupos, quiero %d", len(p.Grupos), len(Tipos))
	}
	for i, g := range p.Grupos {
		if g.Tipo != Tipos[i].Tipo || len(g.Fichas) == 0 {
			t.Errorf("grupo %d: %q con %d fichas", i, g.Tipo, len(g.Fichas))
		}
		for _, f := range g.Fichas {
			if f.Resumen.Texto == "" {
				t.Errorf("%q: sin resumen", f.ID)
			}
			// El resumen va dentro del <summary>: un enlace ahí abriría y cerraría la ficha
			if strings.Contains(string(f.Resumen.Texto), "<a ") {
				t.Errorf("%q: el resumen no puede llevar enlaces (va dentro de <summary>)", f.ID)
			}
			for _, en := range f.Enlaces {
				if en.Nombre == "" {
					t.Errorf("%q: enlace a %q sin nombre", f.ID, en.ID)
				}
			}
			if f.ClaveBusca == "" || !strings.Contains(f.TextoBusca, f.ClaveBusca) {
				t.Errorf("%q: el texto de búsqueda debe incluir la clave", f.ID)
			}
		}
	}
}

// Las 18 habilidades evergreen de la tanda 1 deben estar siempre.
func TestHabilidadesEvergreen(t *testing.T) {
	m := porID()
	for _, id := range []string{"toque-mortal", "defensor", "dana-dos-veces", "encantar", "equipar",
		"dana-primero", "destello", "vuela", "prisa", "antimaleficio", "indestructible", "vinculo-vital",
		"amenaza", "proteccion", "alcance", "arrolla", "vigilancia", "rebatir"} {
		if e, ok := m[id]; !ok || e.Tipo != Habilidad {
			t.Errorf("falta la habilidad evergreen %q", id)
		}
	}
}
