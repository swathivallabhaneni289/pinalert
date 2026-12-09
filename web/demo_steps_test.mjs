// demo_steps_test.mjs - runs the real web/static/js/demo.js in a Node sandbox and
// checks the Demo's step line (quick 261126-x3r, owner 2026-11-26: "the demo
// should guide us on what to do"):
//
//   - the line walks Step 1, Step 2, Step 3 and the closing line from the real post
//     event and the server's own feed fields (is_own_report,
//     confirmed_by_people, your_vote);
//   - a step done out of order counts, a done step stays done, and the fields
//     that are not a vote (a Too far refusal, Mark resolved) do not count;
//   - the visit's own progress (the page's data-posted, data-confirmed and
//     data-voted, and the feed answer's Demo-Steps header) keeps a done step
//     done after a resolve, a filter or a return to Nearby;
//   - the text is written only through setText, only when the step changes, on
//     the next tick, and never moves focus: at the confirmed moment after the
//     practice announcement, at the post moment just before the practice toast;
//   - the strip token counts the line;
//   - a page without the line, and a page that is not the Demo, do nothing;
//   - Hide steps hides the line for the rest of the visit: the token shrinks,
//     focus moves on only when it was in the line and never falls to the page,
//     and the Demo links that carry the visit carry steps=off; and
//   - a reload starts fresh: the address loses steps and v, and Step 1 shows;
//   - amended 2026-12-09 (quick 261209-2jt): the guided tour hides the line while
//     it plays (setTourPlaying) without that counting as Hide steps, and gives it
//     back with the true step; a reload also loses the tour hand over; and the
//     Watch tour link in the strip is never rewritten.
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
  // Amended 2026-12-09: the closing line the owner asked for (was "That's it.
  // Look around, or exit the demo.").
  "You're ready to help. Create your account and share only what you see."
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
// line arriving hidden from the server; search is the address's query; marks
// are the data-posted, data-confirmed and data-voted the server drew on the line.
function load({
  demoPage = true, withSteps = true, stepsHidden = false, reports = [], search = '', visit = VISIT,
  stripHeight = 52, lineHeight = 44, popupOpen = false, chipShown = true, marks = {}, links = []
} = {}) {
  const log = { writes: [], focus: [], history: [], timeouts: 0, events: [] };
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
  Object.assign(box.attrs, marks);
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
    // 2026-12-09 (quick 261209-2jt): links are the page's <a> elements; the
    // bar link selector of carryVisit matches an opener or the wordmark only.
    querySelectorAll(sel) {
      if (sel === 'a[data-open-report], a.app-topbar__brand') {
        return links.filter((a) => a.hasAttribute('data-open-report') || a.cls === 'app-topbar__brand');
      }
      return [];
    },
    addEventListener(type, fn, capture) { listeners.push({ type, fn, capture }); },
    // 2026-12-09 (quick 261208-wsz plan 03): the events demo.js dispatches.
    dispatchEvent(event) { log.events.push(event.type); return true; }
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
    showToast(message) { log.writes.push(['toast', message]); },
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
  const m0 = {
    win, doc, log, state, subscribers, listeners, rootProps, box, text, hide, status, chipAll, popupClose, exit, body,
    notify() { subscribers.slice().forEach((fn) => fn(state)); },
    flush() { while (timeouts.length) { timeouts.shift()(); } },
    pending() { return timeouts.length; },
    post(rep) {
      listeners.filter((l) => l.type === 'pinalert:report-posted')
        .forEach((l) => l.fn({ type: 'pinalert:report-posted', detail: { report: rep } }));
    },
    stepWrites() { return log.writes.filter((w) => w[0] === 'demo-steps-text').map((w) => w[1]); },
    // link is an <a> with this href holding a span, as the bar links hold an
    // icon; clickLink clicks the span through the document's capture listeners.
    link(href) {
      const a = el('link');
      a.attrs.href = href;
      const span = el('span');
      span.parent = a;
      a.span = span;
      return a;
    },
    clickLink(a) {
      listeners.filter((l) => l.type === 'click').forEach((l) => l.fn({ type: 'click', target: a.span }));
      return a.getAttribute('href');
    },
    pressHide() { m0.hide.click(); },
    // anchor builds an <a> for the page's links option.
    anchor(href, cls = '') {
      const a = el('anchor');
      if (href !== undefined) {
        a.attrs.href = href;
      }
      a.cls = cls;
      return a;
    }
  };
  return m0;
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

test('steps: a confirm on another report then gives the closing line', () => {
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

test('steps: out of order, a vote first keeps Step 1, the post gives Step 2, Confirmed gives the closing line directly', () => {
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

// ---- Hide steps --------------------------------------------------------------

test('hide: the X hides the line and the token goes back to the strip alone', () => {
  const m = load();
  assert.equal(m.rootProps['--disclaimer-bar-height'], '96px');
  m.pressHide();
  assert.equal(m.box.hidden, true);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px');
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), true);
});

test('hide: a later step change writes nothing while the line is hidden', () => {
  const m = load();
  m.pressHide();
  m.post(own(7));
  m.state.reports = [own(7, { confirmed: true }), other(1, { vote: 'confirm' })];
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), []);
});

test('hide: focus moves to All when the X had focus, and stays put when it did not', () => {
  const m = load();
  m.doc.activeElement = m.hide;
  m.pressHide();
  assert.equal(m.doc.activeElement, m.chipAll);
  assert.deepEqual(m.log.focus, ['chip-all']);

  const n = load();
  const elsewhere = n.exit;
  n.doc.activeElement = elsewhere;
  n.pressHide();
  assert.equal(n.doc.activeElement, elsewhere);
  assert.deepEqual(n.log.focus, []);
});

test('hide: with a report open and All not shown, focus goes to the report\'s close, else to Exit demo', () => {
  const m = load({ chipShown: false, popupOpen: true });
  m.doc.activeElement = m.hide;
  m.pressHide();
  assert.equal(m.doc.activeElement, m.popupClose);
  assert.notEqual(m.doc.activeElement, m.body);

  const n = load({ chipShown: false, popupOpen: false });
  n.doc.activeElement = n.hide;
  n.pressHide();
  assert.equal(n.doc.activeElement, n.exit);
  assert.notEqual(n.doc.activeElement, n.body);
});

// ---- Carrying the choice on the visit's links -------------------------------

test('carry: after the X, the Demo links that carry the visit get steps=off before any #', () => {
  const m = load();
  m.pressHide();
  assert.equal(m.clickLink(m.link('/demo?v=' + VISIT)), '/demo?v=' + VISIT + '&steps=off');
  assert.equal(m.clickLink(m.link('/demo/activity?v=' + VISIT + '&from=welcome')),
    '/demo/activity?v=' + VISIT + '&from=welcome&steps=off');
  assert.equal(m.clickLink(m.link('/demo?post=1&v=' + VISIT)), '/demo?post=1&v=' + VISIT + '&steps=off');
  assert.equal(m.clickLink(m.link('/demo/alerts?v=' + VISIT + '#official-list')),
    '/demo/alerts?v=' + VISIT + '&steps=off#official-list');
});

test('carry: links that already say steps, carry no visit, or leave the Demo are left alone', () => {
  const m = load();
  m.pressHide();
  for (const href of ['/demo?v=' + VISIT + '&steps=off', '/demo?v=' + VISIT + '&steps=on', '/demo', '/demo?from=welcome',
    '/login', '/welcome', 'https://example.com/demo?v=' + VISIT, '/demonstration?v=' + VISIT]) {
    assert.equal(m.clickLink(m.link(href)), href);
  }
});

test('carry: before the X no link changes', () => {
  const m = load();
  const href = '/demo/activity?v=' + VISIT;
  assert.equal(m.clickLink(m.link(href)), href);
});

test('carry: a Nearby page whose line arrived hidden carries on clicks at once', () => {
  const m = load({ stepsHidden: true, search: '?v=' + VISIT + '&steps=off' });
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), true);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px', 'a hidden line is not counted');
  assert.equal(m.clickLink(m.link('/demo/activity?v=' + VISIT)), '/demo/activity?v=' + VISIT + '&steps=off');
  m.state.reports = [own(7)];
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), []);
});

