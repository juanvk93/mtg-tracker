// Rondas sugeridas: a partir de quién juega la sesión y de los enfrentamientos que ya tienen
// ganador, propone las rondas que faltan para que cada pareja se enfrente una vez. Es
// orientativo: se calcula con lo guardado, así que da igual que la mesa juegue en otro orden.
// Sin nada del navegador: la usa el botón «Sugerir emparejamientos» de templates/public/sesion.html
// (initEmparejar en main.js) y la prueban los tests de tests/js con node --test.
(function (raiz, fabrica) {
  if (typeof module === 'object' && module.exports) module.exports = fabrica();
  else raiz.MTGRondas = fabrica();
})(this, function () {
  'use strict';

  // Por encima de estos jugadores no se buscan todas las combinaciones de una ronda (crecen
  // muy deprisa) y se elige pareja a pareja.
  var MAX_BUSQUEDA_COMPLETA = 12;

  function clave(a, b) {
    return a < b ? a + '|' + b : b + '|' + a;
  }

  // Método del círculo: con nada jugado da el calendario completo en n-1 rondas (n par) o n
  // (n impar, con un descanso por ronda), que es el mínimo posible.
  function circulo(jugadores) {
    var lista = jugadores.slice();
    if (lista.length % 2 === 1) lista.push(null); // null = descansa
    var n = lista.length;
    var rondas = [];
    for (var r = 0; r < n - 1; r++) {
      var partidas = [];
      var descansan = [];
      for (var i = 0; i < n / 2; i++) {
        var a = lista[i];
        var b = lista[n - 1 - i];
        if (a === null || b === null) descansan.push(a === null ? b : a);
        else partidas.push([a, b]);
      }
      rondas.push({ partidas: partidas, descansan: descansan });
      // El primero se queda fijo y el resto gira una posición
      lista.splice(1, 0, lista.pop());
    }
    return rondas;
  }

  // mejorRonda elige las partidas de una ronda entre las pendientes: el mayor número de
  // partidas posible y, a igualdad, que jueguen los que más enfrentamientos tienen pendientes,
  // para que nadie se quede con muchos al final (eso alargaría el número de rondas).
  function mejorRonda(jugadores, pend) {
    var grado = {};
    jugadores.forEach(function (j) { grado[j] = 0; });
    Object.keys(pend).forEach(function (k) {
      var p = pend[k];
      grado[p[0]]++;
      grado[p[1]]++;
    });
    var vecinos = {};
    jugadores.forEach(function (j) { vecinos[j] = []; });
    jugadores.forEach(function (a, i) {
      for (var x = i + 1; x < jugadores.length; x++) {
        var b = jugadores[x];
        if (pend[clave(a, b)]) {
          vecinos[a].push(b);
          vecinos[b].push(a);
        }
      }
    });
    var conPartidas = jugadores.filter(function (j) { return vecinos[j].length > 0; });
    var mejor = { partidas: [], peso: -1 };
    function peso(partidas) {
      // Primero cuántas partidas; después, cuántos pendientes tienen los que juegan
      var p = partidas.length * 1000;
      partidas.forEach(function (par) { p += grado[par[0]] + grado[par[1]]; });
      return p;
    }

    if (conPartidas.length <= MAX_BUSQUEDA_COMPLETA) {
      var usado = {};
      var actual = [];
      (function buscar(i) {
        while (i < conPartidas.length && usado[conPartidas[i]]) i++;
        if (i >= conPartidas.length) {
          var w = peso(actual);
          if (w > mejor.peso) mejor = { partidas: actual.slice(), peso: w };
          return;
        }
        var a = conPartidas[i];
        usado[a] = true;
        vecinos[a].forEach(function (b) {
          if (usado[b]) return;
          usado[b] = true;
          actual.push([a, b]);
          buscar(i + 1);
          actual.pop();
          usado[b] = false;
        });
        // También puede descansar esta ronda
        buscar(i + 1);
        usado[a] = false;
      })(0);
      return mejor.partidas;
    }

    // Muchos jugadores: pareja a pareja, empezando por quien más pendientes tiene
    var libres = {};
    conPartidas.forEach(function (j) { libres[j] = true; });
    var orden = conPartidas.slice().sort(function (a, b) {
      return grado[b] - grado[a] || jugadores.indexOf(a) - jugadores.indexOf(b);
    });
    var partidas = [];
    orden.forEach(function (a) {
      if (!libres[a]) return;
      var rivales = vecinos[a].filter(function (b) { return libres[b]; });
      if (!rivales.length) return;
      rivales.sort(function (x, y) { return grado[y] - grado[x] || jugadores.indexOf(x) - jugadores.indexOf(y); });
      libres[a] = false;
      libres[rivales[0]] = false;
      partidas.push([a, rivales[0]]);
    });
    return partidas;
  }

  // planificar devuelve el estado del emparejamiento:
  //   jugadores: los de la sesión (en el orden recibido; se ignoran repetidos)
  //   jugadas:   parejas [a, b] que ya tienen ganador (las de alguien que no juega se ignoran)
  // y responde con el total de enfrentamientos, cuántos están jugados, los que faltan, las
  // rondas propuestas (cada una con sus partidas y quién descansa) y quién ya ha terminado.
  function planificar(jugadores, jugadas) {
    var lista = [];
    (jugadores || []).forEach(function (j) {
      j = String(j);
      if (lista.indexOf(j) === -1) lista.push(j);
    });
    var hechas = {};
    (jugadas || []).forEach(function (par) {
      var a = String(par[0]);
      var b = String(par[1]);
      if (a !== b && lista.indexOf(a) !== -1 && lista.indexOf(b) !== -1) hechas[clave(a, b)] = true;
    });
    var pend = {};
    var faltan = [];
    lista.forEach(function (a, i) {
      for (var x = i + 1; x < lista.length; x++) {
        var b = lista[x];
        if (!hechas[clave(a, b)]) {
          pend[clave(a, b)] = [a, b];
          faltan.push([a, b]);
        }
      }
    });
    var total = lista.length < 2 ? 0 : lista.length * (lista.length - 1) / 2;
    var jugados = total - faltan.length;

    var rondas;
    if (lista.length >= 2 && jugados === 0) {
      rondas = circulo(lista);
    } else {
      rondas = [];
      var quedan = Object.assign({}, pend);
      while (Object.keys(quedan).length > 0) {
        // Descansan los que aún tienen algo pendiente y no juegan esta ronda (quien ya ha
        // jugado contra todos no sale)
        var conPendientes = lista.filter(function (j) { return tieneAlgo(quedan, j); });
        var partidas = mejorRonda(lista, quedan);
        if (!partidas.length) break; // no debería pasar: siempre cabe al menos una partida
        var juegan = {};
        partidas.forEach(function (par) {
          delete quedan[clave(par[0], par[1])];
          juegan[par[0]] = juegan[par[1]] = true;
        });
        var descansan = conPendientes.filter(function (j) { return !juegan[j]; });
        rondas.push({ partidas: partidas, descansan: descansan });
      }
    }

    var terminados = lista.filter(function (j) { return lista.length > 1 && !tieneAlgo(pend, j); });
    return { total: total, jugados: jugados, faltan: faltan, rondas: rondas, terminados: terminados };
  }

  function tieneAlgo(pend, j) {
    return Object.keys(pend).some(function (k) { return pend[k][0] === j || pend[k][1] === j; });
  }

  return {
    MAX_BUSQUEDA_COMPLETA: MAX_BUSQUEDA_COMPLETA,
    planificar: planificar,
    circulo: circulo
  };
});
