// comments_resize_test.mjs - checks the comments beside the report across the
// laptop panel's enter, switch and exit and a resize across 900px (quick
// 261128-0cw, owner 2026-11-28: "i wish the comments open on the side").
//
// It cuts the comments section, the laptop panel section, applyPopupPlacement,
// arrangeCard and onMapResize out of the real map.js text and runs them with
// the real report-page.js, a fake comments module, fake markers and popups and
// a fake clock. Opening and closing a popup are simulated the way Leaflet
// drives map.js: a close of the open report, then the open of the next one, in
// the same turn. A rename in map.js fails here loudly instead of passing on
// stale code.
//
//   - the full report opens in the panel with the comments column open, the
//     root marked data-comments-open="column", and the map recentred once on
//     the pin, one turn later;
//   - a switch to another pin keeps the column open and recentres once, on the
//     new pin; Back closes both and moves the map no more;
//   - a resize across 900px with the column or the sheet open closes it, and
//     leaves one host and one comments section, whatever the number of
//     placements; reopening gives the sheet (closed) on a phone and the column
//     (open) in the panel again.
//
// Added 2026-11-30 (quick 261130-nrw): the window width. From 1320px the
// column sits beside the panel and the map narrows; below that it lies over
// the map's left part (the root carries data-comments-over) and the pin is
// recentred in the part of the map still visible; below 1120px it starts
// closed when a report opens. A small model of the CSS gives the host and the
// map their boxes.
//
//
// Added 2026-12-07 (quick 261207-ne9): the ne9 tests, the Comments symbol of the
// laptop bubble opens the full report at its comments at 1000, 1200 and 1440.
//
// Run it with: node --test web/comments_resize_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const read = (name) => fs.readFileSync(path.join(here, 'static', 'js', name), 'utf8');
const pageSource = read('report-page.js');
const mapSource = read('map.js');

function between(source, from, to) {
  const start = source.indexOf(from);
  const end = source.indexOf(to, start);
  assert.ok(start >= 0 && end > start, 'the source no longer has the text between "' + from + '" and "' + to + '"');
  return source.slice(start, end);
}

function fn(name) {
  return between(mapSource, '  function ' + name + ' {', '\n  }\n') + '\n  }\n';
}

const mapParts = [
  between(mapSource, '  // ---- The comments beside the report (quick 261128-0cw)', '  // ---- End of the comments beside the report'),
  between(mapSource, '  // ---- The laptop report panel (Phase 8 plan 07)', '  // ---- End of the laptop report panel (Phase 8 plan 07)'),
  fn('applyPopupPlacement(popup, card)'),
  fn('arrangeCard(card, phone)'),
  fn('onMapResize()')
].join('\n');
// Added 2026-11-28 (quick 261128-0cw, task 2): the report view section, for
// the phone sheet's history entry across a resize.
const viewPart = between(mapSource, '  // ---- The report view and its address (plan 39)', '  // ---- End of the report view (plan 39)');

class FakeEl {
  constructor(doc, tag) {
    this.doc = doc;
    this.nodeType = 1;
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.parentNode = null;
    this.own = '';
    this.attrs = {};
    this.handlers = {};
    this.className = '';
    this.hidden = false;
    this.id = '';
    this.style = {};
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) { this.children.forEach((c) => { c.parentNode = null; }); this.children = []; this.own = String(v); }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  // Added 2026-11-28 (quick 261128-0cw): arrangeCard moves a node only when it
  // is not in place already.
  get nextSibling() { if (!this.parentNode) { return null; } const sib = this.parentNode.children; return sib[sib.indexOf(this) + 1] || null; }
  get firstChild() { return this.children[0] || null; }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  detach(node) {
    if (node.parentNode) {
      const sib = node.parentNode.children;
      sib.splice(sib.indexOf(node), 1);
      node.parentNode = null;
    }
  }
  appendChild(node) { this.detach(node); this.children.push(node); node.parentNode = this; return node; }
  insertBefore(node, ref) {
    this.detach(node);
    const at = ref ? this.children.indexOf(ref) : -1;
    if (at < 0) { this.children.push(node); } else { this.children.splice(at, 0, node); }
    node.parentNode = this;
    return node;
  }
  removeChild(node) { this.detach(node); return node; }
  contains(node) { for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } } return false; }
  addEventListener(type, f) { (this.handlers[type] = this.handlers[type] || []).push(f); }
  removeEventListener(type, f) { this.handlers[type] = (this.handlers[type] || []).filter((x) => x !== f); }
  fire(type, evt = {}) {
    const event = { type, target: this, preventDefault() {}, stopPropagation() {}, ...evt };
    (this.handlers[type] || []).slice().forEach((f) => f(event));
    return event;
  }
  // Amended 2026-12-01 (quick 261201-0nu): the options of the last focus.
  focus(opts) { this.doc.activeElement = this; this.doc.lastFocusOptions = opts; }
  hasClass(c) { return this.className.split(' ').includes(c); }
  // Added 2026-11-30 (quick 261130-nrw): boxes from the document's model of
  // the CSS (load's rectOf), all zeros where it has none.
  getBoundingClientRect() {
    const r = this.doc.rectOf ? this.doc.rectOf(this) : null;
    return r || { left: 0, right: 0, top: 0, bottom: 0, width: 0, height: 0 };
  }
}

// point is a Leaflet point with the one method the recentre uses.
function point(x, y) {
  return { x, y, subtract(d) { return point(x - d[0], y - d[1]); } };
}

