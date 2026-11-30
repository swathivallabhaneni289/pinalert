// place_search_typing_test.mjs - runs the real web/static/js/map-tools.js in
// a Node sandbox and checks the map's place search while the reader types
// (quick 261016-sfu): one search after a 300 ms pause and at least 3 letters,
// a newer search ends the older one, nothing on screen from the reader's own
// typing when a search fails, and Enter still shows every line. Quick
// 261016-sne adds the quiet retry: a 429 or a 503 from typing tries the latest
// text again after the answer's Retry-After or 1 second, at most 3 times, and
// only the failure after the last try shows the line. A search whose request
// never settles, as WebKit can leave an aborted one, fails at its 8 second
// limit like a network error.
//
// Run it with: node --test web/place_search_typing_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what map-tools.js calls: a minimal element model, fake
// timers, a fetch the test answers by hand, and fake Pinalert and PinalertMap.
// The fake Pinalert carries the real time limit of app.js.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'map-tools.js'), 'utf8');
// The real shared time limit of app.js (Pinalert.requestTimeout), cut out of
// the file so the sandbox runs the page's own limit on its fake timers.
const appSource = fs.readFileSync(path.join(here, 'static', 'js', 'app.js'), 'utf8');
const limitAt = appSource.indexOf('  function requestTimeout(ms, what) {');
assert.notEqual(limitAt, -1, 'app.js defines requestTimeout');
const limitSource = appSource.slice(limitAt, appSource.indexOf('\n  }\n', limitAt) + 4);

const UNAVAILABLE = 'Search unavailable. Try again in a moment.';
const TOO_SHORT = 'Type at least 3 letters.';
const SEARCHING = 'Searching…';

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
    this.value = '';
    this.type = '';
    const self = this;
    this.classList = {
      add: (n) => { if (!self.classes().includes(n)) { self.className = (self.className + ' ' + n).trim(); } },
      remove: (n) => { self.className = self.classes().filter((c) => c !== n).join(' '); },
      toggle: (n, on) => { if (on) { self.classList.add(n); } else { self.classList.remove(n); } },
      contains: (n) => self.classes().includes(n)
    };
  }
  classes() { return this.className.split(/\s+/).filter(Boolean); }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) { node.parentNode = this; this.children.push(node); return node; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  dispatch(evt) { (this.handlers[evt.type] || []).slice().forEach((h) => h(evt)); }
  focus() { this.doc.activeElement = this; }
  contains(node) {
    for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } }
    return false;
  }
  closest(selector) {
    const cls = selector.slice(1);
    for (let n = this; n; n = n.parentNode) { if (n.classList && n.classList.contains(cls)) { return n; } }
    return null;
  }
  descendants() {
    const out = [];
    for (const c of this.children) { out.push(c, ...c.descendants()); }
    return out;
  }
  querySelectorAll(selector) {
    const cls = selector.slice(1);
    return this.descendants().filter((el) => el.classList.contains(cls));
  }
  querySelector(selector) { return this.querySelectorAll(selector)[0] || null; }
}

