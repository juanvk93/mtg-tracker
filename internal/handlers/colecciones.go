package handlers

import (
	"sort"
	"time"

	"mtg-tracker/internal/colecciones"
	"mtg-tracker/internal/db"
	"mtg-tracker/internal/models"
)

// ColeccionVista es una fila de la tabla «Por colección» de Estadísticas.
type ColeccionVista struct {
	colecciones.Vista
	Drafts    int
	Ultimo    time.Time        // fecha del último draft de esa colección
	Lideres   []LiderColeccion // quien más victorias lleva en esa colección (empates incluidos)
	Jugadores int              // jugadores distintos que la han drafteado
}

// LiderColeccion es un jugador con su balance en una colección.
type LiderColeccion struct {
	Jugador   models.Jugador
	Victorias int
	Derrotas  int
}

// construirColecciones agrupa por colección lo que hizo cada jugador en los drafts de la
// temporada. Como el resto de Estadísticas, los jugadores inactivos cuentan para el número
// de drafts pero no optan a líder. Orden: el draft más reciente primero; a igual fecha, por
// nombre. Función pura (sin BD) para poder probarla.
func construirColecciones(filas []db.FilaColeccion) []ColeccionVista {
	type acumulado struct {
		vista     ColeccionVista
		sesiones  map[int]bool
		jugadores map[int]bool
		v, d      map[int]int
		datos     map[int]models.Jugador
	}
	porValor := map[string]*acumulado{}
	var orden []string
	for _, f := range filas {
		a, ok := porValor[f.Coleccion]
		if !ok {
			a = &acumulado{
				vista:     ColeccionVista{Vista: colecciones.VistaDe(f.Coleccion)},
				sesiones:  map[int]bool{},
				jugadores: map[int]bool{},
				v:         map[int]int{},
				d:         map[int]int{},
				datos:     map[int]models.Jugador{},
			}
			porValor[f.Coleccion] = a
			orden = append(orden, f.Coleccion)
		}
		a.sesiones[f.SesionID] = true
		a.jugadores[f.Jugador.ID] = true
		if f.Fecha.After(a.vista.Ultimo) {
			a.vista.Ultimo = f.Fecha
		}
		if f.Jugador.Activo {
			a.v[f.Jugador.ID] += f.Victorias
			a.d[f.Jugador.ID] += f.Derrotas
			a.datos[f.Jugador.ID] = f.Jugador
		}
	}

	res := make([]ColeccionVista, 0, len(orden))
	for _, valor := range orden {
		a := porValor[valor]
		cv := a.vista
		cv.Drafts = len(a.sesiones)
		cv.Jugadores = len(a.jugadores)
		max := 0
		for id, v := range a.v {
			if v == 0 {
				continue
			}
			if v > max {
				max = v
				cv.Lideres = nil
			}
			if v == max {
				cv.Lideres = append(cv.Lideres, LiderColeccion{Jugador: a.datos[id], Victorias: v, Derrotas: a.d[id]})
			}
		}
		// Un map no tiene orden: los empatados, por nombre
		sort.Slice(cv.Lideres, func(i, j int) bool { return cv.Lideres[i].Jugador.Nombre < cv.Lideres[j].Jugador.Nombre })
		res = append(res, cv)
	}
	sort.SliceStable(res, func(i, j int) bool {
		if !res[i].Ultimo.Equal(res[j].Ultimo) {
			return res[i].Ultimo.After(res[j].Ultimo)
		}
		return res[i].Etiqueta < res[j].Etiqueta
	})
	return res
}
