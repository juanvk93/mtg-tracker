package logros

import (
	"time"

	"mtg-tracker/internal/models"
)

// Rareza de una insignia, como las de las cartas de Magic. Se calcula según cuántos
// jugadores la consiguen (rarezaPorReparto).
type Rareza string

const (
	Comun       Rareza = "comun"
	Infrecuente Rareza = "infrecuente"
	Rara        Rareza = "rara"
	Mitica      Rareza = "mitica"
)

// nivel ordena las rarezas: 3 mítica … 0 común.
func (r Rareza) nivel() int {
	switch r {
	case Mitica:
		return 3
	case Rara:
		return 2
	case Infrecuente:
		return 1
	default:
		return 0
	}
}

// Nombre devuelve la rareza en texto legible.
func (r Rareza) Nombre() string {
	switch r {
	case Mitica:
		return "Mítica"
	case Rara:
		return "Rara"
	case Infrecuente:
		return "Infrecuente"
	default:
		return "Común"
	}
}

// Categorías de los títulos, en el orden en que aparecen en el catálogo.
const (
	CatRendimiento = "Rendimiento"
	CatRachas      = "Rachas"
	CatColores     = "Colores"
	CatRivalidades = "Rivalidades"
	CatMomentos    = "Momentos"
)

// Puesto es la posición de un jugador en la clasificación de un título.
type Puesto struct {
	Jugador  models.Jugador
	Posicion int    // 1 = líder; los empatados comparten posición
	Valor    string // valor ya formateado: "66.7%", "4 victorias", "2 a Beto"…
	// Colores es el color o la combinación de la que habla el valor (Alquimista, Fiel a
	// su mazo), para pintarla con Mana Font. Vacío en el resto.
	Colores []string
	// Pareja es el otro jugador en los títulos de pareja (Rivalidad del año).
	Pareja *models.Jugador

	num      float64 // valor numérico, redondeado como se muestra (para ordenar)
	valido   bool    // el valor alcanza el mínimo para ganar el título
	marcador [2]int  // victorias de Jugador y de Pareja entre sí (títulos de pareja)
}

// Titulo es un título de temporada ("el que más X") ya resuelto.
type Titulo struct {
	Clave       string
	Icono       string // emoji ("" en los títulos de color: ver Color)
	Color       string // W, U, B, R o G en los títulos de color, para pintarlo con Mana Font
	Nombre      string
	Descripcion string
	Categoria   string
	// Broma marca los títulos en tono de humor (Saco de boxeo, Gafe…): nunca sirven de
	// mención especial y solo son el título principal si el jugador no tiene otro.
	Broma bool

	Ganadores     []Puesto // varios si hay empate; vacío si el título queda desierto
	Perseguidor   *Puesto  // el mejor clasificado tras los ganadores (para la carrera)
	Clasificacion []Puesto // todos los candidatos, del mejor al peor
	Desierto      string   // por qué nadie se lo lleva ("" si tiene ganador)
}

// SesionRef identifica un draft en el que se consiguió una insignia.
type SesionRef struct {
	ID          int
	Fecha       time.Time
	Descripcion string
}

// Conseguida es un jugador que tiene una insignia.
type Conseguida struct {
	Jugador  models.Jugador
	Veces    int
	Sesiones []SesionRef // drafts en los que la consiguió (vacío en las de toda la temporada)
}

// Insignia es un logro desbloqueable: la consigue cualquiera que cumpla la condición.
type Insignia struct {
	Clave       string
	Icono       string
	Nombre      string
	Descripcion string
	Rareza      Rareza
	Conseguidas []Conseguida // quién la tiene, de más a menos veces
}

// TituloGanado es un título visto desde un jugador, con su propio puesto y valor.
type TituloGanado struct {
	Titulo *Titulo
	Puesto Puesto
}

// InsigniaJugador es una insignia vista desde un jugador (Veces 0 = aún no la tiene).
type InsigniaJugador struct {
	Insignia *Insignia
	Veces    int
	Sesiones []SesionRef
}

// Vitrina reúne los logros de un jugador en la temporada.
type Vitrina struct {
	Jugador   models.Jugador
	Titulos   []TituloGanado    // títulos que se lleva, en el orden del catálogo
	Mencion   *TituloGanado     // solo si no se lleva ninguno: su mejor puesto real
	Insignias []InsigniaJugador // todas: primero las conseguidas, luego las que le faltan
	// Principal es el nombre de su título más importante (el primero del catálogo que
	// no sea de broma), "Mención especial" si solo tiene mención, o "" si nada.
	Principal string
}

// Resultado es el palmarés completo de una temporada.
type Resultado struct {
	Titulos     []Titulo   // en el orden del catálogo, también los desiertos
	Insignias   []Insignia // de más a menos rara (a igual rareza, orden del catálogo)
	Vitrinas    []Vitrina  // una por jugador que opta a los logros, por ID
	Sesiones    int        // drafts jugados en la temporada (con algún resultado)
	MinSesiones int        // drafts mínimos para los títulos de porcentaje o media
}

// VitrinaDe devuelve la vitrina de un jugador, o nil si no opta a los logros.
func (r *Resultado) VitrinaDe(jugadorID int) *Vitrina {
	for i := range r.Vitrinas {
		if r.Vitrinas[i].Jugador.ID == jugadorID {
			return &r.Vitrinas[i]
		}
	}
	return nil
}

// Categoria agrupa los títulos de una categoría, para pintarlos por bloques.
type Categoria struct {
	Nombre  string
	Titulos []*Titulo
}

// PorCategoria devuelve los títulos agrupados por categoría, en el orden del catálogo.
func (r *Resultado) PorCategoria() []Categoria {
	var cats []Categoria
	for i := range r.Titulos {
		t := &r.Titulos[i]
		if n := len(cats); n == 0 || cats[n-1].Nombre != t.Categoria {
			cats = append(cats, Categoria{Nombre: t.Categoria})
		}
		cats[len(cats)-1].Titulos = append(cats[len(cats)-1].Titulos, t)
	}
	return cats
}

// Destacados devuelve los n primeros títulos del catálogo que ya tienen ganador y no son
// de broma: los principales, para un resumen breve.
func (r *Resultado) Destacados(n int) []*Titulo {
	var ts []*Titulo
	for i := range r.Titulos {
		if len(ts) == n {
			break
		}
		if t := &r.Titulos[i]; t.Desierto == "" && !t.Broma {
			ts = append(ts, t)
		}
	}
	return ts
}

// Menciones devuelve las vitrinas de quienes no se llevan ningún título y reciben una
// mención especial, en el orden de las vitrinas.
func (r *Resultado) Menciones() []*Vitrina {
	var vs []*Vitrina
	for i := range r.Vitrinas {
		if r.Vitrinas[i].Mencion != nil {
			vs = append(vs, &r.Vitrinas[i])
		}
	}
	return vs
}
