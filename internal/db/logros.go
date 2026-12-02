// logros.go — Carga todo lo que pasó en una temporada en la estructura que necesita el
// cálculo de logros (paquete internal/logros), con un número fijo de consultas.
package db

import (
	"database/sql"
	"sort"
	"strings"
	"time"

	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
)

// Filas crudas de las cuatro consultas de ObtenerDatosLogros.
type (
	filaSesionLogros struct {
		ID          int
		Fecha       time.Time
		Descripcion string
	}
	filaResultadoLogros struct {
		ID       int // id del resultado
		SesionID int
		Jugador  models.Jugador
		Notas    string
	}
	filaVictoriaLogros struct {
		ResultadoID int
		RivalID     int
	}
	filaColorLogros struct {
		ResultadoID int
		Color       string
	}
)

// ObtenerDatosLogros carga las sesiones de la temporada con el resultado de cada
// participante (victorias, colores y notas) y el Elo al inicio de cada sesión. Incluye a
// los jugadores inactivos: decidir quién opta a los logros es cosa del cálculo.
func ObtenerDatosLogros(db *sql.DB, temporadaID int) (logros.Temporada, error) {
	var (
		sesiones   []filaSesionLogros
		resultados []filaResultadoLogros
		victorias  []filaVictoriaLogros
		colores    []filaColorLogros
	)

	rows, err := db.Query(`
		SELECT id, fecha, descripcion
		FROM sesiones
		WHERE temporada_id = $1
		ORDER BY fecha, id`, temporadaID)
	if err != nil {
		return logros.Temporada{}, err
	}
	for rows.Next() {
		var f filaSesionLogros
		if err := rows.Scan(&f.ID, &f.Fecha, &f.Descripcion); err != nil {
			rows.Close()
			return logros.Temporada{}, err
		}
		sesiones = append(sesiones, f)
	}
	if err := cerrarFilas(rows); err != nil {
		return logros.Temporada{}, err
	}

	rows, err = db.Query(`
		SELECT r.id, r.sesion_id, r.notas, j.id, j.nombre, j.color, j.avatar, j.activo
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		JOIN jugadores j ON j.id = r.jugador_id
		WHERE s.temporada_id = $1
		ORDER BY r.sesion_id, j.id`, temporadaID)
	if err != nil {
		return logros.Temporada{}, err
	}
	for rows.Next() {
		var f filaResultadoLogros
		j := &f.Jugador
		if err := rows.Scan(&f.ID, &f.SesionID, &f.Notas, &j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo); err != nil {
			rows.Close()
			return logros.Temporada{}, err
		}
		resultados = append(resultados, f)
	}
	if err := cerrarFilas(rows); err != nil {
		return logros.Temporada{}, err
	}

	rows, err = db.Query(`
		SELECT v.resultado_id, v.rival_id
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		ORDER BY v.resultado_id, v.rival_id`, temporadaID)
	if err != nil {
		return logros.Temporada{}, err
	}
	for rows.Next() {
		var f filaVictoriaLogros
		if err := rows.Scan(&f.ResultadoID, &f.RivalID); err != nil {
			rows.Close()
			return logros.Temporada{}, err
		}
		victorias = append(victorias, f)
	}
	if err := cerrarFilas(rows); err != nil {
		return logros.Temporada{}, err
	}

	rows, err = db.Query(`
		SELECT cj.resultado_id, cj.color
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		ORDER BY cj.resultado_id, cj.color`, temporadaID)
	if err != nil {
		return logros.Temporada{}, err
	}
	for rows.Next() {
		var f filaColorLogros
		if err := rows.Scan(&f.ResultadoID, &f.Color); err != nil {
			rows.Close()
			return logros.Temporada{}, err
		}
		colores = append(colores, f)
	}
	if err := cerrarFilas(rows); err != nil {
		return logros.Temporada{}, err
	}

	return armarDatosLogros(sesiones, resultados, victorias, colores), nil
}

// cerrarFilas cierra el cursor y devuelve el error de la iteración, si lo hubo.
func cerrarFilas(rows *sql.Rows) error {
	err := rows.Err()
	rows.Close()
	return err
}

