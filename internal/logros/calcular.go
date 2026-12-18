package logros

import (
	"sort"
	"strconv"
	"strings"

	"mtg-tracker/internal/models"
)

// Motivos por los que un título queda desierto.
const (
	desiertoSinCandidatos = "Nadie cumple los requisitos"
	desiertoSinValor      = "Nadie lo ha conseguido"
	desiertoEmpate        = "Empate entre todos"
	desiertoSinPareja     = "Ninguna pareja llega a 4 partidas entre sí"
)

// Calcular resuelve los títulos, las insignias y la vitrina de cada jugador de la
// temporada. Solo optan los jugadores ACTIVOS que han jugado algún draft. Las partidas
// contra inactivos sí cuentan en las cifras de los demás (como en el ranking), pero un
// inactivo nunca recibe nada ni aparece nombrado como rival.
//
// Reglas: cada título es para quien lidera; un empate se comparte (salvo que el título
// tenga un desempate natural) y, si empatan todos los candidatos, queda desierto. Quien
// no se lleve ningún título recibe una mención especial con su mejor puesto real.
func Calcular(t Temporada) Resultado {
	perfiles, nSesiones := construirPerfiles(t)
	res := Resultado{Sesiones: nSesiones, MinSesiones: (nSesiones + 1) / 2}

	var elegibles []*perfil
	for _, p := range perfiles {
		if p.jugador.Activo && p.sesiones > 0 {
			elegibles = append(elegibles, p)
		}
	}
	sort.Slice(elegibles, func(i, k int) bool { return elegibles[i].jugador.ID < elegibles[k].jugador.ID })
	compararConElGrupo(perfiles, elegibles)

	res.Titulos = make([]Titulo, len(catalogoTitulos))
	for i := range catalogoTitulos {
		def := &catalogoTitulos[i]
		if def.pareja {
			res.Titulos[i] = resolverRivalidad(def, elegibles)
		} else {
			res.Titulos[i] = resolverTitulo(def, elegibles)
		}
	}

	res.Insignias = make([]Insignia, len(catalogoInsignias))
	for i, def := range catalogoInsignias {
		ins := Insignia{Clave: def.clave, Icono: def.icono, Nombre: def.nombre, Descripcion: def.descripcion}
		for _, p := range elegibles {
			if veces, sesiones := def.obtener(p); veces > 0 {
				ins.Conseguidas = append(ins.Conseguidas, Conseguida{Jugador: p.jugador, Veces: veces, Sesiones: sesiones})
			}
		}
		sort.SliceStable(ins.Conseguidas, func(a, b int) bool {
			if ins.Conseguidas[a].Veces != ins.Conseguidas[b].Veces {
				return ins.Conseguidas[a].Veces > ins.Conseguidas[b].Veces
			}
			return antesPorNombre(ins.Conseguidas[a].Jugador, ins.Conseguidas[b].Jugador)
		})
		ins.Rareza = rarezaPorReparto(len(ins.Conseguidas), len(elegibles))
		res.Insignias[i] = ins
	}
	// De más a menos rara (a igual rareza, en el orden del catálogo)
	sort.SliceStable(res.Insignias, func(a, b int) bool {
		return res.Insignias[a].Rareza.nivel() > res.Insignias[b].Rareza.nivel()
	})

	res.Vitrinas = make([]Vitrina, len(elegibles))
	for i, p := range elegibles {
		res.Vitrinas[i] = construirVitrina(&res, p)
	}
	return res
}

// candidato es un jugador que opta a un título, con su valor.
type candidato struct {
	p        *perfil
	num, des float64
}

