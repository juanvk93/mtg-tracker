// === MTG Tracker — Scripts de interactividad ===

// Activar/desactivar estilo visual de checkboxes personalizados
document.addEventListener('DOMContentLoaded', () => {
  // Registrar el service worker (PWA instalable + carga rápida)
  registrarServiceWorker();
  // Aviso "Nueva versión · RECARGAR" si la página es de una versión anterior
  vigilarVersion();

  // Tablas ordenables (ranking) y modo matriz de resultados
  initSortableTables();
  initFilasEnlace();
  initMatrizResultados();
  initEnfrentamientoUnico();
  initRondasSugeridas();
  initVaciarSesion();
  initNavMenu();
  initProximoDraft();
  // Gráficas que se desplazan de lado en el móvil y cuyo final es lo importante (Elo del perfil)
  document.querySelectorAll('.chart-al-final').forEach(c => { c.scrollLeft = c.scrollWidth; });

  // Checkboxes personalizados (colores maná y rivales)
  document.querySelectorAll('.mana-checkbox, .checkbox-label').forEach(label => {
    const input = label.querySelector('input[type="checkbox"]');
    if (!input) return;

    // Estado inicial
    if (input.checked) label.classList.add('checked');

    label.addEventListener('click', () => {
      // El click en el label cambia el estado del input automáticamente
      setTimeout(() => {
        label.classList.toggle('checked', input.checked);
      }, 0);
    });
  });

  // Evitar que un jugador se marque como rival de sí mismo en victorias
  document.querySelectorAll('[data-self-id]').forEach(form => {
    const selfId = form.dataset.selfId;
    const inputs = form.querySelectorAll(`input[value="${selfId}"]`);
    inputs.forEach(inp => {
      const parent = inp.closest('.checkbox-label');
      if (parent) {
        parent.style.opacity = '0.3';
        parent.style.pointerEvents = 'none';
      }
      inp.disabled = true;
    });
  });

  // Colapsables en el formulario de resultados
  document.querySelectorAll('.resultado-form-header').forEach(header => {
    header.addEventListener('click', () => {
      const body = header.nextElementSibling;
      if (!body) return;
      const isOpen = body.style.display !== 'none';
      body.style.display = isOpen ? 'none' : 'block';
      const icon = header.querySelector('.toggle-icon');
      if (icon) icon.textContent = isOpen ? '▶' : '▼';
    });
  });
});

// Manejar selección de jugadores para la sesión en el formulario de resultados
function toggleJugadorSesion(jugadorId, btn) {
  const jugadoresInput = document.getElementById('jugadores-sesion-ids');
  const resultadoCard = document.getElementById('resultado-card-' + jugadorId);

  const actuales = jugadoresInput.value
    ? jugadoresInput.value.split(',').filter(Boolean)
    : [];

  const idx = actuales.indexOf(String(jugadorId));
  if (idx === -1) {
    // Añadir
    actuales.push(String(jugadorId));
    btn.style.borderColor = 'var(--border-hover)';
    btn.style.color = 'var(--text)';
    btn.style.background = 'var(--bg-surface)';
    btn.style.fontWeight = '500';
    if (resultadoCard) resultadoCard.style.display = 'block';
  } else {
    // Quitar
    actuales.splice(idx, 1);
    btn.style.borderColor = '';
    btn.style.color = '';
    btn.style.background = '';
    btn.style.fontWeight = '';
    if (resultadoCard) resultadoCard.style.display = 'none';
  }

  jugadoresInput.value = actuales.join(',');

  // Actualizar visibilidad de las opciones de "Ganó a..." en TODOS los formularios:
  // un jugador que no juega la sesión no puede aparecer como rival vencido
  actualizarRivalesVisibles();
  pintarRondas();
}

