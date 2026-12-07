// report_page_test.mjs - runs the real web/static/js/report-page.js in a Node
// sandbox with a fake document, a fake fetch and a fake clock, and checks the
// report page body (Phase 8 plan 05, PAGE-01, D-01, D-17, D-18, UI-SPEC
// Surface 1 and Surface 4):
//
//   - the page is built once and refreshed in place: the same ol, the same Share
//     button and the same Comments mount point after twenty updates (research
//     Pitfall 6);
//   - the history shows a skeleton while it loads, one row per event when it
//     arrives, the error block with Try again when it fails or times out, the
//     offline sentence without a network, and hides itself on a 404;
//   - it fetches only when it is hosted and open, once per open, once more when
//     the trust signature changes, and every 30 seconds while the tab is
//     visible, with never a second interval;
//   - the time column words are built from getHours, getMinutes and a fixed
//     weekday list, whatever the browser's locale;
//   - Share is hidden until the Share window script exists and then opens it;
//   - a refresh never calls focus().
//
// The child order test at the foot cuts arrangeCard out of the real map.js and
// moves nodes with real parent semantics across a resize (research Pitfall 5b).
//
// Run it with: node --test web/report_page_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what report-page.js and arrangeCard call.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const pageSource = fs.readFileSync(path.join(here, 'static', 'js', 'report-page.js'), 'utf8');
const mapSource = fs.readFileSync(path.join(here, 'static', 'js', 'map.js'), 'utf8');

function between(source, from, to) {
  const start = source.indexOf(from);
  const end = source.indexOf(to, start);
  assert.ok(start >= 0 && end > start, 'the source no longer has the text between "' + from + '" and "' + to + '"');
  return source.slice(start, end);
}

