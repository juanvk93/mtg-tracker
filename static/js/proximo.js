// Cuenta atrás del próximo draft (tarjeta de la portada), sin nada del navegador para poder
// probarla con node --test (tests/js/proximo.test.js). Las fechas son horas locales.
(function (raiz, fabrica) {
  if (typeof module === 'object' && module.exports) module.exports = fabrica();
  else raiz.MTGProximo = fabrica();
})(this, function () {
  'use strict';

  var DIA_MS = 86400000;

  function inicioDelDia(d) { return new Date(d.getFullYear(), d.getMonth(), d.getDate()); }

  // duracion escribe minutos como «45 min», «2 h» o «2 h 15 min».
  function duracion(min) {
    if (min < 60) return min + ' min';
    var h = Math.floor(min / 60), m = min % 60;
    return m ? h + ' h ' + m + ' min' : h + ' h';
  }

  // estado decide qué enseña la tarjeta: oculta si el día del draft ya pasó; el mismo día,
  // «¡Hoy hay draft!» con lo que falta para empezar; el día antes, «Mañana hay draft»; y si
  // no, cuántos días faltan (contando días del calendario, no bloques de 24 horas).
  function estado(cuando, ahora) {
    // Math.round y no floor: con el cambio de hora un día dura 23 o 25 horas
    var dias = Math.round((inicioDelDia(cuando) - inicioDelDia(ahora)) / DIA_MS);
    if (dias < 0) return { oculto: true };
    if (dias === 0) {
      var min = Math.ceil((cuando - ahora) / 60000);
      return { titulo: '¡Hoy hay draft!', detalle: min > 0 ? 'Empieza en ' + duracion(min) : 'Ya ha empezado' };
    }
    if (dias === 1) return { titulo: 'Mañana hay draft' };
    return { titulo: 'Faltan ' + dias + ' días' };
  }

  // leer interpreta el data-cuando de la portada («2027-01-09T18:00») como hora local.
  function leer(texto) {
    var m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(texto || '');
    if (!m) return null;
    return new Date(+m[1], +m[2] - 1, +m[3], +m[4], +m[5]);
  }

  return { estado: estado, leer: leer, duracion: duracion };
});
