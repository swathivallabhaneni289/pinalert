// updates_test.mjs - runs the real web/static/js/app-bar.js and
// web/static/js/updates.js together in a Node sandbox and checks the bell the
// Go source tests cannot (Phase 3.2, plan 08; D-04, D-06, UI-SPEC A1 to A4):
//
//   - the badge text and the button name for 0, 1 to 9, 10 and 99;
//   - the poll runs on load, on a 30 second timer while the page is visible, on
//     visibilitychange, on pageshow and on the pinalert:updates-refresh event,
//     and a second event during a request queues one more poll and no more;
//   - opening the list clears the count at once, sends the read mark with the
//     largest shown id, draws the rows with their new marks and moves focus to
//     the first link; the list is frozen while open; closing drops the marks;
//   - the loading, error and stale states;
//   - a row is a link only when the server says it is available and its id
//     passes the digits check, or (quick 261117-vvb) it carries the closed
//     link value policy and opens the Policy page; every word is written with
//     textContent; the severity class comes from a closed table;
//   - on My activity the Updates rows are marked read once when they are on
//     view (laptop stack on load, the phone part screen), then a poll runs;
//   - (2026-12-08, owner) the review box draws the author's report as its map
//     card, every word as text, with no control in it.
//
// Run it with: node --test web/updates_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what the two scripts call.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const appBarSource = fs.readFileSync(path.join(here, 'static', 'js', 'app-bar.js'), 'utf8');
const updatesSource = fs.readFileSync(path.join(here, 'static', 'js', 'updates.js'), 'utf8');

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
    this.queries = {};
    this.observers = [];
    this._hidden = false;
  }
  get hidden() { return this._hidden; }
  set hidden(v) {
    const next = Boolean(v);
    if (next === this._hidden) { return; }
    this._hidden = next;
    // A MutationObserver callback runs in a microtask, after the script that
    // changed the attribute has finished, as in a browser.
    this.observers.forEach((cb) => queueMicrotask(() => cb([{ type: 'attributes', attributeName: 'hidden', target: this }])));
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  get firstChild() { return this.children[0] || null; }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) { this.children.push(node); node.parentNode = this; return node; }
  // removeChild (quick 261207-mbh): the x takes one li out of the list.
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at >= 0) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  // insertBefore (quick 261207-td2): a failed page x puts its li back.
  insertBefore(node, ref) {
    if (!ref) { return this.appendChild(node); }
    const at = this.children.indexOf(ref);
    if (at < 0) { return this.appendChild(node); }
    this.children.splice(at, 0, node);
    node.parentNode = this;
    return node;
  }
  contains(node) {
    for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } }
    return false;
  }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener(type, fn) { this.handlers[type] = (this.handlers[type] || []).filter((h) => h !== fn); }
  querySelector(selector) { return this.queries[selector] || null; }
  querySelectorAll(selector) { return this.queries[selector + '[]'] || []; }
  // closest understands the one shape updates.js asks for, [attribute]
  // (quick 261118-rz6, the box rows).
  closest(selector) {
    const m = /^\[([\w-]+)\]$/.exec(selector);
    for (let n = this; n; n = n.parentNode) {
      if (m && n.hasAttribute && n.hasAttribute(m[1])) { return n; }
    }
    return null;
  }
  focus() { this.doc.activeElement = this; }
  fire(type, evt = {}) {
    const event = { type, target: this, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() { this.stopped = true; }, ...evt };
    for (let node = this; node && !event.stopped; node = node.parentNode) {
      (node.handlers[type] || []).slice().forEach((fn) => fn(event));
    }
    return event;
  }
  // find walks the subtree for the first element whose class list holds name.
  find(name) {
    const own = (this.getAttribute('class') || '').split(' ');
    if (own.includes(name)) { return this; }
    for (const child of this.children) {
      const hit = child.find ? child.find(name) : null;
      if (hit) { return hit; }
    }
    return null;
  }
}

class FakeText {
  constructor(text) { this.own = String(text); this.parentNode = null; this.children = []; }
  get textContent() { return this.own; }
  find() { return null; }
}

// load evaluates app-bar.js and then updates.js against the bell markup.
//   hidden:  document.hidden at load.
//   part:    { data: 'updates', rows: [{ id, isNew }] } builds a My activity list.
//   laptop:  the answer of matchMedia('(min-width: 900px)').
//   box:     builds the reader's box of quick 261118-rz6 (#review-ask-box).
//   clearBox: 'dialog' (default) builds the Clear all box (quick 261207-mbh) as
//            a standalone fake dialog; 'plain' builds it with no showModal, so
//            the script asks with window.confirm.
//   confirmAnswer: what window.confirm answers in the plain case.
//   demo:    (2026-12-09, quick 261208-wsz plan 03) { base, reportHref } makes the
//            page a Demo page: main carries data-demo="1" and the given
//            data-api-base, and the bell's trigger the given data-report-href.
//            An undefined member leaves that attribute off.
function load({ hidden = false, part = null, laptop = false, interval = '30000', box = false, clearBox = 'dialog', confirmAnswer = true, demo = null } = {}) {
  const doc = {
    activeElement: null,
    hidden,
    referrer: '',
    byId: {},
    queries: {},
    handlers: {},
    captured: new Map(),
    createElement(tag) { return new FakeEl(doc, tag); },
    createTextNode(text) { return new FakeText(text); },
    getElementById(id) { return doc.byId[id] || null; },
    querySelector(selector) { return doc.queries[selector] || null; },
    querySelectorAll() { return []; },
    addEventListener(type, fn, options) {
      (doc.handlers[type] = doc.handlers[type] || []).push(fn);
      doc.captured.set(fn, options === true || (!!options && options.capture === true));
    },
    removeEventListener(type, fn, options) {
      const capture = options === true || (!!options && options.capture === true);
      if (doc.captured.get(fn) !== capture) { return; }
      doc.handlers[type] = (doc.handlers[type] || []).filter((h) => h !== fn);
    },
    fireDoc(type, evt = {}) {
      (doc.handlers[type] || []).slice().forEach((fn) => fn({ type, target: doc, ...evt }));
    }
  };
  doc.documentElement = new FakeEl(doc, 'html');

  const trigger = new FakeEl(doc, 'button', 'bell-trigger');
  trigger.setAttribute('aria-label', 'Updates');
  trigger.setAttribute('aria-expanded', 'false');
  trigger.setAttribute('data-poll-interval-ms', interval);
  const count = new FakeEl(doc, 'span', 'bell-count');
  count.setAttribute('aria-hidden', 'true');
  count.hidden = true;
  trigger.appendChild(count);
  if (demo) {
    const demoMain = new FakeEl(doc, 'main');
    demoMain.setAttribute('data-demo', '1');
    doc.queries['main[data-demo]'] = demoMain;
    if (demo.base !== undefined) {
      demoMain.setAttribute('data-api-base', demo.base);
      doc.queries['main[data-api-base]'] = demoMain;
    }
    if (demo.reportHref !== undefined) {
      trigger.setAttribute('data-report-href', demo.reportHref);
    }
  }

  const panel = new FakeEl(doc, 'div', 'bell-list');
  panel.hidden = true;
  // Quick 261207-mbh: Clear all sits in the head before the close X, hidden
  // until the list shows rows.
  const clearButton = new FakeEl(doc, 'button', 'bell-clear');
  clearButton.setAttribute('class', 'bell-list__clear');
  clearButton.hidden = true;
  const closeButton = new FakeEl(doc, 'button');
  closeButton.setAttribute('class', 'bell-list__close');
  const seeAll = new FakeEl(doc, 'a');
  seeAll.setAttribute('class', 'bell-list__all');
  seeAll.setAttribute('href', '/profile?part=updates');
  const body = new FakeEl(doc, 'div', 'bell-body');
  const loading = new FakeEl(doc, 'div', 'bell-loading');
  loading.hidden = true;
  const errorBox = new FakeEl(doc, 'div', 'bell-error');
  errorBox.hidden = true;
  const errorRetry = new FakeEl(doc, 'button');
  errorRetry.setAttribute('class', 'bell-list__retry');
  errorBox.appendChild(errorRetry);
  errorBox.queries['.bell-list__retry'] = errorRetry;
  const stale = new FakeEl(doc, 'p', 'bell-stale');
  stale.hidden = true;
  const staleRetry = new FakeEl(doc, 'button');
  staleRetry.setAttribute('class', 'bell-list__retry');
  stale.appendChild(staleRetry);
  stale.queries['.bell-list__retry'] = staleRetry;
  const rows = new FakeEl(doc, 'ul', 'bell-rows');
  rows.hidden = true;
  const empty = new FakeEl(doc, 'p');
  empty.setAttribute('class', 'bell-list__empty');
  empty.hidden = false;
  [loading, errorBox, stale, rows, empty].forEach((el) => body.appendChild(el));
  // Quick 261207-mbh: the line a failed x shows, between the head and the body.
  const removeError = new FakeEl(doc, 'p', 'bell-remove-error');
  removeError.setAttribute('data-failed', "Couldn't remove. Try again.");
  removeError.hidden = true;
  panel.appendChild(clearButton);
  panel.appendChild(closeButton);
  panel.appendChild(removeError);
  panel.appendChild(body);
  panel.appendChild(seeAll);
  panel.queries['.bell-list__close'] = closeButton;
  panel.queries['.bell-list__empty'] = empty;
  panel.queries['button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])[]'] = [clearButton, closeButton, seeAll];
  doc.byId = {
    'bell-trigger': trigger, 'bell-list': panel, 'bell-count': count, 'bell-body': body,
    'bell-loading': loading, 'bell-error': errorBox, 'bell-stale': stale, 'bell-rows': rows,
    'bell-remove-error': removeError, 'bell-clear': clearButton
  };

  // The Clear all box (quick 261207-mbh): a standalone dialog, not a child of
  // the panel. showModal opens it; close closes it and fires close, as a
  // browser does. The buttons carry a disabled property.
  doc.body = new FakeEl(doc, 'body');
  const clearDialog = new FakeEl(doc, 'dialog', 'bell-clear-confirm');
  const confirms = [];
  if (clearBox !== 'none') {
    doc.byId['bell-clear-confirm'] = clearDialog;
    clearDialog.open = false;
    clearDialog.shown = 0;
    if (clearBox === 'dialog') {
      clearDialog.showModal = function () { this.open = true; this.shown += 1; };
    }
    clearDialog.close = function () { if (this.open) { this.open = false; this.fire('close'); } };
    const addPart = (tag, id, words = '') => {
      const el = new FakeEl(doc, tag, id);
      el.own = words;
      el.disabled = false;
      clearDialog.appendChild(el);
      doc.byId[id] = el;
      return el;
    };
    addPart('h2', 'bell-clear-title', 'Clear all updates?');
    const clearErr = addPart('p', 'bell-clear-error');
    clearErr.hidden = true;
    clearErr.setAttribute('data-failed', "Couldn't clear. Try again.");
    addPart('button', 'bell-clear-cancel', 'Cancel');
    addPart('button', 'bell-clear-yes', 'Clear');
  }

  // The reader's box (quick 261118-rz6): a dialog with the template's parts.
  // showModal opens it and close closes it and fires close, as a browser does.
  let askBox = null;
  if (box) {
    askBox = new FakeEl(doc, 'dialog', 'review-ask-box');
    doc.byId['review-ask-box'] = askBox;
    askBox.open = false;
    askBox.shown = 0;
    askBox.showModal = function () { this.open = true; this.shown += 1; };
    askBox.close = function () { if (this.open) { this.open = false; this.fire('close'); } };
    const piece = (tag, id, hiddenAtStart, words = '') => {
      const el = new FakeEl(doc, tag, id);
      el.hidden = hiddenAtStart;
      el.own = words;
      askBox.appendChild(el);
      doc.byId[id] = el;
      return el;
    };
    const title = piece('h2', 'review-ask-title', false, 'Removed');
    title.setAttribute('data-removed', 'Removed');
    title.setAttribute('data-review', 'Under review');
    // Quick 261120-w7m: the report block and the Under review line. Amended
    // 2026-12-08 (owner, the report as its map card): the block is empty in
    // the template and updates.js builds the card inside it.
    piece('div', 'review-ask-report', true);
    piece('p', 'review-ask-in-review', true, 'Hidden from others while a moderator reviews it.');
    piece('p', 'review-ask-why', true);
    // Amended 2026-11-27 (owner, quick 261127-kn7): the moderator's message line.
    piece('p', 'review-ask-message', true);
    piece('div', 'review-ask-form', true);
    piece('textarea', 'review-ask-note', false).value = '';
    piece('p', 'review-ask-asked', true, 'Asked.');
    piece('p', 'review-ask-none', true, 'No asks left.');
    piece('p', 'review-ask-error', true).setAttribute('data-failed', "Couldn't send. Try again.");
    // Amended 2026-11-20 (quick 261120-b4k, owner on the Phase 4 flag check:
    // "instead of close maybe we should have a symbol"): review-ask-close is the
    // X of the window head, named Close, with no words of its own.
    piece('button', 'review-ask-close', false).setAttribute('aria-label', 'Close');
    piece('button', 'review-ask-send', true, 'Ask for review');
  }

  if (part) {
    const main = new FakeEl(doc, 'main');
    main.setAttribute('data-part', part.data);
    doc.queries['main.profile-page'] = main;
    doc.queries['.profile-page'] = main;
    const list = new FakeEl(doc, 'ul', 'updates-rows');
    const items = part.rows.map((r) => {
      const li = new FakeEl(doc, 'li');
      li.setAttribute('class', r.isNew ? 'urow urow--new' : 'urow');
      li.setAttribute('data-update-id', String(r.id));
      list.appendChild(li);
      return li;
    });
    list.queries['li[]'] = items;
    list.queries['.urow[]'] = items;
    doc.byId['updates-rows'] = list;
    // Quick 261207-td2: only when part.controls is set, each li carries its
    // created_at, a row element and the x, and the page has its own failure
    // line, empty state, cut line, count and Clear all.
    if (part.controls) {
      items.forEach((li, i) => {
        const r = part.rows[i];
        li.setAttribute('data-created-at', r.createdAt);
        const rowEl = new FakeEl(doc, 'a');
        rowEl.setAttribute('class', 'urow__link');
        li.appendChild(rowEl);
        const x = new FakeEl(doc, 'button');
        x.setAttribute('class', 'urow__remove');
        x.setAttribute('data-remove', String(r.id));
        x.setAttribute('aria-label', 'Remove row ' + r.id);
        li.appendChild(x);
      });
      const pageError = new FakeEl(doc, 'p', 'updates-remove-error');
      pageError.setAttribute('data-failed', "Couldn't remove. Try again.");
      pageError.setAttribute('data-failed-clear', "Couldn't clear. Try again.");
      pageError.hidden = true;
      const pageEmpty = new FakeEl(doc, 'div', 'updates-empty');
      pageEmpty.hidden = true;
      const pageEmptyTitle = new FakeEl(doc, 'h3', 'updates-empty-title');
      pageEmptyTitle.own = 'No updates yet';
      pageEmpty.appendChild(pageEmptyTitle);
      const pageCut = new FakeEl(doc, 'p', 'updates-cut');
      const pageClear = new FakeEl(doc, 'button', 'updates-clear');
      pageClear.own = 'Clear all';
      const pageCount = new FakeEl(doc, 'span');
      pageCount.setAttribute('class', 'activity-part__count');
      pageCount.own = String(items.length);
      [pageError, pageEmpty, pageEmptyTitle, pageCut, pageClear].forEach((el) => { doc.byId[el.id] = el; });
      doc.queries['#part-updates .activity-part__count'] = pageCount;
      doc.pageCount = pageCount;
    }
  }

  // Timers: the request helper's 10 second limit and the poll interval.
  const timeouts = [];
  const intervals = [];
  const fetches = [];
  const window = {
    setTimeout(fn, ms) { timeouts.push({ fn, ms, cleared: false }); return timeouts.length; },
    clearTimeout(id) { if (timeouts[id - 1]) { timeouts[id - 1].cleared = true; } },
    setInterval(fn, ms) { intervals.push({ fn, ms }); return intervals.length; },
    clearInterval(id) { if (intervals[id - 1]) { intervals[id - 1].cleared = true; } },
    handlers: {},
    addEventListener(type, fn) { (window.handlers[type] = window.handlers[type] || []).push(fn); },
    matchMedia(query) { return { matches: query === '(min-width: 900px)' ? laptop : false, media: query }; },
    confirm(question) { confirms.push(question); return confirmAnswer; },
    location: { origin: 'https://pinalert.test', search: '' },
    history: { length: 1 }
  };
  const sandbox = {
    window,
    document: doc,
    URL,
    URLSearchParams,
    AbortController,
    MutationObserver: class {
      constructor(cb) { this.cb = cb; }
      observe(el) { el.observers.push(this.cb); }
      disconnect() {}
    },
    fetch: (target, init) => new Promise((resolve, reject) => {
      fetches.push({ url: target, init: init || {}, resolve, reject });
    })
  };
  sandbox.globalThis = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(appBarSource, sandbox, { filename: 'app-bar.js' });
  vm.runInContext(updatesSource, sandbox, { filename: 'updates.js' });

  return {
    doc, window, trigger, count, panel, closeButton, body, loading, errorBox, errorRetry,
    stale, staleRetry, rows, empty, removeError, clearButton, clearDialog, confirms, seeAll, fetches, timeouts, intervals, api: sandbox.window.PinalertUpdates, askBox,
    // answer resolves the oldest unanswered request with a JSON body.
    answer(body, status = 200) {
      const f = fetches.find((x) => !x.done);
      assert.ok(f, 'no request is waiting for an answer');
      f.done = true;
      f.resolve({ status, ok: status >= 200 && status < 300, json: () => Promise.resolve(body) });
      return f;
    },
    fail() {
      const f = fetches.find((x) => !x.done);
      assert.ok(f, 'no request is waiting for an answer');
      f.done = true;
      f.reject(new Error('network down'));
      return f;
    },
    pending() { return fetches.filter((x) => !x.done); },
    clickBell() { trigger.fire('click'); },
    pressEscape() { panel.fire('keydown', { key: 'Escape' }); },
    isOpen() { return !panel.hidden; }
  };
}

