// person_more_sheet_test.mjs - runs the real web/static/js/person.js in a Node
// sandbox and checks the More menu of another person's profile after quick
// 261202-pmr (owner 2026-12-02: "its looking very stacked can you do something
// which makes it look simple with no too much text").
//
// Under 900px the menu opens as a bottom sheet: it moves to the body level
// beside a dim layer, so no scroller clips it (the iPhone clipping finding), the
// page stops scrolling, and a Cancel row shows. Escape, Cancel, a tap on the dim
// layer and Tab close it and put focus back on More. At 900px and up, and with
// no matchMedia at all, it stays the small popover under More with Cancel
// hidden, as before.
//
// Amended 2026-12-02 (owner, quick 261202-shs): "the sheet looks off, can you
// make the placement more smooth". The sheet slides up and down, so a close
// hides it and puts it home when the slide ends (at once with reduced motion).
// A tap opens it with focus on the sheet itself, so no ring shows on Mute; a
// keyboard open still lands on Mute.
//
// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into More on your own page).
// Your own page draws More too, with Edit profile as its one item and no action
// row. Choosing it closes the menu and sends pinalert:edit-profile once the
// sheet has finished sliding down (at once on the laptop and with reduced
// motion); a More tap during the slide drops it.
//
// Run it with: node --test web/person_more_sheet_test.mjs
// The fakes cover only what person.js calls.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'person.js'), 'utf8');
const template = fs.readFileSync(path.join(here, 'templates', 'person.html.tmpl'), 'utf8');

