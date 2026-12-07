// popup_more_menu_test.mjs - checks the laptop bubble's More menu (quick
// 261207-t68, owner, 2026-12-07: "or like add ... and keep no bell and flag
// there for these cards"), and focusMarker's preference for a shown More.
//
// map.js builds a whole Leaflet map on load and keeps its steps private, so
// this test cuts the More menu section out of the real file text (it starts
// and ends with its own section comments) and runs it with a fake document.
// A rename in map.js fails here loudly instead of passing on stale code.
//
// Run it with: node --test web/popup_more_menu_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const mapSource = fs.readFileSync(path.join(here, 'static', 'js', 'map.js'), 'utf8');

function between(source, from, to) {
  const start = source.indexOf(from);
  const end = source.indexOf(to, start);
  assert.ok(start >= 0 && end > start, 'the source no longer has the text between "' + from + '" and "' + to + '"');
  return source.slice(start, end);
}

const section = between(
  mapSource,
  '  // ---- The bubble\'s More menu (quick 261207-t68) ----',
  '  // ---- End of the bubble\'s More menu (quick 261207-t68) ----'
);
const focusSection = between(
  mapSource,
  '  function focusMarker(id) {',
  '  // ---- The report view and its address (plan 39) ----'
);

// A fake DOM node: enough of Element for the section.
class FakeEl {
  constructor(doc, tag) {
    this.doc = doc;
    this.nodeType = 1;
    this.tagName = tag.toUpperCase();
    this.className = '';
    this.id = '';
    this.hidden = false;
    this.children = [];
    this.parentNode = null;
    this.attrs = {};
    this.handlers = {};
    this.isConnected = true;
    this.rect = { top: 0, bottom: 0 };
  }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) {
      node.parentNode.children.splice(node.parentNode.children.indexOf(node), 1);
    }
    this.children.push(node);
    node.parentNode = this;
    return node;
  }
  addEventListener(type, fn, capture) {
    (this.handlers[type] = this.handlers[type] || []).push({ fn, capture: capture === true });
  }
  focus() { this.doc.activeElement = this; }
  contains(node) {
    for (let n = node; n; n = n.parentNode) {
      if (n === this) { return true; }
    }
    return false;
  }
  getBoundingClientRect() { return this.rect; }
  // fire runs the node's listeners of one phase (capture or not) and returns
  // the event with its stopped and prevented flags.
  fire(type, init = {}, capture = false) {
    const evt = {
      type,
      target: this,
      stopped: false,
      prevented: false,
      stopPropagation() { this.stopped = true; },
      preventDefault() { this.prevented = true; },
      ...init
    };
    (this.handlers[type] || []).filter((h) => h.capture === capture).forEach((h) => h.fn(evt));
    return evt;
  }
}

function load() {
  const doc = {
    body: null,
    activeElement: null,
    listeners: [],
    createElement(tag) { return new FakeEl(doc, tag); },
    addEventListener(type, fn, capture) { doc.listeners.push({ type, fn, capture }); },
    removeEventListener(type, fn, capture) {
      doc.listeners = doc.listeners.filter((l) => !(l.type === type && l.fn === fn && l.capture === capture));
    }
  };
  doc.body = new FakeEl(doc, 'body');
  const ctx = { document: doc, window: {}, Infinity };
  vm.createContext(ctx);
  vm.runInContext(section, ctx, { filename: 'more-menu-section' });
  return { ctx, doc };
}

// A card with a built More, its menu and two controls as menu items.
function build({ flag = true, mute = true } = {}) {
  const env = load();
  const { doc, ctx } = env;
  const rec = ctx.buildMoreMenu();
  const endRow = new FakeEl(doc, 'div');
  endRow.appendChild(rec.button);
  endRow.appendChild(rec.menu);
  const flagEl = new FakeEl(doc, 'button');
  flagEl.className = 'flag-control';
  const muteEl = new FakeEl(doc, 'button');
  muteEl.className = 'mute-control';
  rec.menu.appendChild(muteEl);
  rec.menu.appendChild(flagEl);
  flagEl.hidden = !flag;
  muteEl.hidden = !mute;
  const card = {
    moreButton: rec.button,
    moreMenu: rec.menu,
    flag: { el: flagEl },
    mute: { el: muteEl },
    endRow
  };
  return { ...env, rec, card, flagEl, muteEl, endRow };
}

// press runs a click on a menu item as a browser would: the menu's capture
// listener first, then the item's own listeners.
function press(rec, item, init = {}) {
  rec.menu.fire('click', { target: item, ...init }, true);
  return item.fire('click', init);
}