// flush lets every pending promise settle and every queued microtask run.
function flush() { return new Promise((resolve) => setImmediate(resolve)); }

function row(over = {}) {
  return {
    id: 1, kind: 'reached_live', report_id: 17, available: true, unread: true,
    event: 'Now confirmed', report_line: 'Water over the bridge', category: 'Flood', severity: 'Critical',
    severity_level: 'critical', trust: 'Confirmed by 3 people at different spots.', when: '12 min ago',
    label: 'New. Now confirmed. Flood, Critical. 12 minutes ago',
    // Quick 261207-mbh: the server's own string, with microseconds, that the x
    // sends back verbatim.
    created_at: '2026-12-07T10:00:00.123456Z', ...over
  };
}


// ---- The words of the badge and the button -----------------------------------

test('badgeText and buttonLabel follow UI-SPEC A1', () => {
  const env = load();
  const { badgeText, buttonLabel } = env.api;
  assert.equal(badgeText(0), '');
  assert.equal(badgeText(1), '1');
  assert.equal(badgeText(9), '9');
  assert.equal(badgeText(10), '9+');
  assert.equal(badgeText(99), '9+');
  assert.equal(buttonLabel(0), 'Updates');
  assert.equal(buttonLabel(1), 'Updates, 1 new');
  assert.equal(buttonLabel(3), 'Updates, 3 new');
  assert.equal(buttonLabel(98), 'Updates, 98 new');
  assert.equal(buttonLabel(99), 'Updates, 99 or more new');
  assert.equal(buttonLabel(150), 'Updates, 99 or more new');
});

// ---- The poll ----------------------------------------------------------------

test('a poll answer sets the badge and the button name, with no live region', async () => {
  const env = load();
  assert.equal(env.fetches.length, 1, 'the bell polls once on load');
  assert.equal(env.fetches[0].url, '/api/updates');
  assert.equal((env.fetches[0].init.method || 'GET'), 'GET');
  env.answer({ unread: 4, updates: [row()] });
  await flush();
  assert.equal(env.count.textContent, '4');
  assert.equal(env.count.hidden, false);
  assert.equal(env.trigger.getAttribute('aria-label'), 'Updates, 4 new');
  assert.equal(env.count.hasAttribute('aria-live'), false);
  assert.equal(env.trigger.hasAttribute('aria-live'), false);
  assert.equal(env.count.getAttribute('aria-hidden'), 'true');
});

test('the badge shows 9+ from ten and is hidden at zero', async () => {
  const env = load();
  env.answer({ unread: 12, updates: [] });
  await flush();
  assert.equal(env.count.textContent, '9+');
  assert.equal(env.trigger.getAttribute('aria-label'), 'Updates, 12 new');
  env.api.refresh();
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.count.hidden, true);
  assert.equal(env.count.textContent, '');
  assert.equal(env.trigger.getAttribute('aria-label'), 'Updates');
});

test('the timer polls every 30000 ms while the page is visible only', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.intervals.length, 1);
  assert.equal(env.intervals[0].ms, 30000);
  env.doc.hidden = true;
  env.intervals[0].fn();
  assert.equal(env.pending().length, 0, 'no poll while the page is hidden');
  env.doc.hidden = false;
  env.intervals[0].fn();
  assert.equal(env.pending().length, 1, 'a poll while the page is visible');
});

test('the interval falls back to 30000 when the attribute is not a number', async () => {
  const env = load({ interval: 'soon' });
  assert.equal(env.intervals[0].ms, 30000);
});

test('the page coming back polls once: visibilitychange and pageshow', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  env.doc.hidden = true;
  env.doc.fireDoc('visibilitychange');
  assert.equal(env.pending().length, 0, 'a page going hidden does not poll');
  env.doc.hidden = false;
  env.doc.fireDoc('visibilitychange');
  assert.equal(env.pending().length, 1);
  env.answer({ unread: 0, updates: [] });
  await flush();
  (env.window.handlers.pageshow || []).forEach((fn) => fn({ type: 'pageshow', persisted: false }));
  assert.equal(env.pending().length, 0, 'a first load pageshow does not poll a second time');
  (env.window.handlers.pageshow || []).forEach((fn) => fn({ type: 'pageshow', persisted: true }));
  assert.equal(env.pending().length, 1, 'a page restored from the cache polls');
});

test('pinalert:updates-refresh polls once, and a second event queues one more poll only', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  env.doc.fireDoc('pinalert:updates-refresh');
  assert.equal(env.fetches.length, 2);
  env.doc.fireDoc('pinalert:updates-refresh');
  env.doc.fireDoc('pinalert:updates-refresh');
  assert.equal(env.fetches.length, 2, 'events during a request start no second request');
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.fetches.length, 3, 'exactly one queued poll runs');
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.fetches.length, 3, 'and no more');
});

test('a 401 stops the bell quietly: no timer poll, no error block', async () => {
  const env = load();
  env.answer({ error: { message: 'x' } }, 401);
  await flush();
  assert.equal(env.intervals[0].cleared, true);
  env.doc.fireDoc('pinalert:updates-refresh');
  assert.equal(env.pending().length, 0);
  env.clickBell();
  await flush();
  assert.equal(env.errorBox.hidden, true);
});

// ---- Opening, the read mark and the frozen list --------------------------------

test('opening clears the count, sends the read mark with the largest id and draws the rows', async () => {
  const env = load();
  env.answer({
    unread: 2,
    updates: [row({ id: 9, report_id: 17, unread: true }), row({ id: 7, report_id: 18, unread: true, event: 'Marked resolved' }), row({ id: 3, report_id: 19, unread: false, event: 'Now disputed' })]
  });
  await flush();
  assert.equal(env.count.textContent, '2');
  env.clickBell();
  await flush();
  assert.equal(env.isOpen(), true);
  assert.equal(env.count.hidden, true, 'the count clears at once');
  assert.equal(env.trigger.getAttribute('aria-label'), 'Updates');
  const post = env.pending().find((f) => f.url === '/api/updates/read');
  assert.ok(post, 'the read mark is sent');
  assert.equal(post.init.method, 'POST');
  assert.deepEqual(JSON.parse(post.init.body), { up_to: 9 });
  assert.equal(env.rows.hidden, false);
  assert.equal(env.empty.hidden, true);
  assert.equal(env.rows.children.length, 3);
  const first = env.rows.children[0].children[0];
  assert.equal(first.tagName, 'A');
  assert.equal(first.getAttribute('href'), '/?report=17');
  assert.equal(first.getAttribute('aria-label'), 'New. Now confirmed. Flood, Critical. 12 minutes ago');
  assert.ok(first.getAttribute('class').split(' ').includes('bell-row--new'));
  const third = env.rows.children[2].children[0];
  assert.equal(third.getAttribute('class').split(' ').includes('bell-row--new'), false, 'a read row has no new mark');
  assert.equal(env.doc.activeElement, first, 'focus moves to the first row link');
});

test('no read mark is sent when nothing shown is unread', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [row({ id: 4, unread: false })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.pending().length, 0);
  assert.equal(env.fetches.length, 1);
});

test('a row shows event, first line, category and severity, trust and time as text', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [row({ unread: false })] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  assert.equal(link.find('bell-row__event').textContent, 'Now confirmed');
  assert.equal(link.find('bell-row__line').textContent, 'Water over the bridge');
  assert.equal(link.find('bell-row__what').textContent, 'Flood · Critical');
  assert.equal(link.find('bell-row__trust').textContent, 'Confirmed by 3 people at different spots.');
  assert.equal(link.find('bell-row__when').textContent, '12 min ago');
  const sev = link.find('bell-row__sev');
  assert.ok(sev.getAttribute('class').split(' ').includes('sev-critical'));
  assert.equal(sev.getAttribute('aria-hidden'), 'true');
});

// Quick 261119-sps (owner, 2026-11-19): the type line names the report's area
// after the severity, with the same middle dot. With no area the line is exactly
// as before; with a category but no severity the area follows the category; a
// row with no type line shows no area.
test('the type line adds the area after category and severity', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [
    row({ id: 4, unread: false, category: 'Road blocked', severity: 'Low', severity_level: 'low', area: 'Benz Circle' }),
    row({ id: 3, unread: false, category: 'Road blocked', severity: '', severity_level: '', area: 'Benz Circle' }),
    row({ id: 2, unread: false, category: 'Road blocked', severity: 'Low', severity_level: 'low' }),
    row({ id: 1, unread: false, kind: 'own_shown', report_line: '', category: '', severity: '', severity_level: '', trust: '', area: 'Benz Circle', event: 'Your report is shown.' })
  ] });
  await flush();
  env.clickBell();
  await flush();
  const rows = env.rows.children.map((li) => li.children[0]);
  assert.equal(rows[0].find('bell-row__what').textContent, 'Road blocked · Low · Benz Circle');
  assert.equal(rows[1].find('bell-row__what').textContent, 'Road blocked · Benz Circle');
  assert.equal(rows[2].find('bell-row__what').textContent, 'Road blocked · Low');
  assert.equal(rows[3].find('bell-row__what'), null);
  assert.ok(!rows[3].textContent.includes('Benz Circle'), 'a row with no type line shows no area');
});

