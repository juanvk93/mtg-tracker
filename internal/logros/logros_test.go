package logros

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"mtg-tracker/internal/models"
)

var (
	ana   = models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	beto  = models.Jugador{ID: 2, Nombre: "Beto", Activo: true}
	carla = models.Jugador{ID: 3, Nombre: "Carla", Activo: true}
	dani  = models.Jugador{ID: 4, Nombre: "Dani", Activo: true}
	eva   = models.Jugador{ID: 5, Nombre: "Eva", Activo: false}
)

// part crea una participación: jugador, colores ("WU") y rivales a los que ganó.
func part(id int, colores string, gana ...int) Participacion {
	return Participacion{JugadorID: id, Victorias: gana, Colores: separarColores(colores)}
}

func ses(id int, ps ...Participacion) Sesion {
	return Sesion{ID: id, Fecha: time.Date(2026, 1, id, 0, 0, 0, 0, time.UTC), Participaciones: ps}
}

// temporada arma la entrada. Las sesiones sin EloInicio y el Elo final quedan con todos
// en el rating inicial (los tests de Elo los fijan a mano).
func temporada(js []models.Jugador, ss ...Sesion) Temporada {
	plano := func() map[int]float64 {
		m := map[int]float64{}
		for _, j := range js {
			m[j.ID] = eloBase
		}
		return m
	}
	for i := range ss {
		if ss[i].EloInicio == nil {
			ss[i].EloInicio = plano()
		}
	}
	return Temporada{Sesiones: ss, Jugadores: js, EloFinal: plano()}
}

func titulo(t *testing.T, r Resultado, clave string) *Titulo {
	t.Helper()
	for i := range r.Titulos {
		if r.Titulos[i].Clave == clave {
			return &r.Titulos[i]
		}
	}
	t.Fatalf("no existe el título %q", clave)
	return nil
}

func insignia(t *testing.T, r Resultado, clave string) *Insignia {
	t.Helper()
	for i := range r.Insignias {
		if r.Insignias[i].Clave == clave {
			return &r.Insignias[i]
		}
	}
	t.Fatalf("no existe la insignia %q", clave)
	return nil
}

func nombres(ps []Puesto) string {
	var ns []string
	for _, p := range ps {
		ns = append(ns, p.Jugador.Nombre)
	}
	return strings.Join(ns, ", ")
}

// gana comprueba los ganadores de un título y el valor del primero.
func gana(t *testing.T, r Resultado, clave, quien, valor string) {
	t.Helper()
	tit := titulo(t, r, clave)
	if tit.Desierto != "" {
		t.Errorf("%s: desierto (%s), quiero que lo gane %s", clave, tit.Desierto, quien)
		return
	}
	if got := nombres(tit.Ganadores); got != quien {
		t.Errorf("%s: lo gana %q, quiero %q", clave, got, quien)
	}
	if valor != "" && tit.Ganadores[0].Valor != valor {
		t.Errorf("%s: valor %q, quiero %q", clave, tit.Ganadores[0].Valor, valor)
	}
}

func desierto(t *testing.T, r Resultado, clave, motivo string) {
	t.Helper()
	tit := titulo(t, r, clave)
	if tit.Desierto != motivo || len(tit.Ganadores) != 0 {
		t.Errorf("%s: desierto %q con ganadores %q; quiero desierto %q", clave, tit.Desierto, nombres(tit.Ganadores), motivo)
	}
}

// insigniaDe comprueba quién tiene una insignia y cuántas veces ("Ana×2, Beto×1").
func insigniaDe(t *testing.T, r Resultado, clave, want string) {
	t.Helper()
	var got []string
	for _, c := range insignia(t, r, clave).Conseguidas {
		got = append(got, c.Jugador.Nombre+"×"+string(rune('0'+c.Veces)))
	}
	if strings.Join(got, ", ") != want {
		t.Errorf("insignia %s: %q, quiero %q", clave, strings.Join(got, ", "), want)
	}
}

func sesionesDe(ins *Insignia, jugadorID int) []int {
	for _, c := range ins.Conseguidas {
		if c.Jugador.ID == jugadorID {
			var ids []int
			for _, s := range c.Sesiones {
				ids = append(ids, s.ID)
			}
			return ids
		}
	}
	return nil
}

// Temporada de 3 drafts entre Ana, Beto y Carla (V-D: Ana 4-2, Beto 3-3, Carla 2-4).
func temporadaBasica() Temporada {
	return temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, "R", 2, 3), part(2, "U", 3), part(3, "U")),
		ses(2, part(1, "R", 2), part(2, "UB"), part(3, "G", 1, 2)),
		ses(3, part(1, "RG", 3), part(2, "U", 1, 3), part(3, "G")),
	)
}

