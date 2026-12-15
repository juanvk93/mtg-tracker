package reglamento

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var (
	reID             = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	reIDEscenario    = regexp.MustCompile(`^e[1-9][0-9]*$`)
	reMTR            = `MTR \d+\.\d+|MTR Apéndice B`                                                             // Magic Tournament Rules
	reReglaCampo     = regexp.MustCompile(`^(\d{3}\.\d+[a-z]?|Glosario|` + reMTR + `)$`)                         // campo Reglas
	reReglaSola      = regexp.MustCompile(`^(\d{3}\.\d+[a-z]?(–[a-z])?|Glosario|ruling oficial|` + reMTR + `)$`) // referencias en el texto
	reCarta          = regexp.MustCompile(`^.+ \([A-Z0-9]{3,5}\)$`)
	reParentesis     = regexp.MustCompile(`\(([^()]*)\)`)
	reReglaCommander = regexp.MustCompile(`^(8\d\d|90\d)\.`)
	// Nota de una habilidad, acción o palabra de habilidad que solo existe en cartas en inglés
	reNotaSoloIngles = regexp.MustCompile(`^Solo hay cartas en inglés, como .+ \([A-Z0-9]{3,5}\)`)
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
	primera := map[Tipo]string{Habilidad: "Qué hace", Accion: "Qué hace", PalabraHabilidad: "Qué hace", Concepto: "Qué es", Draft: "Qué es", Commander: "Qué es", Escenario: "Solución"}
	titulos := map[Tipo][]string{
		Habilidad:        {"Qué hace", "Detalles", "Ojo"},
		Accion:           {"Qué hace", "Detalles", "Ojo"},
		PalabraHabilidad: {"Qué hace", "Detalles", "Ojo"},
		Concepto:         {"Qué es", "Cómo funciona", "Detalles", "Ojo"},
		Draft:            {"Qué es", "Cómo funciona", "Detalles", "Ojo"},
		Commander:        {"Qué es", "Cómo funciona", "Detalles", "Ojo"},
		Escenario:        {"Solución", "Por qué"},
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
			if e.Ingles != "" || e.Reglas != "" || e.Impreso != "" || e.Carta != "" || e.Articulo != "" || e.Habitual {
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
			if !reReglaCampo.MatchString(r) {
				t.Errorf("%q: regla mal escrita %q en %q (un ruling no vale aquí: va en el texto)", e.ID, r, e.Reglas)
			}
		}
		familia := map[Tipo]string{Habilidad: "702.", Accion: "701.", PalabraHabilidad: "207.2c"}[e.Tipo]
		if familia != "" && !strings.HasPrefix(e.Reglas, familia) {
			t.Errorf("%q: una %s está en la regla %s…, no en %q", e.ID, e.Tipo, familia, e.Reglas)
		}
		// Las fichas de Commander salen de las reglas de multijugador (800-810) o de las variantes (901-904)
		if e.Tipo == Commander && !reReglaCommander.MatchString(e.Reglas) {
			t.Errorf("%q: una ficha de Commander cita primero una regla de multijugador (8xx) o de variante (90x), no %q", e.ID, e.Reglas)
		}
		// Método anti-invención: o el nombre sale impreso en una carta (y se guarda cuál), o
		// sale de un artículo oficial de Wizards en español (colección sin cartas en español
		// en Scryfall), o se marca como término habitual
		if e.Habitual {
			if e.Impreso != "" || e.Carta != "" || e.Articulo != "" {
				t.Errorf("%q: un término habitual no lleva carta ni artículo", e.ID)
			}
			// Las habilidades, acciones y palabras de habilidad salen impresas; solo se acepta el nombre
			// habitual si ninguna carta se imprimió en español, y la nota dice cuál la lleva en inglés
			if (e.Tipo == Habilidad || e.Tipo == Accion || e.Tipo == PalabraHabilidad) && !reNotaSoloIngles.MatchString(e.Nota) {
				t.Errorf("%q: las habilidades, acciones y palabras de habilidad salen impresas: busca la carta (o, si solo hay cartas en inglés, dilo en la nota: «Solo hay cartas en inglés, como Carta (COL)…»)", e.ID)
			}
		} else if e.Articulo != "" {
			if e.Impreso != "" || e.Carta != "" {
				t.Errorf("%q: con carta impresa no hace falta el artículo", e.ID)
			}
		} else {
			if e.Impreso == "" || !reCarta.MatchString(e.Carta) {
				t.Errorf("%q: falta el texto impreso o la carta «Nombre (COL)» (o marcarlo Habitual)", e.ID)
			}
		}
		if e.Nota != "" && !e.Habitual {
			t.Errorf("%q: la nota es para aclarar un término habitual", e.ID)
		}
		// Una palabra de habilidad no tiene reglas propias: la ficha debe avisarlo
		if e.Tipo == PalabraHabilidad {
			avisa := false
			for _, s := range e.Secciones {
				avisa = avisa || (s.Titulo == "Ojo" && strings.Contains(s.Texto, "(207.2c)"))
			}
			if !avisa {
				t.Errorf("%q: una palabra de habilidad debe avisar en «Ojo» de que no tiene reglas propias (207.2c)", e.ID)
			}
		}
		// Las fichas de draft citan las reglas de torneo y avisan de que lo son
		if e.Tipo == Draft {
			if !strings.Contains(e.Reglas, "MTR ") {
				t.Errorf("%q: una ficha de draft cita las Magic Tournament Rules en Reglas", e.ID)
			}
			avisa := false
			for _, s := range e.Secciones {
				avisa = avisa || (s.Titulo == "Ojo" && strings.Contains(s.Texto, ojoTorneo))
			}
			if !avisa {
				t.Errorf("%q: una ficha de draft debe avisar en «Ojo» de que son reglas de torneo (ojoTorneo)", e.ID)
			}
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
				if dentro == "" || !(unicode.IsDigit(rune(dentro[0])) || strings.HasPrefix(dentro, "Glosario") || strings.HasPrefix(dentro, "MTR")) {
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
		// Tanda 2: Star Trek, Reality Fracture y The Hobbit
		"station": "pertrechar", "spacecraft": "pertrechar", "astronave": "pertrechar",
		"beam me up": "transporteme", "transporteme": "transporteme", "storied": "historiado",
		"historia sempiterna": "historiado", "cycling": "ciclo", "landcycling": "ciclo",
		"habilidad de ciclo": "ciclo", "kicker": "estimulo", "estimulado": "estimulo",
		"flashback": "retrospectiva", "prowess": "destreza", "empower jace": "empoderar-a-jace",
		"amass": "enrolar", "ejercito": "enrolar", "recruit": "alistar", "assimilate": "asimilar",
		"borg": "asimilar", "behold": "contemplar", "prepared": "preparada", "se prepara": "preparada",
		"face a dilemma": "dilema", "dilema": "dilema", "treasure": "tesoro", "landfall": "aterrizaje",
		"strange new worlds": "mundos-desconocidos", "federation": "federacion",
		"threshold": "umbral", "ferocious": "ferocidad",
		// Tanda 2: mecánicas de pocas cartas
		"double": "duplicar", "food": "comida", "heal": "curar", "explore": "explorar",
		"discover": "descubrir", "affinity": "afinidad", "sunburst": "estallido-solar",
		"exhaust": "agotar", "convoke": "convocar", "domain": "dominio", "gift": "regalar",
		"regalo": "regalar", "crew": "tripular", "vehiculo": "tripular",
		// Tanda 3: colecciones de 2025-2026, conceptos y draft
		"start your engines": "enciende-el-motor", "max speed": "enciende-el-motor", "velocidad": "enciende-el-motor",
		"saddle": "ensillar", "montura": "ensillar", "harmonize": "armonizar", "mobilize": "movilizar",
		"job select": "elegir-un-trabajo", "warp": "teletransportar", "mayhem": "altercado",
		"web-slinging": "balanceo", "firebending": "controlar-el-fuego", "sneak": "infiltracion",
		"increment": "incrementar", "power-up": "potenciar", "teamwork": "colaboracion",
		"changeling": "cambiaformas", "tiered": "gradual", "paradigm": "paradigma", "evoke": "evocar",
		"endure": "perdurar", "airbend": "controlar-el-aire", "earthbend": "controlar-la-tierra",
		"waterbend": "controlar-el-agua", "blight": "perjudicar", "connive": "confabular",
		"transform": "transformar", "dos caras": "transformar", "flurry": "rafaga", "renew": "renovar",
		"void": "vacuo", "vivid": "vivido", "alliance": "asociacion", "disappear": "esfumarse",
		"repartee": "colofon", "infusion": "infundir", "converge": "converger", "raid": "incursion",
		"morbid": "necrario", "lore counter": "saga", "contador de sabiduria": "saga",
		"adventure": "aventura", "omen": "presagio", "stun": "contador-de-aturdimiento",
		"finality": "contador-de-consumacion", "lander": "aterrizador", "mutagen": "mutageno",
		"draft": "booster-draft", "pick": "booster-draft", "40 cartas": "mazo-de-draft",
		"sideboard": "banquillo", "match": "enfrentamiento", "mejor de tres": "enfrentamiento",
		"oracle": "texto-oracle", "errata": "texto-oracle",
		// Tanda 4: colecciones de 2023-2024, conceptos y final del turno
		"plot": "tramar", "disguise": "disfrazarse", "toxic": "toxico", "devoid": "vacio",
		"spree": "arrebato", "bargain": "negociar", "backup": "respaldar", "craft": "elaborar",
		"offspring": "cria", "for mirrodin": "por-mirrodin", "bestow": "concesion", "compleated": "perfeccionado",
		"impending": "inminente", "incubate": "incubar", "incubadora": "incubar", "manifest dread": "manifestar-miedo",
		"collect evidence": "recabar-pruebas", "suspect": "sospechar", "adapt": "adaptar",
		"the ring tempts you": "el-anillo-te-tienta", "ring bearer": "el-anillo-te-tienta", "forage": "rebuscar",
		"cloak": "enmascarar", "corrupted": "corrupto", "delirium": "delirio", "descend": "descender",
		"eerie": "inquietante", "survival": "sobrevivir", "celebration": "celebracion", "valiant": "valentia",
		"fathomless descent": "descenso-abismal", "battle": "batalla", "siege": "batalla", "room": "sala",
		"unlock": "sala", "case": "caso", "class": "clase", "role": "papel", "poison": "contadores-de-veneno",
		"energy": "energia", "map": "mapa", "crime": "cometer-un-crimen", "outlaw": "forajido",
		"expend": "gastar", "cleanup": "final-del-turno", "end step": "final-del-turno",
		"tamaño maximo de mano": "final-del-turno", "face down": "boca-abajo", "boca abajo": "boca-abajo",
		"emerge": "emerger", "emerger desde": "emerger",
		// Tanda 5: colecciones de 2021-2022, clásicas de cubo y Commander
		"foretell": "profetizar", "boast": "alardear", "daybound": "diurno-nocturno", "nightbound": "diurno-nocturno",
		"licantropo": "diurno-nocturno", "disturb": "perturbar", "decayed": "descomposicion", "cleave": "recortar",
		"training": "entrenamiento", "exploit": "aprovechar", "reconfigure": "reconfigurar", "ninja": "ninjutsu",
		"blitz": "irrupcion", "casualty": "victimizar", "enlist": "reclutar", "read ahead": "adelanto",
		"prototype": "prototipo", "unearth": "desenterrar", "arcbound": "modular", "myriad": "miriada",
		"suspend": "suspender", "contador de tiempo": "suspender", "hideaway": "esconder", "storm": "tormenta",
		"background": "elegir-un-trasfondo", "commander": "elegir-un-trasfondo", "trasfondo": "elegir-un-trasfondo",
		"cascade": "cascada", "morph": "metamorfosis", "megamorph": "megametamorfosis", "madness": "demencia",
		"delve": "excavar", "persist": "persistir", "undying": "resiliencia", "mutate": "mutacion",
		"escape": "escapatoria", "learn": "aprender", "lesson": "aprender", "leccion": "aprender",
		"venture": "adentrarse-en-la-mazmorra", "dungeon": "adentrarse-en-la-mazmorra", "mazmorra": "adentrarse-en-la-mazmorra",
		"goad": "incitar", "magecraft": "hechiceria", "coven": "aquelarre", "channel": "canalizar",
		"pack tactics": "atacar-en-manada", "noche": "dia-y-noche", "day": "dia-y-noche", "snow": "nevado",
		"nieve": "nevado", "initiative": "iniciativa", "undercity": "iniciativa", "d20": "tirar-un-dado",
		"dado": "tirar-un-dado", "blood": "sangre", "shield": "contador-de-escudo", "escudo": "contador-de-escudo",
		"modified": "modificada", "powerstone": "piedra-de-poder",
		// Tanda 6: Commander y colecciones de 2019-2020
		"commander tax": "impuesto-de-comandante", "impuesto": "impuesto-de-comandante",
		"commander damage": "dano-de-comandante", "command zone": "comandante", "zona de mando": "comandante",
		"color identity": "identidad-de-color", "singleton": "mazo-de-commander", "100 cartas": "mazo-de-commander",
		"commander draft": "commander-draft", "free for all": "partida-multijugador", "multijugador": "partida-multijugador",
		"partner": "camarada", "companion": "companero", "riot": "insurgencia", "spectacle": "espectaculo",
		"afterlife": "ultratumba", "encore": "replicar", "adamant": "teson", "constellation": "constelacion",
		"addendum": "adenda", "loyalty": "planeswalker", "lealtad": "planeswalker", "devotion": "devocion",
		"party": "grupo", "mdfc": "carta-modal-de-dos-caras", "keyword counter": "contador-de-habilidad",
		"contador de volar": "contador-de-habilidad", "monarch": "monarca",
		// Tanda 7: colecciones de 2017-2018, clásicas de cubo y Commander
		"aftermath": "secuela", "ascend": "ascender", "city's blessing": "ascender", "improvise": "improvisar",
		"embalm": "embalsamar", "eternalize": "eternizar", "jump-start": "recargar", "afflict": "afligir",
		"partner with": "camarada-de", "exert": "espolear", "support": "apoyar", "vote": "votar",
		"revolt": "revuelta", "enrage": "enfurecer", "undergrowth": "despojos", "historic": "historico",
		"conjuro legendario": "historico", "split card": "carta-partida", "-1/-1 counter": "contadores-mas-menos",
		"buyback": "recuperar", "echo": "eco", "dredge": "dragar", "evolve": "evolucionar", "infect": "infectar",
		"wither": "debilitar", "annihilator": "aniquilador", "exalted": "exaltado", "shroud": "velo",
		"fear": "inspirar-temor", "intimidate": "intimidar", "living weapon": "arma-viviente", "germen": "arma-viviente",
		"rebound": "rebote", "overload": "sobrecarga", "fabricate": "fabricar", "servo": "fabricar",
		"retrace": "desandar", "islandwalk": "cruza-tierra", "cruza islas": "cruza-tierra", "melee": "reyerta",
		"eminence": "eminencia", "lieutenant": "teniente", "join forces": "unir-fuerzas",
		"tempting offer": "oferta-tentadora", "will of the council": "voluntad-del-consejo",
		"council's dilemma": "dilema-del-consejo", "parley": "parlamentar", "two-headed giant": "gigante-de-dos-cabezas",
		"2hg": "gigante-de-dos-cabezas", "dado planar": "planechase", "archienemigo": "archenemy",
		// Tanda 8: colecciones de 2015-2016 y escenarios de mesa avanzados
		"renown": "prestigio", "awaken": "despertar", "surge": "impulso", "dash": "rapidez", "skulk": "escurridizo",
		"ingest": "ingerir", "escalate": "expandir", "regenerate": "regenerar", "bolster": "fortalecer",
		"monstrosity": "monstruosidad", "meld": "combinar", "spell mastery": "dominio-de-hechizos", "rally": "alianza",
		"formidable": "formidable", "cohort": "secuaz", "colorless mana": "mana-incoloro", "layers": "capas",
		"timestamp": "capas", "replacement": "efectos-de-reemplazo", "en vez de eso": "efectos-de-reemplazo",
		// Tanda 9: colecciones de 2013-2014
		"fuse": "fusionar", "extort": "extorsionar", "cipher": "cifrar", "tribute": "tributo", "outlast": "supervivencia",
		"dethrone": "destronar", "multikicker": "multiestimulo", "heroic": "heroismo", "inspired": "inspiracion",
		"strive": "esfuerzo", "battalion": "batallon", "bloodrush": "empujon", "conspiracy": "conspiracy-draft",
		"hidden agenda": "agenda-oculta",
		// Tanda 10: colecciones de 2011-2012
		"soulbond": "unir-almas", "miracle": "milagro", "unleash": "desatar", "scavenge": "carronar",
		"bloodthirst": "sed-de-sangre", "battle cry": "grito-de-batalla", "populate": "repoblar", "detain": "detener",
		"metalcraft": "metalurgia", "imprint": "estampa", "fateful hour": "hora-fatidica", "phyrexian mana": "mana-pirexiano",
		// Tanda 11: colecciones de 2007-2010 y Empalmar
		"level up": "subir-de-nivel", "champion": "amparar", "devour": "devorar", "conspire": "conspirar",
		"umbra armor": "armadura-umbra", "totem armor": "armadura-umbra", "armadura totem": "armadura-umbra",
		"prowl": "rondar", "reinforce": "reforzar", "splice": "empalmar", "empalmar con lo arcano": "empalmar",
		"clash": "enfrentarse", "kinship": "hermandad", "chroma": "croma", "hybrid mana": "mana-hibrido",
		"kindred": "estirpe", "tribal": "estirpe",
		// Tanda 12: colecciones de 2002-2007
		"bushido": "bushido", "soulshift": "migracion-de-almas", "entwine": "entrelazar",
		"cumulative upkeep": "mantenimiento-acumulativo", "transmute": "transmutar", "split second": "fraccion-de-segundo",
		"graft": "injertar", "flanking": "flanquea", "vanishing": "desmaterializarse", "shadow": "se-desvanece",
		"haunt": "acechar", "amplify": "amplificar", "replicate": "reproducir", "provoke": "provocar",
		"recover": "recobrar", "forecast": "presagiar", "hellbent": "temerario", "radiance": "irradiar",
		// Tanda 13: acciones básicas, mecánicas antiguas y raras
		"cast": "lanzar", "play": "jugar", "activate": "activar", "discard": "descartar", "reveal": "mostrar",
		"shuffle": "barajar", "untap": "girar-y-enderezar", "attach": "anexar", "exchange": "intercambiar",
		"fateseal": "predestinar", "triple": "triplicar", "squad": "escuadra", "rampage": "impetu",
		"ravenous": "voracidad", "freerunning": "parkour", "offering": "ofrenda", "demonstrate": "demostrar",
		"ripple": "ondear", "epic": "epico", "undaunted": "audacia", "gravestorm": "tormenta-sepulcral",
		"fortify": "fortificar", "horsemanship": "caballeria", "phasing": "salir-de-fase", "phase out": "salir-de-fase",
		"grandeur": "grandeza", "sweep": "recolectar", "secret council": "concilio-secreto",
		"will of the planeswalkers": "voluntad-de-los-planeswalkers", "battlefront": "al-frente-de-batalla", "seek out": "descubrimientos",
		// Tanda 15: las que faltaban del CR
		"search": "buscar", "tutor": "buscar", "buscar": "buscar", "harness": "apropiarse", "apropiada": "apropiarse",
		"infinity": "infinito", "infinity stone": "infinito", "villainous choice": "decision-villanesca",
		"decision villanesca": "decision-villanesca", "absorb": "absorber", "aura swap": "cambio-de-aura",
		"frenzy": "frenesi", "poisonous": "venenoso", "transfigure": "transfigurar", "assist": "asistir",
		"double agenda": "agenda-oculta", "time travel": "viajar-en-el-tiempo", "living metal": "metal-viviente",
		"convert": "convertir", "more than meets the eye": "more-than-meets-the-eye", "paradox": "paradoja",
		"rulebreaker": "rompereglas",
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
	got := string(Formatear(`Basta con **1** (702.19b). Paga {2} y {T} o {Q}. (normalmente un color) (702.16b–f) (Glosario, 704.5g). Ver escenario E2. <b> (MTR 7.7) (100.2b, MTR 7.1) (MTR Apéndice B) Obtienes {E}. Paga {S}. Híbrido {R/G}. Pirexiano {U/P}. Con número {2/G}.`))
	for _, quiero := range []string{
		"<strong>1</strong>",
		`<span class="rg-ref">(702.19b)</span>`,
		`<span class="rg-sim"><i class="ms ms-2 ms-cost" role="img" aria-label="2"></i></span>`,
		`<span class="rg-sim"><i class="ms ms-tap ms-cost" role="img" aria-label="girar"></i></span>`,
		`<span class="rg-sim"><i class="ms ms-untap ms-cost" role="img" aria-label="enderezar"></i>.</span>`,
		`<span class="rg-ref">(702.16b–f)</span>`,
		`<span class="rg-ref">(Glosario, 704.5g)</span>`,
		`<a href="#e2">escenario E2</a>`,
		`<span class="rg-ref">(MTR 7.7)</span>`,
		`<span class="rg-ref">(100.2b, MTR 7.1)</span>`,
		`<span class="rg-ref">(MTR Apéndice B)</span>`,
		`<span class="rg-sim"><i class="ms ms-e ms-cost" role="img" aria-label="energía"></i>.</span>`,
		`<span class="rg-sim"><i class="ms ms-s ms-cost" role="img" aria-label="nevado"></i>.</span>`,
		`<span class="rg-sim"><i class="ms ms-rg ms-cost" role="img" aria-label="rojo o verde"></i>.</span>`,
		`<span class="rg-sim"><i class="ms ms-up ms-cost" role="img" aria-label="azul o 2 vidas"></i>.</span>`,
		`<span class="rg-sim"><i class="ms ms-2g ms-cost" role="img" aria-label="verde o 2 cualesquiera"></i>.</span>`,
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
		// Por orden alfabético, salvo los escenarios, que van por número
		for i := 1; i < len(g.Fichas); i++ {
			a, b := g.Fichas[i-1], g.Fichas[i]
			if g.Tipo != Escenario && Normalizar(a.Nombre) > Normalizar(b.Nombre) {
				t.Errorf("grupo %q: %q va antes que %q", g.Tipo, a.Nombre, b.Nombre)
			}
		}
	}
	for i, f := range p.Grupos[len(p.Grupos)-1].Fichas {
		if f.Etiqueta() != fmt.Sprintf("E%d", i+1) {
			t.Errorf("los escenarios deben ir en orden E1, E2…: en la posición %d está %s", i+1, f.Etiqueta())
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

// Las mecánicas de la tanda 2 (Star Trek, Reality Fracture y The Hobbit) deben estar siempre.
func TestMecanicasTanda2(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"pertrechar", "transporteme", "historiado", "ciclo", "estimulo", "retrospectiva", "destreza",
			"afinidad", "estallido-solar", "agotar", "convocar", "regalar", "tripular"},
		Accion:           {"empoderar-a-jace", "enrolar", "alistar", "asimilar", "contemplar", "duplicar", "curar", "explorar", "descubrir"},
		PalabraHabilidad: {"aterrizaje", "mundos-desconocidos", "federacion", "umbral", "ferocidad", "dominio"},
		Concepto:         {"preparada", "dilema", "tesoro", "comida"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 15; i <= 37; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

// Las fichas de la tanda 3 (colecciones de 2025-2026 y draft) deben estar siempre.
func TestMecanicasTanda3(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"enciende-el-motor", "ensillar", "armonizar", "movilizar", "elegir-un-trabajo", "teletransportar",
			"altercado", "balanceo", "controlar-el-fuego", "infiltracion", "incrementar", "potenciar", "colaboracion",
			"cambiaformas", "gradual", "paradigma", "evocar"},
		Accion: {"perdurar", "controlar-el-aire", "controlar-la-tierra", "controlar-el-agua", "perjudicar", "confabular", "transformar"},
		PalabraHabilidad: {"rafaga", "renovar", "vacuo", "vivido", "asociacion", "esfumarse", "colofon", "infundir",
			"opus", "converger", "incursion", "necrario"},
		Concepto: {"saga", "aventura", "presagio", "contador-de-aturdimiento", "contador-de-consumacion", "aterrizador", "mutageno"},
		Draft:    {"booster-draft", "mazo-de-draft", "banquillo", "enfrentamiento", "texto-oracle"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 38; i <= 71; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Los nombres de El Confín de la Eternidad salen del artículo oficial (Scryfall no la tiene en español)
	for _, id := range []string{"teletransportar", "vacuo", "aterrizador"} {
		if m[id].Articulo == "" {
			t.Errorf("%q: el nombre sale del artículo oficial de Wizards (Articulo)", id)
		}
	}
}

// Las fichas de la tanda 4 (colecciones de 2023-2024 y final del turno) deben estar siempre.
func TestMecanicasTanda4(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"tramar", "disfrazarse", "toxico", "vacio", "arrebato", "negociar", "respaldar", "elaborar",
			"cria", "por-mirrodin", "concesion", "perfeccionado", "inminente"},
		Accion: {"incubar", "manifestar-miedo", "recabar-pruebas", "sospechar", "adaptar", "el-anillo-te-tienta",
			"rebuscar", "enmascarar"},
		PalabraHabilidad: {"corrupto", "delirio", "descender", "inquietante", "sobrevivir", "celebracion", "valentia",
			"descenso-abismal"},
		Concepto: {"batalla", "sala", "caso", "clase", "papel", "contadores-de-veneno", "energia", "mapa",
			"cometer-un-crimen", "forajido", "gastar", "final-del-turno", "boca-abajo"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 72; i <= 101; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

// Las fichas de la tanda 5 (colecciones de 2021-2022, clásicas de cubo y Commander) deben estar siempre.
func TestMecanicasTanda5(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"profetizar", "alardear", "diurno-nocturno", "perturbar", "descomposicion", "recortar",
			"entrenamiento", "aprovechar", "reconfigurar", "ninjutsu", "irrupcion", "victimizar", "reclutar",
			"adelanto", "prototipo", "desenterrar", "modular", "miriada", "suspender", "esconder", "tormenta",
			"elegir-un-trasfondo", "cascada", "metamorfosis", "demencia", "excavar", "persistir", "resiliencia",
			"mutacion", "escapatoria"},
		Accion:           {"aprender", "adentrarse-en-la-mazmorra", "incitar"},
		PalabraHabilidad: {"hechiceria", "aquelarre", "canalizar", "atacar-en-manada"},
		Concepto: {"dia-y-noche", "nevado", "iniciativa", "tirar-un-dado", "sangre", "contador-de-escudo",
			"modificada", "piedra-de-poder"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 103; i <= 138; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Enlist es «Reclutar» y Recruit es «Alistar»: dos fichas distintas que no deben confundirse
	if m["reclutar"].Ingles != "Enlist" || m["alistar"].Ingles != "Recruit" {
		t.Error("reclutar debe ser Enlist y alistar, Recruit")
	}
}

// Las fichas de la tanda 6 (Commander y colecciones de 2019-2020) deben estar siempre.
func TestMecanicasTanda6(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad:        {"camarada", "companero", "insurgencia", "espectaculo", "ultratumba", "replicar"},
		PalabraHabilidad: {"teson", "constelacion", "adenda"},
		Concepto:         {"planeswalker", "devocion", "grupo", "carta-modal-de-dos-caras", "contador-de-habilidad", "monarca"},
		Commander: {"comandante", "mazo-de-commander", "identidad-de-color", "impuesto-de-comandante",
			"volver-a-la-zona-de-mando", "dano-de-comandante", "commander-draft", "partida-multijugador", "abandonar-la-partida"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 139; i <= 168; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Partner es «Camarada» y Companion es «Compañero»: dos habilidades distintas
	if m["camarada"].Ingles != "Partner" || m["companero"].Ingles != "Companion" {
		t.Error("camarada debe ser Partner y compañero, Companion")
	}
}

// Las fichas de la tanda 7 (2017-2018, clásicas de cubo y Commander) deben estar siempre.
func TestMecanicasTanda7(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"secuela", "ascender", "improvisar", "embalsamar", "eternizar", "mentor", "recargar", "afligir",
			"camarada-de", "recuperar", "eco", "dragar", "evolucionar", "infectar", "debilitar", "aniquilador",
			"exaltado", "velo", "inspirar-temor", "intimidar", "arma-viviente", "rebote", "sobrecarga", "fabricar",
			"desandar", "cruza-tierra", "reyerta"},
		Accion: {"espolear", "apoyar", "votar"},
		PalabraHabilidad: {"revuelta", "enfurecer", "despojos", "eminencia", "teniente", "unir-fuerzas",
			"oferta-tentadora", "voluntad-del-consejo", "dilema-del-consejo", "parlamentar"},
		Concepto:  {"historico", "carta-partida", "contadores-mas-menos"},
		Commander: {"gigante-de-dos-cabezas", "planechase", "archenemy"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 169; i <= 209; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Exert es «espolear» y Shroud es «Velo» (no «antimaleficio»): nombres que de memoria se fallan
	if m["espolear"].Ingles != "Exert" || m["velo"].Ingles != "Shroud" {
		t.Error("espolear debe ser Exert y velo, Shroud")
	}
}

// Las fichas de la tanda 8 (2015-2016 y mesa avanzada) deben estar siempre.
func TestMecanicasTanda8(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad:        {"megametamorfosis", "prestigio", "despertar", "impulso", "rapidez", "escurridizo", "ingerir", "expandir"},
		Accion:           {"regenerar", "fortalecer", "monstruosidad", "combinar"},
		PalabraHabilidad: {"dominio-de-hechizos", "alianza", "formidable", "secuaz"},
		Concepto:         {"mana-incoloro", "capas", "efectos-de-reemplazo"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 210; i <= 235; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Rally es «Alianza» y Alliance es «Asociación»: dos palabras de habilidad distintas
	if m["alianza"].Ingles != "Rally" || m["asociacion"].Ingles != "Alliance" {
		t.Error("alianza debe ser Rally y asociación, Alliance")
	}
}

// Las fichas de la tanda 9 (2013-2014) deben estar siempre.
func TestMecanicasTanda9(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad:        {"fusionar", "extorsionar", "cifrar", "tributo", "supervivencia", "destronar", "multiestimulo"},
		PalabraHabilidad: {"heroismo", "inspiracion", "esfuerzo", "batallon", "empujon"},
		Commander:        {"conspiracy-draft"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 236; i <= 248; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Outlast es «Supervivencia» y Survival es «Sobrevivir»: dos mecánicas distintas
	if m["supervivencia"].Ingles != "Outlast" || m["sobrevivir"].Ingles != "Survival" {
		t.Error("supervivencia debe ser Outlast y sobrevivir, Survival")
	}
}

// Las fichas de la tanda 10 (2011-2012) deben estar siempre.
func TestMecanicasTanda10(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad:        {"unir-almas", "milagro", "desatar", "carronar", "sed-de-sangre", "grito-de-batalla"},
		Accion:           {"repoblar", "detener"},
		PalabraHabilidad: {"metalurgia", "estampa", "hora-fatidica"},
		Concepto:         {"mana-pirexiano"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 249; i <= 260; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

func TestMecanicasTanda11(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad:        {"subir-de-nivel", "amparar", "devorar", "conspirar", "armadura-umbra", "rondar", "reforzar", "empalmar"},
		Accion:           {"enfrentarse"},
		PalabraHabilidad: {"hermandad", "croma"},
		Concepto:         {"mana-hibrido", "estirpe"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 261; i <= 276; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

func TestMecanicasTanda12(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"bushido", "migracion-de-almas", "entrelazar", "mantenimiento-acumulativo", "transmutar",
			"fraccion-de-segundo", "injertar", "flanquea", "desmaterializarse", "se-desvanece", "acechar",
			"amplificar", "reproducir", "provocar", "recobrar", "presagiar"},
		PalabraHabilidad: {"temerario", "irradiar"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 277; i <= 294; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

// TestPalabrasClave: las palabras clave en inglés de las cartas (como las da Scryfall)
// llevan a su ficha, y cada clave está normalizada y apunta a una ficha que existe.
func TestPalabrasClave(t *testing.T) {
	m := PalabrasClave()
	ids := porID()
	casos := map[string]string{
		"Flying": "vuela", "Miracle": "milagro", "Level Up": "subir-de-nivel", "Scry": "adivinar",
		"Cumulative upkeep": "mantenimiento-acumulativo", "Landfall": "aterrizaje", "Split second": "fraccion-de-segundo",
		"Shadow": "se-desvanece", "Typecycling": "ciclo", "Umbra armor": "armadura-umbra", "Start your engines!": "enciende-el-motor",
	}
	for kw, id := range casos {
		if got := m[Normalizar(kw)].ID; got != id {
			t.Errorf("%q lleva a %q, quiero %q", kw, got, id)
		}
	}
	for k, e := range m {
		if k != Normalizar(k) {
			t.Errorf("clave sin normalizar: %q", k)
		}
		f, ok := ids[e.ID]
		if !ok || f.Nombre != e.Nombre || f.Tipo == Escenario || f.Tipo == Draft {
			t.Errorf("%q apunta a %q, que no es una ficha válida", k, e.ID)
		}
	}
	// El nombre en inglés de una ficha gana a los alias de otra
	for _, e := range contenido {
		if e.Tipo != Escenario && e.Tipo != Draft && e.Ingles != "" {
			if got := m[Normalizar(e.Ingles)]; got.ID == "" {
				t.Errorf("falta la clave de %q (%s)", e.Ingles, e.ID)
			}
		}
	}
	p := Pagina()
	if !strings.Contains(string(p.ClavesJSON), `"miracle":{"id":"milagro","nombre":"Milagro"}`) ||
		!strings.Contains(string(p.SimbolosJSON), `"T":["ms-tap","girar"]`) {
		t.Error("la página no lleva los mapas de palabras clave y símbolos en JSON")
	}
}

func TestMecanicasTanda13(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Accion: {"activar", "anexar", "lanzar", "jugar", "descartar", "intercambiar", "mostrar", "barajar",
			"girar-y-enderezar", "predestinar", "triplicar"},
		Habilidad: {"escuadra", "impetu", "voracidad", "parkour", "ofrenda", "demostrar", "ondear", "epico",
			"audacia", "tormenta-sepulcral", "fortificar", "caballeria"},
		PalabraHabilidad: {"grandeza", "recolectar", "concilio-secreto", "voluntad-de-los-planeswalkers",
			"al-frente-de-batalla", "descubrimientos"},
		Concepto: {"salir-de-fase"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 295; i <= 325; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

func TestEscenariosTanda14(t *testing.T) {
	m := porID()
	for i := 326; i <= 345; i++ {
		if e, ok := m[fmt.Sprintf("e%d", i)]; !ok || e.Tipo != Escenario {
			t.Errorf("falta el escenario E%d", i)
		}
	}
}

// Las fichas de la tanda 15 (las que faltaban del CR) y sus escenarios deben estar siempre.
func TestMecanicasTanda15(t *testing.T) {
	m := porID()
	quiero := map[Tipo][]string{
		Habilidad: {"absorber", "cambio-de-aura", "frenesi", "venenoso", "transfigurar", "infinito", "asistir",
			"agenda-oculta", "metal-viviente", "more-than-meets-the-eye"},
		Accion:           {"buscar", "apropiarse", "decision-villanesca", "viajar-en-el-tiempo", "convertir"},
		PalabraHabilidad: {"paradoja", "rompereglas"},
	}
	for tipo, ids := range quiero {
		for _, id := range ids {
			if e, ok := m[id]; !ok || e.Tipo != tipo {
				t.Errorf("falta %q (%s)", id, tipo)
			}
		}
	}
	for i := 346; i <= 368; i++ {
		if _, ok := m[fmt.Sprintf("e%d", i)]; !ok {
			t.Errorf("falta el escenario E%d", i)
		}
	}
	// Sin cartas en español: nombre habitual y la carta en inglés en la nota
	for _, id := range []string{"asistir", "agenda-oculta", "metal-viviente", "more-than-meets-the-eye",
		"viajar-en-el-tiempo", "convertir", "paradoja", "rompereglas"} {
		if !m[id].Habitual {
			t.Errorf("%q: debe ser un término habitual (no hay cartas en español)", id)
		}
	}
}
