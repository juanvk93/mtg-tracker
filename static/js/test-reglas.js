// Test de reglas del reglamento: rondas de escenarios al azar que uno mismo puntúa
// («Ver solución» y luego «Acerté» o «Fallé»). Funciones puras para probarlas con node --test
// (tests/js/test-reglas.test.js); la página (reglamento.html) pinta las tarjetas.
(function (raiz, fabrica) {
  if (typeof module === 'object' && module.exports) module.exports = fabrica();
  else raiz.MTGTest = fabrica();
})(this, function () {
  'use strict';

  var PREGUNTAS = 10;

  // elegir devuelve n elementos distintos de la lista, al azar (Fisher-Yates parcial).
  // rand es como Math.random (se pasa para poder probarlo).
  function elegir(lista, n, rand) {
    var a = lista.slice();
    var k = Math.min(n, a.length);
    for (var i = 0; i < k; i++) {
      var j = i + Math.floor(rand() * (a.length - i));
      var t = a[i]; a[i] = a[j]; a[j] = t;
    }
    return a.slice(0, k);
  }

  function nuevaRonda(ids, rand) {
    return { preguntas: elegir(ids, PREGUNTAS, rand), actual: 0, aciertos: 0, fallos: [] };
  }

  // responder apunta la respuesta de la pregunta actual y pasa a la siguiente. Devuelve true
  // si la ronda ha terminado.
  function responder(ronda, acierto) {
    if (ronda.actual >= ronda.preguntas.length) return true;
    if (acierto) ronda.aciertos++;
    else ronda.fallos.push(ronda.preguntas[ronda.actual]);
    ronda.actual++;
    return ronda.actual >= ronda.preguntas.length;
  }

  // mejorMarca: la mejor puntuación guardada (texto de localStorage) frente a la nueva.
  // Devuelve la marca que queda y si la nueva la ha superado.
  function mejorMarca(guardada, aciertos) {
    var previa = parseInt(guardada, 10);
    if (!(previa >= 0)) previa = -1;
    return aciertos > previa ? { marca: aciertos, nueva: true } : { marca: previa, nueva: false };
  }

  // valoracion: una frase según los aciertos de la ronda.
  function valoracion(aciertos, total) {
    if (total === 0) return '';
    if (aciertos === total) return '¡Pleno! Te sabes el reglamento.';
    if (aciertos / total >= 0.7) return 'Muy bien: casi todo controlado.';
    if (aciertos / total >= 0.4) return 'No está mal. Repasa las que fallaste.';
    return 'Toca repasar: abajo tienes las que fallaste.';
  }

  return { PREGUNTAS: PREGUNTAS, elegir: elegir, nuevaRonda: nuevaRonda, responder: responder, mejorMarca: mejorMarca, valoracion: valoracion };
});