test('carry: My activity arriving with steps=off for its own visit carries, read before dropVisit', () => {
  const m = load({ withSteps: false, search: '?v=' + VISIT + '&steps=off' });
  // dropVisit already took both off the address, so the choice was read first.
  assert.deepEqual(m.log.history, ['/demo']);
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), true);
  assert.equal(m.clickLink(m.link('/demo?v=' + VISIT)), '/demo?v=' + VISIT + '&steps=off');
});

test('carry: a different visit, or a steps value other than exactly off, does not carry', () => {
  const searches = [
    '?v=' + 'zzzDEF123_-xyzABCDEF12' + '&steps=off',
    '?v=' + VISIT + '&steps=on',
    '?v=' + VISIT + '&steps=OFF',
    '?v=' + VISIT + '&steps=off2',
    '?steps=off'
  ];
  for (const search of searches) {
    const m = load({ withSteps: false, search });
    assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), false, search);
    const href = '/demo?v=' + VISIT;
    assert.equal(m.clickLink(m.link(href)), href, search);
  }
});

// ---- A reload starts fresh ---------------------------------------------------

test('reload: dropVisit takes steps and v off and keeps from and post', () => {
  const m = load({ search: '?from=welcome&v=' + VISIT + '&steps=off&post=1' });
  assert.deepEqual(m.log.history, ['/demo?from=welcome&post=1']);
});