function walk(el, out = []) { out.push(el); el.children.forEach((c) => walk(c, out)); return out; }
function count(el, cls) { return walk(el).filter((n) => n.hasClass && n.hasClass(cls)).length; }

const PINS = { 7: { lat: 16.5, lng: 80.6 }, 8: { lat: 16.6, lng: 80.7 } };

// load builds the sandbox. ids are the reports with a pin; wide is a laptop.
function load({ ids = ['7', '8'], wide = true, withView = false, width } = {}) {
  const log = [];
  const timers = [];
  const doc = {
    activeElement: null,
    createElement(tag) { return new FakeEl(doc, tag); },
    createTextNode(v) { const t = new FakeEl(doc, '#text'); t.nodeType = 3; t.own = String(v); return t; },
    getElementById() { return null; },
    querySelector(sel) { return sel === '.report-view-host' ? detailHost : null; },
    addEventListener() {},
    removeEventListener() {}
  };
  doc.documentElement = new FakeEl(doc, 'html');
  doc.body = new FakeEl(doc, 'body');
  doc.documentElement.appendChild(doc.body);
  const detailHost = new FakeEl(doc, 'div');
  detailHost.className = 'leaflet-container report-view-host';
  doc.body.appendChild(detailHost);
  // Added 2026-11-30 (quick 261130-nrw): the window width, 1440 when wide and
  // 390 when narrow unless a test gives one.
  const state = { wide, width: width === undefined ? (wide ? 1440 : 390) : width };
  if (width !== undefined) { state.wide = width >= 900; }
  // The map's own element, and the model of report-panel.css: the host is the
  // column right of the 520px panel while it shows; the map starts right of
  // the column while it is open beside the panel (no over mark), else right
  // of the panel; it ends at the window's right edge.
  const mapEl = new FakeEl(doc, 'div');
  mapEl.id = 'map';
  doc.rectOf = (el) => {
    const root = doc.documentElement;
    // Added 2026-11-30 (quick 261130-nrw review fix): a test pin's own box.
    if (el.box) {
      return el.box;
    }
    if (el === mapEl) {
      const beside = root.getAttribute('data-comments-open') === 'column' && !root.hasAttribute('data-comments-over');
      const left = beside ? 880 : 520;
      return { left, right: state.width, top: 0, bottom: 800, width: state.width - left, height: 800 };
    }
    // Amended 2026-12-01 (quick 261201-0nu): over the panel (the mark
    // 'panel') the host covers the panel, 0 to 520, and the map keeps 520 on.
    if (el.hasClass && el.hasClass('report-comments')) {
      if (el.hidden) {
        return null;
      }
      return root.getAttribute('data-comments-over') === 'panel'
        ? { left: 0, right: 520, top: 0, bottom: 800, width: 520, height: 800 }
        : { left: 520, right: 880, top: 0, bottom: 800, width: 360, height: 800 };
    }
    return null;
  };
  const sandbox = {
    document: doc,
    navigator: { onLine: true },
    AbortController: class { constructor() { this.signal = { aborted: false, addEventListener() {} }; } abort() { this.signal.aborted = true; } },
    fetch() { return new Promise(() => {}); },
    console,
    isFinite,
    Pinalert: { setText(el, v) { el.textContent = v === null || v === undefined ? '' : String(v); } },
    PinalertComments: {
      create(rep, mount, opts) {
        const root = new FakeEl(doc, 'section');
        root.className = 'comments';
        const heading = new FakeEl(doc, 'h2');
        heading.className = 'comments__heading';
        heading.setAttribute('tabindex', '-1');
        root.appendChild(heading);
        const x = new FakeEl(doc, 'button');
        x.className = 'comments__close-button';
        x.addEventListener('click', () => opts.onClose());
        root.appendChild(x);
        // Added 2026-12-01 (quick 261201-0nu): the comment box, for its words
        // across a resize.
        const field = new FakeEl(doc, 'textarea');
        field.className = 'composer__input';
        field.value = '';
        root.appendChild(field);
        mount.appendChild(root);
        return { el: root, heading, closeButton: x, field, update() {}, open() {}, close() {}, refresh() {} };
      }
    }
  };
  sandbox.window = sandbox;
  // A fake history for the report view section (withView): a list of
  // entries; back and go move at once and the test delivers the popstate.
  const entries = [{ state: null, url: '/' }];
  let at = 0;
  let pendingPop = false;
  const histCalls = [];
  sandbox.URLSearchParams = URLSearchParams;
  Object.defineProperty(sandbox, 'location', { get() { const u = new URL(entries[at].url, 'http://x'); return { pathname: u.pathname, search: u.search, hash: u.hash }; } });
  sandbox.history = {
    get state() { return entries[at].state; },
    pushState(st, t, a) { histCalls.push('push ' + a); entries.splice(at + 1); entries.push({ state: st, url: a }); at += 1; },
    replaceState(st, t, a) { histCalls.push('replace ' + a); entries[at] = { state: st, url: a }; },
    back() { histCalls.push('back'); if (at > 0) { at -= 1; pendingPop = true; } },
    go(n) { histCalls.push('go ' + n); const to = Math.max(0, Math.min(entries.length - 1, at + n)); if (to !== at) { at = to; pendingPop = true; } }
  };
  sandbox.Pinalert.openReport = (id) => { log.push('openReport ' + id); };
  sandbox.Pinalert.select = () => {};
  sandbox.setTimeout = (f) => { timers.push(f); return timers.length; };
  sandbox.clearTimeout = (n) => { if (n > 0) { timers[n - 1] = null; } };
  sandbox.setInterval = () => 0;
  sandbox.clearInterval = () => {};
  sandbox.env = {
    log,
    narrow: () => !state.wide,
    width: () => state.width,
    map: {
      closePopup() { if (sandbox.activePopup) { closeIt(sandbox.activePopup.id); } },
      invalidateSize(o) { log.push('invalidateSize ' + JSON.stringify(o)); },
      getZoom() { return 15; },
      containerPointToLatLng() { return { lat: 16, lng: 80 }; },
      // Amended 2026-11-30 (quick 261130-nrw): a fixed 1000 pixels per
      // degree, so a shift in pixels reads back as a shift in degrees; the
      // map's container is its own element with a box.
      project(at) {
        const lat = Array.isArray(at) ? at[0] : at.lat;
        const lng = Array.isArray(at) ? at[1] : at.lng;
        return point(lng * 1000, lat * 1000);
      },
      unproject(p) { return { lat: p.y / 1000, lng: p.x / 1000 }; },
      getSize() { return { x: 390, y: 160 }; },
      setView() {},
      // Added 2026-11-30 (quick 261130-nrw review fix): the focused pin's move.
      panBy(o, opts) { log.push('panBy ' + JSON.stringify(o) + ' ' + JSON.stringify(opts)); },
      getContainer() { return mapEl; }
    },
    markers: {},
    cards: {}
  };
  vm.createContext(sandbox);
  vm.runInContext(pageSource, sandbox, { filename: 'report-page.js' });
  const preamble =
    'var map = env.map; var markers = env.markers; var cards = env.cards; var activePopup = null;\n' +
    'var reducedMotion = false; var lastNarrow = env.narrow(); var resizeClosing = false; var openedWhileHidden = false;\n' +
    'var popupOpener = null;\n' +
    'function phoneDetail() { return env.narrow(); }\n' +
    // Added 2026-11-30 (quick 261130-nrw): a min-width query against the
    // window width.
    'function mediaMatches(q) { var m = /min-width:\\s*(\\d+)px/.exec(q); return m ? env.width() >= Number(m[1]) : false; }\n' +
    'function refreshPanPadding() {} function applyPanPadding() {} function popupCardOf() { return null; }\n' +
    // Added 2026-11-30 (quick 261130-nrw review fix): --space-md.
    'function readSpaceToken() { return 16; } function toolsReserve() { return env.reserve || 0; }\n' +
    'function reportIdForPopup(p) { return p ? p.id : null; }\n' +
    'function moveTo(lat, lon, zoom) { env.log.push("moveTo " + lat + "," + lon + " z" + zoom); }\n' +
    'function returnFocusToOpener(o) { env.log.push("focus " + o.id); }\n' +
    'function isOfficialPopup() { return false; }\n';
  vm.runInContext(preamble + mapParts + (withView ? '\n' + viewPart : ''), sandbox, { filename: 'map.js parts' });

  const popups = {};
  ids.forEach((id) => {
    const container = new FakeEl(doc, 'div');
    container.className = 'leaflet-popup';
    const wrapper = new FakeEl(doc, 'div');
    wrapper.className = 'leaflet-popup-content-wrapper';
    container.appendChild(wrapper);
    const popup = { id, options: {}, container, getElement() { return container; }, isOpen() { return sandbox.activePopup === popup; }, update() {} };
    popups[id] = popup;
    const page = sandbox.PinalertReportPage.create({ id, category: 'flood', created_at: '2026-10-29T08:00:00Z', comment_count: 2 }, {
      onCommentsChange(open, mode, reason) { sandbox.onCommentsChange(id, open, mode, reason); },
      // Added 2026-11-30 (quick 261130-nrw): the real map.js rule, through
      // the preamble's window width.
      columnStartsOpen() { return sandbox.columnStartsOpen(); }
    });
    wrapper.appendChild(page.tools);
    wrapper.appendChild(page.el);
    sandbox.env.cards[id] = { page, openRow: null };
    sandbox.env.markers[id] = {
      getPopup() { return popup; },
      getLatLng() { return PINS[id]; },
      openPopup() { openIt(id); },
      closePopup() { if (sandbox.activePopup === popup) { closeIt(id); } }
    };
  });
  // The first placement, as map.js binds each popup.
  sandbox.replaceAllPlacements();

  // openIt and closeIt stand for onPopupOpen and onPopupClose: the parts this
  // feature touches (the host as the container's last child, the page's open
  // and close, the panel's switch and exit notes).
  function openIt(id) {
    if (sandbox.activePopup && sandbox.activePopup.id !== id) {
      closeIt(sandbox.activePopup.id);
    }
    const popup = popups[id];
    const pane = popup.options.pane === 'detailPane' ? detailHost : doc.body;
    pane.appendChild(popup.container);
    sandbox.activePopup = popup;
    sandbox.popupOpener = { id, kind: 'marker' };
    sandbox.panelNoteOpen(popup.container);
    const host = sandbox.env.cards[id].page.commentsHost;
    if (host && popup.container.lastChild !== host) {
      popup.container.appendChild(host);
    }
    sandbox.env.cards[id].page.open();
    if (withView) { sandbox.noteReportOpened(id); }
  }
  function closeIt(id) {
    const popup = popups[id];
    sandbox.env.cards[id].page.close();
    sandbox.activePopup = null;
    sandbox.panelNoteClose({ id, kind: 'marker' }, popup.container);
    popup.container.parentNode && popup.container.parentNode.removeChild(popup.container);
    if (withView) { sandbox.noteReportClosed(); }
  }

  return {
    sandbox, doc, log, popups,
    page: (id) => sandbox.env.cards[id].page,
    open: openIt,
    close: closeIt,
    flush() {
      while (timers.some((t) => t)) {
        const i = timers.findIndex((t) => t);
        const f = timers[i];
        timers[i] = null;
        f();
      }
    },
    resize(toWide) { state.wide = toWide; state.width = toWide ? 1440 : 390; sandbox.onMapResize(); },
    // Added 2026-11-30 (quick 261130-nrw): a resize to a width. The map's
    // resize runs only across 900px; onColumnRoomChange stands in for the
    // media listeners. Amended 2026-12-01 (quick 261201-0nu): the listeners
    // on 1120px and 1320px.
    setWidth(n) {
      const wasWide = state.wide;
      state.width = n;
      state.wide = n >= 900;
      if (wasWide !== state.wide) { sandbox.onMapResize(); }
      sandbox.onColumnRoomChange();
    },
    overMark: () => doc.documentElement.getAttribute('data-comments-over'),
    hist: { calls: histCalls, get url() { return entries[at].url; }, get index() { return at; }, get length() { return entries.length; } },
    deliverPop() { if (pendingPop) { pendingPop = false; sandbox.onReportPopState(); } },
    rootMark: () => doc.documentElement.getAttribute('data-comments-open'),
    moves: () => log.filter((l) => l.startsWith('moveTo'))
  };
}

