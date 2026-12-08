// demo_tour_test.mjs - runs the real web/static/js/demo-tour.js in a Node sandbox
// and checks the Demo's guided tour (quick 261209-2jt, 2026-12-09; owner: "maybe
// we just automate it and just show everything around the main important
// features"). Plan 01 covers the engine, steps 1 and 2 and the end:
//
//   - the start rule: a fresh visit on Nearby plays, a visit the address
//     already named, a post or report asked for in the address, and any page
//     that is not the Demo do not, and each says so in the strip;
//   - step 1 presses the real controls in order, each after a steady ring, and
//     types the pinned line one letter at a time;
//   - step 2 waits on the real feed state for the practice report to read
//     confirmed, holds, never waits past its cap;
//   - Stop at any moment clears every timer and leaves every page part alone;
//   - with Reduce motion nothing is pressed until Next is pressed and the line
//     is written in one go;
//   - Tab stays on the bar's buttons while it plays;
//   - the script holds no request API, storage or cookie (the sandbox defines
//     none), and a replay starts a fresh run.
//
// Run it with: node --test web/demo_tour_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'demo-tour.js'), 'utf8');

const VISIT = 'abcDEF123_-xyzABCDEF12';
const OTHER_VISIT = 'ZYXwvu987_-zyxZYXWVU98';
const LINE = 'Water is knee deep on our street.';
const OPEN = '.leaflet-popup[data-popup-open="true"]';
const RING = 'demo-tour-ring';
const CAPTIONS = [
  'Post a report', 'Neighbours confirm it', 'Confirm a report nearby', 'Too far to vote',
  'History and comments', 'Mark resolved', 'Your updates', 'Official alerts', 'Your profile', 'Settings',
  'My activity', 'Now try it yourself'
];

