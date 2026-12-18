package logros

import (
	"math"
	"sort"
	"strings"

	"mtg-tracker/internal/models"
)

// eloBase es el rating con el que empieza todo jugador (el mismo que db.EloInicial).
const eloBase = 1500.0

// ordenWUBRG es el orden canónico de los colores de Magic.
const ordenWUBRG = "WUBRG"

// perfil reúne las cifras de un jugador en la temporada, ya calculadas, para que cada
// logro del catálogo solo tenga que leer la suya.
type perfil struct {
	jugador   models.Jugador
	sesiones  int // drafts jugados
	v, d      int // victorias y derrotas (las derrotas, derivadas de las victorias ajenas)
	wr        float64
	optaRatio bool // jugó el mínimo de drafts para los títulos de porcentaje o media

	ganados        []SesionRef // drafts en los que fue quien más victorias tuvo
	segundos       int         // drafts en los que quedó 2º
	rachaW, rachaL int         // rachas más largas con V > D y con D > V
	hatTricks      []SesionRef // draft en el que completó cada racha de 3 drafts ganados

	eloPico, eloMin, eloFinal float64 // redondeados al entero
	conElo                    bool    // hay datos de Elo del jugador
	sorpresas                 int     // victorias contra rivales con más Elo en ese momento
	regicidios                []SesionRef
	eloRivales                float64 // suma del Elo (al empezar el draft) de los rivales de cada partida
	partidasElo               int     // partidas que suma eloRivales
	caminoDuro                float64 // Elo medio de sus rivales, redondeado al entero

	// Win rate de la primera y la segunda mitad de sus drafts (Revelación)
	balances       [][2]int // victorias y derrotas de cada draft con partidas, en orden
	revelacion     float64  // puntos de win rate que sube de una mitad a la otra
	optaRevelacion bool

	// Cifras que comparan con el resto del grupo (se rellenan en compararConElGrupo)
	originales    int     // drafts con una combinación que nadie más jugó en la temporada
	azotes        int     // victorias contra el líder del ranking
	esLider       bool    // es (o comparte ser) el líder del ranking
	huesoWR       float64 // win rate contra el podio del ranking
	huesoPartidas int     // partidas contra el podio del ranking
	optaHueso     bool    // no es del podio y jugó el mínimo contra él

	mediaDerrotas     float64 // derrotas por draft
	desviacion        float64 // desviación del win rate entre drafts
	draftsConPartidas int

	vecesColor       map[string]int // drafts jugados con cada color
	colorV, colorD   map[string]int // victorias y derrotas en los drafts con cada color
	draftsConColores int
	mediaColores     float64
	combos           map[string]int // drafts con cada combinación ("UB")
	comboTop         string
	comboTopN        int
	alqColor         string // color con mejor win rate (mín. partidasAlquimista)
	alqWR            float64
	alqPartidas      int

	ganadasA    map[int]int // victorias sobre cada rival presente en la sesión
	perdidasCon map[int]int // derrotas contra cada rival
	bestia      models.Jugador
	bestiaN     int
	equilibrios int // rivales con el cara a cara empatado (mín. partidasEquilibrio)

	perfectos, rosquillas, dominios, puros, venganzas []SesionRef
	aguafiestas, davids, tormentas, porFin, retornos  []SesionRef
	primeraVictoria                                   []SesionRef // el draft de su primera victoria
	arcoiris, todosCaen, asistencia                   bool
	primeraSangre, brocheOro                          int // victorias si ganó el primer / último draft

	// Para la carta: notas por arquetipo (clave en minúsculas) y el mejor draft
	notas      map[string]*notaRepetida
	mejorDraft *draftDestacado

	// estado de las rachas mientras se recorren las sesiones
	actW, actL, actTop int
	totalColores       int
	wrs                []float64
	nDraft             int // drafts recorridos (orden de cada nota)
	ultimaSesion       int // índice del último draft que jugó (El retorno)
}

// notaRepetida cuenta cuántas veces escribió un jugador la misma nota (sin distinguir
// mayúsculas) y guarda cómo la escribió la última vez.
type notaRepetida struct {
	texto  string
	veces  int
	ultima int // nº de draft (en su orden) de la última vez
}

// draftDestacado es el mejor draft de un jugador: más victorias, luego menos derrotas
// y luego el más reciente.
type draftDestacado struct {
	ref  SesionRef
	v, d int
}

