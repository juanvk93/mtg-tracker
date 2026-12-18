// Paquete version contiene la información de versión y changelog de la aplicación
package version

// Version actual de la aplicación
const Version = "1.48.0"

// EntradaChangelog representa una entrada del registro de cambios
type EntradaChangelog struct {
	Version string
	Fecha   string
	Cambios []string
}

// Changelog devuelve la lista completa de cambios ordenada de más reciente a más antiguo
func Changelog() []EntradaChangelog {
	return []EntradaChangelog{
		{
			Version: "1.48.0",
			Fecha:   "2026-12-18",
			Cambios: []string{
				"Logros: 7 títulos nuevos pensados para que no se los lleven siempre los primeros: Azote del líder (más victorias contra el líder), Hueso duro (mejor win rate contra el podio sin ser del podio), Camino más duro (rivales con más Elo medio), Revelación (la mayor mejora de la primera a la segunda mitad de la temporada), Original (combinaciones de colores que nadie más jugó), Equilibrista (más cara a cara empatados) y Sale de fase (menos drafts jugados)",
				"Logros: 6 insignias nuevas: Aguafiestas (ganar al ganador de un draft), David contra Goliat (ganar al de más Elo siendo el de menos), Tras la tormenta (un buen draft después de uno malo), Por fin (ganar por primera vez a quien ya te había ganado 2 veces), El retorno (volver tras perderse 2 drafts y ganar) y Primera victoria",
			},
		},
		{
			Version: "1.47.0",
			Fecha:   "2026-12-17",
			Cambios: []string{
				"Cartas de temporada con aspecto de carta de Magic: borde negro, marco de color con textura, barras de nombre y tipo biseladas, coste con las bolitas de maná, caja de texto de pergamino con letra con remate, ambientación en cursiva, fuerza/resistencia (victorias/derrotas) sobre la esquina y línea de información en el borde",
				"La carta ya no lleva emojis ni la fila de insignias (siguen en la vitrina del perfil)",
			},
		},
		{
			Version: "1.46.1",
			Fecha:   "2026-12-15",
			Cambios: []string{
				"Reglamento: el sobre de «Enviar una duda» sale del mismo tamaño que el resto de iconos (se veía muy pequeño)",
			},
		},
		{
			Version: "1.46.0",
			Fecha:   "2026-12-15",
			Cambios: []string{
				"Emparejamientos: pasan a la página de la sesión, con un botón «Sugerir emparejamientos» que cualquiera puede pulsar. Enseña la siguiente ronda, quién descansa, cuántos enfrentamientos van jugados y quién ya ha jugado contra todos, calculado con los resultados guardados",
				"Registrar resultados vuelve a ser solo el formulario: sin el panel de rondas, y «Guardar resultados» lleva siempre a la página de la sesión. La casilla «Rondas sugeridas» sigue decidiendo si la sesión ofrece emparejamientos",
				"Fuera la lista de rondas «Después»",
			},
		},
		{
			Version: "1.45.0",
			Fecha:   "2026-12-15",
			Cambios: []string{
				"Admin: nueva opción «Rondas sugeridas» al crear una sesión (y en Registrar resultados), solo con «Cada pareja se enfrenta una sola vez»",
				"Admin: con ella, Registrar resultados enseña un panel con la siguiente ronda, quién descansa y las rondas que faltan, calculadas con quién juega y los enfrentamientos que ya tienen ganador. Es orientativo: si se juega en otro orden, se recalcula al marcar los resultados, sin guardar",
				"Las rondas usan el mínimo de rondas posible desde cero y, a mitad de draft, como mucho una más que el mínimo",
				"Con las rondas sugeridas, guardar a mitad de draft (con enfrentamientos pendientes) vuelve a Registrar resultados en vez de ir a la página de la sesión",
			},
		},
		{
			Version: "1.44.0",
			Fecha:   "2026-12-15",
			Cambios: []string{
				"Reglamento, tanda 15: 23 escenarios nuevos (E346–E368) sobre qué se puede contrarrestar y qué usa la pila: ninjutsu, hechizos que no pueden ser contrarrestados, contrarrestar habilidades, cascada, tormenta, suspender, habilidades estáticas, daño de combate, comandantes contrarrestados, buscar en la biblioteca…",
				"Reglamento: 17 fichas nuevas con todo lo que faltaba de las acciones y habilidades del reglamento oficial: Buscar, Apropiarse e Infinito (∞), Enfrentarse a una decisión villanesca, Absorber, Cambio de aura, Frenesí, Venenoso y Transfigurar, y, con su nombre habitual porque solo hay cartas en inglés, Asistir, Agenda oculta, Metal viviente, Convertir, More Than Meets the Eye, Viajar en el tiempo, Paradoja y Rompereglas",
				"Reglamento: la ficha Corrupto aclara que no está en la lista oficial de palabras de habilidad",
				"Colecciones: Battlebond muestra Asistir, y Commander Legends, Commander Masters y The List muestran Camarada en vez de Elegir un Trasfondo",
			},
		},
		{
			Version: "1.43.5",
			Fecha:   "2026-12-15",
			Cambios: []string{
				"Seguridad: Row Level Security activado en todas las tablas al arrancar, para que la API pública de Supabase no pueda leerlas ni escribirlas (la app sigue funcionando igual)",
			},
		},
		{
			Version: "1.43.4",
			Fecha:   "2026-12-13",
			Cambios: []string{
				"Admin: los bloques del panel, en un orden nuevo: mantener despierto, nueva sesión, próximo draft, dudas, nuevo jugador y nueva temporada; después jugadores, sesiones, temporadas, backup, zona peligrosa y versión",
				"Admin: el botón «Cerrar sesión» pasa al final del panel, a todo el ancho y en rojo como el de Farewell",
			},
		},
		{
			Version: "1.43.3",
			Fecha:   "2026-12-13",
			Cambios: []string{
				"Admin: en el móvil, la lista de sesiones ya no corta los botones (se oculta la columna de colección y «Resultados» queda solo con el lápiz)",
			},
		},
		{
			Version: "1.43.2",
			Fecha:   "2026-12-13",
			Cambios: []string{
				"Admin: la tarjeta «Versión» pasa al final del panel, después de la lista de jugadores",
			},
		},
		{
			Version: "1.43.1",
			Fecha:   "2026-12-13",
			Cambios: []string{
				"Admin: tarjeta «Versión» con la versión desplegada, las novedades de las últimas versiones y el enlace al changelog completo (en el móvil la versión de la barra está oculta)",
			},
		},
		{
			Version: "1.43.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Perfil: gráfica con la evolución del Elo draft a draft, con la línea de 1500 como referencia; en el móvil se abre mostrando el último draft",
				"Perfil: tabla «Contra cada rival» con las victorias, derrotas y win rate frente a cada rival activo",
			},
		},
		{
			Version: "1.42.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: 20 escenarios nuevos con las dudas más típicas de un draft (E326–E345): mulligan, quién roba en el primer turno, bloquear con criaturas giradas o a varias atacantes, Auras y Equipos cuando muere la criatura, contadores +1/+1 y -1/-1, fichas que vuelven a la mano, hechizos sin objetivo legal, indestructible frente a exiliar o sacrificar, «cuando muera» y «cuando entre», tamaño de mano y de mazo",
			},
		},
		{
			Version: "1.41.1",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: revisión completa de las 646 fichas y escenarios anteriores contra las reglas y los rulings oficiales; se corrigen 2 citas o afirmaciones erróneas y 52 matices (excepciones con prisa, arrolla, leer adelante, multijugador…)",
				"Admin: en el móvil el panel ya no se sale por la derecha (el campo de fecha y hora ensanchaba la columna)",
				"Portada: la misma distancia entre la cabecera y todos los paneles",
			},
		},
		{
			Version: "1.41.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: las acciones básicas que faltaban, como lanzar, jugar, activar, descartar, mostrar, barajar, girar y enderezar, anexar e intercambiar, más predestinar y triplicar",
				"Mecánicas antiguas y raras: Escuadra, Ímpetu, Voracidad, Parkour, Ofrenda, Demostrar, Ondear, Épico, Audacia, Tormenta sepulcral, Fortificar, Caballería y salir de fase, y las palabras de habilidad Grandeza, Recolectar, Concilio secreto, Voluntad de los Planeswalkers, Al frente de batalla y Descubrimientos",
				"31 escenarios nuevos (E295–E325), también de multijugador y Commander: qué pasa si pierde quien te robó una criatura, el orden de las habilidades de varios jugadores o el comandante de un rival que controlas",
				"El panel del líder del ranking tiene el mismo degradado turquesa que el del próximo draft",
				"Perfil: el win rate y la racha actual se ven en grande, con su color, y hay una tarjeta nueva con los drafts ganados",
			},
		},
		{
			Version: "1.40.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: botón «Enviar una duda» para mandar una pregunta de reglas desde la mesa, con tu nombre si quieres. Si una búsqueda no encuentra nada, se puede enviar como duda. Caben 10 pendientes: con la bandeja llena, la nueva se descarta y se avisa",
				"Admin: las dudas recibidas, para marcarlas como resueltas o borrarlas. Las respuestas llegarán como escenarios en la siguiente tanda del reglamento",
				"Reglamento: «Hazte un test», rondas de 10 escenarios al azar. Piensas la respuesta, ves la solución y marcas si acertaste; al final, tu puntuación, tu mejor marca y los escenarios para repasar",
			},
		},
		{
			Version: "1.39.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: nuevo modo «Cartas» junto al buscador para consultar cualquier carta por su nombre en español o en inglés, aunque se escriba sin tildes",
				"De cada carta: su imagen, el texto de su impresión en español más reciente, el texto oficial actualizado en inglés (Oracle) y enlaces a las fichas del reglamento de sus mecánicas",
				"También sus rulings oficiales de Wizards, en inglés y sin traducir. Los datos vienen de Scryfall, así que este modo necesita conexión",
			},
		},
		{
			Version: "1.38.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Salón de la fama, al final de la pestaña Logros: el podio de cada temporada (la que está en curso, como provisional), con enlace a su resumen",
				"Récords de todas las temporadas: más victorias y mejor win rate en una temporada, la racha más larga, más victorias en un solo draft, el Elo más alto y más drafts jugados",
				"Clasificación histórica con las victorias, derrotas, win rate, drafts y temporadas ganadas de cada jugador, también de los que ya no están activos",
				"Ranking: el color más jugado, el que más gana y el último draft pasan de una lista a una fila de tres tarjetas",
			},
		},
		{
			Version: "1.37.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Próximo draft: el admin apunta el día y la hora, y la portada lo muestra encima del ranking con una cuenta atrás («Faltan 5 días», «Mañana hay draft» y, ese día, «¡Hoy hay draft!» con lo que falta para empezar). Al día siguiente desaparece sola",
				"Botón «Añadir al calendario» en la tarjeta del próximo draft, que descarga el evento (.ics)",
				"La barra de arriba muestra solo el candado para entrar al admin, y la cabecera del ranking ya no tiene el botón «Modo TV» (sigue en el menú del engranaje)",
			},
		},
		{
			Version: "1.36.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Colección de cada draft: al crear o editar la sesión se apunta qué se drafteó, con sugerencias de las 135 colecciones de draft desde 2002 (o un texto libre, como «Cubo»)",
				"El historial muestra la colección de cada draft, y la página de la sesión enlaza a las fichas del reglamento con las mecánicas de esa colección",
				"Estadísticas: nueva tabla «Por colección» con los drafts de cada una y quién lleva más victorias en ella",
			},
		},
		{
			Version: "1.35.2",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Commander: el botón «Hecho» de la hoja de daño de comandante va arriba, junto al título, porque en algunos móviles quedaba tapado abajo",
			},
		},
		{
			Version: "1.35.1",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Commander: el nombre y los botones de cada jugador (⚔, veneno, corona…) van junto a la barra central, porque en algunos móviles el borde de la pantalla los tapaba",
			},
		},
		{
			Version: "1.35.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Nuevo contador de vidas para Commander, de 3 o 4 jugadores alrededor del móvil (Vidas → ⚙ → Commander): 40 vidas, nombre de cada jugador y los de enfrente girados para verlo desde su lado",
				"Daño de comandante de cada rival por separado: al apuntarlo también resta la vida, y con 21 del mismo comandante el jugador queda fuera",
				"Impuesto de comandante, veneno, monarca e iniciativa, cada uno activable desde ⚙. Funciona sin conexión, como el contador de 2 jugadores",
			},
		},
		{
			Version: "1.34.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"La web carga más rápido: las páginas, el CSS y el JavaScript se envían comprimidos. El reglamento pasa de 1,3 MB a menos de 200 KB",
				"Mantenimiento: el CI usa las versiones actuales de las acciones de GitHub",
			},
		},
		{
			Version: "1.33.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2002 a 2007 (Onslaught, Mirrodin, Kamigawa, Ravnica, Coldsnap y Time Spiral), como Bushido, Migración de almas, Entrelazar, Mantenimiento acumulativo, Transmutar, Fracción de segundo, Injertar, Flanquea, Desmaterializarse y Se desvanece",
				"También Acechar, Amplificar, Reproducir, Provocar, Recobrar y Presagiar, y las palabras de habilidad Temerario e Irradiar",
				"18 escenarios nuevos, como el bushido contra varias bloqueadoras, qué se puede hacer contra una fracción de segundo o las copias de reproducir si contrarrestan el original",
			},
		},
		{
			Version: "1.32.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2007 a 2010, como Subir de nivel, Amparar, Devorar, Conspirar, Armadura umbra, Rondar, Reforzar y enfrentarse, y Empalmar con lo arcano, de Kamigawa",
				"Palabras de habilidad Hermandad y Croma, el maná híbrido (también el que lleva un número, con su símbolo) y el tipo estirpe, que antes se llamaba tribal",
				"16 escenarios nuevos, como qué pasa con la criatura amparada, si la armadura umbra salva de -3/-3, el valor de maná de un híbrido con número o empalmar en un hechizo que contrarrestan",
			},
		},
		{
			Version: "1.31.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2011 y 2012, como Unir almas, Milagro, Desatar, Carroñar, Sed de sangre, Grito de batalla, repoblar y detener",
				"Palabras de habilidad Metalurgia, Estampa y Hora fatídica, y el maná pirexiano, con su símbolo como en las cartas",
				"12 escenarios nuevos, como lanzar un milagro en el turno del rival, si la sed de sangre se cumple solo con pérdida de vidas o pagar maná pirexiano con 1 vida",
			},
		},
		{
			Version: "1.30.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2013 y 2014, como Fusionar, Extorsionar, Cifrar, Tributo, Supervivencia, Destronar y Multiestímulo",
				"Palabras de habilidad Heroísmo, Inspiración, Esfuerzo, Batallón y Empujón, y la variante Conspiracy Draft",
				"13 escenarios nuevos, como lanzar una carta con fusionar desde el cementerio, qué pasa con un hechizo cifrado si muere la criatura o cuándo se resuelve inspiración",
			},
		},
		{
			Version: "1.29.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2015 y 2016, como Megametamorfosis, Prestigio, Despertar, Impulso, Rapidez, Escurridizo, Expandir, regenerar, fortalecer, monstruosidad o combinar",
				"Palabras de habilidad Dominio de hechizos, Alianza, Formidable y Secuaz, y los conceptos maná incoloro {C}, capas y efectos de reemplazo",
				"26 escenarios nuevos, con casos de mesa avanzados: dependencias entre efectos, robar una criatura que mejora a otras, disparos que miran atrás o qué efecto se aplica antes",
				"Correcciones de la revisión de la versión anterior: sobrecarga y protección, reyerta, teniente, espolear con vigilancia, enfurecer con daña primero y lanzar un Aura sobre una criatura con velo",
				"En el ordenador, al abrir una ficha desde un enlace, su título ya no queda tapado por el buscador",
			},
		},
		{
			Version: "1.28.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2017 y 2018, como espolear, Secuela, Ascender, Embalsamar, Eternizar, Mentor, Recargar, Revuelta o Enfurecer, y los conceptos histórico y carta partida",
				"Más clásicas de cubo: Recuperar, Eco, Dragar, Evolucionar, Infectar, Debilitar, Aniquilador, Exaltado, Velo, Inspirar temor, Intimidar, Arma viviente, Rebote, Sobrecarga, Fabricar, Desandar y Cruza [tipo de tierra]",
				"Commander y multijugador: votar, Reyerta, Eminencia, Teniente, Oferta tentadora y otras palabras de Commander, y las variantes Gigante de dos cabezas, Planechase y Archenemy",
				"41 escenarios nuevos, como copiar o robar un comandante, qué pasa si exilian tu comandante «hasta que…» o cómo funcionan el aniquilador y el exaltado",
				"El escenario de ninjutsu explica también que las habilidades de «cuando entre» del ninja sí se disparan",
			},
		},
		{
			Version: "1.27.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: nuevo grupo Commander con el comandante, el mazo de 100 cartas, la identidad de color, el impuesto y el daño de comandante, las partidas multijugador y el Commander Draft",
				"Mecánicas de las colecciones de 2019 y 2020: Camarada, Compañero, Insurgencia, Espectáculo, Ultratumba, Replicar, Tesón, Constelación y Adenda",
				"Conceptos nuevos: Planeswalker, devoción, grupo, cartas modales de dos caras, contadores de habilidad y monarca",
				"30 escenarios nuevos: copias de hechizos, efectos de reemplazo, intercambio de fuerza y resistencia, planeswalkers y dudas típicas de Commander",
				"Los símbolos de maná híbrido, como {R/G}, se pintan como en las cartas",
				"Revisión completa del reglamento contra las reglas oficiales: se corrigen 20 imprecisiones, como girar una criatura atacante para convocar, a quién ataca una criatura incitada o cuándo se calcula X en descenso abismal",
			},
		},
		{
			Version: "1.26.0",
			Fecha:   "2026-12-12",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de 2021 y 2022, como profetizar, diurno y nocturno, perturbar, recortar, ninjutsu, irrupción, victimizar, reclutar, prototipo, desenterrar, suspender o aprender",
				"Clásicas de cubo: cascada, metamorfosis, demencia, excavar, persistir, resiliencia, mutación, escapatoria y tormenta",
				"Para Commander: Elegir un Trasfondo, incitar, miríada e iniciativa, explicando qué cambia a dos jugadores y en multijugador",
				"Conceptos nuevos: día y noche, nevado, tirar un dado, Sangre, contador de escudo, modificada y Piedra de poder",
				"36 escenarios nuevos: pila y prioridad, combates con daña primero, capas sencillas, las mecánicas nuevas y qué pasa si te contrarrestan una criatura lanzada con emerger",
				"El símbolo del maná nevado {S} se pinta como en las cartas",
			},
		},
		{
			Version: "1.25.2",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Reglamento: el escenario de emerger explica también qué pasa al sacrificar una ficha que es copia de otra criatura",
			},
		},
		{
			Version: "1.25.1",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Reglamento: nueva habilidad Emerger (emerge), con un escenario que calcula cuánto se paga según la criatura sacrificada",
			},
		},
		{
			Version: "1.25.0",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de draft de 2023 y 2024, como tramar, disfrazarse, tóxico, arrebato, negociar, elaborar, cría, incubar, manifestar miedo, recabar pruebas o el Anillo te tienta",
				"Conceptos nuevos: Batallas, Salas, Casos, Clases, Papeles, contadores de veneno, energía, cometer un crimen, forajidos, criaturas boca abajo y el final del turno",
				"30 escenarios nuevos, como poner boca arriba una criatura disfrazada, quién ataca a un Asedio, cuándo se resuelve un Caso o qué hacer con 9 cartas en la mano al final del turno",
				"El símbolo de la energía se pinta como en las cartas",
			},
		},
		{
			Version: "1.24.0",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Reglamento: mecánicas de las colecciones de draft de 2025 y 2026, como ¡enciende el motor!, armonizar, infiltración, potenciar, teletransportar, cambiaformas, perjudicar o controlar el fuego, el agua, la tierra y el aire",
				"Conceptos nuevos: Sagas, Aventuras, Presagios, cartas de dos caras, contadores de aturdimiento y de consumación, y fichas de Aterrizador y Mutágeno",
				"Nuevo grupo «Draft»: cómo se hace un draft, el mazo de 40, el banquillo, el enfrentamiento al mejor de tres y el texto Oracle, con las reglas de torneo oficiales de Wizards",
				"34 escenarios nuevos, también de mesa (varias bloqueadoras, habilidades que se disparan a la vez, empates…) y de draft (copias de una carta, cambios con el banquillo…)",
			},
		},
		{
			Version: "1.23.0",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Reglamento: mecánicas de Star Trek, Reality Fracture y The Hobbit, como pertrechar (station), empoderar a Jace, preparada, enrolar, alistar, transpórteme, historiado o tesoro, y también las que salen en pocas cartas (tripular, convocar, regalar, duplicar…)",
				"Nuevo grupo «Palabras de habilidad»: aterrizaje, umbral, ferocidad, federación, mundos desconocidos y dominio, avisando de que no tienen reglas propias",
				"23 escenarios nuevos: pertrechar con una criatura recién jugada, la ficha 0/0 de enrolar, la copia de una criatura preparada, tripular, convocar…",
				"Las fichas van por orden alfabético y los matices sacados de las aclaraciones oficiales de Wizards se marcan como «ruling oficial»",
			},
		},
		{
			Version: "1.22.0",
			Fecha:   "2026-12-05",
			Cambios: []string{
				"Nuevo Reglamento, cuarto acceso del menú del engranaje: las 18 habilidades evergreen, acciones como adivinar, escrutar o luchar, conceptos (pila, prioridad, mareo de invocación…) y 14 escenarios dudosos con su solución",
				"Buscador en español y en inglés: «scry» encuentra Adivinar y «trample» Arrolla con sus escenarios; también sin tildes, mientras escribes y por número de regla",
				"Cada explicación cita su regla de las Reglas Completas oficiales y cada nombre en español va con una carta en la que aparece impreso así",
				"Funciona sin conexión, como el dado y el contador de vidas",
				"Corregido el nombre del avatar «Arrollar», que ponía «Arroyar»",
			},
		},
		{
			Version: "1.21.1",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Dado: el historial ya no queda escondido bajo la barra del móvil; ahora va justo debajo del dado, con las últimas tiradas en fichas (máximos en dorado, pifias en rojo), y todo cabe en pantalla sin desplazarse",
				"Admin: el panel de «Nueva sesión» va antes que el de «Nueva temporada», y el título lleva el candado en vez del engranaje",
			},
		},
		{
			Version: "1.21.0",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Nuevo menú de extras: un engranaje en la barra abre, centrado en la pantalla, accesos grandes al Dado, al contador de Vidas y al Modo TV (que antes solo se abría desde el Ranking)",
				"El botón de Admin lleva ahora un candado, para no confundirlo con el engranaje",
				"Ranking: el banner del líder tiene siempre un tono dorado suave, sea cual sea el color del jugador",
			},
		},
		{
			Version: "1.20.0",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Ranking renovado: el líder destacado arriba (con su título y su ventaja sobre el segundo) y una tabla más limpia con V–D, win rate en barra, forma de los últimos 5 drafts, Elo y racha",
				"Flechas ▲▼ con los puestos que cada jugador ganó o perdió en el último draft",
				"Toda la fila lleva al perfil del jugador, no solo el nombre",
				"Los jugadores inactivos ya no salen en el ranking (ni en el modo TV); el puesto del perfil y de las cartas se cuenta solo entre activos",
				"Modo TV con el mismo estilo que el ranking",
				"Corregido: el avatar \"Nieve\" se veía vacío",
			},
		},
		{
			Version: "1.19.0",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Carta de temporada: la temporada de cada jugador como una carta de Magic, con el marco de su identidad de color, su título principal como tipo, sus logros en el texto y sus victorias/derrotas como fuerza/resistencia",
				"El símbolo de la carta tiene la rareza de su puesto final: mítica para el primero del ranking, rara para el podio",
				"Las cartas de todos los jugadores, en la pestaña Logros; la de cada uno, también en su perfil",
			},
		},
		{
			Version: "1.18.1",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Aviso \"Nueva versión · Recargar\" cuando la app tiene una versión más nueva que la página abierta (por ejemplo, la app instalada en el móvil que llevaba días abierta)",
				"Al recargar tras una actualización se ve todo el aspecto nuevo de golpe: los estilos y scripts ya no se quedan en la versión anterior",
			},
		},
		{
			Version: "1.18.0",
			Fecha:   "2026-12-02",
			Cambios: []string{
				"Nueva pestaña Logros: 28 títulos de temporada (Rey de la mesa, Francotirador, Maestro de cada color, Bestia negra, Rivalidad del año…) y 11 insignias (Perfeccionista, Hat-trick, Arcoíris, Rosquilla…)",
				"Mientras la temporada sigue abierta es una carrera provisional: cada título muestra quién lo lidera y quién le sigue",
				"Quien no lidera ningún título recibe una mención especial con su mejor puesto real",
				"La rareza de cada insignia (común, infrecuente, rara o mítica) depende de cuántos jugadores la consiguen",
				"Perfil del jugador: vitrina con sus títulos y sus insignias, y las que le faltan en gris con lo que hay que hacer para conseguirlas",
				"Estadísticas y el resumen de temporada muestran los títulos principales; los antiguos premios (MVP, Villano…) pasan a ser títulos de la pestaña Logros",
			},
		},
		{
			Version: "1.17.0",
			Fecha:   "2026-10-21",
			Cambios: []string{
				"Contador de vidas: nuevos contadores activables desde ⚙ — energía (⚡) por jugador, la corona del monarca (solo uno puede tenerla) y día/noche en la barra central",
			},
		},
		{
			Version: "1.16.0",
			Fecha:   "2026-10-21",
			Cambios: []string{
				"Mantener despierto: el servidor ya no está encendido siempre; se activa desde el panel de admin al empezar a jugar y se apaga solo tras unas horas (o al pulsar Apagar)",
				"Contador de vidas: veneno y relojes de turno pegados a la barra central, para verlos sin scroll en móviles pequeños",
				"Contador de vidas: barra central más limpia, sin ✕ ni ⌛; los relojes se activan y se pausan desde el panel ⚙",
			},
		},
		{
			Version: "1.15.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Rating Elo por temporada: nueva columna en el ranking, el modo TV y el perfil, con lo que subió o bajó en el último draft (ganar a los de arriba vale más)",
				"Sesiones: ahora se puede corregir la fecha y borrar una sesión entera (pide la contraseña de admin)",
				"Contador de vidas: vida inicial de 20, 25 o 30 y contador de veneno (a los 10 la mitad se pone en rojo), en el nuevo panel ⚙",
				"Contador de vidas: relojes de turno por jugador (⌛), tipo ajedrez, para ver quién tarda más; siguen contando aunque se bloquee el móvil",
			},
		},
		{
			Version: "1.14.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Gráfica de win rate: la línea de cada jugador empieza en su primera partida (antes salía al 0% en las sesiones previas)",
				"Combinación favorita, verdugo y víctima ya no cambian entre recargas cuando hay empates; un rival al 50% no sale a la vez como verdugo y víctima",
				"Rachas y listados estables aunque haya dos sesiones el mismo día",
				"Mensajes claros al repetir un año o un nombre, al editar algo que ya no existe o al crear una sesión en una temporada cerrada; reabrir una temporada borrada ya no deja sin temporada activa",
				"Colores de jugador validados, errores de base de datos registrados en vez de ignorados y 404 solo cuando algo no existe de verdad",
				"Quitar a un jugador de la sesión por error ya no borra las victorias marcadas contra él",
				"Dado: cambiar de dado durante la tirada ya no mezcla el resultado. Vidas: la cuenta de 5 en 5 se corta si el navegador pierde el dedo",
				"Servidor con timeouts de conexión y Mana Font con versión fija",
			},
		},
		{
			Version: "1.13.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Head to head de Estadísticas: ahora muestra solo la temporada seleccionada (antes mezclaba todas) y ya no rompe la página si falla una consulta",
				"Racha récord: un draft empatado corta la racha, igual que en el ranking y los premios",
				"Se puede vaciar una sesión: guardar sin ningún jugador marcado borra sus resultados, tras pedir confirmación",
				"Vista rápida (matriz) en una sesión nueva: empieza sin nadie marcado como 'Jugó', igual que la vista detallada",
				"El contador de vidas y el dado funcionan de verdad sin conexión (el service worker ahora controla toda la web)",
			},
		},
		{
			Version: "1.12.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Backup completo: ahora incluye las notas/arquetipos de cada resultado y qué jugadores están inactivos",
				"Importar ya no deja dos temporadas activas ni fusiona dos drafts del mismo día en uno",
				"Guardar resultados es todo o nada: si algo falla no se guarda nada y se avisa (antes podía quedar la sesión a medias)",
				"El servidor descarta victorias imposibles (contra uno mismo, contra quien no jugó o repetidas) y colores no válidos",
				"La vista detallada y la matriz de resultados se sincronizan al cambiar de una a otra: ya no se pierde lo editado",
				"Seguridad: avatares validados y escapados, cookie de admin más segura y rechazo de peticiones de admin enviadas desde otras webs",
			},
		},
		{
			Version: "1.11.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Nuevo contador de vidas para 2 jugadores cara a cara (Extras → Vidas): empieza en 20, un toque suma o resta 1 y mantener pulsado va de 5 en 5",
				"Muestra el cambio acumulado de cada jugador, se tiñe de rojo al llegar a 0 y se reinicia con doble toque en ⟲",
				"Mantiene la pantalla encendida mientras está abierto (con indicador de estado), guarda la partida en el móvil y funciona sin conexión",
			},
		},
		{
			Version: "1.10.0",
			Fecha:   "2026-10-16",
			Cambios: []string{
				"Nuevo menú 'Extras' en la barra superior con un dado (d6, d12 o d20; por defecto d20): se tira tocando la pantalla o con el botón TIRAR",
				"Nueva opción por sesión 'Cada pareja se enfrenta una sola vez': si A gana a B, la casilla 'B ganó a A' queda bloqueada en rojo (también en la vista de matriz) y el servidor rechaza victorias cruzadas",
				"Keep-alive: cada 2 minutos la app lanza una consulta ligera a la BD y se llama a sí misma por su URL pública, para que ni Render duerma el servicio ni Supabase pause el proyecto",
			},
		},
		{
			Version: "1.9.3",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Quitado el icono de televisor del botón 'Modo TV'",
				"Win rate por color: el récord ahora se muestra con V y D (ej: '58.8% · 10V–7D')",
			},
		},
		{
			Version: "1.9.2",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"El 'Récord' de racha ahora se lee en claro: 'N drafts seguidos' (victorias) o 'N drafts perdidos seguidos' (derrotas), en vez de '2W consecutivas'",
			},
		},
		{
			Version: "1.9.1",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Tipos de draft: los de 4 y 5 colores se separan en 'Cuatri' y 'Penta' (antes se agrupaban como '4+')",
				"Cada tipo de draft tiene su propio color (el mismo para 'Bi' en todos los jugadores) y la barra es más vistosa",
				"La leyenda separa el tipo del número con un guion (ej: 'Mono - 3')",
			},
		},
		{
			Version: "1.9.0",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Estadísticas por jugador: nuevos datos de 'Drafts ganados', 'Posición media' y 'Tendencia' (↗/→/↘ según el win rate reciente)",
				"Los jugadores desactivados dejan de aparecer en Estadísticas (gráficas, fichas, matriz, premios y comparativas), pero se mantienen en el ranking y el histórico",
				"'Favorita': si no hay una combinación repetida, muestra el color más jugado en solitario",
				"Solo se muestra el icono del color (sin la palabra Blanco/Azul/…); el nombre queda como descripción al pasar el ratón",
			},
		},
		{
			Version: "1.8.3",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Win rate por color: ahora muestra el récord V–D y solo el icono del color",
				"Quitado 'Rival top' de las estadísticas por jugador (poco útil con un grupo fijo)",
			},
		},
		{
			Version: "1.8.2",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"La matriz de dominancia muestra el balance neto (victorias − derrotas): +N si domina, −N si le dominan (detalle al pasar el ratón)",
			},
		},
		{
			Version: "1.8.1",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Corrección: en móvil la barra de navegación vuelve a mostrarse abajo (el desenfoque del nav la enviaba arriba)",
				"En la tabla de clasificación ahora se muestra solo el color más jugado de cada jugador, no todos",
			},
		},
		{
			Version: "1.8.0",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Nueva paleta fría (azul-noche) con acento turquesa y difuminados suaves",
				"Tarjeta-héroe del MVP en el ranking, con brillo turquesa y estadísticas destacadas",
				"En la tabla de clasificación, puntos con los colores de maná que juega cada jugador",
				"Fila del líder resaltada en turquesa y podio en oro/plata/bronce",
			},
		},
		{
			Version: "1.7.0",
			Fecha:   "2026-07-13",
			Cambios: []string{
				"Rediseño visual: acento dorado, tipografía Cinzel en titulares y tarjetas con relieve",
				"Podio en el ranking: líder destacado y posiciones 1/2/3 en oro, plata y bronce",
				"KPIs rediseñados; el líder y el mejor win rate se fusionan en una tarjeta MVP cuando es el mismo jugador",
				"Win rate mostrado como píldora de color y rachas de victorias con icono de fuego",
				"Barra de navegación translúcida, con estado activo y botón de tema con icono sol/luna",
				"Premios de temporada con la tarjeta de MVP destacada",
			},
		},
		{
			Version: "1.6.0",
			Fecha:   "2026-07-05",
			Cambios: []string{
				"Premios de temporada en Estadísticas: MVP, Villano, Mejor racha y Cabeza de turco",
				"Gráfica de evolución del win rate acumulado por sesión",
				"Meta de colores del grupo: win rate por color de la temporada",
				"Jugadores inactivos: se pueden desactivar sin borrarlos (mantienen su histórico y salen de los formularios)",
				"Arquetipo/notas por jugador en cada draft, visibles en la sesión y en el perfil",
				"Modo TV: ranking a pantalla completa con auto-refresco para proyectarlo en las quedadas",
				"Tema claro/oscuro con botón manual (además del automático del sistema)",
				"La aplicación es instalable como PWA (icono en el móvil y carga rápida sin conexión)",
			},
		},
		{
			Version: "1.5.0",
			Fecha:   "2026-07-05",
			Cambios: []string{
				"Perfil de cada jugador: ficha con récord, colores jugados, destacados e historial de todos sus drafts",
				"Selector de temporada en Ranking, Historial y Estadísticas para consultar temporadas cerradas",
				"Ranking: KPIs de líder por victorias y por win rate, y ordenación por cualquier columna",
				"El win rate ahora también se muestra en la tabla de ranking en móvil",
				"Estadísticas: gráfica de evolución del ranking (victorias acumuladas por sesión)",
				"Estadísticas: matriz head-to-head de todos contra todos (quién domina a quién)",
				"Enlace desde el ranking a la ficha de cada jugador",
				"Modo matriz para registrar resultados de una sesión de forma rápida",
				"Rendimiento: ranking, detalle de sesión y estadísticas cargan con muchas menos consultas",
			},
		},
		{
			Version: "1.4.0",
			Fecha:   "2026-05-11",
			Cambios: []string{
				"Símbolos oficiales de Magic (Mana Font) para los colores de maná y avatares de jugador",
				"Selector de 30 iconos de Mana Font para avatares: tipos de carta, habilidades y símbolos especiales (incluido Phyrexian)",
				"Corrección: win rate por color ahora es real (victorias / partidas jugadas, nunca supera 100%)",
				"Corrección: al editar una sesión ya no se pierden victorias por el orden de carga del formulario",
				"Corrección: al guardar resultados solo se borran los jugadores eliminados de la sesión, no todos",
				"Barra de navegación adaptada a móvil: los enlaces pasan a una barra fija en la parte inferior",
				"Historial muestra el ganador de cada draft (o empate si hay igualdad de victorias)",
				"Edición de descripción de sesión directamente desde el formulario de resultados",
				"Icono de ojo SVG monocromático en la columna de sesiones del panel de admin",
				"Logo de la barra de navegación reemplazado por el símbolo Planeswalker de Mana Font",
				"Botón Farewell usa el icono de Deathtouch de Mana Font",
			},
		},
		{
			Version: "1.3.0",
			Fecha:   "2026-05-07",
			Cambios: []string{
				"Resumen ejecutivo de cada temporada con podio (campeón, subcampeón, tercero), totales y clasificación final",
				"Acceso al resumen desde el panel de admin pulsando el icono de ojo en cada temporada",
				"Botón Farewell en zona peligrosa: borra todos los datos con doble confirmación (contraseña + texto 'FAREWELL')",
			},
		},
		{
			Version: "1.2.0",
			Fecha:   "2026-05-07",
			Cambios: []string{
				"Verdugo y Víctima: rivales contra los que peor y mejor win rate tiene cada jugador",
				"Promedio de victorias por sesión",
				"Constancia: medida de regularidad del win rate (alta/media/baja según desviación típica)",
				"Distribución de drafts: porcentaje de drafts mono-color, bicolor, tricolor o más",
				"Head-to-head extendido: tabla con cada encuentro mostrando los colores que jugaba cada uno",
				"En la sección 'Por jugador' aparecen todos los jugadores que han participado en al menos una sesión",
			},
		},
		{
			Version: "1.1.0",
			Fecha:   "2026-05-07",
			Cambios: []string{
				"Estadísticas avanzadas por jugador: combinación favorita, mejor sesión, rival más frecuente y racha récord",
				"Distribución global de colores del grupo en la temporada activa",
				"Solo puede haber una temporada activa a la vez",
				"Reabrir y borrar temporadas con confirmación de contraseña de admin",
				"En el formulario de resultados los rivales no participantes se ocultan automáticamente",
			},
		},
		{
			Version: "1.0.0",
			Fecha:   "2026-05-06",
			Cambios: []string{
				"Versión inicial pública",
				"Ranking de la temporada activa con win rates y rachas",
				"Historial de sesiones con detalle por jugador",
				"Estadísticas de colores por jugador y head-to-head",
				"Panel de administración protegido por contraseña",
				"Crear sesiones y registrar resultados (victorias y colores jugados)",
				"Importar y exportar backup en JSON",
			},
		},
	}
}