// FakeEl keeps real parent semantics: appending or inserting a node first takes
// it out of its old parent, as a browser does, so a move test means something.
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
    this.dataset = {};
    this.className = '';
    this.hidden = false;
    this.focusCalls = 0;
    // Added 2026-11-28 (quick 261128-0cw): the phone sheet writes inline top
    // and height.
    this.style = {};
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  // Added 2026-11-28 (quick 261128-0cw): arrangeCard moves a node only when it
  // is not in place already.
  get nextSibling() { if (!this.parentNode) { return null; } const sib = this.parentNode.children; return sib[sib.indexOf(this) + 1] || null; }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  detach(node) {
    if (node.parentNode) {
      const siblings = node.parentNode.children;
      siblings.splice(siblings.indexOf(node), 1);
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
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener(type, fn) { this.handlers[type] = (this.handlers[type] || []).filter((f) => f !== fn); }
  // Amended 2026-11-28 (quick 261128-0cw): as in a browser, focus() does
  // nothing on a node inside an inert part of the page, so a close that moves
  // focus before it takes inert away fails here.
  focus() {
    this.focusCalls += 1;
    for (let n = this; n; n = n.parentNode) {
      if (n.hasAttribute && n.hasAttribute('inert')) { return; }
    }
    this.doc.activeElement = this;
  }
  // The controls the sheet's Tab wrap looks for, in document order.
  querySelectorAll() {
    return walk(this).slice(1).filter((n) => ['BUTTON', 'INPUT', 'TEXTAREA', 'SELECT'].includes(n.tagName) ||
      (n.tagName === 'A' && n.hasAttribute('href')) || n.hasAttribute('tabindex'));
  }
  getClientRects() {
    for (let n = this; n; n = n.parentNode) { if (n.hidden) { return []; } }
    return [{}];
  }
  fire(type, evt = {}) {
    const event = { type, target: this, stopped: false, preventDefault() {}, stopPropagation() { this.stopped = true; }, ...evt };
    (this.handlers[type] || []).slice().forEach((fn) => fn(event));
    return event;
  }
  hasClass(name) { return this.className.split(' ').includes(name); }
}

function walk(el, out = []) {
  out.push(el);
  el.children.forEach((c) => walk(c, out));
  return out;
}
function findAll(el, cls) { return walk(el).filter((n) => n.hasClass(cls)); }
function find(el, cls) { return findAll(el, cls)[0] || null; }

const flush = async () => { for (let i = 0; i < 20; i += 1) { await Promise.resolve(); } };

// load evaluates report-page.js in a sandbox. fetches keeps every request with
// the hooks to answer it; timers is the fake clock.
//
// Amended 2026-11-27 (owner, quick 261127-03h): demo runs the page as the Demo
// page does, with window.PinalertApiBase set to a visit's sandbox base and
// window.PinalertDemoPage true. demoCarrier is the fail closed case: the page
// shell says data-demo="1" but no script set a base and the shell has none.
const DEMO_BASE = '/demo/api/v/AbCdEfGhIjKlMnOpQrStUv';
function load({ online = true, visible = true, share = false, comments = false, demo = false, demoCarrier = false } = {}) {
  const doc = {
    activeElement: null,
    visibilityState: visible ? 'visible' : 'hidden',
    all: [],
    createElement(tag) { const el = new FakeEl(doc, tag); doc.all.push(el); return el; },
    // Added 2026-11-28 (quick 261128-0cw): the history writes its sentence as
    // text nodes, with the action word in a strong.
    createTextNode(v) { const t = new FakeEl(doc, '#text'); t.nodeType = 3; t.own = String(v); return t; },
    // The page listens for the tab coming back (review fix IN-B06, 2026-10-29).
    listeners: {},
    addEventListener(type, fn) { (doc.listeners[type] = doc.listeners[type] || []).push(fn); },
    removeEventListener(type, fn) { doc.listeners[type] = (doc.listeners[type] || []).filter((f) => f !== fn); },
    dispatch(type) { (doc.listeners[type] || []).slice().forEach((fn) => fn({ type })); }
  };
  // Added 2026-11-28 (quick 261128-0cw): the root carries data-comments-open.
  doc.documentElement = new FakeEl(doc, 'html');
  doc.body = new FakeEl(doc, 'body');
  doc.documentElement.appendChild(doc.body);
  const fetches = [];
  const timers = { now: 0, nextId: 1, list: [] };
  const clock = {
    setTimeout(fn, ms) { const id = timers.nextId++; timers.list.push({ id, fn, at: timers.now + ms, every: 0 }); return id; },
    setInterval(fn, ms) { const id = timers.nextId++; timers.list.push({ id, fn, at: timers.now + ms, every: ms }); return id; },
    clearTimeout(id) { timers.list = timers.list.filter((t) => t.id !== id); },
    clearInterval(id) { timers.list = timers.list.filter((t) => t.id !== id); }
  };
  class FakeAbortController {
    constructor() {
      const handlers = [];
      this.signal = { aborted: false, addEventListener(type, fn) { handlers.push(fn); } };
      this.fire = () => handlers.forEach((fn) => fn());
    }
    abort() { if (!this.signal.aborted) { this.signal.aborted = true; this.fire(); } }
  }
  const sandbox = {
    document: doc,
    navigator: { onLine: online },
    Pinalert: {
      setText(el, value) { el.textContent = value === null || value === undefined ? '' : String(value); },
      categoryLabel(c) { return c; }
    },
    AbortController: FakeAbortController,
    fetch(address, opts) {
      return new Promise((resolve, reject) => {
        const call = {
          address, opts, settled: false,
          reply(status, body) {
            call.settled = true;
            resolve({ ok: status >= 200 && status < 300, status, json: () => Promise.resolve(body) });
          },
          fail(err) { call.settled = true; reject(err || new Error('network')); }
        };
        opts.signal.addEventListener('abort', () => {
          if (!call.settled) { call.settled = true; reject(new Error('aborted')); }
        });
        fetches.push(call);
      });
    },
    console
  };
  sandbox.window = sandbox;
  Object.assign(sandbox, clock);
  if (share) {
    sandbox.PinalertShare = { calls: [], open(arg) { this.calls.push(arg); } };
  }
  if (demo) {
    sandbox.PinalertApiBase = DEMO_BASE;
    sandbox.PinalertDemoPage = true;
  }
  if (demoCarrier) {
    const shell = new FakeEl(doc, 'div');
    shell.setAttribute('data-demo', '1');
    doc.getElementById = (id) => (id === 'app-shell' ? shell : null);
  }
  if (comments) {
    // Amended 2026-10-29 by Phase 8 plan 16 (D-02): a fake comments module, so
    // the page's forwarding of update, open and close can be seen.
    sandbox.PinalertComments = {
      views: [],
      create(rep, mount, opts) {
        const calls = [];
        const view = { calls, rep, mount, opts, el: null };
        for (const name of ['update', 'open', 'close', 'refresh']) { view[name] = (arg) => calls.push(name + (arg ? ':' + arg.id : '')); }
        // Amended 2026-11-28 (quick 261128-0cw): the fake builds a root with a
        // heading and, when asked, the Close comments button, and can tell a
        // count, as comments.js does.
        const root = new FakeEl(doc, 'section');
        root.className = 'comments';
        const heading = new FakeEl(doc, 'h2');
        heading.className = 'comments__heading';
        heading.id = 'comments-1-heading';
        root.appendChild(heading);
        view.heading = heading;
        view.closeButton = null;
        if (opts && opts.closeLabel) {
          const x = new FakeEl(doc, 'button');
          x.className = 'comments__close-button';
          x.setAttribute('aria-label', opts.closeLabel);
          x.addEventListener('click', () => opts.onClose());
          root.appendChild(x);
          view.closeButton = x;
        }
        mount.appendChild(root);
        view.el = root;
        view.tell = (n) => opts.onCount(n);
        this.views.push(view);
        return view;
      }
    };
  }
  vm.createContext(sandbox);
  vm.runInContext(pageSource, sandbox, { filename: 'report-page.js' });
  return {
    doc, fetches, sandbox, timers,
    Page: sandbox.PinalertReportPage,
    advance(ms) {
      const to = timers.now + ms;
      for (;;) {
        const due = timers.list.filter((t) => t.at <= to).sort((a, b) => a.at - b.at)[0];
        if (!due) { break; }
        timers.now = due.at;
        if (due.every) { due.at += due.every; } else { timers.list = timers.list.filter((t) => t !== due); }
        due.fn();
      }
      timers.now = to;
    },
    intervals() { return timers.list.filter((t) => t.every > 0).length; }
  };
}

function report(over = {}) {
  return {
    id: 'r1', category: 'flood', created_at: '2026-10-29T08:00:00Z', view: 'active', visibility: 'live',
    your_vote: null, trust: { confirmed_places: 1, disputed_places: 0 }, ...over
  };
}

const eventsBody = {
  events: [
    { kind: 'posted', tone: 'neutral', text: 'Posted as Critical.', at: '2026-10-29T08:00:00Z', yours: false },
    { kind: 'confirmed', tone: 'good', text: 'Confirmed from a second spot.', at: '2026-10-29T08:10:00Z', yours: false },
    { kind: 'disputed', tone: 'bad', text: 'Disputed by someone nearby.', at: '2026-10-29T08:20:00Z', yours: false }
  ]
};

function openHosted(env, rep = report()) {
  const page = env.Page.create(rep);
  page.setHosted(true);
  page.open();
  return page;
}

test('build once', () => {
  const env = load();
  const page = env.Page.create(report());
  assert.ok(page.el.hasClass('report-page'));
  assert.equal(page.el.tagName, 'SECTION');
  assert.equal(page.el.hidden, true, 'the page is hidden until a host shows it (D-18)');
  const section = find(page.el, 'report-page__timeline');
  assert.ok(section, 'the history section');
  const heading = walk(section).find((n) => n.tagName === 'H2');
  assert.equal(heading.textContent, 'What happened so far');
  assert.equal(walk(section).filter((n) => n.tagName === 'OL' && n.hasClass('report-timeline')).length, 1);
  // Amended 2026-11-28 (owner, quick 261128-0cw): the comments live in their
  // own host, outside el, and a page with no comments script has neither a
  // host nor a Comments button.
  assert.deepEqual(page.el.children, [section], 'el holds only the history');
  assert.equal(page.commentsHost, null, 'no comments script, no host');
  assert.equal(find(page.tools, 'report-page__comments-toggle'), null);
  assert.equal(page.share.tagName, 'BUTTON');
  assert.ok(page.share.hasClass('vote-btn') && page.share.hasClass('report-page__share'));
  // Amended 2026-11-28 (owner, quick 261128-0cw: "share option can be smaller
  // maybe just the symbol is enough"): Share is the glyph alone, named and
  // titled Share.
  assert.equal(page.share.textContent, '', 'no visible words');
  assert.equal(page.share.children.length, 0);
  assert.equal(page.share.getAttribute('aria-label'), 'Share');
  assert.equal(page.share.getAttribute('title'), 'Share');
  assert.equal(env.fetches.length, 0, 'building fetches nothing');
  for (const name of ['update', 'setHosted', 'open', 'close', 'refresh']) {
    assert.equal(typeof page[name], 'function', name);
  }
});

test('update keeps nodes', async () => {
  const env = load({ share: true });
  const page = openHosted(env);
  env.fetches[0].reply(200, eventsBody);
  await flush();
  const list = find(page.el, 'report-timeline');
  const rows = findAll(page.el, 'report-timeline__row');
  const comments = find(page.el, 'report-page__comments');
  const share = page.share;
  const nodeCount = walk(page.el).length;
  for (let i = 0; i < 20; i += 1) {
    page.update(report({ trust: { confirmed_places: 1 + (i % 3), disputed_places: i % 2 } }));
  }
  await flush();
  assert.equal(find(page.el, 'report-timeline'), list, 'the same ol');
  assert.equal(page.share, share, 'the same Share button');
  assert.equal(find(page.el, 'report-page__comments'), comments, 'the same comments mount');
  assert.equal(page.share.parentNode, share.parentNode);
  // A refetch that answers with the same events keeps the very same rows.
  env.fetches.slice(1).forEach((call) => { if (!call.settled) { call.reply(200, eventsBody); } });
  await flush();
  const after = findAll(page.el, 'report-timeline__row');
  assert.equal(after.length, rows.length);
  after.forEach((row, i) => assert.equal(row, rows[i], 'row ' + i + ' is the same node'));
  assert.equal(walk(page.el).length, nodeCount, 'no node was added or lost');
  assert.equal(env.doc.all.filter((n) => n.focusCalls > 0).length, 0, 'a refresh never calls focus()');
});

test('timeline states', async () => {
  // Loading: aria-busy and three skeleton rows.
  let env = load();
  let page = openHosted(env);
  let list = find(page.el, 'report-timeline');
  assert.equal(list.getAttribute('aria-busy'), 'true');
  assert.equal(findAll(list, 'report-timeline__row--skeleton').length, 3);
  assert.equal(env.fetches.length, 1);
  assert.equal(env.fetches[0].address, '/api/reports/r1/timeline');
  assert.equal(env.fetches[0].opts.credentials, 'same-origin');

  // Filled: one li per event, a time element, an aria-hidden dot, the text.
  // Amended 2026-11-28 (owner, quick 261128-0cw): newest first, so row i shows
  // the event i places from the end of the server's oldest first list.
  env.fetches[0].reply(200, eventsBody);
  await flush();
  assert.equal(list.getAttribute('aria-busy'), 'false');
  const rows = findAll(list, 'report-timeline__row');
  assert.equal(rows.length, 3);
  assert.equal(findAll(list, 'report-timeline__row--skeleton').length, 0);
  rows.forEach((row, i) => {
    const event = eventsBody.events[eventsBody.events.length - 1 - i];
    assert.equal(row.tagName, 'LI');
    const time = walk(row).find((n) => n.tagName === 'TIME');
    assert.equal(time.getAttribute('datetime'), event.at);
    const dot = find(row, 'report-timeline__dot');
    assert.equal(dot.getAttribute('aria-hidden'), 'true');
    assert.ok(dot.hasClass('report-timeline__dot--' + event.tone));
    assert.equal(find(row, 'report-timeline__text').textContent, event.text);
  });
  assert.equal(find(page.el, 'report-page__timeline').hidden, false);

  // Server text is text, whatever it holds.
  const wrapped = load();
  const p2 = openHosted(wrapped);
  wrapped.fetches[0].reply(200, { events: [{ kind: 'posted', tone: 'neutral', text: '<b>x</b>', at: '2026-10-29T08:00:00Z', yours: false }] });
  await flush();
  assert.equal(find(p2.el, 'report-timeline__text').textContent, '<b>x</b>');
  // Amended 2026-11-28 (quick 261128-0cw): the sentence is a text node now
  // (one, as it does not start with its kind's word), never an element.
  assert.deepEqual(findAll(p2.el, 'report-timeline__text')[0].children.map((n) => n.nodeType), [3]);

  // A 500: the error block, then Try again fetches again and focuses the heading.
  env = load();
  page = openHosted(env);
  env.fetches[0].reply(500, {});
  await flush();
  let errorBlock = find(page.el, 'report-timeline__error');
  assert.equal(errorBlock.hidden, false);
  assert.equal(find(errorBlock, 'report-timeline__error-title').textContent, "Couldn't load the history");
  assert.equal(find(errorBlock, 'report-timeline__error-line').textContent, 'Check your connection and try again.');
  const retry = find(errorBlock, 'report-page__retry');
  assert.equal(retry.textContent, 'Try again');
  assert.equal(find(page.el, 'report-timeline').hidden, true);
  retry.fire('click');
  assert.equal(env.fetches.length, 2, 'Try again fetches again');
  assert.equal(errorBlock.hidden, true);
  assert.equal(env.doc.activeElement.tagName, 'H2', 'Try again keeps focus inside the section');
  env.fetches[1].reply(200, eventsBody);
  await flush();
  assert.equal(findAll(page.el, 'report-timeline__row').length, 3);
  assert.equal(find(page.el, 'report-timeline').hidden, false);

  // A timeout: the fetch is aborted at 10 seconds and the error block shows.
  env = load();
  page = openHosted(env);
  env.advance(9999);
  assert.equal(env.fetches[0].opts.signal.aborted, false);
  env.advance(1);
  assert.equal(env.fetches[0].opts.signal.aborted, true);
  await flush();
  assert.equal(find(page.el, 'report-timeline__error').hidden, false);

  // Offline: the offline sentence and no request.
  env = load({ online: false });
  page = openHosted(env);
  await flush();
  assert.equal(env.fetches.length, 0, 'offline sends nothing');
  errorBlock = find(page.el, 'report-timeline__error');
  assert.equal(errorBlock.hidden, false);
  assert.equal(find(errorBlock, 'report-timeline__error-line').textContent,
    "You're offline, so the history can't load. Try again when you have a signal.");

  // A 404: the whole history section is hidden.
  env = load();
  page = openHosted(env);
  env.fetches[0].reply(404, { error: { field: 'report', message: 'This report is no longer available.' } });
  await flush();
  assert.equal(find(page.el, 'report-page__timeline').hidden, true);
  assert.equal(find(page.el, 'report-timeline__error').hidden, true);

  // A background refresh that fails keeps the rows it has.
  env = load();
  page = openHosted(env);
  env.fetches[0].reply(200, eventsBody);
  await flush();
  page.update(report({ trust: { confirmed_places: 5, disputed_places: 0 } }));
  env.fetches[1].reply(500, {});
  await flush();
  assert.equal(findAll(page.el, 'report-timeline__row').length, 3);
  assert.equal(find(page.el, 'report-timeline__error').hidden, true);
});

test('when it fetches', async () => {
  const env = load();
  const page = env.Page.create(report());
  // Open on a page no host has shown fetches nothing.
  page.open();
  assert.equal(env.fetches.length, 0);
  assert.equal(env.intervals(), 0);
  page.close();

  // Hosted then opened: one fetch and one interval.
  page.setHosted(true);
  assert.equal(env.fetches.length, 0, 'hosting alone fetches nothing');
  page.open();
  assert.equal(env.fetches.length, 1);
  assert.equal(env.intervals(), 1);
  page.open();
  assert.equal(env.intervals(), 1, 'a second open never starts a second interval');
  env.fetches.forEach((c) => { if (!c.settled) { c.reply(200, eventsBody); } });
  await flush();
  const base = env.fetches.length;

  // An unchanged signature does not refetch, a changed one does, once.
  page.update(report());
  assert.equal(env.fetches.length, base);
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 0 } }));
  assert.equal(env.fetches.length, base + 1);
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 0 } }));
  assert.equal(env.fetches.length, base + 1);
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 1 } }));
  assert.equal(env.fetches.length, base + 2);
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 1 }, visibility: 'hidden' }));
  assert.equal(env.fetches.length, base + 3);
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 1 }, visibility: 'hidden', view: 'resolved' }));
  assert.equal(env.fetches.length, base + 4);
  env.fetches.forEach((c) => { if (!c.settled) { c.reply(200, eventsBody); } });
  await flush();

  // The interval fetches while visible and skips while hidden.
  const before = env.fetches.length;
  env.advance(30000);
  assert.equal(env.fetches.length, before + 1, 'the 30 second poll');
  env.fetches.forEach((c) => { if (!c.settled) { c.reply(200, eventsBody); } });
  await flush();
  env.doc.visibilityState = 'hidden';
  env.advance(30000);
  assert.equal(env.fetches.length, before + 1, 'nothing while the tab is hidden');
  env.doc.visibilityState = 'visible';

  // Close stops the interval; a hidden host stops it too.
  page.close();
  assert.equal(env.intervals(), 0);
  env.advance(60000);
  assert.equal(env.fetches.length, before + 1);
  page.open();
  assert.equal(env.intervals(), 1);
  page.setHosted(false);
  assert.equal(env.intervals(), 0, 'a page no host shows polls nothing');
  assert.equal(page.el.hidden, true);
  assert.equal(page.share.hidden, true);
});