test('buildMoreMenu makes a hidden More button and a hidden role menu', () => {
  const { rec } = build();
  const { button, menu } = rec;
  assert.equal(button.tagName, 'BUTTON');
  assert.equal(button.type, 'button');
  assert.equal(button.className, 'popup-card__more');
  assert.equal(button.getAttribute('aria-label'), 'More for this report');
  assert.equal(button.getAttribute('aria-haspopup'), 'menu');
  assert.equal(button.getAttribute('aria-expanded'), 'false');
  assert.equal(button.getAttribute('aria-controls'), menu.id);
  assert.equal(button.hidden, true);
  assert.equal(button.children.length, 1);
  assert.equal(button.children[0].className, 'popup-card__more-icon');
  assert.equal(button.children[0].getAttribute('aria-hidden'), 'true');
  assert.equal(menu.tagName, 'DIV');
  assert.equal(menu.className, 'popup-card__menu');
  assert.equal(menu.getAttribute('role'), 'menu');
  assert.equal(menu.getAttribute('aria-label'), 'Report options');
  assert.equal(menu.hidden, true);
  assert.match(menu.id, /^popup-card-menu-[0-9]+$/);
});

test('two builds give two menu ids', () => {
  const { ctx } = load();
  const a = ctx.buildMoreMenu();
  const b = ctx.buildMoreMenu();
  assert.notEqual(a.menu.id, b.menu.id);
});

test('syncMoreButton shows More while Flag or Stop updates shows', () => {
  const t = build({ flag: false, mute: false });
  t.ctx.syncMoreButton(t.card);
  assert.equal(t.rec.button.hidden, true, 'no item, no More');
  t.flagEl.hidden = false;
  t.ctx.syncMoreButton(t.card);
  assert.equal(t.rec.button.hidden, false, 'Flag alone shows More');
  t.flagEl.hidden = true;
  t.muteEl.hidden = false;
  t.ctx.syncMoreButton(t.card);
  assert.equal(t.rec.button.hidden, false, 'Stop updates alone shows More');
  t.ctx.syncMoreButton(null);
  t.ctx.syncMoreButton({ moreButton: null });
});

test('syncMoreButton closes its own open menu when it hides More', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.rec.menu.hidden, false);
  t.flagEl.hidden = true;
  t.muteEl.hidden = true;
  t.ctx.syncMoreButton(t.card);
  assert.equal(t.rec.button.hidden, true);
  assert.equal(t.rec.menu.hidden, true, 'the menu closed with More');
  assert.equal(t.doc.listeners.length, 0, 'the outside listener is gone');
});

test('openMoreMenu shows the menu and focuses the first shown item', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.rec.menu.hidden, false);
  assert.equal(t.rec.menu.hasAttribute('data-escape-first'), true);
  assert.equal(t.rec.button.getAttribute('aria-expanded'), 'true');
  assert.equal(t.doc.activeElement, t.muteEl);
  assert.deepEqual(t.doc.listeners.map((l) => [l.type, l.capture]), [['pointerdown', true]]);
});

test('openMoreMenu focuses the last item when asked, and skips hidden items', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, true);
  assert.equal(t.doc.activeElement, t.flagEl);
  t.ctx.closeMoreMenu(false);
  t.muteEl.hidden = true;
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.doc.activeElement, t.flagEl, 'the first shown item');
});

test('openMoreMenu does nothing when More is hidden or no item shows', () => {
  const hiddenMore = build();
  hiddenMore.ctx.openMoreMenu(hiddenMore.rec, false);
  assert.equal(hiddenMore.rec.menu.hidden, true);
  const noItem = build({ flag: false, mute: false });
  noItem.rec.button.hidden = false;
  noItem.ctx.openMoreMenu(noItem.rec, false);
  assert.equal(noItem.rec.menu.hidden, true);
  assert.equal(noItem.doc.listeners.length, 0);
});

test('opening one menu closes another card\'s open menu first', () => {
  const t = build();
  const other = t.ctx.buildMoreMenu();
  other.button.hidden = false;
  const item = new FakeEl(t.doc, 'button');
  other.menu.appendChild(item);
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  t.ctx.openMoreMenu(other, false);
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.rec.button.getAttribute('aria-expanded'), 'false');
  assert.equal(other.menu.hidden, false);
  assert.equal(t.doc.listeners.length, 1, 'one outside listener at a time');
});

test('closeMoreMenu(true) puts focus on More, closeMoreMenu(false) leaves it', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  t.rec.menu.setAttribute('data-above', '');
  t.ctx.closeMoreMenu(true);
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.rec.menu.hasAttribute('data-escape-first'), false);
  assert.equal(t.rec.menu.hasAttribute('data-above'), false);
  assert.equal(t.rec.button.getAttribute('aria-expanded'), 'false');
  assert.equal(t.doc.activeElement, t.rec.button);
  assert.equal(t.doc.listeners.length, 0);
  t.ctx.openMoreMenu(t.rec, false);
  t.doc.activeElement = t.doc.body;
  t.ctx.closeMoreMenu(false);
  assert.equal(t.doc.activeElement, t.doc.body, 'focus is not moved');
  t.ctx.closeMoreMenu(true);
  assert.equal(t.doc.activeElement, t.doc.body, 'no open menu, nothing happens');
});