// load builds a page around demo-tour.js. params is the address the page
// arrived with (name to value); visit is the page's own data-visit; demoPage and
// nearby say what kind of page it is; reduced is the Reduce motion setting.
// The sandbox defines no request API and no storage at all.
function load({
  params = {}, visit = VISIT, demoPage = true, nearby = true, reduced = false, rows = true, steps = true,
  openerShown = true, postMode = 'now', reportId = 26, withResizeObserver = true
} = {}) {
  const log = {
    rings: [], clicks: [], inputs: [], scrolls: [], focus: [], violations: [], tourPlaying: [], errors: [],
    docAdds: [], winAdds: [], stopPropagation: 0
  };
  const all = [];
  const timers = [];
  let nextTimer = 1;
  let now = 0;
  const docListeners = [];
  const winListeners = [];
  const select = {};
  const rootProps = {};
  const rootAttrs = {};

  class FakeEvent {
    constructor(type, init) { this.type = type; this.bubbles = !!(init && init.bubbles); }
  }

  const doc = { activeElement: null };

  class El {
    constructor(tag, id = '') {
      this.tag = tag;
      this.id = id;
      this.hidden = false;
      this.shown = true;
      this.textContent = '';
      this.value = '';
      this.className = '';
      this.attrs = {};
      this.children = [];
      this.parentNode = null;
      this.own = [];
      this.rect = { top: 100, bottom: 140, left: 10, right: 200, height: 40 };
      this.inert = false;
      this.onClick = null;
      this.classes = new Set();
      const self = this;
      this.classList = {
        add(c) {
          if (c === RING) {
            const other = all.find((x) => x !== self && x.classes.has(RING));
            if (other) { log.violations.push(`ring set on ${self.id || self.tag} while ${other.id || other.tag} still has it`); }
            log.rings.push(['add', self.id || self.tag]);
          }
          self.classes.add(c);
        },
        remove(c) {
          if (c === RING && self.classes.has(RING)) { log.rings.push(['remove', self.id || self.tag]); }
          self.classes.delete(c);
        },
        contains(c) { return self.classes.has(c); }
      };
      all.push(this);
    }
    get isConnected() { let n = this; while (n) { if (n === body) { return true; } n = n.parentNode; } return false; }
    getClientRects() { return this.hidden || !this.shown ? [] : [{}]; }
    getBoundingClientRect() { return this.rect; }
    setAttribute(n, v) { this.attrs[n] = String(v); }
    getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
    removeAttribute(n) { delete this.attrs[n]; }
    appendChild(c) { c.parentNode = this; this.children.push(c); return c; }
    removeChild(c) { this.children = this.children.filter((x) => x !== c); c.parentNode = null; }
    remove() {
      if (this.parentNode) { this.parentNode.removeChild(this); }
      if (doc.activeElement && (doc.activeElement === this || this.contains(doc.activeElement))) { doc.activeElement = body; }
    }
    contains(x) { return x === this || this.children.some((c) => c.contains(x)); }
    closest(sel) {
      if (sel !== '[inert]') { return null; }
      let n = this;
      while (n) { if (n.inert) { return n; } n = n.parentNode; }
      return null;
    }
    addEventListener(type, fn) { this.own.push({ type, fn }); }
    removeEventListener(type, fn) { this.own = this.own.filter((l) => !(l.type === type && l.fn === fn)); }
    click() {
      log.clicks.push(this.id || this.tag);
      const event = {
        type: 'click', target: this, cancelBubble: false,
        stopPropagation() { this.cancelBubble = true; log.stopPropagation += 1; }
      };
      if (this.onClick) { this.onClick(event); }
      this.own.filter((l) => l.type === 'click').forEach((l) => l.fn(event));
      if (!event.cancelBubble) {
        docListeners.filter((l) => l.type === 'click').forEach((l) => l.fn(event));
      }
    }
    dispatchEvent(ev) {
      if (ev.type === 'input') { log.inputs.push({ value: this.value, bubbles: ev.bubbles }); }
      return true;
    }
    scrollIntoView(opts) { log.scrolls.push({ id: this.id || this.tag, opts }); }
    focus() { log.focus.push(this.id || this.tag); if (!this.hidden && this.shown) { doc.activeElement = this; } }
  }

  const body = new El('body');
  doc.activeElement = body;
  const root = new El('html');
  root.style = {
    setProperty(n, v) { rootProps[n] = v; },
    removeProperty(n) { delete rootProps[n]; }
  };
  root.setAttribute = (n, v) => { rootAttrs[n] = String(v); };
  root.removeAttribute = (n) => { delete rootAttrs[n]; };
  root.clientHeight = 800;
  root.clientWidth = 390;

  // The page.
  const mk = (tag, id, extra = {}) => { const e = new El(tag, id); Object.assign(e, extra); body.appendChild(e); return e; };
  const shell = mk('div', 'app-shell');
  if (demoPage) { shell.attrs['data-demo'] = '1'; shell.attrs['data-visit'] = visit; }
  const list = nearby ? mk('ol', 'report-list') : null;
  const row = mk('li', 'row-1');
  select['#report-list li.report-row[data-report-id]'] = rows ? [row] : [];
  const modal = mk('div', 'report-modal', { hidden: true });
  const title = mk('h2', 'modal-title');
  const laptopOpener = mk('a', 'open-laptop', { shown: !openerShown });
  const phoneOpener = mk('a', 'open-phone', { shown: openerShown });
  select['[data-open-report]'] = [laptopOpener, phoneOpener];
  laptopOpener.onClick = () => { modal.hidden = false; };
  phoneOpener.onClick = () => { modal.hidden = false; };
  const tile = mk('button', 'tile-flood');
  tile.attrs['aria-checked'] = 'false';
  tile.onClick = () => { tile.attrs['aria-checked'] = 'true'; };
  select['#report-modal .category-tile[data-category="flood"]'] = [tile];
  const description = mk('textarea', 'description');
  select['#report-modal #description'] = [description];
  const card = mk('div', 'trust-card', { shown: true });
  const submit = mk('button', 'submit-report');
  select['#report-modal #submit-report'] = [submit];
  const link = mk('a', 'watch-tour', { hidden: true });
  link.attrs.href = '/demo?from=welcome';
  select['.demo-strip__tour'] = [link];
  const exit = mk('a', 'exit-demo');
  select['.demo-strip__exit'] = [exit];

  const state = { reports: [] };
  const subscribers = [];
  const pinalert = {
    state,
    subscribe(fn) {
      subscribers.push(fn);
      return () => { const i = subscribers.indexOf(fn); if (i !== -1) { subscribers.splice(i, 1); } };
    },
    setText(node, value) { node.textContent = value; log.words = (log.words || []).concat([[node.id, value]]); }
  };

  Object.assign(doc, {
    body,
    documentElement: root,
    getElementById(id) { return all.find((e) => e.id === id && e.isConnected) || null; },
    querySelector(sel) {
      if (sel === 'main[data-demo="1"]') { return null; }
      return (select[sel] || [])[0] || null;
    },
    querySelectorAll(sel) { return (select[sel] || []).slice(); },
    createElement(tag) { return new El(tag); },
    addEventListener(type, fn) { docListeners.push({ type, fn }); log.docAdds.push(type); },
    removeEventListener(type, fn) {
      const i = docListeners.findIndex((l) => l.type === type && l.fn === fn);
      if (i !== -1) { docListeners.splice(i, 1); }
    }
  });

  const stepsStub = {
    setTourPlaying(on) { log.tourPlaying.push(on); },
    arrivedParam(name) { return Object.hasOwn(params, name) ? params[name] : null; },
    pageVisit() { return demoPage ? visit : null; }
  };

  const win = {
    Pinalert: pinalert,
    PinalertDemoSteps: steps ? stepsStub : undefined,
    innerHeight: 800,
    innerWidth: 390,
    setTimeout(fn, ms) {
      const id = nextTimer;
      nextTimer += 1;
      timers.push({ id, due: now + (ms || 0), fn });
      return id;
    },
    clearTimeout(id) {
      const i = timers.findIndex((t) => t.id === id);
      if (i !== -1) { timers.splice(i, 1); }
    },
    matchMedia(q) { return { matches: reduced && q.includes('prefers-reduced-motion') }; },
    addEventListener(type, fn, capture) { winListeners.push({ type, fn, capture: capture === true }); log.winAdds.push(type); },
    removeEventListener(type, fn, capture) {
      const i = winListeners.findIndex((l) => l.type === type && l.fn === fn && l.capture === (capture === true));
      if (i !== -1) { winListeners.splice(i, 1); }
    }
  };
  win.window = win;
  // A ResizeObserver that reports a size change when the test says so.
  const observers = [];
  class FakeResizeObserver {
    constructor(cb) { this.cb = cb; this.targets = []; this.disconnected = false; observers.push(this); }
    observe(target) { this.targets.push(target); }
    disconnect() { this.disconnected = true; }
  }
  const sandbox = { window: win, document: doc, Event: FakeEvent };
  if (withResizeObserver) { sandbox.ResizeObserver = FakeResizeObserver; }
  vm.createContext(sandbox);

  // The submit button: the real window posts through the Demo API and the app
  // raises the posted event; here the page does that by hand.
  const fireCreated = () => {
    docListeners.filter((l) => l.type === 'pinalert:report-posted')
      .forEach((l) => l.fn({ type: 'pinalert:report-posted', detail: { report: { id: reportId } } }));
    select[OPEN + ' .trust-card'] = [card];
  };
  submit.onClick = () => {
    if (postMode === 'now') {
      fireCreated();
    } else if (postMode === 'later') {
      win.setTimeout(fireCreated, 300);
    }
  };

  const m = {
    win, doc, log, state, body, root, rootProps, rootAttrs, select, shell, list, modal, title, laptopOpener,
    phoneOpener, tile, description, card, submit, link, exit, all, row,
    docListeners, winListeners, subscribers,
    get tour() { return win.PinalertDemoTour; },
    bar() { return all.find((e) => e.id === 'demo-tour' && e.isConnected) || null; },
    caption() { const c = all.find((e) => e.id === 'demo-tour-caption' && e.isConnected); return c ? c.textContent : null; },
    nextBtn() { return all.find((e) => e.id === 'demo-tour-next' && e.isConnected) || null; },
    stopBtn() { return all.find((e) => e.id === 'demo-tour-stop' && e.isConnected) || null; },
    ringed() { return all.filter((e) => e.classes.has(RING)); },
    pending() { return timers.length; },
    now() { return now; },
    // advance moves the fake clock by ms, running every timer that falls due.
    advance(ms) {
      const target = now + ms;
      for (;;) {
        const due = timers.filter((t) => t.due <= target).sort((a, b) => a.due - b.due || a.id - b.id)[0];
        if (!due) { break; }
        timers.splice(timers.indexOf(due), 1);
        now = Math.max(now, due.due);
        due.fn();
      }
      now = target;
    },
    // advanceUntil steps the clock by 10 ms until test() holds, or fails.
    advanceUntil(test, limit = 120000) {
      let spent = 0;
      while (!test()) {
        if (spent >= limit) { assert.fail('the condition did not come within ' + limit + ' ms; beat ' + (win.PinalertDemoTour && win.PinalertDemoTour.beat())); }
        m.advance(10);
        spent += 10;
      }
      return spent;
    },
    observers,
    // resized tells every live observer of el that its size changed.
    resized(el) { observers.filter((o) => !o.disconnected && o.targets.includes(el)).forEach((o) => o.cb([{ target: el }])); },
    notify() { subscribers.slice().forEach((fn) => fn(state)); },
    confirm() {
      state.reports = [{ id: reportId, is_own_report: true, confirmed_by_people: true }];
      m.notify();
    },
    keydown(init) {
      const event = {
        type: 'keydown', key: 'Tab', shiftKey: false, ...init, defaultPrevented: false, stopped: false,
        preventDefault() { this.defaultPrevented = true; },
        stopPropagation() { this.stopped = true; }
      };
      winListeners.filter((l) => l.type === 'keydown' && l.capture).forEach((l) => l.fn(event));
      return event;
    }
  };
  vm.runInContext(source, sandbox, { filename: 'demo-tour.js' });
  return m;
}