// load builds another person's profile with the action row and the menu, and
// runs person.js on it. width is the viewport width the fake matchMedia
// answers for; null leaves matchMedia out.
function load({ width = 390, followsYou = true, reduce = false, self = false } = {}) {
  const state = { active: null };
  const els = {};
  const sinks = [];

  function fakeEl(id, extra = {}) {
    const el = {
      id,
      tagName: 'DIV',
      hidden: false,
      attrs: {},
      listeners: [],
      focused: 0,
      textContent: '',
      className: '',
      children: [],
      parentNode: null,
      get nextSibling() {
        if (!this.parentNode) { return null; }
        const sibs = this.parentNode.children;
        return sibs[sibs.indexOf(this) + 1] || null;
      },
      addEventListener(type, fn) { this.listeners.push({ type, fn }); },
      removeEventListener(type, fn) { this.listeners = this.listeners.filter((l) => !(l.type === type && l.fn === fn)); },
      setAttribute(name, value) { this.attrs[name] = String(value); },
      getAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name) ? this.attrs[name] : null; },
      hasAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name); },
      removeAttribute(name) { delete this.attrs[name]; },
      appendChild(node) {
        if (node.parentNode) { node.parentNode.removeChild(node); }
        node.parentNode = this;
        this.children.push(node);
        return node;
      },
      insertBefore(node, before) {
        if (node.parentNode) { node.parentNode.removeChild(node); }
        node.parentNode = this;
        const at = before ? this.children.indexOf(before) : -1;
        this.children.splice(at < 0 ? this.children.length : at, 0, node);
        return node;
      },
      removeChild(node) {
        this.children = this.children.filter((c) => c !== node);
        node.parentNode = null;
        return node;
      },
      contains(node) {
        if (node === this) { return true; }
        return this.children.some((c) => c.contains(node));
      },
      querySelector() { return null; },
      querySelectorAll(selector) {
        const out = [];
        const walk = (n) => {
          for (const c of n.children) {
            if (selector === '[role="menuitem"]' && c.attrs.role === 'menuitem') { out.push(c); }
            walk(c);
          }
        };
        walk(this);
        return out;
      },
      focus(opts) { this.focused += 1; this.focusOpts = opts; state.active = this; },
      fire(type, e = {}) { this.listeners.filter((l) => l.type === type).forEach((l) => l.fn(e)); },
      ...extra
    };
    for (const sink of ['innerHTML', 'outerHTML']) {
      Object.defineProperty(el, sink, { set(v) { sinks.push(sink + ' = ' + v); }, get() { return ''; } });
    }
    return el;
  }

  function add(id, extra) { els[id] = fakeEl(id, extra); return els[id]; }

  const body = fakeEl('', { tagName: 'BODY' });
  const root = fakeEl('', { tagName: 'HTML' });
  const page = add('person-page', { attrs: { 'data-username': 'asha_k', 'data-self': self ? 'true' : 'false' } });
  body.appendChild(page);
  add('notice-live');
  const header = add('person-header');
  page.appendChild(header);
  // Quick 261202-pst: More sits in the counts row, before the action row.
  const statsRow = add('person-stats-row', { className: 'person-stats-row' });
  header.appendChild(statsRow);
  statsRow.appendChild(add('person-stats', { className: 'person-stats' }));
  const wrap = fakeEl('', { className: 'person-more-wrap' });
  statsRow.appendChild(wrap);
  // Amended 2026-12-09 (quick 261209-m8f): your own page draws no action row.
  if (!self) {
    const row = add('person-actions');
    header.appendChild(row);
    row.appendChild(add('person-follow', { hidden: true }));
    row.appendChild(add('person-unfollow'));
    row.appendChild(add('person-bell', { attrs: { 'aria-pressed': 'false' } }));
  }
  const more = add('person-more', { attrs: { 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-controls': 'person-more-menu' } });
  wrap.appendChild(more);
  const menu = add('person-more-menu', { hidden: true, attrs: { role: 'menu' } });
  wrap.appendChild(menu);
  if (self) {
    menu.appendChild(add('person-edit-item', { attrs: { role: 'menuitem' }, textContent: 'Edit profile' }));
  } else {
    menu.appendChild(add('person-mute-item', { attrs: { role: 'menuitem', 'data-muted': 'false' }, textContent: 'Mute' }));
    menu.appendChild(add('person-remove-follower', { attrs: { role: 'menuitem' }, hidden: !followsYou }));
    menu.appendChild(add('person-block', { attrs: { role: 'menuitem' } }));
  }
  menu.appendChild(add('person-more-cancel', { attrs: { role: 'menuitem' }, hidden: true }));
  const after = add('person-action-error', { hidden: true });
  header.appendChild(after);
  add('person-reports-section');
  const confirm = add('person-confirm', { open: false });
  confirm.showModal = function () { this.open = true; };
  confirm.close = function () { if (this.open) { this.open = false; this.fire('close'); } };
  for (const id of ['person-confirm-title', 'person-confirm-text', 'person-confirm-cancel', 'person-confirm-go']) { add(id); }
  add('person-confirm-error', { hidden: true });
  body.appendChild(confirm);

  const docListeners = [];
  const created = [];
  // Quick 261209-m8f: dispatched events are kept, so a test reads the Edit profile event.
  const events = [];
  const document = {
    readyState: 'complete',
    body,
    documentElement: root,
    getElementById: (id) => els[id] || null,
    createElement: (tag) => { const n = fakeEl('', { tagName: String(tag).toUpperCase() }); created.push(n); return n; },
    createTextNode: (text) => ({ nodeType: 3, textContent: text }),
    addEventListener(type, fn, capture) { docListeners.push({ type, fn, capture }); },
    dispatchEvent(evt) { events.push(evt); return true; },
    removeEventListener(type, fn) {
      const at = docListeners.findIndex((l) => l.type === type && l.fn === fn);
      if (at >= 0) { docListeners.splice(at, 1); }
    },
    get activeElement() { return state.active; }
  };

  // The fake matchMedia answers (min-width: 900px) from the width, and keeps
  // the change listeners so a test can cross the breakpoint.
  // The timers are kept, so a test can end the slide with settle().
  const queries = [];
  const media = { width };
  const timers = [];
  let nextTimer = 1;
  const window = {
    setTimeout(fn, ms) { const id = nextTimer++; timers.push({ id, fn, ms }); return id; },
    clearTimeout(id) { const at = timers.findIndex((x) => x.id === id); if (at >= 0) { timers.splice(at, 1); } },
    location: { reload() {} }
  };
  if (width !== null) {
    window.matchMedia = (q) => {
      const m = /\(min-width:\s*(\d+)px\)/.exec(q);
      const motion = /prefers-reduced-motion:\s*reduce/.test(q);
      const mq = {
        media: q,
        get matches() { return motion ? reduce : (m ? media.width >= Number(m[1]) : false); },
        listeners: [],
        addEventListener(type, fn) { if (type === 'change') { this.listeners.push(fn); } },
        removeEventListener(type, fn) { this.listeners = this.listeners.filter((f) => f !== fn); },
        addListener(fn) { this.listeners.push(fn); },
        removeListener(fn) { this.listeners = this.listeners.filter((f) => f !== fn); }
      };
      queries.push(mq);
      return mq;
    };
  }
  const fetch = () => Promise.resolve({ status: 204, ok: true, json: () => Promise.reject(new Error('no body')) });
  const navigator = { onLine: true };
  class CustomEvent {
    constructor(type, init = {}) { this.type = type; this.detail = init.detail; }
  }
  const sandbox = vm.createContext({ document, window, fetch, navigator, CustomEvent, Promise, JSON, encodeURIComponent, isFinite, Math, Number, parseInt });
  vm.runInContext(source, sandbox, { filename: 'person.js' });
  window.PinalertPerson.init();

  // click sends a click with detail 0, as Enter or Space on a button does; tap
  // sends detail 1, as a finger or a mouse does.
  const click = (node, extra = {}) => {
    // The document hears clicks in the capture phase first, as a browser does.
    docListeners.filter((l) => l.type === 'click' && l.capture === true).forEach((l) => l.fn({ target: node, ...extra }));
    node.fire('click', { target: node, ...extra });
  };
  const tap = (node) => click(node, { detail: 1 });
  // slideTimers are the short timers that end the slide; the request timeout
  // is far longer and is never run here.
  const slideTimers = () => timers.filter((x) => x.ms <= 1000);
  const settle = () => {
    for (const x of slideTimers()) {
      window.clearTimeout(x.id);
      x.fn();
    }
  };
  const key = (node, k, extra = {}) => {
    const e = { key: k, prevented: false, preventDefault() { this.prevented = true; }, ...extra };
    node.fire('keydown', e);
    return e;
  };
  const resize = (w) => {
    media.width = w;
    queries.forEach((q) => q.listeners.forEach((fn) => fn({ matches: q.matches, media: q.media })));
  };
  const dim = () => created.find((n) => String(n.className).includes('person-sheet-dim')) || null;
  return { els, body, root, wrap, menu, more, click, tap, key, resize, dim, sinks, state, settle, slideTimers, navigator, events };
}

// isSheet says the menu is open as the phone sheet: at the body level, marked,
// beside a shown dim layer, with the page scroll locked.
function assertSheetOpen(m) {
  assert.equal(m.menu.hidden, false, 'the menu is shown');
  assert.equal(m.menu.parentNode, m.body, 'the sheet sits at the body level, outside every scroller');
  assert.equal(m.menu.getAttribute('data-sheet'), 'true');
  assert.ok(m.dim(), 'a dim layer is made');
  assert.equal(m.dim().parentNode, m.body, 'the dim layer sits at the body level');
  assert.equal(m.dim().hidden, false, 'the dim layer shows');
  assert.ok(m.body.children.indexOf(m.dim()) < m.body.children.indexOf(m.menu), 'the sheet is drawn over the dim layer');
  assert.equal(m.root.getAttribute('data-person-sheet'), 'true', 'the page behind stops scrolling');
  assert.equal(m.els['person-more-cancel'].hidden, false, 'Cancel shows on the phone');
  assert.equal(m.more.getAttribute('aria-expanded'), 'true');
  // Quick 261202-shs: the slide up has started, and the sheet can take focus.
  assert.equal(m.menu.getAttribute('data-sheet-away'), null, 'the sheet slides in');
  assert.equal(m.dim().getAttribute('data-sheet-away'), null, 'the dim layer fades in');
  assert.equal(m.menu.getAttribute('tabindex'), '-1', 'the sheet itself can hold focus');
}

// assertClosedHome first lets the slide down end (quick 261202-shs).
function assertClosedHome(m) {
  m.settle();
  assert.equal(m.menu.hidden, true, 'the menu is hidden');
  assert.equal(m.menu.getAttribute('tabindex'), null, 'the popover takes no tabindex');
  assert.equal(m.menu.getAttribute('data-sheet-away'), null);
  assert.equal(m.menu.parentNode, m.wrap, 'the menu is back beside More');
  assert.equal(m.wrap.children.indexOf(m.menu), m.wrap.children.indexOf(m.more) + 1, 'right after More');
  assert.equal(m.menu.getAttribute('data-sheet'), null);
  assert.equal(m.root.getAttribute('data-person-sheet'), null, 'the page scrolls again');
  assert.equal(m.els['person-more-cancel'].hidden, true, 'Cancel is hidden again');
  if (m.dim()) { assert.equal(m.dim().hidden, true, 'the dim layer is hidden'); }
  assert.equal(m.more.getAttribute('aria-expanded'), 'false');
}

test('phone: More opens a bottom sheet at the body level, and Escape closes it and focuses More', () => {
  const m = load({ width: 390 });
  m.click(m.more);
  assertSheetOpen(m);
  assert.equal(m.els['person-mute-item'].focused, 1, 'a keyboard open (Enter, detail 0) puts focus on the first item');
  m.key(m.menu, 'ArrowDown');
  m.key(m.menu, 'ArrowDown');
  m.key(m.menu, 'ArrowDown');
  assert.equal(m.state.active, m.els['person-more-cancel'], 'the arrows reach Cancel on the phone');
  const esc = m.key(m.menu, 'Escape');
  assert.equal(esc.prevented, true);
  assertClosedHome(m);
  assert.equal(m.more.focused, 1, 'Escape returns focus to More');
});

test('phone: Cancel closes the sheet and focuses More, sending nothing', () => {
  const m = load({ width: 375 });
  m.click(m.more);
  assertSheetOpen(m);
  m.click(m.els['person-more-cancel']);
  assertClosedHome(m);
  assert.equal(m.more.focused, 1, 'Cancel returns focus to More');
  assert.equal(m.els['person-confirm'].open, false, 'no box opens');
});

test('phone: Enter on Cancel closes the sheet and focuses More', () => {
  const m = load({ width: 375 });
  m.click(m.more);
  m.els['person-more-cancel'].focus();
  m.key(m.menu, 'Enter');
  assertClosedHome(m);
  assert.equal(m.more.focused, 1);
});

test('phone: a tap on the dim layer closes the sheet and focuses More', () => {
  const m = load({ width: 320 });
  m.click(m.more);
  assertSheetOpen(m);
  m.click(m.dim());
  assertClosedHome(m);
  assert.equal(m.more.focused, 1, 'focus is not lost to the page');
  assert.ok(m.dim().listeners.some((l) => l.type === 'click'),
    'the dim layer has its own click handler, so iPhone Safari sends the tap');
});

test('phone: Tab closes the sheet and keeps focus on More', () => {
  const m = load({ width: 390 });
  m.click(m.more);
  const tab = m.key(m.menu, 'Tab');
  assert.equal(tab.prevented, true, 'focus does not run to the end of the page');
  assertClosedHome(m);
  assert.equal(m.more.focused, 1);
});

test('phone: Block from the sheet closes it first and opens the same confirm box', () => {
  const m = load({ width: 390 });
  m.click(m.more);
  m.click(m.els['person-block']);
  assertClosedHome(m);
  assert.equal(m.els['person-confirm'].open, true, 'the Block box opens as before');
  assert.equal(m.els['person-confirm-go'].textContent, 'Block');
});

test('phone: opening twice and closing twice leaves one dim layer and the menu home', () => {
  const m = load({ width: 390 });
  m.click(m.more);
  m.key(m.menu, 'Escape');
  m.click(m.more);
  m.key(m.menu, 'Escape');
  assertClosedHome(m);
  assert.equal(m.body.children.filter((c) => String(c.className).includes('person-sheet-dim')).length, 1);
});

test('crossing 900px while the sheet is open closes it and focuses More', () => {
  const m = load({ width: 390 });
  m.click(m.more);
  assertSheetOpen(m);
  m.resize(1280);
  assertClosedHome(m);
  assert.equal(m.more.focused, 1);
});

test('phone: a tap opens the sheet with focus on the sheet itself, so no ring shows on Mute', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  assertSheetOpen(m);
  assert.equal(m.els['person-mute-item'].focused, 0, 'Mute does not take focus on a tap');
  assert.equal(m.state.active, m.menu, 'focus is inside the sheet for a screen reader');
  m.key(m.menu, 'ArrowDown');
  assert.equal(m.state.active, m.els['person-mute-item'], 'the arrows still reach the first item');
  m.key(m.menu, 'Escape');
  assertClosedHome(m);
});

test('phone: ArrowDown on More opens the sheet with focus on Mute', () => {
  const m = load({ width: 390 });
  m.key(m.more, 'ArrowDown');
  assertSheetOpen(m);
  assert.equal(m.state.active, m.els['person-mute-item']);
});

test('phone: a close slides the sheet down first, then puts it home', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.tap(m.dim());
  assert.equal(m.more.getAttribute('aria-expanded'), 'false', 'closed at once for a screen reader');
  assert.equal(m.more.focused, 1, 'focus goes back to More at once');
  assert.equal(m.menu.hidden, false, 'still drawn while it slides');
  assert.equal(m.menu.parentNode, m.body);
  assert.equal(m.menu.getAttribute('data-sheet-away'), 'true', 'the sheet slides down');
  assert.equal(m.dim().getAttribute('data-sheet-away'), 'true', 'the dim layer fades out');
  assert.equal(m.root.getAttribute('data-person-sheet'), 'true', 'the page stays still during the slide');
  const slide = m.slideTimers();
  assert.equal(slide.length, 1, 'one timer ends the slide');
  assert.ok(slide[0].ms >= 200 && slide[0].ms <= 300, 'the slide is about 240ms: ' + slide[0].ms);
  m.tap(m.els['person-block']);
  assert.equal(m.els['person-confirm'].open, false, 'an item tapped during the slide does nothing');
  assertClosedHome(m);
});