// setup loads map-tools.js. abortRejects says whether an abort ends the
// request's promise, as Chromium does, or leaves it unsettled, as WebKit
// sometimes does. nativeTimeout takes AbortController away and gives a native
// timeout signal that never fires, so only the page's own timer is left.
// Amended 2026-11-30 (owner, quick 261130-w8x): the box asks people too. A
// request to /api/people goes to peopleRequests, apart from the place
// requests, and by default (people: 'empty') is answered at once with no one,
// so every place test runs as before; people: 'manual' leaves them to the test.
// window.location.assign is recorded in assigned, and key() sends a keydown to
// the form and says whether it was prevented.
function setup({ abortRejects = true, nativeTimeout = false, people = 'empty' } = {}) {
  const doc = {
    activeElement: null,
    handlers: {},
    byId: {},
    byClass: {},
    createElement(tag) { return new FakeEl(doc, tag); },
    getElementById(id) { return doc.byId[id] || null; },
    querySelector(selector) { return doc.byClass[selector] || null; },
    addEventListener(type, fn) { (doc.handlers[type] = doc.handlers[type] || []).push(fn); }
  };
  const make = (tag, id, parent) => {
    const el = new FakeEl(doc, tag, id);
    if (id) { doc.byId[id] = el; }
    if (parent) { parent.appendChild(el); }
    return el;
  };
  // Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
  // the form is the always drawn field in the top bar, so the fake page has
  // the form with the input, the status line and the results, and no tools
  // layer parent, no open button and no close button. The Phase 3.1 and
  // Phase 4 hands-on tests are walked on this layout after Phase 3.4 is built.
  const form = make('form', 'map-search');
  const input = make('input', 'map-search-input', form);
  const status = make('p', 'map-search-status', form);
  status.hidden = true;
  const results = make('div', 'map-search-results', form);
  results.hidden = true;
  const outside = make('div', 'outside');

  // Fake timers: the test moves the clock.
  let now = 0;
  let nextId = 1;
  const timers = new Map();
  const window = {
    setTimeout(fn, ms) { const id = nextId++; timers.set(id, { at: now + ms, fn }); return id; },
    clearTimeout(id) { timers.delete(id); },
    matchMedia: () => ({ matches: false }),
    location: { assign(u) { assigned.push(u); } }
  };
  const advance = (ms) => {
    now += ms;
    for (;;) {
      const due = [...timers.entries()].filter(([, t]) => t.at <= now).sort((a, b) => a[1].at - b[1].at)[0];
      if (!due) { return; }
      timers.delete(due[0]);
      due[1].fn();
    }
  };

  const assigned = [];
  // fetch is answered by hand. Each call is kept with its abort state.
  const requests = [];
  const peopleRequests = [];
  const fetch = (u, opts) => new Promise((resolve, reject) => {
    const req = { url: u, signal: opts && opts.signal, resolve, reject, aborted: false };
    if (req.signal) {
      req.signal.addEventListener('abort', () => {
        req.aborted = true;
        if (abortRejects) {
          const err = new Error('aborted');
          err.name = 'AbortError';
          reject(err);
        }
      });
    }
    if (String(u).startsWith('/api/people')) {
      peopleRequests.push(req);
      if (people === 'empty') { answer(req, 200, { people: [] }); }
      return;
    }
    requests.push(req);
  });
  const answer = (req, status, body, headers) => req.resolve({
    ok: status >= 200 && status < 300,
    status,
    headers: { get: (name) => (headers && Object.hasOwn(headers, name) ? headers[name] : null) },
    json: () => Promise.resolve(body)
  });

  const Pinalert = {
    state: { category: '', place: null },
    CHIP_LABELS: {},
    setText: (el, v) => { el.textContent = v === null || v === undefined ? '' : String(v); },
    subscribe: () => {},
    setCenter: () => {},
    setPlace: (p) => { Pinalert.state.place = p; },
    dropFocus: () => {},
    fetchReports: () => {},
    setCategory: () => {}
  };
  // Amended 2026-10-23 by plan 04-32 (owner): the search reads the map zoom
  // and a pick draws a place mark, so the fake map has both and records them.
  const view = { zoom: 13 };
  const moves = [];
  const marks = [];
  const PinalertMap = {
    getCenter: () => ({ lat: 17.385, lon: 78.4867 }),
    getZoom: () => view.zoom,
    setPlaceMark: (lat, lon) => { marks.push([lat, lon]); },
    clearPlaceMark: () => {},
    moveTo: (lat, lon, zoom) => { moves.push([lat, lon, zoom]); },
    recenterOnReader: () => Promise.resolve({ own: true }),
    cancelRecenter: () => {}
  };
  const sandbox = { window, document: doc, Pinalert, PinalertMap, fetch, AbortController, Array, String, Object, isFinite, encodeURIComponent, parseInt };
  if (nativeTimeout) {
    delete sandbox.AbortController;
    sandbox.AbortSignal = { timeout: () => ({ addEventListener() {} }) };
  }
  window.Pinalert = Pinalert;
  window.PinalertMap = PinalertMap;
  vm.createContext(sandbox);
  vm.runInContext(limitSource, sandbox);
  Pinalert.requestTimeout = sandbox.requestTimeout;
  vm.runInContext(source, sandbox);

  const type = (text) => { input.value = text; input.dispatch({ type: 'input' }); };
  const enter = () => form.dispatch({ type: 'submit', preventDefault() {} });
  const query = (req) => new URL(req.url, 'https://pinalert.example').searchParams.get('q');
  const rows = () => results.querySelectorAll('.map-search__result');
  const personRows = () => results.querySelectorAll('.map-search__person');
  const key = (name) => {
    const evt = { type: 'keydown', key: name, prevented: false, preventDefault() { evt.prevented = true; } };
    form.dispatch(evt);
    return evt.prevented;
  };
  return { input, status, results, outside, doc, form, requests, peopleRequests, assigned, answer, advance, type, enter, query, rows, personRows, key, timers, view, moves, marks };
}

const settle = () => new Promise((resolve) => setImmediate(resolve));

const hyderabad = { results: [{ name: 'Hyderabad', display_name: 'Hyderabad, Telangana', lat: 17.385, lon: 78.4867 }] };

test('one search after a 300 ms pause, none while typing goes on', async () => {
  const p = setup();
  p.type('Hyd');
  p.advance(200);
  p.type('Hyde');
  p.advance(200);
  p.type('Hyder');
  p.advance(299);
  assert.equal(p.requests.length, 0, 'nothing is sent before a 300 ms pause');
  p.advance(1);
  assert.equal(p.requests.length, 1, 'one search after the pause');
  assert.equal(p.query(p.requests[0]), 'Hyder');
  assert.equal(p.status.hidden, true, 'a typed search shows no Searching line');
  assert.notEqual(p.status.textContent, SEARCHING);

  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1, 'the result list shows');
  assert.equal(p.results.hidden, false);
  assert.equal(p.status.textContent, '1 result.', 'the count is read out the way it is after Enter');
  assert.equal(p.status.classList.contains('visually-hidden'), true, 'the count line is read, not drawn');
});

// Amended 2026-11-30 (owner, quick 261130-w8x): 2 letters now ask people,
// quietly; still no place request and no line.
test('under 3 letters sends nothing and shows no line', () => {
  const p = setup();
  p.type('Hy');
  p.advance(1000);
  assert.equal(p.requests.length, 0);
  assert.equal(p.peopleRequests.length, 1, '2 letters ask people once');
  assert.equal(p.status.hidden, true);
  assert.notEqual(p.status.textContent, TOO_SHORT);
});