func TestTitulos(t *testing.T) {
	r := Calcular(temporadaBasica())

	if r.Sesiones != 3 || r.MinSesiones != 2 {
		t.Errorf("sesiones %d / mínimo %d, quiero 3 / 2", r.Sesiones, r.MinSesiones)
	}
	if len(r.Titulos) != len(catalogoTitulos) {
		t.Fatalf("%d títulos, quiero %d", len(r.Titulos), len(catalogoTitulos))
	}

	// Rendimiento
	gana(t, r, "rey-mesa", "Ana", "4 victorias")
	gana(t, r, "francotirador", "Ana", "66.7%")
	gana(t, r, "saco-boxeo", "Carla", "4 derrotas")
	gana(t, r, "el-muro", "Ana", "0.67 por draft")
	gana(t, r, "eterno-segundo", "Ana", "2 veces 2º")
	gana(t, r, "mr-regular", "Ana", "±23.6 puntos")
	gana(t, r, "montana-rusa", "Carla", "±47.1 puntos")
	// Cada uno ganó un draft: empate entre todos
	desierto(t, r, "senor-draft", desiertoEmpate)
	// Con el Elo plano nadie pasa de 1500 ni gana a un favorito ni remonta
	desierto(t, r, "planeswalker", desiertoSinValor)
	desierto(t, r, "matagigantes", desiertoSinValor)
	desierto(t, r, "ave-fenix", desiertoSinCandidatos)

	// Rachas: todos con una racha de 1 → En llamas desierto; Gafe compartido
	desierto(t, r, "en-llamas", desiertoEmpate)
	gana(t, r, "gafe", "Beto, Carla", "1 draft seguido")

	// Colores
	gana(t, r, "maestro-U", "Beto", "3 drafts")
	gana(t, r, "maestro-R", "Ana", "3 drafts")
	gana(t, r, "maestro-G", "Carla", "2 drafts")
	gana(t, r, "maestro-B", "Beto", "1 draft")
	desierto(t, r, "maestro-W", desiertoSinValor)
	gana(t, r, "colorido", "Ana, Beto", "1.33 por draft")
	gana(t, r, "purista", "Carla", "1.00 por draft")
	desierto(t, r, "camaleon", desiertoEmpate)
	desierto(t, r, "fiel", desiertoEmpate)
	gana(t, r, "alquimista", "Ana", "66.7% con Rojo")
	if c := titulo(t, r, "alquimista").Ganadores[0].Colores; !reflect.DeepEqual(c, []string{"R"}) {
		t.Errorf("alquimista: colores %v, quiero [R]", c)
	}

	// Rivalidades: Ana y Beto ganaron 2 veces a un mismo rival
	gana(t, r, "bestia-negra", "Ana, Beto", "2 a Beto")
	if v := titulo(t, r, "bestia-negra").Ganadores[1].Valor; v != "2 a Carla" {
		t.Errorf("bestia negra de Beto: %q, quiero \"2 a Carla\"", v)
	}
	desierto(t, r, "rivalidad", desiertoSinPareja)

	// Momentos
	gana(t, r, "primera-sangre", "Ana", "2 victorias")
	gana(t, r, "broche-oro", "Beto", "2 victorias")
	desierto(t, r, "el-fijo", desiertoEmpate)

	// Perseguidor del Rey de la mesa (para la carrera provisional)
	if p := titulo(t, r, "rey-mesa").Perseguidor; p == nil || p.Jugador.ID != beto.ID || p.Valor != "3 victorias" {
		t.Errorf("perseguidor del rey de la mesa: %+v", p)
	}

	// Todos tienen algún título; el principal nunca es de broma si hay otro
	for _, c := range []struct {
		j         models.Jugador
		principal string
	}{{ana, "Rey de la mesa"}, {beto, "Maestro del Azul"}, {carla, "Maestro del Verde"}} {
		v := r.VitrinaDe(c.j.ID)
		if v == nil {
			t.Fatalf("%s no tiene vitrina", c.j.Nombre)
		}
		if v.Mencion != nil {
			t.Errorf("%s tiene títulos y además mención", c.j.Nombre)
		}
		if v.Principal != c.principal {
			t.Errorf("título principal de %s: %q, quiero %q", c.j.Nombre, v.Principal, c.principal)
		}
	}
}