// timing is the script's own timing table, so the tests follow the numbers.
function timing() { return load().tour.TIMING; }

// atBeat runs a normal motion page until the tour is at the beat with this key.
function atBeat(m, key) {
  m.advanceUntil(() => m.tour.beat() === key);
}

// ---- The hooks ---------------------------------------------------------------

test('hooks: the twelve captions, the timing table and the pinned line', () => {
  const t = load().tour;
  assert.deepEqual(Array.from(t.CAPTIONS), CAPTIONS);
  assert.equal(t.PRACTICE_LINE, LINE);
  assert.equal(t.PRACTICE_LINE.length, 33);
  assert.deepEqual(JSON.parse(JSON.stringify(t.TIMING)), {
    START_HOLD_MS: 1200, RING_MS: 1000, AFTER_MS: 500, TYPE_MS: 40, LOOK_MS: 2500, CONFIRMED_HOLD_MS: 2000,
    END_MS: 3000, FIND_POLL_MS: 150, FIND_WAIT_MS: 8000, POST_WAIT_MS: 10000, CONFIRM_WAIT_MS: 20000
  });
  assert.deepEqual(Array.from(t.beats()), ['post-open', 'post-flood', 'post-type', 'post-send', 'neighbours', 'end']);
});

// ---- The start rule ------------------------------------------------------------