// Mínimos de algunos logros.
const (
	partidasAlquimista = 6 // partidas con un color para optar a Alquimista
	draftsRegularidad  = 3 // drafts con partidas para Mr. Regular y Montaña rusa
	rivalesTodosCaen   = 3 // rivales distintos para la insignia Todos caen
	draftsRevelacion   = 4 // drafts con partidas para Revelación (2 en cada mitad)
	partidasEquilibrio = 2 // partidas con un rival para contar en Equilibrista
	partidasHueso      = 3 // partidas contra el podio para optar a Hueso duro
	ausenciasRetorno   = 2 // drafts seguidos sin jugar para la insignia El retorno
)

// construirPerfiles recorre la temporada en orden cronológico y calcula las cifras de
// todos los participantes (activos o no). Devuelve también cuántos drafts tienen algún
// resultado: los creados sin resultados todavía no cuentan para nada.
func construirPerfiles(t Temporada) (map[int]*perfil, int) {
	jugadores := make(map[int]models.Jugador, len(t.Jugadores))
	for _, j := range t.Jugadores {
		jugadores[j.ID] = j
	}
	var sesiones []Sesion
	for _, s := range t.Sesiones {
		if len(s.Participaciones) > 0 {
			sesiones = append(sesiones, s)
		}
	}

	perfiles := map[int]*perfil{}
	obtener := func(id int) *perfil {
		p, ok := perfiles[id]
		if !ok {
			j, ok := jugadores[id]
			if !ok {
				j = models.Jugador{ID: id} // sin datos: nunca opta (Activo = false)
			}
			p = &perfil{
				jugador:    j,
				vecesColor: map[string]int{}, colorV: map[string]int{}, colorD: map[string]int{},
				combos: map[string]int{}, ganadasA: map[int]int{}, perdidasCon: map[int]int{},
				notas: map[string]*notaRepetida{},
			}
			perfiles[id] = p
		}
		return p
	}

	type par [2]int // {a, b}
	type cruce struct{ aGanoB, bGanoA bool }
	ultimoCruce := map[par]cruce{} // último draft que jugaron juntos a y b
	yaJugaron := map[int]bool{}    // quién ha jugado algún draft antes del actual

	for i, s := range sesiones {
		ref := SesionRef{ID: s.ID, Fecha: s.Fecha, Descripcion: s.Descripcion}
		presentes := map[int]bool{}
		for _, pa := range s.Participaciones {
			presentes[pa.JugadorID] = true
		}

		// Victorias y derrotas de la sesión. Una victoria sobre alguien que no estaba en
		// la sesión cuenta para el ganador (como en el ranking) pero no es derrota de nadie.
		vict, derr := map[int]int{}, map[int]int{}
		gano := map[par]bool{}
		maxV := 0
		for _, pa := range s.Participaciones {
			vict[pa.JugadorID] = len(pa.Victorias)
			maxV = max(maxV, len(pa.Victorias))
			for _, r := range pa.Victorias {
				if presentes[r] && r != pa.JugadorID {
					derr[r]++
					gano[par{pa.JugadorID, r}] = true
				}
			}
		}

		// Líder del Elo al empezar el draft, entre quienes ya habían jugado: solo si es
		// único (redondeando como se muestra).
		lider := 0
		if len(yaJugaron) > 0 {
			mejor, empatados := math.Inf(-1), 0
			for id := range yaJugaron {
				e := math.Round(s.EloInicio[id])
				switch {
				case e > mejor:
					mejor, lider, empatados = e, id, 1
				case e == mejor:
					empatados++
				}
			}
			if empatados != 1 {
				lider = 0
			}
		}

		// Por fin: la primera victoria sobre un rival que ya le había ganado 2 o más veces
		// en la temporada. Se mira antes de sumar las partidas de este draft.
		for _, pa := range s.Participaciones {
			p := obtener(pa.JugadorID)
			for _, r := range pa.Victorias {
				if presentes[r] && r != pa.JugadorID && p.ganadasA[r] == 0 && p.perdidasCon[r] >= 2 {
					p.porFin = append(p.porFin, ref)
					break
				}
			}
		}

		// Elo más bajo y más alto de la mesa al empezar el draft (David contra Goliat)
		eloMesaMin, eloMesaMax := math.Inf(1), math.Inf(-1)
		for id := range presentes {
			e := math.Round(s.EloInicio[id])
			eloMesaMin, eloMesaMax = min(eloMesaMin, e), max(eloMesaMax, e)
		}

		for _, pa := range s.Participaciones {
			id := pa.JugadorID
			p := obtener(id)
			v, d := vict[id], derr[id]
			if p.sesiones > 0 && i-p.ultimaSesion-1 >= ausenciasRetorno && v > 0 {
				p.retornos = append(p.retornos, ref)
			}
			p.ultimaSesion = i
			if v > 0 && len(p.primeraVictoria) == 0 {
				p.primeraVictoria = []SesionRef{ref}
			}
			p.sesiones++
			p.v += v
			p.d += d

			top := maxV > 0 && v == maxV
			pos := 1
			for _, otra := range s.Participaciones {
				if vict[otra.JugadorID] > v {
					pos++
				}
			}
			if pos == 2 {
				p.segundos++
			}
			if top {
				p.ganados = append(p.ganados, ref)
				p.actTop++
				if p.actTop == 3 {
					p.hatTricks = append(p.hatTricks, ref)
				}
			} else {
				p.actTop = 0
			}
			if i == 0 && top {
				p.primeraSangre = v
			}
			if i == len(sesiones)-1 && top {
				p.brocheOro = v
			}

			// Tras la tormenta: más victorias que derrotas justo después de un draft (de los
			// suyos) con más derrotas que victorias
			if v > d && p.actL > 0 {
				p.tormentas = append(p.tormentas, ref)
			}

			// Rachas como la racha récord del perfil: un draft empatado corta las dos
			switch {
			case v > d:
				p.actW++
				p.actL = 0
			case d > v:
				p.actL++
				p.actW = 0
			default:
				p.actW, p.actL = 0, 0
			}
			p.rachaW = max(p.rachaW, p.actW)
			p.rachaL = max(p.rachaL, p.actL)

			if v+d > 0 {
				p.wrs = append(p.wrs, float64(v)/float64(v+d)*100)
				p.balances = append(p.balances, [2]int{v, d})
			}
			p.nDraft++
			if nota := strings.TrimSpace(pa.Notas); nota != "" {
				clave := strings.ToLower(nota)
				n := p.notas[clave]
				if n == nil {
					n = &notaRepetida{}
					p.notas[clave] = n
				}
				n.texto, n.ultima = nota, p.nDraft
				n.veces++
			}
			if m := p.mejorDraft; v > 0 && (m == nil || v > m.v || (v == m.v && d <= m.d)) {
				p.mejorDraft = &draftDestacado{ref: ref, v: v, d: d}
			}
			if d == 0 && v >= 2 {
				p.perfectos = append(p.perfectos, ref)
			}
			if v == 0 && d >= 2 {
				p.rosquillas = append(p.rosquillas, ref)
			}

			colores := ordenarColores(pa.Colores)
			if len(colores) >= 4 {
				p.dominios = append(p.dominios, ref)
			}
			if top && len(colores) == 1 {
				p.puros = append(p.puros, ref)
			}
			if len(colores) > 0 {
				p.draftsConColores++
				p.totalColores += len(colores)
				p.combos[strings.Join(colores, "")]++
			}
			for _, c := range colores {
				p.vecesColor[c]++
				p.colorV[c] += v
				p.colorD[c] += d
			}

			miElo := math.Round(s.EloInicio[id])
			aguafiestas, david := false, false
			for _, r := range pa.Victorias {
				if !presentes[r] || r == id {
					continue
				}
				p.ganadasA[r]++
				rival := obtener(r)
				rival.perdidasCon[id]++
				eloR := math.Round(s.EloInicio[r])
				if eloR > miElo {
					p.sorpresas++
				}
				// Camino más duro: el Elo del rival cuenta para los dos de la partida
				p.eloRivales += eloR
				p.partidasElo++
				rival.eloRivales += miElo
				rival.partidasElo++
				if !top && vict[r] == maxV {
					aguafiestas = true
				}
				if miElo == eloMesaMin && eloR == eloMesaMax && eloMesaMin < eloMesaMax {
					david = true
				}
			}
			if aguafiestas {
				p.aguafiestas = append(p.aguafiestas, ref)
			}
			if david {
				p.davids = append(p.davids, ref)
			}
			if lider != 0 && lider != id && gano[par{id, lider}] {
				p.regicidios = append(p.regicidios, ref)
			}
		}

		// Venganza servida: a gana a b en este draft cuando, en el último que jugaron
		// juntos, b le ganó y a no le devolvió la victoria. Cuenta una vez por draft.
		for _, pa := range s.Participaciones {
			a := pa.JugadorID
			for _, pb := range s.Participaciones {
				b := pb.JugadorID
				if a == b {
					continue
				}
				if prev, ok := ultimoCruce[par{a, b}]; ok && prev.bGanoA && !prev.aGanoB && gano[par{a, b}] {
					pf := obtener(a)
					if n := len(pf.venganzas); n == 0 || pf.venganzas[n-1].ID != s.ID {
						pf.venganzas = append(pf.venganzas, ref)
					}
				}
			}
		}
		for _, pa := range s.Participaciones {
			for _, pb := range s.Participaciones {
				a, b := pa.JugadorID, pb.JugadorID
				if a != b {
					ultimoCruce[par{a, b}] = cruce{aGanoB: gano[par{a, b}], bGanoA: gano[par{b, a}]}
				}
			}
		}
		for id := range presentes {
			yaJugaron[id] = true
		}
	}

	minSes := (len(sesiones) + 1) / 2
	for id, p := range perfiles {
		p.finalizar(t, sesiones, jugadores, id, minSes)
	}
	return perfiles, len(sesiones)
}

