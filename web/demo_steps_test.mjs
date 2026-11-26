// demo_steps_test.mjs - runs the real web/static/js/demo.js in a Node sandbox and
// checks the Demo's step line (quick 261126-x3r, owner 2026-11-26: "the demo
// should guide us on what to do"):
//
//   - the line walks Step 1, Step 2, Step 3 and "That's it." from the real post
//     event and the server's own feed fields (is_own_report,
//     confirmed_by_people, your_vote);
//   - a step done out of order counts, a done step stays done, and the fields
//     that are not a vote (a Too far refusal, Mark resolved) do not count;
//   - the text is written only through setText, only when the step changes, on
//     the next tick (after the practice announcement), and never moves focus;
//   - the strip token counts the line; and
//   - a page without the line, and a page that is not the Demo, do nothing.
//
// Run it with: node --test web/demo_steps_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'demo.js'), 'utf8');

const VISIT = 'abcDEF123_-xyzABCDEF12';
const LINES = [
  'Step 1 of 3: Post a practice report',
  'Step 2 of 3: Watch people nearby confirm it',
  'Step 3 of 3: Confirm or dispute a report near you',
  "That's it. Look around, or exit the demo."
];
const SERVER_CONFIRMED = 'server confirmed sentence';

// own and other are feed items in the shape app.js holds in state.
const own = (id, { confirmed = false, vote = null } = {}) => ({
  id, is_own_report: true, confirmed_by_people: confirmed, your_vote: vote,
  trust: { confirmed_sentence: SERVER_CONFIRMED }
});
const other = (id, { vote = null, resolution = null } = {}) => ({
  id, is_own_report: false, confirmed_by_people: true, your_vote: vote, your_resolution: resolution
});

