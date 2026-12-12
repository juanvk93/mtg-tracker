// Package reglamento contiene el reglamento de consulta rápida de la página /reglamento:
// habilidades y acciones de palabra clave, palabras de habilidad, conceptos generales,
// reglas propias del draft y escenarios dudosos.
//
// El contenido vive en contenido.go y se escribe con un método fijo para no inventar nada:
//   - Cada afirmación cita la regla de las Reglas Completas (Comprehensive Rules) que la
//     respalda, con la versión de VersionReglas. Las explicaciones son propias, no copia.
//     Un matiz que no está en ninguna regla numerada pero sí en las aclaraciones oficiales
//     de Wizards sobre una carta (rulings) se cita como "(ruling oficial)".
//   - Las reglas propias del draft (cómo se pasan los sobres, el banquillo…) no están en
//     las Reglas Completas sino en las Magic Tournament Rules (VersionMTR), y se citan
//     como "(MTR 7.7)". Son reglas de torneo: cada ficha del grupo Draft lo avisa.
//   - Los nombres en español salen del texto impreso de cartas en español (Scryfall), y cada
//     ficha guarda una carta donde aparece así (Impreso + Carta). Si una colección no está
//     en español en Scryfall, el nombre sale de un artículo oficial de Wizards en español
//     (Articulo). Si un término no está impreso en ninguna carta, se marca como Habitual.
//
// Los tests (reglamento_test.go) validan el formato de las reglas, los enlaces entre fichas
// y que el buscador encuentre cada término en inglés y en español.
package reglamento

import (
	"encoding/json"
	"html/template"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// VersionReglas es la versión de las Reglas Completas con la que se ha verificado el contenido.
const VersionReglas = "6 de noviembre de 2026"

// VersionMTR es la versión de las Magic Tournament Rules de las que salen las reglas del draft.
const VersionMTR = "27 de febrero de 2026"

// Tipo es la sección del reglamento a la que pertenece una entrada.
type Tipo string

const (
	Habilidad        Tipo = "habilidad" // habilidad de palabra clave (regla 702)
	Accion           Tipo = "accion"    // acción de palabra clave (regla 701)
	PalabraHabilidad Tipo = "palabra"   // palabra de habilidad (207.2c): sin reglas propias
	Concepto         Tipo = "concepto"  // término general de las reglas
	Draft            Tipo = "draft"     // regla propia del draft (sobre todo de las MTR)
	Commander        Tipo = "commander" // Commander, partidas multijugador y variantes (903, 800-810, 901-904)
	Escenario        Tipo = "escenario" // situación dudosa con su solución
)

// Tipos en el orden en que se muestran, con su título y su descripción. Dentro de cada
// grupo las fichas van por orden alfabético, salvo los escenarios (por número).
var Tipos = []struct {
	Tipo        Tipo
	Titulo      string
	Descripcion string
}{
	{Habilidad, "Habilidades", "Palabras clave que aparecen en las cartas: vuela, arrolla, toque mortal…"},
	{Accion, "Acciones", "Verbos con reglas propias: adivina, muele, lucha contra…"},
	{PalabraHabilidad, "Palabras de habilidad", "Nombres en cursiva que agrupan cartas parecidas: aterrizaje, umbral… No tienen reglas propias."},
	{Concepto, "Conceptos", "Términos de las reglas que conviene tener claros."},
	{Draft, "Draft", "Cómo se hace un draft, el mazo, el banquillo y las partidas. Casi todo son reglas de torneo: en casa podéis acordar otra cosa."},
	{Commander, "Commander", "El formato de 100 cartas con comandante y las partidas multijugador: zona de mando, impuesto y daño de comandante, identidad de color y Commander Draft."},
	{Escenario, "Escenarios", "Situaciones dudosas en la mesa y en el draft, con su solución."},
}

// Seccion es un apartado de una ficha ("Qué hace", "Detalles", "Ojo"…). Texto y Lista
// admiten **negrita**, referencias a reglas entre paréntesis, símbolos ({T}, {2}…) y
// enlaces "escenario E2" (ver Formatear).
type Seccion struct {
	Titulo string
	Texto  string
	Lista  []string
}

// Entrada es una ficha del reglamento. En los escenarios, Nombre es la pregunta y las
// secciones son "Solución" y "Por qué".
type Entrada struct {
	ID           string // ancla de la ficha (#id): minúsculas, cifras y guiones
	Tipo         Tipo
	Nombre       string // nombre en español (o la pregunta, en un escenario)
	Ingles       string // nombre oficial en inglés
	Reglas       string // reglas que la respaldan, separadas por ", " (p. ej. "702.2", "Glosario, 704.5g" o "100.2b, MTR 7.1")
	Impreso      string // texto impreso en una carta en español donde sale el nombre
	Carta        string // carta y colección de Impreso: "Moopsy (TRK)"
	Articulo     string // si no hay carta en español en Scryfall: título del artículo oficial de Wizards en español con el nombre
	Habitual     bool   // el nombre en español no sale impreso en las cartas
	Nota         string // aclaración opcional sobre el nombre
	Secciones    []Seccion
	Alias        []string // más términos de búsqueda, en cualquier idioma
	Relacionadas []string // IDs de otras fichas
}

// Etiqueta devuelve "E1", "E2"… para los escenarios (su ID es "e1", "e2"…).
func (e Entrada) Etiqueta() string {
	if e.Tipo != Escenario {
		return ""
	}
	return strings.ToUpper(e.ID)
}

// Todas devuelve todas las entradas en el orden del contenido.
func Todas() []Entrada { return contenido }

// --- Búsqueda ---

// sinAcento quita tildes, diéresis, ñ y ç. El buscador de reglamento.html hace lo mismo
// con normalize('NFD'), así que una letra nueva con tilde en el contenido debe añadirse
// aquí (lo comprueba TestNormalizarCubreElContenido).
var sinAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ñ", "n", "ç", "c",
)