// finalizar calcula las cifras que dependen de toda la temporada.
func (p *perfil) finalizar(t Temporada, sesiones []Sesion, jugadores map[int]models.Jugador, id, minSes int) {
	if partidas := p.v + p.d; partidas > 0 {
		p.wr = redondear(float64(p.v)/float64(partidas)*100, 1)
	}
	p.optaRatio = p.sesiones > 0 && p.sesiones >= minSes
	if p.sesiones > 0 {
		p.mediaDerrotas = redondear(float64(p.d)/float64(p.sesiones), 2)
	}
	p.draftsConPartidas = len(p.wrs)
	p.desviacion = redondear(desviacionTipica(p.wrs), 1)
	if p.draftsConColores > 0 {
		p.mediaColores = redondear(float64(p.totalColores)/float64(p.draftsConColores), 2)
	}
	if p.partidasElo > 0 {
		p.caminoDuro = math.Round(p.eloRivales / float64(p.partidasElo))
	}
	// Revelación: win rate de sus últimos drafts frente a los primeros (con un número
	// impar, el del medio no cuenta)
	if n := len(p.balances); n >= draftsRevelacion {
		p.revelacion = redondear(winRate(p.balances[n-n/2:])-winRate(p.balances[:n/2]), 1)
		p.optaRevelacion = true
	}
	p.arcoiris = len(p.vecesColor) == len(ordenWUBRG)
	p.asistencia = len(sesiones) >= 2 && p.sesiones == len(sesiones)

	// Combinación más repetida; en empate, la de menos colores y primera en WUBRG
	for _, k := range clavesOrdenadas(p.combos) {
		if n := p.combos[k]; n > p.comboTopN {
			p.comboTop, p.comboTopN = k, n
		}
	}

	// Color con mejor win rate (mín. partidasAlquimista partidas); en empate, el de más
	// partidas y luego el primero en WUBRG
	for _, c := range ordenWUBRG {
		col := string(c)
		partidas := p.colorV[col] + p.colorD[col]
		if partidas < partidasAlquimista {
			continue
		}
		wr := redondear(float64(p.colorV[col])/float64(partidas)*100, 1)
		if p.alqColor == "" || wr > p.alqWR || (wr == p.alqWR && partidas > p.alqPartidas) {
			p.alqColor, p.alqWR, p.alqPartidas = col, wr, partidas
		}
	}

	// Rivales: solo cuentan los activos (un inactivo nunca aparece como rival)
	var rivales []int
	vistos := map[int]bool{}
	for _, m := range []map[int]int{p.ganadasA, p.perdidasCon} {
		for r := range m {
			if !vistos[r] && r != id && jugadores[r].Activo {
				vistos[r] = true
				rivales = append(rivales, r)
			}
		}
	}
	sort.Ints(rivales)
	todosCaidos := len(rivales) >= rivalesTodosCaen
	for _, r := range rivales {
		n := p.ganadasA[r]
		if n == 0 {
			todosCaidos = false
		}
		if n == p.perdidasCon[r] && n*2 >= partidasEquilibrio {
			p.equilibrios++
		}
		// Bestia negra: más victorias; en empate, contra quien menos ha perdido
		if n > p.bestiaN || (n == p.bestiaN && n > 0 && p.perdidasCon[r] < p.perdidasCon[p.bestia.ID]) {
			p.bestia, p.bestiaN = jugadores[r], n
		}
	}
	p.todosCaen = todosCaidos

	// Elo: los valores que fue teniendo (al inicio de cada draft y al final)
	primero := true
	anotar := func(e float64, ok bool) {
		if !ok {
			return
		}
		e = math.Round(e)
		if primero {
			p.eloPico, p.eloMin, primero = e, e, false
			return
		}
		p.eloPico = max(p.eloPico, e)
		p.eloMin = min(p.eloMin, e)
	}
	for _, s := range sesiones {
		e, ok := s.EloInicio[id]
		anotar(e, ok)
	}
	final, ok := t.EloFinal[id]
	anotar(final, ok)
	p.conElo = !primero
	if ok {
		p.eloFinal = math.Round(final)
	}
}

