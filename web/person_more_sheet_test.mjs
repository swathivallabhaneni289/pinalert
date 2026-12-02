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
function load({ width = 390, followsYou = true } = {}) {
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
      focus() { this.focused += 1; state.active = this; },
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
  const page = add('person-page', { attrs: { 'data-username': 'asha_k', 'data-self': 'false' } });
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
  const row = add('person-actions');
  header.appendChild(row);
  row.appendChild(add('person-follow', { hidden: true }));
  row.appendChild(add('person-unfollow'));
  row.appendChild(add('person-bell', { attrs: { 'aria-pressed': 'false' } }));
  const more = add('person-more', { attrs: { 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-controls': 'person-more-menu' } });
  wrap.appendChild(more);
  const menu = add('person-more-menu', { hidden: true, attrs: { role: 'menu' } });
  wrap.appendChild(menu);
  menu.appendChild(add('person-mute-item', { attrs: { role: 'menuitem', 'data-muted': 'false' }, textContent: 'Mute' }));
  menu.appendChild(add('person-remove-follower', { attrs: { role: 'menuitem' }, hidden: !followsYou }));
  menu.appendChild(add('person-block', { attrs: { role: 'menuitem' } }));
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
  const document = {
    readyState: 'complete',
    body,
    documentElement: root,
    getElementById: (id) => els[id] || null,
    createElement: (tag) => { const n = fakeEl('', { tagName: String(tag).toUpperCase() }); created.push(n); return n; },
    createTextNode: (text) => ({ nodeType: 3, textContent: text }),
    addEventListener(type, fn, capture) { docListeners.push({ type, fn, capture }); },
    removeEventListener(type, fn) {
      const at = docListeners.findIndex((l) => l.type === type && l.fn === fn);
      if (at >= 0) { docListeners.splice(at, 1); }
    },
    get activeElement() { return state.active; }
  };

  // The fake matchMedia answers (min-width: 900px) from the width, and keeps
  // the change listeners so a test can cross the breakpoint.
  const queries = [];
  const media = { width };
  const window = {
    setTimeout: () => 1,
    clearTimeout() {},
    location: { reload() {} }
  };
  if (width !== null) {
    window.matchMedia = (q) => {
      const m = /\(min-width:\s*(\d+)px\)/.exec(q);
      const mq = {
        media: q,
        get matches() { return m ? media.width >= Number(m[1]) : false; },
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
  const sandbox = vm.createContext({ document, window, fetch, navigator, Promise, JSON, encodeURIComponent, isFinite, Math, Number, parseInt });
  vm.runInContext(source, sandbox, { filename: 'person.js' });
  window.PinalertPerson.init();

  const click = (node) => {
    // The document hears clicks in the capture phase first, as a browser does.
    docListeners.filter((l) => l.type === 'click' && l.capture === true).forEach((l) => l.fn({ target: node }));
    node.fire('click', { target: node });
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
  return { els, body, root, wrap, menu, more, click, key, resize, dim, sinks, state };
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
}

function assertClosedHome(m) {
  assert.equal(m.menu.hidden, true, 'the menu is hidden');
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
  assert.equal(m.els['person-mute-item'].focused, 1, 'the first item takes focus');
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