func TestInactivosMinimoYMencion(t *testing.T) {
	// Eva (inactiva) es quien más gana; Dani solo juega un draft (1-1)
	r := Calcular(temporada([]models.Jugador{ana, beto, dani, eva},
		ses(1, part(1, "", 2), part(2, "", 5), part(5, "", 1, 2)),
		ses(2, part(1, "", 2), part(2, "", 4), part(4, "", 1)),
		ses(3, part(1, "", 2), part(2, "", 5), part(5, "", 1)),
	))

	// Eva tendría el Rey de la mesa (3 victorias y mejor win rate), pero no opta
	gana(t, r, "rey-mesa", "Ana", "3 victorias")
	// Las derrotas de Beto contra Eva sí cuentan
	gana(t, r, "saco-boxeo", "Beto", "4 derrotas")
	// Dani no llega al mínimo de 2 drafts para el win rate
	gana(t, r, "francotirador", "Ana", "50.0%")
	for _, p := range titulo(t, r, "francotirador").Clasificacion {
		if p.Jugador.ID == dani.ID {
			t.Error("Dani opta a Francotirador con un solo draft")
		}
	}
	// El primer draft lo ganó Eva: ningún activo se lleva Primera sangre
	desierto(t, r, "primera-sangre", desiertoSinValor)
	gana(t, r, "broche-oro", "Ana, Beto", "1 victoria")

	// Bestia negra: Beto ganó 2 veces a Eva, pero un inactivo no cuenta como rival
	gana(t, r, "bestia-negra", "Ana", "3 a Beto")
	for _, p := range titulo(t, r, "bestia-negra").Clasificacion {
		if p.Jugador.ID == beto.ID && p.Valor != "1 a Dani" {
			t.Errorf("bestia negra de Beto: %q, quiero \"1 a Dani\"", p.Valor)
		}
	}

	// Eva no aparece en ningún sitio
	if r.VitrinaDe(eva.ID) != nil {
		t.Error("Eva (inactiva) tiene vitrina")
	}
	for _, tit := range r.Titulos {
		for _, p := range tit.Clasificacion {
			if p.Jugador.ID == eva.ID || (p.Pareja != nil && p.Pareja.ID == eva.ID) {
				t.Errorf("%s: aparece Eva (inactiva)", tit.Clave)
			}
		}
	}

	// Dani juega un solo draft y en él gana a Ana, la líder: se lleva Sale de fase y
	// Azote del líder (los títulos pensados para quien no está arriba)
	gana(t, r, "sale-de-fase", "Dani", "1 draft")
	gana(t, r, "azote-lider", "Dani", "1 victoria")
	if v := r.VitrinaDe(dani.ID); v == nil || v.Mencion != nil || v.Principal != "Azote del líder" {
		t.Errorf("vitrina de Dani: %+v", v)
	}
	// Beto solo tiene títulos de broma y compartidos: su principal es el primero serio
	if p := r.VitrinaDe(beto.ID).Principal; p != "Señor del draft" {
		t.Errorf("principal de Beto: %q, quiero \"Señor del draft\"", p)
	}
}

// temporadaMencion: los cuatro juegan los dos drafts, sin colores. Ana gana todo, Carla
// pierde todo y Dani (1-4) queda en medio sin liderar nada.
func temporadaMencion() Temporada {
	return temporada([]models.Jugador{ana, beto, carla, dani},
		ses(1, part(1, "", 2, 3, 4), part(2, "", 3), part(3, ""), part(4, "", 3)),
		ses(2, part(1, "", 2, 3, 4), part(2, "", 3, 4), part(3, ""), part(4, "")),
	)
}

func TestMencion(t *testing.T) {
	r := Calcular(temporadaMencion())
	v := r.VitrinaDe(dani.ID)
	if v == nil || len(v.Titulos) != 0 {
		t.Fatalf("vitrina de Dani: %+v", v)
	}
	// Su mejor puesto real: 3º en Rey de la mesa (a igual puesto en otros títulos, gana
	// el primero del catálogo)
	if v.Mencion == nil || v.Mencion.Titulo.Broma {
		t.Fatalf("mención de Dani: %+v", v.Mencion)
	}
	if v.Mencion.Titulo.Clave != "rey-mesa" || v.Mencion.Puesto.Posicion != 3 || v.Mencion.Puesto.Valor != "1 victoria" {
		t.Errorf("mención de Dani: %s, puesto %d, %q", v.Mencion.Titulo.Clave, v.Mencion.Puesto.Posicion, v.Mencion.Puesto.Valor)
	}
	if ms := r.Menciones(); len(ms) != 1 || ms[0].Jugador.ID != dani.ID {
		t.Errorf("menciones: %+v, quiero solo la de Dani", ms)
	}
	if v.Principal != "Mención especial" {
		t.Errorf("principal de Dani: %q", v.Principal)
	}
	// Nadie gana a la líder ni lleva colores: Azote del líder y Original, desiertos; todos
	// juegan los mismos drafts: Sale de fase, desierto
	desierto(t, r, "azote-lider", desiertoSinValor)
	desierto(t, r, "original", desiertoSinValor)
	desierto(t, r, "sale-de-fase", desiertoEmpate)
	// Con el Elo plano todos tienen el mismo camino: desierto, sin desempate por partidas
	desierto(t, r, "camino-duro", desiertoEmpate)
}