// winRate es el porcentaje de victorias de unos drafts, redondeado a 1 decimal.
func winRate(balances [][2]int) float64 {
	v, d := 0, 0
	for _, b := range balances {
		v += b[0]
		d += b[1]
	}
	if v+d == 0 {
		return 0
	}
	return redondear(float64(v)/float64(v+d)*100, 1)
}

// compararConElGrupo calcula las cifras que dependen de los demás jugadores: el líder y
// el podio del ranking (entre los que optan a logros, ordenados como el ranking: por
// victorias y luego por win rate) y las combinaciones que nadie más jugó.
func compararConElGrupo(perfiles map[int]*perfil, elegibles []*perfil) {
	// Combinaciones de colores: cuántos jugadores (activos o no) jugó cada una
	jugadores := map[string]int{}
	for _, p := range perfiles {
		for k := range p.combos {
			jugadores[k]++
		}
	}
	for _, p := range perfiles {
		for k, n := range p.combos {
			if jugadores[k] == 1 {
				p.originales += n
			}
		}
	}

	// Puesto en el ranking: 1 + cuántos van por delante (los empatados lo comparten)
	puesto := map[int]int{}
	for _, p := range elegibles {
		pos := 1
		for _, q := range elegibles {
			if q.v > p.v || (q.v == p.v && q.wr > p.wr) {
				pos++
			}
		}
		puesto[p.jugador.ID] = pos
	}
	for _, p := range elegibles {
		p.esLider = puesto[p.jugador.ID] == 1
		v, d := 0, 0
		for _, q := range elegibles {
			if q == p {
				continue
			}
			id := q.jugador.ID
			if puesto[id] == 1 {
				p.azotes += p.ganadasA[id]
			}
			if puesto[id] <= 3 {
				v += p.ganadasA[id]
				d += p.perdidasCon[id]
			}
		}
		p.huesoPartidas = v + d
		p.optaHueso = puesto[p.jugador.ID] > 3 && p.huesoPartidas >= partidasHueso
		if p.huesoPartidas > 0 {
			p.huesoWR = redondear(float64(v)/float64(p.huesoPartidas)*100, 1)
		}
	}
}

