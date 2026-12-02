// moderate_map_test.mjs - quick 261201-mmp (owner 2026-12-01 on the moderator
// screen: "i think we should add like map option on the moderator page. if you
// click the symbol all the flagged reports will be shown there"). It runs the
// real web/static/js/moderate.js against a fake page with a recording
// PinalertModMap, and the real web/static/js/mod-map.js against a fake
// Leaflet, and checks what the Go source tests cannot:
//
//   - the map button shows only on a list part with items, and turns into the
//     list button while the map shows;
//   - the map takes the list's place, the address carries show=map (replaced,
//     not pushed), a reload keeps it and another part drops it;
//   - the pins are the list in its order, with the people's flag count, the
//     comments grouped one pin per report, and no pin for a report with no
//     place; a list with nothing to place shows its line and loads nothing;
//   - a pin opens its item like a card, and Back lands on the map with focus
//     on that pin;
//   - mod-map.js loads nothing until the first show, then Leaflet, MapLibre
//     and the bridge in order with the main page's SRI; draws a pin per report
//     in order, shifts pins at one spot, names each, opens on click and on
//     Enter, fits once with no animation, and turns animation off under
//     reduced motion.
//
// Run it with: node --test web/moderate_map_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const modSource = fs.readFileSync(path.join(here, 'static', 'js', 'moderate.js'), 'utf8');
const mapSource = fs.readFileSync(path.join(here, 'static', 'js', 'mod-map.js'), 'utf8');

const SELECTOR = /^([a-z0-9]*)(?:#([\w-]+))?(?:\.([\w-]+))?(?:\[([\w-]+)(?:="([^"]*)")?\])?(:not\(\[hidden\]\))?$/i;

class FakeEl {
  constructor(doc, tag, id) {
    this.doc = doc;
    this.tagName = tag.toUpperCase();
    this.id = id || '';
    this.children = [];
    this.parentNode = null;
    this.own = '';
    this.attrs = {};
    this.handlers = {};
    this.className = '';
    this.hidden = false;
    this.open = false;
    this.value = '';
    const classes = new Set();
    this.classList = { add: (c) => classes.add(c), remove: (c) => classes.delete(c), contains: (c) => classes.has(c) };
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  get firstChild() { return this.children[0] || null; }
  get nextElementSibling() {
    if (!this.parentNode) { return null; }
    const s = this.parentNode.children;
    return s[s.indexOf(this) + 1] || null;
  }
  get nextSibling() { return this.nextElementSibling; }
  setAttribute(n, v) { this.attrs[n] = String(v); if (n === 'id') { this.id = String(v); } }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    const reg = (el) => { if (el.id && this.doc) { this.doc.byId[el.id] = el; } el.children.forEach(reg); };
    reg(node);
    return node;
  }
  insertBefore(node, ref) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    const at = ref ? this.children.indexOf(ref) : -1;
    if (at < 0) { this.children.push(node); } else { this.children.splice(at, 0, node); }
    node.parentNode = this;
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at >= 0) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  focus() { if (this.doc) { this.doc.activeElement = this; } }
  matches(sel) {
    const m = SELECTOR.exec(sel);
    if (!m) { return false; }
    const [, tag, id, cls, attr, val, notHidden] = m;
    if (tag && this.tagName !== tag.toUpperCase()) { return false; }
    if (id && this.id !== id) { return false; }
    if (cls && !this.className.split(' ').includes(cls)) { return false; }
    if (attr) {
      const have = this.getAttribute(attr);
      if (have === null || (val !== undefined && have !== val)) { return false; }
    }
    if (notHidden && this.hidden) { return false; }
    return true;
  }
  closest(sel) {
    for (let el = this; el; el = el.parentNode) { if (el.matches && el.matches(sel)) { return el; } }
    return null;
  }
  querySelectorAll(sel) {
    const out = [];
    const walk = (el) => { el.children.forEach((c) => { if (c.matches(sel)) { out.push(c); } walk(c); }); };
    walk(this);
    return out;
  }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  fire(type, extra = {}) {
    const evt = { type, target: this, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, ...extra };
    for (let el = this; el; el = el.parentNode) { (el.handlers[type] || []).slice().forEach((fn) => fn(evt)); }
    return evt;
  }
  click(extra) { return this.fire('click', extra); }
  showModal() { this.open = true; }
  close() { this.open = false; }
}