test('a late answer after close is dropped', async () => {
  const env = load();
  const page = openHosted(env);
  page.close();
  env.fetches[0].reply(200, eventsBody);
  await flush();
  assert.equal(findAll(page.el, 'report-timeline__text').length, 0, 'a closed page draws nothing from an old answer');
});

test('time words', () => {
  const env = load();
  const fmt = env.Page.formatTimelineTime;
  assert.equal(typeof fmt, 'function');
  const day = (y, m, d, h, min, s = 0) => new Date(y, m, d, h, min, s);
  const now = day(2026, 9, 26, 15, 0); // a Monday
  assert.equal(fmt(day(2026, 9, 26, 14, 10).toISOString(), now), '2:10 pm');
  assert.equal(fmt(day(2026, 9, 26, 0, 5).toISOString(), now), '12:05 am');
  assert.equal(fmt(day(2026, 9, 26, 12, 0).toISOString(), now), '12:00 pm');
  assert.equal(fmt(day(2026, 9, 26, 9, 7).toISOString(), now), '9:07 am');
  // Another day: the short weekday first. 2026-10-26 is a Monday.
  assert.equal(fmt(day(2026, 9, 26, 14, 10).toISOString(), day(2026, 9, 27, 9, 0)), 'Mon 2:10 pm');
  assert.equal(fmt(day(2026, 9, 25, 23, 59).toISOString(), day(2026, 9, 27, 9, 0)), 'Sun 11:59 pm');
  // Your own line made just now.
  const justNow = day(2026, 9, 26, 14, 59, 40).toISOString();
  assert.equal(fmt(justNow, now, true), 'Now');
  assert.equal(fmt(justNow, now, false), '2:59 pm');
  assert.equal(fmt(day(2026, 9, 26, 14, 58, 0).toISOString(), now, true), '2:58 pm', 'older than a minute is a clock time');
  assert.equal(fmt('not a time', now), '');
});

test('share hidden without the window script', () => {
  let env = load();
  let page = env.Page.create(report());
  page.setHosted(true);
  assert.equal(page.share.hidden, true, 'no PinalertShare, no Share button');
  page.update(report());
  assert.equal(page.share.hidden, true);

  env = load({ share: true });
  page = env.Page.create(report({ category: 'flood' }));
  assert.equal(page.share.hidden, true, 'not shown before a host shows the page');
  page.setHosted(true);
  assert.equal(page.share.hidden, false);
  const event = page.share.fire('click');
  assert.equal(event.stopped, true);
  assert.equal(env.sandbox.PinalertShare.calls.length, 1);
  assert.deepEqual({ ...env.sandbox.PinalertShare.calls[0], opener: undefined }, { reportId: 'r1', category: 'flood', opener: undefined });
  assert.equal(env.sandbox.PinalertShare.calls[0].opener, page.share);
  assert.equal(page.share.hasAttribute('aria-disabled'), false, 'Share is never greyed by distance');
});

test('the page script has no markup sink', () => {
  assert.equal(/innerHTML|outerHTML|insertAdjacentHTML|document\.write/.test(pageSource), false);
});

// ---------------------------------------------------------------------------
// Child order across a resize (research Pitfall 5b)
// ---------------------------------------------------------------------------

