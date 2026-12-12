// elo.go — Rating Elo por temporada, calculado en Go a partir del histórico de victorias
package db

import (
	"database/sql"
	"math"
	"time"
)

const (
	// EloInicial es el rating con el que empieza todo jugador en cada temporada
	EloInicial = 1500.0
	// eloK es cuánto puede moverse el rating en una sola partida
	eloK = 32.0
)

// partidaElo es una partida individual: Ganador venció a Perdedor en la sesión SesionID
type partidaElo struct {
	SesionID, Ganador, Perdedor int
}

// ResultadoElo es el rating final de un jugador y lo que varió en su último draft
type ResultadoElo struct {
	Rating      float64
	DeltaUltimo float64 // variación en la última sesión en la que jugó alguna partida
}

// calcularElo aplica el Elo sesión a sesión. Las partidas deben venir agrupadas por
// sesión y en orden cronológico. Como no se sabe en qué orden se jugaron las partidas
// dentro de un draft, todas las de una sesión se calculan con los ratings del INICIO de
// esa sesión y los cambios se aplican juntos al final: así el resultado no depende del
// orden en que se guardaron las victorias.
func calcularElo(partidas []partidaElo) map[int]ResultadoElo {
	rating := map[int]float64{}
	ultimo := map[int]float64{}

	for i := 0; i < len(partidas); {
		fin := i
		for fin < len(partidas) && partidas[fin].SesionID == partidas[i].SesionID {
			fin++
		}
		for id, d := range aplicarSesionElo(rating, partidas[i:fin]) {
			ultimo[id] = d
		}
		i = fin
	}

	res := make(map[int]ResultadoElo, len(rating))
	for id, r := range rating {
		res[id] = ResultadoElo{Rating: r, DeltaUltimo: ultimo[id]}
	}
	return res
}

// aplicarSesionElo aplica sobre rating las partidas de UNA sesión: todas se calculan con
// los ratings del inicio de la sesión y los cambios se suman al final. Quien no está en
// rating empieza en EloInicial. Devuelve cuánto varió cada jugador que jugó.
func aplicarSesionElo(rating map[int]float64, partidas []partidaElo) map[int]float64 {
	ratingDe := func(id int) float64 {
		if r, ok := rating[id]; ok {
			return r
		}
		return EloInicial
	}
	delta := map[int]float64{}
	for _, p := range partidas {
		// Probabilidad esperada de que gane el ganador según los ratings
		esperado := 1 / (1 + math.Pow(10, (ratingDe(p.Perdedor)-ratingDe(p.Ganador))/400))
		cambio := eloK * (1 - esperado)
		delta[p.Ganador] += cambio
		delta[p.Perdedor] -= cambio
	}
	for id, d := range delta {
		rating[id] = ratingDe(id) + d
	}
	return delta
}

// eloPorSesion aplica el Elo sesión a sesión (partidasPorSesion en orden cronológico,
// una entrada por sesión aunque no tenga partidas) y devuelve el rating de cada jugador
// al INICIO de cada sesión y al final. Los jugadores de ids que aún no han jugado salen
// con EloInicial. El rating final es el mismo que da calcularElo.
func eloPorSesion(partidasPorSesion [][]partidaElo, ids []int) (inicio []map[int]float64, final map[int]float64) {
	rating := map[int]float64{}
	foto := func() map[int]float64 {
		m := make(map[int]float64, len(ids))
		for _, id := range ids {
			m[id] = EloInicial
		}
		for id, r := range rating {
			m[id] = r
		}
		return m
	}
	inicio = make([]map[int]float64, len(partidasPorSesion))
	for i, partidas := range partidasPorSesion {
		inicio[i] = foto()
		aplicarSesionElo(rating, partidas)
	}
	return inicio, foto()
}

// ObtenerElo calcula el Elo de todos los jugadores con partidas en la temporada.
// Quien no tiene partidas no aparece en el mapa (su rating es EloInicial).
func ObtenerElo(db *sql.DB, temporadaID int) (map[int]ResultadoElo, error) {
	partidas, err := partidasTemporada(db, temporadaID)
	if err != nil {
		return nil, err
	}
	return calcularElo(partidas), nil
}

// PuntoElo es el Elo de un jugador al terminar un draft en el que jugó.
type PuntoElo struct {
	SesionID int
	Fecha    time.Time
	Elo      float64
}

// sesionEloJugador es una sesión de la temporada y si el jugador la jugó.
type sesionEloJugador struct {
	ID    int
	Fecha time.Time
	Jugo  bool
}

// serieEloJugador recorre las sesiones en orden cronológico aplicando el Elo de todos
// (igual que calcularElo) y devuelve el rating del jugador al terminar cada sesión que
// jugó. Si no tuvo partidas en una sesión que jugó, repite el rating que tenía.
func serieEloJugador(jugadorID int, sesiones []sesionEloJugador, partidas []partidaElo) []PuntoElo {
	porSesion := map[int][]partidaElo{}
	for _, p := range partidas {
		porSesion[p.SesionID] = append(porSesion[p.SesionID], p)
	}
	rating := map[int]float64{}
	var serie []PuntoElo
	for _, s := range sesiones {
		aplicarSesionElo(rating, porSesion[s.ID])
		if !s.Jugo {
			continue
		}
		r, ok := rating[jugadorID]
		if !ok {
			r = EloInicial
		}
		serie = append(serie, PuntoElo{SesionID: s.ID, Fecha: s.Fecha, Elo: r})
	}
	return serie
}

// ObtenerEvolucionEloJugador devuelve el Elo del jugador tras cada draft que jugó en la
// temporada (vacío si no jugó ninguno).
func ObtenerEvolucionEloJugador(db *sql.DB, jugadorID, temporadaID int) ([]PuntoElo, error) {
	rows, err := db.Query(`
		SELECT s.id, s.fecha,
		       EXISTS (SELECT 1 FROM resultados r WHERE r.sesion_id = s.id AND r.jugador_id = $1)
		FROM sesiones s
		WHERE s.temporada_id = $2
		ORDER BY s.fecha ASC, s.id ASC`, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sesiones []sesionEloJugador
	for rows.Next() {
		var s sesionEloJugador
		if err := rows.Scan(&s.ID, &s.Fecha, &s.Jugo); err != nil {
			return nil, err
		}
		sesiones = append(sesiones, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	partidas, err := partidasTemporada(db, temporadaID)
	if err != nil {
		return nil, err
	}
	return serieEloJugador(jugadorID, sesiones, partidas), nil
}

// partidasTemporada carga todas las victorias de la temporada como partidas, agrupadas
// por sesión y en orden cronológico (con desempate determinista).
func partidasTemporada(db *sql.DB, temporadaID int) ([]partidaElo, error) {
	rows, err := db.Query(`
		SELECT s.id, r.jugador_id, v.rival_id
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		ORDER BY s.fecha ASC, s.id ASC, r.jugador_id ASC, v.rival_id ASC`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var partidas []partidaElo
	for rows.Next() {
		var p partidaElo
		if err := rows.Scan(&p.SesionID, &p.Ganador, &p.Perdedor); err != nil {
			return nil, err
		}
		partidas = append(partidas, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return partidas, nil
}
