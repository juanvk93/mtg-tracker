// Paquete models define las estructuras de datos del tracker de Magic
package models

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Temporada representa un año de juego (ej: 2026)
type Temporada struct {
	ID     int
	Anio   int
	Estado string // "activa" o "cerrada"
}

// Sesion representa una sesión de draft mensual
type Sesion struct {
	ID          int
	TemporadaID int
	Fecha       time.Time
	Descripcion string
	// Coleccion es lo que se drafteó: el código de una colección del catálogo
	// (internal/colecciones, p. ej. "DSK") o un texto libre como "Cubo". Vacío si no se apuntó.
	Coleccion string
	// EnfrentamientoUnico: cada pareja de jugadores se enfrenta una sola vez en la sesión,
	// así que si A venció a B, B no puede figurar como vencedor de A.
	EnfrentamientoUnico bool
	// RondasSugeridas: en Registrar resultados se enseña el emparejador, que propone las rondas
	// con los enfrentamientos que faltan. Solo con EnfrentamientoUnico (lo asegura el handler).
	RondasSugeridas bool
}

// Duda es una duda de reglas enviada desde el reglamento para revisarla en el admin.
type Duda struct {
	ID       int
	Texto    string
	Autor    string // opcional
	Creada   time.Time
	Resuelta bool
}

// Jugador representa un participante del grupo
type Jugador struct {
	ID     int
	Nombre string
	Color  string // color identificativo en hex (ej: "#e63946")
	Avatar string // emoji o iniciales
	Activo bool   // false = jugador retirado (mantiene histórico, sale de los formularios)
}

// ResultadoSesion representa el resultado de un jugador en una sesión
type ResultadoSesion struct {
	ID        int
	SesionID  int
	JugadorID int
	Victorias []int    // IDs de jugadores a los que ganó
	Derrotas  []int    // IDs de jugadores contra los que perdió
	Colores   []string // colores jugados: W, U, B, R, G
}

// FilaRanking es una fila del ranking calculado
type FilaRanking struct {
	Jugador        Jugador
	Partidas       int
	Victorias      int
	Derrotas       int
	WinRate        float64
	RachaActual    int    // longitud de la racha actual (siempre >= 0)
	RachaTipo      string // "W" o "L"
	MejorRacha     int    // racha de victorias más larga de la temporada
	ColorPrincipal string // color de maná más jugado en la temporada ("" si ninguno)
	Elo            int    // rating Elo de la temporada (empieza en 1500)
	EloDelta       int    // variación del Elo en su último draft con partidas
}

// EstadisticaColor contiene estadísticas por color para un jugador
type EstadisticaColor struct {
	Color     string
	Nombre    string
	Veces     int // nº de drafts (resultados) en los que jugó este color
	Partidas  int // partidas individuales jugadas con este color (victorias + derrotas)
	Victorias int
	WinRate   float64
}

// CombinacionColor representa una combinación de colores (1-5 colores) y su frecuencia
type CombinacionColor struct {
	Colores []string // ej: ["U", "B"] para Azul/Negro
	Veces   int      // cuántas veces ha jugado esta combinación
}

// MejorSesion representa la mejor sesión de un jugador
type MejorSesion struct {
	SesionID    int
	Fecha       time.Time
	Descripcion string
	Victorias   int
	Derrotas    int
}

// RivalFrecuente representa el rival más jugado por un jugador
type RivalFrecuente struct {
	Rival     Jugador
	Partidas  int // total de partidas contra ese rival
	Victorias int // victorias del jugador sobre ese rival
	Derrotas  int // derrotas del jugador contra ese rival
}

// RivalConWinRate extiende RivalFrecuente con win rate y categoría
type RivalConWinRate struct {
	Rival     Jugador
	Partidas  int
	Victorias int
	Derrotas  int
	WinRate   float64 // % de victorias del jugador sobre este rival
}

// DistribucionDrafts contiene el conteo de drafts por nº de colores jugados
type DistribucionDrafts struct {
	Mono        int // drafts de 1 color
	Bicolor     int // drafts de 2 colores
	Tricolor    int // drafts de 3 colores
	Cuatricolor int // drafts de 4 colores
	Pentacolor  int // drafts de 5 colores
	Total       int
}

// H2HExtendido contiene el detalle de los enfrentamientos directos entre dos jugadores
type H2HExtendido struct {
	HeadToHead
	Encuentros []EncuentroH2H // un encuentro por sesión donde jugaron juntos
}

// EncuentroH2H representa un enfrentamiento concreto entre dos jugadores en una sesión
type EncuentroH2H struct {
	SesionID     int
	Fecha        time.Time
	Descripcion  string
	ColoresJ1    []string // colores que jugaba J1 en esa sesión
	ColoresJ2    []string // colores que jugaba J2 en esa sesión
	GanadasPorJ1 int      // partidas que J1 ganó a J2 en esa sesión
	GanadasPorJ2 int      // partidas que J2 ganó a J1 en esa sesión
}

