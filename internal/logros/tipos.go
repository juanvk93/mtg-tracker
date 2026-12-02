// Paquete logros calcula los títulos e insignias de fin de temporada a partir de los
// resultados. Es puro: no toca la BD (la entrada la prepara db.ObtenerDatosLogros), así
// que todo se puede probar con temporadas inventadas.
package logros

import (
	"time"

	"mtg-tracker/internal/models"
)

// Temporada es la entrada del cálculo: todo lo que pasó en una temporada.
type Temporada struct {
	// Sesiones en orden cronológico (por fecha y, a igual fecha, por ID).
	Sesiones []Sesion
	// Jugadores que participaron en alguna sesión, activos o no, ordenados por ID.
	Jugadores []models.Jugador
	// EloFinal es el rating de cada jugador de Jugadores tras la última sesión (el mismo
	// que muestra el ranking).
	EloFinal map[int]float64
}

// Sesion es un draft con lo que hizo cada participante.
type Sesion struct {
	ID          int
	Fecha       time.Time
	Descripcion string
	// Participaciones ordenadas por ID de jugador.
	Participaciones []Participacion
	// EloInicio es el rating de cada jugador de Temporada.Jugadores al EMPEZAR esta
	// sesión (EloInicial si aún no había jugado). Todas las partidas de un draft se
	// calculan con estos ratings, igual que en el ranking.
	EloInicio map[int]float64
}

// Participacion es el resultado de un jugador en una sesión. Las derrotas NO se
// guardan: se derivan de las Victorias de los demás participantes de la misma sesión.
type Participacion struct {
	JugadorID int
	Victorias []int    // IDs de los rivales a los que ganó, ordenados de menor a mayor
	Colores   []string // colores jugados, en orden WUBRG
	Notas     string
}
