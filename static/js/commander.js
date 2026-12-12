// Lógica del contador de vidas de Commander (3 o 4 jugadores), sin nada del navegador:
// la usa templates/public/commander.html y la prueban los tests de tests/js con node --test.
// Todas las funciones reciben el estado y lo cambian en el sitio.
(function (raiz, fabrica) {
  if (typeof module === 'object' && module.exports) module.exports = fabrica();
  else raiz.MTGCommander = fabrica();
})(this, function () {
  'use strict';

  var JUGADORES_POSIBLES = [3, 4];
  var VIDAS_POSIBLES = [20, 30, 40];
  var VENENO_LETAL = 10;      // 704.5c
  var COMANDANTE_LETAL = 21;  // 704.6c: daño de combate de un mismo comandante
  var IMPUESTO_POR_LANZAMIENTO = 2; // 903.8

  function rellenar(n, valor) {
    var a = [];
    for (var i = 0; i < n; i++) a.push(typeof valor === 'function' ? valor(i) : valor);
    return a;
  }

  // nuevaPartida crea una partida; de la anterior conserva los nombres y las opciones
  function nuevaPartida(n, vidaInicial, previo) {
    if (JUGADORES_POSIBLES.indexOf(n) === -1) n = 4;
    if (VIDAS_POSIBLES.indexOf(vidaInicial) === -1) vidaInicial = 40;
    var nombresPrevios = previo && Array.isArray(previo.nombres) ? previo.nombres : [];
    var op = previo && previo.opciones ? previo.opciones : {};
    return {
      n: n,
      vidaInicial: vidaInicial,
      nombres: rellenar(n, function (i) {
        return typeof nombresPrevios[i] === 'string' && nombresPrevios[i] ? nombresPrevios[i] : 'Jugador ' + (i + 1);
      }),
      vidas: rellenar(n, vidaInicial),
      veneno: rellenar(n, 0),
      // comandante[receptor][fuente] = daño de combate que el comandante de «fuente» le ha hecho a «receptor»
      comandante: rellenar(n, function () { return rellenar(n, 0); }),
      lanzamientos: rellenar(n, 0), // veces que ha lanzado su comandante desde la zona de mando
      monarca: null,
      iniciativa: null,
      opciones: {
        veneno: !!op.veneno,
        monarca: !!op.monarca,
        iniciativa: !!op.iniciativa,
        impuesto: op.impuesto === undefined ? true : !!op.impuesto
      }
    };
  }

  function esEntero(x) { return typeof x === 'number' && isFinite(x) && Math.floor(x) === x; }
  function listaDe(a, n, valido) { return Array.isArray(a) && a.length === n && a.every(valido); }
  function jugadorValido(x, n) { return x === null || (esEntero(x) && x >= 0 && x < n); }

  // cargar valida una partida guardada (texto JSON de localStorage). Si algo no cuadra,
  // empieza una partida nueva conservando lo que se pueda (nombres y opciones).
  function cargar(texto) {
    var g;
    try { g = JSON.parse(texto); } catch (e) { g = null; }
    if (!g || typeof g !== 'object') return nuevaPartida(4, 40);
    var n = JUGADORES_POSIBLES.indexOf(g.n) !== -1 ? g.n : 4;
    var base = nuevaPartida(n, g.vidaInicial, g);
    var noNeg = function (x) { return esEntero(x) && x >= 0; };
    if (!listaDe(g.vidas, n, esEntero) || !listaDe(g.veneno, n, noNeg) || !listaDe(g.lanzamientos, n, noNeg) ||
        !listaDe(g.comandante, n, function (fila) { return listaDe(fila, n, noNeg); }) ||
        !jugadorValido(g.monarca, n) || !jugadorValido(g.iniciativa, n)) {
      return base;
    }
    base.vidas = g.vidas.slice();
    base.veneno = g.veneno.slice();
    base.lanzamientos = g.lanzamientos.slice();
    base.comandante = g.comandante.map(function (fila) { return fila.slice(); });
    base.monarca = g.monarca;
    base.iniciativa = g.iniciativa;
    return base;
  }

  function cambiarVida(e, j, delta) {
    e.vidas[j] += delta;
  }

  // danoComandante suma (o corrige) daño de combate del comandante de «fuente» a «receptor».
  // Ese daño también le quita vida (120.3a), así que la vida cambia en la misma cantidad.
  // Devuelve cuánto ha cambiado de verdad (al corregir no baja de 0).
  function danoComandante(e, receptor, fuente, delta) {
    if (receptor === fuente) return 0;
    var antes = e.comandante[receptor][fuente];
    var despues = Math.max(0, antes + delta);
    e.comandante[receptor][fuente] = despues;
    e.vidas[receptor] -= despues - antes;
    return despues - antes;
  }

  function cambiarVeneno(e, j, delta) {
    e.veneno[j] = Math.max(0, e.veneno[j] + delta);
  }

  function cambiarLanzamientos(e, j, delta) {
    e.lanzamientos[j] = Math.max(0, e.lanzamientos[j] + delta);
  }

  function impuesto(e, j) {
    return IMPUESTO_POR_LANZAMIENTO * e.lanzamientos[j];
  }

  // Monarca e iniciativa: solo un jugador a la vez; tocar la tuya la quita
  function alternar(e, campo, j) {
    e[campo] = e[campo] === j ? null : j;
  }

  // eliminado dice por qué ha perdido un jugador, o null si sigue: 0 vidas o menos (704.5a),
  // 10 contadores de veneno (704.5c, solo si se lleva el veneno) o 21 de daño de combate de
  // un mismo comandante (704.6c).
  function eliminado(e, j) {
    if (e.vidas[j] <= 0) return 'vida';
    if (e.opciones.veneno && e.veneno[j] >= VENENO_LETAL) return 'veneno';
    for (var f = 0; f < e.n; f++) {
      if (f !== j && e.comandante[j][f] >= COMANDANTE_LETAL) return 'comandante';
    }
    return null;
  }

  // empezada dice si la partida ya tiene algo apuntado (para pedir confirmación antes de reiniciarla)
  function empezada(e) {
    for (var j = 0; j < e.n; j++) {
      if (e.vidas[j] !== e.vidaInicial || e.veneno[j] || e.lanzamientos[j]) return true;
      for (var f = 0; f < e.n; f++) if (e.comandante[j][f]) return true;
    }
    return e.monarca !== null || e.iniciativa !== null;
  }

  return {
    JUGADORES_POSIBLES: JUGADORES_POSIBLES,
    VIDAS_POSIBLES: VIDAS_POSIBLES,
    VENENO_LETAL: VENENO_LETAL,
    COMANDANTE_LETAL: COMANDANTE_LETAL,
    nuevaPartida: nuevaPartida,
    cargar: cargar,
    cambiarVida: cambiarVida,
    danoComandante: danoComandante,
    cambiarVeneno: cambiarVeneno,
    cambiarLanzamientos: cambiarLanzamientos,
    impuesto: impuesto,
    alternar: alternar,
    eliminado: eliminado,
    empezada: empezada
  };
});
