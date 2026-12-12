// Tests de la cuenta atrás del próximo draft (static/js/proximo.js).
// Se ejecutan con: node --test tests/js/proximo.test.js  (el CI lo hace en cada push)
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const P = require('../../static/js/proximo.js');

// Fechas locales: new Date(año, mes (0-11), día, hora, minuto)
const draft = new Date(2027, 0, 9, 18, 0); // sábado 9 de enero de 2027, 18:00

test('leer interpreta el data-cuando como hora local y rechaza lo mal formado', () => {
  assert.deepEqual(P.leer('2027-01-09T18:00'), draft);
  assert.equal(P.leer(''), null);
  assert.equal(P.leer('2027-01-09'), null);
  assert.equal(P.leer('9/1/2027 18:00'), null);
});

test('días antes: cuenta días del calendario, no bloques de 24 horas', () => {
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 4, 23, 30)), { titulo: 'Faltan 5 días' });
  // El jueves a las 20:00 faltan menos de 48 h, pero son 2 días del calendario
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 7, 20, 0)), { titulo: 'Faltan 2 días' });
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 8, 9, 0)), { titulo: 'Mañana hay draft' });
});

test('el mismo día: «¡Hoy hay draft!» con lo que falta, y luego «Ya ha empezado»', () => {
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 9, 0, 5)), { titulo: '¡Hoy hay draft!', detalle: 'Empieza en 17 h 55 min' });
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 9, 16, 0)), { titulo: '¡Hoy hay draft!', detalle: 'Empieza en 2 h' });
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 9, 17, 45, 30)), { titulo: '¡Hoy hay draft!', detalle: 'Empieza en 15 min' });
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 9, 18, 0)), { titulo: '¡Hoy hay draft!', detalle: 'Ya ha empezado' });
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 9, 23, 59)), { titulo: '¡Hoy hay draft!', detalle: 'Ya ha empezado' });
});

test('al día siguiente se oculta', () => {
  assert.deepEqual(P.estado(draft, new Date(2027, 0, 10, 0, 0)), { oculto: true });
  assert.deepEqual(P.estado(draft, new Date(2027, 2, 1, 12, 0)), { oculto: true });
});

test('con el cambio de hora de marzo los días se siguen contando bien', () => {
  // En España el último domingo de marzo de 2027 (día 28) se adelanta la hora
  const d = new Date(2027, 2, 30, 18, 0);
  assert.deepEqual(P.estado(d, new Date(2027, 2, 27, 18, 0)), { titulo: 'Faltan 3 días' });
});

test('duracion', () => {
  assert.equal(P.duracion(1), '1 min');
  assert.equal(P.duracion(59), '59 min');
  assert.equal(P.duracion(60), '1 h');
  assert.equal(P.duracion(135), '2 h 15 min');
});