// RachaRecord representa la mejor racha histórica de un jugador
type RachaRecord struct {
	Longitud int    // número de sesiones consecutivas ganadas
	Tipo     string // "W" (victorias) o "L" (derrotas)
}

// EstadisticasJugador agrupa todas las estadísticas individuales de un jugador
type EstadisticasJugador struct {
	Jugador            Jugador
	Colores            []EstadisticaColor
	CombinacionTop     *CombinacionColor // puede ser nil si no hay datos
	MejorSesion        *MejorSesion      // puede ser nil
	RivalTop           *RivalFrecuente   // rival más frecuente; puede ser nil
	Verdugo            *RivalConWinRate  // rival contra quien peor win rate tiene; puede ser nil
	Victima            *RivalConWinRate  // rival contra quien mejor win rate tiene; puede ser nil
	Rivales            []RivalConWinRate // cada rival activo con sus V/D (más partidas primero)
	RachaRecord        RachaRecord
	PromedioVictorias  float64 // victorias / sesiones jugadas
	SesionesJugadas    int
	DesviacionWinRate  float64 // 0 = muy constante, valores altos = irregular
	DistribucionDrafts DistribucionDrafts
	DraftsGanados      int     // nº de sesiones que ganó (más victorias, empates incluidos)
	PosicionMedia      float64 // posición media en las sesiones jugadas (1 = mejor)
	Tendencia          string  // "up" | "down" | "flat" según el win rate reciente
}

// DistribucionColor cuenta cuántas veces se ha jugado cada color en el grupo
type DistribucionColor struct {
	Color      string
	Nombre     string
	Veces      int
	Porcentaje float64
}

// DraftJugador resume la participación de un jugador en una sesión (para su perfil).
type DraftJugador struct {
	SesionID    int
	Fecha       time.Time
	Descripcion string
	Victorias   int
	Derrotas    int
	Colores     []string
	Notas       string
	Top         bool // fue quien más victorias tuvo esa sesión (empatado o en solitario)
}

// ResumenTemporada contiene el resumen ejecutivo de una temporada
type ResumenTemporada struct {
	Temporada      Temporada
	TotalSesiones  int
	TotalJugadores int
	TotalPartidas  int
	Campeon        *FilaRanking // jugador con más victorias
	Subcampeon     *FilaRanking // segundo en el ranking
	Tercero        *FilaRanking // tercero en el ranking
	ColorDominante string       // color más jugado de la temporada
	Ranking        []FilaRanking
}

// HeadToHead contiene el historial entre dos jugadores
type HeadToHead struct {
	Jugador1    Jugador
	Jugador2    Jugador
	VictoriasJ1 int
	VictoriasJ2 int
	Total       int
}

// SesionDetalle contiene el detalle de una sesión con resultados
type SesionDetalle struct {
	Sesion     Sesion
	Temporada  Temporada
	Resultados []ResultadoDetalle
}

// ResultadoDetalle contiene el resultado de un jugador con nombres resueltos
type ResultadoDetalle struct {
	Jugador        Jugador
	Victorias      []Jugador
	Derrotas       []Jugador
	Colores        []string
	Notas          string // arquetipo/mazo o comentario libre de ese draft
	TotalVictorias int
	TotalDerrotas  int
}

// IconoJugador representa un icono de Mana Font disponible como avatar
type IconoJugador struct {
	Clase  string // clase CSS de Mana Font (ej: "ms-planeswalker")
	Nombre string // nombre legible en español
}

// IconosJugador devuelve un catálogo de 30 iconos de Mana Font para usar como avatar.
// No incluye los cinco colores de maná (W, U, B, R, G) para evitar confusión con los badges.
func IconosJugador() []IconoJugador {
	return []IconoJugador{
		// Tipos de carta
		{Clase: "ms-planeswalker", Nombre: "Planeswalker"},
		{Clase: "ms-creature", Nombre: "Criatura"},
		{Clase: "ms-instant", Nombre: "Instantáneo"},
		{Clase: "ms-sorcery", Nombre: "Conjuro"},
		{Clase: "ms-enchantment", Nombre: "Encantamiento"},
		{Clase: "ms-artifact", Nombre: "Artefacto"},
		{Clase: "ms-land", Nombre: "Tierra"},
		{Clase: "ms-token", Nombre: "Token"},
		{Clase: "ms-tribal", Nombre: "Tribal"},
		// Habilidades
		{Clase: "ms-ability-deathtouch", Nombre: "Toque mortal"},
		{Clase: "ms-ability-flying", Nombre: "Volar"},
		{Clase: "ms-ability-haste", Nombre: "Prisa"},
		{Clase: "ms-ability-hexproof", Nombre: "Antimaleficio"},
		{Clase: "ms-ability-lifelink", Nombre: "Vínculo vital"},
		{Clase: "ms-ability-trample", Nombre: "Arrollar"},
		{Clase: "ms-ability-vigilance", Nombre: "Vigilancia"},
		{Clase: "ms-ability-menace", Nombre: "Amenaza"},
		{Clase: "ms-ability-first-strike", Nombre: "Daño primero"},
		{Clase: "ms-ability-double-strike", Nombre: "Doble daño"},
		{Clase: "ms-ability-flash", Nombre: "Destello"},
		{Clase: "ms-ability-prowess", Nombre: "Proeza"},
		{Clase: "ms-ability-defender", Nombre: "Defensor"},
		// Símbolos especiales
		{Clase: "ms-p", Nombre: "Phyrexian"},
		{Clase: "ms-chaos", Nombre: "Caos"},
		{Clase: "ms-saga", Nombre: "Saga"},
		{Clase: "ms-dfc-spark", Nombre: "Chispa"},
		{Clase: "ms-dfc-night", Nombre: "Noche"},
		{Clase: "ms-dfc-moon", Nombre: "Luna"},
		{Clase: "ms-s", Nombre: "Nieve"},
		{Clase: "ms-infinity", Nombre: "Infinito"},
	}
}