test('phone: More tapped during the slide down ends it and opens the sheet again', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.key(m.menu, 'Escape');
  m.tap(m.more);
  assertSheetOpen(m);
  assert.equal(m.slideTimers().length, 0, 'the old slide timer is gone');
  assert.equal(m.body.children.filter((c) => String(c.className).includes('person-sheet-dim')).length, 1);
});

test('phone: with reduced motion the sheet closes at once', () => {
  const m = load({ width: 390, reduce: true });
  m.tap(m.more);
  assertSheetOpen(m);
  m.key(m.menu, 'Escape');
  assert.equal(m.slideTimers().length, 0, 'no slide to wait for');
  assert.equal(m.menu.hidden, true, 'hidden at once');
  assert.equal(m.menu.parentNode, m.wrap, 'home at once');
  assertClosedHome(m);
});

test('laptop: a tap on More still puts focus on the first item, with no tabindex', () => {
  const m = load({ width: 1280 });
  m.tap(m.more);
  assert.equal(m.state.active, m.els['person-mute-item']);
  assert.equal(m.menu.getAttribute('tabindex'), null);
  assert.equal(m.menu.getAttribute('data-sheet-away'), null);
});

test('laptop: More opens the small popover beside the button, with no sheet and no Cancel', () => {
  const m = load({ width: 1280 });
  m.click(m.more);
  assert.equal(m.menu.hidden, false);
  assert.equal(m.menu.parentNode, m.wrap, 'the popover stays anchored to More');
  assert.equal(m.menu.getAttribute('data-sheet'), null);
  assert.equal(m.root.getAttribute('data-person-sheet'), null, 'the page still scrolls');
  assert.equal(m.els['person-more-cancel'].hidden, true, 'no Cancel row on the laptop');
  assert.equal(Boolean(m.dim() && m.dim().hidden === false), false, 'no dim layer');
  m.key(m.menu, 'End');
  assert.equal(m.state.active, m.els['person-block'], 'End lands on Block, not on a hidden Cancel');
  m.key(m.menu, 'ArrowDown');
  assert.equal(m.state.active, m.els['person-mute-item'], 'the arrows wrap past the hidden Cancel');
  const tab = m.key(m.menu, 'Tab');
  assert.equal(tab.prevented, false, 'Tab moves on as before on the laptop');
  assert.equal(m.menu.hidden, true);
  m.click(m.more);
  m.key(m.menu, 'Escape');
  assert.equal(m.more.focused, 1, 'Escape returns focus to More');
});