// Oculta/muestra los checkboxes de rivales según los jugadores que juegan la sesión
function actualizarRivalesVisibles() {
  const jugadoresInput = document.getElementById('jugadores-sesion-ids');
  if (!jugadoresInput) return;

  const enSesion = jugadoresInput.value
    ? jugadoresInput.value.split(',').filter(Boolean)
    : [];

  // Recorrer todos los checkbox de tipo "victoria_*" que estén dentro de un
  // .checkbox-label (los de la vista detallada; la matriz se gestiona aparte)
  document.querySelectorAll('input[type="checkbox"][name^="victoria_"]').forEach(function(input) {
    const rivalID = input.value;
    const label = input.closest('.checkbox-label');
    if (!label) return;

    // Si el rival no juega se oculta y se marca como "fuera" (marcarEnfrentamientoUnicoDetallado
    // la deshabilita, y una casilla deshabilitada no se envía). No se desmarca: si se le
    // vuelve a añadir a la sesión por error, sus victorias siguen ahí.
    const fuera = !enSesion.includes(rivalID);
    label.style.display = fuera ? 'none' : '';
    if (fuera) input.dataset.fuera = '1';
    else delete input.dataset.fuera;
  });

  marcarEnfrentamientoUnicoDetallado();
}

// === MODO "CADA PAREJA SE ENFRENTA UNA VEZ" ===
// Si A venció a B, la casilla "B ganó a A" queda bloqueada (en rojo). Si ya venían
// marcadas las dos (datos antiguos), ambas se señalan como conflicto para corregirlas.
function modoUnicoActivo(formId) {
  const cb = document.querySelector('.modo-unico[data-form="' + formId + '"]');
  return !!(cb && cb.checked);
}

// Aplica el estado bloqueado/conflicto a un input según si su victoria inversa cuenta
// (marcada y de dos jugadores que juegan la sesión)
function aplicarBloqueoInverso(input, inversoMarcado, activo, marcador) {
  const bloqueado = activo && inversoMarcado && !input.checked;
  const conflicto = activo && inversoMarcado && input.checked;
  if (bloqueado) input.disabled = true;
  marcador.classList.toggle('bloqueado', bloqueado);
  marcador.classList.toggle('conflicto', conflicto);
  marcador.title = bloqueado ? 'Ya perdió contra este jugador: solo se enfrentan una vez'
    : conflicto ? 'Conflicto: los dos aparecen ganándose mutuamente' : marcador.dataset.titulo || '';
}

function marcarEnfrentamientoUnicoDetallado() {
  const form = document.getElementById('form-resultados');
  if (!form) return;
  const activo = modoUnicoActivo('form-resultados');
  form.querySelectorAll('input[type="checkbox"][name^="victoria_"]').forEach(function(input) {
    const label = input.closest('.checkbox-label');
    if (!label) return;
    const jugID = input.name.slice('victoria_'.length);
    const inverso = form.querySelector('input[name="victoria_' + input.value + '"][value="' + jugID + '"]');
    input.disabled = !!input.dataset.fuera;
    const inversoCuenta = !!(inverso && inverso.checked && !inverso.dataset.fuera);
    aplicarBloqueoInverso(input, inversoCuenta, activo, label);
  });
}

function initEnfrentamientoUnico() {
  const form = document.getElementById('form-resultados');
  if (!form) return;
  form.addEventListener('change', function(e) {
    if (e.target.name && e.target.name.indexOf('victoria_') === 0) marcarEnfrentamientoUnicoDetallado();
  });
  // Los dos formularios (detallado y matriz) tienen su propio check: se mantienen sincronizados
  const checks = document.querySelectorAll('.modo-unico');
  checks.forEach(function(cb) {
    cb.addEventListener('change', function() {
      checks.forEach(function(otro) { otro.checked = cb.checked; });
      marcarEnfrentamientoUnicoDetallado();
      const matriz = document.getElementById('form-matriz');
      if (matriz) matriz.dispatchEvent(new Event('change'));
    });
  });
}