const plain = (x) => JSON.parse(JSON.stringify(x));
// The scripts run in their own realm, so their arrays are compared as plain data.
const deq = (a, b, msg) => assert.deepStrictEqual(plain(a), plain(b), msg);
const ndeq = (a, b, msg) => assert.notDeepStrictEqual(plain(a), plain(b), msg);
const flush = async () => { for (let i = 0; i < 40; i += 1) { await Promise.resolve(); } };

function report(id, over = {}) {
  return {
    id, category: 'flood', severity: 'critical', description: 'Water on the road ' + id,
    created_at: '2026-11-25T10:00:00Z', expires_at: '2026-11-25T18:00:00Z', serious: true,
    moderation: 'clear', view: 'active', visibility_word: 'Showing to everyone',
    flags: { total: 5, reasons: [], notes: [] }, lat: 16.5 + id / 100, lon: 80.6 + id / 100,
    ...over
  };
}

const PARTS = [
  ['people', 'people'], ['check', 'auto'], ['comments', 'comments'], ['asks', 'asks'], ['pending', 'pending'],
  ['removed', 'removed'], ['history', 'history'], ['find', 'find'], ['ratings', 'ratings'],
];
const LIST_PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed'];

const QUEUE = {
  asks: [],
  review: [report(21, { severity: 'medium', flags: { total: 0, reasons: [], notes: [] } })],
  flagged: [report(3, { flags: { total: 7, reasons: [], notes: [] } }), report(4, { moderation: 'review', view: 'none', visibility_word: undefined }),
    report(5, { flags: { total: 1, reasons: [], notes: [] }, approximate: true })],
  pending: [],
  removed: [report(9, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', lat: undefined, lon: undefined })],
  counts: { asks: 0, review: 1, flagged: 3, pending: 0, removed: 1 }
};
const onReport = (id, over = {}) => ({ id, category: 'flood', severity: 'low', description: 'Report ' + id, serious: false, moderation: 'clear', view: 'active', lat: 16.1, lon: 80.1, ...over });
const COMMENTS = [
  { id: 31, report_id: 3, report: onReport(3), category: 'flood', words: 'one', at: '2026-11-25T10:00:00Z', reasons: [], flag_reasons: [], flags: 2, held: false },
  { id: 33, report_id: 8, report: onReport(8, { lat: 17.2, lon: 81.2 }), category: 'flood', words: 'two', at: '2026-11-25T10:00:00Z', reasons: [], flag_reasons: [], flags: 1, held: false },
  { id: 32, report_id: 3, report: onReport(3), category: 'flood', words: 'three', at: '2026-11-25T10:00:00Z', reasons: [], flag_reasons: [], flags: 1, held: false },
  { id: 34, report_id: 6, category: 'flood', words: 'no report read', at: '2026-11-25T10:00:00Z', reasons: [], flag_reasons: [], flags: 1, held: false },
];

// load builds the moderator page with the map parts of the template: a map
// button in the head of each list part, and the map box after the item view.
// modMap stands in for mod-map.js and records every call.
async function load(opts = {}) {
  const doc = {
    activeElement: null,
    byId: {},
    createElement(tag) { return new FakeEl(doc, tag); },
    getElementById(id) { return doc.byId[id] || null; },
    querySelector(sel) { return sel === '.mod-page' ? doc.root : null; },
  };
  const make = (tag, id, parent) => {
    const el = new FakeEl(doc, tag, id);
    if (id) { doc.byId[id] = el; }
    if (parent) { parent.appendChild(el); }
    return el;
  };
  const root = make('main', '', null);
  root.className = 'mod-page';
  doc.root = root;
  make('h1', '', root);
  make('button', 'mod-refresh', root);
  make('p', 'mod-refresh-error', root).hidden = true;
  const menu = make('nav', 'mod-menu', root);
  const rows = {};
  PARTS.forEach(([part]) => {
    const row = make('a', '', menu);
    row.setAttribute('href', '?part=' + part);
    row.setAttribute('data-mod-part', part);
    if (LIST_PARTS.includes(part)) { make('span', 'mod-menu-count-' + part, row).hidden = true; }
    rows[part] = row;
  });
  const views = {};
  const toggles = {};
  PARTS.forEach(([part, slug]) => {
    const view = make('div', '', root);
    view.setAttribute('data-mod-view-part', part);
    view.hidden = true;
    const section = make('section', '', view);
    const head = make('div', '', section);
    make('button', '', head).setAttribute('data-mod-back', '');
    make('h2', 'mod-h-' + slug, head);
    if (LIST_PARTS.includes(part) && !opts.noToggles) {
      const t = make('button', '', head);
      t.className = 'mod-map-toggle';
      t.setAttribute('data-mod-map-toggle', part);
      t.hidden = true;
      make('span', '', t).className = 'auth-icon mod-map-toggle__icon mod-map-toggle__icon--map';
      toggles[part] = t;
    }
    const body = make('div', '', section);
    if (part === 'find') {
      make('form', 'mod-find-form', body);
      make('input', 'mod-find', body);
      make('div', 'mod-find-result', body);
    } else if (part === 'history' || part === 'ratings') {
      // Left out: the map has no business there, and moderate.js wires them
      // only when all their parts are present.
    } else {
      make('span', 'mod-count-' + slug, doc.byId['mod-h-' + slug]);
      make('ol', 'mod-list-' + slug, body);
      make('p', 'mod-empty-' + slug, body).hidden = true;
    }
    views[part] = view;
  });
  const itemView = make('div', 'mod-item-view', root);
  itemView.hidden = true;
  make('button', '', itemView).setAttribute('data-mod-back', '');
  make('div', 'mod-item-name', itemView);
  make('p', 'mod-item-place', itemView);
  make('div', 'mod-item', itemView);
  const holder = make('div', 'mod-map', root);
  holder.hidden = true;
  const canvas = make('div', 'mod-map-canvas', holder);
  make('p', 'mod-map-none', holder).hidden = true;
  make('p', 'mod-map-error', holder).hidden = true;

  const calls = [];
  const modMap = {
    shows: [],
    focused: [],
    hides: 0,
    show(c, pins, key, onOpen, onState) { modMap.shows.push({ c, pins, key, onOpen, onState }); calls.push('show'); onState('ready'); },
    focusPin(id) { modMap.focused.push(id); return true; },
    hide() { modMap.hides += 1; },
  };
  const fetches = [];
  const Pinalert = {
    setText(el, text) { el.own = String(text); },
    requestTimeout() { return { signal: undefined, expired: new Promise(() => {}), clear() {} }; },
    relativeTime() { return '2 hours ago'; },
    writtenLine() { return ''; },
    showToast() {},
    CATEGORY_LABELS: { flood: 'Flood' },
    SEVERITY_WORDS: { low: 'Low', medium: 'Medium', critical: 'Critical' },
    categoryLabel(c) { return c === 'flood' ? 'Flood' : 'Other'; },
    iconClass(c) { return 'icon-glyph icon-glyph--' + c; },
  };
  const sandbox = {
    document: doc, Pinalert, PinalertTrust: { createSeverityLabel() { return new FakeEl(doc, 'span'); }, updateSeverityLabel() {} },
    fetch: (target, init) => new Promise((resolve) => { fetches.push({ url: target, init, resolve }); }),
    JSON, Promise, Array, Object, String, Number, Math, Date, isFinite, encodeURIComponent, URLSearchParams,
  };
  if (!opts.noModule) { sandbox.PinalertModMap = modMap; }
  sandbox.window = sandbox;
  const start = opts.search || '';
  const entries = [{ state: null, search: start }];
  let at = 0;
  const popHandlers = [];
  const location = { pathname: '/moderate', search: start };
  const setUrl = (u) => { const q = String(u).indexOf('?'); location.search = q >= 0 ? String(u).slice(q) : ''; };
  const pop = () => { location.search = entries[at].search; Promise.resolve().then(() => popHandlers.forEach((fn) => fn({}))); };
  const history = {
    scrollRestoration: 'auto',
    get state() { return entries[at].state; },
    pushState(s, _t, u) { entries.splice(at + 1); setUrl(u); entries.push({ state: structuredClone(s), search: location.search }); at += 1; },
    replaceState(s, _t, u) { setUrl(u); entries[at] = { state: structuredClone(s), search: location.search }; },
    back() { if (at > 0) { at -= 1; pop(); } },
    forward() { if (at < entries.length - 1) { at += 1; pop(); } },
  };
  sandbox.location = location;
  sandbox.history = history;
  sandbox.scrollY = 0;
  sandbox.scrollTo = () => {};
  sandbox.addEventListener = (type, fn) => { if (type === 'popstate') { popHandlers.push(fn); } };
  sandbox.matchMedia = () => ({ matches: !!opts.laptop, addEventListener() {} });
  vm.createContext(sandbox);
  vm.runInContext(modSource, sandbox);

  const answer = (i, body) => fetches[i].resolve({ ok: true, status: 200, json: async () => structuredClone(body) });
  answer(fetches.findIndex((f) => f.url === '/api/moderation/queue'), opts.queue || QUEUE);
  await flush();
  answer(fetches.findIndex((f) => f.url === '/api/moderation/comments'), { comments: opts.comments || COMMENTS });
  await flush();
  const env = { doc, root, rows, views, toggles, itemView, holder, canvas, modMap, location, history, entries: () => entries.map((e) => e.search) };
  env.view = () => root.getAttribute('data-mod-view');
  env.list = (slug) => doc.byId['mod-list-' + slug];
  env.none = () => doc.byId['mod-map-none'];
  env.error = () => doc.byId['mod-map-error'];
  env.lastShow = () => modMap.shows[modMap.shows.length - 1];
  return env;
}

test('the map button shows only on a list part with items and names what it shows', async () => {
  const env = await load();
  env.rows.people.click();
  const t = env.toggles.people;
  assert.equal(t.hidden, false);
  assert.equal(t.getAttribute('aria-label'), 'Show on the map');
  assert.equal(t.getAttribute('title'), 'Show on the map');
  assert.match(t.children[0].className, /mod-map-toggle__icon--map/);
  assert.equal(env.toggles.asks.hidden, true, 'an empty list has no map button');
  assert.equal(env.toggles.pending.hidden, true);
  assert.equal(env.toggles.check.hidden, false);
  assert.equal(env.holder.hidden, true, 'the list shows first');
  assert.equal(env.modMap.shows.length, 0, 'nothing is drawn, so nothing is loaded, until the button is pressed');
});

test('pressing it shows the list as pins in its order in place of the list, and the address keeps it', async () => {
  const env = await load();
  env.rows.people.click();
  const before = env.entries().length;
  env.toggles.people.click();
  assert.equal(env.location.search, '?part=people&show=map');
  assert.equal(env.entries().length, before, 'the switch replaces the address, so Back still leaves the part');
  assert.equal(env.list('people').hidden, true, 'the map takes the list place');
  assert.equal(env.holder.hidden, false);
  assert.equal(env.canvas.hidden, false);
  assert.equal(env.none().hidden, true);
  const t = env.toggles.people;
  assert.equal(t.getAttribute('aria-label'), 'Show the list');
  assert.equal(t.getAttribute('title'), 'Show the list');
  assert.match(t.children[0].className, /mod-map-toggle__icon--list/);
  const shown = env.lastShow();
  assert.equal(shown.c, env.canvas);
  deq(shown.pins.map((p) => p.id), [3, 4, 5]);
  deq(shown.pins.map((p) => p.count), [7, 5, 1], 'the people list counts each report flags');
  deq([shown.pins[0].lat, shown.pins[0].lon], [16.53, 80.63]);
  assert.equal(shown.pins[0].label, 'Flood, Critical, 7 flags');
  assert.equal(shown.pins[2].label, 'Flood, Critical, 1 flag, Approximate place');
  deq(shown.pins.map((p) => p.approximate), [false, false, true], 'only a cell centre is approximate');
  assert.equal(shown.pins[0].category, 'flood');
  assert.equal(shown.pins[0].severity, 'critical');
  assert.equal(shown.key, 'people:3,4,5');

  t.click();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.list('people').hidden, false);
  assert.equal(env.holder.hidden, true);
  assert.equal(t.getAttribute('aria-label'), 'Show on the map');
});

test('a list that counts nothing draws no count, and another part drops the map', async () => {
  const env = await load();
  env.rows.check.click();
  env.toggles.check.click();
  const shown = env.lastShow();
  deq(shown.pins.map((p) => [p.id, p.count, p.label]), [[21, 0, 'Flood, Medium']]);
  env.rows.people.click();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.holder.hidden, true);
  assert.equal(env.list('people').hidden, false);
  assert.equal(env.list('auto').hidden, false, 'the list the map hid is back for next time');
});