function buildOrderFixture() {
  const doc = { createElement(tag) { return new FakeEl(doc, tag); } };
  const make = (cls) => { const n = doc.createElement('div'); n.className = cls; return n; };
  const body = make('popup-card__body');
  const header = make('header');
  const title = make('title');
  const meta = make('meta');
  const trust = make('trust');
  const fade = make('fade');
  const actions = make('actions');
  const muteEl = make('mute');
  const muteError = make('mute-error');
  const flag = make('flag');
  const pageEl = make('page');
  // Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the bubble's bottom row, holding the Comments symbol, Flag and Open full report.
  const endRow = make('end-row');
  const commentsEl = make('comments');
  const openEl = make('open');
  // Amended 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag there for these cards"): More and its menu are the bubble's top tools, outside the bottom row (a body child at the top, so not in this fixture's body), and the card knows the title, which the Stop updates error line is placed before in the full report.
  const moreEl = make('more');
  const menuEl = make('menu');
  // Added 2026-11-28 (quick 261128-0cw): the badge row inside the header.
  const pills = make('pills');
  pills.appendChild(make('badge'));
  pills.appendChild(make('severity'));
  header.appendChild(pills);
  // Amended 2026-12-07 (owner, quick 261207-t68: "those 3 dots are gonna be on the top, right? Not anywhere"): the bottom row is Comments at the left and Open full report at the right, with Flag in it as built until arrangeCard moves it.
  [header, title, meta, trust, fade, actions, endRow, pageEl].forEach((n) => body.appendChild(n));
  actions.appendChild(muteEl);
  actions.appendChild(muteError);
  endRow.appendChild(commentsEl);
  endRow.appendChild(flag);
  endRow.appendChild(openEl);
  const card = {
    title,
    moreButton: moreEl,
    moreMenu: menuEl,
    trust: { el: trust },
    fade,
    actions,
    endRow,
    openRow: openEl,
    pills,
    mute: { el: muteEl, error: muteError },
    flag: { el: flag },
    page: { el: pageEl }
  };
  return { body, card, pills, endRow, menu: menuEl, names: () => body.children.map((n) => n.className) };
}

test('child order across a resize', () => {
  const source = between(mapSource, '  function arrangeCard(card, phone) {', '\n  }\n') + '\n  }\n';
  const sandbox = {};
  vm.createContext(sandbox);
  vm.runInContext(source + '\nthis.arrangeCard = arrangeCard;', sandbox, { filename: 'arrangeCard' });

  // Amended 2026-11-28 (owner, quick 261128-0cw): in the full report (the
  // phone and the laptop panel) Flag is the last child of the badge row and
  // Stop updates with its error line follow the page node, under the history;
  // in the laptop bubble all three are back at the end of the actions block.
  // setFlagShort is told which, on every placement.
  const fixture = buildOrderFixture();
  const shortCalls = [];
  // Amended 2026-12-07 (owner, quick 261207-t68: "keep the bell also small just the button is fine ig"): Stop updates is told too, true in the full report and false in the bubble, on every placement.
  sandbox.window = {
    PinalertFlag: { setFlagShort(control, on) { shortCalls.push([control.el.className, on]); } },
    PinalertMute: { setMuteShort(control, on) { shortCalls.push([control.el.className, on]); } }
  };
  // Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the bottom row sits between the actions and the page; in the bubble Flag is its small symbol between the Comments symbol and Open full report, and setFlagShort is told true on every placement.
  // Amended 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag there for these cards"): in the full report Stop updates then Flag end the badge row and the Stop updates error line sits under the header; in the bubble both are rows of the More menu (role menuitem), the error line sits just above the bottom row, and the short form is asked for in the full report only.
  const pane = ['header', 'mute-error', 'title', 'meta', 'fade', 'actions', 'trust', 'end-row', 'page'];
  // Amended 2026-12-07 (owner: "middle", then "this is looking off"): the bubble row sits under the trust block, and the Stop updates error line above the trust block.
  // Amended 2026-12-07 (owner: "Fades in 1 hour. That line is like, should be closer to whatever the top option is", "make it a little bit more specific"): the fade line under the time line, the actions after the trust block, the two buttons last.
  const bubble = ['header', 'title', 'meta', 'mute-error', 'fade', 'trust', 'actions', 'end-row', 'page'];
  const menuNames = () => fixture.menu.children.map((n) => n.className);
  const pillNames = () => fixture.pills.children.map((n) => n.className);
  const actionNames = () => fixture.card.actions.children.map((n) => n.className);
  const endNames = () => fixture.endRow.children.map((n) => n.className);
  sandbox.arrangeCard(fixture.card, true);
  assert.deepEqual(fixture.names(), pane, 'the pane order: the Stop updates error line under the header');
  // Amended 2026-12-07 (owner, on the full report: "When we open the full report, it should still be in those 3 dots. The flag and that bell thing"): in the full report too Stop updates then Flag are rows of the More menu (role menuitem), the badge row keeps the chips, and the short form is never asked for.
  assert.deepEqual(pillNames(), ['badge', 'severity'], 'the badge row keeps the chips only');
  assert.deepEqual(actionNames(), [], 'nothing left in the actions block');
  assert.deepEqual(menuNames(), ['mute', 'flag'], 'the menu holds Stop updates then Flag');
  assert.deepEqual(endNames(), ['comments', 'open'], 'the end row keeps Comments and Open full report');
  assert.equal(fixture.card.mute.el.getAttribute('role'), 'menuitem');
  assert.equal(fixture.card.flag.el.getAttribute('role'), 'menuitem');
  // Amended 2026-12-07 (owner: "short"): the menu rows are short, so true on every placement.
  assert.deepEqual(shortCalls.splice(0), [['flag', true], ['mute', true]]);

  sandbox.arrangeCard(fixture.card, false);
  assert.equal(fixture.body.lastChild.className, 'page', 'the laptop bubble leaves the page last');
  assert.deepEqual(fixture.names(), bubble);
  assert.deepEqual(actionNames(), [], 'the bubble keeps nothing in the actions block');
  assert.deepEqual(menuNames(), ['mute', 'flag'], 'the bubble menu holds Stop updates then Flag');
  assert.equal(fixture.card.mute.el.getAttribute('role'), 'menuitem');
  assert.equal(fixture.card.flag.el.getAttribute('role'), 'menuitem');
  assert.deepEqual(endNames(), ['comments', 'open']);
  assert.deepEqual(pillNames(), ['badge', 'severity']);
  // Amended 2026-12-07 (owner: "short"): the menu rows are short, so true on every placement.
  assert.deepEqual(shortCalls.splice(0), [['flag', true], ['mute', true]]);

  for (let i = 0; i < 3; i += 1) {
    sandbox.arrangeCard(fixture.card, true);
  }
  assert.deepEqual(fixture.names(), pane, 'back to the pane after a resize, three placements');
  assert.deepEqual(pillNames(), ['badge', 'severity']);
  assert.deepEqual(menuNames(), ['mute', 'flag']);
  assert.equal(fixture.card.mute.el.getAttribute('role'), 'menuitem');
  assert.deepEqual(endNames(), ['comments', 'open']);
  for (let i = 0; i < 3; i += 1) {
    sandbox.arrangeCard(fixture.card, false);
  }
  assert.deepEqual(fixture.names(), bubble, 'three bubble placements');
  assert.deepEqual(actionNames(), []);
  assert.deepEqual(menuNames(), ['mute', 'flag']);
  assert.deepEqual(endNames(), ['comments', 'open']);
  // More's menu is a body child at the top in the real card, so it is walked with the body here.
  const all = walk(fixture.body).concat(walk(fixture.menu)).map((n) => n.className);
  for (const name of ['mute', 'mute-error', 'flag', 'page', 'trust', 'fade', 'end-row', 'comments', 'open']) {
    assert.equal(all.filter((c) => c === name).length, 1, 'one ' + name);
  }
});

// Amended 2026-10-29 by Phase 8 plan 16 (D-02): the page builds the comments
// section into its mount point and forwards update, open and close, only while
// a host shows it.
test('the comments section is built into the mount and follows the page', () => {
  const env = load({ comments: true });
  const page = env.Page.create(report());
  const views = env.sandbox.PinalertComments.views;
  assert.equal(views.length, 1, 'one comments section per page');
  // Amended 2026-11-28 (owner, quick 261128-0cw): the mount sits in the
  // comments host, not in el.
  const mount = find(page.commentsHost, 'report-page__comments');
  assert.equal(views[0].mount, mount, 'built into the page mount point');
  assert.equal(views[0].rep.id, 'r1');
  page.open();
  assert.deepEqual(views[0].calls, [], 'not hosted: the comments fetch nothing');
  page.setHosted(true);
  assert.deepEqual(views[0].calls, ['open'], 'hosted and open: the comments open');
  page.update(report({ comment_count: 3 }));
  assert.deepEqual(views[0].calls, ['open', 'update:r1']);
  page.setHosted(false);
  assert.equal(views[0].calls[views[0].calls.length - 1], 'close');
  page.setHosted(true);
  page.close();
  assert.equal(views[0].calls[views[0].calls.length - 1], 'close');
});

// ---- review fix IN-B06 (2026-10-29): the history refreshes when the tab comes
// back, and the listener goes with the page's close. ----