// resolverTitulo ordena a los candidatos de un título y decide quién se lo lleva.
func resolverTitulo(def *defTitulo, elegibles []*perfil) Titulo {
	t := nuevoTitulo(def)
	var cs []candidato
	for _, p := range elegibles {
		v, ok := def.medir(p)
		if !ok {
			continue
		}
		c := candidato{p: p, num: v}
		if def.desempate != nil {
			c.des = def.desempate(p)
		}
		cs = append(cs, c)
	}
	// comparar: <0 si a va por delante de b, 0 si empatan
	comparar := func(a, b candidato) int {
		if a.num != b.num {
			if (a.num > b.num) != def.menorGana {
				return -1
			}
			return 1
		}
		if a.des != b.des {
			if a.des > b.des {
				return -1
			}
			return 1
		}
		return 0
	}
	sort.SliceStable(cs, func(i, k int) bool {
		if c := comparar(cs[i], cs[k]); c != 0 {
			return c < 0
		}
		return antesPorNombre(cs[i].p.jugador, cs[k].p.jugador)
	})

	supera := func(v float64) bool { return def.menorGana || v > def.umbral }
	for i, c := range cs {
		pos := i + 1
		if i > 0 && comparar(cs[i-1], c) == 0 {
			pos = t.Clasificacion[i-1].Posicion
		}
		valor, colores := def.formato(c.p, c.num)
		t.Clasificacion = append(t.Clasificacion, Puesto{
			Jugador: c.p.jugador, Posicion: pos, Valor: valor, Colores: colores,
			num: c.num, valido: supera(c.num),
		})
	}

	switch {
	case len(cs) == 0:
		t.Desierto = desiertoSinCandidatos
	case !supera(cs[0].num):
		t.Desierto = desiertoSinValor
	case !def.eventoUnico && len(cs) >= 2 && comparar(cs[0], cs[len(cs)-1]) == 0:
		t.Desierto = desiertoEmpate
	default:
		repartir(&t)
	}
	return t
}

// resolverRivalidad busca la pareja con más partidas entre sí y más igualada. Su
// puntuación es partidas × (1 − diferencia/partidas) = 2 × victorias del que menos ganó:
// un 3-3 (6) vale más que un 5-1 (2). En empate, más partidas y luego menos diferencia.
func resolverRivalidad(def *defTitulo, elegibles []*perfil) Titulo {
	t := nuevoTitulo(def)
	type par struct {
		a, b                *perfil
		wa, wb              int
		puntos, total, dife int
	}
	var pares []par
	for i := range elegibles {
		for k := i + 1; k < len(elegibles); k++ {
			a, b := elegibles[i], elegibles[k]
			wa, wb := a.ganadasA[b.jugador.ID], b.ganadasA[a.jugador.ID]
			if wa+wb < partidasRivalidad {
				continue
			}
			if wb > wa { // primero el que va por delante: "Ana 5–4 Beto"
				a, b, wa, wb = b, a, wb, wa
			}
			pares = append(pares, par{a: a, b: b, wa: wa, wb: wb, puntos: 2 * wb, total: wa + wb, dife: wa - wb})
		}
	}
	comparar := func(x, y par) int {
		switch {
		case x.puntos != y.puntos:
			return y.puntos - x.puntos
		case x.total != y.total:
			return y.total - x.total
		default:
			return x.dife - y.dife
		}
	}
	sort.SliceStable(pares, func(i, k int) bool { return comparar(pares[i], pares[k]) < 0 })

	for i, pr := range pares {
		pos := i + 1
		if i > 0 && comparar(pares[i-1], pr) == 0 {
			pos = t.Clasificacion[i-1].Posicion
		}
		t.Clasificacion = append(t.Clasificacion, puestoPareja(pr.a.jugador, pr.b.jugador, pr.wa, pr.wb, pos))
	}

	switch {
	case len(pares) == 0:
		t.Desierto = desiertoSinPareja
	case pares[0].puntos == 0:
		t.Desierto = desiertoSinValor
	case len(pares) >= 2 && comparar(pares[0], pares[len(pares)-1]) == 0:
		t.Desierto = desiertoEmpate
	default:
		repartir(&t)
	}
	return t
}