// NombreColor devuelve el nombre legible de un color de Magic
func NombreColor(codigo string) string {
	nombres := map[string]string{
		"W": "Blanco",
		"U": "Azul",
		"B": "Negro",
		"R": "Rojo",
		"G": "Verde",
	}
	if n, ok := nombres[codigo]; ok {
		return n
	}
	return codigo
}

// EmojiColor devuelve un icono de Mana Font (HTML) que representa el color de Magic.
// Usa la fuente tipográfica "Mana Font" de Andrew Gioia que contiene los símbolos
// oficiales de los colores de maná. Requiere cargar el CSS de Mana Font en el <head>.
// La clase ms-cost añade el círculo de fondo como en las cartas de Magic.
func EmojiColor(codigo string) template.HTML {
	codigos := map[string]bool{"W": true, "U": true, "B": true, "R": true, "G": true}
	if !codigos[codigo] {
		return template.HTML(codigo)
	}
	letra := strings.ToLower(codigo)
	return template.HTML(fmt.Sprintf(
		`<i class="ms ms-%s ms-cost" aria-hidden="true"></i>`,
		letra,
	))
}

// AvatarPorDefecto es el icono que se usa cuando un jugador no tiene avatar válido
const AvatarPorDefecto = "ms-planeswalker"

// reClaseMana es el formato de una clase de Mana Font ("ms-" + letras, números y guiones)
var reClaseMana = regexp.MustCompile(`^ms-[a-z0-9-]+$`)

// clasesRenombradas traduce clases de avatar que el catálogo ofreció con un nombre que no
// existe en Mana Font (se veían vacías) a la clase correcta. db.aplicarEsquema corrige
// también las ya guardadas; esto cubre los backups antiguos que se importen.
var clasesRenombradas = map[string]string{
	"ms-snow": "ms-s", // nieve
}

// NormalizarAvatar valida un avatar antes de guardarlo (formulario o backup):
//   - Clases de Mana Font: solo si tienen formato de clase válido (ms-…). Cualquier
//     otra cosa que empiece por "ms-" podría inyectar HTML en el atributo class.
//   - Avatares antiguos (emojis): se aceptan si son cortos; al pintarlos se escapan.
//
// Lo que no cumple se sustituye por el avatar por defecto.
func NormalizarAvatar(avatar string) string {
	avatar = strings.TrimSpace(avatar)
	switch {
	case avatar == "":
		return AvatarPorDefecto
	case strings.HasPrefix(avatar, "ms-"):
		if nueva, ok := clasesRenombradas[avatar]; ok {
			return nueva
		}
		if reClaseMana.MatchString(avatar) {
			return avatar
		}
		return AvatarPorDefecto
	case utf8.RuneCountInString(avatar) <= 8:
		return avatar
	default:
		return AvatarPorDefecto
	}
}

// RenderAvatar devuelve el HTML del avatar: icono de Mana Font si es una clase válida,
// o el texto escapado (emojis antiguos). Nunca inserta el valor sin validar/escapar.
func RenderAvatar(avatar string) template.HTML {
	if avatar == "" {
		avatar = AvatarPorDefecto
	}
	if strings.HasPrefix(avatar, "ms-") {
		if nueva, ok := clasesRenombradas[avatar]; ok {
			avatar = nueva
		}
		if !reClaseMana.MatchString(avatar) {
			avatar = AvatarPorDefecto
		}
		return template.HTML(`<i class="ms ` + avatar + `" aria-hidden="true"></i>`)
	}
	return template.HTML(template.HTMLEscapeString(avatar))
}

// ColorPorDefecto es el color identificativo de un jugador sin color válido
const ColorPorDefecto = "#6c757d"

var reColorHex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// NormalizarColor deja solo colores hex "#rrggbb" (lo que envía <input type="color">).
// Un color vacío o raro rompería los estilos que le añaden transparencia ("{{.Color}}18").
func NormalizarColor(color string) string {
	color = strings.TrimSpace(color)
	if reColorHex.MatchString(color) {
		return strings.ToLower(color)
	}
	return ColorPorDefecto
}