// === RONDAS SUGERIDAS ===
// Solo con «Cada pareja se enfrenta una sola vez»: sin él la casilla se desactiva (el servidor
// también lo descarta). En Registrar resultados, el panel #rondas propone las rondas que faltan
// con lo marcado en la vista visible (detallada o matriz), sin guardar nada.
function initRondasSugeridas() {
  // Nueva sesión (panel de admin): la casilla depende de la de «una sola vez» del mismo formulario
  document.querySelectorAll('.rondas-sugeridas:not([data-form])').forEach(function(cb) {
    const unico = cb.form && cb.form.querySelector('[name="enfrentamiento_unico"]');
    if (!unico) return;
    const sincronizar = function() {
      cb.disabled = !unico.checked;
      if (!unico.checked) cb.checked = false;
    };
    unico.addEventListener('change', sincronizar);
    sincronizar();
  });

  // Registrar resultados: las dos casillas (detallada y matriz) se mantienen iguales
  const checks = document.querySelectorAll('.rondas-sugeridas[data-form]');
  if (!checks.length) return;
  const ajustar = function() {
    const unico = modoUnicoActivo('form-resultados');
    checks.forEach(function(cb) {
      cb.disabled = !unico;
      if (!unico) cb.checked = false;
    });
    pintarRondas();
  };
  checks.forEach(function(cb) {
    cb.addEventListener('change', function() {
      checks.forEach(function(otro) { otro.checked = cb.checked; });
      pintarRondas();
    });
  });
  document.querySelectorAll('.modo-unico').forEach(function(cb) { cb.addEventListener('change', ajustar); });
  ['form-resultados', 'form-matriz'].forEach(function(id) {
    const f = document.getElementById(id);
    if (f) f.addEventListener('change', pintarRondas);
  });
  // Al cambiar de vista, el panel pasa a leer la otra (este listener va después del de la matriz)
  const btn = document.getElementById('btn-vista-matriz');
  if (btn) btn.addEventListener('click', pintarRondas);
  ajustar();
}

// Lee quién juega (en el orden de la página) y las parejas que ya tienen ganador
function estadoSesionVisible() {
  const matriz = document.getElementById('form-matriz');
  const jugadores = [];
  const jugadas = [];
  if (matriz && matriz.style.display !== 'none') {
    matriz.querySelectorAll('.matriz-juega').forEach(function(cb) { if (cb.checked) jugadores.push(cb.dataset.jug); });
    matriz.querySelectorAll('.matriz-vict').forEach(function(inp) {
      if (inp.checked && !inp.disabled) jugadas.push([inp.closest('tr').dataset.jug, inp.value]);
    });
    return { formId: 'form-matriz', jugadores: jugadores, jugadas: jugadas };
  }
  const lista = document.getElementById('jugadores-sesion-ids');
  const enSesion = lista && lista.value ? lista.value.split(',').filter(Boolean) : [];
  document.querySelectorAll('[id^="btn-jug-"]').forEach(function(btn) {
    const id = btn.id.slice('btn-jug-'.length);
    if (enSesion.indexOf(id) !== -1) jugadores.push(id);
  });
  const detallada = document.getElementById('form-resultados');
  if (detallada) {
    detallada.querySelectorAll('input[type="checkbox"][name^="victoria_"]').forEach(function(inp) {
      if (inp.checked && !inp.dataset.fuera) jugadas.push([inp.name.slice('victoria_'.length), inp.value]);
    });
  }
  return { formId: 'form-resultados', jugadores: jugadores, jugadas: jugadas };
}