// puestoPareja crea el puesto de una pareja visto desde j (con su marcador primero).
func puestoPareja(j, pareja models.Jugador, ganadas, perdidas, pos int) Puesto {
	return Puesto{
		Jugador: j, Pareja: &pareja, Posicion: pos,
		Valor:    strconv.Itoa(ganadas) + "–" + strconv.Itoa(perdidas),
		num:      float64(2 * min(ganadas, perdidas)),
		valido:   min(ganadas, perdidas) > 0,
		marcador: [2]int{ganadas, perdidas},
	}
}

// repartir marca como ganadores a los de la posición 1 y busca al perseguidor.
func repartir(t *Titulo) {
	for i, p := range t.Clasificacion {
		if p.Posicion == 1 {
			t.Ganadores = append(t.Ganadores, p)
		} else if p.valido && t.Perseguidor == nil {
			t.Perseguidor = &t.Clasificacion[i]
		}
	}
}

func nuevoTitulo(def *defTitulo) Titulo {
	return Titulo{
		Clave: def.clave, Icono: def.icono, Color: def.color, Nombre: def.nombre,
		Descripcion: def.descripcion, Categoria: def.categoria, Broma: def.broma,
	}
}

// construirVitrina reúne lo que ha conseguido un jugador. Va después de resolver todos
// los títulos e insignias de res, porque apunta a ellos.
func construirVitrina(res *Resultado, p *perfil) Vitrina {
	j := p.jugador
	v := Vitrina{Jugador: j}

	for i := range res.Titulos {
		t := &res.Titulos[i]
		for _, g := range t.Ganadores {
			switch {
			case g.Jugador.ID == j.ID:
				v.Titulos = append(v.Titulos, TituloGanado{Titulo: t, Puesto: g})
			case g.Pareja != nil && g.Pareja.ID == j.ID:
				// En los títulos de pareja, el puesto visto desde el otro jugador
				v.Titulos = append(v.Titulos, TituloGanado{
					Titulo: t, Puesto: puestoPareja(j, g.Jugador, g.marcador[1], g.marcador[0], g.Posicion),
				})
			}
		}
	}

	// Mención especial: su mejor puesto real en un título con ganador (no de broma ni
	// de pareja). En empate de puesto, el título más importante del catálogo.
	if len(v.Titulos) == 0 {
		for i := range res.Titulos {
			t := &res.Titulos[i]
			if t.Desierto != "" || t.Broma || catalogoTitulos[i].pareja {
				continue
			}
			for _, p := range t.Clasificacion {
				if p.Jugador.ID == j.ID && p.valido && (v.Mencion == nil || p.Posicion < v.Mencion.Puesto.Posicion) {
					v.Mencion = &TituloGanado{Titulo: t, Puesto: p}
				}
			}
		}
	}

	for i := range res.Insignias {
		ins := &res.Insignias[i]
		ij := InsigniaJugador{Insignia: ins}
		for _, c := range ins.Conseguidas {
			if c.Jugador.ID == j.ID {
				ij.Veces, ij.Sesiones = c.Veces, c.Sesiones
			}
		}
		v.Insignias = append(v.Insignias, ij)
	}
	// Primero las conseguidas (de más a menos rara), luego las que le faltan
	sort.SliceStable(v.Insignias, func(a, b int) bool {
		return v.Insignias[a].Veces > 0 && v.Insignias[b].Veces == 0
	})

	// Título principal: el primero que no sea de broma; si solo tiene de broma, el primero
	for _, tg := range v.Titulos {
		if !tg.Titulo.Broma {
			v.Principal = tg.Titulo.Nombre
			break
		}
	}
	switch {
	case v.Principal == "" && len(v.Titulos) > 0:
		v.Principal = v.Titulos[0].Titulo.Nombre
	case v.Principal == "" && v.Mencion != nil:
		v.Principal = "Mención especial"
	}
	v.Carta = construirCarta(&v, p)
	return v
}

