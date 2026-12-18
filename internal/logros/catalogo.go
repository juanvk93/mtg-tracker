package logros

import (
	"fmt"

	"mtg-tracker/internal/models"
)

// defTitulo describe un título del catálogo. Añadir un título es añadir una entrada a
// catalogoTitulos (y, si necesita una cifra nueva, calcularla en perfil.go).
type defTitulo struct {
	clave, icono, color, nombre, descripcion, categoria string
	broma                                               bool

	// medir devuelve el valor del jugador, redondeado como se muestra, y si opta al
	// título (false = no llega al mínimo de drafts o no tiene datos).
	medir func(p *perfil) (float64, bool)
	// menorGana: gana el valor más bajo. Si no, gana el más alto y solo cuenta si
	// supera umbral (0 por defecto: hace falta al menos 1 de lo que se cuente).
	menorGana bool
	umbral    float64
	// desempate opcional (gana el mayor). Sin él, un empate comparte el título.
	desempate func(p *perfil) float64
	// formato escribe el valor del jugador (y el color o combinación, si aplica).
	formato func(p *perfil, v float64) (string, []string)
	// eventoUnico: el título premia algo que pasó una vez (ganar un draft concreto), así
	// que un empate entre todos los candidatos se comparte en vez de dejarlo desierto.
	eventoUnico bool
	// pareja: título de pareja (Rivalidad del año), se resuelve aparte.
	pareja bool
}

// defInsignia describe una insignia del catálogo.
type defInsignia struct {
	clave, icono, nombre, descripcion string
	// obtener devuelve cuántas veces la consiguió el jugador y en qué drafts (nil en las
	// que se consiguen por toda la temporada).
	obtener func(p *perfil) (int, []SesionRef)
}

// Helpers de formato
func cantidad(n float64, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%g %s", n, plural)
}

func contar(singular, plural string) func(*perfil, float64) (string, []string) {
	return func(_ *perfil, v float64) (string, []string) { return cantidad(v, singular, plural), nil }
}

func pct(v float64) string { return fmt.Sprintf("%.1f%%", v) }

func entero(n int) (float64, bool) { return float64(n), true }

// porSesiones devuelve las veces y los drafts de una insignia que se gana por draft.
func porSesiones(refs []SesionRef) (int, []SesionRef) { return len(refs), refs }

func siNo(b bool) (int, []SesionRef) {
	if b {
		return 1, nil
	}
	return 0, nil
}

// tituloColor crea el título "Maestro del <color>" para un color de maná.
func tituloColor(c string) defTitulo {
	nombre := models.NombreColor(c)
	return defTitulo{
		clave: "maestro-" + c, color: c, nombre: "Maestro del " + nombre, categoria: CatColores,
		descripcion: "Más drafts jugando " + nombre,
		medir:       func(p *perfil) (float64, bool) { return entero(p.vecesColor[c]) },
		formato:     contar("draft", "drafts"),
	}
}