func TestInsignias(t *testing.T) {
	r := Calcular(temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, "G", 2, 3), part(2, ""), part(3, "")),
		ses(2, part(1, "WUBR"), part(2, "", 1), part(3, "", 1)),
		ses(3, part(1, "G", 2), part(2, "")),
		ses(4, part(2, ""), part(3, "", 2)), // Ana no juega: no le corta el hat-trick
		ses(5, part(1, "G", 2, 3), part(2, ""), part(3, "")),
		ses(6, part(1, "R", 3), part(3, "")),
	))

	insigniaDe(t, r, "perfeccionista", "Ana×2")
	if s := sesionesDe(insignia(t, r, "perfeccionista"), ana.ID); !reflect.DeepEqual(s, []int{1, 5}) {
		t.Errorf("perfeccionista en los drafts %v, quiero [1 5]", s)
	}
	insigniaDe(t, r, "rosquilla", "Ana×1")
	insigniaDe(t, r, "dominio", "Ana×1")
	insigniaDe(t, r, "puro-corazon", "Ana×4")
	insigniaDe(t, r, "hat-trick", "Ana×1")
	if s := sesionesDe(insignia(t, r, "hat-trick"), ana.ID); !reflect.DeepEqual(s, []int{6}) {
		t.Errorf("hat-trick completado en %v, quiero [6]", s)
	}
	insigniaDe(t, r, "arcoiris", "Ana×1")
	// Beto y Carla se vengan en el draft 2 de lo del 1; Ana en el 3 (de Beto) y en el 5
	// (de Carla, su último draft juntas fue el 2)
	insigniaDe(t, r, "venganza", "Ana×2, Beto×1, Carla×1")
	if s := sesionesDe(insignia(t, r, "venganza"), ana.ID); !reflect.DeepEqual(s, []int{3, 5}) {
		t.Errorf("venganzas de Ana en %v, quiero [3 5]", s)
	}
	insigniaDe(t, r, "ganador-draft", "Ana×4, Carla×2, Beto×1")
	insigniaDe(t, r, "asistencia", "") // nadie jugó los 6
	insigniaDe(t, r, "regicida", "")   // con el Elo plano nunca hay líder único
	insigniaDe(t, r, "todos-caen", "") // nadie se enfrentó a 3 rivales

	// La vitrina lleva todas las insignias, también las que aún no tiene
	v := r.VitrinaDe(ana.ID)
	if len(v.Insignias) != len(catalogoInsignias) {
		t.Fatalf("Ana tiene %d insignias en la vitrina, quiero %d", len(v.Insignias), len(catalogoInsignias))
	}
	for _, ij := range v.Insignias {
		if ij.Insignia.Clave == "asistencia" && ij.Veces != 0 {
			t.Errorf("Ana no tiene asistencia perfecta y figura %d veces", ij.Veces)
		}
		if ij.Insignia.Clave == "perfeccionista" && ij.Veces != 2 {
			t.Errorf("perfeccionista de Ana en la vitrina: %d", ij.Veces)
		}
	}
}

func TestTodosCaenYAsistencia(t *testing.T) {
	// Eva (inactiva) gana a Ana, pero no cuenta como rival para Todos caen
	r := Calcular(temporada([]models.Jugador{ana, beto, carla, dani, eva},
		ses(1, part(1, "", 2, 3), part(2, "", 4), part(3, ""), part(4, "", 1), part(5, "", 1)),
		ses(2, part(1, "", 4), part(2, ""), part(3, "", 2), part(4, "")),
	))
	insigniaDe(t, r, "todos-caen", "Ana×1")
	insigniaDe(t, r, "asistencia", "Ana×1, Beto×1, Carla×1, Dani×1")
}

func TestTitulosDeElo(t *testing.T) {
	elo := func(a, b, c float64) map[int]float64 { return map[int]float64{1: a, 2: b, 3: c} }
	s1 := ses(1, part(1, "", 2, 3), part(2, ""), part(3, ""))
	s2 := ses(2, part(1, ""), part(2, "", 1), part(3, "", 2))
	s2.EloInicio = elo(1530, 1480, 1490) // líder: Ana
	s3 := ses(3, part(1, ""), part(2, ""), part(3, "", 1))
	s3.EloInicio = elo(1515, 1500, 1485) // líder: Ana
	s4 := ses(4, part(1, ""), part(2, "", 1, 3), part(3, ""))
	s4.EloInicio = elo(1505, 1490, 1505) // Ana y Carla empatadas: no hay líder
	tem := temporada([]models.Jugador{ana, beto, carla}, s1, s2, s3, s4)
	tem.EloFinal = elo(1490, 1520, 1490)
	r := Calcular(tem)

	gana(t, r, "planeswalker", "Ana", "1530 de Elo")
	if p := titulo(t, r, "planeswalker").Perseguidor; p == nil || p.Jugador.ID != beto.ID || p.Valor != "1520 de Elo" {
		t.Errorf("perseguidor en Planeswalker: %+v", p)
	}
	// Beto gana a Ana en el 2 y a Ana y Carla en el 4, siempre con menos Elo
	gana(t, r, "matagigantes", "Beto", "3 victorias")
	// Beto baja a 1480 y acaba en 1520; Carla de 1485 a 1490; Ana no remonta nada
	gana(t, r, "ave-fenix", "Beto", "+40 desde 1480")
	insigniaDe(t, r, "regicida", "Beto×1, Carla×1")
	if s := sesionesDe(insignia(t, r, "regicida"), carla.ID); !reflect.DeepEqual(s, []int{3}) {
		t.Errorf("regicida de Carla en %v, quiero [3]", s)
	}
}