test('a newer search ends the older one and its late answer is dropped', async () => {
  const p = setup();
  p.type('Banj');
  p.advance(300);
  p.type('Banjara');
  p.advance(300);
  assert.equal(p.requests.length, 2);
  assert.equal(p.requests[0].aborted, true, 'the older search is aborted');
  assert.equal(p.requests[1].aborted, false);
  p.answer(p.requests[1], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1);
});

test('a failure from typing shows no Search unavailable', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[0], 503, { error: { message: UNAVAILABLE } });
  await settle();
  assert.notEqual(p.status.textContent, UNAVAILABLE);
  assert.equal(p.status.hidden, true);

  p.type('Banjara H');
  p.advance(300);
  p.answer(p.requests[1], 429, { error: { message: 'Too many searches. Wait a few seconds and try again.' } });
  await settle();
  assert.equal(p.status.hidden, true, 'a refusal from typing shows nothing either');

  p.type('Banjara Hi');
  p.advance(300);
  p.requests[2].reject(new TypeError('network'));
  await settle();
  assert.equal(p.status.hidden, true, 'a network error from typing shows nothing');
});

test('Enter shows Searching and the failure line', async () => {
  const p = setup();
  p.input.value = 'Banjara';
  p.enter();
  assert.equal(p.requests.length, 1);
  assert.equal(p.status.textContent, SEARCHING);
  p.answer(p.requests[0], 503, { error: { message: UNAVAILABLE } });
  await settle();
  assert.equal(p.status.textContent, UNAVAILABLE);
  assert.equal(p.status.hidden, false);
});

test('Enter during a pause searches at once and the pause sends nothing more', () => {
  const p = setup();
  p.type('Banjara');
  p.advance(100);
  p.enter();
  assert.equal(p.requests.length, 1);
  p.advance(1000);
  assert.equal(p.requests.length, 1, 'the pending pause was cancelled');
});

test('Enter for the text already out shows the line without a second request', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  assert.equal(p.requests.length, 1);
  p.enter();
  assert.equal(p.requests.length, 1, 'the same text is not asked twice');
  assert.equal(p.requests[0].aborted, false);
  assert.equal(p.status.textContent, SEARCHING);
  p.answer(p.requests[0], 503, {});
  await settle();
  assert.equal(p.status.textContent, UNAVAILABLE, 'the search Enter took over is no longer quiet');
});

test('Enter with too few letters still says so', () => {
  const p = setup();
  p.input.value = 'Hy';
  p.enter();
  assert.equal(p.status.textContent, TOO_SHORT);
});

test('a press outside with nothing on screen still stops a pending pause', () => {
  const p = setup();
  p.type('Banjara');
  p.advance(100);
  (p.doc.handlers.pointerdown || []).forEach((h) => h({ target: p.outside }));
  p.advance(1000);
  assert.equal(p.requests.length, 0);
});

test('a pause on the text already shown asks nothing again', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  p.type('Banjara ');
  p.advance(300);
  assert.equal(p.requests.length, 1, 'a trailing space is the same text');
  assert.equal(p.rows().length, 1);
});

test('a press outside during a pause stops it, and a pick stops a typed search', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();

  // A pause is pending, then a press outside the search.
  p.type('Banjara Hil');
  (p.doc.handlers.pointerdown || []).forEach((h) => h({ target: p.outside }));
  p.advance(1000);
  assert.equal(p.requests.length, 1, 'the pause was stopped by the press outside');

  // Results shown, a new typed search out, then a pick of a shown row.
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[1], 200, hyderabad);
  await settle();
  p.type('Banjara Hills');
  p.advance(300);
  assert.equal(p.requests.length, 3);
  p.results.dispatch({ type: 'click', target: p.rows()[0] });
  assert.equal(p.requests[2].aborted, true, 'a pick ends the typed search');
  p.advance(1000);
  assert.equal(p.requests.length, 3);
  assert.equal(p.results.hidden, true);
});

// Added 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04): the
// field is always drawn, so a pick returns focus to the field itself and
// Escape closes the results and the status line and nothing else.
test('a pick closes the results and returns focus to the field', async () => {
  const p = setup();
  p.type('Hyderabad');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1);
  p.results.dispatch({ type: 'click', target: p.rows()[0] });
  assert.equal(p.results.hidden, true);
  assert.equal(p.doc.activeElement, p.input, 'focus goes back to the field');
});

test('Escape closes the results and the status line', async () => {
  const p = setup();
  p.type('Hyderabad');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.results.hidden, false);
  p.form.dispatch({ type: 'keydown', key: 'Escape' });
  assert.equal(p.results.hidden, true);
  assert.equal(p.status.hidden, true);
});

const TOO_MANY = 'Too many searches. Wait a few seconds and try again.';
const banjara = { results: [
  { name: 'Banjara Hills', display_name: 'Banjara Hills, Telangana', lat: 17.4156, lon: 78.4347 },
  { name: 'Banjara Hills Road', display_name: 'Banjara Hills Road, Telangana', lat: 17.41, lon: 78.43 }
] };