test('0cw: the full report opens in the panel with the column open and recentres once on the pin', () => {
  const t = load();
  t.open('7');
  assert.equal(t.page('7').commentsHost.hidden, true, 'the bubble shows no comments');
  assert.equal(t.rootMark(), null);
  t.sandbox.enterPanel('7');
  assert.equal(t.doc.documentElement.getAttribute('data-report-panel'), 'true');
  assert.equal(t.page('7').commentsOpen(), true);
  assert.equal(t.page('7').commentsHost.hidden, false);
  assert.equal(t.rootMark(), 'column');
  assert.equal(t.moves().length, 0, 'the recentre waits one turn for the new grid');
  t.flush();
  assert.deepEqual(t.log.filter((l) => l.startsWith('invalidateSize') || l.startsWith('moveTo')),
    ['invalidateSize {"animate":false,"pan":false}', 'moveTo 16.5,80.6 z15'], 'measured, then moved, once');
  assert.equal(t.popups['7'].container.lastChild, t.page('7').commentsHost, 'the host is the container\'s last child');
});

test('0cw: a switch keeps the column open and recentres once, on the new pin', () => {
  const t = load();
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  t.log.length = 0;
  t.open('8');
  assert.equal(t.page('7').commentsHost.hidden, true);
  assert.equal(t.page('8').commentsHost.hidden, false);
  assert.equal(t.rootMark(), 'column');
  t.flush();
  assert.equal(t.doc.documentElement.getAttribute('data-report-panel'), 'true', 'the panel stays');
  assert.deepEqual(t.moves(), ['moveTo 16.6,80.7 z15']);
});