// Normalizar pasa un texto a la forma con la que compara el buscador: minúsculas, sin
// acentos y con todo lo que no sea letra o cifra convertido en un espacio. Debe coincidir
// con normalizar() de reglamento.html.
func Normalizar(s string) string {
	s = sinAcento.Replace(strings.ToLower(s))
	var b strings.Builder
	espacio := true
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			espacio = false
		} else if !espacio {
			b.WriteByte(' ')
			espacio = true
		}
	}
	return strings.TrimSpace(b.String())
}

// Clave son los términos por los que se busca la ficha en primer lugar: nombre en
// español, en inglés y alias (en un escenario, su etiqueta y la pregunta).
func (e Entrada) Clave() string {
	partes := []string{e.Etiqueta(), e.Nombre, e.Ingles}
	partes = append(partes, e.Alias...)
	return Normalizar(strings.Join(partes, " "))
}

// Texto es todo el texto de la ficha, para encontrarla también por lo que explica. Un
// escenario incluye además los nombres de sus fichas relacionadas, para que "trample"
// encuentre los escenarios de arrolla.
func (e Entrada) Texto(porID map[string]Entrada) string {
	partes := []string{e.Clave(), e.Reglas, e.Impreso}
	for _, s := range e.Secciones {
		partes = append(partes, s.Texto)
		partes = append(partes, s.Lista...)
	}
	if e.Tipo == Escenario {
		for _, id := range e.Relacionadas {
			partes = append(partes, porID[id].Clave())
		}
	}
	return Normalizar(strings.Join(partes, " "))
}

// --- Formato del texto ---

var (
	reNegrita   = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reRegla     = `(?:\d{3}\.\d+[a-z]?(?:–[a-z])?|Glosario|ruling oficial|MTR \d+\.\d+|MTR Apéndice B)`
	reRefs      = regexp.MustCompile(`\(` + reRegla + `(?:, ` + reRegla + `)*\)`)
	reSimbolo   = regexp.MustCompile(`\{([^{}]+)\}([.,;:)»]*)`)
	reEscenario = regexp.MustCompile(`escenario E(\d+)`)
)