test('start: a fresh Nearby visit builds the bar, hides the step line and writes the first caption a tick later', () => {
  const m = load();
  const bar = m.bar();
  assert.ok(bar, 'the bar is in the page');
  assert.equal(bar.parentNode, m.body, 'the bar is a child of the body');
  assert.equal(bar.attrs.role, 'region');
  assert.equal(bar.attrs['aria-label'], 'Tour');
  const caption = bar.children[0];
  assert.equal(caption.attrs.role, 'status');
  assert.equal(caption.attrs['aria-live'], 'polite');
  assert.equal(m.caption(), '', 'the caption is empty while the bar arrives');
  assert.equal(m.nextBtn().hidden, true, 'Next shows only with Reduce motion');
  assert.equal(m.stopBtn().textContent, 'Stop');
  assert.deepEqual(m.log.tourPlaying, [true], 'the step line is told once, at once');
  assert.equal(m.rootAttrs['data-demo-tour'], '1');
  assert.ok(Object.hasOwn(m.rootProps, '--demo-tour-height'));
  assert.equal(m.link.hidden, true, 'Watch tour stays hidden while the tour plays');
  assert.equal(m.tour.playing(), true);
  m.advance(0);
  assert.equal(m.caption(), 'Post a report');
  assert.equal(m.log.clicks.length, 0, 'nothing is pressed at the start');
});

test('start: a visit the address already named plays nothing and shows Watch tour', () => {
  const m = load({ params: { v: VISIT } });
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.winListeners.length, 0, 'no keydown listener');
  assert.equal(m.docListeners.length, 0);
  assert.deepEqual(m.log.tourPlaying, []);
  m.advance(60000);
  assert.deepEqual(m.log.clicks, []);
  assert.equal(m.link.hidden, false);
});

test('start: a visit named by an other visit (an ended one) is a new world and plays', () => {
  const m = load({ params: { v: OTHER_VISIT } });
  assert.equal(m.tour.playing(), true);
  assert.ok(m.bar());
});

test('start: a post or a report in the address is an explicit intent and plays nothing', () => {
  for (const params of [{ post: '1' }, { report: '12' }, { post: '1', report: '3' }]) {
    const m = load({ params });
    assert.equal(m.bar(), null, JSON.stringify(params));
    assert.equal(m.winListeners.length, 0);
    m.advance(60000);
    assert.deepEqual(m.log.clicks, []);
    assert.equal(m.link.hidden, false);
  }
});

test('start: a page that is not the Demo does nothing at all', () => {
  const m = load({ demoPage: false });
  assert.equal(m.bar(), null);
  assert.equal(m.winListeners.length, 0);
  assert.equal(m.docListeners.length, 0);
  assert.equal(m.pending(), 0);
  assert.equal(m.link.hidden, true, 'nothing is shown');
  assert.equal(m.tour.playing(), false);
  assert.deepEqual(Array.from(m.tour.beats()), []);
});

test('start: a Demo page without Nearby shows Watch tour and plays nothing', () => {
  const m = load({ nearby: false });
  assert.equal(m.bar(), null);
  assert.equal(m.link.hidden, false);
  assert.equal(m.winListeners.length, 0);
});

test('start: without the step line script nothing happens', () => {
  const m = load({ steps: false });
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
});

// ---- Step 1: the post window ----------------------------------------------------

test('step 1: the shown opener is ringed, then pressed; the hidden one is never touched', () => {
  const m = load();
  const t = timing();
  m.advance(t.START_HOLD_MS - 1);
  assert.deepEqual(m.ringed(), [], 'no ring before the hold is over');
  m.advance(1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['open-phone']);
  m.advance(t.RING_MS - 1);
  assert.deepEqual(m.log.clicks, [], 'the ring shows RING_MS before the tap');
  m.advance(1);
  assert.deepEqual(m.log.clicks, ['open-phone']);
  assert.equal(m.modal.hidden, false);
  assert.deepEqual(m.ringed(), [], 'the ring goes with the tap');
});

test('step 1: the first beat waits for the first rows, then for the start hold', () => {
  const m = load({ rows: false });
  const t = timing();
  m.advance(3000);
  assert.deepEqual(m.ringed(), []);
  assert.equal(m.tour.beat(), 'post-open');
  m.select['#report-list li.report-row[data-report-id]'] = [m.row];
  m.advance(t.FIND_POLL_MS);
  m.advance(t.START_HOLD_MS - 1);
  assert.deepEqual(m.ringed(), []);
  m.advance(1);
  assert.equal(m.ringed().length, 1);
});

test('step 1: Flood is ringed and pressed after the window opens, each ring gone before the next', () => {
  const m = load();
  atBeat(m, 'post-flood');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['tile-flood']);
  m.advanceUntil(() => m.log.clicks.includes('tile-flood'));
  assert.equal(m.tile.attrs['aria-checked'], 'true');
  assert.deepEqual(m.log.violations, []);
});

test('step 1: the pinned line is typed one letter every TYPE_MS with one bubbling input event per letter', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'post-type');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['description']);
  assert.equal(m.description.value, '', 'nothing typed while the ring shows');
  m.advanceUntil(() => m.description.value.length === 1);
  const started = m.now();
  m.advance(t.TYPE_MS);
  assert.equal(m.description.value, LINE.slice(0, 2), 'one more letter after TYPE_MS');
  m.advanceUntil(() => m.description.value === LINE);
  assert.equal(m.now() - started, (LINE.length - 1) * t.TYPE_MS);
  assert.equal(m.log.inputs.length, LINE.length, 'one input event per letter');
  assert.ok(m.log.inputs.every((i) => i.bubbles === true));
  assert.deepEqual(m.log.inputs.map((i) => i.value), Array.from({ length: LINE.length }, (_, i) => LINE.slice(0, i + 1)));
  assert.deepEqual(m.ringed(), [], 'the ring goes when the line is done');
});