test('0cw: the X and the button recentre; Back and the panel exit leave no mark and do not recentre', () => {
  const t = load();
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  t.log.length = 0;
  const host = t.page('7').commentsHost;
  host.children[0].children[0].children[1].fire('click');
  assert.equal(t.rootMark(), null, 'the X closes the column');
  t.flush();
  assert.equal(t.moves().length, 1, 'the map takes the width back and recentres');
  t.page('7').tools.children[1].fire('click');
  assert.equal(t.rootMark(), 'column');
  t.flush();
  assert.equal(t.moves().length, 2);
  // Back: the popup closes, the panel exits a turn later.
  t.sandbox.env.map.closePopup();
  t.flush();
  assert.equal(t.doc.documentElement.hasAttribute('data-report-panel'), false);
  assert.equal(t.rootMark(), null, 'no mark is left behind');
  assert.equal(t.moves().length, 2, 'Back does not recentre');
  assert.equal(host.hidden, true);
});

test('0cw: a resize across 900px with the column open leaves one host, then the sheet, then the column again', () => {
  const t = load({ ids: ['7'] });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const host = t.page('7').commentsHost;
  // To a phone.
  t.resize(false);
  t.flush();
  assert.equal(t.sandbox.activePopup, null, 'the popup is closed');
  assert.equal(host.hidden, true);
  assert.equal(t.rootMark(), null);
  for (let i = 0; i < 3; i += 1) { t.sandbox.replaceAllPlacements(); }
  t.open('7');
  assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'one host');
  assert.equal(count(t.doc.documentElement, 'comments'), 1, 'one comments section');
  assert.equal(t.page('7').commentsOpen(), false, 'the sheet starts closed');
  assert.equal(host.hidden, true);
  t.page('7').tools.children[1].fire('click');
  assert.equal(t.rootMark(), 'sheet', 'the button opens the sheet');
  // Back to a laptop with the sheet open.
  t.resize(true);
  t.flush();
  assert.equal(host.hidden, true);
  assert.equal(t.rootMark(), null);
  assert.equal(host.hasAttribute('role'), false);
  t.open('7');
  assert.equal(host.hidden, true, 'the bubble again: no comments');
  t.sandbox.enterPanel('7');
  assert.equal(host.hidden, false, 'the panel again: the column is open');
  assert.equal(t.rootMark(), 'column');
  assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'still one host');
  assert.equal(count(t.doc.documentElement, 'comments'), 1, 'still one comments section');
});

