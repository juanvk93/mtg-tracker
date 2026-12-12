// Tests de la consulta de cartas del reglamento (static/js/cartas.js).
// Se ejecutan con: node --test tests/js/cartas.test.js  (el CI lo hace en cada push)
// Los datos imitan la forma de la API de Scryfall (comprobada el 12-dic-2026).
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const C = require('../../static/js/cartas.js');

const SIMBOLOS = { T: ['ms-tap', 'girar'], W: ['ms-w', 'blanco'], X: ['ms-x', 'X'], '2/W': ['ms-2w', 'blanco o 2 cualesquiera'] };
const CLAVES = {
  miracle: { id: 'milagro', nombre: 'Milagro' }, flying: { id: 'vuela', nombre: 'Vuela' },
  cycling: { id: 'ciclo', nombre: 'Ciclo' }, landwalk: { id: 'cruza-tierra', nombre: 'Cruza [tipo de tierra]' },
  hexproof: { id: 'antimaleficio', nombre: 'Antimaleficio' }, ninjutsu: { id: 'ninjutsu', nombre: 'Ninjutsu' }
};

test('normalizar hace lo mismo que reglamento.Normalizar (Go)', () => {
  assert.equal(C.normalizar('Level Up'), 'level up');
  assert.equal(C.normalizar('Start your engines!'), 'start your engines');
  assert.equal(C.normalizar('  Árbol—ñu  '), 'arbol nu');
});

test('limpiar quita todo lo que Scryfall leería como sintaxis', () => {
  assert.equal(C.limpiar('  Rogar   a "los" ángeles '), 'Rogar a los ángeles');
  assert.equal(C.limpiar('t:creature -o:draw'), 't creature o draw');
  assert.equal(C.limpiar("Hoarder's Greed"), "Hoarder's Greed");
});

test('consultas: en español y en inglés, con un mínimo de letras y «or» como palabra', () => {
  assert.deepEqual(C.consultas('rogar'), { es: 'rogar lang:es', en: 'rogar' });
  assert.equal(C.consultas('ro'), null);
  assert.equal(C.consultas('  "" :: '), null);
  assert.deepEqual(C.consultas('Fight or Flight'), { es: 'Fight "or" Flight lang:es', en: 'Fight "or" Flight' });
});

test('fusionar junta las dos búsquedas sin repetir cartas, el español primero', () => {
  const rogarEs = { oracle_id: 'o1', name: 'Entreat the Angels', printed_name: 'Rogar a los ángeles', lang: 'es' };
  const rogarEn = { oracle_id: 'o1', name: 'Entreat the Angels', lang: 'en' };
  const otraEn = { oracle_id: 'o2', name: 'Angelic Chorus', lang: 'en' };
  const r = C.fusionar([rogarEs], [rogarEn, otraEn]);
  assert.equal(r.total, 2);
  assert.deepEqual(r.lista.map((x) => [x.nombre, x.ingles]), [['Rogar a los ángeles', 'Entreat the Angels'], ['Angelic Chorus', 'Angelic Chorus']]);
  // Con más de MAX_RESULTADOS se lista el máximo y se cuenta el total
  const muchas = Array.from({ length: 30 }, (_, i) => ({ oracle_id: 'x' + i, name: 'Carta ' + i }));
  const m = C.fusionar([], muchas);
  assert.equal(m.lista.length, C.MAX_RESULTADOS);
  assert.equal(m.total, 30);
});

test('nombreEs: el impreso, las caras unidas o null', () => {
  assert.equal(C.nombreEs({ printed_name: 'Rogar a los ángeles' }), 'Rogar a los ángeles');
  assert.equal(C.nombreEs({ card_faces: [{ printed_name: 'A' }, { printed_name: 'B' }] }), 'A // B');
  assert.equal(C.nombreEs({ name: 'Lightning Bolt' }), null);
});

test('elegirImpresion salta las impresiones en español sin texto (como las de PSAL)', () => {
  const psal = { set: 'psal', printed_name: 'Kami', printed_text: '' };
  const sok = { set: 'sok', printed_name: 'Kami', printed_text: 'Migración de almas 3' };
  assert.equal(C.elegirImpresion([psal, sok]), sok);
  const dfc = { set: 'mid', card_faces: [{ printed_text: 'Al comienzo…' }, { printed_text: 'Vuela.' }] };
  assert.equal(C.elegirImpresion([dfc]), dfc);
  assert.equal(C.elegirImpresion([psal]), null);
  assert.equal(C.elegirImpresion([]), null);
  // Edge of Eternities: la impresión «española» trae el Oracle en inglés como texto impreso
  const eoe = { set: 'eoe', printed_name: 'Engendramundos voraz', printed_text: 'Ward {3}', oracle_text: 'Ward {3}' };
  assert.equal(C.elegirImpresion([eoe]), null);
  const vieja = { set: 'xxx', printed_text: 'Rebatir {3}', oracle_text: 'Ward {3}' };
  assert.equal(C.elegirImpresion([eoe, vieja]), vieja);
  assert.equal(C.caras(eoe)[0].texto, '');
  assert.equal(C.caras(eoe)[0].nombre, 'Engendramundos voraz');
});