function pintarRondas() {
  const panel = document.getElementById('rondas');
  if (!panel || !window.MTGRondas) return;
  const estado = estadoSesionVisible();
  const cb = document.querySelector('.rondas-sugeridas[data-form="' + estado.formId + '"]');
  const activo = !!(cb && cb.checked && !cb.disabled) && modoUnicoActivo(estado.formId);
  panel.hidden = !activo;
  if (!activo) return;

  const plan = window.MTGRondas.planificar(estado.jugadores, estado.jugadas);
  const nombre = function(id) {
    const btn = document.getElementById('btn-jug-' + id);
    return btn ? btn.textContent.trim() : '?';
  };
  // Nombre con su avatar, copiando los nodos del botón del jugador (sin pasar HTML como texto)
  const jugador = function(id) {
    const span = document.createElement('span');
    span.className = 'rondas-jugador';
    const btn = document.getElementById('btn-jug-' + id);
    if (btn) btn.childNodes.forEach(function(n) { span.appendChild(n.cloneNode(true)); });
    else span.textContent = '?';
    return span;
  };
  const crear = function(tag, clase, texto) {
    const el = document.createElement(tag);
    if (clase) el.className = clase;
    if (texto) el.textContent = texto;
    return el;
  };

  document.getElementById('rondas-progreso').textContent = plan.total ? plan.jugados + ' de ' + plan.total + ' jugados' : '';
  const cuerpo = document.getElementById('rondas-cuerpo');
  cuerpo.textContent = '';
  if (estado.jugadores.length < 2) {
    cuerpo.appendChild(crear('p', 'rondas-vacio', 'Marca quién juega esta sesión para ver las rondas.'));
    return;
  }
  if (!plan.faltan.length) {
    cuerpo.appendChild(crear('p', 'rondas-vacio', 'Ya se han jugado todos los enfrentamientos.'));
    return;
  }

  const primera = plan.rondas[0];
  cuerpo.appendChild(crear('div', 'rondas-sub', plan.rondas.length > 1 ? 'Siguiente ronda · quedan ' + plan.rondas.length : 'Última ronda'));
  const lista = crear('ul', 'rondas-partidas');
  primera.partidas.forEach(function(par) {
    const li = crear('li');
    li.appendChild(jugador(par[0]));
    li.appendChild(crear('span', 'rondas-contra', 'contra'));
    li.appendChild(jugador(par[1]));
    lista.appendChild(li);
  });
  cuerpo.appendChild(lista);
  if (primera.descansan.length) {
    cuerpo.appendChild(crear('p', 'rondas-descansa', 'Descansa: ' + primera.descansan.map(nombre).join(', ')));
  }

  if (plan.rondas.length > 1) {
    cuerpo.appendChild(crear('div', 'rondas-sub', 'Después'));
    const ol = crear('ol', 'rondas-despues');
    ol.start = 2;
    plan.rondas.slice(1).forEach(function(r) {
      let texto = r.partidas.map(function(par) { return nombre(par[0]) + ' – ' + nombre(par[1]); }).join(' · ');
      if (r.descansan.length) texto += ' · descansa ' + r.descansan.map(nombre).join(', ');
      ol.appendChild(crear('li', '', texto));
    });
    cuerpo.appendChild(ol);
  }
  if (plan.terminados.length) {
    cuerpo.appendChild(crear('p', 'rondas-descansa', 'Ya han jugado contra todos: ' + plan.terminados.map(nombre).join(', ')));
  }
}

// === MENÚ DESPLEGABLE DEL NAV ===
// Cierra el <details> al pulsar fuera de él
function initNavMenu() {
  const cerrarMenus = function(salvo) {
    document.querySelectorAll('details.nav-menu[open]').forEach(function(menu) {
      if (!salvo || !menu.contains(salvo)) menu.removeAttribute('open');
    });
  };
  document.addEventListener('click', function(e) { cerrarMenus(e.target); });
  document.addEventListener('keydown', function(e) { if (e.key === 'Escape') cerrarMenus(null); });
  // Marca la herramienta de la página en la que estás
  document.querySelectorAll('.nav-menu-tile').forEach(function(a) {
    if (a.getAttribute('href') === location.pathname) a.classList.add('activo');
  });
}

// === TEMA CLARO/OSCURO ===
// Alterna el tema y lo guarda. El script inline del <head> lo aplica antes de pintar.
function toggleTema() {
  const root = document.documentElement;
  let actual = root.dataset.theme;
  if (!actual) {
    actual = (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) ? 'dark' : 'light';
  }
  const nuevo = actual === 'dark' ? 'light' : 'dark';
  root.dataset.theme = nuevo;
  try { localStorage.setItem('tema', nuevo); } catch (e) {}
}

// === ORDENAR TABLAS POR COLUMNA ===
// Cualquier tabla .sortable-table cuyas <th> tengan la clase .sortable se ordena
// al hacer clic en la cabecera. Usa data-val en las celdas para números/porcentajes.
function initSortableTables() {
  document.querySelectorAll('table.sortable-table').forEach(function(table) {
    table.querySelectorAll('thead th.sortable').forEach(function(th) {
      th.addEventListener('click', function() { sortTableByHeader(table, th); });
    });
  });
}