test('IN-B06: the history refreshes when the tab comes back, and not after close', () => {
  const env = load();
  const page = openHosted(env);
  env.fetches.forEach((c) => { if (!c.settled) { c.reply(200, { events: [] }); } });
  const before = env.fetches.length;
  env.doc.visibilityState = 'visible';
  env.doc.dispatch('visibilitychange');
  assert.equal(env.fetches.length, before + 1, 'the history is asked for again');
  page.close();
  assert.equal((env.doc.listeners.visibilitychange || []).length, 0, 'the listener is removed on close');
});

// ---- quick 261127-03h (owner 2026-11-27): the report page on the Demo page.
// The history goes to the visit's sandbox base, Share never shows, and a Demo
// page with no usable base sends nothing (fail closed, CR-B02). ----

test('03h: on the Demo page the history goes to the Demo base', async () => {
  const env = load({ demo: true });
  const page = openHosted(env);
  assert.equal(env.fetches.length, 1);
  assert.equal(env.fetches[0].address, DEMO_BASE + '/reports/r1/timeline');
  env.fetches[0].reply(200, eventsBody);
  await flush();
  assert.equal(findAll(page.el, 'report-timeline__row').length, 3);
});

test('03h: Share stays hidden on the Demo page even with the Share script', () => {
  const env = load({ demo: true, share: true });
  const page = openHosted(env);
  assert.equal(page.share.hidden, true, 'no Share on the Demo page');
  page.update(report({ trust: { confirmed_places: 2, disputed_places: 0 } }));
  assert.equal(page.share.hidden, true, 'still none after an update');
  // The carrier alone says Demo too.
  const carrierOnly = load({ demoCarrier: true, share: true });
  carrierOnly.sandbox.PinalertApiBase = DEMO_BASE;
  const other = openHosted(carrierOnly);
  assert.equal(other.share.hidden, true, 'data-demo="1" alone hides Share');
});

test('03h: a Demo page with no usable base sends no request and shows the error block', async () => {
  const env = load({ demoCarrier: true });
  const page = openHosted(env);
  assert.equal(env.fetches.length, 0, 'nothing is sent, never to /api');
  const errorBlock = find(page.el, 'report-timeline__error');
  assert.equal(errorBlock.hidden, false);
  assert.equal(find(errorBlock, 'report-timeline__error-line').textContent, 'Check your connection and try again.');
  find(errorBlock, 'report-page__retry').fire('click');
  assert.equal(env.fetches.length, 0, 'Try again sends nothing either');
  env.advance(30000);
  assert.equal(env.fetches.length, 0, 'the poll sends nothing');
});

// ---------------------------------------------------------------------------
// Quick 261128-0cw (owner 2026-11-28: "i wish the comments open on the side"):
// the comments host, the tools row, the Comments button and the column.
// ---------------------------------------------------------------------------

function columnPage(env, rep = report({ comment_count: 4 }), mode = 'column') {
  const changes = [];
  const page = env.Page.create(rep, { onCommentsChange: (open, m, reason) => changes.push([open, m, reason]) });
  page.setHosted(true);
  page.setCommentsMode(mode);
  return { page, changes, toggle: find(page.tools, 'report-page__comments-toggle'), host: page.commentsHost };
}

test('0cw: the host is built once and holds the mount and the comments; el holds only the history', () => {
  const env = load({ comments: true, share: true });
  const { page, host } = columnPage(env);
  assert.ok(host.hasClass('report-comments'));
  assert.equal(host.tagName, 'DIV');
  assert.match(host.id, /^report-comments-\d+$/);
  assert.equal(host.hidden, true, 'born hidden');
  const mount = host.children[0];
  assert.ok(mount.hasClass('report-page') && mount.hasClass('report-page__comments'), 'the mount keeps the report-page scope');
  assert.equal(mount.getAttribute('data-report-id'), 'r1');
  assert.equal(find(mount, 'comments'), env.sandbox.PinalertComments.views[0].el);
  assert.equal(page.el.children.length, 1);
  assert.ok(page.el.children[0].hasClass('report-page__timeline'));
  assert.equal(env.sandbox.PinalertComments.views[0].opts.closeLabel, 'Close comments');
});

test('0cw: the tools row is Share, then the Comments button', () => {
  const env = load({ comments: true, share: true });
  const { page, toggle, host } = columnPage(env);
  assert.ok(page.tools.hasClass('report-page__tools'));
  assert.deepEqual(page.tools.children, [page.share, toggle]);
  assert.equal(toggle.tagName, 'BUTTON');
  assert.ok(toggle.hasClass('vote-btn'));
  assert.equal(toggle.getAttribute('type'), 'button');
  assert.equal(toggle.getAttribute('aria-controls'), host.id);
  assert.equal(toggle.children[0].textContent, 'Comments');
  assert.equal(page.tools.hidden, false);
  page.setHosted(false);
  assert.equal(page.tools.hidden, true, 'the bubble shows no tools row');
});

test('0cw: the column opens with the report and says so', () => {
  const env = load({ comments: true });
  const { page, changes, toggle, host } = columnPage(env);
  assert.equal(host.hidden, true, 'not open before the report opens');
  page.open();
  assert.equal(host.hidden, false);
  assert.equal(page.commentsOpen(), true);
  assert.equal(toggle.getAttribute('aria-expanded'), 'true');
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column');
  assert.deepEqual(changes, [[true, 'column', 'report']]);
  assert.equal(env.doc.activeElement, null, 'opening with the report moves no focus');
});

test('0cw: the X closes the column and focus goes to the button when it was inside', () => {
  const env = load({ comments: true });
  const { page, changes, toggle, host } = columnPage(env);
  page.open();
  const view = env.sandbox.PinalertComments.views[0];
  view.heading.focus();
  view.closeButton.fire('click');
  assert.equal(host.hidden, true);
  assert.equal(toggle.getAttribute('aria-expanded'), 'false');
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
  assert.equal(env.doc.activeElement, toggle);
  assert.deepEqual(changes[changes.length - 1], [false, 'column', 'reader']);
  // Focus elsewhere in the report stays where it is.
  toggle.fire('click');
  assert.equal(host.hidden, false);
  const other = env.doc.createElement('button');
  env.doc.body.appendChild(other);
  other.focus();
  view.closeButton.fire('click');
  assert.equal(env.doc.activeElement, other, 'focus the reader put elsewhere stays there');
});

test('0cw: the button toggles the column', () => {
  const env = load({ comments: true });
  const { page, changes, toggle, host } = columnPage(env);
  page.open();
  const evt = toggle.fire('click');
  assert.equal(evt.stopped, true);
  assert.equal(host.hidden, true);
  assert.equal(toggle.getAttribute('aria-expanded'), 'false');
  toggle.fire('click');
  assert.equal(host.hidden, false);
  assert.equal(toggle.getAttribute('aria-expanded'), 'true');
  assert.deepEqual(changes.slice(1), [[false, 'column', 'reader'], [true, 'column', 'reader']]);
  const key = toggle.fire('keydown', { key: 'Enter' });
  assert.equal(key.stopped, true, 'Enter stops at the button');
});

test('0cw: a close and an open in the same turn end open with the column mark', () => {
  const env = load({ comments: true });
  const a = columnPage(env, report({ id: 'r1' }));
  const b = columnPage(env, report({ id: 'r2' }));
  a.page.open();
  // A switch: the old report closes, the new one opens.
  a.page.close();
  b.page.open();
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column');
  // The other order: the new one opens first, then the old one closes.
  b.page.close();
  a.page.open();
  b.page.close();
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column', 'a late close never takes the mark of the open page');
  a.page.close();
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
});

test('0cw: mode none keeps the comments hidden, and the button opens nothing', () => {
  const env = load({ comments: true });
  const { page, changes, toggle, host } = columnPage(env, report(), 'none');
  page.open();
  assert.equal(host.hidden, true);
  toggle.fire('click');
  assert.equal(host.hidden, true);
  assert.equal(changes.length, 0);
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
});

test('0cw: a placement that does not change the mode never reopens a column the reader closed', () => {
  const env = load({ comments: true });
  const { page, toggle, host, changes } = columnPage(env);
  page.open();
  toggle.fire('click');
  assert.equal(host.hidden, true);
  for (let i = 0; i < 3; i += 1) {
    page.setHosted(true);
    page.setCommentsMode('column');
  }
  assert.equal(host.hidden, true, 'a resize inside the laptop width keeps it closed');
  assert.equal(changes.length, 2);
  // A new open of the full report opens it again.
  page.close();
  page.open();
  assert.equal(host.hidden, false);
});