test('the severity class comes from a closed table and report text stays text', async () => {
  const env = load();
  env.answer({
    unread: 0,
    updates: [
      row({ id: 3, unread: false, severity_level: 'low', report_line: '<img src=x onerror=alert(1)>' }),
      row({ id: 2, unread: false, severity_level: '"><x onmouseover=1>' }),
      row({ id: 1, unread: false, severity_level: 'medium' })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const [a, b, c] = env.rows.children.map((li) => li.children[0]);
  assert.ok(a.find('bell-row__sev').getAttribute('class').split(' ').includes('sev-low'));
  assert.equal(a.find('bell-row__line').textContent, '<img src=x onerror=alert(1)>');
  assert.equal(a.find('bell-row__line').children.length, 0, 'the line holds text, not elements');
  assert.equal(b.find('bell-row__sev').getAttribute('class'), 'bell-row__sev');
  assert.ok(c.find('bell-row__sev').getAttribute('class').split(' ').includes('sev-medium'));
});

test('only an available row with a digits id is a link; the rest are plain', async () => {
  const env = load();
  env.answer({
    unread: 0,
    updates: [
      row({ id: 8, kind: 'more', report_id: undefined, available: true, unread: true, event: 'And 2 more changes', report_line: '', category: '', severity: '', severity_level: '', trust: '', label: 'And 2 more changes. 5 minutes ago', when: '5 min ago' }),
      row({ id: 7, available: false, unread: true, event: 'This report is no longer available', report_line: '', category: '', severity: '', severity_level: '', trust: '' }),
      row({ id: 6, report_id: 0, unread: false }),
      row({ id: 5, report_id: -3, unread: false }),
      row({ id: 4, report_id: 'javascript:alert(1)', unread: false }),
      row({ id: 3, report_id: 1.5, unread: false }),
      row({ id: 2, report_id: 42, unread: false })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const els = env.rows.children.map((li) => li.children[0]);
  assert.deepEqual(els.map((e) => e.tagName), ['DIV', 'DIV', 'DIV', 'DIV', 'DIV', 'DIV', 'A']);
  els.slice(0, 6).forEach((e) => {
    assert.equal(e.hasAttribute('href'), false);
    assert.equal(e.hasAttribute('tabindex'), false);
    assert.ok(e.getAttribute('class').split(' ').includes('bell-row--plain'));
    assert.equal(e.getAttribute('class').split(' ').includes('bell-row--new'), false, 'a plain row carries no new mark');
  });
  assert.equal(els[0].find('bell-row__event').textContent, 'And 2 more changes');
  assert.equal(els[1].find('bell-row__event').textContent, 'This report is no longer available');
  assert.equal(els[6].getAttribute('href'), '/?report=42');
});

// Quick 261117-vvb: the rows about the reader's own report. The hidden row is
// plain and the showing rows open the report.
// Amended 2026-11-18 (quick 261118-rz6): the removed and stays removed rows
// no longer open the Policy. While the report is still removed the server
// sends review_report_id and the row is a button that opens the reader's box;
// the old link value "policy", or any other, is never followed; the back row
// opens the report.
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check: "show
// which report it is"): the hidden row is plain only once its report is gone,
// and only then do these rows carry no report line or type line; the rows
// with the report words and the hidden row as a box row are drawn in the test
// "own rows show the report words, and the hidden row under review is a box
// row". The rows here are the gone shape the server still sends.
test('own report rows: hidden is plain, kept and back open the report, removed opens the box', async () => {
  const env = load();
  const own = { report_line: '', category: '', severity: '', severity_level: '', trust: '', unread: false };
  env.answer({
    unread: 0,
    updates: [
      row({ ...own, id: 16, kind: 'own_stays_removed', report_id: undefined, review_report_id: 43, event: 'Your report stays removed.' }),
      row({ ...own, id: 15, kind: 'own_restored', report_id: 42, event: 'Your report is back.' }),
      row({ ...own, id: 14, kind: 'own_removed', report_id: undefined, review_report_id: 44, event: 'Your report was removed after review.' }),
      row({ ...own, id: 13, kind: 'own_kept', report_id: 41, event: 'Your report is showing again. Sorry for the wait.' }),
      row({ ...own, id: 12, kind: 'own_review', report_id: undefined, event: "Your report is hidden while it's reviewed, because people flagged it." }),
      row({ ...own, id: 11, kind: 'own_shown', report_id: 40, event: 'Your report passed the text check and is now showing.' }),
      row({ ...own, id: 10, kind: 'own_removed', report_id: undefined, link: 'policy', event: 'Your report was removed after review.' }),
      row({ ...own, id: 9, kind: 'own_removed', report_id: undefined, review_report_id: 45, available: false, event: 'Your report was removed after review.' }),
      row({ ...own, id: 8, kind: 'own_removed', report_id: undefined, review_report_id: '04x', event: 'Your report was removed after review.' })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const els = env.rows.children.map((li) => li.children[0]);
  assert.deepEqual(els.map((e) => e.tagName), ['BUTTON', 'A', 'BUTTON', 'A', 'DIV', 'A', 'DIV', 'DIV', 'DIV']);
  const classes = (e) => e.getAttribute('class').split(' ');
  [[els[0], '43'], [els[2], '44']].forEach(([e, id]) => {
    assert.equal(e.getAttribute('type'), 'button');
    assert.equal(e.getAttribute('data-review-ask'), id);
    assert.equal(e.getAttribute('aria-haspopup'), 'dialog');
    assert.equal(e.hasAttribute('href'), false, 'a box row is never a link');
    assert.ok(classes(e).includes('bell-row--box'));
    assert.equal(classes(e).includes('bell-row--plain'), false);
  });
  assert.equal(els[1].getAttribute('href'), '/?report=42');
  assert.equal(els[3].getAttribute('href'), '/?report=41');
  assert.equal(els[4].hasAttribute('href'), false);
  assert.equal(els[5].getAttribute('href'), '/?report=40');
  [els[6], els[7], els[8]].forEach((e) => {
    assert.equal(e.hasAttribute('href'), false, 'no Policy link, no link from an unavailable row or a bad id');
    assert.equal(e.hasAttribute('data-review-ask'), false);
  });
  assert.equal(els[0].find('bell-row__event').textContent, 'Your report stays removed.');
  assert.equal(els[1].find('bell-row__event').textContent, 'Your report is back.');
  els.forEach((e) => {
    assert.equal(e.find('bell-row__line'), null);
    assert.equal(e.find('bell-row__what'), null);
    assert.equal(e.find('bell-row__trust'), null);
  });
  assert.equal(updatesSource.includes("'/policy'"), false, 'the bell opens no Policy page any more');
});

// Quick 261118-rz6: an unread box row carries the new mark like a link row,
// and the first row button takes focus when the list opens.
test('an unread box row carries the new mark and takes the first focus', async () => {
  const env = load();
  const own = { report_line: '', category: '', severity: '', severity_level: '', trust: '', report_id: undefined, kind: 'own_removed', event: 'Your report was removed after review.' };
  env.answer({ unread: 1, updates: [row({ ...own, id: 31, unread: true, review_report_id: 50 }), row({ ...own, id: 30, unread: false, review_report_id: 51 })] });
  await flush();
  env.clickBell();
  await flush();
  const [fresh, read] = env.rows.children.map((li) => li.children[0]);
  assert.ok(fresh.getAttribute('class').split(' ').includes('bell-row--new'));
  assert.equal(read.getAttribute('class').split(' ').includes('bell-row--new'), false);
  assert.equal(env.doc.activeElement, fresh);
});

// openBoxFrom loads the bell with one removed row for report 41, opens the
// list and presses the row. It returns the env and the row.
async function openBoxFrom() {
  const env = load({ box: true });
  env.answer({ unread: 0, updates: [row({ id: 5, kind: 'own_removed', report_id: undefined, review_report_id: 41, unread: false, report_line: '', category: '', severity: '', severity_level: '', trust: '', event: 'Your report was removed after review.' })] });
  await flush();
  env.clickBell();
  await flush();
  const button = env.rows.children[0].children[0];
  env.doc.fireDoc('click', { target: button, preventDefault() {} });
  await flush();
  return { env, button };
}

const askPart = (env, id) => env.doc.byId['review-ask-' + id];

test('a box row reads its box and opens it with the Why line and the note when it can ask', async () => {
  const { env } = await openBoxFrom();
  const get = env.pending()[0];
  assert.equal(get.url, '/api/reports/41/review-ask');
  assert.equal(get.init.method, 'GET');
  assert.equal(env.askBox.shown, 0, 'the box waits for its answer');
  env.answer({ why: 'Why: False', state: 'can_ask' });
  await flush();
  assert.equal(env.askBox.open, true);
  assert.equal(env.doc.activeElement, askPart(env, 'title'), 'the title takes the first focus, no button looks chosen');
  assert.equal(env.panel.hidden, true, 'the bell list behind the box closes as the box opens');
  assert.equal(env.trigger.getAttribute('aria-expanded'), 'false');
  assert.equal(askPart(env, 'why').hidden, false);
  assert.equal(askPart(env, 'why').textContent, 'Why: False');
  assert.equal(askPart(env, 'form').hidden, false);
  assert.equal(askPart(env, 'send').hidden, false);
  assert.equal(askPart(env, 'asked').hidden, true);
  assert.equal(askPart(env, 'none').hidden, true);
});

test('the box says Asked. while an ask is open, No asks left. after three, and no Why line without a reason', async () => {
  for (const [body, shown] of [[{ why: 'Why: Spam', state: 'asked' }, 'asked'], [{ state: 'no_asks_left' }, 'none']]) {
    const { env } = await openBoxFrom();
    env.answer(body);
    await flush();
    assert.equal(env.askBox.open, true);
    assert.equal(askPart(env, shown).hidden, false, shown + ' shows');
    assert.equal(askPart(env, 'form').hidden, true, 'no note box');
    assert.equal(askPart(env, 'send').hidden, true, 'no Ask for review');
    assert.equal(askPart(env, 'why').hidden, body.why === undefined);
  }
});

test('Ask for review sends the note and shows Asked. in place', async () => {
  const { env } = await openBoxFrom();
  env.answer({ why: 'Why: False', state: 'can_ask' });
  await flush();
  askPart(env, 'note').value = 'I took the photo myself.';
  askPart(env, 'send').fire('click');
  const post = env.pending()[0];
  assert.equal(post.url, '/api/reports/41/review-ask');
  assert.equal(post.init.method, 'POST');
  assert.deepEqual(JSON.parse(post.init.body), { note: 'I took the photo myself.' });
  env.answer({ why: 'Why: False', state: 'asked' }, 201);
  await flush();
  assert.equal(env.askBox.open, true, 'the box stays open');
  assert.equal(askPart(env, 'asked').hidden, false);
  assert.equal(askPart(env, 'form').hidden, true);
  assert.equal(askPart(env, 'send').hidden, true);
  assert.equal(env.doc.activeElement, askPart(env, 'asked'), 'focus moves to Asked. so a screen reader reads it');
  assert.equal(env.pending().some((f) => f.url === '/api/updates'), true, 'the bell reads again');
});

test('a refused ask reads the box again, and a too long note shows the server line', async () => {
  const { env } = await openBoxFrom();
  env.answer({ why: 'Why: False', state: 'can_ask' });
  await flush();
  askPart(env, 'send').fire('click');
  env.answer({ error: { field: 'report', message: 'No asks left.' } }, 409);
  await flush();
  const again = env.pending()[0];
  assert.equal(again.url, '/api/reports/41/review-ask');
  assert.equal(again.init.method, 'GET');
  env.answer({ state: 'no_asks_left' });
  await flush();
  assert.equal(askPart(env, 'none').hidden, false);
  assert.equal(env.doc.activeElement, askPart(env, 'none'), 'focus moves to No asks left. so a screen reader reads it');

  const second = await openBoxFrom();
  second.env.answer({ state: 'can_ask' });
  await flush();
  askPart(second.env, 'send').fire('click');
  second.env.answer({ error: { field: 'note', message: 'Keep the note to 200 characters or fewer.' } }, 400);
  await flush();
  assert.equal(askPart(second.env, 'error').hidden, false);
  assert.equal(askPart(second.env, 'error').textContent, 'Keep the note to 200 characters or fewer.');
  assert.equal(askPart(second.env, 'form').hidden, false, 'the note stays to be shortened');
});

test('a row for a report that is no longer removed opens nothing and the bell reads again', async () => {
  const { env } = await openBoxFrom();
  env.answer({ error: { field: 'report', message: 'This report is no longer available.' } }, 404);
  await flush();
  assert.equal(env.askBox.shown, 0);
  assert.equal(env.pending().some((f) => f.url === '/api/updates'), true);
  assert.equal(env.panel.hidden, false, 'with no box the bell list stays open');
});

// Review fix 2026-11-18: a box opened from the bell closes the list behind it,
// so Close sent focus to the bell; a box opened from a row outside the bell
// (the full updates list) sends it back to that row. Amended 2026-11-20 (quick
// 261120-b4k, owner on the Phase 4 flag check: "instead of close maybe we
// should have a symbol"): the X does what Close did.
test('the X shuts the box and focus goes to the bell, or back to a row outside the bell', async () => {
  const { env } = await openBoxFrom();
  env.answer({ state: 'asked' });
  await flush();
  assert.equal(env.panel.hidden, true);
  askPart(env, 'close').fire('click');
  assert.equal(env.askBox.open, false);
  assert.equal(env.doc.activeElement, env.trigger, 'the list closed with the box open, so the bell takes focus');
  assert.equal(env.panel.hidden, true, 'the X does not open the list again');

  const page = load({ box: true });
  page.answer({ unread: 0, updates: [] });
  await flush();
  const listRow = new FakeEl(page.doc, 'button');
  listRow.setAttribute('data-review-ask', '41');
  page.doc.documentElement.appendChild(listRow);
  page.doc.fireDoc('click', { target: listRow, preventDefault() {} });
  page.answer({ state: 'asked' });
  await flush();
  assert.equal(page.askBox.open, true);
  assert.equal(page.trigger.getAttribute('aria-expanded'), 'false', 'a row outside the bell leaves the bell as it was');
  askPart(page, 'close').fire('click');
  assert.equal(page.doc.activeElement, listRow, 'a row outside the bell takes focus back');
});

// Quick 261120-b4k (owner on the Phase 4 flag check, 2026-11-20: "instead of
// close maybe we should have a symbol"): the X is the one way the box's own
// controls close it. It is named Close and holds no words; from an Updates
// screen row in Under review it shuts the box and sends focus back to that row,
// and Escape (the dialog's own close) does the same. With neither Asked. nor
// No asks left. shown, focus after an ask goes to the X.
test('the X is named Close, shuts the Under review box from an Updates row and returns focus there, as Escape does', async () => {
  const page = load({ box: true });
  page.answer({ unread: 0, updates: [] });
  await flush();
  const x = askPart(page, 'close');
  assert.equal(x.getAttribute('aria-label'), 'Close');
  assert.equal(x.own, '', 'the X shows a symbol, not the word Close');
  const listRow = new FakeEl(page.doc, 'button');
  listRow.setAttribute('data-review-ask', '60');
  page.doc.documentElement.appendChild(listRow);
  page.doc.fireDoc('click', { target: listRow, preventDefault() {} });
  page.answer({ state: 'in_review', text: 'Water over the bridge', category: 'Flood', severity: 'Low', posted: 'Posted 5 min ago' });
  await flush();
  assert.equal(page.askBox.open, true);
  assert.equal(askPart(page, 'title').textContent, 'Under review');
  assert.equal(page.doc.activeElement, askPart(page, 'title'), 'the title takes the first focus, not the X');
  assert.equal(x.hidden, false);
  assert.equal(askPart(page, 'send').hidden, true);
  x.fire('click');
  assert.equal(page.askBox.open, false);
  assert.equal(page.doc.activeElement, listRow, 'the X sends focus back to the Updates row');

  page.doc.fireDoc('click', { target: listRow, preventDefault() {} });
  page.answer({ state: 'in_review', text: 'Water over the bridge', category: 'Flood', severity: 'Low', posted: 'Posted 5 min ago' });
  await flush();
  assert.equal(page.askBox.open, true);
  page.askBox.close();
  assert.equal(page.doc.activeElement, listRow, 'Escape closes it the same way');
});

test('a network failure opens the box with the failure line only', async () => {
  const { env } = await openBoxFrom();
  env.fail();
  await flush();
  assert.equal(env.askBox.open, true);
  assert.equal(askPart(env, 'error').hidden, false);
  assert.equal(askPart(env, 'error').textContent, "Couldn't send. Try again.");
  assert.equal(askPart(env, 'send').hidden, true);
  assert.equal(askPart(env, 'form').hidden, true);
});

// Quick 261120-w7m (owner on the Phase 4 flag check, 2026-11-20: "show which
// report it is" and "that report should be opened up when you click the
// notification"): the author's own rows show the report line and the type
// line the server sends, and the hidden row with review_report_id is a box row.
test('own rows show the report words, and the hidden row under review is a box row', async () => {
  const env = load();
  const words = { report_line: 'Water over the bridge', category: 'Flood', severity: 'Low', severity_level: 'low', area: 'Labbipet', trust: '' };
  env.answer({
    unread: 2,
    updates: [
      row({ ...words, id: 41, kind: 'own_review', unread: true, report_id: undefined, review_report_id: 60, event: "Your report is hidden while it's reviewed, because people flagged it.", label: 'New. Your report is hidden.' }),
      row({ ...words, id: 40, kind: 'own_removed', unread: false, report_id: undefined, review_report_id: 61, event: 'Your report was removed after review.' }),
      row({ ...words, id: 39, kind: 'own_review', unread: false, report_id: 62, event: "Your report is hidden while it's reviewed, because people flagged it." })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const [review, removed, kept] = env.rows.children.map((li) => li.children[0]);
  const classes = (e) => e.getAttribute('class').split(' ');
  assert.equal(review.tagName, 'BUTTON');
  assert.equal(review.getAttribute('data-review-ask'), '60');
  assert.equal(review.getAttribute('aria-label'), 'New. Your report is hidden.');
  assert.ok(classes(review).includes('bell-row--box'));
  assert.ok(classes(review).includes('bell-row--new'), 'an unread box row carries the new mark');
  assert.equal(review.find('visually-hidden'), null, 'a box row is named by its label, not by hidden text');
  assert.equal(removed.getAttribute('data-review-ask'), '61');
  assert.equal(kept.tagName, 'A');
  assert.equal(kept.getAttribute('href'), '/?report=62', 'once the report shows again the hidden row opens it');
  [review, removed, kept].forEach((e) => {
    assert.equal(e.find('bell-row__line').textContent, 'Water over the bridge');
    assert.equal(e.find('bell-row__what').textContent, 'Flood · Low · Labbipet');
    assert.equal(e.find('bell-row__trust'), null);
  });
});

// openReviewBoxFrom loads the bell with one hidden row under review for report
// 60, opens the list and presses the row (quick 261120-w7m).
async function openReviewBoxFrom() {
  const env = load({ box: true });
  env.answer({ unread: 0, updates: [row({ id: 7, kind: 'own_review', report_id: undefined, review_report_id: 60, unread: false, report_line: 'Water over the bridge', category: 'Flood', severity: 'Low', severity_level: 'low', trust: '', event: "Your report is hidden while it's reviewed, because people flagged it." })] });
  await flush();
  env.clickBell();
  await flush();
  const button = env.rows.children[0].children[0];
  env.doc.fireDoc('click', { target: button, preventDefault() {} });
  await flush();
  return { env, button };
}

// ---- Amended 2026-12-08 (owner: "i think this should whatever the details
// are there while its posted", then "yes" to showing the report the way it
// looks on the map): the box draws the report as its map card ----------------

// cardBody is one review box answer with everything the card shows.
function cardBody(over = {}) {
  return {
    state: 'in_review', text: 'Cars stuck at the flyover', category: 'Traffic', category_key: 'traffic',
    severity: 'Low', severity_level: 'low', area: 'Benz Circle', posted: 'Posted 9 min ago', when: '9 min ago',
    name: 'Ravi M', username: 'ravi_m', confirmed_text: '3', disputed_text: '0', ...over
  };
}

// cardOf is the card the script built inside the report block.
const cardOf = (env) => askPart(env, 'report').find('review-ask__card');

// classOf is an element's class list.
const classOf = (el) => (el.getAttribute('class') || '').split(' ');

// elementsUnder lists every element in the subtree under el, el included.
function elementsUnder(el) {
  const out = [el];
  for (const child of el.children) {
    if (child.tagName) { out.push(...elementsUnder(child)); }
  }
  return out;
}

// assertCard checks the card of cardBody(): the laptop bubble's order, every
// word, the closed classes and no control at all.
function assertCard(env) {
  const report = askPart(env, 'report');
  assert.equal(report.hidden, false);
  assert.equal(report.children.length, 1, 'the block holds the one card');
  const card = cardOf(env);
  assert.ok(card, 'the card is built');
  assert.deepEqual(classOf(card), ['review-ask__card', 'sev-low'], 'the severity colour comes from the closed table');
  assert.deepEqual(card.children.map((c) => classOf(c)[0]),
    ['review-ask__reporter', 'review-ask__pills', 'review-ask__title', 'review-ask__meta', 'review-ask__trust'],
    'the reporter, the tag, the words, the category line and the counts, in the bubble order');

  const head = card.find('review-ask__reporter');
  assert.equal(head.tagName, 'DIV', 'the name line is not a link');
  assert.equal(head.hasAttribute('href'), false);
  const disc = head.find('review-ask__disc');
  assert.equal(disc.textContent, 'R');
  assert.equal(disc.getAttribute('aria-hidden'), 'true');
  assert.equal(head.find('review-ask__name').textContent, 'Ravi M');
  assert.equal(head.find('review-ask__handle').textContent, '@ravi_m');

  const tag = card.find('review-ask__severity');
  assert.deepEqual(classOf(tag), ['review-ask__severity', 'review-ask__severity--low']);
  assert.equal(tag.textContent, 'Low');

  assert.equal(card.find('review-ask__title').tagName, 'P');
  assert.equal(card.find('review-ask__title').textContent, 'Cars stuck at the flyover');

  const meta = card.find('review-ask__meta');
  const badge = meta.find('icon-badge');
  assert.deepEqual(classOf(badge), ['icon-badge', 'icon-badge--sm']);
  assert.equal(badge.getAttribute('aria-hidden'), 'true');
  assert.deepEqual(classOf(badge.children[0]), ['icon-glyph', 'icon-glyph--traffic']);
  assert.equal(meta.find('review-ask__meta-line').textContent, 'Traffic · 9 min ago', 'the time, with no area and no Posted word');

  const counts = card.find('review-ask__counts');
  assert.equal(counts.textContent, '3 confirmed · 0 disputed');
  assert.equal(counts.find('review-ask__dot').getAttribute('aria-hidden'), 'true');
  const nums = elementsUnder(counts).filter((e) => classOf(e).includes('review-ask__num'));
  assert.deepEqual(nums.map((n) => n.textContent), ['3', '0']);

  for (const el of elementsUnder(card)) {
    assert.ok(['DIV', 'SPAN', 'P'].includes(el.tagName), 'no control in the card: found ' + el.tagName);
    assert.equal(el.hasAttribute('href'), false);
    assert.equal(el.hasAttribute('tabindex'), false);
    for (const banned of ['vote', 'more', 'open', 'share', 'fade', 'resolve', 'comment', 'flag']) {
      assert.equal(classOf(el).some((c) => c.toLowerCase().includes(banned)), false, 'a ' + banned + ' part in the card');
    }
  }
  // Every word of the card, and nothing else: no Confirm, Dispute, Mark
  // resolved, Open full report, Share, comment count, Fades line or area.
  assert.equal(card.textContent, 'RRavi M@ravi_mLowCars stuck at the flyoverTraffic · 9 min ago3 confirmed · 0 disputed');
}

test('2026-12-08: the Under review window draws the report as its map card, with no controls', async () => {
  const { env } = await openReviewBoxFrom();
  env.answer(cardBody());
  await flush();
  assert.equal(env.askBox.open, true);
  assert.equal(askPart(env, 'title').textContent, 'Under review');
  assertCard(env);
  assert.equal(askPart(env, 'in-review').hidden, false, 'the Hidden from others line stays under the card');
  for (const part of ['why', 'form', 'send', 'asked', 'none', 'error']) {
    assert.equal(askPart(env, part).hidden, true, part + ' stays hidden');
  }
  assert.equal(env.doc.activeElement, askPart(env, 'title'), 'the title still takes the first focus');
});

test('2026-12-08: the Removed window draws the same card, then Why, the message, the note and Ask for review', async () => {
  const { env } = await openBoxFrom();
  env.answer(cardBody({ state: 'can_ask', why: 'Why: False', moderator_message: 'Say which road.' }));
  await flush();
  assert.equal(askPart(env, 'title').textContent, 'Removed');
  assertCard(env);
  assert.equal(askPart(env, 'in-review').hidden, true);
  assert.equal(askPart(env, 'why').textContent, 'Why: False');
  assert.equal(askPart(env, 'message').textContent, 'From a moderator: Say which road.');
  assert.equal(askPart(env, 'form').hidden, false);
  assert.equal(askPart(env, 'send').hidden, false);

  for (const [state, shown] of [['asked', 'asked'], ['no_asks_left', 'none']]) {
    const again = await openBoxFrom();
    again.env.answer(cardBody({ state, why: 'Why: False' }));
    await flush();
    assertCard(again.env);
    assert.equal(askPart(again.env, shown).hidden, false, shown + ' shows under the card');
  }
});

test('2026-12-08: every word of the card is set as text and builds no markup', async () => {
  const { env } = await openBoxFrom();
  const hostile = '<img src=x onerror=alert(1)>';
  env.answer(cardBody({
    state: 'can_ask', text: 'Water over the bridge\n<b>near</b> the market', name: hostile, username: '<b>x</b>',
    category: '<i>Flood</i>', when: '<u>now</u>', severity: '<s>Low</s>', confirmed_text: '<em>1</em>', disputed_text: hostile
  }));
  await flush();
  const card = cardOf(env);
  const leaves = {
    'review-ask__title': 'Water over the bridge\n<b>near</b> the market',
    'review-ask__name': hostile,
    'review-ask__handle': '@<b>x</b>',
    'review-ask__disc': 'B',
    'review-ask__severity': '<s>Low</s>',
    'review-ask__meta-line': '<i>Flood</i> · <u>now</u>'
  };
  for (const [cls, words] of Object.entries(leaves)) {
    const el = card.find(cls);
    assert.equal(el.textContent, words, cls + ' holds the words as text');
    assert.equal(el.children.length, 0, cls + ' has no child built from the words');
  }
  assert.equal(card.find('review-ask__counts').textContent, '<em>1</em> confirmed · ' + hostile + ' disputed');
  const tags = elementsUnder(card).map((e) => e.tagName);
  assert.equal(tags.some((t) => !['DIV', 'SPAN', 'P'].includes(t)), false, 'only the card parts are elements: ' + tags.join(','));
});

test('2026-12-08: the severity and the icon reach a class only through the closed lists', async () => {
  const { env } = await openBoxFrom();
  env.answer(cardBody({ state: 'asked', severity_level: 'evil sev-critical', category_key: 'x" onload="y' }));
  await flush();
  const card = cardOf(env);
  assert.deepEqual(classOf(card), ['review-ask__card'], 'no severity colour from an unknown level');
  assert.equal(card.find('review-ask__severity'), null, 'no tag for an unknown level');
  assert.deepEqual(classOf(card.find('icon-badge').children[0]), ['icon-glyph', 'icon-glyph--other'], 'an unknown category draws the Other icon');

  for (const [level, cls] of [['medium', 'sev-medium'], ['critical', 'sev-critical']]) {
    const again = await openBoxFrom();
    again.env.answer(cardBody({ state: 'asked', severity_level: level, severity: level === 'medium' ? 'Medium' : 'Critical', category_key: 'flood' }));
    await flush();
    const c = cardOf(again.env);
    assert.deepEqual(classOf(c), ['review-ask__card', cls]);
    assert.deepEqual(classOf(c.find('review-ask__severity')), ['review-ask__severity', 'review-ask__severity--' + level]);
    assert.deepEqual(classOf(c.find('icon-badge').children[0]), ['icon-glyph', 'icon-glyph--flood']);
  }
});

test('2026-12-08: no name line without a username, the name falls back to it, and no made up counts', async () => {
  let { env } = await openBoxFrom();
  env.answer(cardBody({ state: 'asked', username: undefined, name: 'Ravi M', confirmed_text: undefined }));
  await flush();
  assert.equal(cardOf(env).find('review-ask__reporter'), null, 'no line without a username');
  assert.equal(cardOf(env).find('review-ask__trust'), null, 'no counts line without both numerals');
  assert.equal(cardOf(env).find('review-ask__title').textContent, 'Cars stuck at the flyover');

  ({ env } = await openBoxFrom());
  env.answer(cardBody({ state: 'asked', name: '   ', username: '_9lives' }));
  await flush();
  assert.equal(cardOf(env).find('review-ask__name').textContent, '_9lives', 'no display name shows the username');
  assert.equal(cardOf(env).find('review-ask__disc').textContent, 'L', 'the disc takes the first a to z letter');
});

test('2026-12-08: a second answer replaces the card, and a failed read leaves the block empty and hidden', async () => {
  const { env } = await openReviewBoxFrom();
  env.answer(cardBody());
  await flush();
  askPart(env, 'close').fire('click');
  const again = new FakeEl(env.doc, 'button');
  again.setAttribute('data-review-ask', '61');
  env.doc.documentElement.appendChild(again);
  env.doc.fireDoc('click', { target: again, preventDefault() {} });
  env.answer(cardBody({ state: 'can_ask', why: 'Why: Spam', text: 'Road blocked', category: 'Road blocked', category_key: 'road_blocked' }));
  await flush();
  assert.equal(askPart(env, 'report').children.length, 1, 'one card, never two');
  assert.equal(cardOf(env).find('review-ask__title').textContent, 'Road blocked');

  askPart(env, 'close').fire('click');
  env.doc.fireDoc('click', { target: again, preventDefault() {} });
  env.fail();
  await flush();
  assert.equal(askPart(env, 'report').hidden, true);
  assert.equal(askPart(env, 'report').children.length, 0, 'no card left from the last answer');
});

test('the box shows the report under the title, with the category line', async () => {
  const { env } = await openBoxFrom();
  env.answer({ why: 'Why: False', state: 'can_ask', text: 'Water over the bridge\n<b>near</b> the market', category: 'Flood', severity: 'Low', area: 'Labbipet', posted: 'Posted 2 hours ago' });
  await flush();
  assert.equal(env.askBox.open, true);
  assert.equal(askPart(env, 'title').textContent, 'Removed');
  assert.equal(askPart(env, 'report').hidden, false);
  // Amended 2026-12-08 (owner, the report as its map card): the words are the
  // card's title, and the category line is the card's, with the time the
  // server sends in when (none here) and no area.
  const title = cardOf(env).find('review-ask__title');
  assert.equal(title.textContent, 'Water over the bridge\n<b>near</b> the market', 'the words go in as text');
  assert.equal(title.children.length, 0, 'no markup is built from the words');
  assert.equal(cardOf(env).find('review-ask__meta-line').textContent, 'Flood');
  assert.equal(askPart(env, 'in-review').hidden, true);
  assert.equal(askPart(env, 'why').hidden, false);
  assert.equal(askPart(env, 'send').hidden, false);
  assert.equal(env.doc.activeElement, askPart(env, 'title'), 'the title still takes the first focus');
});

test('the hidden row under review opens Under review with the report and the X only', async () => {
  const { env } = await openReviewBoxFrom();
  const get = env.pending()[0];
  assert.equal(get.url, '/api/reports/60/review-ask');
  assert.equal(get.init.method, 'GET');
  env.answer({ state: 'in_review', text: 'Water over the bridge', category: 'Flood', severity: 'Low', posted: 'Posted 5 min ago' });
  await flush();
  assert.equal(env.askBox.open, true);
  assert.equal(askPart(env, 'title').textContent, 'Under review');
  assert.equal(env.doc.activeElement, askPart(env, 'title'), 'the title takes the first focus, no button looks chosen');
  assert.equal(env.panel.hidden, true, 'the bell list behind the box closes as the box opens');
  assert.equal(askPart(env, 'report').hidden, false);
  assert.equal(cardOf(env).find('review-ask__title').textContent, 'Water over the bridge');
  assert.equal(askPart(env, 'in-review').hidden, false);
  assert.equal(askPart(env, 'in-review').textContent, 'Hidden from others while a moderator reviews it.');
  for (const part of ['why', 'form', 'send', 'asked', 'none', 'error']) {
    assert.equal(askPart(env, part).hidden, true, part + ' stays hidden');
  }
  assert.equal(askPart(env, 'close').hidden, false);
  askPart(env, 'close').fire('click');
  assert.equal(env.askBox.open, false);
  assert.equal(env.doc.activeElement, env.trigger, 'the X sends focus to the bell');
});

test('the same box opened again after in_review reads Removed for a removed report', async () => {
  const { env } = await openReviewBoxFrom();
  env.answer({ state: 'in_review', text: 'Water over the bridge', category: 'Flood', severity: 'Low', posted: 'Posted 5 min ago' });
  await flush();
  askPart(env, 'close').fire('click');
  const again = new FakeEl(env.doc, 'button');
  again.setAttribute('data-review-ask', '61');
  env.doc.documentElement.appendChild(again);
  env.doc.fireDoc('click', { target: again, preventDefault() {} });
  env.answer({ why: 'Why: Spam', state: 'can_ask', text: 'Road blocked', category: 'Road blocked', severity: 'Medium', posted: 'Posted 1 day ago' });
  await flush();
  assert.equal(askPart(env, 'title').textContent, 'Removed');
  assert.equal(askPart(env, 'in-review').hidden, true);
  assert.equal(cardOf(env).find('review-ask__title').textContent, 'Road blocked');
  assert.equal(askPart(env, 'why').textContent, 'Why: Spam');
});

test('a hidden row whose report is no longer under review opens nothing and the bell reads again', async () => {
  const { env } = await openReviewBoxFrom();
  env.answer({ error: { field: 'report', message: 'This report is no longer available.' } }, 404);
  await flush();
  assert.equal(env.askBox.shown, 0);
  assert.equal(env.pending().some((f) => f.url === '/api/updates'), true);
});

// Quick 261117-vvb review (2026-11-18): the hidden row is plain but is news, so
// it carries the new mark while unread and says New. through hidden text. The
// other plain rows still never do. Amended 2026-11-20 (quick 261120-w7m): the
// hidden row is plain only once its report is gone (no review_report_id, no
// report_id, no report words), which is the shape drawn here.
test('an unread own hidden row carries the new mark and hidden New.; a read one and other plain rows do not', async () => {
  const env = load();
  const own = { report_line: '', category: '', severity: '', severity_level: '', trust: '', report_id: undefined, kind: 'own_review', event: "Your report is hidden while it's reviewed, because people flagged it." };
  env.answer({
    unread: 2,
    updates: [
      row({ ...own, id: 22, unread: true }),
      row({ ...own, id: 21, unread: false }),
      row({ id: 20, available: false, unread: true, event: 'This report is no longer available', report_line: '', category: '', severity: '', severity_level: '', trust: '' })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const [fresh, read, gone] = env.rows.children.map((li) => li.children[0]);
  const classes = (e) => e.getAttribute('class').split(' ');
  assert.equal(fresh.tagName, 'DIV');
  assert.equal(fresh.hasAttribute('href'), false, 'the hidden row still opens nothing');
  assert.ok(classes(fresh).includes('bell-row--plain'));
  assert.ok(classes(fresh).includes('bell-row--new'), 'an unread hidden row carries the new mark');
  assert.equal(fresh.find('visually-hidden').textContent, 'New. ');
  assert.equal(fresh.find('bell-row__event').textContent, "Your report is hidden while it's reviewed, because people flagged it.");
  assert.equal(classes(read).includes('bell-row--new'), false, 'a read hidden row has no mark');
  assert.equal(read.find('visually-hidden'), null);
  assert.equal(classes(gone).includes('bell-row--new'), false, 'a no longer available row still has no mark');
  assert.equal(gone.find('visually-hidden'), null);
});

// Amended 2026-12-07 (owner, after an unfollow: "didn't disappear
// automatically. I had to refresh"): the open list is no longer frozen. An
// answer with changed rows draws it again; the same rows leave it alone; a row
// keeps its new mark until the list closes.
test('while open the rows follow the poll when they change; closing drops the marks', async () => {
  const env = load();
  env.answer({ unread: 1, updates: [row({ id: 5, unread: true })] });
  await flush();
  env.clickBell();
  await flush();
  env.answer({}, 204);
  await flush();
  // The read mark finished; the bell polls again to learn the true count.
  assert.equal(env.pending().length, 1);
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false })] });
  await flush();
  assert.equal(env.count.hidden, true);
  const before = env.rows.children[0].children[0];
  assert.ok(before.getAttribute('class').split(' ').includes('bell-row--new'), 'the row keeps its new mark while open');
  assert.equal(env.rows.children[0].children[0], before, 'the same rows are not drawn again');

  // An update arrives while the list is open: it is drawn at once and read.
  env.api.refresh();
  env.answer({ unread: 1, updates: [row({ id: 6, report_id: 18, unread: true, event: 'Now disputed' }), row({ id: 5, unread: false })] });
  await flush();
  assert.equal(env.count.hidden, true, 'the open list shows it, so the badge stays clear');
  assert.equal(env.rows.children.length, 2, 'the new row is drawn while open');
  const [fresh, old] = env.rows.children.map((li) => li.children[0]);
  assert.ok(fresh.getAttribute('class').split(' ').includes('bell-row--new'));
  assert.ok(old.getAttribute('class').split(' ').includes('bell-row--new'), 'the first row keeps its mark for this open');
  const posts = env.fetches.filter((f) => f.url === '/api/updates/read');
  assert.deepEqual(JSON.parse(posts[posts.length - 1].init.body), { up_to: 6 });
  env.answer({}, 204);
  await flush();

  // A row the server no longer sends (an unfollow, say) goes away while open,
  // and focus on a row that stays stays on it.
  env.answer({ unread: 0, updates: [row({ id: 6, report_id: 18, unread: false, event: 'Now disputed' }), row({ id: 5, unread: false })] });
  await flush();
  env.rows.children[1].children[0].focus();
  env.api.refresh();
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false })] });
  await flush();
  assert.equal(env.rows.children.length, 1, 'the row the server dropped is gone');
  assert.equal(env.doc.activeElement, env.rows.children[0].children[0], 'focus stays on the row that is still there');

  // Close, then open again: no row has a mark.
  env.pressEscape();
  await flush();
  assert.equal(env.isOpen(), false);
  env.clickBell();
  await flush();
  assert.equal(env.rows.children.length, 1);
  assert.equal(env.rows.children[0].children[0].getAttribute('class').split(' ').includes('bell-row--new'), false);
});

test('a poll answer that was asked before the read mark finished does not bring the count back', async () => {
  const env = load();
  env.answer({ unread: 2, updates: [row({ id: 5, unread: true })] });
  await flush();
  env.api.refresh();
  env.clickBell();
  await flush();
  // The poll started before the open is still unanswered and still says 2.
  const poll = env.pending().find((f) => f.url === '/api/updates');
  assert.ok(poll);
  poll.done = true;
  poll.resolve({ status: 200, ok: true, json: () => Promise.resolve({ unread: 2, updates: [row({ id: 5, unread: true })] }) });
  await flush();
  assert.equal(env.count.hidden, true);
});

// ---- Loading, error and stale ---------------------------------------------------

test('opened before the first answer: loading, aria-busy, focus stays on the X, then the rows', async () => {
  const env = load();
  env.clickBell();
  await flush();
  assert.equal(env.loading.hidden, false);
  assert.equal(env.body.getAttribute('aria-busy'), 'true');
  assert.equal(env.empty.hidden, true);
  assert.equal(env.doc.activeElement, env.closeButton);
  env.answer({ unread: 1, updates: [row({ id: 5 })] });
  await flush();
  assert.equal(env.loading.hidden, true);
  assert.notEqual(env.body.getAttribute('aria-busy'), 'true');
  assert.equal(env.rows.children.length, 1);
  assert.equal(env.count.hidden, true, 'the count stays cleared');
  const post = env.pending().find((f) => f.url === '/api/updates/read');
  assert.ok(post, 'the read mark is sent for the rows that arrived while open');
  assert.deepEqual(JSON.parse(post.init.body), { up_to: 5 });
  assert.equal(env.doc.activeElement, env.closeButton, 'focus does not jump while the person reads');
});

test('first load failed: the error block shows with Try again, which polls', async () => {
  const env = load();
  env.fail();
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.errorBox.hidden, false);
  assert.equal(env.empty.hidden, true);
  assert.equal(env.rows.hidden, true);
  env.errorRetry.fire('click');
  assert.equal(env.pending().length, 1, 'Try again polls');
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.errorBox.hidden, true);
  assert.equal(env.empty.hidden, false);
});

test('a failure after a good list shows the stale line above the rows and keeps the count', async () => {
  const env = load();
  env.answer({ unread: 3, updates: [row({ id: 5, unread: false })] });
  await flush();
  env.api.refresh();
  env.fail();
  await flush();
  assert.equal(env.count.textContent, '3', 'the count keeps its last value');
  env.clickBell();
  await flush();
  assert.equal(env.stale.hidden, false);
  assert.equal(env.rows.hidden, false);
  assert.equal(env.errorBox.hidden, true);
  env.staleRetry.fire('click');
  const retry = env.pending().find((f) => f.url === '/api/updates');
  assert.ok(retry, 'Try again polls');
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false })] });
  await flush();
  assert.equal(env.stale.hidden, true);
});