test('a 429 from typing keeps the list and tries the latest text again after 1 second', async () => {
  const p = setup();
  p.type('Hyderabad');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1);

  p.type('Banjara Hills');
  p.advance(300);
  p.answer(p.requests[1], 429, { error: { message: TOO_MANY } });
  await settle();
  assert.equal(p.status.classList.contains('visually-hidden'), true, 'no drawn line, only the earlier count');
  assert.notEqual(p.status.textContent, TOO_MANY);
  assert.equal(p.rows().length, 1, 'the list on screen stays');

  p.advance(999);
  assert.equal(p.requests.length, 2, 'nothing before the wait passes');
  p.advance(1);
  assert.equal(p.requests.length, 3, 'the latest text is tried again');
  assert.equal(p.query(p.requests[2]), 'Banjara Hills');
  p.answer(p.requests[2], 200, banjara);
  await settle();
  assert.equal(p.rows().length, 2, 'suggestions catch up');
});

test("a 503 from typing is tried again after the answer's Retry-After", async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[0], 503, { error: { message: UNAVAILABLE } }, { 'Retry-After': '2' });
  await settle();
  assert.equal(p.status.hidden, true);
  p.advance(1999);
  assert.equal(p.requests.length, 1);
  p.advance(1);
  assert.equal(p.requests.length, 2);
});

test('after 3 quiet tries, a fourth failure shows the failure line', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  for (let i = 0; i < 3; i++) {
    p.answer(p.requests[i], 429, { error: { message: TOO_MANY } });
    await settle();
    assert.equal(p.status.hidden, true, 'failure ' + (i + 1) + ' is quiet');
    p.advance(1000);
    assert.equal(p.requests.length, i + 2);
  }
  p.answer(p.requests[3], 429, { error: { message: TOO_MANY } });
  await settle();
  assert.equal(p.status.hidden, false, 'the last try shows the line');
  assert.equal(p.status.classList.contains('visually-hidden'), false);
  assert.equal(p.status.textContent, TOO_MANY);
  p.advance(5000);
  assert.equal(p.requests.length, 4, 'no try after the last one');
});

test('newer text cancels a pending try and gets its own 3 tries', async () => {
  const p = setup();
  p.type('Banjara H');
  p.advance(300);
  p.answer(p.requests[0], 503, {});
  await settle();
  p.advance(500);
  p.type('Banjara Hills');
  p.advance(300);
  assert.equal(p.requests.length, 2);
  assert.equal(p.query(p.requests[1]), 'Banjara Hills');
  p.advance(2000);
  assert.equal(p.requests.length, 2, 'the older text is never tried again');
  for (let i = 1; i <= 3; i++) {
    p.answer(p.requests[i], 503, {});
    await settle();
    assert.equal(p.status.hidden, true);
    p.advance(1000);
  }
  assert.equal(p.requests.length, 5);
  p.answer(p.requests[4], 503, {});
  await settle();
  assert.equal(p.status.textContent, UNAVAILABLE);
});

test('a refusal for older text that lands during the newer pause is dropped', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  assert.equal(p.requests.length, 1);
  p.type('Banjara Hills');
  p.advance(100);
  p.answer(p.requests[0], 429, {});
  await settle();
  p.advance(200);
  assert.equal(p.requests.length, 2, 'the newer text goes out at its pause');
  assert.equal(p.query(p.requests[1]), 'Banjara Hills');
  p.answer(p.requests[1], 200, banjara);
  await settle();
  assert.equal(p.rows().length, 2, 'the newer list shows');
  p.advance(3000);
  assert.equal(p.requests.length, 2, 'the older text is never tried again');
  assert.equal(p.rows().length, 2);
});

test('a refusal for older text after the box drops under 3 letters sends nothing', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  // Typing under 3 letters already ends the search out. Here the box changes
  // with no input event, so only the retry's own check of the text in the
  // box keeps the older text from being asked again.
  p.input.value = 'Ba';
  p.answer(p.requests[0], 429, {});
  await settle();
  p.advance(3000);
  assert.equal(p.requests.length, 1);
  assert.equal(p.results.hidden, true);
  assert.equal(p.status.hidden, true);
});

test('Escape and a press outside stop a pending try', async () => {
  for (const stop of ['escape', 'outside']) {
    const p = setup();
    p.type('Banjara');
    p.advance(300);
    p.answer(p.requests[0], 429, {});
    await settle();
    if (stop === 'escape') {
      p.doc.byId['map-search'].dispatch({ type: 'keydown', key: 'Escape' });
    } else {
      (p.doc.handlers.pointerdown || []).forEach((h) => h({ target: p.outside }));
    }
    p.advance(3000);
    assert.equal(p.requests.length, 1, stop + ' stops the pending try');
  }
});

test('Enter during a pending try searches at once and shows every line', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.answer(p.requests[0], 429, {});
  await settle();
  p.enter();
  assert.equal(p.requests.length, 2);
  assert.equal(p.status.textContent, SEARCHING);
  p.answer(p.requests[1], 429, { error: { message: TOO_MANY } });
  await settle();
  assert.equal(p.status.textContent, TOO_MANY, 'Enter is never quiet');
  p.advance(3000);
  assert.equal(p.requests.length, 2, 'Enter is never tried again by itself');
});

test('a network error from typing is not tried again', async () => {
  const p = setup();
  p.type('Banjara');
  p.advance(300);
  p.requests[0].reject(new TypeError('network'));
  await settle();
  p.advance(3000);
  assert.equal(p.requests.length, 1);
  assert.equal(p.status.hidden, true);
});