func TestRivalidad(t *testing.T) {
	// Ana–Beto 3-3 (6 puntos) es más rivalidad que Ana–Carla 5-1 (2 puntos)
	r := Calcular(temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, "", 2, 2, 2, 3, 3, 3, 3, 3), part(2, "", 1, 1, 1), part(3, "", 1)),
	))
	tit := titulo(t, r, "rivalidad")
	if len(tit.Ganadores) != 1 {
		t.Fatalf("rivalidad: %d ganadores (%s)", len(tit.Ganadores), tit.Desierto)
	}
	g := tit.Ganadores[0]
	if g.Jugador.ID != ana.ID || g.Pareja == nil || g.Pareja.ID != beto.ID || g.Valor != "3–3" {
		t.Errorf("rivalidad del año: %s vs %v, %q", g.Jugador.Nombre, g.Pareja, g.Valor)
	}
	if p := tit.Perseguidor; p == nil || p.Pareja == nil || p.Pareja.ID != carla.ID || p.Valor != "5–1" {
		t.Errorf("perseguidor de la rivalidad: %+v", p)
	}
	// Beto también se lo lleva, visto desde él
	var deBeto *TituloGanado
	for i, tg := range r.VitrinaDe(beto.ID).Titulos {
		if tg.Titulo.Clave == "rivalidad" {
			deBeto = &r.VitrinaDe(beto.ID).Titulos[i]
		}
	}
	if deBeto == nil || deBeto.Puesto.Jugador.ID != beto.ID || deBeto.Puesto.Pareja.ID != ana.ID {
		t.Errorf("rivalidad en la vitrina de Beto: %+v", deBeto)
	}
}

func TestTemporadaVacia(t *testing.T) {
	for _, tem := range []Temporada{
		{},
		temporada([]models.Jugador{ana}, ses(1)), // un draft creado sin resultados
	} {
		r := Calcular(tem)
		if r.Sesiones != 0 || len(r.Vitrinas) != 0 {
			t.Errorf("temporada vacía: %d sesiones, %d vitrinas", r.Sesiones, len(r.Vitrinas))
		}
		for _, tit := range r.Titulos {
			if tit.Desierto == "" {
				t.Errorf("%s tiene ganador en una temporada vacía", tit.Clave)
			}
		}
	}
}

func TestDeterminista(t *testing.T) {
	base := temporadaBasica()
	esperado := Calcular(base)

	// La misma temporada con todo al revés: jugadores, participaciones, victorias y colores
	rev := Temporada{EloFinal: base.EloFinal}
	for i := len(base.Jugadores) - 1; i >= 0; i-- {
		rev.Jugadores = append(rev.Jugadores, base.Jugadores[i])
	}
	for _, s := range base.Sesiones {
		cs := Sesion{ID: s.ID, Fecha: s.Fecha, EloInicio: s.EloInicio}
		for i := len(s.Participaciones) - 1; i >= 0; i-- {
			p := s.Participaciones[i]
			q := Participacion{JugadorID: p.JugadorID}
			for k := len(p.Victorias) - 1; k >= 0; k-- {
				q.Victorias = append(q.Victorias, p.Victorias[k])
			}
			for k := len(p.Colores) - 1; k >= 0; k-- {
				q.Colores = append(q.Colores, p.Colores[k])
			}
			cs.Participaciones = append(cs.Participaciones, q)
		}
		rev.Sesiones = append(rev.Sesiones, cs)
	}

	// Varias vueltas: el orden de los maps cambia en cada ejecución
	for i := 0; i < 20; i++ {
		if got := Calcular(rev); !reflect.DeepEqual(got, esperado) {
			t.Fatal("el resultado depende del orden de la entrada")
		}
		if got := Calcular(base); !reflect.DeepEqual(got, esperado) {
			t.Fatal("el resultado cambia entre ejecuciones")
		}
	}
}

func TestPorCategoria(t *testing.T) {
	r := Calcular(temporadaBasica())
	cats := r.PorCategoria()
	var got []string
	total := 0
	for _, c := range cats {
		got = append(got, c.Nombre)
		total += len(c.Titulos)
	}
	want := []string{CatRendimiento, CatRachas, CatColores, CatRivalidades, CatMomentos}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("categorías %v, quiero %v", got, want)
	}
	if total != len(r.Titulos) {
		t.Errorf("%d títulos agrupados, quiero %d", total, len(r.Titulos))
	}
	if cats[0].Titulos[0] != &r.Titulos[0] {
		t.Error("PorCategoria debe apuntar a los títulos del resultado, no a copias")
	}
}