test('an empty list shows the built empty line', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.empty.hidden, false);
  assert.equal(env.rows.hidden, true);
  assert.equal(env.doc.activeElement, env.closeButton);
});

// ---- My activity ------------------------------------------------------------------

test('My activity on a laptop marks the Updates rows read once, then polls', async () => {
  const env = load({ part: { data: '', rows: [{ id: 12, isNew: true }, { id: 14, isNew: false }, { id: 9, isNew: true }] }, laptop: true });
  const post = env.fetches.find((f) => f.url === '/api/updates/read');
  assert.ok(post, 'the part is on view on load');
  assert.deepEqual(JSON.parse(post.init.body), { up_to: 14 });
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates').length, 0, 'the poll waits for the mark');
  env.answer({}, 204);
  await flush();
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates').length, 1, 'then one poll');
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates/read').length, 1, 'the mark is sent once');
});

test('My activity on a phone marks the rows read only on the Updates part screen', async () => {
  const rowsIn = [{ id: 3, isNew: true }];
  const list = load({ part: { data: '', rows: rowsIn }, laptop: false });
  assert.equal(list.fetches.some((f) => f.url === '/api/updates/read'), false, 'the hub list does not mark');
  const other = load({ part: { data: 'posted', rows: rowsIn }, laptop: false });
  assert.equal(other.fetches.some((f) => f.url === '/api/updates/read'), false);
  const screen = load({ part: { data: 'updates', rows: rowsIn }, laptop: false });
  assert.deepEqual(JSON.parse(screen.fetches.find((f) => f.url === '/api/updates/read').init.body), { up_to: 3 });
});