// Amended 2026-12-09 (quick 261209-2jt): the tour parameter, the guided tour's
// hand over to the next Demo page, goes off the address with v and steps.
test('reload: dropVisit takes the tour hand over off too, and keeps from and post', () => {
  const m = load({ search: '?from=welcome&v=' + VISIT + '&tour=profile&post=1' });
  assert.deepEqual(m.log.history, ['/demo?from=welcome&post=1']);
  const only = load({ search: '?tour=settings' });
  assert.deepEqual(only.log.history, ['/demo']);
});

test('reload: a fresh load with no steps and an empty state shows Step 1', () => {
  const m = load({ search: '?from=welcome' });
  m.notify();
  m.flush();
  assert.equal(m.box.hidden, false);
  assert.equal(m.text.textContent, LINES[0]);
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), false);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '96px');
  assert.deepEqual(m.log.history, [], 'an address without v or steps is left as it is');
});

// ---- The visit's own progress (quick 261126-x3r review) -----------------------

test('visit: the page\'s marks start the flags, so a return to Nearby keeps done steps done', () => {
  // Posted, Mark resolved before Confirmed, the neighbours voted, My activity,
  // then back: the own report is not in the list at all.
  const m = load({ marks: { 'data-posted': '1', 'data-confirmed': '1' } });
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);
  assert.deepEqual(m.stepWrites(), [LINES[2]]);

  const all = load({ marks: { 'data-posted': '1', 'data-confirmed': '1', 'data-voted': '1' } });
  all.flush();
  assert.equal(all.text.textContent, LINES[3]);

  const voted = load({ marks: { 'data-voted': '1' } });
  voted.flush();
  assert.equal(voted.text.textContent, LINES[0], 'a vote alone still asks for the post first');

  const odd = load({ marks: { 'data-posted': 'yes', 'data-confirmed': '' } });
  odd.flush();
  assert.equal(odd.text.textContent, LINES[0], 'only exactly 1 counts');
});

test('visit: the Demo-Steps answer moves Step 2 on when the own report is no longer listed', () => {
  const m = load();
  m.post(own(7));
  m.state.reports = [own(7)];
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[1]);

  // Mark resolved: the report leaves the list, the answer still says posted.
  m.state.reports = [other(1)];
  m.state.demoSteps = 'posted';
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[1]);

  // The neighbours confirm it while it is resolved.
  m.state.demoSteps = 'posted,confirmed';
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);

  // An answer that says less never takes a step back; unknown words count for nothing.
  m.state.demoSteps = '';
  m.notify();
  m.state.demoSteps = undefined;
  m.notify();
  m.state.demoSteps = 'voted-ish, resolved';
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[2]);

  m.state.demoSteps = 'posted, confirmed, voted';
  m.notify();
  m.flush();
  assert.equal(m.text.textContent, LINES[3]);
  assert.deepEqual(m.stepWrites(), [LINES[1], LINES[2], LINES[3]]);
});

test('visit: a Demo-Steps answer on a page without the line writes nothing', () => {
  const m = load({ withSteps: false });
  m.state.demoSteps = 'posted,confirmed,voted';
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), []);
  assert.equal(m.subscribers.length, 0);
});

