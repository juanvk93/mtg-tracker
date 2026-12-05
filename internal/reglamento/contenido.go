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
}