test('My activity sends no mark when no row is new', async () => {
  const env = load({ part: { data: 'updates', rows: [{ id: 3, isNew: false }] }, laptop: true });
  assert.equal(env.fetches.some((f) => f.url === '/api/updates/read'), false);
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates').length, 1);
});

// ---- The x and Clear all on the Updates page (quick 261207-td2) ---------------
// Owner 2026-12-07: "but the updates doesnt have clear all or x".

const TD2_A = '2026-12-07T10:00:00.123456Z';
const TD2_B = '2026-12-07T09:30:00.000042Z';
const TD2_C = '2026-12-07T09:00:00.500000Z';

function td2Rows() {
  return [
    { id: 5, createdAt: TD2_A },
    { id: 9, createdAt: TD2_B },
    { id: 7, createdAt: TD2_C }
  ];
}

// td2Env loads the Updates page with its controls. With answered, the bell's
// first poll is answered with no rows, so the oldest waiting request is the next one.
async function td2Env(rows = td2Rows(), opts = {}) {
  const { answered = true, ...rest } = opts;
  const env = load({ part: { data: 'updates', controls: true, rows }, ...rest });
  if (answered) {
    env.answer({ unread: 0, updates: [] });
    await flush();
  }
  return env;
}

const td2List = (env) => env.doc.byId['updates-rows'];
const td2X = (env, i) => td2List(env).children[i].children[1];
const td2Id = (env, id) => env.doc.byId[id];
const td2Posts = (env, url) => env.fetches.filter((f) => f.url === url);

test('td2: an x press removes the li at once and sends one POST with the row strings, before the bell has answered', async () => {
  const env = await td2Env(td2Rows(), { answered: false });
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2List(env).children.length, 2, 'the row is gone before the server answers');
  assert.equal(td2List(env).children[0].getAttribute('data-update-id'), '9');
  const posts = td2Posts(env, '/api/updates/dismiss');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.method, 'POST');
  assert.equal(posts[0].init.body, `{"id":5,"created_at":"${TD2_A}"}`, 'the li string, verbatim, though the bell never listed the row');
  assert.equal(td2Id(env, 'updates-remove-error').hidden, true);
  assert.equal(td2Count(env), '2');
});

function td2Count(env) { return env.doc.pageCount.textContent; }

test('td2: a 500 puts the li back at its index and shows the line, and the next x hides it', async () => {
  const env = await td2Env();
  const middle = td2List(env).children[1];
  td2X(env, 1).fire('click', { detail: 1 });
  assert.equal(td2List(env).children.length, 2);
  env.answer({}, 500);
  await flush();
  assert.equal(td2List(env).children.length, 3);
  assert.equal(td2List(env).children[1], middle, 'back at its old place');
  const err = td2Id(env, 'updates-remove-error');
  assert.equal(err.hidden, false);
  assert.equal(err.textContent, "Couldn't remove. Try again.");
  assert.equal(td2Count(env), '3');
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(err.hidden, true, 'the next x hides the line');
});

test('td2: a network failure puts the li back too', async () => {
  const env = await td2Env();
  td2X(env, 2).fire('click', { detail: 1 });
  env.fail();
  await flush();
  assert.equal(td2List(env).children.length, 3);
  assert.equal(td2List(env).children[2].getAttribute('data-update-id'), '7');
  assert.equal(td2Id(env, 'updates-remove-error').hidden, false);
});

test('td2: removing the last row hides the list, the count and Clear all and shows No updates yet with focus on its title', async () => {
  const env = await td2Env([{ id: 5, createdAt: TD2_A }]);
  const title = td2Id(env, 'updates-empty-title');
  const calls = [];
  title.focus = function (opts) { calls.push(opts || null); env.doc.activeElement = this; };
  td2X(env, 0).focus();
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2List(env).hidden, true);
  assert.equal(env.doc.pageCount.hidden, true);
  assert.equal(td2Id(env, 'updates-clear').hidden, true);
  assert.equal(td2Id(env, 'updates-cut').hidden, true);
  assert.equal(td2Id(env, 'updates-empty').hidden, false);
  assert.equal(JSON.stringify(calls), '[{"focusVisible":false}]');
  assert.equal(env.doc.activeElement, title);
});

test('td2: focus goes to the next x, else the previous x, and a key keeps the ring', async () => {
  const env = await td2Env();
  td2X(env, 1).focus();
  td2X(env, 1).fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '7', 'the next row x');
  env.doc.activeElement.fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '5', 'no next row, so the previous x');
  const calls = [];
  const env2 = await td2Env();
  const target = td2X(env2, 1);
  target.focus = function (opts) { calls.push(opts || null); env2.doc.activeElement = this; };
  td2X(env2, 0).focus();
  td2X(env2, 0).fire('click', { detail: 0 });
  assert.deepEqual(calls, [null], 'a key press keeps the focus ring');
});

test('td2: a failed x does not move focus', async () => {
  const env = await td2Env();
  td2X(env, 0).focus();
  td2X(env, 0).fire('click', { detail: 1 });
  const where = env.doc.activeElement;
  env.answer({}, 500);
  await flush();
  assert.equal(env.doc.activeElement, where);
});

test('td2: a bad data-remove sends nothing', async () => {
  for (const bad of ['0', 'abc', '-3', '1e3', '']) {
    const env = await td2Env();
    td2X(env, 0).setAttribute('data-remove', bad);
    td2X(env, 0).fire('click', { detail: 1 });
    assert.equal(td2Posts(env, '/api/updates/dismiss').length, 0, `no request for ${JSON.stringify(bad)}`);
    assert.equal(td2List(env).children.length, 3);
  }
  const env = await td2Env();
  td2List(env).children[0].removeAttribute('data-created-at');
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2Posts(env, '/api/updates/dismiss').length, 0, 'a row with no created_at is left alone');
});

test('td2: a bell answer asked before the page remove ended is dropped, and a poll runs when it ends', async () => {
  const env = await td2Env();
  env.api.refresh(); // a poll asked before the remove
  td2X(env, 0).fire('click', { detail: 1 });
  env.answer({ unread: 7, updates: [] }); // the old answer: dropped whole
  await flush();
  assert.equal(env.count.hidden, true, 'the old answer did not set the badge');
  env.answer({}, 204);
  await flush();
  assert.equal(env.pending().length, 1, 'a poll runs after the remove');
  env.answer({ unread: 3, updates: [] });
  await flush();
  assert.equal(env.count.textContent, '3');
});

test('td2: Clear all stays shown while the page has rows and the cut line and count follow the rows', async () => {
  const env = await td2Env();
  td2X(env, 0).fire('click', { detail: 1 });
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2Id(env, 'updates-clear').hidden, false);
  assert.equal(env.doc.pageCount.textContent, '1');
  assert.equal(env.doc.pageCount.hidden, false);
  assert.equal(td2Id(env, 'updates-cut').hidden, false);
  assert.equal(td2Id(env, 'updates-empty').hidden, true);
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2Id(env, 'updates-clear').hidden, true);
  assert.equal(td2Id(env, 'updates-empty').hidden, false);
});