function sortTableByHeader(table, th) {
  const colIndex = th.cellIndex;
  const type = th.dataset.sort === 'num' ? 'num' : 'text';
  const tbody = table.querySelector('tbody');
  if (!tbody) return;

  // Dirección: si ya está activa, alterna; si no, num descendente / texto ascendente.
  let asc;
  if (th.classList.contains('sort-asc')) asc = false;
  else if (th.classList.contains('sort-desc')) asc = true;
  else asc = (type === 'text');

  const valorDe = function(row) {
    const cell = row.children[colIndex];
    if (!cell) return type === 'num' ? 0 : '';
    const raw = cell.dataset.val !== undefined ? cell.dataset.val : cell.textContent.trim();
    if (type === 'num') { const n = parseFloat(raw); return isNaN(n) ? 0 : n; }
    return raw.toLowerCase();
  };

  const rows = Array.prototype.slice.call(tbody.querySelectorAll('tr'));
  rows.sort(function(a, b) {
    const va = valorDe(a), vb = valorDe(b);
    if (va < vb) return asc ? -1 : 1;
    if (va > vb) return asc ? 1 : -1;
    return 0;
  });
  rows.forEach(function(r) { tbody.appendChild(r); });

  table.querySelectorAll('thead th').forEach(function(h) { h.classList.remove('sort-asc', 'sort-desc'); });
  th.classList.add(asc ? 'sort-asc' : 'sort-desc');

  // Renumerar la columna de posición (#) según el nuevo orden visible
  tbody.querySelectorAll('tr .rank-num').forEach(function(c, i) { c.textContent = i + 1; });
}

// Filas que llevan a otra página (tr[data-href]): toda la fila es "tocable", no solo el
// enlace del nombre. Los clics en enlaces o botones de la fila siguen funcionando igual.
function initFilasEnlace() {
  document.querySelectorAll('tr[data-href]').forEach(function(tr) {
    tr.addEventListener('click', function(e) {
      if (e.target.closest('a, button')) return;
      if (e.ctrlKey || e.metaKey) { window.open(tr.dataset.href, '_blank'); return; }
      location.href = tr.dataset.href;
    });
  });
}

// === MODO MATRIZ DE RESULTADOS ===
// Vista rápida: una casilla (fila, columna) = "el jugador de la fila venció al de la
// columna". Genera el mismo POST que la vista detallada.
function initMatrizResultados() {
  const form = document.getElementById('form-matriz');
  if (!form) return;
  const hidden = document.getElementById('matriz-jugadores');
  const juegaBoxes = form.querySelectorAll('.matriz-juega');

  function refrescar() {
    const juega = {};
    juegaBoxes.forEach(function(cb) { if (cb.checked) juega[cb.dataset.jug] = true; });
    hidden.value = Object.keys(juega).join(',');

    form.querySelectorAll('tr[data-jug]').forEach(function(tr) {
      tr.classList.toggle('fila-inactiva', !juega[tr.dataset.jug]);
    });
    // Una victoria solo es válida si juegan tanto la fila como la columna
    const activo = modoUnicoActivo('form-matriz');
    form.querySelectorAll('.matriz-vict').forEach(function(inp) {
      const rowId = inp.closest('tr').dataset.jug;
      const colId = inp.value;
      // Deshabilitada (no se envía) pero sin desmarcar, por si se vuelve a marcar "Jugó"
      inp.disabled = !(juega[rowId] && juega[colId]);
    });
    // Segunda pasada (ya con todas las casillas actualizadas): bloquear victorias inversas
    form.querySelectorAll('.matriz-vict').forEach(function(inp) {
      const rowId = inp.closest('tr').dataset.jug;
      const inverso = form.querySelector('tr[data-jug="' + inp.value + '"] .matriz-vict[value="' + rowId + '"]');
      const td = inp.closest('td');
      if (!td.dataset.titulo) td.dataset.titulo = '';
      const inversoCuenta = !!(inverso && inverso.checked && !inverso.disabled);
      aplicarBloqueoInverso(inp, inversoCuenta && !inp.disabled, activo, td);
    });
    // Colores y notas: habilitados solo si la fila juega
    form.querySelectorAll('.matriz-color-input, .matriz-notas').forEach(function(inp) {
      const rowId = inp.closest('tr').dataset.jug;
      inp.disabled = !juega[rowId];
    });
  }

  // Cualquier cambio (quién juega, victorias o el modo de enfrentamiento) recalcula la matriz
  form.addEventListener('change', refrescar);
  refrescar();

  // Alternar entre vista detallada y matriz
  const btn = document.getElementById('btn-vista-matriz');
  const detallada = document.getElementById('form-resultados');
  if (btn && detallada) {
    btn.addEventListener('click', function() {
      const mostrarMatriz = form.style.display === 'none';
      // Los dos formularios envían a la misma URL: antes de cambiar se copia lo editado
      // en la vista visible a la otra, para no guardar después datos antiguos
      if (mostrarMatriz) copiarDetalladaAMatriz(detallada, form);
      else copiarMatrizADetallada(form, detallada);
      form.style.display = mostrarMatriz ? 'block' : 'none';
      detallada.style.display = mostrarMatriz ? 'none' : 'block';
      btn.textContent = mostrarMatriz ? '📝 Vista detallada' : '⚡ Vista rápida (matriz)';
      if (mostrarMatriz) refrescar();
    });
  }
}