// catalogoTitulos está en orden de importancia: es el orden en que se muestran y el que
// decide el título principal de cada jugador.
var catalogoTitulos = []defTitulo{
	// ---------- Rendimiento ----------
	{
		clave: "rey-mesa", icono: "🏆", nombre: "Rey de la mesa", categoria: CatRendimiento,
		descripcion: "Más partidas ganadas",
		medir:       func(p *perfil) (float64, bool) { return entero(p.v) },
		desempate:   func(p *perfil) float64 { return p.wr },
		formato:     contar("victoria", "victorias"),
	},
	{
		clave: "francotirador", icono: "🎯", nombre: "Francotirador", categoria: CatRendimiento,
		descripcion: "Mejor win rate (mín. 50 % de los drafts)",
		medir:       func(p *perfil) (float64, bool) { return p.wr, p.optaRatio && p.v+p.d > 0 },
		desempate:   func(p *perfil) float64 { return float64(p.v + p.d) },
		formato:     func(_ *perfil, v float64) (string, []string) { return pct(v), nil },
	},
	{
		clave: "senor-draft", icono: "👑", nombre: "Señor del draft", categoria: CatRendimiento,
		descripcion: "Más drafts ganados (quien más victorias tuvo en la sesión)",
		medir:       func(p *perfil) (float64, bool) { return entero(len(p.ganados)) },
		formato:     contar("draft ganado", "drafts ganados"),
	},
	{
		clave: "planeswalker", icono: "🧙", nombre: "Planeswalker supremo", categoria: CatRendimiento,
		descripcion: "Elo más alto alcanzado en la temporada",
		medir:       func(p *perfil) (float64, bool) { return p.eloPico, p.conElo },
		umbral:      eloBase,
		desempate:   func(p *perfil) float64 { return p.eloFinal },
		formato:     func(_ *perfil, v float64) (string, []string) { return fmt.Sprintf("%g de Elo", v), nil },
	},
	{
		clave: "matagigantes", icono: "🗡️", nombre: "Matagigantes", categoria: CatRendimiento,
		descripcion: "Más victorias contra rivales con más Elo en ese momento",
		medir:       func(p *perfil) (float64, bool) { return entero(p.sorpresas) },
		formato:     contar("victoria", "victorias"),
	},
	{
		clave: "ave-fenix", icono: "📈", nombre: "Ave Fénix", categoria: CatRendimiento,
		descripcion: "Mayor remontada de Elo desde su punto más bajo",
		// Solo es una remontada si llegó a caer por debajo del Elo inicial
		medir: func(p *perfil) (float64, bool) { return p.eloFinal - p.eloMin, p.conElo && p.eloMin < eloBase },
		formato: func(p *perfil, v float64) (string, []string) {
			return fmt.Sprintf("+%g desde %g", v, p.eloMin), nil
		},
	},
	{
		clave: "el-muro", icono: "🧱", nombre: "El Muro", categoria: CatRendimiento,
		descripcion: "Menos derrotas de media por draft (mín. 50 % de los drafts)",
		medir:       func(p *perfil) (float64, bool) { return p.mediaDerrotas, p.optaRatio },
		menorGana:   true,
		desempate:   func(p *perfil) float64 { return float64(p.sesiones) },
		formato: func(_ *perfil, v float64) (string, []string) {
			return fmt.Sprintf("%.2f por draft", v), nil
		},
	},
	{
		clave: "eterno-segundo", icono: "🥈", nombre: "Eterno segundo", categoria: CatRendimiento, broma: true,
		descripcion: "Más veces 2º en un draft",
		medir:       func(p *perfil) (float64, bool) { return entero(p.segundos) },
		formato:     contar("vez 2º", "veces 2º"),
	},
	{
		clave: "mr-regular", icono: "⚖️", nombre: "Mr. Regular", categoria: CatRendimiento,
		descripcion: "Win rate más constante entre drafts (mín. 3 drafts)",
		medir: func(p *perfil) (float64, bool) {
			return p.desviacion, p.draftsConPartidas >= draftsRegularidad
		},
		menorGana: true,
		desempate: func(p *perfil) float64 { return float64(p.draftsConPartidas) },
		formato:   func(_ *perfil, v float64) (string, []string) { return fmt.Sprintf("±%.1f puntos", v), nil },
	},
	{
		clave: "montana-rusa", icono: "🎢", nombre: "Montaña rusa", categoria: CatRendimiento, broma: true,
		descripcion: "Win rate más irregular entre drafts (mín. 3 drafts)",
		medir: func(p *perfil) (float64, bool) {
			return p.desviacion, p.draftsConPartidas >= draftsRegularidad
		},
		formato: func(_ *perfil, v float64) (string, []string) { return fmt.Sprintf("±%.1f puntos", v), nil },
	},
	{
		clave: "saco-boxeo", icono: "💀", nombre: "Saco de boxeo", categoria: CatRendimiento, broma: true,
		descripcion: "Más derrotas",
		medir:       func(p *perfil) (float64, bool) { return entero(p.d) },
		formato:     contar("derrota", "derrotas"),
	},
	// Los cuatro siguientes tienden a ir a quien no está arriba: por eso van al final de
	// la categoría (así no le cambian el título principal a los primeros).
	{
		clave: "azote-lider", icono: "🥊", nombre: "Azote del líder", categoria: CatRendimiento,
		descripcion: "Más victorias contra el líder del ranking",
		// El líder (o los que comparten el primer puesto) no opta
		medir:   func(p *perfil) (float64, bool) { return float64(p.azotes), !p.esLider },
		formato: contar("victoria", "victorias"),
	},
	{
		clave: "hueso-duro", icono: "🛡️", nombre: "Hueso duro", categoria: CatRendimiento,
		descripcion: "Mejor win rate contra los 3 primeros del ranking, sin ser uno de ellos (mín. 3 partidas contra ellos)",
		medir:       func(p *perfil) (float64, bool) { return p.huesoWR, p.optaHueso },
		desempate:   func(p *perfil) float64 { return float64(p.huesoPartidas) },
		formato:     func(_ *perfil, v float64) (string, []string) { return pct(v), nil },
	},
	{
		clave: "camino-duro", icono: "🏔️", nombre: "Camino más duro", categoria: CatRendimiento,
		descripcion: "Mayor Elo medio de los rivales contra los que jugó (mín. 50 % de los drafts)",
		// Sin desempate: con el mismo Elo medio, desempatar por partidas premiaría al que más
		// juega, justo lo contrario de lo que busca el título
		medir:   func(p *perfil) (float64, bool) { return p.caminoDuro, p.optaRatio && p.partidasElo > 0 },
		formato: func(_ *perfil, v float64) (string, []string) { return fmt.Sprintf("%g de Elo medio", v), nil },
	},
	{
		clave: "revelacion", icono: "🌱", nombre: "Revelación", categoria: CatRendimiento,
		descripcion: "Mayor subida de win rate de la primera a la segunda mitad de sus drafts (mín. 4 drafts)",
		medir:       func(p *perfil) (float64, bool) { return p.revelacion, p.optaRevelacion },
		formato:     func(_ *perfil, v float64) (string, []string) { return fmt.Sprintf("+%.1f puntos", v), nil },
	},

	// ---------- Rachas (como la racha récord del perfil) ----------
	{
		clave: "en-llamas", icono: "🔥", nombre: "En llamas", categoria: CatRachas,
		descripcion: "Más drafts seguidos con más victorias que derrotas",
		medir:       func(p *perfil) (float64, bool) { return entero(p.rachaW) },
		formato:     contar("draft seguido", "drafts seguidos"),
	},
	{
		clave: "gafe", icono: "🧊", nombre: "Gafe", categoria: CatRachas, broma: true,
		descripcion: "Más drafts seguidos con más derrotas que victorias",
		medir:       func(p *perfil) (float64, bool) { return entero(p.rachaL) },
		formato:     contar("draft seguido", "drafts seguidos"),
	},

	// ---------- Colores ----------
	tituloColor("W"),
	tituloColor("U"),
	tituloColor("B"),
	tituloColor("R"),
	tituloColor("G"),
	{
		clave: "colorido", icono: "🎨", nombre: "El más colorido", categoria: CatColores,
		descripcion: "Más colores de media por draft (mín. 50 % de los drafts)",
		medir:       func(p *perfil) (float64, bool) { return p.mediaColores, p.optaRatio && p.draftsConColores > 0 },
		formato: func(_ *perfil, v float64) (string, []string) {
			return fmt.Sprintf("%.2f por draft", v), nil
		},
	},
	{
		clave: "purista", icono: "💎", nombre: "Purista", categoria: CatColores,
		descripcion: "Menos colores de media por draft (mín. 50 % de los drafts)",
		medir:       func(p *perfil) (float64, bool) { return p.mediaColores, p.optaRatio && p.draftsConColores > 0 },
		menorGana:   true,
		formato: func(_ *perfil, v float64) (string, []string) {
			return fmt.Sprintf("%.2f por draft", v), nil
		},
	},
	{
		clave: "camaleon", icono: "🦎", nombre: "Camaleón", categoria: CatColores,
		descripcion: "Más combinaciones de colores distintas",
		medir:       func(p *perfil) (float64, bool) { return entero(len(p.combos)) },
		formato:     contar("combinación", "combinaciones"),
	},
	{
		clave: "fiel", icono: "💍", nombre: "Fiel a su mazo", categoria: CatColores,
		descripcion: "Más veces repitiendo la misma combinación de colores",
		medir:       func(p *perfil) (float64, bool) { return entero(p.comboTopN) },
		umbral:      1, // repetir es jugarla al menos 2 veces
		formato: func(p *perfil, v float64) (string, []string) {
			return cantidad(v, "vez", "veces"), separarColores(p.comboTop)
		},
	},
	{
		clave: "alquimista", icono: "🧪", nombre: "Alquimista", categoria: CatColores,
		descripcion: "Mejor win rate con un mismo color (mín. 6 partidas con él)",
		medir:       func(p *perfil) (float64, bool) { return p.alqWR, p.alqColor != "" },
		desempate:   func(p *perfil) float64 { return float64(p.alqPartidas) },
		formato: func(p *perfil, v float64) (string, []string) {
			return pct(v) + " con " + models.NombreColor(p.alqColor), []string{p.alqColor}
		},
	},
	{
		clave: "original", icono: "🦄", nombre: "Original", categoria: CatColores,
		descripcion: "Más drafts con una combinación de colores que nadie más jugó en la temporada",
		medir:       func(p *perfil) (float64, bool) { return entero(p.originales) },
		formato:     contar("draft", "drafts"),
	},

	// ---------- Rivalidades ----------
	{
		clave: "bestia-negra", icono: "😈", nombre: "Bestia negra", categoria: CatRivalidades,
		descripcion: "Más victorias sobre un mismo rival",
		medir:       func(p *perfil) (float64, bool) { return entero(p.bestiaN) },
		formato: func(p *perfil, v float64) (string, []string) {
			return fmt.Sprintf("%g a %s", v, p.bestia.Nombre), nil
		},
	},
	{
		clave: "rivalidad", icono: "⚔️", nombre: "Rivalidad del año", categoria: CatRivalidades,
		descripcion: "La pareja con más partidas entre sí y más igualada (mín. 4 partidas)",
		pareja:      true,
	},
	{
		clave: "equilibrista", icono: "🤝", nombre: "Equilibrista", categoria: CatRivalidades,
		descripcion: "Más rivales con el cara a cara empatado (mín. 2 partidas con cada uno)",
		medir:       func(p *perfil) (float64, bool) { return entero(p.equilibrios) },
		formato:     contar("rival", "rivales"),
	},

	// ---------- Momentos ----------
	{
		clave: "primera-sangre", icono: "🩸", nombre: "Primera sangre", categoria: CatMomentos,
		descripcion: "Ganó el primer draft de la temporada",
		medir:       func(p *perfil) (float64, bool) { return entero(p.primeraSangre) },
		formato:     contar("victoria", "victorias"),
		eventoUnico: true,
	},
	{
		clave: "broche-oro", icono: "🌅", nombre: "Broche de oro", categoria: CatMomentos,
		descripcion: "Ganó el último draft de la temporada",
		medir:       func(p *perfil) (float64, bool) { return entero(p.brocheOro) },
		formato:     contar("victoria", "victorias"),
		eventoUnico: true,
	},
	{
		clave: "el-fijo", icono: "📅", nombre: "El fijo", categoria: CatMomentos,
		descripcion: "Más drafts jugados",
		medir:       func(p *perfil) (float64, bool) { return entero(p.sesiones) },
		formato:     contar("draft", "drafts"),
	},
	{
		clave: "sale-de-fase", icono: "👻", nombre: "Sale de fase", categoria: CatMomentos,
		descripcion: "Menos drafts jugados (solo jugadores activos)",
		medir:       func(p *perfil) (float64, bool) { return entero(p.sesiones) },
		menorGana:   true,
		formato:     contar("draft", "drafts"),
	},
}