test('a pin opens its item like a card, and Back lands on the map with focus on that pin', async () => {
  const env = await load();
  env.rows.people.click();
  env.toggles.people.click();
  env.lastShow().onOpen(4);
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=people&show=map&item=4');
  assert.equal(env.holder.hidden, true, 'the item takes the screen');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '2 of 3');
  assert.ok(env.doc.byId['mod-item'].querySelector('button[data-mod-action="keep"]'), 'the item has Keep');
  assert.ok(env.doc.byId['mod-item'].querySelector('button[data-mod-action="remove"]'), 'and Remove');
  env.lastShow().onOpen(5);
  assert.equal(env.location.search, '?part=people&show=map&item=4', 'a pin of a map no longer shown opens nothing');

  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.location.search, '?part=people&show=map');
  assert.equal(env.view(), 'part');
  assert.equal(env.holder.hidden, false);
  assert.equal(env.list('people').hidden, true);
  deq(env.modMap.focused, [4], 'focus goes back to the pin');
});

test('a reload keeps the map, and a bad show word or show on History is dropped', async () => {
  let env = await load({ search: '?part=people&show=map' });
  assert.equal(env.holder.hidden, false);
  deq(env.lastShow().pins.map((p) => p.id), [3, 4, 5]);
  env = await load({ search: '?part=people&show=map&item=5' });
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=people&show=map&item=5');
  env = await load({ search: '?part=people&show=globe' });
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.holder.hidden, true);
  env = await load({ search: '?part=find&show=map' });
  assert.equal(env.location.search, '?part=find');
});