test('0cw: the count follows the comments heading; none reads Comments', () => {
  const env = load({ comments: true });
  const { page, toggle } = columnPage(env, report({ comment_count: 5 }));
  const count = find(toggle, 'report-page__comments-count');
  assert.equal(count.textContent, '5');
  assert.equal(count.hidden, false);
  assert.equal(toggle.getAttribute('aria-label'), 'Comments, 5');
  const view = env.sandbox.PinalertComments.views[0];
  view.tell(6);
  assert.equal(count.textContent, '6');
  assert.equal(toggle.getAttribute('aria-label'), 'Comments, 6');
  view.tell(0);
  assert.equal(count.textContent, '');
  assert.equal(count.hidden, true);
  assert.equal(toggle.getAttribute('aria-label'), 'Comments');
  assert.ok(toggle.getAttribute('aria-label').startsWith(toggle.children[0].textContent), 'the name starts with the visible word');
  const fresh = columnPage(load({ comments: true }), report({ comment_count: 0 }));
  assert.equal(fresh.toggle.getAttribute('aria-label'), 'Comments');
  assert.equal(page.commentsOpen(), false);
});

test('0cw: twenty updates keep the same host, mount and button', () => {
  const env = load({ comments: true, share: true });
  const { page, toggle, host } = columnPage(env);
  page.open();
  const mount = host.children[0];
  const tools = page.tools;
  for (let i = 0; i < 20; i += 1) {
    page.update(report({ comment_count: i, trust: { confirmed_places: i % 3, disputed_places: 0 } }));
  }
  assert.equal(page.commentsHost, host);
  assert.equal(host.children[0], mount);
  assert.equal(find(page.tools, 'report-page__comments-toggle'), toggle);
  assert.equal(page.tools, tools);
  assert.equal(host.hidden, false);
});

// ---- The phone sheet (quick 261128-0cw, task 2) ----
// sheetPage puts the page in a popup container as map.js does: the scrolling
// wrapper holds the tools row and the page, Back is a sibling, and the host is
// the container's last child. The comments root gets a field and a Post
// button after the X, so the Tab wrap has a first and a last control.
function sheetPage(env, rep = report({ comment_count: 2 })) {
  const made = columnPage(env, rep, 'sheet');
  const container = env.doc.createElement('div');
  container.className = 'leaflet-popup';
  const wrapper = env.doc.createElement('div');
  wrapper.className = 'leaflet-popup-content-wrapper';
  const back = env.doc.createElement('a');
  back.className = 'leaflet-popup-close-button';
  back.setAttribute('href', '#close');
  container.appendChild(back);
  container.appendChild(wrapper);
  wrapper.appendChild(made.page.tools);
  wrapper.appendChild(made.page.el);
  container.appendChild(made.host);
  env.doc.body.appendChild(container);
  const view = env.sandbox.PinalertComments.views[env.sandbox.PinalertComments.views.length - 1];
  const field = env.doc.createElement('textarea');
  const post = env.doc.createElement('button');
  view.el.appendChild(field);
  view.el.appendChild(post);
  return { ...made, container, wrapper, back, view, field, post };
}

function fakeViewport(env, at = { offsetTop: 0, height: 844 }) {
  const vv = {
    ...at,
    handlers: {},
    addEventListener(type, fn) { (vv.handlers[type] = vv.handlers[type] || []).push(fn); },
    removeEventListener(type, fn) { vv.handlers[type] = (vv.handlers[type] || []).filter((f) => f !== fn); },
    fire(type) { (vv.handlers[type] || []).slice().forEach((fn) => fn({ type })); },
    count() { return Object.values(vv.handlers).reduce((n, list) => n + list.length, 0); }
  };
  env.sandbox.visualViewport = vv;
  return vv;
}

test('0cw sheet: a report open leaves the sheet closed', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  assert.equal(t.host.hidden, true);
  assert.equal(t.page.commentsOpen(), false);
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
  assert.equal(t.toggle.getAttribute('aria-expanded'), 'false');
});

test('0cw sheet: the button opens a modal dialog with focus on its heading and the rest inert', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.focus();
  t.toggle.fire('click');
  assert.equal(t.host.hidden, false);
  assert.equal(t.host.getAttribute('role'), 'dialog');
  assert.equal(t.host.getAttribute('aria-modal'), 'true');
  assert.equal(t.host.getAttribute('aria-labelledby'), t.view.heading.id);
  assert.ok(env.doc.activeElement === t.view.heading, 'focus starts on the heading');
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'sheet');
  assert.equal(t.wrapper.hasAttribute('inert'), true, 'the report under it is inert');
  assert.equal(t.back.hasAttribute('inert'), true, 'Back too');
  assert.equal(t.host.hasAttribute('inert'), false);
  assert.equal(env.doc.body.hasAttribute('inert'), false, 'nothing outside the popup container');
  assert.deepEqual(t.changes[t.changes.length - 1], [true, 'sheet', 'reader']);
});

test('0cw sheet: Tab wraps inside the sheet both ways, from the heading too', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.fire('click');
  const tab = (shiftKey) => {
    let prevented = false;
    t.host.fire('keydown', { key: 'Tab', shiftKey, preventDefault() { prevented = true; } });
    return prevented;
  };
  // From the heading: Shift+Tab goes to the last control, Tab to the first.
  assert.equal(tab(true), true);
  assert.ok(env.doc.activeElement === t.post, 'Shift+Tab from the heading lands on the last control');
  assert.equal(tab(false), true);
  assert.ok(env.doc.activeElement === t.view.closeButton, 'Tab from the last control goes to the first');
  assert.equal(tab(true), true);
  assert.ok(env.doc.activeElement === t.post, 'Shift+Tab from the first goes to the last');
  t.field.focus();
  assert.equal(tab(false), false, 'a Tab in the middle is left to the browser');
  // Closed, the listener does nothing.
  t.view.closeButton.fire('click');
  t.field.focus();
  assert.equal(tab(false), false);
});

test('0cw sheet: the X closes it, takes inert away first and puts focus on the button', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.focus();
  t.toggle.fire('click');
  t.field.focus();
  t.view.closeButton.fire('click');
  assert.equal(t.host.hidden, true);
  assert.equal(t.wrapper.hasAttribute('inert'), false);
  assert.equal(t.back.hasAttribute('inert'), false);
  for (const name of ['role', 'aria-modal', 'aria-labelledby']) {
    assert.equal(t.host.hasAttribute(name), false, name + ' is gone');
  }
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
  assert.ok(env.doc.activeElement === t.toggle, 'focus is back on the Comments button (it was refused under inert)');
  assert.equal(t.toggle.getAttribute('aria-expanded'), 'false');
  assert.deepEqual(t.changes[t.changes.length - 1], [false, 'sheet', 'reader']);
});

test('0cw sheet: a sibling that was inert before the sheet opened stays inert after it closes', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.back.setAttribute('inert', '');
  t.page.open();
  t.toggle.fire('click');
  t.view.closeButton.fire('click');
  assert.equal(t.back.hasAttribute('inert'), true);
  assert.equal(t.wrapper.hasAttribute('inert'), false);
});

test('0cw sheet: it follows the visual viewport while open, and close clears it and the listeners', () => {
  const env = load({ comments: true });
  const vv = fakeViewport(env, { offsetTop: 0, height: 844 });
  const t = sheetPage(env);
  t.page.open();
  assert.equal(vv.count(), 0, 'nothing listens while closed');
  t.toggle.fire('click');
  assert.equal(t.host.style.top, '0px', 'set at once on open');
  assert.equal(t.host.style.height, '844px');
  assert.equal(t.host.style.bottom, 'auto');
  vv.offsetTop = 120;
  vv.height = 400;
  vv.fire('resize');
  assert.equal(t.host.style.top, '120px');
  assert.equal(t.host.style.height, '400px');
  vv.offsetTop = 140;
  vv.fire('scroll');
  assert.equal(t.host.style.top, '140px');
  t.view.closeButton.fire('click');
  assert.equal(t.host.style.top, '');
  assert.equal(t.host.style.height, '');
  assert.equal(t.host.style.bottom, '');
  assert.equal(vv.count(), 0, 'the listeners are gone');
});