test('td2: Clear all opens the bell box with the question focused and sends nothing', async () => {
  const env = await td2Env();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  assert.equal(env.clearDialog.open, true);
  assert.equal(env.doc.activeElement, td2Id(env, 'bell-clear-title'));
  assert.equal(td2Posts(env, '/api/updates/clear').length, 0);
  assert.equal(td2List(env).children.length, 3);
});

test('td2: Clear sends one POST with the largest page id and the first li created_at, disabling both buttons', async () => {
  const env = await td2Env();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  const posts = td2Posts(env, '/api/updates/clear');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.method, 'POST');
  assert.equal(posts[0].init.body, `{"up_to":9,"created_at":"${TD2_A}"}`, 'the page ids and strings, not the bell answer');
  assert.equal(td2Id(env, 'bell-clear-yes').disabled, true);
  assert.equal(td2Id(env, 'bell-clear-cancel').disabled, true);
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  assert.equal(td2Posts(env, '/api/updates/clear').length, 1, 'a second press does nothing');
});

test('td2: on success the box closes, the page empties, No updates yet shows, focus is on its title, a poll runs and the bell rows are not redrawn', async () => {
  const env = load({ part: { data: 'updates', controls: true, rows: td2Rows() } });
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false }), row({ id: 9, unread: false })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.rows.children.length, 2);
  env.api.refresh(); // asked before the clear finished
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false })] }); // old answer, dropped
  await flush();
  env.answer({}, 204);
  await flush();
  assert.equal(env.clearDialog.open, false);
  assert.equal(td2List(env).children.length, 0);
  assert.equal(td2List(env).hidden, true);
  assert.equal(td2Id(env, 'updates-empty').hidden, false);
  assert.equal(td2Id(env, 'updates-clear').hidden, true);
  assert.equal(env.doc.pageCount.hidden, true);
  assert.equal(env.doc.activeElement, td2Id(env, 'updates-empty-title'));
  assert.equal(env.rows.children.length, 2, 'the bell rows stay until the next answer');
  assert.equal(env.clearButton.hidden, false, 'the bell Clear all is untouched');
  assert.equal(env.pending().length, 1, 'a poll runs after the clear');
  assert.equal(td2Id(env, 'bell-clear-yes').disabled, false);
});

test('td2: a failed Clear keeps the box open with its line and the title focused, and the page rows stay', async () => {
  for (const how of ['status', 'network']) {
    const env = await td2Env();
    td2Id(env, 'updates-clear').fire('click', { detail: 0 });
    td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
    if (how === 'status') { env.answer({}, 500); } else { env.fail(); }
    await flush();
    assert.equal(env.clearDialog.open, true, `${how}: the box stays open`);
    const line = td2Id(env, 'bell-clear-error');
    assert.equal(line.hidden, false);
    assert.equal(line.textContent, "Couldn't clear. Try again.");
    assert.equal(env.doc.activeElement, td2Id(env, 'bell-clear-title'));
    assert.equal(td2List(env).children.length, 3);
    assert.equal(td2Id(env, 'bell-clear-yes').disabled, false);
  }
});

test('td2: Cancel and Escape close the box, send nothing and put focus on the page Clear all', async () => {
  const env = await td2Env();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-cancel').fire('click', { detail: 0 });
  assert.equal(env.clearDialog.open, false);
  assert.equal(td2Posts(env, '/api/updates/clear').length, 0);
  assert.equal(env.doc.activeElement, td2Id(env, 'updates-clear'));
  assert.equal(td2List(env).children.length, 3);

  // Escape is the cancel event and then the browser closes the box.
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  const evt = env.clearDialog.fire('cancel');
  assert.equal(evt.defaultPrevented, false, 'held only while a Clear is on its way');
  env.clearDialog.close();
  assert.equal(env.doc.activeElement, td2Id(env, 'updates-clear'));
  assert.equal(td2Posts(env, '/api/updates/clear').length, 0);

  // A pointer press draws no ring.
  const calls = [];
  const btn = td2Id(env, 'updates-clear');
  btn.focus = function (opts) { calls.push(opts || null); env.doc.activeElement = this; };
  btn.fire('click', { detail: 1 });
  td2Id(env, 'bell-clear-cancel').fire('click', { detail: 1 });
  assert.equal(JSON.stringify(calls), '[{"focusVisible":false}]');
});

test('td2: without dialog support Clear all asks with confirm, and a failure shows the line above the list', async () => {
  const env = await td2Env(td2Rows(), { clearBox: 'plain', confirmAnswer: true });
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  assert.deepEqual(env.confirms, ['Clear all updates?']);
  assert.equal(td2Posts(env, '/api/updates/clear').length, 1);
  env.answer({}, 500);
  await flush();
  const err = td2Id(env, 'updates-remove-error');
  assert.equal(err.hidden, false);
  assert.equal(err.textContent, "Couldn't clear. Try again.");
  assert.equal(td2List(env).children.length, 3);

  const declined = await td2Env(td2Rows(), { clearBox: 'plain', confirmAnswer: false });
  td2Id(declined, 'updates-clear').fire('click', { detail: 0 });
  assert.equal(td2Posts(declined, '/api/updates/clear').length, 0);

  const ok = await td2Env(td2Rows(), { clearBox: 'plain', confirmAnswer: true });
  td2Id(ok, 'updates-clear').fire('click', { detail: 0 });
  ok.answer({}, 204);
  await flush();
  assert.equal(td2List(ok).children.length, 0);
  assert.equal(td2Id(ok, 'updates-empty').hidden, false);
  assert.equal(ok.doc.activeElement, td2Id(ok, 'updates-empty-title'));
});

test('td2: the bell Clear all still sends the bell bounds after a page Clear was cancelled', async () => {
  const env = load({ part: { data: 'updates', controls: true, rows: td2Rows() } });
  env.answer({ unread: 0, updates: [row({ id: 3, unread: false, created_at: TD2_B })] });
  await flush();
  env.clickBell();
  await flush();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-cancel').fire('click', { detail: 0 });
  env.clearButton.fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  const posts = td2Posts(env, '/api/updates/clear');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.body, `{"up_to":3,"created_at":"${TD2_B}"}`);
  env.answer({}, 204);
  await flush();
  assert.equal(env.rows.hidden, true, 'the bell list emptied, as before');
  assert.equal(td2List(env).children.length, 3, 'the page rows stay: a bell clear is not live on the page');
});

// ---- The Updates part inside the laptop stack (quick 261207-wgp) --------------
// Owner 2026-12-07: "just add the updates to my activity now". On the laptop My
// activity stacks four parts with Updates first, so the x and Clear all work on
// a page whose data-part is empty, found by id as on the Updates screen.
// Amended 2026-12-07 (owner: "Just like keep it as like, updates and an
// arrow"): the laptop stack now draws Updates as one row that opens the Updates
// screen, so no page with an empty data-part holds the rows. These tests stay
// as guards that the script does not depend on the screen it runs on.

async function wgpStack(rows = td2Rows(), part = {}) {
  const env = load({ part: { data: '', controls: true, rows, ...part }, laptop: true });
  env.answer({ unread: 0, updates: [] });
  await flush();
  return env;
}

test('wgp: on the laptop stack an x press removes the li at once and sends one POST with the row strings', async () => {
  const env = await wgpStack();
  td2X(env, 0).fire('click', { detail: 1 });
  assert.equal(td2List(env).children.length, 2, 'the row is gone before the server answers');
  const posts = td2Posts(env, '/api/updates/dismiss');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.method, 'POST');
  assert.equal(posts[0].init.body, `{"id":5,"created_at":"${TD2_A}"}`);
});

test('wgp: on the laptop stack Clear all opens the bell box and Clear sends one POST with the largest page id', async () => {
  const env = await wgpStack();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  assert.equal(env.clearDialog.open, true);
  assert.equal(td2Posts(env, '/api/updates/clear').length, 0, 'asking sends nothing');
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  const posts = td2Posts(env, '/api/updates/clear');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.body, `{"up_to":9,"created_at":"${TD2_A}"}`);
});

test('wgp: on the laptop stack a successful Clear empties the page and shows No updates yet', async () => {
  const env = await wgpStack();
  td2Id(env, 'updates-clear').fire('click', { detail: 0 });
  td2Id(env, 'bell-clear-yes').fire('click', { detail: 0 });
  env.answer({}, 204);
  await flush();
  assert.equal(env.clearDialog.open, false);
  assert.equal(td2List(env).children.length, 0);
  assert.equal(td2List(env).hidden, true);
  assert.equal(td2Id(env, 'updates-empty').hidden, false);
  assert.equal(td2Id(env, 'updates-clear').hidden, true);
});

test('wgp: on the laptop stack new rows are marked read once on load', async () => {
  const rows = [{ id: 12, createdAt: TD2_A, isNew: true }, { id: 9, createdAt: TD2_B, isNew: false }];
  const env = load({ part: { data: '', controls: true, rows }, laptop: true });
  const posts = env.fetches.filter((f) => f.url === '/api/updates/read');
  assert.equal(posts.length, 1);
  assert.deepEqual(JSON.parse(posts[0].init.body), { up_to: 12 });
});

test('wgp: on a phone Confirmed screen new Updates rows are not marked read', async () => {
  const rows = [{ id: 12, createdAt: TD2_A, isNew: true }];
  const env = load({ part: { data: 'confirmed', controls: true, rows }, laptop: false });
  assert.equal(env.fetches.some((f) => f.url === '/api/updates/read'), false);
});

test('a page without the bell does nothing', () => {
  const sandbox = { window: {}, document: { getElementById: () => null, addEventListener() {} } };
  vm.createContext(sandbox);
  assert.doesNotThrow(() => vm.runInContext(updatesSource, sandbox, { filename: 'updates.js' }));
});

// ---- Quick 261127-kn7 (owner 2026-11-27): the moderator's message ----------

test('kn7: the bell row draws From a moderator: and the words after the type line, as text', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [row({ unread: false, kind: 'own_looked_at', event: 'A moderator looked at your report and kept it.', trust: '', moderator_message: 'Say <b>which</b> road.' })] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  const message = link.find('bell-row__message');
  assert.equal(message.textContent, 'From a moderator: Say <b>which</b> road.');
  assert.equal(message.children.length, 0, 'markup in the words stays text');
  const classes = link.children.map((c) => c.getAttribute('class'));
  assert.ok(classes.indexOf('bell-row__message') === classes.indexOf('bell-row__what') + 1, 'right after the type line');
  assert.ok(classes.indexOf('bell-row__message') < classes.indexOf('bell-row__when'), 'before the time');

  const plain = load();
  plain.answer({ unread: 0, updates: [row({ unread: false })] });
  await flush();
  plain.clickBell();
  await flush();
  assert.equal(plain.rows.children[0].children[0].find('bell-row__message'), null, 'no line without a message');
});

test('kn7: the box draws the message under Why, and hides it for in_review and when absent', async () => {
  let { env } = await openBoxFrom();
  env.answer({ why: 'Why: False', state: 'can_ask', moderator_message: 'Please <i>add</i> the road.' });
  await flush();
  const message = askPart(env, 'message');
  assert.equal(message.hidden, false);
  assert.equal(message.textContent, 'From a moderator: Please <i>add</i> the road.');
  assert.equal(message.children.length, 0);

  ({ env } = await openBoxFrom());
  env.answer({ why: 'Why: False', state: 'can_ask' });
  await flush();
  assert.equal(askPart(env, 'message').hidden, true, 'hidden with no message');

  ({ env } = await openReviewBoxFrom());
  env.answer({ state: 'in_review', text: 'Water', category: 'Flood', severity: 'Low', posted: 'Posted 5 min ago', moderator_message: 'Should not show' });
  await flush();
  assert.equal(askPart(env, 'message').hidden, true, 'hidden for in_review');
  assert.equal(askPart(env, 'message').textContent, '');
});

// ---- Quick 261127-qub (owner 2026-11-27): a removed comment's reason -------

test('qub: the bell row draws the why line after the type line and before the message and the time, as text', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [row({ unread: false, kind: 'own_comment_removed', event: 'A moderator removed your comment.', trust: '', why: 'Why: <b>Spam</b>', moderator_message: 'Please be kind.' })] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  const why = link.find('bell-row__why');
  assert.ok(why, 'the why line is drawn');
  assert.equal(why.textContent, 'Why: <b>Spam</b>');
  assert.equal(why.children.length, 0, 'markup in the words stays text');
  const classes = link.children.map((c) => c.getAttribute('class'));
  assert.ok(classes.indexOf('bell-row__why') === classes.indexOf('bell-row__what') + 1, 'right after the type line');
  assert.ok(classes.indexOf('bell-row__why') < classes.indexOf('bell-row__message'), 'before the message');
  assert.ok(classes.indexOf('bell-row__why') < classes.indexOf('bell-row__when'), 'before the time');

  const plain = load();
  plain.answer({ unread: 0, updates: [row({ unread: false })] });
  await flush();
  plain.clickBell();
  await flush();
  assert.equal(plain.rows.children[0].children[0].find('bell-row__why'), null, 'no line without a why');
});

// Quick 261207-imq (owner, 2026-12-07: "yes add it, bell only"): the follower
// row "testingg started following you" opens the follower's profile, and only
// a path of the profile address shape is ever used as an href.
function followerRow(over = {}) {
  return row({
    id: 5, kind: 'new_follower', report_id: undefined, profile_path: '/u/testingg', available: true, unread: true,
    event: 'testingg started following you', report_line: '', category: '', severity: '', severity_level: '', trust: '',
    label: 'New. testingg started following you. 5 minutes ago', ...over
  });
}