// simbolos traduce los símbolos de maná y de girar a su icono de Mana Font (clases
// comprobadas en mana-font 1.18) y a un texto para lectores de pantalla.
var simbolos = map[string][2]string{
	"T": {"ms-tap", "girar"}, "Q": {"ms-untap", "enderezar"}, "X": {"ms-x", "X"},
	"C": {"ms-c", "incoloro"}, "W": {"ms-w", "blanco"}, "U": {"ms-u", "azul"}, "E": {"ms-e", "energía"},
	"B": {"ms-b", "negro"}, "R": {"ms-r", "rojo"}, "G": {"ms-g", "verde"}, "S": {"ms-s", "nevado"},
	"0": {"ms-0", "0"}, "1": {"ms-1", "1"}, "2": {"ms-2", "2"}, "3": {"ms-3", "3"},
	"4": {"ms-4", "4"}, "5": {"ms-5", "5"}, "6": {"ms-6", "6"}, "7": {"ms-7", "7"},
	"8": {"ms-8", "8"}, "9": {"ms-9", "9"},
	// Híbridos (107.4): la clase de Mana Font junta las dos letras en el mismo orden
	"W/U": {"ms-wu", "blanco o azul"}, "W/B": {"ms-wb", "blanco o negro"}, "U/B": {"ms-ub", "azul o negro"},
	"U/R": {"ms-ur", "azul o rojo"}, "B/R": {"ms-br", "negro o rojo"}, "B/G": {"ms-bg", "negro o verde"},
	"R/G": {"ms-rg", "rojo o verde"}, "R/W": {"ms-rw", "rojo o blanco"}, "G/W": {"ms-gw", "verde o blanco"},
	"G/U": {"ms-gu", "verde o azul"},
	// Híbridos con número (107.4e): un maná de su color o dos cualesquiera
	"2/W": {"ms-2w", "blanco o 2 cualesquiera"}, "2/U": {"ms-2u", "azul o 2 cualesquiera"},
	"2/B": {"ms-2b", "negro o 2 cualesquiera"}, "2/R": {"ms-2r", "rojo o 2 cualesquiera"},
	"2/G": {"ms-2g", "verde o 2 cualesquiera"},
	// Pirexianos (107.4f): un maná de su color o 2 vidas
	"W/P": {"ms-wp", "blanco o 2 vidas"}, "U/P": {"ms-up", "azul o 2 vidas"}, "B/P": {"ms-bp", "negro o 2 vidas"},
	"R/P": {"ms-rp", "rojo o 2 vidas"}, "G/P": {"ms-gp", "verde o 2 vidas"},
}

// Formatear convierte un texto del contenido en HTML seguro: escapa todo y luego marca
// **negrita**, atenúa las referencias a reglas "(702.2b)", "(MTR 7.7)" y "(ruling oficial)",
// pinta los símbolos {T} {2}… con Mana Font y enlaza "escenario E2" con su ficha.
func Formatear(s string) template.HTML {
	h := template.HTMLEscapeString(s)
	h = reNegrita.ReplaceAllString(h, "<strong>$1</strong>")
	h = reRefs.ReplaceAllString(h, `<span class="rg-ref">$0</span>`)
	h = reSimbolo.ReplaceAllStringFunc(h, func(m string) string {
		partes := reSimbolo.FindStringSubmatch(m)
		sim, ok := simbolos[partes[1]]
		if !ok {
			return m
		}
		// El icono y la puntuación que lo sigue van juntos: si no, el navegador puede cortar
		// la línea justo después del icono y dejar el punto solo en la línea siguiente
		return `<span class="rg-sim"><i class="ms ` + sim[0] + ` ms-cost" role="img" aria-label="` + sim[1] + `"></i>` + partes[2] + `</span>`
	})
	h = reEscenario.ReplaceAllString(h, `<a href="#e$1">escenario E$1</a>`)
	return template.HTML(h)
}

// --- Vista para la plantilla ---

// SeccionVista es una Seccion ya formateada.
type SeccionVista struct {
	Titulo string
	Texto  template.HTML
	Lista  []template.HTML
	Ojo    bool // se pinta como aviso
}

// Enlace apunta a otra ficha.
type Enlace struct {
	ID     string
	Nombre string
}

// FichaVista es una Entrada preparada para reglamento.html.
type FichaVista struct {
	Entrada
	EsEscenario  bool
	NombreVista  template.HTML  // Nombre formateado (la pregunta de un escenario puede llevar {2})
	ImpresoVista template.HTML  // Impreso formateado
	Resumen      SeccionVista   // primera sección: se ve sin desplegar la ficha
	Resto        []SeccionVista // el resto: al desplegarla
	Enlaces      []Enlace
	ClaveBusca   string // data-clave
	TextoBusca   string // data-texto
}