test('no matchMedia counts as the laptop', () => {
  const m = load({ width: null });
  m.click(m.more);
  assert.equal(m.menu.parentNode, m.wrap);
  assert.equal(m.els['person-more-cancel'].hidden, true);
  assert.equal(m.root.getAttribute('data-person-sheet'), null);
  assert.deepEqual(m.sinks, []);
});

// Review fix (quick 261202-shs): on iPhone a script focus after a tap matched
// :focus-visible and drew a ring on More. A tap open or close asks for no ring
// ({ focusVisible: false }); a keyboard open or close keeps the plain ring.
// The options come from the sandbox realm, so the checks copy them first.
const NO_RING = { focusVisible: false };

test('phone: a tap open asks for no ring on the sheet', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  assert.deepEqual({ ...m.menu.focusOpts }, NO_RING);
});

test('phone: a tapped Cancel and a tapped dim put focus on More with no ring', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.tap(m.els['person-more-cancel']);
  assert.equal(m.more.focused, 1);
  assert.deepEqual({ ...m.more.focusOpts }, NO_RING, 'Cancel tap');
  m.settle();
  m.tap(m.more);
  m.click(m.dim());
  assert.equal(m.more.focused, 2);
  assert.deepEqual({ ...m.more.focusOpts }, NO_RING, 'a dim tap, even with no detail');
  assertClosedHome(m);
});