test('Flagged comments has one pin per report, counting its comments, opening the first', async () => {
  const env = await load();
  env.rows.comments.click();
  env.toggles.comments.click();
  const pins = env.lastShow().pins;
  deq(pins.map((p) => [p.id, p.count, p.label]),
    [[31, 2, 'Flood, Low, 2 flagged comments'], [33, 1, 'Flood, Low, 1 flagged comment']],
    'one pin for report 3 (comments 31 and 32), one for report 8; a comment with no report has none');
  deq([pins[1].lat, pins[1].lon], [17.2, 81.2]);
  assert.equal(env.canvas.hidden, false, 'the map shows the reports it can place');
  assert.equal(env.none().hidden, false);
  assert.equal(env.none().textContent, '1 report has no place.', 'report 6 has no place, so the line says so');
  env.lastShow().onOpen(31);
  assert.equal(env.location.search, '?part=comments&show=map&item=31');
  assert.ok(env.doc.byId['mod-item'].querySelector('button[data-mod-comment-action]'), 'the comment item with its actions');
});

test('a list with nothing to place says so and loads no map', async () => {
  const env = await load();
  env.rows.removed.click();
  assert.equal(env.toggles.removed.hidden, false, 'the list has an item');
  env.toggles.removed.click();
  assert.equal(env.holder.hidden, false);
  assert.equal(env.none().hidden, false, 'the one line shows');
  assert.equal(env.none().textContent, 'No places to show.');
  assert.equal(env.canvas.hidden, true, 'never an empty map');
  assert.equal(env.modMap.shows.length, 0, 'the map is not loaded for it');
});