test('a follower row links to the follower profile, carries the new mark and takes focus', async () => {
  const env = load();
  env.answer({ unread: 1, updates: [followerRow()] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  assert.equal(link.tagName, 'A');
  assert.equal(link.getAttribute('href'), '/u/testingg');
  assert.equal(link.find('bell-row__event').textContent, 'testingg started following you');
  assert.equal(link.find('bell-row__what'), null, 'a follower row has no type line');
  assert.ok(link.getAttribute('class').split(' ').includes('bell-row--new'));
  assert.equal(env.doc.activeElement, link, 'focus moves to the follower row link');
});

test('a follower row with a hostile or missing path is a plain row with no href', async () => {
  const paths = ['/u/../x', 'https://example.com/u/abc', 'javascript:alert(1)', undefined];
  for (const p of paths) {
    const env = load();
    env.answer({ unread: 0, updates: [followerRow({ unread: false, profile_path: p })] });
    await flush();
    env.clickBell();
    await flush();
    const el = env.rows.children[0].children[0];
    assert.equal(el.getAttribute('href'), null, `no href for ${String(p)}`);
  }
  const env = load();
  env.answer({ unread: 0, updates: [followerRow({ unread: false, available: false })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.rows.children[0].children[0].getAttribute('href'), null, 'unavailable draws a plain row');
});

test('a follower row that carries a report id never links to a report', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [followerRow({ unread: false, report_id: 17, profile_path: undefined })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.rows.children[0].children[0].getAttribute('href'), null);
});

// Quick 261207-niy (owner, 2026-12-07: "it should just say liked your comment"):
// the like row opens the report at the liked comment, only from checked ids, and
// never falls back to a bare report link.
function likedRow(over = {}) {
  return row({
    id: 6, kind: 'comment_liked', report_id: 17, comment_id: 88, available: true, unread: true,
    event: 'carol_c liked your comment', report_line: 'Water over the bridge', category: 'Flood', severity: 'Critical',
    label: 'New. carol_c liked your comment. Flood, Critical. 5 minutes ago', ...over
  });
}

test('a like row links to the report at the comment, carries the new mark and takes focus', async () => {
  const env = load();
  env.answer({ unread: 1, updates: [likedRow()] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  assert.equal(link.tagName, 'A');
  assert.equal(link.getAttribute('href'), '/?report=17&comment=88');
  assert.equal(link.find('bell-row__event').textContent, 'carol_c liked your comment');
  assert.ok(link.getAttribute('class').split(' ').includes('bell-row--new'));
  assert.equal(env.doc.activeElement, link, 'focus moves to the like row link');
});

test('a like row on a reply adds the thread only when its id passes', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [likedRow({ unread: false, thread_id: 80 })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.rows.children[0].children[0].getAttribute('href'), '/?report=17&comment=88&thread=80');

  for (const bad of ['0', 'javascript:alert(1)', '80;x', -4]) {
    const e2 = load();
    e2.answer({ unread: 0, updates: [likedRow({ unread: false, thread_id: bad })] });
    await flush();
    e2.clickBell();
    await flush();
    assert.equal(e2.rows.children[0].children[0].getAttribute('href'), '/?report=17&comment=88', `no thread for ${String(bad)}`);
  }
});

test('a like row with a hostile or missing id is a plain row, never a bare report link', async () => {
  const cases = [
    { comment_id: undefined }, { comment_id: 'abc' }, { comment_id: 'javascript:alert(1)' }, { comment_id: 0 },
    { comment_id: '88&x=1' }, { report_id: 'javascript:alert(1)' }, { report_id: undefined }, { available: false }
  ];
  for (const over of cases) {
    const env = load();
    env.answer({ unread: 0, updates: [likedRow({ unread: false, ...over })] });
    await flush();
    env.clickBell();
    await flush();
    const el = env.rows.children[0].children[0];
    assert.equal(el.getAttribute('href'), null, `no href for ${JSON.stringify(over)}`);
  }
});

// Owner, 2026-12-08, on the bell row "{username} replied to your comment": "i
// think when we click the notification it shuld open the comment section". A
// comment or reply row opens the report at the newest comment it is about, the
// like row's address, and with no comment id at the report's comments
// (&comments=open), never the bare report. Only checked ids and fixed words.
const COMMENT_ROW_HREF = /^\/\?report=[1-9][0-9]{0,17}(&comment=[1-9][0-9]{0,17}(&thread=[1-9][0-9]{0,17})?|&comments=open)$/;

function commentRow(over = {}) {
  return row({
    id: 8, kind: 'comment_on_yours', report_id: 17, comment_id: 88, available: true, unread: true,
    event: 'carol_c commented on your report', report_line: 'Water over the bridge', category: 'Flood', severity: 'Critical',
    label: 'New. carol_c commented on your report. Flood, Critical. 5 minutes ago', ...over
  });
}

async function hrefOf(u) {
  const env = load();
  env.answer({ unread: u.unread ? 1 : 0, updates: [u] });
  await flush();
  env.clickBell();
  await flush();
  return env.rows.children[0].children[0].getAttribute('href');
}

test('a comment row links to the report at its comment, carries the new mark and takes focus', async () => {
  const env = load();
  env.answer({ unread: 1, updates: [commentRow()] });
  await flush();
  env.clickBell();
  await flush();
  const link = env.rows.children[0].children[0];
  assert.equal(link.tagName, 'A');
  assert.equal(link.getAttribute('href'), '/?report=17&comment=88');
  assert.equal(link.find('bell-row__event').textContent, 'carol_c commented on your report');
  assert.ok(link.getAttribute('class').split(' ').includes('bell-row--new'));
  assert.equal(env.doc.activeElement, link, 'focus moves to the comment row link');
});

test('a reply row links to the report at the reply and adds its thread only when the thread id passes', async () => {
  const reply = { kind: 'reply_to_yours', comment_id: 91, event: 'carol_c replied to your comment', unread: false };
  assert.equal(await hrefOf(commentRow({ ...reply, thread_id: 80 })), '/?report=17&comment=91&thread=80');
  assert.equal(await hrefOf(commentRow({ ...reply })), '/?report=17&comment=91', 'no thread id, no thread');
  for (const bad of ['0', 'javascript:alert(1)', '80;x', -4, '80&x=1']) {
    assert.equal(await hrefOf(commentRow({ ...reply, thread_id: bad })), '/?report=17&comment=91', `no thread for ${String(bad)}`);
  }
});

test('a comment or reply row with no usable comment id opens the report at its comments, never the bare report', async () => {
  for (const kind of ['comment_on_yours', 'reply_to_yours']) {
    for (const comment of [undefined, null, 0, '0', 'abc', 'javascript:alert(1)', '88&x=1', -88, '__proto__']) {
      const href = await hrefOf(commentRow({ kind, unread: false, comment_id: comment, thread_id: 80 }));
      assert.equal(href, '/?report=17&comments=open', `${kind} with comment ${String(comment)}`);
    }
  }
});

test('a comment or reply row with a hostile or missing report id, or no longer available, is a plain row', async () => {
  const cases = [
    { report_id: undefined }, { report_id: 'javascript:alert(1)' }, { report_id: '17&x=1' }, { report_id: 0 },
    { available: false }, { available: false, comment_id: undefined }
  ];
  for (const kind of ['comment_on_yours', 'reply_to_yours']) {
    for (const over of cases) {
      assert.equal(await hrefOf(commentRow({ kind, unread: false, ...over })), null, `${kind} ${JSON.stringify(over)}`);
    }
  }
});

test('every address a comment or reply row gets is built from checked digits and fixed words only', async () => {
  const shapes = [
    {}, { kind: 'reply_to_yours', thread_id: 80 }, { comment_id: undefined }, { comment_id: '<b>1</b>' },
    { thread_id: '"><script>' }, { comment_id: 12345678901234567890 }, { report_id: 123456789 }
  ];
  for (const over of shapes) {
    const href = await hrefOf(commentRow({ unread: false, ...over }));
    assert.ok(href !== null && COMMENT_ROW_HREF.test(href), `${JSON.stringify(over)} gave ${href}`);
  }
});

test('the other report rows still open the bare report address', async () => {
  assert.equal(await hrefOf(row({ unread: false })), '/?report=17');
  assert.equal(await hrefOf(row({ unread: false, kind: 'followed_posted', comment_id: 88 })), '/?report=17');
});

// ---- The x on each row (quick 261207-mbh, owner 2026-12-07: "both") ---------------

// openList opens the bell on read rows, so no read mark is pending.
async function openList(updates, opts) {
  const env = load(opts);
  env.answer({ unread: 0, updates });
  await flush();
  env.clickBell();
  await flush();
  return env;
}

const dismissPosts = (env) => env.fetches.filter((f) => f.url === '/api/updates/dismiss');
const xOf = (env, index) => env.rows.children[index].children[1];

test('mbh: every row gets one x, a separate button after the row element', async () => {
  const env = await openList([
    row({ id: 5, unread: true }),
    row({ id: 6, unread: false, label: 'Now disputed. Flood, Critical. 3 minutes ago' }),
    row({ id: 7, unread: false, label: '', event: 'Now confirmed' })
  ]);
  const [first, second, third] = [0, 1, 2].map((i) => env.rows.children[i]);
  for (const li of [first, second, third]) {
    assert.equal(li.children.length, 2, 'the row element and its x');
    const x = li.children[1];
    assert.equal(x.tagName, 'BUTTON');
    assert.equal(x.getAttribute('type'), 'button');
    assert.equal(x.getAttribute('class'), 'bell-row__remove');
    assert.equal(li.children[0].contains(x), false, 'the x is never inside the row element');
    const icon = x.children[0];
    assert.equal(icon.getAttribute('class'), 'app-icon app-icon--x');
    assert.equal(icon.getAttribute('aria-hidden'), 'true');
    assert.equal(x.textContent, '', 'the x holds no words of its own');
  }
  assert.equal(first.children[1].getAttribute('data-remove'), '5');
  assert.equal(first.children[1].getAttribute('aria-label'), 'Remove Now confirmed. Flood, Critical. 12 minutes ago', 'a leading New. is dropped');
  assert.equal(second.children[1].getAttribute('aria-label'), 'Remove Now disputed. Flood, Critical. 3 minutes ago');
  assert.equal(third.children[1].getAttribute('aria-label'), 'Remove Now confirmed', 'the event words when there is no label');
});

test('mbh: a row with no created_at or a bad id gets no x', async () => {
  const env = await openList([
    row({ id: 5, unread: false, created_at: undefined }),
    row({ id: 6, unread: false, created_at: '' }),
    row({ id: 0, unread: false }),
    row({ id: 'abc', unread: false }),
    row({ id: 7, unread: false })
  ]);
  const counts = env.rows.children.map((li) => li.children.length);
  assert.deepEqual(counts, [1, 1, 1, 1, 2]);
});

test('mbh: pressing an x removes that row at once and sends one POST with the server strings', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  xOf(env, 0).fire('click', { detail: 1 });
  assert.equal(env.rows.children.length, 1, 'the row is gone before the server answers');
  assert.equal(env.rows.children[0].children[1].getAttribute('data-remove'), '6');
  const posts = dismissPosts(env);
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.method, 'POST');
  assert.equal(posts[0].init.body, '{"id":5,"created_at":"2026-12-07T10:00:00.123456Z"}');
  assert.equal(env.removeError.hidden, true);
});

test('mbh: focus moves to the next row x, else the previous one, else the close X', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false }), row({ id: 7, unread: false })]);
  xOf(env, 1).focus();
  xOf(env, 1).fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement, xOf(env, 1), 'the next row x (row 7)');
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '7');
  env.doc.activeElement.fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '5', 'no next row, so the previous x');
  env.doc.activeElement.fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement, env.closeButton, 'no row left, so the close X');
  assert.equal(env.empty.hidden, false, 'No updates yet shows');
  assert.equal(env.rows.hidden, true);
});

test('mbh: a pointer press moves focus with no ring, a key keeps it', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  const calls = [];
  xOf(env, 1).focus = function (opts) { calls.push(opts || null); env.doc.activeElement = this; };
  xOf(env, 0).focus();
  xOf(env, 0).fire('click', { detail: 1 });
  assert.equal(JSON.stringify(calls), '[{"focusVisible":false}]');
  const env2 = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  const calls2 = [];
  xOf(env2, 1).focus = function (opts) { calls2.push(opts || null); env2.doc.activeElement = this; };
  xOf(env2, 0).focus();
  xOf(env2, 0).fire('click', { detail: 0 });
  assert.deepEqual(calls2, [null]);
});

test('mbh: a poll answer asked before the remove finished never draws the row back', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  env.api.refresh(); // a poll asked before the remove
  xOf(env, 0).fire('click', { detail: 1 });
  // The old poll answers, still holding both rows: dropped whole.
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false }), row({ id: 6, unread: false })] });
  await flush();
  assert.equal(env.rows.children.length, 1, 'the old answer did not bring the row back');
  // The remove answers: the bell polls again and that answer is drawn.
  env.answer({}, 204);
  await flush();
  assert.equal(env.pending().length, 1, 'a new poll runs after the remove');
  env.answer({ unread: 0, updates: [row({ id: 6, unread: false })] });
  await flush();
  assert.equal(env.rows.children.length, 1);
  assert.equal(env.rows.children[0].children[1].getAttribute('data-remove'), '6');
});

test('mbh: after the remove the next poll draws a row raised again with the same id and a newer time', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  xOf(env, 0).fire('click', { detail: 1 });
  env.answer({}, 204);
  await flush();
  env.answer({
    unread: 1,
    updates: [row({ id: 5, unread: true, created_at: '2026-12-07T10:05:00.000001Z' }), row({ id: 6, unread: false })]
  });
  await flush();
  assert.equal(env.rows.children.length, 2, 'the raised row is drawn again');
  assert.equal(env.rows.children[0].children[1].getAttribute('data-remove'), '5');
});

test('mbh: a failed remove (500) puts the row back in place and shows the line; the next x hides it', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  xOf(env, 0).fire('click', { detail: 1 });
  env.answer({}, 500);
  await flush();
  assert.equal(env.rows.children.length, 2);
  assert.equal(xOf(env, 0).getAttribute('data-remove'), '5', 'back where it was');
  assert.equal(env.removeError.hidden, false);
  assert.equal(env.removeError.textContent, "Couldn't remove. Try again.");
  // The poll after the failure draws the server's list, which still has both.
  env.answer({ unread: 0, updates: [row({ id: 5, unread: false }), row({ id: 6, unread: false })] });
  await flush();
  assert.equal(env.rows.children.length, 2);
  xOf(env, 1).fire('click', { detail: 1 });
  assert.equal(env.removeError.hidden, true, 'the next x hides the line');
});

test('mbh: a network failure puts the row back too', async () => {
  const env = await openList([row({ id: 5, unread: false })]);
  xOf(env, 0).fire('click', { detail: 1 });
  assert.equal(env.empty.hidden, false);
  env.fail();
  await flush();
  assert.equal(env.rows.children.length, 1);
  assert.equal(env.rows.hidden, false);
  assert.equal(env.empty.hidden, true);
  assert.equal(env.removeError.hidden, false);
});

test('mbh: after a failed remove that moved focus, focus is still on an x in the list', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  xOf(env, 0).focus();
  xOf(env, 0).fire('click', { detail: 0 });
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '6');
  env.answer({}, 500);
  await flush();
  const active = env.doc.activeElement;
  assert.equal(active.getAttribute('data-remove'), '6', 'focus is on the x of row 6');
  assert.ok(env.rows.contains(active), 'and that x is in the redrawn list, not a removed one');
});

test('mbh: a redraw while focus is on an x keeps focus on the x of the same row', async () => {
  const env = await openList([row({ id: 5, unread: false }), row({ id: 6, unread: false })]);
  xOf(env, 1).focus();
  env.api.refresh();
  env.answer({
    unread: 0,
    updates: [row({ id: 7, unread: false, report_id: 18 }), row({ id: 5, unread: false }), row({ id: 6, unread: false })]
  });
  await flush();
  assert.equal(env.rows.children.length, 3);
  assert.equal(env.doc.activeElement.getAttribute('data-remove'), '6');
  assert.ok(env.rows.contains(env.doc.activeElement));
});

test('mbh: removing the last row shows No updates yet', async () => {
  const env = await openList([row({ id: 5, unread: false })]);
  xOf(env, 0).fire('click', { detail: 1 });
  assert.equal(env.rows.hidden, true);
  assert.equal(env.empty.hidden, false);
  env.answer({}, 204);
  await flush();
  env.answer({ unread: 0, updates: [] });
  await flush();
  assert.equal(env.empty.hidden, false);
});

test('mbh: a bad data-remove never sends a request', async () => {
  const env = await openList([row({ id: 5, unread: false })]);
  xOf(env, 0).setAttribute('data-remove', '../x');
  xOf(env, 0).fire('click', { detail: 1 });
  assert.equal(dismissPosts(env).length, 0);
  assert.equal(env.rows.children.length, 1);
});

// ---- Clear all (quick 261207-mbh, owner 2026-12-07: "both") ---------------------

const T7 = '2026-12-07T10:07:00.000001Z';
const T5 = '2026-12-07T10:05:00.000002Z';
const twoRows = () => [row({ id: 7, unread: false, created_at: T7 }), row({ id: 5, unread: false, created_at: T5 })];
const clearPosts = (env) => env.fetches.filter((f) => f.url === '/api/updates/clear');
const boxParts = (env) => ({
  title: env.doc.byId['bell-clear-title'],
  error: env.doc.byId['bell-clear-error'],
  cancel: env.doc.byId['bell-clear-cancel'],
  yes: env.doc.byId['bell-clear-yes']
});
// escape is what a browser does for the Escape key: the cancel event, then the
// close unless the script prevented it.
const escape = (env) => {
  const evt = env.clearDialog.fire('cancel');
  if (!evt.defaultPrevented) { env.clearDialog.close(); }
  return evt;
};