test('step 1: Post report is pressed last, and the post event moves the tour on', () => {
  const m = load();
  atBeat(m, 'post-send');
  m.advanceUntil(() => m.log.clicks.includes('submit-report'));
  assert.deepEqual(m.log.clicks, ['open-phone', 'tile-flood', 'submit-report']);
  m.advanceUntil(() => m.tour.beat() === 'neighbours');
  assert.equal(m.caption(), 'Neighbours confirm it');
});

test('step 1: a post that arrives later is waited for; one that never arrives ends the tour quietly', () => {
  const t = timing();
  const slow = load({ postMode: 'later' });
  slow.advanceUntil(() => slow.tour.beat() === 'neighbours');
  assert.equal(slow.tour.playing(), true);

  const refused = load({ postMode: 'never' });
  atBeat(refused, 'post-send');
  refused.advanceUntil(() => refused.log.clicks.includes('submit-report'));
  refused.advance(t.POST_WAIT_MS - 1000);
  assert.equal(refused.tour.playing(), true, 'still waiting inside the cap');
  refused.advance(2000);
  assert.equal(refused.tour.playing(), false, 'a refused post ends the tour');
  assert.equal(refused.bar(), null);
  assert.equal(refused.modal.hidden, false, 'the window stays for the visitor');
  assert.equal(refused.description.value, LINE, 'and so does the typed line');
  assert.ok(!refused.log.words || !refused.log.words.some((w) => w[1] === 'Now try it yourself'), 'no end caption on a quiet end');
});

// ---- Step 2: the neighbours ------------------------------------------------------

test('step 2: the trust block is ringed, nothing moves on until the report reads confirmed, then it holds', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  assert.deepEqual(m.ringed().map((e) => e.id), ['trust-card']);
  assert.equal(m.caption(), 'Neighbours confirm it');
  m.advance(8000);
  assert.equal(m.tour.beat(), 'neighbours', 'still waiting on the neighbours');
  m.state.reports = [{ id: 26, is_own_report: true, confirmed_by_people: false }];
  m.notify();
  m.advance(5000);
  assert.equal(m.tour.beat(), 'neighbours', 'a vote that does not confirm moves nothing');
  m.confirm();
  m.advance(t.CONFIRMED_HOLD_MS - 1);
  assert.equal(m.tour.beat(), 'neighbours', 'it holds so the words can be read');
  m.advance(1);
  assert.equal(m.tour.beat(), 'end');
  assert.equal(m.caption(), 'Now try it yourself');
});

test('step 2: an other report confirming does not count, only the practice report with the posted id', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.state.reports = [{ id: 99, confirmed_by_people: true }, { id: 26, confirmed_by_people: false }];
  m.notify();
  m.advance(10000);
  assert.equal(m.tour.beat(), 'neighbours');
});

test('step 2: a report already confirmed when the look begins is seen at once', () => {
  const m = load();
  m.state.reports = [{ id: 26, confirmed_by_people: true }];
  const t = timing();
  atBeat(m, 'neighbours');
  m.advance(t.CONFIRMED_HOLD_MS);
  assert.equal(m.tour.beat(), 'end');
});

test('step 2: with no confirmation the tour moves on at CONFIRM_WAIT_MS and never waits longer', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  const began = m.now();
  m.advance(t.CONFIRM_WAIT_MS - 10);
  assert.equal(m.tour.beat(), 'neighbours');
  m.advance(10);
  assert.equal(m.tour.beat(), 'end');
  assert.ok(m.now() - began <= t.CONFIRM_WAIT_MS);
});

test('step 2: the confirmation is seen even when the app never calls the subscriber for it', () => {
  // The app walks its subscribers by index and the practice watch of demo.js
  // leaves the walk at the confirmed moment, so the next subscriber misses that
  // one call (found in the browser look, 2026-12-09). A short poll covers it.
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  m.state.reports = [{ id: 26, is_own_report: true, confirmed_by_people: true }];
  m.advance(t.FIND_POLL_MS);
  m.advance(t.CONFIRMED_HOLD_MS);
  assert.equal(m.tour.beat(), 'end');
});

test('step 2: a block that grows under the bar after it reads confirmed is scrolled clear', () => {
  // The trust block grows a frame after the state change (found in the phone
  // look, 2026-12-09): the check made at the moment of the change saw the old
  // size. The ringed block is watched for size changes instead.
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390, height: 52 };
  m.card.rect = { top: 500, bottom: 700, left: 16, right: 374, height: 200 };
  atBeat(m, 'neighbours');
  m.advance(500);
  assert.deepEqual(m.log.scrolls, [], 'clear of the bar while it reads the lead sentence');
  m.resized(m.card);
  assert.deepEqual(m.log.scrolls, [], 'a size change that stays clear moves nothing');
  m.confirm();
  m.advance(30);
  assert.deepEqual(m.log.scrolls, [], 'still the old size at the moment of the change');
  m.card.rect = { top: 500, bottom: 790, left: 16, right: 374, height: 290 };
  m.resized(m.card);
  assert.equal(m.log.scrolls.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(m.log.scrolls[0].opts)), { block: 'center', inline: 'nearest' });
});