test('a map that did not load hides its empty box under the error line, and the next show brings it back', async () => {
  const env = await load();
  env.rows.people.click();
  env.toggles.people.click();
  env.lastShow().onState('failed');
  assert.equal(env.error().hidden, false);
  assert.equal(env.canvas.hidden, true, 'no empty grey box');
  env.toggles.people.click();
  env.toggles.people.click();
  assert.equal(env.canvas.hidden, false);
  assert.equal(env.error().hidden, true);
});

test('without mod-map.js the map box shows its error line, and without the box nothing changes', async () => {
  let env = await load({ noModule: true });
  env.rows.people.click();
  env.toggles.people.click();
  assert.equal(env.error().hidden, false);
  assert.equal(env.canvas.hidden, true);
  env = await load({ noToggles: true });
  env.rows.people.click();
  assert.equal(env.holder.hidden, true);
  assert.equal(env.list('people').hidden, false);
});

// ---- mod-map.js against a fake Leaflet --------------------------------------

function mapEnv(opts = {}) {
  const log = { appended: [], markers: [], fits: [], invalidated: [], removed: [], states: [], opened: [] };
  const doc = {
    activeElement: null,
    byId: {},
    head: { appendChild(el) { log.appended.push(el); } },
    createElement(tag) {
      const el = new FakeEl(doc, tag);
      if (tag === 'canvas') { el.getContext = () => (opts.webgl2 ? {} : null); }
      return el;
    },
  };
  // Like the real Leaflet, a map made with no view is not loaded: a marker
  // added to it waits, has no element and fires no add, until a view is set
  // (fitBounds here). Then the waiting markers are added in order.
  const L = {
    map(el, o) {
      log.mapEl = el;
      log.mapOpts = o;
      const waiting = [];
      log.map = {
        loaded: false,
        whenReady(fn) { if (log.map.loaded) { fn(); } else { waiting.push(fn); } },
        removeLayer(m) { log.removed.push(m); },
        invalidateSize(x) { log.invalidated.push(x); },
        fitBounds(b, x) { log.fits.push({ b, x }); log.map.loaded = true; waiting.splice(0).forEach((fn) => fn()); },
        setMaxZoom(z) { log.maxZoom = z; },
      };
      return log.map;
    },
    tileLayer(u, o) { return { options: o, addTo() { log.tiles = u; return this; } }; },
    maplibreGL(o) { return { addTo() { log.vector = o; } }; },
    divIcon(o) { return { options: o }; },
    latLngBounds(points) { return { points }; },
    marker(ll, o) {
      const el = new FakeEl(doc, 'div');
      el.className = o.icon.options.className;
      el.appendChild(o.icon.options.html);
      const mk = {
        ll, o, el, on: {}, tipOpen: false, added: false,
        addTo(m) {
          log.markers.push(mk);
          m.whenReady(() => { mk.added = true; if (mk.onadd) { mk.onadd({ target: mk }); } });
          return mk;
        },
        bindTooltip(c, t) { mk.tip = c; mk.tipOpts = t; return mk; },
        getElement() { return mk.added ? el : undefined; },
        openTooltip() { mk.tipOpen = true; },
        closeTooltip() { mk.tipOpen = false; },
      };
      mk.on = function (type, fn) { mk['on' + type] = fn; return mk; };
      return mk;
    },
  };
  const sandbox = {
    document: doc,
    Pinalert: {
      setText(el, t) { el.own = String(t); },
      severityClass(r) { return 'sev-' + r.severity; },
      iconClass(c) { return 'icon-glyph icon-glyph--' + c; },
    },
    Math, String, Number, Array, Object,
    matchMedia: (q) => ({ matches: !!opts.reduced && q === '(prefers-reduced-motion: reduce)' }),
  };
  if (!opts.lazy) { sandbox.L = L; sandbox.maplibregl = {}; }
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(mapSource, sandbox);
  const api = sandbox.PinalertModMap;
  const canvas = new FakeEl(doc, 'div');
  const show = (pins, key = 'k') => api.show(canvas, pins, key, (id) => log.opened.push(id), (s) => log.states.push(s));
  return { log, api, show, canvas, sandbox, L, doc };
}