test('mbh: Clear all is hidden while loading, failed, empty or stopped, and shown with rows', async () => {
  let env = load();
  assert.equal(env.clearButton.hidden, true);
  env.clickBell();
  await flush();
  assert.equal(env.clearButton.hidden, true, 'loading');
  env.answer({ unread: 0, updates: twoRows() });
  await flush();
  assert.equal(env.clearButton.hidden, false, 'rows');
  env.api.refresh();
  env.fail();
  await flush();
  assert.equal(env.clearButton.hidden, false, 'the stale list keeps it');

  env = load();
  env.fail();
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.clearButton.hidden, true, 'error');

  env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.clearButton.hidden, true, 'empty');

  env = load();
  env.answer({}, 401);
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.clearButton.hidden, true, 'stopped');
});

test('mbh: Clear all opens the box with the question focused and sends nothing', async () => {
  const env = await openList(twoRows());
  const { title, error } = boxParts(env);
  const before = env.fetches.length;
  env.clearButton.fire('click', { detail: 0 });
  assert.equal(env.clearDialog.open, true);
  assert.equal(env.clearDialog.shown, 1);
  assert.equal(env.doc.activeElement, title, 'the question takes the first focus, no button looks chosen');
  assert.equal(title.textContent, 'Clear all updates?');
  assert.equal(error.hidden, true);
  assert.equal(env.fetches.length, before, 'no request');
  assert.equal(env.clearDialog.parentNode, env.doc.body, 'the box sits at the end of the body');
  assert.equal(env.isOpen(), true, 'the list stays open behind the box');
});

test('mbh: Cancel closes the box, sends nothing, keeps the list and puts focus on Clear all', async () => {
  const env = await openList(twoRows());
  const { cancel } = boxParts(env);
  env.clearButton.fire('click', { detail: 0 });
  cancel.fire('click', { detail: 0 });
  assert.equal(env.clearDialog.open, false);
  assert.equal(clearPosts(env).length, 0);
  assert.equal(env.isOpen(), true);
  assert.equal(env.rows.children.length, 2);
  assert.equal(env.doc.activeElement, env.clearButton);
});

test('mbh: Escape (the cancel event) does the same while idle and is held while a Clear is sent', async () => {
  const env = await openList(twoRows());
  env.clearButton.fire('click', { detail: 0 });
  assert.equal(escape(env).defaultPrevented, false);
  assert.equal(env.clearDialog.open, false);
  assert.equal(env.doc.activeElement, env.clearButton);
  assert.equal(clearPosts(env).length, 0);

  env.clearButton.fire('click', { detail: 0 });
  boxParts(env).yes.fire('click', { detail: 0 });
  assert.equal(escape(env).defaultPrevented, true, 'Escape is held while the Clear is on its way');
  assert.equal(env.clearDialog.open, true);
});

test('mbh: a press inside the box never closes the list behind it; a press outside does', async () => {
  const env = await openList(twoRows());
  const { cancel, title } = boxParts(env);
  env.clearButton.fire('click', { detail: 0 });
  env.doc.fireDoc('click', { target: cancel });
  env.doc.fireDoc('click', { target: title });
  assert.equal(env.isOpen(), true, 'the list is still open');
  cancel.fire('click', { detail: 0 });
  assert.equal(env.isOpen(), true);
  env.doc.fireDoc('click', { target: env.doc.documentElement });
  assert.equal(env.isOpen(), false, 'a press outside both still closes the list');
});

test('mbh: Clear sends one POST with the largest id and the first row created_at, disabling both buttons', async () => {
  const env = await openList([row({ id: 7, unread: false, created_at: T7 }), row({ id: 9, unread: false, created_at: T5 })]);
  const { cancel, yes } = boxParts(env);
  env.clearButton.fire('click', { detail: 0 });
  yes.fire('click', { detail: 0 });
  const posts = clearPosts(env);
  assert.equal(posts.length, 1);
  assert.equal(posts[0].init.method, 'POST');
  assert.equal(posts[0].init.body, `{"up_to":9,"created_at":"${T7}"}`, 'the largest id and the first drawn row created_at, verbatim');
  assert.equal(yes.disabled, true);
  assert.equal(cancel.disabled, true);
  yes.fire('click', { detail: 0 });
  assert.equal(clearPosts(env).length, 1, 'a second press while sending does nothing');
});

test('mbh: on success the box closes, No updates yet shows, Clear all hides, focus is on the close X, then a poll runs', async () => {
  const env = await openList(twoRows());
  const { yes, cancel } = boxParts(env);
  env.api.refresh(); // asked before the clear finished
  env.clearButton.fire('click', { detail: 0 });
  yes.fire('click', { detail: 0 });
  // The old answer still holds both rows and is dropped whole.
  env.answer({ unread: 0, updates: twoRows() });
  await flush();
  env.answer({}, 204);
  await flush();
  assert.equal(env.clearDialog.open, false);
  assert.equal(env.rows.hidden, true);
  assert.equal(env.empty.hidden, false);
  assert.equal(env.clearButton.hidden, true);
  assert.equal(env.doc.activeElement, env.closeButton);
  assert.equal(yes.disabled, false);
  assert.equal(cancel.disabled, false);
  assert.equal(env.pending().length, 1, 'a poll runs after the clear');

  // A row newer than the bounds comes back with that poll, and Clear all with it.
  env.answer({ unread: 1, updates: [row({ id: 11, unread: true, created_at: '2026-12-07T10:30:00.000001Z' })] });
  await flush();
  assert.equal(env.rows.children.length, 1);
  assert.equal(env.clearButton.hidden, false);
});

test('mbh: a failed Clear keeps the box open with its line and the title focused', async () => {
  for (const how of ['status', 'network']) {
    const env = await openList(twoRows());
  const { title, error, yes, cancel } = boxParts(env);
    env.clearButton.fire('click', { detail: 0 });
    yes.fire('click', { detail: 0 });
    if (how === 'status') { env.answer({}, 500); } else { env.fail(); }
    await flush();
    assert.equal(env.clearDialog.open, true, how);
    assert.equal(error.hidden, false, how);
    assert.equal(error.textContent, "Couldn't clear. Try again.", how);
    assert.equal(env.rows.children.length, 2, `${how}: the rows are unchanged`);
    assert.equal(env.doc.activeElement, title, how);
    assert.equal(yes.disabled, false, how);
    assert.equal(cancel.disabled, false, how);
    // Cancel still works, and the next open starts with no line.
    cancel.fire('click', { detail: 0 });
    assert.equal(env.clearDialog.open, false, how);
    env.clearButton.fire('click', { detail: 0 });
    assert.equal(error.hidden, true, `${how}: a new box starts with no line`);
  }
});

test('mbh: the Tab trap skips a hidden Clear all and wraps at both ends', async () => {
  const env = load();
  env.answer({ unread: 0, updates: [] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.clearButton.hidden, true);
  assert.equal(env.doc.activeElement, env.closeButton);
  let evt = env.panel.fire('keydown', { key: 'Tab', shiftKey: true });
  assert.equal(evt.defaultPrevented, true, 'Shift+Tab on the close X wraps');
  assert.equal(env.doc.activeElement, env.seeAll, 'to the last control, not out of the list');
  evt = env.panel.fire('keydown', { key: 'Tab', shiftKey: false });
  assert.equal(evt.defaultPrevented, true, 'Tab on the last control wraps');
  assert.equal(env.doc.activeElement, env.closeButton, 'to the close X, never the hidden Clear all');

  // With rows, Clear all is the first stop.
  const env2 = await openList(twoRows());
  env2.clearButton.focus();
  evt = env2.panel.fire('keydown', { key: 'Tab', shiftKey: true });
  assert.equal(evt.defaultPrevented, true);
  assert.equal(env2.doc.activeElement, env2.seeAll);
  evt = env2.panel.fire('keydown', { key: 'Tab', shiftKey: false });
  assert.equal(env2.doc.activeElement, env2.clearButton);
});

test('mbh: a pointer press draws no focus ring after the box, a key or Escape keeps it', async () => {
  const run = async (open, answer, how) => {
    const env = await openList(twoRows());
    const calls = [];
    env.clearButton.focus = function (o) { calls.push(o ? JSON.stringify(o) : null); env.doc.activeElement = this; };
    const { cancel } = boxParts(env);
    env.clearButton.fire('click', { detail: open });
    if (how === 'escape') { escape(env); } else { cancel.fire('click', { detail: answer }); }
    return calls;
  };
  assert.deepEqual(await run(1, 1, 'cancel'), ['{"focusVisible":false}'], 'tap, tap');
  assert.deepEqual(await run(0, 0, 'cancel'), [null], 'key, key');
  assert.deepEqual(await run(1, 0, 'cancel'), [null], 'a key after a tap keeps the ring');
  assert.deepEqual(await run(1, 1, 'escape'), [null], 'Escape keeps the ring');
});

test('mbh: without dialog support Clear all asks with confirm', async () => {
  const env = await openList(twoRows(), { clearBox: 'plain', confirmAnswer: true });
  env.clearButton.fire('click', { detail: 0 });
  assert.deepEqual([...env.confirms], ['Clear all updates?']);
  assert.equal(clearPosts(env).length, 1, 'yes sends the clear');
  assert.equal(clearPosts(env)[0].init.body, `{"up_to":7,"created_at":"${T7}"}`);
  env.answer({}, 204);
  await flush();
  assert.equal(env.empty.hidden, false);
  assert.equal(env.doc.activeElement, env.closeButton);

  const no = await openList(twoRows(), { clearBox: 'plain', confirmAnswer: false });
  no.clearButton.fire('click', { detail: 0 });
  assert.equal(clearPosts(no).length, 0, 'no sends nothing');
  assert.equal(no.rows.children.length, 2);
});

// ---- The Demo bell (2026-12-09, quick 261208-wsz plan 03) ---------------------
//
// A Demo page is drawn for a real signed in visitor, so the bell must never
// reach the real account's bell. On a page that says data-demo="1" every address
// comes from the page's Demo API base and the trigger's data-report-href, each
// checked against a closed pattern, and a page that fails the check sends
// nothing. A real page is unchanged (the tests above all run on one).

const DEMO_BASE = '/demo/api/v/abcDEF123_-xyzABCDEF12';
const DEMO_REPORT = '/demo?v=abcDEF123_-xyzABCDEF12&from=welcome&report=';

test('demo: the list, read, remove and clear requests go to the page\'s Demo base and a row opens the Demo report', async () => {
  const env = load({ demo: { base: DEMO_BASE, reportHref: DEMO_REPORT } });
  assert.equal(env.fetches.length, 1);
  assert.equal(env.fetches[0].url, DEMO_BASE + '/updates', 'the first poll');
  env.answer({ unread: 1, updates: [row({ id: 9, report_id: 26, unread: true }), row({ id: 8, report_id: 27, unread: false })] });
  await flush();
  env.clickBell();
  await flush();
  const first = env.rows.children[0].children[0];
  assert.equal(first.tagName, 'A');
  assert.equal(first.getAttribute('href'), DEMO_REPORT + '26', 'a Demo address, never /?report=');
  const read = env.pending().find((f) => f.url === DEMO_BASE + '/updates/read');
  assert.ok(read, 'the read mark goes to the Demo base');
  assert.deepEqual(JSON.parse(read.init.body), { up_to: 9 });

  // The x on the second row.
  env.rows.children[1].children[1].fire('click', { detail: 1 });
  const dismiss = env.fetches.filter((f) => f.url === DEMO_BASE + '/updates/dismiss');
  assert.equal(dismiss.length, 1);
  assert.equal(dismiss[0].init.body, '{"id":8,"created_at":"2026-12-07T10:00:00.123456Z"}');

  // Clear all, asked in the box.
  env.clearButton.fire('click', { detail: 0 });
  env.doc.byId['bell-clear-yes'].fire('click', { detail: 0 });
  const clear = env.fetches.filter((f) => f.url === DEMO_BASE + '/updates/clear');
  assert.equal(clear.length, 1);
  assert.equal(JSON.parse(clear[0].init.body).up_to, 9);

  const real = env.fetches.filter((f) => f.url.startsWith('/api/'));
  assert.deepEqual(real.map((f) => f.url), [], 'no request names a real /api/ address');
});

test('demo: a comment row and a like row take the Demo report prefix too, and a follower or box row is plain', async () => {
  const env = load({ demo: { base: DEMO_BASE, reportHref: DEMO_REPORT } });
  env.answer({
    unread: 0,
    updates: [
      row({ id: 5, kind: 'comment_liked', report_id: 26, comment_id: 4, unread: false }),
      row({ id: 4, kind: 'new_follower', report_id: undefined, profile_path: '/u/someone', unread: false }),
      row({ id: 3, kind: 'own_removed', report_id: 26, review_report_id: 26, unread: false })
    ]
  });
  await flush();
  env.clickBell();
  await flush();
  const els = env.rows.children.map((li) => li.children[0]);
  assert.equal(els[0].getAttribute('href'), DEMO_REPORT + '26&comment=4');
  assert.equal(els[1].hasAttribute('href'), false, 'no /u/ link on a Demo page');
  assert.equal(els[2].hasAttribute('href'), false);
  assert.equal(els[2].hasAttribute('data-review-ask'), false, 'no review box row on a Demo page');
});

test('demo: a Demo page with no base, an unsafe base or no safe report address sends nothing and draws nothing', async () => {
  const cases = [
    { demo: { reportHref: DEMO_REPORT } },
    { demo: { base: '/api', reportHref: DEMO_REPORT } },
    { demo: { base: '//evil.example/demo/api/v/abcDEF123_-xyzABCDEF12', reportHref: DEMO_REPORT } },
    { demo: { base: '/demo/api/v/short', reportHref: DEMO_REPORT } },
    { demo: { base: DEMO_BASE + '/x', reportHref: DEMO_REPORT } },
    { demo: { base: DEMO_BASE } },
    { demo: { base: DEMO_BASE, reportHref: '/?report=' } },
    { demo: { base: DEMO_BASE, reportHref: '/demo?v=abc&report' } },
    { demo: { base: DEMO_BASE, reportHref: 'https://evil.example/demo?report=' } }
  ];
  for (const opts of cases) {
    const env = load(opts);
    assert.equal(env.fetches.length, 0, `no request for ${JSON.stringify(opts)}`);
    assert.equal(env.intervals.length, 0, 'no timer');
    env.clickBell();
    await flush();
    assert.equal(env.fetches.length, 0, 'the bell opens nothing and asks nothing');
    assert.equal(env.rows.children.length, 0, 'no row, so no link');
    assert.equal(env.api, undefined, 'the script did not start');
  }
});

test('demo: a real page is unchanged: the four /api/updates literals and /?report= links', async () => {
  const env = load();
  assert.equal(env.fetches[0].url, '/api/updates');
  env.answer({ unread: 1, updates: [row({ id: 9, report_id: 17, unread: true }), row({ id: 8, report_id: 18, unread: false })] });
  await flush();
  env.clickBell();
  await flush();
  assert.equal(env.rows.children[0].children[0].getAttribute('href'), '/?report=17');
  assert.ok(env.pending().find((f) => f.url === '/api/updates/read'));
  env.rows.children[1].children[1].fire('click', { detail: 1 });
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates/dismiss').length, 1);
  env.clearButton.fire('click', { detail: 0 });
  env.doc.byId['bell-clear-yes'].fire('click', { detail: 0 });
  assert.equal(env.fetches.filter((f) => f.url === '/api/updates/clear').length, 1);
});