// A search whose request never settles: WebKit can leave an aborted request's
// promise unsettled, so the 8 second limit is the page's own timer, raced
// against the request. Each case runs with an abort that leaves the request
// unsettled, one that rejects it, and a native timeout signal only.
for (const mode of [
  { name: 'abort leaves the request unsettled', abortRejects: false },
  { name: 'abort rejects the request', abortRejects: true },
  { name: 'native timeout signal only', nativeTimeout: true }
]) {
  const how = ' (' + mode.name + ')';

  test('a search from Enter that never settles shows the failure line at 8 seconds' + how, async () => {
    const p = setup(mode);
    p.input.value = 'Banjara';
    p.enter();
    assert.equal(p.requests.length, 1);
    assert.equal(p.status.textContent, SEARCHING);
    p.advance(7999);
    await settle();
    assert.equal(p.status.textContent, SEARCHING, 'nothing before the limit');
    p.advance(1);
    await settle();
    assert.equal(p.requests[0].aborted, !mode.nativeTimeout, 'the page aborts its own controller at the limit');
    assert.equal(p.status.textContent, UNAVAILABLE, 'the failure line, as for a network error');
    assert.equal(p.status.hidden, false);
    p.advance(3000);
    assert.equal(p.requests.length, 1, 'a search that hit its limit is not tried again by itself');
    p.enter();
    assert.equal(p.requests.length, 2, 'the search is no longer out, so Enter asks again');
  });

  test('a typed search that never settles ends quietly at 8 seconds' + how, async () => {
    const p = setup(mode);
    p.type('Banjara');
    p.advance(300);
    assert.equal(p.requests.length, 1);
    p.advance(8000);
    await settle();
    assert.equal(p.status.hidden, true, 'typing never shows a failure line');
    p.advance(3000);
    assert.equal(p.requests.length, 1, 'not tried again, like a network error from typing');
    p.enter();
    assert.equal(p.requests.length, 2, 'Enter for the same text asks again');
    assert.equal(p.status.textContent, SEARCHING);
  });

  test('an older place search that never settles does not touch the newer one' + how, async () => {
    const p = setup(mode);
    p.type('Hyder');
    p.advance(300);
    p.type('Hyderabad');
    p.advance(300);
    assert.equal(p.requests.length, 2);
    assert.equal(p.requests[0].aborted, !mode.nativeTimeout, 'the newer search ends the older one');
    p.answer(p.requests[1], 200, hyderabad);
    await settle();
    assert.equal(p.rows().length, 1);
    p.advance(8000);
    await settle();
    assert.equal(p.rows().length, 1, 'the older limit leaves the newer list alone');
    assert.equal(p.status.textContent, '1 result.');
  });
}

// Plan 04-32 (04-UAT test 11): near only answers, the plain nothing near line,
// and a mark at the picked place.
const NO_PLACE_NEAR = 'No place by that name near you. Try another name.';
const NO_MATCH_ANYWHERE = 'No matches found. Try a nearby town or landmark.';
const param = (req, name) => new URL(req.url, 'https://pinalert.example').searchParams.get(name);

test('an empty answer near the map centre says so in one plain line', async () => {
  const p = setup();
  p.type('PVP Square Mall');
  p.advance(300);
  assert.equal(param(p.requests[0], 'lat'), '17.38500', 'the map centre is sent');
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.status.textContent, NO_PLACE_NEAR);
  assert.equal(p.status.hidden, false);
  assert.equal(p.status.classList.contains('visually-hidden'), false, 'the line is drawn, not only read');
  assert.ok(!/tap the map/.test(p.status.textContent), 'Nearby has no pin to place');
  assert.equal(p.results.hidden, true);
});

test('typing again replaces the nothing near line', async () => {
  const p = setup();
  p.type('PVP Square Mall');
  p.advance(300);
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.status.textContent, NO_PLACE_NEAR);
  p.type('PVP Square Mal');
  assert.equal(p.status.hidden, true, 'the line goes at the first key');
  p.type('PVP Square Mall');
  p.advance(300);
  assert.equal(p.requests.length, 2, 'typing back to the same text asks again');
  p.answer(p.requests[1], 200, { results: [] });
  await settle();
  assert.equal(p.status.textContent, NO_PLACE_NEAR, 'and the line returns');
});

test('a map zoomed out to the whole country sends no centre and keeps the old line', async () => {
  const p = setup();
  p.view.zoom = 5;
  p.type('PVP Square Mall');
  p.advance(300);
  assert.equal(param(p.requests[0], 'lat'), null);
  assert.equal(param(p.requests[0], 'lon'), null);
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.status.textContent, NO_MATCH_ANYWHERE, '"near you" would not be true');
});

test('a pick moves the map to street level and marks the place', async () => {
  const p = setup();
  p.type('Babai Hotel');
  p.advance(300);
  p.answer(p.requests[0], 200, { results: [{ name: 'Babai Hotel', display_name: 'Babai Hotel, Gandhi Nagar, Vijayawada', lat: 16.5173354, lon: 80.6254176 }] });
  await settle();
  p.results.dispatch({ type: 'click', target: p.rows()[0] });
  assert.deepEqual(p.moves.at(-1), [16.5173354, 80.6254176, 15]);
  assert.deepEqual(p.marks, [[16.5173354, 80.6254176]], 'one mark, at the picked place');
});

// People in the search box (quick 261130-w8x, owner 2026-11-30: "i think we
// should let people also use that search bar on the mainpage to find users
// also"). The same box asks GET /api/people?q= beside the place search: one
// list, People (at most 5) above Places, @ asks people only, the arrow keys
// and Enter move across both groups, and a person opens their profile.

