// Tests de las rondas sugeridas (static/js/rondas.js).
// Se ejecutan con: node --test tests/js/rondas.test.js  (el CI lo hace en cada push)
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const R = require('../../static/js/rondas.js');

const ids = (n) => Array.from({ length: n }, (_, i) => String(i + 1));
const clave = (a, b) => (a < b ? a + '|' + b : b + '|' + a);

// Comprueba que las rondas cubren justo los enfrentamientos que faltan, una vez cada uno, y
// que nadie juega dos veces en una ronda ni aparece a la vez jugando y descansando.
function comprobar(plan, jugadores) {
  const faltan = new Set(plan.faltan.map(([a, b]) => clave(a, b)));
  const vistos = new Set();
  for (const r of plan.rondas) {
    const enRonda = new Set();
    for (const [a, b] of r.partidas) {
      assert.notEqual(a, b);
      assert.ok(!enRonda.has(a) && !enRonda.has(b), 'alguien juega dos veces en una ronda');
      enRonda.add(a);
      enRonda.add(b);
      const k = clave(a, b);
      assert.ok(faltan.has(k), `la partida ${k} no estaba pendiente`);
      assert.ok(!vistos.has(k), `la partida ${k} sale dos veces`);
      vistos.add(k);
    }
    for (const d of r.descansan) {
      assert.ok(!enRonda.has(d), `${d} juega y descansa a la vez`);
      assert.ok(jugadores.includes(d));
    }
  }
  assert.equal(vistos.size, faltan.size, 'faltan partidas por proponer');
}

test('sin nada jugado, el calendario completo usa el mínimo de rondas', () => {
  for (let n = 2; n <= 12; n++) {
    const j = ids(n);
    const plan = R.planificar(j, []);
    assert.equal(plan.total, (n * (n - 1)) / 2);
    assert.equal(plan.jugados, 0);
    assert.equal(plan.rondas.length, n % 2 === 0 ? n - 1 : n, `con ${n} jugadores`);
    comprobar(plan, j);
    // Con número impar descansa uno por ronda y cada jugador descansa una sola vez
    if (n % 2 === 1) {
      const descansos = plan.rondas.flatMap((r) => r.descansan);
      assert.equal(descansos.length, n);
      assert.equal(new Set(descansos).size, n);
    } else {
      assert.ok(plan.rondas.every((r) => r.descansan.length === 0));
    }
  }
});

test('con 8 jugadores, la primera ronda empareja a todos', () => {
  const plan = R.planificar(ids(8), []);
  assert.equal(plan.rondas[0].partidas.length, 4);
});

test('lo jugado no se vuelve a proponer, juegue quien juegue primero', () => {
  const j = ids(4);
  const plan = R.planificar(j, [['1', '2'], ['4', '3']]);
  assert.equal(plan.jugados, 2);
  assert.deepEqual(plan.faltan.map(([a, b]) => clave(a, b)).sort(), ['1|3', '1|4', '2|3', '2|4']);
  assert.equal(plan.rondas.length, 2);
  comprobar(plan, j);
});

test('con una partida jugada entre 4, quedan 3 rondas (alguien tiene aún 3 rivales)', () => {
  const j = ids(4);
  const plan = R.planificar(j, [['1', '2']]);
  assert.equal(plan.faltan.length, 5);
  assert.equal(plan.rondas.length, 3);
  comprobar(plan, j);
});

test('si las rondas no se respetan, se recalcula con lo que de verdad falta', () => {
  // 6 jugadores: se juegan partidas que no estaban en la primera ronda propuesta
  const j = ids(6);
  const jugadas = [['1', '3'], ['2', '5'], ['4', '6'], ['1', '6']];
  const plan = R.planificar(j, jugadas);
  assert.equal(plan.jugados, 4);
  assert.equal(plan.faltan.length, 11);
  comprobar(plan, j);
  // Nadie tiene más de 5 rivales, así que el mínimo teórico son 5 rondas; no debe pasar de 6
  assert.ok(plan.rondas.length >= 4 && plan.rondas.length <= 6, `${plan.rondas.length} rondas`);
});

test('quien ya ha jugado contra todos sale como terminado y no descansa', () => {
  const j = ids(4);
  const plan = R.planificar(j, [['1', '2'], ['1', '3'], ['1', '4']]);
  assert.deepEqual(plan.terminados, ['1']);
  for (const r of plan.rondas) assert.ok(!r.descansan.includes('1'));
  comprobar(plan, j);
});

test('todo jugado: sin rondas y todos terminados', () => {
  const j = ids(3);
  const plan = R.planificar(j, [['1', '2'], ['2', '3'], ['3', '1']]);
  assert.equal(plan.faltan.length, 0);
  assert.equal(plan.rondas.length, 0);
  assert.deepEqual(plan.terminados, j);
});

test('se ignoran las partidas de quien no juega, los repetidos y los números', () => {
  const plan = R.planificar([1, 2, 2, 3], [[1, 9], [2, 2], ['3', '1']]);
  assert.equal(plan.total, 3);
  assert.equal(plan.jugados, 1);
  comprobar(plan, ['1', '2', '3']);
});

test('con 0 o 1 jugador no hay nada que emparejar', () => {
  for (const j of [[], ['1']]) {
    const plan = R.planificar(j, []);
    assert.equal(plan.total, 0);
    assert.equal(plan.rondas.length, 0);
    assert.deepEqual(plan.terminados, []);
  }
});

test('el resultado es siempre el mismo para los mismos datos', () => {
  const j = ids(7);
  const jugadas = [['1', '2'], ['3', '4'], ['5', '6'], ['7', '1']];
  assert.deepEqual(R.planificar(j, jugadas), R.planificar(j, jugadas));
});

test('con muchos jugadores elige pareja a pareja y sigue cubriendo todo', () => {
  const n = R.MAX_BUSQUEDA_COMPLETA + 4;
  const j = ids(n);
  const plan = R.planificar(j, [['1', '2'], ['3', '4']]);
  comprobar(plan, j);
  assert.ok(plan.rondas.length <= n + 2, `${plan.rondas.length} rondas`);
});

test('en partidas a medias, nunca usa más rondas que el máximo de rivales pendientes + 1', () => {
  // Muestreo determinista de situaciones a mitad de draft con 4 a 9 jugadores
  let semilla = 7;
  const azar = () => (semilla = (semilla * 1103515245 + 12345) % 2147483648) / 2147483648;
  for (let caso = 0; caso < 300; caso++) {
    const n = 4 + Math.floor(azar() * 6);
    const j = ids(n);
    const jugadas = [];
    for (let a = 1; a <= n; a++) for (let b = a + 1; b <= n; b++) if (azar() < 0.4) jugadas.push([String(a), String(b)]);
    const plan = R.planificar(j, jugadas);
    comprobar(plan, j);
    const grado = {};
    plan.faltan.forEach(([a, b]) => { grado[a] = (grado[a] || 0) + 1; grado[b] = (grado[b] || 0) + 1; });
    const maxGrado = Math.max(0, ...Object.values(grado));
    assert.ok(plan.rondas.length >= maxGrado);
    assert.ok(plan.rondas.length <= maxGrado + 1, `caso ${caso}: ${plan.rondas.length} rondas con máximo ${maxGrado}`);
  }
});