// armarDatosLogros agrupa las filas sueltas en la estructura del cálculo de logros y le
// añade el Elo. Es pura (sin BD) para poder probarla. No depende del orden en que lleguen
// las filas: ordena sesiones por fecha e ID, participaciones por jugador, victorias por
// rival y colores en orden WUBRG. Las filas que apuntan a un resultado o una sesión que no
// está en la temporada se ignoran.
func armarDatosLogros(sesiones []filaSesionLogros, resultados []filaResultadoLogros, victorias []filaVictoriaLogros, colores []filaColorLogros) logros.Temporada {
	sesiones = append([]filaSesionLogros(nil), sesiones...)
	sort.SliceStable(sesiones, func(i, k int) bool {
		if !sesiones[i].Fecha.Equal(sesiones[k].Fecha) {
			return sesiones[i].Fecha.Before(sesiones[k].Fecha)
		}
		return sesiones[i].ID < sesiones[k].ID
	})
	posSesion := make(map[int]int, len(sesiones))
	for i, s := range sesiones {
		posSesion[s.ID] = i
	}

	// Participación de cada resultado, y de qué sesión es
	part := map[int]*logros.Participacion{}
	sesionDe := map[int]int{}
	jugadores := map[int]models.Jugador{}
	for _, r := range resultados {
		if _, ok := posSesion[r.SesionID]; !ok {
			continue
		}
		part[r.ID] = &logros.Participacion{JugadorID: r.Jugador.ID, Notas: r.Notas}
		sesionDe[r.ID] = r.SesionID
		jugadores[r.Jugador.ID] = r.Jugador
	}
	for _, v := range victorias {
		if p, ok := part[v.ResultadoID]; ok {
			p.Victorias = append(p.Victorias, v.RivalID)
		}
	}
	for _, c := range colores {
		if p, ok := part[c.ResultadoID]; ok {
			p.Colores = append(p.Colores, c.Color)
		}
	}

	t := logros.Temporada{Sesiones: make([]logros.Sesion, len(sesiones))}
	for i, s := range sesiones {
		t.Sesiones[i] = logros.Sesion{ID: s.ID, Fecha: s.Fecha, Descripcion: s.Descripcion}
	}
	// Recorrer los resultados en orden de ID: el orden de un map cambia en cada ejecución
	rids := make([]int, 0, len(part))
	for rid := range part {
		rids = append(rids, rid)
	}
	sort.Ints(rids)
	for _, rid := range rids {
		p := part[rid]
		sort.Ints(p.Victorias)
		sort.SliceStable(p.Colores, func(i, k int) bool {
			return strings.Index("WUBRG", p.Colores[i]) < strings.Index("WUBRG", p.Colores[k])
		})
		s := &t.Sesiones[posSesion[sesionDe[rid]]]
		s.Participaciones = append(s.Participaciones, *p)
	}

	// Elo sesión a sesión. Las partidas de cada sesión van ordenadas por ganador y rival,
	// como en ObtenerElo, para que las sumas den exactamente lo mismo que el ranking.
	partidas := make([][]partidaElo, len(t.Sesiones))
	for i := range t.Sesiones {
		s := &t.Sesiones[i]
		sort.SliceStable(s.Participaciones, func(a, b int) bool {
			return s.Participaciones[a].JugadorID < s.Participaciones[b].JugadorID
		})
		for _, p := range s.Participaciones {
			for _, rival := range p.Victorias {
				partidas[i] = append(partidas[i], partidaElo{SesionID: s.ID, Ganador: p.JugadorID, Perdedor: rival})
			}
		}
	}

	ids := make([]int, 0, len(jugadores))
	for id := range jugadores {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	t.Jugadores = make([]models.Jugador, len(ids))
	for i, id := range ids {
		t.Jugadores[i] = jugadores[id]
	}

	inicio, final := eloPorSesion(partidas, ids)
	for i := range t.Sesiones {
		t.Sesiones[i].EloInicio = inicio[i]
	}
	t.EloFinal = final
	return t
}