const NO_ONE = 'No one found.';
const TOO_SHORT_PEOPLE = 'Type at least 2 letters.';
const NO_MATCH = 'No matches found. Try a nearby town or landmark.';
const twoPeople = { people: [
  { username: 'ravi_k', name: 'Ravi Kumar', reliable: true },
  { username: 'ravi.m', name: 'Ravi M', reliable: false }
] };
const groupLabels = (p) => p.results.querySelectorAll('.map-search__group-label').map((el) => el.textContent);
// The row order as drawn: every person and place button, in tree order.
const optionOrder = (p) => p.results.descendants()
  .filter((el) => el.classList.contains('map-search__person') || el.classList.contains('map-search__result'));

test('typing asks people and places once after the pause, People drawn above Places', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(299);
  assert.equal(p.peopleRequests.length, 0);
  p.advance(1);
  assert.equal(p.requests.length, 1, 'one place request');
  assert.equal(p.peopleRequests.length, 1, 'one people request');
  assert.equal(p.query(p.peopleRequests[0]), 'Ravi');
  assert.equal(new URL(p.peopleRequests[0].url, 'https://pinalert.example').pathname, '/api/people');

  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.deepEqual(groupLabels(p), ['People', 'Places']);
  const order = optionOrder(p);
  assert.equal(order.length, 3);
  assert.equal(order[0].classList.contains('map-search__person'), true);
  assert.equal(order[1].classList.contains('map-search__person'), true);
  assert.equal(order[2].classList.contains('map-search__result'), true);
  // The People label comes before the first person and the Places label
  // before the place, in tree order.
  const tree = p.results.descendants().filter((el) => el.classList.contains('map-search__group-label') ||
    el.classList.contains('map-search__person') || el.classList.contains('map-search__result'));
  assert.deepEqual(tree.map((el) => el.className), [
    'map-search__group-label', 'map-search__person', 'map-search__person',
    'map-search__group-label', 'map-search__result']);
  assert.equal(p.status.textContent, '3 results.');
  assert.equal(p.status.classList.contains('visually-hidden'), true);
  assert.equal(p.input.getAttribute('aria-expanded'), 'true');
  const groups = p.results.children;
  assert.equal(groups[0].getAttribute('role'), 'group');
  assert.equal(groups[0].getAttribute('aria-labelledby'), groups[0].children[0].id);
});

test('a person row: the option, the disc, the name, the handle and the Reliable chip', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, { people: [
    { username: 'ravi_k', name: 'Ravi Kumar', reliable: true },
    { username: '_9ravi', name: 'Ravi Nine', reliable: false }
  ] });
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  const [first, second] = p.personRows();
  assert.equal(first.tagName, 'BUTTON');
  assert.equal(first.type, 'button');
  assert.equal(first.getAttribute('role'), 'option');
  assert.equal(first.getAttribute('tabindex'), '-1');
  assert.equal(first.getAttribute('aria-selected'), 'false');
  const disc = first.querySelector('.map-search__disc');
  assert.equal(disc.textContent, 'R');
  assert.equal(disc.getAttribute('aria-hidden'), 'true');
  assert.equal(first.querySelector('.map-search__person-name').textContent, 'Ravi Kumar');
  assert.equal(first.querySelector('.map-search__person-handle').textContent, '@ravi_k');
  assert.equal(first.querySelector('.map-search__tag').textContent, 'Reliable reporter');
  assert.equal(second.querySelector('.map-search__tag'), null, 'no chip when reliable is false');
  assert.equal(second.querySelector('.map-search__disc').textContent, 'R', 'the first a to z letter');
});

test('@ asks people only, @ with one letter sends nothing', async () => {
  const p = setup({ people: 'manual' });
  p.type('@r');
  p.advance(1000);
  assert.equal(p.peopleRequests.length, 0);
  assert.equal(p.requests.length, 0);
  p.enter();
  assert.equal(p.status.textContent, TOO_SHORT_PEOPLE);

  p.type('@ra');
  p.advance(300);
  assert.equal(p.requests.length, 0, 'no place request for @');
  assert.equal(p.peopleRequests.length, 1);
  assert.equal(p.query(p.peopleRequests[0]), 'ra');
  p.answer(p.peopleRequests[0], 200, { people: [] });
  await settle();
  assert.equal(p.status.textContent, NO_ONE);
  assert.equal(p.status.hidden, false);
});

test('two letters ask people quietly, Enter still says 3 letters until people show', async () => {
  const p = setup({ people: 'manual' });
  p.type('ra');
  p.advance(300);
  assert.equal(p.requests.length, 0, 'no place request under 3 letters');
  assert.equal(p.peopleRequests.length, 1);
  p.answer(p.peopleRequests[0], 200, { people: [] });
  await settle();
  assert.equal(p.status.hidden, true, 'no people from typing shows nothing');
  assert.equal(p.results.hidden, true);

  p.enter();
  assert.equal(p.status.textContent, TOO_SHORT, 'Enter shows the 3 letter line at once');
  const last = p.peopleRequests[p.peopleRequests.length - 1];
  p.answer(last, 200, { people: [{ username: 'ravi_k', name: 'Ravi Kumar', reliable: false }] });
  await settle();
  assert.equal(p.personRows().length, 1, 'the People group replaces the line');
  assert.equal(p.status.textContent, '1 result.');
  assert.equal(p.status.classList.contains('visually-hidden'), true);
});

