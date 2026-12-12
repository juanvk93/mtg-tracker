// Consulta de cartas del reglamento (modo «Cartas»): funciones puras sobre los datos de la
// API de Scryfall, sin nada del navegador, para probarlas con node --test
// (tests/js/cartas.test.js). La página (reglamento.html) hace las peticiones y pinta.
(function (raiz, fabrica) {
  if (typeof module === 'object' && module.exports) module.exports = fabrica();
  else raiz.MTGCartas = fabrica();
})(this, function () {
  'use strict';

  var MIN_LETRAS = 3;      // menos letras dan demasiadas cartas
  var MAX_RESULTADOS = 20; // las que se listan; si hay más, se pide afinar

  // Igual que reglamento.Normalizar (Go): minúsculas, sin acentos ni ñ, y todo lo que no sea
  // letra o cifra pasa a ser un espacio.
  function normalizar(s) {
    return (s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim();
  }

  // limpiar deja solo letras (también con tilde), cifras, apóstrofos y espacios: así lo que
  // se escribe nunca se lee como sintaxis de búsqueda de Scryfall (comillas, «:», «-»…).
  function limpiar(texto) {
    return (texto || '').replace(/[^\p{L}\p{N}' ]+/gu, ' ').replace(/\s+/g, ' ').trim();
  }

  // consultas devuelve las dos búsquedas (por el nombre en español y en inglés) o null si
  // hay menos de MIN_LETRAS letras. Se busca con palabras sueltas, que en Scryfall no
  // distinguen tildes («angeles» encuentra «Rogar a los ángeles»), y «or»/«and», que son
  // operadores, van entre comillas para buscarse como palabras.
  function consultas(texto) {
    var t = limpiar(texto);
    if (t.replace(/[^\p{L}\p{N}]/gu, '').length < MIN_LETRAS) return null;
    t = t.split(' ').map(function (p) { return /^(or|and)$/i.test(p) ? '"' + p + '"' : p; }).join(' ');
    return { es: t + ' lang:es', en: t };
  }

  function claveOracle(c) {
    return c.oracle_id || (c.card_faces && c.card_faces[0] && c.card_faces[0].oracle_id) || c.id;
  }

  // nombreEs es el nombre impreso en español de una carta (con sus caras «A // B»), o null.
  function nombreEs(c) {
    if (c.printed_name) return c.printed_name;
    if (c.card_faces && c.card_faces.length && c.card_faces.every(function (f) { return f.printed_name; })) {
      return c.card_faces.map(function (f) { return f.printed_name; }).join(' // ');
    }
    return null;
  }

  // fusionar junta los resultados de las dos búsquedas sin repetir cartas (por oracle_id):
  // primero los que coinciden en español, luego los que solo coinciden en inglés.
  function fusionar(es, en) {
    var vistos = {}, todas = [];
    [[es || [], true], [en || [], false]].forEach(function (par) {
      par[0].forEach(function (c) {
        var k = claveOracle(c);
        if (vistos[k]) return;
        vistos[k] = true;
        todas.push({ clave: k, nombre: (par[1] && nombreEs(c)) || c.name, ingles: c.name, carta: c });
      });
    });
    return { lista: todas.slice(0, MAX_RESULTADOS), total: todas.length };
  }

  // textoEs es el texto impreso en español de una carta o cara, o '' si no lo hay. Scryfall
  // da a veces como «texto impreso» de una impresión española el Oracle en inglés (pasa en
  // Edge of Eternities): ese no cuenta.
  function textoEs(f) {
    return f.printed_text && f.printed_text !== f.oracle_text ? f.printed_text : '';
  }

  function tieneTextoEs(c) {
    return !!(textoEs(c) || (c.card_faces && c.card_faces.some(function (f) { return textoEs(f); })));
  }

  // elegirImpresion toma, de las impresiones en español de la más nueva a la más antigua, la
  // primera que trae texto en español de verdad (algunas, como las de PSAL, vienen sin él, y
  // otras con el texto en inglés).
  function elegirImpresion(impresiones) {
    for (var i = 0; i < (impresiones || []).length; i++) {
      if (tieneTextoEs(impresiones[i])) return impresiones[i];
    }
    return null;
  }

  // caras devuelve las caras de la carta (una, o dos en las de dos caras y las partidas), con
  // el texto en español si lo hay y siempre el Oracle en inglés.
  function caras(c) {
    var lista = c.card_faces && c.card_faces.length ? c.card_faces : [c];
    return lista.map(function (f) {
      return {
        nombre: f.printed_name || f.name,
        ingles: f.name,
        coste: f.mana_cost || '',
        tipo: f.printed_type_line || f.type_line || '',
        texto: textoEs(f),
        oracle: f.oracle_text || ''
      };
    });
  }

  // imagenes: la de la carta o, en las de dos caras, la de cada cara.
  function imagenes(c) {
    if (c.image_uris && c.image_uris.normal) return [c.image_uris.normal];
    return (c.card_faces || []).filter(function (f) { return f.image_uris && f.image_uris.normal; })
      .map(function (f) { return f.image_uris.normal; });
  }

  // trocear parte un texto de carta en trozos para pintarlos: texto, saltos de línea y
  // símbolos ({T}, {2/W}…) con su icono de Mana Font si está en el mapa verificado
  // (reglamento.simbolos); si no, el símbolo se deja escrito tal cual.
  function trocear(texto, simbolos) {
    var trozos = [];
    (texto || '').split('\n').forEach(function (linea, i) {
      if (i > 0) trozos.push({ tipo: 'salto' });
      var re = /\{([^{}]+)\}/g, ultimo = 0, m;
      while ((m = re.exec(linea))) {
        if (m.index > ultimo) trozos.push({ tipo: 'texto', valor: linea.slice(ultimo, m.index) });
        var s = simbolos[m[1]];
        trozos.push(s ? { tipo: 'simbolo', clase: s[0], etiqueta: s[1] } : { tipo: 'texto', valor: m[0] });
        ultimo = re.lastIndex;
      }
      if (ultimo < linea.length) trozos.push({ tipo: 'texto', valor: linea.slice(ultimo) });
    });
    return trozos;
  }

  // fichaDe busca la ficha del reglamento de una palabra clave de Scryfall. Si no tiene ficha
  // propia, prueba con su mecánica base: «[tipo]cycling» es ciclo (702.29e), «[tipo]walk» es
  // cruzar tierra (702.14a), «hexproof from…» es antimaleficio (702.11d) y «commander
  // ninjutsu», ninjutsu (702.49d).
  function fichaDe(palabra, claves) {
    var k = normalizar(palabra);
    if (claves[k]) return claves[k];
    if (/cycling$/.test(k)) return claves.cycling || null;
    if (/walk$/.test(k)) return claves.landwalk || null;
    if (/^hexproof from/.test(k)) return claves.hexproof || null;
    if (/^commander /.test(k)) return claves[k.slice('commander '.length)] || null;
    return null;
  }

  // mecanicas: las fichas de las palabras clave de la carta, sin repetir.
  function mecanicas(keywords, claves) {
    var vistas = {}, res = [];
    (keywords || []).forEach(function (kw) {
      var f = fichaDe(kw, claves);
      if (f && !vistas[f.id]) { vistas[f.id] = true; res.push(f); }
    });
    return res;
  }

  // rulingsOficiales: solo los de Wizards (source «wotc»), como en el resto del reglamento.
  function rulingsOficiales(lista) {
    return (lista || []).filter(function (r) { return r.source === 'wotc'; });
  }

  return {
    MIN_LETRAS: MIN_LETRAS, MAX_RESULTADOS: MAX_RESULTADOS,
    normalizar: normalizar, limpiar: limpiar, consultas: consultas, fusionar: fusionar, nombreEs: nombreEs,
    elegirImpresion: elegirImpresion, caras: caras, imagenes: imagenes, trocear: trocear,
    fichaDe: fichaDe, mecanicas: mecanicas, rulingsOficiales: rulingsOficiales
  };
});