func TestRarezaPorReparto(t *testing.T) {
	casos := []struct {
		conseguidas, jugadores int
		want                   Rareza
	}{
		{0, 6, Mitica}, {1, 6, Mitica}, {2, 6, Rara}, {3, 6, Infrecuente}, {4, 6, Infrecuente},
		{5, 6, Comun}, {6, 6, Comun}, {1, 3, Mitica}, {2, 3, Infrecuente}, {3, 3, Comun},
		// 5 jugadores: 1 mítica, 2 rara, 3 infrecuente, 4-5 común
		{2, 5, Rara}, {3, 5, Infrecuente}, {4, 5, Comun}, {2, 4, Infrecuente}, {3, 4, Comun},
	}
	for _, c := range casos {
		if got := rarezaPorReparto(c.conseguidas, c.jugadores); got != c.want {
			t.Errorf("%d de %d: %s, quiero %s", c.conseguidas, c.jugadores, got, c.want)
		}
	}
}

func TestInsigniasOrdenadasPorRareza(t *testing.T) {
	// En TestInsignias: Ganador de draft la tienen los 3 (común) y Perfeccionista solo Ana
	r := Calcular(temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, "G", 2, 3), part(2, ""), part(3, "")),
		ses(2, part(1, ""), part(2, "", 1), part(3, "", 1)),
	))
	for i := 1; i < len(r.Insignias); i++ {
		if r.Insignias[i-1].Rareza.nivel() < r.Insignias[i].Rareza.nivel() {
			t.Errorf("%s (%s) va antes que %s (%s)", r.Insignias[i-1].Clave, r.Insignias[i-1].Rareza, r.Insignias[i].Clave, r.Insignias[i].Rareza)
		}
	}
	if g := insignia(t, r, "ganador-draft"); g.Rareza != Comun {
		t.Errorf("ganador de draft (3 de 3): %s, quiero común", g.Rareza)
	}
	if p := insignia(t, r, "perfeccionista"); p.Rareza != Mitica {
		t.Errorf("perfeccionista (1 de 3): %s, quiero mítica", p.Rareza)
	}
	// La vitrina apunta a las insignias del resultado y pone primero las conseguidas
	vi := r.VitrinaDe(beto.ID).Insignias
	for i, ij := range vi {
		dentro := false
		for k := range r.Insignias {
			dentro = dentro || ij.Insignia == &r.Insignias[k]
		}
		if !dentro {
			t.Errorf("la insignia %s de la vitrina no apunta al resultado", ij.Insignia.Clave)
		}
		if i > 0 && vi[i-1].Veces == 0 && ij.Veces > 0 {
			t.Errorf("%s (conseguida) va después de %s (sin conseguir)", ij.Insignia.Clave, vi[i-1].Insignia.Clave)
		}
	}
	if vi[0].Veces == 0 {
		t.Error("Beto ganó un draft: su primera insignia debería ser una conseguida")
	}
}

func TestDestacados(t *testing.T) {
	r := Calcular(temporadaBasica())
	var got []string
	for _, tit := range r.Destacados(4) {
		got = append(got, tit.Clave)
	}
	// Señor del draft y los de Elo están desiertos; Eterno segundo es de broma
	want := []string{"rey-mesa", "francotirador", "el-muro", "mr-regular"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("destacados %v, quiero %v", got, want)
	}
}

func TestCartaBasica(t *testing.T) {
	r := Calcular(temporadaBasica())

	a := r.VitrinaDe(ana.ID).Carta
	if !reflect.DeepEqual(a.Colores, []string{"R"}) || a.Marco != "R" {
		t.Errorf("identidad de Ana %v / marco %q, quiero [R] / R (el verde solo en 1 de 3 drafts)", a.Colores, a.Marco)
	}
	if a.Tipo != "Criatura legendaria — Rey de la mesa" {
		t.Errorf("tipo de Ana: %q", a.Tipo)
	}
	var claves []string
	for _, tg := range a.Destacados {
		claves = append(claves, tg.Titulo.Clave)
	}
	if !reflect.DeepEqual(claves, []string{"rey-mesa", "francotirador", "el-muro"}) || a.Resto != 8 {
		t.Errorf("destacados de Ana %v (+%d), quiero [rey-mesa francotirador el-muro] (+8)", claves, a.Resto)
	}
	if a.Ambientacion != "Mejor draft: 2–0 el 01/01" || a.EsNota {
		t.Errorf("ambientación de Ana: %q (nota=%v)", a.Ambientacion, a.EsNota)
	}
	if a.Victorias != 4 || a.Derrotas != 2 {
		t.Errorf("F/R de Ana: %d/%d, quiero 4/2", a.Victorias, a.Derrotas)
	}

	// Carla: sus títulos serios van antes que los de broma
	c := r.VitrinaDe(carla.ID).Carta
	claves = nil
	for _, tg := range c.Destacados {
		claves = append(claves, tg.Titulo.Clave)
	}
	if !reflect.DeepEqual(claves, []string{"maestro-G", "purista", "montana-rusa"}) || c.Resto != 2 {
		t.Errorf("destacados de Carla %v (+%d)", claves, c.Resto)
	}
	if c.Tipo != "Criatura legendaria — Maestro del Verde" {
		t.Errorf("tipo de Carla: %q", c.Tipo)
	}
}