test('people found and no place: the place line is a note in Places', async () => {
  const p = setup({ people: 'manual' });
  p.view.zoom = 5; // the whole country, so the line is the India wide one
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.personRows().length, 2);
  assert.deepEqual(groupLabels(p), ['People', 'Places']);
  const notes = p.results.querySelectorAll('.map-search__note');
  assert.equal(notes.length, 1);
  assert.equal(notes[0].textContent, NO_MATCH);
  assert.equal(p.results.hidden, false);
});

test('no people and no place: the line is exactly as before', async () => {
  const p = setup();
  p.view.zoom = 5; // the whole country, so the line is the India wide one
  p.type('Ravi');
  p.advance(300);
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.status.textContent, NO_MATCH);
  assert.equal(p.status.hidden, false);
  assert.equal(p.results.hidden, true);
  assert.deepEqual(groupLabels(p), []);
});

test('the nothing found line waits for the people answer', async () => {
  const p = setup({ people: 'manual' });
  p.view.zoom = 5; // the whole country, so the line is the India wide one
  p.type('Ravi');
  p.advance(300);
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  assert.equal(p.status.hidden, true, 'the people answer is still out');
  p.answer(p.peopleRequests[0], 200, twoPeople);
  await settle();
  assert.equal(p.personRows().length, 2);
  assert.equal(p.results.querySelectorAll('.map-search__note')[0].textContent, NO_MATCH);
});

test('a late people answer for older text is dropped, a failure is quiet', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.type('Ravi K');
  p.advance(300);
  assert.equal(p.peopleRequests.length, 2);
  assert.equal(p.peopleRequests[0].aborted, true, 'the older people request is aborted');
  p.answer(p.peopleRequests[0], 200, twoPeople);
  await settle();
  assert.equal(p.personRows().length, 0, 'the late answer draws nothing');

  p.answer(p.peopleRequests[1], 500, {});
  p.answer(p.requests[1], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1, 'the place rows still show');
  assert.equal(p.personRows().length, 0);
  assert.equal(p.status.textContent, '1 result.');

  p.type('Ravi Ku');
  p.advance(300);
  p.peopleRequests[2].reject(new TypeError('network'));
  p.answer(p.requests[2], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1, 'a network error for people is quiet');
});

test('Enter on @ answered 429 shows the rate line', async () => {
  const p = setup({ people: 'manual' });
  p.input.value = '@ravi';
  p.enter();
  assert.equal(p.peopleRequests.length, 1);
  assert.equal(p.requests.length, 0);
  assert.equal(p.status.textContent, SEARCHING);
  p.answer(p.peopleRequests[0], 429, {});
  await settle();
  assert.equal(p.status.textContent, TOO_MANY);
  assert.equal(p.status.hidden, false);
});

test('bad entries are skipped, no chip unless reliable is true, at most 5 rows', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, { people: [
    { username: 'Ravi_K', name: 'Upper', reliable: true },
    { username: 'ra', name: 'Short', reliable: true },
    { username: 'ravi<b>', name: 'Markup', reliable: true },
    { username: 'ravi_n', name: 7, reliable: true },
    { username: 'ravi_a', name: '<b>Ravi</b>', reliable: 'true' },
    { username: 'ravi_b', name: 'B', reliable: 1 },
    { username: 'ravi_c', name: 'C', reliable: true },
    { username: 'ravi_d', name: 'D', reliable: false },
    { username: 'ravi_e', name: 'E', reliable: false },
    { username: 'ravi_f', name: 'F', reliable: false }
  ] });
  p.answer(p.requests[0], 200, { results: [] });
  await settle();
  const rows = p.personRows();
  assert.deepEqual(rows.map((r) => r.querySelector('.map-search__person-handle').textContent),
    ['@ravi_a', '@ravi_b', '@ravi_c', '@ravi_d', '@ravi_e']);
  assert.equal(rows[0].querySelector('.map-search__person-name').textContent, '<b>Ravi</b>', 'a name is text');
  assert.equal(rows[0].querySelector('.map-search__person-name').children.length, 0);
  assert.equal(rows[0].querySelector('.map-search__tag'), null, 'reliable "true" gets no chip');
  assert.equal(rows[1].querySelector('.map-search__tag'), null, 'reliable 1 gets no chip');
  assert.notEqual(rows[2].querySelector('.map-search__tag'), null);
});

test('the arrow keys move across both groups, Enter opens a person', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  const order = optionOrder(p);
  assert.equal(p.key('ArrowDown'), true, 'ArrowDown is prevented');
  assert.equal(order[0].getAttribute('aria-selected'), 'true');
  assert.equal(p.input.getAttribute('aria-activedescendant'), order[0].id);
  assert.notEqual(order[0].id, '');
  p.key('ArrowDown');
  p.key('ArrowDown');
  assert.equal(p.input.getAttribute('aria-activedescendant'), order[2].id, 'into the Places group');
  assert.equal(order[0].getAttribute('aria-selected'), 'false');
  p.key('ArrowDown');
  assert.equal(p.input.getAttribute('aria-activedescendant'), order[0].id, 'wraps to the first');
  p.key('ArrowUp');
  assert.equal(p.input.getAttribute('aria-activedescendant'), order[2].id, 'ArrowUp from the first goes to the last');
  p.key('ArrowUp');
  p.key('ArrowUp');
  assert.equal(p.input.getAttribute('aria-activedescendant'), order[0].id);
  p.key('ArrowDown');
  assert.equal(p.key('Enter'), true, 'Enter on an active row is prevented');
  assert.deepEqual(p.assigned, ['/u/ravi.m']);
  assert.equal(p.results.hidden, true, 'the list closes');
  assert.equal(p.input.getAttribute('aria-expanded'), 'false');
});