test('0cw sheet: the report closing under the open sheet closes it with no focus move', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.fire('click');
  t.page.close();
  assert.equal(t.host.hidden, true);
  assert.equal(t.wrapper.hasAttribute('inert'), false);
  assert.equal(t.host.hasAttribute('role'), false);
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false);
  assert.ok(env.doc.activeElement === t.view.heading, 'a close the reader did not make moves no focus');
  assert.deepEqual(t.changes[t.changes.length - 1], [false, 'sheet', 'report']);
  // A placement to the laptop panel with the sheet open closes it the same way.
  t.page.open();
  t.toggle.fire('click');
  t.page.setCommentsMode('column');
  assert.equal(t.wrapper.hasAttribute('inert'), false);
  assert.equal(t.host.hasAttribute('aria-modal'), false);
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column', 'the column opens instead');
});

test('0cw sheet: the comments are not at the foot of the phone report', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  assert.equal(find(t.wrapper, 'report-page__comments'), null, 'no comments inside the scrolling report');
  assert.equal(find(t.wrapper, 'comments'), null);
  assert.equal(t.container.lastChild, t.host);
});

// ---- The history newest first, the action word in semibold, the icon Share
// (quick 261128-0cw, task 3) ----

const fourEvents = {
  events: [
    { kind: 'posted', tone: 'neutral', text: 'Posted as Critical.', at: '2026-10-29T08:00:00Z', yours: false },
    { kind: 'confirmed', tone: 'good', text: 'Confirmed from a second spot.', at: '2026-10-29T08:10:00Z', yours: false },
    { kind: 'yours', tone: 'good', text: 'You confirmed it.', at: '2026-10-29T08:15:00Z', yours: true },
    { kind: 'reopened', tone: 'neutral', text: 'No longer marked Disputed.', at: '2026-10-29T08:20:00Z', yours: false }
  ]
};

test('0cw history: four events oldest first from the server come out newest first, dot, text, time', async () => {
  const env = load();
  const page = openHosted(env);
  const skeleton = findAll(page.el, 'report-timeline__row--skeleton')[0];
  assert.deepEqual(skeleton.children.map((n) => n.className.split(' ').pop()),
    ['report-timeline__bar--dot', 'report-timeline__bar--text', 'report-timeline__bar--time'], 'the skeleton follows the same order');
  env.fetches[0].reply(200, fourEvents);
  await flush();
  const rows = findAll(page.el, 'report-timeline__row');
  assert.deepEqual(rows.map((r) => find(r, 'report-timeline__text').textContent),
    ['No longer marked Disputed.', 'You confirmed it.', 'Confirmed from a second spot.', 'Posted as Critical.']);
  rows.forEach((row) => {
    assert.deepEqual(row.children.map((n) => n.className.split(' ')[0]),
      ['report-timeline__dot', 'report-timeline__text', 'report-timeline__time'], 'the sentence is read before its time');
  });
  const list = find(page.el, 'report-timeline');
  assert.equal(list.hasAttribute('reversed'), false, 'the order is the DOM order, not ol reversed');
});

test('0cw history: the action word from the kind in a strong, the sentence unchanged', async () => {
  const env = load();
  const page = openHosted(env);
  env.fetches[0].reply(200, fourEvents);
  await flush();
  const texts = findAll(page.el, 'report-timeline__text');
  const strongOf = (node) => node.children.filter((n) => n.tagName === 'STRONG');
  // Confirmed from a second spot.
  const confirmed = texts[2];
  assert.deepEqual(strongOf(confirmed).map((n) => n.textContent), ['Confirmed']);
  assert.equal(confirmed.children[0].tagName, 'STRONG', 'the word starts the sentence');
  assert.equal(confirmed.children[1].nodeType, 3);
  assert.equal(confirmed.textContent, 'Confirmed from a second spot.');
  assert.deepEqual(strongOf(texts[3]).map((n) => n.textContent), ['Posted']);
  // Kind yours and a sentence that does not start with its kind's word: no strong.
  assert.equal(strongOf(texts[1]).length, 0, 'You confirmed it. has no bold word');
  assert.equal(strongOf(texts[0]).length, 0, 'No longer marked Disputed. has no bold word');
  texts.forEach((t, i) => {
    assert.equal(t.textContent, fourEvents.events[fourEvents.events.length - 1 - i].text, 'textContent equals the server sentence');
    walk(t).slice(1).forEach((n) => assert.ok(n.nodeType === 3 || n.tagName === 'STRONG', 'only text nodes and a strong'));
  });
  // A kind word that is only a prefix of another word is not bold.
  const env2 = load();
  const p2 = openHosted(env2);
  env2.fetches[0].reply(200, { events: [{ kind: 'faded', tone: 'neutral', text: 'Fadedness.', at: '2026-10-29T08:00:00Z' }] });
  await flush();
  assert.equal(strongOf(find(p2.el, 'report-timeline__text')).length, 0);
});

test('0cw history: a refresh with the same words writes nothing', async () => {
  const env = load();
  const page = openHosted(env);
  env.fetches[0].reply(200, fourEvents);
  await flush();
  const texts = findAll(page.el, 'report-timeline__text');
  const before = texts.map((t) => t.children.slice());
  page.update(report({ trust: { confirmed_places: 4, disputed_places: 0 } }));
  env.fetches[1].reply(200, fourEvents);
  await flush();
  findAll(page.el, 'report-timeline__text').forEach((t, i) => {
    assert.equal(t, texts[i], 'the same text node');
    assert.equal(t.children.length, before[i].length);
    t.children.forEach((c, j) => assert.ok(c === before[i][j], 'row ' + i + ' child ' + j + ' was not rewritten'));
  });
  // A new event at the end of the server list becomes the new first row.
  page.update(report({ trust: { confirmed_places: 5, disputed_places: 1 } }));
  env.fetches[2].reply(200, { events: [...fourEvents.events,
    { kind: 'disputed', tone: 'bad', text: 'Disputed by someone nearby.', at: '2026-10-29T08:30:00Z' }] });
  await flush();
  const first = findAll(page.el, 'report-timeline__text')[0];
  assert.equal(first.textContent, 'Disputed by someone nearby.');
  assert.equal(first.children[0].tagName, 'STRONG');
  assert.equal(findAll(page.el, 'report-timeline__row').length, 5);
});

test('0cw: Share has no visible words and is named and titled Share, and still opens the Share window', () => {
  const env = load({ share: true });
  const page = openHosted(env);
  assert.equal(page.share.hidden, false);
  assert.equal(page.share.textContent, '');
  assert.equal(page.share.getAttribute('aria-label'), 'Share');
  assert.equal(page.share.getAttribute('title'), 'Share');
  page.share.fire('click');
  assert.equal(env.sandbox.PinalertShare.calls.length, 1);
  assert.ok(env.sandbox.PinalertShare.calls[0].opener === page.share, 'focus returns to the icon button');
});

// Added 2026-11-28 (quick 261128-0cw, found in the live check): opening or
// closing the laptop comments column resizes the map, and every map resize
// places the card again. A move of a node that is already in place took the
// focus off the Comments button (the browser drops focus from a moved node),
// so arrangeCard moves a node only when it is not where it belongs.
test('0cw: a repeat placement moves no node, so focus stays where it is', () => {
  const source = between(mapSource, '  function arrangeCard(card, phone) {', '\n  }\n') + '\n  }\n';
  const sandbox = { window: {} };
  vm.createContext(sandbox);
  vm.runInContext(source + '\nthis.arrangeCard = arrangeCard;', sandbox, { filename: 'arrangeCard' });
  for (const phone of [true, false]) {
    const fixture = buildOrderFixture();
    sandbox.arrangeCard(fixture.card, phone);
    let moves = 0;
    for (const node of walk(fixture.body)) {
      const insert = node.insertBefore.bind(node);
      const append = node.appendChild.bind(node);
      node.insertBefore = (n, r) => { moves += 1; return insert(n, r); };
      node.appendChild = (n) => { moves += 1; return append(n); };
    }
    const before = walk(fixture.body).map((n) => n.className).join(',');
    for (let i = 0; i < 3; i += 1) {
      sandbox.arrangeCard(fixture.card, phone);
    }
    assert.equal(moves, 0, (phone ? 'the pane' : 'the bubble') + ': no node is moved when all are in place');
    assert.equal(walk(fixture.body).map((n) => n.className).join(','), before);
  }
});