// Grupo es una sección de la página (Habilidades, Acciones…).
type Grupo struct {
	Tipo        Tipo
	Titulo      string
	Descripcion string
	Fichas      []FichaVista
}

// PaginaVista son los datos de reglamento.html.
type PaginaVista struct {
	Grupos        []Grupo
	Total         int
	VersionReglas string
	VersionMTR    string
	// Para la consulta de cartas (static/js/cartas.js): de palabra clave a ficha y de
	// símbolo a icono, en JSON para el <script> de la página
	ClavesJSON   template.JS
	SimbolosJSON template.JS
}

// EnlaceFicha es la ficha a la que lleva una palabra clave de una carta.
type EnlaceFicha struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// PalabrasClave relaciona cada palabra clave, normalizada como Normalizar, con su ficha. Las
// cartas de Scryfall traen sus palabras clave en inglés (keywords: «Miracle», «Level Up»),
// así que vale el nombre en inglés de cada ficha y, si no lo pisa, cualquiera de sus alias.
// No entran los escenarios ni las fichas de draft (no son palabras clave de cartas).
func PalabrasClave() map[string]EnlaceFicha {
	m := map[string]EnlaceFicha{}
	vale := func(e Entrada) bool { return e.Tipo != Escenario && e.Tipo != Draft }
	for _, e := range contenido {
		if k := Normalizar(e.Ingles); vale(e) && k != "" {
			if _, ya := m[k]; !ya {
				m[k] = EnlaceFicha{ID: e.ID, Nombre: e.Nombre}
			}
		}
	}
	for _, e := range contenido {
		if !vale(e) {
			continue
		}
		for _, a := range e.Alias {
			if k := Normalizar(a); k != "" {
				if _, ya := m[k]; !ya {
					m[k] = EnlaceFicha{ID: e.ID, Nombre: e.Nombre}
				}
			}
		}
	}
	return m
}

var pagina = sync.OnceValue(construirPagina)

// Pagina devuelve los datos de la página, calculados una sola vez (el contenido es fijo).
func Pagina() PaginaVista { return pagina() }

func vistaSeccion(s Seccion) SeccionVista {
	v := SeccionVista{Titulo: s.Titulo, Texto: Formatear(s.Texto), Ojo: s.Titulo == "Ojo"}
	for _, l := range s.Lista {
		v.Lista = append(v.Lista, Formatear(l))
	}
	return v
}

func construirPagina() PaginaVista {
	porID := make(map[string]Entrada, len(contenido))
	for _, e := range contenido {
		porID[e.ID] = e
	}
	p := PaginaVista{VersionReglas: VersionReglas, VersionMTR: VersionMTR}
	// json.Marshal escapa <, > y &, así que es seguro dentro de un <script>
	claves, _ := json.Marshal(PalabrasClave())
	p.ClavesJSON = template.JS(claves)
	sims, _ := json.Marshal(simbolos)
	p.SimbolosJSON = template.JS(sims)
	for _, t := range Tipos {
		g := Grupo{Tipo: t.Tipo, Titulo: t.Titulo, Descripcion: t.Descripcion}
		for _, e := range contenido {
			if e.Tipo != t.Tipo {
				continue
			}
			f := FichaVista{
				Entrada:      e,
				EsEscenario:  e.Tipo == Escenario,
				NombreVista:  Formatear(e.Nombre),
				ImpresoVista: Formatear(e.Impreso),
				ClaveBusca:   e.Clave(),
				TextoBusca:   e.Texto(porID),
			}
			if len(e.Secciones) > 0 {
				f.Resumen = vistaSeccion(e.Secciones[0])
				for _, s := range e.Secciones[1:] {
					f.Resto = append(f.Resto, vistaSeccion(s))
				}
			}
			for _, id := range e.Relacionadas {
				f.Enlaces = append(f.Enlaces, Enlace{ID: id, Nombre: porID[id].Nombre})
			}
			g.Fichas = append(g.Fichas, f)
		}
		if t.Tipo != Escenario {
			sort.SliceStable(g.Fichas, func(i, j int) bool {
				return Normalizar(g.Fichas[i].Nombre) < Normalizar(g.Fichas[j].Nombre)
			})
		}
		p.Total += len(g.Fichas)
		p.Grupos = append(p.Grupos, g)
	}
	return p
}