test('phone: Escape, Tab, Enter on Cancel and ArrowDown keep the keyboard ring', () => {
  const m = load({ width: 390 });
  m.key(m.more, 'ArrowDown');
  assert.equal(m.els['person-mute-item'].focusOpts, undefined, 'ArrowDown open');
  m.key(m.menu, 'Escape');
  assert.equal(m.more.focusOpts, undefined, 'Escape');
  m.settle();
  m.tap(m.more);
  m.key(m.menu, 'Tab');
  assert.equal(m.more.focusOpts, undefined, 'Tab, even after a tap open');
  m.settle();
  m.click(m.more);
  m.els['person-more-cancel'].focus();
  m.key(m.menu, 'Enter');
  assert.equal(m.more.focusOpts, undefined, 'Enter on Cancel');
  assertClosedHome(m);
});

test('phone: a tapped Mute ends with focus on More and no ring', async () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.tap(m.els['person-mute-item']);
  for (let i = 0; i < 5; i++) { await new Promise((r) => setImmediate(r)); }
  assert.ok(m.more.focused >= 1, 'focus goes back to More');
  assert.deepEqual({ ...m.more.focusOpts }, NO_RING);
});

test('phone: a failed Mute by tap also puts focus on More with no ring', async () => {
  const m = load({ width: 390 });
  m.navigator.onLine = false;
  m.tap(m.more);
  m.tap(m.els['person-mute-item']);
  await Promise.resolve();
  assert.equal(m.more.focused, 1);
  assert.deepEqual({ ...m.more.focusOpts }, NO_RING);
});