test('the arrows, Home and End move inside the menu and wrap', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  const key = (k) => t.rec.menu.fire('keydown', { key: k });
  let evt = key('ArrowDown');
  assert.equal(t.doc.activeElement, t.flagEl);
  assert.equal(evt.prevented && evt.stopped, true);
  evt = key('ArrowDown');
  assert.equal(t.doc.activeElement, t.muteEl, 'wraps to the first');
  evt = key('ArrowUp');
  assert.equal(t.doc.activeElement, t.flagEl, 'wraps to the last');
  assert.equal(evt.prevented && evt.stopped, true);
  evt = key('Home');
  assert.equal(t.doc.activeElement, t.muteEl);
  assert.equal(evt.prevented && evt.stopped, true);
  evt = key('End');
  assert.equal(t.doc.activeElement, t.flagEl);
  assert.equal(evt.prevented && evt.stopped, true);
});

test('Escape closes with focus on More; Tab closes without moving focus', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  const esc = t.rec.menu.fire('keydown', { key: 'Escape' });
  assert.equal(esc.stopped, true);
  assert.equal(esc.prevented, true);
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.doc.activeElement, t.rec.button);
  t.ctx.openMoreMenu(t.rec, false);
  t.doc.activeElement = t.flagEl;
  const tab = t.rec.menu.fire('keydown', { key: 'Tab' });
  assert.equal(tab.prevented, false);
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.doc.activeElement, t.flagEl, 'Tab leaves focus to the browser');
});

test('a press outside closes without moving focus; a press on More or inside does not', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.ctx.openMoreMenu(t.rec, false);
  const outside = new FakeEl(t.doc, 'div');
  const listener = t.doc.listeners[0].fn;
  listener({ target: t.rec.button });
  assert.equal(t.rec.menu.hidden, false, 'More itself is not outside');
  listener({ target: t.flagEl });
  assert.equal(t.rec.menu.hidden, false, 'an item is not outside');
  t.doc.activeElement = outside;
  listener({ target: outside });
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.doc.activeElement, outside, 'focus stays where the press put it');
});

test('a press on a shown item closes the menu with focus on More before the item runs', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  let focusAtRun = null;
  let menuHiddenAtRun = null;
  t.muteEl.addEventListener('click', () => {
    focusAtRun = t.doc.activeElement;
    menuHiddenAtRun = t.rec.menu.hidden;
  });
  t.ctx.openMoreMenu(t.rec, false);
  press(t.rec, t.muteEl);
  assert.equal(menuHiddenAtRun, true);
  assert.equal(focusAtRun, t.rec.button);
});

test('a press on an aria-disabled item (Flagged) keeps the menu open', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.flagEl.setAttribute('aria-disabled', 'true');
  t.ctx.openMoreMenu(t.rec, false);
  press(t.rec, t.flagEl);
  assert.equal(t.rec.menu.hidden, false);
});

test('a press on text inside an item counts as a press on the item', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  const inner = new FakeEl(t.doc, 'span');
  t.muteEl.appendChild(inner);
  t.ctx.openMoreMenu(t.rec, false);
  t.rec.menu.fire('click', { target: inner }, true);
  assert.equal(t.rec.menu.hidden, true);
});

test('a click on More stops propagation and toggles the menu', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  let evt = t.rec.button.fire('click');
  assert.equal(evt.stopped, true);
  assert.equal(t.rec.menu.hidden, false);
  evt = t.rec.button.fire('click');
  assert.equal(evt.stopped, true);
  assert.equal(t.rec.menu.hidden, true);
  assert.equal(t.doc.activeElement, t.rec.button);
});

test('ArrowDown or ArrowUp on More opens on the first or last item', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  let evt = t.rec.button.fire('keydown', { key: 'ArrowDown' });
  assert.equal(evt.prevented && evt.stopped, true);
  assert.equal(t.doc.activeElement, t.muteEl);
  t.ctx.closeMoreMenu(false);
  evt = t.rec.button.fire('keydown', { key: 'ArrowUp' });
  assert.equal(evt.prevented && evt.stopped, true);
  assert.equal(t.doc.activeElement, t.flagEl);
  t.ctx.closeMoreMenu(false);
  evt = t.rec.button.fire('keydown', { key: 'Enter' });
  assert.equal(evt.stopped, true);
  assert.equal(evt.prevented, false);
  assert.equal(t.rec.menu.hidden, true, 'Enter is left to the browser, which clicks');
});