test('0cw: a resize across 900px with the phone sheet open closes it cleanly and the history ends at Nearby in one traversal', () => {
  const t = load({ ids: ['7'], wide: false, withView: true });
  t.open('7');
  assert.equal(t.hist.url, '/?report=7');
  const host = t.page('7').commentsHost;
  const wrapper = t.popups['7'].container.children[0];
  t.page('7').tools.children[1].fire('click');
  assert.equal(t.rootMark(), 'sheet');
  assert.equal(host.getAttribute('role'), 'dialog');
  assert.equal(wrapper.hasAttribute('inert'), true);
  assert.equal(t.hist.length, 3, 'the sheet added its entry');
  // To a laptop with the sheet open.
  t.resize(true);
  t.flush();
  assert.equal(t.sandbox.activePopup, null, 'the popup is closed');
  assert.equal(host.hidden, true);
  for (const name of ['role', 'aria-modal', 'aria-labelledby']) {
    assert.equal(host.hasAttribute(name), false, name + ' is gone');
  }
  assert.equal(wrapper.hasAttribute('inert'), false, 'inert is gone from every sibling');
  assert.equal(t.rootMark(), null);
  assert.equal(count(t.doc.documentElement, 'report-comments'), 0, 'the closed popup took its host with it');
  assert.deepEqual(t.hist.calls.filter((c) => c === 'back' || c.startsWith('go')), ['go -2'], 'one traversal');
  t.deliverPop();
  assert.equal(t.hist.url, '/');
  assert.equal(t.hist.index, 0);
  assert.ok(!t.log.some((l) => l.startsWith('openReport')), 'nothing reopens');
  t.open('7');
  assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'one host');
  assert.equal(count(t.doc.documentElement, 'comments'), 1, 'one comments section');
});

test('0cw: the laptop column never touches the history', () => {
  const t = load({ ids: ['7', '8'], withView: true });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const before = t.hist.calls.length;
  const toggle = t.page('7').tools.children[1];
  toggle.fire('click');
  toggle.fire('click');
  t.flush();
  t.open('8');
  t.flush();
  assert.equal(t.rootMark(), 'column');
  assert.deepEqual(t.hist.calls.slice(before).filter((c) => !c.startsWith('replace')), [], 'no push, back or go for the column');
});

// ---- Added 2026-11-30 (quick 261130-nrw): the column over the map ----

// moved reads one logged moveTo as numbers.
function moved(entry) {
  const m = /^moveTo ([-\d.e]+),([-\d.e]+) z(\d+)$/.exec(entry);
  assert.ok(m, 'a moveTo line: ' + entry);
  return { lat: Number(m[1]), lng: Number(m[2]), zoom: Number(m[3]) };
}

function assertShifted(entry, pin, px, label) {
  const at = moved(entry);
  assert.ok(Math.abs(at.lat - pin.lat) < 1e-9, label + ': the latitude stays');
  assert.ok(Math.abs(at.lng - (pin.lng - px / 1000)) < 1e-9, label + ': ' + px + 'px left of the pin, got ' + at.lng);
  assert.equal(at.zoom, 15);
}

test('nrw: at 1440 the column opens beside the panel with no over mark and recentres on the pin', () => {
  const t = load({ width: 1440 });
  t.open('7');
  t.sandbox.enterPanel('7');
  assert.equal(t.overMark(), null);
  assert.equal(t.rootMark(), 'column');
  t.flush();
  assert.deepEqual(t.moves(), ['moveTo 16.5,80.6 z15']);
});

test('nrw: at 1200 the column opens over the map and the pin moves to the middle of what is visible', () => {
  const t = load({ width: 1200 });
  t.open('7');
  assert.equal(t.overMark(), null, 'the bubble sets no mark');
  t.sandbox.enterPanel('7');
  assert.equal(t.overMark(), 'true');
  assert.equal(t.rootMark(), 'column');
  assert.equal(t.page('7').commentsOpen(), true);
  t.flush();
  assert.equal(t.moves().length, 1);
  assertShifted(t.moves()[0], PINS[7], 180, 'the open');
});

test('nrw: resizes across 1320px with the column open keep it open and recentre once', () => {
  const t = load({ width: 1440 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  t.log.length = 0;
  t.setWidth(1400);
  t.flush();
  assert.equal(t.moves().length, 0, '1440 to 1400 moves nothing');
  t.setWidth(1200);
  assert.equal(t.overMark(), 'true');
  assert.equal(t.page('7').commentsOpen(), true);
  t.flush();
  assert.equal(t.moves().length, 1);
  assertShifted(t.moves()[0], PINS[7], 180, '1440 to 1200');
  t.setWidth(1150);
  t.flush();
  assert.equal(t.moves().length, 1, '1200 to 1150 moves nothing');
  t.setWidth(1440);
  assert.equal(t.overMark(), null);
  assert.equal(t.page('7').commentsOpen(), true);
  t.flush();
  assert.deepEqual(t.moves().slice(1), ['moveTo 16.5,80.6 z15'], '1200 to 1440: one recentre, no shift');
  assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'one host');
});

test('nrw: with the column closed by the X, crossing 1320px moves nothing', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const host = t.page('7').commentsHost;
  host.children[0].children[0].children[1].fire('click');
  assert.equal(host.hidden, true);
  t.flush();
  const after = t.moves();
  assert.equal(after.length, 2, 'the X recentres');
  assert.deepEqual(after[1], 'moveTo 16.5,80.6 z15', 'with the column closed there is no shift');
  t.setWidth(1440);
  t.flush();
  t.setWidth(1200);
  t.flush();
  assert.equal(t.moves().length, 2, 'no recentre across 1320px with the column closed');
  assert.equal(host.hidden, true, 'still closed');
});