// Copia el estado (marcado y clase visual) de las casillas victoria_*/color_* y las
// notas de un formulario al otro. Las casillas se emparejan por name + value.
function copiarCampos(origen, destino) {
  destino.querySelectorAll('input[type="checkbox"][name^="victoria_"], input[type="checkbox"][name^="color_"]').forEach(function(inp) {
    const par = origen.querySelector('input[name="' + inp.name + '"][value="' + inp.value + '"]');
    inp.checked = !!(par && par.checked);
    const label = inp.closest('.checkbox-label, .mana-checkbox');
    if (label) label.classList.toggle('checked', inp.checked);
  });
  destino.querySelectorAll('input[type="text"][name^="notas_"]').forEach(function(inp) {
    const par = origen.querySelector('input[name="' + inp.name + '"]');
    if (par) inp.value = par.value;
  });
}

function copiarDetalladaAMatriz(detallada, matriz) {
  const ids = document.getElementById('jugadores-sesion-ids').value.split(',').filter(Boolean);
  matriz.querySelectorAll('.matriz-juega').forEach(function(cb) {
    cb.checked = ids.indexOf(cb.dataset.jug) !== -1;
  });
  copiarCampos(detallada, matriz);
  // Descripción y fecha solo se editan en la vista detallada; la matriz las lleva ocultas
  ['descripcion', 'coleccion', 'fecha'].forEach(function(nombre) {
    const origen = detallada.querySelector('[name="' + nombre + '"]');
    const destino = matriz.querySelector('[name="' + nombre + '"]');
    if (origen && destino) destino.value = origen.value;
  });
}

function copiarMatrizADetallada(matriz, detallada) {
  const actuales = document.getElementById('jugadores-sesion-ids').value.split(',').filter(Boolean);
  // Igualar quién juega sin que cada cambio desmarque victorias a mitad de la copia
  const original = window.actualizarRivalesVisibles;
  window.actualizarRivalesVisibles = function() {};
  matriz.querySelectorAll('.matriz-juega').forEach(function(cb) {
    const btn = document.getElementById('btn-jug-' + cb.dataset.jug);
    if (btn && cb.checked !== (actuales.indexOf(cb.dataset.jug) !== -1)) {
      toggleJugadorSesion(parseInt(cb.dataset.jug, 10), btn);
    }
  });
  window.actualizarRivalesVisibles = original;
  copiarCampos(matriz, detallada);
  actualizarRivalesVisibles();
}

// === VACIAR UNA SESIÓN ===
// Guardar sin ningún jugador marcado en una sesión que ya tenía resultados los borra
// todos, pero solo tras confirmarlo: el formulario envía vaciar=1 y el servidor exige
// ese campo, así un fallo del JS (lista vacía) nunca borra una sesión por accidente.
function initVaciarSesion() {
  document.querySelectorAll('form.form-guardar-resultados').forEach(function(form) {
    form.addEventListener('submit', function(e) {
      const lista = form.querySelector('[name="jugadores_sesion"]');
      const previo = form.querySelector('input[name="vaciar"]');
      if (previo) previo.remove();
      if (!lista || lista.value || !form.dataset.teniaResultados) return;
      if (!confirm('No has marcado a ningún jugador. ¿Borrar todos los resultados de esta sesión?')) {
        e.preventDefault();
        return;
      }
      const vaciar = document.createElement('input');
      vaciar.type = 'hidden';
      vaciar.name = 'vaciar';
      vaciar.value = '1';
      form.appendChild(vaciar);
    });
  });
}