test('the ring watch goes with the ring: a new ring, Stop and pagehide all disconnect it', () => {
  const live = (m) => m.observers.filter((o) => !o.disconnected && o.targets.some((t) => t !== m.bar()));
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(live(m).length, 1);
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'end');
  assert.equal(live(m).length, 0, 'the end beat has no ring, so nothing is watched');

  const n = load();
  atBeat(n, 'neighbours');
  n.stopBtn().click();
  assert.equal(live(n).length, 0);
  assert.equal(n.observers.every((o) => o.disconnected), true, 'the bar observer goes too');

  const o = load();
  atBeat(o, 'neighbours');
  o.winListeners.filter((l) => l.type === 'pagehide').forEach((l) => l.fn({}));
  assert.equal(live(o).length, 0);
});

test('without a ResizeObserver the tour still runs, the block checked once when it is ringed', () => {
  const m = load({ withResizeObserver: false });
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390, height: 52 };
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => !m.tour.playing());
  assert.equal(m.tour.playing(), false);
});

test('step 2: the ring is set again when the block is drawn anew while waiting', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.deepEqual(m.ringed().map((e) => e.id), ['trust-card']);
  m.card.parentNode.removeChild(m.card);
  const again = m.doc.createElement('div');
  again.id = 'trust-card-2';
  m.body.appendChild(again);
  m.select[OPEN + ' .trust-card'] = [again];
  m.advance(200);
  assert.deepEqual(m.ringed().map((e) => e.id), ['trust-card-2']);
});

test('step 2: the tour adds no subscription after the look and leaves none behind at the end', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(m.subscribers.length, 1);
  m.confirm();
  m.advance(10);
  assert.equal(m.subscribers.length, 0, 'the wait is over, so the subscription goes');
});

// ---- The end ----------------------------------------------------------------------

test('end: the closing words show for END_MS and then the tour cleans up like Stop', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'end');
  assert.deepEqual(m.ringed(), [], 'the ring of the last look is gone while the closing words show');
  assert.equal(m.caption(), 'Now try it yourself');
  m.advance(t.END_MS - 1);
  assert.equal(m.tour.playing(), true);
  m.advance(1);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.link.hidden, false);
  assert.equal(m.pending(), 0);
});

test('end: the whole run in normal motion presses each control once, in order, in about 21 seconds when the neighbours take 8', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.advance(8000);
  m.confirm();
  m.advanceUntil(() => !m.tour.playing());
  assert.deepEqual(m.log.clicks, ['open-phone', 'tile-flood', 'submit-report']);
  assert.equal(m.description.value, LINE);
  assert.deepEqual(m.log.violations, []);
  assert.ok(m.now() < 30000, 'ends within the planned time: ' + m.now());
  assert.deepEqual(m.ringed(), []);
});

// ---- Stop ---------------------------------------------------------------------------

test('stop: at any moment no timer fires afterwards and the page is left as it is', () => {
  for (const stopAt of [0, 1300, 2300, 3000, 4500, 5400, 5600, 7000, 8000]) {
    const m = load();
    m.advance(stopAt);
    m.stopBtn().click();
    const clicks = m.log.clicks.slice();
    const value = m.description.value;
    const inputs = m.log.inputs.length;
    const modalHidden = m.modal.hidden;
    assert.equal(m.pending(), 0, 'no timer is left at ' + stopAt);
    m.advance(120000);
    assert.deepEqual(m.log.clicks, clicks, 'nothing is pressed after Stop at ' + stopAt);
    assert.equal(m.description.value, value);
    assert.equal(m.log.inputs.length, inputs);
    assert.equal(m.modal.hidden, modalHidden, 'the window is left as it was');
    assert.deepEqual(m.ringed(), []);
    assert.equal(m.bar(), null);
    assert.ok(!Object.hasOwn(m.rootAttrs, 'data-demo-tour'));
    assert.ok(!Object.hasOwn(m.rootProps, '--demo-tour-height'));
    assert.deepEqual(m.log.tourPlaying, [true, false], 'told once each way');
    assert.equal(m.link.hidden, false);
    assert.equal(m.tour.playing(), false);
    assert.equal(m.tour.beat(), null);
  }
});

test('stop: the typed line stays where Stop found it', () => {
  const m = load();
  atBeat(m, 'post-type');
  m.advanceUntil(() => m.description.value.length === 12);
  m.stopBtn().click();
  m.advance(60000);
  assert.equal(m.description.value, LINE.slice(0, 12));
  assert.equal(m.modal.hidden, false);
});

test('stop: the hook stops the same way, and a second stop changes nothing', () => {
  const m = load();
  m.advance(2000);
  m.tour.stop();
  m.tour.stop();
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.bar(), null);
});

test('stop: the keydown, resize, pagehide and pageshow listeners go, so Tab is not taken any more', () => {
  const m = load();
  assert.ok(m.winListeners.some((l) => l.type === 'keydown' && l.capture));
  m.stopBtn().click();
  assert.deepEqual(m.winListeners.map((l) => l.type), []);
  assert.equal(m.docListeners.filter((l) => l.type === 'pinalert:report-posted').length, 0);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, false);
});