test('phone: Enter on Mute keeps the keyboard ring on More', async () => {
  const m = load({ width: 390 });
  m.key(m.more, 'ArrowDown');
  m.key(m.menu, 'Enter');
  for (let i = 0; i < 5; i++) { await new Promise((r) => setImmediate(r)); }
  assert.ok(m.more.focused >= 1);
  assert.equal(m.more.focusOpts, undefined);
});

test('phone: the sheet is inert while it slides down, and not after', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  assert.equal(m.menu.getAttribute('inert'), null, 'open: not inert');
  m.tap(m.dim());
  assert.equal(m.menu.getAttribute('inert'), '', 'sliding down: inert');
  m.settle();
  assert.equal(m.menu.getAttribute('inert'), null, 'home: not inert');
  m.tap(m.more);
  m.key(m.menu, 'Escape');
  m.tap(m.more);
  assert.equal(m.menu.getAttribute('inert'), null, 'reopened during the slide: not inert');
});

test('the menu has a passive touchstart listener, so iPhone Safari paints the press fill', () => {
  const m = load({ width: 390 });
  assert.ok(m.menu.listeners.some((l) => l.type === 'touchstart'));
});

test('phone: Block by tap, then a tapped box Cancel puts focus on More with no ring', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.tap(m.els['person-block']);
  assert.equal(m.els['person-confirm'].open, true);
  m.tap(m.els['person-confirm-cancel']);
  assert.equal(m.els['person-confirm'].open, false);
  assert.equal(m.more.focused, 1);
  assert.deepEqual({ ...m.more.focusOpts }, NO_RING);
});