test('steps: at the post moment the step line is written just before the practice toast', () => {
  const m = load();
  // app.js: the after write refetch is applied and notified, then the post
  // event is sent; demo.js waits a tick before the toast.
  m.state.reports = [own(7)];
  m.notify();
  m.post(own(7));
  m.flush();
  const order = m.log.writes.map((w) => w[0]);
  assert.deepEqual(order, ['demo-steps-text', 'toast'], `writes in order ${order}`);
  assert.equal(m.text.textContent, LINES[1]);
});

// ---- The bell reads its list when the practice report is confirmed -------------
//
// 2026-12-09 (quick 261208-wsz plan 03): the world writes the one reached_live
// row at the moment the report reads confirmed, so demo.js asks the bell to read
// once, with the document event updates.js already listens for.

test('bell: the first time the own report reads confirmed, pinalert:updates-refresh is dispatched once', () => {
  const m = load();
  m.post({ id: 26 });
  m.state.reports = [own(26)];
  m.notify();
  assert.deepEqual(m.log.events, [], 'a posted, unconfirmed report asks nothing');
  m.state.reports = [own(26, { confirmed: true })];
  m.notify();
  assert.deepEqual(m.log.events, ['pinalert:updates-refresh']);
  m.notify();
  m.state.reports = [own(27, { confirmed: true })];
  m.notify();
  assert.deepEqual(m.log.events, ['pinalert:updates-refresh'], 'only once');
});

test('bell: a page that loads already confirmed asks nothing, and one without the line asks nothing', () => {
  const marked = load({ marks: { 'data-confirmed': '1' }, reports: [own(26, { confirmed: true })] });
  marked.notify();
  assert.deepEqual(marked.log.events, []);
  const noLine = load({ withSteps: false });
  noLine.state.reports = [own(26, { confirmed: true })];
  noLine.notify();
  assert.deepEqual(noLine.log.events, []);
});

test('bell: the visit mark in a Demo-Steps answer counts as the first sight too', () => {
  const m = load();
  m.state.demoSteps = 'posted,confirmed';
  m.notify();
  assert.deepEqual(m.log.events, ['pinalert:updates-refresh']);
});

// ---- The guided tour hides and gives back the line (quick 261209-2jt) ----------
//
// 2026-12-09: setTourPlaying(true) hides the line while the tour plays without
// making Hide steps true; setTourPlaying(false) gives it back unless the
// visitor hid it, writes the true step through setText on the next tick, and
// measures the strip again. The tour script also reads the address through
// arrivedParam and pageVisit, exported for it.

test('tour: playing hides the line and shrinks the token, and Hide steps is not set', () => {
  const m = load();
  assert.equal(m.rootProps['--disclaimer-bar-height'], '96px');
  m.win.PinalertDemoSteps.setTourPlaying(true);
  assert.equal(m.box.hidden, true);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px', 'the strip alone');
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), false, 'the tour is not the visitor hiding it');
});

test('tour: a clicked Demo link that carries the visit gets no steps=off from the tour hiding the line', () => {
  const m = load();
  m.win.PinalertDemoSteps.setTourPlaying(true);
  const href = '/demo/activity?v=' + VISIT;
  assert.equal(m.clickLink(m.link(href)), href);
});

test('tour: stopping gives the line back with the true step, written through setText on the next tick', () => {
  const m = load();
  m.win.PinalertDemoSteps.setTourPlaying(true);
  m.post(own(26));
  m.state.reports = [own(26, { confirmed: true })];
  m.notify();
  m.flush();
  assert.deepEqual(m.stepWrites(), [], 'nothing is written while the line is hidden');
  assert.equal(m.text.textContent, LINES[0]);
  m.win.PinalertDemoSteps.setTourPlaying(false);
  assert.equal(m.box.hidden, false);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '96px', 'the token counts the line again');
  assert.deepEqual(m.stepWrites(), [], 'the words come on the next tick');
  m.flush();
  assert.deepEqual(m.stepWrites(), ['Step 3 of 3: Confirm or dispute a report near you']);
  assert.equal(m.log.focus.length, 0, 'never moves focus');
});