const pin = (id, over = {}) => ({ id, lat: 16.5, lon: 80.6, category: 'flood', severity: 'critical', count: 0, label: 'Flood, Critical', ...over });

test('mod-map.js draws one pin per report in list order, named, with its count', () => {
  const m = mapEnv();
  m.show([pin(3, { count: 7, label: 'Flood, Critical, 7 flags' }), pin(4, { lat: 17, lon: 81, category: 'fire', severity: 'low' })]);
  deq(m.log.states, ['loading', 'ready'], 'Leaflet is on the page already, so it is ready at once');
  assert.equal(m.log.mapEl, m.canvas);
  assert.equal(m.log.tiles, 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', 'no WebGL2, so the raster fallback, as the main page');
  assert.equal(m.log.mapOpts.maxZoom, 19);
  assert.equal(m.log.mapOpts.minZoom, 1);
  assert.equal(m.log.markers.length, 2);
  const [a, b] = m.log.markers;
  deq(a.ll, [16.5, 80.6]);
  assert.equal(a.o.keyboard, true);
  assert.equal(a.el.className, 'mod-map__pin');
  assert.equal(a.el.getAttribute('aria-label'), 'Flood, Critical, 7 flags');
  assert.equal(a.tip.textContent, 'Flood, Critical, 7 flags', 'the label is text, never markup');
  const badge = a.el.children[0];
  assert.equal(badge.className, 'icon-badge icon-badge--pin sev-critical age-fresh mod-map__badge');
  assert.equal(badge.children[0].className, 'icon-glyph icon-glyph--flood');
  assert.equal(badge.children[1].className, 'mod-map__count');
  assert.equal(badge.children[1].textContent, '7');
  assert.equal(b.el.children[0].children.length, 1, 'no count badge without a count');
  assert.equal(b.el.children[0].className.includes('mod-map__badge--approximate'), false);
  assert.equal(b.el.children[0].className.includes('sev-low'), true);
  assert.equal(m.log.fits.length, 1);
  deq(m.log.fits[0].b.points, [[16.5, 80.6], [17, 81]]);
  assert.equal(m.log.fits[0].x.animate, false, 'no fly animation');
  assert.equal(m.log.fits[0].x.maxZoom, 16);
});

test('mod-map.js draws an approximate place with its own dashed edge class', () => {
  const m = mapEnv();
  m.show([pin(3, { approximate: true, label: 'Flood, Critical, Approximate place' }), pin(4, { lat: 17 })]);
  const [a, b] = m.log.markers;
  assert.equal(a.el.children[0].className, 'icon-badge icon-badge--pin sev-critical age-fresh mod-map__badge mod-map__badge--approximate');
  assert.equal(a.el.getAttribute('aria-label'), 'Flood, Critical, Approximate place');
  assert.equal(b.el.children[0].className, 'icon-badge icon-badge--pin sev-critical age-fresh mod-map__badge');
});

test('mod-map.js opens a pin on click, Enter and Space, and shows its label on focus', () => {
  const m = mapEnv();
  m.show([pin(3), pin(4, { lat: 17 })]);
  const [a, b] = m.log.markers;
  a.onclick();
  const enter = b.el.fire('keydown', { key: 'Enter' });
  assert.equal(enter.defaultPrevented, true);
  b.el.fire('keydown', { key: ' ' });
  b.el.fire('keydown', { key: 'Tab' });
  deq(m.log.opened, [3, 4, 4]);
  b.el.fire('focus');
  assert.equal(b.tipOpen, true);
  b.el.fire('blur');
  assert.equal(b.tipOpen, false);
  assert.equal(m.api.focusPin(4), true);
  assert.equal(m.doc.activeElement, b.el);
  assert.equal(m.api.focusPin(99), false);
});

// Quick 261201-mmp review: Leaflet adds no marker to a map with no view, so
// the first draw after a page load (the first press, or a reload with
// show=map) gave pins with no name and no keys.
test('mod-map.js names the pins and opens them on Enter and Space on the first draw after a load', () => {
  for (const lazy of [false, true]) {
    const m = mapEnv({ lazy });
    m.show([pin(3, { label: 'Flood, Critical, 3 flags' }), pin(4, { lat: 17, label: 'Fire, Low' })]);
    if (lazy) {
      m.sandbox.L = m.L;
      m.sandbox.maplibregl = {};
      m.log.appended[2].onload();
    }
    assert.equal(m.log.markers.length, 2, 'lazy ' + lazy);
    const [a, b] = m.log.markers;
    assert.equal(a.getElement(), a.el, 'the pin is on the map once drawn, lazy ' + lazy);
    assert.equal(a.el.getAttribute('aria-label'), 'Flood, Critical, 3 flags', 'lazy ' + lazy);
    assert.equal(a.el.getAttribute('data-mod-map-pin'), '3', 'lazy ' + lazy);
    assert.equal(b.el.getAttribute('aria-label'), 'Fire, Low', 'lazy ' + lazy);
    a.el.fire('keydown', { key: 'Enter' });
    b.el.fire('keydown', { key: ' ' });
    deq(m.log.opened, [3, 4], 'lazy ' + lazy);
    assert.equal(m.api.focusPin(4), true, 'lazy ' + lazy);
    assert.equal(m.doc.activeElement, b.el, 'lazy ' + lazy);
  }
});

test('mod-map.js draws the first pin of the list on top, and a hovered pin over all', () => {
  const m = mapEnv();
  m.show([pin(1), pin(2, { lat: 16.501 }), pin(3, { lat: 16.502 })]);
  const z = m.log.markers.map((mk) => mk.o.zIndexOffset);
  assert.ok(z[0] > z[1] && z[1] > z[2], 'list order, first on top: ' + z);
  assert.ok(z[2] > 0);
  m.log.markers.forEach((mk) => {
    assert.equal(mk.o.riseOnHover, true);
    assert.ok(mk.o.riseOffset > z[0], 'a hovered pin rises over the first');
  });
});

test('mod-map.js moves pins at one spot apart on the screen, never on the map', () => {
  const m = mapEnv();
  m.show([pin(1), pin(2), pin(3), pin(4, { lat: 18 })]);
  const anchors = m.log.markers.map((mk) => mk.o.icon.options.iconAnchor);
  deq(anchors[0], [22, 22]);
  deq(anchors[3], [22, 22]);
  ndeq(anchors[1], [22, 22]);
  ndeq(anchors[2], anchors[1]);
  m.log.markers.slice(0, 3).forEach((mk) => deq(mk.ll, [16.5, 80.6]));
  m.log.markers.forEach((mk) => deq(mk.o.icon.options.iconSize, [44, 44]));
});

test('mod-map.js keeps the view for the same pins and fits again for new ones', () => {
  const m = mapEnv();
  m.show([pin(1)], 'people:1');
  m.show([pin(1)], 'people:1');
  assert.equal(m.log.fits.length, 1);
  assert.equal(m.log.removed.length, 1, 'the old pins are taken off before the new are drawn');
  deq(m.log.invalidated, [{ animate: false, pan: false }]);
  m.show([pin(2)], 'people:2');
  assert.equal(m.log.fits.length, 2);
});

test('mod-map.js turns every animation off under reduced motion, and draws the vector basemap with WebGL2', () => {
  let m = mapEnv({ reduced: true });
  m.show([pin(1)]);
  assert.equal(m.log.mapOpts.zoomAnimation, false);
  assert.equal(m.log.mapOpts.fadeAnimation, false);
  assert.equal(m.log.mapOpts.markerZoomAnimation, false);
  assert.equal(m.log.markers[0].o.autoPanOnFocus, false);
  m = mapEnv({ webgl2: true });
  m.show([pin(1)]);
  assert.equal(m.log.mapOpts.zoomAnimation, true);
  assert.equal(m.log.vector.style, 'https://tiles.openfreemap.org/styles/liberty');
  assert.equal(m.log.tiles, undefined);
});

test('mod-map.js loads nothing before the first show, then the main page stack in order', () => {
  const m = mapEnv({ lazy: true });
  assert.equal(m.log.appended.length, 0, 'nothing is fetched on page load');
  m.show([pin(1)]);
  deq(m.log.states, ['loading']);
  const srcs = () => m.log.appended.map((el) => el.href || el.src);
  deq(srcs(), [
    'https://unpkg.com/leaflet@1.9.4/dist/leaflet.css',
    'https://unpkg.com/maplibre-gl@5.24.0/dist/maplibre-gl.css',
    'https://unpkg.com/leaflet@1.9.4/dist/leaflet.js',
  ]);
  m.log.appended.forEach((el) => {
    assert.match(el.integrity, /^sha256-/);
    assert.equal(el.crossOrigin, 'anonymous');
  });
  m.show([pin(2)], 'second');
  assert.equal(m.log.appended.length, 3, 'a second show while loading fetches nothing more');
  // Leaflet arrives without the bridge, which comes last.
  const bare = { ...m.L };
  delete bare.maplibreGL;
  m.sandbox.L = bare;
  m.log.appended[2].onload();
  assert.equal(srcs()[3], 'https://unpkg.com/maplibre-gl@5.24.0/dist/maplibre-gl.js');
  m.sandbox.maplibregl = {};
  m.log.appended[3].onload();
  assert.equal(srcs()[4], 'https://unpkg.com/@maplibre/maplibre-gl-leaflet@0.1.4/leaflet-maplibre-gl.js');
  bare.maplibreGL = m.L.maplibreGL;
  m.log.appended[4].onload();
  deq(m.log.states, ['loading', 'ready']);
  deq(m.log.markers.map((mk) => mk.ll), [[16.5, 80.6]], 'only the newest show draws');
});

test('mod-map.js says failed when Leaflet does not load, and tries again on the next show', () => {
  const m = mapEnv({ lazy: true });
  m.show([pin(1)]);
  m.log.appended[2].onerror();
  deq(m.log.states, ['loading', 'failed']);
  m.show([pin(1)]);
  assert.equal(m.log.appended.length, 6, 'the second try fetches again');
});

test('mod-map.js draws nothing after hide drops a show that was waiting', () => {
  const m = mapEnv({ lazy: true });
  m.show([pin(1)]);
  m.api.hide();
  m.sandbox.L = m.L;
  m.sandbox.maplibregl = {};
  m.log.appended[2].onload();
  assert.equal(m.log.markers.length, 0);
});