test('stop: focus that was on the bar goes to Watch tour; focus elsewhere is not moved', () => {
  const m = load();
  m.stopBtn().focus();
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.stopBtn().click();
  assert.equal(m.doc.activeElement, m.link);

  const n = load();
  n.exit.focus();
  n.log.focus.length = 0;
  n.stopBtn().click();
  assert.equal(n.doc.activeElement, n.exit);
  assert.deepEqual(n.log.focus, []);
});

test('stop: focus from the bar goes to the window title while the window is open and Watch tour cannot take it', () => {
  const m = load();
  atBeat(m, 'post-flood');
  m.link.shown = false;
  m.stopBtn().focus();
  m.stopBtn().click();
  assert.equal(m.doc.activeElement, m.title);
});

test('stop: Stop works while the post window is open', () => {
  const m = load();
  atBeat(m, 'post-type');
  assert.equal(m.modal.hidden, false);
  assert.equal(m.stopBtn().closest('[inert]'), null);
  m.stopBtn().click();
  assert.equal(m.tour.playing(), false);
  assert.equal(m.modal.hidden, false);
});

test('clicks on Next and Stop never reach a document bubble listener', () => {
  const m = load({ reduced: true });
  let seen = 0;
  m.doc.addEventListener('click', () => { seen += 1; });
  m.nextBtn().click();
  assert.equal(seen, 0);
  m.stopBtn().click();
  assert.equal(seen, 0);
  assert.equal(m.log.stopPropagation, 2);
});

// ---- Reduce motion --------------------------------------------------------------------

test('reduced motion: Next is shown, and nothing is pressed until Next is pressed', () => {
  const m = load({ reduced: true });
  assert.equal(m.nextBtn().hidden, false);
  m.advance(5000);
  assert.deepEqual(m.log.clicks, []);
  assert.deepEqual(m.ringed().map((e) => e.id), ['open-phone'], 'the ring is a steady outline on the next control');
  m.nextBtn().click();
  assert.deepEqual(m.log.clicks.filter((c) => c !== 'demo-tour-next'), ['open-phone']);
});

test('reduced motion: each Next press taps exactly one ringed control, the line is one write, and the end waits for Next', () => {
  const m = load({ reduced: true });
  const pressed = () => m.log.clicks.filter((c) => c !== 'demo-tour-next');
  m.advance(5000);
  assert.deepEqual(pressed(), []);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone']);
  m.advance(60000);
  assert.deepEqual(pressed(), ['open-phone'], 'the next control only gets a ring and waits');
  assert.deepEqual(m.ringed().map((e) => e.id), ['tile-flood']);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone', 'tile-flood']);
  assert.deepEqual(m.ringed().map((e) => e.id), ['description']);
  assert.equal(m.description.value, '');
  m.nextBtn().click();
  assert.equal(m.description.value, LINE, 'the whole line in one write');
  assert.equal(m.log.inputs.length, 1, 'and one input event');
  assert.deepEqual(m.log.inputs[0], { value: LINE, bubbles: true });
  assert.deepEqual(m.ringed().map((e) => e.id), ['submit-report']);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone', 'tile-flood', 'submit-report']);
  assert.equal(m.tour.beat(), 'neighbours');
  assert.deepEqual(m.ringed().map((e) => e.id), ['trust-card']);
});

test('reduced motion: the neighbours beat waits for the confirmation before Next counts', () => {
  const m = load({ reduced: true });
  m.advance(1300);
  for (let i = 0; i < 4; i += 1) { m.nextBtn().click(); }
  assert.equal(m.tour.beat(), 'neighbours');
  m.nextBtn().click();
  m.advance(5000);
  assert.equal(m.tour.beat(), 'neighbours', 'Next before the confirmation does nothing');
  m.confirm();
  m.advance(60000);
  assert.equal(m.tour.beat(), 'neighbours', 'confirmed, and still nothing moves until Next');
  m.nextBtn().click();
  assert.equal(m.tour.beat(), 'end');
  assert.equal(m.caption(), 'Now try it yourself');
  m.advance(60000);
  assert.equal(m.tour.playing(), true, 'the end waits for Next as well');
  m.nextBtn().click();
  assert.equal(m.tour.playing(), false);
});

test('reduced motion: the next hook is the same as pressing Next', () => {
  const m = load({ reduced: true });
  m.advance(1300);
  m.tour.next();
  assert.deepEqual(m.log.clicks, ['open-phone']);
});

test('reduced motion: Stop still works and clears everything', () => {
  const m = load({ reduced: true });
  m.advance(100);
  m.stopBtn().click();
  m.advance(60000);
  assert.deepEqual(m.log.clicks.filter((c) => c !== 'demo-tour-stop'), []);
  assert.equal(m.pending(), 0);
});

// ---- Tab -------------------------------------------------------------------------------

test('tab: with only Stop shown, Tab and Shift+Tab both land on Stop and the page does not see the key', () => {
  const m = load();
  m.advance(3000);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, true);
  assert.equal(e.stopped, true);
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.keydown({});
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.doc.activeElement = m.body;
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn());
});

