// Tests del test de reglas del reglamento (static/js/test-reglas.js).
// Se ejecutan con: node --test tests/js/test-reglas.test.js  (el CI lo hace en cada push)
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const T = require('../../static/js/test-reglas.js');

// Generador determinista para las pruebas
function semilla(s) {
  return () => { s = (s * 1103515245 + 12345) % 2147483648; return s / 2147483648; };
}
const ids = Array.from({ length: 294 }, (_, i) => 'e' + (i + 1));

test('elegir: n distintos de la lista, sin tocar la original', () => {
  const copia = ids.slice();
  const r = T.elegir(ids, 10, semilla(7));
  assert.equal(r.length, 10);
  assert.equal(new Set(r).size, 10);
  assert.ok(r.every((x) => ids.includes(x)));
  assert.deepEqual(ids, copia);
  // Con menos elementos que n, salen todos
  assert.deepEqual(T.elegir(['a', 'b'], 10, semilla(1)).sort(), ['a', 'b']);
  assert.deepEqual(T.elegir([], 10, semilla(1)), []);
});

test('elegir varía con el azar', () => {
  const a = T.elegir(ids, 10, semilla(1)).join();
  const b = T.elegir(ids, 10, semilla(2)).join();
  assert.notEqual(a, b);
});

test('una ronda: 10 preguntas, cuenta aciertos y guarda los fallos', () => {
  const r = T.nuevaRonda(ids, semilla(3));
  assert.equal(r.preguntas.length, T.PREGUNTAS);
  let fin = false;
  for (let i = 0; i < 10; i++) fin = T.responder(r, i % 3 !== 0); // falla la 1.ª, 4.ª, 7.ª y 10.ª
  assert.equal(fin, true);
  assert.equal(r.aciertos, 6);
  assert.deepEqual(r.fallos, [r.preguntas[0], r.preguntas[3], r.preguntas[6], r.preguntas[9]]);
  // Responder de más no cambia nada
  assert.equal(T.responder(r, true), true);
  assert.equal(r.aciertos, 6);
});

test('mejorMarca: la primera vez, al superarla y al no superarla', () => {
  assert.deepEqual(T.mejorMarca(null, 0), { marca: 0, nueva: true });
  assert.deepEqual(T.mejorMarca('6', 8), { marca: 8, nueva: true });
  assert.deepEqual(T.mejorMarca('8', 8), { marca: 8, nueva: false });
  assert.deepEqual(T.mejorMarca('basura', 3), { marca: 3, nueva: true });
});

test('valoracion según los aciertos', () => {
  assert.equal(T.valoracion(10, 10), '¡Pleno! Te sabes el reglamento.');
  assert.equal(T.valoracion(7, 10), 'Muy bien: casi todo controlado.');
  assert.equal(T.valoracion(4, 10), 'No está mal. Repasa las que fallaste.');
  assert.equal(T.valoracion(1, 10), 'Toca repasar: abajo tienes las que fallaste.');
});
