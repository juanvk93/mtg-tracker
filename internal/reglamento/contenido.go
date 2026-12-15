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
// Tanda 4 (v1.25.0): mecánicas de las colecciones de draft de 2023-2024 (de Phyrexia: Todos
// serán uno a Duskmourn), con las de 5 a 8 cartas: 13 habilidades, 8 acciones, 8 palabras de
// habilidad, 13 conceptos (Batalla, Sala, Caso, Clase, Papel, veneno, energía {E}…, Final del
// turno y Criatura boca abajo) y los escenarios E72–E101.
// Después, Emerger y el escenario E102 (v1.25.1-v1.25.2).
// Tanda 5 (v1.26.0): mecánicas de las colecciones de 2021-2022 (de Kaldheim a The Brothers' War,
// con Modern Horizons 2 y Baldur's Gate, y su «Elegir un Trasfondo» de Commander), clásicas de
// cubo (cascada, metamorfosis, demencia, excavar, persistir, resiliencia, mutación, escapatoria):
// 30 habilidades, 3 acciones, 4 palabras de habilidad, 8 conceptos (día y noche, nevado {S},
// iniciativa, dados, Sangre, contador de escudo, modificada, Piedra de poder) y los escenarios
// E103–E138: pila, combate y capas sencillas, las mecánicas nuevas y uno de emerger.
// Tanda 6 (v1.27.0): grupo Commander (903 y multijugador 800-806, con Commander Draft),
// mecánicas de 2019-2020 (de Allegiance a Commander Legends): 6 habilidades, 3 palabras de
// habilidad, 6 conceptos (Planeswalker, devoción, grupo, cartas modales de dos caras, contadores
// de habilidad, monarca), 9 fichas de Commander y los escenarios E139–E168.
// Tanda 7 (v1.28.0): colecciones de 2017-2018 (de Aether Revolt a Gremios de Rávnica), más
// clásicas de cubo (recuperar, eco, dragar, infectar, exaltado, velo…), Commander y multijugador
// (votar, reyerta, las palabras de habilidad de Commander, Gigante de dos cabezas, Planechase y
// Archenemy): 27 habilidades, 3 acciones, 10 palabras de habilidad, 3 conceptos, 3 variantes
// y los escenarios E169–E209.
// Tanda 8 (v1.29.0): colecciones de 2015-2016 (de Dragons of Tarkir a Kaladesh) y escenarios de
// mesa avanzados: 8 habilidades, 4 acciones, 4 palabras de habilidad, 3 conceptos (maná incoloro,
// capas, efectos de reemplazo) y los escenarios E210–E235.
// Tanda 9 (v1.30.0): colecciones de 2013-2014 (de Gatecrash a Khans of Tarkir, con Conspiracy):
// 7 habilidades, 5 palabras de habilidad, la variante Conspiracy Draft y los escenarios E236–E248.
// Tanda 10 (v1.31.0): colecciones de 2011-2012 (de Scars of Mirrodin a Return to Ravnica):
// 6 habilidades, 2 acciones, 3 palabras de habilidad, el maná pirexiano y los escenarios E249–E260.
// Tanda 11 (v1.32.0): colecciones de 2007-2010 (de Lorwyn a Magic 2011) y Empalmar (Kamigawa):
// 8 habilidades, 1 acción, 2 palabras de habilidad, el maná híbrido, estirpe y los escenarios E261–E276.
// Tanda 12 (v1.33.0): colecciones de 2002-2007 (de Onslaught a Future Sight):
// 16 habilidades, 2 palabras de habilidad y los escenarios E277–E294.
// Tanda 13 (v1.41.0): acciones básicas (lanzar, jugar, activar, descartar…), mecánicas antiguas y raras
// (escuadra, parkour, audacia, salir de fase…) y escenarios avanzados: 30 fichas y los escenarios E295–E325.
// Tanda 14 (v1.42.0): escenarios de Draft (mulligan, bloqueos, Auras y Equipos, objetivos, indestructible…): E326–E345.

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
			detalles("Si lo encantado deja de ser válido o desaparece, el Aura va al cementerio como acción basada en estado (704.5m), salvo las Auras con concesión, que vuelven a ser criatura (702.103f)."),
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
			detalles("Las cartas con pertrechar (sobre todo Astronaves, y también algunas tierras) tienen franjas marcadas con «N+»: mientras tengan N o más contadores de carga, tienen las habilidades de esa franja y, si la franja trae fuerza y resistencia, además son una criatura (722.2a, 722.2b). Los contadores se acumulan y puedes seguir pertrechando aunque ya haya llegado al máximo (722.4). Fuera del campo de batalla no tiene fuerza ni resistencia (722.2c). Una criatura con fuerza negativa no pone contadores (ruling oficial)."),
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
			detalles("Solo funciona si entra desde la pila al resolverse como hechizo (702.44b). Como hay cinco colores, cada estallido solar pone como mucho 5 contadores (105.1, 702.44d), salvo que otro efecto cambie cuántos se ponen. El maná incoloro no es un color y no suma (ruling oficial)."),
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
			ojo("Puedes girar criaturas que acaban de llegar. Una atacante normalmente ya está girada, pero si sigue enderezada (por ejemplo, con vigilancia) puedes girarla y no sale del combate (506.4b). Ver escenario E34."),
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
			ojo("Puedes tripular con criaturas que acaban de llegar, pero el Vehículo solo ataca si lo controlas desde el comienzo de tu turno, salvo que tenga prisa (302.6, 702.10b). Ver escenario E35."),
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
			detalles("La velocidad es del jugador, no del permanente: si pierdes ese permanente, tu velocidad no baja, y cada jugador lleva la suya (ruling oficial); aunque alguna carta, como Hostigador caparagudo, sí puede bajar la de un oponente. «Velocidad máxima — [habilidad]»: el objeto tiene esa habilidad mientras tu velocidad sea 4 (702.178a, 702.179e). Pasar a velocidad 1 es una acción basada en estado, no una habilidad disparada, y también ocurre si te haces con el control de un permanente del rival que la tenga (702.179a, ruling oficial). Si algo mira tu velocidad y no tienes, cuenta como 0 (702.179f)."),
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
			detalles("«Ensillada» es solo una marca que miran las cartas; dura hasta el final del turno o hasta que la Montura deja el campo de batalla (702.171b). Una Montura puede atacar y bloquear aunque no esté ensillada: lo que no funciona son sus habilidades «mientras está ensillada» (ruling oficial). Puedes ensillarla aunque ya esté ensillada (ruling oficial). Las criaturas que giras pueden haber llegado este turno: el mareo de invocación solo afecta a atacar con la propia criatura y a sus habilidades con {T} o {Q} (302.6)."),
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

	// --- Tanda 4 (v1.25.0): colecciones de draft de 2023-2024 (de ONE a DSK) ---
	{
		ID: "tramar", Tipo: Habilidad, Nombre: "Tramar", Ingles: "Plot", Reglas: "702.170",
		Impreso: "Tramar {1}{G}. (Puedes pagar {1}{G} y exiliar esta carta de tu mano. Lánzala como un conjuro en un turno posterior sin pagar su coste de maná. Activa la habilidad de tramar solo como un conjuro.)", Carta: "Alquimista de aloe (OTJ)",
		Secciones: []Seccion{
			queHace("En tu fase principal, con la pila vacía, puedes pagar el coste de tramar y exiliar la carta de tu mano: queda tramada (702.170a). En un turno posterior puedes lanzarla desde el exilio sin pagar su coste de maná, en tu fase principal con la pila vacía (702.170d)."),
			detalles("Tramar es una acción especial: no usa la pila y nadie puede responder para quitarte la carta de la mano (702.170b, ruling oficial). Un instantáneo o una carta con destello tramados también se lanzan solo en tu fase principal con la pila vacía (ruling oficial). Si tiene {X} en su coste, X es 0 (ruling oficial). Algunas cartas traman otras cartas (702.170c)."),
			ojo("No puedes lanzarla el mismo turno en que la tramas (702.170d). Ver escenario E72."),
		},
		Alias:        []string{"tramar", "tramada", "se trama", "plot", "plotted"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "disfrazarse", Tipo: Habilidad, Nombre: "Disfrazarse", Ingles: "Disguise", Reglas: "702.168",
		Impreso: "Disfrazarse {4}{B}{B}. (Puedes lanzar esta carta boca abajo por {3} como una criatura 2/2 con la habilidad de rebatir {2}. Ponla boca arriba en cualquier momento por su coste de disfrazarse.)", Carta: "Asaltador del callejón (MKM)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta boca abajo pagando {3}: es una criatura 2/2 con rebatir {2}, sin nombre, subtipos ni coste de maná (702.168a). Cuando tengas prioridad, puedes ponerla boca arriba pagando su coste de disfrazarse (702.168d)."),
			detalles("Ponerla boca arriba es una acción especial: no usa la pila y no se puede responder (702.168d, 116.2b). Sus habilidades de «cuando entre» no se disparan al ponerla boca arriba, porque ya estaba en el campo de batalla (702.168d); las de «cuando se ponga boca arriba», sí. Boca abajo, su valor de maná es 0, y tú puedes mirarla cuando quieras pero el rival no (ruling oficial)."),
			ojo("Ver escenario E73."),
		},
		Alias:        []string{"disfrazarse", "disfrazada", "disguise", "boca abajo"},
		Relacionadas: []string{"boca-abajo", "rebatir"},
	},
	{
		ID: "toxico", Tipo: Habilidad, Nombre: "Tóxico", Ingles: "Toxic", Reglas: "702.164",
		Impreso: "Tóxico 1. (Los jugadores que reciben daño de combate de esta criatura también obtienen un contador de veneno.)", Carta: "Centinela del Anexo (ONE)",
		Secciones: []Seccion{
			queHace("Cuando esta criatura hace daño de combate a un jugador, ese jugador recibe además N contadores de veneno (702.164c)."),
			detalles("No cambia el daño: una 2/2 con tóxico 1 hace 2 de daño y da 1 contador de veneno (ruling oficial). Si tiene varias, se suman (702.164b). Si el daño va a una criatura, o no es de combate, no hay veneno (ruling oficial)."),
			ojo("Con diez contadores de veneno se pierde la partida (704.5c). Ver escenario E75."),
		},
		Alias:        []string{"tóxico", "toxic", "veneno", "poison"},
		Relacionadas: []string{"contadores-de-veneno"},
	},
	{
		ID: "vacio", Tipo: Habilidad, Nombre: "Vacío", Ingles: "Devoid", Reglas: "702.114",
		Impreso: "Vacío. (Esta carta no tiene ningún color.)", Carta: "Apropiación ininteligible (MH3)",
		Secciones: []Seccion{
			queHace("La carta es incolora, aunque su coste de maná tenga símbolos de color (702.114a, ruling oficial)."),
			detalles("Funciona en todas las zonas (702.114a). Si un efecto le da un color, pasa a ser solo de ese color (ruling oficial)."),
			ojo("No confundir con Vacuo (Void), de El Confín de la Eternidad: son mecánicas distintas. Ver escenario E76."),
		},
		Alias:        []string{"vacío", "devoid", "incolora", "colorless"},
		Relacionadas: []string{"vacuo", "proteccion"},
	},
	{
		ID: "arrebato", Tipo: Habilidad, Nombre: "Arrebato", Ingles: "Spree", Reglas: "702.172",
		Impreso: "Arrebato. (Elige uno o más costes adicionales.)", Carta: "En medio del fuego cruzado (OTJ)",
		Secciones: []Seccion{
			queHace("Es un hechizo modal: eliges uno o más modos y, como coste adicional, pagas el coste de cada modo elegido (702.172a)."),
			detalles("Tienes que elegir al menos uno; se eligen al lanzarlo y ya no se cambian (ruling oficial). Un modo con objetivo solo se puede elegir si hay un objetivo legal, y las instrucciones se siguen en el orden en que están escritas (ruling oficial). El signo + no tiene significado de reglas (702.172b)."),
			ojo("Elegir modos cuenta como enfrentarse a un dilema (700.17). Ver escenario E77."),
		},
		Alias:        []string{"arrebato", "spree"},
		Relacionadas: []string{"gradual", "dilema"},
	},
	{
		ID: "negociar", Tipo: Habilidad, Nombre: "Negociar", Ingles: "Bargain", Reglas: "702.166",
		Impreso: "Negociar. (Puedes sacrificar un artefacto, encantamiento o ficha al lanzar este hechizo.)", Carta: "Campeón de Agatha (WOE)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes sacrificar un artefacto, un encantamiento o una ficha, como coste adicional opcional. Si lo haces, el hechizo está «negociado» y hace algo más (702.166a, 702.166b)."),
			detalles("Solo se sacrifica una cosa (ruling oficial). Si la parte que solo ocurre negociado tiene objetivos, solo los eliges si negocias (702.166d). La copia de un hechizo negociado también está negociada (ruling oficial)."),
			ojo("Vale cualquier ficha: una criatura ficha, un Tesoro, una Comida… (702.166a). Ver escenario E78."),
		},
		Alias:        []string{"negociar", "negociado", "bargain"},
		Relacionadas: []string{"sacrificar", "ficha", "tesoro"},
	},
	{
		ID: "respaldar", Tipo: Habilidad, Nombre: "Respaldar", Ingles: "Backup", Reglas: "702.165",
		Impreso: "Respaldar 1. (Cuando esta criatura entre al campo de batalla, pon un contador +1/+1 sobre la criatura objetivo. Si es otra criatura, gana la siguiente habilidad hasta el final del turno.)", Carta: "Lanzadora de boleadoras (MOM)",
		Secciones: []Seccion{
			queHace("Cuando entra, pones N contadores +1/+1 sobre una criatura objetivo. Si es otra criatura, además gana hasta el final del turno las habilidades impresas debajo de respaldar (702.165a)."),
			detalles("Solo da las habilidades impresas en la carta, no las que haya ganado (702.165c), y se deciden al poner la habilidad en la pila (702.165d)."),
			ojo("Puedes ponerle los contadores a la propia criatura; no gana nada más, porque ya tiene esas habilidades (ruling oficial). Ver escenario E79."),
		},
		Alias: []string{"respaldar", "backup"},
	},
	{
		ID: "elaborar", Tipo: Habilidad, Nombre: "Elaborar", Ingles: "Craft", Reglas: "702.167",
		Impreso: "Elaborar con artefacto {5}{W}{W}. ({5}{W}{W}, exiliar este artefacto, exiliar otro artefacto que controlas o una carta de artefacto de tu cementerio: Regresa esta carta transformada bajo el control de su propietario. Activa la habilidad de elaborar solo como un conjuro.)", Carta: "Ladrillos de arcilla (LCI)",
		Secciones: []Seccion{
			queHace("Pagas el coste, exilias el permanente y los materiales indicados, y la carta vuelve al campo de batalla transformada. Solo como un conjuro (702.167a)."),
			detalles("Los materiales pueden ser permanentes tuyos o cartas de tu cementerio (702.167a, 702.167b). Puedes usar fichas como material, pero lo que mira «las cartas usadas para elaborarla» no las cuenta (ruling oficial)."),
			ojo("Vuelve como un permanente nuevo: si es una criatura, no puede atacar hasta tu próximo turno, salvo que tenga prisa (400.7, 302.6, 702.10b). Ver escenario E80."),
		},
		Alias:        []string{"elaborar", "craft"},
		Relacionadas: []string{"transformar", "exiliar", "mareo-de-invocacion"},
	},
	{
		ID: "cria", Tipo: Habilidad, Nombre: "Cría", Ingles: "Offspring", Reglas: "702.175",
		Impreso: "Cría {2}. (Puedes pagar {2} adicionales al lanzar este hechizo. Si lo haces, cuando esta criatura entre, crea una ficha 1/1 que es una copia de ella.)", Carta: "Maga fulgurante (BLB)",
		Secciones: []Seccion{
			queHace("Al lanzarla puedes pagar el coste adicional de cría. Si lo haces, cuando entra creas una ficha que es una copia de ella, pero 1/1 (702.175a)."),
			detalles("Solo se paga una vez (ruling oficial). Si contrarrestan el hechizo no hay ficha, pero si la criatura entra y sale antes de que se resuelva la habilidad, la ficha se crea igual (ruling oficial). La ficha copia lo impreso: no copia contadores, Auras ni si está girada (ruling oficial)."),
			ojo("Las habilidades de «cuando entre» de la ficha también se disparan (ruling oficial). Ver escenario E81."),
		},
		Alias:        []string{"cría", "offspring"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "por-mirrodin", Tipo: Habilidad, Nombre: "¡Por Mirrodin!", Ingles: "For Mirrodin!", Reglas: "702.163",
		Impreso: "¡Por Mirrodin (Cuando este Equipo entre al campo de batalla, crea una ficha de criatura Rebelde roja 2/2 y luego anéxalo a ella.)", Carta: "Guantelete vil con pinchos (ONE)",
		Secciones: []Seccion{
			queHace("Cuando el Equipo entra, creas una ficha de criatura Rebelde roja 2/2 y le anexas el Equipo (702.163a)."),
			detalles("La ficha entra como 2/2 y después se le anexa el Equipo. Si la ficha muere, el Equipo se queda en el campo de batalla y puedes equiparlo a otra criatura (ruling oficial)."),
			ojo("La ficha acaba de llegar: no puede atacar hasta tu próximo turno, salvo que tenga prisa (302.6)."),
		},
		Alias:        []string{"por mirrodin", "for mirrodin", "rebelde", "rebel"},
		Relacionadas: []string{"elegir-un-trabajo", "equipar"},
	},
	{
		ID: "concesion", Tipo: Habilidad, Nombre: "Concesión", Ingles: "Bestow", Reglas: "702.103",
		Impreso: "Concesión {1}{W}. (Si lanzas esta carta pagando su coste de concesión, es un hechizo de Aura con encantar criatura. Si no está anexada a una criatura, se convierte en una criatura de nuevo.)", Carta: "Elemental de glifos (MH3)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la criatura pagando su coste de concesión en vez de su coste de maná. Entonces es un hechizo de Aura con «encantar criatura» (702.103a, 702.103b)."),
			detalles("Si al resolverse su objetivo ya no es legal, no se contrarresta: entra como criatura (702.103e, ruling oficial). Si llega al campo de batalla sin lanzarla, siempre es una criatura (ruling oficial)."),
			ojo("Si la criatura encantada deja el campo de batalla, el Aura no va al cementerio: vuelve a ser una criatura (702.103f). Ver escenario E100."),
		},
		Alias:        []string{"concesión", "concedida", "bestow", "bestowed"},
		Relacionadas: []string{"encantar"},
	},
	{
		ID: "perfeccionado", Tipo: Habilidad, Nombre: "Perfeccionado", Ingles: "Compleated", Reglas: "702.150",
		Impreso: "Perfeccionado.", Carta: "Jace, la Mente Perfeccionada (ONE)",
		Secciones: []Seccion{
			queHace("Sale en planeswalkers con maná pirexiano en su coste. Si al lanzarlo pagas con vidas alguno de esos símbolos, entra con dos contadores de lealtad menos por cada uno (702.150a)."),
			detalles("Cada símbolo de maná pirexiano se puede pagar con un maná de su color o con 2 vidas (107.4f). Su valor de maná no cambia aunque pagues con vidas (ruling oficial)."),
			ojo("Solo cuenta la vida pagada por los símbolos pirexianos al lanzarlo, no la que pagues por otros motivos (ruling oficial)."),
		},
		Alias: []string{"perfeccionado", "compleated", "maná pirexiano", "phyrexian mana"},
	},
	{
		ID: "inminente", Tipo: Habilidad, Nombre: "Inminente", Ingles: "Impending", Reglas: "702.176",
		Impreso: "Inminente 5—{1}{B}. (Si lanzas este hechizo por su coste de inminente, entra con cinco contadores de tiempo y no es una criatura hasta que se remueva el último. Al comienzo de tu paso final, remueve un contador de tiempo de él.)", Carta: "Amo de Oscuridad Lóbrega (DSK)",
		Secciones: []Seccion{
			queHace("Puedes lanzarlo pagando su coste de inminente en vez de su coste de maná. Entonces entra con N contadores de tiempo y, mientras tenga alguno, no es una criatura. Al comienzo de tu paso final le quitas uno (702.176a)."),
			detalles("Sigue siendo lanzar un hechizo de criatura: se lanza en su momento normal y se puede contrarrestar (ruling oficial). Un permanente que entra como copia suya no tiene contadores de tiempo y es una criatura (ruling oficial)."),
			ojo("Mientras no es una criatura no puede atacar (506.3). Ver escenario E101."),
		},
		Alias:        []string{"inminente", "impending", "contadores de tiempo", "time counters", "amo", "overlord"},
		Relacionadas: []string{"final-del-turno"},
	},
	{
		ID: "emerger", Tipo: Habilidad, Nombre: "Emerger", Ingles: "Emerge", Reglas: "702.119",
		Impreso: "Emerger {6}{U}. (Puedes lanzar este hechizo sacrificando una criatura y pagando el coste de emerger menos el valor de maná de esa criatura.)", Carta: "Mosasaurio propulsado (REX)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el hechizo pagando su coste de emerger y sacrificando una criatura, en vez de pagar su coste de maná. El coste baja tanto maná genérico como valor de maná tenga la criatura sacrificada (702.119a)."),
			detalles("Solo baja el maná genérico, nunca el de color: si la criatura vale lo mismo o más que el genérico, pagas solo el maná de color (ruling oficial). Una ficha que no copia nada vale 0: puedes sacrificarla, pero pagas el coste entero (ruling oficial). «Emerger desde [cualidad]» pide sacrificar otro tipo de permanente, por ejemplo un artefacto (702.119b). El valor de maná del hechizo no cambia (ruling oficial)."),
			ojo("Eliges la criatura al empezar a lanzarlo y la sacrificas al pagar, y nadie puede quitártela entre medias (702.119c, ruling oficial). Ver escenario E102 y escenario E138."),
		},
		Alias:        []string{"emerger", "emerge", "emerger desde"},
		Relacionadas: []string{"sacrificar", "armonizar"},
	},

	// --- Tanda 5 (v1.26.0): colecciones de 2021-2022, clásicas de cubo y Commander ---
	{
		ID: "profetizar", Tipo: Habilidad, Nombre: "Profetizar", Ingles: "Foretell", Reglas: "702.143",
		Impreso: "Profetizar {W}. (Durante tu turno, puedes pagar {2} y exiliar esta carta de tu mano boca abajo. Puedes lanzarla en un turno posterior pagando su coste de profetizar.)", Carta: "Oráculo de ruinaskar (KHM)",
		Secciones: []Seccion{
			queHace("En tu turno, siempre que tengas prioridad, puedes pagar {2} y exiliar esta carta de tu mano boca abajo. En un turno posterior puedes lanzarla pagando su coste de profetizar en vez de su coste de maná (702.143a)."),
			detalles("Exiliarla es una acción especial: no usa la pila y nadie puede responder (702.143b, 116.2h), y puedes hacerlo incluso en respuesta a algo (ruling oficial). Tú puedes mirarla mientras está exiliada (702.143a). Al lanzarla se respeta el momento de su tipo: un instantáneo puede lanzarse ya en el turno del rival, y un conjuro, en tu siguiente turno (ruling oficial)."),
			ojo("No se puede lanzar en el mismo turno en que se exilia (702.143a). Al acabar la partida hay que enseñar las cartas profetizadas (702.143f). Ver escenario E116."),
		},
		Alias:        []string{"profetizar", "profetizada", "foretell", "foretold"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "alardear", Tipo: Habilidad, Nombre: "Alardear", Ingles: "Boast", Reglas: "702.142",
		Impreso: "Alardear — {1}{W}: Endereza el Fanfarrón de Axgard. Pon un contador +1/+1 sobre él. (Activa esta habilidad solo si esta criatura atacó este turno y solo una vez cada turno.)", Carta: "Fanfarrón de Axgard (KHM)",
		Secciones: []Seccion{
			queHace("Es una habilidad activada que solo se puede activar si la criatura atacó este turno, y solo una vez por turno (702.142a)."),
			detalles("Se puede activar en cualquier momento después de declararla atacante: antes o después de los bloqueos, tras el daño, en la segunda fase principal o en el paso final (ruling oficial)."),
			ojo("Si la criatura entró atacando sin ser declarada atacante, ese turno no puede alardear (ruling oficial). Aunque haya varios combates, solo una vez por turno (702.142a)."),
		},
		Alias:        []string{"alardear", "alardea", "boast"},
		Relacionadas: []string{"ninjutsu"},
	},
	{
		ID: "diurno-nocturno", Tipo: Habilidad, Nombre: "Diurno y nocturno", Ingles: "Daybound and nightbound", Reglas: "702.145",
		Impreso: "Diurno. (Si un jugador no lanza ningún hechizo durante su propio turno, se hace de noche al turno siguiente.)", Carta: "Polizona sospechosa (MID)",
		Secciones: []Seccion{
			queHace("Van en las dos caras de una carta de dos caras: diurno en la frontal y nocturno en la trasera (702.145a). Cuando se hace de noche, los permanentes con diurno se transforman en su cara nocturna; cuando se hace de día, vuelven a la diurna (702.145b, 702.145e)."),
			detalles("Si es de noche, entran ya transformados, aunque se lancen por la cara de día (702.145b, ruling oficial). Si la partida aún no es ni de día ni de noche y aparece un permanente con diurno, se hace de día (702.145d). Solo se transforman por esta habilidad: otras cartas que digan «transforma» no les afectan (702.145b, 702.145e, ruling oficial)."),
			ojo("Cuándo cambia la partida de día a noche está en la ficha «Día y noche» (732.2)."),
		},
		Alias:        []string{"diurno", "nocturno", "daybound", "nightbound", "licantropo", "werewolf"},
		Relacionadas: []string{"dia-y-noche", "transformar"},
	},
	{
		ID: "perturbar", Tipo: Habilidad, Nombre: "Perturbar", Ingles: "Disturb", Reglas: "702.146",
		Impreso: "Perturbar {1}{W}. (Puedes lanzar esta carta desde tu cementerio transformada pagando su coste de perturbar.)", Carta: "Veterano lunarca (MID)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta desde tu cementerio por su cara trasera, pagando el coste de perturbar en vez de su coste de maná (702.146a, 712.8a). Entra con la cara trasera hacia arriba (702.146b)."),
			detalles("La cara trasera de estas cartas dice que, si fuera a ir a un cementerio desde cualquier parte, se exilia, y eso incluye que contrarresten el hechizo (ruling oficial). Su valor de maná es el de la cara frontal (202.3b)."),
			ojo("Se lanza en el momento normal de su tipo (117.1a). Ver escenario E120."),
		},
		Alias:        []string{"perturbar", "disturb"},
		Relacionadas: []string{"transformar", "retrospectiva"},
	},
	{
		ID: "descomposicion", Tipo: Habilidad, Nombre: "Descomposición", Ingles: "Decayed", Reglas: "702.147",
		Impreso: "Crea una ficha de criatura Zombie negra 2/2 con la habilidad de descomposición. (No puede bloquear. Cuando ataque, sacrifícala al final del combate.)", Carta: "Halcón abominable (MID)",
		Secciones: []Seccion{
			queHace("La criatura no puede bloquear y, si ataca, se sacrifica al final del combate (702.147a)."),
			detalles("No obliga a atacar ni da prisa: una ficha creada en tu turno no puede atacar hasta el siguiente (302.6, ruling oficial). Si ya atacó, se sacrifica aunque haya perdido la habilidad (ruling oficial)."),
			ojo("Ver escenario E121."),
		},
		Alias:        []string{"descomposicion", "decayed", "zombie"},
		Relacionadas: []string{"sacrificar", "mareo-de-invocacion"},
	},
	{
		ID: "recortar", Tipo: Habilidad, Nombre: "Recortar", Ingles: "Cleave", Reglas: "702.148",
		Impreso: "Recortar {1}{U}. (Puedes lanzar este hechizo pagando su coste de recortar. Si lo haces, elimina las palabras que hay entre corchetes.)", Carta: "Recuperación de alquimista (VOW)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el hechizo pagando su coste de recortar en vez de su coste de maná. Si lo haces, se borra todo el texto que va entre corchetes (702.148a)."),
			detalles("Es un coste alternativo, así que no se combina con otro, como retrospectiva, ni con «sin pagar su coste de maná» (118.9a, ruling oficial). El valor de maná no cambia (118.9c)."),
		},
		Alias:        []string{"recortar", "cleave", "corchetes"},
		Relacionadas: []string{"retrospectiva"},
	},
	{
		ID: "entrenamiento", Tipo: Habilidad, Nombre: "Entrenamiento", Ingles: "Training", Reglas: "702.149",
		Impreso: "Entrenamiento. (Siempre que esta criatura ataque con otra criatura con mayor fuerza, pon un contador +1/+1 sobre esta criatura.)", Carta: "Jinete de gryffs (VOW)",
		Secciones: []Seccion{
			queHace("Cuando esta criatura ataca junto con otra de mayor fuerza, se le pone un contador +1/+1 (702.149a)."),
			detalles("Solo cuenta la fuerza al declarar atacantes: subirla después no dispara la habilidad. Una vez disparada, aunque la otra muera o pierda fuerza, el contador se pone igual (ruling oficial). Si tiene varias instancias, cada una se dispara por separado (702.149b)."),
		},
		Alias: []string{"entrenamiento", "entrenar", "training"},
	},
	{
		ID: "aprovechar", Tipo: Habilidad, Nombre: "Aprovechar", Ingles: "Exploit", Reglas: "702.110",
		Impreso: "Aprovechar. (Cuando esta criatura entre al campo de batalla, puedes sacrificar una criatura.)", Carta: "Skaab almacenador (VOW)",
		Secciones: []Seccion{
			queHace("Cuando la criatura entra, puedes sacrificar una criatura (702.110a). Estas cartas tienen otra habilidad que se dispara cuando «aprovechan» una criatura (702.110b)."),
			detalles("Si sacrificas algo y qué se decide al resolverse, y solo puede ser una criatura (ruling oficial). Puedes sacrificar la propia criatura con aprovechar y su otra habilidad se dispara igualmente (ruling oficial)."),
			ojo("Si la criatura con aprovechar ya no está en el campo de batalla cuando se resuelve, no hay premio aunque sacrifiques (ruling oficial)."),
		},
		Alias:        []string{"aprovechar", "aprovecha", "exploit"},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "reconfigurar", Tipo: Habilidad, Nombre: "Reconfigurar", Ingles: "Reconfigure", Reglas: "702.151",
		Impreso: "Reconfigurar {2}. ({2}: Anexa este Equipo a la criatura objetivo que controlas o desanéxalo de una criatura. Reconfigura esto solo como un conjuro. Mientras esté anexado, no es una criatura.)", Carta: "Octópodo ladrón (NEO)",
		Secciones: []Seccion{
			queHace("Es un Equipo que también es una criatura. Pagando el coste, solo como un conjuro, lo anexas a otra criatura tuya o lo desanexas (702.151a). Mientras está anexado no es una criatura (702.151b)."),
			detalles("No se gira cuando se gira la criatura equipada: si lo desanexas después de atacar, está enderezado y puede bloquear (ruling oficial). Al dejar de ser criatura se le caen las Auras de «encantar criatura» y los Equipos que llevara (ruling oficial)."),
			ojo("Reconfigurar no es «equipar»: lo que se refiere a equipar no le afecta (ruling oficial)."),
		},
		Alias:        []string{"reconfigurar", "reconfigure"},
		Relacionadas: []string{"equipar"},
	},
	{
		ID: "ninjutsu", Tipo: Habilidad, Nombre: "Ninjutsu", Ingles: "Ninjutsu", Reglas: "702.49",
		Impreso: "Ninjutsu {U}. ({U}, regresar un atacante no bloqueado que controlas a la mano de su propietario: Pon esta carta en el campo de batalla de tu mano girada y atacando.)", Carta: "Hacker del circuito lunar (NEO)",
		Secciones: []Seccion{
			queHace("Con la carta en la mano, pagas el coste, la muestras y devuelves a la mano un atacante tuyo no bloqueado. La carta entra girada y atacando (702.49a) al mismo jugador, planeswalker o batalla que atacaba la criatura devuelta (702.49c)."),
			detalles("Solo se puede usar después de declarar las bloqueadoras, porque antes ningún atacante es «no bloqueado» (ruling oficial). Si esperas al paso de daño, normalmente el daño ya estará hecho; si hay daña primero, puedes usarlo en el paso de daño de primer golpe y el ninja hace daño en el paso normal (ruling oficial)."),
			ojo("Sus habilidades de «cuando entre» sí se disparan (603.6a), pero como no fue declarado atacante, no dispara las de «siempre que ataque» (ruling oficial). Ver escenario E117, escenario E346, escenario E347 y escenario E348."),
		},
		Alias:        []string{"ninjutsu", "ninja"},
		Relacionadas: []string{"alardear", "dana-primero"},
	},
	{
		ID: "irrupcion", Tipo: Habilidad, Nombre: "Irrupción", Ingles: "Blitz", Reglas: "702.152",
		Impreso: `Irrupción {2}{B}. (Si lanzas este hechizo pagando su coste de irrupción, gana la habilidad de prisa y "Cuando esta criatura muera, roba una carta". Sacrifícala al comienzo del próximo paso final.)`, Carta: "Apaleadora nocturna (SNC)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la criatura por su coste de irrupción. Si lo haces, tiene prisa y «Cuando esta criatura muera, roba una carta», y se sacrifica al comienzo del siguiente paso final (702.152a)."),
			detalles("Sigue siendo lanzarla: va a la pila, se puede contrarrestar y se lanza en el momento normal de una criatura (ruling oficial). Se roba si muere por cualquier motivo, no solo al sacrificarla (ruling oficial). Una criatura que entra como copia suya, o se convierte en copia, no tiene prisa, no se sacrifica ni hace robar (ruling oficial)."),
			ojo("Ver escenario E135."),
		},
		Alias:        []string{"irrupcion", "blitz"},
		Relacionadas: []string{"prisa", "sacrificar"},
	},
	{
		ID: "victimizar", Tipo: Habilidad, Nombre: "Victimizar", Ingles: "Casualty", Reglas: "702.153",
		Impreso: "Victimizar 1. (Al lanzar este hechizo, puedes sacrificar una criatura con fuerza de 1 o más. Cuando lo hagas, copia este hechizo y puedes elegir un nuevo objetivo para la copia.)", Carta: "Hacer desaparecer (SNC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes sacrificar, como coste adicional, una criatura con fuerza N o más. Si lo haces, el hechizo se copia y puedes elegir nuevos objetivos para la copia (702.153a)."),
			detalles("Se sacrifica una sola criatura y se hace una sola copia (ruling oficial). La copia se resuelve antes que el original (ruling oficial). La copia no se lanza, así que no dispara lo que diga «cuando lances» (ruling oficial)."),
			ojo("Hechicería sí se dispara con la copia, porque dice «lances **o copies**» (ruling oficial). Ver escenario E122."),
		},
		Alias:        []string{"victimizar", "casualty"},
		Relacionadas: []string{"sacrificar", "hechiceria"},
	},
	{
		ID: "reclutar", Tipo: Habilidad, Nombre: "Reclutar", Ingles: "Enlist", Reglas: "702.154",
		Impreso: "Reclutar. (En cuanto esta criatura ataque, puedes girar una criatura que controlas sin mareo de invocación que no esté atacando. Cuando lo hagas, añade su fuerza a la de esta criatura hasta el final del turno.)", Carta: "Caballero celeste de la Coalición (DMU)",
		Secciones: []Seccion{
			queHace("Al atacar con esta criatura, puedes girar otra criatura tuya que no ataque. La atacante obtiene +X/+0 hasta el final del turno, donde X es la fuerza de la criatura girada (702.154a)."),
			detalles("La que giras tiene que estar enderezada, no estar atacando (aunque tenga vigilancia) y tener prisa o estar bajo tu control desde el principio del turno (702.154a, ruling oficial). Se decide justo al declarar atacantes, no después (508.1g, ruling oficial). Cada criatura recluta a una sola, y cada criatura solo puede ser reclutada una vez (ruling oficial)."),
			ojo("No es lo mismo que Alistar, la acción de Recruit (701.70). Ver escenario E123."),
		},
		Alias:        []string{"reclutar", "enlist"},
		Relacionadas: []string{"alistar", "mareo-de-invocacion", "vigilancia"},
	},
	{
		ID: "adelanto", Tipo: Habilidad, Nombre: "Adelanto", Ingles: "Read ahead", Reglas: "702.155",
		Impreso: "Adelanto. (Elige un capítulo y empieza con esa misma cantidad de contadores de sabiduría. Añade uno después de tu paso de robar. Los capítulos omitidos no se disparan. Sacrifica esta Saga después de III.)", Carta: "Fundación del Tercer Camino (DMU)",
		Secciones: []Seccion{
			queHace("Cuando la Saga entra, eliges un capítulo y entra con ese número de contadores de sabiduría (702.155b, 715.3b). Los capítulos anteriores no se disparan (702.155a)."),
			detalles("Elegir el número y poner los contadores no usa la pila y nadie puede responder (ruling oficial). Si eliges el último capítulo, la Saga se sacrifica después de resolverlo (715.4)."),
		},
		Alias:        []string{"adelanto", "read ahead"},
		Relacionadas: []string{"saga"},
	},
	{
		ID: "prototipo", Tipo: Habilidad, Nombre: "Prototipo", Ingles: "Prototype", Reglas: "702.160, 719.3",
		Impreso: "Prototipo. (Puedes lanzar este hechizo con un coste de maná, color y tamaño distintos. Sus habilidades y tipos no cambian.)", Carta: "Serafín de acero (BRO)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta «como prototipo», usando el coste de maná, la fuerza y la resistencia del recuadro pequeño (702.160a, 719.3)."),
			detalles("Como prototipo, el hechizo y el permanente tienen solo esos valores, y su color es el de ese coste (719.3b). El nombre, las habilidades y los tipos no cambian (719.5). Fuera de la pila y del campo de batalla, la carta solo tiene sus valores normales: en el cementerio es incolora y con el coste grande (719.4, ruling oficial)."),
			ojo("Una copia de un prototipo también es un prototipo (719.3c, 719.3d)."),
		},
		Alias: []string{"prototipo", "prototype"},
	},
	{
		ID: "desenterrar", Tipo: Habilidad, Nombre: "Desenterrar", Ingles: "Unearth", Reglas: "702.84",
		Impreso: "Desenterrar {2}{W}. ({2}{W}: Regresa esta carta de tu cementerio al campo de batalla. Gana la habilidad de prisa. Exíliala al comienzo del próximo paso final o si fuera a dejar el campo de batalla. Activa la habilidad de desenterrar solo como un conjuro.)", Carta: "Secuaz chatarreño (BRO)",
		Secciones: []Seccion{
			queHace("Desde tu cementerio, pagando el coste y solo como un conjuro, devuelves la carta al campo de batalla con prisa. Se exilia al comienzo del siguiente paso final (702.84a)."),
			detalles("Si fuera a dejar el campo de batalla por cualquier motivo (morir, volver a la mano…), se exilia en su lugar (702.84a). No es lanzar la carta, sino una habilidad activada: lo que contrarresta hechizos no la detiene (ruling oficial)."),
			ojo("Si sacan la carta del cementerio antes de que se resuelva, la habilidad no hace nada (ruling oficial). Ver escenario E125."),
		},
		Alias:        []string{"desenterrar", "unearth"},
		Relacionadas: []string{"prisa", "exiliar"},
	},
	{
		ID: "modular", Tipo: Habilidad, Nombre: "Modular", Ingles: "Modular", Reglas: "702.43",
		Impreso: "Modular 1. (Esta criatura entra al campo de batalla con un contador +1/+1 sobre ella. Cuando muera, puedes poner sus contadores +1/+1 sobre la criatura artefacto objetivo.)", Carta: "Cazarratones arcoligado (MH2)",
		Secciones: []Seccion{
			queHace("Entra con N contadores +1/+1. Cuando muere, puedes poner sus contadores +1/+1 sobre una criatura artefacto objetivo (702.43a)."),
			detalles("Se cuentan los contadores que tenía justo antes de morir (ruling oficial). Solo puede recibirlos una criatura artefacto (702.43a)."),
		},
		Alias:        []string{"modular", "arcoligado", "arcbound"},
		Relacionadas: []string{"morir"},
	},
	{
		ID: "miriada", Tipo: Habilidad, Nombre: "Miríada", Ingles: "Myriad", Reglas: "702.116",
		Impreso: "Miríada. (Siempre que esta criatura ataque, por cada oponente que no sea el jugador defensor, puedes crear una ficha que es una copia de esta criatura que está girada y atacando a ese jugador o a un planeswalker que controla. Exilia las fichas al final del combate.)", Carta: "Tucaneros tabaxis (CLB)",
		Secciones: []Seccion{
			queHace("Cuando ataca, por cada oponente que no sea el jugador defensor, puedes crear una ficha copia girada y atacando a ese jugador o a uno de sus planeswalkers. Las fichas se exilian al final del combate (702.116a)."),
			detalles("En multijugador, como en Commander, sale una copia por cada uno de los otros oponentes (702.116a). Las copias no fueron declaradas atacantes: no disparan «siempre que ataque», ni su propia miríada (ruling oficial). Copian solo lo impreso, sin contadores ni Auras (ruling oficial)."),
			ojo("En una partida a dos no hace nada, porque el único oponente es el jugador defensor (ruling oficial)."),
		},
		Alias:        []string{"miriada", "myriad"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "suspender", Tipo: Habilidad, Nombre: "Suspender", Ingles: "Suspend", Reglas: "702.62",
		Impreso: "Suspender 2—{1}{B}. (En lugar de lanzar esta carta desde tu mano, paga {1}{B} y exíliala con dos contadores de tiempo sobre ella. Al comienzo de tu mantenimiento, remueve un contador de tiempo. Cuando remuevas el último, lánzala sin pagar su coste de maná.)", Carta: "Tutor profano (MH2)",
		Secciones: []Seccion{
			queHace("En vez de lanzarla desde la mano, pagas el coste de suspender y la exilias con N contadores de tiempo. Al comienzo de cada mantenimiento tuyo se quita uno; al quitar el último, puedes lanzarla sin pagar su coste de maná (702.62a)."),
			detalles("Solo puedes suspenderla cuando podrías lanzarla: un conjuro, en tu fase principal con la pila vacía (116.2f). Es una acción especial y la carta se exilia boca arriba (116.2f, ruling oficial). Si es una criatura, tiene prisa (702.62a). Los objetivos se eligen al lanzarla, no al suspenderla (ruling oficial)."),
			ojo("Si tiene {X}, al lanzarla así X vale 0 (107.3b). Si decides no lanzarla, se queda en el exilio (702.62a). Ver escenario E132."),
		},
		Alias:        []string{"suspender", "suspendida", "suspend", "contador de tiempo", "time counter"},
		Relacionadas: []string{"exiliar", "prisa"},
	},
	{
		ID: "esconder", Tipo: Habilidad, Nombre: "Esconder", Ingles: "Hideaway", Reglas: "702.75",
		Impreso: "Esconder 5. (Cuando este encantamiento entre al campo de batalla, mira las cinco primeras cartas de tu biblioteca, exilia una boca abajo y luego pon el resto en el fondo en un orden aleatorio.)", Carta: "Agitar a la muchedumbre (SNC)",
		Secciones: []Seccion{
			queHace("Cuando el permanente entra, miras las N primeras cartas de tu biblioteca, exilias una boca abajo y pones el resto en el fondo en orden aleatorio (702.75a). Otra habilidad de la carta dice cuándo puedes jugar la carta exiliada sin pagar su coste."),
			detalles("Quien controla el permanente puede mirar la carta exiliada (702.75a), y también quien lo haya controlado desde que se exilió (ruling oficial)."),
			ojo("Las cartas antiguas que dicen «Esconder» sin número funcionan como Esconder 4 y entran giradas (702.75b)."),
		},
		Alias:        []string{"esconder", "hideaway"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "tormenta", Tipo: Habilidad, Nombre: "Tormenta", Ingles: "Storm", Reglas: "702.40",
		Impreso: "Tormenta. (Cuando lances este hechizo, cópialo por cada hechizo lanzado antes que él en este turno. Puedes elegir nuevos objetivos para las copias.)", Carta: "Insurrección en auge (MH2)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo, se copia una vez por cada otro hechizo lanzado antes que él en este turno, y puedes elegir nuevos objetivos para cada copia (702.40a)."),
			detalles("Cuentan todos los hechizos lanzados antes en el turno, también los de los rivales, los lanzados desde fuera de la mano y los que fueron contrarrestados (702.40a, ruling oficial). Las copias no se lanzan, así que no cuentan para otra tormenta posterior (ruling oficial)."),
			ojo("Contrarrestar el hechizo original no afecta a las copias: hay que contrarrestarlas una a una (ruling oficial). Cada copia dispara Hechicería (ruling oficial). Ver escenario E136."),
		},
		Alias:        []string{"tormenta", "storm"},
		Relacionadas: []string{"hechiceria", "contrarrestar"},
	},
	{
		ID: "elegir-un-trasfondo", Tipo: Habilidad, Nombre: "Elegir un Trasfondo", Ingles: "Choose a Background", Reglas: "702.124k",
		Impreso: "Elige un Trasfondo. (Puedes tener un Trasfondo como un segundo comandante.)", Carta: "Abdel Adrian, pupilo de Gorion (CLB)",
		Secciones: []Seccion{
			queHace("En Commander te deja tener dos comandantes: esta carta y una carta de encantamiento legendario Trasfondo (702.124k)."),
			detalles("Un Trasfondo solo puede ser comandante junto a una carta con «Elige un Trasfondo», y esta habilidad no se combina con las otras de compañero (702.124k, 702.124f). La identidad de color del mazo es la de los dos juntos (702.124c). Los dos empiezan en la zona de mando, y el mazo tiene 100 cartas contándolos a ellos (702.124b); en un draft de Commander, las otras 58 (ruling oficial). Los Trasfondos suelen dar habilidades a las «criaturas comandante de las cuales eres propietario» (ruling oficial)."),
			ojo("Cada comandante lleva su propio impuesto y su propio daño de comandante: se pierde con 21 puntos de uno de ellos, no de la suma (702.124d). Ver escenario E137."),
		},
		Alias: []string{"trasfondo", "elige un trasfondo", "background", "choose a background", "comandante", "commander", "partner", "companero", "dos comandantes"},
	},
	{
		ID: "cascada", Tipo: Habilidad, Nombre: "Cascada", Ingles: "Cascade", Reglas: "702.85",
		Impreso: "Cascada. (Cuando lances este hechizo, exilia cartas de la parte superior de tu biblioteca hasta que exilies una carta que no sea tierra y que cueste menos. Puedes lanzarla sin pagar su coste de maná. Pon las cartas exiliadas en el fondo en un orden aleatorio.)", Carta: "Catarata volcánica (SOC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo, exilias cartas de la parte superior de tu biblioteca hasta exiliar una que no sea tierra y tenga menor valor de maná. Puedes lanzarla gratis si el hechizo resultante también tiene menor valor de maná. El resto va al fondo en orden aleatorio (702.85a)."),
			detalles("Se dispara al lanzar el hechizo, así que se resuelve antes que él, incluso si lo contrarrestan (ruling oficial). Las cartas se exilian boca arriba (ruling oficial). Exiliar es obligatorio: lo único opcional es lanzar la carta (ruling oficial)."),
			ojo("Si la carta tiene {X}, X vale 0 (107.3b). Ver escenario E128."),
		},
		Alias:        []string{"cascada", "cascade"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "metamorfosis", Tipo: Habilidad, Nombre: "Metamorfosis", Ingles: "Morph", Reglas: "702.37",
		Impreso: "Metamorfosis {B}. (Puedes lanzar esta carta boca abajo como una criatura 2/2 pagando {3}. Ponla boca arriba en cualquier momento pagando su coste de metamorfosis.)", Carta: "Arúspice siniestra (CLB)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta boca abajo, como una criatura 2/2 sin nombre ni texto, pagando {3} (702.37a). Cuando tengas prioridad, la pones boca arriba pagando su coste de metamorfosis (702.37e)."),
			detalles("Ponerla boca arriba es una acción especial: no usa la pila y no se puede responder (116.2b, 702.37e). Al ponerla boca arriba no se disparan sus «cuando entre», porque ya estaba en el campo de batalla (702.37e)."),
			ojo("Las reglas comunes de las cartas boca abajo están en la ficha «Criatura boca abajo» (708.2). Ver escenario E129."),
		},
		Alias:        []string{"metamorfosis", "morph"},
		Relacionadas: []string{"boca-abajo", "disfrazarse", "megametamorfosis"},
	},
	{
		ID: "demencia", Tipo: Habilidad, Nombre: "Demencia", Ingles: "Madness", Reglas: "702.35",
		Impreso: "Demencia {2}{R}. (Si descartas esta carta, exíliala. Cuando lo hagas, lánzala por su coste de demencia o ponla en tu cementerio.)", Carta: "Jóvenes incorregibles (J25)",
		Secciones: []Seccion{
			queHace("Si descartas la carta, va al exilio en vez de al cementerio, y entonces puedes lanzarla pagando su coste de demencia. Si no lo haces, va al cementerio (702.35a)."),
			detalles("Da igual por qué la descartes: para pagar un coste, por un efecto o por tener demasiadas cartas en la mano en la limpieza (ruling oficial). Se lanza al resolverse ese disparo, sin respetar el momento normal de su tipo: un conjuro con demencia se puede lanzar en el turno del rival (ruling oficial)."),
			ojo("No se puede descartar porque sí (ruling oficial). Sigue contando como carta descartada (ruling oficial). Ver escenario E130."),
		},
		Alias:        []string{"demencia", "madness"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "excavar", Tipo: Habilidad, Nombre: "Excavar", Ingles: "Delve", Reglas: "702.66",
		Impreso: "Excavar. (Cada carta que exilies de tu cementerio al lanzar este hechizo cuenta como un pago de {1}.)", Carta: "Hurgar en el tiempo (SOC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo, por cada maná genérico de su coste total puedes exiliar una carta de tu cementerio en vez de pagar ese maná (702.66a)."),
			detalles("Solo sustituye maná genérico, nunca el de color, y no puedes exiliar más cartas que ese genérico (ruling oficial). El valor de maná no cambia (ruling oficial). No es un coste alternativo, así que se combina con retrospectiva y similares (702.66b, ruling oficial)."),
		},
		Alias:        []string{"excavar", "delve"},
		Relacionadas: []string{"exiliar", "retrospectiva"},
	},
	{
		ID: "persistir", Tipo: Habilidad, Nombre: "Persistir", Ingles: "Persist", Reglas: "702.79",
		Impreso: "Persistir. (Cuando esta criatura muera, si no tenía contadores -1/-1 sobre ella, regrésala al campo de batalla bajo el control de su propietario con un contador -1/-1 sobre ella.)", Carta: "Kelpie del río (TDC)",
		Secciones: []Seccion{
			queHace("Cuando muere, si no tenía contadores -1/-1, vuelve al campo de batalla con un contador -1/-1 (702.79a)."),
			detalles("Vuelve como un objeto nuevo, sin las Auras, los Equipos ni los contadores que tenía (400.7, ruling oficial). Si le ponen un contador +1/+1, se anula con el -1/-1 y puede volver otra vez (704.5q, ruling oficial)."),
			ojo("Una ficha no vuelve, porque no puede volver al campo de batalla después de dejarlo (111.8). Ver escenario E131."),
		},
		Alias:        []string{"persistir", "persist"},
		Relacionadas: []string{"resiliencia", "morir"},
	},
	{
		ID: "resiliencia", Tipo: Habilidad, Nombre: "Resiliencia", Ingles: "Undying", Reglas: "702.93",
		Impreso: "Resiliencia. (Cuando esta criatura muera, si no tenía contadores +1/+1 sobre ella, regrésala al campo de batalla bajo el control de su propietario con un contador +1/+1.)", Carta: "Lobo joven (J22)",
		Secciones: []Seccion{
			queHace("Cuando muere, si no tenía contadores +1/+1, vuelve al campo de batalla con un contador +1/+1 (702.93a)."),
			detalles("Vuelve como un objeto nuevo (400.7). Un +1/+1 que no sea un contador, como el de una carta que mejora a tus criaturas, no le impide volver (ruling oficial)."),
			ojo("Una ficha no vuelve (111.8). Ver escenario E131."),
		},
		Alias:        []string{"resiliencia", "undying"},
		Relacionadas: []string{"persistir", "morir"},
	},
	{
		ID: "mutacion", Tipo: Habilidad, Nombre: "Mutación", Ingles: "Mutate", Reglas: "702.140, 731.2",
		Impreso: "Mutación {3}{R}. (Si lanzas este hechizo pagando su coste de mutación, ponlo sobre o bajo la criatura objetivo que no sea Humano de la cual eres propietario. Estas mutan en la criatura de la parte superior más todas las habilidades de debajo.)", Carta: "Fénix plumaeterna (MOC)",
		Secciones: []Seccion{
			queHace("Pagando el coste de mutación, lanzas la criatura apuntando a una criatura que no sea Humano y de la que seas propietario. Al resolverse, se pone encima o debajo de ella y forman una sola criatura (702.140a, 702.140c)."),
			detalles("La criatura mutada tiene las habilidades de todas sus cartas; todo lo demás (nombre, fuerza, resistencia…) sale de la de arriba (702.140e). No es una criatura nueva: no dispara «cuando entre» y, si la de debajo ya podía atacar, sigue pudiendo (731.2b, 731.2c)."),
			ojo("Si el objetivo deja de ser legal, entra como una criatura normal (702.140b). Si la criatura mutada deja el campo de batalla, todas sus cartas la dejan a la vez y cada una va a la zona que le toque, normalmente la misma; si una era tu comandante, puedes mandar solo esa a la zona de mando (731.3, 903.9c). Ver escenario E133."),
		},
		Alias:        []string{"mutacion", "mutar", "mutate"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},
	{
		ID: "escapatoria", Tipo: Habilidad, Nombre: "Escapatoria", Ingles: "Escape", Reglas: "702.138",
		Impreso: "Escapatoria—{3}{B}{B}, exiliar otras cuatro cartas de tu cementerio. (Puedes lanzar esta carta desde tu cementerio pagando su coste de escapatoria.)", Carta: "Espanto de la amargura (TDC)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta desde tu cementerio pagando su coste de escapatoria, que suele incluir exiliar otras cartas de tu cementerio (702.138a)."),
			detalles("Se lanza en el momento normal de su tipo (ruling oficial). A diferencia de retrospectiva, no se exilia: si es un instantáneo o un conjuro, vuelve al cementerio y puede escapar otra vez (ruling oficial). Lo de «escapa con…» solo se aplica si se lanzó con escapatoria (702.138c, 702.138d)."),
		},
		Alias:        []string{"escapatoria", "escapar", "escape"},
		Relacionadas: []string{"retrospectiva", "exiliar"},
	},

	// --- Tanda 6 (v1.27.0): colecciones de 2019-2020 y Commander ---
	{
		ID: "camarada", Tipo: Habilidad, Nombre: "Camarada", Ingles: "Partner", Reglas: "702.124h",
		Impreso: "Camarada. (Puedes tener dos comandantes si ambos tienen camarada.)", Carta: "Ardenn, arqueólogo intrépido (CMR)",
		Secciones: []Seccion{
			queHace("En Commander te deja tener dos comandantes si los dos tienen camarada (702.124h)."),
			detalles("La identidad de color del mazo es la de los dos juntos (702.124c). Los dos empiezan en la zona de mando (702.124b), y en Commander Draft puedes llevar dos copias del mismo si las cogiste (ruling oficial). No se combina con las otras variantes de esta habilidad ni con Elegir un Trasfondo (702.124f)."),
			ojo("Cada uno lleva su propio impuesto y su propio daño de comandante (702.124d)."),
		},
		Alias:        []string{"camarada", "partner", "dos comandantes"},
		Relacionadas: []string{"elegir-un-trasfondo", "impuesto-de-comandante", "dano-de-comandante"},
	},
	{
		ID: "companero", Tipo: Habilidad, Nombre: "Compañero", Ingles: "Companion", Reglas: "702.139",
		Impreso: "Compañero - Ninguna carta en tu mazo inicial tiene más de un mismo símbolo de maná en su coste de maná. (Si esta carta es el compañero que eliges, puedes pagar {3} para ponerla en tu mano desde fuera del juego como un conjuro.)", Carta: "Jegantha, Fuente de Maná (ECC)",
		Secciones: []Seccion{
			queHace("Antes de empezar puedes mostrar, de fuera del juego, una carta con compañero cuya condición cumpla tu mazo. Una vez por partida, en tu fase principal con la pila vacía, puedes pagar {3} y ponerla en tu mano (702.139a, 103.2b)."),
			detalles("Ponerla en la mano es una acción especial (116.2g). En un draft, «fuera del juego» es tu pool (400.11a). En Commander tiene que encajar en la identidad de color de tu comandante (903.11a)."),
			ojo("Solo se puede mostrar un compañero (103.2b). Las cartas antiguas dicen que se lanza desde fuera del juego: las reglas cambiaron (702.139a). Ver escenario E156."),
		},
		Alias:        []string{"companero", "companion"},
		Relacionadas: []string{"banquillo", "identidad-de-color"},
	},
	{
		ID: "insurgencia", Tipo: Habilidad, Nombre: "Insurgencia", Ingles: "Riot", Reglas: "702.136",
		Impreso: "Insurgencia. (Esta criatura entra al campo de batalla con lo que elijas: un contador +1/+1 o la habilidad de prisa.)", Carta: "Chamán del clamor (RNA)",
		Secciones: []Seccion{
			queHace("Al entrar eliges: un contador +1/+1 o prisa (702.136a)."),
			detalles("Se elige al entrar y nadie puede responder a la elección (ruling oficial). Si eliges prisa, la tiene para siempre, no solo ese turno (ruling oficial). Con varias insurgencias, eliges por separado para cada una (702.136b)."),
			ojo("Ver escenario E157."),
		},
		Alias:        []string{"insurgencia", "riot"},
		Relacionadas: []string{"prisa"},
	},
	{
		ID: "espectaculo", Tipo: Habilidad, Nombre: "Espectáculo", Ingles: "Spectacle", Reglas: "702.137",
		Impreso: "Espectáculo {1}{B}. (Puedes lanzar este hechizo por su coste de espectáculo en vez de por su coste de maná si un oponente perdió vidas este turno.)", Carta: "Jarana de los muertos (RNA)",
		Secciones: []Seccion{
			queHace("Puedes pagar el coste de espectáculo en vez del coste de maná si algún oponente perdió vidas este turno (702.137a)."),
			detalles("Basta con que perdiera vidas en algún momento del turno, aunque luego las recuperara (ruling oficial). No cambia cuándo lo puedes lanzar (ruling oficial)."),
			ojo("Ver escenario E158."),
		},
		Alias: []string{"espectaculo", "spectacle"},
	},
	{
		ID: "ultratumba", Tipo: Habilidad, Nombre: "Ultratumba", Ingles: "Afterlife", Reglas: "702.135",
		Impreso: "Ultratumba 2. (Cuando esta criatura muera, crea dos fichas de criatura Espíritu blancas y negras 1/1 con la habilidad de volar.)", Carta: "Ministrante de la obligación (RNA)",
		Secciones: []Seccion{
			queHace("Cuando muere, creas N fichas de criatura Espíritu blancas y negras 1/1 con la habilidad de volar (702.135a)."),
			detalles("Los bloqueos se declaran todos a la vez: si la criatura muere bloqueando, sus Espíritus llegan tarde para bloquear en ese combate (ruling oficial). Con varias ultratumbas, cada una se dispara por separado (702.135b)."),
			ojo("Ver escenario E159."),
		},
		Alias:        []string{"ultratumba", "afterlife", "espiritu"},
		Relacionadas: []string{"morir", "ficha"},
	},
	{
		ID: "replicar", Tipo: Habilidad, Nombre: "Replicar", Ingles: "Encore", Reglas: "702.141",
		Impreso: "Replicar {2}{W}. ({2}{W}, exiliar esta carta de tu cementerio: Por cada oponente, crea una ficha que es una copia que ataca a ese oponente este turno, si puede. Ganan la habilidad de prisa. Sacrifícalas al comienzo del próximo paso final. Activa esta habilidad solo como un conjuro.)", Carta: "Mensajera de Kinsbaile (CMR)",
		Secciones: []Seccion{
			queHace("Desde tu cementerio, solo como un conjuro, pagas el coste y exilias la carta: por cada oponente creas una ficha copia con prisa que tiene que atacarle este turno si puede. Las fichas se sacrifican al comienzo del siguiente paso final (702.141a)."),
			detalles("Exiliar la carta es parte del coste: una vez anunciada, nadie puede quitártela del cementerio para impedirlo (ruling oficial). Las fichas copian solo lo impreso en la carta (ruling oficial). Si una ficha no puede atacar, por ejemplo porque está girada, no ataca (ruling oficial)."),
			ojo("A dos jugadores sale una sola ficha (702.141a). Ver escenario E160."),
		},
		Alias:        []string{"replicar", "encore"},
		Relacionadas: []string{"ficha", "prisa"},
	},
	// --- Tanda 7 (v1.28.0): colecciones de 2017-2018 ---
	{
		ID: "secuela", Tipo: Habilidad, Nombre: "Secuela", Ingles: "Aftermath", Reglas: "702.127",
		Impreso: "Secuela. (Lanza este hechizo solo desde tu cementerio. Luego exílialo.)", Carta: "Alba (AKH)",
		Secciones: []Seccion{
			queHace("Va en la mitad derecha de algunas cartas partidas. Esa mitad solo se puede lanzar desde tu cementerio, y después se exilia (702.127a)."),
			detalles("Lo normal es lanzar la otra mitad desde la mano y, cuando la carta esté en el cementerio, la de secuela (ruling oficial). Lanzada desde el cementerio, se exilia tanto si se resuelve como si la contrarrestan (702.127a, ruling oficial)."),
			ojo("Las reglas comunes están en la ficha «Carta partida» (709.3). Ver escenario E170."),
		},
		Alias:        []string{"secuela", "aftermath"},
		Relacionadas: []string{"carta-partida"},
	},
	{
		ID: "ascender", Tipo: Habilidad, Nombre: "Ascender", Ingles: "Ascend", Reglas: "702.131",
		Impreso: "Ascender. (Si controlas diez o más permanentes, obtienes la bendición de la ciudad durante el resto del juego.)", Carta: "Orgullo de los conquistadores (RIX)",
		Secciones: []Seccion{
			queHace("Si controlas diez o más permanentes, obtienes la **bendición de la ciudad** para el resto de la partida (702.131a, 702.131b)."),
			detalles("Cuentan todos tus permanentes, también las tierras y las fichas (ruling oficial). La bendición no se pierde aunque luego bajes de diez (702.131b). En un instantáneo o un conjuro, se obtiene al resolverse (702.131a). Varios jugadores pueden tenerla a la vez (702.131c)."),
			ojo("Hace falta tener en juego algo con ascender, o resolver un hechizo que lo tenga: tener diez permanentes sin más no basta (ruling oficial). Ver escenario E172."),
		},
		Alias: []string{"ascender", "ascend", "bendicion de la ciudad", "city's blessing"},
	},
	{
		ID: "improvisar", Tipo: Habilidad, Nombre: "Improvisar", Ingles: "Improvise", Reglas: "702.126",
		Impreso: "Improvisar. (Tus artefactos pueden ayudar a lanzar este hechizo. Cada artefacto que gires una vez que termines de activar habilidades de maná paga {1}.)", Carta: "Inventor del Bastión (AER)",
		Secciones: []Seccion{
			queHace("Por cada maná genérico del coste puedes girar un artefacto tuyo enderezado en vez de pagarlo (702.126a)."),
			detalles("Solo paga maná genérico, nunca el de color (ruling oficial). Un artefacto que ya giraste para sacar maná no puede girarse otra vez (ruling oficial). No es un coste alternativo, así que se combina con otros (702.126b)."),
			ojo("Ver escenario E173."),
		},
		Alias:        []string{"improvisar", "improvise"},
		Relacionadas: []string{"convocar", "excavar"},
	},
	{
		ID: "embalsamar", Tipo: Habilidad, Nombre: "Embalsamar", Ingles: "Embalm", Reglas: "702.128",
		Impreso: "Embalsamar {5}{W}. ({5}{W}, exiliar esta carta de tu cementerio: Crea una ficha que es una copia de esta carta, excepto que es un Ángel Zombie blanco sin coste de maná. Activa la habilidad de embalsamar solo como un conjuro.)", Carta: "Ángel de las condenas (AKH)",
		Secciones: []Seccion{
			queHace("Desde tu cementerio, solo como un conjuro, pagas el coste y exilias la carta para crear una ficha que es una copia suya, pero blanca, Zombie y sin coste de maná (702.128a)."),
			detalles("La ficha copia solo lo impreso en la carta, y sus habilidades de «cuando entre» se disparan (ruling oficial). Exiliar la carta es parte del coste: nadie puede quitártela en respuesta (ruling oficial)."),
			ojo("Ver escenario E174."),
		},
		Alias:        []string{"embalsamar", "embalm"},
		Relacionadas: []string{"eternizar", "ficha"},
	},
	{
		ID: "eternizar", Tipo: Habilidad, Nombre: "Eternizar", Ingles: "Eternalize", Reglas: "702.129",
		Impreso: "Eternizar {3}{W}{W}. ({3}{W}{W}, exiliar esta carta de tu cementerio: Crea una ficha que es una copia de esta carta, excepto que es un Felino Zombie negro 4/4 sin coste de maná. Activa la habilidad de eternizar solo como un conjuro.)", Carta: "Acechador ornamentado (HOU)",
		Secciones: []Seccion{
			queHace("Como embalsamar, pero la ficha es **negra y 4/4**, además de Zombie y sin coste de maná (702.129a)."),
			detalles("El 4/4 sustituye la fuerza y la resistencia impresas, aunque fueran mayores (702.129a). Solo se activa como un conjuro, y exiliar la carta es parte del coste (702.129a, ruling oficial)."),
		},
		Alias:        []string{"eternizar", "eternalize"},
		Relacionadas: []string{"embalsamar", "ficha"},
	},
	{
		ID: "mentor", Tipo: Habilidad, Nombre: "Mentor", Ingles: "Mentor", Reglas: "702.134",
		Impreso: "Mentor. (Siempre que esta criatura ataque, pon un contador +1/+1 sobre la criatura atacante objetivo con menor fuerza.)", Carta: "Instructora de filos (GRN)",
		Secciones: []Seccion{
			queHace("Cuando ataca, pones un contador +1/+1 sobre otra criatura atacante que tenga **menos fuerza** que ella (702.134a)."),
			detalles("La fuerza se compara al elegir el objetivo y otra vez al resolverse; si ya no es menor, no hay contador (ruling oficial). Con varias instancias, cada una se dispara por separado (702.134b)."),
			ojo("Ver escenario E175."),
		},
		Alias: []string{"mentor"},
	},
	{
		ID: "recargar", Tipo: Habilidad, Nombre: "Recargar", Ingles: "Jump-start", Reglas: "702.133",
		Impreso: "Recargar. (Puedes lanzar esta carta desde tu cementerio descartando una carta además de pagar sus otros costes. Luego, exilia esta carta.)", Carta: "Perspicacia de la quimista (GRN)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el instantáneo o el conjuro desde tu cementerio descartando una carta además de pagar su coste; después se exilia (702.133a)."),
			detalles("Respeta el momento normal de su tipo (ruling oficial). Se exilia aunque la contrarresten (ruling oficial)."),
			ojo("Ver escenario E176."),
		},
		Alias:        []string{"recargar", "jump-start", "jump start"},
		Relacionadas: []string{"retrospectiva"},
	},
	{
		ID: "afligir", Tipo: Habilidad, Nombre: "Afligir", Ingles: "Afflict", Reglas: "702.130",
		Impreso: "Afligir 2. (Siempre que esta criatura sea bloqueada, el jugador defensor pierde 2 vidas.)", Carta: "Eterno de las verdades amargas (HOU)",
		Secciones: []Seccion{
			queHace("Cuando la bloquean, el jugador defensor pierde N vidas (702.130a)."),
			detalles("Se dispara una vez, aunque la bloqueen varias criaturas (ruling oficial). Es pérdida de vidas, no daño, y ocurre antes del daño de combate (ruling oficial)."),
			ojo("Ver escenario E177."),
		},
		Alias: []string{"afligir", "afflict"},
	},
	{
		ID: "camarada-de", Tipo: Habilidad, Nombre: "Camarada de [nombre]", Ingles: "Partner with", Reglas: "702.124j",
		Impreso: "Camarada de Alisaie Leveilleur. (Cuando esta criatura entre, el jugador objetivo puede poner a Alisaie Leveilleur en su mano desde su biblioteca y luego barajar.)", Carta: "Alphinaud Leveilleur (FIC)",
		Secciones: []Seccion{
			queHace("Dos cosas. En Commander, las dos cartas que se nombran pueden ser juntas tus comandantes. Y cuando entra, un jugador objetivo puede buscar la otra carta en su biblioteca y ponerla en su mano (702.124j)."),
			detalles("La búsqueda funciona en cualquier partida, no solo en Commander, y se puede elegir como objetivo a otro jugador (ruling oficial). Solo puede ir de comandante con la carta que nombra (ruling oficial)."),
			ojo("Ver escenario E181."),
		},
		Alias:        []string{"camarada de", "partner with"},
		Relacionadas: []string{"camarada", "comandante"},
	},

	// --- Tanda 7 (v1.28.0): clásicas de cubo ---
	{
		ID: "recuperar", Tipo: Habilidad, Nombre: "Recuperar", Ingles: "Buyback", Reglas: "702.27",
		Impreso: "Recuperar {3}. (Puedes pagar {3} adicionales al lanzar este hechizo. Si lo haces, pon esta carta en tu mano en cuanto se resuelva.)", Carta: "Reiterar (TSR)",
		Secciones: []Seccion{
			queHace("Es un coste adicional opcional: si lo pagas, al resolverse el hechizo vuelve a tu mano en vez de ir al cementerio (702.27a)."),
			detalles("Solo vuelve si se resuelve: si lo contrarrestan, va al cementerio (702.27a)."),
			ojo("Ver escenario E182."),
		},
		Alias: []string{"recuperar", "buyback"},
	},
	{
		ID: "eco", Tipo: Habilidad, Nombre: "Eco", Ingles: "Echo", Reglas: "702.30",
		Impreso: "Eco {2}{B}. (Al comienzo de tu mantenimiento, si esto entró bajo tu control desde el comienzo de tu último mantenimiento, sacrifícalo a menos que pagues su coste de eco.)", Carta: "Triturahuesos (MOC)",
		Secciones: []Seccion{
			queHace("Al comienzo de tu primer mantenimiento con el permanente, pagas su coste de eco o lo sacrificas (702.30a)."),
			detalles("También se dispara si acabas de ganar su control (ruling oficial). Pagar es opcional: si no puedes o no quieres, lo sacrificas (ruling oficial)."),
			ojo("Ver escenario E183."),
		},
		Alias:        []string{"eco", "echo"},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "dragar", Tipo: Habilidad, Nombre: "Dragar", Ingles: "Dredge", Reglas: "702.52",
		Impreso: "Dragar 3. (Si fueras a robar una carta, en vez de eso, puedes moler tres cartas. Si lo haces, regresa esta carta de tu cementerio a tu mano.)", Carta: "Vida desde el barro (TDC)",
		Secciones: []Seccion{
			queHace("Con la carta en tu cementerio, cada vez que fueras a robar puedes, en su lugar, moler N cartas y devolverla a tu mano (702.52a)."),
			detalles("Necesitas tener al menos N cartas en la biblioteca (702.52b). Sirve para cualquier robo, no solo el del paso de robar; pero un efecto que «pone en tu mano» no es robar (ruling oficial). Si robas varias cartas, cada robo se sustituye por separado (ruling oficial)."),
			ojo("Ver escenario E184."),
		},
		Alias:        []string{"dragar", "dredge"},
		Relacionadas: []string{"moler"},
	},
	{
		ID: "evolucionar", Tipo: Habilidad, Nombre: "Evolucionar", Ingles: "Evolve", Reglas: "702.100",
		Impreso: "Evolucionar. (Siempre que una criatura que controlas entre, si la fuerza o la resistencia de esa criatura es mayor que la de esta criatura, pon un contador +1/+1 sobre esta criatura.)", Carta: "Maga del entendimiento (FIC)",
		Secciones: []Seccion{
			queHace("Cuando entra otra criatura tuya con más fuerza **o** más resistencia que esta, recibe un contador +1/+1 (702.100a)."),
			detalles("Se compara fuerza con fuerza y resistencia con resistencia, y se vuelve a comprobar al resolverse (ruling oficial). Los contadores con los que entra la otra criatura cuentan (ruling oficial)."),
			ojo("Ver escenario E185."),
		},
		Alias: []string{"evolucionar", "evolve"},
	},
	{
		ID: "infectar", Tipo: Habilidad, Nombre: "Infectar", Ingles: "Infect", Reglas: "702.90",
		Impreso: "Infectar. (Esta criatura hace daño a las criaturas en forma de contadores -1/-1 y a los jugadores en forma de contadores de veneno.)", Carta: "Myr de la plaga (ONC)",
		Secciones: []Seccion{
			queHace("Su daño a las criaturas se convierte en contadores -1/-1, y a los jugadores, en contadores de veneno en vez de pérdida de vidas (702.90b, 702.90c)."),
			detalles("Con 10 contadores de veneno se pierde la partida; en Gigante de dos cabezas, el equipo pierde con 15 (704.5c, 704.6b). Sigue siendo daño a todos los efectos: con vínculo vital, ganas vidas (ruling oficial). Los contadores -1/-1 se quedan sobre la criatura (ruling oficial)."),
			ojo("Ver escenario E186."),
		},
		Alias:        []string{"infectar", "infect"},
		Relacionadas: []string{"contadores-de-veneno", "toxico", "contadores-mas-menos"},
	},
	{
		ID: "debilitar", Tipo: Habilidad, Nombre: "Debilitar", Ingles: "Wither", Reglas: "702.80",
		Impreso: "Vuela, debilitar.", Carta: "Tirano de la loma espina rocosa (ECL)",
		Secciones: []Seccion{
			queHace("Su daño a las criaturas se convierte en contadores -1/-1 (702.80a)."),
			detalles("Vale para cualquier daño, de combate o no (ruling oficial). Esos contadores no se van al final del turno: en la limpieza solo se borra el daño (514.2). A los jugadores les hace daño normal (702.80a)."),
		},
		Alias:        []string{"debilitar", "wither"},
		Relacionadas: []string{"infectar", "contadores-mas-menos"},
	},
	{
		ID: "aniquilador", Tipo: Habilidad, Nombre: "Aniquilador", Ingles: "Annihilator", Reglas: "702.86",
		Impreso: "Vuela, aniquilador 1.", Carta: "Errante vacío (MH3)",
		Secciones: []Seccion{
			queHace("Cuando ataca, el jugador defensor sacrifica N permanentes (702.86a)."),
			detalles("El defensor elige cuáles, y se hace antes de declarar bloqueos: lo sacrificado no puede bloquear (ruling oficial). Con varias instancias, cada una se dispara por separado (702.86b)."),
			ojo("Ver escenario E187."),
		},
		Alias:        []string{"aniquilador", "annihilator"},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "exaltado", Tipo: Habilidad, Nombre: "Exaltado", Ingles: "Exalted", Reglas: "702.83",
		Impreso: "Exaltado. (Siempre que una criatura que controlas ataque sola, esa criatura obtiene +1/+1 hasta el final del turno.)", Carta: "Jerarca innoble (ECC)",
		Secciones: []Seccion{
			queHace("Cuando una criatura tuya ataca sola, obtiene +1/+1 hasta el final del turno, por cada exaltado que tengas (702.83a)."),
			detalles("«Sola» significa que es la única criatura declarada atacante, contando también las de tu compañero de equipo (702.83b, ruling oficial). Cada instancia se dispara por separado (113.2c)."),
			ojo("Ver escenario E188."),
		},
		Alias: []string{"exaltado", "exalted"},
	},
	{
		ID: "velo", Tipo: Habilidad, Nombre: "Velo", Ingles: "Shroud", Reglas: "702.18",
		Impreso: "Velo.", Carta: "Pináculo helicoidal (SPG)",
		Secciones: []Seccion{
			queHace("No puede ser objetivo de **ningún** hechizo ni habilidad, tampoco de los tuyos (702.18a)."),
			detalles("Esa es la diferencia con antimaleficio, que solo protege de los rivales (702.11b). Los efectos que no hacen objetivo, como «destruye todas las criaturas», sí le afectan (115.10a)."),
			ojo("Ver escenario E189."),
		},
		Alias:        []string{"velo", "shroud"},
		Relacionadas: []string{"antimaleficio", "objetivo"},
	},
	{
		ID: "inspirar-temor", Tipo: Habilidad, Nombre: "Inspirar temor", Ingles: "Fear", Reglas: "702.36",
		Impreso: "Inspirar temor. (Esta criatura no puede ser bloqueada excepto por criaturas artefacto y/o criaturas negras.)", Carta: "Garganta chillona (ECC)",
		Secciones: []Seccion{
			queHace("Solo la pueden bloquear criaturas artefacto o criaturas negras (702.36b)."),
			detalles("Tenerla dos veces no suma nada (702.36c)."),
		},
		Alias:        []string{"inspirar temor", "fear", "temor"},
		Relacionadas: []string{"intimidar"},
	},
	{
		ID: "intimidar", Tipo: Habilidad, Nombre: "Intimidar", Ingles: "Intimidate", Reglas: "702.13",
		Impreso: "Intimidar. (Esta criatura no puede ser bloqueada excepto por criaturas artefacto y/o criaturas que compartan un color con ella.)", Carta: "Primordial sepulcral (FIC)",
		Secciones: []Seccion{
			queHace("Solo la pueden bloquear criaturas artefacto o criaturas que compartan algún color con ella (702.13b)."),
			detalles("Tenerla dos veces no suma nada (702.13c)."),
			ojo("Ver escenario E190."),
		},
		Alias:        []string{"intimidar", "intimidate"},
		Relacionadas: []string{"inspirar-temor"},
	},
	{
		ID: "arma-viviente", Tipo: Habilidad, Nombre: "Arma viviente", Ingles: "Living weapon", Reglas: "702.92",
		Impreso: "Arma viviente. (Cuando este Equipo entre al campo de batalla, crea una ficha de criatura Germen Pirexiano negra 0/0 y luego anéxalo a ella.)", Carta: "Ariete craneano (MH3)",
		Secciones: []Seccion{
			queHace("Cuando el Equipo entra, crea una ficha de Germen 0/0 y se le anexa (702.92a)."),
			detalles("Si mueves el Equipo a otra criatura, el Germen se queda 0/0 y muere (ruling oficial). Si destruyen al Germen, el Equipo se queda en el campo de batalla (ruling oficial)."),
			ojo("Ver escenario E191."),
		},
		Alias:        []string{"arma viviente", "living weapon", "germen"},
		Relacionadas: []string{"equipar"},
	},
	{
		ID: "rebote", Tipo: Habilidad, Nombre: "Rebote", Ingles: "Rebound", Reglas: "702.88",
		Impreso: "Rebote. (Si lanzas este hechizo de tu mano, exílialo en cuanto se resuelve. Al comienzo de tu próximo mantenimiento, puedes lanzar esta carta desde el exilio sin pagar su coste de maná.)", Carta: "Mundo en guerra (ROE)",
		Secciones: []Seccion{
			queHace("Si lanzaste el hechizo desde tu mano, al resolverse se exilia, y al comienzo de tu siguiente mantenimiento puedes lanzarlo gratis desde el exilio (702.88a)."),
			detalles("Si lo contrarrestan, no rebota: va al cementerio (ruling oficial). La segunda vez, al resolverse va al cementerio (ruling oficial). Las copias no rebotan, porque no se lanzan desde la mano (ruling oficial)."),
			ojo("Ver escenario E192."),
		},
		Alias:        []string{"rebote", "rebound"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "sobrecarga", Tipo: Habilidad, Nombre: "Sobrecarga", Ingles: "Overload", Reglas: "702.96",
		Impreso: `Sobrecarga {4}{R}. (Puedes lanzar este hechizo por su coste de sobrecarga. Si lo haces, cambia "el artefacto objetivo" en su texto por "cada artefacto".)`, Carta: "Ráfaga vandálica (MSC)",
		Secciones: []Seccion{
			queHace("Es un coste alternativo: si lo pagas, en el texto del hechizo «objetivo» pasa a ser «cada» (702.96a)."),
			detalles("Como ya no hace objetivo, afecta también a lo que tiene antimaleficio o protección (702.96b, ruling oficial). Pero si el hechizo hace daño, la protección sigue previniendo ese daño (702.16e, ruling oficial). Si lo lanzas «sin pagar su coste de maná», no puedes usar la sobrecarga (ruling oficial)."),
			ojo("Ver escenario E193."),
		},
		Alias:        []string{"sobrecarga", "overload"},
		Relacionadas: []string{"objetivo", "antimaleficio"},
	},
	{
		ID: "fabricar", Tipo: Habilidad, Nombre: "Fabricar", Ingles: "Fabricate", Reglas: "702.123",
		Impreso: "Fabricar 2. (Cuando esta criatura entre, pon dos contadores +1/+1 sobre ella o crea dos fichas de criatura artefacto Servo incoloras 1/1.)", Carta: "Ángel de la invención (TDC)",
		Secciones: []Seccion{
			queHace("Cuando entra, eliges: N contadores +1/+1 sobre ella o N fichas de Servo 1/1 (702.123a)."),
			detalles("Se elige al resolverse, y el rival puede responder antes (ruling oficial). Si la criatura ya no está, creas los Servos (ruling oficial)."),
			ojo("Ver escenario E194."),
		},
		Alias:        []string{"fabricar", "fabricate", "servo"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "desandar", Tipo: Habilidad, Nombre: "Desandar", Ingles: "Retrace", Reglas: "702.81",
		Impreso: "Desandar. (Puedes lanzar esta carta desde tu cementerio descartando una carta de tierra además de pagar sus otros costes.)", Carta: "Aguijonazos del caos (SOC)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta desde tu cementerio descartando una carta de tierra además de pagar su coste (702.81a)."),
			detalles("No se exilia: vuelve al cementerio y puedes repetirlo mientras tengas tierras que descartar (ruling oficial)."),
		},
		Alias:        []string{"desandar", "retrace"},
		Relacionadas: []string{"retrospectiva", "recargar"},
	},
	{
		ID: "cruza-tierra", Tipo: Habilidad, Nombre: "Cruza [tipo de tierra]", Ingles: "Landwalk", Reglas: "702.14",
		Impreso: "Cruza bosques. (Esta criatura no puede ser bloqueada mientras el jugador defensor controle un Bosque.)", Carta: "Mordicolmillos, general ardilla (BLC)",
		Secciones: []Seccion{
			queHace("No se puede bloquear si el jugador defensor controla una tierra del tipo indicado: «cruza islas», «cruza bosques»… (702.14c)."),
			detalles("Vale cualquier tierra con ese tipo, aunque no sea básica (702.14c). Tenerla dos veces no suma nada (702.14e)."),
			ojo("Ver escenario E195."),
		},
		Alias: []string{"cruza", "cruza islas", "cruza bosques", "cruza montanas", "cruza pantanos", "cruza llanuras", "landwalk", "islandwalk", "forestwalk", "swampwalk", "mountainwalk"},
	},

	// --- Tanda 7 (v1.28.0): Commander y multijugador ---
	{
		ID: "reyerta", Tipo: Habilidad, Nombre: "Reyerta", Ingles: "Melee", Reglas: "702.121",
		Impreso: "Reyerta. (Siempre que esta criatura ataque, obtiene +1/+1 hasta el final del turno por cada oponente al que atacaste este combate.)", Carta: "Colona feroz (TRC)",
		Secciones: []Seccion{
			queHace("Cuando ataca, obtiene +1/+1 hasta el final del turno por cada oponente al que atacaste con alguna criatura en ese combate (702.121a)."),
			detalles("Cuentan oponentes, no criaturas: a dos jugadores, +1/+1 si alguna de tus criaturas ataca al rival. Atacar solo a sus planeswalkers o batallas no cuenta (ruling oficial). Las criaturas que entran atacando no cuentan, y si la propia criatura entra atacando, no se dispara (ruling oficial)."),
			ojo("Ver escenario E205."),
		},
		Alias:        []string{"reyerta", "melee"},
		Relacionadas: []string{"partida-multijugador"},
	},
	// --- Tanda 8 (v1.29.0): colecciones de 2015-2016 ---
	{
		ID: "megametamorfosis", Tipo: Habilidad, Nombre: "Megametamorfosis", Ingles: "Megamorph", Reglas: "702.37b",
		Impreso: "Megametamorfosis {6}{G}. (Puedes lanzar esta carta boca abajo como una criatura 2/2 pagando {3}. Ponla boca arriba en cualquier momento pagando su coste de megametamorfosis y pon un contador +1/+1 sobre ella.)", Carta: "Krotiq ciempiés (DTK)",
		Secciones: []Seccion{
			queHace("Es una metamorfosis con premio: la lanzas boca abajo como una 2/2 pagando {3} y, si la pones boca arriba pagando su coste de megametamorfosis, recibe además un contador +1/+1 (702.37b)."),
			detalles("Un coste de megametamorfosis es un coste de metamorfosis, así que todo lo de metamorfosis le vale (702.37b). Ponerla boca arriba es una acción especial que no usa la pila (116.2b)."),
			ojo("El contador solo se pone si la volteas pagando ese coste, no si otro efecto la pone boca arriba (702.37b). Ver escenario E219."),
		},
		Alias:        []string{"megametamorfosis", "megamorph"},
		Relacionadas: []string{"metamorfosis", "boca-abajo"},
	},
	{
		ID: "prestigio", Tipo: Habilidad, Nombre: "Prestigio", Ingles: "Renown", Reglas: "702.112",
		Impreso: "Prestigio 2. (Cuando esta criatura haga daño de combate a un jugador, si no tiene prestigio, pon dos contadores +1/+1 sobre ella y gana prestigio.)", Carta: "Castellana de la ciudadela (ORI)",
		Secciones: []Seccion{
			queHace("La primera vez que hace daño de combate a un jugador, recibe N contadores +1/+1 y gana prestigio (702.112a)."),
			detalles("Solo una vez: si ya tiene prestigio, no hace nada (702.112a, 702.112c). El daño a planeswalkers o criaturas, o el que no es de combate, no lo dispara (ruling oficial). Lo pierde si deja el campo de batalla (702.112b)."),
			ojo("Ver escenario E220."),
		},
		Alias: []string{"prestigio", "renown", "renowned"},
	},
	{
		ID: "despertar", Tipo: Habilidad, Nombre: "Despertar", Ingles: "Awaken", Reglas: "702.113",
		Impreso: "Despertar 4—{4}{W}{U}. (Si lanzas este hechizo por {4}{W}{U}, pon además cuatro contadores +1/+1 sobre la tierra objetivo que controlas y esta se convierte en una criatura Elemental 0/0 con la habilidad de prisa. Sigue siendo una tierra).", Carta: "Géiser de la Turbulencia (BFZ)",
		Secciones: []Seccion{
			queHace("Si lanzas el hechizo por su coste de despertar, además de su efecto pones N contadores +1/+1 sobre una tierra tuya, que pasa a ser una criatura Elemental 0/0 con prisa. Sigue siendo una tierra (702.113a)."),
			detalles("La tierra conserva sus tipos y sus habilidades de maná: un Bosque despertado sigue dando {G} (ruling oficial). Es un coste alternativo (702.113a), y si no lo pagas, el hechizo no apunta a ninguna tierra (702.113b)."),
			ojo("Si la tierra muere, pierdes la tierra. Ver escenario E221."),
		},
		Alias: []string{"despertar", "awaken"},
	},
	{
		ID: "impulso", Tipo: Habilidad, Nombre: "Impulso", Ingles: "Surge", Reglas: "702.117",
		Impreso: "Impulso {3}{R}{R}. (Puedes lanzar este hechizo por su coste de impulso si tú o un compañero de equipo lanzaron otro hechizo este turno.)", Carta: "Tirano de Valakut (OGW)",
		Secciones: []Seccion{
			queHace("Puedes pagar el coste de impulso en vez del coste de maná si tú, o un compañero de equipo, ya lanzasteis otro hechizo este turno (702.117a)."),
			detalles("Vale cualquier hechizo lanzado antes en el turno: uno que ya se resolvió, uno contrarrestado o, para un instantáneo, uno que aún está en la pila (ruling oficial). El valor de maná no cambia (ruling oficial)."),
			ojo("Ver escenario E222."),
		},
		Alias: []string{"impulso", "surge"},
	},
	{
		ID: "rapidez", Tipo: Habilidad, Nombre: "Rapidez", Ingles: "Dash", Reglas: "702.109",
		Impreso: "Rapidez {1}{R}. (Puedes lanzar este hechizo por su coste de rapidez. Si lo haces, gana la habilidad de prisa y regresa del campo de batalla a la mano de su propietario al comienzo del próximo paso final.)", Carta: "Zurgo, el campanero (DTK)",
		Secciones: []Seccion{
			queHace("Puedes lanzar la criatura por su coste de rapidez. Si lo haces, tiene prisa y vuelve a la mano de su propietario al comienzo del siguiente paso final (702.109a)."),
			detalles("Sigue siendo lanzarla: va a la pila, se puede contrarrestar y se lanza en el momento normal de una criatura (ruling oficial). No estás obligado a atacar con ella (ruling oficial). Un permanente que entre como copia suya, o que pase a serlo, no tiene prisa ni vuelve a la mano (ruling oficial)."),
			ojo("Ver escenario E223."),
		},
		Alias:        []string{"rapidez", "dash"},
		Relacionadas: []string{"prisa", "irrupcion"},
	},
	{
		ID: "escurridizo", Tipo: Habilidad, Nombre: "Escurridizo", Ingles: "Skulk", Reglas: "702.118",
		Impreso: "Escurridizo. (Esta criatura no puede ser bloqueada por criaturas con mayor fuerza que ella.)", Carta: "Ratas putrefactas (SOI)",
		Secciones: []Seccion{
			queHace("No la pueden bloquear criaturas con **más fuerza** que ella (702.118b)."),
			detalles("Solo importa al declarar bloqueos: cambiar la fuerza después no la desbloquea (ruling oficial). Tenerla dos veces no suma nada (702.118c)."),
			ojo("Ver escenario E224."),
		},
		Alias: []string{"escurridizo", "skulk"},
	},
	{
		ID: "ingerir", Tipo: Habilidad, Nombre: "Ingerir", Ingles: "Ingest", Reglas: "702.115",
		Impreso: "Ingerir. (Siempre que esta criatura haga daño de combate a un jugador, ese jugador exilia la primera carta de su biblioteca.)", Carta: "Comedor de las profundidades (BFZ)",
		Secciones: []Seccion{
			queHace("Cuando hace daño de combate a un jugador, ese jugador exilia la primera carta de su biblioteca (702.115a)."),
			detalles("La carta se exilia boca arriba (406.3). Si no le quedan cartas, no pasa nada: no pierde hasta que tenga que robar (ruling oficial)."),
		},
		Alias:        []string{"ingerir", "ingest"},
		Relacionadas: []string{"exiliar", "vacio"},
	},
	{
		ID: "expandir", Tipo: Habilidad, Nombre: "Expandir", Ingles: "Escalate", Reglas: "702.120",
		Impreso: "Expandir {1}. (Paga este coste por cada modo que elijas además del primero.)", Carta: "Alianza salvaje (EMN)",
		Secciones: []Seccion{
			queHace("En hechizos con varios modos, pagas el coste de expandir una vez por cada modo que elijas además del primero (702.120a)."),
			detalles("Eliges todos los modos a la vez, y cada uno solo una vez (ruling oficial). Las rebajas de coste se aplican también a lo pagado por expandir (ruling oficial). Si lo lanzas sin pagar su coste de maná, el expandir sí lo pagas (ruling oficial)."),
			ojo("Ver escenario E225."),
		},
		Alias: []string{"expandir", "escalate"},
	},
	// --- Tanda 9 (v1.30.0): colecciones de 2013-2014 ---
	{
		ID: "fusionar", Tipo: Habilidad, Nombre: "Fusionar", Ingles: "Fuse", Reglas: "702.102",
		Impreso: "Fusionar. (Puedes lanzar una o las dos mitades de esta carta desde tu mano.)", Carta: "Estropear (DMC)",
		Secciones: []Seccion{
			queHace("En una carta partida, si la lanzas desde tu mano puedes lanzar las dos mitades a la vez como un solo hechizo, pagando los dos costes (702.102a, 702.102c)."),
			detalles("Al resolverse, primero se hace lo de la mitad izquierda y después lo de la derecha (702.102d). El hechizo fusionado tiene las características de las dos mitades juntas, valor de maná incluido (702.102b, 709.4d)."),
			ojo("Solo desde la mano: lanzada desde otra zona, solo puedes elegir una mitad (702.102a, ruling oficial). Ver escenario E236."),
		},
		Alias:        []string{"fusionar", "fuse", "fusionado"},
		Relacionadas: []string{"carta-partida"},
	},
	{
		ID: "extorsionar", Tipo: Habilidad, Nombre: "Extorsionar", Ingles: "Extort", Reglas: "702.101",
		Impreso: "Extorsionar. (Siempre que lances un hechizo, puedes pagar {W/B}. Si lo haces, cada oponente pierde 1 vida y tú ganas esa cantidad de vidas.)", Carta: "Confesor de Vizkopa (GTC)",
		Secciones: []Seccion{
			queHace("Cada vez que lanzas un hechizo, puedes pagar {W/B}: cada oponente pierde 1 vida y tú ganas tantas vidas como perdieron en total (702.101a)."),
			detalles("Cada extorsionar se dispara por separado, esté en el mismo permanente o en otro, y en cada uno solo puedes pagar una vez; decides al resolverse (702.101a, 702.101b, ruling oficial). Se resuelve antes que el hechizo, aunque luego lo contrarresten (ruling oficial). No hace objetivo (ruling oficial)."),
			ojo("Ver escenario E237."),
		},
		Alias: []string{"extorsionar", "extort"},
	},
	{
		ID: "cifrar", Tipo: Habilidad, Nombre: "Cifrar", Ingles: "Cipher", Reglas: "702.99",
		Impreso: "Cifrar. (Luego puedes exiliar esta carta de hechizo, cifrándola en una criatura que controles. Siempre que esa criatura haga daño de combate a un jugador, su controlador puede lanzar una copia de la carta cifrada sin pagar su coste de maná.)", Carta: "Locura susurrante (GTC)",
		Secciones: []Seccion{
			queHace("Al resolverse el instantáneo o el conjuro, puedes exiliarlo «cifrado» en una criatura tuya. Cada vez que esa criatura haga daño de combate a un jugador, puedes lanzar gratis una copia de la carta (702.99a)."),
			detalles("Sigue cifrada mientras la carta siga exiliada y la criatura en el campo de batalla, aunque cambie de controlador (702.99c); quien la controle es quien lanza la copia (ruling oficial). La copia se lanza al resolverse el disparo, sin respetar el momento de su tipo (ruling oficial)."),
			ojo("Si el hechizo no se resuelve, no se cifra y va al cementerio (ruling oficial). Ver escenario E238."),
		},
		Alias: []string{"cifrar", "cifrada", "cipher", "encoded"},
	},
	{
		ID: "tributo", Tipo: Habilidad, Nombre: "Tributo", Ingles: "Tribute", Reglas: "702.104",
		Impreso: "Tributo 1. (En cuanto esta criatura entre al campo de batalla, el oponente de tu elección puede colocar un contador +1/+1 sobre ella.)", Carta: "Fanático de Xenagos (BNG)",
		Secciones: []Seccion{
			queHace("Al entrar la criatura, eliges un oponente, y él decide si entra con N contadores +1/+1 más (702.104a). Si no paga el tributo, la carta suele darte otro premio (702.104b)."),
			detalles("Se decide mientras entra: ya no se puede responder al hechizo, y si no se paga, el premio se dispara antes de que nadie pueda actuar (ruling oficial)."),
			ojo("Ver escenario E239."),
		},
		Alias: []string{"tributo", "tribute"},
	},
	{
		ID: "supervivencia", Tipo: Habilidad, Nombre: "Supervivencia", Ingles: "Outlast", Reglas: "702.107",
		Impreso: "Supervivencia {G}. ({G}, {T}: Pon un contador +1/+1 sobre esta criatura. Activa la habilidad de supervivencia solo como un conjuro.)", Carta: "Capitana del cargadermo (KTK)",
		Secciones: []Seccion{
			queHace("Pagando el coste y girándola, solo como un conjuro, le pones un contador +1/+1 (702.107a)."),
			detalles("Como su coste lleva {T}, no se puede usar el turno en que llega, salvo que tenga prisa (302.6, ruling oficial)."),
			ojo("No confundir con la palabra de habilidad Sobrevivir (Survival), que es otra cosa. Ver escenario E240."),
		},
		Alias:        []string{"supervivencia", "outlast"},
		Relacionadas: []string{"sobrevivir", "mareo-de-invocacion"},
	},
	{
		ID: "destronar", Tipo: Habilidad, Nombre: "Destronar", Ingles: "Dethrone", Reglas: "702.105",
		Impreso: "Destronar. (Siempre que esta criatura ataque al jugador con mayor cantidad de vidas o empatado con la mayor cantidad de vidas, pon un contador +1/+1 sobre ella.)", Carta: "Flagelo del trono (TDC)",
		Secciones: []Seccion{
			queHace("Cuando ataca al jugador que tiene más vidas, o que está empatado con el que más, recibe un contador +1/+1 (702.105a)."),
			detalles("Una vez disparada, da igual si las vidas cambian antes de resolverse (ruling oficial). El contador llega antes de declarar bloqueos (ruling oficial)."),
			ojo("Ver escenario E241."),
		},
		Alias:        []string{"destronar", "dethrone"},
		Relacionadas: []string{"partida-multijugador"},
	},
	{
		ID: "multiestimulo", Tipo: Habilidad, Nombre: "Multiestímulo", Ingles: "Multikicker", Reglas: "702.33c",
		Impreso: "Multiestímulo {2}. (Puedes pagar {2} adicionales tantas veces como quieras al lanzar este hechizo.)", Carta: "Cáliz flujo eterno (TRC)",
		Secciones: []Seccion{
			queHace("Es un estímulo que puedes pagar tantas veces como quieras al lanzar el hechizo (702.33c). La carta dice qué gana por cada vez."),
			detalles("Un coste de multiestímulo es un coste de estímulo (702.33c). Una copia del hechizo está estimulada las mismas veces, también la ficha en que se convierte si es de permanente; en cambio, un permanente que copia a otro que ya estaba en el campo de batalla no lo está (707.10f, ruling oficial)."),
			ojo("Ver escenario E242."),
		},
		Alias:        []string{"multiestimulo", "multikicker", "estimulado"},
		Relacionadas: []string{"estimulo"},
	},
	// --- Tanda 10 (v1.31.0): colecciones de 2011-2012 ---
	{
		ID: "unir-almas", Tipo: Habilidad, Nombre: "Unir almas", Ingles: "Soulbond", Reglas: "702.95",
		Impreso: "Unir almas. (Puedes emparejar esta criatura con otra criatura no emparejada cuando cualquiera de ellas entre al campo de batalla. Permanecen emparejadas mientras controles ambas criaturas.)", Carta: "Pesadilla atronadora (VOC)",
		Secciones: []Seccion{
			queHace("Cuando entra esta criatura, u otra criatura tuya mientras esta no esté emparejada, puedes emparejarlas mientras las dos sigan siendo criaturas tuyas en el campo de batalla (702.95a). Lo que ganan las dos lo dice el texto de la carta."),
			detalles("Cada criatura solo puede estar emparejada con una (702.95d). Se desemparejan si una deja el campo de batalla, deja de ser criatura o pasa a controlarla otro jugador (702.95e)."),
			ojo("Una vez desemparejada, puede volver a emparejarse cuando entre otra criatura tuya (702.95a). Ver escenario E249."),
		},
		Alias: []string{"unir almas", "soulbond", "emparejada"},
	},
	{
		ID: "milagro", Tipo: Habilidad, Nombre: "Milagro", Ingles: "Miracle", Reglas: "702.94",
		Impreso: "Milagro {X}{W}{W}. (Puedes lanzar esta carta pagando su coste de milagro cuando la robes si es la primera carta que robaste este turno.)", Carta: "Rogar a los ángeles (DSC)",
		Secciones: []Seccion{
			queHace("Si es la **primera carta que robas en el turno**, puedes mostrarla al robarla y lanzarla pagando su coste de milagro en vez de su coste de maná (702.94a)."),
			detalles("Funciona en cualquier turno, también en el del rival, y se lanza al resolverse el disparo, sin respetar el momento normal de su tipo (ruling oficial). Si no la lanzas entonces, se queda en tu mano y ya no puedes usar el milagro (ruling oficial). Su valor de maná no cambia (ruling oficial)."),
			ojo("Hay que mostrarla antes de mezclarla con el resto de la mano (ruling oficial). Ver escenario E250."),
		},
		Alias: []string{"milagro", "miracle"},
	},
	{
		ID: "desatar", Tipo: Habilidad, Nombre: "Desatar", Ingles: "Unleash", Reglas: "702.98",
		Impreso: "Desatar. (Puedes hacer que esta criatura entre al campo de batalla con un contador +1/+1 sobre ella. No puede bloquear mientras tenga un contador +1/+1 sobre ella.)", Carta: "Gigante Sangrelucha (RVR)",
		Secciones: []Seccion{
			queHace("Al entrar, eliges si lo hace con un contador +1/+1. Mientras tenga **algún** contador +1/+1, no puede bloquear (702.98a)."),
			detalles("Cuenta cualquier contador +1/+1, no solo el de desatar (ruling oficial). Si recibe uno cuando ya está bloqueando, sigue bloqueando (ruling oficial)."),
			ojo("Ver escenario E251."),
		},
		Alias: []string{"desatar", "unleash"},
	},
	{
		ID: "carronar", Tipo: Habilidad, Nombre: "Carroñar", Ingles: "Scavenge", Reglas: "702.97",
		Impreso: "Carroñar {0}. ({0}, exiliar esta carta de tu cementerio: Pon una cantidad de contadores +1/+1 sobre la criatura objetivo igual a la fuerza de esta carta. Activa la habilidad de carroñar como un conjuro.)", Carta: "Cabeza resbaladiza (RVR)",
		Secciones: []Seccion{
			queHace("Desde tu cementerio, solo como un conjuro, pagas el coste y exilias la carta para poner sobre una criatura tantos contadores +1/+1 como la fuerza de la carta (702.97a)."),
			detalles("Exiliar la carta es parte del coste: una vez activada, nadie puede quitártela del cementerio para impedirlo (ruling oficial)."),
			ojo("Ver escenario E252."),
		},
		Alias: []string{"carronar", "scavenge"},
	},
	{
		ID: "sed-de-sangre", Tipo: Habilidad, Nombre: "Sed de sangre", Ingles: "Bloodthirst", Reglas: "702.54",
		Impreso: "Sed de sangre 2. (Si un oponente recibió daño este turno, esta criatura entra al campo de batalla con dos contadores +1/+1 sobre ella.)", Carta: "Lacerador del clan Scab (RVR)",
		Secciones: []Seccion{
			queHace("Si algún oponente recibió daño este turno, la criatura entra con N contadores +1/+1 (702.54a)."),
			detalles("Vale el daño de cualquier fuente, de combate o no (702.54a). Perder vidas sin recibir daño no cuenta (702.54a). «Sed de sangre X» da tantos contadores como daño total recibieron tus oponentes este turno (702.54b)."),
			ojo("Ver escenario E253."),
		},
		Alias: []string{"sed de sangre", "bloodthirst"},
	},
	{
		ID: "grito-de-batalla", Tipo: Habilidad, Nombre: "Grito de batalla", Ingles: "Battle cry", Reglas: "702.91",
		Impreso: "Grito de batalla. (Siempre que esta criatura ataque, cada otra criatura atacante obtiene +1/+0 hasta el final del turno.)", Carta: "Rompecascos imperiales (TRC)",
		Secciones: []Seccion{
			queHace("Cuando ataca, cada **otra** criatura atacante obtiene +1/+0 hasta el final del turno (702.91a)."),
			detalles("No se mejora a sí misma. Si atacan varias con grito de batalla, cada una mejora a las demás (702.91a). Una criatura con dos gritos de batalla da +2/+0 a las demás (702.91b)."),
			ojo("Ver escenario E254."),
		},
		Alias: []string{"grito de batalla", "battle cry"},
	},

	// --- Tanda 11 (v1.32.0): colecciones de 2007-2010 y Empalmar ---
	{
		ID: "subir-de-nivel", Tipo: Habilidad, Nombre: "Subir de nivel", Ingles: "Level up", Reglas: "702.87, 711.2",
		Impreso: "Subir de nivel {1}. ({1}: Pon un contador de nivel sobre esta carta. Sube de nivel solo como un conjuro.)", Carta: "Comandante yelmo de coral (LCC)",
		Secciones: []Seccion{
			queHace("Pagas su coste para poner un **contador de nivel** sobre la criatura, solo como un conjuro (702.87a). Según cuántos tenga, la carta le da otra fuerza y resistencia base y otras habilidades: «NIVEL 2-3» funciona con 2 o 3 contadores, y «NIVEL 4+», con 4 o más (711.2a, 711.2b)."),
			detalles("Con menos contadores que el primer nivel usa la fuerza y resistencia de arriba (711.5), y fuera del campo de batalla también (711.6). Conserva la habilidad de subir de nivel aunque ya esté en el nivel más alto (711.4). El nivel depende de los contadores de nivel que tenga, no de cuántas veces la subiste: si un efecto le pone o le quita contadores de nivel, el nivel cambia (ruling oficial). Si después de entrar un efecto le fijó la fuerza o la resistencia, subir de nivel no la cambia: las habilidades de nivel tienen la marca de tiempo de la criatura, no la del último contador (ruling oficial)."),
			ojo("No tiene nada que ver con los niveles de las Clases, que no usan contadores (702.87c). Ver escenario E261 y escenario E262."),
		},
		Alias:        []string{"subir de nivel", "sube de nivel", "level up", "contador de nivel", "level counter"},
		Relacionadas: []string{"clase", "proliferar"},
	},
	{
		ID: "amparar", Tipo: Habilidad, Nombre: "Amparar", Ingles: "Champion", Reglas: "702.72",
		Impreso: "Amparar un Elfo. (Cuando esta carta entre al campo de batalla, sacrifícala a menos que exilies otro Elfo que controlas. Cuando esta criatura deje el campo de batalla, esa carta regresa al campo de batalla.)", Carta: "Ama de jauría de Coto de Reyezuelos (C14)",
		Secciones: []Seccion{
			queHace("Cuando entra, la sacrificas a menos que exilies **otro** permanente tuyo del tipo que diga, por ejemplo otro Elfo. Cuando deja el campo de batalla, la carta exiliada vuelve al campo de batalla bajo el control de su propietario (702.72a)."),
			detalles("Son dos habilidades disparadas enlazadas: la segunda devuelve la carta que exilió la primera (702.72b, 607.2k). Esa carta vuelve como un objeto nuevo, sin los contadores que tuviera, y sus habilidades de «cuando entre» se disparan otra vez (400.7, 603.6a). Si amparaste una criatura de otro jugador que controlabas, vuelve a su propietario (702.72a)."),
			ojo("Si no controlas otro permanente de ese tipo, tienes que sacrificarla. Una criatura con cambiaformas es de todos los tipos de criatura, así que sirve para cualquier amparar (702.73a). Si lo que amparaste era una ficha, no vuelve: deja de existir al ir al exilio (111.8, 704.5d). Y si la criatura deja el campo de batalla antes de que se resuelva lo de «cuando entre», no exilies nada: ya no volvería (607.2a, 118.12a). Ver escenario E263 y escenario E264."),
		},
		Alias:        []string{"amparar", "amparada", "amparado", "champion", "championed"},
		Relacionadas: []string{"exiliar", "cambiaformas"},
	},
	{
		ID: "devorar", Tipo: Habilidad, Nombre: "Devorar", Ingles: "Devour", Reglas: "702.82",
		Impreso: "Devorar 2. (En cuanto esta criatura entre, puedes sacrificar cualquier cantidad de criaturas. Entra con el doble de esa cantidad de contadores +1/+1 sobre ella.)", Carta: "Micolot (SOC)",
		Secciones: []Seccion{
			queHace("En cuanto entra, puedes sacrificar las criaturas que quieras, también ninguna, y entra con N contadores +1/+1 por cada criatura sacrificada (702.82a)."),
			detalles("Es una habilidad estática que se aplica mientras entra (702.82a): si es un hechizo, eliges al resolverse, cuando ya no se puede contrarrestar (ruling oficial). Solo puedes sacrificar criaturas que ya estaban en el campo de batalla: ni a ella misma ni a otras que entren a la vez (ruling oficial). Hay variantes que sacrifican otro tipo de permanente, por ejemplo tierras (702.82c)."),
			ojo("Algunas cartas cuentan las criaturas que devoró: son las que sacrificó con esta habilidad al entrar (702.82b). Ver escenario E265."),
		},
		Alias:        []string{"devorar", "devour", "devorada"},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "conspirar", Tipo: Habilidad, Nombre: "Conspirar", Ingles: "Conspire", Reglas: "702.78",
		Impreso: "Conspirar. (En cuanto juegues este hechizo puedes girar dos criaturas enderezadas que controles que compartan un color con él. Cuando lo hagas, cópialo y puedes elegir un nuevo objetivo para la copia.)", Carta: "Bendición de cubrecorteza (SHM)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes, como coste adicional, girar dos criaturas tuyas enderezadas que compartan cada una algún color con él. Si lo haces, se copia, y la copia puede tener objetivos nuevos (702.78a)."),
			detalles("Cada criatura tiene que compartir un color con el hechizo, pero no hace falta que sea el mismo: un hechizo {G/W} es verde y blanco, así que valen una criatura verde y otra blanca (702.78a, 202.2d). Valen criaturas que llegaron este turno, porque el mareo de invocación solo les impide atacar y usar sus propias habilidades con {T} o {Q} (302.6). La copia se resuelve antes que el original (ruling oficial)."),
			ojo("En las cartas antiguas dice «En cuanto juegues»: es al lanzar el hechizo (702.78a). Si el hechizo tiene conspirar dos veces, cada una se paga con sus propias dos criaturas y da su propia copia (702.78b). Ver escenario E266."),
		},
		Alias:        []string{"conspirar", "conspire"},
		Relacionadas: []string{"mana-hibrido", "mareo-de-invocacion"},
	},
	{
		ID: "armadura-umbra", Tipo: Habilidad, Nombre: "Armadura umbra", Ingles: "Umbra armor", Reglas: "702.89",
		Impreso: "Armadura umbra. (Si la criatura encantada fuera a ser destruida, en vez de eso, remueve todo el daño de ella y destruye esta Aura.)", Carta: "Umbra de león (MH3)",
		Secciones: []Seccion{
			queHace("Si la criatura encantada fuera a ser destruida, en vez de eso se le quita todo el daño y se destruye el Aura (702.89a)."),
			detalles("Es obligatoria (ruling oficial). Funciona con cualquier destrucción: daño letal, daño de una criatura con toque mortal o un efecto que diga «destruye» (ruling oficial). No es regenerar: la criatura no se gira ni sale del combate (ruling oficial). Si lleva varias Auras con armadura umbra, se destruye solo una, la que elija el controlador de la criatura (ruling oficial)."),
			ojo("No la salva si la sacrifican, si se queda con resistencia 0 o menos ni por la regla de leyendas, porque nada de eso es destruir (ruling oficial). En las cartas antiguas se llama «Armadura tótem», y es la misma habilidad (702.89b). Ver escenario E267."),
		},
		Alias:        []string{"armadura umbra", "umbra armor", "armadura totem", "totem armor", "umbra"},
		Relacionadas: []string{"destruir", "regenerar", "toque-mortal"},
	},
	{
		ID: "rondar", Tipo: Habilidad, Nombre: "Rondar", Ingles: "Prowl", Reglas: "702.76",
		Impreso: "Rondar {1}{B}. (Puedes lanzar esta carta por su coste de rondar si hiciste daño de combate a un jugador este turno con un Trasgo o un Bribón.)", Carta: "Bandido de Bebehediondo (ZNC)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el hechizo pagando su coste de rondar en vez de su coste de maná si este turno una fuente que controlabas, y que tenía alguno de los tipos de criatura del hechizo, hizo daño de combate a un jugador (702.76a)."),
			detalles("Se mira cómo era la fuente cuando hizo el daño: da igual que después muriera o cambiara de controlador (702.76a). Es un coste alternativo, así que no se puede juntar con otro, como el de evocar (118.9a)."),
			ojo("Una criatura con cambiaformas es de todos los tipos de criatura, así que su daño de combate sirve para el rondar de cualquier carta (702.73a). Ver escenario E268."),
		},
		Alias:        []string{"rondar", "prowl"},
		Relacionadas: []string{"cambiaformas"},
	},
	{
		ID: "reforzar", Tipo: Habilidad, Nombre: "Reforzar", Ingles: "Reinforce", Reglas: "702.77",
		Impreso: "Reforzar 2—{2}{G}. ({2}{G}, descartar esta carta: Pon dos contadores +1/+1 sobre la criatura objetivo.)", Carta: "Golpe pavoroso (MH3)",
		Secciones: []Seccion{
			queHace("Desde tu mano, pagas el coste y descartas la carta para poner N contadores +1/+1 sobre una criatura objetivo (702.77a)."),
			detalles("Es una habilidad activada, no un hechizo: puedes usarla cuando tengas prioridad, también en el turno del rival o durante el combate (702.77a, 117.1b). Descartar la carta es parte del coste (702.77a)."),
			ojo("Si la criatura objetivo deja de ser legal antes de que se resuelva, no pones los contadores (608.2b), pero la carta ya está descartada. Ver escenario E269."),
		},
		Alias:        []string{"reforzar", "reinforce"},
		Relacionadas: []string{"contadores-mas-menos", "prioridad"},
	},
	{
		ID: "empalmar", Tipo: Habilidad, Nombre: "Empalmar", Ingles: "Splice", Reglas: "702.47",
		Impreso: "Empalmar con lo arcano {R} (En cuanto juegues un hechizo arcano, puedes mostrar esta carta de tu mano y pagar su coste de empalme. Si lo haces, agrega los efectos de esta carta a ese hechizo).", Carta: "A la batalla (SOK)",
		Secciones: []Seccion{
			queHace("Al lanzar un hechizo del tipo que diga, por ejemplo uno **arcano**, puedes mostrar esta carta de tu mano y pagar su coste de empalme. El hechizo gana el texto de reglas de la carta, y la carta **se queda en tu mano** (702.47a)."),
			detalles("Arcano es un subtipo de instantáneo y de conjuro (205.3k). Puedes empalmar varias cartas en el mismo hechizo, pero cada una una sola vez, y una carta no puede empalmarse a sí misma (702.47b, ruling oficial). Primero ocurre lo del hechizo y después lo empalmado, en el orden que elijas (702.47b). El hechizo no gana el coste, el color ni el nombre de las cartas empalmadas (702.47c)."),
			ojo("Si no puedes elegir los objetivos que pide el texto de la carta, no puedes empalmarla (702.47b). En las cartas de Kamigawa dice «En cuanto juegues»: es al lanzar el hechizo (702.47a). Ver escenario E275 y escenario E276."),
		},
		Alias:        []string{"empalmar", "empalmar con lo arcano", "empalme", "splice", "splice onto arcane", "arcano", "arcane"},
		Relacionadas: []string{"contrarrestar", "objetivo"},
	},

	// --- Tanda 12 (v1.33.0): colecciones de 2002-2007 ---
	{
		ID: "bushido", Tipo: Habilidad, Nombre: "Bushido", Ingles: "Bushido", Reglas: "702.45",
		Impreso: "Bushido 2. (Siempre que esta criatura bloquee o sea bloqueada, obtiene +2/+2 hasta el final del turno.)", Carta: "Vengador de jade (MH2)",
		Secciones: []Seccion{
			queHace("Siempre que la criatura bloquea o es bloqueada, obtiene +N/+N hasta el final del turno (702.45a)."),
			detalles("Al ser bloqueada se dispara una vez por combate, aunque la bloqueen varias criaturas (509.3c). Es una habilidad disparada: va a la pila y el rival puede responder antes de que dé el bonus (702.45a, 603.3). Si la criatura tiene varias veces bushido, cada una se dispara por separado (702.45b)."),
			ojo("Ver escenario E277."),
		},
		Alias: []string{"bushido"},
	},
	{
		ID: "migracion-de-almas", Tipo: Habilidad, Nombre: "Migración de almas", Ingles: "Soulshift", Reglas: "702.46",
		Impreso: "Migración de almas 3 (Cuando esto vaya a un cementerio desde el juego, puedes regresar la carta de Espíritu objetivo con coste de maná convertido de 3 o menos de tu cementerio a tu mano.)", Carta: "Kami del jardín cuidado (SOK)",
		Secciones: []Seccion{
			queHace("Cuando este permanente va al cementerio desde el campo de batalla, puedes devolver a tu mano una carta de Espíritu de tu cementerio con valor de maná N o menos (702.46a)."),
			detalles("Hace objetivo, y el objetivo se elige cuando la habilidad va a la pila, así que puede devolver otro Espíritu que muriera a la vez (702.46a, 603.3d). Si tiene varias veces migración de almas, cada una se dispara por separado (702.46b)."),
			ojo("En las cartas de Kamigawa dice «coste de maná convertido», que es el nombre antiguo del valor de maná (Glosario). Ver escenario E278."),
		},
		Alias:        []string{"migracion de almas", "soulshift"},
		Relacionadas: []string{"morir"},
	},
	{
		ID: "entrelazar", Tipo: Habilidad, Nombre: "Entrelazar", Ingles: "Entwine", Reglas: "702.42",
		Impreso: "Entrelazar {2}. (Si pagas el coste de entrelazar, elige ambas opciones.)", Carta: "Cavar tumbas (MH3)",
		Secciones: []Seccion{
			queHace("En un hechizo modal, puedes pagar además el coste de entrelazar para elegir todos los modos en vez de los que diga (702.42a)."),
			detalles("Al resolverse se hacen todos los modos, en el orden en que están escritos (702.42b). Nadie recibe prioridad entre uno y otro, así que no se puede hacer nada en medio (ruling oficial)."),
			ojo("Ver escenario E279."),
		},
		Alias:        []string{"entrelazar", "entwine"},
		Relacionadas: []string{"dilema"},
	},
	{
		ID: "mantenimiento-acumulativo", Tipo: Habilidad, Nombre: "Mantenimiento acumulativo", Ingles: "Cumulative upkeep", Reglas: "702.24",
		Impreso: "Mantenimiento acumulativo {1}. (Al comienzo de tu mantenimiento, pon un contador de edad sobre este permanente, luego sacrifícalo a menos que pagues su coste de mantenimiento por cada contador de edad sobre él.)", Carta: "Rémora mística (DMR)",
		Secciones: []Seccion{
			queHace("Al comienzo de tu mantenimiento, el permanente recibe un **contador de edad**. Luego pagas el coste una vez por cada contador de edad que tenga, o lo sacrificas (702.24a)."),
			detalles("Pagar es opcional, pero se paga todo o nada: no vale pagar una parte (702.24a, ruling oficial). Se cuentan todos los contadores de edad que tenga en ese momento (702.24a, 702.24b)."),
			ojo("Proliferar le añade contadores de edad y lo encarece (701.34a). Ver escenario E280."),
		},
		Alias:        []string{"mantenimiento acumulativo", "cumulative upkeep", "contador de edad", "age counter"},
		Relacionadas: []string{"proliferar", "sacrificar"},
	},
	{
		ID: "transmutar", Tipo: Habilidad, Nombre: "Transmutar", Ingles: "Transmute", Reglas: "702.53",
		Impreso: "Transmutar {1}{U}{U}. ({1}{U}{U}, descartar esta carta: Busca en tu biblioteca una carta con el mismo valor de maná que esta carta, muéstrala, ponla en tu mano y luego baraja. Activa la habilidad de transmutar solo como un conjuro.)", Carta: "Enturbiar la mezcla (RVR)",
		Secciones: []Seccion{
			queHace("Desde tu mano, solo como un conjuro, pagas el coste y descartas la carta para buscar en tu biblioteca una carta con su mismo valor de maná y ponerla en tu mano (702.53a)."),
			detalles("En la biblioteca, una {X} del coste cuenta como 0 (202.3e), y una tierra, que no tiene coste de maná, tiene valor de maná 0 (202.1b, 202.3a). Descartar la carta es parte del coste (702.53a)."),
			ojo("Ver escenario E281."),
		},
		Alias: []string{"transmutar", "transmute"},
	},
	{
		ID: "fraccion-de-segundo", Tipo: Habilidad, Nombre: "Fracción de segundo", Ingles: "Split second", Reglas: "702.61",
		Impreso: "Fracción de segundo. (Mientras este hechizo esté en la pila, los jugadores no pueden lanzar hechizos o activar habilidades que no sean habilidades de maná.)", Carta: "Desbaratar el asedio (MH3)",
		Secciones: []Seccion{
			queHace("Mientras el hechizo está en la pila, nadie puede lanzar hechizos ni activar habilidades que no sean de maná (702.61a)."),
			detalles("Se pueden activar habilidades de maná y hacer algunas acciones especiales, como poner boca arriba una criatura boca abajo (702.61b, 116.2b). Las habilidades disparadas se disparan y van a la pila como siempre (702.61b). No afecta a lo que ya estaba en la pila, y cuando deja la pila se puede volver a responder antes de que se resuelva lo siguiente (ruling oficial)."),
			ojo("Ver escenario E282."),
		},
		Alias:        []string{"fraccion de segundo", "split second"},
		Relacionadas: []string{"pila", "boca-abajo"},
	},
	{
		ID: "injertar", Tipo: Habilidad, Nombre: "Injertar", Ingles: "Graft", Reglas: "702.58",
		Impreso: "Injertar 3. (Esta criatura entra al campo de batalla con tres contadores +1/+1 sobre ella. Siempre que otra criatura entre al campo de batalla, puedes mover un contador +1/+1 de esta criatura a esa.)", Carta: "Lanzachorros de helio (RVR)",
		Secciones: []Seccion{
			queHace("Entra con N contadores +1/+1. Siempre que entra **otra** criatura, si a esta le queda algún contador +1/+1, puedes mover uno a la que entra (702.58a)."),
			detalles("Vale cualquier otra criatura que entre, también una del rival, y mover el contador es opcional (702.58a). Si tiene varias veces injertar, cada una funciona por separado (702.58b)."),
			ojo("Ver escenario E283."),
		},
		Alias:        []string{"injertar", "graft"},
		Relacionadas: []string{"contadores-mas-menos"},
	},
	{
		ID: "flanquea", Tipo: Habilidad, Nombre: "Flanquea", Ingles: "Flanking", Reglas: "702.25",
		Impreso: "Flanquea. (Siempre que una criatura sin la habilidad de flanquear bloquee a esta criatura, la criatura bloqueadora obtiene -1/-1 hasta el final del turno.)", Carta: "Lancero de Suq'Ata (DMR)",
		Secciones: []Seccion{
			queHace("Siempre que la bloquea una criatura **sin** flanquea, la bloqueadora obtiene -1/-1 hasta el final del turno (702.25a)."),
			detalles("Se dispara en el paso de declarar bloqueadoras, antes del daño, así que, salvo que el rival responda subiéndole la resistencia, una bloqueadora con resistencia 1 muere antes de hacer daño (702.25a, 603.3, 704.5f). A diferencia de bushido, si la bloquean varias criaturas sin flanquea, se dispara una vez por cada una y cada una recibe -1/-1 (509.3d). Si tiene varias veces flanquea, cada una se dispara por separado (702.25b)."),
			ojo("Si la bloqueadora muere, la atacante sigue bloqueada y no hace daño, salvo que tenga arrolla (509.1h, 510.1c, 702.19d). Ver escenario E284."),
		},
		Alias:        []string{"flanquea", "flanquear", "flanking"},
		Relacionadas: []string{"arrolla"},
	},
	{
		ID: "desmaterializarse", Tipo: Habilidad, Nombre: "Desmaterializarse", Ingles: "Vanishing", Reglas: "702.63",
		Impreso: "Desmaterializarse 3. (Esta criatura entra con tres contadores de tiempo sobre ella. Al comienzo de tu mantenimiento, remueve un contador de tiempo de ella. Cuando sea removido el último, sacrifícala.)", Carta: "Ermitaña del bosque profundo (BLC)",
		Secciones: []Seccion{
			queHace("Entra con N **contadores de tiempo**. Al comienzo de tu mantenimiento le quitas uno, y cuando le quitas el último, la sacrificas (702.63a)."),
			detalles("Sin número, no entra con contadores de tiempo: hay que ponérselos de otra forma (702.63b). Si se contrarresta la habilidad de sacrificarla, se queda en el campo de batalla sin contadores y no vuelve a irse mientras no reciba contadores de tiempo (ruling oficial)."),
			ojo("Proliferar le añade contadores de tiempo y la hace durar más (701.34a). Ver escenario E285."),
		},
		Alias:        []string{"desmaterializarse", "vanishing", "contador de tiempo"},
		Relacionadas: []string{"proliferar", "suspender"},
	},
	{
		ID: "se-desvanece", Tipo: Habilidad, Nombre: "Se desvanece", Ingles: "Shadow", Reglas: "702.28",
		Impreso: "Se desvanece. (Esta criatura solo puede bloquear o ser bloqueada por criaturas con la habilidad de desvanecerse.)", Carta: "Caminavacíos dauti (TDC)",
		Secciones: []Seccion{
			queHace("Solo pueden bloquearla criaturas que también se desvanecen, y ella solo puede bloquear a criaturas que se desvanecen (702.28b), salvo que alguna carta diga lo contrario: hay criaturas que pueden bloquearlas como si tuvieran la habilidad."),
			detalles("Funciona en los dos sentidos: es muy difícil de bloquear, pero no sirve para defenderte de criaturas normales (702.28b). Si la atacante tiene varias habilidades de evasión, la bloqueadora tiene que cumplirlas todas (ruling oficial). Tenerla varias veces no añade nada (702.28c)."),
			ojo("Si gana o pierde la habilidad después de declarar los bloqueos, el bloqueo sigue (ruling oficial). Ver escenario E286."),
		},
		Alias: []string{"se desvanece", "desvanecerse", "shadow"},
	},
	{
		ID: "acechar", Tipo: Habilidad, Nombre: "Acechar", Ingles: "Haunt", Reglas: "702.55",
		Impreso: "Acechar. (Cuando esta criatura muera, exíliala acechando a la criatura objetivo.)", Carta: "Eutanista orzhov (RVR)",
		Secciones: []Seccion{
			queHace("Cuando la criatura muere, la exilias **acechando** a una criatura objetivo. En un instantáneo o un conjuro, se exilia así cuando va al cementerio al resolverse (702.55a)."),
			detalles("Muchas cartas con acechar tienen además un efecto «cuando la criatura a la que acecha muera», que funciona desde el exilio (702.55c). Hace objetivo: si no hay ninguna criatura que elegir, la habilidad se quita de la pila y la carta se queda en el cementerio (603.3d)."),
			ojo("Ver escenario E287."),
		},
		Alias:        []string{"acechar", "acechando", "haunt"},
		Relacionadas: []string{"morir", "exiliar"},
	},
	{
		ID: "amplificar", Tipo: Habilidad, Nombre: "Amplificar", Ingles: "Amplify", Reglas: "702.38",
		Impreso: "Amplificar 1. (En cuanto esta carta entre en juego, pon un contador +1/+1 sobre ella por cada carta de Bestia que muestres de tu mano.)", Carta: "Rogon de mirada fulminante (LGN)",
		Secciones: []Seccion{
			queHace("En cuanto entra, puedes mostrar cartas de tu mano que compartan un tipo de criatura con ella, y entra con N contadores +1/+1 por cada carta mostrada (702.38a)."),
			detalles("Las cartas solo se muestran, no salen de tu mano. No puedes mostrar la propia carta ni otras que entren a la vez (702.38a). Una carta con cambiaformas comparte tipo con cualquier criatura (702.73a)."),
			ojo("Ver escenario E288."),
		},
		Alias:        []string{"amplificar", "amplify"},
		Relacionadas: []string{"cambiaformas"},
	},
	{
		ID: "reproducir", Tipo: Habilidad, Nombre: "Reproducir", Ingles: "Replicate", Reglas: "702.56",
		Impreso: "Reproducir {2}. (Cuando lances este hechizo, cópialo por cada vez que pagaste su coste de reproducir. Puedes elegir nuevos objetivos para las copias. Las copias se convierten en fichas.)", Carta: "Lealtad cambiante (SOC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes pagar su coste de reproducir las veces que quieras, y al lanzarlo se copia una vez por cada pago. Las copias pueden tener objetivos nuevos (702.56a)."),
			detalles("Las copias no se lanzan, así que no disparan lo de «siempre que lances» (707.10, ruling oficial). Se crean aunque el original ya no esté en la pila, por ejemplo porque lo contrarrestaron, y cada copia se contrarresta por separado (ruling oficial). La copia de un hechizo de permanente entra como ficha (608.3f)."),
			ojo("Ver escenario E289."),
		},
		Alias:        []string{"reproducir", "replicate"},
		Relacionadas: []string{"contrarrestar", "ficha"},
	},
	{
		ID: "provocar", Tipo: Habilidad, Nombre: "Provocar", Ingles: "Provoke", Reglas: "702.39",
		Impreso: "Provocar. (Cuando esta criatura ataque, puedes elegir enderezar la criatura objetivo que controle el jugador defensor y hacer que la bloquee si puede.)", Carta: "Vorine de Krosa (LGN)",
		Secciones: []Seccion{
			queHace("Siempre que ataca, puedes elegir una criatura objetivo del jugador defensor: se endereza y tiene que bloquearla si puede (702.39a)."),
			detalles("Si no puede bloquearla, por ejemplo porque la atacante vuela y ella no tiene volar ni alcance, no la bloquea (702.39a). Si tiene varias veces provocar, cada una se dispara por separado (702.39b)."),
			ojo("Sirve para enderezar una criatura girada del rival y obligarla a bloquear (702.39a). Pero antes de declarar bloqueadoras el rival puede volver a girarla, por ejemplo con una habilidad suya con {T}, y girada ya no puede bloquear (509.1a, 509.1c). Ver escenario E290."),
		},
		Alias: []string{"provocar", "provoke"},
	},
	{
		ID: "recobrar", Tipo: Habilidad, Nombre: "Recobrar", Ingles: "Recover", Reglas: "702.59",
		Impreso: "Recobrar {1}{G} (Cuando una criatura vaya a tu cementerio desde el juego, puedes pagar {1}{G}. Si lo haces, regresa esta carta de tu cementerio a tu mano. De lo contrario, remueve del juego esta carta.)", Carta: "Redimensionar (CSP)",
		Secciones: []Seccion{
			queHace("Mientras la carta está en tu cementerio, cuando una criatura va a tu cementerio desde el campo de batalla puedes pagar el coste para devolverla a tu mano. Si no lo pagas, la exilias (702.59a)."),
			detalles("La criatura tiene que ir a **tu** cementerio, así que cuentan las criaturas de las que eres propietario, aunque las controlara otro (702.59a, 400.3)."),
			ojo("En Coldsnap dice «remueve del juego», que es el nombre antiguo de exiliar (Glosario). Ver escenario E291."),
		},
		Alias:        []string{"recobrar", "recover"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "presagiar", Tipo: Habilidad, Nombre: "Presagiar", Ingles: "Forecast", Reglas: "702.57",
		Impreso: "Presagiar — Girar dos criaturas enderezadas blancas y/o azules que controlas, mostrar el Húsar celeste de tu mano: Roba una carta. (Activa esto solo durante tu mantenimiento y solo una vez por turno.)", Carta: "Húsar celeste (RVR)",
		Secciones: []Seccion{
			queHace("Una habilidad activada que se usa desde tu mano, mostrando la carta, solo durante el mantenimiento de su propietario y solo una vez por turno (702.57a, 702.57b)."),
			detalles("La carta se queda en tu mano, mostrada hasta que termina el paso de mantenimiento (702.57b). Si el coste es girar criaturas, valen las que llegaron este turno (ruling oficial)."),
			ojo("Ver escenario E292."),
		},
		Alias: []string{"presagiar", "forecast"},
	},

	// --- Tanda 13 (v1.41.0): mecánicas antiguas y raras ---
	{
		ID: "escuadra", Tipo: Habilidad, Nombre: "Escuadra", Ingles: "Squad", Reglas: "702.157",
		Impreso: "Escuadra {2}. (Como coste adicional para lanzar este hechizo, puedes pagar {2} tantas veces como quieras. Cuando esta criatura entre, crea esa cantidad de fichas que son copias de ella.)", Carta: "Rompecascos imperiales (TRC)",
		Secciones: []Seccion{
			queHace("Al lanzar la criatura puedes pagar el coste de escuadra las veces que quieras. Cuando entra, creas una ficha que es copia suya por cada pago (702.157a)."),
			detalles("Si contrarrestan el hechizo, no hay fichas; si la criatura deja el campo de batalla antes de que se resuelva la habilidad, las fichas se crean igual (ruling oficial). Las fichas no se lanzan (ruling oficial)."),
			ojo("Las fichas también tienen escuadra, pero por ellas no se pagó nada, así que no crean más copias (702.157a). Ver escenario E306."),
		},
		Alias:        []string{"escuadra", "squad"},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "impetu", Tipo: Habilidad, Nombre: "Ímpetu", Ingles: "Rampage", Reglas: "702.23",
		Impreso: "Ímpetu 2 (Siempre que esta criatura sea bloqueada, obtiene +2/+2 hasta el final del turno por cada criatura que la bloquea después de la primera.)", Carta: "Gigante coráceo (TSB)",
		Secciones: []Seccion{
			queHace("Cuando la bloquean, obtiene +N/+N hasta el final del turno por cada bloqueadora después de la primera (702.23a)."),
			detalles("El bonus se calcula una vez, al resolverse la habilidad: añadir o quitar bloqueadoras después no lo cambia (702.23b). Con varias veces ímpetu, cada una se dispara por separado (702.23c)."),
			ojo("Ver escenario E307."),
		},
		Alias: []string{"impetu", "rampage"},
	},
	{
		ID: "voracidad", Tipo: Habilidad, Nombre: "Voracidad", Ingles: "Ravenous", Reglas: "702.156",
		Impreso: "Voracidad. (Esta criatura entra con X contadores +1/+1 sobre ella. Si X es 5 o más, roba una carta cuando entre.)", Carta: "Conejo duro de roer (BLC)",
		Secciones: []Seccion{
			queHace("La criatura, que lleva {X} en su coste, entra con X contadores +1/+1, y si X es 5 o más robas una carta cuando entra (702.156a)."),
			detalles("Los contadores los tiene ya al entrar (ruling oficial). Para robar cuenta el X que elegiste al lanzarla, aunque por otros efectos entre con más o menos contadores (ruling oficial). Una criatura que entra como copia suya no recibe esos contadores (ruling oficial)."),
			ojo("Ver escenario E308."),
		},
		Alias:        []string{"voracidad", "ravenous"},
		Relacionadas: []string{"contadores-mas-menos"},
	},
	{
		ID: "parkour", Tipo: Habilidad, Nombre: "Parkour", Ingles: "Freerunning", Reglas: "702.173",
		Impreso: "Parkour {1}{B}. (Puedes lanzar este hechizo por su coste de parkour si hiciste daño de combate a un jugador este turno con un Asesino o un comandante.)", Carta: "Arlequín despiadado (ACR)",
		Secciones: []Seccion{
			queHace("Puedes lanzar el hechizo pagando su coste de parkour en vez de su coste de maná si este turno una criatura Asesino o un comandante que controlabas hizo daño de combate a un jugador (702.173a)."),
			detalles("Se mira cómo era la criatura cuando hizo el daño: da igual lo que le pase después (702.173a, ruling oficial). Es un coste alternativo, así que no se junta con otro (118.9a)."),
			ojo("Vale cualquier comandante que controles, aunque no sea Asesino (702.173a). Ver escenario E309."),
		},
		Alias:        []string{"parkour", "freerunning"},
		Relacionadas: []string{"comandante"},
	},
	{
		ID: "ofrenda", Tipo: Habilidad, Nombre: "Ofrenda", Ingles: "Offering", Reglas: "702.48",
		Impreso: "Ofrenda de artefacto. (Puedes lanzar este hechizo como si tuviera la habilidad de destello si sacrificas un artefacto y pagas la diferencia entre el coste de maná de esta carta y el del artefacto sacrificado. El coste de maná incluye el color.)", Carta: "Engendro de fundición (BRC)",
		Secciones: []Seccion{
			queHace("Como coste adicional puedes sacrificar un permanente del tipo que diga. Si lo haces, el coste total baja en el coste de maná del sacrificado y puedes lanzar el hechizo cuando podrías lanzar un instantáneo (702.48a)."),
			detalles("Eliges qué sacrificar al anunciar el hechizo y lo sacrificas al pagar (702.48b). El maná genérico del sacrificado rebaja el genérico; el de color, el del mismo color, y lo que sobre rebaja genérico (702.48c)."),
			ojo("Ver escenario E310."),
		},
		Alias:        []string{"ofrenda", "offering"},
		Relacionadas: []string{"sacrificar", "destello"},
	},
	{
		ID: "demostrar", Tipo: Habilidad, Nombre: "Demostrar", Ingles: "Demonstrate", Reglas: "702.144",
		Impreso: "Demostrar. (Cuando lances este hechizo, puedes copiarlo. Si lo haces, elige un oponente que también lo copia. Los jugadores pueden elegir nuevos objetivos para sus copias.)", Carta: "Técnica de replicación (SOC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes copiarlo. Si lo haces, eliges un oponente, que también lo copia. Cada copia puede tener objetivos nuevos (702.144a)."),
			detalles("Si no lo copias, el oponente tampoco (ruling oficial). Se resuelve primero la copia del oponente, luego la tuya y al final el original (ruling oficial)."),
			ojo("Las copias no se lanzan (707.10). Ver escenario E311."),
		},
		Alias: []string{"demostrar", "demonstrate"},
	},
	{
		ID: "ondear", Tipo: Habilidad, Nombre: "Ondear", Ingles: "Ripple", Reglas: "702.60",
		Impreso: "Ondear 4 (Cuando juegues este hechizo, puedes mostrar las primeras cuatro cartas de tu biblioteca. Puedes jugar cualquier carta mostrada con el mismo nombre que este hechizo sin pagar su coste de maná. Pon el resto en el fondo de tu biblioteca.)", Carta: "Llama pulsante (CSP)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes mostrar las N primeras cartas de tu biblioteca y lanzar sin pagar su coste las que se llamen igual. El resto va al fondo, en el orden que quieras (702.60a)."),
			detalles("Las que lanzas así también se lanzan, así que su ondear se dispara a su vez (702.60a). Con varias veces ondear, cada una se dispara por separado (702.60b)."),
			ojo("En las cartas de Coldsnap dice «juegues»: es lanzar (701.18d). Ver escenario E312."),
		},
		Alias:        []string{"ondear", "ripple"},
		Relacionadas: []string{"mostrar"},
	},
	{
		ID: "epico", Tipo: Habilidad, Nombre: "Épico", Ingles: "Epic", Reglas: "702.50",
		Impreso: "Épico (No puedes jugar hechizos por el resto del juego. Al comienzo de cada uno de tus mantenimientos, copia este hechizo excepto por su habilidad épica.)", Carta: "Aluvión sin fin (SOK)",
		Secciones: []Seccion{
			queHace("Cuando se resuelve, ya no puedes lanzar hechizos en el resto de la partida, y al comienzo de cada uno de tus mantenimientos copias el hechizo sin su habilidad épica (702.50a)."),
			detalles("Las copias pueden tener objetivos nuevos (702.50a). Solo te impide lanzar hechizos: los efectos pueden seguir poniendo copias en la pila (702.50b), y jugar una tierra no es lanzar (701.18a)."),
			ojo("En las cartas de Kamigawa dice «jugar hechizos»: es lanzarlos (701.18d). Ver escenario E313."),
		},
		Alias: []string{"epico", "epic"},
	},
	{
		ID: "audacia", Tipo: Habilidad, Nombre: "Audacia", Ingles: "Undaunted", Reglas: "702.125",
		Impreso: "Audacia. (Cuesta {1} menos lanzar este hechizo por cada oponente.)", Carta: "Ovación final (CMM)",
		Secciones: []Seccion{
			queHace("El hechizo cuesta {1} menos por cada oponente que tengas (702.125a)."),
			detalles("No cuentan los oponentes que ya han dejado la partida (702.125b). Con varias veces audacia, se aplican todas (702.125c). La rebaja no cambia el valor de maná del hechizo (ruling oficial)."),
			ojo("Brilla en multijugador: en un duelo solo rebaja {1} (702.125a). Ver escenario E314."),
		},
		Alias:        []string{"audacia", "undaunted"},
		Relacionadas: []string{"partida-multijugador"},
	},
	{
		ID: "tormenta-sepulcral", Tipo: Habilidad, Nombre: "Tormenta sepulcral", Ingles: "Gravestorm", Reglas: "702.69",
		Impreso: "Tormenta sepulcral. (Cuando lances este hechizo, cópialo por cada permanente que haya ido a un cementerio desde el campo de batalla este turno.)", Carta: "Cosecha aciaga (SOC)",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo, se copia una vez por cada permanente que haya ido a un cementerio desde el campo de batalla este turno. Las copias pueden tener objetivos nuevos (702.69a)."),
			detalles("Cuentan todos los permanentes, de cualquier jugador, también las fichas (ruling oficial). Las copias no se lanzan y cada una se contrarresta por separado; si se contrarresta la habilidad que las crea, no hay ninguna (ruling oficial)."),
			ojo("Ver escenario E315."),
		},
		Alias:        []string{"tormenta sepulcral", "gravestorm"},
		Relacionadas: []string{"tormenta"},
	},
	{
		ID: "fortificar", Tipo: Habilidad, Nombre: "Fortificar", Ingles: "Fortify", Reglas: "702.67",
		Impreso: "Fortificar {3} ({3}: Anéxalo a la tierra objetivo que controlas. Juega la habilidad de fortificar como un conjuro. …", Carta: "Fuerte de acero oscuro (FUT)",
		Secciones: []Seccion{
			queHace("Pagas el coste para anexar la Fortificación a una tierra que controles, solo como un conjuro (702.67a)."),
			detalles("Las Fortificaciones son a las tierras lo que los Equipos a las criaturas (ruling oficial). Si la tierra deja de ser legal para ella, se desanexa y sigue en el campo de batalla (704.5n)."),
			ojo("En las cartas antiguas dice «juega la habilidad»: es activarla (701.18e)."),
		},
		Alias:        []string{"fortificar", "fortificada", "fortificacion", "fortify"},
		Relacionadas: []string{"equipar", "anexar"},
	},
	{
		ID: "caballeria", Tipo: Habilidad, Nombre: "Caballería", Ingles: "Horsemanship", Reglas: "702.31",
		Impreso: "Caballería. (Esta criatura no puede ser bloqueada excepto por criaturas con la habilidad de caballería.)", Carta: "Heraldo de la cabalgada (MOC)",
		Secciones: []Seccion{
			queHace("Solo pueden bloquearla criaturas con caballería (702.31b)."),
			detalles("Al revés que «se desvanece», sí puede bloquear a criaturas sin caballería (702.31b). Tenerla varias veces no añade nada (702.31c)."),
			ojo("Ver escenario E317."),
		},
		Alias:        []string{"caballeria", "horsemanship"},
		Relacionadas: []string{"se-desvanece"},
	},

	// --- Tanda 15 (v1.44.0): las habilidades del 702 que faltaban ---
	{
		ID: "absorber", Tipo: Habilidad, Nombre: "Absorber", Ingles: "Absorb", Reglas: "702.64",
		Impreso: "Todas las criaturas Fragmentado tienen la habilidad de absorber 1. (Si una fuente fuera a hacerle daño a un Fragmentado, prevén 1 punto de ese daño.)", Carta: "Fragmentado de la linfa (TSR)",
		Secciones: []Seccion{
			queHace("Habilidad estática: cada vez que una fuente vaya a hacerle daño a la criatura, se previene N de ese daño (702.64a)."),
			detalles("Se aplica a cada fuente por separado: si dos criaturas le hacen daño a la vez, previene N del daño de cada una (702.64b, ruling oficial). Si tiene varias veces absorber, cada una se aplica por separado (702.64c). Si hay varios efectos que modifican ese daño, elige el orden el controlador de la criatura que lo recibe (616.1, ruling oficial)."),
			ojo("Contra el daño que «no se puede prevenir» no hace nada (615.12)."),
		},
		Alias:        []string{"absorber", "absorbe", "absorb"},
		Relacionadas: []string{"efectos-de-reemplazo"},
	},
	{
		ID: "cambio-de-aura", Tipo: Habilidad, Nombre: "Cambio de aura", Ingles: "Aura swap", Reglas: "702.65",
		Impreso: "Cambio de aura {2}{U} ({2}{U}: Intercambia este aura con una carta de aura en tu mano.)", Carta: "Alas arcanas (FUT)",
		Secciones: []Seccion{
			queHace("Habilidad activada de algunas Auras: pagas el coste y puedes intercambiar el Aura del campo de batalla por una carta de Aura de tu mano (702.65a)."),
			detalles("El intercambio es simultáneo y ocurre al resolverse la habilidad (ruling oficial). El Aura que llega de la mano queda anexada al mismo objeto que la otra (701.12e)."),
			ojo("Si una de las dos mitades no se puede hacer, por ejemplo porque el Aura de tu mano no puede encantar ese permanente, no pasa nada (702.65b, ruling oficial)."),
		},
		Alias:        []string{"cambio de aura", "aura swap"},
		Relacionadas: []string{"encantar", "intercambiar"},
	},
	{
		ID: "frenesi", Tipo: Habilidad, Nombre: "Frenesí", Ingles: "Frenzy", Reglas: "702.68",
		Impreso: "Todas las criaturas Fragmentado tienen la habilidad de frenesí 1. (Siempre que un Fragmentado ataque y no sea bloqueado, obtiene +1/+0 hasta el final del turno.)", Carta: "Fragmentado del frenesí (FUT)",
		Secciones: []Seccion{
			queHace("Habilidad disparada: siempre que la criatura ataque y no sea bloqueada, obtiene +N/+0 hasta el final del turno (702.68a)."),
			detalles("Se dispara en el paso de declarar bloqueadoras, después de declararlas, si la criatura está atacando y nadie la bloquea (ruling oficial). Si tiene varias veces frenesí, cada una se dispara por separado (702.68b)."),
			ojo("También se dispara aunque no la declararas atacante, por ejemplo si entró en el campo de batalla atacando antes de que se declararan las bloqueadoras (509.3g, ruling oficial). No se dispara si la bloquean y después se quitan del combate todas sus bloqueadoras (509.3g)."),
		},
		Alias: []string{"frenesi", "frenzy"},
	},
	{
		ID: "venenoso", Tipo: Habilidad, Nombre: "Venenoso", Ingles: "Poisonous", Reglas: "702.70",
		Impreso: "Todas las criaturas Fragmentado tienen la habilidad de venenoso 1. (Siempre que un Fragmentado haga daño de combate a un jugador, ese jugador obtiene un contador de veneno. Un jugador con diez o más contadores de veneno pierde el juego.)", Carta: "Fragmentado virulento (TSR)",
		Secciones: []Seccion{
			queHace("Habilidad disparada: siempre que la criatura haga daño de combate a un jugador, ese jugador obtiene N contadores de veneno (702.70a)."),
			detalles("Da N contadores haga el daño que haga (ruling oficial). Si la criatura no tiene infectar, el daño se hace con normalidad y quita vidas (120.3a): infectar da contadores de veneno en lugar de quitar vidas (702.90b). Si tiene varias veces venenoso, cada una se dispara por separado (702.70b)."),
			ojo("Con diez o más contadores de veneno se pierde la partida, aunque ya no quede ningún permanente con venenoso (704.5c, ruling oficial); en Gigante de dos cabezas, con quince por equipo (704.6b). Ver escenario E366."),
		},
		Alias:        []string{"venenoso", "poisonous"},
		Relacionadas: []string{"contadores-de-veneno", "infectar", "toxico"},
	},
	{
		ID: "transfigurar", Tipo: Habilidad, Nombre: "Transfigurar", Ingles: "Transfigure", Reglas: "702.71",
		Impreso: "Transfigurar {1}{B}{B} ({1}{B}{B}, sacrificar esta criatura: Busca en tu biblioteca una carta de criatura con el mismo coste de maná convertido que esta criatura y pon esa carta en juego. Luego baraja tu biblioteca. Juega esta habilidad sólo como un conjuro).", Carta: "Retuercecarne (FUT)",
		Secciones: []Seccion{
			queHace("Habilidad activada: pagas el coste y sacrificas la criatura para buscar en tu biblioteca una carta de criatura con su mismo valor de maná, ponerla en el campo de batalla y barajar. Solo cuando podrías lanzar un conjuro (702.71a)."),
			detalles("Se parece a transmutar, pero se activa con el permanente en el campo de batalla y solo encuentra criaturas (ruling oficial). Puedes no encontrar ninguna aunque la tengas (701.23b). La criatura entra sin lanzarse, así que no es un hechizo (112.1)."),
			ojo("La carta en español es de 2007 y usa nombres antiguos: el «coste de maná convertido» es el valor de maná (202.3) y «en juego» es el campo de batalla."),
		},
		Alias:        []string{"transfigurar", "transfigure"},
		Relacionadas: []string{"transmutar", "buscar", "sacrificar"},
	},
	{
		ID: "infinito", Tipo: Habilidad, Nombre: "Infinito (∞)", Ingles: "Infinity (∞)", Reglas: "702.186",
		Impreso: "{6}{B}, {T}, exiliar una criatura que controlas: Aprópiate de La Gema del Alma. (Una vez apropiada, su habilidad de ∞ pasa a estar activa.) ∞ - Al comienzo de tu mantenimiento, regresa la carta de criatura objetivo de tu cementerio al campo de batalla.", Carta: "La Gema del Alma (SPM)",
		Secciones: []Seccion{
			queHace("El símbolo ∞ va seguido de una habilidad que el permanente solo tiene mientras esté apropiado (702.186a, 702.186b)."),
			detalles("Hasta que lo apropias no tiene esa habilidad, y fuera del campo de batalla tampoco (ruling oficial). Cartas como La Gema del Alma se apropian con su propia habilidad activada, que dice «Aprópiate de…» (701.64a)."),
			ojo("Estar apropiado no se copia: una copia tiene que apropiarse por separado (701.64b, ruling oficial). Ver escenario E368."),
		},
		Alias:        []string{"infinito", "infinity", "gema", "infinity stone"},
		Relacionadas: []string{"apropiarse"},
	},
	{
		ID: "asistir", Tipo: Habilidad, Nombre: "Asistir", Ingles: "Assist", Reglas: "702.132",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Charging Binox (BBD), donde se lee «Assist».",
		Secciones: []Seccion{
			queHace("Al lanzar el hechizo puedes elegir a otro jugador, que puede pagar la parte que quiera del maná genérico del coste total (702.132a)."),
			detalles("El elegido saca su maná y paga su parte antes de que pagues tú el resto (702.132a). Solo puede pagar el genérico: el maná de color lo pagas tú (ruling oficial). Los objetivos se eligen antes de pedir ayuda (601.2c, ruling oficial). Si un efecto cambia el coste, cambia también lo que puede pagar el otro (ruling oficial)."),
			ojo("Vale cualquier otro jugador: en un duelo solo puede ayudarte tu rival (702.132a)."),
		},
		Alias:        []string{"asistir", "asistencia", "assist"},
		Relacionadas: []string{"gigante-de-dos-cabezas"},
	},
	{
		ID: "agenda-oculta", Tipo: Habilidad, Nombre: "Agenda oculta", Ingles: "Hidden agenda", Reglas: "702.106",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Hired Heist (CN2), donde se lee «Hidden agenda».",
		Secciones: []Seccion{
			queHace("Habilidad de algunas conspiraciones: al ponerla en la zona de mando al empezar la partida, la pones boca abajo y eliges en secreto el nombre de una carta (702.106a), apuntándolo en un papel que va con ella (702.106b)."),
			detalles("Siempre que tengas prioridad puedes ponerla boca arriba y revelar el nombre. Es una acción especial, sin pila (702.106c, 116.2j). La agenda doble es igual, pero con dos nombres distintos (702.106f). Al terminar la partida se revelan todas las que sigan boca abajo (702.106e)."),
			ojo("El nombre se elige al empezar la partida, no al ponerla boca arriba (ruling oficial). Si tiene una habilidad disparada, tiene que estar boca arriba antes de que pase lo que la dispara (ruling oficial)."),
		},
		Alias:        []string{"agenda oculta", "hidden agenda", "agenda doble", "double agenda"},
		Relacionadas: []string{"conspiracy-draft"},
	},
	{
		ID: "metal-viviente", Tipo: Habilidad, Nombre: "Metal viviente", Ingles: "Living metal", Reglas: "702.161",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Optimus Prime, Hero (BOT), donde se lee «Living metal».",
		Secciones: []Seccion{
			queHace("Durante tu turno, este Vehículo es además una criatura artefacto (702.161a)."),
			detalles("Mientras es criatura tiene la fuerza y la resistencia impresas (ruling oficial). En el turno de un rival no es criatura, salvo que otro efecto lo convierta en una, como uno que convierte en criaturas los artefactos que no lo son (ruling oficial). Ninguna carta con metal viviente tiene tripular."),
			ojo("Un efecto que solo se aplica a permanentes que no son criaturas le afecta solo en los turnos de tus rivales (ruling oficial). Ver escenario E365."),
		},
		Alias:        []string{"metal viviente", "living metal"},
		Relacionadas: []string{"convertir"},
	},
	{
		ID: "more-than-meets-the-eye", Tipo: Habilidad, Nombre: "More Than Meets the Eye", Ingles: "More Than Meets the Eye", Reglas: "702.162",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Optimus Prime, Hero (BOT), y la ficha se queda con el nombre inglés.",
		Secciones: []Seccion{
			queHace("Puedes lanzar la carta convertida, con la cara trasera boca arriba, pagando este coste en vez de su coste de maná (702.162a)."),
			detalles("Es un coste alternativo: no se combina con otros costes alternativos, pero sí con costes adicionales (601.2b, ruling oficial). El hechizo tiene las características de la cara trasera y entra en el campo de batalla con ella boca arriba (ruling oficial). Su valor de maná es el de la cara frontal (ruling oficial)."),
			ojo("Funciona desde cualquier zona desde la que puedas lanzar la carta (702.162a)."),
		},
		Alias:        []string{"more than meets the eye", "transformers"},
		Relacionadas: []string{"convertir"},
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
			detalles("No es daño de combate (701.14d), así que arrolla y daña primero no influyen. Toque mortal y vínculo vital sí funcionan, porque se aplican a cualquier daño (702.2b, 702.15b). Si una de las dos deja de estar en el campo, deja de ser una criatura o deja de ser un objetivo legal, ninguna lucha (701.14b)."),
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
			queHace("«Descubre N»: exilias cartas de arriba de tu biblioteca hasta exiliar una que no sea tierra con valor de maná N o menos. Puedes lanzarla sin pagar su coste de maná si el hechizo resultante tiene valor de maná N o menos; si no la lanzas, va a tu mano. El resto va al fondo en orden aleatorio (701.57a)."),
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
			detalles("No es un permanente nuevo: los efectos que tenía le siguen afectando (701.27c). Fuera del campo de batalla y de la pila, una carta de dos caras solo tiene las características de su cara frontal (712.6a), y si es de las que se transforman (no modal), con la cara trasera boca arriba su valor de maná es el de la cara frontal (712.6d). Las cartas modales de dos caras se lanzan eligiendo la cara (712.8b), y una tierra modal entra con la cara de tierra que elijas (712.9)."),
			ojo("Como es el mismo permanente, si lo controlas desde el principio del turno puede atacar aunque se acabe de transformar (701.27c, 302.6). Ver escenario E53."),
		},
		Alias:        []string{"transformar", "transforma", "transform", "dos caras", "double faced", "cara trasera"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},

	// --- Tanda 4 (v1.25.0) ---
	{
		ID: "incubar", Tipo: Accion, Nombre: "Incubar", Ingles: "Incubate", Reglas: "701.53",
		Impreso: `… incuba 2. (Crea una ficha de Incubadora con dos contadores +1/+1 sobre ella y "{2}: Transforma este artefacto". Se transforma en una criatura artefacto Pirexiano 0/0.)`, Carta: "Asimilar la esencia (MOM)",
		Secciones: []Seccion{
			queHace("Creas una ficha de Incubadora con N contadores +1/+1 (701.53a). Es un artefacto de dos caras con «{2}: Transforma este artefacto», y por detrás es una criatura artefacto Pirexiano 0/0, que con los contadores queda N/N (701.53b)."),
			detalles("Los contadores están puestos desde que se crea, aunque todavía no sea una criatura (701.53a). Al transformarse sigue siendo el mismo permanente (701.27c)."),
			ojo("Si la creas y la transformas el mismo turno, todavía no puede atacar (302.6). Ver escenario E82."),
		},
		Alias:        []string{"incubar", "incuba", "incubadora", "incubate", "incubator", "pirexiano"},
		Relacionadas: []string{"transformar", "ficha", "mareo-de-invocacion"},
	},
	{
		ID: "manifestar-miedo", Tipo: Accion, Nombre: "Manifestar miedo", Ingles: "Manifest dread", Reglas: "701.62, 701.40",
		Impreso: "… manifiesta miedo. (Mira las dos primeras cartas de tu biblioteca. Pon una de ellas en el campo de batalla boca abajo como una criatura 2/2 y la otra en tu cementerio. Ponla boca arriba en cualquier momento por su coste de maná si es una carta de criatura.)", Carta: "Ojo aberrante (DSK)",
		Secciones: []Seccion{
			queHace("Miras las dos primeras cartas de tu biblioteca, pones una boca abajo en el campo de batalla como una criatura 2/2 sin texto y la otra en tu cementerio (701.62a, 701.40a)."),
			detalles("Si es una carta de criatura, puedes ponerla boca arriba cuando tengas prioridad pagando su coste de maná (701.40b), o su coste de disfrazarse si lo tiene (701.40d). Con una sola carta en la biblioteca, la manifiestas sin poder elegir (ruling oficial)."),
			ojo("Si no es una criatura (un conjuro, una tierra…), no se puede poner boca arriba así y se queda como 2/2 (701.40b, 701.40g). Ver escenario E83."),
		},
		Alias:        []string{"manifestar miedo", "manifiesta miedo", "manifest dread", "manifestar", "manifest"},
		Relacionadas: []string{"boca-abajo", "disfrazarse"},
	},
	{
		ID: "recabar-pruebas", Tipo: Accion, Nombre: "Recabar pruebas", Ingles: "Collect evidence", Reglas: "701.59",
		Impreso: "Como coste adicional para lanzar este hechizo, puedes recabar pruebas 8. (Exilia cartas de tu cementerio con valor de maná total de 8 o más.)", Carta: "Analizar el polen (MKM)",
		Secciones: []Seccion{
			queHace("Exilias cartas de tu cementerio cuyo valor de maná sume N o más (701.59a)."),
			detalles("Si no llegas a N, no puedes elegir recabar pruebas (701.59b). Una vez anunciado el hechizo, el rival no puede quitarte cartas del cementerio para impedirlo (ruling oficial)."),
			ojo("Las tierras no tienen coste de maná, así que su valor de maná es 0 y no suman (202.3a)."),
		},
		Alias:        []string{"recabar pruebas", "recabaste", "collect evidence", "pruebas"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "sospechar", Tipo: Accion, Nombre: "Sospechar", Ingles: "Suspect", Reglas: "701.60",
		Impreso: "… sospechas de hasta una criatura objetivo que controla un oponente. (Una criatura sospechosa tiene la habilidad de amenaza y no puede bloquear.)", Carta: "Lammasu absolutorio (MKM)",
		Secciones: []Seccion{
			queHace("La criatura pasa a ser sospechosa hasta que deja el campo de batalla o algo se lo quita (701.60a). Mientras lo es, tiene amenaza y no puede bloquear (701.60c)."),
			detalles("Sospechosa es una marca, no una habilidad: si la criatura pierde sus habilidades, pierde la amenaza y el no poder bloquear, pero sigue siendo sospechosa (ruling oficial). No pasa a una copia (701.60b)."),
			ojo("Volver a sospechar de una criatura que ya es sospechosa no hace nada (701.60d). Ver escenario E84."),
		},
		Alias:        []string{"sospechar", "sospechosa", "sospechas", "suspect", "suspected"},
		Relacionadas: []string{"amenaza"},
	},
	{
		ID: "adaptar", Tipo: Accion, Nombre: "Adaptar", Ingles: "Adapt", Reglas: "701.46",
		Impreso: "{2}{B}{G}: Adaptar 2. (Si esta criatura no tiene contadores +1/+1 sobre ella, pon dos contadores +1/+1 sobre ella.)", Carta: "Wombat maldito (MH3)",
		Secciones: []Seccion{
			queHace("Si el permanente no tiene contadores +1/+1, le pones N (701.46a)."),
			detalles("Puedes activar la habilidad aunque ya tenga contadores: al resolverse, simplemente no pasa nada. Si pierde todos sus contadores +1/+1, puede volver a adaptarse (ruling oficial)."),
			ojo("Basta con un contador +1/+1, venga de donde venga, para que no haga nada (701.46a)."),
		},
		Alias: []string{"adaptar", "adapta", "adapt"},
	},
	{
		ID: "el-anillo-te-tienta", Tipo: Accion, Nombre: "El Anillo te tienta", Ingles: "The Ring tempts you", Reglas: "701.54",
		Impreso: "Roba una carta. El Anillo te tienta.", Carta: "Huir del cumpleaños (LTR)",
		Secciones: []Seccion{
			queHace("Si no tienes el emblema El Anillo, lo consigues. Después eliges una criatura tuya como portador del Anillo (701.54a, 701.54c). Según las veces que te ha tentado, el Anillo gana habilidades (701.54c):",
				"La primera vez: tu portador es legendario y no puede ser bloqueado por criaturas con más fuerza.",
				"La segunda: cuando tu portador ataca, robas una carta y luego descartas una.",
				"La tercera: cuando una criatura bloquea a tu portador, su controlador la sacrifica al final del combate.",
				"La cuarta: cuando tu portador hace daño de combate a un jugador, cada oponente pierde 3 vidas."),
			detalles("El Anillo es un emblema: no es una carta ni un permanente (114.5). Puede tentarte aunque no tengas criaturas, si tienes alguna tienes que elegir una, y cada jugador tiene un solo Anillo y un solo portador (ruling oficial)."),
			ojo("Las habilidades que gana el Anillo son para el resto de la partida (ruling oficial). Ver escenario E85."),
		},
		Alias:        []string{"el anillo te tienta", "anillo", "portador del anillo", "the ring tempts you", "ring", "ring bearer"},
		Relacionadas: []string{"regla-de-legendarios"},
	},
	{
		ID: "rebuscar", Tipo: Accion, Nombre: "Rebuscar", Ingles: "Forage", Reglas: "701.61",
		Impreso: "… puedes rebuscar. Si lo haces, pon dos contadores +1/+1 sobre ella. (Para rebuscar, exilia tres cartas de tu cementerio o sacrifica una Comida.)", Carta: "Protectora peludita (BLB)",
		Secciones: []Seccion{
			queHace("Exilias tres cartas de tu cementerio o sacrificas una Comida (701.61a)."),
			detalles("Si no tienes tres cartas en el cementerio ni una Comida, no puedes elegir rebuscar (ruling oficial). Una misma Comida no sirve para pagar dos costes a la vez (ruling oficial)."),
			ojo("Una vez anunciado el hechizo o la habilidad, el rival no puede quitarte las cartas del cementerio ni la Comida para impedirlo (ruling oficial)."),
		},
		Alias:        []string{"rebuscar", "forage"},
		Relacionadas: []string{"comida", "sacrificar", "exiliar"},
	},
	{
		ID: "enmascarar", Tipo: Accion, Nombre: "Enmascarar", Ingles: "Cloak", Reglas: "701.58",
		Impreso: "(Para enmascarar una carta, ponla en el campo de batalla boca abajo como una criatura 2/2 con la habilidad de rebatir {2}. Ponla boca arriba en cualquier momento por su coste de maná si es una carta de criatura.)", Carta: "Gabardina críptica (MKM)",
		Secciones: []Seccion{
			queHace("Pones la carta boca abajo en el campo de batalla como una criatura 2/2 con rebatir {2}, sin nombre, subtipos ni coste de maná (701.58a)."),
			detalles("Si es una carta de criatura, puedes ponerla boca arriba cuando tengas prioridad pagando su coste de maná (701.58b), o su coste de disfrazarse si lo tiene (701.58d). Si es un instantáneo o un conjuro, no se puede poner boca arriba (701.58g)."),
			ojo("Es como manifestar, pero con rebatir {2} (701.58a, 701.40a)."),
		},
		Alias:        []string{"enmascarar", "enmascara", "cloak", "cloaked"},
		Relacionadas: []string{"boca-abajo", "manifestar-miedo", "rebatir"},
	},

	// --- Tanda 5 (v1.26.0) ---
	{
		ID: "aprender", Tipo: Accion, Nombre: "Aprender", Ingles: "Learn", Reglas: "701.48",
		Impreso: "Cuando la Profesora de simbología entre al campo de batalla, aprende. (Puedes mostrar una carta de Lección de la cual eres propietario de fuera del juego y ponerla en tu mano o descartar una carta para robar una carta.)", Carta: "Profesora de simbología (STX)",
		Secciones: []Seccion{
			queHace("Eliges una de tres opciones: descartar una carta para robar otra; mostrar una carta de Lección tuya de fuera del juego y ponerla en tu mano; o no hacer nada (701.48a, ruling oficial)."),
			detalles("En un draft, «fuera del juego» son las cartas de tu pool que no están en el mazo (400.11a, ruling oficial)."),
			ojo("La Lección que traes se queda en la partida hasta que acaba (400.11b). Ver escenario E126."),
		},
		Alias:        []string{"aprender", "aprende", "learn", "leccion", "lesson"},
		Relacionadas: []string{"banquillo"},
	},
	{
		ID: "adentrarse-en-la-mazmorra", Tipo: Accion, Nombre: "Adentrarse en la mazmorra", Ingles: "Venture into the dungeon", Reglas: "701.49, 309.2",
		Impreso: "Cuando la Gárgola de claustro entre al campo de batalla, adéntrate en la mazmorra. (Entra en la primera sala o avanza a la siguiente.)", Carta: "Gárgola de claustro (AFR)",
		Secciones: []Seccion{
			queHace("Si no estás en ninguna mazmorra, eliges una carta de mazmorra de fuera del juego, la pones en la zona de mando y entras en su primera sala. Si ya estás en una, avanzas a la sala siguiente siguiendo una flecha (701.49a, 701.49b). Cada sala tiene una habilidad que se dispara al entrar en ella (309.4c)."),
			detalles("Las mazmorras no forman parte del mazo ni del banquillo, y puedes usar cualquiera, incluso una que ya hayas completado, salvo la de la iniciativa (Undercity, en inglés), en la que solo se entra con la iniciativa (309.2, 727.2, ruling oficial). Si te adentras estando en la última sala, completas esa mazmorra y empiezas otra (701.49c). Cuando se resuelve la última sala, la mazmorra queda completada y sale de la partida (309.6, 309.7). Solo se puede estar en una a la vez (309.3)."),
			ojo("No son permanentes ni se pueden lanzar (309.2c). Ver escenario E127."),
		},
		Alias:        []string{"adentrarse en la mazmorra", "adentrate", "mazmorra", "venture", "dungeon", "completar una mazmorra", "sala"},
		Relacionadas: []string{"iniciativa"},
	},
	{
		ID: "incitar", Tipo: Accion, Nombre: "Incitar", Ingles: "Goad", Reglas: "701.15",
		Impreso: "Gira la criatura objetivo que controla un oponente. Incítala. (Hasta tu próximo turno, esa criatura ataca cada combate si puede y ataca a un jugador que no seas tú si puede.)", Carta: "Dragón de Océano (CLB)",
		Secciones: []Seccion{
			queHace("Hasta tu próximo turno, la criatura incitada ataca en cada combate si puede, y a un jugador que no seas tú si puede (701.15a, 701.15b)."),
			detalles("No es una habilidad: aunque pierda todas las habilidades, sigue incitada (701.15b, ruling oficial). Si está girada o no puede atacar, no ataca (ruling oficial). En multijugador, si la incitan varios jugadores, tiene que atacar a uno que no la haya incitado, si puede (701.15c, ruling oficial)."),
			ojo("En una partida a dos tiene que atacar igualmente, a ti o a uno de tus planeswalkers o batallas (ruling oficial). Ver escenario E124."),
		},
		Alias:        []string{"incitar", "incitada", "incita", "goad", "goaded"},
		Relacionadas: []string{"prisa"},
	},
	// --- Tanda 7 (v1.28.0) ---
	{
		ID: "espolear", Tipo: Accion, Nombre: "Espolear", Ingles: "Exert", Reglas: "701.43",
		Impreso: "Puedes espolear al Camarada de simiente entregado en cuanto ataque. … (Una criatura espoleada no se enderezará durante tu próximo paso de enderezar.)", Carta: "Camarada de simiente entregado (AKH)",
		Secciones: []Seccion{
			queHace("Eliges que el permanente no se enderece en tu próximo paso de enderezar (701.43a)."),
			detalles("En estas cartas se decide **al declararla atacante**, no después (701.43d, ruling oficial). Si de todas formas está enderezada en ese paso, por ejemplo porque tiene vigilancia, la parte de no enderezarse termina sin hacer nada, pero lo que dé espolearla lo obtienes igual (701.43d, ruling oficial)."),
			ojo("Ver escenario E169."),
		},
		Alias:        []string{"espolear", "espoleada", "exert", "exerted"},
		Relacionadas: []string{"vigilancia"},
	},
	{
		ID: "apoyar", Tipo: Accion, Nombre: "Apoyar", Ingles: "Support", Reglas: "701.41",
		Impreso: "Cuando esta criatura entre, apoya 2. (Pon un contador +1/+1 sobre cada una de hasta otras dos criaturas objetivo.)", Carta: "Mecenas pudiente (FIC)",
		Secciones: []Seccion{
			queHace("Pones un contador +1/+1 sobre cada una de hasta N criaturas objetivo. Si lo hace un permanente, tienen que ser **otras** criaturas, no él mismo (701.41a)."),
			detalles("Puedes elegir criaturas de un rival, pero nunca poner dos contadores sobre la misma (ruling oficial)."),
		},
		Alias: []string{"apoyar", "apoya", "support"},
	},
	{
		ID: "votar", Tipo: Accion, Nombre: "Votar", Ingles: "Vote", Reglas: "701.38",
		Impreso: "… cada jugador vota por un permanente que no sea tierra que no controlas. …", Carta: "Juicio del consejo (OTC)",
		Secciones: []Seccion{
			queHace("Cada jugador, empezando por quien indique la carta y siguiendo el orden de turno, elige una de las opciones (701.38a)."),
			detalles("Se vota al resolverse, así que nadie puede responder sabiendo el resultado (ruling oficial). Nadie puede abstenerse, y cada uno ve lo que votaron los anteriores (ruling oficial). Si un jugador tiene varios votos, los emite todos a la vez (701.38d)."),
			ojo("Ver escenario E201."),
		},
		Alias:        []string{"votar", "vota", "voto", "vote"},
		Relacionadas: []string{"voluntad-del-consejo", "dilema-del-consejo"},
	},
	// --- Tanda 8 (v1.29.0) ---
	{
		ID: "regenerar", Tipo: Accion, Nombre: "Regenerar", Ingles: "Regenerate", Reglas: "701.19",
		Impreso: "{B}: Regenera esta criatura. (La próxima vez que esta criatura fuese a ser destruida este turno, en vez de eso, gírala, remuévela del combate y cura todo el daño que haya recibido.)", Carta: "Abominación torcida (DRC)",
		Secciones: []Seccion{
			queHace("Crea un «escudo»: la próxima vez que el permanente fuera a ser destruido este turno, en vez de eso se le quita todo el daño, se gira y, si está en combate, sale de él (701.19a)."),
			detalles("Solo protege de **ser destruido**: no salva de que lo sacrifiquen (701.21a) ni de quedarse con resistencia 0 (704.5f). Hay que activarlo antes de que llegue la destrucción, y el escudo se pierde al acabar el turno si no se usa (701.19a)."),
			ojo("Si una carta dice «no puede ser regenerada», puedes activar el escudo, pero no sirve (701.19c). Ver escenario E227."),
		},
		Alias:        []string{"regenerar", "regenera", "regenerate", "escudo de regeneracion"},
		Relacionadas: []string{"destruir", "indestructible"},
	},
	{
		ID: "fortalecer", Tipo: Accion, Nombre: "Fortalecer", Ingles: "Bolster", Reglas: "701.39",
		Impreso: "(Para fortalecer X, elige la criatura con menor resistencia entre las criaturas que controlas y pon X contadores +1/+1 sobre ella.)", Carta: "Toque del invocador solar (DTK)",
		Secciones: []Seccion{
			queHace("Pones N contadores +1/+1 sobre la criatura que controlas con menos resistencia (701.39a)."),
			detalles("Si hay empate, eliges entre las empatadas (701.39a). No hace objetivo, y la criatura se elige al resolverse (ruling oficial)."),
			ojo("Ver escenario E226."),
		},
		Alias: []string{"fortalecer", "fortalece", "bolster"},
	},
	{
		ID: "monstruosidad", Tipo: Accion, Nombre: "Monstruosidad", Ingles: "Monstrosity", Reglas: "701.37",
		Impreso: "{3}{G}{W}: Monstruosidad 1. (Si esta criatura no es monstruosa, pon un contador +1/+1 sobre ella y se convierte en monstruosa.)", Carta: "León melena de lana (MSC)",
		Secciones: []Seccion{
			queHace("Si el permanente no es monstruoso, recibe N contadores +1/+1 y pasa a ser monstruoso (701.37a)."),
			detalles("Solo una vez: si ya es monstruoso cuando se resuelve, no pasa nada (701.37a, ruling oficial). Monstruoso no es una habilidad: aunque la pierda, sigue siéndolo hasta que deje el campo de batalla (701.37b)."),
			ojo("Ver escenario E228."),
		},
		Alias: []string{"monstruosidad", "monstruoso", "monstrosity", "monstrous"},
	},
	{
		ID: "combinar", Tipo: Accion, Nombre: "Combinar", Ingles: "Meld", Reglas: "701.42, 713.1a",
		Impreso: "{3}{R}{R}, {T}: Si eres propietario del Destacamento de Hanweir y del Baluarte de Hanweir y controlas ambas cartas, exílialas. Luego, combínalas para formar Hanweir, pueblo enajenado.", Carta: "Destacamento de Hanweir (EMN)",
		Secciones: []Seccion{
			queHace("Dos cartas concretas, una pareja de combinación, se exilian y vuelven al campo de batalla juntas por su cara trasera, como un solo permanente grande (701.42a, 713.1a)."),
			detalles("Solo se pueden combinar las dos cartas de una misma pareja, nunca fichas (701.42b). El permanente combinado tiene las características de la cara trasera conjunta, y su valor de maná es la suma de las dos caras frontales (713.5c)."),
			ojo("Si el permanente combinado deja el campo de batalla, van las dos cartas a la misma zona (713.8). Ver escenario E229."),
		},
		Alias: []string{"combinar", "combinalas", "meld", "carta combinada"},
	},
	// --- Tanda 10 (v1.31.0) ---
	{
		ID: "repoblar", Tipo: Accion, Nombre: "Repoblar", Ingles: "Populate", Reglas: "701.36",
		Impreso: "(Para repoblar, crea una ficha que es una copia de una ficha de criatura que controlas.)", Carta: "Iteración resuelta (SOC)",
		Secciones: []Seccion{
			queHace("Eliges una ficha de criatura que controles y creas otra que es una copia suya (701.36a)."),
			detalles("Si no tienes fichas de criatura, no pasa nada (701.36b). No hace objetivo, y la copia no copia contadores, Auras ni si está girada (ruling oficial)."),
			ojo("Ver escenario E255."),
		},
		Alias:        []string{"repoblar", "repuebla", "populate"},
		Relacionadas: []string{"ficha", "crear"},
	},
	{
		ID: "detener", Tipo: Accion, Nombre: "Detener", Ingles: "Detain", Reglas: "701.35",
		Impreso: "(Hasta tu próximo turno, esa criatura no puede atacar ni bloquear y sus habilidades activadas no pueden activarse.)", Carta: "Recaudador de impuestos (ACR)",
		Secciones: []Seccion{
			queHace("Hasta tu próximo turno, el permanente detenido no puede atacar ni bloquear, ni activar sus habilidades activadas (701.35a)."),
			detalles("Tampoco sus habilidades de maná; sus habilidades estáticas y disparadas siguen funcionando (ruling oficial). Si ya estaba atacando o bloqueando, sigue en el combate (ruling oficial)."),
			ojo("Ver escenario E256."),
		},
		Alias: []string{"detener", "detenida", "detain"},
	},

	// --- Tanda 11 (v1.32.0) ---
	{
		ID: "enfrentarse", Tipo: Accion, Nombre: "Enfrentarse", Ingles: "Clash", Reglas: "701.30",
		Impreso: "… y luego te enfrentas a un oponente. Si ganas, repite este proceso. (Cada jugador enfrentado muestra la primera carta de su biblioteca y luego pone esa carta a su elección en la parte superior o en el fondo. Gana el jugador cuya carta tenga el mayor valor de maná.)", Carta: "Avaricia del acaparador (ECC)",
		Secciones: []Seccion{
			queHace("Cada jugador que se enfrenta muestra la primera carta de su biblioteca y decide si la deja arriba o la pone en el fondo (701.30a). «Te enfrentas a un oponente» significa que eliges un oponente y que cada uno de los dos se enfrenta (701.30b)."),
			detalles("Las cartas se muestran a la vez, y luego cada jugador decide dónde va la suya, empezando por el jugador activo (701.30c). Gana quien muestre una carta con más valor de maná que todas las demás: si hay empate, no gana nadie (701.30d). Puedes ganar aunque el enfrentamiento lo haya provocado una carta del rival (ruling oficial)."),
			ojo("Una tierra tiene valor de maná 0 (202.3a). No tiene nada que ver con «enfrentarse a un dilema», que es elegir modos (700.17). Ver escenario E270."),
		},
		Alias:        []string{"enfrentarse", "te enfrentas", "enfrentate", "enfrentado", "clash"},
		Relacionadas: []string{"dilema"},
	},

	// --- Tanda 13 (v1.41.0): acciones básicas ---
	{
		ID: "activar", Tipo: Accion, Nombre: "Activar", Ingles: "Activate", Reglas: "701.2",
		Impreso: "Girar dos criaturas y/o artefactos enderezados que controlas: Pon un contador +1/+1 sobre Worf. Activa esto solo como un conjuro.", Carta: "Worf, guerrero con honor (TRK)",
		Secciones: []Seccion{
			queHace("Activar una habilidad activada, las que se escriben «coste: efecto», es ponerla en la pila y pagar sus costes; luego se resuelve (701.2a, 602.1a)."),
			detalles("Normalmente solo puede activarla quien controla el objeto, y en cualquier momento en que tenga prioridad, salvo que la carta lo limite, por ejemplo «solo como un conjuro» (701.2a, 117.1b). Las habilidades de maná no usan la pila (605.3b)."),
			ojo("Si una criatura tiene una habilidad con {T} o {Q} en el coste, solo puedes activarla si la controlas de forma continua desde el comienzo de tu último turno, salvo que tenga prisa (302.6, 702.10c). No afecta a tierras ni a artefactos que no son criaturas, ni a costes como «girar dos criaturas y/o artefactos enderezados que controlas»: para esos valen criaturas recién llegadas (ruling oficial). Ver escenario E301."),
		},
		Alias:        []string{"activar", "activa", "activate", "habilidad activada"},
		Relacionadas: []string{"prioridad", "pila"},
	},
	{
		ID: "anexar", Tipo: Accion, Nombre: "Anexar", Ingles: "Attach", Reglas: "701.3",
		Impreso: "… Anexa a Dardo a hasta una criatura objetivo que controlas. …", Carta: "Dardo, espada de Bilbo (HOB)",
		Secciones: []Seccion{
			queHace("Poner un Aura, un Equipo o una Fortificación sobre un objeto o un jugador (701.3a)."),
			detalles("No se puede anexar a algo que no podría encantar, equipar o fortificar; si un efecto lo intenta, no se mueve (701.3a, 701.3b). Al anexarlo a otro objeto recibe una marca de tiempo nueva (701.3c)."),
			ojo("Si un rival gana el control de tu criatura equipada, el Equipo sigue siendo tuyo; con las Auras pasa igual (301.5d, 303.4e). Ver escenario E302."),
		},
		Alias:        []string{"anexar", "anexa", "desanexar", "attach", "unattach"},
		Relacionadas: []string{"equipar", "encantar"},
	},
	{
		ID: "lanzar", Tipo: Accion, Nombre: "Lanzar", Ingles: "Cast", Reglas: "701.5",
		Impreso: "Puedes lanzar esta carta desde tu cementerio. Si lo haces, entra con un contador de consumación sobre ella.", Carta: "Veterana de las batallitas (TRK)",
		Secciones: []Seccion{
			queHace("Lanzar un hechizo es moverlo de donde esté, normalmente la mano, a la pila y pagar sus costes; luego se resuelve (701.5a)."),
			detalles("Se lanza cuando tienes prioridad (701.5a). Lo que no es un instantáneo ni tiene destello (conjuros, criaturas, artefactos, encantamientos, planeswalkers y batallas) solo se lanza en tu fase principal con la pila vacía, salvo que un efecto diga otra cosa (307.1, 302.1, 301.1, 303.1, 306.1, 310.1). Copiar un hechizo que está en la pila no es lanzarlo (707.10), pero si un efecto dice que lances una copia de una carta, esa copia sí se lanza (707.12). Jugar una tierra no es lanzar (701.18a)."),
			ojo("En las cartas antiguas, «jugar» un hechizo es lanzarlo (701.18d). Ver escenario E295."),
		},
		Alias:        []string{"lanzar", "lanza", "lances", "cast"},
		Relacionadas: []string{"pila", "prioridad", "jugar"},
	},
	{
		ID: "jugar", Tipo: Accion, Nombre: "Jugar", Ingles: "Play", Reglas: "701.18",
		Impreso: "Puedes jugar una tierra adicional en cada uno de tus turnos.", Carta: "Capitana Kathryn Janeway (TRK)",
		Secciones: []Seccion{
			queHace("Jugar una tierra es ponerla en el campo de batalla desde donde esté, normalmente la mano. Jugar una carta es jugarla como tierra o lanzarla como hechizo, según lo que sea (701.18a, 701.18b)."),
			detalles("Jugar una tierra es una acción especial: no usa la pila, así que no se puede responder (701.18a, 116.2a). Se hace en tu fase principal, con la pila vacía y si aún no has jugado una tierra en el turno, salvo que un efecto te deje jugar más (701.18a, 305.2). Poner una tierra en el campo de batalla con un efecto no es jugarla (701.18a)."),
			ojo("En las cartas antiguas, «jugar» un hechizo o una habilidad es lanzarlo o activarla (701.18d, 701.18e). Ver escenario E295 y escenario E296."),
		},
		Alias:        []string{"jugar", "juega", "jugar una tierra", "play", "play a land"},
		Relacionadas: []string{"lanzar"},
	},
	{
		ID: "descartar", Tipo: Accion, Nombre: "Descartar", Ingles: "Discard", Reglas: "701.9",
		Impreso: "{2}, {T}: Roba una carta y luego descarta una carta.", Carta: "Procesador isolineal (TRK)",
		Secciones: []Seccion{
			queHace("Mover una carta de tu mano a tu cementerio (701.9a)."),
			detalles("Normalmente eliges tú qué carta descartas, pero algunos efectos piden descartar al azar o dejan que la elija otro jugador (701.9b)."),
			ojo("Algunas habilidades aprovechan el descarte, como demencia (702.35a). Ver escenario E297."),
		},
		Alias:        []string{"descartar", "descarta", "discard"},
		Relacionadas: []string{"demencia"},
	},
	{
		ID: "intercambiar", Tipo: Accion, Nombre: "Intercambiar", Ingles: "Exchange", Reglas: "701.12",
		Impreso: "… puedes intercambiar el control de otras dos criaturas objetivo controladas por jugadores distintos.", Carta: "Kitsune, hija del dragón (TMT)",
		Secciones: []Seccion{
			queHace("Cambiar dos cosas entre sí, por ejemplo el control de dos permanentes o los totales de vidas (701.12a)."),
			detalles("Si el intercambio no se puede hacer entero, no se hace nada (701.12a). Si los dos permanentes los controla el mismo jugador, no pasa nada (701.12b). Al intercambiar vidas, cada uno gana o pierde lo necesario para quedarse con el total que tenía el otro (701.12c)."),
			ojo("Ganar el control de una criatura no te da el de sus Auras ni sus Equipos (301.5d, 303.4e). Ver escenario E303."),
		},
		Alias: []string{"intercambiar", "intercambia", "exchange"},
	},
	{
		ID: "mostrar", Tipo: Accion, Nombre: "Mostrar", Ingles: "Reveal", Reglas: "701.20",
		Impreso: "{T}: Muestra la primera carta de tu biblioteca. Si es una carta de artefacto, roba una carta.", Carta: "Iron Lad, destino divergente (MSH)",
		Secciones: []Seccion{
			queHace("Enseñar una carta a todos los jugadores durante un momento (701.20a)."),
			detalles("Mostrar una carta no la cambia de zona (701.20b). Sigue a la vista lo que haga falta para terminar lo que la mostró (701.20a). «Mirar» funciona igual, pero solo la ve el jugador indicado (701.20e)."),
			ojo("Ver escenario E298."),
		},
		Alias: []string{"mostrar", "muestra", "reveal", "mirar"},
	},
	{
		ID: "barajar", Tipo: Accion, Nombre: "Barajar", Ingles: "Shuffle", Reglas: "701.24",
		Impreso: "Busca en tu biblioteca una carta de Aura, Equipo o Astronave, muéstrala, ponla en tu mano y luego baraja.", Carta: "Repostaje de la Federación (TRK)",
		Secciones: []Seccion{
			queHace("Ordenar al azar una biblioteca o un montón boca abajo, de forma que nadie sepa su orden (701.24a)."),
			detalles("Si buscas cartas y luego barajas, las encontradas no entran en el barajado (701.24b). Al buscar una carta con una característica, como «una carta de criatura», puedes no encontrarla aunque esté (701.23b), y aun así barajas, porque la instrucción se sigue igual (608.2c)."),
			ojo("Ver escenario E299."),
		},
		Alias:        []string{"barajar", "baraja", "shuffle"},
		Relacionadas: []string{"buscar"},
	},
	{
		ID: "girar-y-enderezar", Tipo: Accion, Nombre: "Girar y enderezar", Ingles: "Tap and untap", Reglas: "701.26",
		Impreso: "Cuando este artefacto entre o deje el campo de batalla, puedes girar o enderezar la criatura objetivo.", Carta: "Cámara de bichilancia (TMT)",
		Secciones: []Seccion{
			queHace("Girar un permanente es ponerlo de lado; enderezarlo, volver a ponerlo derecho (701.26a, 701.26b)."),
			detalles("Solo se puede girar lo que está enderezado y enderezar lo que está girado (701.26a, 701.26b). En tu paso de enderezar, al empezar tu turno, se enderezan tus permanentes, salvo los que un efecto diga que no se enderezan (502.3)."),
			ojo("Ver escenario E300."),
		},
		Alias:        []string{"girar", "gira", "girada", "enderezar", "endereza", "enderezada", "tap", "untap"},
		Relacionadas: []string{"mareo-de-invocacion"},
	},
	{
		ID: "predestinar", Tipo: Accion, Nombre: "Predestinar", Ingles: "Fateseal", Reglas: "701.29",
		Impreso: "… luego predestina 2. (Mira las primeras dos cartas de la biblioteca de un oponente, luego pon cualquier número de ellas en la parte inferior de la biblioteca de ese jugador y el resto en la parte superior en cualquier orden.)", Carta: "Convertir en mito (FUT)",
		Secciones: []Seccion{
			queHace("Como adivinar, pero con la biblioteca de un oponente: miras sus N primeras cartas y pones las que quieras en el fondo y el resto arriba, en el orden que elijas (701.29a)."),
			detalles("El oponente no tiene por qué ser el que controla el objetivo del hechizo (ruling oficial)."),
			ojo("Ver escenario E305."),
		},
		Alias:        []string{"predestinar", "predestina", "fateseal"},
		Relacionadas: []string{"adivinar"},
	},
	{
		ID: "triplicar", Tipo: Accion, Nombre: "Triplicar", Ingles: "Triple", Reglas: "701.11",
		Impreso: "… • Cielo final — {6}{G} — Triplica la fuerza y la resistencia de la criatura objetivo hasta el final del turno.", Carta: "Límite de Tifa (FIN)",
		Secciones: []Seccion{
			queHace("Triplicar la fuerza de una criatura le da +X/+0, donde X es el doble de su fuerza en ese momento; con la resistencia, igual (701.11b)."),
			detalles("Es una modificación, no fija el valor: lo que la cambie después se suma aparte, sin triplicarse (701.11a, 701.11b). Si la fuerza es negativa, en vez de eso recibe -X/-0 (701.11c)."),
			ojo("Ver escenario E304."),
		},
		Alias:        []string{"triplicar", "triplica", "triple"},
		Relacionadas: []string{"duplicar"},
	},

	// --- Tanda 15 (v1.44.0) ---
	{
		ID: "buscar", Tipo: Accion, Nombre: "Buscar", Ingles: "Search", Reglas: "701.23",
		Impreso: "Busca en tu biblioteca una carta, pon esa carta en tu mano y luego baraja.", Carta: "Tutor demoníaco (CMM)",
		Secciones: []Seccion{
			queHace("Mirar todas las cartas de una zona, aunque esté oculta, como la biblioteca, y encontrar una que cumpla lo que se pide (701.23a)."),
			detalles("Si se pide una característica, como «una carta de criatura», puedes no encontrarla aunque esté (701.23b). Si solo se pide una cantidad, como «una carta», tienes que encontrarla si la hay (701.23d). Lo que encuentras no se muestra, salvo que la carta lo diga (701.23e). Si te mandan buscar varias veces antes de barajar, es una sola búsqueda (701.23h)."),
			ojo("Poner en la mano una carta que has buscado no es robarla (121.1, ruling oficial). Ver escenario E299, escenario E363 y escenario E364."),
		},
		Alias:        []string{"buscar", "busca", "search", "tutor"},
		Relacionadas: []string{"barajar"},
	},
	{
		ID: "apropiarse", Tipo: Accion, Nombre: "Apropiarse", Ingles: "Harness", Reglas: "701.64",
		Impreso: "{5}{W}, {T}: Aprópiate de La Gema de la Mente. (Una vez apropiada, su habilidad de ∞ pasa a estar activa.)", Carta: "La Gema de la Mente (MSH)",
		Secciones: []Seccion{
			queHace("Si el permanente aún no está apropiado, pasa a estarlo (701.64a)."),
			detalles("«Apropiado» es una marca que pueden mirar otras cartas, sobre todo la habilidad de ∞ (701.64b, 702.186b). Una vez apropiado sigue así hasta que deja el campo de batalla. No es una habilidad ni se copia (701.64b)."),
			ojo("Si sale del campo de batalla y vuelve, es un objeto nuevo y ya no está apropiado (400.7, 701.64b). Ver escenario E368."),
		},
		Alias:        []string{"apropiarse", "apropiate", "apropiada", "apropiado", "harness", "harnessed"},
		Relacionadas: []string{"infinito"},
	},
	{
		ID: "decision-villanesca", Tipo: Accion, Nombre: "Enfrentarse a una decisión villanesca", Ingles: "Face a villainous choice", Reglas: "701.55",
		Impreso: "Siempre que la Base Damocles haga daño de combate a un jugador, ese jugador se enfrenta a una decisión villanesca: sacrifica una criatura que no sea ficha de su elección o pierde 2 vidas y tú robas dos cartas.", Carta: "Base Damocles, espada de Kang (MSC)",
		Secciones: []Seccion{
			queHace("El jugador que se enfrenta a la decisión elige una de las dos opciones y se hace todo lo que dice la elegida (701.55a)."),
			detalles("Puede elegir una opción ilegal o imposible, y entonces se hace todo lo que se pueda de ella (701.55b). Si varios jugadores se enfrentan a la vez, lo hacen uno a uno, en orden APNAP (701.55d). Si un efecto te hace enfrentarte varias veces, cada vez se hace entera (701.55c)."),
			ojo("Elige el jugador que se enfrenta a la decisión, no quien controla la carta (701.55a). Ver escenario E367."),
		},
		Alias: []string{"decision villanesca", "enfrentarse a una decision villanesca", "villainous choice", "face a villainous choice"},
	},
	{
		ID: "viajar-en-el-tiempo", Tipo: Accion, Nombre: "Viajar en el tiempo", Ingles: "Time travel", Reglas: "701.56",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Wibbly-wobbly, Timey-wimey (WHO), donde se lee «Time travel».",
		Secciones: []Seccion{
			queHace("Eliges los que quieras entre los permanentes que controlas con contadores de tiempo y las cartas suspendidas de las que eres propietario, y a cada uno le pones o le quitas un contador de tiempo (701.56a)."),
			detalles("Los cambios se hacen todos a la vez, y puedes dejar alguno sin tocar (ruling oficial). Las Sagas usan contadores de sabiduría, no de tiempo, así que no las mueve (ruling oficial). Si le quitas el último contador a una carta suspendida, se dispara su habilidad de lanzarla (702.62a); si se lo quitas a un permanente con desmaterializarse, lo sacrificas (702.63a)."),
			ojo("Los contadores de tiempo vienen sobre todo de suspender y de desmaterializarse (702.62a, 702.63a)."),
		},
		Alias:        []string{"viajar en el tiempo", "viaje en el tiempo", "time travel"},
		Relacionadas: []string{"suspender", "desmaterializarse"},
	},
	{
		ID: "convertir", Tipo: Accion, Nombre: "Convertir", Ingles: "Convert", Reglas: "701.28",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Optimus Prime, Hero (BOT), donde se lee «convert».",
		Secciones: []Seccion{
			queHace("Darle la vuelta a un permanente de dos caras para que quede boca arriba su otra cara. Funciona igual que transformar (701.28a)."),
			detalles("No se convierte en un objeto nuevo: conserva sus contadores, sus Auras, sus Equipos y los efectos que tenía (701.28c, ruling oficial). Lo que se dispara cuando algo se transforma también se dispara cuando se convierte, y una carta que dice «transforma» lo convierte (ruling oficial). Si algo no puede transformarse, tampoco puede convertirse (701.28g)."),
			ojo("No es lo mismo que ponerlo boca arriba o boca abajo, y no dispara lo que depende de eso (701.28b). En el campo de batalla, su valor de maná es el de la cara frontal (ruling oficial)."),
		},
		Alias:        []string{"convertir", "convierte", "convertido", "convert", "converted"},
		Relacionadas: []string{"transformar", "more-than-meets-the-eye"},
	},

	// ===================== PALABRAS DE HABILIDAD (207.2c) =====================
	// No tienen reglas propias: se explica qué piden las cartas que las llevan (texto Oracle)
	// y la ficha lo avisa en «Ojo» (ojoPalabra).
	{
		ID: "aterrizaje", Tipo: PalabraHabilidad, Nombre: "Aterrizaje", Ingles: "Landfall", Reglas: "207.2c",
		Impreso: "Aterrizaje — Siempre que una tierra que controlas entre, …", Carta: "Capitana Michael Burnham (TRK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que una tierra entra bajo tu control; en unos pocos instantáneos y conjuros es una condición: el efecto mejora si este turno entró una tierra bajo tu control."),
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
			queHace("Encabeza habilidades que piden que controles una criatura con fuerza 4 o más; alguna cuenta cuántas controlas."),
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
			detalles("Da igual de quién fuera el permanente o el hechizo, y un hechizo teletransportado cuenta aunque lo contrarresten (ruling oficial). Si la habilidad disparada dice «si…» justo después del momento en que se dispara y la condición no se cumple, no se dispara (603.4, ruling oficial); si dice «a menos que…», se dispara igual."),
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
			detalles("Si entran varias a la vez, se dispara una vez por cada una (ruling oficial). No confundir con Alianza (Rally), que pide que entre un Aliado."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"asociación", "alliance"},
		Relacionadas: []string{"alianza"},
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
			queHace("Encabeza efectos que cambian si ganaste vidas este turno (casi siempre a mejor; alguno te castiga si no las ganaste)."),
			detalles("Las que dicen «al comienzo de tu paso final, si ganaste vidas…» no se disparan si no las ganaste antes: no da tiempo a ganarlas durante el paso final (603.4, ruling oficial). Las que dicen «a menos que» se disparan siempre."),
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

	// --- Tanda 4 (v1.25.0) ---
	{
		ID: "corrupto", Tipo: PalabraHabilidad, Nombre: "Corrupto", Ingles: "Corrupted", Reglas: "207.2c",
		Impreso: "Corrupto — Mientras un oponente tenga tres o más contadores de veneno, la Apóstol de la invasión tiene la habilidad de dañar dos veces.", Carta: "Apóstol de la invasión (ONE)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si un jugador tiene tres o más contadores de veneno: casi siempre un oponente, pero algunas miran al controlador del objetivo, que puedes ser tú, y otras cuentan cada oponente envenenado."),
			detalles("Los contadores de veneno los dan sobre todo las criaturas con tóxico (702.164c). Las cartas la escriben como palabra de habilidad, aunque la lista de la 207.2c no la incluye."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"corrupto", "corrupted"},
		Relacionadas: []string{"contadores-de-veneno", "toxico"},
	},
	{
		ID: "delirio", Tipo: PalabraHabilidad, Nombre: "Delirio", Ingles: "Delirium", Reglas: "207.2c",
		Impreso: "Delirio — … Activa esto solo si entre las cartas de tu cementerio hay cuatro o más tipos de cartas y solo como un conjuro.", Carta: "Sierpe balaustrada (DSK)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si entre las cartas de tu cementerio hay cuatro o más tipos de carta."),
			detalles("Cuentan los tipos, no las cartas: una criatura artefacto suma dos, y los supertipos (legendario, básica…) y los subtipos no cuentan (ruling oficial). Un instantáneo o un conjuro con delirio no se cuenta a sí mismo, porque aún no está en el cementerio, y de una carta de dos caras solo cuenta la cara frontal (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"delirio", "delirium", "tipos de carta"},
	},
	{
		ID: "descender", Tipo: PalabraHabilidad, Nombre: "Descender", Ingles: "Descend", Reglas: "207.2c, 700.11",
		Impreso: "Descender 4 — Mientras haya cuatro o más cartas de permanente en tu cementerio, …", Carta: "Akawalli, la Torre Inquieta (LCI)",
		Secciones: []Seccion{
			queHace("«Descender 4» y «Descender 8» encabezan efectos que mejoran si tienes cuatro u ocho o más cartas de permanente en tu cementerio."),
			detalles("Las cartas de permanente son artefactos, batallas, criaturas, encantamientos, tierras y planeswalkers (110.4a). Otras cartas de la colección miran si «descendiste este turno»: si una carta de permanente fue a tu cementerio desde cualquier parte (700.11)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"descender", "descendiste", "descend", "descended"},
		Relacionadas: []string{"descenso-abismal", "morir"},
	},
	{
		ID: "inquietante", Tipo: PalabraHabilidad, Nombre: "Inquietante", Ingles: "Eerie", Reglas: "207.2c",
		Impreso: "Inquietante — Siempre que un encantamiento que controlas entre y siempre que abras del todo una Sala, …", Carta: "Curandero sectario (DSK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando entra un encantamiento tuyo y cuando abres del todo una Sala."),
			detalles("Si entran varios encantamientos a la vez, se dispara una vez por cada uno. «Abrir del todo» es abrir una puerta cuando la otra ya está abierta, o las dos a la vez (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"inquietante", "eerie"},
		Relacionadas: []string{"sala"},
	},
	{
		ID: "sobrevivir", Tipo: PalabraHabilidad, Nombre: "Sobrevivir", Ingles: "Survival", Reglas: "207.2c",
		Impreso: "Sobrevivir — Al comienzo de tu segunda fase principal, si la Superviviente cauta está girada, ganas 2 vidas.", Carta: "Superviviente cauta (DSK)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan al comienzo de tu segunda fase principal si la criatura está girada (normalmente, porque atacó)."),
			detalles("Si no está girada en ese momento, no se dispara, y no da tiempo a girarla después; solo cuenta la segunda fase principal, no otras adicionales (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"sobrevivir", "survival"},
	},
	{
		ID: "celebracion", Tipo: PalabraHabilidad, Nombre: "Celebración", Ingles: "Celebration", Reglas: "207.2c",
		Impreso: "Celebración — Los Ratones del arsenal obtienen +0/+2 mientras dos o más permanentes que no sean tierra entraran al campo de batalla bajo tu control este turno.", Carta: "Ratones del arsenal (WOE)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si este turno entraron bajo tu control dos o más permanentes que no sean tierra."),
			detalles("No hace falta que sigan en el campo de batalla, y que entren más de dos no da más (ruling oficial). Las fichas cuentan, porque son permanentes (110.1)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"celebración", "celebration"},
	},
	{
		ID: "valentia", Tipo: PalabraHabilidad, Nombre: "Valentía", Ingles: "Valiant", Reglas: "207.2c",
		Impreso: "Valentía — Siempre que la Guerrera de la flamánima sea objetivo de un hechizo o habilidad que controlas por primera vez cada turno, …", Carta: "Guerrera de la flamánima (BLB)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan la primera vez en cada turno que la criatura es objetivo de un hechizo o una habilidad tuyos."),
			detalles("Se resuelve antes que el hechizo o la habilidad que la disparó (ruling oficial). Los hechizos y habilidades del rival no la disparan."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"valentía", "valiant"},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "descenso-abismal", Tipo: PalabraHabilidad, Nombre: "Descenso abismal", Ingles: "Fathomless descent", Reglas: "207.2c",
		Impreso: "Descenso abismal — Cuando el Eco de chupacabras entre al campo de batalla, la criatura objetivo que controla un oponente obtiene -X/-X hasta el final del turno, donde X es la cantidad de cartas de permanente en tu cementerio.", Carta: "Eco de chupacabras (LCI)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que crecen según cuántas cartas de permanente tienes en tu cementerio."),
			detalles("Las cartas de permanente son artefactos, batallas, criaturas, encantamientos, tierras y planeswalkers (110.4a). En una habilidad estática, como la de un Aura, X cambia a medida que cambia tu cementerio; en un efecto que se resuelve, aunque dure hasta el final del turno, X se calcula una sola vez al resolverse (608.2h, ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"descenso abismal", "fathomless descent"},
		Relacionadas: []string{"descender"},
	},

	// --- Tanda 5 (v1.26.0) ---
	{
		ID: "hechiceria", Tipo: PalabraHabilidad, Nombre: "Hechicería", Ingles: "Magecraft", Reglas: "207.2c",
		Impreso: "Hechicería — Siempre que lances o copies un hechizo de instantáneo o de conjuro, la Novata entusiasta obtiene +1/+0 hasta el final del turno.", Carta: "Novata entusiasta (STX)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan siempre que lanzas o copias un hechizo de instantáneo o de conjuro (ruling oficial)."),
			detalles("Cada copia vuelve a dispararla (ruling oficial). Copiar una carta que no está en la pila no la dispara, pero lanzar esa copia sí (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"hechiceria", "magecraft"},
		Relacionadas: []string{"victimizar", "tormenta"},
	},
	{
		ID: "aquelarre", Tipo: PalabraHabilidad, Nombre: "Aquelarre", Ingles: "Coven", Reglas: "207.2c",
		Impreso: "Aquelarre — Al comienzo del combate en tu turno, si controlas tres o más criaturas con fuerzas distintas, la Bruja del marcavelas gana la habilidad de volar hasta el final del turno.", Carta: "Bruja del marcavelas (MID)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que piden que controles tres o más criaturas con fuerzas distintas entre sí (ruling oficial)."),
			detalles("Tienen que ser tres fuerzas diferentes: una 1/1 y dos 2/1 no valen (ruling oficial). Muchas son habilidades con «si»: la condición se comprueba al dispararse y otra vez al resolverse (603.4, ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"aquelarre", "coven"},
	},
	{
		ID: "canalizar", Tipo: PalabraHabilidad, Nombre: "Canalizar", Ingles: "Channel", Reglas: "207.2c",
		Impreso: "Canalizar — {2}, descartar la Samurái de las espadas solares: Busca en tu biblioteca una carta de Llanura básica, muéstrala, ponla en tu mano y luego baraja. Ganas 2 vidas.", Carta: "Samurái de las espadas solares (NEO)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se activan desde la mano y llevan en el coste descartar la propia carta (ruling oficial)."),
			detalles("Si piden objetivo, no se pueden activar sin uno solo para descartar la carta (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"canalizar", "channel"},
	},
	{
		ID: "atacar-en-manada", Tipo: PalabraHabilidad, Nombre: "Atacar en manada", Ingles: "Pack tactics", Reglas: "207.2c",
		Impreso: "Atacar en manada — Siempre que la Capitana hobgoblin ataque, si atacaste con criaturas con una fuerza total de 6 o más este combate, la Capitana hobgoblin gana la habilidad de dañar primero hasta el final del turno.", Carta: "Capitana hobgoblin (AFR)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando la criatura ataca, si la fuerza total de las criaturas con las que atacaste en ese combate es 6 o más."),
			detalles("Es una habilidad con «si»: la condición se comprueba al dispararse y otra vez al resolverse (603.4)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"atacar en manada", "pack tactics"},
	},

	// --- Tanda 6 (v1.27.0) ---
	{
		ID: "teson", Tipo: PalabraHabilidad, Nombre: "Tesón", Ingles: "Adamant", Reglas: "207.2c",
		Impreso: "Tesón — Si se usaron al menos tres manás blancos para lanzar este hechizo, la Paladín del Valle de Arden entra al campo de batalla con un contador +1/+1 sobre ella.", Carta: "Paladín del Valle de Arden (ELD)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que dan algo extra si para lanzar el hechizo gastaste al menos tres manás de un mismo color."),
			detalles("Mira el maná que de verdad gastaste: gastar maná «como si fuera de cualquier color» no cambia su color real (ruling oficial). Una copia del hechizo no se lanzó, así que no cuenta (ruling oficial). Ver escenario E161."),
			ojo(ojoPalabra),
		},
		Alias: []string{"teson", "adamant"},
	},
	{
		ID: "constelacion", Tipo: PalabraHabilidad, Nombre: "Constelación", Ingles: "Constellation", Reglas: "207.2c",
		Impreso: "Constelación — Siempre que un encantamiento entre al campo de batalla bajo tu control, crea una ficha de criatura Pegaso blanca 2/2 con la habilidad de volar.", Carta: "Arconte de la gracia solar (THB)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que entra un encantamiento bajo tu control."),
			detalles("Valen las criaturas encantamiento y los encantamientos que entran por cualquier motivo (ruling oficial). Un Aura cuyo objetivo ya no es legal no llega a entrar, así que no la dispara (ruling oficial). Ver escenario E162."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"constelacion", "constellation"},
		Relacionadas: []string{"encantar"},
	},
	{
		ID: "adenda", Tipo: PalabraHabilidad, Nombre: "Adenda", Ingles: "Addendum", Reglas: "207.2c",
		Impreso: "Adenda — Si lanzas este hechizo durante tu fase principal, esa criatura gana la habilidad de volar hasta el final del turno.", Carta: "Fervor del encarcelador (RNA)",
		Secciones: []Seccion{
			queHace("En instantáneos, encabeza un efecto extra si lanzaste el hechizo durante tu fase principal."),
			detalles("El extra se aplica al resolverse: si lo contrarrestan, no hay extra (ruling oficial). Una copia no se lanzó, así que no lo tiene (ruling oficial). Ver escenario E163."),
			ojo(ojoPalabra),
		},
		Alias: []string{"adenda", "addendum"},
	},
	// --- Tanda 7 (v1.28.0) ---
	{
		ID: "revuelta", Tipo: PalabraHabilidad, Nombre: "Revuelta", Ingles: "Revolt", Reglas: "207.2c",
		Impreso: "Revuelta — Cuando los Aeronautas paracaidistas entren al campo de batalla, si un permanente que controlabas dejó el campo de batalla este turno, ganas 5 vidas.", Carta: "Aeronautas paracaidistas (AER)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que piden que un permanente tuyo haya dejado el campo de batalla este turno."),
			detalles("Da igual por qué o adónde se fue: vale una ficha, o un Tesoro o una Pista que sacrificaste (ruling oficial). Pagar energía no cuenta (ruling oficial). Ver escenario E178."),
			ojo(ojoPalabra),
		},
		Alias: []string{"revuelta", "revolt"},
	},
	{
		ID: "enfurecer", Tipo: PalabraHabilidad, Nombre: "Enfurecer", Ingles: "Enrage", Reglas: "207.2c",
		Impreso: "Enfurecer — Siempre que el Ceratops imperial reciba daño, ganas 2 vidas.", Carta: "Ceratops imperial (RIX)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que la criatura recibe daño."),
			detalles("Si varias fuentes le hacen daño a la vez, por ejemplo dos bloqueadoras, se dispara una sola vez. Con daño letal se dispara igualmente, aunque la criatura ya no esté (ruling oficial). Ver escenario E179."),
			ojo(ojoPalabra),
		},
		Alias: []string{"enfurecer", "enrage"},
	},
	{
		ID: "despojos", Tipo: PalabraHabilidad, Nombre: "Despojos", Ingles: "Undergrowth", Reglas: "207.2c",
		Impreso: "Despojos — Cuando el Gigante lotleth entre al campo de batalla, hace 1 punto de daño al oponente objetivo por cada carta de criatura en tu cementerio.", Carta: "Gigante lotleth (GRN)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que dependen de cuántas cartas de criatura hay en tu cementerio."),
			detalles("Las fichas no son cartas, así que nunca cuentan; las criaturas artefacto sí (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"despojos", "undergrowth"},
	},
	{
		ID: "eminencia", Tipo: PalabraHabilidad, Nombre: "Eminencia", Ingles: "Eminence", Reglas: "207.2c",
		Impreso: "Eminencia - Mientras La ur-esfinge esté en la zona de mando o en el campo de batalla, te cuesta {1} menos lanzar otros hechizos de Esfinge.", Carta: "La ur-esfinge (FRC)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades de comandantes que funcionan también **desde la zona de mando**, aunque todavía no lo hayas lanzado."),
			detalles("Funcionan en las zonas que dice su texto (113.6b). Ver escenario E203."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"eminencia", "eminence"},
		Relacionadas: []string{"comandante"},
	},
	{
		ID: "teniente", Tipo: PalabraHabilidad, Nombre: "Teniente", Ingles: "Lieutenant", Reglas: "207.2c",
		Impreso: "Teniente - Al comienzo del combate en tu turno, si controlas a tu comandante, pon un contador +1/+1 sobre cada criatura que controlas.", Carta: "Guardián leal (MSC)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que piden que controles a tu comandante."),
			detalles("Si es una habilidad disparada con «si», tienes que controlarlo cuando se dispara y otra vez al resolverse (603.4); si es estática, solo funciona mientras lo controles (ruling oficial). Con dos comandantes, basta con uno (ruling oficial). Ver escenario E204."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"teniente", "lieutenant"},
		Relacionadas: []string{"comandante"},
	},
	{
		ID: "unir-fuerzas", Tipo: PalabraHabilidad, Nombre: "Unir fuerzas", Ingles: "Join forces", Reglas: "207.2c",
		Impreso: "Unir fuerzas — Comenzando contigo, cada jugador puede pagar cualquier cantidad de maná. Cada jugador roba X cartas, donde X es la cantidad total de maná pagado de esta manera.", Carta: "Mentes que brillan (CMM)",
		Secciones: []Seccion{
			queHace("Encabeza efectos en los que cada jugador, empezando por ti, puede aportar maná, y el resultado depende del total."),
			detalles("Lo que el efecto da a cada jugador es obligatorio: no puedes, por ejemplo, robar menos cartas (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"unir fuerzas", "join forces"},
	},
	{
		ID: "oferta-tentadora", Tipo: PalabraHabilidad, Nombre: "Oferta tentadora", Ingles: "Tempting offer", Reglas: "207.2c",
		Impreso: "Oferta tentadora — Crea X fichas de criatura Elemental rojas 1/1 con la habilidad de prisa. Cada oponente puede crear X fichas de criatura Elemental rojas 1/1 con la habilidad de prisa. …", Carta: "Tentación de la venganza (TDC)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que también ofreces a cada oponente; por cada uno que acepte, tú repites el efecto."),
			detalles("Los oponentes deciden por orden de turno, sabiendo lo que eligieron los anteriores (ruling oficial). Ver escenario E202."),
			ojo(ojoPalabra),
		},
		Alias: []string{"oferta tentadora", "tempting offer"},
	},
	{
		ID: "voluntad-del-consejo", Tipo: PalabraHabilidad, Nombre: "Voluntad del consejo", Ingles: "Will of the council", Reglas: "207.2c",
		Impreso: "Voluntad del consejo — Comenzando contigo, cada jugador vota tiempo o conocimiento. …", Carta: "Súplica de poder (LTC)",
		Secciones: []Seccion{
			queHace("Encabeza votaciones en las que se aplica la opción con más votos."),
			detalles("Se vota según las reglas de votar (701.38a). Lo que pasa si hay empate lo dice cada carta."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"voluntad del consejo", "will of the council"},
		Relacionadas: []string{"votar", "dilema-del-consejo"},
	},
	{
		ID: "dilema-del-consejo", Tipo: PalabraHabilidad, Nombre: "Dilema del consejo", Ingles: "Council's dilemma", Reglas: "207.2c",
		Impreso: "Dilema del consejo - Comenzando contigo, cada jugador vota pasado o presente. …", Carta: "Tormenta nefasta (SOC)",
		Secciones: []Seccion{
			queHace("Encabeza votaciones en las que **cada voto** produce su efecto, no solo la opción ganadora."),
			detalles("Se vota según las reglas de votar (701.38a)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"dilema del consejo", "council's dilemma"},
		Relacionadas: []string{"votar", "voluntad-del-consejo"},
	},
	{
		ID: "parlamentar", Tipo: PalabraHabilidad, Nombre: "Parlamentar", Ingles: "Parley", Reglas: "207.2c",
		Impreso: "Parlamentar - Al comienzo del combate en tu turno, cada jugador muestra la primera carta de su biblioteca y luego roba una carta. …", Carta: "Embajadora K'Ehleyr (TRC)",
		Secciones: []Seccion{
			queHace("Encabeza efectos en los que cada jugador muestra la primera carta de su biblioteca, y el resultado depende de cuántas no son tierras."),
			detalles("Salvo casos muy raros, la carta que cada uno muestra es la que luego roba (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"parlamentar", "parley"},
	},
	// --- Tanda 8 (v1.29.0) ---
	{
		ID: "dominio-de-hechizos", Tipo: PalabraHabilidad, Nombre: "Dominio de hechizos", Ingles: "Spell mastery", Reglas: "207.2c",
		Impreso: "Dominio de hechizos — Si hay dos o más cartas de instantáneo y/o de conjuro en tu cementerio, en vez de dos, busca en tu biblioteca hasta tres cartas de bosque básicas.", Carta: "Peregrinación de Nissa (ORI)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que mejoran si hay dos o más cartas de instantáneo o de conjuro en tu cementerio."),
			detalles("Casi siempre se comprueba al resolverse, con el hechizo ya en la pila. Si lo que mejora es poder lanzarlo con destello (como la Venganza expedita) o que no se pueda contrarrestar, cuenta al lanzarlo o al intentar contrarrestarlo. En ningún caso cuenta el propio hechizo (ruling oficial). Ver escenario E230."),
			ojo(ojoPalabra),
		},
		Alias: []string{"dominio de hechizos", "spell mastery"},
	},
	{
		ID: "alianza", Tipo: PalabraHabilidad, Nombre: "Alianza", Ingles: "Rally", Reglas: "207.2c",
		Impreso: "Alianza — Siempre que el Maestro de filo decidido u otro Aliado entre al campo de batalla bajo tu control, las criaturas que controlas ganan la habilidad de dañar dos veces hasta el final del turno.", Carta: "Maestro de filo decidido (BFZ)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cada vez que entra un Aliado bajo tu control, incluido el propio permanente."),
			detalles("Si entran varios Aliados a la vez, se dispara una vez por cada uno (ruling oficial). No confundir con Asociación (Alliance), que es otra palabra de habilidad. Ver escenario E231."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"alianza", "rally", "aliado"},
		Relacionadas: []string{"asociacion", "secuaz"},
	},
	{
		ID: "formidable", Tipo: PalabraHabilidad, Nombre: "Formidable", Ingles: "Formidable", Reglas: "207.2c",
		Impreso: "Formidable — Al comienzo del combate en tu turno, si las criaturas que controlas tienen una fuerza total de 8 o más, la criatura objetivo que controlas gana la habilidad de prisa hasta el final del turno.", Carta: "Surrak, la Voz de la caza (DTK)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que piden que tus criaturas sumen una fuerza total de 8 o más."),
			detalles("Una fuerza negativa resta (ruling oficial). En las habilidades disparadas con un «si» justo después de la condición de disparo, se comprueba al dispararse y al resolverse (603.4); en las activadas, solo al activarlas (ruling oficial). Ver escenario E232."),
			ojo(ojoPalabra),
		},
		Alias: []string{"formidable"},
	},
	{
		ID: "secuaz", Tipo: PalabraHabilidad, Nombre: "Secuaz", Ingles: "Cohort", Reglas: "207.2c",
		Impreso: "Secuaz — {T}, girar un Aliado enderezado que controlas: El Comando de Zada hace 1 punto de daño al oponente objetivo.", Carta: "Comando de Zada (OGW)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se activan girando la criatura y además otro Aliado enderezado que controles."),
			detalles("La criatura con secuaz tiene que estar bajo tu control desde el comienzo de tu último turno, porque su coste tiene {T}, salvo que tenga prisa (302.6, 702.10c); el otro Aliado puede haber llegado este turno (ruling oficial). Ver escenario E233."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"secuaz", "cohort"},
		Relacionadas: []string{"alianza", "mareo-de-invocacion"},
	},
	// --- Tanda 9 (v1.30.0) ---
	{
		ID: "heroismo", Tipo: PalabraHabilidad, Nombre: "Heroísmo", Ingles: "Heroic", Reglas: "207.2c",
		Impreso: "Heroísmo — Siempre que lances un hechizo que haga objetivo al Hoplita batallasagaz, pon un contador +1/+1 sobre el Hoplita batallasagaz, luego adivina 1. …", Carta: "Hoplita batallasagaz (THS)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando lanzas un hechizo que hace objetivo a la criatura."),
			detalles("Se dispara una sola vez por hechizo, aunque la haga objetivo varias veces, y se resuelve antes que el hechizo (ruling oficial). No se dispara con copias ni si cambias los objetivos de un hechizo para incluirla (ruling oficial). Ver escenario E243."),
			ojo(ojoPalabra),
		},
		Alias: []string{"heroismo", "heroic"},
	},
	{
		ID: "inspiracion", Tipo: PalabraHabilidad, Nombre: "Inspiración", Ingles: "Inspired", Reglas: "207.2c",
		Impreso: "Inspiración — Siempre que la Sirena de la canción taciturna se enderece, cada oponente descarta una carta, luego pone la primera carta de su biblioteca en su cementerio.", Carta: "Sirena de la canción taciturna (BNG)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando la criatura se endereza."),
			detalles("Da igual cómo se endereza; si es en tu paso de enderezar, la habilidad va a la pila al comienzo del mantenimiento, porque en el paso de enderezar nadie recibe prioridad (117.3a, ruling oficial). No se dispara al entrar (ruling oficial). Ver escenario E244."),
			ojo(ojoPalabra),
		},
		Alias: []string{"inspiracion", "inspired"},
	},
	{
		ID: "esfuerzo", Tipo: PalabraHabilidad, Nombre: "Esfuerzo", Ingles: "Strive", Reglas: "207.2c",
		Impreso: "Esfuerzo — Lanzar la Resistencia desesperada cuesta {R}{W} más por cada objetivo después del primero.", Carta: "Resistencia desesperada (JOU)",
		Secciones: []Seccion{
			queHace("Encabeza hechizos que pueden tener cualquier cantidad de objetivos y cuestan más por cada objetivo después del primero."),
			detalles("Los objetivos se eligen al lanzarlo, sin repetir; el coste de maná y el valor de maná no cambian (ruling oficial). Si lo lanzas sin pagar su coste de maná, el extra por objetivos sí lo pagas (ruling oficial). Ver escenario E245."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"esfuerzo", "strive"},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "batallon", Tipo: PalabraHabilidad, Nombre: "Batallón", Ingles: "Battalion", Reglas: "207.2c",
		Impreso: "Batallón — Siempre que los Alabarderos Wojek y al menos otras dos criaturas ataquen, los Alabarderos Wojek ganan la habilidad de dañar primero hasta el final del turno.", Carta: "Alabarderos Wojek (GTC)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando la criatura ataca junto con al menos otras dos."),
			detalles("Una vez disparada, da igual cuántas sigan atacando al resolverse (ruling oficial). Ver escenario E246."),
			ojo(ojoPalabra),
		},
		Alias: []string{"batallon", "battalion"},
	},
	{
		ID: "empujon", Tipo: PalabraHabilidad, Nombre: "Empujón", Ingles: "Bloodrush", Reglas: "207.2c",
		Impreso: "Empujón — {1}{R}{G}, descartar el Puerco Zhur-Taa: La criatura atacante objetivo obtiene +5/+4 hasta el final del turno.", Carta: "Puerco Zhur-Taa (GTC)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se activan desde la mano, descartando la propia carta, para mejorar a una criatura atacante."),
			detalles("Es una habilidad activada, no un hechizo: se puede usar siempre que tengas prioridad (117.1b). Descartar la carta es parte del coste, así que si el objetivo desaparece, la carta ya está descartada (602.2b). Ver escenario E247."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"empujon", "bloodrush"},
		Relacionadas: []string{"canalizar"},
	},
	// --- Tanda 10 (v1.31.0) ---
	{
		ID: "metalurgia", Tipo: PalabraHabilidad, Nombre: "Metalurgia", Ingles: "Metalcraft", Reglas: "207.2c",
		Impreso: "Metalurgia - Si controlas tres o más artefactos, exilia esa criatura.", Carta: "Despachar (TRC)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que funcionan si controlas tres o más artefactos."),
			detalles("Cuenta cualquier artefacto que controles, también el propio permanente si es un artefacto. En los hechizos se comprueba al resolverse (ruling oficial). Ver escenario E257."),
			ojo(ojoPalabra),
		},
		Alias: []string{"metalurgia", "metalcraft"},
	},
	{
		ID: "estampa", Tipo: PalabraHabilidad, Nombre: "Estampa", Ingles: "Imprint", Reglas: "207.2c",
		Impreso: "Estampa — Cuando este artefacto entre, puedes exiliar una carta que no sea tierra ni artefacto de tu mano.", Carta: "Mox de cromo (SPG)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que exilian una carta y que luego usan esa carta exiliada, por ejemplo sus colores o su coste."),
			detalles("Si no hay carta exiliada, lo que dependa de ella no funciona; con el Mox de cromo, no agrega maná (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"estampa", "imprint"},
		Relacionadas: []string{"exiliar"},
	},
	{
		ID: "hora-fatidica", Tipo: PalabraHabilidad, Nombre: "Hora fatídica", Ingles: "Fateful hour", Reglas: "207.2c",
		Impreso: "Hora fatídica — Mientras tengas 5 vidas o menos, las otras criaturas que controlas obtienen +2/+2.", Carta: "Condenador de Thraben (C20)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que funcionan mientras tienes 5 vidas o menos."),
			detalles("Si es un efecto continuo, se pierde en cuanto subes a 6 o más vidas, y una criatura con daño puede morir al perder el bonus (ruling oficial). Ver escenario E258."),
			ojo(ojoPalabra),
		},
		Alias: []string{"hora fatidica", "fateful hour"},
	},

	// --- Tanda 11 (v1.32.0) ---
	{
		ID: "hermandad", Tipo: PalabraHabilidad, Nombre: "Hermandad", Ingles: "Kinship", Reglas: "207.2c",
		Impreso: "Hermandad Al comienzo de tu mantenimiento, puedes mirar la primera carta de tu biblioteca. Si comparte un tipo de criatura con la Patrulla de aventadores, puedes mostrarla. Si lo haces, pon un contador +1/+1 sobre la Patrulla de aventadores.", Carta: "Patrulla de aventadores (MOR)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que, al comienzo de tu mantenimiento, te dejan mirar la primera carta de tu biblioteca y, si comparte un tipo de criatura con la criatura, mostrarla para conseguir algo."),
			detalles("Mostrarla es opcional, y después la carta se queda arriba de la biblioteca, salvo que la propia habilidad la mueva, por ejemplo si te deja jugarla (ruling oficial). Con varias criaturas con hermandad, cada habilidad se resuelve por separado y todas miran la misma carta, salvo que algo la mueva o baraje tu biblioteca entre una y otra (ruling oficial). Una carta con cambiaformas comparte tipo con cualquier criatura, también en la biblioteca (702.73a). Ver escenario E272."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"hermandad", "kinship"},
		Relacionadas: []string{"cambiaformas"},
	},
	{
		ID: "croma", Tipo: PalabraHabilidad, Nombre: "Croma", Ingles: "Chroma", Reglas: "207.2c",
		Impreso: "Croma Muestra cualquier cantidad de cartas de tu mano. Ganas 2 vidas por cada símbolo de maná verde en los costes de maná de esas cartas.", Carta: "Festín fosforescente (EVE)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que cuentan los símbolos de maná de un color en los costes de maná de algo, por ejemplo de tus permanentes o de las cartas que muestres."),
			detalles("Solo cuentan los costes de maná, no los símbolos del texto de las cartas (ruling oficial). Un símbolo híbrido cuenta para sus colores: un coste {3}{U/R}{U/R} tiene dos símbolos rojos (ruling oficial). Ver escenario E271."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"croma", "chroma"},
		Relacionadas: []string{"mana-hibrido", "devocion"},
	},

	// --- Tanda 12 (v1.33.0) ---
	{
		ID: "temerario", Tipo: PalabraHabilidad, Nombre: "Temerario", Ingles: "Hellbent", Reglas: "207.2c",
		Impreso: "Temerario — Si no tienes cartas en la mano, en vez de eso, busca en tu biblioteca una carta, ponla en tu mano y luego baraja.", Carta: "Tutor infernal (RVR)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que funcionan si no tienes cartas en la mano."),
			detalles("Un hechizo que lanzas ya no está en tu mano, sino en la pila (601.2a), así que no cuenta como carta en la mano. Ver escenario E293."),
			ojo(ojoPalabra),
		},
		Alias: []string{"temerario", "hellbent", "sin cartas en la mano"},
	},
	{
		ID: "irradiar", Tipo: PalabraHabilidad, Nombre: "Irradiar", Ingles: "Radiance", Reglas: "207.2c",
		Impreso: "Irradiar — El Haz purificador hace 2 puntos de daño a la criatura objetivo y a cada una de las otras criaturas que compartan un color con ella.", Carta: "Haz purificador (CMD)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que afectan a un objetivo y a todo lo que comparta algún color con él."),
			detalles("Afecta también a tus criaturas (ruling oficial). Una criatura incolora no comparte color con nada, ni siquiera con otras incoloras (ruling oficial). Lo que comparte color se mira al resolverse, y si el objetivo deja de ser legal no afecta a nadie (ruling oficial). Ver escenario E294."),
			ojo(ojoPalabra),
		},
		Alias: []string{"irradiar", "radiance"},
	},

	// --- Tanda 13 (v1.41.0) ---
	{
		ID: "grandeza", Tipo: PalabraHabilidad, Nombre: "Grandeza", Ingles: "Grandeur", Reglas: "207.2c",
		Impreso: "Grandeza — Descartar otra carta llamada Skoa, hechicera ígnea, sacrificar dos Montañas: Skoa hace 4 puntos de daño a cualquier objetivo.", Carta: "Skoa, hechicera ígnea (MH3)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades activadas cuyo coste incluye descartar otra carta con el mismo nombre."),
			detalles("Descartar esa carta es parte del coste, así que se hace al activar la habilidad (602.1a)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"grandeza", "grandeur"},
		Relacionadas: []string{"descartar"},
	},
	{
		ID: "recolectar", Tipo: PalabraHabilidad, Nombre: "Recolectar", Ingles: "Sweep", Reglas: "207.2c",
		Impreso: "Recolectar Regresa cualquier número de montañas que controles a la mano de su propietario. …", Carta: "Cuesta abajo por Sokenzan (SOK)",
		Secciones: []Seccion{
			queHace("Encabeza hechizos que te dejan devolver a la mano de su propietario las tierras que quieras de cierto tipo básico de entre las que controlas, y que hacen más cuantas más devuelvas."),
			detalles("Las tierras se devuelven al resolverse el hechizo, como parte de su efecto (608.2c)."),
			ojo(ojoPalabra),
		},
		Alias: []string{"recolectar", "sweep"},
	},
	{
		ID: "concilio-secreto", Tipo: PalabraHabilidad, Nombre: "Concilio secreto", Ingles: "Secret council", Reglas: "207.2c",
		Impreso: "Concilio secreto — Siempre que Círdan, el carpintero de barcos entre al campo de batalla o ataque, cada jugador vota en secreto por un jugador y luego se dan a conocer los votos. …", Carta: "Círdan, el carpintero de barcos (LTC)",
		Secciones: []Seccion{
			queHace("Encabeza votaciones en secreto: cada jugador apunta su voto sin enseñarlo y luego todos los muestran a la vez."),
			detalles("Antes de mostrar los votos se puede anunciar lo que se va a votar, e incluso mentir (ruling oficial). Ver escenario E320."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"concilio secreto", "secret council"},
		Relacionadas: []string{"votar"},
	},
	{
		ID: "voluntad-de-los-planeswalkers", Tipo: PalabraHabilidad, Nombre: "Voluntad de los Planeswalkers", Ingles: "Will of the Planeswalkers", Reglas: "207.2c",
		Impreso: "Voluntad de los Planeswalkers — Comenzando contigo, cada jugador vota caminar por los planos o caos. …", Carta: "Camino de la animista (MOC)",
		Secciones: []Seccion{
			queHace("Encabeza votaciones entre «caminar por los planos» y «caos». Si gana caminar por los planos, caminas por los planos; si gana el caos o hay empate, surge el caos."),
			detalles("Votan todos por turno, empezando por ti (701.38a). Fuera de una partida de Planechase no pasa nada: nadie puede caminar por los planos (701.31a) y lo que se dispara con el caos está en las cartas de plano (311.7). Las cartas la escriben como palabra de habilidad, aunque la lista de la 207.2c no la incluye (sí «will of the council»)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"voluntad de los planeswalkers", "will of the planeswalkers"},
		Relacionadas: []string{"votar", "planechase"},
	},
	{
		ID: "al-frente-de-batalla", Tipo: PalabraHabilidad, Nombre: "Al frente de batalla", Ingles: "Battlefront", Reglas: "207.2c",
		Impreso: "Al frente de batalla - Te cuesta {1} menos lanzar este hechizo por cada oponente al que atacaste este turno.", Carta: "Conquistar el día (TRC)",
		Secciones: []Seccion{
			queHace("Encabeza efectos que cuentan a cuántos oponentes atacaste este turno."),
			detalles("Cuentan también los que dejaron la partida después del ataque, pero no cuenta un oponente si solo atacaste a sus planeswalkers o a las batallas que protegía (ruling oficial). Ver escenario E318."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"al frente de batalla", "battlefront"},
		Relacionadas: []string{"partida-multijugador"},
	},
	{
		ID: "descubrimientos", Tipo: PalabraHabilidad, Nombre: "Descubrimientos", Ingles: "Seek out", Reglas: "207.2c",
		Impreso: "Descubrimientos - Siempre que robes tu segunda carta cada turno, crea una ficha de criatura Oficial roja 1/1.", Carta: "Worf, hijo de Mogh (TRC)",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se disparan cuando robas tu segunda carta en un turno."),
			detalles("No hace falta controlar el permanente cuando robas la primera: basta con controlarlo al robar la segunda (ruling oficial). Ver escenario E319."),
			ojo(ojoPalabra),
		},
		Alias: []string{"descubrimientos", "seek out"},
	},

	// --- Tanda 15 (v1.44.0) ---
	{
		ID: "paradoja", Tipo: PalabraHabilidad, Nombre: "Paradoja", Ingles: "Paradox", Reglas: "207.2c",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Memory Worm (WHO), donde se lee «Paradox».",
		Secciones: []Seccion{
			queHace("Encabeza habilidades que se fijan en los hechizos que lanzas desde cualquier sitio que no sea tu mano. Casi siempre se disparan al lanzar uno, y algunos instantáneos y conjuros cuentan cuántos has lanzado así este turno."),
			detalles("Cuentan los hechizos lanzados desde el exilio, el cementerio, la zona de mando o desde fuera de la partida (ruling oficial). Copiar un hechizo no es lanzarlo (707.10) y no cuenta, salvo que la carta diga que lanzas la copia (ruling oficial). La de una criatura solo funciona en el campo de batalla: lanzar esa misma criatura desde fuera de tu mano no la dispara (ruling oficial). Un instantáneo o conjuro que los cuenta se cuenta a sí mismo si lo lanzaste desde fuera de tu mano (ruling oficial)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"paradoja", "paradox"},
		Relacionadas: []string{"lanzar"},
	},
	{
		ID: "rompereglas", Tipo: PalabraHabilidad, Nombre: "Rompereglas", Ingles: "Rulebreaker", Reglas: "207.2c, 903.5e",
		Habitual: true, Nota: "Solo hay cartas en inglés, como Valko Indorian (MBC), donde se lee «Rulebreaker».",
		Secciones: []Seccion{
			queHace("Encabeza habilidades de comandantes que cambian cómo se construye el mazo, por ejemplo dejando meter cartas de cierto tipo de cualquier identidad de color y cualquier tierra básica (903.5e)."),
			detalles("Solo funcionan si la carta es el comandante del mazo, y se aplican antes de empezar la partida (903.5e, 113.6n). Lo que la habilidad no permite expresamente sigue teniendo que encajar en la identidad de color del comandante (903.5c, 903.5e). No hace legal una carta prohibida (113.6n)."),
			ojo(ojoPalabra),
		},
		Alias:        []string{"rompereglas", "rulebreaker"},
		Relacionadas: []string{"identidad-de-color", "mazo-de-commander"},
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
			queEs("Daño que, sumado al que ya tiene marcado ese turno, iguala o supera la resistencia de la criatura (Glosario, 120.6)."),
			detalles("Con toque mortal, en combate, cualquier daño distinto de cero cuenta como letal a efectos de calcular el daño excedente, como con arrolla (702.2c)."),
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
		Impreso: `Siempre que otra criatura muera, crea una ficha de Tesoro. Esta habilidad solo se dispara una vez por turno. (Es un artefacto con "{T}, sacrificar esta ficha: Agrega un maná de cualquier color".)`, Carta: "Gran Nagus Zek (TRK)",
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
			comoFunciona("Salvo que tenga leer adelante, entra con un contador de sabiduría, así que se dispara el capítulo I (715.3a). Al empezar tu primera fase principal le pones otro contador, sin usar la pila (715.3c). Cuando tiene al menos tantos contadores como su último capítulo, y ninguno de sus capítulos sigue esperando en la pila, la sacrificas (715.4)."),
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
			ojo("Con tres contadores, si nada más intenta enderezarlo, se queda girado tres pasos de enderezar seguidos; cualquier otro efecto que lo enderece también gasta un contador (122.1d). Ver escenario E52."),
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

	// --- Tanda 4 (v1.25.0) ---
	{
		ID: "batalla", Tipo: Concepto, Nombre: "Batalla", Ingles: "Battle", Reglas: "310.9, 310.12",
		Impreso: "Batalla — Asedio", Carta: "Invasión de Alara (MOM)",
		Secciones: []Seccion{
			queEs("Un tipo de carta permanente. Se lanza en tu fase principal con la pila vacía y entra con tantos contadores de defensa como su número de defensa (310.1, 310.4b)."),
			comoFunciona("En las de Asedio, al entrar su controlador elige a un oponente como protector (310.12a). Puede atacarla cualquier jugador salvo su protector, también su propio controlador (310.9b); el protector la defiende y es el único que puede bloquear a quien la ataca (310.9c). Cada punto de daño le quita un contador de defensa (310.6), y al quitarle el último se exilia y su controlador puede lanzarla transformada sin pagar su coste de maná (310.12b)."),
			detalles("Si el protector se hace con el control del Asedio, se elige otro protector (ruling oficial)."),
			ojo("Ver escenario E86."),
		},
		Alias:        []string{"batalla", "asedio", "battle", "siege", "protector", "contadores de defensa"},
		Relacionadas: []string{"transformar"},
	},
	{
		ID: "sala", Tipo: Concepto, Nombre: "Sala", Ingles: "Room", Reglas: "709.5",
		Impreso: "Encantamiento — Sala … (Puedes lanzar cualquier mitad. Esa puerta se abre en el campo de batalla. Puedes pagar el coste de maná de una puerta cerrada como un conjuro para abrirla.)", Carta: "Piscina sin fondo (DSK)",
		Secciones: []Seccion{
			queEs("Un encantamiento con dos mitades, las puertas. Lanzas una y esa puerta entra abierta (709.5d). Mientras una puerta está cerrada, la Sala no tiene el nombre, el coste ni el texto de esa puerta (709.5)."),
			comoFunciona("Para abrir una puerta cerrada pagas su coste de maná en tu fase principal con la pila vacía. Es una acción especial y no usa la pila (709.5e, 116.2m)."),
			detalles("«Abrir del todo» una Sala es tener sus dos puertas abiertas (709.5i)."),
			ojo("Ver escenario E87."),
		},
		Alias:        []string{"sala", "puerta", "abrir", "abrir del todo", "room", "door", "unlock"},
		Relacionadas: []string{"inquietante"},
	},
	{
		ID: "caso", Tipo: Concepto, Nombre: "Caso", Ingles: "Case", Reglas: "720.3, 702.169",
		Impreso: "Resolver — No tienes cartas en la mano. (Si el Caso no está resuelto, resuélvelo al comienzo de tu paso final.)", Carta: "Caso del pulso carmesí (MKM)",
		Secciones: []Seccion{
			queEs("Un encantamiento con un efecto, una condición «Resolver» y una habilidad «Resuelto» (720.3)."),
			comoFunciona("Al comienzo de tu paso final, si se cumple la condición, el Caso queda resuelto (720.3a), y desde entonces funciona su habilidad «Resuelto» (720.3c, 702.169)."),
			detalles("Una vez resuelto, lo sigue estando hasta que deja el campo de batalla (720.3b)."),
			ojo("La condición se comprueba al comienzo de tu paso final (720.3a). Ver escenario E88."),
		},
		Alias:        []string{"caso", "resolver", "resuelto", "case", "solved"},
		Relacionadas: []string{"final-del-turno"},
	},
	{
		ID: "clase", Tipo: Concepto, Nombre: "Clase", Ingles: "Class", Reglas: "717.2",
		Impreso: "Encantamiento — Clase … (Gana un nivel como un conjuro para agregar su habilidad.)", Carta: "Talento: arte (BLB)",
		Secciones: []Seccion{
			queEs("Un encantamiento con tres secciones. La primera funciona desde el principio (717.3); las otras se consiguen subiendo de nivel (717.2a)."),
			comoFunciona("Pagas el coste de la barra de nivel para subir al siguiente, solo como un conjuro y solo desde el nivel anterior (717.2a)."),
			detalles("Subir de nivel usa la pila y se puede responder, y al subir no se pierden las habilidades anteriores (ruling oficial)."),
			ojo("Para llegar al nivel 3 hay que pasar antes por el 2 (717.2a). Ver escenario E89."),
		},
		Alias: []string{"clase", "nivel", "class", "level", "talento"},
	},
	{
		ID: "papel", Tipo: Concepto, Nombre: "Papel", Ingles: "Role", Reglas: "303.7a, 111.10j",
		Impreso: "… crea una ficha de Papel de Monstruo anexada a ella. (Si controlas otro Papel sobre ella, pon ese en el cementerio. La criatura encantada obtiene +1/+1 y tiene la habilidad de arrollar.)", Carta: "Bestializar (WOE)",
		Secciones: []Seccion{
			queEs("Una ficha de Aura con el subtipo Papel que se crea anexada a una criatura. Hay varias predefinidas, como Papel de Maldito, de Monstruo o de Majestad (111.10j–r, 303.7)."),
			comoFunciona("Si una criatura tiene más de un Papel del mismo jugador, solo se queda el más reciente; los demás van al cementerio (303.7a)."),
			detalles("Los Papeles de jugadores distintos sí pueden estar juntos (303.7a). Como es una ficha, al ir al cementerio deja de existir (111.7)."),
			ojo("Ver escenario E90."),
		},
		Alias:        []string{"papel", "papeles", "role", "role token", "papel de monstruo"},
		Relacionadas: []string{"encantar", "ficha"},
	},
	{
		ID: "contadores-de-veneno", Tipo: Concepto, Nombre: "Contadores de veneno", Ingles: "Poison counters", Reglas: "122.1f, 704.5c",
		Impreso: "Corrupto — En vez de eso, exilia esa criatura si su controlador tiene tres o más contadores de veneno.", Carta: "Ungir con aflicción (ONE)",
		Secciones: []Seccion{
			queEs("Contadores que tiene un jugador. Con diez o más, pierde la partida (122.1f, 704.5c)."),
			comoFunciona("Los dan sobre todo las criaturas con tóxico al hacer daño de combate a un jugador (702.164c)."),
			detalles("Se pierde aunque te queden vidas, como acción basada en estado (704.5c). El contador de vidas de esta web tiene un marcador de veneno."),
			ojo("Ver escenario E96."),
		},
		Alias:        []string{"veneno", "contadores de veneno", "poison", "poison counters", "envenenado"},
		Relacionadas: []string{"toxico", "corrupto", "acciones-basadas-en-estado"},
	},
	{
		ID: "energia", Tipo: Concepto, Nombre: "Energía", Ingles: "Energy", Reglas: "107.14",
		Impreso: "Cuando el Ráptor energizado entre al campo de batalla, obtienes {E}{E} (dos contadores de energía). …", Carta: "Ráptor energizado (MH3)",
		Secciones: []Seccion{
			queEs("{E} es un contador de energía que tiene el jugador. Pagar {E} es quitarte uno (107.14)."),
			detalles("No es maná: no se pierde al acabar los pasos, las fases ni los turnos. No va unida a ningún permanente, y no puedes pagar más de la que tienes (ruling oficial)."),
			ojo("Ver escenario E93."),
		},
		Alias: []string{"energía", "contadores de energía", "energy"},
	},
	{
		ID: "mapa", Tipo: Concepto, Nombre: "Mapa", Ingles: "Map", Reglas: "111.10s",
		Impreso: `Cuando el Camarada de cartografía entre al campo de batalla, crea una ficha de Mapa. (Es un artefacto con "{1}, {T}, sacrificar este artefacto: La criatura objetivo que controlas explora. Activa esto solo como un conjuro".)`, Carta: "Camarada de cartografía (LCI)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto incolora. Pagas {1}, la giras y la sacrificas para que una criatura tuya objetivo explore, solo como un conjuro (111.10s)."),
			detalles("Es un artefacto, no una criatura: puedes usarla el turno en que la creas (302.6)."),
		},
		Alias:        []string{"mapa", "map"},
		Relacionadas: []string{"explorar", "tesoro", "ficha"},
	},
	{
		ID: "cometer-un-crimen", Tipo: Concepto, Nombre: "Cometer un crimen", Ingles: "Commit a crime", Reglas: "700.13",
		Impreso: "(Hacer objetivo a oponentes, a cualquier objeto que controlan y/o a cartas en sus cementerios es un crimen.)", Carta: "Premio del bandido (OTJ)",
		Secciones: []Seccion{
			queEs("Cometes un crimen cuando lanzas un hechizo, activas una habilidad o pones una habilidad disparada en la pila, si hace objetivo a un oponente, a algo que controla o a una carta de su cementerio (700.13)."),
			detalles("Se comete al terminar de lanzarlo, aunque luego no se resuelva. Un mismo hechizo con varios objetivos es un solo crimen, y cambiar después los objetivos no cambia nada (ruling oficial)."),
			ojo("Lo que afecta a todo sin hacer objetivo, como destruir todas las criaturas, no es un crimen (700.13). Ver escenario E91."),
		},
		Alias:        []string{"crimen", "cometer un crimen", "cometas un crimen", "crime", "commit a crime"},
		Relacionadas: []string{"objetivo", "forajido"},
	},
	{
		ID: "forajido", Tipo: Concepto, Nombre: "Forajido", Ingles: "Outlaw", Reglas: "700.12",
		Impreso: "(Los Asesinos, Mercenarios, Piratas, Bribones y Brujos son forajidos.)", Carta: "En medio del fuego cruzado (OTJ)",
		Secciones: []Seccion{
			queEs("Un objeto es forajido si es Asesino, Mercenario, Pirata, Bribón y/o Brujo (700.12)."),
			detalles("«Los forajidos que controlas» son solo permanentes, salvo que la carta diga otra cosa (700.12a). Una criatura con cambiaformas es forajida, porque es de todos los tipos de criatura (702.73a)."),
		},
		Alias:        []string{"forajido", "forajidos", "outlaw", "outlaws"},
		Relacionadas: []string{"cambiaformas", "cometer-un-crimen"},
	},
	{
		ID: "gastar", Tipo: Concepto, Nombre: "Gastar", Ingles: "Expend", Reglas: "700.14",
		Impreso: "Siempre que gastes 4, el Dúo dulcengorro obtiene +1/+1 hasta el final del turno. (Gastas 4 en cuanto usas tu cuarto maná total para lanzar hechizos durante un turno.)", Carta: "Dúo dulcengorro (BLB)",
		Secciones: []Seccion{
			queEs("«Gastas N» cuando, al pagar un hechizo, el maná que llevas gastado ese turno en lanzar hechizos llega a N (700.14)."),
			detalles("Solo pasa una vez por turno para cada N y solo cuenta el maná que pagas de verdad, también el que gastaste antes de que el permanente entrara (ruling oficial). El maná de las habilidades activadas no cuenta: solo el de lanzar hechizos (700.14)."),
			ojo("Ver escenario E92."),
		},
		Alias: []string{"gastar", "gastes", "gastas", "expend"},
	},
	{
		ID: "final-del-turno", Tipo: Concepto, Nombre: "Final del turno", Ingles: "End of turn", Reglas: "513.1, 514.1, 514.2",
		Impreso: "Incursión — Al comienzo de tu paso final, si atacaste este turno, …", Carta: "Alesha, la que se ríe del hado (FDN)",
		Secciones: []Seccion{
			queEs("El turno acaba con dos pasos: el paso final y el paso de limpieza (513.1, 514.1)."),
			comoFunciona("En el paso final se disparan las habilidades de «al comienzo del paso final» y los jugadores pueden actuar (513.1). En la limpieza, el jugador del turno descarta hasta quedarse con su tamaño máximo de mano, normalmente siete (514.1); después se quita el daño de los permanentes y terminan los efectos «hasta el final del turno» (514.2)."),
			detalles("En la limpieza normalmente nadie recibe prioridad. Si en ese momento algo se dispara, sí la recibe, y después hay otra limpieza (514.3, 514.3a)."),
			ojo("Un permanente que entra durante el paso final no dispara su «al comienzo del paso final» hasta el turno siguiente (513.2). Ver escenarios E94 y E95."),
		},
		Alias:        []string{"final del turno", "paso final", "limpieza", "end step", "cleanup", "tamaño máximo de mano", "maximum hand size", "descartar"},
		Relacionadas: []string{"dano-letal"},
	},
	{
		ID: "boca-abajo", Tipo: Concepto, Nombre: "Criatura boca abajo", Ingles: "Face-down creature", Reglas: "708.2a, 708.9",
		Impreso: `Las criaturas boca abajo que controlas tienen "{2}{U}{B}: Pon esta criatura boca arriba. Si no puedes, exíliala y luego puedes lanzar la carta exiliada sin pagar su coste de maná".`, Carta: "Etrata, fugitiva mortífera (MKM)",
		Secciones: []Seccion{
			queEs("Una criatura 2/2 sin nombre, texto, subtipos ni coste de maná, salvo que lo que la pone boca abajo diga otra cosa (708.2a). Las de disfrazarse y enmascarar tienen además rebatir {2} (702.168a, 701.58a)."),
			comoFunciona("Según cómo llegó, se pone boca arriba pagando su coste de metamorfosis o de disfrazarse, o su coste de maná si es una carta de criatura manifestada o encubierta. Es una acción especial (116.2b, 702.37e, 702.168d, 701.40b)."),
			detalles("Si entra boca abajo, sus habilidades de «cuando entre» no se disparan (708.3). Tú puedes mirarla; el rival no (ruling oficial)."),
			ojo("Si sale del campo de batalla, hay que enseñarla a todos (708.9). Ver escenario E74."),
		},
		Alias:        []string{"boca abajo", "face down", "enmascarar", "cloak", "manifestar", "manifest", "2/2"},
		Relacionadas: []string{"disfrazarse", "manifestar-miedo", "enmascarar", "rebatir"},
	},

	// --- Tanda 5 (v1.26.0) ---
	{
		ID: "dia-y-noche", Tipo: Concepto, Nombre: "Día y noche", Ingles: "Day and night", Reglas: "732.1, 732.2",
		Impreso: "Se hace de noche.", Carta: "Salida de la luna extraña (MID)",
		Secciones: []Seccion{
			queEs("Son indicaciones que tiene la partida, no los jugadores. Al empezar no es ni de día ni de noche; desde que lo es por primera vez, siempre será una de las dos cosas (732.1)."),
			comoFunciona("En cada paso de enderezar, antes de enderezar, se mira el turno anterior (732.2, ruling oficial). Si era de día y el jugador de ese turno no lanzó ningún hechizo, se hace de noche (732.2a). Si era de noche y lanzó dos o más, se hace de día (732.2b)."),
			detalles("Solo cuentan los hechizos que lanzó el jugador del turno anterior durante su turno, no los de su rival (732.2a). Algunas cartas también lo cambian directamente (732.1)."),
			ojo("Mientras no sea ni de día ni de noche, no se comprueba nada (732.2c). Ver escenario E118."),
		},
		Alias:        []string{"dia", "noche", "se hace de noche", "se hace de dia", "day", "night"},
		Relacionadas: []string{"diurno-nocturno"},
	},
	{
		ID: "nevado", Tipo: Concepto, Nombre: "Nevado", Ingles: "Snow", Reglas: "205.4g, 107.4h",
		Impreso: "Ganas 1 vida por cada {S} usado para lanzar este hechizo. ({S} es maná de una fuente nevada.)", Carta: "Buscar la gloria (KHM)",
		Secciones: []Seccion{
			queEs("Nevado es un supertipo, como legendario. Un permanente nevado es el que lo tiene, por ejemplo una tierra básica nevada (205.4a, 205.4g). No es un color ni un tipo de maná (107.4h)."),
			comoFunciona("El símbolo {S} en un coste se paga con maná producido por una fuente nevada, sea del color que sea o incoloro (107.4h). Las rebajas de maná genérico no reducen {S} (107.4h)."),
			detalles("Algunas cartas dan algo extra por cada {S} gastado. Se pueden lanzar sin maná nevado; simplemente no dan ese extra (ruling oficial)."),
			ojo("Ver escenario E134."),
		},
		Alias: []string{"nevado", "nevada", "nieve", "snow", "mana nevado", "tierra nevada"},
	},
	{
		ID: "iniciativa", Tipo: Concepto, Nombre: "Iniciativa", Ingles: "Initiative", Reglas: "727.1, 727.2",
		Impreso: "Cuando el Paladín goliat entre al campo de batalla, tomas la iniciativa.", Carta: "Paladín goliat (CLB)",
		Secciones: []Seccion{
			queEs("Una designación que tiene un jugador. Nadie la tiene hasta que una carta dice «tomas la iniciativa» (727.1), y solo puede tenerla un jugador a la vez (727.3)."),
			comoFunciona("Al tomarla, y al comienzo de tu mantenimiento mientras la tengas, te adentras en una mazmorra especial que solo se usa con la iniciativa, llamada en inglés Undercity (727.2). Si un jugador te hace daño de combate con sus criaturas mientras la tienes, se la queda él (727.2)."),
			detalles("Si ya la tienes y vuelves a tomarla, avanzas otra sala (727.5). Esa mazmorra solo se empieza con la iniciativa, y la iniciativa no te deja empezar otra mazmorra (ruling oficial). En multijugador, si quien la tiene abandona la partida, pasa al jugador del turno (727.4)."),
			ojo("Ver escenario E127."),
		},
		Alias:        []string{"iniciativa", "tomar la iniciativa", "tomas la iniciativa", "initiative", "undercity"},
		Relacionadas: []string{"adentrarse-en-la-mazmorra"},
	},
	{
		ID: "tirar-un-dado", Tipo: Concepto, Nombre: "Tirar un dado", Ingles: "Rolling a die", Reglas: "706.1, 706.2",
		Impreso: "Registrar la sala — {5}{U}: Tira 1d20.", Carta: "Investigador arcano (AFR)",
		Secciones: []Seccion{
			queEs("«Tira 1d20» significa tirar un dado de 20 caras, con resultados del 1 al 20 (706.1a)."),
			comoFunciona("El resultado natural es el número que sale. Los modificadores lo suben o lo bajan, y las tablas de las cartas miran el resultado final (706.2, ruling oficial)."),
			detalles("Se puede usar un dado digital si tiene los mismos resultados con la misma probabilidad (706.1b). Tirar y aplicar el resultado son parte de la misma habilidad: nadie puede responder después de ver el número (ruling oficial)."),
		},
		Alias: []string{"dado", "tirar un dado", "tira", "d20", "d6", "1d20", "roll", "die", "dice"},
	},
	{
		ID: "sangre", Tipo: Concepto, Nombre: "Sangre", Ingles: "Blood", Reglas: "111.10g",
		Impreso: `Crea una ficha de Sangre. (Es un artefacto con "{1}, {T}, descartar una carta, sacrificar este artefacto: Roba una carta".)`, Carta: "Extraer la esencia (VOW)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto Sangre incolora con «{1}, {T}, descartar una carta, sacrificar esta ficha: roba una carta» (111.10g)."),
			detalles("Una misma ficha no se puede sacrificar para pagar dos costes (ruling oficial)."),
		},
		Alias:        []string{"sangre", "ficha de sangre", "blood"},
		Relacionadas: []string{"ficha", "tesoro", "comida"},
	},
	{
		ID: "contador-de-escudo", Tipo: Concepto, Nombre: "Contador de escudo", Ingles: "Shield counter", Reglas: "122.1c",
		Impreso: "Pon un contador de escudo sobre la criatura objetivo. (Si fuera a recibir daño o a ser destruida, en vez de eso, remueve un contador de escudo de ella.)", Carta: "Bendición de seguridad (SNC)",
		Secciones: []Seccion{
			queEs("Mientras un permanente tenga uno o más, si fuera a ser destruido por un efecto, en vez de eso se quita un contador; y si fuera a recibir daño, el daño se previene y se quita un contador (122.1c)."),
			detalles("Aunque tenga varios contadores, cada vez que fuera a recibir daño solo se quita uno (ruling oficial). No es una habilidad: aunque pierda las habilidades, sigue protegiendo (ruling oficial)."),
			ojo("No protege de que lo sacrifiquen ni de un -X/-X que deje su resistencia en 0 (ruling oficial, 704.5f). Ver escenario E119."),
		},
		Alias:        []string{"contador de escudo", "escudo", "shield", "shield counter"},
		Relacionadas: []string{"toque-mortal", "indestructible"},
	},
	{
		ID: "modificada", Tipo: Concepto, Nombre: "Modificada", Ingles: "Modified", Reglas: "700.9",
		Impreso: "Las criaturas modificadas que controlas pueden atacar como si no tuvieran la habilidad de defensor. (Las Auras que controlas, los Equipos y los contadores son modificaciones.)", Carta: "Guardianas de Oboro (NEO)",
		Secciones: []Seccion{
			queEs("Un permanente está modificado si tiene algún contador, si está equipado o si lo encanta un Aura que controla su mismo controlador (700.9)."),
			detalles("Vale cualquier contador, sea del tipo que sea y lo haya puesto quien lo haya puesto, y vale un Equipo aunque sea del rival (ruling oficial). Un Aura del rival no lo modifica (700.9, ruling oficial)."),
		},
		Alias:        []string{"modificada", "modificado", "modified"},
		Relacionadas: []string{"equipar", "encantar"},
	},
	{
		ID: "piedra-de-poder", Tipo: Concepto, Nombre: "Piedra de poder", Ingles: "Powerstone", Reglas: "111.10h",
		Impreso: `Cuando el Ingeniero de piedras de poder muera, crea una ficha de Piedra de poder girada. (Es un artefacto con "{T}: Agrega {C}. Este maná no se puede usar para lanzar hechizos que no sean de artefacto".)`, Carta: "Ingeniero de piedras de poder (BRO)",
		Secciones: []Seccion{
			queEs("Una ficha de artefacto Piedra de poder con «{T}: agrega {C}. Este maná no se puede gastar en lanzar hechizos que no sean de artefacto» (111.10h)."),
			detalles("Ese {C} sirve para todo lo demás: activar habilidades de cualquier permanente, pagar rebatir… (ruling oficial). Las de BRO entran giradas porque lo dicen las cartas, no por ser Piedras de poder (ruling oficial)."),
		},
		Alias:        []string{"piedra de poder", "piedras de poder", "powerstone"},
		Relacionadas: []string{"ficha", "tesoro"},
	},

	// --- Tanda 6 (v1.27.0) ---
	{
		ID: "planeswalker", Tipo: Concepto, Nombre: "Planeswalker", Ingles: "Planeswalker", Reglas: "306.5, 606.3",
		Impreso: "Los jugadores no pueden activar las habilidades de lealtad de los planeswalkers.", Carta: "El Sol Inmortal (TRC)",
		Secciones: []Seccion{
			queEs("Un tipo de permanente con lealtad. Entra con tantos contadores de lealtad como su número impreso (306.5b) y tiene habilidades de lealtad, que se activan poniendo o quitando esos contadores (606.4)."),
			comoFunciona("Normalmente solo puedes activar **una** habilidad de lealtad de cada planeswalker por turno, en tu fase principal y con la pila vacía (606.3); algunas cartas permiten más. Se puede atacar a un planeswalker (306.6); el daño que recibe le quita contadores de lealtad (306.8), y con lealtad 0 va al cementerio (306.9)."),
			detalles("Si lo atacan, lo defiende su controlador, que puede bloquear (509.1a). El daño que no es de combate dirigido a un jugador ya no se puede desviar a su planeswalker: la carta tiene que decir que se lo hace a él (306.7)."),
			ojo("Los planeswalkers antiguos llevan errata y son legendarios (306.4). Ver escenario E145, escenario E146 y escenario E168."),
		},
		Alias:        []string{"planeswalker", "lealtad", "loyalty", "habilidad de lealtad", "contador de lealtad"},
		Relacionadas: []string{"regla-de-legendarios"},
	},
	{
		ID: "devocion", Tipo: Concepto, Nombre: "Devoción", Ingles: "Devotion", Reglas: "700.5",
		Impreso: "La resistencia de Daxos es igual a tu devoción al blanco. (Cada {W} en los costes de maná de los permanentes que controlas cuenta para tu devoción al blanco.)", Carta: "Daxos, bendecido por el sol (THB)",
		Secciones: []Seccion{
			queEs("Tu devoción a un color es la cantidad de símbolos de ese color en los costes de maná de los permanentes que controlas (700.5)."),
			comoFunciona("Los símbolos híbridos y pirexianos cuentan para sus colores; los genéricos y los incoloros no (ruling oficial). Los símbolos del texto de las cartas no cuentan (ruling oficial)."),
			detalles("Cuenta tu Aura aunque encante un permanente del rival, porque la controlas tú (ruling oficial)."),
			ojo("Ver escenario E165."),
		},
		Alias: []string{"devocion", "devotion"},
	},
	{
		ID: "grupo", Tipo: Concepto, Nombre: "Grupo", Ingles: "Party", Reglas: "700.8",
		Impreso: "Hasta dos criaturas objetivo obtienen +X/+X cada una hasta el final del turno, donde X es la cantidad de criaturas en tu grupo. (Tu grupo consiste en hasta un Clérigo, un Bribón, un Guerrero y un Hechicero.)", Carta: "Asalto de grupo (ZNR)",
		Secciones: []Seccion{
			queEs("Tu grupo son hasta un Clérigo, un Bribón, un Guerrero y un Hechicero que controles: de 0 a 4 criaturas (700.8). Tienes el grupo completo con las cuatro (700.8c)."),
			comoFunciona("Se cuenta solo: no eliges qué criaturas forman el grupo (700.8a). Una criatura con dos de esos tipos cuenta una sola vez, de la forma que dé el número más alto (700.8b)."),
			ojo("Ver escenario E164."),
		},
		Alias: []string{"grupo", "grupo completo", "party", "full party"},
	},
	{
		ID: "carta-modal-de-dos-caras", Tipo: Concepto, Nombre: "Carta modal de dos caras", Ingles: "Modal double-faced card", Reglas: "712.3, 712.9",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Una carta con una cara de Magic por cada lado en la que, al lanzarla o jugarla, eliges qué cara usas (712.3, 712.8b)."),
			comoFunciona("Si eliges una cara de tierra, la juegas como tierra (712.9). En la pila y en el campo de batalla solo tiene las características de la cara que está boca arriba (712.6e)."),
			detalles("Fuera de la pila y del campo de batalla, por ejemplo en la mano o en el cementerio, solo cuenta la cara frontal (712.6a), también para el valor de maná (ruling oficial)."),
			ojo("Ver escenario E166."),
		},
		Alias:        []string{"carta modal de dos caras", "mdfc", "modal", "dos caras", "cara de tierra"},
		Relacionadas: []string{"transformar"},
	},
	{
		ID: "contador-de-habilidad", Tipo: Concepto, Nombre: "Contador de habilidad", Ingles: "Keyword counter", Reglas: "122.1b",
		Habitual: true, Nota: "En las cartas se nombra por la habilidad: «contador de volar», «contador de dañar primero»… (Planeadora de hélicas, IKO).",
		Secciones: []Seccion{
			queEs("Un contador que da una habilidad mientras está sobre el permanente. Solo los hay de vuela, daña primero, daña dos veces, toque mortal, prisa, antimaleficio, indestructible, vínculo vital, amenaza, alcance, arrolla, vigilancia y unas pocas más (122.1b)."),
			comoFunciona("Si se quita el contador, pierde la habilidad. Un efecto de «pierde todas las habilidades» posterior al contador también se la quita (613.1f, 613.7c)."),
			ojo("Dos contadores de la misma habilidad normalmente no suman nada (702.9c); la excepción es exaltado, que es una habilidad disparada y se dispara una vez por cada uno (113.2c, 702.83a). Ver escenario E167."),
		},
		Alias:        []string{"contador de habilidad", "contador de volar", "keyword counter", "flying counter"},
		Relacionadas: []string{"proliferar"},
	},
	{
		ID: "monarca", Tipo: Concepto, Nombre: "Monarca", Ingles: "Monarch", Reglas: "726.2",
		Impreso: "Cuando la Corte de la gracia entre al campo de batalla, te conviertes en el monarca. …", Carta: "Corte de la gracia (CMR)",
		Secciones: []Seccion{
			queEs("Una designación que tiene un jugador. Nadie es monarca hasta que una carta lo dice, y solo hay uno a la vez (726.1, 726.3)."),
			comoFunciona("Al comienzo de su paso final, el monarca roba una carta. Si una criatura le hace daño de combate, el controlador de esa criatura pasa a ser el monarca (726.2)."),
			detalles("Si el monarca abandona la partida, pasa a serlo el jugador del turno; si el que se va es el jugador del turno, el siguiente en orden de turno (726.4). Si deja de ser monarca con el robo ya en la pila, roba igualmente (ruling oficial)."),
			ojo("Ver escenario E154."),
		},
		Alias:        []string{"monarca", "monarch", "corona"},
		Relacionadas: []string{"iniciativa", "partida-multijugador"},
	},
	// --- Tanda 7 (v1.28.0) ---
	{
		ID: "historico", Tipo: Concepto, Nombre: "Histórico", Ingles: "Historic", Reglas: "700.6, 205.4e",
		Impreso: "Siempre que lances un hechizo histórico, gira la criatura objetivo que controla un oponente. (Los artefactos, las Sagas y las cartas legendarias son cartas históricas.)", Carta: "Trampera D'Avenant (DOM)",
		Secciones: []Seccion{
			queEs("Un objeto es histórico si es legendario, un artefacto o una Saga (700.6). Tener dos de esas cosas no lo hace «más» histórico (ruling oficial)."),
			comoFunciona("Las cartas que lo usan miran si el hechizo que lanzas, o el permanente, es histórico (700.6)."),
			detalles("Los **conjuros e instantáneos legendarios** solo se pueden lanzar si controlas una criatura o un planeswalker legendarios (205.4e). Si los pierdes después de empezar a lanzarlo, da igual (ruling oficial)."),
			ojo("Ver escenario E180."),
		},
		Alias:        []string{"historico", "historic", "conjuro legendario", "legendary sorcery"},
		Relacionadas: []string{"regla-de-legendarios", "saga"},
	},
	{
		ID: "carta-partida", Tipo: Concepto, Nombre: "Carta partida", Ingles: "Split card", Reglas: "709.3, 709.4",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Una carta con dos mitades que se lanzan por separado: al lanzarla eliges una (709.3), salvo que tenga fusionar y la lances desde la mano, que puedes lanzar las dos (702.102a)."),
			comoFunciona("En la pila solo existe la mitad que lanzaste (709.3b). En cualquier otra zona (biblioteca, mano, cementerio…) la carta tiene **las dos mitades a la vez**: su valor de maná es la suma de los dos costes y tiene los dos nombres (709.4, 709.4b)."),
			detalles("Sigue siendo una sola carta: si la descartas, descartas una (709.2). Una copia de una mitad copia esa misma mitad (ruling oficial)."),
			ojo("Las Salas también son cartas partidas, con sus propias reglas (709.5). Ver escenario E171."),
		},
		Alias:        []string{"carta partida", "carta dividida", "split card", "split", "dos mitades"},
		Relacionadas: []string{"secuela", "sala"},
	},
	{
		ID: "contadores-mas-menos", Tipo: Concepto, Nombre: "Contadores +1/+1 y -1/-1", Ingles: "+1/+1 and -1/-1 counters", Reglas: "122.1a, 704.5q",
		Impreso: "Distribuye dos contadores -1/-1 entre una o dos criaturas objetivo.", Carta: "Agonía grandiosa (AKH)",
		Secciones: []Seccion{
			queEs("Cada contador +1/+1 suma 1 a la fuerza y a la resistencia; cada -1/-1 los resta (122.1a)."),
			comoFunciona("Si una criatura tiene de los dos, se quitan por pares hasta que solo quede un tipo (704.5q). No desaparecen al final del turno, a diferencia del daño (ruling oficial)."),
			detalles("Con resistencia 0 o menos, la criatura va al cementerio aunque sea indestructible (704.5f)."),
		},
		Alias:        []string{"contador +1/+1", "contador -1/-1", "contadores", "+1/+1 counter", "-1/-1 counter"},
		Relacionadas: []string{"persistir", "resiliencia", "infectar", "debilitar", "proliferar"},
	},
	// --- Tanda 8 (v1.29.0) ---
	{
		ID: "mana-incoloro", Tipo: Concepto, Nombre: "Maná incoloro {C}", Ingles: "Colorless mana", Reglas: "106.1b, 107.4c",
		Impreso: "{T}: Agrega {C} a tu reserva de maná. ({C} representa maná incoloro.)", Carta: "Costas desconocidas (OGW)",
		Secciones: []Seccion{
			queEs("El maná incoloro es uno de los seis tipos de maná (106.1b). El símbolo {C} representa un maná incoloro (107.4c)."),
			comoFunciona("Un {C} en un coste solo se puede pagar con maná incoloro, no con maná de color (107.4c). En cambio, un coste genérico, como {2}, se paga con cualquier maná (107.4b)."),
			detalles("Lo producen muchas tierras no básicas, los Yermos y las fichas de piedra de poder (estas últimas, 111.10h)."),
			ojo("Ver escenario E234."),
		},
		Alias:        []string{"mana incoloro", "incoloro", "colorless", "colorless mana"},
		Relacionadas: []string{"piedra-de-poder", "vacio"},
	},

	{
		ID: "capas", Tipo: Concepto, Nombre: "Capas", Ingles: "Layers", Reglas: "613.1, 613.4",
		Habitual: true, Nota: "Es el nombre que se usa en español para el sistema de capas de las reglas.",
		Secciones: []Seccion{
			queEs("Cuando varios efectos continuos cambian un mismo objeto, se aplican por capas y en este orden: 1, copia; 2, control; 3, texto; 4, tipos; 5, color; 6, habilidades; 7, fuerza y resistencia (613.1a–g)."),
			comoFunciona("La capa 7 tiene subcapas: primero lo que define la fuerza y la resistencia (como «*/*»), después lo que la fija («base 1/1»), luego lo que suma o resta, contadores incluidos, y al final los intercambios (613.4a–d). En las capas 2 a 6 van primero las habilidades que definen características, como vacío o cambiaformas (613.3); dentro de cada capa o subcapa, el resto se aplica por orden de llegada (613.7)."),
			detalles("Si aplicar un efecto cambia lo que hace otro de la misma capa, el segundo depende del primero y espera a que se aplique (613.8a, 613.8b). Un efecto de una habilidad estática no queda fijado: se aplica en cada momento a lo que diga su texto (611.3a)."),
			ojo("Ver escenario E110, escenario E210 y escenario E217."),
		},
		Alias:        []string{"capas", "capa", "layers", "layer", "marca de tiempo", "timestamp", "dependencia"},
		Relacionadas: []string{"efectos-de-reemplazo", "papel"},
	},
	{
		ID: "efectos-de-reemplazo", Tipo: Concepto, Nombre: "Efectos de reemplazo", Ingles: "Replacement effects", Reglas: "614.1, 616.1",
		Habitual: true, Nota: "En las cartas se reconocen por «en vez de eso», «omite» o «entra girado / entra con…».",
		Secciones: []Seccion{
			queEs("Efectos que cambian un suceso por otro antes de que ocurra. La mayoría dicen «en vez de eso», pero también lo son los que dicen «omite» y los de «entra girado» o «entra con…» (614.1, 614.1a–d). Los de prevención impiden daño (615.1a)."),
			comoFunciona("Se aplican en el momento en que el suceso va a ocurrir, no antes (614.1). Si varios afectan a lo mismo, elige el jugador afectado o el controlador del objeto afectado, y se aplican de uno en uno (616.1, 616.1f)."),
			detalles("Por norma, un mismo efecto de reemplazo solo se aplica una vez a un suceso (614.5); una excepción es el de devolver el comandante a la zona de mando (903.9b)."),
			ojo("Ver escenario E143 y escenario E216."),
		},
		Alias:        []string{"efectos de reemplazo", "reemplazo", "en vez de eso", "replacement", "prevencion", "prevenir"},
		Relacionadas: []string{"capas", "regenerar", "contador-de-escudo"},
	},
	// --- Tanda 10 (v1.31.0) ---
	{
		ID: "mana-pirexiano", Tipo: Concepto, Nombre: "Maná pirexiano", Ingles: "Phyrexian mana", Reglas: "107.4f",
		Habitual: true, Nota: "En las cartas se explica así: «puede pagarse con» un maná de su color «o con 2 vidas» (Sonda gitáxica, NPH).",
		Secciones: []Seccion{
			queEs("Símbolos como {U/P}: cada uno se paga con un maná de su color o con 2 vidas (107.4f)."),
			comoFunciona("Eliges cómo pagar cada símbolo al lanzar el hechizo, igual que eliges los modos o el valor de X (ruling oficial). Solo puedes pagar vidas si tienes al menos esa cantidad (119.4)."),
			detalles("Son símbolos de color: la carta es de ese color pagues como pagues (107.4f, 202.2d, ruling oficial), y cuenta para su identidad de color (903.4). Cada símbolo cuenta 1 para el valor de maná (202.3g)."),
			ojo("Ver escenario E259."),
		},
		Alias:        []string{"mana pirexiano", "phyrexian mana", "pagar vidas", "2 vidas"},
		Relacionadas: []string{"identidad-de-color", "perfeccionado"},
	},

	// --- Tanda 11 (v1.32.0) ---
	{
		ID: "mana-hibrido", Tipo: Concepto, Nombre: "Maná híbrido", Ingles: "Hybrid mana", Reglas: "107.4e",
		Habitual: true, Nota: "En las cartas con un número se explica así: «puede pagarse con dos maná cualesquiera o con» un maná de su color (Rey segador, SHM).",
		Secciones: []Seccion{
			queEs("Símbolos partidos en dos, como {R/G}: cada uno se paga con cualquiera de sus dos mitades, en este caso con un maná rojo o con uno verde (107.4e). En los que llevan un número, como {2/W}, se paga un maná de su color o dos manás cualesquiera (107.4e)."),
			comoFunciona("Eliges cómo pagar cada símbolo, y cada uno puede pagarse de una forma distinta (ruling oficial). La carta es de todos los colores de sus símbolos híbridos, pagues con lo que pagues (202.2d, ruling oficial)."),
			detalles("Para el valor de maná cuenta la mitad más grande: {R/G} vale 1 y {2/W} vale 2 (202.3f). En Commander, un híbrido aporta todos sus colores a la identidad de color: {R/G}, rojo y verde; {2/W}, solo blanco (903.4, 107.4e). El croma y la devoción cuentan los híbridos de su color (ruling oficial)."),
			ojo("Ver escenario E150, escenario E266 y escenario E273."),
		},
		Alias:        []string{"mana hibrido", "hybrid mana", "hibrido", "hibridos", "hybrid"},
		Relacionadas: []string{"mana-pirexiano", "identidad-de-color", "croma", "devocion"},
	},
	{
		ID: "estirpe", Tipo: Concepto, Nombre: "Estirpe (antes tribal)", Ingles: "Kindred", Reglas: "308.1",
		Impreso: "Instantáneo estirpe — Eldrazi", Carta: "Mandato de Kozilek (MH3)",
		Secciones: []Seccion{
			queEs("Un tipo de carta que va junto a otro, como en «Instantáneo estirpe» o «Encantamiento estirpe», y que da tipos de criatura a una carta que no es una criatura (308.1, 308.2)."),
			comoFunciona("Se lanza y se resuelve como su otro tipo: un instantáneo estirpe es un instantáneo (308.1). Los subtipos que aporta estirpe son tipos de criatura, aunque puede llevar además otros, como Aura o Equipo, así que un encantamiento estirpe — Eldrazi es un Eldrazi, aunque no sea una criatura (308.2, ruling oficial)."),
			detalles("Es un tipo de carta más, así que cuenta para lo que cuenta tipos de carta, como el delirio (ruling oficial). Las cartas antiguas dicen «tribal», por ejemplo «Instantáneo tribal — Metamorfo» en el Cambio de cuna de Lorwyn: ese tipo pasó a llamarse estirpe y funciona igual (308.3, ruling oficial)."),
			ojo("Fíjate en el texto de la otra carta: «los Eldrazi que controlas» incluye un encantamiento estirpe — Eldrazi, pero «las criaturas Eldrazi que controlas» no (308.2, ruling oficial). Ver escenario E274."),
		},
		Alias:        []string{"estirpe", "kindred", "tribal"},
		Relacionadas: []string{"cambiaformas", "delirio"},
	},

	// --- Tanda 13 (v1.41.0) ---
	{
		ID: "salir-de-fase", Tipo: Concepto, Nombre: "Salir de fase", Ingles: "Phasing", Reglas: "702.26",
		Impreso: "Cualquier cantidad de permanentes objetivo que no sean tierra que controlas salen de fase. (Trátalos a ellos y a cualquier objeto anexado a ellos como si no existiesen hasta tu próximo turno.)", Carta: "Ocultación astuta (MSC)",
		Secciones: []Seccion{
			queEs("Un permanente que sale de fase se trata como si no existiera hasta que vuelve a entrar en fase (702.26b). Lo usan cartas como la Protección de Teferi; en las cartas antiguas, la habilidad «phasing» lo hace salir de fase en el paso de enderezar de su controlador y volver en el siguiente, así que está un turno sí y otro no (702.26a)."),
			comoFunciona("No cambia de zona: no se disparan sus habilidades de entrar o dejar el campo de batalla, y conserva sus contadores (702.26d). Sus Auras y Equipos salen de fase con él y vuelven con él (702.26g). Si estaba atacando o bloqueando, sale del combate (702.26b)."),
			detalles("Mientras está fuera de fase no puede ser objetivo, sus habilidades estáticas no hacen nada y las disparadas no se disparan (ruling oficial). Los efectos «mientras…» que lo seguían terminan (702.26f)."),
			ojo("Si controlabas un permanente de otro jugador y el efecto de control termina mientras está fuera de fase, vuelve a entrar en fase al comienzo de tu próximo paso de enderezar, pero bajo el control de ese jugador (ruling oficial). Ver escenario E316."),
		},
		Alias: []string{"salir de fase", "sale de fase", "salen de fase", "entrar en fase", "fuera de fase", "phasing", "phase out", "phase in"},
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

	// ===================== COMMANDER (903, multijugador 800-810 y variantes 901-904) =====================
	// Tanda 6 (v1.27.0). Lo que solo tiene sentido en multijugador pero las reglas tratan como
	// habilidad o concepto (Camarada, Compañero, Monarca…) va en su grupo y se enlaza desde aquí.
	{
		ID: "comandante", Tipo: Commander, Nombre: "Comandante", Ingles: "Commander", Reglas: "903.3, 903.6",
		Impreso: "Cuando el Engendro montura entre al campo de batalla, puedes poner en el campo de batalla un comandante del cual eres propietario desde la zona de mando.", Carta: "Engendro montura (CMR)",
		Secciones: []Seccion{
			queEs("La carta legendaria que encabeza tu mazo: una criatura, un Vehículo o una Astronave con fuerza y resistencia (903.3). Empieza la partida boca arriba en la zona de mando (903.6)."),
			comoFunciona("Desde la zona de mando lo puedes lanzar como cualquier otro hechizo, pagando además el impuesto de comandante (903.8). Ser comandante es algo de la carta, no del permanente: lo sigue siendo aunque cambie de zona (903.3)."),
			detalles("Se empieza con **40 vidas** y siete cartas en la mano (903.7). Una partida de Commander puede ser a dos o multijugador; por defecto es «todos contra todos», pudiendo atacar a varios jugadores (903.2)."),
			ojo("Mira también «Impuesto de comandante», «Volver a la zona de mando» y «Daño de comandante» (903.8, 903.9, 903.10a). Ver escenario E196."),
		},
		Alias:        []string{"comandante", "commander", "zona de mando", "command zone", "edh", "40 vidas"},
		Relacionadas: []string{"impuesto-de-comandante", "volver-a-la-zona-de-mando", "dano-de-comandante", "mazo-de-commander"},
	},
	{
		ID: "mazo-de-commander", Tipo: Commander, Nombre: "Mazo de Commander", Ingles: "Commander deck", Reglas: "903.5",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Exactamente **100 cartas** contando el comandante (903.5a), y de cada carta una sola copia, salvo las tierras básicas (903.5b)."),
			comoFunciona("Todas las cartas tienen que encajar en la identidad de color del comandante (903.5c). Una tierra con un tipo de tierra básica solo entra si todo el maná que puede producir está en esa identidad (903.5d)."),
			detalles("No se usa banquillo (903.5f). Con dos comandantes (Camarada, Trasfondo), el mazo sigue siendo de 100 contándolos a los dos (702.124b)."),
			ojo("En Commander Draft las reglas del mazo cambian: mira esa ficha (903.13f)."),
		},
		Alias:        []string{"mazo de commander", "100 cartas", "singleton", "una copia", "highlander"},
		Relacionadas: []string{"identidad-de-color", "commander-draft", "comandante"},
	},
	{
		ID: "identidad-de-color", Tipo: Commander, Nombre: "Identidad de color", Ingles: "Color identity", Reglas: "903.4",
		Impreso: "{T}: Agrega un maná de cualquier color en la identidad de color de tu comandante.", Carta: "Sello arcano (CMR)",
		Secciones: []Seccion{
			queEs("Los colores de todos los símbolos de maná de una carta, tanto en su coste como en su texto, más los que defina una habilidad o un indicador de color (903.4)."),
			comoFunciona("Una carta solo puede ir en el mazo si todos sus colores de identidad están en la del comandante (903.5c). Un símbolo híbrido cuenta todos sus colores: {R/G}, rojo y verde; {2/W}, solo blanco (903.4, 107.4e)."),
			detalles("El texto recordatorio entre paréntesis no cuenta (903.4c). La cara trasera de una carta de dos caras sí cuenta (903.4d), igual que la Aventura de una carta (903.4e)."),
			ojo("Las cartas que agregan maná «de la identidad de color de tu comandante» no agregan nada si no tienes comandante o si es incoloro (ruling oficial). Ver escenario E150."),
		},
		Alias:        []string{"identidad de color", "color identity", "colores del comandante"},
		Relacionadas: []string{"mazo-de-commander", "comandante"},
	},
	{
		ID: "impuesto-de-comandante", Tipo: Commander, Nombre: "Impuesto de comandante", Ingles: "Commander tax", Reglas: "903.8",
		Habitual: true, Nota: "En las cartas se dice «cada vez que lanzaste a tu comandante desde la zona de mando este juego» (Tormenta empírea, C18).",
		Secciones: []Seccion{
			queEs("Lanzar tu comandante desde la zona de mando cuesta {2} más por cada vez anterior que lo lanzaste desde ahí en esa partida (903.8)."),
			comoFunciona("La primera vez pagas su coste normal; la segunda, {2} más; la tercera, {4} más, y así sucesivamente (903.8)."),
			detalles("Solo cuentan las veces que lo lanzaste desde la zona de mando: si lo lanzas desde la mano, no pagas impuesto ni sube (903.8). Con dos comandantes, cada uno lleva su propio impuesto (702.124d, ruling oficial)."),
			ojo("Ver escenario E148 y escenario E200."),
		},
		Alias:        []string{"impuesto de comandante", "impuesto", "commander tax", "tax"},
		Relacionadas: []string{"comandante", "volver-a-la-zona-de-mando"},
	},
	{
		ID: "volver-a-la-zona-de-mando", Tipo: Commander, Nombre: "Volver a la zona de mando", Ingles: "Command zone", Reglas: "903.9",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Si tu comandante va a parar al cementerio o al exilio, puedes devolverlo a la zona de mando (903.9a). Si fuera a ir a tu mano o a tu biblioteca, puedes mandarlo a la zona de mando en su lugar (903.9b)."),
			comoFunciona("Lo del cementerio y el exilio es una acción basada en el estado: se decide la próxima vez que se comprueban (903.9a). Lo de la mano y la biblioteca es un efecto de reemplazo: se decide en el momento (903.9b)."),
			detalles("Si lo dejas en el cementerio o en el exilio, ya no puedes devolverlo más tarde (903.9a). Al volver a lanzarlo desde la zona de mando, sube el impuesto (903.8)."),
			ojo("Ver escenario E147 y escenario E197."),
		},
		Alias:        []string{"volver a la zona de mando", "zona de mando", "comandante muere", "command zone"},
		Relacionadas: []string{"comandante", "impuesto-de-comandante", "acciones-basadas-en-estado"},
	},
	{
		ID: "dano-de-comandante", Tipo: Commander, Nombre: "Daño de comandante", Ingles: "Commander damage", Reglas: "903.10a, 704.6c",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Un jugador que ha recibido **21 o más puntos de daño de combate del mismo comandante** a lo largo de la partida pierde (903.10a). Es una acción basada en el estado (704.6c)."),
			comoFunciona("Se lleva la cuenta por separado de cada comandante: el daño de dos comandantes distintos no se suma (903.10a, ruling oficial)."),
			detalles("Solo cuenta el daño **de combate**: el que hace con una habilidad no cuenta (903.10a)."),
			ojo("Ver escenario E149, escenario E198 y escenario E199."),
		},
		Alias:        []string{"daño de comandante", "commander damage", "21 de daño"},
		Relacionadas: []string{"comandante", "camarada"},
	},
	{
		ID: "commander-draft", Tipo: Commander, Nombre: "Commander Draft", Ingles: "Commander Draft", Reglas: "903.13",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Un draft seguido de una partida multijugador de Commander (903.13a)."),
			comoFunciona("Normalmente son tres rondas. En cada una se abre un sobre y se cogen **dos cartas** cada vez, no una; el primer y el tercer sobre se pasan a la izquierda y el segundo a la derecha (903.13b, 903.13c)."),
			detalles("El mazo es de **60 cartas o más**, sin máximo, y puede llevar varias copias de una misma carta de tu pool (903.13f). Con sobres de Commander Legends o Commander Masters cada jugador puede añadir hasta dos El Flautista Prismático, y con los de Commander Legends: Batalla por Baldur's Gate hasta dos El sin rostro, solo para usarlos como comandantes (903.13e)."),
			ojo("La partida sigue las reglas normales de Commander (903.13g). Durante el draft solo puedes mirar el sobre que tienes delante y tus cartas (903.13d). Ver escenario E155."),
		},
		Alias:        []string{"commander draft", "draft de commander", "flautista prismatico", "prismatic piper"},
		Relacionadas: []string{"booster-draft", "mazo-de-commander"},
	},
	{
		ID: "partida-multijugador", Tipo: Commander, Nombre: "Partida multijugador", Ingles: "Free-for-All", Reglas: "806.1, 802.2",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Cada jugador juega por su cuenta contra todos los demás (806.1). Es el formato por defecto de Commander, pudiendo atacar a varios jugadores (903.2)."),
			comoFunciona("Al atacar eliges, para cada criatura, a qué jugador o planeswalker ataca (802.3). Cada jugador atacado bloquea solo con sus criaturas y solo a las que le atacan a él o a sus planeswalkers (802.4a); los bloqueos se declaran por orden de turno (802.4)."),
			detalles("El primer mulligan es gratis: no cuenta para las cartas que pones en el fondo (103.5c). Si una carta habla del «jugador defensor», se refiere al que ataca esa criatura (802.2a)."),
			ojo("Ver escenario E151 y escenario E153."),
		},
		Alias:        []string{"multijugador", "todos contra todos", "free for all", "ffa", "atacar a varios jugadores", "multiplayer"},
		Relacionadas: []string{"abandonar-la-partida", "monarca", "mulligan"},
	},
	{
		ID: "abandonar-la-partida", Tipo: Commander, Nombre: "Abandonar la partida", Ingles: "Leaving the game", Reglas: "800.4a",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Cuando un jugador pierde o se va en una partida multijugador, la partida sigue para los demás (800.4)."),
			comoFunciona("Todo lo que es suyo sale de la partida, y terminan los efectos que le daban el control de algo. Lo que aún controlara se exilia (800.4a)."),
			detalles("Si el monarca o quien tiene la iniciativa se va, pasa al jugador del turno; si el que se va es el jugador del turno, al siguiente en orden de turno (726.4, 727.4)."),
			ojo("Ver escenario E152."),
		},
		Alias:        []string{"abandonar la partida", "perder en multijugador", "eliminado", "leave the game"},
		Relacionadas: []string{"partida-multijugador", "monarca", "iniciativa"},
	},
	// --- Tanda 7 (v1.28.0): variantes multijugador ---
	{
		ID: "gigante-de-dos-cabezas", Tipo: Commander, Nombre: "Gigante de dos cabezas", Ingles: "Two-Headed Giant", Reglas: "810.1, 810.4",
		Habitual: true,
		Secciones: []Seccion{
			queEs("Dos equipos de dos jugadores (810.1). Cada equipo comparte **30 vidas** (810.4) y pierde con **15 contadores de veneno** (810.8d)."),
			comoFunciona("Los turnos son por equipo: atacáis y bloqueáis juntos, y cualquiera del equipo puede bloquear a una criatura que ataque a su compañero (805.10a, 805.10d). El equipo que empieza se salta el robo de su primer turno (810.6)."),
			detalles("Se gana y se pierde en equipo: si un jugador pierde, pierde su equipo (810.8a). Cada uno conserva su mano y su maná, pero podéis enseñaros las cartas y hablar de la estrategia (810.5)."),
			ojo("Ver escenario E206 y escenario E207."),
		},
		Alias:        []string{"gigante de dos cabezas", "two-headed giant", "2hg", "2 contra 2", "parejas"},
		Relacionadas: []string{"partida-multijugador"},
	},
	{
		ID: "planechase", Tipo: Commander, Nombre: "Planechase", Ingles: "Planechase", Reglas: "901.1, 901.9",
		Habitual: true, Nota: "Wizards no traduce el nombre de esta variante.",
		Secciones: []Seccion{
			queEs("Una variante en la que, además del mazo, cada jugador tiene un mazo de planos. Casi siempre hay un plano boca arriba en la zona de mando que cambia la partida; a veces, por un momento, es un fenómeno (901.5, 901.7, 312.5)."),
			comoFunciona("En tu fase principal, con la pila vacía, puedes tirar el dado planar: la primera vez en el turno es gratis y cada una de las siguientes cuesta un maná más (901.9). El símbolo de planeswalker te lleva a otro plano y el de caos activa el caos del plano actual (901.9b, 901.9c)."),
			detalles("El mazo de planos tiene al menos diez cartas, sin repetir nombres (901.3). El plano lo controla el jugador del turno (901.6)."),
			ojo("Ver escenario E208."),
		},
		Alias: []string{"planechase", "plano", "dado planar", "caos"},
	},
	{
		ID: "archenemy", Tipo: Commander, Nombre: "Archenemy", Ingles: "Archenemy", Reglas: "904.1, 904.5",
		Habitual: true, Nota: "Wizards no traduce el nombre de esta variante.",
		Secciones: []Seccion{
			queEs("Un jugador, el archienemigo, contra un equipo formado por todos los demás (904.1, 904.2)."),
			comoFunciona("El archienemigo empieza con **40 vidas** y los demás con 20 (904.5), y juega primero (904.6). Justo al empezar cada una de sus primeras fases principales pone en marcha un plan de su mazo de planes (904.9)."),
			detalles("El mazo de planes tiene al menos veinte cartas, con no más de dos copias de cada una (904.3). También se puede jugar con reglas de Commander (904.13a)."),
			ojo("Ver escenario E209."),
		},
		Alias: []string{"archenemy", "archienemigo", "plan", "scheme"},
	},
	// --- Tanda 9 (v1.30.0) ---
	{
		ID: "conspiracy-draft", Tipo: Commander, Nombre: "Conspiracy Draft", Ingles: "Conspiracy Draft", Reglas: "905.1, 905.4",
		Habitual: true, Nota: "Wizards no traduce el nombre de esta variante.",
		Secciones: []Seccion{
			queEs("Un draft con sobres de Conspiracy seguido de una partida multijugador «todos contra todos» (905.1, 905.3)."),
			comoFunciona("Algunas cartas funcionan durante el propio draft: se muestran al cogerlas o se cogen boca arriba (905.2b, 905.2c). Las conspiraciones no pueden ir en el mazo (315.3): antes de empezar, cada jugador puede poner las de su banquillo en la zona de mando, y las de hidden agenda van boca abajo (905.4, 905.4a)."),
			detalles("El mazo se hace con tu pool más tierras básicas, y cada jugador empieza con 20 vidas y siete cartas (905.1d, 905.6). Una conspiración con hidden agenda se puede poner boca arriba siempre que tengas prioridad (905.4a)."),
			ojo("Ver escenario E248."),
		},
		Alias:        []string{"conspiracy", "conspiracy draft", "conspiracion", "hidden agenda"},
		Relacionadas: []string{"booster-draft", "partida-multijugador"},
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
			solucion("**Sí**, girando cada vez otra criatura tuya que esté enderezada (normalmente una distinta, porque la que ya giraste sigue girada). Los contadores se suman."),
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
			porQue("La copia permanece en el exilio solo mientras el permanente siga preparado en el campo de batalla (723.3c). Después se aplica la regla general: una copia de una carta que no está en la pila ni en el campo de batalla deja de existir (704.5e)."),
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
			solucion("**3**: Humano, Soldado y Oficial. Humano cuenta una sola vez y la criatura Borg no cuenta. Si la propia carta con federación es una criatura que no es Borg y está en el campo de batalla, sus tipos también cuentan."),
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
			solucion("La que acabas de jugar, **sí**. La que ataca, solo si sigue enderezada: atacar la gira, así que normalmente solo vale si tiene vigilancia. Si puedes girarla, sigue en el combate y hace su daño."),
			porQue("Convocar te deja girar criaturas tuyas enderezadas para pagar el hechizo (702.51a); no es una habilidad con {T} de la criatura, así que el mareo no lo impide (302.6). Atacar gira a la criatura (508.1f), salvo que tenga vigilancia (702.20b). Girar una criatura que ya ataca no la saca del combate ni evita su daño (506.4b)."),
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
		ID: "e39", Tipo: Escenario, Nombre: "Lanzo un hechizo con armonizar {5}{R}{R} girando una criatura 4/4. ¿Cuánto pago?",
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
			solucion("**Sí** a las dos, si la controlas desde el principio del turno y la cara a la que se transforma sigue siendo una criatura."),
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
			porQue("Un objeto que cambia de zona es un objeto nuevo, sin relación con el anterior (400.7). Una criatura solo puede atacar si la controlas desde el principio del turno (302.6). Un Aura que no encanta nada va al cementerio (704.5m) y los Equipos se quedan sin anexar (301.5c). Si es una ficha, no vuelve (111.8)."),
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

	// --- Tanda 4 (v1.25.0): mecánicas de 2023-2024 (E72–E85), conceptos (E86–E99) y E100–E101 ---
	{
		ID: "e72", Tipo: Escenario, Nombre: "Tramo una carta en mi turno. ¿Puedo lanzarla ese mismo turno? ¿Y en el turno del rival?",
		Secciones: []Seccion{
			solucion("**No** a las dos. Puedes lanzarla a partir de tu siguiente turno, en tu fase principal con la pila vacía."),
			porQue("Una carta tramada solo se lanza en un turno posterior, en la fase principal de su propietario y con la pila vacía (702.170d), aunque sea un instantáneo (ruling oficial)."),
		},
		Relacionadas: []string{"tramar"},
	},
	{
		ID: "e73", Tipo: Escenario, Nombre: "Pongo boca arriba mi criatura disfrazada. ¿Se disparan sus habilidades de «cuando entre»? ¿Puedo hacerlo en mitad del combate?",
		Secciones: []Seccion{
			solucion("Sus «cuando entre» **no** se disparan, pero las de «cuando se ponga boca arriba» sí. Y **sí** puedes hacerlo en el combate."),
			porQue("Ponerla boca arriba es una acción especial que puedes hacer siempre que tengas prioridad, sin usar la pila (702.168d, 116.2b). Como ya estaba en el campo de batalla, lo de «cuando entre» no se dispara (702.168d)."),
		},
		Relacionadas: []string{"disfrazarse", "boca-abajo"},
	},
	{
		ID: "e74", Tipo: Escenario, Nombre: "Muere mi criatura que estaba boca abajo. ¿Tengo que enseñarla?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Una criatura boca abajo que sale del campo de batalla se enseña a todos los jugadores (708.9)."),
		},
		Relacionadas: []string{"boca-abajo"},
	},
	{
		ID: "e75", Tipo: Escenario, Nombre: "Mi criatura con tóxico 1 es bloqueada. ¿El rival recibe algún contador de veneno?",
		Secciones: []Seccion{
			solucion("**No**, salvo que tenga arrolla y le llegue daño al jugador."),
			porQue("Tóxico solo da veneno con el daño de combate que hace a un jugador (702.164c). Si el daño va a una criatura, no hay veneno (ruling oficial); con arrolla, el daño sobrante que llega al jugador sí da veneno (702.164c, 702.19b)."),
		},
		Relacionadas: []string{"toxico", "contadores-de-veneno"},
	},
	{
		ID: "e76", Tipo: Escenario, Nombre: "Mi carta con vacío tiene {B} en su coste. ¿Es negra para la protección contra negro del rival?",
		Secciones: []Seccion{
			solucion("**No.** Es incolora, así que la protección contra negro no le afecta."),
			porQue("Vacío hace que la carta sea incolora en todas las zonas, aunque su coste tenga maná de color (702.114a, ruling oficial), y la protección solo afecta a lo que tiene la cualidad indicada: objetivos, daño, Auras, Equipos y bloqueos (702.16b, 702.16c, 702.16d, 702.16e, 702.16f)."),
		},
		Relacionadas: []string{"vacio", "proteccion"},
	},
	{
		ID: "e77", Tipo: Escenario, Nombre: "¿Puedo elegir dos veces el mismo modo de un hechizo con arrebato?",
		Secciones: []Seccion{
			solucion("**No.** Puedes elegir uno, varios o todos, pero cada uno una sola vez."),
			porQue("Arrebato te deja elegir uno o más modos (702.172a), y un modo no se puede repetir salvo que la carta lo diga (700.2d)."),
		},
		Relacionadas: []string{"arrebato"},
	},
	{
		ID: "e78", Tipo: Escenario, Nombre: "¿Puedo negociar sacrificando una criatura ficha? ¿Y un Tesoro?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos, pero solo una cosa por hechizo."),
			porQue("Negociar deja sacrificar un artefacto, un encantamiento o una ficha (702.166a), y solo uno (ruling oficial). Un Tesoro es una ficha de artefacto (111.10a)."),
		},
		Relacionadas: []string{"negociar", "tesoro"},
	},
	{
		ID: "e79", Tipo: Escenario, Nombre: "Pongo el contador de respaldar sobre la propia criatura. ¿Pierdo algo?",
		Secciones: []Seccion{
			solucion("**No.** Recibe los contadores y sigue teniendo sus habilidades; simplemente no se las da a ninguna otra."),
			porQue("Solo otra criatura gana las habilidades de respaldar (702.165a). Si el objetivo es la propia criatura, recibe los contadores pero no gana nada más (ruling oficial)."),
		},
		Relacionadas: []string{"respaldar"},
	},
	{
		ID: "e80", Tipo: Escenario, Nombre: "¿Puedo elaborar usando un artefacto de mi cementerio? ¿Y hacerlo en el turno del rival?",
		Secciones: []Seccion{
			solucion("Lo primero **sí**, lo segundo **no**."),
			porQue("Los materiales pueden ser permanentes tuyos o cartas de tu cementerio (702.167a, 702.167b), pero elaborar solo se activa como un conjuro (702.167a)."),
		},
		Relacionadas: []string{"elaborar"},
	},
	{
		ID: "e81", Tipo: Escenario, Nombre: "¿La ficha de cría copia los contadores de la original? ¿Se dispara su «cuando entre»?",
		Secciones: []Seccion{
			solucion("Los contadores **no**; la habilidad **sí**."),
			porQue("La ficha es una copia 1/1 (702.175a) de lo impreso en la carta, sin sus contadores, y sus habilidades de «cuando entre» se disparan al entrar (ruling oficial)."),
		},
		Relacionadas: []string{"cria", "ficha"},
	},
	{
		ID: "e82", Tipo: Escenario, Nombre: "Creo una Incubadora y la transformo ese mismo turno. ¿Puede atacar?",
		Secciones: []Seccion{
			solucion("**No.** Si la hubieras creado en un turno anterior, sí."),
			porQue("Una criatura solo puede atacar si la controlas desde el principio del turno (302.6). Al transformarse sigue siendo el mismo permanente (701.27c), así que cuenta desde que se creó la ficha."),
		},
		Relacionadas: []string{"incubar", "mareo-de-invocacion"},
	},
	{
		ID: "e83", Tipo: Escenario, Nombre: "Manifiesto miedo y la carta boca abajo es un conjuro. ¿Puedo ponerla boca arriba?",
		Secciones: []Seccion{
			solucion("**No.** Se queda como una criatura 2/2 boca abajo."),
			porQue("Una carta manifestada solo se pone boca arriba pagando su coste de maná si es una carta de criatura (701.40b); si es un instantáneo o un conjuro, no se puede (701.40g)."),
		},
		Relacionadas: []string{"manifestar-miedo", "boca-abajo"},
	},
	{
		ID: "e84", Tipo: Escenario, Nombre: "Sospechan de mi criatura. ¿Puede bloquear? ¿Y si vuelven a sospechar de ella?",
		Secciones: []Seccion{
			solucion("**No** puede bloquear, y además tiene amenaza. Volver a sospechar de ella no hace nada."),
			porQue("Una criatura sospechosa tiene amenaza y no puede bloquear (701.60c), y no se puede volver a sospechar de ella (701.60d)."),
		},
		Relacionadas: []string{"sospechar", "amenaza"},
	},
	{
		ID: "e85", Tipo: Escenario, Nombre: "Muere mi portador del Anillo. ¿Pierdo lo que había ganado el Anillo?",
		Secciones: []Seccion{
			solucion("**No.** El Anillo conserva sus habilidades. La próxima vez que te tiente eliges otro portador y el Anillo gana la habilidad siguiente."),
			porQue("El Anillo es un emblema, no un permanente (701.54c, 114.5), y las habilidades que gana son para el resto de la partida (ruling oficial). Sin portador, sus habilidades no tienen a quién aplicarse (701.54e)."),
		},
		Relacionadas: []string{"el-anillo-te-tienta"},
	},
	{
		ID: "e86", Tipo: Escenario, Nombre: "Juego una batalla de Asedio. ¿Quién la ataca y quién la defiende?",
		Secciones: []Seccion{
			solucion("La atacas **tú**. El oponente que elegiste como protector la defiende, y es el único que puede bloquear a quien la ataca. Si le quitas todos los contadores de defensa, la exilias y puedes lanzarla transformada sin pagarla."),
			porQue("Al entrar eliges a un oponente como protector (310.12a); el protector no puede atacarla y es quien bloquea a sus atacantes (310.9b, 310.9c); y al quitarle el último contador se exilia y puedes lanzarla transformada (310.12b)."),
		},
		Relacionadas: []string{"batalla"},
	},
	{
		ID: "e87", Tipo: Escenario, Nombre: "Tengo una Sala con una puerta abierta. ¿Cómo abro la otra? ¿Puede responder el rival?",
		Secciones: []Seccion{
			solucion("Pagando su coste de maná en tu fase principal con la pila vacía. El rival **no** puede responder."),
			porQue("Abrir una puerta es una acción especial (709.5e, 116.2m), y las acciones especiales no usan la pila (405.6d). Pero si la puerta tiene una habilidad de «cuando abras», esa sí se dispara y el rival puede responder a ella (709.5h)."),
		},
		Relacionadas: []string{"sala"},
	},
	{
		ID: "e88", Tipo: Escenario, Nombre: "Mi Caso pide no tener cartas en la mano. Me quedo sin cartas en el combate, pero robo una antes del paso final. ¿Se resuelve?",
		Secciones: []Seccion{
			solucion("**No.** Lo que cuenta es lo que pasa al comienzo de tu paso final."),
			porQue("El Caso se resuelve al comienzo de tu paso final si la condición se cumple en ese momento (720.3a) y sigue cumpliéndose cuando la habilidad se resuelve (603.4)."),
		},
		Relacionadas: []string{"caso", "final-del-turno"},
	},
	{
		ID: "e89", Tipo: Escenario, Nombre: "¿Puedo subir mi Clase del nivel 1 al 3 de golpe?",
		Secciones: []Seccion{
			solucion("**No.** Primero al 2 y después al 3. Puedes hacer las dos cosas el mismo turno si pagas los dos costes, cada vez como un conjuro."),
			porQue("Cada barra de nivel solo se activa si la Clase está en el nivel anterior, y solo como un conjuro (717.2a)."),
		},
		Relacionadas: []string{"clase"},
	},
	{
		ID: "e90", Tipo: Escenario, Nombre: "Mi criatura ya tiene un Papel y le pongo otro. ¿Se suman?",
		Secciones: []Seccion{
			solucion("**No.** El anterior va al cementerio y se queda el nuevo. Un Papel del rival en la misma criatura sí puede estar junto al tuyo."),
			porQue("Si una criatura tiene más de un Papel del mismo jugador, solo se queda el más reciente (303.7a)."),
		},
		Relacionadas: []string{"papel"},
	},
	{
		ID: "e91", Tipo: Escenario, Nombre: "¿Cometo un crimen si hago objetivo a mi propia criatura? ¿Y si destruyo todas las criaturas?",
		Secciones: []Seccion{
			solucion("**No** en los dos casos."),
			porQue("Solo es un crimen hacer objetivo a un oponente, a algo que controla o a una carta de su cementerio (700.13). Destruir todas las criaturas no hace objetivo a nada."),
		},
		Relacionadas: []string{"cometer-un-crimen", "objetivo"},
	},
	{
		ID: "e92", Tipo: Escenario, Nombre: "Lanzo un hechizo de 2 manás y después otro de 3. ¿«Gasto 4»?",
		Secciones: []Seccion{
			solucion("**Sí**, al pagar el segundo."),
			porQue("Gastas 4 cuando el maná gastado ese turno en lanzar hechizos pasa de menos de 4 a 4 o más (700.14), y solo ocurre una vez por turno (ruling oficial)."),
		},
		Relacionadas: []string{"gastar"},
	},
	{
		ID: "e93", Tipo: Escenario, Nombre: "¿La energía se pierde al final del turno, como el maná?",
		Secciones: []Seccion{
			solucion("**No.** Se queda hasta que la gastes."),
			porQue("{E} es un contador de energía del jugador (107.14), y no es maná: no se pierde al acabar los pasos, las fases ni los turnos (ruling oficial)."),
		},
		Relacionadas: []string{"energia"},
	},
	{
		ID: "e94", Tipo: Escenario, Nombre: "Al final de mi turno tengo 9 cartas en la mano. ¿Qué hago?",
		Secciones: []Seccion{
			solucion("Descartas 2 hasta quedarte con 7."),
			porQue("En el paso de limpieza, el jugador del turno descarta hasta quedarse con su tamaño máximo de mano, normalmente siete (514.1). El rival no descarta en tu turno."),
		},
		Relacionadas: []string{"final-del-turno"},
	},
	{
		ID: "e95", Tipo: Escenario, Nombre: "En el paso final lanzo, con destello, una criatura con «al comienzo de cada paso final». ¿Se dispara ya?",
		Secciones: []Seccion{
			solucion("**No.** Se disparará en el siguiente paso final."),
			porQue("Si un permanente con esa habilidad entra durante el paso final, no se dispara hasta el paso final del turno siguiente (513.2)."),
		},
		Relacionadas: []string{"final-del-turno", "destello"},
	},
	{
		ID: "e96", Tipo: Escenario, Nombre: "Tengo 15 vidas y 10 contadores de veneno. ¿Sigo jugando?",
		Secciones: []Seccion{
			solucion("**No**, pierdes la partida."),
			porQue("Con diez o más contadores de veneno se pierde, tengas las vidas que tengas (704.5c)."),
		},
		Relacionadas: []string{"contadores-de-veneno", "acciones-basadas-en-estado"},
	},
	{
		ID: "e97", Tipo: Escenario, Nombre: "¿Cuentan para descender las fichas que mueren?",
		Secciones: []Seccion{
			solucion("**No.** Solo cuentan las cartas de permanente."),
			porQue("Descender mira las cartas de permanente que van a tu cementerio (700.11, 110.4a). Una ficha no es una carta (111.1) y deja de existir fuera del campo de batalla (111.7)."),
		},
		Relacionadas: []string{"descender", "ficha"},
	},
	{
		ID: "e98", Tipo: Escenario, Nombre: "En mi cementerio hay una criatura artefacto, un instantáneo y un conjuro. ¿Tengo delirio?",
		Secciones: []Seccion{
			solucion("**Sí**: son cuatro tipos (artefacto, criatura, instantáneo y conjuro)."),
			porQue("Cuentan los tipos de carta, no las cartas, y una criatura artefacto tiene dos (205.2a, ruling oficial)."),
		},
		Relacionadas: []string{"delirio"},
	},
	{
		ID: "e99", Tipo: Escenario, Nombre: "Creo dos fichas de criatura en mi turno. ¿Se cumple celebración?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Celebración mira si este turno entraron bajo tu control dos o más permanentes que no sean tierra (ruling oficial), y una ficha en el campo de batalla es un permanente (110.1)."),
		},
		Relacionadas: []string{"celebracion", "ficha"},
	},
	{
		ID: "e100", Tipo: Escenario, Nombre: "Muere la criatura que encantaba mi Aura de concesión. ¿Pierdo el Aura?",
		Secciones: []Seccion{
			solucion("**No.** Se queda en el campo de batalla como criatura. Si la controlas desde el principio del turno, incluso puede atacar."),
			porQue("Si un Aura de concesión deja de estar anexada, vuelve a ser una criatura en vez de ir al cementerio (702.103f). Como es el mismo permanente, cuenta desde cuándo lo controlas (302.6, ruling oficial)."),
		},
		Relacionadas: []string{"concesion", "encantar"},
	},
	{
		ID: "e101", Tipo: Escenario, Nombre: "Lanzo un Amo pagando su coste de inminente. ¿Se dispara su «siempre que … entre o ataque»? ¿Puede atacar?",
		Secciones: []Seccion{
			solucion("Al entrar **sí** se dispara. Atacar **no** puede mientras tenga contadores de tiempo; cuando le quites el último, sí, si lo controlas desde el principio del turno."),
			porQue("Las habilidades de entrar se disparan cuando un permanente entra, sea o no criatura (603.6a). Mientras tenga contadores de tiempo no es una criatura (702.176a), y solo las criaturas atacan (506.3). Cuando deja de tenerlos, cuenta desde cuándo lo controlas (302.6)."),
		},
		Relacionadas: []string{"inminente", "mareo-de-invocacion"},
	},
	{
		ID: "e102", Tipo: Escenario, Nombre: "Lanzo una criatura con «Emerger {6}{U}» sacrificando una criatura de valor de maná 3. ¿Cuánto pago? ¿Y si sacrifico una ficha, o una ficha que es copia de otra criatura?",
		Secciones: []Seccion{
			solucion("Con la criatura de valor 3 pagas **{3}{U}**. Con una ficha que no copia nada pagas **{6}{U}** entero. Con una ficha que es copia de una criatura de coste 3, pagas **{3}{U}**, igual que con la original. Con una criatura de valor 6 o más, solo **{U}**."),
			porQue("Emerger rebaja tanto maná genérico como valor de maná tenga la criatura sacrificada (702.119a), pero nunca el de color. Una ficha que no copia nada vale 0 (ruling oficial). Una copia toma el coste de maná del original (707.2), y el valor de maná sale de ese coste (202.3). Una tierra solo se puede sacrificar si en ese momento también es una criatura, y entonces vale 0 (702.119a, ruling oficial)."),
		},
		Relacionadas: []string{"emerger", "sacrificar"},
	},
	// --- Tanda 5 (v1.26.0): escenarios de mesa (pila, combate y capas) y de las mecánicas nuevas ---
	{
		ID: "e103", Tipo: Escenario, Nombre: "¿Puedo responder a que el rival juegue una tierra, o a que gire una tierra para sacar maná?",
		Secciones: []Seccion{
			solucion("**No.** Lo que sí puedes es responder al hechizo que lance con ese maná."),
			porQue("Jugar una tierra es una acción especial y no usa la pila (116.2a). Las habilidades de maná tampoco van a la pila: se resuelven en el momento (605.3b)."),
		},
		Relacionadas: []string{"pila", "prioridad"},
	},
	{
		ID: "e104", Tipo: Escenario, Nombre: "Lanzo un instantáneo. ¿Puedo lanzar otro encima antes de que el rival pueda responder al primero?",
		Secciones: []Seccion{
			solucion("**Sí.** El rival podrá responder después, con los dos ya en la pila."),
			porQue("Quien lanza un hechizo vuelve a recibir la prioridad (117.3c). Algo se resuelve solo cuando todos los jugadores pasan seguidos (117.4)."),
		},
		Relacionadas: []string{"prioridad", "pila"},
	},
	{
		ID: "e105", Tipo: Escenario, Nombre: "¿En qué momentos del combate puedo lanzar un truco?",
		Secciones: []Seccion{
			solucion("Al comienzo del combate, después de declarar atacantes, después de declarar bloqueadoras y después del daño. Para salvar a una criatura o ganar un combate, lo normal es hacerlo **después de las bloqueadoras y antes del daño**. Entre que se asigna el daño y se hace, no se puede."),
			porQue("Hay prioridad en cada paso del combate (507.2, 508.2, 509.2, 510.3, 511.1), pero el daño se asigna y se hace sin que nadie pueda actuar en medio (510.2)."),
		},
		Relacionadas: []string{"prioridad", "pila"},
	},
	{
		ID: "e106", Tipo: Escenario, Nombre: "Mi 3/3 con daña primero es bloqueada por dos 2/2. Mato a una en el primer paso de daño. ¿La otra me hace daño?",
		Secciones: []Seccion{
			solucion("La que muere no hace daño. La otra sí, en el paso de daño normal: 2 puntos, y tu 3/3 sobrevive."),
			porQue("Con daña primero hay dos pasos de daño; en el primero solo hacen daño las que tienen daña primero o daña dos veces (510.4). La que recibe daño letal se destruye antes del segundo paso (704.5g)."),
		},
		Relacionadas: []string{"dana-primero", "acciones-basadas-en-estado"},
	},
	{
		ID: "e107", Tipo: Escenario, Nombre: "Mi criatura con daña primero ya hizo daño. Si ahora le doy daña dos veces, ¿vuelve a hacer daño?",
		Secciones: []Seccion{
			solucion("**Sí**, en el segundo paso de daño. En cambio, si solo le das otra vez daña primero, no."),
			porQue("En el segundo paso hacen daño las criaturas que no tenían daña primero ni daña dos veces al empezar el primero, y las que **en ese momento** tienen daña dos veces (510.4, 702.4d, 702.7c)."),
		},
		Relacionadas: []string{"dana-dos-veces", "dana-primero"},
	},
	{
		ID: "e108", Tipo: Escenario, Nombre: "La bloqueadora tiene daña primero y toque mortal. ¿Mi atacante grande llega a hacer daño?",
		Secciones: []Seccion{
			solucion("**No**, salvo que tu atacante también tenga daña primero o daña dos veces, o que sobreviva al daño (por ejemplo, si es indestructible o tiene un contador de escudo)."),
			porQue("La bloqueadora hace daño en el primer paso, y con toque mortal basta 1 punto para destruir tu criatura (510.4, 702.2b). Tu atacante ya no está para el segundo paso."),
		},
		Relacionadas: []string{"dana-primero", "toque-mortal"},
	},
	{
		ID: "e109", Tipo: Escenario, Nombre: "Ataco con una criatura con vigilancia y después la giro para usar su habilidad de {T}. ¿Sigue atacando? ¿Hace daño?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos. Girarla no la saca del combate."),
			porQue("Girar o enderezar una criatura que ya está atacando o bloqueando no la saca del combate ni evita su daño (506.4b). Una criatura atacante hace daño de combate igual a su fuerza, esté girada o no (510.1a). Lo mismo vale para una bloqueadora que se gira después de bloquear."),
		},
		Relacionadas: []string{"vigilancia"},
	},
	{
		ID: "e110", Tipo: Escenario, Nombre: "Mi 2/2 tiene un contador +1/+1. El rival le pone un efecto que dice «fuerza y resistencia base 1/1». ¿Cuánto mide?",
		Secciones: []Seccion{
			solucion("**2/2**: base 1/1 más el contador."),
			porQue("Primero se aplican los efectos que fijan la fuerza y la resistencia (613.4b) y después los que suman o restan, contadores incluidos (613.4c). Pasa lo mismo con el Papel Maldito."),
		},
		Relacionadas: []string{"papel", "capas"},
	},
	{
		ID: "e111", Tipo: Escenario, Nombre: "Le doy +3/+3 hasta el final del turno a mi 2/2 y luego el rival la convierte en una 0/1 base. ¿Cuánto mide?",
		Secciones: []Seccion{
			solucion("**3/4.**"),
			porQue("Da igual en qué orden ocurrieron: el efecto que fija la base se aplica antes que el que suma (613.4b, 613.4c)."),
		},
		Relacionadas: []string{"papel", "capas"},
	},
	{
		ID: "e112", Tipo: Escenario, Nombre: "Dos efectos fijan la fuerza y la resistencia base de mi criatura: primero uno a 4/4 y después otro a 1/1. ¿Cuál gana?",
		Secciones: []Seccion{
			solucion("El más reciente: **1/1**."),
			porQue("Dentro de la misma capa, los efectos se aplican por orden de llegada (marca de tiempo), así que el último se aplica encima (613.7)."),
		},
		Relacionadas: []string{"capas"},
	},
	{
		ID: "e113", Tipo: Escenario, Nombre: "Mi criatura pierde todas sus habilidades y después le doy la habilidad de volar. ¿Vuela? ¿Y si es al revés?",
		Secciones: []Seccion{
			solucion("En ese orden, **sí** vuela. Al revés (primero le das volar y después pierde todas las habilidades), **no**."),
			porQue("Ganar y perder habilidades se aplica en la misma capa (613.1f), y ahí manda el orden de llegada (613.7)."),
		},
		Relacionadas: []string{"vuela", "capas"},
	},
	{
		ID: "e114", Tipo: Escenario, Nombre: "Creo una ficha copia de una criatura que tiene dos contadores +1/+1 y un Aura. ¿La copia los tiene?",
		Secciones: []Seccion{
			solucion("**No.** Solo copia lo impreso en la carta (y otros efectos de copia que tenga)."),
			porQue("Una copia toma los valores copiables: nombre, coste, tipos, texto, fuerza y resistencia impresos… (707.2). Los contadores, las Auras y los efectos que no son de copia no se copian (ruling oficial)."),
		},
		Relacionadas: []string{"ficha", "crear"},
	},
	{
		ID: "e115", Tipo: Escenario, Nombre: "Mi 2/2 tiene +2/+2 hasta el final del turno y ya ha recibido 3 de daño. ¿Muere al acabar el turno, cuando pierde el +2/+2?",
		Secciones: []Seccion{
			solucion("**No.**"),
			porQue("En el paso de limpieza, el daño se borra y los efectos «hasta el final del turno» terminan **a la vez** (514.2)."),
		},
		Relacionadas: []string{"final-del-turno", "dano-letal"},
	},
	{
		ID: "e116", Tipo: Escenario, Nombre: "Profetizo una carta. ¿Puedo lanzarla en este mismo turno?",
		Secciones: []Seccion{
			solucion("**No.** Desde el turno siguiente, sí: si es un instantáneo, ya en el turno del rival."),
			porQue("Una carta profetizada se puede lanzar después de que acabe el turno en que se exilió (702.143a), respetando el momento de su tipo (ruling oficial)."),
		},
		Relacionadas: []string{"profetizar"},
	},
	{
		ID: "e117", Tipo: Escenario, Nombre: "Uso ninjutsu. ¿Se disparan las habilidades «cuando entre» del ninja? ¿Y las de «siempre que ataque»?",
		Secciones: []Seccion{
			solucion("Las de «cuando entre», **sí**. Las de «siempre que ataque», **no**. Si el ninja sale de tu mano antes de que se resuelva el ninjutsu, no entra y no se dispara nada."),
			porQue("Ninjutsu pone la carta en el campo de batalla (702.49a), y las habilidades de entrar se disparan entre como entre el permanente (603.6a). Pero entra girado y atacando sin haber sido declarado atacante, así que a efectos de disparos nunca «atacó» (508.4), y no entra hasta que se resuelve la habilidad (ruling oficial)."),
		},
		Relacionadas: []string{"ninjutsu"},
	},
	{
		ID: "e118", Tipo: Escenario, Nombre: "Es de día. En mi turno no lanzo nada, pero el rival lanza un instantáneo durante mi turno. ¿Se hace de noche?",
		Secciones: []Seccion{
			solucion("**Sí**, al empezar el turno siguiente."),
			porQue("Solo cuenta si el jugador del turno anterior lanzó algún hechizo; lo que lanzó el rival en ese turno no cuenta (732.2a)."),
		},
		Relacionadas: []string{"dia-y-noche", "diurno-nocturno"},
	},
	{
		ID: "e119", Tipo: Escenario, Nombre: "Mi criatura con un contador de escudo es bloqueada por una con toque mortal. ¿Muere?",
		Secciones: []Seccion{
			solucion("**No.** El daño se previene, se quita el contador de escudo y la criatura sobrevive."),
			porQue("El contador de escudo previene el daño (122.1c), y sin daño el toque mortal no hace nada (702.2b)."),
		},
		Relacionadas: []string{"contador-de-escudo", "toque-mortal"},
	},
	{
		ID: "e120", Tipo: Escenario, Nombre: "Lanzo una criatura con perturbar desde el cementerio y me la contrarrestan. ¿Vuelve al cementerio?",
		Secciones: []Seccion{
			solucion("**No**, se exilia."),
			porQue("Se lanza transformada, con la cara trasera hacia arriba en la pila (702.146a), y esa cara dice que, si fuera a ir a un cementerio desde cualquier parte, se exilia; eso incluye la pila (ruling oficial)."),
		},
		Relacionadas: []string{"perturbar", "contrarrestar"},
	},
	{
		ID: "e121", Tipo: Escenario, Nombre: "Creo un Zombie con descomposición en mi turno. ¿Puede atacar ya?",
		Secciones: []Seccion{
			solucion("**No.** Y si ataca en un turno posterior, se sacrifica al final del combate."),
			porQue("Descomposición no da prisa (302.6, ruling oficial) y hace que se sacrifique después de atacar (702.147a)."),
		},
		Relacionadas: []string{"descomposicion", "mareo-de-invocacion"},
	},
	{
		ID: "e122", Tipo: Escenario, Nombre: "Lanzo un instantáneo con victimizar y sacrifico una criatura. ¿Cuántas veces se dispara mi Hechicería?",
		Secciones: []Seccion{
			solucion("**Dos**: una al lanzarlo y otra al copiarlo."),
			porQue("Hechicería se dispara al lanzar **o copiar** un instantáneo o conjuro (ruling oficial). La copia de victimizar no se lanza, así que no dispara lo que diga solo «cuando lances» (702.153a, ruling oficial)."),
		},
		Relacionadas: []string{"victimizar", "hechiceria"},
	},
	{
		ID: "e123", Tipo: Escenario, Nombre: "Ataco con una criatura con reclutar. ¿Puedo reclutar una criatura con vigilancia que también ataca, o una que acabo de jugar?",
		Secciones: []Seccion{
			solucion("**No** a las dos, salvo que la que acabas de jugar tenga prisa."),
			porQue("La que se gira no puede estar atacando, aunque tenga vigilancia, y tiene que tener prisa o estar bajo tu control desde el principio del turno (702.154a, ruling oficial)."),
		},
		Relacionadas: []string{"reclutar", "vigilancia"},
	},
	{
		ID: "e124", Tipo: Escenario, Nombre: "Incitan a mi criatura. ¿A quién ataca en una partida a dos? ¿Y en Commander?",
		Secciones: []Seccion{
			solucion("A dos, tiene que atacar si puede, y como no hay otro jugador, ataca al rival que la incitó o a uno de sus planeswalkers o batallas. En Commander, tiene que atacar a otro jugador que no la haya incitado, si puede. Si está girada o no puede atacar, no ataca."),
			porQue("Una criatura incitada ataca si puede, y a un jugador que no sea quien la incitó si puede (701.15b). Si no puede atacar a ningún otro jugador, ataca a quien la incitó o a un planeswalker o batalla de un oponente (ruling oficial)."),
		},
		Relacionadas: []string{"incitar"},
	},
	{
		ID: "e125", Tipo: Escenario, Nombre: "El rival devuelve a mi mano una criatura que desenterré. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Se exilia en vez de volver a tu mano."),
			porQue("Desenterrar exilia la criatura si fuera a dejar el campo de batalla por cualquier motivo (702.84a). Si el efecto del rival ya la exilia, la exilia él (ruling oficial)."),
		},
		Relacionadas: []string{"desenterrar"},
	},
	{
		ID: "e126", Tipo: Escenario, Nombre: "En un draft de Strixhaven, una carta me dice «aprende». ¿De dónde saco la Lección?",
		Secciones: []Seccion{
			solucion("De las cartas de tu pool que no metiste en el mazo. También puedes descartar una carta para robar otra, o no hacer nada."),
			porQue("En un draft, «fuera del juego» son las cartas de tu pool (400.11a, ruling oficial). Las tres opciones salen de la regla de aprender (701.48a)."),
		},
		Relacionadas: []string{"aprender", "banquillo"},
	},
	{
		ID: "e127", Tipo: Escenario, Nombre: "Tengo que adentrarme en la mazmorra y no tengo cartas de mazmorra en el mazo. ¿Puedo?",
		Secciones: []Seccion{
			solucion("**Sí.** Las mazmorras no van en el mazo ni en el banquillo: eliges cualquiera, incluso una que ya hayas completado. La de la iniciativa es la excepción: solo se empieza por la iniciativa, al tomarla o en tu mantenimiento si ya la tienes."),
			porQue("Las mazmorras empiezan fuera del juego (309.2), y en Limitado se puede usar cualquiera (ruling oficial). La mazmorra de la iniciativa solo se usa con la iniciativa (727.2, ruling oficial)."),
		},
		Relacionadas: []string{"adentrarse-en-la-mazmorra", "iniciativa"},
	},
	{
		ID: "e128", Tipo: Escenario, Nombre: "Mi cascada exilia una carta con {X} en el coste. ¿Cuánto vale X si la lanzo?",
		Secciones: []Seccion{
			solucion("**0.**"),
			porQue("Al lanzar una carta sin pagar su coste de maná, X solo puede ser 0 (107.3b)."),
		},
		Relacionadas: []string{"cascada"},
	},
	{
		ID: "e129", Tipo: Escenario, Nombre: "Pongo boca arriba mi criatura con metamorfosis. ¿Se dispara su «cuando entre»? ¿Pueden responder?",
		Secciones: []Seccion{
			solucion("**No** a las dos."),
			porQue("Ya estaba en el campo de batalla, así que no «entra» (702.37e), y ponerla boca arriba es una acción especial que no usa la pila (116.2b)."),
		},
		Relacionadas: []string{"metamorfosis", "boca-abajo"},
	},
	{
		ID: "e130", Tipo: Escenario, Nombre: "Descarto un conjuro con demencia en el turno del rival. ¿Puedo lanzarlo?",
		Secciones: []Seccion{
			solucion("**Sí**, pagando su coste de demencia en ese momento. Si no lo haces, va al cementerio."),
			porQue("Demencia lo lanza al resolverse su disparo, sin respetar el momento normal de su tipo (702.35a, ruling oficial)."),
		},
		Relacionadas: []string{"demencia"},
	},
	{
		ID: "e131", Tipo: Escenario, Nombre: "Mi criatura con persistir volvió con un contador -1/-1 y le pongo un contador +1/+1. ¿Puede volver otra vez?",
		Secciones: []Seccion{
			solucion("**Sí.** Los dos contadores se anulan y vuelve a no tener contadores -1/-1."),
			porQue("Si un permanente tiene contadores +1/+1 y -1/-1, se quitan por pares (704.5q), y persistir solo mira si tenía contadores -1/-1 (702.79a, ruling oficial). Con resiliencia pasa lo mismo al revés (702.93a)."),
		},
		Relacionadas: []string{"persistir", "resiliencia"},
	},
	{
		ID: "e132", Tipo: Escenario, Nombre: "Suspendo una criatura. Cuando le quito el último contador, ¿puede atacar ese turno?",
		Secciones: []Seccion{
			solucion("**Sí**, si la lanzas, porque tiene prisa."),
			porQue("Una criatura lanzada con suspender gana prisa (702.62a)."),
		},
		Relacionadas: []string{"suspender", "prisa"},
	},
	{
		ID: "e133", Tipo: Escenario, Nombre: "Lanzo una criatura con mutación sobre la mía y el rival destruye la mía en respuesta. ¿Pierdo la carta?",
		Secciones: []Seccion{
			solucion("**No.** Entra como una criatura normal."),
			porQue("Si el objetivo de un hechizo de mutación es ilegal al resolverse, deja de mutar y entra como un hechizo de criatura normal (702.140b)."),
		},
		Relacionadas: []string{"mutacion"},
	},
	{
		ID: "e134", Tipo: Escenario, Nombre: "¿Una tierra básica nevada da maná para pagar {S}? ¿Y una tierra básica normal?",
		Secciones: []Seccion{
			solucion("La nevada **sí**; la normal **no**."),
			porQue("{S} se paga con maná producido por una fuente nevada (107.4h), y una tierra con el supertipo nevado es un permanente nevado (205.4g)."),
		},
		Relacionadas: []string{"nevado"},
	},
	{
		ID: "e135", Tipo: Escenario, Nombre: "Lanzo una criatura con irrupción. Si el rival la mata antes del paso final, ¿robo carta?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Con irrupción tiene «Cuando esta criatura muera, roba una carta», y eso se dispara muera como muera, no solo al sacrificarla (702.152a, ruling oficial)."),
		},
		Relacionadas: []string{"irrupcion"},
	},
	{
		ID: "e136", Tipo: Escenario, Nombre: "Este turno el rival ha lanzado un hechizo y yo dos. Lanzo uno con tormenta. ¿Cuántas copias hago?",
		Secciones: []Seccion{
			solucion("**Tres**: cuentan los hechizos de todos. Las copias no se lanzan, así que una segunda tormenta en el mismo turno no las cuenta."),
			porQue("Tormenta copia el hechizo una vez por cada otro hechizo lanzado antes en el turno (702.40a), sea de quien sea; las copias no cuentan como lanzadas (ruling oficial)."),
		},
		Relacionadas: []string{"tormenta"},
	},
	{
		ID: "e137", Tipo: Escenario, Nombre: "Mi comandante tiene «Elige un Trasfondo». ¿Puedo ponerle de compañero cualquier legendaria? ¿Cómo va el impuesto de comandante?",
		Secciones: []Seccion{
			solucion("Solo un **encantamiento legendario Trasfondo**. Cada comandante lleva su propio impuesto: lanzar uno no encarece al otro."),
			porQue("«Elige un Trasfondo» solo permite como segundo comandante un encantamiento legendario Trasfondo (702.124k). Los dos comandantes funcionan por separado, salvo para la identidad de color (702.124d, ruling oficial)."),
		},
		Relacionadas: []string{"elegir-un-trasfondo"},
	},
	{
		ID: "e138", Tipo: Escenario, Nombre: "Lanzo una criatura con emerger sacrificando otra y el rival contrarresta el hechizo. ¿Recupero la criatura sacrificada?",
		Secciones: []Seccion{
			solucion("**No.** Pierdes las dos: la sacrificada se queda en el cementerio y la criatura contrarrestada también va a tu cementerio. Si tenía una habilidad de «cuando lances este hechizo», esa sí se resuelve."),
			porQue("Sacrificar es parte del coste y se paga al lanzar el hechizo (702.119c, 601.2h). Contrarrestar quita el hechizo de la pila sin que haga nada y lo pone en el cementerio de su propietario (701.6a), pero el coste ya está pagado. Lo que se contrarresta es el hechizo de criatura: emerger no es una habilidad que vaya a la pila, sino una forma de pagarlo (702.119a). Lo que se dispara al lanzar se resuelve aunque contrarresten el hechizo (ruling oficial)."),
		},
		Relacionadas: []string{"emerger", "contrarrestar", "sacrificar"},
	},
	// --- Tanda 6 (v1.27.0): mesa avanzada, Commander y mecánicas de 2019-2020 ---
	{
		ID: "e139", Tipo: Escenario, Nombre: "Le robo al rival una criatura que lleva su Equipo. ¿Quién controla el Equipo? ¿Mi criatura sigue teniendo el bonus?",
		Secciones: []Seccion{
			solucion("El Equipo sigue siendo **suyo**. Tu criatura conserva el bonus mientras siga equipada, pero solo él puede moverlo con equipar. Con un Aura pasa lo mismo."),
			porQue("Controlar la criatura no cambia quién controla el Equipo (301.5d) ni el Aura (303.4e), y solo su controlador puede activar sus habilidades (301.5d)."),
		},
		Relacionadas: []string{"equipar", "encantar"},
	},
	{
		ID: "e140", Tipo: Escenario, Nombre: "Copio un hechizo con {X}. ¿Qué X tiene la copia? ¿Puedo cambiarle el objetivo?",
		Secciones: []Seccion{
			solucion("La **misma X**. El objetivo solo lo puedes cambiar si el efecto que copia lo dice."),
			porQue("Una copia de un hechizo copia también las decisiones tomadas al lanzarlo: modos, objetivos, el valor de X… (707.10). Elegir nuevos objetivos solo se puede si el efecto lo permite (707.10c)."),
		},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "e141", Tipo: Escenario, Nombre: "Copio un hechizo de criatura. ¿Qué pasa con la copia? ¿Dispara lo de «siempre que crees una ficha»?",
		Secciones: []Seccion{
			solucion("Al resolverse se convierte en una **ficha** de esa criatura, pero **no** cuenta como «crear» una ficha."),
			porQue("La copia de un hechizo de permanente pasa a ser una ficha al resolverse (707.10f), y esa ficha no se considera creada (608.3f)."),
		},
		Relacionadas: []string{"ficha", "crear"},
	},
	{
		ID: "e142", Tipo: Escenario, Nombre: "Mi criatura con vínculo vital ataca y el rival previene todo el daño. ¿Gano vidas?",
		Secciones: []Seccion{
			solucion("**No.**"),
			porQue("El daño prevenido no se hace (615.1a), y vínculo vital da vidas por el daño que se hace (702.15b)."),
		},
		Relacionadas: []string{"vinculo-vital"},
	},
	{
		ID: "e143", Tipo: Escenario, Nombre: "Dos efectos quieren cambiar lo que le pasa a mi criatura (por ejemplo, dos «si fuera a morir, en vez de eso…»). ¿Cuál se aplica?",
		Secciones: []Seccion{
			solucion("Eliges tú, porque controlas la criatura. Aplicas uno y, si el otro aún tiene sentido, después el otro."),
			porQue("Cuando varios efectos de reemplazo afectan a lo mismo, elige el controlador de lo afectado (616.1, 616.1e), y se repite hasta que no quede ninguno que aplicar (616.1f)."),
		},
		Relacionadas: []string{"morir", "efectos-de-reemplazo"},
	},
	{
		ID: "e144", Tipo: Escenario, Nombre: "Intercambio la fuerza y la resistencia de mi 2/5, que tiene un contador +1/+1. ¿Cuánto mide? ¿Y si después le doy +2/+0?",
		Secciones: []Seccion{
			solucion("**6/3.** Si después le das +2/+0, queda **6/5**: el +2/+0 se suma antes de intercambiar."),
			porQue("Los intercambios se aplican después de los efectos que suman o restan, contadores incluidos (613.4c, 613.4d)."),
		},
		Relacionadas: []string{"duplicar", "capas"},
	},
	{
		ID: "e145", Tipo: Escenario, Nombre: "El rival ataca a mi planeswalker. ¿Puedo bloquear? ¿Qué le pasa si recibe daño?",
		Secciones: []Seccion{
			solucion("**Sí** puedes bloquear, como si te atacara a ti. Cada punto de daño le quita un contador de lealtad, y con 0 va al cementerio."),
			porQue("Quien controla el planeswalker atacado puede bloquear a sus atacantes (509.1a). El daño le quita lealtad (306.8), y con lealtad 0 va al cementerio (306.9)."),
		},
		Relacionadas: []string{"planeswalker"},
	},
	{
		ID: "e146", Tipo: Escenario, Nombre: "¿Puedo usar dos habilidades de lealtad del mismo planeswalker en un turno? ¿Y en el turno del rival?",
		Secciones: []Seccion{
			solucion("**No** a las dos: normalmente una por turno, en tu fase principal y con la pila vacía, salvo que una carta diga lo contrario. Con dos planeswalkers distintos, una de cada uno."),
			porQue("Las habilidades de lealtad tienen esa restricción para cada permanente (606.3)."),
		},
		Relacionadas: []string{"planeswalker"},
	},
	{
		ID: "e147", Tipo: Escenario, Nombre: "Muere mi comandante. ¿Vuelve a la zona de mando? ¿Y si lo exilian o lo devuelven a mi mano?",
		Secciones: []Seccion{
			solucion("Si muere o lo exilian, **puedes** devolverlo a la zona de mando; si no lo haces en ese momento, ya no. Si fuera a ir a tu mano o a tu biblioteca, puedes mandarlo a la zona de mando en su lugar."),
			porQue("Desde el cementerio y el exilio es una acción basada en el estado (903.9a); desde la mano y la biblioteca, un efecto de reemplazo (903.9b)."),
		},
		Relacionadas: []string{"volver-a-la-zona-de-mando", "comandante"},
	},
	{
		ID: "e148", Tipo: Escenario, Nombre: "Lanzo mi comandante desde la zona de mando por tercera vez. ¿Cuánto pago?",
		Secciones: []Seccion{
			solucion("Su coste más **{4}**. Las veces que lo lanzaste desde la mano no cuentan."),
			porQue("Cuesta {2} más por cada vez anterior que lo lanzaste desde la zona de mando en la partida (903.8)."),
		},
		Relacionadas: []string{"impuesto-de-comandante"},
	},
	{
		ID: "e149", Tipo: Escenario, Nombre: "El comandante del rival me ha hecho 15 de daño de combate y 10 con su habilidad. ¿He perdido por daño de comandante?",
		Secciones: []Seccion{
			solucion("**No.** Solo cuentan los 15 de combate; a los 21 de combate del mismo comandante, sí. Las vidas van aparte: de 40, te quedan 15."),
			porQue("Pierde quien recibe 21 o más puntos de daño **de combate** del mismo comandante (903.10a, 704.6c). En Commander se empieza con 40 vidas (903.7)."),
		},
		Relacionadas: []string{"dano-de-comandante"},
	},
	{
		ID: "e150", Tipo: Escenario, Nombre: "Mi comandante es verde. ¿Puedo meter una carta verde que tiene {R} en su texto? ¿Y una con {R/G}?",
		Secciones: []Seccion{
			solucion("**No** a las dos: las dos tienen el rojo en su identidad de color. El texto recordatorio entre paréntesis, en cambio, no cuenta."),
			porQue("La identidad de color incluye los símbolos de maná del texto y los dos colores de un híbrido (903.4), y todos deben estar en la del comandante (903.5c). El texto recordatorio se ignora (903.4c)."),
		},
		Relacionadas: []string{"identidad-de-color", "mazo-de-commander"},
	},
	{
		ID: "e151", Tipo: Escenario, Nombre: "En Commander ataco a dos jugadores a la vez. ¿Puede uno bloquear a la criatura que ataca al otro?",
		Secciones: []Seccion{
			solucion("**No.** Cada uno solo bloquea a las criaturas que le atacan a él o a sus planeswalkers."),
			porQue("En multijugador, un jugador defensor solo puede bloquear a las criaturas que le atacan a él, a sus planeswalkers o a sus batallas (802.4a)."),
		},
		Relacionadas: []string{"partida-multijugador"},
	},
	{
		ID: "e152", Tipo: Escenario, Nombre: "En Commander un jugador pierde. Yo controlaba una criatura suya y él una mía. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("La suya sale de la partida. La tuya vuelve a tu control."),
			porQue("Al abandonar la partida, todo lo suyo sale de ella y terminan los efectos que le daban el control de algo (800.4a)."),
		},
		Relacionadas: []string{"abandonar-la-partida"},
	},
	{
		ID: "e153", Tipo: Escenario, Nombre: "En una partida de Commander a cuatro, hago mulligan. ¿Cuántas cartas pongo en el fondo?",
		Secciones: []Seccion{
			solucion("El primer mulligan es gratis: robas siete y no pones ninguna. En el segundo pones 1 en el fondo, en el tercero 2, y así sucesivamente."),
			porQue("En multijugador el primer mulligan no cuenta para las cartas que se ponen en el fondo (103.5c)."),
		},
		Relacionadas: []string{"partida-multijugador", "mulligan"},
	},
	{
		ID: "e154", Tipo: Escenario, Nombre: "Soy el monarca. ¿Cómo me lo quitan? ¿Robo si me lo quitan con el robo de mi paso final ya en la pila?",
		Secciones: []Seccion{
			solucion("Te lo quita quien te haga daño de combate con una criatura, o cualquier jugador al que una carta convierta en monarca. Si el robo de tu paso final ya estaba en la pila, robas igualmente."),
			porQue("El monarca roba al comienzo de su paso final, y quien le hace daño de combate con una criatura pasa a ser el monarca (726.2); y cuando alguien se convierte en monarca, el anterior deja de serlo (726.3). El robo ya disparado se resuelve (ruling oficial)."),
		},
		Relacionadas: []string{"monarca"},
	},
	{
		ID: "e155", Tipo: Escenario, Nombre: "Hacemos un Commander Draft. ¿Cuántas cartas cojo de cada sobre y de cuántas cartas es el mazo?",
		Secciones: []Seccion{
			solucion("**Dos** cada vez, y el mazo es de **60 o más**, pudiendo repetir cartas de tu pool."),
			porQue("En cada ronda se cogen dos cartas (903.13b), y el mazo es de al menos 60 sin máximo, con las copias que tengas (903.13f)."),
		},
		Relacionadas: []string{"commander-draft"},
	},
	{
		ID: "e156", Tipo: Escenario, Nombre: "¿Cómo uso a mi compañero? ¿Puedo traerlo varias veces?",
		Secciones: []Seccion{
			solucion("Lo muestras antes de empezar, si tu mazo cumple su condición. Una sola vez por partida, en tu fase principal con la pila vacía, pagas {3} y lo pones en tu mano; luego se lanza con normalidad."),
			porQue("La condición se comprueba antes de la partida (103.2b), y ponerlo en la mano es una acción especial de una sola vez (702.139a, 116.2g)."),
		},
		Relacionadas: []string{"companero"},
	},
	{
		ID: "e157", Tipo: Escenario, Nombre: "Mi criatura con insurgencia entra. ¿Puede el rival responder a mi elección entre el contador y la prisa?",
		Secciones: []Seccion{
			solucion("**No.** Y si eliges prisa, la conserva para siempre."),
			porQue("La elección se hace al entrar, sin usar la pila (702.136a, ruling oficial)."),
		},
		Relacionadas: []string{"insurgencia"},
	},
	{
		ID: "e158", Tipo: Escenario, Nombre: "El rival perdió 1 vida este turno y luego ganó 2. ¿Puedo pagar el coste de espectáculo?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Solo importa que perdiera vidas este turno, no cuántas tiene ahora (702.137a, ruling oficial)."),
		},
		Relacionadas: []string{"espectaculo"},
	},
	{
		ID: "e159", Tipo: Escenario, Nombre: "Mi criatura con ultratumba bloquea y muere. ¿Pueden sus Espíritus bloquear en ese combate?",
		Secciones: []Seccion{
			solucion("**No.** Llegan cuando los bloqueos ya están declarados."),
			porQue("Todas las bloqueadoras se declaran a la vez (702.135a, ruling oficial)."),
		},
		Relacionadas: []string{"ultratumba"},
	},
	{
		ID: "e160", Tipo: Escenario, Nombre: "Uso replicar en una partida a dos. ¿Cuántas fichas creo y qué hacen?",
		Secciones: []Seccion{
			solucion("**Una**, con prisa, que tiene que atacar al rival este turno si puede y se sacrifica al comienzo del paso final."),
			porQue("Se crea una ficha por cada oponente (702.141a)."),
		},
		Relacionadas: []string{"replicar"},
	},
	{
		ID: "e161", Tipo: Escenario, Nombre: "Lanzo un hechizo con tesón usando un Tesoro para uno de los tres manás blancos. ¿Cuenta?",
		Secciones: []Seccion{
			solucion("**Sí**, si sacas maná blanco del Tesoro. Lo que importa es de qué color es el maná que gastas."),
			porQue("Tesón mira el maná que se gastó de verdad (ruling oficial), y el Tesoro agrega un maná del color que elijas (111.10a)."),
		},
		Relacionadas: []string{"teson", "tesoro"},
	},
	{
		ID: "e162", Tipo: Escenario, Nombre: "Juego una criatura encantamiento. ¿Se dispara constelación?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Un objeto con varios tipos de carta es todos ellos a la vez (300.2), así que es un encantamiento que entra bajo tu control (ruling oficial)."),
		},
		Relacionadas: []string{"constelacion"},
	},
	{
		ID: "e163", Tipo: Escenario, Nombre: "Copio un instantáneo con adenda que lancé en mi fase principal. ¿La copia tiene el extra?",
		Secciones: []Seccion{
			solucion("**No.** El original sí."),
			porQue("Una copia no se lanza (707.10), y adenda pide haber lanzado el hechizo en tu fase principal (ruling oficial)."),
		},
		Relacionadas: []string{"adenda"},
	},
	{
		ID: "e164", Tipo: Escenario, Nombre: "Controlo un Clérigo y un Clérigo Hechicero. ¿Cuántas criaturas hay en mi grupo?",
		Secciones: []Seccion{
			solucion("**Dos.**"),
			porQue("Cada criatura cuenta una sola vez y se cuenta de la forma que dé el número más alto (700.8b, ruling oficial)."),
		},
		Relacionadas: []string{"grupo"},
	},
	{
		ID: "e165", Tipo: Escenario, Nombre: "¿Cuenta para mi devoción al rojo un permanente con {R/G} en su coste? ¿Y mi Aura sobre una criatura del rival?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos."),
			porQue("Un símbolo híbrido es un símbolo de maná de color que cuenta para sus dos colores (107.4e, ruling oficial), y la devoción mira los permanentes que controlas, también un Aura sobre algo del rival (700.5)."),
		},
		Relacionadas: []string{"devocion"},
	},
	{
		ID: "e166", Tipo: Escenario, Nombre: "Juego la cara de tierra de una carta modal de dos caras. ¿Es mi tierra del turno?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("Jugar su cara de tierra es jugar una tierra (712.9), y normalmente solo puedes jugar una por turno (305.2)."),
		},
		Relacionadas: []string{"carta-modal-de-dos-caras"},
	},
	{
		ID: "e167", Tipo: Escenario, Nombre: "Prolifero sobre mi criatura, que tiene un contador de volar. ¿Sirve de algo?",
		Secciones: []Seccion{
			solucion("Tendrá dos contadores de volar, pero eso no le da nada nuevo."),
			porQue("Proliferar añade un contador de cada tipo que ya tiene (701.34a), y tener vuela dos veces no suma nada (702.9c)."),
		},
		Relacionadas: []string{"contador-de-habilidad", "proliferar"},
	},
	{
		ID: "e168", Tipo: Escenario, Nombre: "Juego un planeswalker. ¿Puedo usar ya una habilidad de lealtad? ¿Y atacar a los planeswalkers del rival?",
		Secciones: []Seccion{
			solucion("La habilidad, **sí**: no le afecta el mareo de invocación. Y sí, tus criaturas pueden atacar a los planeswalkers del rival."),
			porQue("El mareo de invocación solo impide atacar y activar habilidades con el símbolo de girar o de enderezar (302.6), y las de lealtad tienen sus propias reglas (606.3). Los planeswalkers se pueden atacar (306.6)."),
		},
		Relacionadas: []string{"planeswalker", "mareo-de-invocacion"},
	},
	// --- Tanda 7 (v1.28.0): colecciones de 2017-2018, clásicas de cubo y Commander ---
	{
		ID: "e169", Tipo: Escenario, Nombre: "¿Puedo espolear a mi criatura después de declarar bloqueos?",
		Secciones: []Seccion{
			solucion("**No**: se decide al declararla atacante. Con vigilancia sigues obteniendo lo que dé espolearla; lo único que no suele hacer nada es la parte de no enderezarse, porque ya estará enderezada."),
			porQue("Espolear «en cuanto ataque» es un coste opcional de atacar (701.43d), que se elige al declarar atacantes (508.1g, ruling oficial). Lo que se dispara «cuando lo hagas» funciona igualmente (701.43d). Si la criatura ya está enderezada en tu paso de enderezar, la parte de no enderezarse termina sin hacer nada (ruling oficial)."),
		},
		Relacionadas: []string{"espolear", "vigilancia"},
	},
	{
		ID: "e170", Tipo: Escenario, Nombre: "Tengo una carta partida con secuela. ¿Puedo lanzar la mitad de secuela desde la mano?",
		Secciones: []Seccion{
			solucion("**No**, solo desde el cementerio. Lo normal es lanzar la otra mitad desde la mano y, cuando la carta esté en el cementerio, la de secuela, que después se exilia."),
			porQue("La mitad con secuela solo se puede lanzar desde un cementerio, y así lanzada se exilia al salir de la pila (702.127a)."),
		},
		Relacionadas: []string{"secuela", "carta-partida"},
	},
	{
		ID: "e171", Tipo: Escenario, Nombre: "Un efecto me deja buscar una carta de valor de maná 4 o menos. ¿Puedo coger una carta partida cuyas mitades cuestan 2 y 3?",
		Secciones: []Seccion{
			solucion("**No**: en la biblioteca su valor de maná es 5, la suma de las dos mitades."),
			porQue("Fuera de la pila, una carta partida tiene las dos mitades a la vez, y su valor de maná sale de los dos costes juntos (709.4, 709.4b, ruling oficial)."),
		},
		Relacionadas: []string{"carta-partida"},
	},
	{
		ID: "e172", Tipo: Escenario, Nombre: "Controlo 10 permanentes contando tierras y fichas, pero nada con ascender. ¿Tengo la bendición de la ciudad?",
		Secciones: []Seccion{
			solucion("**No**: hace falta un permanente con ascender en juego, o resolver un hechizo que lo tenga. Cuando por fin la consigues, ya no la pierdes."),
			porQue("La bendición la da la habilidad de ascender (702.131a, 702.131b), no tener diez permanentes sin más (ruling oficial). Una vez obtenida, dura el resto de la partida (702.131b)."),
		},
		Relacionadas: []string{"ascender"},
	},
	{
		ID: "e173", Tipo: Escenario, Nombre: "Giro un artefacto para sacar maná y lanzo un hechizo con improvisar. ¿Puedo girarlo otra vez para improvisar?",
		Secciones: []Seccion{
			solucion("**No**: ya está girado. Y con improvisar solo pagas maná genérico."),
			porQue("Improvisar gira artefactos **enderezados** para pagar maná genérico (702.126a), y no paga maná de color (ruling oficial)."),
		},
		Relacionadas: []string{"improvisar"},
	},
	{
		ID: "e174", Tipo: Escenario, Nombre: "Embalsamo una criatura que tenía una habilidad de «cuando entre». ¿Se dispara en la ficha?",
		Secciones: []Seccion{
			solucion("**Sí.**"),
			porQue("La ficha es una copia de la carta (702.128a), con sus habilidades, y entra en el campo de batalla, así que sus «cuando entre» se disparan (603.6a, ruling oficial)."),
		},
		Relacionadas: []string{"embalsamar", "ficha"},
	},
	{
		ID: "e175", Tipo: Escenario, Nombre: "Ataco con dos criaturas 3/3 con mentor y una 2/2. ¿Puede la 2/2 recibir los dos contadores?",
		Secciones: []Seccion{
			solucion("**No.** Tras el primero es una 3/3 y ya no tiene menos fuerza, así que el segundo no hace nada."),
			porQue("Mentor pone el contador sobre una atacante con menos fuerza (702.134a), y eso se vuelve a comprobar al resolverse (ruling oficial)."),
		},
		Relacionadas: []string{"mentor"},
	},
	{
		ID: "e176", Tipo: Escenario, Nombre: "¿Puedo recargar un conjuro en el turno del rival?",
		Secciones: []Seccion{
			solucion("**No**: respeta el momento normal de su tipo."),
			porQue("Recargar solo te deja lanzarlo desde el cementerio (702.133a); cuándo, lo marca su tipo (117.1a, ruling oficial)."),
		},
		Relacionadas: []string{"recargar"},
	},
	{
		ID: "e177", Tipo: Escenario, Nombre: "Bloqueo con dos criaturas a una con afligir 2. ¿Cuántas vidas pierdo?",
		Secciones: []Seccion{
			solucion("**2**: se dispara una sola vez. Y las pierdes antes del daño de combate."),
			porQue("Afligir se dispara cuando la criatura queda bloqueada (702.130a), una vez aunque la bloqueen varias, y es pérdida de vidas, no daño (ruling oficial)."),
		},
		Relacionadas: []string{"afligir"},
	},
	{
		ID: "e178", Tipo: Escenario, Nombre: "Sacrifico una Pista en mi turno. ¿Se cumple revuelta?",
		Secciones: []Seccion{
			solucion("**Sí**: vale cualquier permanente tuyo que haya dejado el campo de batalla, también una ficha."),
			porQue("Revuelta no tiene reglas propias (207.2c): mira si un permanente que controlabas dejó el campo de batalla este turno, por el motivo que sea (ruling oficial)."),
		},
		Relacionadas: []string{"revuelta", "investigar"},
	},
	{
		ID: "e179", Tipo: Escenario, Nombre: "Mi criatura con enfurecer es bloqueada por dos criaturas. ¿Cuántas veces se dispara?",
		Secciones: []Seccion{
			solucion("**Una**: el daño de combate se hace todo a la vez. Y si muere, se dispara igualmente. La excepción es que alguna bloqueadora tenga daña primero o daña dos veces: entonces hay dos pasos de daño y puede dispararse dos veces."),
			porQue("Todo el daño de un paso de combate se hace al mismo tiempo (510.2), y varias fuentes a la vez disparan enfurecer una sola vez (ruling oficial). Con daña primero hay un segundo paso de daño (510.4)."),
		},
		Relacionadas: []string{"enfurecer"},
	},
	{
		ID: "e180", Tipo: Escenario, Nombre: "¿Puedo lanzar un conjuro legendario si solo controlo un artefacto legendario?",
		Secciones: []Seccion{
			solucion("**No**: hace falta una criatura o un planeswalker legendarios."),
			porQue("Un instantáneo o un conjuro legendario solo se puede lanzar si controlas una criatura o un planeswalker legendarios (205.4e)."),
		},
		Relacionadas: []string{"historico"},
	},
	{
		ID: "e181", Tipo: Escenario, Nombre: "Juego una criatura con «Camarada de …» fuera de Commander. ¿Sirve de algo?",
		Secciones: []Seccion{
			solucion("**Sí**: al entrar, un jugador objetivo puede buscar la otra carta en su biblioteca. Puedes elegirte a ti o a otro jugador."),
			porQue("Además de la regla de Commander, «Camarada de» tiene una habilidad disparada de entrar que funciona en cualquier partida (702.124j, ruling oficial)."),
		},
		Relacionadas: []string{"camarada-de"},
	},
	{
		ID: "e182", Tipo: Escenario, Nombre: "Me contrarrestan un hechizo al que le pagué recuperar. ¿Vuelve a mi mano?",
		Secciones: []Seccion{
			solucion("**No**: va al cementerio. Solo vuelve si se resuelve."),
			porQue("Recuperar devuelve el hechizo a tu mano en vez de al cementerio **al resolverse** (702.27a), y uno contrarrestado no se resuelve (701.6a)."),
		},
		Relacionadas: []string{"recuperar", "contrarrestar"},
	},
	{
		ID: "e183", Tipo: Escenario, Nombre: "Le robo al rival una criatura con eco. ¿Tengo que pagarlo?",
		Secciones: []Seccion{
			solucion("**Sí**, en tu siguiente mantenimiento, o se sacrifica."),
			porQue("Eco se dispara si el permanente pasó a estar bajo tu control desde tu último mantenimiento (702.30a), y eso incluye ganar su control (ruling oficial)."),
		},
		Relacionadas: []string{"eco"},
	},
	{
		ID: "e184", Tipo: Escenario, Nombre: "Me quedan 2 cartas en la biblioteca y tengo una carta con dragar 3 en el cementerio. ¿Puedo usarla?",
		Secciones: []Seccion{
			solucion("**No**: hacen falta al menos 3 cartas en la biblioteca."),
			porQue("Con menos cartas que el número de dragar, no se puede usar (702.52a, 702.52b)."),
		},
		Relacionadas: []string{"dragar"},
	},
	{
		ID: "e185", Tipo: Escenario, Nombre: "Tengo una 2/2 con evolucionar y entra una 1/3. ¿Evoluciona?",
		Secciones: []Seccion{
			solucion("**Sí**, porque tiene más resistencia."),
			porQue("Basta con que la fuerza **o** la resistencia sea mayor (702.100a), comparando fuerza con fuerza y resistencia con resistencia (ruling oficial)."),
		},
		Relacionadas: []string{"evolucionar"},
	},
	{
		ID: "e186", Tipo: Escenario, Nombre: "Mi criatura con infectar y vínculo vital golpea al rival. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("El rival recibe contadores de veneno en vez de perder vidas, y tú **sí** ganas vidas."),
			porQue("El daño de infectar a un jugador da contadores de veneno (702.90b), pero sigue siendo daño, así que vínculo vital funciona (702.15b, ruling oficial)."),
		},
		Relacionadas: []string{"infectar", "vinculo-vital"},
	},
	{
		ID: "e187", Tipo: Escenario, Nombre: "El rival ataca con aniquilador 2. ¿Elijo yo qué sacrifico? ¿Puedo bloquear antes de sacrificar?",
		Secciones: []Seccion{
			solucion("Eliges tú qué sacrificas. Pero se sacrifica **antes** de declarar bloqueos, así que lo que sacrifiques ya no podrá bloquear."),
			porQue("Aniquilador se dispara al atacar y te hace sacrificar N permanentes (702.86a); se resuelve en el paso de declarar atacantes, antes de los bloqueos (ruling oficial)."),
		},
		Relacionadas: []string{"aniquilador", "sacrificar"},
	},
	{
		ID: "e188", Tipo: Escenario, Nombre: "Tengo dos permanentes con exaltado y ataco con una sola criatura. ¿Cuánto recibe?",
		Secciones: []Seccion{
			solucion("**+2/+2**: cada exaltado se dispara por separado."),
			porQue("Exaltado se dispara cuando una criatura tuya ataca sola (702.83a), y la habilidad de cada permanente se dispara por su cuenta (603.2)."),
		},
		Relacionadas: []string{"exaltado"},
	},
	{
		ID: "e189", Tipo: Escenario, Nombre: "¿Puedo lanzar un Aura sobre mi propia criatura con velo?",
		Secciones: []Seccion{
			solucion("**No**: velo impide ser objetivo de cualquier hechizo o habilidad, también de los tuyos. Pero si un efecto pone el Aura en el campo de batalla sin lanzarla, sí puedes anexarla."),
			porQue("Velo impide ser objetivo de cualquiera (702.18a), y un hechizo de Aura siempre hace objetivo (115.1b). Con antimaleficio sí podrías, porque solo protege de los rivales (702.11b). Un Aura que entra sin lanzarse no hace objetivo (303.4f, ruling oficial)."),
		},
		Relacionadas: []string{"velo", "antimaleficio", "encantar"},
	},
	{
		ID: "e190", Tipo: Escenario, Nombre: "Una criatura roja con intimidar ataca. ¿Puedo bloquearla con una criatura roja y verde? ¿Y con una criatura artefacto azul?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: la roja y verde comparte el rojo, y una criatura artefacto siempre puede."),
			porQue("Con intimidar solo la bloquean criaturas artefacto o que compartan un color con ella (702.13b)."),
		},
		Relacionadas: []string{"intimidar"},
	},
	{
		ID: "e191", Tipo: Escenario, Nombre: "Muevo el Equipo con arma viviente a otra criatura. ¿Qué le pasa al Germen?",
		Secciones: []Seccion{
			solucion("Vuelve a ser 0/0 y muere, salvo que otro efecto le dé resistencia."),
			porQue("El Germen es una ficha 0/0 (702.92a), y una criatura con resistencia 0 o menos va al cementerio (704.5f, ruling oficial)."),
		},
		Relacionadas: []string{"arma-viviente", "equipar"},
	},
	{
		ID: "e192", Tipo: Escenario, Nombre: "Copio mi hechizo con rebote. ¿Rebota también la copia?",
		Secciones: []Seccion{
			solucion("**No.** El original sí, si lo lanzaste desde la mano y se resuelve."),
			porQue("Rebote solo funciona con un hechizo lanzado desde tu mano (702.88a), y una copia no se lanza (707.10, ruling oficial)."),
		},
		Relacionadas: []string{"rebote"},
	},
	{
		ID: "e193", Tipo: Escenario, Nombre: "Lanzo un hechizo con sobrecarga. ¿Afecta a un permanente del rival con antimaleficio?",
		Secciones: []Seccion{
			solucion("**Sí**: con sobrecarga no hace objetivo."),
			porQue("Pagando la sobrecarga, el hechizo no tiene objetivos y puede afectar a lo que no podría elegir como objetivo (702.96b, ruling oficial)."),
		},
		Relacionadas: []string{"sobrecarga", "antimaleficio"},
	},
	{
		ID: "e194", Tipo: Escenario, Nombre: "Mi criatura con fabricar 2 muere en respuesta a la habilidad. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Creas los dos Servos."),
			porQue("Fabricar se resuelve aunque la criatura ya no esté (113.7a); si no puedes poner los contadores, creas las fichas (702.123a, ruling oficial)."),
		},
		Relacionadas: []string{"fabricar"},
	},
	{
		ID: "e195", Tipo: Escenario, Nombre: "Mi criatura cruza islas. El rival controla una tierra no básica con el tipo Isla. ¿Puede bloquearme?",
		Secciones: []Seccion{
			solucion("**No**: basta con que controle una tierra con el tipo Isla."),
			porQue("Cruzar islas impide el bloqueo si el jugador defensor controla una tierra con ese tipo, sea básica o no (702.14c)."),
		},
		Relacionadas: []string{"cruza-tierra"},
	},
	{
		ID: "e196", Tipo: Escenario, Nombre: "Copio a mi comandante con un Clon. ¿La copia es mi comandante?",
		Secciones: []Seccion{
			solucion("**No.** Su daño no cuenta para los 21 y, si muere, no va a la zona de mando."),
			porQue("Ser comandante es algo de la carta, no una característica (903.3), y una copia solo toma las características copiables (707.2)."),
		},
		Relacionadas: []string{"comandante"},
	},
	{
		ID: "e197", Tipo: Escenario, Nombre: "Me exilian el comandante «hasta que» un permanente del rival deje el campo de batalla. ¿Lo mando a la zona de mando?",
		Secciones: []Seccion{
			solucion("Puedes, pero entonces **ya no vuelve** cuando ese permanente se vaya. Si lo dejas en el exilio, volverá entonces, pero ya no podrás pasarlo a la zona de mando más tarde."),
			porQue("Solo puedes moverlo justo después de que llegue al exilio (903.9a). El efecto devuelve la carta exiliada con él (610.3), y si la cambias de zona ya es otro objeto que no tiene nada que ver con ese efecto (400.7)."),
		},
		Relacionadas: []string{"volver-a-la-zona-de-mando", "exiliar"},
	},
	{
		ID: "e198", Tipo: Escenario, Nombre: "El rival me roba el comandante y me ataca con él. ¿Cuenta para los 21 de daño de comandante?",
		Secciones: []Seccion{
			solucion("**Sí**: cuenta el daño de combate de ese comandante, lo controle quien lo controle."),
			porQue("Se pierde con 21 puntos de daño de combate del mismo comandante (903.10a), y sigue siendo un comandante aunque cambie de controlador (903.3)."),
		},
		Relacionadas: []string{"dano-de-comandante"},
	},
	{
		ID: "e199", Tipo: Escenario, Nombre: "El comandante del rival tiene infectar y me hace daño de combate. ¿Cuenta como daño de comandante?",
		Secciones: []Seccion{
			solucion("**Sí**, porque es daño de combate, aunque te dé contadores de veneno en vez de quitarte vidas. Normalmente perderás antes por los 10 venenos."),
			porQue("Cuenta el daño de combate del comandante (903.10a), y el de infectar sigue siendo daño (702.90b). Con 10 venenos se pierde (704.5c)."),
		},
		Relacionadas: []string{"dano-de-comandante", "infectar"},
	},
	{
		ID: "e200", Tipo: Escenario, Nombre: "Mi comandante ha vuelto a mi mano y lo lanzo desde ahí. ¿Pago impuesto?",
		Secciones: []Seccion{
			solucion("**No**: solo se paga al lanzarlo desde la zona de mando, y esta vez tampoco sube."),
			porQue("El impuesto se aplica a los lanzamientos desde la zona de mando y cuenta solo esos (903.8)."),
		},
		Relacionadas: []string{"impuesto-de-comandante"},
	},
	{
		ID: "e201", Tipo: Escenario, Nombre: "Una carta dice «cada jugador vota». ¿Voto yo también? ¿Podemos responder sabiendo el resultado?",
		Secciones: []Seccion{
			solucion("**Sí** votas, por orden de turno empezando por quien diga la carta. Y no se puede responder: se vota al resolverse."),
			porQue("Votan todos los jugadores en orden (701.38a), y la votación ocurre al resolverse el hechizo o la habilidad (ruling oficial)."),
		},
		Relacionadas: []string{"votar"},
	},
	{
		ID: "e202", Tipo: Escenario, Nombre: "Lanzo una oferta tentadora y aceptan dos oponentes. ¿Cuántas veces consigo el efecto?",
		Secciones: []Seccion{
			solucion("**Tres**: la tuya, más una por cada oponente que aceptó."),
			porQue("Oferta tentadora no tiene reglas propias (207.2c): tras los oponentes, el efecto se repite para ti tantas veces como oponentes aceptaron (ruling oficial)."),
		},
		Relacionadas: []string{"oferta-tentadora"},
	},
	{
		ID: "e203", Tipo: Escenario, Nombre: "¿Funciona la eminencia de mi comandante si aún no lo he lanzado?",
		Secciones: []Seccion{
			solucion("**Sí**: funciona desde la zona de mando, porque así lo dice la carta."),
			porQue("Una habilidad que dice en qué zonas funciona, funciona desde ellas (113.6b)."),
		},
		Relacionadas: []string{"eminencia", "comandante"},
	},
	{
		ID: "e204", Tipo: Escenario, Nombre: "Se dispara mi teniente, pero el rival me ha robado el comandante. ¿Consigo el efecto?",
		Secciones: []Seccion{
			solucion("**No**: tienes que controlar a tu comandante cuando se resuelve."),
			porQue("Teniente no tiene reglas propias (207.2c). En una habilidad disparada con «si», la condición se comprueba al dispararse y otra vez al resolverse (603.4, ruling oficial)."),
		},
		Relacionadas: []string{"teniente", "comandante"},
	},
	{
		ID: "e205", Tipo: Escenario, Nombre: "Ataco a tres oponentes, a cada uno con una criatura. ¿Cuánto recibe mi criatura con reyerta?",
		Secciones: []Seccion{
			solucion("**+3/+3**: cuenta oponentes atacados, no criaturas."),
			porQue("Reyerta da +1/+1 por cada oponente al que atacaste en ese combate (702.121a, ruling oficial)."),
		},
		Relacionadas: []string{"reyerta", "partida-multijugador"},
	},
	{
		ID: "e206", Tipo: Escenario, Nombre: "En Gigante de dos cabezas, ¿cuántas vidas y venenos tiene cada equipo? ¿Mi compañero puede bloquear a una criatura que me ataca a mí?",
		Secciones: []Seccion{
			solucion("**30 vidas** compartidas, y se pierde con **15 venenos**. Y **sí**: el equipo bloquea a cualquier criatura que ataque a alguno de los dos."),
			porQue("Cada equipo comparte 30 vidas (810.4) y pierde con 15 contadores de veneno (810.8d). Las criaturas del equipo defensor pueden bloquear a las que atacan a cualquiera de sus jugadores (805.10d)."),
		},
		Relacionadas: []string{"gigante-de-dos-cabezas"},
	},
	{
		ID: "e207", Tipo: Escenario, Nombre: "En Gigante de dos cabezas, mi compañero pierde por un efecto. ¿Sigo jugando?",
		Secciones: []Seccion{
			solucion("**No**: si pierde un jugador, pierde todo el equipo."),
			porQue("En Gigante de dos cabezas se gana y se pierde en equipo (810.8a)."),
		},
		Relacionadas: []string{"gigante-de-dos-cabezas"},
	},
	{
		ID: "e208", Tipo: Escenario, Nombre: "En Planechase, ¿cuánto cuesta tirar el dado planar?",
		Secciones: []Seccion{
			solucion("La primera vez en el turno, nada; después, un maná más cada vez. Solo en tu fase principal y con la pila vacía."),
			porQue("Tirar el dado cuesta tantos manás como veces lo tiraste antes en ese turno (901.9)."),
		},
		Relacionadas: []string{"planechase"},
	},
	{
		ID: "e209", Tipo: Escenario, Nombre: "En Archenemy, ¿quién empieza y con cuántas vidas?",
		Secciones: []Seccion{
			solucion("Empieza el archienemigo, con **40 vidas**; los demás, con 20."),
			porQue("El archienemigo empieza con 40 vidas y los demás con 20 (904.5), y es quien juega el primer turno (904.6)."),
		},
		Relacionadas: []string{"archenemy"},
	},
	// --- Tanda 8 (v1.29.0): escenarios de mesa avanzados y de 2015-2016 ---
	{
		ID: "e210", Tipo: Escenario, Nombre: "Un efecto convierte mis tierras no básicas en Montañas, y una de ellas tenía «cada tierra es también un Pantano». ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Esa tierra **pierde** su habilidad: es solo una Montaña, y las demás tierras no pasan a ser Pantanos."),
			porQue("Los dos efectos van en la misma capa, pero el de la tierra depende del otro, porque este le quita la habilidad que lo crea (613.8a). Así que primero se aplica el de las Montañas (613.8b), y una tierra convertida en Montaña pierde las habilidades de su texto (305.7)."),
		},
		Relacionadas: []string{"capas"},
	},
	{
		ID: "e211", Tipo: Escenario, Nombre: "Un Aura vuelve blanca a mi criatura roja, y otro permanente da +1/+1 a las criaturas blancas. ¿Recibe el +1/+1?",
		Secciones: []Seccion{
			solucion("**Sí**, sea cual sea su color de antes y el orden en que llegaron los efectos."),
			porQue("El color se aplica en la capa 5 y la fuerza y la resistencia en la 7 (613.1e, 613.1g), así que cuando se aplica el +1/+1 ya es blanca (613.9)."),
		},
		Relacionadas: []string{"capas"},
	},
	{
		ID: "e212", Tipo: Escenario, Nombre: "Le robo al rival una criatura que dice «las criaturas que controlas obtienen +1/+1». ¿A quién mejora ahora?",
		Secciones: []Seccion{
			solucion("A **tus** criaturas: «controlas» se refiere ahora a ti."),
			porQue("Un efecto de una habilidad estática no queda fijado: se aplica en cada momento a lo que diga su texto (611.3a), y en una habilidad estática el «tú» es quien controla ahora el permanente (109.5)."),
		},
		Relacionadas: []string{"capas"},
	},
	{
		ID: "e213", Tipo: Escenario, Nombre: "El rival controla mi criatura gracias a un Aura de «ganas el control de la criatura encantada». Destruyo el Aura. ¿Recupero la criatura?",
		Secciones: []Seccion{
			solucion("**Sí**, en cuanto el Aura deja el campo de batalla."),
			porQue("El efecto de una habilidad estática solo se aplica mientras el permanente que lo genera está en el campo de batalla (611.3b)."),
		},
		Relacionadas: []string{"encantar", "destruir"},
	},
	{
		ID: "e214", Tipo: Escenario, Nombre: "Destruyo todas las criaturas. Una de las mías decía «siempre que otra criatura muera, roba una carta». ¿Robo por las que murieron a la vez que ella?",
		Secciones: []Seccion{
			solucion("**Sí**, una carta por cada otra criatura que muriera a la vez."),
			porQue("Las habilidades que se disparan al dejar el campo de batalla «miran atrás»: se comprueba cómo estaba todo justo antes del evento (603.10a)."),
		},
		Relacionadas: []string{"morir", "destruir"},
	},
	{
		ID: "e215", Tipo: Escenario, Nombre: "Mientras se resuelve mi hechizo se disparan varias habilidades. ¿Cuándo van a la pila? ¿Puedo responder entre medias?",
		Secciones: []Seccion{
			solucion("Esperan a que el hechizo termine de resolverse. Después se ponen en la pila, primero las del jugador del turno y luego las del otro, y entonces sí se puede responder. La excepción son las habilidades de maná disparadas, que se resuelven al momento."),
			porQue("Una habilidad disparada se pone en la pila la próxima vez que un jugador fuera a recibir prioridad (603.3), y nadie recibe prioridad en mitad de la resolución de un hechizo. El orden lo marca la 603.3b. Las habilidades de maná disparadas no van a la pila (605.4a)."),
		},
		Relacionadas: []string{"pila", "prioridad"},
	},
	{
		ID: "e216", Tipo: Escenario, Nombre: "Me van a hacer 3 de daño. Un efecto dice que me hace el doble en vez de eso, y otro previene 3 puntos. ¿Cuánto recibo?",
		Secciones: []Seccion{
			solucion("Eliges tú el orden: si primero previenes, **0**; si primero se duplica, recibes 3. Lo lógico es prevenir primero."),
			porQue("Cuando varios efectos de reemplazo o de prevención afectan a lo mismo, elige el jugador afectado o el controlador del objeto afectado (616.1, 614.1a, 615.1a)."),
		},
		Relacionadas: []string{"efectos-de-reemplazo"},
	},
	{
		ID: "e217", Tipo: Escenario, Nombre: "Mi criatura dice «su fuerza y su resistencia son iguales a la cantidad de cartas en tu mano». Un efecto la convierte en «base 1/1». ¿Cuánto mide?",
		Secciones: []Seccion{
			solucion("**1/1**, más los contadores o mejoras que tenga."),
			porQue("Una habilidad que define la fuerza y la resistencia se aplica primero (613.4a), y un efecto que fija la base se aplica después y la sustituye (613.4b)."),
		},
		Relacionadas: []string{"capas"},
	},
	{
		ID: "e218", Tipo: Escenario, Nombre: "Sacrifico una criatura para un efecto que hace daño igual a su fuerza. ¿Cuenta el +3/+3 que le había dado este turno?",
		Secciones: []Seccion{
			solucion("**Sí**: se usa la fuerza que tenía justo antes de dejar el campo de batalla."),
			porQue("Si el efecto necesita datos de un objeto que ya no está, usa su última información conocida (608.2h, 113.7a)."),
		},
		Relacionadas: []string{"sacrificar"},
	},
	{
		ID: "e219", Tipo: Escenario, Nombre: "Pongo boca arriba mi criatura con megametamorfosis. ¿Siempre recibe el contador +1/+1?",
		Secciones: []Seccion{
			solucion("Solo si la volteas **pagando su coste de megametamorfosis**. Si otro efecto la pone boca arriba, no."),
			porQue("El contador se pone al voltearla si se pagó ese coste para hacerlo (702.37b)."),
		},
		Relacionadas: []string{"megametamorfosis"},
	},
	{
		ID: "e220", Tipo: Escenario, Nombre: "Mi criatura con prestigio 2 hace daño de combate a un planeswalker del rival. ¿Gana prestigio?",
		Secciones: []Seccion{
			solucion("**No**: solo cuenta el daño de combate a un **jugador**. Y una vez que tiene prestigio, no vuelve a recibir contadores."),
			porQue("Prestigio se dispara al hacer daño de combate a un jugador (702.112a, ruling oficial), y solo funciona si aún no tiene prestigio (702.112a)."),
		},
		Relacionadas: []string{"prestigio"},
	},
	{
		ID: "e221", Tipo: Escenario, Nombre: "Despierto una tierra que acabo de jugar. ¿Puede atacar? ¿Sigue dando maná?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: tiene prisa, y conserva sus habilidades de maná. Si muere, pierdes la tierra."),
			porQue("Despertar la convierte en una criatura 0/0 con prisa que sigue siendo una tierra (702.113a), y conserva sus tipos y sus habilidades de maná (ruling oficial)."),
		},
		Relacionadas: []string{"despertar", "prisa"},
	},
	{
		ID: "e222", Tipo: Escenario, Nombre: "Me contrarrestan mi primer hechizo del turno. ¿Puedo pagar el impulso de otro hechizo?",
		Secciones: []Seccion{
			solucion("**Sí**: cuenta que lo lanzaste, aunque no se resolviera."),
			porQue("Impulso pide que tú o un compañero hayáis lanzado otro hechizo este turno (702.117a), y vale uno contrarrestado (ruling oficial)."),
		},
		Relacionadas: []string{"impulso"},
	},
	{
		ID: "e223", Tipo: Escenario, Nombre: "Lanzo una criatura con rapidez y el rival la destruye antes del paso final. ¿Vuelve a mi mano?",
		Secciones: []Seccion{
			solucion("**No**: se queda en el cementerio."),
			porQue("Rapidez la devuelve a la mano al comienzo del paso final (702.109a), pero solo si sigue en el campo de batalla (ruling oficial)."),
		},
		Relacionadas: []string{"rapidez"},
	},
	{
		ID: "e224", Tipo: Escenario, Nombre: "Mi 2/2 con escurridizo es bloqueada por una 2/2. Después le doy +3/+0 a la bloqueadora. ¿Deja de estar bloqueada?",
		Secciones: []Seccion{
			solucion("**No**: escurridizo solo cuenta al declarar bloqueos."),
			porQue("Con escurridizo no la pueden bloquear criaturas con más fuerza (702.118b), y eso se mira al bloquear; cambiar la fuerza después no deshace el bloqueo (ruling oficial)."),
		},
		Relacionadas: []string{"escurridizo"},
	},
	{
		ID: "e225", Tipo: Escenario, Nombre: "Lanzo un hechizo con «Expandir {1}» eligiendo tres modos. ¿Cuánto pago de más?",
		Secciones: []Seccion{
			solucion("**{2}**: uno por cada modo además del primero."),
			porQue("Expandir se paga por cada modo que eliges además del primero (702.120a)."),
		},
		Relacionadas: []string{"expandir"},
	},
	{
		ID: "e226", Tipo: Escenario, Nombre: "Fortalezco 2 y tengo dos criaturas empatadas con la menor resistencia. ¿Puedo repartir los contadores?",
		Secciones: []Seccion{
			solucion("**No**: eliges una de las empatadas y le pones los dos."),
			porQue("Fortalecer pone todos los contadores sobre una sola criatura de las que tienen la menor resistencia (701.39a)."),
		},
		Relacionadas: []string{"fortalecer"},
	},
	{
		ID: "e227", Tipo: Escenario, Nombre: "Regenero mi criatura y el rival le da -3/-3, que la deja con resistencia 0. ¿Se salva?",
		Secciones: []Seccion{
			solucion("**No**: la regeneración solo la salva de ser destruida, y con resistencia 0 va al cementerio sin ser destruida. Tampoco la salva de un sacrificio."),
			porQue("El escudo de regeneración reemplaza la destrucción (701.19a). Con resistencia 0 se pone en el cementerio sin más (704.5f), y sacrificar no es destruir (701.21a)."),
		},
		Relacionadas: []string{"regenerar"},
	},
	{
		ID: "e228", Tipo: Escenario, Nombre: "Activo la monstruosidad de mi criatura dos veces en respuesta a sí misma. ¿Recibe los contadores dos veces?",
		Secciones: []Seccion{
			solucion("**No**: la primera que se resuelve la hace monstruosa, y la segunda ya no hace nada."),
			porQue("Monstruosidad solo hace algo si el permanente aún no es monstruoso (701.37a, ruling oficial)."),
		},
		Relacionadas: []string{"monstruosidad"},
	},
	{
		ID: "e229", Tipo: Escenario, Nombre: "El rival devuelve a mi mano mi permanente combinado. ¿Qué vuelve?",
		Secciones: []Seccion{
			solucion("Las **dos** cartas vuelven a tu mano, cada una por su cara frontal."),
			porQue("Si un permanente combinado deja el campo de batalla, las dos cartas van a la misma zona (713.8), y fuera del campo de batalla solo tienen su cara frontal (713.5a)."),
		},
		Relacionadas: []string{"combinar"},
	},
	{
		ID: "e230", Tipo: Escenario, Nombre: "Tengo un instantáneo en el cementerio y lanzo un conjuro con dominio de hechizos. ¿Cuenta el propio conjuro?",
		Secciones: []Seccion{
			solucion("**No**: mientras lo lanzas y mientras se resuelve está en la pila, no en el cementerio. Necesitas otra carta más."),
			porQue("Dominio de hechizos no tiene reglas propias (207.2c): casi siempre se comprueba al resolverse, y alguna carta al empezar a lanzarla; en los dos casos el hechizo no está en el cementerio (ruling oficial)."),
		},
		Relacionadas: []string{"dominio-de-hechizos"},
	},
	{
		ID: "e231", Tipo: Escenario, Nombre: "Tengo dos criaturas con alianza y entra un Aliado. ¿Cuántas veces se disparan?",
		Secciones: []Seccion{
			solucion("Una vez **cada una**; y tú eliges en qué orden van a la pila."),
			porQue("Cada habilidad se dispara por su cuenta (603.2), y las tuyas las ordenas como quieras (603.3b, ruling oficial)."),
		},
		Relacionadas: []string{"alianza"},
	},
	{
		ID: "e232", Tipo: Escenario, Nombre: "Mis criaturas tienen fuerza 4, 5 y -2. ¿Cumplo formidable?",
		Secciones: []Seccion{
			solucion("**No**: la fuerza total es 7. La fuerza negativa resta."),
			porQue("Formidable no tiene reglas propias (207.2c): suma la fuerza real de tus criaturas, también la negativa (ruling oficial)."),
		},
		Relacionadas: []string{"formidable"},
	},
	{
		ID: "e233", Tipo: Escenario, Nombre: "Acabo de jugar un Aliado. ¿Puedo girarlo para pagar la habilidad de secuaz de otra criatura?",
		Secciones: []Seccion{
			solucion("**Sí**: el Aliado que giras como parte del coste puede haber llegado este turno. La que no puede es la criatura con secuaz, si acaba de llegar."),
			porQue("El mareo de invocación solo impide atacar con la propia criatura y usar sus habilidades con {T} o {Q} (302.6); girar otra criatura como coste no está limitado (ruling oficial)."),
		},
		Relacionadas: []string{"secuaz", "mareo-de-invocacion"},
	},
	{
		ID: "e234", Tipo: Escenario, Nombre: "¿Puedo pagar un {C} con maná rojo? ¿Y un {2} con maná incoloro?",
		Secciones: []Seccion{
			solucion("El {C}, **no**: solo con maná incoloro. El {2}, **sí**: el maná genérico se paga con cualquier maná."),
			porQue("{C} es un coste que solo se paga con maná incoloro (107.4c), y el genérico admite cualquier tipo de maná (107.4b)."),
		},
		Relacionadas: []string{"mana-incoloro"},
	},
	{
		ID: "e235", Tipo: Escenario, Nombre: "Mi criatura tiene ingerir y el rival no tiene cartas en la biblioteca. ¿Pierde al recibir el daño?",
		Secciones: []Seccion{
			solucion("**No**: ingerir no le hace nada. Perderá cuando tenga que robar con la biblioteca vacía."),
			porQue("Ingerir le hace exiliar la primera carta de su biblioteca (702.115a); sin cartas no pasa nada (ruling oficial), y se pierde al robar de una biblioteca vacía (704.5b)."),
		},
		Relacionadas: []string{"ingerir"},
	},
	// --- Tanda 9 (v1.30.0): colecciones de 2013-2014 ---
	{
		ID: "e236", Tipo: Escenario, Nombre: "Una carta partida con fusionar vuelve de mi cementerio por un efecto que me deja lanzarla. ¿Puedo lanzar las dos mitades?",
		Secciones: []Seccion{
			solucion("**No**: fusionar solo funciona desde la mano. Desde otra zona eliges una mitad."),
			porQue("Fusionar solo se aplica al lanzar la carta desde tu mano (702.102a, ruling oficial)."),
		},
		Relacionadas: []string{"fusionar", "carta-partida"},
	},
	{
		ID: "e237", Tipo: Escenario, Nombre: "Tengo dos permanentes con extorsionar y lanzo un hechizo. ¿Puedo pagar dos veces?",
		Secciones: []Seccion{
			solucion("**Sí**: una vez por cada extorsionar, pagando {W/B} en cada uno."),
			porQue("Cada permanente tiene su propia habilidad disparada (702.101a), y en cada disparo solo puedes pagar una vez (ruling oficial)."),
		},
		Relacionadas: []string{"extorsionar"},
	},
	{
		ID: "e238", Tipo: Escenario, Nombre: "Muere la criatura en la que cifré un hechizo. ¿Qué pasa con la carta?",
		Secciones: []Seccion{
			solucion("Se queda en el exilio, pero ya no está cifrada en nada: no la recuperas."),
			porQue("Solo sigue cifrada mientras la criatura esté en el campo de batalla (702.99c, ruling oficial)."),
		},
		Relacionadas: []string{"cifrar"},
	},
	{
		ID: "e239", Tipo: Escenario, Nombre: "El rival no paga el tributo de mi criatura. ¿Puede quitarla antes de que se resuelva el premio?",
		Secciones: []Seccion{
			solucion("Puede responder al premio, pero no impedir que se dispare: se decide mientras la criatura entra, y el premio se resuelve aunque la criatura ya no esté."),
			porQue("El tributo se decide al entrar (702.104a), sin que nadie pueda responder entre medias, y el premio se resuelve aunque la criatura haya dejado el campo de batalla (ruling oficial)."),
		},
		Relacionadas: []string{"tributo"},
	},
	{
		ID: "e240", Tipo: Escenario, Nombre: "¿Puedo usar supervivencia el turno en que juego la criatura?",
		Secciones: []Seccion{
			solucion("**No**, salvo que tenga prisa: el coste incluye girarla."),
			porQue("Supervivencia se activa con {T} (702.107a), y el mareo de invocación lo impide (302.6, ruling oficial)."),
		},
		Relacionadas: []string{"supervivencia", "mareo-de-invocacion"},
	},
	{
		ID: "e241", Tipo: Escenario, Nombre: "En una partida a dos, el rival y yo tenemos las mismas vidas. ¿Se dispara destronar al atacarle?",
		Secciones: []Seccion{
			solucion("**Sí**: basta con que esté empatado con el que más vidas tiene."),
			porQue("Destronar se dispara al atacar al jugador con más vidas o empatado con el que más (702.105a)."),
		},
		Relacionadas: []string{"destronar"},
	},
	{
		ID: "e242", Tipo: Escenario, Nombre: "Copio un hechizo de criatura con multiestímulo que pagué tres veces. ¿La copia también cuenta como estimulada tres veces?",
		Secciones: []Seccion{
			solucion("**Sí**, y la ficha en que se convierte al resolverse también está estimulada tres veces. Solo un permanente que copie a la criatura ya en el campo de batalla (como un Clon) no lo estaría."),
			porQue("Una copia de un hechizo copia también los costes adicionales pagados (707.10), y al resolverse pasa a ser una ficha que sigue estimulada (707.10f, ruling oficial); un permanente que copia a otro no (ruling oficial)."),
		},
		Relacionadas: []string{"multiestimulo", "estimulo"},
	},
	{
		ID: "e243", Tipo: Escenario, Nombre: "Lanzo un hechizo que hace objetivo dos veces a mi criatura con heroísmo. ¿Se dispara dos veces?",
		Secciones: []Seccion{
			solucion("**No**, una sola vez por hechizo."),
			porQue("Heroísmo no tiene reglas propias (207.2c): se dispara al lanzar un hechizo que la haga objetivo, una vez aunque la haga objetivo varias veces (ruling oficial)."),
		},
		Relacionadas: []string{"heroismo"},
	},
	{
		ID: "e244", Tipo: Escenario, Nombre: "Mi criatura con inspiración se endereza en mi paso de enderezar. ¿Cuándo se resuelve la habilidad?",
		Secciones: []Seccion{
			solucion("Va a la pila al comienzo del mantenimiento, y entonces se puede responder."),
			porQue("En el paso de enderezar nadie recibe prioridad (117.3a), así que la habilidad se pone en la pila en el siguiente paso (603.3, ruling oficial)."),
		},
		Relacionadas: []string{"inspiracion"},
	},
	{
		ID: "e245", Tipo: Escenario, Nombre: "Lanzo un hechizo con esfuerzo, que cuesta {R}{W} más por cada objetivo después del primero, sobre tres criaturas. ¿Cuánto pago?",
		Secciones: []Seccion{
			solucion("Su coste más **{R}{W}{R}{W}**: dos objetivos de más."),
			porQue("Esfuerzo no tiene reglas propias (207.2c): la carta cobra el extra por cada objetivo después del primero, y su valor de maná no cambia (ruling oficial)."),
		},
		Relacionadas: []string{"esfuerzo"},
	},
	{
		ID: "e246", Tipo: Escenario, Nombre: "Se dispara batallón, pero el rival elimina a una de mis atacantes antes de que se resuelva. ¿Sigue funcionando?",
		Secciones: []Seccion{
			solucion("**Sí**: una vez disparado, da igual cuántas sigan atacando."),
			porQue("Batallón no tiene reglas propias (207.2c): se dispara al atacar con al menos otras dos criaturas, y no vuelve a comprobarlo al resolverse (ruling oficial)."),
		},
		Relacionadas: []string{"batallon"},
	},
	{
		ID: "e247", Tipo: Escenario, Nombre: "¿Puedo usar empujón en el turno del rival? ¿Y sobre una de sus criaturas atacantes?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: todas las cartas con empujón dicen «criatura atacante objetivo». Es una habilidad activada desde la mano."),
			porQue("Una habilidad activada se puede usar siempre que tengas prioridad (117.1b), y «criatura atacante objetivo» no exige que sea tuya."),
		},
		Relacionadas: []string{"empujon"},
	},
	{
		ID: "e248", Tipo: Escenario, Nombre: "En Conspiracy Draft, ¿dónde van las conspiraciones que cogí? ¿Cuentan en el mazo?",
		Secciones: []Seccion{
			solucion("No pueden ir en el mazo. Antes de empezar, puedes poner las de tu banquillo en la zona de mando; las de hidden agenda, boca abajo."),
			porQue("Las conspiraciones no se pueden incluir en un mazo (315.3), y cada jugador puede ponerlas desde su banquillo en la zona de mando al empezar la partida (905.4, 905.4a)."),
		},
		Relacionadas: []string{"conspiracy-draft"},
	},
	// --- Tanda 10 (v1.31.0): colecciones de 2011-2012 ---
	{
		ID: "e249", Tipo: Escenario, Nombre: "Mi criatura con unir almas estaba emparejada y la otra muere. ¿Puede emparejarse con otra?",
		Secciones: []Seccion{
			solucion("**Sí**, pero solo cuando entre otra criatura tuya (o si vuelve a entrar ella): el emparejamiento se elige al entrar."),
			porQue("Al morir la otra, se desemparejan (702.95e), y unir almas solo empareja cuando entra una criatura (702.95a)."),
		},
		Relacionadas: []string{"unir-almas"},
	},
	{
		ID: "e250", Tipo: Escenario, Nombre: "En el turno del rival robo una carta con milagro por un efecto. ¿Puedo lanzarla por su coste de milagro?",
		Secciones: []Seccion{
			solucion("**Sí**, si es la primera carta que robas en ese turno. Si robas varias a la vez, solo vale la primera."),
			porQue("Milagro funciona con la primera carta robada en el turno, en cualquier turno (702.94a, ruling oficial). Los robos múltiples se hacen de uno en uno (ruling oficial)."),
		},
		Relacionadas: []string{"milagro"},
	},
	{
		ID: "e251", Tipo: Escenario, Nombre: "Mi criatura no entró desatada, pero después le pongo un contador +1/+1. ¿Puede bloquear?",
		Secciones: []Seccion{
			solucion("**No**: con cualquier contador +1/+1 ya no puede bloquear."),
			porQue("Desatar impide bloquear mientras tenga un contador +1/+1 (702.98a), venga de donde venga (ruling oficial)."),
		},
		Relacionadas: []string{"desatar"},
	},
	{
		ID: "e252", Tipo: Escenario, Nombre: "Carroño una criatura 3/3 de mi cementerio. ¿Cuántos contadores pongo? ¿Puedo hacerlo en el turno del rival?",
		Secciones: []Seccion{
			solucion("**3**, la fuerza de la carta. Y **no**: solo como un conjuro, en tu fase principal."),
			porQue("Carroñar pone tantos contadores como la fuerza de la carta exiliada y solo se activa como un conjuro (702.97a)."),
		},
		Relacionadas: []string{"carronar"},
	},
	{
		ID: "e253", Tipo: Escenario, Nombre: "El rival solo ha perdido vidas este turno, sin recibir daño. ¿Se cumple sed de sangre?",
		Secciones: []Seccion{
			solucion("**No**: hace falta que haya recibido **daño**."),
			porQue("Sed de sangre pide que un oponente haya recibido daño este turno (702.54a), y perder vidas sin daño no lo es."),
		},
		Relacionadas: []string{"sed-de-sangre"},
	},
	{
		ID: "e254", Tipo: Escenario, Nombre: "Ataco con dos criaturas con grito de batalla. ¿Cuánto recibe cada una?",
		Secciones: []Seccion{
			solucion("**+1/+0** cada una: cada grito mejora a la otra, pero no a sí misma."),
			porQue("Grito de batalla mejora a cada **otra** criatura atacante (702.91a)."),
		},
		Relacionadas: []string{"grito-de-batalla"},
	},
	{
		ID: "e255", Tipo: Escenario, Nombre: "Repueblo copiando una ficha que tiene dos contadores +1/+1. ¿La nueva los tiene?",
		Secciones: []Seccion{
			solucion("**No**: la nueva ficha es como la original recién creada, sin contadores."),
			porQue("Repoblar crea una copia de la ficha (701.36a), y una copia no toma contadores ni Auras (707.2, ruling oficial)."),
		},
		Relacionadas: []string{"repoblar", "ficha"},
	},
	{
		ID: "e256", Tipo: Escenario, Nombre: "Detengo una criatura que ya está atacando. ¿Sale del combate?",
		Secciones: []Seccion{
			solucion("**No**: sigue atacando. Lo que no podrá, hasta tu siguiente turno, es atacar, bloquear ni activar sus habilidades."),
			porQue("Detener impide atacar, bloquear y activar sus habilidades activadas hasta tu siguiente turno (701.35a), pero no saca del combate a la que ya está en él (ruling oficial)."),
		},
		Relacionadas: []string{"detener"},
	},
	{
		ID: "e257", Tipo: Escenario, Nombre: "Mi criatura artefacto con metalurgia necesita tres artefactos. ¿Cuenta ella misma?",
		Secciones: []Seccion{
			solucion("**Sí**: cuenta cualquier artefacto que controles, incluida ella."),
			porQue("Metalurgia no tiene reglas propias (207.2c): pide que controles tres o más artefactos, y una criatura artefacto es un artefacto (300.2)."),
		},
		Relacionadas: []string{"metalurgia"},
	},
	{
		ID: "e258", Tipo: Escenario, Nombre: "Tengo 5 vidas y mi criatura 2/2 con +2/+2 de hora fatídica recibe 3 de daño. Luego gano 1 vida. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Muere: al subir a 6 vidas pierde el +2/+2, se queda en 2/2 con 3 de daño."),
			porQue("Hora fatídica no tiene reglas propias (207.2c): en un permanente, la mejora dura mientras tengas 5 vidas o menos y desaparece en cuanto tienes 6 (ruling oficial), y una criatura con daño igual o mayor que su resistencia se destruye (704.5g)."),
		},
		Relacionadas: []string{"hora-fatidica", "dano-letal"},
	},
	{
		ID: "e259", Tipo: Escenario, Nombre: "Tengo 1 vida. ¿Puedo pagar un {U/P} con vidas? ¿Y si tengo 2?",
		Secciones: []Seccion{
			solucion("Con 1 vida, **no**. Con 2, **sí**, aunque te quedas a 0 y pierdes."),
			porQue("Solo puedes pagar vidas si tienes al menos esa cantidad (119.4), y con 0 vidas se pierde la partida (704.5a)."),
		},
		Relacionadas: []string{"mana-pirexiano"},
	},
	{
		ID: "e260", Tipo: Escenario, Nombre: "Pago con vidas el {U/P} de una carta. ¿Sigue siendo azul? ¿Cuánto vale su valor de maná?",
		Secciones: []Seccion{
			solucion("**Sí**, sigue siendo azul, y cada símbolo pirexiano cuenta **1** para el valor de maná."),
			porQue("Un símbolo pirexiano es un símbolo de color (107.4f), y la carta es de ese color pagues como pagues (202.2d, ruling oficial). Cada símbolo pirexiano aporta 1 al valor de maná (202.3g)."),
		},
		Relacionadas: []string{"mana-pirexiano"},
	},

	// --- Tanda 11 (v1.32.0): colecciones de 2007-2010 y Empalmar ---
	{
		ID: "e261", Tipo: Escenario, Nombre: "Prolifero y mi criatura con subir de nivel tiene contadores de nivel. ¿Sube de nivel?",
		Secciones: []Seccion{
			solucion("**Sí**, si la eliges al proliferar: recibe otro contador de nivel, y su nivel depende de cuántos tenga, no de cuántas veces la subiste. Su fuerza, resistencia y habilidades solo cambian si con ese contador llega a otro nivel de la carta."),
			porQue("Al proliferar eliges qué permanentes reciben un contador más de cada tipo que ya tengan (701.34a), y el nivel se cuenta por los contadores de nivel (711.2a, ruling oficial)."),
		},
		Relacionadas: []string{"subir-de-nivel", "proliferar"},
	},
	{
		ID: "e262", Tipo: Escenario, Nombre: "Mi criatura con subir de nivel tiene +3/+3 hasta el final del turno y sube a un nivel con otra fuerza y resistencia. ¿Pierde el +3/+3?",
		Secciones: []Seccion{
			solucion("**No**: el nivel cambia su fuerza y resistencia base, y el +3/+3 se suma encima."),
			porQue("El nivel fija la fuerza y resistencia base (711.2a), y eso se aplica antes que las modificaciones como el +3/+3 o los contadores (613.4b, 613.4c), sin importar cuándo empezaron (ruling oficial)."),
		},
		Relacionadas: []string{"subir-de-nivel", "capas"},
	},
	{
		ID: "e263", Tipo: Escenario, Nombre: "Me destruyen la criatura que amparaba a mi Elfo. ¿Qué pasa con el Elfo?",
		Secciones: []Seccion{
			solucion("Vuelve al campo de batalla, pero como una criatura nueva: sin los contadores que tuviera, con mareo de invocación y con sus habilidades de «cuando entre» disparándose otra vez. Si era una ficha, no vuelve: deja de existir al ir al exilio."),
			porQue("Cuando la criatura que ampara deja el campo de batalla, la carta exiliada vuelve (702.72a). Es un objeto nuevo (400.7), recién llegado (302.6), y al entrar dispara sus habilidades (603.6a). Una ficha que deja el campo de batalla no puede volver (111.8, 704.5d)."),
		},
		Relacionadas: []string{"amparar", "mareo-de-invocacion"},
	},
	{
		ID: "e264", Tipo: Escenario, Nombre: "Mi criatura con «Amparar un Tritón» entra y no tengo otro Tritón, pero sí una criatura con cambiaformas. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("Puedes exiliar la de cambiaformas para ampararla, porque es de todos los tipos de criatura. Si no exilias ninguna, tienes que sacrificar la que acaba de entrar."),
			porQue("Amparar pide exiliar otro permanente del tipo indicado o sacrificar la criatura (702.72a), y cambiaformas la hace de todos los tipos de criatura (702.73a)."),
		},
		Relacionadas: []string{"amparar", "cambiaformas"},
	},
	{
		ID: "e265", Tipo: Escenario, Nombre: "Me contrarrestan la criatura con devorar. ¿Pierdo las criaturas que iba a sacrificar?",
		Secciones: []Seccion{
			solucion("**No**: las criaturas se eligen y se sacrifican cuando entra, al resolverse. Si la contrarrestan, no sacrificas nada."),
			porQue("Devorar se aplica en cuanto la criatura entra (702.82a), y si es un hechizo se elige al resolverse, cuando ya no se puede contrarrestar (ruling oficial)."),
		},
		Relacionadas: []string{"devorar", "contrarrestar"},
	},
	{
		ID: "e266", Tipo: Escenario, Nombre: "Lanzo un hechizo {G/W} con conspirar. ¿Puedo girar una criatura verde y otra blanca? ¿Y una que llegó este turno?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: cada criatura solo tiene que compartir un color con el hechizo, y el mareo de invocación no impide girarlas para pagar conspirar."),
			porQue("Conspirar pide dos criaturas que compartan cada una un color con el hechizo (702.78a), y un hechizo con {G/W} es verde y blanco (202.2d). El mareo de invocación impide atacar y activar las habilidades de la propia criatura con {T} o {Q} (302.6), no esto."),
		},
		Relacionadas: []string{"conspirar", "mana-hibrido", "mareo-de-invocacion"},
	},
	{
		ID: "e267", Tipo: Escenario, Nombre: "Mi criatura lleva un Aura con armadura umbra y recibe -3/-3, que la deja con resistencia 0. ¿La salva el Aura?",
		Secciones: []Seccion{
			solucion("**No**: va al cementerio y el Aura no puede hacer nada. Tampoco la salvaría si la sacrificaran."),
			porQue("Armadura umbra sustituye la destrucción (702.89a). Con resistencia 0 la criatura va al cementerio sin ser destruida (704.5f), y sacrificar tampoco es destruir (701.21a)."),
		},
		Relacionadas: []string{"armadura-umbra", "sacrificar"},
	},
	{
		ID: "e268", Tipo: Escenario, Nombre: "Mi Bribón hizo daño de combate a un jugador y después murió. ¿Puedo lanzar este turno una carta de Bribón por su coste de rondar?",
		Secciones: []Seccion{
			solucion("**Sí**: lo que cuenta es cómo era la criatura cuando hizo el daño."),
			porQue("Rondar mira si este turno hizo daño de combate a un jugador una fuente que, en ese momento, controlabas y tenía alguno de los tipos de criatura del hechizo (702.76a)."),
		},
		Relacionadas: []string{"rondar"},
	},
	{
		ID: "e269", Tipo: Escenario, Nombre: "¿Puedo usar reforzar en el combate del rival, después de declarar mis bloqueadoras?",
		Secciones: []Seccion{
			solucion("**Sí**: es una habilidad activada desde tu mano y no tiene restricción de momento, así que puedes usarla cuando tengas prioridad."),
			porQue("Reforzar es una habilidad activada que funciona desde la mano (702.77a), y una habilidad activada se puede activar siempre que tengas prioridad (117.1b)."),
		},
		Relacionadas: []string{"reforzar", "prioridad"},
	},
	{
		ID: "e270", Tipo: Escenario, Nombre: "Me enfrento con el rival y los dos mostramos una tierra. ¿Quién gana?",
		Secciones: []Seccion{
			solucion("**Nadie**: para ganar hay que mostrar una carta con más valor de maná que todas las demás, y las dos tierras valen 0."),
			porQue("Gana quien muestre la carta con más valor de maná que las demás (701.30d), y una carta sin coste de maná, como una tierra, tiene valor de maná 0 (202.3a)."),
		},
		Relacionadas: []string{"enfrentarse"},
	},
	{
		ID: "e271", Tipo: Escenario, Nombre: "Mi carta con croma cuenta los símbolos de maná rojo de mis permanentes. ¿Cuenta uno que cuesta {U/R}? ¿Y un {R} en el texto de una carta?",
		Secciones: []Seccion{
			solucion("El {U/R} **sí** cuenta como un símbolo rojo. El {R} del texto **no**: solo cuentan los costes de maná."),
			porQue("Croma no tiene reglas propias (207.2c), y según los rulings cuenta los híbridos de ese color y solo mira los costes de maná (ruling oficial)."),
		},
		Relacionadas: []string{"croma", "mana-hibrido"},
	},
	{
		ID: "e272", Tipo: Escenario, Nombre: "Tengo dos criaturas con hermandad. ¿Miro dos cartas distintas? ¿Y si arriba hay una carta con cambiaformas?",
		Secciones: []Seccion{
			solucion("Miras la **misma** carta para las dos, porque se queda arriba, salvo que algo la mueva o baraje tu biblioteca entre una y otra. Una carta con cambiaformas comparte tipo con las dos, así que puedes mostrarla para cada una."),
			porQue("Cada habilidad de hermandad se resuelve por separado y la carta se queda arriba de la biblioteca (ruling oficial). Cambiaformas funciona en todas las zonas, también en la biblioteca (702.73a)."),
		},
		Relacionadas: []string{"hermandad", "cambiaformas"},
	},
	{
		ID: "e273", Tipo: Escenario, Nombre: "Lanzo Torrear, que cuesta {2/G}{2/G}{2/G}, pagando {G}{G}{G}. ¿Cuál es su valor de maná? ¿Y si la pago con seis manás que no son verdes, sigue siendo verde?",
		Secciones: []Seccion{
			solucion("Su valor de maná es **6** pagues como pagues, y **sí**, sigue siendo verde."),
			porQue("Para el valor de maná de un símbolo híbrido se usa su mitad más grande (202.3f), y una carta es de los colores de sus símbolos híbridos (202.2d), sin importar cómo se pagó (ruling oficial)."),
		},
		Relacionadas: []string{"mana-hibrido"},
	},
	{
		ID: "e274", Tipo: Escenario, Nombre: "Controlo un encantamiento estirpe — Eldrazi. ¿Cuenta para una carta que dice «los Eldrazi que controlas»? ¿Y para «las criaturas Eldrazi»?",
		Secciones: []Seccion{
			solucion("Para «los Eldrazi que controlas», **sí**: es un Eldrazi. Para «las criaturas Eldrazi», **no**: no es una criatura."),
			porQue("Los subtipos de una carta de estirpe son tipos de criatura (308.2): en el campo de batalla es un Eldrazi aunque no sea una criatura (ruling oficial)."),
		},
		Relacionadas: []string{"estirpe"},
	},
	{
		ID: "e275", Tipo: Escenario, Nombre: "Empalmo una carta en mi hechizo arcano y el rival lo contrarresta. ¿Pierdo la carta empalmada?",
		Secciones: []Seccion{
			solucion("**No**: sigue en tu mano, porque solo la mostraste. Pierdes el hechizo arcano y lo que pagaste, y puedes volver a empalmar la carta en otro hechizo arcano."),
			porQue("Empalmar solo muestra la carta de tu mano y añade su texto al hechizo (702.47a), y el hechizo pierde ese texto al dejar la pila (702.47e)."),
		},
		Relacionadas: []string{"empalmar", "contrarrestar"},
	},
	{
		ID: "e276", Tipo: Escenario, Nombre: "Mi hechizo arcano hace objetivo a una criatura y le empalmo una carta que hace objetivo a otra. Si la primera deja de ser un objetivo legal, ¿qué pasa?",
		Secciones: []Seccion{
			solucion("El hechizo se resuelve y hace lo que puede: lo que afectaba al objetivo ilegal no ocurre, pero lo del otro objetivo sí. Solo si **todos** los objetivos son ilegales no hace nada."),
			porQue("Los objetivos del texto empalmado se eligen como los demás (702.47d), y un hechizo deja de resolverse solo si todos sus objetivos son ilegales; si no, no afecta a los ilegales (608.2b, ruling oficial)."),
		},
		Relacionadas: []string{"empalmar", "objetivo"},
	},

	// --- Tanda 12 (v1.33.0): colecciones de 2002-2007 ---
	{
		ID: "e277", Tipo: Escenario, Nombre: "Mi criatura con bushido 1 es bloqueada por tres criaturas. ¿Obtiene +3/+3?",
		Secciones: []Seccion{
			solucion("**No**: obtiene +1/+1 una sola vez."),
			porQue("Bushido se dispara cuando la criatura bloquea o es bloqueada (702.45a), y lo de «ser bloqueada» se dispara una vez por combate aunque la bloqueen varias (509.3c)."),
		},
		Relacionadas: []string{"bushido"},
	},
	{
		ID: "e278", Tipo: Escenario, Nombre: "Un barrido destruye a la vez dos de mis Espíritus con migración de almas. ¿Puede cada uno devolver al otro?",
		Secciones: []Seccion{
			solucion("**Sí**, si el valor de maná del otro no pasa de su número: cuando las habilidades van a la pila, los dos ya están en el cementerio."),
			porQue("Migración de almas hace objetivo a una carta de Espíritu de tu cementerio (702.46a), y el objetivo se elige cuando la habilidad va a la pila (603.3d), con los dos ya muertos."),
		},
		Relacionadas: []string{"migracion-de-almas", "morir"},
	},
	{
		ID: "e279", Tipo: Escenario, Nombre: "Pago entrelazar en un hechizo cuyo primer modo me da el control de una criatura del rival y el segundo me hace sacrificar una. ¿Puedo atacar con ella antes de sacrificarla?",
		Secciones: []Seccion{
			solucion("**No**: los dos modos se hacen seguidos al resolverse, sin que nadie reciba prioridad en medio. Eso sí, puedes sacrificar la que acabas de ganar."),
			porQue("Con entrelazar se siguen todos los modos en el orden escrito al resolverse (702.42b), sin prioridad entre uno y otro (ruling oficial)."),
		},
		Relacionadas: []string{"entrelazar"},
	},
	{
		ID: "e280", Tipo: Escenario, Nombre: "Mi permanente con mantenimiento acumulativo {1} tiene 3 contadores de edad. En mi mantenimiento, ¿cuánto pago? ¿Puedo pagar una parte?",
		Secciones: []Seccion{
			solucion("Primero recibe el cuarto contador, así que pagas {4} o lo sacrificas. No puedes pagar solo una parte."),
			porQue("Al comienzo de tu mantenimiento recibe un contador de edad y luego pagas el coste por cada contador o lo sacrificas, todo o nada (702.24a)."),
		},
		Relacionadas: []string{"mantenimiento-acumulativo"},
	},
	{
		ID: "e281", Tipo: Escenario, Nombre: "Transmuto una carta de valor de maná 2. ¿Puedo buscar una carta que cuesta {X}{R}{R}?",
		Secciones: []Seccion{
			solucion("**Sí**: en la biblioteca la X vale 0, así que su valor de maná es 2."),
			porQue("Transmutar busca una carta con el mismo valor de maná que la descartada (702.53a), y fuera de la pila la X cuenta como 0 (202.3e)."),
		},
		Relacionadas: []string{"transmutar"},
	},
	{
		ID: "e282", Tipo: Escenario, Nombre: "El rival lanza un hechizo con fracción de segundo contra mi criatura. ¿Puedo hacer algo?",
		Secciones: []Seccion{
			solucion("No puedes lanzar hechizos ni activar habilidades que no sean de maná. Sí puedes activar habilidades de maná y poner boca arriba una criatura boca abajo, y las habilidades disparadas se disparan igual."),
			porQue("Fracción de segundo prohíbe lanzar hechizos y activar habilidades que no sean de maná (702.61a), pero permite las de maná y algunas acciones especiales, como poner boca arriba una criatura (702.61b, 116.2b)."),
		},
		Relacionadas: []string{"fraccion-de-segundo", "boca-abajo"},
	},
	{
		ID: "e283", Tipo: Escenario, Nombre: "Entra una criatura del rival. ¿Se dispara mi injertar?",
		Secciones: []Seccion{
			solucion("**Sí**, si a tu criatura le queda algún contador +1/+1: puedes mover uno a la criatura del rival, aunque no estás obligado."),
			porQue("Injertar se dispara cuando entra cualquier otra criatura, siempre que a la tuya le quede algún contador +1/+1, y mover el contador es opcional (702.58a)."),
		},
		Relacionadas: []string{"injertar"},
	},
	{
		ID: "e284", Tipo: Escenario, Nombre: "Mi criatura 2/2 con flanquea es bloqueada por una 1/1 sin flanquea. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("La 1/1 recibe -1/-1 y, salvo que el rival responda, muere antes del daño. Tu criatura sigue bloqueada, así que no hace daño al jugador, salvo que tenga arrolla."),
			porQue("Flanquea da -1/-1 a la bloqueadora sin flanquea (702.25a), y con resistencia 0 va al cementerio (704.5f). La atacante sigue bloqueada aunque desaparezca su bloqueadora (509.1h) y no asigna daño (510.1c), salvo con arrolla (702.19d)."),
		},
		Relacionadas: []string{"flanquea", "arrolla"},
	},
	{
		ID: "e285", Tipo: Escenario, Nombre: "¿Puedo proliferar para que mi criatura con desmaterializarse dure más turnos?",
		Secciones: []Seccion{
			solucion("**Sí**: proliferar le añade un contador de tiempo, así que tarda un mantenimiento más en quedarse sin ellos."),
			porQue("Proliferar da un contador más de cada tipo que ya tenga a los permanentes que elijas (701.34a), y desmaterializarse la sacrifica cuando le quitas el último contador de tiempo (702.63a)."),
		},
		Relacionadas: []string{"desmaterializarse", "proliferar"},
	},
	{
		ID: "e286", Tipo: Escenario, Nombre: "Mi criatura con «se desvanece» ¿puede bloquear a una criatura normal?",
		Secciones: []Seccion{
			solucion("**No**: solo puede bloquear a criaturas que también se desvanecen."),
			porQue("Una criatura que se desvanece no puede bloquear a criaturas sin esa habilidad, ni ser bloqueada por ellas (702.28b)."),
		},
		Relacionadas: []string{"se-desvanece"},
	},
	{
		ID: "e287", Tipo: Escenario, Nombre: "Mi criatura con acechar muere y la exilio acechando a una criatura del rival. Si después muere esa criatura, ¿se dispara la habilidad de mi carta, que está en el exilio?",
		Secciones: []Seccion{
			solucion("**Sí**: las habilidades de la carta que hablan de la criatura a la que acecha funcionan desde el exilio."),
			porQue("Las habilidades disparadas de una carta con acechar que se refieren a la criatura acechada pueden dispararse en el exilio (702.55c)."),
		},
		Relacionadas: []string{"acechar"},
	},
	{
		ID: "e288", Tipo: Escenario, Nombre: "Al entrar mi criatura con amplificar muestro dos cartas de mi mano. ¿Las pierdo?",
		Secciones: []Seccion{
			solucion("**No**: solo las muestras, y se quedan en tu mano."),
			porQue("Amplificar pide mostrar cartas de tu mano que compartan un tipo de criatura con ella, y da contadores por cada una (702.38a): no las descarta ni las mueve."),
		},
		Relacionadas: []string{"amplificar"},
	},
	{
		ID: "e289", Tipo: Escenario, Nombre: "Pago reproducir dos veces y el rival contrarresta el hechizo original. ¿Tengo las copias?",
		Secciones: []Seccion{
			solucion("**Sí**: las copias las crea una habilidad que se dispara al lanzarlo. Para evitarlas, el rival tendría que contrarrestar esa habilidad o cada copia."),
			porQue("Reproducir copia el hechizo por cada pago con una habilidad que se dispara al lanzarlo (702.56a), y las copias se crean aunque el original ya no esté en la pila (ruling oficial)."),
		},
		Relacionadas: []string{"reproducir", "contrarrestar"},
	},
	{
		ID: "e290", Tipo: Escenario, Nombre: "Ataco con mi criatura con provocar y elijo una criatura girada del rival. ¿Puede negarse a bloquear?",
		Secciones: []Seccion{
			solucion("**No**, si puede bloquearla: se endereza y tiene que bloquearla. Si no puede, por ejemplo porque tu criatura vuela y la suya no tiene volar ni alcance, no la bloquea. Ojo: antes de los bloqueos el rival puede volver a girarla, por ejemplo con una habilidad suya con {T}, y entonces no bloquea."),
			porQue("Provocar endereza la criatura objetivo y la obliga a bloquear si puede (702.39a), y el defensor tiene que cumplir todas las obligaciones de bloqueo que pueda (509.1c). Una criatura girada no puede bloquear (509.1a)."),
		},
		Relacionadas: []string{"provocar"},
	},
	{
		ID: "e291", Tipo: Escenario, Nombre: "Tengo una carta con recobrar en el cementerio y muere una criatura mía. Si no pago, ¿puedo esperar a la siguiente?",
		Secciones: []Seccion{
			solucion("**No**: si no pagas, la carta se exilia."),
			porQue("Recobrar te deja pagar el coste para devolver la carta a tu mano, y si no lo haces la exilias (702.59a)."),
		},
		Relacionadas: []string{"recobrar"},
	},
	{
		ID: "e292", Tipo: Escenario, Nombre: "¿Puedo usar presagiar en el mantenimiento del rival? ¿Y dos veces en el mío?",
		Secciones: []Seccion{
			solucion("**No** a las dos: solo en el mantenimiento del propietario de la carta y una vez por turno cada carta. Si tienes dos cartas con presagiar, puedes usar cada una una vez."),
			porQue("Presagiar solo se activa durante el paso de mantenimiento del propietario de la carta y una vez por turno (702.57b)."),
		},
		Relacionadas: []string{"presagiar"},
	},
	{
		ID: "e293", Tipo: Escenario, Nombre: "Lanzo el Tutor infernal, que es la última carta de mi mano. ¿Se cumple temerario?",
		Secciones: []Seccion{
			solucion("**Sí**: al lanzarlo pasa a la pila, así que al resolverse no te quedan cartas en la mano y buscas la carta que quieras."),
			porQue("Al lanzar un hechizo, la carta se mueve a la pila (601.2a), y sus instrucciones se siguen al resolverse (608.2c). Temerario no tiene reglas propias (207.2c): pide no tener cartas en la mano."),
		},
		Relacionadas: []string{"temerario"},
	},
	{
		ID: "e294", Tipo: Escenario, Nombre: "Mi hechizo con irradiar hace objetivo a una criatura incolora. ¿Afecta a otras criaturas incoloras?",
		Secciones: []Seccion{
			solucion("**No**: una criatura incolora no comparte color con nada, ni con otras incoloras. Solo afecta al objetivo."),
			porQue("Irradiar no tiene reglas propias (207.2c); según los rulings, lo incoloro no comparte color con nada (ruling oficial)."),
		},
		Relacionadas: []string{"irradiar"},
	},

	// --- Tanda 13 (v1.41.0): acciones básicas, mecánicas antiguas y escenarios avanzados ---
	{
		ID: "e295", Tipo: Escenario, Nombre: "Un efecto dice que no puedo lanzar hechizos. ¿Puedo jugar una tierra?",
		Secciones: []Seccion{
			solucion("**Sí**: jugar una tierra no es lanzar un hechizo."),
			porQue("Jugar una tierra es una acción especial que no usa la pila (701.18a, 116.2a), y lanzar es poner un hechizo en la pila (701.5a)."),
		},
		Relacionadas: []string{"jugar", "lanzar"},
	},
	{
		ID: "e296", Tipo: Escenario, Nombre: "Un hechizo me pone una tierra en el campo de batalla. ¿Gasta la tierra que puedo jugar en el turno?",
		Secciones: []Seccion{
			solucion("**No**: poner una tierra con un efecto no es jugarla, así que puedes jugar tu tierra del turno igual."),
			porQue("Poner una tierra en el campo de batalla con un hechizo o una habilidad no es jugarla (701.18a), y el límite es de tierras jugadas (305.2)."),
		},
		Relacionadas: []string{"jugar"},
	},
	{
		ID: "e297", Tipo: Escenario, Nombre: "Un efecto me hace descartar una carta. ¿Quién elige cuál?",
		Secciones: []Seccion{
			solucion("**Tú**, salvo que el efecto diga que es al azar o que la elige otro jugador."),
			porQue("Por defecto elige quien descarta; algunos efectos piden descartar al azar o dejan elegir a otro (701.9b)."),
		},
		Relacionadas: []string{"descartar"},
	},
	{
		ID: "e298", Tipo: Escenario, Nombre: "Tengo que mostrar una carta de mi mano para pagar un coste. ¿Sale de mi mano?",
		Secciones: []Seccion{
			solucion("**No**: solo la enseñas, y sigue en tu mano."),
			porQue("Mostrar una carta no la cambia de zona (701.20b)."),
		},
		Relacionadas: []string{"mostrar"},
	},
	{
		ID: "e299", Tipo: Escenario, Nombre: "Tengo que buscar «una carta de criatura» y prefiero no coger ninguna. ¿Puedo? ¿Barajo igual?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: puedes no encontrarla aunque la tengas, y después barajas igual."),
			porQue("Al buscar una carta con una característica no es obligatorio encontrarla (701.23b), y el resto de instrucciones, como barajar, se siguen igual (608.2c)."),
		},
		Relacionadas: []string{"barajar"},
	},
	{
		ID: "e300", Tipo: Escenario, Nombre: "El rival hace «gira la criatura objetivo» sobre mi criatura, que ya está girada. ¿Puede hacerlo?",
		Secciones: []Seccion{
			solucion("**Sí** puede elegirla, pero no le pasa nada: ya está girada."),
			porQue("La criatura es un objetivo legal, pero solo se puede girar lo que está enderezado (701.26a)."),
		},
		Relacionadas: []string{"girar-y-enderezar"},
	},
	{
		ID: "e301", Tipo: Escenario, Nombre: "¿Puedo activar la habilidad de una criatura del rival?",
		Secciones: []Seccion{
			solucion("**No**, salvo que la carta diga lo contrario: solo puede activarla quien la controla."),
			porQue("Solo el controlador de un objeto puede activar sus habilidades activadas, salvo que el objeto diga otra cosa (701.2a)."),
		},
		Relacionadas: []string{"activar"},
	},
	{
		ID: "e302", Tipo: Escenario, Nombre: "El rival gana el control de mi criatura equipada. ¿De quién es el Equipo?",
		Secciones: []Seccion{
			solucion("Sigue siendo **tuyo**, aunque se queda anexado a la criatura. Puedes volver a equiparlo cuando puedas, a una criatura tuya."),
			porQue("Ganar el control de una criatura no da el de sus Equipos (301.5d), y equipar se activa solo como un conjuro, sobre una criatura que controlas (702.6a)."),
		},
		Relacionadas: []string{"anexar", "equipar"},
	},
	{
		ID: "e303", Tipo: Escenario, Nombre: "Voy a intercambiar el control de dos criaturas y una deja de ser un objetivo legal antes de resolverse. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("**No se intercambia nada**."),
			porQue("Si el intercambio no se puede hacer entero, no se hace ninguna parte (701.12a, ruling oficial)."),
		},
		Relacionadas: []string{"intercambiar"},
	},
	{
		ID: "e304", Tipo: Escenario, Nombre: "Triplico la fuerza de mi criatura 3/3 y después le doy +2/+0. ¿Qué fuerza tiene?",
		Secciones: []Seccion{
			solucion("**11**: 3, más 6 del triplicar, más 2. El +2/+0 que llega después no se triplica."),
			porQue("Triplicar da +X/+0 con X el doble de la fuerza al resolverse (701.11b), y es una modificación que no fija la fuerza (701.11a)."),
		},
		Relacionadas: []string{"triplicar"},
	},
	{
		ID: "e305", Tipo: Escenario, Nombre: "¿Puedo predestinar mirando mi propia biblioteca?",
		Secciones: []Seccion{
			solucion("**No**: predestinar es mirar la biblioteca de un oponente. Para la tuya está adivinar."),
			porQue("Predestinar N es mirar las N primeras cartas de la biblioteca de un oponente y ordenarlas (701.29a)."),
		},
		Relacionadas: []string{"predestinar", "adivinar"},
	},
	{
		ID: "e306", Tipo: Escenario, Nombre: "Pago escuadra dos veces y me contrarrestan la criatura. ¿Creo las fichas?",
		Secciones: []Seccion{
			solucion("**No**: las fichas se crean cuando la criatura entra, y no ha entrado."),
			porQue("Escuadra crea las copias cuando la criatura entra (702.157a); si el hechizo se contrarresta, no hay fichas (ruling oficial)."),
		},
		Relacionadas: []string{"escuadra"},
	},
	{
		ID: "e307", Tipo: Escenario, Nombre: "Mi criatura con ímpetu 2 es bloqueada por tres criaturas. ¿Cuánto crece?",
		Secciones: []Seccion{
			solucion("**+4/+4**: +2/+2 por cada bloqueadora después de la primera, y son dos."),
			porQue("Ímpetu cuenta las bloqueadoras después de la primera (702.23a), y se calcula una sola vez al resolverse (702.23b)."),
		},
		Relacionadas: []string{"impetu"},
	},
	{
		ID: "e308", Tipo: Escenario, Nombre: "Lanzo mi criatura con voracidad con X = 4 y un efecto hace que entre con un contador +1/+1 más. ¿Robo carta?",
		Secciones: []Seccion{
			solucion("**No**: cuenta el X que elegiste, 4, aunque entre con 5 contadores."),
			porQue("Voracidad roba si X es 5 o más (702.156a), y se mira el X elegido al lanzarla, no los contadores con los que entra (ruling oficial)."),
		},
		Relacionadas: []string{"voracidad"},
	},
	{
		ID: "e309", Tipo: Escenario, Nombre: "Mi comandante no es un Asesino. Si hace daño de combate a un jugador, ¿puedo usar parkour?",
		Secciones: []Seccion{
			solucion("**Sí**: vale cualquier comandante que controles."),
			porQue("Parkour pide daño de combate de una criatura Asesino o de un comandante que controlabas (702.173a)."),
		},
		Relacionadas: []string{"parkour", "comandante"},
	},
	{
		ID: "e310", Tipo: Escenario, Nombre: "Lanzo una carta de {7}{R}{R} con ofrenda de artefacto, sacrificando un artefacto de {2}. ¿Cuánto pago? ¿Cuándo puedo hacerlo?",
		Secciones: []Seccion{
			solucion("Pagas **{5}{R}{R}**, y puedes lanzarla cuando podrías lanzar un instantáneo."),
			porQue("Ofrenda rebaja el coste total en el coste de maná del sacrificado, el genérico con genérico (702.48c), y deja lanzar el hechizo como un instantáneo (702.48a)."),
		},
		Relacionadas: []string{"ofrenda"},
	},
	{
		ID: "e311", Tipo: Escenario, Nombre: "Lanzo un hechizo con demostrar, lo copio y el rival también. ¿En qué orden se resuelven?",
		Secciones: []Seccion{
			solucion("Primero la copia del rival, luego la tuya y al final el original."),
			porQue("Tu copia va a la pila encima del original y la del rival encima de la tuya (702.144a, ruling oficial), y la pila resuelve primero lo de arriba (405.5)."),
		},
		Relacionadas: []string{"demostrar", "pila"},
	},
	{
		ID: "e312", Tipo: Escenario, Nombre: "Con ondear lanzo gratis otra carta con el mismo nombre. ¿Su ondear también se dispara?",
		Secciones: []Seccion{
			solucion("**Sí**: la has lanzado, así que su ondear se dispara."),
			porQue("Ondear se dispara al lanzar el hechizo (702.60a), y las cartas que lanzas con él también se lanzan."),
		},
		Relacionadas: []string{"ondear"},
	},
	{
		ID: "e313", Tipo: Escenario, Nombre: "Se resuelve mi hechizo épico. ¿Puedo seguir jugando tierras y activando habilidades?",
		Secciones: []Seccion{
			solucion("**Sí**: épico solo te impide lanzar hechizos."),
			porQue("Épico prohíbe lanzar hechizos el resto de la partida (702.50a, 702.50b), y jugar una tierra no es lanzar (701.18a)."),
		},
		Relacionadas: []string{"epico"},
	},
	{
		ID: "e314", Tipo: Escenario, Nombre: "En una partida de Commander a cuatro uno de mis rivales ya ha perdido. ¿Cuánto me rebaja audacia? ¿Cambia el valor de maná?",
		Secciones: []Seccion{
			solucion("Te rebaja **{2}**, porque quedan dos oponentes. Su valor de maná no cambia."),
			porQue("Audacia cuesta {1} menos por cada oponente (702.125a), sin contar los que han dejado la partida (702.125b), y las rebajas no cambian el valor de maná (ruling oficial)."),
		},
		Relacionadas: []string{"audacia", "partida-multijugador"},
	},
	{
		ID: "e315", Tipo: Escenario, Nombre: "Este turno han muerto dos fichas del rival y una criatura mía. ¿Cuántas copias da tormenta sepulcral?",
		Secciones: []Seccion{
			solucion("**3**: cuentan todos los permanentes, de cualquier jugador, también las fichas."),
			porQue("Tormenta sepulcral copia por cada permanente que fue a un cementerio desde el campo de batalla este turno (702.69a), sin importar de quién o si era una ficha (ruling oficial)."),
		},
		Relacionadas: []string{"tormenta-sepulcral"},
	},
	{
		ID: "e316", Tipo: Escenario, Nombre: "Mi criatura sale de fase mientras ataca. ¿Sigue en el combate? ¿Conserva sus contadores?",
		Secciones: []Seccion{
			solucion("Sale del combate, pero conserva sus contadores y vuelve con ellos."),
			porQue("Un permanente que sale de fase sale del combate (702.26b), y no cambia de zona, así que no pierde sus contadores (702.26d)."),
		},
		Relacionadas: []string{"salir-de-fase"},
	},
	{
		ID: "e317", Tipo: Escenario, Nombre: "¿Puede mi criatura con caballería bloquear a una criatura normal?",
		Secciones: []Seccion{
			solucion("**Sí**: caballería solo limita quién puede bloquearla a ella."),
			porQue("Una criatura con caballería solo puede ser bloqueada por criaturas con caballería, pero puede bloquear a cualquiera (702.31b)."),
		},
		Relacionadas: []string{"caballeria", "se-desvanece"},
	},
	{
		ID: "e318", Tipo: Escenario, Nombre: "Solo ataqué a un planeswalker de un rival. ¿Cuenta para «al frente de batalla»?",
		Secciones: []Seccion{
			solucion("**No**: hay que haber atacado al jugador."),
			porQue("Al frente de batalla no tiene reglas propias (207.2c), y según los rulings no cuenta a un oponente si solo atacaste a sus planeswalkers o a las batallas que protegía (ruling oficial)."),
		},
		Relacionadas: []string{"al-frente-de-batalla"},
	},
	{
		ID: "e319", Tipo: Escenario, Nombre: "Robo mi primera carta del turno y después juego un permanente con descubrimientos. ¿Se dispara si robo otra?",
		Secciones: []Seccion{
			solucion("**Sí**: basta con controlarlo cuando robas la segunda carta."),
			porQue("Descubrimientos no tiene reglas propias (207.2c), y según los rulings no hace falta haberlo controlado al robar la primera (ruling oficial)."),
		},
		Relacionadas: []string{"descubrimientos"},
	},
	{
		ID: "e320", Tipo: Escenario, Nombre: "En un concilio secreto, ¿puedo decir que voy a votar una cosa y luego votar otra?",
		Secciones: []Seccion{
			solucion("**Sí**: antes de mostrar los votos se puede anunciar lo que se quiera, también mentir."),
			porQue("Concilio secreto no tiene reglas propias (207.2c), y según los rulings, antes de mostrar los votos se puede anunciar lo que vas a votar e incluso mentir; lo que no se puede es enseñar lo que has apuntado hasta que se muestran todos a la vez (ruling oficial)."),
		},
		Relacionadas: []string{"concilio-secreto", "votar"},
	},
	{
		ID: "e321", Tipo: Escenario, Nombre: "En multijugador pierde el jugador que me había robado una criatura. ¿La recupero?",
		Secciones: []Seccion{
			solucion("**Sí**: el efecto que le daba el control termina y la criatura vuelve a ti."),
			porQue("Cuando un jugador deja la partida terminan los efectos que le daban el control de objetos (800.4a)."),
		},
		Relacionadas: []string{"abandonar-la-partida", "partida-multijugador"},
	},
	{
		ID: "e322", Tipo: Escenario, Nombre: "En multijugador pierde un jugador que tiene un hechizo suyo en la pila. ¿Se resuelve?",
		Secciones: []Seccion{
			solucion("**No**: todo lo que es suyo deja la partida, también ese hechizo."),
			porQue("Cuando un jugador deja la partida, todo lo que es suyo la deja también; sus habilidades en la pila dejan de existir, y lo que controlara sin ser suyo, como un hechizo de otro jugador que lanzó él, se exilia (800.4a)."),
		},
		Relacionadas: []string{"abandonar-la-partida", "pila"},
	},
	{
		ID: "e323", Tipo: Escenario, Nombre: "Al comienzo de mi mantenimiento se disparan a la vez una habilidad mía y una del rival. ¿Cuál se resuelve primero?",
		Secciones: []Seccion{
			solucion("**La del rival**: tú pones la tuya en la pila primero y él pone la suya encima."),
			porQue("Las habilidades disparadas se ponen en la pila por orden de turno, empezando por el jugador activo (603.3b, 101.4), y la pila resuelve primero lo último que se puso (405.5)."),
		},
		Relacionadas: []string{"pila"},
	},
	{
		ID: "e324", Tipo: Escenario, Nombre: "Mi comandante tiene destello. ¿Puedo lanzarlo desde la zona de mando en el turno del rival? ¿Pago el impuesto?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos."),
			porQue("Puedes lanzar tu comandante desde la zona de mando pagando {2} más por cada vez anterior (903.8), y destello te deja lanzarlo cuando podrías lanzar un instantáneo (702.8a)."),
		},
		Relacionadas: []string{"comandante", "impuesto-de-comandante", "destello"},
	},
	{
		ID: "e325", Tipo: Escenario, Nombre: "Controlo el comandante de un rival y ataco con él a otro jugador. ¿Su daño cuenta como daño de comandante? Si muere, ¿puedo lanzarlo yo desde la zona de mando?",
		Secciones: []Seccion{
			solucion("Su daño **sí** cuenta como daño de comandante. Pero **no** puedes lanzarlo desde la zona de mando: solo su propietario."),
			porQue("Ser comandante es un atributo de la propia carta, no del objeto, así que lo sigue siendo la controle quien la controle (903.3), y lo que cuenta es el daño de combate de un mismo comandante (903.10a). Desde la zona de mando solo lo lanza su propietario (903.8)."),
		},
		Relacionadas: []string{"comandante", "dano-de-comandante"},
	},
	// --- Tanda 14 (v1.42.0): escenarios de Draft ---
	{
		ID: "e326", Tipo: Escenario, Nombre: "Hago dos mulligans en un duelo. ¿Con cuántas cartas me quedo?",
		Secciones: []Seccion{
			solucion("Con **5**: vuelves a robar 7 y pones 2 en el fondo de tu biblioteca, en el orden que quieras."),
			porQue("Cada mulligan barajas tu mano en la biblioteca y robas otra vez tantas cartas como tu mano inicial; después pones en el fondo una carta por cada mulligan que hayas hecho (103.5)."),
		},
		Relacionadas: []string{"mulligan"},
	},
	{
		ID: "e327", Tipo: Escenario, Nombre: "En un duelo, ¿roba carta en su primer turno el jugador que empieza?",
		Secciones: []Seccion{
			solucion("**No**: en una partida a dos, quien empieza se salta el robo de su primer turno."),
			porQue("En una partida de dos jugadores, el que juega primero se salta el paso de robar de su primer turno (103.8a)."),
		},
		Relacionadas: []string{"enfrentamiento", "mulligan"},
	},
	{
		ID: "e328", Tipo: Escenario, Nombre: "¿Puedo atacar o bloquear con una criatura girada?",
		Secciones: []Seccion{
			solucion("**No** a las dos: para atacar y para bloquear la criatura tiene que estar enderezada."),
			porQue("Las atacantes que se eligen tienen que estar enderezadas (508.1a), y las bloqueadoras también (509.1a)."),
		},
		Relacionadas: []string{"girar-y-enderezar", "vigilancia"},
	},
	{
		ID: "e329", Tipo: Escenario, Nombre: "¿Puede una criatura mía bloquear a dos atacantes? ¿Pueden dos criaturas mías bloquear a la misma?",
		Secciones: []Seccion{
			solucion("Una criatura solo bloquea a **una** atacante, salvo que una carta diga lo contrario. En cambio, **sí** pueden bloquear varias a la misma atacante."),
			porQue("Al declarar bloqueos, para cada bloqueadora se elige una criatura atacante a la que bloquea, y nada impide que varias elijan la misma (509.1a). Si la bloquean varias, la atacante reparte su daño entre ellas como quiera su controlador (510.1c)."),
		},
		Relacionadas: []string{"dano-letal"},
	},
	{
		ID: "e330", Tipo: Escenario, Nombre: "Lanzo un Aura sobre mi criatura y el rival la destruye en respuesta. ¿Qué pasa con el Aura?",
		Secciones: []Seccion{
			solucion("El Aura **no se resuelve** y va a tu cementerio."),
			porQue("Un hechizo de Aura tiene como objetivo lo que va a encantar (303.4a). Si al resolverse su objetivo ya no es legal, no se resuelve y va al cementerio de su propietario (608.3b). Excepción: si lo lanzaste con concesión, deja de ser un Aura y entra como criatura (608.3b, 702.103e)."),
		},
		Relacionadas: []string{"encantar", "objetivo"},
	},
	{
		ID: "e331", Tipo: Escenario, Nombre: "Muere mi criatura, que llevaba un Aura y un Equipo. ¿Qué pasa con ellos?",
		Secciones: []Seccion{
			solucion("El Aura va al cementerio; el Equipo **se queda** en el campo de batalla, sin anexar, y puedes equiparlo a otra criatura."),
			porQue("Un Aura que no está anexada a nada va al cementerio de su propietario (704.5m). Un Equipo anexado a una criatura que ya no está se desanexa y sigue en el campo de batalla (301.5c, 704.5n)."),
		},
		Relacionadas: []string{"encantar", "equipar"},
	},
	{
		ID: "e332", Tipo: Escenario, Nombre: "¿Puedo equipar en el turno del rival, o durante el combate?",
		Secciones: []Seccion{
			solucion("**No**, salvo que una carta diga otra cosa: equipar solo se activa como un conjuro, en tu fase principal y con la pila vacía."),
			porQue("Equipar es una habilidad activada que dice «activa esto solo como un conjuro», y solo sobre una criatura que controlas (702.6a); eso significa en tu fase principal, con prioridad y con la pila vacía (307.5)."),
		},
		Relacionadas: []string{"equipar"},
	},
	{
		ID: "e333", Tipo: Escenario, Nombre: "Mi criatura tiene dos contadores +1/+1 y le ponen un contador -1/-1. ¿Qué contadores le quedan?",
		Secciones: []Seccion{
			solucion("**Un contador +1/+1**: un +1/+1 y el -1/-1 se quitan a la vez."),
			porQue("Si un permanente tiene contadores +1/+1 y -1/-1, se quitan por parejas hasta que solo quede de un tipo; es una acción basada en estado (704.5q)."),
		},
		Relacionadas: []string{"contadores-mas-menos"},
	},
	{
		ID: "e334", Tipo: Escenario, Nombre: "El rival devuelve mi ficha de criatura a mi mano. ¿Puedo volver a lanzarla?",
		Secciones: []Seccion{
			solucion("**No**: llega a tu mano, pero deja de existir en cuanto se comprueban las acciones basadas en estado, antes de que nadie pueda lanzar nada."),
			porQue("Una ficha que está en otra zona que no sea el campo de batalla deja de existir (111.7, 704.5d), y no puede volver al campo de batalla (111.8). Las habilidades que se disparan al moverla sí se disparan (111.7)."),
		},
		Relacionadas: []string{"ficha"},
	},
	{
		ID: "e335", Tipo: Escenario, Nombre: "El rival no tiene criaturas. ¿Puedo lanzar igualmente mi «destruye la criatura objetivo» para descartarme de él?",
		Secciones: []Seccion{
			solucion("Solo si hay alguna criatura en el campo de batalla: si tú tienes una, puedes lanzarlo, pero tendrás que elegirla a ella y la destruirás. Si no hay ninguna criatura, o el hechizo pide una que no controles y el rival no tiene, **no** puedes lanzarlo."),
			porQue("Al lanzar un hechizo hay que elegir un objetivo adecuado para cada «objetivo» que pida (601.2c). Si no puedes, el lanzamiento es ilegal y todo vuelve a como estaba (601.2, 734.1)."),
		},
		Relacionadas: []string{"objetivo"},
	},
	{
		ID: "e336", Tipo: Escenario, Nombre: "Mi hechizo dice «Destruye la criatura objetivo. Ganas 3 vidas». En respuesta, la criatura se vuelve indestructible. ¿Gano las vidas?",
		Secciones: []Seccion{
			solucion("**Sí**: la criatura sigue siendo un objetivo legal, así que el hechizo se resuelve. No se destruye, pero ganas las 3 vidas."),
			porQue("Ser indestructible no hace ilegal el objetivo; el hechizo se resuelve normalmente (608.2b) y solo falla la parte de destruir (702.12b)."),
		},
		Relacionadas: []string{"indestructible", "objetivo"},
	},
	{
		ID: "e337", Tipo: Escenario, Nombre: "Mi hechizo dice «Destruye la criatura objetivo. Ganas 3 vidas». En respuesta, el rival sacrifica esa criatura. ¿Gano las vidas?",
		Secciones: []Seccion{
			solucion("**No**: su único objetivo ya no es legal, así que el hechizo no se resuelve y no pasa nada de lo que dice."),
			porQue("Si todos los objetivos de un hechizo son ilegales al resolverse, no se resuelve y va al cementerio (608.2b). Un objetivo que ya no está en la zona en la que estaba es ilegal (608.2b)."),
		},
		Relacionadas: []string{"objetivo", "sacrificar"},
	},
	{
		ID: "e338", Tipo: Escenario, Nombre: "Mi criatura es indestructible. ¿Se salva si la exilian o si me obligan a sacrificarla?",
		Secciones: []Seccion{
			solucion("**No**: indestructible solo impide que la destruyan."),
			porQue("Un permanente indestructible no puede ser destruido (702.12b), pero exiliarlo o sacrificarlo no es destruirlo (701.8b). Tampoco la salva si su resistencia queda en 0 o menos, porque eso tampoco es destruirla (704.5f)."),
		},
		Relacionadas: []string{"indestructible", "exiliar", "sacrificar"},
	},
	{
		ID: "e339", Tipo: Escenario, Nombre: "Mi criatura tiene «cuando esta criatura muera…» y el rival la exilia. ¿Se dispara?",
		Secciones: []Seccion{
			solucion("**No**: morir es ir al cementerio desde el campo de batalla, y la han exiliado."),
			porQue("«Morir» significa ir a un cementerio desde el campo de batalla (700.4)."),
		},
		Relacionadas: []string{"morir", "exiliar"},
	},
	{
		ID: "e340", Tipo: Escenario, Nombre: "Me contrarrestan una criatura que tiene «cuando esta criatura entre…». ¿Se dispara? ¿Dónde va la carta?",
		Secciones: []Seccion{
			solucion("**No** se dispara, porque nunca ha entrado. La carta va a tu cementerio, salvo que el contrahechizo diga que va a otra zona."),
			porQue("Las habilidades de «cuando entre» se disparan cuando el permanente entra en el campo de batalla (603.6a), y un hechizo contrarrestado no se resuelve y va al cementerio de su propietario (701.6a)."),
		},
		Relacionadas: []string{"contrarrestar"},
	},
	{
		ID: "e341", Tipo: Escenario, Nombre: "Termino mi turno con 9 cartas en la mano. ¿Qué pasa?",
		Secciones: []Seccion{
			solucion("En el paso de limpieza **descartas 2**, las que tú elijas, hasta quedarte con 7."),
			porQue("En el paso de limpieza, si el jugador activo tiene más cartas que su tamaño máximo de mano, normalmente siete, descarta hasta quedarse en ese número, sin usar la pila (514.1), y elige él qué cartas (701.9b). Solo le pasa al jugador del turno."),
		},
		Relacionadas: []string{"final-del-turno", "descartar"},
	},
	{
		ID: "e342", Tipo: Escenario, Nombre: "¿Mi mazo de draft tiene que tener exactamente 40 cartas? ¿Puedo añadir tierras básicas que no he elegido?",
		Secciones: []Seccion{
			solucion("Tiene que tener **40 o más**, sin máximo. Y **sí**: además de lo que elegiste en el draft, puedes añadir las tierras básicas que quieras."),
			porQue("En Limitado el mazo tiene como mínimo 40 cartas y se construye solo con el producto abierto y tierras básicas (100.2b); la regla no pone máximo ni límite de copias de las básicas."),
		},
		Relacionadas: []string{"mazo-de-draft"},
	},
	{
		ID: "e343", Tipo: Escenario, Nombre: "Ataqué con mi criatura con vigilancia. ¿Puede bloquear en el turno del rival?",
		Secciones: []Seccion{
			solucion("**Sí**: no se giró al atacar, así que sigue enderezada."),
			porQue("Atacar no gira a las criaturas con vigilancia (702.20b), y para bloquear basta con estar enderezada (509.1a)."),
		},
		Relacionadas: []string{"vigilancia"},
	},
	{
		ID: "e344", Tipo: Escenario, Nombre: "Gano el control de una criatura del rival hasta el final del turno. ¿Puede atacar?",
		Secciones: []Seccion{
			solucion("Solo si tiene **prisa**: la acabas de conseguir. Por eso los efectos de este tipo suelen darle prisa y enderezarla."),
			porQue("Una criatura solo puede atacar si la controlas de forma continua desde el comienzo de tu turno, salvo que tenga prisa (302.6, 702.10b)."),
		},
		Relacionadas: []string{"mareo-de-invocacion", "prisa"},
	},
	{
		ID: "e345", Tipo: Escenario, Nombre: "Mi hechizo dice «hace 3 de daño a la criatura objetivo». ¿Puedo apuntar a una criatura mía?",
		Secciones: []Seccion{
			solucion("**Sí**: «criatura objetivo» vale cualquier criatura del campo de batalla, tuya o del rival, salvo que el hechizo diga otra cosa o que la criatura no pueda ser objetivo."),
			porQue("El objetivo tiene que cumplir lo que pide el hechizo (601.2c), y «criatura objetivo» no dice de quién (115.1a). Antimaleficio solo impide que te apunten los oponentes (702.11b), pero velo y protección también te lo impiden a ti (702.18a, 702.16b)."),
		},
		Relacionadas: []string{"objetivo"},
	},
	// --- Tanda 15 (v1.44.0): ¿se puede contrarrestar? Lanzar, poner en el campo y qué usa la pila ---
	{
		ID: "e346", Tipo: Escenario, Nombre: "El rival usa ninjutsu. ¿Puedo contrarrestar al ninja con un contrahechizo? ¿Puedo destruirlo antes de que haga daño?",
		Secciones: []Seccion{
			solucion("Con un contrahechizo, **no**: el ninja no se lanza, así que no hay hechizo que contrarrestar. Se puede contrarrestar la habilidad de ninjutsu con una carta que contrarreste habilidades, y entonces el ninja y la criatura devuelta se quedan en la mano del rival. Destruirlo, **sí**: cuando la habilidad se resuelve, hay prioridad antes del daño de combate. Lo que no puedes es responder matando a la criatura que devuelve, porque ya está en su mano."),
			porQue("Ninjutsu es una habilidad activada que pone la carta en el campo de batalla (702.49a), así que el ninja nunca es un hechizo (112.1), y lo que solo contrarresta hechizos no afecta a las habilidades (113.9). Devolver al atacante es parte del coste, que se paga al activarla y no se recupera aunque contrarresten la habilidad (701.6b). Cuando algo se resuelve, el jugador activo recibe prioridad (117.3b), y el paso no termina hasta que todos pasan seguidos (117.4)."),
		},
		Relacionadas: []string{"ninjutsu", "contrarrestar", "pila"},
	},
	{
		ID: "e347", Tipo: Escenario, Nombre: "Ya se ha hecho el daño de combate. ¿Puedo usar ninjutsu para devolver a mi mano un atacante no bloqueado?",
		Secciones: []Seccion{
			solucion("**Sí**: puedes activarlo en el paso de daño de combate o en el de final del combate. El atacante vuelve a tu mano, pero el ninja entra con el daño ya hecho, así que normalmente no hace daño. Sus habilidades de «cuando entre» sí se disparan."),
			porQue("Ninjutsu se puede activar en el paso de declarar bloqueadoras, en el de daño de combate o en el de final del combate, y como el daño se hace todo a la vez, si esperas el ninja no suele hacer daño (ruling oficial). La criatura sigue siendo un atacante no bloqueado hasta que termina el combate (509.1h, 511.3). Las habilidades de «cuando entre» se disparan entre como entre el permanente (603.6a)."),
		},
		Relacionadas: []string{"ninjutsu"},
	},
	{
		ID: "e348", Tipo: Escenario, Nombre: "Pongo a mi comandante en el campo de batalla con ninjutsu de comandante desde la zona de mando. ¿Pago el impuesto? ¿Sube para la próxima vez?",
		Secciones: []Seccion{
			solucion("**No** a las dos: no pagas el impuesto y no cuenta para el que pagarás la próxima vez que lo lances."),
			porQue("El impuesto se suma al lanzar el comandante desde la zona de mando y cuenta las veces que lo has lanzado desde allí (903.8). Ninjutsu de comandante es una habilidad activada que lo pone en el campo de batalla sin lanzarlo (702.49d, ruling oficial)."),
		},
		Relacionadas: []string{"ninjutsu", "impuesto-de-comandante"},
	},
	{
		ID: "e349", Tipo: Escenario, Nombre: "El rival lanza una criatura con «Este hechizo no puede ser contrarrestado». ¿Puedo responderle? ¿Puedo destruirla cuando entre?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos. Mientras está en la pila puedes responder con lo que quieras; lo único que no sirve es contrarrestarla. Cuando se resuelve es un permanente como cualquier otro, y puedes destruirlo, exiliarlo o devolverlo a la mano. Sus habilidades de «cuando entre» no están protegidas: se pueden contrarrestar con una carta que contrarreste habilidades."),
			porQue("«No puede ser contrarrestado» funciona mientras el hechizo está en la pila (113.6g) y solo impide contrarrestarlo (101.2): el hechizo no se resuelve hasta que todos los jugadores pasan la prioridad seguidos (117.4). Al resolverse deja de ser un hechizo (112.1). La protección del hechizo no pasa a sus habilidades disparadas: una habilidad es incontrarrestable si lo dice ella misma (603.1a) o si lo dice otro efecto, y si no, se contrarresta con efectos que contrarrestan habilidades (113.9)."),
		},
		Relacionadas: []string{"contrarrestar", "pila"},
	},
	{
		ID: "e350", Tipo: Escenario, Nombre: "¿Puedo usar un Contrahechizo («Contrarresta el hechizo objetivo») contra una habilidad activada o disparada?",
		Secciones: []Seccion{
			solucion("**No**: una habilidad no es un hechizo. Hacen falta cartas que contrarresten habilidades, como Reprimir («Contrarresta la habilidad objetivo activada o disparada»). Las habilidades estáticas no se pueden contrarrestar con nada, y las de maná tampoco, porque no usan la pila."),
			porQue("Las habilidades activadas y disparadas de la pila no son hechizos, así que no las afecta lo que solo contrarresta hechizos, y las estáticas no usan la pila (113.9). Las habilidades de maná se resuelven en cuanto se activan, sin pasar por la pila (605.3b)."),
		},
		Relacionadas: []string{"contrarrestar", "pila"},
	},
	{
		ID: "e351", Tipo: Escenario, Nombre: "Pongo en el campo de batalla una criatura de mi cementerio con un efecto. ¿Se disparan mis habilidades de «siempre que lances un hechizo de criatura»? ¿Y su «cuando entre»?",
		Secciones: []Seccion{
			solucion("Las de «siempre que lances», **no**, porque no la has lanzado. Su «cuando entre», **sí**."),
			porQue("Lo que se dispara al lanzar un hechizo se dispara cuando terminas de lanzarlo (601.2i), y una carta que va directamente al campo de batalla nunca es un hechizo, porque un hechizo es una carta en la pila (112.1). Las habilidades de «cuando entre» se disparan entre como entre el permanente (603.6a)."),
		},
		Relacionadas: []string{"lanzar"},
	},
	{
		ID: "e352", Tipo: Escenario, Nombre: "Lanzo una criatura con cascada y el rival la contrarresta. ¿Hago la cascada igual? ¿Puede contrarrestar también lo que lance con ella?",
		Secciones: []Seccion{
			solucion("La cascada se hace **igual**: se dispara al lanzar el hechizo y se resuelve antes que él, aunque lo contrarresten. Y **sí**: lo que lanzas con la cascada es un hechizo normal, aunque no pagues su coste, así que se puede contrarrestar."),
			porQue("Cascada es una habilidad disparada que se dispara al lanzar el hechizo (702.85a) y existe en la pila con independencia de él (113.7a), así que se resuelve aunque contrarresten el hechizo (ruling oficial). La carta que encuentras se lanza (702.85a), así que va a la pila como hechizo (112.1) y se puede contrarrestar (701.6a)."),
		},
		Relacionadas: []string{"cascada", "contrarrestar"},
	},
	{
		ID: "e353", Tipo: Escenario, Nombre: "El rival contrarresta mi hechizo con tormenta. ¿Hago las copias? ¿Puede contrarrestarlas?",
		Secciones: []Seccion{
			solucion("**Sí**, haces las copias, porque la tormenta se dispara al lanzar el hechizo. Cada copia es un hechizo que se puede contrarrestar, pero una a una: contrarrestar el original no afecta a las copias. Si el rival contrarresta la habilidad de tormenta con una carta que contrarresta habilidades, no hay copias."),
			porQue("Tormenta es una habilidad disparada que se dispara al lanzar el hechizo (702.40a) y existe en la pila con independencia de él (113.7a). Una copia de un hechizo también es un hechizo (707.10), y hay que contrarrestar cada copia por separado (ruling oficial). Si se contrarresta la habilidad, no se pone ninguna copia en la pila (ruling oficial)."),
		},
		Relacionadas: []string{"tormenta", "contrarrestar"},
	},
	{
		ID: "e354", Tipo: Escenario, Nombre: "Quito el último contador de tiempo de mi carta suspendida y la lanzo. ¿Me la pueden contrarrestar?",
		Secciones: []Seccion{
			solucion("**Sí**: la lanzas sin pagar su coste de maná, pero es un hechizo normal y se puede contrarrestar. Si te la contrarrestan, va a tu cementerio."),
			porQue("Al quitarle el último contador puedes jugarla sin pagar su coste de maná (702.62a). Lanzarla la pone en la pila como hechizo (112.1), y un hechizo contrarrestado va al cementerio de su propietario (701.6a)."),
		},
		Relacionadas: []string{"suspender", "contrarrestar"},
	},
	{
		ID: "e355", Tipo: Escenario, Nombre: "El rival lanza un encantamiento que da -1/-1 a mis criaturas. ¿Puedo salvar a mis criaturas 1/1 cuando ya esté en el campo de batalla?",
		Secciones: []Seccion{
			solucion("Cuando ya está en el campo, **no**: su habilidad estática se aplica al momento y tus 1/1 mueren antes de que nadie pueda hacer nada. Tienes que actuar **en respuesta al hechizo**, mientras está en la pila, por ejemplo contrarrestándolo."),
			porQue("Las habilidades estáticas no usan la pila y no se pueden contrarrestar (113.9), y se aplican mientras el permanente esté en el campo de batalla (604.2). Una criatura con resistencia 0 o menos va al cementerio como acción basada en estado (704.5f), y eso se hace antes de que ningún jugador reciba prioridad (117.5)."),
		},
		Relacionadas: []string{"acciones-basadas-en-estado", "pila"},
	},
	{
		ID: "e356", Tipo: Escenario, Nombre: "Mi criatura va a morir en el combate. ¿Puedo sacrificarla justo después de que haga su daño?",
		Secciones: []Seccion{
			solucion("**No**: el daño de combate se hace de golpe y no hay ningún momento entre asignarlo y hacerlo. Si la sacrificas antes, no hace daño; después, ya habrá muerto. Solo si alguna criatura tiene daña primero o daña dos veces hay dos pasos de daño, con prioridad entre ellos."),
			porQue("Todo el daño de combate asignado se hace a la vez, como acción de turno que no usa la pila, y nadie puede lanzar ni activar nada entre medias (510.2). La criatura con daño letal se destruye como acción basada en estado antes de que nadie reciba prioridad (704.5g, 117.5). Con daña primero o daña dos veces hay un segundo paso de daño de combate (510.4)."),
		},
		Relacionadas: []string{"dano-letal", "dana-primero"},
	},
	{
		ID: "e357", Tipo: Escenario, Nombre: "El rival me lanza una Fuga de maná («Contrarresta el hechizo objetivo a menos que su controlador pague {3}»). ¿Puedo girar tierras en ese momento para pagar?",
		Secciones: []Seccion{
			solucion("**Sí**: cuando se resuelve la Fuga de maná puedes sacar maná de tus tierras y pagar {3}. Si no puedes o no quieres pagar, tu hechizo queda contrarrestado."),
			porQue("Las habilidades de maná se pueden activar siempre que una regla o un efecto pida pagar maná, también en mitad de la resolución de un hechizo (117.1d, 605.3a). El hechizo sigue sus instrucciones en el orden escrito (608.2c)."),
		},
		Relacionadas: []string{"contrarrestar"},
	},
	{
		ID: "e358", Tipo: Escenario, Nombre: "Contrarresto la habilidad de «cuando entre» de una criatura con una carta que contrarresta habilidades. ¿Qué pasa con la criatura?",
		Secciones: []Seccion{
			solucion("La criatura **se queda** en el campo de batalla: solo se anula lo que iba a hacer esa habilidad."),
			porQue("La habilidad se disparó porque la criatura ya había entrado (603.6a). Contrarrestarla la quita de la pila sin que haga nada (701.6a), y la habilidad existe en la pila con independencia de su fuente (113.7a)."),
		},
		Relacionadas: []string{"contrarrestar"},
	},
	{
		ID: "e359", Tipo: Escenario, Nombre: "Mi hechizo «no puede ser contrarrestado», pero el rival le da antimaleficio a su objetivo en respuesta. ¿Se resuelve?",
		Secciones: []Seccion{
			solucion("**No**: si todos sus objetivos son ilegales, no se resuelve y va a tu cementerio. Que no pueda ser contrarrestado no lo salva, porque nadie lo está contrarrestando."),
			porQue("Al resolverse, el hechizo comprueba sus objetivos y, si todos son ilegales, no se resuelve (608.2b). Una criatura con antimaleficio no puede ser objetivo de lo que controlan sus oponentes (702.11b). «No puede ser contrarrestado» solo impide contrarrestarlo (101.2, 113.6g)."),
		},
		Relacionadas: []string{"objetivo", "antimaleficio"},
	},
	{
		ID: "e360", Tipo: Escenario, Nombre: "Me contrarrestan el comandante que lancé desde la zona de mando. ¿Vuelve a la zona de mando? ¿La próxima vez pago más impuesto?",
		Secciones: []Seccion{
			solucion("**Sí** a las dos: va a tu cementerio y puedes devolverlo a la zona de mando, y esa vez cuenta para el impuesto aunque te lo contrarrestaran."),
			porQue("Un hechizo contrarrestado va al cementerio de su propietario (701.6a), y si un comandante llega al cementerio, su propietario puede ponerlo en la zona de mando como acción basada en estado (903.9a). El impuesto cuenta las veces que lo has lanzado desde la zona de mando (903.8), y el comandante ya se había lanzado antes de que lo contrarrestaran (601.2i)."),
		},
		Relacionadas: []string{"impuesto-de-comandante", "volver-a-la-zona-de-mando"},
	},
	{
		ID: "e361", Tipo: Escenario, Nombre: "Se me pasó contrarrestar la criatura del rival y ya se ha resuelto. ¿Puedo contrarrestarla ahora?",
		Secciones: []Seccion{
			solucion("**No**: una vez resuelta ya no es un hechizo, sino un permanente, y solo se puede contrarrestar lo que está en la pila. Tendrás que destruirla, exiliarla o devolverla a la mano."),
			porQue("Un hechizo es una carta en la pila y deja de serlo cuando se resuelve (112.1); si es de permanente, al resolverse entra en el campo de batalla (608.3a). Contrarrestar es quitar un hechizo o una habilidad de la pila (701.6a)."),
		},
		Relacionadas: []string{"contrarrestar", "pila"},
	},
	{
		ID: "e362", Tipo: Escenario, Nombre: "El rival activa una habilidad de lealtad y yo destruyo el planeswalker en respuesta. ¿Se resuelve la habilidad?",
		Secciones: []Seccion{
			solucion("**Sí**, se resuelve igual. Y el rival no recupera los contadores de lealtad que quitó para activarla."),
			porQue("Una habilidad activada existe en la pila con independencia de su fuente, y destruir la fuente no la afecta (113.7a). Poner o quitar los contadores de lealtad es el coste de la habilidad (606.4), y se paga al activarla (602.2b)."),
		},
		Relacionadas: []string{"planeswalker", "pila"},
	},
	{
		ID: "e363", Tipo: Escenario, Nombre: "Busco en mi biblioteca una carta y la pongo en mi mano. ¿Tengo que enseñársela al rival?",
		Secciones: []Seccion{
			solucion("**No**, salvo que la carta diga que la muestres. Muchas cartas que buscan algo concreto lo piden con «muéstrala»."),
			porQue("Si la instrucción de buscar no dice que muestres lo que encuentras, no se muestra (701.23e). Por ejemplo, con el Tutor demoníaco no la enseñas (ruling oficial)."),
		},
		Relacionadas: []string{"buscar"},
	},
	{
		ID: "e364", Tipo: Escenario, Nombre: "Pongo en mi mano una carta que he buscado en mi biblioteca. ¿Cuenta como robarla?",
		Secciones: []Seccion{
			solucion("**No**: no la robas, así que no se dispara lo de «siempre que robes una carta»."),
			porQue("Robar es poner en tu mano la primera carta de tu biblioteca (121.1). La carta que buscas va directamente a la mano sin robarla (ruling oficial)."),
		},
		Relacionadas: []string{"buscar"},
	},
	{
		ID: "e365", Tipo: Escenario, Nombre: "Tengo un Vehículo con metal viviente. ¿Puede bloquear en el turno del rival?",
		Secciones: []Seccion{
			solucion("**Normalmente no**: metal viviente lo hace criatura solo durante tu turno, y ninguna carta con metal viviente tiene tripular. Solo podría bloquear si otro efecto lo convierte en criatura en el turno del rival, como uno que convierte en criaturas los artefactos que no lo son."),
			porQue("Metal viviente lo hace criatura artefacto durante tu turno (702.161a), y para bloquear hay que ser una criatura (506.3). Un efecto que convierte en criaturas los artefactos que no lo son sí le afecta en el turno de un rival (ruling oficial)."),
		},
		Relacionadas: []string{"metal-viviente"},
	},
	{
		ID: "e366", Tipo: Escenario, Nombre: "Mi criatura con venenoso 1 le hace 3 de daño de combate al rival. ¿Cuántos contadores de veneno recibe? ¿Pierde vidas?",
		Secciones: []Seccion{
			solucion("Recibe **un** contador, haga el daño que haga, y además pierde las 3 vidas."),
			porQue("Venenoso N da N contadores cada vez que la criatura hace daño de combate a un jugador, sin contar cuánto daño (702.70a, ruling oficial). El daño de una fuente sin infectar quita vidas con normalidad (120.3a)."),
		},
		Relacionadas: []string{"venenoso", "contadores-de-veneno"},
	},
	{
		ID: "e367", Tipo: Escenario, Nombre: "Me enfrento a una decisión villanesca: sacrificar una criatura que no sea ficha, o perder 2 vidas y que el rival robe dos cartas. No tengo criaturas. ¿Puedo elegir sacrificar?",
		Secciones: []Seccion{
			solucion("**Sí**: puedes elegir la opción que no puedes cumplir. Se hace lo que se pueda de ella, que aquí es nada."),
			porQue("Ante una decisión villanesca se puede elegir una opción ilegal o imposible, y se hace todo lo que se pueda de ella (701.55b). Es una excepción a la regla general, que no deja elegir una opción imposible (608.2d)."),
		},
		Relacionadas: []string{"decision-villanesca"},
	},
	{
		ID: "e368", Tipo: Escenario, Nombre: "Mi Gema del Alma apropiada sale del campo de batalla y vuelve. ¿Sigue apropiada?",
		Secciones: []Seccion{
			solucion("**No**: vuelve sin apropiar y su habilidad de ∞ no funciona hasta que la apropies otra vez."),
			porQue("Un permanente apropiado sigue así hasta que deja el campo de batalla (701.64b), y al cambiar de zona es un objeto nuevo, sin relación con el anterior (400.7). La habilidad de ∞ solo funciona mientras esté apropiado (702.186b)."),
		},
		Relacionadas: []string{"apropiarse", "infinito"},
	},
}