func TestCartaColoresYAmbientacion(t *testing.T) {
	r := Calcular(temporada([]models.Jugador{ana, beto, carla, dani},
		// Ana siempre UB; Beto tres colores; Carla sin colores ni victorias; Dani uno distinto cada vez
		ses(1, Participacion{JugadorID: 1, Colores: []string{"U", "B"}, Notas: "Elfos", Victorias: []int{2}},
			Participacion{JugadorID: 2, Colores: []string{"W", "U", "G"}, Notas: "Rampa"},
			part(3, ""), part(4, "W", 3)),
		ses(2, Participacion{JugadorID: 1, Colores: []string{"B", "U"}, Notas: "  elfos "},
			Participacion{JugadorID: 2, Colores: []string{"G", "W", "U"}, Notas: "Control"},
			part(3, ""), part(4, "U", 3)),
		ses(3, Participacion{JugadorID: 1, Colores: []string{"U", "B"}, Notas: "Control"},
			part(2, "WUG"), part(3, ""), part(4, "B")),
		ses(4, part(1, "UB"), part(2, "WUG"), part(3, ""), part(4, "R")),
	))

	casos := []struct {
		j       models.Jugador
		colores []string
		marco   string
	}{
		{ana, []string{"U", "B"}, "dos"},
		{beto, []string{"W", "U", "G"}, "oro"},
		{carla, nil, "incoloro"},
		{dani, []string{"W"}, "W"}, // ninguno llega a la mitad: el más jugado (empate → primero en WUBRG)
	}
	for _, c := range casos {
		carta := r.VitrinaDe(c.j.ID).Carta
		if !reflect.DeepEqual(carta.Colores, c.colores) || carta.Marco != c.marco {
			t.Errorf("%s: identidad %v / marco %q, quiero %v / %q", c.j.Nombre, carta.Colores, carta.Marco, c.colores, c.marco)
		}
	}

	// La nota más repetida (sin distinguir mayúsculas ni espacios), escrita como la última vez
	if a := r.VitrinaDe(ana.ID).Carta; a.Ambientacion != "elfos" || !a.EsNota {
		t.Errorf("ambientación de Ana: %q (nota=%v), quiero \"elfos\"", a.Ambientacion, a.EsNota)
	}
	// Ninguna se repite: la más reciente
	if b := r.VitrinaDe(beto.ID).Carta; b.Ambientacion != "Control" {
		t.Errorf("ambientación de Beto: %q, quiero \"Control\"", b.Ambientacion)
	}
	// Sin notas ni victorias: la frase por defecto
	if c := r.VitrinaDe(carla.ID).Carta; c.Ambientacion != ambientacionPorDefecto || c.EsNota {
		t.Errorf("ambientación de Carla: %q", c.Ambientacion)
	}
}

func TestCartaMencion(t *testing.T) {
	r := Calcular(temporadaMencion())
	c := r.VitrinaDe(dani.ID).Carta
	if c.Tipo != "Criatura — Mención especial" || len(c.Destacados) != 0 {
		t.Errorf("carta de Dani: tipo %q, %d destacados", c.Tipo, len(c.Destacados))
	}
	if c.Ambientacion != "Mejor draft: 1–1 el 01/01" {
		t.Errorf("ambientación de Dani: %q", c.Ambientacion)
	}
}

func TestRarezaPorPuesto(t *testing.T) {
	casos := []struct {
		pos, total int
		want       Rareza
	}{
		{1, 8, Mitica}, {2, 8, Rara}, {3, 8, Rara}, {4, 8, Infrecuente}, {5, 8, Comun}, {8, 8, Comun},
		{1, 1, Mitica}, {3, 5, Rara}, {4, 7, Comun}, {3, 6, Rara}, {4, 9, Infrecuente},
	}
	for _, c := range casos {
		if got := RarezaPorPuesto(c.pos, c.total); got != c.want {
			t.Errorf("puesto %d de %d: %s, quiero %s", c.pos, c.total, got, c.want)
		}
	}
}

func TestTitulosParaLosDeAbajo(t *testing.T) {
	// V-D: Ana 4-2 (líder), Beto 3-2, Dani 2-3, Carla 2-4. Podio: Ana, Beto y Dani.
	r := Calcular(temporada([]models.Jugador{ana, beto, carla, dani},
		ses(1, part(1, "R", 2, 3), part(2, "U", 3, 4), part(3, "UB", 4), part(4, "G", 1)),
		ses(2, part(1, "R", 2, 4), part(2, "U", 3), part(3, "G", 1), part(4, "G", 3)),
	))
	// Dani y Carla ganan una vez a Ana; la líder nunca opta
	gana(t, r, "azote-lider", "Carla, Dani", "1 victoria")
	for _, p := range titulo(t, r, "azote-lider").Clasificacion {
		if p.Jugador.ID == ana.ID {
			t.Error("la líder opta a Azote del líder")
		}
	}
	// Carla, la única fuera del podio: 2 de 6 contra él
	gana(t, r, "hueso-duro", "Carla", "33.3%")
	if n := len(titulo(t, r, "hueso-duro").Clasificacion); n != 1 {
		t.Errorf("hueso duro: %d candidatos, quiero 1 (el podio no opta)", n)
	}
	// Cara a cara 1-1: Ana con Carla y con Dani, y Carla con Dani
	gana(t, r, "equilibrista", "Ana, Carla, Dani", "2 rivales")
	// Rojo solo lo juega Ana, Azul solo Beto, UB solo Carla; el verde lo juegan dos
	gana(t, r, "original", "Ana, Beto", "2 drafts")
	desierto(t, r, "sale-de-fase", desiertoEmpate)

	// Camino más duro: el rival con menos Elo es el que tiene los rivales más fuertes
	elo := map[int]float64{1: 1600, 2: 1550, 3: 1450, 4: 1500}
	r = Calcular(temporada([]models.Jugador{ana, beto, carla, dani},
		Sesion{ID: 1, Fecha: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EloInicio: elo, Participaciones: []Participacion{
			part(1, "", 2, 3, 4), part(2, "", 3, 4), part(3, "", 4), part(4, ""),
		}},
	))
	gana(t, r, "camino-duro", "Carla", "1550 de Elo medio")
}