// load builds a page around demo.js. withSteps draws the line (only the Demo's
// Nearby page does); demoPage marks the page as the Demo; stepsHidden is the
// line arriving hidden from the server; search is the address's query.
function load({
  demoPage = true, withSteps = true, stepsHidden = false, reports = [], search = '', visit = VISIT,
  stripHeight = 52, lineHeight = 44, popupOpen = false, chipShown = true
} = {}) {
  const log = { writes: [], focus: [], history: [], timeouts: 0 };
  const timeouts = [];
  const subscribers = [];
  const listeners = [];
  const doc = { activeElement: null };

  const el = (id, extra = {}) => {
    const node = {
      id, hidden: false, textContent: '', height: 0, isConnected: true, shown: true, attrs: {}, children: [],
      own: [],
      get offsetHeight() { return this.hidden ? 0 : this.height; },
      getBoundingClientRect() { return { height: this.hidden ? 0 : this.height }; },
      getClientRects() { return this.hidden || !this.shown ? [] : [{}]; },
      getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; },
      setAttribute(n, v) { this.attrs[n] = String(v); },
      hasAttribute(n) { return Object.hasOwn(this.attrs, n); },
      contains(x) { return x === this || this.children.includes(x); },
      closest(sel) { return sel === 'a[href]' && this.attrs.href !== undefined ? this : (this.parent ? this.parent.closest(sel) : null); },
      addEventListener(type, fn) { this.own.push({ type, fn }); },
      click() { this.own.filter((l) => l.type === 'click').forEach((l) => l.fn({ type: 'click', target: this })); },
      focus() { log.focus.push(this.id); if (this.shown && !this.hidden) { doc.activeElement = this; } }
    };
    return Object.assign(node, extra);
  };

  const body = el('body');
  doc.activeElement = body;
  const strip = el('strip');
  strip.height = stripHeight;
  const shellAttrs = demoPage ? { 'data-demo': '1', 'data-visit': visit } : {};
  const shell = el('app-shell');
  shell.attrs = shellAttrs;
  const status = el('feed-status');
  const box = el('demo-steps');
  const text = el('demo-steps-text');
  const hide = el('demo-steps-hide');
  box.children = [text, hide];
  box.height = lineHeight;
  box.hidden = stepsHidden;
  text.textContent = LINES[0];
  const chipAll = el('chip-all');
  chipAll.shown = chipShown;
  const popupClose = el('popup-close');
  const exit = el('exit-demo');
  const nodes = { 'app-shell': shell, 'feed-status': status };
  if (withSteps) {
    Object.assign(nodes, { 'demo-steps': box, 'demo-steps-text': text, 'demo-steps-hide': hide });
  }
  const select = {
    '.demo-strip': strip,
    '[data-visit]': demoPage ? shell : null,
    '.map-chip[data-category=""]': withSteps ? chipAll : null,
    '.leaflet-popup a.leaflet-popup-close-button': popupOpen ? popupClose : null,
    '.demo-strip__exit': exit
  };
  const rootProps = {};
  Object.assign(doc, {
    readyState: 'complete',
    body,
    documentElement: { style: { setProperty(n, v) { rootProps[n] = v; } } },
    getElementById(id) { return nodes[id] || null; },
    querySelector(sel) { return Object.hasOwn(select, sel) ? select[sel] : null; },
    querySelectorAll() { return []; },
    addEventListener(type, fn, capture) { listeners.push({ type, fn, capture }); }
  });

  const state = { reports };
  const pinalert = {
    state,
    subscribe(fn) {
      subscribers.push(fn);
      return () => { const i = subscribers.indexOf(fn); if (i !== -1) { subscribers.splice(i, 1); } };
    },
    fetchReports() { return Promise.resolve(); },
    setText(node, value) { log.writes.push([node.id, value]); node.textContent = value; },
    showToast() {},
    openReport() {}
  };
  const win = {
    Pinalert: pinalert,
    PinalertMap: { openReport() { return true; } },
    setInterval() { return 1; },
    clearInterval() {},
    setTimeout(fn) { log.timeouts += 1; timeouts.push(fn); return timeouts.length; },
    clearTimeout() {},
    requestAnimationFrame() { return 1; },
    addEventListener() {},
    location: { pathname: '/demo', search, hash: '', replace() {} },
    history: { state: null, replaceState(s, t, target) { log.history.push(target); } }
  };
  const sandbox = {
    window: win, document: doc, ResizeObserver: undefined,
    CustomEvent: class { constructor(type, init) { this.type = type; this.detail = init && init.detail; } }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'demo.js' });
  return {
    win, doc, log, state, subscribers, listeners, rootProps, box, text, hide, status, chipAll, popupClose, exit, body,
    notify() { subscribers.slice().forEach((fn) => fn(state)); },
    flush() { while (timeouts.length) { timeouts.shift()(); } },
    pending() { return timeouts.length; },
    post(rep) {
      listeners.filter((l) => l.type === 'pinalert:report-posted')
        .forEach((l) => l.fn({ type: 'pinalert:report-posted', detail: { report: rep } }));
    },
    stepWrites() { return log.writes.filter((w) => w[0] === 'demo-steps-text').map((w) => w[1]); }
  };
}

// ---- The step order ---------------------------------------------------------

test('steps: a fresh visit keeps Step 1 and writes nothing', () => {
  const m = load();
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[0]);
  assert.deepEqual(m.stepWrites(), []);
  assert.equal(m.subscribers.length, 1, 'the line follows the feed state');
});

test('steps: the post event gives Step 2', () => {
  const m = load();
  m.post(own(7));
  m.flush();
  assert.equal(m.text.textContent, LINES[1]);
  assert.deepEqual(m.stepWrites(), [LINES[1]]);
});

test('steps: the own report reading confirmed_by_people gives Step 3', () => {
  const m = load();
  m.post(own(7));
  m.flush();
  m.state.reports = [own(7, { confirmed: true }), other(1)];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);
});

test('steps: a confirm on another report then gives "That\'s it."', () => {
  const m = load();
  m.post(own(7));
  m.state.reports = [own(7, { confirmed: true })];
  m.notify();
  m.flush();
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  assert.deepEqual(m.stepWrites(), [LINES[2], LINES[3]]);
});

test('steps: a dispute counts the same as a confirm', () => {
  const m = load();
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'dispute' })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
});