test('nrw: Back and a resize to a phone leave no over mark', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  assert.equal(t.overMark(), 'true');
  t.sandbox.env.map.closePopup();
  t.flush();
  assert.equal(t.doc.documentElement.hasAttribute('data-report-panel'), false);
  assert.equal(t.overMark(), null, 'Back takes the mark away');
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  assert.equal(t.overMark(), 'true');
  t.setWidth(390);
  t.flush();
  assert.equal(t.overMark(), null, 'a phone has no over mark');
  assert.equal(t.rootMark(), null);
});

test('nrw: at 1000 the column starts closed; the button opens it over the map and the X closes it', () => {
  const t = load({ width: 1000 });
  t.open('7');
  t.sandbox.enterPanel('7');
  const host = t.page('7').commentsHost;
  assert.equal(t.page('7').commentsOpen(), false);
  assert.equal(host.hidden, true);
  assert.equal(t.rootMark(), null);
  // Amended 2026-12-01 (quick 261201-0nu): below 1120px the mark is 'panel',
  // the opened column lies over the report panel, the pin stays in the middle
  // of the whole map, focus goes to the comments heading, and the X puts it
  // back on the Comments button.
  assert.equal(t.overMark(), 'panel', 'the over mark follows the panel, not the column');
  // Amended 2026-11-30 (quick 261130-nrw review fix): the open still puts
  // the pin in the middle of the map, with no shift while the column is shut.
  assert.equal(t.moves().length, 0, 'the recentre waits one turn');
  t.flush();
  assert.deepEqual(t.moves(), ['moveTo 16.5,80.6 z15'], 'the open recentres once, no shift');
  const toggle = t.page('7').tools.children[1];
  toggle.focus();
  toggle.fire('click');
  assert.equal(host.hidden, false);
  assert.equal(t.rootMark(), 'column');
  const heading = host.children[0].children[0].children[0];
  assert.equal(t.doc.activeElement, heading, 'the button puts focus on the comments heading');
  t.flush();
  assert.deepEqual(t.moves().slice(1), ['moveTo 16.5,80.6 z15'], 'the button: one recentre, no shift');
  host.children[0].children[0].children[1].fire('click');
  assert.equal(host.hidden, true);
  assert.equal(t.doc.activeElement, toggle, 'the X puts focus on the Comments button');
  t.flush();
  assert.deepEqual(t.moves().slice(2), ['moveTo 16.5,80.6 z15'], 'the X: one recentre, no shift');
});

// Added 2026-11-30 (quick 261130-nrw review fix): the open of the full report
// recentres once at every width, whether the column starts open or not.
test('nrw review: the full report recentres the pin once when it opens, at every width', () => {
  for (const w of [960, 1000, 1100, 1119, 1120, 1200, 1440]) {
    const t = load({ width: w });
    t.open('7');
    t.sandbox.enterPanel('7');
    t.flush();
    const moves = t.moves();
    assert.equal(moves.length, 1, 'one recentre at ' + w);
    if (w < 1120) {
      assert.equal(t.page('7').commentsOpen(), false, 'closed at ' + w);
      assert.equal(moves[0], 'moveTo 16.5,80.6 z15', 'the middle of the map at ' + w);
    } else if (w < 1320) {
      assertShifted(moves[0], PINS[7], 180, 'open over the map at ' + w);
    } else {
      assert.equal(moves[0], 'moveTo 16.5,80.6 z15', 'beside the panel at ' + w);
    }
  }
});

// focusPin fires the map's capture focus listener on a fake pin whose box,
// in window pixels, is left to left + 44 and top to top + 44. A keyboard
// focus matches :focus-visible; a press (press true) does not.
function focusPin(t, left, top, press = false) {
  const pin = t.doc.createElement('div');
  pin.className = 'leaflet-marker-icon pin';
  pin.box = { left, right: left + 44, top, bottom: top + 44, width: 44, height: 44 };
  pin.matches = (sel) => sel === ':focus-visible' && !press;
  t.sandbox.onPinFocus({ type: 'focus', target: pin });
  return t.log.filter((l) => l.startsWith('panBy'));
}

test('nrw review: a focused pin under the column over the map moves right of it, at once', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  assert.equal(t.overMark(), 'true');
  // The column covers 520 to 880; the pin at 540 moves to 880 + 16.
  assert.deepEqual(focusPin(t, 540, 300), ['panBy [-356,0] {"animate":false}']);
  // A pin already right of the column moves nothing.
  t.log.length = 0;
  assert.deepEqual(focusPin(t, 1000, 300), []);
  // A pin under the column and past the bottom moves on both axes.
  t.log.length = 0;
  assert.deepEqual(focusPin(t, 600, 790), ['panBy [-296,50] {"animate":false}']);
  // A pin under the tools layer at the top moves below it.
  t.log.length = 0;
  t.sandbox.env.reserve = 60;
  assert.deepEqual(focusPin(t, 1000, 20), ['panBy [0,-40] {"animate":false}']);
  // A press focuses the pin before its click: no move under the pointer,
  // under the column or under the tools layer.
  t.log.length = 0;
  assert.deepEqual(focusPin(t, 1000, 20, true), [], 'a press in the tools band');
  assert.deepEqual(focusPin(t, 540, 300, true), [], 'a press under the column');
  t.sandbox.env.reserve = 0;
  // Not a pin: nothing.
  t.log.length = 0;
  const other = t.doc.createElement('button');
  other.className = 'chip';
  other.box = { left: 540, right: 600, top: 300, bottom: 344, width: 60, height: 44 };
  t.sandbox.onPinFocus({ type: 'focus', target: other });
  assert.deepEqual(t.log.filter((l) => l.startsWith('panBy')), []);
});