test('tab: with Next shown, Tab goes Next then Stop then wraps, and Shift+Tab goes the other way', () => {
  const m = load({ reduced: true });
  m.body.focus();
  m.keydown({});
  assert.equal(m.doc.activeElement, m.nextBtn(), 'from outside, Tab goes to the first');
  m.keydown({});
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.keydown({});
  assert.equal(m.doc.activeElement, m.nextBtn(), 'wraps forward');
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn(), 'wraps back');
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.nextBtn());
  m.doc.activeElement = m.body;
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn(), 'from outside, Shift+Tab goes to the last');
});

test('tab: reaches Stop from inside the open window', () => {
  const m = load();
  atBeat(m, 'post-type');
  m.description.focus();
  assert.equal(m.doc.activeElement, m.description);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, true);
  assert.equal(m.doc.activeElement, m.stopBtn());
});

test('tab: no other key is taken', () => {
  const m = load();
  for (const key of ['Enter', 'Escape', 'a', ' ']) {
    const e = m.keydown({ key });
    assert.equal(e.defaultPrevented, false, key);
    assert.equal(e.stopped, false, key);
  }
});

// ---- A target that does not show, errors, the page going away -------------------------------

test('a target that never shows ends the tour quietly after FIND_WAIT_MS', () => {
  const t = timing();
  const m = load({ openerShown: true });
  m.phoneOpener.shown = false;
  m.advance(t.START_HOLD_MS + t.FIND_WAIT_MS - 200);
  assert.equal(m.tour.playing(), true);
  m.advance(t.FIND_POLL_MS * 3);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.clicks, []);
  assert.equal(m.link.hidden, false);
  assert.ok(!(m.log.words || []).some((w) => w[1] === 'Now try it yourself'));
});

test('a control inside an inert part is not a target', () => {
  const t = timing();
  const m = load();
  m.phoneOpener.inert = true;
  m.advance(t.START_HOLD_MS + t.FIND_WAIT_MS + 1000);
  assert.equal(m.tour.playing(), false);
  assert.deepEqual(m.log.clicks, []);
});

test('an error inside a beat ends the tour quietly, never an uncaught error', () => {
  const m = load();
  m.phoneOpener.onClick = () => { throw new Error('the page broke'); };
  m.advance(120000);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.pending(), 0);
});

test('pagehide clears every timer and subscription; pageshow with persisted shows the stopped state and never resumes', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(m.subscribers.length, 1);
  m.winListeners.filter((l) => l.type === 'pagehide').forEach((l) => l.fn({}));
  assert.equal(m.pending(), 0);
  assert.equal(m.subscribers.length, 0);
  const clicks = m.log.clicks.length;
  m.advance(120000);
  assert.equal(m.log.clicks.length, clicks);
  m.winListeners.filter((l) => l.type === 'pageshow').forEach((l) => l.fn({ persisted: true }));
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.link.hidden, false);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  m.advance(120000);
  assert.deepEqual(m.ringed(), []);
});

test('pageshow without persisted does nothing', () => {
  const m = load();
  m.winListeners.filter((l) => l.type === 'pageshow').forEach((l) => l.fn({ persisted: false }));
  assert.equal(m.tour.playing(), true);
});

// ---- The ring ------------------------------------------------------------------------------

test('the ring sits under the bar: a target that meets the bar is scrolled to the middle, with no smooth option', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.phoneOpener.rect = { top: 760, bottom: 790, left: 10, right: 100 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.equal(m.log.scrolls.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(m.log.scrolls[0].opts)), { block: 'center', inline: 'nearest' });
});

test('the ring: a target on screen and clear of the bar is not scrolled', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.log.scrolls, []);
});

test('the ring: a target off the screen is scrolled to the middle', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.phoneOpener.rect = { top: 1200, bottom: 1240, left: 10, right: 100 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.equal(m.log.scrolls.length, 1);
});

// ---- Replay ----------------------------------------------------------------------------------

test('replay: the script never rewrites the Watch tour link, and a second load with no visit starts again', () => {
  const m = load({ params: { from: 'welcome' } });
  const href = m.link.attrs.href;
  m.stopBtn().click();
  assert.equal(m.link.attrs.href, href, 'only hidden changes');
  assert.equal(m.link.hidden, false);
  const again = load({ params: { from: 'welcome' }, visit: OTHER_VISIT });
  assert.equal(again.tour.playing(), true);
  assert.equal(again.link.hidden, true);
  again.advance(0);
  assert.equal(again.caption(), 'Post a report');
});

// ---- No requests, no storage ---------------------------------------------------------------------

test('the script sends nothing, stores nothing and holds no markup string', () => {
  const code = source.split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n');
  for (const word of ['fetch(', 'XMLHttpRequest', 'sendBeacon', '/api/', 'localStorage', 'sessionStorage', 'indexedDB',
    'document.cookie', 'innerHTML', 'insertAdjacentHTML', 'history.back', 'history.go', 'location.']) {
    assert.ok(!code.includes(word), 'the script must not use ' + word);
  }
  // The sandbox defines no request API; a whole run works with none.
  const m = load();
  m.advanceUntil(() => m.tour.beat() === 'neighbours');
  m.confirm();
  m.advanceUntil(() => !m.tour.playing());
  assert.deepEqual(m.log.errors, []);
});