test('steps: out of order, a vote first keeps Step 1, the post gives Step 2, Confirmed gives "That\'s it." directly', () => {
  const m = load();
  m.state.reports = [other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[0]);
  assert.deepEqual(m.stepWrites(), []);

  m.post(own(7));
  m.state.reports = [other(1, { vote: 'confirm' }), own(7)];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[1]);

  m.state.reports = [other(1, { vote: 'confirm' }), own(7, { confirmed: true })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  assert.deepEqual(m.stepWrites(), [LINES[1], LINES[3]], 'Step 3 is never shown when the vote was already cast');
});

test('steps: an own report\'s vote, a resolution with no vote and a refused vote do not count', () => {
  const m = load();
  m.state.reports = [
    own(7, { confirmed: true, vote: 'confirm' }),
    other(1, { resolution: 'resolved' }),
    other(2, { vote: null }),
    other(3, { vote: 'something else' })
  ];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);
});

test('steps: a done step stays done when a later state drops the report', () => {
  const m = load();
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  m.state.reports = [];
  m.notify();
  m.state.reports = null;
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  assert.deepEqual(m.stepWrites(), [LINES[3]]);
});

test('steps: back on Nearby within the visit, a first state with a confirmed own report shows Step 3', () => {
  const m = load({ reports: [own(7, { confirmed: true }), other(1)] });
  assert.equal(m.text.textContent, LINES[0], 'nothing is written before the next tick');
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);
});

// ---- How it is written --------------------------------------------------------

test('steps: the text is written through setText, only when the step changes, on the next tick', () => {
  const m = load();
  m.post(own(7));
  assert.deepEqual(m.stepWrites(), [], 'nothing is written in the same tick');
  m.state.reports = [own(7)];
  m.notify();
  m.notify();
  m.flush();
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), [LINES[1]]);
  // An unchanged state asks for no write at all.
  const before = m.log.timeouts;
  m.notify();
  assert.equal(m.log.timeouts, before);
});

test('steps: on the confirmed notify the practice announcement comes before the step text', () => {
  const m = load();
  m.post(own(7));
  m.flush();
  // The step line subscribed at start, the practice watch after the post, so
  // the step subscriber is called first; its write still lands second.
  assert.equal(m.subscribers.length, 2);
  m.state.reports = [own(7, { confirmed: true })];
  m.notify();
  m.flush();
  const order = m.log.writes.map((w) => w[0]);
  const announced = order.indexOf('feed-status');
  const stepped = order.lastIndexOf('demo-steps-text');
  assert.ok(announced !== -1 && stepped > announced, `writes in order ${order}`);
  assert.equal(m.status.textContent, 'Practice report confirmed. ' + SERVER_CONFIRMED);
  assert.equal(m.text.textContent, LINES[2]);
});

test('steps: no step change moves focus', () => {
  const m = load();
  m.post(own(7));
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'dispute' })];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  assert.deepEqual(m.log.focus, []);
  assert.equal(m.doc.activeElement, m.body);
});

// ---- The token and the pages that take no part -----------------------------

test('steps: the token is the strip plus the line', () => {
  const m = load({ stripHeight: 52, lineHeight: 44 });
  assert.equal(m.rootProps['--disclaimer-bar-height'], '96px');
  m.box.height = 64;
  m.win.PinalertDemoStrip.measureStrip();
  assert.equal(m.rootProps['--disclaimer-bar-height'], '116px');
});

test('steps: a page without the line (Demo My activity) subscribes to nothing and writes nothing', () => {
  const m = load({ withSteps: false });
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px', 'the strip alone');
  assert.equal(m.subscribers.length, 0);
  m.post(own(7));
  assert.equal(m.subscribers.length, 1, 'only the practice watch of the post');
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), []);
});

test('steps: a page that is not the Demo does nothing, even with a stray line', () => {
  const m = load({ demoPage: false });
  assert.equal(m.subscribers.length, 0);
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.deepEqual(m.log.writes, []);
  assert.equal(m.text.textContent, LINES[0]);
});

test('steps: the four lines are word for word', () => {
  const m = load();
  assert.deepEqual(Array.from(m.win.PinalertDemoSteps.STEP_LINES), LINES);
});