// ordenarColores devuelve una copia de los colores en orden WUBRG.
func ordenarColores(colores []string) []string {
	c := append([]string(nil), colores...)
	sort.SliceStable(c, func(i, k int) bool {
		return strings.Index(ordenWUBRG, c[i]) < strings.Index(ordenWUBRG, c[k])
	})
	return c
}

// clavesOrdenadas devuelve las combinaciones de menos a más colores y, a igual número,
// en orden WUBRG (las claves ya vienen ordenadas por dentro, como "UB").
func clavesOrdenadas(combos map[string]int) []string {
	claves := make([]string, 0, len(combos))
	for k := range combos {
		claves = append(claves, k)
	}
	posicion := func(k string) string {
		var b strings.Builder
		for _, c := range k {
			b.WriteByte(byte('0' + strings.IndexRune(ordenWUBRG, c)))
		}
		return b.String()
	}
	sort.Slice(claves, func(i, k int) bool {
		if len(claves[i]) != len(claves[k]) {
			return len(claves[i]) < len(claves[k])
		}
		return posicion(claves[i]) < posicion(claves[k])
	})
	return claves
}

// desviacionTipica es la desviación típica poblacional (la misma fórmula que
// db.CalcularDesviacionWinRate). Con menos de 2 valores devuelve 0.
func desviacionTipica(valores []float64) float64 {
	if len(valores) < 2 {
		return 0
	}
	media := 0.0
	for _, v := range valores {
		media += v
	}
	media /= float64(len(valores))
	suma := 0.0
	for _, v := range valores {
		suma += (v - media) * (v - media)
	}
	return math.Sqrt(suma / float64(len(valores)))
}

// redondear deja el valor con los decimales con los que se muestra, para que dos valores
// que se ven iguales empaten también al comparar.
func redondear(v float64, decimales int) float64 {
	f := math.Pow(10, float64(decimales))
	return math.Round(v*f) / f
}