// Added 2026-11-28 (quick 261128-0cw, found in the live check): Safari's Tab
// skips buttons by default, so from the field focus went past the sheet to the
// map behind. While the sheet is open a focusin listener brings it back: to
// the first control, or the last after Shift+Tab; a dialog opened from the
// sheet (Delete, Block) or a locked page (the Flag dialog) keeps its focus.
test('0cw sheet: focus that leaves the open sheet comes back, but not from a dialog it opened', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.fire('click');
  const focusin = () => (env.doc.listeners.focusin || []);
  assert.equal(focusin().length, 1, 'listening while open');
  const outside = env.doc.createElement('button');
  env.doc.body.appendChild(outside);
  outside.focus();
  focusin().forEach((fn) => fn({ type: 'focusin', target: outside }));
  assert.ok(env.doc.activeElement === t.view.closeButton, 'back to the first control');
  t.host.fire('keydown', { key: 'Tab', shiftKey: true, preventDefault() {} });
  t.field.focus();
  t.host.fire('keydown', { key: 'Tab', shiftKey: true, preventDefault() {} });
  outside.focus();
  focusin().forEach((fn) => fn({ type: 'focusin', target: outside }));
  assert.ok(env.doc.activeElement === t.post, 'after Shift+Tab, back to the last control');
  const dialog = env.doc.createElement('dialog');
  const yes = env.doc.createElement('button');
  dialog.appendChild(yes);
  env.doc.body.appendChild(dialog);
  yes.focus();
  focusin().forEach((fn) => fn({ type: 'focusin', target: yes }));
  assert.ok(env.doc.activeElement === yes, 'a dialog opened from the sheet keeps its focus');
  env.doc.documentElement.setAttribute('data-modal-open', 'true');
  outside.focus();
  focusin().forEach((fn) => fn({ type: 'focusin', target: outside }));
  assert.ok(env.doc.activeElement === outside, 'a locked page (the Flag dialog) keeps its focus');
  env.doc.documentElement.removeAttribute('data-modal-open');
  t.view.closeButton.fire('click');
  assert.equal(focusin().length, 0, 'the listener goes with the sheet');
});

// ---- Added 2026-11-30 (quick 261130-nrw): the column starts closed where
// the window has too little room for it (hooks.columnStartsOpen) ----

function roomPage(env, startsOpen) {
  const changes = [];
  const rule = { asks: 0, answer: startsOpen };
  const hooks = { onCommentsChange: (open, m, reason) => changes.push([open, m, reason]) };
  if (startsOpen !== undefined) {
    hooks.columnStartsOpen = () => { rule.asks += 1; return rule.answer; };
  }
  const page = env.Page.create(report({ comment_count: 4 }), hooks);
  return { page, changes, rule, toggle: find(page.tools, 'report-page__comments-toggle'), host: page.commentsHost };
}

function assertClosed(env, { host, toggle, changes }, label) {
  assert.equal(host.hidden, true, label + ': the host stays hidden');
  assert.equal(toggle.getAttribute('aria-expanded'), 'false', label + ': aria-expanded');
  assert.equal(env.doc.documentElement.hasAttribute('data-comments-open'), false, label + ': no root mark');
  assert.equal(changes.length, 0, label + ': no hook call');
}

test('nrw: with columnStartsOpen false the column stays closed when the report opens, and the button opens it', () => {
  const env = load({ comments: true });
  const p = roomPage(env, false);
  p.page.setHosted(true);
  p.page.setCommentsMode('column');
  p.page.open();
  assertClosed(env, p, 'open()');
  p.page.setHosted(false);
  p.page.setHosted(true);
  assertClosed(env, p, 'setHosted while opened');
  p.page.setCommentsMode('none');
  p.page.setCommentsMode('column');
  assertClosed(env, p, 'a mode change to column');
  p.toggle.fire('click');
  assert.equal(p.host.hidden, false);
  assert.equal(p.toggle.getAttribute('aria-expanded'), 'true');
  assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column');
  assert.deepEqual(p.changes, [[true, 'column', 'reader']]);
});

test('nrw: the rule is asked only when the report opens, never on a placement, the button or the X', () => {
  const env = load({ comments: true });
  const p = roomPage(env, true);
  p.page.setHosted(true);
  p.page.setCommentsMode('column');
  p.page.open();
  assert.equal(p.host.hidden, false, 'it opens with the report');
  const asked = p.rule.asks;
  assert.ok(asked >= 1);
  for (let i = 0; i < 3; i += 1) {
    p.page.setHosted(true);
    p.page.setCommentsMode('column');
  }
  p.toggle.fire('click');
  assert.equal(p.host.hidden, true);
  p.toggle.fire('click');
  env.sandbox.PinalertComments.views[0].closeButton.fire('click');
  assert.equal(p.host.hidden, true);
  assert.equal(p.rule.asks, asked, 'a placement that keeps the mode, the button and the X ask nothing');
  // The answer flips (a resize below 1120px): a placement neither opens nor
  // closes the column.
  p.toggle.fire('click');
  assert.equal(p.host.hidden, false);
  p.rule.answer = false;
  for (let i = 0; i < 3; i += 1) {
    p.page.setHosted(true);
    p.page.setCommentsMode('column');
  }
  assert.equal(p.host.hidden, false, 'an open column stays open');
  p.toggle.fire('click');
  p.rule.answer = true;
  for (let i = 0; i < 3; i += 1) {
    p.page.setHosted(true);
    p.page.setCommentsMode('column');
  }
  assert.equal(p.host.hidden, true, 'a closed column stays closed');
  assert.equal(p.rule.asks, asked);
  // The next open of the report asks again.
  p.page.close();
  p.page.open();
  assert.equal(p.host.hidden, false);
  assert.equal(p.rule.asks, asked + 1);
});

test('nrw: without the hook, or with it true, the column opens with the report as before', () => {
  for (const startsOpen of [undefined, true]) {
    const env = load({ comments: true });
    const p = roomPage(env, startsOpen);
    p.page.setHosted(true);
    p.page.setCommentsMode('column');
    p.page.open();
    assert.equal(p.host.hidden, false, String(startsOpen));
    assert.deepEqual(p.changes, [[true, 'column', 'report']]);
    assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), 'column');
  }
});

// ---- Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
// see the main report"): a moderator's link opens the comments and asks them
// to show the linked comment. ----

test('vb9: revealComment opens the column even where it starts closed, or the sheet, and asks for the comment', () => {
  for (const mode of ['column', 'sheet']) {
    const env = load({ comments: true });
    const p = roomPage(env, false);
    p.page.setHosted(true);
    p.page.setCommentsMode(mode);
    p.page.open();
    assertClosed(env, p, mode + ' before the link');
    const view = env.sandbox.PinalertComments.views[env.sandbox.PinalertComments.views.length - 1];
    view.reveal = (c, t) => view.calls.push('reveal:' + c + ':' + t);
    p.page.revealComment('12', '9');
    assert.equal(p.host.hidden, false, mode + ': the comments show');
    assert.equal(p.toggle.getAttribute('aria-expanded'), 'true');
    assert.equal(env.doc.documentElement.getAttribute('data-comments-open'), mode);
    assert.deepEqual(p.changes, [[true, mode, 'link']]);
    assert.equal(view.calls[view.calls.length - 1], 'reveal:12:9');
  }
});

// ---- Added 2026-12-01 (quick 261201-0nu): focusComments, for map.js when
// the column lies over the report panel ----

test('0nu: focusComments focuses the heading with tabindex -1 and no scroll, only while the column is open', () => {
  const env = load({ comments: true });
  const p = roomPage(env, false);
  p.page.setHosted(true);
  p.page.setCommentsMode('column');
  p.page.open();
  const view = env.sandbox.PinalertComments.views[0];
  const seen = [];
  const plain = view.heading.focus.bind(view.heading);
  view.heading.focus = (o) => { seen.push(o); plain(o); };
  p.page.focusComments();
  assert.equal(seen.length, 0, 'the column closed: nothing');
  assert.equal(env.doc.activeElement, null);
  p.toggle.fire('click');
  p.page.focusComments();
  assert.equal(view.heading.getAttribute('tabindex'), '-1');
  assert.equal(env.doc.activeElement, view.heading);
  assert.equal(JSON.stringify(seen), '[{"preventScroll":true}]', 'once, no scroll');
});

test('0nu: focusComments does nothing in the sheet, in the bubble or with no comments', () => {
  const env = load({ comments: true });
  const t = sheetPage(env);
  t.page.open();
  t.toggle.fire('click');
  const other = env.doc.createElement('button');
  env.doc.body.appendChild(other);
  other.focus();
  t.page.focusComments();
  assert.equal(env.doc.activeElement, other, 'the sheet: nothing');

  const none = load({ comments: true });
  const n = columnPage(none, report({ comment_count: 4 }), 'none');
  n.page.open();
  n.page.focusComments();
  assert.equal(none.doc.activeElement, null, 'the bubble: nothing');

  const bare = load({ comments: false });
  const b = columnPage(bare);
  b.page.open();
  assert.doesNotThrow(() => b.page.focusComments());
  assert.equal(bare.doc.activeElement, null, 'no comments: nothing');
});