// partidasRivalidad es el mínimo de partidas entre dos jugadores para Rivalidad del año.
const partidasRivalidad = 4

// catalogoInsignias: la rareza no se fija aquí, sale de cuántos jugadores la consiguen
// (ver rarezaPorReparto). Este orden solo desempata entre insignias de la misma rareza.
var catalogoInsignias = []defInsignia{
	{
		clave: "perfeccionista", icono: "💯", nombre: "Perfeccionista",
		descripcion: "Un draft sin ninguna derrota (mín. 2 victorias)",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.perfectos) },
	},
	{
		clave: "hat-trick", icono: "🎩", nombre: "Hat-trick",
		descripcion: "Ganar 3 drafts seguidos (de los que jugó)",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.hatTricks) },
	},
	{
		clave: "dominio", icono: "✋", nombre: "Dominio",
		descripcion: "Un draft con 4 o 5 colores",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.dominios) },
	},
	{
		clave: "todos-caen", icono: "🗺️", nombre: "Todos caen",
		descripcion: "Ganar al menos una vez a cada rival contra el que jugó (mín. 3 rivales)",
		obtener:     func(p *perfil) (int, []SesionRef) { return siNo(p.todosCaen) },
	},
	{
		clave: "arcoiris", icono: "🌈", nombre: "Arcoíris",
		descripcion: "Jugar los 5 colores a lo largo de la temporada",
		obtener:     func(p *perfil) (int, []SesionRef) { return siNo(p.arcoiris) },
	},
	{
		clave: "puro-corazon", icono: "💧", nombre: "Puro de corazón",
		descripcion: "Ganar un draft jugando un solo color",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.puros) },
	},
	{
		clave: "venganza", icono: "🔁", nombre: "Venganza servida",
		descripcion: "Ganar a quien te ganó sin revancha en el último draft que jugasteis juntos",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.venganzas) },
	},
	{
		clave: "regicida", icono: "🪓", nombre: "Regicida",
		descripcion: "Ganar al líder del Elo de ese momento",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.regicidios) },
	},
	{
		clave: "asistencia", icono: "✅", nombre: "Asistencia perfecta",
		descripcion: "Jugar todos los drafts de la temporada",
		obtener:     func(p *perfil) (int, []SesionRef) { return siNo(p.asistencia) },
	},
	{
		clave: "ganador-draft", icono: "🏅", nombre: "Ganador de draft",
		descripcion: "Ganar un draft (ser quien más victorias tuvo)",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.ganados) },
	},
	{
		clave: "rosquilla", icono: "🍩", nombre: "Rosquilla",
		descripcion: "Un draft sin ninguna victoria (mín. 2 partidas)",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.rosquillas) },
	},
	{
		clave: "aguafiestas", icono: "🎉", nombre: "Aguafiestas",
		descripcion: "Ganar al ganador de un draft, sin ser tú el ganador",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.aguafiestas) },
	},
	{
		clave: "david-goliat", icono: "🪨", nombre: "David contra Goliat",
		descripcion: "Siendo el de menos Elo de la mesa, ganar al de más Elo",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.davids) },
	},
	{
		clave: "tras-tormenta", icono: "🌤️", nombre: "Tras la tormenta",
		descripcion: "Un draft con más victorias que derrotas justo después de uno con más derrotas que victorias",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.tormentas) },
	},
	{
		clave: "por-fin", icono: "🎊", nombre: "Por fin",
		descripcion: "Ganar por primera vez a un rival que ya te había ganado 2 o más veces en la temporada",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.porFin) },
	},
	{
		clave: "retorno", icono: "🪃", nombre: "El retorno",
		descripcion: "Volver tras perderse 2 o más drafts seguidos y ganar al menos una partida",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.retornos) },
	},
	{
		clave: "primera-victoria", icono: "🌟", nombre: "Primera victoria",
		descripcion: "Ganar la primera partida de la temporada",
		obtener:     func(p *perfil) (int, []SesionRef) { return porSesiones(p.primeraVictoria) },
	},
}

// separarColores convierte una combinación ("UB") en sus colores (["U", "B"]).
func separarColores(combo string) []string {
	var cs []string
	for _, c := range combo {
		cs = append(cs, string(c))
	}
	return cs
}
