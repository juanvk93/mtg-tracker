package reglamento

// Contenido del reglamento, revisado por el usuario por tandas antes de programarlo.
//
// Para añadir una ficha (ver el método en reglamento.go):
//   - Reglas: Comprehensive Rules vigentes (VersionReglas); cita la regla de cada afirmación
//     entre paréntesis, "(702.19b)", y explícalo con palabras propias.
//   - Nombre en español: búscalo impreso en cartas en español (Scryfall, lang:es) y guarda
//     el texto en Impreso y la carta en Carta. Si no sale en ninguna carta: Habitual.
//   - Alias: términos con los que alguien lo buscaría, en inglés y en español.
//
// Tanda 1 (v1.22.0): las 18 habilidades evergreen, 11 acciones, 10 conceptos y 14 escenarios.
// Tanda 2 (v1.23.0): mecánicas de Star Trek (TRK), Reality Fracture (FRA) y The Hobbit (HOB),
// incluidas las de pocas cartas: 13 habilidades, 9 acciones, 6 palabras de habilidad,
// 4 conceptos y los escenarios E15–E37. Matices de los rulings oficiales: "(ruling oficial)".
// Tanda 3 (v1.24.0): mecánicas de las colecciones de draft de 2025-2026 (de Foundations a
// Marvel Super Heroes): 17 habilidades, 7 acciones, 12 palabras de habilidad y 7 conceptos;
// el grupo Draft (5 fichas, con las Magic Tournament Rules citadas como "(MTR 7.7)") y los
// escenarios E38–E71, también de mesa y de draft. Los nombres de El Confín de la Eternidad
// salen del artículo oficial de Wizards en español (Articulo): Scryfall no la tiene en español.

func queHace(t string, lista ...string) Seccion {
	return Seccion{Titulo: "Qué hace", Texto: t, Lista: lista}
}
func queEs(t string, lista ...string) Seccion {
	return Seccion{Titulo: "Qué es", Texto: t, Lista: lista}
}
func comoFunciona(t string) Seccion { return Seccion{Titulo: "Cómo funciona", Texto: t} }
func detalles(t string) Seccion     { return Seccion{Titulo: "Detalles", Texto: t} }
func ojo(t string) Seccion          { return Seccion{Titulo: "Ojo", Texto: t} }
func solucion(t string) Seccion     { return Seccion{Titulo: "Solución", Texto: t} }

// ojoPalabra es el aviso de toda palabra de habilidad (lo exige TestEntradasBienFormadas).
const ojoPalabra = "Es una palabra de habilidad: no tiene reglas propias y lo que manda es el texto de cada carta (207.2c)."

// ojoTorneo es el aviso de toda ficha del grupo Draft (lo exige TestEntradasBienFormadas).
const ojoTorneo = "Lo que viene de las MTR son reglas de torneo: en casa podéis acordar otra cosa."

func porQue(t string) Seccion { return Seccion{Titulo: "Por qué", Texto: t} }