test('placeMoreMenu sets data-above when below would pass the scroll box and above has room', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  const scroller = new FakeEl(t.doc, 'div');
  scroller.rect = { top: 0, bottom: 300 };
  scroller.appendChild(t.endRow);
  t.doc.body.appendChild(scroller);
  t.ctx.window.innerHeight = 800;
  t.ctx.window.getComputedStyle = (n) => ({ overflowY: n === scroller ? 'auto' : 'visible' });
  t.rec.button.rect = { top: 200, bottom: 244 };
  t.rec.menu.rect = { top: 244, bottom: 400 };
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.rec.menu.hasAttribute('data-above'), true);
  t.ctx.closeMoreMenu(false);
  t.rec.button.rect = { top: 20, bottom: 64 };
  t.rec.menu.rect = { top: 64, bottom: 220 };
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.rec.menu.hasAttribute('data-above'), false, 'below fits');
  t.ctx.closeMoreMenu(false);
  t.rec.button.rect = { top: 40, bottom: 84 };
  t.rec.menu.rect = { top: 84, bottom: 320 };
  t.ctx.openMoreMenu(t.rec, false);
  assert.equal(t.rec.menu.hasAttribute('data-above'), false, 'below passes but above has less room');
});

test('placeMoreMenu only clears data-above without the layout methods', () => {
  const t = build();
  t.ctx.syncMoreButton(t.card);
  t.rec.menu.setAttribute('data-above', '');
  t.rec.menu.getBoundingClientRect = undefined;
  t.ctx.placeMoreMenu(t.rec);
  assert.equal(t.rec.menu.hasAttribute('data-above'), false);
  t.rec.menu.getBoundingClientRect = () => ({ top: 0, bottom: 10 });
  t.rec.menu.setAttribute('data-above', '');
  t.ctx.placeMoreMenu(t.rec);
  assert.equal(t.rec.menu.hasAttribute('data-above'), false, 'no getComputedStyle');
});

test('the section has no markup sink and no call of the panel entry function', () => {
  assert.equal(/innerHTML|outerHTML|insertAdjacentHTML|document\.write/.test(section), false);
  assert.equal(/enterPanel\s*\(/.test(section), false);
  assert.equal(/\bvar page\b/.test(section), false);
  assert.equal(section.includes(String.fromCharCode(0x2013)) || section.includes(String.fromCharCode(0x2014)), false);
});

// ---------------------------------------------------------------------------
// focusMarker prefers a shown More (Flag's focus return lands here)
// ---------------------------------------------------------------------------

function fakeFocusable(doc, name) {
  return {
    name,
    hidden: false,
    isConnected: true,
    focus() { doc.activeElement = this; },
    getElement() { return this; }
  };
}

test('focusMarker focuses a shown More and returns true', () => {
  const doc = { activeElement: null };
  const more = fakeFocusable(doc, 'more');
  const pin = fakeFocusable(doc, 'pin');
  const ctx = { document: doc, cards: { 7: { moreButton: more, endRow: { hidden: false } } }, markers: { 7: pin } };
  vm.createContext(ctx);
  vm.runInContext(focusSection, ctx);
  assert.equal(ctx.focusMarker(7), true);
  assert.equal(doc.activeElement, more);
});

test('focusMarker falls back to the pin when More is hidden, the row is hidden or there is no card', () => {
  const run = (card) => {
    const doc = { activeElement: null };
    const pin = fakeFocusable(doc, 'pin');
    const cards = card ? { 7: card(doc) } : {};
    const ctx = { document: doc, cards, markers: { 7: pin } };
    vm.createContext(ctx);
    vm.runInContext(focusSection, ctx);
    const result = ctx.focusMarker(7);
    return { result, active: doc.activeElement && doc.activeElement.name };
  };
  assert.deepEqual(run((doc) => ({ moreButton: Object.assign(fakeFocusable(doc, 'more'), { hidden: true }), endRow: { hidden: false } })), { result: true, active: 'pin' });
  assert.deepEqual(run((doc) => ({ moreButton: fakeFocusable(doc, 'more'), endRow: { hidden: true } })), { result: true, active: 'pin' });
  assert.deepEqual(run((doc) => ({ moreButton: Object.assign(fakeFocusable(doc, 'more'), { isConnected: false }), endRow: { hidden: false } })), { result: true, active: 'pin' });
  assert.deepEqual(run(null), { result: true, active: 'pin' });
  assert.deepEqual(run((doc) => ({ moreButton: null, endRow: { hidden: false } })), { result: true, active: 'pin' });
});

test('focusMarker returns false with neither More nor a pin', () => {
  const doc = { activeElement: null };
  const ctx = { document: doc, cards: {}, markers: {} };
  vm.createContext(ctx);
  vm.runInContext(focusSection, ctx);
  assert.equal(ctx.focusMarker(9), false);
});
