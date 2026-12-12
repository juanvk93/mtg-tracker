// Service worker: se sirve en /sw.js (no en /static/) para que su ámbito sea toda la web.
// Estrategia network-first: online siempre datos frescos; sin conexión (o si la red no
// responde en unos segundos) se usa la copia guardada. Solo se guardan los estáticos y
// las páginas que funcionan sin servidor (/vidas, /commander, /dado, /reglamento); nunca el admin.
// main.css y main.js se piden con ?v=<versión>: al guardar la copia de una versión se
// borran las de versiones anteriores, y sin conexión vale la de cualquier versión.
const CACHE = 'mtg-tracker-v8';
const PAGINAS = ['/vidas', '/commander', '/dado', '/reglamento']; // páginas que funcionan sin servidor
const PRECACHE = [...PAGINAS, '/static/css/main.css', '/static/js/main.js', '/static/js/commander.js', '/static/js/cartas.js', '/static/js/test-reglas.js', '/static/icon.svg'];
const ESPERA_RED_MS = 4000;

function cacheable(ruta) {
  return ruta.startsWith('/static/') || PAGINAS.includes(ruta);
}

self.addEventListener('install', (e) => {
  // Cada recurso por separado: si uno falla, los demás se guardan igual
  e.waitUntil(caches.open(CACHE).then((c) => Promise.allSettled(PRECACHE.map((u) => c.add(u)))));
  self.skipWaiting();
});

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
  );
  self.clients.claim();
});

self.addEventListener('fetch', (e) => {
  const req = e.request;
  if (req.method !== 'GET') return;
  const url = new URL(req.url);
  // Otros orígenes (CDN de fuentes) y admin: los gestiona el navegador sin el SW
  if (url.origin !== self.location.origin || url.pathname.startsWith('/admin')) return;

  e.respondWith((async () => {
    const red = fetch(req).then((resp) => {
      if (resp.ok && cacheable(url.pathname)) {
        const copia = resp.clone();
        caches.open(CACHE).then(async (c) => {
          await c.put(req, copia);
          // Quitar las copias del mismo fichero de otras versiones (?v=…)
          for (const k of await c.keys()) {
            const ku = new URL(k.url);
            if (ku.pathname === url.pathname && ku.search !== url.search) await c.delete(k);
          }
        }).catch(() => {});
      }
      return resp;
    });
    // Sin la copia exacta vale la de otra versión (?v=) o, en /reglamento?q=…, la de la página
    // sin parámetros: el HTML es el mismo y la búsqueda la lee el navegador de la URL
    const guardada = (await caches.match(req))
      || (cacheable(url.pathname) ? await caches.match(req, { ignoreSearch: true }) : undefined);
    if (!guardada) return red; // sin copia: hay que esperar a la red
    const espera = new Promise((resolve) => setTimeout(() => resolve(guardada), ESPERA_RED_MS));
    return Promise.race([red, espera]).catch(() => guardada);
  })());
});