test('Enter on an active place picks it, Enter with no active row submits', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.key('Enter'), false, 'Enter with no active row is not prevented');
  p.key('ArrowUp');
  p.key('Enter');
  assert.deepEqual(p.moves, [[17.385, 78.4867, 15]], 'the map moves as a pick does');
  assert.deepEqual(p.assigned, []);
  assert.equal(p.results.hidden, true);
});

test('typing clears the active row, Escape clears it and closes', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  p.key('ArrowDown');
  assert.notEqual(p.input.getAttribute('aria-activedescendant'), null);
  p.type('Ravi ');
  assert.equal(p.input.getAttribute('aria-activedescendant'), null, 'typing clears the active row');
  assert.equal(optionOrder(p)[0].getAttribute('aria-selected'), 'false');
  p.key('ArrowDown');
  p.key('Escape');
  assert.equal(p.input.getAttribute('aria-activedescendant'), null);
  assert.equal(p.results.hidden, true);
  assert.equal(p.input.getAttribute('aria-expanded'), 'false');
});

test('a click on a person opens the profile, a click on a place picks it', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  const name = p.personRows()[0].querySelector('.map-search__person-name');
  p.results.dispatch({ type: 'click', target: name });
  assert.deepEqual(p.assigned, ['/u/ravi_k']);
  assert.deepEqual(p.moves, [], 'a person row never picks a place');

  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[1], 200, twoPeople);
  p.answer(p.requests[1], 200, hyderabad);
  await settle();
  p.results.dispatch({ type: 'click', target: p.rows()[0] });
  assert.deepEqual(p.moves, [[17.385, 78.4867, 15]]);
  assert.deepEqual(p.assigned, ['/u/ravi_k']);
});

test('Enter while places are out keeps the person rows already drawn', async () => {
  const p = setup({ people: 'manual' });
  p.view.zoom = 5; // the whole country, so the line is the India wide one
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  await settle();
  assert.equal(p.personRows().length, 2);
  p.enter();
  assert.equal(p.requests.length, 1, 'Enter takes the place search over');
  assert.equal(p.personRows().length, 2, 'the People group stays');
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.personRows().length, 2);
  assert.equal(p.rows().length, 1);

  p.type('Ravi K');
  p.advance(300);
  p.answer(p.peopleRequests[1], 200, twoPeople);
  await settle();
  p.enter();
  p.answer(p.requests[1], 200, { results: [] });
  await settle();
  assert.equal(p.personRows().length, 2, 'no place found still shows the people');
  assert.equal(p.results.querySelectorAll('.map-search__note')[0].textContent, NO_MATCH);
  p.enter();
  assert.equal(p.personRows().length, 0, 'Enter on the text already shown searches again');
});

test('the last quiet place failure keeps the person rows and notes the line', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  for (let i = 0; i < 4; i++) {
    p.answer(p.requests[i], 503, {});
    await settle();
    p.advance(1000);
  }
  assert.equal(p.requests.length, 4);
  assert.equal(p.personRows().length, 2);
  assert.equal(p.results.querySelectorAll('.map-search__note')[0].textContent, UNAVAILABLE);
});

// Review fix (quick 261130-w8x): the people answer comes from the local
// database in milliseconds and the place answer seconds later, so a keyboard
// user is often on a row when the other half lands. The redraw keeps that row
// active, by the row itself, so Enter still opens what was chosen.
test('a place answer landing after ArrowDown keeps the person active, Enter opens the profile', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  await settle();
  p.key('ArrowDown');
  const person = p.personRows()[0];
  assert.equal(p.input.getAttribute('aria-activedescendant'), person.id);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  assert.equal(p.rows().length, 1, 'the place row is drawn');
  assert.equal(p.input.getAttribute('aria-activedescendant'), person.id, 'still on the person');
  assert.equal(person.getAttribute('aria-selected'), 'true');
  assert.equal(p.key('Enter'), true);
  assert.deepEqual(p.assigned, ['/u/ravi_k']);
  assert.deepEqual(p.moves, []);
});

test('a people answer landing after ArrowDown keeps the place active, Enter picks it', async () => {
  const p = setup({ people: 'manual' });
  p.type('Ravi');
  p.advance(300);
  p.answer(p.requests[0], 200, hyderabad);
  await settle();
  p.key('ArrowDown');
  const place = p.rows()[0];
  assert.equal(p.input.getAttribute('aria-activedescendant'), place.id);
  p.answer(p.peopleRequests[0], 200, twoPeople);
  await settle();
  assert.equal(p.personRows().length, 2, 'the person rows are drawn above');
  assert.equal(p.input.getAttribute('aria-activedescendant'), place.id, 'still on the place, now third');
  assert.equal(place.getAttribute('aria-selected'), 'true');
  p.key('Enter');
  assert.deepEqual(p.moves, [[17.385, 78.4867, 15]]);
  assert.deepEqual(p.assigned, []);
});