func TestRevelacionTormentaYPorFin(t *testing.T) {
	// Ana pierde todo en los dos primeros drafts y gana todo en los dos últimos
	r := Calcular(temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, ""), part(2, "", 1), part(3, "", 1)),
		ses(2, part(1, ""), part(2, "", 1, 3), part(3, "", 1)),
		ses(3, part(1, "", 2, 3), part(2, "", 3), part(3, "")),
		ses(4, part(1, "", 2, 3), part(2, ""), part(3, "")),
	))
	gana(t, r, "revelacion", "Ana", "+100.0 puntos")
	insigniaDe(t, r, "tras-tormenta", "Ana×1")
	if s := sesionesDe(insignia(t, r, "tras-tormenta"), ana.ID); !reflect.DeepEqual(s, []int{3}) {
		t.Errorf("tras la tormenta en %v, quiero [3]", s)
	}
	// En el draft 3 gana a Beto y a Carla, que ya le habían ganado 2 veces: una por draft
	insigniaDe(t, r, "por-fin", "Ana×1")
	insigniaDe(t, r, "primera-victoria", "Ana×1, Beto×1, Carla×1")
	if s := sesionesDe(insignia(t, r, "primera-victoria"), ana.ID); !reflect.DeepEqual(s, []int{3}) {
		t.Errorf("primera victoria de Ana en %v, quiero [3]", s)
	}

	// Con 3 drafts no hay dos mitades de 2
	r = Calcular(temporada([]models.Jugador{ana, beto},
		ses(1, part(1, ""), part(2, "", 1)),
		ses(2, part(1, "", 2), part(2, "")),
		ses(3, part(1, "", 2), part(2, "")),
	))
	desierto(t, r, "revelacion", desiertoSinCandidatos)
}

func TestAguafiestasDavidYRetorno(t *testing.T) {
	elo := map[int]float64{1: 1600, 2: 1500, 3: 1450, 4: 1520}
	r := Calcular(temporada([]models.Jugador{ana, beto, carla, dani},
		// Ana gana el draft; Carla, la de menos Elo, le gana a ella (la de más Elo)
		Sesion{ID: 1, Fecha: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EloInicio: elo, Participaciones: []Participacion{
			part(1, "", 2, 4), part(2, "", 4), part(3, "", 1), part(4, ""),
		}},
		ses(2, part(1, "", 2), part(2, ""), part(3, "")),
		ses(3, part(1, "", 2), part(2, ""), part(3, "")),
		// Dani vuelve tras perderse dos drafts y gana una partida
		ses(4, part(1, ""), part(2, ""), part(3, ""), part(4, "", 1)),
	))
	insigniaDe(t, r, "aguafiestas", "Carla×1")
	insigniaDe(t, r, "david-goliat", "Carla×1")
	insigniaDe(t, r, "retorno", "Dani×1")
	if s := sesionesDe(insignia(t, r, "retorno"), dani.ID); !reflect.DeepEqual(s, []int{4}) {
		t.Errorf("el retorno en %v, quiero [4]", s)
	}

	// Perderse un solo draft no es volver; volver sin ganar tampoco cuenta
	r = Calcular(temporada([]models.Jugador{ana, beto, carla},
		ses(1, part(1, "", 2), part(2, ""), part(3, "")),
		ses(2, part(1, "", 2), part(2, "")),
		ses(3, part(1, "", 2), part(2, "")),
		ses(4, part(1, ""), part(2, ""), part(3, "")),
		ses(5, part(1, ""), part(2, "")),
		ses(6, part(1, ""), part(2, "", 1)),
		ses(7, part(1, ""), part(2, ""), part(3, "", 1)),
	))
	insigniaDe(t, r, "retorno", "Carla×1")
	if s := sesionesDe(insignia(t, r, "retorno"), carla.ID); !reflect.DeepEqual(s, []int{7}) {
		t.Errorf("el retorno de Carla en %v, quiero [7]", s)
	}
}