test('tour: with nothing done the line comes back reading Step 1', () => {
  const m = load();
  m.win.PinalertDemoSteps.setTourPlaying(true);
  m.win.PinalertDemoSteps.setTourPlaying(false);
  m.flush();
  assert.deepEqual(m.stepWrites(), [LINES[0]]);
  assert.equal(m.text.textContent, LINES[0]);
});

test('tour: a line the visitor hid stays hidden after the tour ends', () => {
  const m = load();
  m.pressHide();
  m.win.PinalertDemoSteps.setTourPlaying(true);
  m.win.PinalertDemoSteps.setTourPlaying(false);
  m.flush();
  assert.equal(m.box.hidden, true);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px');
  assert.deepEqual(m.stepWrites(), []);
  assert.equal(m.win.PinalertDemoSteps.hiddenForVisit(), true);

  const arrivedHidden = load({ stepsHidden: true, search: '?v=' + VISIT + '&steps=off' });
  arrivedHidden.win.PinalertDemoSteps.setTourPlaying(true);
  arrivedHidden.win.PinalertDemoSteps.setTourPlaying(false);
  assert.equal(arrivedHidden.box.hidden, true);
});

test('tour: the same value twice changes nothing', () => {
  const m = load();
  const steps = m.win.PinalertDemoSteps;
  steps.setTourPlaying(false);
  m.flush();
  assert.deepEqual(m.stepWrites(), [], 'false while not playing is a no-op');
  assert.equal(m.box.hidden, false);
  steps.setTourPlaying(true);
  steps.setTourPlaying(true);
  assert.equal(m.box.hidden, true);
  steps.setTourPlaying(false);
  steps.setTourPlaying(false);
  m.flush();
  assert.deepEqual(m.stepWrites(), [LINES[0]], 'one write for the one return');
});

test('tour: a page without the line takes the call without a fault', () => {
  const m = load({ withSteps: false });
  m.win.PinalertDemoSteps.setTourPlaying(true);
  m.win.PinalertDemoSteps.setTourPlaying(false);
  assert.equal(m.rootProps['--disclaimer-bar-height'], '52px');
});

test('tour: arrivedParam and pageVisit are exported for the tour script', () => {
  const m = load({ search: '?from=welcome&v=' + VISIT + '&post=1&empty' });
  const steps = m.win.PinalertDemoSteps;
  assert.equal(steps.arrivedParam('v'), VISIT, 'read after dropVisit took it off the address');
  assert.equal(steps.arrivedParam('from'), 'welcome');
  assert.equal(steps.arrivedParam('post'), '1');
  assert.equal(steps.arrivedParam('empty'), '');
  assert.equal(steps.arrivedParam('report'), null);
  assert.equal(steps.pageVisit(), VISIT);
  const fresh = load();
  assert.equal(fresh.win.PinalertDemoSteps.arrivedParam('v'), null);
  const notDemo = load({ demoPage: false });
  assert.equal(notDemo.win.PinalertDemoSteps.pageVisit(), null);
});

test('tour: carryVisit and carryHidden leave the Watch tour link exactly as the server drew it', () => {
  const tour = (href) => { const a = load().anchor(href, 'demo-strip__tour'); return a; };
  const links = [tour('/demo'), tour('/demo?from=welcome')];
  const opener = (() => { const a = load().anchor('/demo?post=1', ''); a.attrs['data-open-report'] = ''; return a; })();
  const m = load({ links: links.concat([opener]) });
  assert.equal(links[0].getAttribute('href'), '/demo');
  assert.equal(links[1].getAttribute('href'), '/demo?from=welcome');
  assert.equal(opener.getAttribute('href'), '/demo?post=1&v=' + VISIT, 'the opener still carries the visit');
  // After Hide steps a click on it carries nothing either: it names no visit.
  m.pressHide();
  const press = (a) => {
    const inner = m.anchor();
    inner.parent = a;
    m.listeners.filter((l) => l.type === 'click').forEach((l) => l.fn({ type: 'click', target: inner }));
  };
  for (const a of links) {
    const href = a.getAttribute('href');
    press(a);
    assert.equal(a.getAttribute('href'), href);
  }
  // The control: the same press does change a link that carries the visit.
  const carried = m.anchor('/demo/activity?v=' + VISIT);
  press(carried);
  assert.equal(carried.getAttribute('href'), '/demo/activity?v=' + VISIT + '&steps=off');
});