test('nrw review: beside the panel, with the column shut, or with no panel, the pin focus is left to Leaflet', () => {
  const wide = load({ width: 1440 });
  wide.open('7');
  wide.sandbox.enterPanel('7');
  wide.flush();
  assert.deepEqual(focusPin(wide, 540, 300), [], 'beside the panel');
  const shut = load({ width: 1000 });
  shut.open('7');
  shut.sandbox.enterPanel('7');
  shut.flush();
  assert.equal(shut.page('7').commentsOpen(), false);
  assert.deepEqual(focusPin(shut, 540, 300), [], 'the column shut');
  const bubble = load({ width: 1200 });
  bubble.open('7');
  assert.deepEqual(focusPin(bubble, 540, 300), [], 'the bubble, no panel');
});

test('nrw: at 1000 a switch starts closed again; at 1200 a switch opens the column', () => {
  const t = load({ width: 1000 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.page('7').tools.children[1].fire('click');
  t.flush();
  assert.equal(t.page('7').commentsOpen(), true);
  t.open('8');
  t.flush();
  assert.equal(t.page('8').commentsOpen(), false, 'the next report starts closed');
  assert.equal(t.page('8').commentsHost.hidden, true);
  assert.equal(t.rootMark(), null);
  t.setWidth(1200);
  t.open('7');
  t.flush();
  assert.equal(t.page('7').commentsOpen(), true, 'at 1200 it opens with the report');
  assert.equal(t.rootMark(), 'column');
});

test('nrw: a resize never opens or closes the column', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  assert.equal(t.page('7').commentsOpen(), true);
  for (const w of [1000, 1440, 1000, 1200]) {
    t.setWidth(w);
    t.flush();
    assert.equal(t.page('7').commentsOpen(), true, 'open at ' + w);
    assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'one host at ' + w);
  }
  t.page('7').tools.children[1].fire('click');
  t.setWidth(1000);
  t.flush();
  t.setWidth(1440);
  t.flush();
  assert.equal(t.page('7').commentsOpen(), false, 'closed at 1000, still closed at 1440');
  assert.equal(t.overMark(), null);
});

// ---- Added 2026-12-01 (quick 261201-0nu): below 1120px the opened column
// lies over the report panel, so the whole map shows ----

// parts names the open report's host, heading, X, box and Comments button.
function parts(t, id = '7') {
  const host = t.page(id).commentsHost;
  const root = host.children[0].children[0];
  return { host, heading: root.children[0], x: root.children[1], field: root.children[2], toggle: t.page(id).tools.children[1] };
}

test('0nu: the mark by width follows the panel: panel under 1120, true to 1319, none from 1320', () => {
  const want = { 900: 'panel', 1000: 'panel', 1119: 'panel', 1120: 'true', 1200: 'true', 1319: 'true', 1320: null, 1440: null };
  for (const [w, mark] of Object.entries(want)) {
    const t = load({ width: Number(w) });
    t.open('7');
    assert.equal(t.overMark(), null, 'the bubble sets no mark at ' + w);
    t.sandbox.enterPanel('7');
    assert.equal(t.overMark(), mark, 'the mark at ' + w);
  }
  const phone = load({ width: 390 });
  phone.open('7');
  assert.equal(phone.overMark(), null, 'a phone has no mark');
});

test('0nu: resizes across 1120px with words in the box keep one host, the words and focus, and recentre once', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const p = parts(t);
  p.field.value = 'Water at the bridge';
  p.field.focus();
  t.log.length = 0;
  const steps = [[1000, 'panel', 0], [1200, 'true', 180], [1440, null, 0], [1000, 'panel', 0]];
  for (const [w, mark, shift] of steps) {
    t.setWidth(w);
    assert.equal(t.overMark(), mark, 'the mark at ' + w);
    assert.equal(t.page('7').commentsOpen(), true, 'open at ' + w);
    assert.equal(count(t.doc.documentElement, 'report-comments'), 1, 'one host at ' + w);
    assert.equal(p.field.value, 'Water at the bridge', 'the words at ' + w);
    assert.equal(t.doc.activeElement, p.field, 'focus stays in the box at ' + w);
    t.flush();
    const moves = t.moves();
    assert.equal(moves.length, 1, 'one recentre at ' + w);
    if (shift) {
      assertShifted(moves[0], PINS[7], shift, 'at ' + w);
    } else {
      assert.equal(moves[0], 'moveTo 16.5,80.6 z15', 'no shift at ' + w);
    }
    t.log.length = 0;
  }
});

test('0nu: a resize into the panel mode moves focus from a covered panel control to the heading, never from outside', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const p = parts(t);
  p.toggle.focus();
  t.setWidth(1000);
  assert.equal(t.doc.activeElement, p.heading, 'the covered Comments button hands focus to the heading');
  assert.equal(p.heading.getAttribute('tabindex'), '-1');
  assert.equal(JSON.stringify(t.doc.lastFocusOptions), '{"preventScroll":true}', 'no scroll');
  // Back over the map: focus is never moved.
  p.toggle.focus();
  t.setWidth(1200);
  assert.equal(t.doc.activeElement, p.toggle, '1000 to 1200 moves no focus');
  // Focus outside the popup (the top bar): not moved.
  const topBar = t.doc.createElement('button');
  t.doc.body.appendChild(topBar);
  topBar.focus();
  t.setWidth(1000);
  assert.equal(t.doc.activeElement, topBar, 'focus outside the popup stays');
  // With the column closed: not moved.
  t.setWidth(1200);
  p.x.fire('click');
  p.toggle.focus();
  t.setWidth(1000);
  assert.equal(t.doc.activeElement, p.toggle, 'a closed column takes no focus');
});