// Frases de la carta
const (
	ambientacionPorDefecto = "Siempre vuelve a la mesa."
	tipoLegendaria         = "Criatura legendaria — "
	tipoComun              = "Criatura — "
)

// construirCarta prepara la carta de temporada a partir de la vitrina ya resuelta.
func construirCarta(v *Vitrina, p *perfil) Carta {
	c := Carta{Victorias: p.v, Derrotas: p.d}

	// Identidad de color: los jugados en al menos la mitad de sus drafts con colores
	for _, r := range ordenWUBRG {
		col := string(r)
		if p.draftsConColores > 0 && p.vecesColor[col]*2 >= p.draftsConColores {
			c.Colores = append(c.Colores, col)
		}
	}
	if len(c.Colores) == 0 && p.draftsConColores > 0 {
		mejor := ""
		for _, r := range ordenWUBRG {
			if col := string(r); p.vecesColor[col] > p.vecesColor[mejor] {
				mejor = col
			}
		}
		c.Colores = []string{mejor}
	}
	switch len(c.Colores) {
	case 0:
		c.Marco = "incoloro"
	case 1:
		c.Marco = c.Colores[0]
	case 2:
		c.Marco = "dos"
	default:
		c.Marco = "oro"
	}

	switch {
	case len(v.Titulos) > 0:
		c.Tipo = tipoLegendaria + v.Principal
	case v.Mencion != nil:
		c.Tipo = tipoComun + "Mención especial"
	default:
		c.Tipo = tipoComun + "Jugador"
	}

	// Hasta 3 títulos: primero los serios (en orden del catálogo), luego los de broma
	var serios, broma []TituloGanado
	for _, tg := range v.Titulos {
		if tg.Titulo.Broma {
			broma = append(broma, tg)
		} else {
			serios = append(serios, tg)
		}
	}
	todos := append(serios, broma...)
	if len(todos) > 3 {
		c.Destacados, c.Resto = todos[:3], len(todos)-3
	} else {
		c.Destacados = todos
	}

	// Ambientación: la nota más repetida (en empate, la más reciente), si no su mejor
	// draft y si no una frase por defecto
	var nota *notaRepetida
	for _, n := range p.notas {
		if nota == nil || n.veces > nota.veces || (n.veces == nota.veces && n.ultima > nota.ultima) {
			nota = n
		}
	}
	switch {
	case nota != nil:
		c.Ambientacion, c.EsNota = nota.texto, true
	case p.mejorDraft != nil:
		m := p.mejorDraft
		c.Ambientacion = "Mejor draft: " + strconv.Itoa(m.v) + "–" + strconv.Itoa(m.d) + " el " + m.ref.Fecha.Format("02/01")
	default:
		c.Ambientacion = ambientacionPorDefecto
	}
	return c
}

// antesPorNombre ordena por nombre (sin distinguir mayúsculas) y luego por ID, para que
// el orden de los empatados sea siempre el mismo.
func antesPorNombre(a, b models.Jugador) bool {
	na, nb := strings.ToLower(a.Nombre), strings.ToLower(b.Nombre)
	if na != nb {
		return na < nb
	}
	return a.ID < b.ID
}

// rarezaPorReparto decide la rareza de una insignia según cuántos de los jugadores que
// optan la consiguieron: nadie o solo uno, mítica; hasta un tercio, rara (también dos
// en grupos de 5 o más, para que la rara exista en grupos pequeños); hasta dos tercios,
// infrecuente; más, común.
func rarezaPorReparto(conseguidas, jugadores int) Rareza {
	switch {
	case conseguidas <= 1:
		return Mitica
	case conseguidas*3 <= jugadores, conseguidas == 2 && jugadores >= 5:
		return Rara
	case conseguidas*3 <= jugadores*2:
		return Infrecuente
	default:
		return Comun
	}
}