// === SERVICE WORKER ===
// Se registra en /sw.js para que controle toda la web. Las versiones antiguas lo
// registraban en /static/sw.js (ámbito solo /static/): esa registración se elimina.
function registrarServiceWorker() {
  if (!('serviceWorker' in navigator)) return;
  navigator.serviceWorker.getRegistrations().then(function(regs) {
    regs.forEach(function(reg) {
      const sw = reg.active || reg.waiting || reg.installing;
      if (sw && sw.scriptURL.indexOf('/static/sw.js') !== -1) reg.unregister();
    });
  }).catch(function() {});
  navigator.serviceWorker.register('/sw.js').catch(function() {});
}

// === AVISO DE VERSIÓN NUEVA ===
// Cada página lleva su versión en <meta name="app-version"> y /version dice la que hay
// desplegada. Si no coinciden (una pestaña o la PWA abierta desde antes del despliegue),
// se ofrece recargar: el HTML llega nuevo y main.css/main.js también, porque sus URLs
// llevan ?v=<versión>. Se comprueba al abrir la página y al volver a ella, NUNCA con un
// temporizador: una pestaña olvidada preguntando cada pocos minutos mantendría despierto
// el servicio de Render (plan gratuito), que debe poder dormirse entre sesiones.
function vigilarVersion() {
  const meta = document.querySelector('meta[name="app-version"]');
  if (!meta || !window.fetch) return;
  const actual = meta.content;
  let avisado = false;

  function comprobar() {
    if (avisado || document.visibilityState !== 'visible') return;
    fetch('/version', { cache: 'no-store' })
      .then(function(r) { return r.ok ? r.json() : null; })
      .then(function(d) {
        if (d && d.version && d.version !== actual) {
          avisado = true;
          mostrarAvisoVersion(d.version);
        }
      })
      .catch(function() {}); // sin conexión: ya se comprobará al volver
  }

  comprobar();
  document.addEventListener('visibilitychange', comprobar);
}

function mostrarAvisoVersion(nueva) {
  const aviso = document.createElement('div');
  aviso.className = 'aviso-version';
  aviso.setAttribute('role', 'status');
  const texto = document.createElement('span');
  texto.textContent = 'Nueva versión v' + nueva;
  const recargar = document.createElement('button');
  recargar.type = 'button';
  recargar.className = 'aviso-version-btn';
  recargar.textContent = 'Recargar';
  recargar.addEventListener('click', function() {
    recargar.disabled = true;
    location.reload();
  });
  const cerrar = document.createElement('button');
  cerrar.type = 'button';
  cerrar.className = 'aviso-version-cerrar';
  cerrar.setAttribute('aria-label', 'Cerrar aviso');
  cerrar.textContent = '✕';
  cerrar.addEventListener('click', function() { aviso.remove(); });
  aviso.append(texto, recargar, cerrar);
  document.body.appendChild(aviso);
}

// Cuenta atrás del próximo draft en la portada (lógica en static/js/proximo.js). Se recalcula
// cada 30 s y al volver a la pestaña, solo en el navegador: no pide nada al servidor, así que
// no mantiene despierto el plan gratuito de Render.
function initProximoDraft() {
  const tarjeta = document.getElementById('proximo-draft');
  if (!tarjeta || !window.MTGProximo) return;
  const cuando = MTGProximo.leer(tarjeta.dataset.cuando);
  if (!cuando) return;
  const titulo = document.getElementById('proximo-titulo');
  const detalle = document.getElementById('proximo-detalle');
  function pintar() {
    const e = MTGProximo.estado(cuando, new Date());
    tarjeta.hidden = !!e.oculto;
    if (e.oculto) return;
    titulo.textContent = e.titulo;
    detalle.textContent = e.detalle || '';
    detalle.hidden = !e.detalle;
    tarjeta.classList.toggle('hoy', !!e.detalle); // solo el mismo día lleva detalle
  }
  pintar();
  setInterval(pintar, 30000);
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') pintar();
  });
}