test('caras e imagenes de una carta normal y de una de dos caras', () => {
  const rogar = {
    name: 'Entreat the Angels', printed_name: 'Rogar a los ángeles', mana_cost: '{X}{X}{W}{W}{W}',
    type_line: 'Sorcery', printed_type_line: 'Conjuro', oracle_text: 'Create X 4/4…', printed_text: 'Crea X fichas…',
    image_uris: { normal: 'https://cards.scryfall.io/normal/rogar.jpg' }
  };
  assert.deepEqual(C.caras(rogar), [{
    nombre: 'Rogar a los ángeles', ingles: 'Entreat the Angels', coste: '{X}{X}{W}{W}{W}', tipo: 'Conjuro', texto: 'Crea X fichas…', oracle: 'Create X 4/4…'
  }]);
  assert.deepEqual(C.imagenes(rogar), ['https://cards.scryfall.io/normal/rogar.jpg']);

  const delver = {
    name: 'Delver of Secrets // Insectile Aberration', layout: 'transform',
    card_faces: [
      { name: 'Delver of Secrets', printed_name: 'Delver of Secrets', mana_cost: '{U}', type_line: 'Creature — Human Wizard',
        printed_type_line: 'Criatura — Hechicero humano', oracle_text: 'At the beginning…', printed_text: 'Al comienzo…', image_uris: { normal: 'a.jpg' } },
      { name: 'Insectile Aberration', mana_cost: '', type_line: 'Creature — Human Insect', oracle_text: 'Flying', image_uris: { normal: 'b.jpg' } }
    ]
  };
  const cs = C.caras(delver);
  assert.equal(cs.length, 2);
  assert.equal(cs[1].nombre, 'Insectile Aberration'); // sin nombre impreso: el inglés
  assert.equal(cs[1].tipo, 'Creature — Human Insect'); // sin tipo impreso: el inglés
  assert.equal(cs[1].texto, '');
  assert.deepEqual(C.imagenes(delver), ['a.jpg', 'b.jpg']);
});

test('trocear: texto, saltos de línea y símbolos con icono (los desconocidos, escritos)', () => {
  assert.deepEqual(C.trocear('{T}: Agrega {W}.\nMilagro {X}{R/W/P}', SIMBOLOS), [
    { tipo: 'simbolo', clase: 'ms-tap', etiqueta: 'girar' },
    { tipo: 'texto', valor: ': Agrega ' },
    { tipo: 'simbolo', clase: 'ms-w', etiqueta: 'blanco' },
    { tipo: 'texto', valor: '.' },
    { tipo: 'salto' },
    { tipo: 'texto', valor: 'Milagro ' },
    { tipo: 'simbolo', clase: 'ms-x', etiqueta: 'X' },
    { tipo: 'texto', valor: '{R/W/P}' }
  ]);
  assert.deepEqual(C.trocear('', SIMBOLOS), []);
});

test('mecanicas: palabras clave de Scryfall a fichas, con las variantes de su mecánica base', () => {
  assert.deepEqual(C.mecanicas(['Miracle', 'Flying', 'Miracle', 'Transform'], CLAVES), [CLAVES.miracle, CLAVES.flying]);
  assert.deepEqual(C.mecanicas(['Basic landcycling', 'Swampcycling'], CLAVES), [CLAVES.cycling]);
  assert.equal(C.fichaDe('Plainswalk', CLAVES), CLAVES.landwalk);
  assert.equal(C.fichaDe('Hexproof from', CLAVES), CLAVES.hexproof);
  assert.equal(C.fichaDe('Commander ninjutsu', CLAVES), CLAVES.ninjutsu);
  assert.equal(C.fichaDe('Assist', CLAVES), null);
});

test('rulingsOficiales: solo los de Wizards', () => {
  const r = [{ source: 'wotc', comment: 'A' }, { source: 'scryfall', comment: 'B' }, { source: 'wotc', comment: 'C' }];
  assert.deepEqual(C.rulingsOficiales(r).map((x) => x.comment), ['A', 'C']);
  assert.deepEqual(C.rulingsOficiales(undefined), []);
});