var contenido = []Entrada{
	// ===================== HABILIDADES (702) =====================
	{
		ID: "toque-mortal", Tipo: Habilidad, Nombre: "Toque mortal", Ingles: "Deathtouch", Reglas: "702.2",
		Impreso: "Toque mortal.", Carta: "Moopsy (TRK)",
		Secciones: []Seccion{
			queHace("Cualquier cantidad de daño que haga a una criatura, aunque sea 1, la destruye (702.2b)."),
			detalles("Vale para cualquier daño, no solo el de combate (702.2b). En combate y con arrolla, 1 punto ya cuenta como daño letal para poder pasar el resto (702.2c). Tenerlo dos veces no suma nada (702.2f)."),
			ojo("No destruye criaturas indestructibles (702.12b). Al jugador solo le hace el daño normal."),
		},
		Alias:        []string{"toque mortal", "deathtouch"},
		Relacionadas: []string{"arrolla", "indestructible", "luchar", "dano-letal"},
	},
	{
		ID: "defensor", Tipo: Habilidad, Nombre: "Defensor", Ingles: "Defender", Reglas: "702.3",
		Impreso: "Defensor.", Carta: "Manitas de la Flota Estelar (TRK)",
		Secciones: []Seccion{
			queHace("La criatura no puede atacar (702.3b)."),
			ojo("Solo le impide atacar: puede bloquear y usar sus habilidades."),
		},
		Alias:        []string{"defensor", "defender"},
		Relacionadas: []string{"vigilancia"},
	},
	{
		ID: "dana-dos-veces", Tipo: Habilidad, Nombre: "Daña dos veces", Ingles: "Double strike", Reglas: "702.4",
		Impreso: "Daña dos veces.", Carta: "Colona feroz (TRC)",
		Secciones: []Seccion{
			queHace("Hace su daño de combate dos veces: primero en un paso de daño extra (junto a las que dañan primero) y otra vez en el paso normal (702.4b)."),
			detalles("Si le quitan la habilidad durante el primer paso, ya no hace daño en el segundo (702.4c). Con vínculo vital, ganas vida las dos veces, porque son dos daños (702.15b)."),
		},
		Alias:        []string{"daña dos veces", "doble daño", "double strike"},
		Relacionadas: []string{"dana-primero", "arrolla"},
	},
	{
		ID: "encantar", Tipo: Habilidad, Nombre: "Encantar", Ingles: "Enchant", Reglas: "702.5",
		Impreso: "Encantar criatura.", Carta: "Involucionar (TRK)",
		Secciones: []Seccion{
			queHace("En las Auras, dice a qué se puede anexar y, por tanto, qué puede ser su objetivo al lanzarla (702.5a)."),
			detalles("Si lo encantado deja de ser válido o desaparece, el Aura va al cementerio como acción basada en estado (704.5m)."),
		},
		Alias:        []string{"encantar", "aura", "enchant"},
		Relacionadas: []string{"proteccion", "acciones-basadas-en-estado"},
	},
	{
		ID: "equipar", Tipo: Habilidad, Nombre: "Equipar", Ingles: "Equip", Reglas: "702.6",
		Impreso: "Equipar {2}.", Carta: "Bat'leth (TRK)",
		Secciones: []Seccion{
			queHace("«Equipar [coste]»: pagas el coste para anexar el Equipo a una criatura objetivo que controlas, solo cuando podrías lanzar un conjuro (702.6a): en tu fase principal y con la pila vacía (307.1)."),
			detalles("Si la criatura equipada desaparece o deja de ser válida, el Equipo se queda en el campo de batalla sin anexar (704.5n) y puedes volver a equiparlo pagando el coste."),
		},
		Alias:        []string{"equipar", "equipo", "equip"},
		Relacionadas: []string{"proteccion"},
	},
	{
		ID: "dana-primero", Tipo: Habilidad, Nombre: "Daña primero", Ingles: "First strike", Reglas: "702.7",
		Impreso: "Daña primero.", Carta: "Sulu, espadachín espacial (TRK)",
		Secciones: []Seccion{
			queHace("Hace su daño de combate en un paso de daño anterior, antes que las criaturas que no dañan primero (702.7b)."),
			detalles("Si su daño mata a la otra criatura en ese primer paso, la otra ya no llega a hacer daño. Ver escenario E2."),
		},
		Alias:        []string{"daña primero", "primer golpe", "first strike"},
		Relacionadas: []string{"dana-dos-veces"},
	},
	{
		ID: "destello", Tipo: Habilidad, Nombre: "Destello", Ingles: "Flash", Reglas: "702.8",
		Impreso: "Destello.", Carta: `Dr. Leonard "Bones" McCoy (TRK)`,
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta en cualquier momento en que podrías lanzar un instantáneo (702.8a): en el turno del rival, durante el combate, en respuesta a algo…"),
		},
		Alias:        []string{"destello", "flash"},
		Relacionadas: []string{"pila", "prioridad"},
	},
	{
		ID: "vuela", Tipo: Habilidad, Nombre: "Vuela", Ingles: "Flying", Reglas: "702.9",
		Impreso: "Vuela.", Carta: "Entidad cristalina (TRK)",
		Secciones: []Seccion{
			queHace("Solo puede ser bloqueada por criaturas que vuelan o tienen alcance (702.9b)."),
			ojo("Una criatura que vuela sí puede bloquear a criaturas que no vuelan (702.9b)."),
		},
		Alias:        []string{"vuela", "volar", "flying", "voladora"},
		Relacionadas: []string{"alcance", "amenaza"},
	},
	{
		ID: "prisa", Tipo: Habilidad, Nombre: "Prisa", Ingles: "Haste", Reglas: "702.10",
		Impreso: "Prisa.", Carta: "Tasha Yar, sin tiempo (TRK)",
		Secciones: []Seccion{
			queHace("Puede atacar y usar habilidades con {T} desde el turno en que la controlas, sin esperar (702.10b, 702.10c)."),
		},
		Alias:        []string{"prisa", "haste"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},
	{
		ID: "antimaleficio", Tipo: Habilidad, Nombre: "Antimaleficio", Ingles: "Hexproof", Reglas: "702.11",
		Impreso: "Antimaleficio, prisa.", Carta: "Enorme oso gigante (HOB)",
		Secciones: []Seccion{
			queHace("No puede ser objetivo de hechizos ni habilidades que controlan tus oponentes (702.11b)."),
			detalles("Tú sí puedes hacerla objetivo de tus hechizos. Existe la variante «hexproof from [cualidad]», que solo protege de hechizos y habilidades con esa cualidad (702.11d)."),
			ojo("Los efectos que no usan la palabra «objetivo» (p. ej. «destruye todas las criaturas») sí le afectan."),
		},
		Alias:        []string{"antimaleficio", "hexproof"},
		Relacionadas: []string{"rebatir", "proteccion", "objetivo"},
	},
	{
		ID: "indestructible", Tipo: Habilidad, Nombre: "Indestructible", Ingles: "Indestructible", Reglas: "702.12",
		Impreso: "Vuela, indestructible.", Carta: "Asesino de planetas (TRC)",
		Secciones: []Seccion{
			queHace("No puede ser destruido: ni por efectos que dicen «destruye» ni por daño letal (702.12b)."),
			ojo("Sí va al cementerio si su resistencia queda en 0 o menos (704.5f). También se puede exiliar o sacrificar, porque eso no es destruir (701.8b, 701.21a)."),
		},
		Alias:        []string{"indestructible"},
		Relacionadas: []string{"destruir", "sacrificar", "exiliar", "toque-mortal"},
	},
	{
		ID: "vinculo-vital", Tipo: Habilidad, Nombre: "Vínculo vital", Ingles: "Lifelink", Reglas: "702.15",
		Impreso: "Vínculo vital.", Carta: "Vampira de sal (TRK)",
		Secciones: []Seccion{
			queHace("Cada vez que hace daño, ganas esa misma cantidad de vidas (702.15b)."),
			detalles("Cuenta cualquier daño, no solo el de combate."),
		},
		Alias:        []string{"vínculo vital", "lifelink"},
		Relacionadas: []string{"dana-dos-veces", "luchar"},
	},
	{
		ID: "amenaza", Tipo: Habilidad, Nombre: "Amenaza", Ingles: "Menace", Reglas: "702.111",
		Impreso: "Amenaza. (Esta criatura no puede ser bloqueada excepto por dos o más criaturas.)", Carta: "Domador de targs (TRK)",
		Secciones: []Seccion{
			queHace("No puede ser bloqueada salvo por dos o más criaturas (702.111b)."),
		},
		Alias:        []string{"amenaza", "menace"},
		Relacionadas: []string{"vuela"},
	},
	{
		ID: "proteccion", Tipo: Habilidad, Nombre: "Protección", Ingles: "Protection", Reglas: "702.16",
		Impreso: "Vuela, protección contra negro.", Carta: "Guía kármica (SOC)",
		Secciones: []Seccion{
			queHace("«Protección contra [cualidad]» (normalmente un color) significa que, frente a lo que tenga esa cualidad:",
				"No puede ser objetivo de sus hechizos ni de habilidades de sus fuentes (702.16b).",
				"No puede ser encantada por Auras de esa cualidad (702.16c) ni equipada por Equipos de esa cualidad (702.16d).",
				"Se previene todo el daño que le harían fuentes de esa cualidad (702.16e).",
				"Si ataca, no puede ser bloqueada por criaturas de esa cualidad (702.16f)."),
			ojo("Solo hace esas cosas. Un «destruye todas las criaturas» de ese color sí le afecta, porque ni hace objetivo ni hace daño."),
		},
		Alias:        []string{"protección", "protection"},
		Relacionadas: []string{"antimaleficio", "encantar", "equipar"},
	},
	{
		ID: "alcance", Tipo: Habilidad, Nombre: "Alcance", Ingles: "Reach", Reglas: "702.17",
		Impreso: "Alcance.", Carta: "Médico fotosintético (TRK)",
		Secciones: []Seccion{
			queHace("Puede bloquear a criaturas que vuelan (702.17b)."),
		},
		Alias:        []string{"alcance", "reach"},
		Relacionadas: []string{"vuela"},
	},
	{
		ID: "arrolla", Tipo: Habilidad, Nombre: "Arrolla", Ingles: "Trample", Reglas: "702.19",
		Impreso: "Arrolla.", Carta: "Khan, déspota designado (TRK)",
		Secciones: []Seccion{
			queHace("Cuando ataca y es bloqueada, una vez asignado daño letal a todos sus bloqueadores, el daño que sobra puede ir al jugador, planeswalker o batalla al que ataca (702.19b)."),
			detalles("Si la bloquearon pero sus bloqueadores ya no están cuando se asigna el daño, todo el daño va al defensor (702.19d). Solo funciona atacando y con daño de combate (702.19a)."),
		},
		Alias:        []string{"arrolla", "arrollar", "trample"},
		Relacionadas: []string{"toque-mortal", "dano-letal"},
	},
	{
		ID: "vigilancia", Tipo: Habilidad, Nombre: "Vigilancia", Ingles: "Vigilance", Reglas: "702.20",
		Impreso: "Vigilancia.", Carta: "Fuerza de ataque del Dominio (TRK)",
		Secciones: []Seccion{
			queHace("Atacar no hace que se gire (702.20b), así que en el turno del rival puede bloquear."),
		},
		Alias:        []string{"vigilancia", "vigilance"},
		Relacionadas: []string{"defensor"},
	},
	{
		ID: "rebatir", Tipo: Habilidad, Nombre: "Rebatir", Ingles: "Ward", Reglas: "702.21",
		Impreso: "Vigilancia, rebatir {2}.", Carta: "El Custodio (TRK)",
		Secciones: []Seccion{
			queHace("Es una habilidad disparada: cuando un hechizo o habilidad de un oponente la hace objetivo, ese hechizo o habilidad se contrarresta salvo que su controlador pague el coste de rebatir (702.21a)."),
			detalles("Solo se dispara con cosas de los oponentes, nunca con las tuyas (702.21a)."),
		},
		Alias:        []string{"rebatir", "ward"},
		Relacionadas: []string{"antimaleficio", "contrarrestar", "objetivo"},
	},

	// --- Tanda 2 (v1.23.0): Star Trek (TRK), Reality Fracture (FRA) y The Hobbit (HOB) ---
	{
		ID: "pertrechar", Tipo: Habilidad, Nombre: "Pertrechar", Ingles: "Station", Reglas: "702.184, 722.2",
		Impreso: "Pertrechar. (Girar otra criatura que controlas: Pon una cantidad de contadores de carga igual a su fuerza sobre esta Astronave. Pertrecha esto solo como un conjuro. Es una criatura artefacto mientras tenga 6+.)", Carta: "Lanzadera de clase F (TRK)",
		Secciones: []Seccion{
			queHace("Giras otra criatura tuya que esté enderezada y pones sobre este permanente tantos contadores de carga como fuerza tenga esa criatura. Solo como un conjuro (702.184a): en tu fase principal y con la pila vacía (602.5d)."),
			detalles("Las cartas con pertrechar (las Astronaves) tienen franjas marcadas con «N+»: mientras tengan N o más contadores de carga, tienen las habilidades de esa franja y, si la franja trae fuerza y resistencia, además son una criatura (722.2a, 722.2b). Los contadores se acumulan y puedes seguir pertrechando aunque ya haya llegado al máximo (722.4). Fuera del campo de batalla no tiene fuerza ni resistencia (722.2c). Una criatura con fuerza negativa no pone contadores (ruling oficial)."),
			ojo("La criatura que giras puede haber llegado este turno. Ver escenario E15."),
		},
		Alias:        []string{"pertrechar", "pertrecha", "station", "astronave", "spacecraft", "contadores de carga", "charge counters"},
		Relacionadas: []string{"mareo-de-invocacion", "tripular"},
	},
	{
		ID: "transporteme", Tipo: Habilidad, Nombre: "Transpórteme", Ingles: "Beam me up", Reglas: "702.196",
		Impreso: "Transpórteme {3}{U}. (Puedes lanzar esta carta desde tu cementerio pagando {3}{U} si también regresas una criatura que controlas a la mano de su propietario. Luego, exilia este hechizo.)", Carta: "Energizar (TRK)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el instantáneo o conjuro desde tu cementerio. En vez de su coste de maná, pagas el coste de transpórteme y además devuelves a la mano de su propietario una criatura que controlas (702.196a)."),
			detalles("Sin una criatura que devolver no puedes usarlo. Lanzado así, cuando sale de la pila se exilia en lugar de ir a otro sitio, se resuelva o lo contrarresten (702.196a)."),
			ojo("Se lanza en el momento normal de su tipo: un conjuro, solo en tu fase principal con la pila vacía (117.1a). Ver escenario E19."),
		},
		Alias:        []string{"transpórteme", "transportar", "beam me up"},
		Relacionadas: []string{"retrospectiva"},
	},
	{
		ID: "historiado", Tipo: Habilidad, Nombre: "Historiado", Ingles: "Storied", Reglas: "702.195",
		Impreso: "Historiado. (Si controlas tres o más artefactos, permanentes legendarios y/o Sagas, tienes una historia sempiterna durante el resto del juego.)", Carta: "Balin, maestro sabio (HOB)",
		Secciones: []Seccion{
			queHace("En cuanto controlas tres o más permanentes que sean artefactos, Sagas y/o legendarios, consigues una **historia sempiterna** para el resto de la partida (702.195a). Las cartas de HOB te dan algo extra si la tienes."),
			detalles("Es una habilidad estática: tienes que controlar un permanente con historiado en ese momento (702.195a). Cada permanente cuenta una vez, aunque sea, por ejemplo, un artefacto legendario (ruling oficial). La historia sempiterna es solo una marca del jugador y la pueden tener varios a la vez (702.195b)."),
			ojo("Una vez conseguida no se pierde, aunque te quedes con menos de tres. Ver escenario E27."),
		},
		Alias: []string{"historiado", "historia sempiterna", "storied", "enduring story"},
	},
	{
		ID: "ciclo", Tipo: Habilidad, Nombre: "Ciclo", Ingles: "Cycling", Reglas: "702.29",
		Impreso: "Ciclo {2}. ({2}, descartar esta carta: Roba una carta.)", Carta: "Expansión umbrática (TRC)",
		Secciones: []Seccion{
			queHace("Con la carta en tu mano, pagas el coste y la descartas para robar una carta (702.29a)."),
			detalles("Las variantes «ciclo de [tipo]» te dejan buscar en tu biblioteca una carta de ese tipo, mostrarla y ponerla en tu mano en vez de robar; después barajas (702.29e). Por ejemplo, «Ciclo de tierras básicas {2}.» (Tripulación de sangre fría, TRK), «Ciclo de montaña» o «Ciclo de Mediano» (HOB). Las variantes también cuentan como ciclo (702.29f)."),
			ojo("Solo funciona desde la mano (702.29a)."),
		},
		Alias: []string{"ciclo", "ciclar", "cycling", "habilidad de ciclo", "ciclo de tierras", "ciclo de tierras básicas", "landcycling", "typecycling"},
	},
	{
		ID: "estimulo", Tipo: Habilidad, Nombre: "Estímulo", Ingles: "Kicker", Reglas: "702.33",
		Impreso: "Estímulo {1}{U}. (Puedes pagar {1}{U} adicionales al lanzar este hechizo.)", Carta: "Bastante ilógico (TRK)",
		Secciones: []Seccion{
			queHace("Es un coste adicional opcional que pagas al lanzar el hechizo (702.33a). Si lo pagas, el hechizo «fue estimulado» y hace lo extra que diga la carta (702.33d, 702.33e)."),
			detalles("El coste no tiene por qué ser maná: por ejemplo, «Estímulo—Sacrificar un artefacto o criatura» (Expulsar el núcleo de curvatura, TRK). Si la parte que solo ocurre estimulado tiene un objetivo, solo lo eliges si lo estimulas (702.33g)."),
		},
		Alias: []string{"estímulo", "estimulado", "estimular", "kicker", "kicked"},
	},
	{
		ID: "retrospectiva", Tipo: Habilidad, Nombre: "Retrospectiva", Ingles: "Flashback", Reglas: "702.34",
		Impreso: "Retrospectiva {5}{G}. (Puedes lanzar esta carta desde tu cementerio pagando su coste de retrospectiva. Luego exíliala.)", Carta: "Incursión bestial (FRA)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el instantáneo o conjuro desde tu cementerio pagando el coste de retrospectiva en lugar de su coste de maná (702.34a)."),
			detalles("Lanzado así, cuando sale de la pila se exilia en lugar de ir a otro sitio, también si lo contrarrestan (702.34a). Se lanza en el momento normal de su tipo (117.1a)."),
		},
		Alias:        []string{"retrospectiva", "flashback"},
		Relacionadas: []string{"transporteme"},
	},
	{
		ID: "destreza", Tipo: Habilidad, Nombre: "Destreza", Ingles: "Prowess", Reglas: "702.108",
		Impreso: "Destreza. (Siempre que lances un hechizo que no sea criatura, esta criatura obtiene +1/+1 hasta el final del turno.)", Carta: "Adepta en crioteoría (FRA)",
		Secciones: []Seccion{
			queHace("Cada vez que lanzas un hechizo que no sea de criatura, esta criatura obtiene +1/+1 hasta el final del turno (702.108a)."),
			detalles("Se dispara al lanzar el hechizo, así que da igual que luego lo contrarresten (601.2i). Si una criatura tiene destreza varias veces, cada una se dispara por separado (702.108b)."),
			ojo("Lanzar la copia del hechizo de una criatura preparada también la dispara. Ver escenario E26."),
		},
		Alias:        []string{"destreza", "prowess"},
		Relacionadas: []string{"preparada"},
	},

	// --- Tanda 2: mecánicas de pocas cartas en esas colecciones ---
	{
		ID: "afinidad", Tipo: Habilidad, Nombre: "Afinidad", Ingles: "Affinity", Reglas: "702.41",
		Impreso: "Afinidad por Elfos. (Te cuesta {1} menos lanzar este hechizo por cada Elfo que controlas.)", Carta: "Guardas con mal genio (HOB)",
		Secciones: []Seccion{
			queHace("«Afinidad por [algo]»: el hechizo cuesta {1} menos por cada [algo] que controles (702.41a)."),
			detalles("Solo rebaja el maná genérico: los símbolos de color hay que pagarlos, y su valor de maná no cambia (ruling oficial). Si un hechizo tiene varias afinidades, se aplican todas (702.41b)."),
		},
		Alias: []string{"afinidad", "affinity"},
	},
	{
		ID: "estallido-solar", Tipo: Habilidad, Nombre: "Estallido solar", Ingles: "Sunburst", Reglas: "702.44",
		Impreso: "Estallido solar. (Este artefacto entra con un contador de carga sobre él por cada color de maná usado para lanzarlo.)", Carta: "Explosivos diseñados (TRK)",
		Secciones: []Seccion{
			queHace("Entra con un contador por cada color de maná que usaste para lanzarlo: contadores +1/+1 si entra como criatura y contadores de carga si no (702.44a)."),
			detalles("Solo funciona si entra desde la pila al resolverse como hechizo (702.44b). Como hay cinco colores, como mucho son 5 contadores (105.1). El maná incoloro no es un color y no suma (ruling oficial)."),
		},
		Alias: []string{"estallido solar", "sunburst"},
	},
	{
		ID: "agotar", Tipo: Habilidad, Nombre: "Agotar", Ingles: "Exhaust", Reglas: "702.177",
		Impreso: "Agotar — {5}{B}: Regresa la carta de criatura o planeswalker objetivo de tu cementerio al campo de batalla. Pon un contador +1/+1 sobre Liliana. Activa esto solo como un conjuro. (Activa cada habilidad de agotar solo una vez.)", Carta: "Liliana, la Arrepentida (FRA)",
		Secciones: []Seccion{
			queHace("La habilidad activada que empieza por «Agotar —» solo se puede activar una vez (702.177a)."),
			detalles("Si el permanente sale del campo de batalla y vuelve, es un objeto nuevo y puedes volver a activarla (400.7, ruling oficial). Por lo demás, se activa en el momento normal de cualquier habilidad (ruling oficial)."),
		},
		Alias: []string{"agotar", "exhaust"},
	},
	{
		ID: "convocar", Tipo: Habilidad, Nombre: "Convocar", Ingles: "Convoke", Reglas: "702.51",
		Impreso: "Convocar. (Tus criaturas pueden ayudar a lanzar este hechizo. Cada criatura que gires al lanzar este hechizo cuenta como un pago de {1} o de un maná del color de esa criatura.)", Carta: "Winter, buen compañero (FRA)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo, por cada maná de color de su coste puedes girar una criatura tuya enderezada de ese color en vez de pagarlo, y por cada maná genérico, cualquier criatura tuya enderezada (702.51a)."),
			detalles("No es un coste alternativo: se aplica cuando ya se sabe el coste total (702.51b). Una criatura multicolor paga {1} o un maná de uno de sus colores (ruling oficial)."),
			ojo("Puedes girar criaturas que acaban de llegar, y girar una criatura que ataca o bloquea no la saca del combate. Ver escenario E34."),
		},
		Alias:        []string{"convocar", "convoke"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},
	{
		ID: "regalar", Tipo: Habilidad, Nombre: "Regalar", Ingles: "Gift", Reglas: "702.174",
		Impreso: `Regala un Tesoro. (Puedes ofrecer un regalo a un oponente al lanzar este hechizo. Si lo haces, ese oponente crea una ficha de Tesoro antes de los otros efectos. Es un artefacto con "{T}, sacrificar esta ficha: Agrega un maná de cualquier color".)`, Carta: "Plan de Bilbo (HOB)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes elegir a un oponente como coste adicional: le ofreces el regalo (702.174a, 702.174k). A cambio, la carta hace algo más, como dice su texto."),
			detalles("En un instantáneo o conjuro, el oponente recibe el regalo al resolverse, antes que el resto de efectos; en un permanente, cuando entra (702.174b, 702.174j). Según la carta, el oponente crea un Tesoro (702.174h) o una Comida (702.174d), roba una carta (702.174e)… Ver escenario E37."),
		},
		Alias:        []string{"regalar", "regala", "regalo", "ofrecer un regalo", "gift"},
		Relacionadas: []string{"tesoro", "comida"},
	},
	{
		ID: "tripular", Tipo: Habilidad, Nombre: "Tripular", Ingles: "Crew", Reglas: "702.122",
		Impreso: "Tripular 2. (Girar cualquier cantidad de criaturas que controlas con una fuerza total de 2 o más: Este Vehículo se convierte en una criatura artefacto hasta el final del turno.)", Carta: "Barcaza dorada (HOB)",
		Secciones: []Seccion{
			queHace("«Tripular N»: giras otras criaturas tuyas enderezadas con fuerza total N o más y el Vehículo pasa a ser una criatura artefacto hasta el final del turno (702.122a)."),
			detalles("Se puede activar siempre que tengas prioridad (117.1b). Para atacar con él tiene que ser una criatura al empezar el paso de declarar atacantes: tripúlalo como muy tarde en el inicio del combate (ruling oficial)."),
			ojo("Puedes tripular con criaturas que acaban de llegar, pero el Vehículo solo ataca si lo controlas desde el comienzo de tu turno. Ver escenario E35."),
		},
		Alias:        []string{"tripular", "tripula", "crew", "vehículo", "vehicle"},
		Relacionadas: []string{"mareo-de-invocacion", "pertrechar"},
	},

	// --- Tanda 3 (v1.24.0): colecciones de draft de 2025-2026 (de Foundations a Marvel Super Heroes) ---
	{
		ID: "enciende-el-motor", Tipo: Habilidad, Nombre: "¡Enciende el motor!", Ingles: "Start your engines!", Reglas: "702.179, 702.178",
		Impreso: "¡Enciende el motor (Si no tienes velocidad, empieza en 1. Aumenta una vez en cada uno de tus turnos cuando un oponente pierde vidas. La velocidad máxima es 4.) … Velocidad máxima — …", Carta: "Sifón etéreo (DFT)",
		Secciones: []Seccion{
			queHace("Si controlas un permanente con esta habilidad y no tienes velocidad, tu velocidad pasa a ser 1 (702.179a). Desde entonces, en cada uno de tus turnos, la primera vez que un oponente pierde vidas tu velocidad sube 1, hasta un máximo de 4 (702.179d)."),
			detalles("La velocidad es del jugador, no del permanente: si pierdes ese permanente, tu velocidad no baja, y cada jugador lleva la suya (ruling oficial). «Velocidad máxima — [habilidad]»: el objeto tiene esa habilidad mientras tu velocidad sea 4 (702.178a, 702.179e). Pasar a velocidad 1 es una acción basada en estado, no una habilidad disparada, y también ocurre si te haces con el control de un permanente del rival que la tenga (702.179a, ruling oficial). Si algo mira tu velocidad y no tienes, cuenta como 0 (702.179f)."),
			ojo("Sube como mucho 1 por turno, por muchas veces que el rival pierda vidas, y solo en tu turno (702.179d). Ver escenario E38."),
		},
		Alias:        []string{"enciende el motor", "velocidad", "velocidad máxima", "start your engines", "speed", "max speed"},
		Relacionadas: []string{"acciones-basadas-en-estado"},
	},
	{
		ID: "ensillar", Tipo: Habilidad, Nombre: "Ensillar", Ingles: "Saddle", Reglas: "702.171",
		Impreso: "Ensillar 1. (Girar cualquier cantidad de otras criaturas que controlas con una fuerza total de 1 o más: Esta Montura está ensillada hasta el final del turno. Activa la habilidad de ensillar solo como un conjuro.)", Carta: "Jaguar alacrés (DFT)",
		Secciones: []Seccion{
			queHace("Giras otras criaturas tuyas enderezadas cuya fuerza sume N o más, y la Montura queda ensillada hasta el final del turno. Solo como un conjuro (702.171a): en tu fase principal y con la pila vacía (602.5d)."),
			detalles("«Ensillada» es solo una marca que miran las cartas; dura hasta el final del turno o hasta que la Montura deja el campo de batalla (702.171b). Una Montura puede atacar y bloquear aunque no esté ensillada: lo que no funciona son sus habilidades «mientras está ensillada» (ruling oficial). Puedes ensillarla aunque ya esté ensillada (ruling oficial). Las criaturas que giras pueden haber llegado este turno: el mareo de invocación solo afecta a las habilidades con {T} de la propia criatura (302.6)."),
			ojo("«Siempre que ataque mientras está ensillada» solo se dispara si ya estaba ensillada al declararla atacante (ruling oficial). Como se ensilla como un conjuro, hay que hacerlo antes del combate."),
		},
		Alias:        []string{"ensillar", "ensillada", "montura", "saddle", "saddled", "mount"},
		Relacionadas: []string{"tripular", "mareo-de-invocacion"},
	},
	{
		ID: "armonizar", Tipo: Habilidad, Nombre: "Armonizar", Ingles: "Harmonize", Reglas: "702.180",
		Impreso: "Armonizar {5}{R}{R}. (Puedes lanzar esta carta desde tu cementerio pagando su coste de armonizar. Puedes girar una criatura que controlas para reducir ese coste en {X}, donde X es su fuerza. Luego, exilia este hechizo.)", Carta: "Fuegodragón canalizado (TDM)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta desde tu cementerio pagando su coste de armonizar en vez de su coste de maná. Al lanzarla puedes girar una criatura tuya enderezada, y el coste baja tanto maná genérico como fuerza tenga (702.180a, 702.180b)."),
			detalles("Solo baja el maná genérico, nunca el de color (ruling oficial). Lanzada así, al salir de la pila se exilia, tanto si se resuelve como si la contrarrestan (702.180a, ruling oficial). Se lanza en el momento normal de su tipo: un conjuro, en tu fase principal con la pila vacía (ruling oficial)."),
			ojo("La criatura que giras puede haber llegado este turno (302.6). Ver escenario E39."),
		},
		Alias:        []string{"armonizar", "harmonize"},
		Relacionadas: []string{"retrospectiva", "convocar"},
	},
	{
		ID: "movilizar", Tipo: Habilidad, Nombre: "Movilizar", Ingles: "Mobilize", Reglas: "702.181",
		Impreso: "Movilizar 2. (Siempre que esta criatura ataque, crea dos fichas de criatura Guerrero rojas 1/1 giradas y atacando. Sacrifícalas al comienzo del próximo paso final.)", Carta: "Carnicero del túmulo óseo (TDM)",
		Secciones: []Seccion{
			queHace("Siempre que esta criatura ataca, creas N fichas de criatura Guerrero rojas 1/1 que entran giradas y atacando. Las sacrificas al comienzo del siguiente paso final (702.181a)."),
			detalles("Tú eliges a qué jugador, planeswalker o batalla ataca cada ficha, y no tiene que ser lo mismo que ataca la criatura (508.4, ruling oficial)."),
			ojo("Las fichas entran atacando, pero nunca se declararon atacantes: no disparan las habilidades de «siempre que … ataque» (508.4). Ver escenario E40."),
		},
		Alias:        []string{"movilizar", "mobilize", "guerrero", "warrior"},
		Relacionadas: []string{"ficha", "sacrificar"},
	},
	{
		ID: "elegir-un-trabajo", Tipo: Habilidad, Nombre: "Elegir un trabajo", Ingles: "Job select", Reglas: "702.182",
		Impreso: "Elegir un trabajo. (Cuando este Equipo entre, crea una ficha de criatura Héroe incolora 1/1 y luego anéxalo a ella.)", Carta: "Arco de barda (FIN)",
		Secciones: []Seccion{
			queHace("Cuando el Equipo entra, creas una ficha de criatura Héroe incolora 1/1 y le anexas el Equipo (702.182a)."),
			detalles("La ficha entra como 1/1 y después se le anexa el Equipo: lo que mira «cuando entre una criatura» ve una 1/1 (ruling oficial). Si la ficha muere, el Equipo se queda en el campo de batalla, y puedes moverlo a otra criatura pagando su coste de equipar (ruling oficial)."),
			ojo("La ficha Héroe acaba de llegar: no puede atacar hasta tu próximo turno, salvo que tenga prisa (302.6)."),
		},
		Alias:        []string{"elegir un trabajo", "trabajo", "héroe", "job select", "hero"},
		Relacionadas: []string{"equipar", "ficha", "mareo-de-invocacion"},
	},
	{
		ID: "teletransportar", Tipo: Habilidad, Nombre: "Teletransportar", Ingles: "Warp", Reglas: "702.185",
		Articulo: "Mecánicas de El Confín de la Eternidad",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta desde tu mano pagando su coste de teletransportar en vez de su coste de maná. Si lo haces, el permanente se exilia al comienzo del siguiente paso final, y desde el turno siguiente puedes lanzarlo desde el exilio mientras siga ahí (702.185a)."),
			detalles("Desde el exilio se lanza pagando su coste normal: el de teletransportar solo vale al lanzarla desde la mano (702.185a). Sigue siendo lanzar un hechizo: se puede responder y contrarrestar, y se lanza en su momento normal (ruling oficial). Si el permanente deja el campo de batalla antes del paso final, por ejemplo porque muere, se queda donde esté y no vuelve (ruling oficial). Algunas cartas miran si «un hechizo fue teletransportado este turno», es decir, si alguien pagó un coste de teletransportar (702.185c)."),
			ojo("Al volver a lanzarla es un permanente nuevo, así que sus habilidades de «cuando entre» se disparan otra vez (400.7). Ver escenario E42."),
		},
		Alias:        []string{"teletransportar", "teletransportada", "teletransportado", "warp", "warped"},
		Relacionadas: []string{"vacuo", "exiliar"},
	},
	{
		ID: "altercado", Tipo: Habilidad, Nombre: "Altercado", Ingles: "Mayhem", Reglas: "702.187",
		Impreso: "Altercado {1}{R}. (Puedes lanzar esta carta desde tu cementerio pagando {1}{R} si la descartaste este turno. Las reglas sobre cuándo jugarla se siguen aplicando.)", Carta: "Rayo de Electro (SPM)",
		Secciones: []Seccion{
			queHace("Si descartaste esta carta este turno, puedes lanzarla desde tu cementerio pagando su coste de altercado en vez de su coste de maná (702.187b)."),
			detalles("«Altercado» sin coste deja jugar la carta desde el cementerio si la descartaste este turno (702.187c). Hay que respetar el momento normal de su tipo y pagar sus costes adicionales (ruling oficial)."),
			ojo("Solo vale el mismo turno en que la descartas (702.187b). Ver escenario E43."),
		},
		Alias:        []string{"altercado", "mayhem", "descartar"},
		Relacionadas: []string{"retrospectiva", "alistar"},
	},
	{
		ID: "balanceo", Tipo: Habilidad, Nombre: "Balanceo", Ingles: "Web-slinging", Reglas: "702.188",
		Impreso: "Balanceo {W}. (Puedes lanzar este hechizo pagando {W} si también regresas una criatura girada que controlas a la mano de su propietario.)", Carta: "Arachne, tejedora psiónica (SPM)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el hechizo pagando su coste de balanceo y devolviendo a la mano de su propietario una criatura girada que controlas, en vez de pagar su coste de maná (702.188a)."),
			detalles("La criatura tiene que estar girada al pagar: vale una que hayas girado para sacar maná en ese mismo pago (ruling oficial). Es un coste alternativo: no se combina con otro, como lanzarla «sin pagar su coste de maná» (ruling oficial)."),
			ojo("Se respeta el momento normal del hechizo: una criatura, en tu fase principal con la pila vacía (ruling oficial)."),
		},
		Alias:        []string{"balanceo", "web slinging", "telaraña"},
		Relacionadas: []string{"transporteme", "infiltracion"},
	},
	{
		ID: "controlar-el-fuego", Tipo: Habilidad, Nombre: "Controlar el fuego", Ingles: "Firebending", Reglas: "702.189",
		Impreso: "Controla el fuego 2. (Siempre que esta criatura ataque, agrega {R}{R}. Este maná dura hasta el final del combate.)", Carta: "Azula, a la caza (TLA)",
		Secciones: []Seccion{
			queHace("Siempre que esta criatura ataca, agregas N manás rojos. Ese maná no se pierde al pasar de un paso a otro del combate (702.189a)."),
			detalles("No es una habilidad de maná: va a la pila y se puede responder (ruling oficial). Si tiene varias, cada una se dispara por separado (ruling oficial). El resto del maná que agregues durante el combate se pierde entre pasos, como siempre (106.4, ruling oficial)."),
			ojo("A diferencia de controlar la tierra, el agua y el aire, que son acciones, controlar el fuego es una habilidad de la criatura. Ver escenario E44."),
		},
		Alias:        []string{"controlar el fuego", "controla el fuego", "firebending", "fuego"},
		Relacionadas: []string{"controlar-la-tierra", "controlar-el-agua", "controlar-el-aire"},
	},
	{
		ID: "infiltracion", Tipo: Habilidad, Nombre: "Infiltración", Ingles: "Sneak", Reglas: "702.190",
		Impreso: "Infiltración {U}. (Puedes lanzar este hechizo pagando {U} si también regresas a la mano una atacante no bloqueada que controlas durante el paso de declarar bloqueadoras.)", Carta: "Técnica de Donatello (TMT)",
		Secciones: []Seccion{
			queHace("En tu paso de declarar bloqueadoras, cuando podrías lanzar un instantáneo, puedes lanzar el hechizo pagando su coste de infiltración y devolviendo a la mano de su propietario una criatura atacante tuya no bloqueada (702.190a)."),
			detalles("Si es un permanente, entra girado y atacando a lo mismo que atacaba la criatura devuelta (702.190b), y como entra en el paso de declarar bloqueadoras, entra sin bloquear (506.3d). Entra atacando, pero no se declaró atacante: no dispara «siempre que … ataque» (508.4, ruling oficial)."),
			ojo("Se usa cuando el rival ya ha decidido los bloqueos, aunque el hechizo sea una criatura sin destello (702.190a, ruling oficial). Ver escenario E41."),
		},
		Alias:        []string{"infiltración", "sneak", "ninja"},
		Relacionadas: []string{"movilizar", "balanceo"},
	},
	{
		ID: "incrementar", Tipo: Habilidad, Nombre: "Incrementar", Ingles: "Increment", Reglas: "702.191",
		Impreso: "Incrementar. (Siempre que lances un hechizo, si la cantidad de maná que usaste es mayor que la fuerza o la resistencia de esta criatura, pon un contador +1/+1 sobre esta criatura.)", Carta: "Aumentador ambicioso (SOS)",
		Secciones: []Seccion{
			queHace("Siempre que lanzas un hechizo, si el maná que gastaste en él es mayor que la fuerza o que la resistencia de esta criatura, le pones un contador +1/+1 (702.191a)."),
			detalles("Basta con superar una de las dos, y cuenta el maná que pagaste, no el valor de maná del hechizo (702.191a). Se comprueba al lanzar el hechizo y otra vez al resolverse la habilidad, que se resuelve antes que el hechizo aunque lo contrarresten (ruling oficial). Si tiene varias, cada una se dispara por separado (702.191b)."),
			ojo("Cada contador sube su fuerza y su resistencia, así que luego hacen falta hechizos más caros. Ver escenario E48."),
		},
		Alias:        []string{"incrementar", "increment"},
		Relacionadas: []string{"destreza"},
	},
	{
		ID: "potenciar", Tipo: Habilidad, Nombre: "Potenciar", Ingles: "Power-up", Reglas: "702.193",
		Impreso: "Potenciar - {4}{W}: Pon dos contadores +1/+1 sobre esta criatura. (Activa cada habilidad de potenciar solo una vez. Paga su coste menos el coste de maná de esto si entró este turno.)", Carta: "Agresor atrevido (MSH)",
		Secciones: []Seccion{
			queHace("Es una habilidad activada que solo puedes activar una vez. Si el permanente entró este turno, su coste baja tanto como el coste de maná del permanente (702.193a)."),
			detalles("El maná genérico del coste de maná rebaja maná genérico; el de color rebaja el del mismo color, y lo que sobre rebaja genérico (702.193b)."),
			ojo("La rebaja solo vale el turno en que entra el permanente (702.193a). Ver escenario E49."),
		},
		Alias: []string{"potenciar", "power up"},
	},
	{
		ID: "colaboracion", Tipo: Habilidad, Nombre: "Colaboración", Ingles: "Teamwork", Reglas: "702.194",
		Impreso: "Colaboración 2. (Como coste adicional para lanzar este hechizo, puedes girar cualquier cantidad de criaturas que controlas con una fuerza total de 2 o más.)", Carta: "Alianza cruel (MSH)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes girar criaturas tuyas cuya fuerza sume N o más, como coste adicional. Si lo haces, el hechizo hace algo mejor (702.194a, 702.194b)."),
			detalles("Si la parte que solo ocurre con colaboración tiene objetivos, solo los eliges si la usas (702.194c)."),
			ojo("Las criaturas que giras pueden haber llegado este turno (302.6)."),
		},
		Alias:        []string{"colaboración", "teamwork"},
		Relacionadas: []string{"convocar", "ensillar", "mareo-de-invocacion"},
	},
	{
		ID: "cambiaformas", Tipo: Habilidad, Nombre: "Cambiaformas", Ingles: "Changeling", Reglas: "702.73",
		Impreso: "Cambiaformas. (Esta carta es de todos los tipos de criatura.)", Carta: "Agarrador quitinoso (ECL)",
		Secciones: []Seccion{
			queHace("La carta es de todos los tipos de criatura a la vez (702.73a)."),
			detalles("Funciona en todas las zonas, también en la mano y en el cementerio (702.73a). Si un efecto le da un tipo de criatura nuevo, pasa a ser solo de ese tipo, salvo que el efecto diga «además» (ruling oficial)."),
			ojo("Cuenta para todo lo que pida un tipo de criatura concreto. Ver escenario E50."),
		},
		Alias:        []string{"cambiaformas", "changeling", "todos los tipos"},
		Relacionadas: []string{"contemplar"},
	},
	{
		ID: "gradual", Tipo: Habilidad, Nombre: "Gradual", Ingles: "Tiered", Reglas: "702.183",
		Impreso: "Gradual. (Elige un coste adicional.)", Carta: "Magia Cura (FIN)",
		Secciones: []Seccion{
			queHace("Es un hechizo modal: eliges uno de sus modos y, como coste adicional, pagas el coste que lleva ese modo (702.183a)."),
			detalles("Tienes que elegir exactamente un modo y pagar su coste, aunque sea {0}; lo eliges al lanzarlo y ya no se puede cambiar (ruling oficial). Un modo con objetivo solo se puede elegir si hay un objetivo legal (ruling oficial). El valor de maná solo depende de su coste de maná, elijas el modo que elijas, y si lo lanzas «sin pagar su coste de maná» igualmente pagas el coste del modo (ruling oficial)."),
			ojo("Como es un hechizo modal, elegir el modo cuenta como enfrentarse a un dilema (700.17)."),
		},
		Alias:        []string{"gradual", "tiered"},
		Relacionadas: []string{"dilema", "estimulo"},
	},
	{
		ID: "paradigma", Tipo: Habilidad, Nombre: "Paradigma", Ingles: "Paradigm", Reglas: "702.192",
		Impreso: "Paradigma. (Luego exilia este hechizo. Después de resolver un hechizo con este nombre por primera vez, puedes lanzar una copia de él desde el exilio sin pagar su coste de maná al comienzo de cada una de tus primeras fases principales.)", Carta: "Tesis sobre el decoro (SOS)",
		Secciones: []Seccion{
			queHace("Al resolverse, el hechizo se exilia. Si es la primera vez en la partida que se resuelve un hechizo tuyo con ese nombre, al comienzo de cada una de tus primeras fases principales, durante el resto de la partida, se crea una copia en el exilio que puedes lanzar sin pagar su coste de maná (702.192a)."),
			detalles("Puedes no lanzar la copia: entonces deja de existir, pero se seguirá creando en tus turnos siguientes (ruling oficial). Una vez resuelto, da igual lo que le pase a la carta exiliada: las copias siguen llegando (ruling oficial)."),
			ojo("Si lo contrarrestan, no se ha resuelto: no hay copias, y la carta va al cementerio (702.192a, 701.6a). Ver escenario E71."),
		},
		Alias:        []string{"paradigma", "paradigm"},
		Relacionadas: []string{"contrarrestar", "exiliar"},
	},
	{
		ID: "evocar", Tipo: Habilidad, Nombre: "Evocar", Ingles: "Evoke", Reglas: "702.74",
		Impreso: "Evocar {2}{U}. (Puedes lanzar este hechizo por su coste de evocar. Si lo haces, sacrifícalo cuando entre.)", Carta: "Errante meditabundo (ECC)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta pagando su coste de evocar en vez de su coste de maná. Si lo haces, cuando el permanente entra, lo sacrificas (702.74a)."),
			detalles("El sacrificio es una habilidad disparada: si la criatura tiene una habilidad de «cuando entre», se disparan a la vez y tú eliges el orden (603.3b, ruling oficial). Al sacrificarla va al cementerio desde el campo de batalla, así que muere (700.4). El valor de maná sigue siendo el de su coste de maná (ruling oficial)."),
			ojo("Llegas a usar su habilidad de «cuando entre». Ver escenario E70."),
		},
		Alias:        []string{"evocar", "evoke", "evocada"},
		Relacionadas: []string{"sacrificar", "morir", "pila"},
	},

	// ===================== ACCIONES (701) =====================
	{
		ID: "adivinar", Tipo: Accion, Nombre: "Adivinar", Ingles: "Scry", Reglas: "701.22",
		Impreso: "Cuando esta tierra entre, adivina 1.", Carta: "Templo de la abundancia (TRC)",
		Secciones: []Seccion{
			queHace("Miras las N primeras cartas de tu biblioteca. Pones las que quieras en el fondo, en el orden que quieras, y el resto encima, también en el orden que quieras (701.22a)."),
			detalles("Puedes dejarlas todas encima o mandarlas todas al fondo. «Adivina 0» no hace nada y no dispara lo que se dispara «cuando adivinas» (701.22b)."),
		},
		Alias:        []string{"adivinar", "adivina", "scry"},
		Relacionadas: []string{"escrutar", "moler"},
	},
	{
		ID: "escrutar", Tipo: Accion, Nombre: "Escrutar", Ingles: "Surveil", Reglas: "701.25",
		Impreso: "Escruta 1.", Carta: "L'Rell, visionaria fiera (TRK)",
		Secciones: []Seccion{
			queHace("Miras las N primeras cartas de tu biblioteca. Pones las que quieras en tu cementerio y el resto encima, en el orden que quieras (701.25a)."),
			detalles("Se diferencia de adivinar en que las que descartas van al cementerio, no al fondo. «Escruta 0» no hace nada (701.25c)."),
		},
		Alias:        []string{"escrutar", "escruta", "surveil"},
		Relacionadas: []string{"adivinar", "moler"},
	},
	{
		ID: "moler", Tipo: Accion, Nombre: "Moler", Ingles: "Mill", Reglas: "701.17",
		Impreso: "Muele cuatro cartas.", Carta: "Primer contacto (TRK)",
		Secciones: []Seccion{
			queHace("Pones esa cantidad de cartas de la parte superior de tu biblioteca en tu cementerio (701.17a)."),
			detalles("No puedes moler más cartas de las que tienes. Si te obligan, mueles las que queden (701.17b)."),
		},
		Alias:        []string{"moler", "muele", "mill"},
		Relacionadas: []string{"escrutar"},
	},
	{
		ID: "luchar", Tipo: Accion, Nombre: "Luchar", Ingles: "Fight", Reglas: "701.14",
		Impreso: "…otra criatura objetivo que controlas lucha contra hasta una criatura objetivo que controla un oponente", Carta: "Yoshimaru, callejero peleón (FRA)",
		Secciones: []Seccion{
			queHace("Cada una de las dos criaturas hace a la otra daño igual a su fuerza (701.14a)."),
			detalles("No es daño de combate (701.14d), así que arrolla y daña primero no influyen. Toque mortal y vínculo vital sí funcionan, porque se aplican a cualquier daño (702.2b, 702.15b). Si una de las dos deja de estar en el campo o deja de ser un objetivo legal, ninguna lucha (701.14b)."),
		},
		Alias:        []string{"luchar", "lucha", "pelear", "fight"},
		Relacionadas: []string{"toque-mortal", "vinculo-vital"},
	},
	{
		ID: "investigar", Tipo: Accion, Nombre: "Investigar", Ingles: "Investigate", Reglas: "701.16",
		Impreso: "Para investigar, crea una ficha de Pista", Carta: "Agente Odo (TRK)",
		Secciones: []Seccion{
			queHace("Creas una ficha de Pista (701.16a): un artefacto incoloro con «{2}, sacrificar esta ficha: Roba una carta» (111.10f)."),
		},
		Alias:        []string{"investigar", "investiga", "pista", "clue", "investigate"},
		Relacionadas: []string{"ficha", "sacrificar"},
	},
	{
		ID: "proliferar", Tipo: Accion, Nombre: "Proliferar", Ingles: "Proliferate", Reglas: "701.34",
		Impreso: "Prolifera X veces.", Carta: "Algoritmo de expansión (SOC)",
		Secciones: []Seccion{
			queHace("Eliges cualquier cantidad de permanentes o jugadores que tengan contadores, y cada uno recibe un contador más de cada tipo que ya tenga (701.34a)."),
			detalles("Puedes elegir solo los que te convengan, por ejemplo tus criaturas con contadores +1/+1 y no las del rival."),
		},
		Alias:        []string{"proliferar", "prolifera", "proliferate"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "sacrificar", Tipo: Accion, Nombre: "Sacrificar", Ingles: "Sacrifice", Reglas: "701.21",
		Impreso: "{1}, sacrificar una criatura: …", Carta: "General Chang, guerrero con frialdad (TRK)",
		Secciones: []Seccion{
			queHace("Mueves un permanente que controlas del campo de batalla al cementerio de su propietario (701.21a)."),
			detalles("Solo puedes sacrificar permanentes que controlas. Sacrificar no es destruir, así que indestructible no lo impide (701.21a)."),
		},
		Alias:        []string{"sacrificar", "sacrifica", "sacrifice"},
		Relacionadas: []string{"destruir", "indestructible"},
	},
	{
		ID: "destruir", Tipo: Accion, Nombre: "Destruir", Ingles: "Destroy", Reglas: "701.8",
		Impreso: "…destruye todas las criaturas que no sean artefacto.", Carta: "Entidad cristalina (TRK)",
		Secciones: []Seccion{
			queHace("Mueves un permanente del campo de batalla al cementerio de su propietario (701.8a)."),
			detalles("Un permanente solo se «destruye» por un efecto que dice «destruye», por daño letal o por daño con toque mortal (701.8b). Ir al cementerio por cualquier otro motivo (sacrificarlo, resistencia 0, regla de legendarios…) no es destruirlo."),
		},
		Alias:        []string{"destruir", "destruye", "destroy"},
		Relacionadas: []string{"indestructible", "sacrificar", "exiliar"},
	},
	{
		ID: "exiliar", Tipo: Accion, Nombre: "Exiliar", Ingles: "Exile", Reglas: "701.13",
		Impreso: "…exilia la carta de criatura objetivo…", Carta: "Blastoneurona (TRK)",
		Secciones: []Seccion{
			queHace("Mueves el objeto a la zona de exilio desde donde esté (701.13a)."),
			detalles("No es destruir, así que indestructible no lo evita (701.8b)."),
		},
		Alias:        []string{"exiliar", "exilia", "exilio", "exile"},
		Relacionadas: []string{"destruir", "indestructible"},
	},
	{
		ID: "contrarrestar", Tipo: Accion, Nombre: "Contrarrestar", Ingles: "Counter", Reglas: "701.6",
		Impreso: "Este hechizo no puede ser contrarrestado.", Carta: "Esfinge de la palabra final (FDN)",
		Secciones: []Seccion{
			queHace("Cancelas un hechizo o habilidad que está en la pila: no se resuelve y no hace nada. Un hechizo contrarrestado va al cementerio de su propietario (701.6a)."),
			detalles("No se devuelve nada de lo que se pagó (701.6b)."),
		},
		Alias:        []string{"contrarrestar", "contrarresta", "counter"},
		Relacionadas: []string{"pila", "rebatir"},
	},
	{
		ID: "crear", Tipo: Accion, Nombre: "Crear (fichas)", Ingles: "Create", Reglas: "701.7",
		Impreso: "…crea una ficha de criatura Guerrero Klingon roja 2/1…", Carta: "L'Rell, visionaria fiera (TRK)",
		Secciones: []Seccion{
			queHace("Pones en el campo de batalla las fichas que diga el efecto, con esas características (701.7a)."),
		},
		Alias:        []string{"crear", "crea", "ficha", "token", "create"},
		Relacionadas: []string{"ficha", "investigar"},
	},

	// --- Tanda 2 (v1.23.0) ---
	{
		ID: "empoderar-a-jace", Tipo: Accion, Nombre: "Empoderar a Jace", Ingles: "Empower Jace", Reglas: "701.71",
		Impreso: `Empodera a Jace 2. (Pon dos contadores de lealtad sobre una ficha de Jace que controlas. Si no controlas una, primero crea una ficha de planeswalker Jace azul con "[−1]: Escruta 1" y "[−3]: Roba una carta".)`, Carta: "Ascenso académico (FRA)",
		Secciones: []Seccion{
			queHace("Si no controlas una ficha de planeswalker Jace, creas una azul con 0 lealtad y dos habilidades: «[−1]: Escruta 1» y «[−3]: Roba una carta». Después eliges una ficha de Jace que controles y le pones N contadores de lealtad (701.71a)."),
			detalles("Si ya tienes una ficha de Jace, no creas otra: tu ficha recibe los contadores (701.71a). No sirve para poner contadores en un Jace que sea una carta (ruling oficial). Sus habilidades se usan como las de cualquier planeswalker: en tu fase principal, con la pila vacía y una por turno (606.3). Ver escenario E24."),
		},
		Alias:        []string{"empoderar a jace", "empodera", "empower jace", "jace", "ficha de jace"},
		Relacionadas: []string{"escrutar", "ficha"},
	},
	{
		ID: "enrolar", Tipo: Accion, Nombre: "Enrolar", Ingles: "Amass", Reglas: "701.47",
		Impreso: "Siempre que una carta de criatura deje tu cementerio, enrola 1 Trasgo.", Carta: "Por un camino tortuoso (HOB)",
		Secciones: []Seccion{
			queHace("«Enrola N [tipo]»: si no controlas una criatura Ejército, creas una ficha de criatura Ejército negra 0/0 de ese tipo. Después eliges un Ejército que controles y le pones N contadores +1/+1; si no era de ese tipo, pasa a serlo además de lo que ya era (701.47a)."),
			detalles("La ficha 0/0 no muere antes de recibir los contadores: ver escenario E22. Cuenta como que enrolaste aunque algo no se pudiera hacer (701.47b)."),
		},
		Alias:        []string{"enrolar", "enrola", "amass", "ejército", "army"},
		Relacionadas: []string{"ficha", "acciones-basadas-en-estado"},
	},
	{
		ID: "alistar", Tipo: Accion, Nombre: "Alistar", Ingles: "Recruit", Reglas: "701.70",
		Impreso: "Siempre que esta criatura entre o ataque, alista. (Roba una carta y luego descarta una carta. Si descartaste una carta que no sea tierra, crea una ficha de criatura Soldado Humano blanca 1/1.)", Carta: "Compañía de Bardo (HOB)",
		Secciones: []Seccion{
			queHace("Robas una carta y luego descartas una. Si la que descartas no es una tierra, creas una ficha de criatura Soldado Humano blanca 1/1 (701.70a)."),
			ojo("Si descartas una tierra, no hay ficha (701.70a)."),
		},
		Alias:        []string{"alistar", "alista", "recruit"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "asimilar", Tipo: Accion, Nombre: "Asimilar", Ingles: "Assimilate", Reglas: "701.72",
		Impreso: "Al comienzo de tu paso final, asimila la carta de criatura objetivo de un cementerio. (Ponla en el campo de batalla bajo tu control con un contador +1/+1. Es una criatura artefacto Borg y pierde todos los otros tipos de criatura.)", Carta: "La muerte es irrelevante (TRK)",
		Secciones: []Seccion{
			queHace("Asimilar un permanente es ganar su control y ponerle un contador +1/+1; pasa a ser una criatura artefacto Borg (701.72a). Si es una carta de otra zona, como un cementerio, la pones en el campo de batalla bajo tu control con un contador +1/+1, como criatura artefacto Borg (701.72b)."),
			detalles("Pierde sus otros tipos de criatura, pero conserva el resto de sus tipos (205.1b). Si después sale del campo de batalla, va a la zona de su propietario (400.3)."),
			ojo("Si acabas de ganar su control, no puede atacar este turno salvo que tenga prisa. Ver escenario E28."),
		},
		Alias:        []string{"asimilar", "asimila", "assimilate", "borg"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},
	{
		ID: "contemplar", Tipo: Accion, Nombre: "Contemplar", Ingles: "Behold", Reglas: "701.4",
		Impreso: "Como coste adicional para lanzar este hechizo, contempla un Jace o paga {1}. (Para contemplar un Jace, elige un Jace que controlas o muestra una carta de Jace de tu mano.)", Carta: "Contraesculpir (FRA)",
		Secciones: []Seccion{
			queHace("«Contemplar un [algo]» es mostrar una carta así de tu mano o elegir un permanente así que controles (701.4a)."),
			detalles("La carta que muestras se queda en tu mano. Lo que cuenta es si cumplía la condición al contemplarla, aunque después cambie (701.4b)."),
		},
		Alias:        []string{"contemplar", "contempla", "behold"},
		Relacionadas: []string{"empoderar-a-jace"},
	},

	// --- Tanda 2: mecánicas de pocas cartas en esas colecciones ---
	{
		ID: "duplicar", Tipo: Accion, Nombre: "Duplicar", Ingles: "Double", Reglas: "701.10",
		Impreso: "Duplica tu total de vidas.", Carta: "Larga vida y prosperidad (TRK)",
		Secciones: []Seccion{
			queHace("Duplicar la fuerza de una criatura le da +X/+0, donde X es su fuerza en ese momento; con la resistencia, igual (701.10b). Duplicar tu total de vidas es ganar (o perder) lo necesario para que quede en el doble (701.10d). Duplicar unos contadores es recibir tantos como ya había (701.10e)."),
			detalles("La fuerza duplicada no queda fijada: es un +X/+0 calculado una vez, así que lo que la criatura gane después no se duplica (701.10a, 701.10b). Ver escenario E36. Con la vida en negativo, duplicarla te deja aún más abajo (701.10d)."),
		},
		Alias: []string{"duplicar", "duplica", "doblar", "double"},
	},
	{
		ID: "curar", Tipo: Accion, Nombre: "Curar (daño)", Ingles: "Heal", Reglas: "701.69",
		Impreso: "…todo el daño que ya se le hubiera hecho se cura.", Carta: "Dr. McCoy, cirujano arisco (TRK)",
		Secciones: []Seccion{
			queHace("Curar el daño de un permanente es quitarle el daño que tiene marcado. Si un efecto dice que el daño «se cura», se le quita todo (701.69a)."),
			detalles("El daño marcado se borra solo al final de cada turno (514.2); curarlo antes sirve para que aguante más daño ese mismo turno."),
		},
		Alias:        []string{"curar", "cura", "se cura", "heal", "daño marcado"},
		Relacionadas: []string{"dano-letal"},
	},
	{
		ID: "explorar", Tipo: Accion, Nombre: "Explorar", Ingles: "Explore", Reglas: "701.44",
		Impreso: "…esa criatura explora. (Muestra la primera carta de tu biblioteca. Pon esa carta en tu mano si es una tierra. De lo contrario, pon un contador +1/+1 sobre la criatura y luego devuelve la carta a su sitio o ponla en tu cementerio.)", Carta: "Capitana Kathryn Janeway (TRK)",
		Secciones: []Seccion{
			queHace("Muestras la primera carta de tu biblioteca. Si es una tierra, va a tu mano. Si no, la criatura que explora recibe un contador +1/+1 y eliges si dejas la carta encima o la pones en tu cementerio (701.44a)."),
			detalles("Si la criatura ya no está en el campo de batalla, explora igual, pero no recibe el contador (701.44c, ruling oficial). Cuenta como que exploró aunque algo no se pudiera hacer (701.44b)."),
		},
		Alias: []string{"explorar", "explora", "explore"},
	},
	{
		ID: "descubrir", Tipo: Accion, Nombre: "Descubrir", Ingles: "Discover", Reglas: "701.57",
		Impreso: "…descubre 5. (Exilia cartas de la parte superior de tu biblioteca hasta que exilies una carta que no sea tierra con valor de maná de 5 o menos. Lánzala sin pagar su coste de maná o ponla en tu mano. Pon el resto en el fondo en un orden aleatorio.)", Carta: "USS Discovery, en alerta negra (TRK)",
		Secciones: []Seccion{
			queHace("«Descubre N»: exilias cartas de arriba de tu biblioteca hasta exiliar una que no sea tierra con valor de maná N o menos. Puedes lanzarla sin pagar su coste de maná; si no, va a tu mano. El resto va al fondo en orden aleatorio (701.57a)."),
			detalles("Cuenta como que descubriste aunque algo no se pudiera hacer (701.57b). La última carta exiliada, si tiene valor de maná N o menos, es la «carta descubierta», la lances o no (701.57c)."),
		},
		Alias: []string{"descubrir", "descubre", "discover"},
	},

	// --- Tanda 3 (v1.24.0) ---
	{
		ID: "perdurar", Tipo: Accion, Nombre: "Perdurar", Ingles: "Endure", Reglas: "701.63",
		Impreso: "… Anafenza perdura 2. (Pon dos contadores +1/+1 sobre ella o crea una ficha de criatura Espíritu blanca 2/2.)", Carta: "Anafenza, linaje inquebrantable (TDM)",
		Secciones: []Seccion{
			queHace("Eliges entre poner N contadores +1/+1 sobre ese permanente o crear una ficha de criatura Espíritu blanca N/N (701.63a)."),
			detalles("Eliges al resolverse la habilidad (ruling oficial). Si no puedes poner los contadores, por ejemplo porque el permanente ya no está, creas el Espíritu (ruling oficial). Perdurar 0 no hace nada (701.63b)."),
			ojo("El Espíritu acaba de llegar: no puede atacar hasta tu próximo turno, salvo que tenga prisa (302.6)."),
		},
		Alias:        []string{"perdurar", "perdura", "endure", "espíritu", "spirit"},
		Relacionadas: []string{"ficha", "mareo-de-invocacion"},
	},
	{
		ID: "controlar-el-aire", Tipo: Accion, Nombre: "Controlar el aire", Ingles: "Airbend", Reglas: "701.65",
		Impreso: "Cuando Aang entre, controla el aire en torno a hasta un otro permanente objetivo que no sea tierra. (Exílialo. Mientras esté exiliado, su propietario puede lanzarlo pagando {2} en vez de su coste de maná.)", Carta: "Aang, último maestro del aire (TLA)",
		Secciones: []Seccion{
			queHace("Exilias esos permanentes o hechizos. Mientras sigan exiliados, su propietario puede lanzar cada carta pagando {2} en vez de su coste de maná (701.65a)."),
			detalles("Si la carta tiene {X} en su coste, X es 0 (ruling oficial). Es un coste alternativo: no se combina con otro, pero sí se pagan los costes adicionales (ruling oficial). Una tierra exiliada así no se puede jugar desde el exilio (ruling oficial)."),
			ojo("Quien puede recuperarla es su **propietario**, así que el rival puede volver a lanzar su carta por {2}. Una ficha, en cambio, deja de existir (111.7, ruling oficial). Ver escenario E46."),
		},
		Alias:        []string{"controlar el aire", "controla el aire", "airbend", "aire"},
		Relacionadas: []string{"exiliar", "controlar-el-fuego"},
	},
	{
		ID: "controlar-la-tierra", Tipo: Accion, Nombre: "Controlar la tierra", Ingles: "Earthbend", Reglas: "701.66",
		Impreso: "Cuando esta criatura entre, controla la tierra 2. (La tierra objetivo que controlas se convierte en una criatura 0/0 con la habilidad de prisa que sigue siendo una tierra. Pon dos contadores +1/+1 sobre ella. Cuando muera o sea exiliada, regrésala al campo de batalla girada.)", Carta: "Tejón topo (TLA)",
		Secciones: []Seccion{
			queHace("Una tierra tuya objetivo pasa a ser también una criatura 0/0 con prisa y le pones N contadores +1/+1. Cuando muere o es exiliada, vuelve al campo de batalla girada bajo tu control (701.66a)."),
			detalles("Sigue siendo tierra y puede seguir sacando maná; normalmente es incolora, como la tierra (ruling oficial). Puedes elegir una tierra que ya sea criatura: recibe los contadores y vuelve a ser 0/0 de base (ruling oficial). Si va a otra zona, por ejemplo a la mano, no vuelve (ruling oficial)."),
			ojo("Cuando vuelve es una tierra normal: es un objeto nuevo y ya no es criatura (400.7). Ver escenario E45."),
		},
		Alias:        []string{"controlar la tierra", "controla la tierra", "earthbend", "tierra criatura"},
		Relacionadas: []string{"prisa", "morir", "controlar-el-fuego"},
	},
	{
		ID: "controlar-el-agua", Tipo: Accion, Nombre: "Controlar el agua", Ingles: "Waterbend", Reglas: "701.67",
		Impreso: "Controlar el agua {3}: … (Al pagar un coste de controlar el agua, puedes girar tus artefactos y criaturas para que te ayuden. Cada uno cuenta como un pago de {1}.)", Carta: "Iceberg de Aang (TLA)",
		Secciones: []Seccion{
			queHace("Es un coste. Por cada maná genérico de ese coste, puedes girar un artefacto o una criatura tuya enderezada en vez de pagarlo (701.67a)."),
			detalles("Solo sirve para el genérico del coste de controlar el agua, no para el resto del coste del hechizo (701.67b). Puedes girar criaturas que acaban de llegar (ruling oficial). Si giras algo para sacar maná, ya no puedes girarlo otra vez para controlar el agua (ruling oficial)."),
			ojo("Lo que se dispara «siempre que controles el agua» se dispara al pagar el coste, lo pagues como lo pagues (701.67c)."),
		},
		Alias:        []string{"controlar el agua", "controla el agua", "waterbend", "agua"},
		Relacionadas: []string{"convocar", "mareo-de-invocacion", "controlar-el-fuego"},
	},
	{
		ID: "perjudicar", Tipo: Accion, Nombre: "Perjudicar", Ingles: "Blight", Reglas: "701.68",
		Impreso: "… puedes perjudicar 1. … (Para perjudicar 1, pon un contador -1/-1 sobre una criatura que controlas.)", Carta: "Trastadas de boggart (ECL)",
		Secciones: []Seccion{
			queHace("Pones N contadores −1/−1 sobre una criatura que controlas (701.68a)."),
			detalles("Todos los contadores van a la misma criatura, y puedes elegir una que vaya a morir por ello (ruling oficial). Si no tienes criaturas, no puedes elegir perjudicar (701.68b). Si forma parte de un coste, el rival no puede quitarte la criatura a mitad del pago (ruling oficial)."),
			ojo("Los contadores −1/−1 y los +1/+1 se anulan entre sí (704.5q). Ver escenario E47."),
		},
		Alias:        []string{"perjudicar", "perjudica", "blight", "contador -1/-1"},
		Relacionadas: []string{"acciones-basadas-en-estado"},
	},
	{
		ID: "confabular", Tipo: Accion, Nombre: "Confabular", Ingles: "Connive", Reglas: "701.50",
		Impreso: "Cuando esta criatura entre, confabula. (Roba una carta y luego descarta una carta. Si descartaste una carta que no sea tierra, pon un contador +1/+1 sobre esta criatura.)", Carta: "Científicos de I.M.A. (MSH)",
		Secciones: []Seccion{
			queHace("Robas una carta y luego descartas una. Si la descartada no es tierra, pones un contador +1/+1 sobre la criatura que confabula (701.50a)."),
			detalles("«Confabular N»: robas N, descartas N y pones un contador por cada carta descartada que no sea tierra (701.50d). Si la criatura ya no está, igualmente robas y descartas, pero no pones el contador (701.50b, ruling oficial). Mientras se resuelve, nadie puede actuar entre el descarte y el contador (ruling oficial)."),
			ojo("Si descartas una tierra no hay contador, igual que en alistar (701.50a)."),
		},
		Alias:        []string{"confabular", "confabula", "connive"},
		Relacionadas: []string{"alistar"},
	},
	{
		ID: "transformar", Tipo: Accion, Nombre: "Transformar", Ingles: "Transform", Reglas: "701.27, 712.6",
		Impreso: "Controlar el agua {8}: Transforma a Aang.", Carta: "Aang, salvador raudo (TLA)",
		Secciones: []Seccion{
			queHace("Das la vuelta al permanente para que quede boca arriba su otra cara. Solo pueden transformarse las cartas y las fichas de dos caras (701.27a)."),
			detalles("No es un permanente nuevo: los efectos que tenía le siguen afectando (701.27c). Fuera del campo de batalla y de la pila, una carta de dos caras solo tiene las características de su cara frontal (712.6a), y con la cara trasera boca arriba su valor de maná es el de la cara frontal (712.6d). Las cartas modales de dos caras se lanzan eligiendo la cara (712.8b), y una tierra modal entra con la cara de tierra que elijas (712.9)."),
			ojo("Como es el mismo permanente, si lo controlas desde el principio del turno puede atacar aunque se acabe de transformar (701.27c, 302.6). Ver escenario E53."),
		},
		Alias:        []string{"transformar", "transforma", "transform", "dos caras", "double faced", "cara trasera"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},

	// ===================== PALABRAS DE HABILIDAD (207.2c) =====================
	// No tienen reglas propias: se explica qué piden las cartas que las llevan (texto Oracle)
	// y la ficha lo avisa en «Ojo» (ojoPalabra).
	{
		ID: "aterrizaje", Tipo: PalabraHabilidad, Nombre: "Aterrizaje", Ingles: "Landfall", Reglas: "207.2c",
		Impreso: "Aterrizaje — Siempre que una tierra que controlas entre, …", Carta: "Capitana Michael Burnham (TRK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que una tierra que controlas entra al campo de batalla."),
			detalles("Vale cualquier tierra que entre bajo tu control, no solo la que juegas en tu turno: también las que pone en el campo un efecto."),
			ojo(ojoPalabra),
		},
		Alias: []string{"aterrizaje", "landfall"},
	},
	{
		ID: "mundos-desconocidos", Tipo: PalabraHabilidad, Nombre: "Mundos desconocidos", Ingles: "Strange new worlds", Reglas: "207.2c",
		Impreso: "Mundos desconocidos — Muestra las X primeras cartas de tu biblioteca, donde X es la cantidad de tierras con un nombre distinto que controlas…", Carta: "Línea temporal ramificada (TRK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que cuentan cuántas tierras con nombre distinto controlas."),
			detalles("Dos tierras con el mismo nombre, como dos Islas básicas, cuentan una sola vez (201.2a). Ver escenario E31."),
			ojo(ojoPalabra),
		},
		Alias: []string{"mundos desconocidos", "strange new worlds", "tierras con nombre distinto"},
	},
	{
		ID: "federacion", Tipo: PalabraHabilidad, Nombre: "Federación", Ingles: "Federation", Reglas: "207.2c",
		Impreso: "Federación — Cuando Hoshi Sato entre, mira las X primeras cartas de tu biblioteca, donde X es la cantidad de tipos de criatura entre las criaturas que no sean Borg que controlas…", Carta: "Hoshi Sato, exolingüista (TRK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que cuentan cuántos tipos de criatura distintos hay entre tus criaturas que no son Borg."),
			detalles("Cada tipo cuenta una vez, y las criaturas Borg no aportan nada aunque tengan otros tipos (ruling oficial). Ver escenario E32."),
			ojo(ojoPalabra),
		},
		Alias: []string{"federación", "federation", "tipos de criatura"},
	},
	{
		ID: "umbral", Tipo: PalabraHabilidad, Nombre: "Umbral", Ingles: "Threshold", Reglas: "207.2c, Glosario",
		Impreso: "Umbral — Mientras haya siete o más cartas en tu cementerio, …", Carta: "Invocadora de lo nulo (FRA)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que solo funcionan si tienes siete o más cartas en tu cementerio."),
			detalles("Solo cuenta tu cementerio. Antes era una palabra clave; hoy es una palabra de habilidad y las cartas antiguas tienen el texto actualizado (Glosario)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"umbral", "threshold", "siete cartas"},
	},
	{
		ID: "ferocidad", Tipo: PalabraHabilidad, Nombre: "Ferocidad", Ingles: "Ferocious", Reglas: "207.2c",
		Impreso: "Ferocidad — Al comienzo del combate en tu turno, si controlas una criatura con fuerza de 4 o más, …", Carta: "Conejo pequeño y travieso (HOB)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que piden que controles una criatura con fuerza 4 o más."),
			detalles("Vale cualquier criatura que controles con fuerza 4 o más, incluida la propia carta si la tiene."),
			ojo(ojoPalabra),
		},
		Alias: []string{"ferocidad", "ferocious", "fuerza 4"},
	},
	{
		ID: "dominio", Tipo: PalabraHabilidad, Nombre: "Dominio", Ingles: "Domain", Reglas: "207.2c",
		Impreso: "Dominio — La fuerza de Fblthp es igual a la cantidad de tipos de tierra básica entre las tierras que controlas.", Carta: "Fblthp, se sabe el camino (FRA)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que cuentan cuántos tipos de tierra básica (Llanura, Isla, Pantano, Montaña y Bosque) hay entre las tierras que controlas."),
			detalles("Se cuentan tipos, no tierras: como mucho 5. Una tierra con dos tipos básicos aporta los dos, y los tipos de tierra que no son básicos no suman (205.3i, ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"dominio", "domain", "tipos de tierra básica"},
	},

	// --- Tanda 3 (v1.24.0) ---
	{
		ID: "rafaga", Tipo: PalabraHabilidad, Nombre: "Ráfaga", Ingles: "Flurry", Reglas: "207.2c",
		Impreso: "Ráfaga — Siempre que lances tu segundo hechizo cada turno, …", Carta: "Defensor de la montaña Cori (TDM)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando lanzas tu segundo hechizo de un turno."),
			detalles("Cuentan los hechizos que lanzaste antes ese turno, aunque el permanente con ráfaga aún no estuviera en el campo de batalla (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"ráfaga", "flurry", "segundo hechizo"},
	},
	{
		ID: "renovar", Tipo: PalabraHabilidad, Nombre: "Renovar", Ingles: "Renew", Reglas: "207.2c",
		Impreso: "Renovar — {B}, exiliar esta carta de tu cementerio: Pon un contador +1/+1 sobre la criatura objetivo. Activa esto solo como un conjuro.", Carta: "Cocodrilo ornado (TDM)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades activadas que se usan desde el cementerio. Exiliar la carta es parte del coste, así que solo se usan una vez, y en las 12 cartas se activan solo como un conjuro."),
			detalles("Si la carta va a tu cementerio durante tu turno, puedes activarla antes de que nadie más pueda hacer nada (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"renovar", "renew"},
	},
	{
		ID: "vacuo", Tipo: PalabraHabilidad, Nombre: "Vacuo", Ingles: "Void", Reglas: "207.2c",
		Articulo: "Mecánicas de El Confín de la Eternidad",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que mejoran la carta si este turno un permanente que no sea tierra dejó el campo de batalla o si se teletransportó un hechizo."),
			detalles("Da igual de quién fuera el permanente o el hechizo, y un hechizo teletransportado cuenta aunque lo contrarresten (ruling oficial). Si es una habilidad disparada y la condición no se cumple cuando tendría que dispararse, no se dispara (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"vacuo", "void"},
		Relacionadas: []string{"teletransportar", "esfumarse"},
	},
	{
		ID: "vivido", Tipo: PalabraHabilidad, Nombre: "Vívido", Ingles: "Vivid", Reglas: "207.2c",
		Impreso: "Vívido - Cuando esta criatura entre, … donde X es la cantidad de colores entre los permanentes que controlas. …", Carta: "Despertador de la aurora (ECL)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que cuentan cuántos colores hay entre los permanentes que controlas."),
			detalles("Los colores son blanco, azul, negro, rojo y verde, así que como mucho son 5. Incoloro no es un color, y las tierras normalmente son incoloras, aunque den maná de color (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"vívido", "vivid", "colores"},
		Relacionadas: []string{"converger", "dominio"},
	},
	{
		ID: "asociacion", Tipo: PalabraHabilidad, Nombre: "Asociación", Ingles: "Alliance", Reglas: "207.2c",
		Impreso: "Asociación - Siempre que otra criatura que controlas entre, …", Carta: "Equipo de asalto de la EPF (TMT)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que otra criatura entra bajo tu control."),
			detalles("Si entran varias a la vez, se dispara una vez por cada una (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"asociación", "alliance"},
	},
	{
		ID: "esfumarse", Tipo: PalabraHabilidad, Nombre: "Esfumarse", Ingles: "Disappear", Reglas: "207.2c",
		Impreso: "Esfumarse - Al comienzo de tu paso final, si un permanente dejó el campo de batalla bajo tu control este turno, …", Carta: "Exterminador insectoide (TMT)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que piden que este turno un permanente haya dejado el campo de batalla bajo tu control."),
			detalles("La mayoría se comprueban al comienzo de tu paso final, y si en ese momento no se cumple, no se disparan (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"esfumarse", "disappear"},
		Relacionadas: []string{"vacuo"},
	},
	{
		ID: "colofon", Tipo: PalabraHabilidad, Nombre: "Colofón", Ingles: "Repartee", Reglas: "207.2c",
		Impreso: "Colofón - Siempre que lances un hechizo de instantáneo o de conjuro que haga objetivo a una criatura, …", Carta: "Duelista del conciliador (SOS)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan al lanzar un instantáneo o un conjuro que hace objetivo a una criatura, tuya o del rival."),
			detalles("Se resuelve antes que el hechizo, aunque lo contrarresten o la criatura objetivo desaparezca (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"colofón", "repartee"},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "infundir", Tipo: PalabraHabilidad, Nombre: "Infundir", Ingles: "Infusion", Reglas: "207.2c",
		Impreso: "Infundir - … Si ganaste vidas este turno, esa criatura también gana las habilidades de arrollar e indestructible hasta el final del turno.", Carta: "Florescencia (SOS)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si ganaste vidas este turno."),
			detalles("Los que se comprueban al comienzo de tu paso final no se disparan si no ganaste vidas antes: no da tiempo a ganarlas durante el paso final (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"infundir", "infusion", "ganar vidas"},
		Relacionadas: []string{"vinculo-vital"},
	},
	{
		ID: "opus", Tipo: PalabraHabilidad, Nombre: "Opus", Ingles: "Opus", Reglas: "207.2c",
		Impreso: "Opus - Siempre que lances un hechizo de instantáneo o de conjuro, esta criatura obtiene +1/+1 hasta el final del turno. Si se usaron cinco o más manás para lanzar ese hechizo, …", Carta: "Corcel de la tormenta colorida (SOS)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan al lanzar un instantáneo o un conjuro. Las 10 cartas dan algo extra si gastaste cinco o más manás en él."),
			detalles("Se resuelve antes que el hechizo, aunque lo contrarresten (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"opus"},
		Relacionadas: []string{"destreza"},
	},
	{
		ID: "converger", Tipo: PalabraHabilidad, Nombre: "Converger", Ingles: "Converge", Reglas: "207.2c",
		Impreso: "Converger - El jugador objetivo descarta X cartas, donde X es la cantidad de colores de maná usados para lanzar este hechizo.", Carta: "Presagios arcanos (SOS)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que cuentan cuántos colores de maná gastaste al lanzar el hechizo."),
			detalles("Como mucho son 5 y el maná incoloro no cuenta; no puedes pagar más maná del que cuesta solo para meter más colores (ruling oficial). Una copia, o un hechizo lanzado sin pagar maná, cuenta 0 colores (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"converger", "converge"},
		Relacionadas: []string{"vivido", "dominio"},
	},
	{
		ID: "incursion", Tipo: PalabraHabilidad, Nombre: "Incursión", Ingles: "Raid", Reglas: "207.2c",
		Impreso: "Incursión — Al comienzo de tu paso final, si atacaste este turno, …", Carta: "Alesha, la que se ríe del hado (FDN)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si atacaste con alguna criatura este turno."),
			detalles("Basta con una criatura, ataque a quien ataque, y no hace falta que siga en el campo de batalla (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"incursión", "raid", "atacaste"},
	},
	{
		ID: "necrario", Tipo: PalabraHabilidad, Nombre: "Necrario", Ingles: "Morbid", Reglas: "207.2c",
		Impreso: "Necrario — Al comienzo de tu paso final, si una criatura murió este turno, pon un contador +1/+1 sobre esta criatura.", Carta: "Rondador carcajeante (FDN)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si este turno murió alguna criatura, de cualquier jugador."),
			detalles("Morir es ir al cementerio desde el campo de batalla, así que una ficha también cuenta (700.4). Los que se comprueban al comienzo del paso final no se disparan si no ha muerto ninguna antes (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"necrario", "morbid"},
		Relacionadas: []string{"morir"},
	},

	// ===================== CONCEPTOS =====================
	{
		ID: "pila", Tipo: Concepto, Nombre: "Pila", Ingles: "Stack", Reglas: "405.1, 405.2, 405.5",
		Impreso: "…si la Tormenta de relámpagos está en la pila", Carta: "Tormenta de relámpagos (CSP)",
		Secciones: []Seccion{
			queEs("La zona donde esperan los hechizos y las habilidades hasta resolverse (Glosario). Cada cosa nueva se pone encima de lo anterior (405.2)."),
			comoFunciona("Cuando todos los jugadores pasan seguidos sin hacer nada, se resuelve lo de arriba, lo último que se puso (405.5). Por eso lo último en jugarse es lo primero en resolverse."),
		},
		Alias:        []string{"pila", "stack", "responder", "en respuesta"},
		Relacionadas: []string{"prioridad", "destello", "contrarrestar"},
	},
	{
		ID: "prioridad", Tipo: Concepto, Nombre: "Prioridad", Ingles: "Priority", Reglas: "117.1, 117.3, 117.4",
		Habitual: true,
		Secciones: []Seccion{
			queEs("El sistema que decide quién puede jugar algo en cada momento. El jugador con prioridad puede lanzar hechizos y activar habilidades (117.1)."),
			comoFunciona("El jugador del turno recibe prioridad al empezar la mayoría de los pasos y después de que algo se resuelva (117.3a, 117.3b). Si todos pasan seguidos, se resuelve lo de arriba de la pila o, si está vacía, termina el paso (117.4)."),
		},
		Alias:        []string{"prioridad", "priority", "pasar"},
		Relacionadas: []string{"pila"},
	},
	{
		ID: "mareo-de-invocacion", Tipo: Concepto, Nombre: "Mareo de invocación", Ingles: "Summoning sickness", Reglas: "302.6",
		Habitual: true, Nota: "El propio reglamento (en inglés) lo llama así de manera informal: «summoning sickness».",
		Secciones: []Seccion{
			queEs("Una criatura no puede atacar ni usar habilidades con {T} o {Q} en su coste salvo que la controles de forma continua desde el comienzo de tu último turno (302.6)."),
			detalles("También afecta a criaturas de las que acabas de ganar el control. Prisa lo ignora (702.10b, 702.10c)."),
			ojo("No impide bloquear ni usar habilidades sin {T}."),
		},
		Alias:        []string{"mareo de invocación", "mareo", "summoning sickness"},
		Relacionadas: []string{"prisa"},
	},
	{
		ID: "acciones-basadas-en-estado", Tipo: Concepto, Nombre: "Acciones basadas en estado", Ingles: "State-based actions", Reglas: "704.3, 704.5",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Cosas que el juego hace solo, sin usar la pila, cada vez que alguien fuera a recibir prioridad (704.3). Por ejemplo:",
				"Una criatura con resistencia 0 o menos va al cementerio (704.5f).",
				"Una criatura con daño letal marcado se destruye (704.5g), y también si le hizo daño una fuente con toque mortal (704.5h).",
				"La regla de legendarios (704.5j).",
				"Un Aura anexada a algo ilegal va al cementerio (704.5m)."),
		},
		Alias:        []string{"acciones basadas en estado", "state-based actions", "sba"},
		Relacionadas: []string{"dano-letal", "regla-de-legendarios", "indestructible"},
	},
	{
		ID: "ficha", Tipo: Concepto, Nombre: "Ficha", Ingles: "Token", Reglas: "111.1",
		Impreso: "Crea una ficha de Pista", Carta: "Jake Sisko, corresponsal de guerra (TRK)",
		Secciones: []Seccion{
			queEs("Un marcador que representa un permanente que no es una carta (111.1)."),
		},
		Alias:        []string{"ficha", "token"},
		Relacionadas: []string{"crear", "investigar"},
	},
	{
		ID: "objetivo", Tipo: Concepto, Nombre: "Objetivo", Ingles: "Target", Reglas: "115.1, 608.2b",
		Impreso: "…exilia la carta de criatura objetivo…", Carta: "Blastoneurona (TRK)",
		Secciones: []Seccion{
			queEs("Los objetos o jugadores que eliges al jugar un hechizo o habilidad que dice «objetivo» (115.1)."),
			detalles("Al resolverse se comprueba si los objetivos siguen siendo legales. Si ya no lo es ninguno, no hace nada y se va (608.2b). Ver escenario E9."),
		},
		Alias:        []string{"objetivo", "target"},
		Relacionadas: []string{"antimaleficio", "rebatir", "proteccion"},
	},
	{
		ID: "morir", Tipo: Concepto, Nombre: "Morir", Ingles: "Dies", Reglas: "700.4",
		Impreso: "Siempre que otra criatura muera…", Carta: "Gowron, ansioso por luchar (TRK)",
		Secciones: []Seccion{
			queEs("«Morir» significa ir al cementerio desde el campo de batalla (700.4)."),
			detalles("Da igual el motivo: destruida, sacrificada, con resistencia 0 o por la regla de legendarios. Una criatura exiliada no muere."),
		},
		Alias:        []string{"morir", "muere", "dies"},
		Relacionadas: []string{"destruir", "sacrificar"},
	},
	{
		ID: "dano-letal", Tipo: Concepto, Nombre: "Daño letal", Ingles: "Lethal damage", Reglas: "Glosario, 704.5g, 510.1",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Daño igual o mayor que la resistencia de la criatura (Glosario)."),
			detalles("Con toque mortal, en combate, cualquier daño distinto de cero cuenta como letal a efectos de arrolla (702.2c)."),
		},
		Alias:        []string{"daño letal", "lethal damage"},
		Relacionadas: []string{"arrolla", "toque-mortal", "acciones-basadas-en-estado"},
	},
	{
		ID: "regla-de-legendarios", Tipo: Concepto, Nombre: "Regla de legendarios", Ingles: "Legend rule", Reglas: "704.5j",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Si controlas dos o más permanentes legendarios con el mismo nombre, eliges uno y el resto va al cementerio (704.5j)."),
			detalles("No es destruir, así que indestructible no lo evita (701.8b)."),
		},
		Alias:        []string{"regla de legendarios", "legendario", "legend rule"},
		Relacionadas: []string{"acciones-basadas-en-estado"},
	},
	{
		ID: "mulligan", Tipo: Concepto, Nombre: "Mulligan", Ingles: "Mulligan", Reglas: "103.5",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Si no te gusta tu mano inicial, barajas, robas otra vez 7 cartas y después pones en el fondo de tu biblioteca tantas cartas como mulligans lleves (103.5)."),
			detalles("Primero decide el jugador que empieza y luego los demás. Puedes repetir hasta que tu mano fuera a quedarse en 0 cartas (103.5)."),
		},
		Alias: []string{"mulligan", "mano inicial"},
	},

	// --- Tanda 2 (v1.23.0) ---
	{
		ID: "preparada", Tipo: Concepto, Nombre: "Preparada", Ingles: "Prepared", Reglas: "723.3a, 723.3c",
		Impreso: "Esta criatura entra preparada. (Mientras esta criatura esté preparada, puedes lanzar una copia de su hechizo. Si lo haces, deja de estarlo.)", Carta: "Ángel bendito por las flores (FRA)",
		Secciones: []Seccion{
			queEs("Algunas cartas de criatura de FRA llevan dentro un segundo recuadro con un hechizo, un conjuro o un instantáneo (723.1, 723.2a). Mientras la criatura está preparada, puedes lanzar una copia de ese hechizo, que espera en el exilio; al lanzarla, la criatura deja de estar preparada (723.3c)."),
			comoFunciona("Se prepara cuando un efecto lo dice: «entra preparada», «se prepara» (723.3a). No puede prepararse si ya lo está (723.3a), y algunos efectos le quitan la preparación (723.3b). La carta nunca se lanza como su hechizo: lo que se lanza es la copia (723.3); en cualquier otra zona es solo una carta de criatura (723.4)."),
			detalles("La copia sigue las reglas normales de su tipo: un conjuro, en tu fase principal con la pila vacía (117.1a). Solo puede lanzarla quien controla ahora la criatura (ruling oficial)."),
			ojo("Si la criatura sale del campo de batalla o deja de estar preparada, la copia desaparece. Ver escenario E25."),
		},
		Alias:        []string{"preparada", "preparado", "preparar", "se prepara", "prepared", "prepare"},
		Relacionadas: []string{"destreza"},
	},
	{
		ID: "dilema", Tipo: Concepto, Nombre: "Enfrentarse a un dilema", Ingles: "Face a dilemma", Reglas: "700.17",
		Impreso: "Siempre que te enfrentes a un dilema, cada oponente pierde 2 vidas y tú ganas 2 vidas. (Te enfrentas a un dilema en cuanto eliges uno o más modos para un hechizo o habilidad.)", Carta: "Elim Garak, un simple sastre (TRK)",
		Secciones: []Seccion{
			queEs("Te enfrentas a un dilema cada vez que eliges uno o más modos para un hechizo o habilidad (700.17), por ejemplo en uno que dice «elige uno:»."),
			detalles("Lo que se cuenta son los hechizos y habilidades en los que eliges modos, no los modos (700.17). Ver escenario E29. Da igual que luego el hechizo se resuelva o no (ruling oficial)."),
		},
		Alias: []string{"dilema", "enfrentarse a un dilema", "te enfrentas a un dilema", "face a dilemma", "modos", "modal"},
	},
	{
		ID: "tesoro", Tipo: Concepto, Nombre: "Tesoro", Ingles: "Treasure", Reglas: "111.10a",
		Impreso: `Siempre que otra criatura muera, crea una ficha de Tesoro. (Es un artefacto con "{T}, sacrificar esta ficha: Agrega un maná de cualquier color".)`, Carta: "Gran Nagus Zek (TRK)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto incolora con «{T}, sacrificar esta ficha: Agrega un maná de cualquier color» (111.10a)."),
			detalles("No es una criatura, así que puedes usarla el mismo turno en que la creas. Ver escenario E33."),
		},
		Alias:        []string{"tesoro", "treasure"},
		Relacionadas: []string{"ficha", "sacrificar", "comida"},
	},
	{
		ID: "comida", Tipo: Concepto, Nombre: "Comida", Ingles: "Food", Reglas: "111.10b",
		Impreso: `Cuando Neelix entre, crea una ficha de Comida. (Es un artefacto con "{2}, {T}, sacrificar esta ficha: Ganas 3 vidas".)`, Carta: "Neelix, da apoyo moral (TRK)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto incolora con «{2}, {T}, sacrificar esta ficha: Ganas 3 vidas» (111.10b)."),
			detalles("Como el Tesoro, no es una criatura: puedes usarla el mismo turno en que la creas (302.6)."),
		},
		Alias:        []string{"comida", "food"},
		Relacionadas: []string{"tesoro", "ficha"},
	},

	// --- Tanda 3 (v1.24.0) ---
	{
		ID: "saga", Tipo: Concepto, Nombre: "Saga", Ingles: "Saga", Reglas: "715.3, 715.4",
		Impreso: "(En cuanto esta Saga entre y después de tu paso de robar, agrega un contador de sabiduría. Sacrifícala después de III.)", Carta: "Despertar a los muertos venerados (TDM)",
		Secciones: []Seccion{
			queEs("Un encantamiento con capítulos (I, II, III…). Cada capítulo es una habilidad disparada que se dispara cuando los contadores de sabiduría llegan a su número (715.2b)."),
			comoFunciona("Entra con un contador de sabiduría, así que se dispara el capítulo I (715.3a). Al empezar tu primera fase principal le pones otro contador, sin usar la pila (715.3c). Cuando tiene tantos contadores como su último capítulo, y ese capítulo ya ha salido de la pila, la sacrificas (715.4)."),
			detalles("Algunas Sagas también son criaturas: sus otras habilidades funcionan aparte de los capítulos (715.1a)."),
			ojo("El contador se pone al empezar la fase principal, después de robar, no en el mantenimiento (715.3c)."),
		},
		Alias:        []string{"saga", "sagas", "contador de sabiduría", "capítulo", "lore counter", "chapter"},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "aventura", Tipo: Concepto, Nombre: "Aventura", Ingles: "Adventure", Reglas: "716.3",
		Impreso: "Conjuro — Aventura … (Luego, exilia esta carta. Puedes lanzar la criatura más adelante desde el exilio.)", Carta: "Borbotear (WOE)",
		Secciones: []Seccion{
			queEs("Una carta con un recuadro pequeño a la izquierda, la Aventura: un instantáneo o un conjuro con su propio nombre y coste (716.1, 716.2)."),
			comoFunciona("Al lanzarla eliges si la lanzas normal o como Aventura (716.3). Si la Aventura se resuelve, la carta se exilia y más tarde puedes jugarla desde ahí de forma normal (716.3d)."),
			detalles("Es una sola carta: robarla o descartarla cuenta como una (716.2c). En cualquier zona que no sea la pila, como el cementerio, solo tiene sus características normales (716.4)."),
			ojo("Si contrarrestan la Aventura, la carta va al cementerio (716.3d, 701.6a). Ver escenario E51."),
		},
		Alias:        []string{"aventura", "adventure"},
		Relacionadas: []string{"presagio", "contrarrestar"},
	},
	{
		ID: "presagio", Tipo: Concepto, Nombre: "Presagio", Ingles: "Omen", Reglas: "721.3",
		Impreso: "Instantáneo — Presagio … (Luego, baraja esta carta en la biblioteca de su propietario.)", Carta: "Golpe excoriante (TDM)",
		Secciones: []Seccion{
			queEs("Como una Aventura, pero al resolverse la carta se baraja en la biblioteca de su propietario (721.3d)."),
			comoFunciona("Al lanzarla eliges si la lanzas normal o como Presagio (721.3). Como Presagio solo cuenta lo del recuadro pequeño (721.3b)."),
			detalles("Es una sola carta (721.2c), y fuera de la pila solo tiene sus características normales (721.4)."),
			ojo("Si la contrarrestan, o no se resuelve porque sus objetivos son ilegales, va al cementerio en vez de barajarse (ruling oficial)."),
		},
		Alias:        []string{"presagio", "omen"},
		Relacionadas: []string{"aventura"},
	},
	{
		ID: "contador-de-aturdimiento", Tipo: Concepto, Nombre: "Contador de aturdimiento", Ingles: "Stun counter", Reglas: "122.1d",
		Impreso: "… pon tres contadores de aturdimiento sobre ella y roba tres cartas. (Si un permanente con un contador de aturdimiento fuera a enderezarse, en vez de eso, remueve uno de esos contadores de él.)", Carta: "Caparatormentas vagante (TDM)",
		Secciones: []Seccion{
			queEs("Si un permanente con contadores de aturdimiento fuera a enderezarse, en vez de eso le quitas uno de esos contadores (122.1d)."),
			comoFunciona("Cada contador le cuesta un enderezamiento. Normalmente tus permanentes se enderezan en tu paso de enderezar (502.3)."),
			detalles("No impide nada más: si el permanente está enderezado, puede atacar o bloquear como siempre (122.1d, 508.1a)."),
			ojo("Con tres contadores, se queda girado tres pasos de enderezar seguidos. Ver escenario E52."),
		},
		Alias: []string{"aturdimiento", "contador de aturdimiento", "aturdida", "stun", "stun counter"},
	},
	{
		ID: "contador-de-consumacion", Tipo: Concepto, Nombre: "Contador de consumación", Ingles: "Finality counter", Reglas: "122.1h",
		Impreso: "(Si una criatura con un contador de consumación sobre ella fuera a morir, en vez de eso, exíliala.)", Carta: "Almirante Azófar, la Inhundible (LCC)",
		Secciones: []Seccion{
			queEs("Si un permanente con un contador de consumación fuera a ir al cementerio desde el campo de batalla, se exilia en su lugar (122.1h)."),
			detalles("Como no llega al cementerio, no muere: morir es ir al cementerio desde el campo de batalla (700.4)."),
			ojo("Solo cambia el cementerio por el exilio. Si vuelve a la mano, el contador no hace nada (122.1h)."),
		},
		Alias:        []string{"consumación", "contador de consumación", "finality", "finality counter"},
		Relacionadas: []string{"morir", "exiliar"},
	},
	{
		ID: "aterrizador", Tipo: Concepto, Nombre: "Aterrizador", Ingles: "Lander", Reglas: "111.10u",
		Articulo: "Mecánicas de El Confín de la Eternidad",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto incolora. Pagas {2}, la giras y la sacrificas para buscar en tu biblioteca una carta de tierra básica, ponerla en el campo de batalla girada y barajar (111.10u)."),
			detalles("Es un artefacto, no una criatura: puedes usarla el turno en que la creas (302.6)."),
		},
		Alias:        []string{"aterrizador", "lander"},
		Relacionadas: []string{"tesoro", "comida", "ficha"},
	},
	{
		ID: "mutageno", Tipo: Concepto, Nombre: "Mutágeno", Ingles: "Mutagen", Reglas: "111.10v",
		Impreso: `Cuando esta criatura entre, crea una ficha de Mutágeno. (Es un artefacto con "{1}, {T}, sacrificar esta ficha: Pon un contador +1/+1 sobre la criatura objetivo. Activa esto solo como un conjuro".)`, Carta: "Comando crustáceo (TMT)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto incolora. Pagas {1}, la giras y la sacrificas para poner un contador +1/+1 sobre una criatura objetivo, solo como un conjuro (111.10v)."),
			detalles("Es un artefacto, no una criatura: puedes usarla el turno en que la creas (302.6)."),
		},
		Alias:        []string{"mutágeno", "mutagen"},
		Relacionadas: []string{"tesoro", "aterrizador", "ficha"},
	},

	// ===================== DRAFT (sobre todo Magic Tournament Rules) =====================
	{
		ID: "booster-draft", Tipo: Draft, Nombre: "Booster Draft", Ingles: "Booster Draft", Reglas: "MTR 7.7, MTR Apéndice B, Glosario",
		Habitual: true, Nota: "Es el nombre que usa Wizards en su web en español; para coger una carta se dice «elegir» o «picar».",
		Secciones: []Seccion{
			queEs("Un formato en el que cada jugador elige cartas de sobres una a una y construye su mazo solo con ellas y tierras básicas (Glosario)."),
			comoFunciona("Cada jugador abre su sobre, quita las fichas, las cartas de reglas y lo que no sea del juego, y cuenta las cartas boca abajo. Elige una, la pone boca abajo en su montón y pasa el resto a la izquierda; una vez en su montón, ya no puede devolverla (MTR 7.7). El segundo sobre se pasa a la derecha y el tercero otra vez a la izquierda (MTR 7.7). Se recomiendan 3 sobres por jugador (MTR 7.2)."),
			detalles("No puedes enseñar lo que has elegido ni lo que queda en el sobre, ni decir a otros qué quieres que cojan, aunque las cartas de dos caras sí se pueden enseñar (MTR 7.7). Entre sobre y sobre hay un rato para revisar lo elegido (MTR 7.7). En torneo hay tiempo por elección: 40 segundos con 14 cartas, y menos según quedan; después hay 25 minutos para construir el mazo (MTR Apéndice B)."),
			ojo(ojoTorneo + " Ver escenario E68."),
		},
		Alias:        []string{"booster draft", "draft", "sobre", "sobres", "picar", "pick", "pasar", "izquierda", "derecha"},
		Relacionadas: []string{"mazo-de-draft", "banquillo"},
	},
	{
		ID: "mazo-de-draft", Tipo: Draft, Nombre: "Mazo de draft", Ingles: "Limited deck", Reglas: "100.2b, MTR 7.1, MTR 7.2",
		Habitual: true,
		Secciones: []Seccion{
			queEs("El mazo que construyes con las cartas que has elegido y tierras básicas (100.2b)."),
			comoFunciona("Mínimo 40 cartas y sin máximo (100.2b, MTR 7.1). Puedes poner tantas copias de una carta como hayas elegido: no hay límite de cuatro (100.2b, MTR 7.1). Puedes añadir todas las Llanuras, Islas, Pantanos, Montañas y Bosques que quieras, pero no básicas nevadas ni Wastes, y solo cartas de tu montón (MTR 7.2)."),
			ojo("Las 60 cartas y el máximo de cuatro copias son de construido, no de draft (100.2a). " + ojoTorneo + " Ver escenario E65."),
		},
		Alias:        []string{"mazo", "40 cartas", "limited", "limitado", "tierras básicas", "copias"},
		Relacionadas: []string{"banquillo", "booster-draft"},
	},
	{
		ID: "banquillo", Tipo: Draft, Nombre: "Banquillo", Ingles: "Sideboard", Reglas: "100.4b, MTR 3.16, MTR 7.3",
		Habitual: true,
		Secciones: []Seccion{
			queEs("En draft, todas las cartas que elegiste y no están en tu mazo (100.4b, MTR 7.1)."),
			comoFunciona("Entre una partida y otra del mismo enfrentamiento puedes cambiar cartas del mazo por cartas del banquillo, y no tiene que ser una por una (100.4, MTR 3.16). Durante la partida puedes mirar tu banquillo, siempre bien separado del resto (MTR 3.16)."),
			detalles("En torneo, el mazo vuelve a como estaba antes de cada enfrentamiento (MTR 3.16). En torneos de nivel Regular sin listas de mazo se permite la «construcción continua»: mantener los cambios de un enfrentamiento a otro (MTR 7.3)."),
			ojo("El mazo tiene que seguir teniendo 40 cartas o más (100.2b). " + ojoTorneo + " Ver escenario E66."),
		},
		Alias:        []string{"banquillo", "sideboard", "cambiar cartas"},
		Relacionadas: []string{"mazo-de-draft", "enfrentamiento"},
	},
	{
		ID: "enfrentamiento", Tipo: Draft, Nombre: "Enfrentamiento al mejor de tres", Ingles: "Match", Reglas: "MTR 2.1, MTR 2.2, 103.1, 103.8a",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Una serie de partidas contra el mismo rival que acaba cuando alguien gana dos (MTR 2.1, Glosario)."),
			comoFunciona("En la primera partida se sortea quién elige empezar o no; en las siguientes elige quien perdió la anterior, y puede decidir después de cambiar su banquillo (103.1, MTR 2.2). Quien empieza no roba en su primer turno (103.8a). Antes de cada partida: cambios de banquillo, barajar, dejar que el rival baraje tu mazo, robar siete y los mulligans (MTR 2.3)."),
			detalles("Las partidas empatadas no cuentan (MTR 2.1). Tras un empate, elige el mismo jugador que eligió en esa partida (103.1, MTR 2.2)."),
			ojo("Quien elige debe decirlo antes de mirar su mano; si no dice nada, empieza él (MTR 2.2). " + ojoTorneo + " Ver escenario E67."),
		},
		Alias:        []string{"enfrentamiento", "match", "mejor de tres", "bo3", "quién empieza", "play", "draw"},
		Relacionadas: []string{"mulligan", "banquillo"},
	},
	{
		ID: "texto-oracle", Tipo: Draft, Nombre: "Texto Oracle", Ingles: "Oracle text", Reglas: "108.1, MTR 3.6",
		Habitual: true,
		Secciones: []Seccion{
			queEs("El texto oficial y actualizado de cada carta, que se consulta en Gatherer, la base de datos de Wizards (108.1)."),
			comoFunciona("Si lo impreso en tu carta no coincide con el Oracle, por una errata, una traducción o porque la carta es antigua, manda el Oracle (108.1, MTR 3.6)."),
			detalles("El nombre que cuenta de una carta es siempre el inglés, aunque esté impresa en otro idioma (201.2)."),
			ojo("En torneo, la última palabra la tiene el juez principal (MTR 3.6). " + ojoTorneo + " Ver escenario E69."),
		},
		Alias: []string{"oracle", "texto oficial", "errata", "traducción", "gatherer"},
	},

	// ===================== ESCENARIOS =====================
	{
		ID: "e1", Tipo: Escenario, Nombre: "Mi criatura con toque mortal y arrolla es bloqueada por una 1/5. ¿Cuánto daño tengo que asignarle?",
		Secciones: []Seccion{
			solucion("Basta con **1**. El resto puede ir al jugador (o al planeswalker o batalla) al que ataca."),
			porQue("Con arrolla hay que asignar daño letal a los bloqueadores antes de pasar el sobrante (702.19b), y con toque mortal cualquier daño de combate distinto de cero cuenta como letal a esos efectos (702.2c)."),
		},
		Relacionadas: []string{"toque-mortal", "arrolla", "dano-letal"},
	},
	{
		ID: "e2", Tipo: Escenario, Nombre: "Mi 2/2 con daña primero bloquea a una 2/2 normal. ¿Mueren las dos?",
		Secciones: []Seccion{
			solucion("No, **solo muere la del rival**. La tuya hace su daño en un paso anterior y la otra muere antes de poder hacer el suyo."),
			porQue("En el primer paso de daño solo hacen daño las criaturas con daña primero o daña dos veces (702.7b). Antes del siguiente paso, la 2/2 del rival tiene daño letal y se destruye como acción basada en estado (704.3, 704.5g)."),
		},
		Relacionadas: []string{"dana-primero", "acciones-basadas-en-estado"},
	},
	{
		ID: "e3", Tipo: Escenario, Nombre: "Mi 3/3 con daña dos veces es bloqueada por una 4/4. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("**Mueren las dos.** En el primer paso tu criatura hace 3, que no basta. En el segundo vuelve a hacer 3, ya son 6, y a la vez la 4/4 hace sus 4 a la tuya."),
			porQue("Daña dos veces hace daño en el paso extra y en el normal (702.4b). En el paso normal hacen daño a la vez las criaturas sin daña primero y las que dañan dos veces (702.4b)."),
		},
		Relacionadas: []string{"dana-dos-veces", "dana-primero"},
	},
	{
		ID: "e4", Tipo: Escenario, Nombre: "Le doy −3/−3 a una 3/3 indestructible. ¿Sobrevive?",
		Secciones: []Seccion{
			solucion("**No, va al cementerio.**"),
			porQue("Indestructible solo impide ser destruida (702.12b). Con resistencia 0, la criatura va al cementerio por una acción basada en estado que no es destruir (704.5f, 701.8b)."),
		},
		Relacionadas: []string{"indestructible", "acciones-basadas-en-estado", "destruir"},
	},
	{
		ID: "e5", Tipo: Escenario, Nombre: "Mi criatura con toque mortal hace daño a una criatura indestructible. ¿Muere?",
		Secciones: []Seccion{
			solucion("**No.**"),
			porQue("El toque mortal destruye la criatura que recibe el daño (702.2b, 704.5h), y una indestructible no puede ser destruida (702.12b)."),
		},
		Relacionadas: []string{"toque-mortal", "indestructible"},
	},
	{
		ID: "e6", Tipo: Escenario, Nombre: "Mi criatura tiene protección contra rojo. ¿Qué le puede hacer el rival con cartas rojas?",
		Secciones: []Seccion{
			solucion("No puede hacerla objetivo con hechizos rojos ni con habilidades de fuentes rojas, no puede anexarle Auras ni Equipos rojos, el daño rojo se previene y, si ataca, no la pueden bloquear criaturas rojas. **Pero un efecto rojo que no hace objetivo ni daño, como «destruye todas las criaturas», sí le afecta.**"),
			porQue("La protección solo impide esas cosas (702.16b–f)."),
		},
		Relacionadas: []string{"proteccion"},
	},
	{
		ID: "e7", Tipo: Escenario, Nombre: "El rival lanza un hechizo para destruir mi criatura con rebatir {2}. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Se dispara rebatir. Cuando se resuelve, el rival elige si paga {2}: si no paga (o no puede), su hechizo se contrarresta."),
			porQue("Rebatir es una habilidad disparada que contrarresta el hechizo o habilidad del oponente que la hace objetivo, salvo que pague el coste (702.21a). Tus propios hechizos no lo disparan."),
		},
		Relacionadas: []string{"rebatir", "contrarrestar", "objetivo"},
	},
	{
		ID: "e8", Tipo: Escenario, Nombre: "¿Puedo hacer objetivo de mi propio hechizo a mi criatura con antimaleficio?",
		Secciones: []Seccion{
			solucion("**Sí.** Antimaleficio solo impide que la hagan objetivo los oponentes."),
			porQue("Antimaleficio impide ser objetivo de hechizos y habilidades que controlan tus oponentes (702.11b)."),
		},
		Relacionadas: []string{"antimaleficio", "objetivo"},
	},
	{
		ID: "e9", Tipo: Escenario, Nombre: "Lanzo un truco de combate sobre mi criatura y el rival la destruye en respuesta. ¿Qué pasa con mi truco?",
		Secciones: []Seccion{
			solucion("**No hace nada** y va al cementerio. El maná gastado se pierde."),
			porQue("Al resolverse se comprueba si los objetivos siguen siendo legales. Si ya no lo es ninguno, el hechizo no se resuelve y se va al cementerio (608.2b). Si tenía varios objetivos y solo algunos son ilegales, se resuelve para los que siguen siendo legales (608.2b)."),
		},
		Relacionadas: []string{"objetivo", "pila"},
	},
	{
		ID: "e10", Tipo: Escenario, Nombre: "Acabo de jugar una criatura. ¿Puede atacar? ¿Y bloquear?",
		Secciones: []Seccion{
			solucion("**Atacar no** (ni usar habilidades con {T}) hasta tu próximo turno, salvo que tenga prisa. **Bloquear sí.**"),
			porQue("El mareo de invocación solo impide atacar y usar habilidades con {T} o {Q} (302.6). Prisa lo ignora (702.10b, 702.10c)."),
		},
		Relacionadas: []string{"mareo-de-invocacion", "prisa"},
	},
	{
		ID: "e11", Tipo: Escenario, Nombre: "Giro tierras en mi primera fase principal para usar el maná en combate. ¿Me lo puedo guardar?",
		Secciones: []Seccion{
			solucion("**No.** El maná que no gastas se pierde al terminar cada paso y cada fase."),
			porQue("Al final de cada paso y fase se vacía el maná no gastado (500.5)."),
		},
		Relacionadas: []string{"prioridad"},
	},
	{
		ID: "e12", Tipo: Escenario, Nombre: "Juego una segunda copia de mi criatura legendaria. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Eliges con cuál te quedas y la otra va al cementerio (cuenta como que muere). Indestructible no lo evita."),
			porQue("Regla de legendarios (704.5j). No es destruir (701.8b). Ir del campo al cementerio es «morir» (700.4)."),
		},
		Relacionadas: []string{"regla-de-legendarios", "morir", "acciones-basadas-en-estado"},
	},
	{
		ID: "e13", Tipo: Escenario, Nombre: "El rival ataca con una criatura que vuela y tiene amenaza. Tengo una criatura con alcance. ¿Puedo bloquearla?",
		Secciones: []Seccion{
			solucion("**Solo si bloqueas con dos o más criaturas, y todas deben volar o tener alcance.** Con una sola, no."),
			porQue("Amenaza exige dos o más bloqueadoras (702.111b) y vuela exige que cada bloqueadora vuele o tenga alcance (702.9b). Al declarar bloqueadoras hay que cumplir todas las restricciones (509.1b)."),
		},
		Relacionadas: []string{"amenaza", "vuela", "alcance"},
	},
	{
		ID: "e14", Tipo: Escenario, Nombre: "Mi criatura con arrolla y toque mortal lucha contra otra. ¿Influye el arrolla? ¿Y el toque mortal?",
		Secciones: []Seccion{
			solucion("El arrolla **no** influye, porque luchar no es combate. El toque mortal **sí**: si hace daño a la otra criatura, la destruye."),
			porQue("El daño de luchar no es daño de combate (701.14d), y arrolla solo funciona con daño de combate al atacar (702.19a). Toque mortal se aplica a cualquier daño (702.2b)."),
		},
		Relacionadas: []string{"luchar", "arrolla", "toque-mortal"},
	},

	// --- Tanda 2 (v1.23.0) ---
	{
		ID: "e15", Tipo: Escenario, Nombre: "Acabo de jugar una criatura. ¿Puedo girarla para pertrechar mi Astronave?",
		Secciones: []Seccion{
			solucion("**Sí.** El mareo de invocación no lo impide."),
			porQue("El mareo solo impide atacar y activar habilidades de la propia criatura con {T} o {Q} en su coste (302.6). Pertrechar es una habilidad de la Astronave y su coste es girar otra criatura (702.184a)."),
		},
		Relacionadas: []string{"pertrechar", "mareo-de-invocacion"},
	},
	{
		ID: "e16", Tipo: Escenario, Nombre: "Mi Astronave llega este turno a 6+ y pasa a ser una criatura. La tengo desde el turno pasado. ¿Puede atacar?",
		Secciones: []Seccion{
			solucion("**Sí.** Lo que cuenta es desde cuándo la controlas, no desde cuándo es una criatura."),
			porQue("Una criatura puede atacar si la controlas de forma continua desde el comienzo de tu turno (302.6). Con N o más contadores de carga es una criatura además de sus otros tipos (722.2b)."),
		},
		Relacionadas: []string{"pertrechar", "mareo-de-invocacion"},
	},
	{
		ID: "e17", Tipo: Escenario, Nombre: "¿Puedo pertrechar varias veces en el mismo turno?",
		Secciones: []Seccion{
			solucion("**Sí**, girando cada vez una criatura distinta que esté enderezada. Los contadores se suman."),
			porQue("Pertrechar no tiene límite por turno: solo exige girar otra criatura enderezada y hacerlo como un conjuro (702.184a, 602.5d). Se puede activar tenga los contadores que tenga (722.4)."),
		},
		Relacionadas: []string{"pertrechar"},
	},
	{
		ID: "e18", Tipo: Escenario, Nombre: "Lanzo un conjuro con transpórteme desde mi cementerio y me lo contrarrestan. ¿Vuelve al cementerio?",
		Secciones: []Seccion{
			solucion("**No, se exilia.** Y la criatura que devolviste a tu mano se queda en tu mano."),
			porQue("Si pagaste el coste de transpórteme, la carta se exilia en vez de ir a cualquier otro sitio cuando sale de la pila (702.196a). Devolver la criatura era parte del coste, y lo pagado no se recupera (701.6b)."),
		},
		Relacionadas: []string{"transporteme", "contrarrestar"},
	},
	{
		ID: "e19", Tipo: Escenario, Nombre: "¿Puedo lanzar en el turno del rival un conjuro con retrospectiva o transpórteme?",
		Secciones: []Seccion{
			solucion("**No.** Se lanza desde el cementerio, pero en el momento normal de su tipo: un conjuro, solo en tu fase principal con la pila vacía. Un instantáneo, sí, cuando quieras."),
			porQue("Retrospectiva y transpórteme solo cambian desde dónde se lanza y qué cuesta (702.34a, 702.196a). Cuándo se puede lanzar lo marcan las reglas normales (117.1a)."),
		},
		Relacionadas: []string{"retrospectiva", "transporteme"},
	},
	{
		ID: "e20", Tipo: Escenario, Nombre: "Tengo una criatura con destreza y me contrarrestan el instantáneo que lancé. ¿Recibe el +1/+1?",
		Secciones: []Seccion{
			solucion("**Sí.** Destreza se dispara al lanzar el hechizo, así que el +1/+1 llega aunque el hechizo no se resuelva."),
			porQue("Destreza se dispara cuando lanzas un hechizo que no es de criatura (702.108a), y eso ocurre en cuanto el hechizo queda lanzado, antes de que nadie pueda responder (601.2i)."),
		},
		Relacionadas: []string{"destreza", "contrarrestar"},
	},
	{
		ID: "e21", Tipo: Escenario, Nombre: "Mi carta dice «siempre que actives una habilidad de ciclo». ¿Cuenta el ciclo de tierras básicas?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Las variantes «ciclo de [tipo]» son habilidades de ciclo y sus costes son costes de ciclo (702.29f)."),
		},
		Relacionadas: []string{"ciclo"},
	},
	{
		ID: "e22", Tipo: Escenario, Nombre: "Enrolo 2 Trasgos sin tener un Ejército. ¿La ficha 0/0 muere antes de recibir los contadores?",
		Secciones: []Seccion{
			solucion("**No.** La ficha se crea y recibe los dos contadores en el mismo efecto: acaba siendo una 2/2."),
			porQue("Enrolar crea la ficha y le pone los contadores en un solo proceso (701.47a). Las acciones basadas en estado, que son las que mandan una 0/0 al cementerio, solo se comprueban cuando alguien fuera a recibir prioridad (704.3, 704.5f)."),
		},
		Relacionadas: []string{"enrolar", "acciones-basadas-en-estado"},
	},
	{
		ID: "e23", Tipo: Escenario, Nombre: "Ya tengo un Ejército y enrolo Trasgos. ¿Creo otro Ejército?",
		Secciones: []Seccion{
			solucion("**No.** Los contadores van al Ejército que ya tienes, que, si no era Trasgo, pasa a serlo también."),
			porQue("La ficha solo se crea si no controlas ningún Ejército. Si controlas uno, recibe los contadores y se le añade el tipo (701.47a)."),
		},
		Relacionadas: []string{"enrolar"},
	},
	{
		ID: "e24", Tipo: Escenario, Nombre: "Acabo de crear la ficha de Jace. ¿Puedo usar ya su habilidad?",
		Secciones: []Seccion{
			solucion("**Sí, si estás en tu fase principal con la pila vacía**: los planeswalkers no tienen mareo de invocación. Si la creaste en el turno del rival, espera a tu fase principal."),
			porQue("Una habilidad de lealtad se activa en tu fase principal, con la pila vacía y solo una por turno en cada planeswalker (606.3). El mareo de invocación solo afecta a criaturas (302.6)."),
		},
		Relacionadas: []string{"empoderar-a-jace", "mareo-de-invocacion"},
	},
	{
		ID: "e25", Tipo: Escenario, Nombre: "Mi criatura preparada muere sin que haya lanzado su hechizo. ¿Puedo lanzarlo después?",
		Secciones: []Seccion{
			solucion("**No.** La copia solo espera en el exilio mientras la criatura siga en el campo de batalla y preparada. Si no, desaparece."),
			porQue("La copia permanece en el exilio solo mientras el permanente siga preparado en el campo de batalla (723.3c). Después se aplica la regla general: una copia de un hechizo fuera de la pila deja de existir (704.5e)."),
		},
		Relacionadas: []string{"preparada"},
	},
	{
		ID: "e26", Tipo: Escenario, Nombre: "Lanzo la copia del hechizo de mi criatura preparada. ¿Dispara la destreza de mis criaturas?",
		Secciones: []Seccion{
			solucion("**Sí.** Lanzar la copia es lanzar un hechizo, y en FRA esos hechizos son conjuros o instantáneos, no criaturas."),
			porQue("La copia se lanza (723.3c), y destreza se dispara cada vez que lanzas un hechizo que no es de criatura (702.108a)."),
		},
		Relacionadas: []string{"preparada", "destreza"},
	},
	{
		ID: "e27", Tipo: Escenario, Nombre: "Ya tengo una historia sempiterna y pierdo dos de mis artefactos. ¿La pierdo?",
		Secciones: []Seccion{
			solucion("**No.** Es para el resto de la partida."),
			porQue("Historiado te da la historia sempiterna «durante el resto del juego» (702.195a), y es una marca del jugador (702.195b)."),
		},
		Relacionadas: []string{"historiado"},
	},
	{
		ID: "e28", Tipo: Escenario, Nombre: "Asimilo una criatura del rival. ¿Puede atacar este turno? Y si muere, ¿a qué cementerio va?",
		Secciones: []Seccion{
			solucion("**No puede atacar este turno** (salvo que tenga prisa), porque acabas de ganar su control. Si muere, va **al cementerio del rival**, su propietario."),
			porQue("Asimilar te da su control (701.72a), y una criatura no puede atacar si no la controlas desde el comienzo de tu turno (302.6). Todo va al cementerio de su propietario (400.3)."),
		},
		Relacionadas: []string{"asimilar", "mareo-de-invocacion", "prisa"},
	},
	{
		ID: "e29", Tipo: Escenario, Nombre: "Lanzo un hechizo modal y elijo dos modos. ¿Me enfrento a dos dilemas?",
		Secciones: []Seccion{
			solucion("**No, a uno.** Cuenta cada hechizo o habilidad en el que eliges modos, no cada modo."),
			porQue("Te enfrentas a un dilema cuando eliges uno o más modos para un hechizo o habilidad (700.17)."),
		},
		Relacionadas: []string{"dilema"},
	},
	{
		ID: "e30", Tipo: Escenario, Nombre: "Alisto y descarto una tierra. ¿Creo el Soldado?",
		Secciones: []Seccion{
			solucion("**No.** La ficha solo se crea si descartas una carta que no sea tierra. Puedes descartar la carta que acabas de robar."),
			porQue("Alistar es robar y luego descartar una carta, y solo si la descartada no es tierra creas la ficha (701.70a)."),
		},
		Relacionadas: []string{"alistar"},
	},
	{
		ID: "e31", Tipo: Escenario, Nombre: "Tengo dos Islas básicas y un Bosque. ¿Cuántas tierras con nombre distinto cuento para mundos desconocidos?",
		Secciones: []Seccion{
			solucion("**Dos.** Las dos Islas tienen el mismo nombre y cuentan una vez."),
			porQue("Dos objetos tienen el mismo nombre si comparten alguno (201.2a). El nombre que cuenta es el inglés, aunque la carta esté en otro idioma (201.2)."),
		},
		Relacionadas: []string{"mundos-desconocidos"},
	},
	{
		ID: "e32", Tipo: Escenario, Nombre: "Controlo una criatura que es Humano y Soldado, otra que es Humano y Oficial, y una criatura Borg. ¿Cuánto vale X en federación?",
		Secciones: []Seccion{
			solucion("**3**: Humano, Soldado y Oficial. Humano cuenta una sola vez y la criatura Borg no cuenta."),
			porQue("Federación no tiene reglas propias (207.2c). Las cartas cuentan los «tipos de criatura entre las criaturas que no sean Borg», y cada tipo distinto suma una vez (ruling oficial)."),
		},
		Relacionadas: []string{"federacion"},
	},
	{
		ID: "e33", Tipo: Escenario, Nombre: "¿Puedo usar un Tesoro el mismo turno en que lo creo?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("El mareo de invocación solo afecta a criaturas (302.6), y el Tesoro es un artefacto (111.10a)."),
		},
		Relacionadas: []string{"tesoro", "mareo-de-invocacion"},
	},
	{
		ID: "e34", Tipo: Escenario, Nombre: "¿Puedo girar para convocar una criatura que acabo de jugar? ¿Y una que está atacando?",
		Secciones: []Seccion{
			solucion("**Sí a las dos.** Y la que está atacando sigue en el combate y hace su daño."),
			porQue("Convocar te deja girar criaturas tuyas enderezadas para pagar el hechizo (702.51a); no es una habilidad con {T} de la criatura, así que el mareo no lo impide (302.6). Girar una criatura que ya ataca no la saca del combate ni evita su daño (506.4b)."),
		},
		Relacionadas: []string{"convocar", "mareo-de-invocacion"},
	},
	{
		ID: "e35", Tipo: Escenario, Nombre: "Acabo de jugar una criatura. ¿Puedo tripular con ella? ¿Y puede atacar el Vehículo?",
		Secciones: []Seccion{
			solucion("**Sí puedes tripular** con ella. El Vehículo puede atacar si lo controlas desde el comienzo de tu turno, aunque acabe de convertirse en criatura."),
			porQue("El coste de tripular es girar otras criaturas tuyas, no una habilidad con {T} de esas criaturas (702.122a, 302.6). Para atacar, lo que cuenta es desde cuándo controlas el Vehículo (302.6, ruling oficial)."),
		},
		Relacionadas: []string{"tripular", "mareo-de-invocacion"},
	},
	{
		ID: "e36", Tipo: Escenario, Nombre: "Duplico la fuerza de mi 3/3 y después le doy +2/+0. ¿Tiene fuerza 10 u 8?",
		Secciones: []Seccion{
			solucion("**8.** Duplicar le dio +3/+0 (se queda en 6) y el +2/+0 posterior no se duplica."),
			porQue("Duplicar la fuerza da +X/+0, con X igual a la fuerza en el momento de duplicarla (701.10b). No fija la fuerza: es una modificación más que se suma a las otras (701.10a, 613.4c)."),
		},
		Relacionadas: []string{"duplicar"},
	},
	{
		ID: "e37", Tipo: Escenario, Nombre: "Ofrezco el regalo y me contrarrestan el hechizo. ¿El rival recibe el regalo?",
		Secciones: []Seccion{
			solucion("**No.** Si el hechizo no se resuelve, no hay regalo."),
			porQue("En un instantáneo o conjuro, el regalo se entrega al resolverse; si el hechizo es contrarrestado o sale de la pila sin resolverse, no ocurre (702.174j)."),
		},
		Relacionadas: []string{"regalar", "contrarrestar"},
	},

	// --- Tanda 3 (v1.24.0): mecánicas de 2025-2026 (E38–E53), mesa (E54–E64), draft (E65–E69) y E70–E71 ---
	{
		ID: "e38", Tipo: Escenario, Nombre: "Mi velocidad es 2 y en mi turno el rival pierde vidas dos veces. ¿Sube a 4?",
		Secciones: []Seccion{
			solucion("**No**, sube a 3. Solo sube una vez por turno."),
			porQue("La habilidad que sube la velocidad se dispara solo una vez cada turno, y solo en tu turno (702.179d)."),
		},
		Relacionadas: []string{"enciende-el-motor"},
	},
	{
		ID: "e39", Tipo: Escenario, Nombre: "Armonizo un hechizo de coste {5}{R}{R} girando una criatura 4/4. ¿Cuánto pago?",
		Secciones: []Seccion{
			solucion("**{1}{R}{R}.**"),
			porQue("Girar la criatura rebaja tanto maná genérico como fuerza tenga (702.180a), pero nunca el de color (ruling oficial). Con una 7/7 pagarías {R}{R}, porque solo hay 5 genéricos que rebajar."),
		},
		Relacionadas: []string{"armonizar"},
	},
	{
		ID: "e40", Tipo: Escenario, Nombre: "Mis fichas de movilizar entran atacando. ¿Disparan mis habilidades de «siempre que … ataque»?",
		Secciones: []Seccion{
			solucion("**No.**"),
			porQue("Una criatura que entra atacando está atacando, pero para las habilidades disparadas nunca «atacó» (508.4). Con infiltración pasa lo mismo (ruling oficial)."),
		},
		Relacionadas: []string{"movilizar", "infiltracion"},
	},
	{
		ID: "e41", Tipo: Escenario, Nombre: "¿Cuándo puedo usar infiltración, y a quién ataca lo que entra?",
		Secciones: []Seccion{
			solucion("En tu paso de declarar bloqueadoras, cuando ya se han decidido los bloqueos. Ataca a lo mismo que la criatura que devolviste y entra sin bloquear, así que hace su daño."),
			porQue("Se usa cuando podrías lanzar un instantáneo en tu paso de declarar bloqueadoras, devolviendo una atacante no bloqueada (702.190a). El permanente entra girado y atacando a lo mismo que la devuelta (702.190b), y lo que entra atacando en ese paso entra sin bloquear (506.3d)."),
		},
		Relacionadas: []string{"infiltracion"},
	},
	{
		ID: "e42", Tipo: Escenario, Nombre: "Lanzo una criatura pagando su coste de teletransportar. ¿Cuándo vuelve y cuánto me cuesta?",
		Secciones: []Seccion{
			solucion("Se exilia al comienzo del siguiente paso final. Desde el turno siguiente puedes lanzarla desde el exilio pagando su **coste de maná normal**."),
			porQue("Así lo dice teletransportar, y el coste de teletransportar solo se paga al lanzarla desde la mano (702.185a). Si muere antes del paso final, se queda en el cementerio y no vuelve (ruling oficial)."),
		},
		Relacionadas: []string{"teletransportar"},
	},
	{
		ID: "e43", Tipo: Escenario, Nombre: "El rival me hace descartar una criatura con altercado en su turno. ¿Puedo lanzarla?",
		Secciones: []Seccion{
			solucion("**No**, salvo que tenga destello. Un instantáneo con altercado sí podrías lanzarlo."),
			porQue("Altercado solo deja lanzarla el mismo turno en que la descartaste (702.187b), respetando el momento normal de su tipo (ruling oficial). Una criatura sin destello solo se lanza en tu fase principal con la pila vacía (117.1a), y al acabar ese turno el permiso se pierde."),
		},
		Relacionadas: []string{"altercado", "destello"},
	},
	{
		ID: "e44", Tipo: Escenario, Nombre: "¿Puedo usar el maná de controlar el fuego después del combate?",
		Secciones: []Seccion{
			solucion("**No.** Sirve durante todo el combate, incluso después del daño, pero se pierde al pasar a la segunda fase principal."),
			porQue("Ese maná no se pierde al acabar los pasos hasta el final del combate (702.189a, ruling oficial). Cualquier otro maná se pierde al terminar cada paso y cada fase (106.4)."),
		},
		Relacionadas: []string{"controlar-el-fuego"},
	},
	{
		ID: "e45", Tipo: Escenario, Nombre: "La tierra que animé con controlar la tierra muere en combate. ¿La pierdo?",
		Secciones: []Seccion{
			solucion("**No.** Vuelve al campo de batalla girada, como una tierra normal."),
			porQue("Cuando muere o es exiliada vuelve girada bajo tu control (701.66a). Es un objeto nuevo, así que ya no es una criatura (400.7). Si fuera a la mano, en cambio, no volvería (ruling oficial)."),
		},
		Relacionadas: []string{"controlar-la-tierra", "morir"},
	},
	{
		ID: "e46", Tipo: Escenario, Nombre: "Controlo el aire en torno a una ficha del rival. ¿Puede volver a lanzarla por {2}?",
		Secciones: []Seccion{
			solucion("**No.** La ficha deja de existir."),
			porQue("Controlar el aire solo deja lanzar las cartas exiliadas (701.65a), y una ficha que sale del campo de batalla deja de existir (111.7, ruling oficial)."),
		},
		Relacionadas: []string{"controlar-el-aire", "ficha"},
	},
	{
		ID: "e47", Tipo: Escenario, Nombre: "Perjudico 2 sobre mi criatura que tiene dos contadores +1/+1. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Se quitan los cuatro contadores y la criatura vuelve a su fuerza y resistencia de base."),
			porQue("Perjudicar pone contadores −1/−1 sobre una criatura tuya (701.68a). Si un permanente tiene contadores +1/+1 y −1/−1, se quitan a pares, uno de cada tipo, hasta que solo queda uno de los dos tipos (704.5q)."),
		},
		Relacionadas: []string{"perjudicar", "acciones-basadas-en-estado"},
	},
	{
		ID: "e48", Tipo: Escenario, Nombre: "Tengo una 1/3 con incrementar y lanzo un hechizo pagando 2 manás. ¿Recibe el contador? ¿Y con otro hechizo igual después?",
		Secciones: []Seccion{
			solucion("El primero **sí**: 2 es más que su fuerza, 1. Queda 2/4, y con el segundo hechizo de 2 manás **no**, porque 2 no es más que 2 ni que 4."),
			porQue("Incrementar pone el contador si el maná gastado es mayor que la fuerza o que la resistencia de la criatura (702.191a)."),
		},
		Relacionadas: []string{"incrementar"},
	},
	{
		ID: "e49", Tipo: Escenario, Nombre: "Mi Agresor atrevido (coste {1}{W}) entró este turno y su habilidad de potenciar cuesta {4}{W}. ¿Cuánto pago?",
		Secciones: []Seccion{
			solucion("**{3}.** Si no hubiera entrado este turno, pagarías {4}{W}."),
			porQue("Si el permanente entró este turno, el coste baja tanto como su coste de maná (702.193a): el {1} rebaja genérico y el {W} rebaja el {W} (702.193b). Y solo puedes activarla una vez (702.193a)."),
		},
		Relacionadas: []string{"potenciar"},
	},
	{
		ID: "e50", Tipo: Escenario, Nombre: "Una carta me pide «contempla un Trasgo y exílialo». ¿Vale mi criatura con cambiaformas que tengo en la mano?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Contemplar es mostrar una carta de tu mano o elegir un permanente tuyo con esa característica (701.4a). Cambiaformas hace que la carta sea de todos los tipos de criatura en todas las zonas, también en la mano (702.73a). La frase es de Amparo de los raros (ECL)."),
		},
		Relacionadas: []string{"cambiaformas", "contemplar"},
	},
	{
		ID: "e51", Tipo: Escenario, Nombre: "Lanzo la Aventura de mi carta y me la contrarrestan. ¿Puedo lanzar la criatura después?",
		Secciones: []Seccion{
			solucion("**No.** La carta va al cementerio."),
			porQue("Solo se exilia, y puedes jugarla después, si la Aventura se resuelve (716.3d). Un hechizo contrarrestado va al cementerio de su propietario (701.6a). Con un Presagio pasa lo mismo: contrarrestado, no se baraja (ruling oficial)."),
		},
		Relacionadas: []string{"aventura", "presagio", "contrarrestar"},
	},
	{
		ID: "e52", Tipo: Escenario, Nombre: "El rival pone un contador de aturdimiento sobre mi criatura girada. ¿Cuándo se endereza?",
		Secciones: []Seccion{
			solucion("En tu siguiente paso de enderezar **no** se endereza: en vez de eso le quitas el contador. Se endereza en el paso de enderezar siguiente."),
			porQue("Si un permanente con contador de aturdimiento fuera a enderezarse, en vez de eso se le quita uno (122.1d), y tus permanentes se enderezan en tu paso de enderezar (502.3)."),
		},
		Relacionadas: []string{"contador-de-aturdimiento"},
	},
	{
		ID: "e53", Tipo: Escenario, Nombre: "Mi criatura recibió +2/+2 hasta el final del turno y después se transforma. ¿Lo conserva? ¿Puede atacar?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos, si la controlas desde el principio del turno."),
			porQue("Al transformarse no pasa a ser un objeto nuevo y los efectos le siguen afectando (701.27c). Para atacar cuenta desde cuándo controlas el permanente (302.6)."),
		},
		Relacionadas: []string{"transformar", "mareo-de-invocacion"},
	},
	{
		ID: "e54", Tipo: Escenario, Nombre: "Mi 5/5 es bloqueada por una 2/2 y una 4/4. ¿Cómo reparto el daño?",
		Secciones: []Seccion{
			solucion("**Como quieras**: por ejemplo, 2 a la 2/2 y 3 a la 4/4, o 4 a la 4/4 y 1 a la 2/2, o los 5 a una sola."),
			porQue("Una criatura bloqueada por varias reparte su daño entre ellas como decida su controlador (510.1c). Con arrolla, en cambio, tienes que asignar daño letal a todas las bloqueadoras antes de pasarle el sobrante al jugador (702.19b)."),
		},
		Relacionadas: []string{"arrolla", "dano-letal"},
	},
	{
		ID: "e55", Tipo: Escenario, Nombre: "Me bloquea una sola criatura y el rival la sacrifica antes del daño. ¿Mi atacante le hace daño al rival?",
		Secciones: []Seccion{
			solucion("**No**, salvo que tenga arrolla."),
			porQue("Una criatura sigue bloqueada aunque desaparezcan todas sus bloqueadoras (509.1h), y una criatura bloqueada sin bloqueadoras no hace daño de combate (510.1c). Con arrolla, todo su daño va al jugador (702.19d)."),
		},
		Relacionadas: []string{"arrolla", "sacrificar"},
	},
	{
		ID: "e56", Tipo: Escenario, Nombre: "Se disparan a la vez una habilidad mía y una del rival. ¿Cuál se resuelve antes?",
		Secciones: []Seccion{
			solucion("La del jugador que **no** tiene el turno."),
			porQue("El jugador del turno pone primero en la pila todas sus habilidades disparadas, en el orden que quiera, y después el otro jugador pone las suyas (603.3b). Lo último que entra en la pila es lo primero que se resuelve (405.5)."),
		},
		Relacionadas: []string{"pila", "prioridad"},
	},
	{
		ID: "e57", Tipo: Escenario, Nombre: "El rival activa una habilidad de su criatura y yo destruyo la criatura en respuesta. ¿Se anula la habilidad?",
		Secciones: []Seccion{
			solucion("**No.** La habilidad se resuelve igual."),
			porQue("Una vez activada o disparada, la habilidad está en la pila sin depender de su fuente (113.7a). Si necesita datos de la criatura, se usa cómo era la última vez que estuvo en el campo de batalla (113.7a)."),
		},
		Relacionadas: []string{"pila", "destruir"},
	},
	{
		ID: "e58", Tipo: Escenario, Nombre: "Mi hechizo tiene dos objetivos y uno desaparece antes de resolverse. ¿Se resuelve?",
		Secciones: []Seccion{
			solucion("**Sí**, con el objetivo que sigue siendo legal."),
			porQue("Un hechizo solo deja de resolverse si todos sus objetivos son ilegales, y el ilegal no se ve afectado (608.2b). Si desaparecen los dos, no se resuelve (608.2b), como en el escenario E9."),
		},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "e59", Tipo: Escenario, Nombre: "Estoy a 2 vidas. En el combate recibo 3 de daño y, a la vez, mi criatura con vínculo vital hace 4. ¿Pierdo?",
		Secciones: []Seccion{
			solucion("**No.** Te quedas a 3."),
			porQue("Todo el daño de combate se hace a la vez (510.2), y el de vínculo vital te hace ganar vidas en ese mismo momento (120.3f, 702.15b). Si has perdido se mira después, con las acciones basadas en estado (704.3, 704.5a). Ojo: si alguna criatura tiene daña primero, hay dos pasos de daño (510.4) y podrías perder antes de ganar las vidas."),
		},
		Relacionadas: []string{"vinculo-vital", "acciones-basadas-en-estado", "dana-primero"},
	},
	{
		ID: "e60", Tipo: Escenario, Nombre: "Los dos llegamos a 0 vidas a la vez. ¿Quién gana?",
		Secciones: []Seccion{
			solucion("**Nadie**: la partida es un empate."),
			porQue("Con 0 vidas o menos pierdes (704.5a), y si todos los jugadores pierden a la vez la partida es un empate (104.4a). En un enfrentamiento al mejor de tres, esa partida no cuenta (MTR 2.1)."),
		},
		Relacionadas: []string{"acciones-basadas-en-estado", "enfrentamiento"},
	},
	{
		ID: "e61", Tipo: Escenario, Nombre: "Me he quedado sin cartas en la biblioteca. ¿He perdido?",
		Secciones: []Seccion{
			solucion("**Todavía no.** Pierdes cuando tengas que robar y no puedas."),
			porQue("Pierde quien intenta robar de una biblioteca vacía, en cuanto se miran las acciones basadas en estado (121.4, 704.5b)."),
		},
		Relacionadas: []string{"acciones-basadas-en-estado", "moler"},
	},
	{
		ID: "e62", Tipo: Escenario, Nombre: "Mi 3/3 recibió 2 de daño en combate y después le dan −1/−1 hasta el final del turno. ¿Muere?",
		Secciones: []Seccion{
			solucion("**Sí.** Pasa a ser una 2/2 con 2 de daño."),
			porQue("Una criatura con daño marcado igual o mayor que su resistencia se destruye (704.5g), y el daño no se quita hasta el final del turno (514.2)."),
		},
		Relacionadas: []string{"dano-letal", "acciones-basadas-en-estado"},
	},
	{
		ID: "e63", Tipo: Escenario, Nombre: "Quiero girar la criatura del rival para que no me ataque. ¿Cuándo lo hago?",
		Secciones: []Seccion{
			solucion("Como tarde, en **su paso de inicio del combate**. Si esperas a que la declare atacante, ya es tarde."),
			porQue("En el paso de inicio del combate se recibe prioridad antes de declarar atacantes (507.2), y una criatura girada no puede ser declarada atacante (508.1a). Girar una criatura que ya está atacando no la saca del combate (506.4b)."),
		},
		Relacionadas: []string{"prioridad"},
	},
	{
		ID: "e64", Tipo: Escenario, Nombre: "Exilio mi criatura y vuelve enseguida al campo de batalla. ¿Puede atacar? ¿Conserva sus contadores y sus Auras?",
		Secciones: []Seccion{
			solucion("**No**: es una criatura nueva. No puede atacar este turno salvo que tenga prisa, pierde los contadores, sus Auras van al cementerio y los Equipos se quedan en el campo sin anexar."),
			porQue("Un objeto que cambia de zona es un objeto nuevo, sin relación con el anterior (400.7). Una criatura solo puede atacar si la controlas desde el principio del turno (302.6). Un Aura que no encanta nada va al cementerio (704.5m) y los Equipos se quedan sin anexar (ruling oficial). Si es una ficha, no vuelve (111.8)."),
		},
		Relacionadas: []string{"exiliar", "mareo-de-invocacion", "encantar", "equipar", "ficha"},
	},
	{
		ID: "e65", Tipo: Escenario, Nombre: "¿Puedo meter en mi mazo de draft tres copias de la misma carta?",
		Secciones: []Seccion{
			solucion("**Sí**, todas las que hayas elegido."),
			porQue("En limited, un mazo puede tener tantas copias de una carta como haya en el producto (100.2b), sin el límite de cuatro (MTR 7.1). El límite de cuatro es de construido (100.2a)."),
		},
		Relacionadas: []string{"mazo-de-draft"},
	},
	{
		ID: "e66", Tipo: Escenario, Nombre: "¿Puedo cambiar cartas de mi mazo por cartas del banquillo entre partida y partida?",
		Secciones: []Seccion{
			solucion("**Sí**, entre las partidas de un enfrentamiento, y no tiene que ser una por una, siempre que el mazo siga teniendo 40 cartas o más."),
			porQue("El banquillo sirve para cambiar el mazo entre partidas (100.4), sin cambiar una por una (MTR 3.16), y el mínimo es de 40 (100.2b). En torneos de nivel Regular sin listas, puedes mantener los cambios para el siguiente enfrentamiento (MTR 7.3)."),
		},
		Relacionadas: []string{"banquillo", "mazo-de-draft"},
	},
	{
		ID: "e67", Tipo: Escenario, Nombre: "La primera partida acabó en empate. ¿Quién elige si empieza o no en la siguiente?",
		Secciones: []Seccion{
			solucion("El **mismo jugador** que eligió en la partida empatada."),
			porQue("Normalmente elige quien perdió la partida anterior; tras un empate, vuelve a elegir quien eligió en esa (103.1, MTR 2.2)."),
		},
		Relacionadas: []string{"enfrentamiento"},
	},
	{
		ID: "e68", Tipo: Escenario, Nombre: "¿Puedo mirar las cartas que llevo elegidas durante el draft?",
		Secciones: []Seccion{
			solucion("En un draft informal (nivel Regular), **sí**, siempre que no tengas otro sobre en la mano. Y siempre en la pausa entre sobres."),
			porQue("Así lo permiten las reglas de torneo de nivel Regular, aunque el juez principal puede prohibirlo si lo avisa antes del draft. En los niveles Competitive y Professional no se puede (MTR 7.7)."),
		},
		Relacionadas: []string{"booster-draft"},
	},
	{
		ID: "e69", Tipo: Escenario, Nombre: "Mi carta en español dice una cosa y la misma carta en inglés dice otra. ¿Cuál vale?",
		Secciones: []Seccion{
			solucion("**Ninguna de las dos**: vale el texto Oracle."),
			porQue("Para saber qué dice una carta se usa su texto Oracle, que se consulta en Gatherer (108.1, MTR 3.6)."),
		},
		Relacionadas: []string{"texto-oracle"},
	},
	{
		ID: "e70", Tipo: Escenario, Nombre: "Lanzo una criatura pagando su coste de evocar. ¿Llego a usar su habilidad de «cuando entre»?",
		Secciones: []Seccion{
			solucion("**Sí.** Su habilidad y el sacrificio de evocar se disparan a la vez, y tú eliges el orden: si pones primero el sacrificio en la pila, su habilidad se resuelve antes."),
			porQue("Las dos se disparan al entrar y su controlador las pone en la pila en el orden que quiera (702.74a, 603.3b); lo último que entra es lo primero que se resuelve (405.5). Aunque el sacrificio se resolviera antes, la otra habilidad ya está en la pila y se resuelve igual (113.7a)."),
		},
		Relacionadas: []string{"evocar", "pila", "sacrificar"},
	},
	{
		ID: "e71", Tipo: Escenario, Nombre: "Me contrarrestan un hechizo con paradigma. ¿Consigo las copias en mis próximos turnos?",
		Secciones: []Seccion{
			solucion("**No.** No se ha resuelto, así que no hay copias, y la carta va al cementerio."),
			porQue("Paradigma solo crea las copias si es la primera vez que se **resuelve** un hechizo tuyo con ese nombre (702.192a). Un hechizo contrarrestado no se resuelve y va al cementerio (701.6a). Si más adelante resuelves otro hechizo con ese nombre, entonces sí (702.192a)."),
		},
		Relacionadas: []string{"paradigma", "contrarrestar"},
	},
}
