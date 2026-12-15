// Consultas a la base de datos para el tracker de Magic — PostgreSQL
package db

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mtg-tracker/internal/models"
)

// ========== JUGADORES ==========

// ObtenerJugadores devuelve todos los jugadores ordenados por nombre
func ObtenerJugadores(db *sql.DB) ([]models.Jugador, error) {
	rows, err := db.Query(`SELECT id, nombre, color, avatar, activo FROM jugadores ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jugadores []models.Jugador
	for rows.Next() {
		var j models.Jugador
		if err := rows.Scan(&j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo); err != nil {
			return nil, err
		}
		jugadores = append(jugadores, j)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return jugadores, nil
}

// ObtenerJugadoresActivos devuelve solo los jugadores activos (para los formularios).
func ObtenerJugadoresActivos(db *sql.DB) ([]models.Jugador, error) {
	rows, err := db.Query(`SELECT id, nombre, color, avatar, activo FROM jugadores WHERE activo = true ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jugadores []models.Jugador
	for rows.Next() {
		var j models.Jugador
		if err := rows.Scan(&j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo); err != nil {
			return nil, err
		}
		jugadores = append(jugadores, j)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return jugadores, nil
}

// ObtenerJugador devuelve un jugador por ID
func ObtenerJugador(db *sql.DB, id int) (models.Jugador, error) {
	var j models.Jugador
	err := db.QueryRow(`SELECT id, nombre, color, avatar, activo FROM jugadores WHERE id = $1`, id).
		Scan(&j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo)
	return j, err
}

// EsDuplicado indica si el error es una violación de UNIQUE (SQLSTATE 23505), p. ej. un
// nombre de jugador o un año de temporada repetidos
func EsDuplicado(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// unaFila convierte un UPDATE que no afectó a ninguna fila en sql.ErrNoRows, para que el
// handler responda 404 en vez de fingir que la operación funcionó
func unaFila(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// CambiarEstadoJugador activa o desactiva un jugador
func CambiarEstadoJugador(db *sql.DB, id int, activo bool) error {
	return unaFila(db.Exec(`UPDATE jugadores SET activo=$1 WHERE id=$2`, activo, id))
}

// CrearJugador inserta un nuevo jugador
func CrearJugador(db *sql.DB, nombre, color, avatar string) error {
	_, err := db.Exec(`INSERT INTO jugadores (nombre, color, avatar) VALUES ($1, $2, $3)`,
		nombre, color, avatar)
	return err
}

// ActualizarJugador actualiza los datos de un jugador
func ActualizarJugador(db *sql.DB, id int, nombre, color, avatar string) error {
	return unaFila(db.Exec(`UPDATE jugadores SET nombre=$1, color=$2, avatar=$3 WHERE id=$4`,
		nombre, color, avatar, id))
}

// ========== TEMPORADAS ==========

// ObtenerTemporadas devuelve todas las temporadas ordenadas por año desc
func ObtenerTemporadas(db *sql.DB) ([]models.Temporada, error) {
	rows, err := db.Query(`SELECT id, anio, estado FROM temporadas ORDER BY anio DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var temporadas []models.Temporada
	for rows.Next() {
		var t models.Temporada
		if err := rows.Scan(&t.ID, &t.Anio, &t.Estado); err != nil {
			return nil, err
		}
		temporadas = append(temporadas, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return temporadas, nil
}

// ObtenerTemporadaActiva devuelve la temporada activa o error si no hay ninguna
func ObtenerTemporadaActiva(db *sql.DB) (models.Temporada, error) {
	var t models.Temporada
	err := db.QueryRow(`SELECT id, anio, estado FROM temporadas WHERE estado='activa' ORDER BY anio DESC LIMIT 1`).
		Scan(&t.ID, &t.Anio, &t.Estado)
	return t, err
}

// CrearTemporada crea una nueva temporada activa.
// Si ya hay otra temporada activa, la cierra automáticamente para garantizar
// que solo haya una activa a la vez.
func CrearTemporada(db *sql.DB, anio int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Cerrar cualquier temporada activa existente
	if _, err := tx.Exec(`UPDATE temporadas SET estado='cerrada' WHERE estado='activa'`); err != nil {
		return err
	}

	// Crear la nueva temporada como activa
	if _, err := tx.Exec(`INSERT INTO temporadas (anio, estado) VALUES ($1, 'activa')`, anio); err != nil {
		return err
	}

	return tx.Commit()
}

// CerrarTemporada cambia el estado de una temporada a 'cerrada'
func CerrarTemporada(db *sql.DB, id int) error {
	return unaFila(db.Exec(`UPDATE temporadas SET estado='cerrada' WHERE id=$1`, id))
}

// ReabrirTemporada cambia el estado de una temporada a 'activa'.
// Solo puede haber una temporada activa a la vez: si ya hay otra activa, esta función la cierra primero.
func ReabrirTemporada(db *sql.DB, id int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Reabrir la temporada solicitada. Si no existe (p. ej. se borró en otra pestaña) se
	// aborta antes de cerrar la activa, para no quedarnos sin ninguna temporada activa.
	if err := unaFila(tx.Exec(`UPDATE temporadas SET estado='activa' WHERE id=$1`, id)); err != nil {
		return err
	}

	// Cerrar cualquier otra temporada activa que no sea esta
	if _, err := tx.Exec(`UPDATE temporadas SET estado='cerrada' WHERE estado='activa' AND id <> $1`, id); err != nil {
		return err
	}

	return tx.Commit()
}

// BorrarTemporada elimina una temporada y todos sus datos asociados (sesiones, resultados, victorias y colores).
// Esta operación es irreversible.
func BorrarTemporada(db *sql.DB, id int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Obtener IDs de sesiones de esta temporada
	rows, err := tx.Query(`SELECT id FROM sesiones WHERE temporada_id=$1`, id)
	if err != nil {
		return err
	}
	var sesionIDs []int
	for rows.Next() {
		var sid int
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return err
		}
		sesionIDs = append(sesionIDs, sid)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	// Borrar resultados de cada sesión (las victorias y colores se borran en cascada por FK)
	for _, sid := range sesionIDs {
		if _, err := tx.Exec(`DELETE FROM resultados WHERE sesion_id=$1`, sid); err != nil {
			return err
		}
	}

	// Borrar las sesiones
	if _, err := tx.Exec(`DELETE FROM sesiones WHERE temporada_id=$1`, id); err != nil {
		return err
	}

	// Borrar la temporada
	if _, err := tx.Exec(`DELETE FROM temporadas WHERE id=$1`, id); err != nil {
		return err
	}

	return tx.Commit()
}

// ResetearTodo BORRA ABSOLUTAMENTE TODOS los datos: jugadores, temporadas, sesiones,
// resultados, victorias y colores. Las tablas quedan vacías y los IDs se reinician.
// Esta operación es irreversible y solo debe ejecutarse con confirmación de admin.
func ResetearTodo(db *sql.DB) error {
	// TRUNCATE con CASCADE borra todas las tablas dependientes y reinicia los SERIAL.
	// PostgreSQL admite múltiples tablas en un solo TRUNCATE.
	_, err := db.Exec(`TRUNCATE TABLE 
		colores_jugados, victorias, resultados, sesiones, temporadas, jugadores, proximo_draft, dudas 
		RESTART IDENTITY CASCADE`)
	return err
}

// ========== DUDAS DE LA MESA ==========

// MaxDudasPendientes es cuántas dudas sin resolver caben en la bandeja (decisión del
// usuario): con la bandeja llena, una duda nueva se descarta.
const MaxDudasPendientes = 10

// CrearDuda guarda una duda si caben (menos de MaxDudasPendientes sin resolver). La
// comprobación va en la misma sentencia que el INSERT. Devuelve false si la bandeja está llena.
func CrearDuda(db *sql.DB, texto, autor string) (bool, error) {
	res, err := db.Exec(`INSERT INTO dudas (texto, autor)
		SELECT $1, $2 WHERE (SELECT COUNT(*) FROM dudas WHERE NOT resuelta) < $3`, texto, autor, MaxDudasPendientes)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ObtenerDudas devuelve las dudas: primero las pendientes (de la más antigua a la más
// nueva) y luego las resueltas (de la más nueva a la más antigua).
func ObtenerDudas(db *sql.DB) ([]models.Duda, error) {
	rows, err := db.Query(`SELECT id, texto, autor, creada, resuelta FROM dudas
		ORDER BY resuelta, CASE WHEN resuelta THEN -EXTRACT(EPOCH FROM creada) ELSE EXTRACT(EPOCH FROM creada) END, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dudas []models.Duda
	for rows.Next() {
		var d models.Duda
		if err := rows.Scan(&d.ID, &d.Texto, &d.Autor, &d.Creada, &d.Resuelta); err != nil {
			return nil, err
		}
		dudas = append(dudas, d)
	}
	return dudas, rows.Err()
}

// ResolverDuda marca una duda como resuelta (deja sitio en la bandeja).
func ResolverDuda(db *sql.DB, id int) error {
	return unaFila(db.Exec(`UPDATE dudas SET resuelta = true WHERE id = $1`, id))
}

// BorrarDuda borra una duda.
func BorrarDuda(db *sql.DB, id int) error {
	return unaFila(db.Exec(`DELETE FROM dudas WHERE id = $1`, id))
}

// ========== PRÓXIMO DRAFT ==========

// ObtenerProximoDraft devuelve la fecha y hora del próximo draft, si hay una apuntada. Es la
// hora de la quedada tal cual (sin zona horaria): el time.Time llega en UTC con esos mismos
// números, y así hay que mostrarlo (nunca convertirlo a otra zona).
func ObtenerProximoDraft(db *sql.DB) (time.Time, bool, error) {
	var cuando time.Time
	err := db.QueryRow(`SELECT cuando FROM proximo_draft WHERE id = 1`).Scan(&cuando)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return cuando, true, nil
}

// GuardarProximoDraft apunta (o cambia) la fecha y hora del próximo draft. Se guarda como
// texto para que la base de datos no la convierta de zona horaria.
func GuardarProximoDraft(db *sql.DB, cuando time.Time) error {
	_, err := db.Exec(`INSERT INTO proximo_draft (id, cuando) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET cuando = EXCLUDED.cuando`, cuando.Format("2006-01-02 15:04:00"))
	return err
}

// BorrarProximoDraft quita la fecha del próximo draft.
func BorrarProximoDraft(db *sql.DB) error {
	_, err := db.Exec(`DELETE FROM proximo_draft WHERE id = 1`)
	return err
}

// ========== SESIONES ==========

// ObtenerSesiones devuelve todas las sesiones de una temporada ordenadas por fecha desc
func ObtenerSesiones(db *sql.DB, temporadaID int) ([]models.Sesion, error) {
	rows, err := db.Query(`
		SELECT id, temporada_id, fecha, descripcion, coleccion
		FROM sesiones
		WHERE temporada_id = $1
		ORDER BY fecha DESC, id DESC`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sesiones []models.Sesion
	for rows.Next() {
		var s models.Sesion
		// PostgreSQL DATE se escanea directamente como time.Time
		if err := rows.Scan(&s.ID, &s.TemporadaID, &s.Fecha, &s.Descripcion, &s.Coleccion); err != nil {
			return nil, err
		}
		sesiones = append(sesiones, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return sesiones, nil
}

// ObtenerTodasLasSesiones devuelve todas las sesiones ordenadas por fecha desc
func ObtenerTodasLasSesiones(db *sql.DB) ([]models.Sesion, error) {
	rows, err := db.Query(`
		SELECT id, temporada_id, fecha, descripcion, coleccion
		FROM sesiones
		ORDER BY fecha DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sesiones []models.Sesion
	for rows.Next() {
		var s models.Sesion
		if err := rows.Scan(&s.ID, &s.TemporadaID, &s.Fecha, &s.Descripcion, &s.Coleccion); err != nil {
			return nil, err
		}
		sesiones = append(sesiones, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return sesiones, nil
}

// ObtenerSesion devuelve una sesión por ID
func ObtenerSesion(db *sql.DB, id int) (models.Sesion, error) {
	var s models.Sesion
	err := db.QueryRow(`SELECT id, temporada_id, fecha, descripcion, coleccion, enfrentamiento_unico, rondas_sugeridas FROM sesiones WHERE id=$1`, id).
		Scan(&s.ID, &s.TemporadaID, &s.Fecha, &s.Descripcion, &s.Coleccion, &s.EnfrentamientoUnico, &s.RondasSugeridas)
	return s, err
}

// ActualizarDescripcionSesion cambia la fecha, la descripción, la colección, el modo de enfrentamiento
// y las rondas sugeridas de una sesión existente
func ActualizarDescripcionSesion(db *sql.DB, id int, fecha time.Time, descripcion, coleccion string, enfrentamientoUnico, rondasSugeridas bool) error {
	return unaFila(db.Exec(`UPDATE sesiones SET fecha=$1, descripcion=$2, coleccion=$3, enfrentamiento_unico=$4, rondas_sugeridas=$5 WHERE id=$6`,
		fecha.Format("2006-01-02"), descripcion, coleccion, enfrentamientoUnico, rondasSugeridas, id))
}

// BorrarSesion elimina una sesión y todos sus resultados (victorias y colores caen en
// cascada). Devuelve sql.ErrNoRows si la sesión no existe.
func BorrarSesion(db *sql.DB, id int) error {
	return unaFila(db.Exec(`DELETE FROM sesiones WHERE id=$1`, id))
}

// GanadorSesion contiene info del ganador (o ganadores en caso de empate) de una sesión
type GanadorSesion struct {
	Ganadores []models.Jugador // uno o más si hay empate
	Victorias int              // victorias del ganador(es)
	Empate    bool             // true si hay empate en primer lugar
}

// ObtenerGanadorSesion calcula quién ganó una sesión (más victorias).
// Si hay empate en victorias, devuelve todos los empatados.
// Devuelve nil si la sesión no tiene resultados.
func ObtenerGanadorSesion(database *sql.DB, sesionID int) *GanadorSesion {
	rows, err := database.Query(`
		SELECT r.jugador_id, j.nombre, j.color, j.avatar, COUNT(v.id) as vict
		FROM resultados r
		JOIN jugadores j ON j.id = r.jugador_id
		LEFT JOIN victorias v ON v.resultado_id = r.id
		WHERE r.sesion_id = $1
		GROUP BY r.jugador_id, j.nombre, j.color, j.avatar
		ORDER BY vict DESC`, sesionID)
	if err != nil {
		log.Printf("ganador de la sesión %d: %v", sesionID, err)
		return nil
	}
	defer rows.Close()

	type jugadorVict struct {
		jugador   models.Jugador
		victorias int
	}
	var lista []jugadorVict
	for rows.Next() {
		var jv jugadorVict
		if err := rows.Scan(&jv.jugador.ID, &jv.jugador.Nombre, &jv.jugador.Color, &jv.jugador.Avatar, &jv.victorias); err != nil {
			log.Printf("ganador de la sesión %d: %v", sesionID, err)
			return nil
		}
		lista = append(lista, jv)
	}
	if err := rows.Err(); err != nil {
		log.Printf("ganador de la sesión %d: %v", sesionID, err)
		return nil
	}

	if len(lista) == 0 {
		return nil
	}

	maxVict := lista[0].victorias
	if maxVict == 0 {
		return nil // nadie ganó ninguna partida
	}

	resultado := &GanadorSesion{Victorias: maxVict}
	for _, jv := range lista {
		if jv.victorias == maxVict {
			resultado.Ganadores = append(resultado.Ganadores, jv.jugador)
		}
	}
	resultado.Empate = len(resultado.Ganadores) > 1

	return resultado
}

// CrearSesion inserta una nueva sesión de draft, devuelve el ID generado
func CrearSesion(db *sql.DB, temporadaID int, fecha time.Time, descripcion, coleccion string, enfrentamientoUnico, rondasSugeridas bool) (int64, error) {
	var id int64
	err := db.QueryRow(
		`INSERT INTO sesiones (temporada_id, fecha, descripcion, coleccion, enfrentamiento_unico, rondas_sugeridas) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		temporadaID, fecha.Format("2006-01-02"), descripcion, coleccion, enfrentamientoUnico, rondasSugeridas,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Ping lanza una consulta mínima contra una tabla real. La usa el keep-alive para que
// Supabase registre actividad y no pause el proyecto por inactividad.
func Ping(db *sql.DB) error {
	var n int
	return db.QueryRow(`SELECT COUNT(*) FROM temporadas`).Scan(&n)
}

// ========== RESULTADOS ==========

// ResultadoJugador es lo que se guarda de un jugador en una sesión
type ResultadoJugador struct {
	JugadorID int
	Victorias []int // IDs de rivales vencidos
	Colores   []string
	Notas     string
}

// GuardarResultadosSesion guarda TODA la sesión en una única transacción: fecha, descripción,
// colección y el modo, el borrado de los jugadores que ya no participan y el resultado de cada
// participante. Si algo falla no se guarda nada, así nunca quedan sesiones a medias.
// Las victorias y colores deben venir ya validados (ver handlers.AdminGuardarResultados).
func GuardarResultadosSesion(db *sql.DB, sesionID int, fecha time.Time, descripcion, coleccion string, enfrentamientoUnico, rondasSugeridas bool, resultados []ResultadoJugador) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`UPDATE sesiones SET fecha=$1, descripcion=$2, coleccion=$3, enfrentamiento_unico=$4, rondas_sugeridas=$5 WHERE id=$6`,
		fecha.Format("2006-01-02"), descripcion, coleccion, enfrentamientoUnico, rondasSugeridas, sesionID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return sql.ErrNoRows
	}

	// Se rehace la sesión entera: las tablas hijas (victorias, colores) caen en cascada
	if _, err := tx.Exec(`DELETE FROM resultados WHERE sesion_id=$1`, sesionID); err != nil {
		return err
	}

	for _, r := range resultados {
		var resultadoID int64
		if err := tx.QueryRow(
			`INSERT INTO resultados (sesion_id, jugador_id, notas) VALUES ($1, $2, $3) RETURNING id`,
			sesionID, r.JugadorID, r.Notas,
		).Scan(&resultadoID); err != nil {
			return err
		}
		for _, rivalID := range r.Victorias {
			if _, err := tx.Exec(`INSERT INTO victorias (resultado_id, rival_id) VALUES ($1, $2)`, resultadoID, rivalID); err != nil {
				return err
			}
		}
		for _, color := range r.Colores {
			if _, err := tx.Exec(`INSERT INTO colores_jugados (resultado_id, color) VALUES ($1, $2)`, resultadoID, color); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// ObtenerDetalleSesion carga el detalle completo de una sesión con todos los
// resultados usando un número FIJO de consultas (no depende del nº de jugadores):
// sesión+temporada, participantes, todas las victorias y todos los colores. Las
// derrotas se derivan en memoria a partir de las victorias de la sesión.
func ObtenerDetalleSesion(db *sql.DB, sesionID int) (models.SesionDetalle, error) {
	var detalle models.SesionDetalle

	// 1) Sesión + temporada en una sola consulta
	err := db.QueryRow(`
		SELECT s.id, s.temporada_id, s.fecha, s.descripcion, s.coleccion, s.enfrentamiento_unico, s.rondas_sugeridas,
		       t.id, t.anio, t.estado
		FROM sesiones s
		JOIN temporadas t ON t.id = s.temporada_id
		WHERE s.id = $1`, sesionID).Scan(
		&detalle.Sesion.ID, &detalle.Sesion.TemporadaID, &detalle.Sesion.Fecha, &detalle.Sesion.Descripcion, &detalle.Sesion.Coleccion,
		&detalle.Sesion.EnfrentamientoUnico, &detalle.Sesion.RondasSugeridas,
		&detalle.Temporada.ID, &detalle.Temporada.Anio, &detalle.Temporada.Estado)
	if err != nil {
		return detalle, err
	}

	// 2) Participantes (resultados + datos del jugador)
	rows, err := db.Query(`
		SELECT j.id, j.nombre, j.color, j.avatar, r.notas
		FROM resultados r
		JOIN jugadores j ON j.id = r.jugador_id
		WHERE r.sesion_id = $1
		ORDER BY j.nombre`, sesionID)
	if err != nil {
		return detalle, err
	}
	resultados := []models.ResultadoDetalle{}
	idxPorJugador := map[int]int{}        // jugadorID -> índice en resultados
	jugadores := map[int]models.Jugador{} // jugadorID -> jugador (para resolver rivales)
	for rows.Next() {
		var rd models.ResultadoDetalle
		if err := rows.Scan(&rd.Jugador.ID, &rd.Jugador.Nombre, &rd.Jugador.Color, &rd.Jugador.Avatar, &rd.Notas); err != nil {
			rows.Close()
			return detalle, err
		}
		idxPorJugador[rd.Jugador.ID] = len(resultados)
		jugadores[rd.Jugador.ID] = rd.Jugador
		resultados = append(resultados, rd)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return detalle, err
	}
	rows.Close()

	// 3) Todas las victorias de la sesión: ganador -> rival. De aquí salen a la vez
	//    las victorias de cada jugador y (reflejadas) las derrotas del rival.
	vRows, err := db.Query(`
		SELECT r.jugador_id AS ganador_id, v.rival_id
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		WHERE r.sesion_id = $1`, sesionID)
	if err != nil {
		return detalle, err
	}
	for vRows.Next() {
		var ganadorID, rivalID int
		if err := vRows.Scan(&ganadorID, &rivalID); err != nil {
			vRows.Close()
			return detalle, err
		}
		if gi, ok := idxPorJugador[ganadorID]; ok {
			if rival, ok := jugadores[rivalID]; ok {
				resultados[gi].Victorias = append(resultados[gi].Victorias, rival)
			}
		}
		if ri, ok := idxPorJugador[rivalID]; ok {
			if ganador, ok := jugadores[ganadorID]; ok {
				resultados[ri].Derrotas = append(resultados[ri].Derrotas, ganador)
			}
		}
	}
	if err := vRows.Err(); err != nil {
		vRows.Close()
		return detalle, err
	}
	vRows.Close()

	// 4) Colores jugados por cada participante
	cRows, err := db.Query(`
		SELECT r.jugador_id, cj.color
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		WHERE r.sesion_id = $1`, sesionID)
	if err != nil {
		return detalle, err
	}
	for cRows.Next() {
		var jugadorID int
		var color string
		if err := cRows.Scan(&jugadorID, &color); err != nil {
			cRows.Close()
			return detalle, err
		}
		if i, ok := idxPorJugador[jugadorID]; ok {
			resultados[i].Colores = append(resultados[i].Colores, color)
		}
	}
	if err := cRows.Err(); err != nil {
		cRows.Close()
		return detalle, err
	}
	cRows.Close()

	for i := range resultados {
		resultados[i].TotalVictorias = len(resultados[i].Victorias)
		resultados[i].TotalDerrotas = len(resultados[i].Derrotas)
	}
	detalle.Resultados = resultados
	return detalle, nil
}

// ========== RANKING ==========

// ObtenerRanking calcula el ranking completo de una temporada en UNA sola consulta.
// Antes se hacían ~3 consultas por jugador (patrón N+1), lento contra el pooler de
// Supabase; ahora se trae todo de golpe (victorias/derrotas por sesión) y se agrega
// en memoria. El resultado es idéntico al cálculo anterior.
func ObtenerRanking(db *sql.DB, temporadaID int) ([]models.FilaRanking, error) {
	rows, err := db.Query(`
		SELECT
			j.id, j.nombre, j.color, j.avatar, j.activo,
			s.fecha,
			(SELECT COUNT(*) FROM victorias v
				WHERE v.resultado_id = r.id) AS vict,
			(SELECT COUNT(*) FROM victorias v2
				JOIN resultados r2 ON r2.id = v2.resultado_id
				WHERE r2.sesion_id = r.sesion_id AND v2.rival_id = r.jugador_id) AS derr
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		JOIN jugadores j ON j.id = r.jugador_id
		WHERE s.temporada_id = $1
		ORDER BY j.nombre, s.fecha DESC, s.id DESC`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Acumular por jugador preservando el orden de aparición. El historial de cada
	// jugador queda en orden de fecha descendente, justo lo que pide calcularRacha.
	type acumulado struct {
		fila      models.FilaRanking
		historial []sesionVD
	}
	orden := []int{}
	porJugador := map[int]*acumulado{}

	for rows.Next() {
		var (
			id                    int
			nombre, color, avatar string
			activo                bool
			fecha                 time.Time
			vict, derr            int
		)
		if err := rows.Scan(&id, &nombre, &color, &avatar, &activo, &fecha, &vict, &derr); err != nil {
			return nil, err
		}
		a, ok := porJugador[id]
		if !ok {
			a = &acumulado{fila: models.FilaRanking{
				Jugador: models.Jugador{ID: id, Nombre: nombre, Color: color, Avatar: avatar, Activo: activo},
			}}
			porJugador[id] = a
			orden = append(orden, id)
		}
		a.fila.Victorias += vict
		a.fila.Derrotas += derr
		a.historial = append(a.historial, sesionVD{Victorias: vict, Derrotas: derr})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ranking := make([]models.FilaRanking, 0, len(orden))
	for _, id := range orden {
		a := porJugador[id]
		a.fila.Partidas = a.fila.Victorias + a.fila.Derrotas
		if a.fila.Partidas > 0 {
			a.fila.WinRate = float64(a.fila.Victorias) / float64(a.fila.Partidas) * 100
		}
		a.fila.RachaActual, a.fila.RachaTipo = calcularRacha(a.historial)
		a.fila.MejorRacha = calcularMejorRacha(a.historial)
		ranking = append(ranking, a.fila)
	}

	// Ordenar por victorias desc, luego win rate desc (estable → desempates deterministas por nombre)
	sort.SliceStable(ranking, func(i, k int) bool {
		if ranking[i].Victorias != ranking[k].Victorias {
			return ranking[i].Victorias > ranking[k].Victorias
		}
		return ranking[i].WinRate > ranking[k].WinRate
	})

	// Rating Elo de la temporada. Si falla, el ranking se muestra igual (con 1500).
	elo, err := ObtenerElo(db, temporadaID)
	if err != nil {
		log.Printf("Elo de la temporada %d: %v", temporadaID, err)
	}
	for i := range ranking {
		ranking[i].Elo = int(math.Round(EloInicial))
		if e, ok := elo[ranking[i].Jugador.ID]; ok {
			ranking[i].Elo = int(math.Round(e.Rating))
			ranking[i].EloDelta = int(math.Round(e.DeltaUltimo))
		}
	}

	// Color de maná MÁS jugado por cada jugador (para la etiqueta de color en la tabla)
	if colRows, err := db.Query(`
		SELECT r.jugador_id, cj.color, COUNT(*) AS n
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		GROUP BY r.jugador_id, cj.color`, temporadaID); err == nil {
		ordenC := map[string]int{"W": 0, "U": 1, "B": 2, "R": 3, "G": 4}
		type mejor struct {
			color string
			n     int
		}
		topPorJug := map[int]mejor{}
		for colRows.Next() {
			var jid, n int
			var c string
			if err := colRows.Scan(&jid, &c, &n); err != nil {
				continue
			}
			// Nos quedamos con el más jugado; en empate, el primero en orden WUBRG
			cur, ok := topPorJug[jid]
			if !ok || n > cur.n || (n == cur.n && ordenC[c] < ordenC[cur.color]) {
				topPorJug[jid] = mejor{color: c, n: n}
			}
		}
		colRows.Close()
		for i := range ranking {
			ranking[i].ColorPrincipal = topPorJug[ranking[i].Jugador.ID].color
		}
	}

	return ranking, nil
}

// sesionVD resume las victorias y derrotas de un jugador en una sola sesión.
type sesionVD struct {
	Victorias int
	Derrotas  int
}

// calcularRacha calcula la racha actual a partir del historial de sesiones, que debe
// venir ordenado de la más reciente a la más antigua. Devuelve la longitud de la racha
// y su tipo ("W" victorias, "L" derrotas, "" si la última sesión fue empate).
func calcularRacha(historial []sesionVD) (int, string) {
	if len(historial) == 0 {
		return 0, ""
	}
	ultima := historial[0]

	switch {
	case ultima.Victorias > ultima.Derrotas:
		n := 1
		for i := 1; i < len(historial); i++ {
			if historial[i].Victorias > historial[i].Derrotas {
				n++
			} else {
				break
			}
		}
		return n, "W"
	case ultima.Derrotas > ultima.Victorias:
		n := 1
		for i := 1; i < len(historial); i++ {
			if historial[i].Derrotas > historial[i].Victorias {
				n++
			} else {
				break
			}
		}
		return n, "L"
	default:
		return 0, ""
	}
}

// calcularMejorRacha devuelve la racha de victorias más larga del historial (número
// máximo de sesiones consecutivas ganadas, en cualquier orden del historial).
func calcularMejorRacha(historial []sesionVD) int {
	mejor, actual := 0, 0
	for _, s := range historial {
		if s.Victorias > s.Derrotas {
			actual++
			if actual > mejor {
				mejor = actual
			}
		} else {
			actual = 0
		}
	}
	return mejor
}

// ========== ESTADÍSTICAS ==========

// ObtenerEstadisticasColores devuelve, por color, las estadísticas de un jugador en la
// temporada, en UNA sola consulta (antes ~10 por jugador). Veces = nº de drafts con ese
// color; Partidas = partidas individuales (V+D); Win rate = V/(V+D)×100.
func ObtenerEstadisticasColores(db *sql.DB, jugadorID, temporadaID int) ([]models.EstadisticaColor, error) {
	rows, err := db.Query(`
		SELECT
			cj.color,
			COUNT(DISTINCT r.id)      AS veces,
			COALESCE(SUM(pj.vict), 0) AS victorias,
			COALESCE(SUM(pj.derr), 0) AS derrotas
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		JOIN (
			SELECT r2.id,
				(SELECT COUNT(*) FROM victorias v
					WHERE v.resultado_id = r2.id) AS vict,
				(SELECT COUNT(*) FROM victorias v2
					JOIN resultados r3 ON r3.id = v2.resultado_id
					WHERE r3.sesion_id = r2.sesion_id AND v2.rival_id = r2.jugador_id) AS derr
			FROM resultados r2
		) pj ON pj.id = r.id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2
		GROUP BY cj.color`, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Ordenar en el orden canónico WUBRG
	orden := map[string]int{"W": 0, "U": 1, "B": 2, "R": 3, "G": 4}
	var stats []models.EstadisticaColor
	for rows.Next() {
		var ec models.EstadisticaColor
		var derrotas int
		if err := rows.Scan(&ec.Color, &ec.Veces, &ec.Victorias, &derrotas); err != nil {
			return nil, err
		}
		ec.Partidas = ec.Victorias + derrotas
		if ec.Partidas == 0 {
			continue // color usado pero sin partidas registradas (comportamiento previo)
		}
		ec.Nombre = models.NombreColor(ec.Color)
		ec.WinRate = float64(ec.Victorias) / float64(ec.Partidas) * 100
		stats = append(stats, ec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(stats, func(i, j int) bool { return orden[stats[i].Color] < orden[stats[j].Color] })
	return stats, nil
}

// ObtenerHeadToHead devuelve el balance entre dos jugadores en una temporada
func ObtenerHeadToHead(db *sql.DB, jugador1ID, jugador2ID, temporadaID int) (models.HeadToHead, error) {
	var h2h models.HeadToHead
	var err error

	h2h.Jugador1, err = ObtenerJugador(db, jugador1ID)
	if err != nil {
		return h2h, err
	}
	h2h.Jugador2, err = ObtenerJugador(db, jugador2ID)
	if err != nil {
		return h2h, err
	}

	// Victorias de cada uno sobre el otro en la temporada, en una sola consulta
	err = db.QueryRow(`
		SELECT
			COUNT(*) FILTER (WHERE r.jugador_id = $1 AND v.rival_id = $2),
			COUNT(*) FILTER (WHERE r.jugador_id = $2 AND v.rival_id = $1)
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $3`, jugador1ID, jugador2ID, temporadaID).Scan(&h2h.VictoriasJ1, &h2h.VictoriasJ2)
	if err != nil {
		return h2h, err
	}

	h2h.Total = h2h.VictoriasJ1 + h2h.VictoriasJ2
	return h2h, nil
}

// ObtenerColorMasWinRate devuelve el color con mejor win rate del grupo en la temporada activa.
// Para cada color: suma las victorias y derrotas de todos los jugadores que lo usaron.
// Win rate = victorias totales / (victorias + derrotas totales) × 100.
func ObtenerColorMasWinRate(db *sql.DB, temporadaID int) (string, float64) {
	// Por cada resultado con el color: sus victorias (V) y derrotas (victorias de otros
	// sobre ese jugador en la misma sesión). Se exige que el color lo hayan jugado al menos
	// 2 jugadores DISTINTOS y un mínimo de 4 partidas, para que el KPI sea representativo.
	rows, err := db.Query(`
		WITH por_resultado AS (
			SELECT cj.color, r.jugador_id,
				(SELECT COUNT(*) FROM victorias v WHERE v.resultado_id = r.id) AS vict,
				(SELECT COUNT(*) FROM victorias v2
					JOIN resultados r2 ON r2.id = v2.resultado_id
					WHERE r2.sesion_id = r.sesion_id AND v2.rival_id = r.jugador_id) AS derr
			FROM colores_jugados cj
			JOIN resultados r ON r.id = cj.resultado_id
			JOIN sesiones s ON s.id = r.sesion_id
			WHERE s.temporada_id = $1
		)
		SELECT color, SUM(vict), SUM(derr)
		FROM por_resultado
		GROUP BY color
		HAVING COUNT(DISTINCT jugador_id) >= 2 AND SUM(vict) + SUM(derr) >= 4
		ORDER BY POSITION(color IN 'WUBRG')`, temporadaID)
	if err != nil {
		log.Printf("color con más win rate de la temporada %d: %v", temporadaID, err)
		return "", -1
	}
	defer rows.Close()

	mejorColor, mejorWR := "", -1.0
	for rows.Next() {
		var color string
		var v, d int
		if err := rows.Scan(&color, &v, &d); err != nil {
			log.Printf("color con más win rate de la temporada %d: %v", temporadaID, err)
			return "", -1
		}
		if wr := float64(v) / float64(v+d) * 100; wr > mejorWR {
			mejorColor, mejorWR = color, wr
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("color con más win rate de la temporada %d: %v", temporadaID, err)
		return "", -1
	}
	return mejorColor, mejorWR
}

// ObtenerColorMasJugado devuelve el color más frecuente del grupo en la temporada
func ObtenerColorMasJugado(db *sql.DB, temporadaID int) string {
	// En empate gana el primero en orden WUBRG
	var color string
	err := db.QueryRow(`
		SELECT cj.color
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		GROUP BY cj.color
		ORDER BY COUNT(*) DESC, POSITION(cj.color IN 'WUBRG')
		LIMIT 1`, temporadaID).Scan(&color)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("color más jugado de la temporada %d: %v", temporadaID, err)
	}
	return color
}

// ContarSesionesPorTemporada devuelve el número de sesiones de una temporada
func ContarSesionesPorTemporada(db *sql.DB, temporadaID int) int {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sesiones WHERE temporada_id=$1`, temporadaID).Scan(&count); err != nil {
		log.Printf("contar sesiones de la temporada %d: %v", temporadaID, err)
	}
	return count
}

// FormatearColores convierte slice de colores a string separado por coma
func FormatearColores(colores []string) string {
	return strings.Join(colores, ",")
}

// ColorHex devuelve el color hex de un símbolo de Magic
func ColorHex(codigo string) string {
	colores := map[string]string{
		"W": "#f8f4e8",
		"U": "#3a8fc9",
		"B": "#2d2d2d",
		"R": "#e63946",
		"G": "#2a9d5c",
	}
	if c, ok := colores[codigo]; ok {
		return c
	}
	return "#888"
}

// ObtenerTemporada devuelve una temporada por ID
func ObtenerTemporada(db *sql.DB, id int) (models.Temporada, error) {
	var t models.Temporada
	err := db.QueryRow(`SELECT id, anio, estado FROM temporadas WHERE id=$1`, id).
		Scan(&t.ID, &t.Anio, &t.Estado)
	if err != nil {
		return t, fmt.Errorf("temporada %d: %w", id, err)
	}
	return t, nil
}
