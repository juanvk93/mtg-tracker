// Estadísticas avanzadas: combinaciones de colores, mejor sesión, rival más frecuente,
// racha histórica récord y distribución de colores del grupo.
package db

import (
	"database/sql"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"mtg-tracker/internal/models"
)

// claveWUBRG convierte una combinación ("B,U") en una clave que ordena según WUBRG
// (con menos colores primero), para desempatar de forma estable.
func claveWUBRG(combinacion string) string {
	pos := map[string]byte{"W": '1', "U": '2', "B": '3', "R": '4', "G": '5'}
	var b []byte
	for _, c := range strings.Split(combinacion, ",") {
		if p, ok := pos[c]; ok {
			b = append(b, p)
		}
	}
	sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
	return strconv.Itoa(len(b)) + string(b)
}

// ObtenerCombinacionTopJugador devuelve la combinación de colores más frecuente
// de un jugador en una temporada. Devuelve nil si no hay datos.
func ObtenerCombinacionTopJugador(db *sql.DB, jugadorID, temporadaID int) (*models.CombinacionColor, error) {
	// Colores de cada resultado del jugador en UNA sola consulta (antes N+1),
	// agrupados por resultado en memoria.
	rows, err := db.Query(`
		SELECT r.id, cj.color
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		LEFT JOIN colores_jugados cj ON cj.resultado_id = r.id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2
		ORDER BY r.id, cj.color`, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	coloresPorResultado := map[int][]string{}
	var orden []int
	for rows.Next() {
		var rid int
		var color sql.NullString
		if err := rows.Scan(&rid, &color); err != nil {
			return nil, err
		}
		if _, ok := coloresPorResultado[rid]; !ok {
			orden = append(orden, rid)
			coloresPorResultado[rid] = nil
		}
		if color.Valid {
			coloresPorResultado[rid] = append(coloresPorResultado[rid], color.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Contar la frecuencia de cada combinación (clave = "B,U" ordenado)
	combinaciones := make(map[string]int)
	for _, rid := range orden {
		cs := coloresPorResultado[rid]
		if len(cs) == 0 {
			continue
		}
		combinaciones[strings.Join(cs, ",")]++
	}

	if len(combinaciones) == 0 {
		return nil, nil
	}

	// Encontrar la combinación con más usos. En empate gana la primera en orden WUBRG
	// (el orden de recorrido de un map es aleatorio y cambiaría entre recargas).
	var topClave string
	var topCount int
	for k, n := range combinaciones {
		if n > topCount || (n == topCount && claveWUBRG(k) < claveWUBRG(topClave)) {
			topCount = n
			topClave = k
		}
	}

	// Si ninguna combinación se repite (todas ×1), la "favorita" sería arbitraria.
	// En ese caso mostramos el color más jugado, que es más informativo.
	if topCount <= 1 {
		orden := map[string]int{"W": 0, "U": 1, "B": 2, "R": 3, "G": 4}
		conteo := map[string]int{}
		for _, cs := range coloresPorResultado {
			for _, c := range cs {
				conteo[c]++
			}
		}
		if len(conteo) == 0 {
			return nil, nil
		}
		topColor, topN := "", 0
		for c, n := range conteo {
			if n > topN || (n == topN && orden[c] < orden[topColor]) {
				topColor, topN = c, n
			}
		}
		return &models.CombinacionColor{Colores: []string{topColor}, Veces: topN}, nil
	}

	return &models.CombinacionColor{
		Colores: strings.Split(topClave, ","),
		Veces:   topCount,
	}, nil
}

// ObtenerDesempenoJugador calcula, para un jugador en una temporada:
//   - ganados: nº de sesiones en las que fue quien más victorias logró (empates incl.)
//   - posMedia: puesto medio en las sesiones jugadas (1 = mejor)
//   - tendencia: "up"/"down"/"flat" según el win rate reciente vs el anterior
func ObtenerDesempenoJugador(db *sql.DB, jugadorID, temporadaID int) (ganados int, posMedia float64, tendencia string, err error) {
	tendencia = "flat"

	// Victorias de TODOS los participantes en las sesiones donde jugó este jugador.
	rows, err := db.Query(`
		SELECT r.sesion_id, r.jugador_id,
			(SELECT COUNT(*) FROM victorias v WHERE v.resultado_id = r.id) AS vict
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		  AND r.sesion_id IN (SELECT sesion_id FROM resultados WHERE jugador_id = $2)`,
		temporadaID, jugadorID)
	if err != nil {
		return 0, 0, "flat", err
	}
	victPorSesion := map[int]map[int]int{} // sesión -> jugador -> victorias
	for rows.Next() {
		var sid, jid, v int
		if err := rows.Scan(&sid, &jid, &v); err != nil {
			rows.Close()
			return 0, 0, "flat", err
		}
		if victPorSesion[sid] == nil {
			victPorSesion[sid] = map[int]int{}
		}
		victPorSesion[sid][jid] = v
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, 0, "flat", err
	}
	rows.Close()

	nSes, sumaPos := 0, 0
	for _, jugs := range victPorSesion {
		mine, ok := jugs[jugadorID]
		if !ok {
			continue
		}
		nSes++
		maxV, pos := 0, 1
		for _, v := range jugs {
			if v > maxV {
				maxV = v
			}
			if v > mine {
				pos++
			}
		}
		sumaPos += pos
		if mine == maxV && maxV > 0 {
			ganados++
		}
	}
	if nSes > 0 {
		posMedia = float64(sumaPos) / float64(nSes)
	}

	// Win rate por sesión en orden cronológico → tendencia.
	wrRows, err := db.Query(`
		SELECT
			(SELECT COUNT(*) FROM victorias v JOIN resultados r2 ON r2.id = v.resultado_id
				WHERE r2.jugador_id = $1 AND r2.sesion_id = s.id) AS vict,
			(SELECT COUNT(*) FROM victorias v JOIN resultados r2 ON r2.id = v.resultado_id
				WHERE v.rival_id = $1 AND r2.sesion_id = s.id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id AND r.jugador_id = $1
		WHERE s.temporada_id = $2
		ORDER BY s.fecha ASC, s.id ASC`, jugadorID, temporadaID)
	if err != nil {
		return ganados, posMedia, "flat", err
	}
	defer wrRows.Close()
	var wr []float64
	for wrRows.Next() {
		var v, d int
		if err := wrRows.Scan(&v, &d); err != nil {
			return ganados, posMedia, "flat", err
		}
		if v+d > 0 {
			wr = append(wr, float64(v)/float64(v+d)*100)
		}
	}
	if err := wrRows.Err(); err != nil {
		return ganados, posMedia, "flat", err
	}
	return ganados, posMedia, calcularTendencia(wr), nil
}

// calcularTendencia compara la media del win rate de la mitad reciente con la mitad
// antigua de las sesiones. Devuelve "up"/"down"/"flat" (umbral de 5 puntos).
func calcularTendencia(wr []float64) string {
	n := len(wr)
	if n < 2 {
		return "flat"
	}
	media := func(s []float64) float64 {
		if len(s) == 0 {
			return 0
		}
		t := 0.0
		for _, x := range s {
			t += x
		}
		return t / float64(len(s))
	}
	mitad := n / 2
	delta := media(wr[mitad:]) - media(wr[:mitad])
	switch {
	case delta > 5:
		return "up"
	case delta < -5:
		return "down"
	default:
		return "flat"
	}
}

// ObtenerMejorSesionJugador devuelve la sesión con más victorias de un jugador.
// Si hay empate, devuelve la más reciente. Devuelve nil si no hay datos.
func ObtenerMejorSesionJugador(db *sql.DB, jugadorID, temporadaID int) (*models.MejorSesion, error) {
	rows, err := db.Query(`
		SELECT s.id, s.fecha, s.descripcion,
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE r2.jugador_id = $1 AND r2.sesion_id = s.id) AS vict,
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE v.rival_id = $2 AND r2.sesion_id = s.id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id AND r.jugador_id = $3
		WHERE s.temporada_id = $4
		ORDER BY s.fecha DESC, s.id DESC`, jugadorID, jugadorID, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mejor *models.MejorSesion
	for rows.Next() {
		var ms models.MejorSesion
		if err := rows.Scan(&ms.SesionID, &ms.Fecha, &ms.Descripcion, &ms.Victorias, &ms.Derrotas); err != nil {
			return nil, err
		}
		// Quedarnos con la primera sesión donde tenga más victorias
		// (las filas vienen por fecha DESC, así que el primer match con el máximo es la más reciente)
		if mejor == nil || ms.Victorias > mejor.Victorias {
			copia := ms
			mejor = &copia
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Si todas las sesiones tienen 0 victorias, no hay "mejor"
	if mejor != nil && mejor.Victorias == 0 {
		return nil, nil
	}

	return mejor, nil
}

// ObtenerRachaRecordJugador devuelve la mejor racha histórica de un jugador en una temporada.
// Considera todas las sesiones (no solo las recientes) y busca la secuencia consecutiva más larga.
func ObtenerRachaRecordJugador(db *sql.DB, jugadorID, temporadaID int) (models.RachaRecord, error) {
	rows, err := db.Query(`
		SELECT s.fecha, 
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE r2.jugador_id = $1 AND r2.sesion_id = s.id) AS vict,
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE v.rival_id = $2 AND r2.sesion_id = s.id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id AND r.jugador_id = $3
		WHERE s.temporada_id = $4
		ORDER BY s.fecha ASC, s.id ASC`, jugadorID, jugadorID, jugadorID, temporadaID)
	if err != nil {
		return models.RachaRecord{}, err
	}
	defer rows.Close()

	var historial []sesionVD
	for rows.Next() {
		var fecha time.Time
		var s sesionVD
		if err := rows.Scan(&fecha, &s.Victorias, &s.Derrotas); err != nil {
			return models.RachaRecord{}, err
		}
		historial = append(historial, s)
	}
	if err := rows.Err(); err != nil {
		return models.RachaRecord{}, err
	}
	return calcularRachaRecord(historial), nil
}

// calcularRachaRecord busca la racha más larga (de victorias o de derrotas) en el
// historial en orden cronológico. Un draft empatado (V == D) corta cualquier racha,
// igual que en calcularRacha y calcularMejorRacha. En caso de igualdad se prioriza la
// racha de victorias (más motivador).
func calcularRachaRecord(historial []sesionVD) models.RachaRecord {
	mejorW, mejorL, actualW, actualL := 0, 0, 0, 0
	for _, s := range historial {
		switch {
		case s.Victorias > s.Derrotas:
			actualW++
			actualL = 0
		case s.Derrotas > s.Victorias:
			actualL++
			actualW = 0
		default:
			actualW, actualL = 0, 0
		}
		mejorW = max(mejorW, actualW)
		mejorL = max(mejorL, actualL)
	}
	if mejorW == 0 && mejorL == 0 {
		return models.RachaRecord{}
	}
	if mejorW >= mejorL {
		return models.RachaRecord{Longitud: mejorW, Tipo: "W"}
	}
	return models.RachaRecord{Longitud: mejorL, Tipo: "L"}
}

// ObtenerDistribucionColoresGrupo devuelve cuántas veces se ha jugado cada color
// en toda la temporada (sumando jugadores y sesiones).
func ObtenerDistribucionColoresGrupo(db *sql.DB, temporadaID int) ([]models.DistribucionColor, error) {
	codigos := []string{"W", "U", "B", "R", "G"}
	dist := make([]models.DistribucionColor, 0, 5)
	total := 0

	for _, c := range codigos {
		var veces int
		err := db.QueryRow(`
			SELECT COUNT(cj.id)
			FROM colores_jugados cj
			JOIN resultados r ON r.id = cj.resultado_id
			JOIN sesiones s ON s.id = r.sesion_id
			WHERE cj.color = $1 AND s.temporada_id = $2`, c, temporadaID).Scan(&veces)
		if err != nil {
			return nil, err
		}
		dist = append(dist, models.DistribucionColor{
			Color:  c,
			Nombre: models.NombreColor(c),
			Veces:  veces,
		})
		total += veces
	}

	// Calcular porcentajes
	if total > 0 {
		for i := range dist {
			dist[i].Porcentaje = float64(dist[i].Veces) / float64(total) * 100
		}
	}

	// Ordenar de más a menos jugado
	sort.Slice(dist, func(i, j int) bool {
		return dist[i].Veces > dist[j].Veces
	})

	return dist, nil
}

// ObtenerVerdugoYVictima analiza los rivales del jugador y devuelve:
//   - verdugo: rival contra el que peor win rate tiene (con mínimo 2 partidas)
//   - víctima: rival contra el que mejor win rate tiene (con mínimo 2 partidas)
//
// Devuelve (nil, nil) si no hay rivales con suficientes partidas.
func ObtenerVerdugoYVictima(db *sql.DB, jugadorID, temporadaID int) (*models.RivalConWinRate, *models.RivalConWinRate, error) {
	rivales, err := ObtenerRivalesJugador(db, jugadorID, temporadaID)
	if err != nil {
		return nil, nil, err
	}
	verdugo, victima := verdugoYVictimaDe(rivales)
	return verdugo, victima, nil
}

// minPartidasVerdugo es el mínimo de partidas contra un rival para ser verdugo o víctima
const minPartidasVerdugo = 2

// verdugoYVictimaDe elige verdugo y víctima entre los rivales con un mínimo de partidas.
func verdugoYVictimaDe(rivales []models.RivalConWinRate) (*models.RivalConWinRate, *models.RivalConWinRate) {
	var candidatos []models.RivalConWinRate
	for _, r := range rivales {
		if r.Partidas >= minPartidasVerdugo {
			candidatos = append(candidatos, r)
		}
	}
	return elegirVerdugoYVictima(candidatos)
}

// ObtenerRivalesJugador devuelve, para cada rival ACTIVO contra el que el jugador ha
// jugado en la temporada, sus victorias, derrotas y win rate. Orden: más partidas,
// luego mejor win rate y luego el nombre (determinista).
func ObtenerRivalesJugador(db *sql.DB, jugadorID, temporadaID int) ([]models.RivalConWinRate, error) {
	rivales := make(map[int]*models.RivalConWinRate)

	// Victorias del jugador sobre cada rival y derrotas (victorias de cada rival sobre él)
	contar := func(consulta string, sumar func(r *models.RivalConWinRate, n int)) error {
		rows, err := db.Query(consulta, jugadorID, temporadaID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid, n int
			if err := rows.Scan(&rid, &n); err != nil {
				return err
			}
			if rivales[rid] == nil {
				rivales[rid] = &models.RivalConWinRate{}
			}
			sumar(rivales[rid], n)
		}
		return rows.Err()
	}
	if err := contar(`
		SELECT v.rival_id, COUNT(*)
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2
		GROUP BY v.rival_id`, func(r *models.RivalConWinRate, n int) { r.Victorias = n }); err != nil {
		return nil, err
	}
	if err := contar(`
		SELECT r.jugador_id, COUNT(*)
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE v.rival_id = $1 AND s.temporada_id = $2
		GROUP BY r.jugador_id`, func(r *models.RivalConWinRate, n int) { r.Derrotas = n }); err != nil {
		return nil, err
	}

	if len(rivales) == 0 {
		return nil, nil
	}

	// Cargar todos los jugadores UNA vez para resolver nombres (antes era 1 consulta por rival)
	todos, err := ObtenerJugadores(db)
	if err != nil {
		return nil, err
	}
	mapaJugadores := make(map[int]models.Jugador, len(todos))
	for _, j := range todos {
		mapaJugadores[j.ID] = j
	}

	var lista []models.RivalConWinRate
	for rid, rf := range rivales {
		rf.Partidas = rf.Victorias + rf.Derrotas
		rival, ok := mapaJugadores[rid]
		if rf.Partidas == 0 || !ok || !rival.Activo {
			continue // los jugadores inactivos no salen como rivales (decisión del usuario)
		}
		rf.WinRate = float64(rf.Victorias) / float64(rf.Partidas) * 100
		rf.Rival = rival
		lista = append(lista, *rf)
	}
	ordenarRivales(lista)
	return lista, nil
}

// ordenarRivales: más partidas primero, luego mejor win rate y luego el nombre.
func ordenarRivales(l []models.RivalConWinRate) {
	sort.Slice(l, func(i, j int) bool {
		if l[i].Partidas != l[j].Partidas {
			return l[i].Partidas > l[j].Partidas
		}
		if l[i].WinRate != l[j].WinRate {
			return l[i].WinRate > l[j].WinRate
		}
		if l[i].Rival.Nombre != l[j].Rival.Nombre {
			return l[i].Rival.Nombre < l[j].Rival.Nombre
		}
		return l[i].Rival.ID < l[j].Rival.ID
	})
}

// elegirVerdugoYVictima elige el rival con peor win rate (verdugo, "le da palos") y el
// de mejor win rate (víctima). Empates de win rate: gana quien tiene más partidas y
// después el nombre, para que el resultado no cambie entre recargas. Si los dos son el
// mismo rival, se asigna según su win rate (y a ninguno si está exactamente al 50%).
func elegirVerdugoYVictima(candidatos []models.RivalConWinRate) (*models.RivalConWinRate, *models.RivalConWinRate) {
	var verdugo, victima *models.RivalConWinRate
	for i := range candidatos {
		c := &candidatos[i]
		desempata := func(otro *models.RivalConWinRate) bool {
			if c.Partidas != otro.Partidas {
				return c.Partidas > otro.Partidas
			}
			return c.Rival.Nombre < otro.Rival.Nombre
		}
		if verdugo == nil || c.WinRate < verdugo.WinRate || (c.WinRate == verdugo.WinRate && desempata(verdugo)) {
			verdugo = c
		}
		if victima == nil || c.WinRate > victima.WinRate || (c.WinRate == victima.WinRate && desempata(victima)) {
			victima = c
		}
	}
	if verdugo != nil && victima != nil && verdugo.Rival.ID == victima.Rival.ID {
		switch {
		case verdugo.WinRate < 50:
			victima = nil
		case verdugo.WinRate > 50:
			verdugo = nil
		default:
			verdugo, victima = nil, nil
		}
	}
	return verdugo, victima
}

// ObtenerDistribucionDraftsJugador cuenta cuántos drafts ha hecho el jugador
// con 1, 2, 3, 4 o 5 colores en una temporada.
func ObtenerDistribucionDraftsJugador(db *sql.DB, jugadorID, temporadaID int) (models.DistribucionDrafts, error) {
	var dist models.DistribucionDrafts

	// Nº de colores por resultado del jugador, en UNA sola consulta (antes N+1).
	rows, err := db.Query(`
		SELECT COUNT(cj.id) AS n
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		LEFT JOIN colores_jugados cj ON cj.resultado_id = r.id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2
		GROUP BY r.id`, jugadorID, temporadaID)
	if err != nil {
		return dist, err
	}
	defer rows.Close()

	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return dist, err
		}
		switch n {
		case 0:
			// Resultado sin colores marcados — no contar
		case 1:
			dist.Mono++
		case 2:
			dist.Bicolor++
		case 3:
			dist.Tricolor++
		case 4:
			dist.Cuatricolor++
		default:
			dist.Pentacolor++ // 5 colores (o más, por robustez)
		}
		if n > 0 {
			dist.Total++
		}
	}

	return dist, rows.Err()
}

// ObtenerWinRatesPorSesion devuelve los win rates del jugador en cada sesión jugada.
// Útil para calcular desviación típica (constancia).
func ObtenerWinRatesPorSesion(db *sql.DB, jugadorID, temporadaID int) ([]float64, error) {
	rows, err := db.Query(`
		SELECT 
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE r2.jugador_id = $1 AND r2.sesion_id = s.id) AS vict,
			(SELECT COUNT(*) FROM victorias v 
				JOIN resultados r2 ON r2.id = v.resultado_id 
				WHERE v.rival_id = $2 AND r2.sesion_id = s.id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id AND r.jugador_id = $3
		WHERE s.temporada_id = $4
		ORDER BY s.fecha ASC, s.id ASC`, jugadorID, jugadorID, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var winRates []float64
	for rows.Next() {
		var v, d int
		if err := rows.Scan(&v, &d); err != nil {
			return nil, err
		}
		total := v + d
		if total == 0 {
			continue
		}
		winRates = append(winRates, float64(v)/float64(total)*100)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return winRates, nil
}

// CalcularDesviacionWinRate devuelve la desviación típica de un slice de win rates.
// 0 = muy constante, valores altos (>30) = muy irregular.
func CalcularDesviacionWinRate(winRates []float64) float64 {
	if len(winRates) < 2 {
		return 0 // No tiene sentido con menos de 2 sesiones
	}

	// Media
	var suma float64
	for _, wr := range winRates {
		suma += wr
	}
	media := suma / float64(len(winRates))

	// Suma de cuadrados de diferencias
	var sumaCuadrados float64
	for _, wr := range winRates {
		diff := wr - media
		sumaCuadrados += diff * diff
	}

	// Desviación típica poblacional
	return math.Sqrt(sumaCuadrados / float64(len(winRates)))
}

// ContarSesionesJugadasPorJugador devuelve cuántas sesiones ha jugado un jugador en una temporada
func ContarSesionesJugadasPorJugador(db *sql.DB, jugadorID, temporadaID int) (int, error) {
	var n int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2`, jugadorID, temporadaID).Scan(&n)
	return n, err
}

// ObtenerH2HExtendido devuelve el head-to-head detallado de una temporada, con cada
// encuentro por sesión y los colores que jugaba cada uno. Usa un nº fijo de consultas.
func ObtenerH2HExtendido(db *sql.DB, j1ID, j2ID, temporadaID int) (*models.H2HExtendido, error) {
	base, err := ObtenerHeadToHead(db, j1ID, j2ID, temporadaID)
	if err != nil {
		return nil, err
	}
	resultado := &models.H2HExtendido{HeadToHead: base}

	// Sesiones de la temporada donde han coincidido (ambos tienen un resultado)
	type sesionPar struct {
		sesionID    int
		fecha       time.Time
		descripcion string
		r1ID, r2ID  int
	}
	var pares []sesionPar
	if err := func() error {
		rows, err := db.Query(`
			SELECT s.id, s.fecha, s.descripcion, r1.id, r2.id
			FROM sesiones s
			JOIN resultados r1 ON r1.sesion_id = s.id AND r1.jugador_id = $1
			JOIN resultados r2 ON r2.sesion_id = s.id AND r2.jugador_id = $2
			WHERE s.temporada_id = $3
			ORDER BY s.fecha DESC, s.id DESC`, j1ID, j2ID, temporadaID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sp sesionPar
			if err := rows.Scan(&sp.sesionID, &sp.fecha, &sp.descripcion, &sp.r1ID, &sp.r2ID); err != nil {
				return err
			}
			pares = append(pares, sp)
		}
		return rows.Err()
	}(); err != nil {
		return nil, err
	}
	if len(pares) == 0 {
		return resultado, nil
	}

	// Colores de los dos jugadores en la temporada, agrupados por resultado
	colores := make(map[int][]string)
	if err := func() error {
		rows, err := db.Query(`
			SELECT cj.resultado_id, cj.color
			FROM colores_jugados cj
			JOIN resultados r ON r.id = cj.resultado_id
			JOIN sesiones s ON s.id = r.sesion_id
			WHERE s.temporada_id = $1 AND r.jugador_id IN ($2, $3)
			ORDER BY cj.color`, temporadaID, j1ID, j2ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid int
			var c string
			if err := rows.Scan(&rid, &c); err != nil {
				return err
			}
			colores[rid] = append(colores[rid], c)
		}
		return rows.Err()
	}(); err != nil {
		return nil, err
	}

	// Victorias mutuas por sesión: (sesión, ganador) → nº de victorias sobre el otro
	ganadas := make(map[[2]int]int)
	if err := func() error {
		rows, err := db.Query(`
			SELECT r.sesion_id, r.jugador_id, COUNT(*)
			FROM victorias v
			JOIN resultados r ON r.id = v.resultado_id
			JOIN sesiones s ON s.id = r.sesion_id
			WHERE s.temporada_id = $1
			  AND ((r.jugador_id = $2 AND v.rival_id = $3) OR (r.jugador_id = $3 AND v.rival_id = $2))
			GROUP BY r.sesion_id, r.jugador_id`, temporadaID, j1ID, j2ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid, jid, n int
			if err := rows.Scan(&sid, &jid, &n); err != nil {
				return err
			}
			ganadas[[2]int{sid, jid}] = n
		}
		return rows.Err()
	}(); err != nil {
		return nil, err
	}

	for _, p := range pares {
		enc := models.EncuentroH2H{
			SesionID:     p.sesionID,
			Fecha:        p.fecha,
			Descripcion:  p.descripcion,
			ColoresJ1:    colores[p.r1ID],
			ColoresJ2:    colores[p.r2ID],
			GanadasPorJ1: ganadas[[2]int{p.sesionID, j1ID}],
			GanadasPorJ2: ganadas[[2]int{p.sesionID, j2ID}],
		}
		// Solo añadir si realmente jugaron entre sí en esa sesión
		if enc.GanadasPorJ1 > 0 || enc.GanadasPorJ2 > 0 {
			resultado.Encuentros = append(resultado.Encuentros, enc)
		}
	}

	return resultado, nil
}

// ObtenerMatrizH2H devuelve, para una temporada, las victorias de cada jugador sobre
// cada rival: wins[ganadorID][rivalID] = nº de veces que el ganador venció al rival.
// Una sola consulta agregada.
func ObtenerMatrizH2H(db *sql.DB, temporadaID int) (map[int]map[int]int, error) {
	rows, err := db.Query(`
		SELECT r.jugador_id AS ganador, v.rival_id, COUNT(*)
		FROM victorias v
		JOIN resultados r ON r.id = v.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE s.temporada_id = $1
		GROUP BY r.jugador_id, v.rival_id`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	wins := map[int]map[int]int{}
	for rows.Next() {
		var ganador, rival, n int
		if err := rows.Scan(&ganador, &rival, &n); err != nil {
			return nil, err
		}
		if wins[ganador] == nil {
			wins[ganador] = map[int]int{}
		}
		wins[ganador][rival] = n
	}
	return wins, rows.Err()
}

// ObtenerResumenTemporada genera el resumen ejecutivo de una temporada (sea activa o cerrada).
// Incluye campeón, subcampeón, tercero, totales y color dominante.
func ObtenerResumenTemporada(db *sql.DB, temporadaID int) (*models.ResumenTemporada, error) {
	temporada, err := ObtenerTemporada(db, temporadaID)
	if err != nil {
		return nil, err
	}

	resumen := &models.ResumenTemporada{Temporada: temporada}

	// Total sesiones
	resumen.TotalSesiones = ContarSesionesPorTemporada(db, temporadaID)

	// Ranking completo
	ranking, err := ObtenerRanking(db, temporadaID)
	if err != nil {
		return nil, err
	}
	resumen.Ranking = ranking
	resumen.TotalJugadores = len(ranking)

	// Top 3
	if len(ranking) > 0 {
		c := ranking[0]
		resumen.Campeon = &c
	}
	if len(ranking) > 1 {
		s := ranking[1]
		resumen.Subcampeon = &s
	}
	if len(ranking) > 2 {
		t := ranking[2]
		resumen.Tercero = &t
	}

	// Total partidas (suma de victorias del ranking — cada partida tiene exactamente un ganador)
	for _, fila := range ranking {
		resumen.TotalPartidas += fila.Victorias
	}

	// Color dominante de la temporada
	resumen.ColorDominante = ObtenerColorMasJugado(db, temporadaID)

	return resumen, nil
}

// ObtenerHistorialJugador devuelve, por sesión (más reciente primero), el resultado
// resumido de un jugador en una temporada: victorias, derrotas, colores y si fue quien
// más victorias logró esa sesión. Usa 2 consultas (no N+1).
func ObtenerHistorialJugador(db *sql.DB, jugadorID, temporadaID int) ([]models.DraftJugador, error) {
	rows, err := db.Query(`
		SELECT s.id, s.fecha, s.descripcion,
			(SELECT COUNT(*) FROM victorias v
				JOIN resultados r2 ON r2.id = v.resultado_id
				WHERE r2.jugador_id = $1 AND r2.sesion_id = s.id) AS vict,
			(SELECT COUNT(*) FROM victorias v
				JOIN resultados r2 ON r2.id = v.resultado_id
				WHERE v.rival_id = $1 AND r2.sesion_id = s.id) AS derr,
			(SELECT COALESCE(MAX(cnt), 0) FROM (
				SELECT COUNT(*) AS cnt FROM victorias v
				JOIN resultados r3 ON r3.id = v.resultado_id
				WHERE r3.sesion_id = s.id
				GROUP BY r3.jugador_id
			) m) AS maxvict,
			r.notas
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id AND r.jugador_id = $1
		WHERE s.temporada_id = $2
		ORDER BY s.fecha DESC, s.id DESC`, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}

	var drafts []models.DraftJugador
	idxPorSesion := map[int]int{}
	for rows.Next() {
		var d models.DraftJugador
		var maxVict int
		if err := rows.Scan(&d.SesionID, &d.Fecha, &d.Descripcion, &d.Victorias, &d.Derrotas, &maxVict, &d.Notas); err != nil {
			rows.Close()
			return nil, err
		}
		d.Top = d.Victorias > 0 && d.Victorias == maxVict
		idxPorSesion[d.SesionID] = len(drafts)
		drafts = append(drafts, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// Colores por sesión (una sola consulta)
	cRows, err := db.Query(`
		SELECT r.sesion_id, cj.color
		FROM colores_jugados cj
		JOIN resultados r ON r.id = cj.resultado_id
		JOIN sesiones s ON s.id = r.sesion_id
		WHERE r.jugador_id = $1 AND s.temporada_id = $2
		ORDER BY cj.color`, jugadorID, temporadaID)
	if err != nil {
		return nil, err
	}
	defer cRows.Close()
	for cRows.Next() {
		var sesionID int
		var color string
		if err := cRows.Scan(&sesionID, &color); err != nil {
			return nil, err
		}
		if i, ok := idxPorSesion[sesionID]; ok {
			drafts[i].Colores = append(drafts[i].Colores, color)
		}
	}
	return drafts, cRows.Err()
}

// EvolucionFila es una fila de la evolución por sesión (victorias y derrotas).
type EvolucionFila struct {
	JugadorID       int
	Nombre          string
	Color           string
	Avatar          string
	SesionID        int
	Fecha           time.Time
	VictoriasSesion int
	DerrotasSesion  int
}

// ObtenerEvolucionVictorias devuelve, en orden cronológico, las victorias y derrotas de
// cada jugador en cada sesión de la temporada (para las gráficas de evolución).
func ObtenerEvolucionVictorias(db *sql.DB, temporadaID int) ([]EvolucionFila, error) {
	rows, err := db.Query(`
		SELECT
			j.id, j.nombre, j.color, j.avatar,
			s.id, s.fecha,
			(SELECT COUNT(*) FROM victorias v WHERE v.resultado_id = r.id) AS vict,
			(SELECT COUNT(*) FROM victorias v2
				JOIN resultados r2 ON r2.id = v2.resultado_id
				WHERE r2.sesion_id = r.sesion_id AND v2.rival_id = r.jugador_id) AS derr
		FROM resultados r
		JOIN sesiones s ON s.id = r.sesion_id
		JOIN jugadores j ON j.id = r.jugador_id
		WHERE s.temporada_id = $1
		ORDER BY s.fecha ASC, s.id ASC, j.nombre ASC`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var filas []EvolucionFila
	for rows.Next() {
		var f EvolucionFila
		if err := rows.Scan(&f.JugadorID, &f.Nombre, &f.Color, &f.Avatar, &f.SesionID, &f.Fecha, &f.VictoriasSesion, &f.DerrotasSesion); err != nil {
			return nil, err
		}
		filas = append(filas, f)
	}
	return filas, rows.Err()
}

// ObtenerColoresTemporada devuelve, por color, las estadísticas de TODO el grupo en la
// temporada (veces jugado, victorias, derrotas y win rate normalizado). Para la "meta".
func ObtenerColoresTemporada(db *sql.DB, temporadaID int) ([]models.EstadisticaColor, error) {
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
		WHERE s.temporada_id = $1
		GROUP BY cj.color`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orden := map[string]int{"W": 0, "U": 1, "B": 2, "R": 3, "G": 4}
	var stats []models.EstadisticaColor
	for rows.Next() {
		var ec models.EstadisticaColor
		var derrotas int
		if err := rows.Scan(&ec.Color, &ec.Veces, &ec.Victorias, &derrotas); err != nil {
			return nil, err
		}
		ec.Nombre = models.NombreColor(ec.Color)
		ec.Partidas = ec.Victorias + derrotas
		if ec.Partidas > 0 {
			ec.WinRate = float64(ec.Victorias) / float64(ec.Partidas) * 100
		}
		stats = append(stats, ec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(stats, func(i, j int) bool { return orden[stats[i].Color] < orden[stats[j].Color] })
	return stats, nil
}

// ObtenerEstadisticasCompletasJugador agrupa todas las estadísticas avanzadas de un jugador
func ObtenerEstadisticasCompletasJugador(db *sql.DB, jugador models.Jugador, temporadaID int) (models.EstadisticasJugador, error) {
	stats := models.EstadisticasJugador{Jugador: jugador}

	if c, err := ObtenerEstadisticasColores(db, jugador.ID, temporadaID); sinError("colores", jugadorStatsID(jugador.ID), err) {
		stats.Colores = c
	}
	if c, err := ObtenerCombinacionTopJugador(db, jugador.ID, temporadaID); sinError("combinación favorita", jugadorStatsID(jugador.ID), err) {
		stats.CombinacionTop = c
	}
	if m, err := ObtenerMejorSesionJugador(db, jugador.ID, temporadaID); sinError("mejor sesión", jugadorStatsID(jugador.ID), err) {
		stats.MejorSesion = m
	}
	if rivales, err := ObtenerRivalesJugador(db, jugador.ID, temporadaID); sinError("rivales", jugadorStatsID(jugador.ID), err) {
		stats.Rivales = rivales
		stats.Verdugo, stats.Victima = verdugoYVictimaDe(rivales)
	}
	if r, err := ObtenerRachaRecordJugador(db, jugador.ID, temporadaID); sinError("racha récord", jugadorStatsID(jugador.ID), err) {
		stats.RachaRecord = r
	}
	if d, err := ObtenerDistribucionDraftsJugador(db, jugador.ID, temporadaID); sinError("tipos de draft", jugadorStatsID(jugador.ID), err) {
		stats.DistribucionDrafts = d
	}

	// Sesiones jugadas y promedio de victorias
	if n, err := ContarSesionesJugadasPorJugador(db, jugador.ID, temporadaID); sinError("sesiones jugadas", jugadorStatsID(jugador.ID), err) {
		stats.SesionesJugadas = n
		if n > 0 {
			// Total victorias en la temporada
			var totalVict int
			if err := db.QueryRow(`
				SELECT COUNT(*)
				FROM victorias v
				JOIN resultados r ON r.id = v.resultado_id
				JOIN sesiones s ON s.id = r.sesion_id
				WHERE r.jugador_id = $1 AND s.temporada_id = $2`,
				jugador.ID, temporadaID).Scan(&totalVict); sinError("promedio de victorias", jugadorStatsID(jugador.ID), err) {
				stats.PromedioVictorias = float64(totalVict) / float64(n)
			}
		}
	}

	// Desviación típica del win rate por sesión
	if wrs, err := ObtenerWinRatesPorSesion(db, jugador.ID, temporadaID); sinError("win rates por sesión", jugadorStatsID(jugador.ID), err) {
		stats.DesviacionWinRate = CalcularDesviacionWinRate(wrs)
	}

	// Drafts ganados, posición media y tendencia
	if g, pm, t, err := ObtenerDesempenoJugador(db, jugador.ID, temporadaID); sinError("desempeño", jugadorStatsID(jugador.ID), err) {
		stats.DraftsGanados = g
		stats.PosicionMedia = pm
		stats.Tendencia = t
	}

	return stats, nil
}

// jugadorStatsID solo da contexto legible al log de sinError
type jugadorStatsID int

// sinError devuelve true si no hay error y, si lo hay, lo registra en el log. Las
// estadísticas por jugador se calculan "lo que se pueda": si una parte falla se muestra
// el resto, pero el fallo no debe desaparecer sin rastro.
func sinError(parte string, jugador jugadorStatsID, err error) bool {
	if err != nil {
		log.Printf("estadísticas del jugador %d (%s): %v", jugador, parte, err)
		return false
	}
	return true
}

// FilaColeccion es lo que hizo un jugador en un draft que tiene colección apuntada.
type FilaColeccion struct {
	Coleccion string
	SesionID  int
	Fecha     time.Time
	Jugador   models.Jugador
	Victorias int
	Derrotas  int
}

// ObtenerResultadosPorColeccion devuelve, en una consulta, las victorias y derrotas de cada
// jugador en cada draft de la temporada con colección apuntada (las derrotas se derivan de
// las victorias de los demás en esa sesión, como en el resto de la web). La agrupación por
// colección la hace handlers.construirColecciones.
func ObtenerResultadosPorColeccion(db *sql.DB, temporadaID int) ([]FilaColeccion, error) {
	rows, err := db.Query(`
		SELECT s.coleccion, s.id, s.fecha, j.id, j.nombre, j.color, j.avatar, j.activo,
			(SELECT COUNT(*) FROM victorias v WHERE v.resultado_id = r.id) AS vict,
			(SELECT COUNT(*) FROM victorias v2
				JOIN resultados r3 ON r3.id = v2.resultado_id
				WHERE r3.sesion_id = r.sesion_id AND v2.rival_id = r.jugador_id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id
		JOIN jugadores j ON j.id = r.jugador_id
		WHERE s.temporada_id = $1 AND s.coleccion <> ''
		ORDER BY s.fecha, s.id, j.id`, temporadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var filas []FilaColeccion
	for rows.Next() {
		var f FilaColeccion
		j := &f.Jugador
		if err := rows.Scan(&f.Coleccion, &f.SesionID, &f.Fecha, &j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo,
			&f.Victorias, &f.Derrotas); err != nil {
			return nil, err
		}
		filas = append(filas, f)
	}
	return filas, rows.Err()
}

// FilaSesion es lo que hizo un jugador en un draft, de cualquier temporada.
type FilaSesion struct {
	TemporadaID int
	SesionID    int
	Fecha       time.Time
	Descripcion string
	Jugador     models.Jugador
	Victorias   int
	Derrotas    int
}

// ObtenerResultadosTodasLasSesiones devuelve, en una consulta, las victorias y derrotas de
// cada jugador en cada draft de todas las temporadas, en orden cronológico (fecha y luego
// id, por si dos drafts caen el mismo día). Las derrotas se derivan de las victorias de
// los demás en esa sesión. Lo usa el salón de la fama (handlers.construirSalon).
func ObtenerResultadosTodasLasSesiones(db *sql.DB) ([]FilaSesion, error) {
	rows, err := db.Query(`
		SELECT s.temporada_id, s.id, s.fecha, s.descripcion, j.id, j.nombre, j.color, j.avatar, j.activo,
			(SELECT COUNT(*) FROM victorias v WHERE v.resultado_id = r.id) AS vict,
			(SELECT COUNT(*) FROM victorias v2
				JOIN resultados r3 ON r3.id = v2.resultado_id
				WHERE r3.sesion_id = r.sesion_id AND v2.rival_id = r.jugador_id) AS derr
		FROM sesiones s
		JOIN resultados r ON r.sesion_id = s.id
		JOIN jugadores j ON j.id = r.jugador_id
		ORDER BY s.fecha, s.id, j.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var filas []FilaSesion
	for rows.Next() {
		var f FilaSesion
		j := &f.Jugador
		if err := rows.Scan(&f.TemporadaID, &f.SesionID, &f.Fecha, &f.Descripcion, &j.ID, &j.Nombre, &j.Color, &j.Avatar, &j.Activo,
			&f.Victorias, &f.Derrotas); err != nil {
			return nil, err
		}
		filas = append(filas, f)
	}
	return filas, rows.Err()
}
