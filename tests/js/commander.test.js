// Tests de la lógica del contador de Commander (static/js/commander.js).
// Se ejecutan con: node --test tests/js/commander.test.js  (el CI lo hace en cada push)
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const C = require('../../static/js/commander.js');

test('una partida nueva empieza a 40 con 4 jugadores y sin nada apuntado', () => {
  const e = C.nuevaPartida(4, 40);
  assert.equal(e.n, 4);
  assert.deepEqual(e.vidas, [40, 40, 40, 40]);
  assert.deepEqual(e.nombres, ['Jugador 1', 'Jugador 2', 'Jugador 3', 'Jugador 4']);
  assert.equal(e.comandante.length, 4);
  assert.ok(e.comandante.every((fila) => fila.length === 4 && fila.every((x) => x === 0)));
  assert.equal(e.opciones.impuesto, true);
  assert.equal(C.empezada(e), false);
  for (let j = 0; j < 4; j++) assert.equal(C.eliminado(e, j), null);
});

test('valores no válidos caen en 4 jugadores y 40 vidas; con 3 jugadores todo mide 3', () => {
  assert.equal(C.nuevaPartida(7, 40).n, 4);
  assert.equal(C.nuevaPartida(4, 33).vidaInicial, 40);
  const e = C.nuevaPartida(3, 30);
  assert.deepEqual(e.vidas, [30, 30, 30]);
  assert.equal(e.comandante[2].length, 3);
});

test('una partida nueva conserva los nombres y las opciones de la anterior', () => {
  const a = C.nuevaPartida(4, 40);
  a.nombres[0] = 'Ana';
  a.opciones.veneno = true;
  a.opciones.impuesto = false;
  const b = C.nuevaPartida(3, 40, a);
  assert.deepEqual(b.nombres, ['Ana', 'Jugador 2', 'Jugador 3']);
  assert.equal(b.opciones.veneno, true);
  assert.equal(b.opciones.impuesto, false);
});

test('el daño de comandante resta vida y al corregirlo la devuelve', () => {
  const e = C.nuevaPartida(4, 40);
  assert.equal(C.danoComandante(e, 0, 2, 7), 7);
  assert.equal(e.comandante[0][2], 7);
  assert.equal(e.vidas[0], 33);
  assert.equal(C.danoComandante(e, 0, 2, -2), -2);
  assert.equal(e.comandante[0][2], 5);
  assert.equal(e.vidas[0], 35);
  // No baja de 0: corregir de más no regala vida
  assert.equal(C.danoComandante(e, 0, 2, -10), -5);
  assert.equal(e.comandante[0][2], 0);
  assert.equal(e.vidas[0], 40);
  // Nadie se hace daño de comandante a sí mismo en este contador
  assert.equal(C.danoComandante(e, 1, 1, 5), 0);
  assert.equal(e.vidas[1], 40);
});

test('21 de un mismo comandante elimina; 21 repartidos entre dos, no', () => {
  const e = C.nuevaPartida(4, 40);
  C.danoComandante(e, 1, 0, 11);
  C.danoComandante(e, 1, 3, 10);
  assert.equal(e.vidas[1], 19);
  assert.equal(C.eliminado(e, 1), null);
  C.danoComandante(e, 1, 0, 10);
  assert.equal(C.eliminado(e, 1), 'comandante');
});

test('se pierde con 0 vidas o menos, y con 10 venenos solo si se lleva el veneno', () => {
  const e = C.nuevaPartida(3, 20);
  C.cambiarVida(e, 2, -20);
  assert.equal(C.eliminado(e, 2), 'vida');
  C.cambiarVeneno(e, 0, 10);
  assert.equal(C.eliminado(e, 0), null);
  e.opciones.veneno = true;
  assert.equal(C.eliminado(e, 0), 'veneno');
  C.cambiarVeneno(e, 0, -15);
  assert.equal(e.veneno[0], 0);
});

test('el impuesto de comandante es 2 por cada lanzamiento anterior desde la zona de mando', () => {
  const e = C.nuevaPartida(4, 40);
  assert.equal(C.impuesto(e, 3), 0);
  C.cambiarLanzamientos(e, 3, 1);
  C.cambiarLanzamientos(e, 3, 1);
  assert.equal(C.impuesto(e, 3), 4);
  C.cambiarLanzamientos(e, 3, -5);
  assert.equal(e.lanzamientos[3], 0);
  assert.equal(C.empezada(e), false);
});

test('monarca e iniciativa: solo un jugador a la vez, y tocar la propia la quita', () => {
  const e = C.nuevaPartida(4, 40);
  C.alternar(e, 'monarca', 1);
  assert.equal(e.monarca, 1);
  C.alternar(e, 'monarca', 2);
  assert.equal(e.monarca, 2);
  C.alternar(e, 'monarca', 2);
  assert.equal(e.monarca, null);
  C.alternar(e, 'iniciativa', 0);
  assert.equal(e.iniciativa, 0);
  assert.equal(C.empezada(e), true);
});

test('cargar recupera una partida guardada y rechaza las mal formadas', () => {
  const e = C.nuevaPartida(3, 40);
  e.nombres = ['Ana', 'Luis', 'Marta'];
  C.danoComandante(e, 2, 0, 6);
  C.alternar(e, 'monarca', 1);
  const r = C.cargar(JSON.stringify(e));
  assert.deepEqual(r, e);

  // Texto roto o vacío: partida nueva por defecto
  assert.equal(C.cargar('no es json').n, 4);
  assert.equal(C.cargar(null).vidaInicial, 40);

  // Tamaños que no cuadran: partida nueva, pero con los nombres guardados
  const mal = JSON.parse(JSON.stringify(e));
  mal.vidas = [40, 40];
  const r2 = C.cargar(JSON.stringify(mal));
  assert.deepEqual(r2.vidas, [40, 40, 40]);
  assert.deepEqual(r2.nombres, ['Ana', 'Luis', 'Marta']);

  // Un monarca que no existe en la mesa
  const mal2 = JSON.parse(JSON.stringify(e));
  mal2.monarca = 5;
  assert.equal(C.cargar(JSON.stringify(mal2)).monarca, null);
});