test('phone: Escape or Enter on the box Cancel keeps the keyboard ring on More', () => {
  const m = load({ width: 390 });
  m.tap(m.more);
  m.tap(m.els['person-block']);
  m.els['person-confirm'].fire('cancel', { preventDefault() {} });
  m.els['person-confirm'].close();
  assert.equal(m.more.focusOpts, undefined, 'Escape');
  m.settle();
  m.tap(m.more);
  m.tap(m.els['person-block']);
  m.click(m.els['person-confirm-cancel']);
  assert.equal(m.more.focusOpts, undefined, 'Enter on the box Cancel');
});

test('phone: Block chosen by Enter keeps the ring on More after a tapped box Cancel', () => {
  const m = load({ width: 390 });
  m.key(m.more, 'ArrowDown');
  m.key(m.menu, 'End');
  m.key(m.menu, 'ArrowUp');
  assert.equal(m.state.active, m.els['person-block']);
  m.key(m.menu, 'Enter');
  m.tap(m.els['person-confirm-cancel']);
  assert.equal(m.more.focusOpts, undefined);
});

test('laptop: focus moves stay plain, with no options', () => {
  const m = load({ width: 1280 });
  m.tap(m.more);
  assert.equal(m.els['person-mute-item'].focusOpts, undefined);
  m.key(m.menu, 'Escape');
  assert.equal(m.more.focusOpts, undefined);
  assert.equal(m.menu.getAttribute('inert'), null);
});

test('the template draws More as a small icon button and each item as an icon and one word', () => {
  const more = /<button[^>]*id="person-more"[^>]*>[\s\S]*?<\/button>/.exec(template);
  assert.ok(more, 'the More button is drawn');
  const b = more[0];
  for (const want of ['aria-label="More"', 'title="More"', 'aria-haspopup="menu"', 'aria-expanded="false"',
    'aria-controls="person-more-menu"', 'class="person-more__icon" aria-hidden="true"']) {
    assert.ok(b.includes(want), 'More carries ' + want);
  }
  assert.equal(/>\s*More\s*</.test(b), false, 'no visible More word');
  assert.equal(b.includes('chevron'), false, 'no chevron');
  assert.equal(b.includes('class="btn'), false, 'not a words button');
  assert.ok(template.includes('<div class="person-more-wrap">'), 'a wrapper anchors the popover to More');
  assert.ok(template.includes('>Remove<span class="visually-hidden"> follower</span></button>'),
    'Remove is the one visible word and the name stays Remove follower');
  assert.ok(/<button type="button" id="person-more-cancel" class="person-menu__item person-menu__cancel" role="menuitem" hidden>Cancel<\/button>/.test(template),
    'Cancel is drawn hidden; the script shows it on the phone');
  assert.ok(template.includes('id="person-block" class="person-menu__item person-menu__item--block" role="menuitem">Block</button>'));
});

// ---- Amended 2026-12-09 (quick 261209-m8f, owner: "yes"): Edit profile in More ----

const editEvents = (m) => m.events.filter((e) => e.type === 'pinalert:edit-profile');

test('own page, laptop: Enter on More opens the menu on Edit profile, and Enter on it sends one event at once', () => {
  const m = load({ width: 1280, self: true });
  m.click(m.more);
  assert.equal(m.menu.hidden, false);
  assert.equal(m.state.active, m.els['person-edit-item'], 'focus lands on Edit profile');
  assert.equal(m.els['person-follow'], undefined, 'no Follow on your own page');
  assert.equal(m.els['person-bell'], undefined, 'no bell on your own page');
  m.key(m.menu, 'Enter');
  assert.equal(m.menu.hidden, true, 'the menu is hidden');
  assert.equal(editEvents(m).length, 1, 'exactly one event, at once');
  assert.equal(editEvents(m)[0].detail.byPointer, false);
});