// Amended 2026-12-01 (quick 261201-0nu review fix): over the panel the
// column hides the card the popup open would focus, so a link puts focus on
// the comments heading, and the X takes it back to the Comments button. The
// fake page has no visibility, so this shows the hand-off; the live probe in
// WebKit and Chromium showed the heading keeps it and Escape closes.
test('0nu: a moderator link at 1000 opens the column over the panel with focus on the heading', () => {
  const t = load({ width: 1000 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const p = parts(t);
  t.doc.activeElement = null;
  t.page('7').revealComment('12', '9');
  assert.equal(t.overMark(), 'panel');
  assert.equal(t.page('7').commentsOpen(), true);
  assert.equal(t.rootMark(), 'column');
  assert.equal(t.doc.activeElement, p.heading, 'a link over the panel hands focus to the heading');
  assert.equal(p.heading.getAttribute('tabindex'), '-1');
  assert.equal(JSON.stringify(t.doc.lastFocusOptions), '{"preventScroll":true}', 'no scroll');
  t.flush();
  assert.deepEqual(t.moves().slice(1), ['moveTo 16.5,80.6 z15'], 'the link recentres once, no shift');
  p.x.fire('click');
  assert.equal(t.page('7').commentsOpen(), false);
  assert.equal(t.doc.activeElement, p.toggle, 'the X puts focus on the Comments button');
});

// Added 2026-12-01 (quick 261201-0nu review fix): over the map the card
// shows beside the column and keeps focus as before, so a link moves none.
test('0nu: a moderator link at 1200 opens the column over the map and moves no focus', () => {
  const t = load({ width: 1200 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  const p = parts(t);
  p.x.fire('click');
  t.flush();
  const card = t.doc.createElement('div');
  t.popups['7'].container.appendChild(card);
  card.focus();
  t.page('7').revealComment('12', '9');
  assert.equal(t.overMark(), 'true');
  assert.equal(t.page('7').commentsOpen(), true);
  assert.equal(t.doc.activeElement, card, 'over the map a link moves no focus');
});

test('0nu: over the panel a focused pin is left to Leaflet', () => {
  const t = load({ width: 1000 });
  t.open('7');
  t.sandbox.enterPanel('7');
  t.flush();
  parts(t).toggle.fire('click');
  t.flush();
  assert.equal(t.page('7').commentsOpen(), true);
  assert.deepEqual(focusPin(t, 540, 300), [], 'the map is whole');
  assert.deepEqual(focusPin(t, 600, 790), [], 'near the bottom too');
});

// Removed 2026-12-07 (owner, on the two bubble buttons: "At the end of the
// day, they're both opening the same thing"): the ne9 Comments symbol tests
// went with the Comments button; Open full report is the one button.

// Added 2026-12-07 (owner, of the comment count on the category and time
// line: "i think it should open the comment section when clicked"): from the
// laptop bubble the press opens the full report with the comments column
// open and focus on the comments heading, at 1000 (where the column starts
// closed), 1200 and 1440, with exactly one recentre.
test('the comment count opens the full report with the column open and focus on the heading', () => {
  for (const w of [1000, 1200, 1440]) {
    const t = load({ width: w });
    t.open('7');
    assert.equal(t.sandbox.openCardComments('7'), true, 'the press enters the panel at ' + w);
    assert.equal(t.sandbox.panelOpen, true, 'the panel is open at ' + w);
    assert.equal(t.page('7').commentsOpen(), true, 'the column is open at ' + w);
    assert.equal(t.rootMark(), 'column', 'the root is marked at ' + w);
    const host = t.page('7').commentsHost;
    const heading = host.children[0].children[0].children[0];
    assert.equal(t.doc.activeElement, heading, 'focus is on the comments heading at ' + w);
    t.flush();
    assert.equal(t.moves().length, 1, 'exactly one recentre at ' + w);
  }
});

test('in the full report the comment count opens the column it closed', () => {
  const t = load({ width: 1000 });
  t.open('7');
  assert.equal(t.sandbox.enterPanel('7'), true);
  assert.equal(t.page('7').commentsOpen(), false, 'below 1120px the column starts closed');
  assert.equal(t.sandbox.openCardComments('7'), true);
  assert.equal(t.sandbox.panelOpen, true);
  assert.equal(t.page('7').commentsOpen(), true);
  assert.equal(t.rootMark(), 'column');
});

test('on a phone the comment count opens the comments sheet', () => {
  const t = load({ wide: false });
  t.open('7');
  assert.equal(t.sandbox.openCardComments('7'), true);
  assert.equal(t.sandbox.panelOpen, false, 'no panel on a phone');
  assert.equal(t.page('7').commentsOpen(), true, 'the sheet is open');
  assert.equal(t.rootMark(), 'sheet');
});

test('the comment count does nothing for a report with no card', () => {
  const t = load({ width: 1440 });
  assert.equal(t.sandbox.openCardComments('99'), false);
  assert.equal(t.sandbox.panelOpen, false);
});