test('own page, phone: a tapped Edit profile sends the event only after the slide ends', () => {
  const m = load({ width: 390, self: true });
  m.tap(m.more);
  m.tap(m.els['person-edit-item']);
  assert.equal(editEvents(m).length, 0, 'no event while the sheet slides down');
  m.settle();
  assert.equal(editEvents(m).length, 1, 'one event once it has settled');
  assert.equal(editEvents(m)[0].detail.byPointer, true);
  assert.equal(m.menu.hidden, true);
  assert.equal(m.menu.parentNode, m.wrap, 'the menu is home');
  assert.equal(m.root.getAttribute('data-person-sheet'), null, 'the page scrolls again');
});

test('own page, phone with reduced motion: the event is sent at once', () => {
  const m = load({ width: 390, self: true, reduce: true });
  m.tap(m.more);
  m.tap(m.els['person-edit-item']);
  assert.equal(editEvents(m).length, 1);
  assert.equal(editEvents(m)[0].detail.byPointer, true);
});

test('own page, phone: More tapped during the slide drops the pending Edit profile', () => {
  const m = load({ width: 390, self: true });
  m.tap(m.more);
  m.tap(m.els['person-edit-item']);
  m.tap(m.more);
  m.settle();
  assert.equal(editEvents(m).length, 0, 'the panel is not asked to open');
  assert.equal(m.menu.hidden, false, 'the sheet is open again');
  assert.equal(m.more.getAttribute('aria-expanded'), 'true');
});

test('own page, phone: Cancel is the second item and sends nothing', () => {
  const m = load({ width: 390, self: true });
  m.click(m.more);
  m.key(m.menu, 'ArrowDown');
  assert.equal(m.state.active, m.els['person-more-cancel']);
  m.tap(m.els['person-more-cancel']);
  m.settle();
  assert.equal(editEvents(m).length, 0);
});

test("another person's page: no Edit profile event, Mute still sends its call and Block still asks first", () => {
  const m = load({ width: 1280 });
  assert.equal(m.els['person-edit-item'], undefined, 'no Edit profile item');
  m.click(m.more);
  m.key(m.menu, 'End');
  m.key(m.menu, 'Enter');
  assert.equal(m.els['person-confirm'].open, true, 'Block asks first');
  assert.equal(editEvents(m).length, 0);
});

test('the template: the own page branch of the menu holds Edit profile then Cancel, the other branch Mute, Remove, Block then Cancel', () => {
  const start = template.indexOf('id="person-more-menu"');
  assert.ok(start > 0, 'the menu is drawn');
  const end = template.indexOf('</div>', start);
  const menuSrc = template.slice(start, end);
  const ifAt = menuSrc.indexOf('{{if not .Profile.IsSelf}}');
  const elseAt = menuSrc.lastIndexOf('{{else}}');
  const endAt = menuSrc.indexOf('{{end}}', elseAt);
  assert.ok(ifAt > 0 && elseAt > ifAt && endAt > elseAt, 'the menu has an own page branch');
  const other = menuSrc.slice(ifAt, elseAt);
  const own = menuSrc.slice(elseAt, endAt);
  const items = (src) => (src.match(/<button[^>]*role="menuitem"/g) || []).length;
  assert.equal(items(own), 1, 'the own page branch holds one item');
  assert.ok(own.includes('<button type="button" id="person-edit-item" class="person-menu__item person-menu__item--edit" role="menuitem">Edit profile</button>'));
  assert.ok(other.indexOf('id="person-mute-item"') < other.indexOf('id="person-remove-follower"') &&
    other.indexOf('id="person-remove-follower"') < other.indexOf('id="person-block"'), 'Mute, Remove follower, Block in order');
  assert.equal(items(other), 3);
  assert.equal(own.includes('person-mute-item') || own.includes('person-block') || own.includes('person-remove-follower'), false, 'nothing of the other items on your own page');
  assert.ok(menuSrc.indexOf('id="person-more-cancel"') > endAt, 'Cancel follows the branches');
  assert.equal((template.match(/id="person-more"/g) || []).length, 1, 'one More button');
  assert.equal((template.match(/id="person-more-cancel"/g) || []).length, 1, 'one Cancel');
});
