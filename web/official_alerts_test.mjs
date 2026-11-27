// official_alerts_test.mjs - runs the real web/static/js/official-alerts.js in a
// Node sandbox and checks the Official alerts page of Phase 5 plan 09 (ALERT-01,
// ALERT-02, ALERT-04, ROBUST-06, D-06 to D-10, UI-SPEC Surface 1):
//
//   - states: a fresh answer with rows shows the status "Last checked 4 minutes
//     ago", the section "In force now" with its count and the districts line;
//     fresh and empty is the only state that says no official alert is in
//     force; stale shows the notice, "Last known alerts" and "As of <time>";
//     unavailable and never checked show their own words and no list; area
//     unknown and a failed load have their own words, and Try again refetches
//     once, disabled while the request is out;
//   - precedence: load error, then unavailable, then area unknown, then fresh
//     or stale;
//   - the honesty grid: in every state other than fresh and empty, and in
//     fresh with any row, the visible text never holds "No official alerts in
//     force for your area", "No alerts", "all clear" or "nothing in force",
//     including when the page is drawn again after a fresh and empty answer;
//   - loading shows the skeleton and "Checking…" only;
//   - ticking: the minutes move once a minute from the server's age plus the
//     time that passed here, with no new request;
//   - relative words: just now, 1 minute ago, N minutes ago, 1 hour ago, N hours
//     ago (and days), and for a row "Just now", "N min ago";
//   - rows: the level chip word and class (Extreme, Severe, else neutral), the
//     Official badge, the headline, the area text, the issuer, "Issued 6 min
//     ago", "Until 8:35 pm", "Until about 8:35 pm" when inferred, "Sun 8:35 pm"
//     when not today, "45 alerts like this" on a grouped row; a Demo row has
//     the Demo tag and no badge; the original language tag; the groups come in
//     the order the server sends them;
//   - details: pressing a row toggles aria-expanded and its panel, which draws
//     only the parts present: What it says, What to do, Original text (Telugu)
//     with a lang attribute when the code maps, Areas, Source, No end time
//     given., and the grouped line;
//   - feed text enters the page through textContent only: a headline of
//     "<img src=x onerror=1>" is text, never an element;
//   - area source: the page's fixed point (the Demo), then the tab's Nearby
//     centre when it belongs to this page's account, then the stored device
//     fix, else none; lat and lon go together or not at all; a value from
//     another account or out of range is ignored; the API base is
//     window.PinalertApiBase, else the page's data-api-base, else /api.
//
// Amended 2026-10-29 by the Phase 5 review fix (WR-T02): every expected clock
// time joins the minute and am or pm with a no break space (U+00A0, written
// \u00a0), so "11:20 pm" never breaks before "pm". The words are unchanged.
// The row cases read text through textOf, which folds every space to one, and
// keep their plain space.
//
// Amended 2026-11-26 (owner, quick 261126-wsp): the page says it in fewer
// words. Loading says "Checking…"; the stale notice is the fixed sentence
// "Could not check for new alerts." and the unavailable line is "Check your
// state disaster management authority for warnings.", both with no age (the
// age is in the status line, and "As of <time>" heads a stale list); the
// empty line is "Check your state disaster management authority for anything
// else." under the unchanged title; area unknown says "Allow location in
// Nearby, or add a home area on your profile."; the panel notes are "No end
// time given." and "Showing the newest of N."; the hazard line reads "Hazard
// events checked <age>", "Hazard events not checked since <time>" or "Hazard
// events not checked yet"; and the list ends with the line "Global Disaster
// Alert and Coordination System, GDACS" when a drawn row is from GDACS, never
// on the Demo. CLAIMS, assertNoClaim and hasClaim are unchanged.
//
// Run it with: node --test web/official_alerts_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what official-alerts.js calls: a minimal element model,
// a clock and interval timer the test moves by hand and a fetch the test
// answers by hand. Clock times are read in Asia/Kolkata so the expected words
// are stable on any machine.

process.env.TZ = 'Asia/Kolkata';

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'official-alerts.js'), 'utf8');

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
    this.disabled = false;
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  set innerHTML(v) { throw new Error('innerHTML must never be used: ' + v); }
  set outerHTML(v) { throw new Error('outerHTML must never be used: ' + v); }
  insertAdjacentHTML(where, v) { throw new Error('insertAdjacentHTML must never be used: ' + where + v); }
  get hidden() { return Object.hasOwn(this.attrs, 'hidden'); }
  set hidden(v) { if (v) { this.attrs.hidden = ''; } else { delete this.attrs.hidden; } }
  setAttribute(n, v) {
    this.attrs[n] = String(v);
    if (n === 'id') { this.id = String(v); this.doc.byId[this.id] = this; }
    if (n === 'class') { this.className = String(v); }
  }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    if (node.id) { this.doc.byId[node.id] = node; }
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at !== -1) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener(type, fn) { this.handlers[type] = (this.handlers[type] || []).filter((h) => h !== fn); }
  focus() { this.doc.activeElement = this; }
}

const hasClass = (el, name) => (el.className || '').split(/\s+/).includes(name);

// walk visits el and every element below it.
function walk(el, fn) {
  fn(el);
  el.children.forEach((c) => walk(c, fn));
}

const findAll = (root, pred) => {
  const found = [];
  walk(root, (el) => { if (pred(el)) { found.push(el); } });
  return found;
};
const byClass = (root, name) => findAll(root, (el) => hasClass(el, name));

// visibleText is the text a reader sees: hidden subtrees are left out.
function visibleText(el) {
  if (el.hidden) { return ''; }
  return [el.own, ...el.children.map(visibleText)].join(' ');
}

// Amended 2026-11-27 (quick 261127-jwe): the Recently ended section and its
// title and list, right after the main section as in both templates. The script
// needs all three, so without them it leaves and every case fails.
const ids = [
  'official-status', 'official-notice', 'official-notice-text', 'official-section', 'official-title',
  'official-districts', 'official-list', 'official-ended', 'official-ended-title', 'official-ended-list',
  'official-skeleton', 'official-empty', 'official-empty-title',
  'official-empty-body', 'official-unavailable', 'official-unavailable-title', 'official-unavailable-body',
  'official-noarea', 'official-noarea-title', 'official-noarea-body', 'official-error', 'official-error-title',
  'official-error-body', 'official-retry', 'official-attribution'
];

// buildPage makes the markup of alerts.html.tmpl as the ids official-alerts.js
// reads: every state block starts hidden, as the template ships them.
// Amended 2026-10-29 by the Phase 5 review fix (CR-B02): demo marks the page root
// data-demo="1", as demo_alerts.html.tmpl does; without it the page has none.
// Amended 2026-10-29 by the Phase 5 review fix (WR-B06): noticeLive marks the
// stale notice role="status" aria-live="polite", as the templates shipped it.
function buildPage({ withMarkup = true, account = '7', fixedLat, fixedLon, dataApiBase, hazardLine = false, demo = false, noticeLive = false } = {}) {
  const doc = {
    activeElement: null,
    byId: {},
    createElement(tag) { return new FakeEl(doc, tag); },
    getElementById(id) { return doc.byId[id] || null; },
    // Amended 2026-10-29 by the Phase 5 review fix (CR-B01): the document keeps its
    // listeners and a visibility state, so a case can bring the tab back.
    listeners: {},
    visibilityState: 'visible',
    addEventListener(type, fn) { (doc.listeners[type] = doc.listeners[type] || []).push(fn); },
    querySelector() { return null; }
  };
  const make = (tag, id, parent) => {
    const el = new FakeEl(doc, tag, id);
    if (id) { doc.byId[id] = el; }
    if (parent) { parent.appendChild(el); }
    return el;
  };
  doc.body = make('body');
  if (!withMarkup) { return { doc }; }
  const main = make('main', 'official-page', doc.body);
  if (account !== null) { main.setAttribute('data-account-id', account); }
  if (fixedLat !== undefined) { main.setAttribute('data-fixed-lat', fixedLat); }
  if (fixedLon !== undefined) { main.setAttribute('data-fixed-lon', fixedLon); }
  if (dataApiBase !== undefined) { main.setAttribute('data-api-base', dataApiBase); }
  if (demo) { main.setAttribute('data-demo', '1'); }
  // Nest the parts the way the template does, so a hidden block hides its words.
  const parentOf = {
    'official-notice-text': 'official-notice',
    'official-title': 'official-section', 'official-districts': 'official-section', 'official-list': 'official-section',
    'official-ended-title': 'official-ended', 'official-ended-list': 'official-ended',
    'official-empty-title': 'official-empty', 'official-empty-body': 'official-empty',
    'official-unavailable-title': 'official-unavailable', 'official-unavailable-body': 'official-unavailable',
    'official-noarea-title': 'official-noarea', 'official-noarea-body': 'official-noarea',
    'official-error-title': 'official-error', 'official-error-body': 'official-error', 'official-retry': 'official-error'
  };
  const startHidden = ['official-notice', 'official-section', 'official-ended', 'official-skeleton', 'official-empty',
    'official-unavailable', 'official-noarea', 'official-error'];
  for (const id of ids) {
    const tag = id === 'official-retry' ? 'button' : (/-title$/.test(id) && id !== 'official-title' ? 'h2' : 'div');
    make(tag, id, parentOf[id] ? doc.byId[parentOf[id]] : main);
    if (startHidden.includes(id)) { doc.byId[id].hidden = true; }
  }
  doc.byId['official-retry'].textContent = 'Try again';
  if (noticeLive) {
    doc.byId['official-notice'].setAttribute('role', 'status');
    doc.byId['official-notice'].setAttribute('aria-live', 'polite');
  }
  // Amended 2026-10-29 by plan 05-22: the second muted status line (hazard events
  // from GDACS) is drawn only by a page that carries it, as alerts.html.tmpl does
  // and the Demo's template does not, so the older cases above run on a page
  // without it and prove the script still works then.
  if (hazardLine) { make('p', 'official-hazard-status', main); }
  return { doc, main };
}

// The clock: 4:04 pm in Asia/Kolkata on Thursday 29 October 2026.
const T0 = Date.parse('2026-10-29T10:34:00Z');

function loadPage(options = {}) {
  const page = buildPage(options);
  const requests = [];
  let now = T0;
  let nextId = 1;
  const intervals = new Map();
  const advance = (ms) => {
    const end = now + ms;
    for (;;) {
      const due = [...intervals.entries()].filter(([, t]) => t.next <= end).sort((a, b) => a[1].next - b[1].next)[0];
      if (!due) { break; }
      const [id, timer] = due;
      now = timer.next;
      if (timer.once) { intervals.delete(id); } else { timer.next += timer.every; }
      timer.fn();
    }
    now = end;
  };
  const RealDate = Date;
  class FakeDate extends RealDate {
    static now() { return now; }
    constructor(...args) { if (args.length === 0) { super(now); } else { super(...args); } }
  }
  const store = new Map();
  const sessionStorage = {
    getItem(k) { return store.has(k) ? store.get(k) : null; },
    setItem(k, v) { store.set(k, String(v)); },
    removeItem(k) { store.delete(k); }
  };
  const sandbox = {
    console,
    document: page.doc,
    Date: FakeDate,
    sessionStorage: options.noStorage ? { getItem() { throw new Error('blocked'); } } : sessionStorage,
    fetch(target, init) {
      return new Promise((resolve, reject) => {
        requests.push({ url: String(target), init: init || {}, resolve, reject });
      });
    },
    setInterval(fn, every) { const id = nextId++; intervals.set(id, { fn, every, next: now + every }); return id; },
    clearInterval(id) { intervals.delete(id); },
    setTimeout(fn) { fn(); return 0; },
    // Amended 2026-10-29 by the Phase 5 review fix (CR-B01): the window keeps
    // its listeners, so a case can restore the page (pageshow).
    windowListeners: {},
    addEventListener(type, fn) { (sandbox.windowListeners[type] = sandbox.windowListeners[type] || []).push(fn); }
  };
  if (options.position !== undefined) { sandbox.PinalertPosition = { read() { return options.position; } }; }
  if (options.apiBase !== undefined) { sandbox.PinalertApiBase = options.apiBase; }
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'official-alerts.js' });
  return { ...page, api: sandbox.PinalertOfficialAlerts, requests, advance, sandbox, sessionStorage, intervals };
}

const flush = async () => { for (let i = 0; i < 8; i++) { await new Promise((r) => setImmediate(r)); } };

const answer = (req, status, body) => req.resolve({
  ok: status >= 200 && status < 300,
  status,
  json: body === undefined ? () => Promise.reject(new Error('no body')) : () => Promise.resolve(body)
});

const el = (page, id) => page.doc.byId[id];
const fire = (target, type, extra) => {
  const event = { type, target, prevented: false, preventDefault() { this.prevented = true; }, ...extra };
  (target.handlers[type] || []).forEach((h) => h(event));
  return event;
};

// Fresh: the last good check at 4:00 pm local, 240 seconds before the clock.
const FRESH_AT = '2026-10-29T10:30:00Z';

function row(over = {}) {
  return {
    id: 41,
    source: 'sachet',
    level: 'extreme',
    level_word: 'Extreme',
    badge: 'Official',
    demo: false,
    headline: 'Cyclone warning for the coast',
    original_language_only: false,
    area_text: '6 mandals',
    issuer: 'IMD Chennai',
    issued_at: '2026-10-29T10:28:00Z',
    expires_at: '2026-10-29T15:05:00Z',
    expires_inferred: false,
    grouped_count: 1,
    details: {
      description: '', instruction: '', original_headline: '', original_description: '',
      original_lang_label: '', original_lang_code: '', areas: '', source_line: 'NDMA SACHET'
    },
    ...over
  };
}

function view(over = {}) {
  return {
    state: 'fresh',
    age_seconds: 240,
    last_success_at: FRESH_AT,
    area_known: true,
    groups: [],
    count: 0,
    districts_line: 'Ntr district',
    banner: null,
    ...over
  };
}

const group = (kind, label, rows) => ({ kind, label, rows });

const withRows = (over = {}) => view({
  groups: [group('reader', 'Where you are: Ntr district', [row(), row({ id: 42, level: 'severe', level_word: 'Severe', headline: 'Heavy rain' })])],
  count: 2,
  ...over
});

const staleAt = () => ({ state: 'stale', age_seconds: 7200, last_success_at: '2026-10-29T08:35:00Z' });

// open loads the page and answers its first request with body.
async function open(options, body, status = 200) {
  const page = loadPage(options);
  await flush();
  assert.equal(page.requests.length, 1, 'the page makes one request on load');
  answer(page.requests[0], status, body);
  await flush();
  return page;
}

const status = (page) => el(page, 'official-status').textContent;
const shown = (page, id) => !el(page, id).hidden;

const CLAIMS = [/no official alerts in force for your area/i, /no alerts/i, /all clear/i, /nothing in force/i];
const assertNoClaim = (page, label) => {
  const text = visibleText(page.doc.body);
  for (const claim of CLAIMS) {
    assert.doesNotMatch(text, claim, label + ': the visible text holds ' + claim);
  }
};

test('the script leaves quietly on a page without the markup', () => {
  const page = loadPage({ withMarkup: false });
  assert.equal(page.requests.length, 0);
});

test('loading shows the skeleton and the checking words and nothing else', async () => {
  const page = loadPage();
  await flush();
  // Amended 2026-11-26 (owner, quick 261126-wsp): the loading words are short.
  assert.equal(status(page), 'Checking…');
  assert.equal(shown(page, 'official-skeleton'), true);
  for (const id of ['official-section', 'official-empty', 'official-unavailable', 'official-noarea', 'official-error', 'official-notice']) {
    assert.equal(shown(page, id), false, id + ' stays hidden while loading');
  }
  assertNoClaim(page, 'loading');
});

test('fresh with alerts: status, title with count, districts line and groups', async () => {
  const page = await open({}, withRows());
  assert.equal(status(page), 'Last checked 4 minutes ago');
  assert.equal(shown(page, 'official-section'), true);
  assert.equal(shown(page, 'official-skeleton'), false);
  assert.equal(shown(page, 'official-notice'), false);
  assert.equal(el(page, 'official-title').textContent, 'In force now 2');
  assert.equal(el(page, 'official-districts').textContent, 'Ntr district');
  const labels = findAll(el(page, 'official-list'), (e) => e.tagName === 'H3').map((e) => e.textContent);
  assert.deepEqual(labels, ['Where you are: Ntr district']);
  assertNoClaim(page, 'fresh with rows');
});

test('groups are drawn in the order the server sends them', async () => {
  const body = view({
    groups: [
      group('reader', 'Where you are: Ntr district', [row({ id: 1 })]),
      group('home', 'Your home area: Guntur district', [row({ id: 2 })]),
      group('state', 'Across Andhra Pradesh', [row({ id: 3 })]),
      group('state', 'Across Telangana', [row({ id: 5 })]),
      group('unplaced', 'Could not be placed on a map', [row({ id: 4 })])
    ],
    count: 5
  });
  const page = await open({}, body);
  const labels = findAll(el(page, 'official-list'), (e) => e.tagName === 'H3').map((e) => e.textContent);
  assert.deepEqual(labels, [
    'Where you are: Ntr district', 'Your home area: Guntur district', 'Across Andhra Pradesh',
    'Across Telangana', 'Could not be placed on a map'
  ]);
});

test('fresh and empty is the only state that says no official alert is in force', async () => {
  const page = await open({}, view());
  assert.equal(status(page), 'Last checked 4 minutes ago');
  assert.equal(shown(page, 'official-empty'), true);
  assert.equal(el(page, 'official-empty-title').textContent, 'No official alerts in force for your area');
  // Amended 2026-11-26 (owner, quick 261126-wsp): the line under the title no
  // longer says the title again. The title is unchanged, word for word.
  assert.equal(el(page, 'official-empty-body').textContent,
    'Check your state disaster management authority for anything else.');
  assert.equal(shown(page, 'official-section'), false);
  assert.equal(shown(page, 'official-notice'), false);
});

test('stale: notice, Last known alerts, As of, and never In force now', async () => {
  const page = await open({}, withRows(staleAt()));
  assert.equal(status(page), 'Last checked 2 hours ago');
  assert.equal(shown(page, 'official-notice'), true);
  // Amended 2026-11-26 (owner, quick 261126-wsp): the notice is one fixed
  // sentence; the time is in the status line and in "As of" below.
  assert.equal(el(page, 'official-notice-text').textContent, 'Could not check for new alerts.');
  assert.equal(el(page, 'official-title').textContent, 'Last known alerts 2');
  assert.equal(el(page, 'official-districts').textContent, 'As of 2:05\u00a0pm');
  assert.doesNotMatch(visibleText(page.doc.body), /in force now/i);
  assert.equal(shown(page, 'official-empty'), false);
  assertNoClaim(page, 'stale with rows');
});

test('stale with no rows keeps the notice and the heading and says nothing reassuring', async () => {
  const page = await open({}, view(staleAt()));
  assert.equal(shown(page, 'official-notice'), true);
  assert.equal(shown(page, 'official-empty'), false);
  assert.equal(shown(page, 'official-section'), true);
  assert.equal(el(page, 'official-title').textContent, 'Last known alerts');
  assert.equal(el(page, 'official-districts').textContent, 'As of 2:05\u00a0pm');
  assert.equal(shown(page, 'official-list'), false);
  assertNoClaim(page, 'stale and empty');
});

test('unavailable with a last good time says it could not be checked and lists nothing', async () => {
  const page = await open({}, view({ state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z' }));
  assert.equal(status(page), 'Last checked 7 hours ago');
  assert.equal(shown(page, 'official-unavailable'), true);
  assert.equal(el(page, 'official-unavailable-title').textContent, 'Official alerts could not be checked');
  // Amended 2026-11-26 (owner, quick 261126-wsp): the line says only what to
  // do; "Last checked 7 hours ago" above carries the time.
  assert.equal(el(page, 'official-unavailable-body').textContent,
    'Check your state disaster management authority for warnings.');
  assert.equal(shown(page, 'official-section'), false);
  assertNoClaim(page, 'unavailable');
});

test('never checked says Not checked yet and the never body', async () => {
  const page = await open({}, view({ state: 'unavailable', age_seconds: null, last_success_at: null }));
  assert.equal(status(page), 'Not checked yet');
  assert.equal(el(page, 'official-unavailable-title').textContent, 'Official alerts could not be checked');
  // Amended 2026-11-26 (owner, quick 261126-wsp): the same short line;
  // "Not checked yet" above says it was never checked.
  assert.equal(el(page, 'official-unavailable-body').textContent,
    'Check your state disaster management authority for warnings.');
  assertNoClaim(page, 'never checked');
});

test('area unknown says the page needs the area, not that nothing is in force', async () => {
  const page = await open({}, view({ area_known: false }));
  assert.equal(shown(page, 'official-noarea'), true);
  assert.equal(el(page, 'official-noarea-title').textContent, 'Official alerts need your area');
  // Amended 2026-11-26 (owner, quick 261126-wsp): shorter, and the home area
  // is on the profile since quick 261113-t4y.
  assert.equal(el(page, 'official-noarea-body').textContent,
    'Allow location in Nearby, or add a home area on your profile.');
  assert.equal(shown(page, 'official-empty'), false);
  assert.equal(shown(page, 'official-section'), false);
  assertNoClaim(page, 'area unknown');
});

test('precedence: unavailable beats area unknown, area unknown beats the empty claim', async () => {
  const page = await open({}, view({ state: 'unavailable', area_known: false, age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z' }));
  assert.equal(shown(page, 'official-unavailable'), true);
  assert.equal(shown(page, 'official-noarea'), false);
  assertNoClaim(page, 'unavailable and area unknown');
  const stale = await open({}, view({ ...staleAt(), area_known: false }));
  assert.equal(shown(stale, 'official-noarea'), true);
  assert.equal(shown(stale, 'official-notice'), true);
  assertNoClaim(stale, 'stale and area unknown');
});

test('the honesty grid: no state but fresh and empty ever shows the claim, even after it was shown', async () => {
  const page = await open({}, view());
  assert.match(visibleText(page.doc.body), CLAIMS[0]);
  const shapes = [
    ['fresh with rows', withRows()],
    ['fresh, area unknown', view({ area_known: false })],
    ['stale with rows', withRows(staleAt())],
    ['stale, empty', view(staleAt())],
    ['stale, area unknown', view({ ...staleAt(), area_known: false })],
    ['unavailable', view({ state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z' })],
    ['unavailable, area unknown', view({ state: 'unavailable', area_known: false, age_seconds: null, last_success_at: null })],
    ['never checked', view({ state: 'unavailable', age_seconds: null, last_success_at: null })]
  ];
  for (const [label, body] of shapes) {
    page.api.render(body);
    assertNoClaim(page, label);
    assert.equal(shown(page, 'official-empty'), false, label + ': the empty block is hidden');
  }
  page.api.render(view());
  assert.match(visibleText(page.doc.body), CLAIMS[0], 'fresh and empty still says it');
});

test('a failed load shows the error words and Try again fetches once, disabled while out', async () => {
  const page = await open({}, { error: 'nope' }, 503);
  assert.equal(status(page), 'Not checked');
  assert.equal(shown(page, 'official-error'), true);
  assert.equal(el(page, 'official-error-title').textContent, "Couldn't load official alerts");
  assert.equal(el(page, 'official-error-body').textContent, 'Check your connection and try again.');
  assert.equal(el(page, 'official-retry').textContent, 'Try again');
  assertNoClaim(page, 'load error');

  fire(el(page, 'official-retry'), 'click');
  await flush();
  assert.equal(page.requests.length, 2);
  assert.equal(el(page, 'official-retry').disabled, true);
  fire(el(page, 'official-retry'), 'click');
  await flush();
  assert.equal(page.requests.length, 2, 'a press while the request is out does nothing');
  answer(page.requests[1], 200, withRows());
  await flush();
  assert.equal(shown(page, 'official-error'), false);
  assert.equal(el(page, 'official-title').textContent, 'In force now 2');
  assert.equal(el(page, 'official-retry').disabled, false);
});

test('a network failure is the same error state', async () => {
  const page = loadPage();
  await flush();
  page.requests[0].reject(new Error('offline'));
  await flush();
  assert.equal(shown(page, 'official-error'), true);
  assert.equal(status(page), 'Not checked');
});

test('the minutes move once a minute with no new request', async () => {
  const page = await open({}, withRows());
  assert.equal(status(page), 'Last checked 4 minutes ago');
  page.advance(60000);
  assert.equal(status(page), 'Last checked 5 minutes ago');
  page.advance(60000);
  assert.equal(status(page), 'Last checked 6 minutes ago');
  assert.equal(page.requests.length, 1);
});

test('stale: the status line age moves over an hour of stale answers and the notice stays the same', async () => {
  const page = await open({}, withRows(staleAt()));
  // Amended 2026-10-29 by the Phase 5 review fix (CR-B01): a stale answer is now
  // asked about again every five minutes, so the hour passes with the server
  // answering each new request with the same stale feed and its own age, as the
  // real route does.
  // Renamed 2026-11-27 (quick 261126-wsp review fix): the old name said the
  // stale sentence keeps its age in step, but the notice has no age now.
  for (let minute = 1; minute <= 60; minute++) {
    page.advance(60000);
    await flush();
    const open = page.requests.filter((r) => !r.done);
    for (const req of open) {
      req.done = true;
      answer(req, 200, withRows({ ...staleAt(), age_seconds: 7200 + minute * 60 }));
    }
    await flush();
  }
  assert.ok(page.requests.length > 1, 'the stale feed was asked about again');
  // Amended 2026-11-26 (owner, quick 261126-wsp): the notice carries no age
  // now, so it stays the same sentence; the age moves in the status line, and
  // the stale list keeps "As of" with the last good time.
  assert.equal(el(page, 'official-notice-text').textContent, 'Could not check for new alerts.');
  assert.equal(status(page), 'Last checked 3 hours ago');
  assert.equal(el(page, 'official-districts').textContent, 'As of 2:05\u00a0pm');
});

test('stale: the status line moves between two requests with no new ask', async () => {
  // Added 2026-10-29 by the Phase 5 review fix (CR-B01): the minute tick still
  // moves the stale age with no request while the answer is under five minutes old.
  // Renamed 2026-11-27 (quick 261126-wsp review fix): the age is in the status
  // line only now, which is all this test checks.
  const page = await open({}, withRows({ state: 'stale', age_seconds: 2000, last_success_at: '2026-10-29T10:00:40Z' }));
  assert.equal(status(page), 'Last checked 33 minutes ago');
  page.advance(4 * 60000);
  assert.equal(status(page), 'Last checked 37 minutes ago');
  assert.equal(page.requests.length, 1);
});

test('relative words', () => {
  const api = loadPage({ withMarkup: false, account: null }).api;
  assert.equal(api, undefined, 'no markup, no export');
  const page = loadPage();
  const words = (s) => {
    page.api.renderStatus(view({ age_seconds: s }), 0);
    return status(page);
  };
  assert.equal(words(0), 'Last checked just now');
  assert.equal(words(59), 'Last checked just now');
  assert.equal(words(60), 'Last checked 1 minute ago');
  assert.equal(words(119), 'Last checked 1 minute ago');
  assert.equal(words(240), 'Last checked 4 minutes ago');
  assert.equal(words(3599), 'Last checked 59 minutes ago');
  assert.equal(words(3600), 'Last checked 1 hour ago');
  assert.equal(words(7200), 'Last checked 2 hours ago');
  assert.equal(words(25200), 'Last checked 7 hours ago');
  assert.equal(words(-30), 'Last checked just now');
  page.api.renderStatus(view({ age_seconds: null, last_success_at: null }), 0);
  assert.equal(status(page), 'Not checked yet');
  assert.equal(page.api.relativeIssued(5), 'Just now');
  assert.equal(page.api.relativeIssued(-100), 'Just now');
  assert.equal(page.api.relativeIssued(360), '6 min ago');
  assert.equal(page.api.relativeIssued(3600), '1 hour ago');
  assert.equal(page.api.relativeIssued(10800), '3 hours ago');
});

test('until: a clock time, about when inferred, a weekday when not today', () => {
  const page = loadPage();
  assert.equal(page.api.untilText('2026-10-29T15:05:00Z', false), 'Until 8:35\u00a0pm');
  assert.equal(page.api.untilText('2026-10-29T15:05:00Z', true), 'Until about 8:35\u00a0pm');
  assert.equal(page.api.untilText('2026-11-01T15:05:00Z', false), 'Until Sun 8:35\u00a0pm');
  assert.equal(page.api.untilText('2026-10-29T18:25:00Z', false), 'Until 11:55\u00a0pm');
  assert.equal(page.api.untilText('2026-10-29T18:35:00Z', false), 'Until Fri 12:05\u00a0am');
});

const rowsOf = (page) => byClass(el(page, 'official-list'), 'official-row');
const textOf = (node) => node.textContent.replace(/\s+/g, ' ').trim();

test('a row shows chip, badge, headline, area, issuer, issued and until', async () => {
  const page = await open({}, withRows());
  const [first, second] = rowsOf(page);
  const text = textOf(first);
  for (const want of ['Extreme', 'Official', 'Cyclone warning for the coast', '6 mandals', 'IMD Chennai', 'Issued 6 min ago', 'Until 8:35 pm']) {
    assert.ok(text.includes(want), 'row text holds ' + want + ': ' + text);
  }
  assert.equal(first.tagName, 'BUTTON');
  assert.equal(first.getAttribute('aria-expanded'), 'false');
  assert.ok(first.getAttribute('aria-controls'));
  const chip = byClass(first, 'official-chip')[0];
  assert.ok(hasClass(chip, 'official-chip--extreme'));
  assert.equal(textOf(chip), 'Extreme');
  assert.ok(hasClass(byClass(second, 'official-chip')[0], 'official-chip--severe'));
  assert.equal(byClass(first, 'official-badge')[0].textContent.trim(), 'Official');
});

test('moderate, minor and unknown share the neutral chip', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', ['moderate', 'minor', 'unknown', 'surprise'].map((level, i) =>
      row({ id: 10 + i, level, level_word: level })))],
    count: 4
  });
  const page = await open({}, body);
  for (const r of rowsOf(page)) {
    const chip = byClass(r, 'official-chip')[0];
    assert.ok(hasClass(chip, 'official-chip--neutral'), 'neutral chip for ' + textOf(chip));
  }
});

test('until shows about when inferred and a weekday when not today', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', [
      row({ id: 1, expires_inferred: true }),
      row({ id: 2, expires_at: '2026-11-01T15:05:00Z' })
    ])],
    count: 2
  });
  const page = await open({}, body);
  const [a, b] = rowsOf(page);
  assert.ok(textOf(a).includes('Until about 8:35 pm'), textOf(a));
  assert.ok(textOf(b).includes('Until Sun 8:35 pm'), textOf(b));
});

test('a grouped row says how many alerts are like it', async () => {
  const body = view({
    groups: [group('state', 'Across Andhra Pradesh', [row({ id: 9, level: 'severe', level_word: 'Severe', headline: 'Lightning', grouped_count: 45 })])],
    count: 1
  });
  const page = await open({}, body);
  assert.ok(textOf(rowsOf(page)[0]).includes('45 alerts like this'));
});

test('a Demo row has the Demo tag and no Official badge', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', [row({ demo: true, badge: '' })])],
    count: 1
  });
  const page = await open({}, body);
  const r = rowsOf(page)[0];
  assert.equal(byClass(r, 'demo-tag').length, 1);
  assert.equal(textOf(byClass(r, 'demo-tag')[0]), 'Demo');
  assert.equal(byClass(r, 'official-badge').length, 0);
  assert.doesNotMatch(textOf(r), /Official/);
});

test('an original language only row carries the Original language tag and its lang', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', [row({
      original_language_only: true,
      headline: 'తుఫాను హెచ్చరిక',
      details: { ...row().details, original_lang_label: 'Telugu', original_lang_code: 'te' }
    })])],
    count: 1
  });
  const page = await open({}, body);
  const r = rowsOf(page)[0];
  assert.ok(textOf(r).includes('Original language'));
  const headline = byClass(r, 'official-row__headline')[0];
  assert.equal(headline.getAttribute('lang'), 'te');
});

test('feed text is text: markup in a headline never becomes an element', async () => {
  const payload = '<img src=x onerror=1>';
  const body = view({
    groups: [group('reader', 'Where you are: <b>Ntr</b>', [row({
      headline: payload, area_text: payload, issuer: payload,
      details: { ...row().details, description: payload, instruction: payload, areas: payload, source_line: payload }
    })])],
    count: 1
  });
  const page = await open({}, body);
  const r = rowsOf(page)[0];
  assert.ok(textOf(r).includes(payload));
  const tags = new Set();
  walk(el(page, 'official-list'), (e) => tags.add(e.tagName));
  assert.ok(!tags.has('IMG') && !tags.has('B'), 'no element came from feed text');
  fire(r, 'click');
  const details = el(page, r.getAttribute('aria-controls'));
  assert.ok(details.textContent.includes(payload));
});

test('pressing a row toggles its panel and aria-expanded', async () => {
  const page = await open({}, withRows());
  const r = rowsOf(page)[0];
  const panel = el(page, r.getAttribute('aria-controls'));
  assert.equal(panel.hidden, true);
  fire(r, 'click');
  assert.equal(r.getAttribute('aria-expanded'), 'true');
  assert.equal(panel.hidden, false);
  fire(r, 'click');
  assert.equal(r.getAttribute('aria-expanded'), 'false');
  assert.equal(panel.hidden, true);
  const second = rowsOf(page)[1];
  assert.notEqual(second.getAttribute('aria-controls'), r.getAttribute('aria-controls'));
});

test('the panel draws only the parts the feed carried', async () => {
  const none = await open({}, withRows());
  const bare = rowsOf(none)[0];
  fire(bare, 'click');
  const bareText = textOf(el(none, bare.getAttribute('aria-controls')));
  assert.ok(bareText.includes('Source'));
  assert.ok(bareText.includes('NDMA SACHET'));
  // Amended 2026-11-26 (owner, quick 261126-wsp): the two notes have their new
  // words, so the absent list names those, not the old ones.
  for (const absent of ['What it says', 'What to do', 'Original text', 'Areas', 'No end time given.', 'Showing the newest', 'alerts like this']) {
    assert.ok(!bareText.includes(absent), 'a bare panel does not hold ' + absent);
  }

  const full = view({
    groups: [group('reader', 'Where you are: Ntr district', [row({
      expires_inferred: true,
      grouped_count: 45,
      details: {
        description: 'Heavy rain.', instruction: 'Stay indoors.', original_headline: 'భారీ వర్షం',
        original_description: 'భారీ వర్షం కురుస్తుంది', original_lang_label: 'Telugu', original_lang_code: 'te',
        areas: 'Vijayawada, Guntur', source_line: 'NDMA SACHET'
      }
    })])],
    count: 1
  });
  const page = await open({}, full);
  const r = rowsOf(page)[0];
  fire(r, 'click');
  const panel = el(page, r.getAttribute('aria-controls'));
  const text = textOf(panel);
  // Amended 2026-11-26 (owner, quick 261126-wsp): the shorter panel notes.
  for (const want of [
    'What it says', 'Heavy rain.', 'What to do', 'Stay indoors.', 'Original text (Telugu)', 'భారీ వర్షం',
    'Areas', 'Vijayawada, Guntur', 'Source', 'NDMA SACHET', 'No end time given.',
    'Showing the newest of 45.'
  ]) {
    assert.ok(text.includes(want), 'panel holds ' + want + ': ' + text);
  }
  const langs = findAll(panel, (e) => e.getAttribute('lang') === 'te');
  assert.ok(langs.length >= 1, 'the original text carries lang te');
});

test('a language code that does not map leaves lang unset', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', [row({
      details: { ...row().details, original_headline: 'x', original_lang_label: 'TL', original_lang_code: '' }
    })])],
    count: 1
  });
  const page = await open({}, body);
  const r = rowsOf(page)[0];
  fire(r, 'click');
  const panel = el(page, r.getAttribute('aria-controls'));
  assert.ok(textOf(panel).includes('Original text (TL)'));
  assert.equal(findAll(panel, (e) => e.hasAttribute('lang')).length, 0);
});

test('a hostile lang code is never written to the page', async () => {
  const body = view({
    groups: [group('reader', 'Where you are: Ntr district', [row({
      details: { ...row().details, original_headline: 'x', original_lang_label: 'Telugu', original_lang_code: 'te" onload="1' }
    })])],
    count: 1
  });
  const page = await open({}, body);
  fire(rowsOf(page)[0], 'click');
  assert.equal(findAll(el(page, 'official-list'), (e) => e.hasAttribute('lang')).length, 0);
});

// Amended 2026-10-29 by the Phase 5 review fix (WR-B09): a stored fix and a tab
// centre are used only when they say when they were saved and that is under
// 30 minutes ago, so the stored values in these cases carry savedAt: T0 (now).
// The bad values below still have none and are still ignored.
test('area source: the page fixed point wins (the Demo)', async () => {
  const page = loadPage({ fixedLat: '16.5062', fixedLon: '80.6480', position: { lat: 1, lon: 2, savedAt: T0 } });
  await flush();
  assert.ok(page.requests[0].url.includes('lat=16.5062'), page.requests[0].url);
  assert.ok(page.requests[0].url.includes('lon=80.648'), page.requests[0].url);
});

test('area source: the tab centre of this account, then the stored fix, then none', async () => {
  const centre = JSON.stringify({ account: '7', lat: 17.38, lon: 78.48, savedAt: T0 });
  const a = loadPage({ position: { lat: 1, lon: 2, savedAt: T0 } });
  a.sessionStorage.setItem('pinalert.nearbyCentre', centre);
  assert.deepEqual(JSON.parse(JSON.stringify(a.api.areaSource())), { lat: 17.38, lon: 78.48 });

  const other = loadPage({ position: { lat: 1, lon: 2, savedAt: T0 } });
  other.sessionStorage.setItem('pinalert.nearbyCentre', JSON.stringify({ account: '8', lat: 17.38, lon: 78.48, savedAt: T0 }));
  assert.deepEqual(JSON.parse(JSON.stringify(other.api.areaSource())), { lat: 1, lon: 2 });

  const none = loadPage();
  assert.equal(none.api.areaSource(), null);
  await flush();
  assert.equal(none.requests[0].url, '/api/official/alerts');
});

test('area source: bad values are ignored and lat and lon go together', async () => {
  const bad = [
    JSON.stringify({ account: '7', lat: 91, lon: 78 }),
    JSON.stringify({ account: '7', lat: 17 }),
    JSON.stringify({ account: '7', lat: 'x', lon: 'y' }),
    'not json'
  ];
  for (const value of bad) {
    const page = loadPage({ position: { lat: 12.5, lon: 77.5, savedAt: T0 } });
    page.sessionStorage.setItem('pinalert.nearbyCentre', value);
    assert.deepEqual(JSON.parse(JSON.stringify(page.api.areaSource())), { lat: 12.5, lon: 77.5 }, value);
  }
  const lone = loadPage({ fixedLat: '16.5' });
  assert.equal(lone.api.areaSource(), null, 'a fixed latitude without a longitude is not a point');
  const blocked = loadPage({ noStorage: true, position: { lat: 12.5, lon: 77.5, savedAt: T0 } });
  assert.deepEqual(JSON.parse(JSON.stringify(blocked.api.areaSource())), { lat: 12.5, lon: 77.5 });
});

test('area source: a page with no account takes no stored centre', () => {
  const page = loadPage({ account: null });
  page.sessionStorage.setItem('pinalert.nearbyCentre', JSON.stringify({ account: '', lat: 17.38, lon: 78.48 }));
  assert.equal(page.api.areaSource(), null);
});

test('the request carries the credentials of the page and the default base', async () => {
  const plain = loadPage();
  await flush();
  assert.equal(plain.requests[0].init.credentials, 'same-origin');
  assert.ok(plain.requests[0].url.startsWith('/api/official/alerts'));
});

test('the page data-api-base replaces /api', async () => {
  const page = loadPage({ dataApiBase: '/demo/api' });
  await flush();
  assert.ok(page.requests[0].url.startsWith('/demo/api/official/alerts'), page.requests[0].url);
});

test('window.PinalertApiBase beats the page attribute', async () => {
  const page = loadPage({ dataApiBase: '/from/attr', apiBase: '/win/api' });
  await flush();
  assert.ok(page.requests[0].url.startsWith('/win/api/official/alerts'), page.requests[0].url);
});

// ---- Plan 05-22: the second status line, hazard events from GDACS ----------
// Added 2026-10-29 by plan 05-22 (ALERT-04 for each official feed). The line is
// muted, sits under the status line, and is drawn from hazards_state,
// hazards_age_seconds and hazards_last_success_at. The SACHET line, the notice
// and every other block are unchanged in every case below.
// Amended 2026-11-26 (owner, quick 261126-wsp): the line no longer names GDACS
// (the credit at the foot of the page does): "Hazard events checked <age>",
// "Hazard events not checked since <time>" with no full stop, and "Hazard
// events not checked yet". The cases below take those words.

const hazardLine = (page) => el(page, 'official-hazard-status').textContent;
const withHazards = (over = {}) => view({
  hazards_state: 'fresh',
  hazards_age_seconds: 360,
  hazards_last_success_at: '2026-10-29T10:28:00Z',
  ...over
});

test('hazard line: fresh says when hazard events from GDACS were last checked', async () => {
  const page = await open({ hazardLine: true }, withHazards());
  assert.equal(hazardLine(page), 'Hazard events checked 6 minutes ago');
  assert.equal(status(page), 'Last checked 4 minutes ago', 'the SACHET line is unchanged');
});

test('hazard line: fresh and under a minute says just now', async () => {
  const page = await open({ hazardLine: true }, withHazards({ hazards_age_seconds: 20 }));
  assert.equal(hazardLine(page), 'Hazard events checked just now');
});

test('hazard line: stale says they could not be checked since a time', async () => {
  const page = await open({ hazardLine: true }, withHazards({
    hazards_state: 'stale', hazards_age_seconds: 7200, hazards_last_success_at: '2026-10-29T08:35:00Z'
  }));
  assert.equal(hazardLine(page), 'Hazard events not checked since 2:05\u00a0pm');
  assert.equal(status(page), 'Last checked 4 minutes ago', 'the SACHET line is unchanged');
});

test('hazard line: unavailable with a last good time says the same, with the weekday when not today', async () => {
  const page = await open({ hazardLine: true }, withHazards({
    hazards_state: 'unavailable', hazards_age_seconds: 90000, hazards_last_success_at: '2026-10-28T08:35:00Z'
  }));
  assert.equal(hazardLine(page), 'Hazard events not checked since Wed 2:05\u00a0pm');
});

test('hazard line: never checked says they have not been checked yet', async () => {
  const page = await open({ hazardLine: true }, withHazards({
    hazards_state: 'unavailable', hazards_age_seconds: null, hazards_last_success_at: null
  }));
  assert.equal(hazardLine(page), 'Hazard events not checked yet');
  assert.equal(status(page), 'Last checked 4 minutes ago', 'the SACHET line is unchanged');
});

test('hazard line: an answer with no hazard fields draws no line and does not fail', async () => {
  const page = await open({ hazardLine: true }, view());
  assert.equal(hazardLine(page), '');
  assert.ok(el(page, 'official-hazard-status').hidden, 'an empty line is hidden');
  assert.ok(shown(page, 'official-section') || shown(page, 'official-empty'), 'the page still draws');
});

test('hazard line: a word the route never sends draws no line', async () => {
  const page = await open({ hazardLine: true }, withHazards({ hazards_state: 'weird' }));
  assert.equal(hazardLine(page), '');
});

test('hazard line: the minutes move with the first line, with no new request', async () => {
  const page = await open({ hazardLine: true }, withHazards());
  page.advance(120000);
  assert.equal(hazardLine(page), 'Hazard events checked 8 minutes ago');
  assert.equal(status(page), 'Last checked 6 minutes ago');
  assert.equal(page.requests.length, 1);
});

test('hazard line: shown with every state of the SACHET feed, none of them changing its words', async () => {
  for (const base of [withRows(), staleAt(), { state: 'unavailable', age_seconds: null, last_success_at: null }]) {
    const page = await open({ hazardLine: true }, withHazards(base));
    assert.match(hazardLine(page), /^Hazard events /, 'state ' + base.state);
  }
});

test('hazard line: cleared while loading and after a failed load', async () => {
  const page = await open({ hazardLine: true }, withHazards());
  assert.notEqual(hazardLine(page), '');
  page.api.render(null);
  assert.equal(hazardLine(page), '', 'a failed draw clears it');
  const loading = loadPage({ hazardLine: true });
  assert.equal(hazardLine(loading), '', 'nothing is claimed while loading');
});

test('hazard line: the words are text, never markup', async () => {
  const page = await open({ hazardLine: true }, withHazards({ hazards_last_success_at: '<img src=x onerror=1>' }));
  assert.doesNotMatch(visibleText(page.doc.body), /<img/);
});

test('hazard line: the Official alerts page carries the line and the Demo page does not', () => {
  const real = fs.readFileSync(path.join(here, 'templates', 'alerts.html.tmpl'), 'utf8');
  const demo = fs.readFileSync(path.join(here, 'templates', 'demo_alerts.html.tmpl'), 'utf8');
  assert.equal(real.split('id="official-hazard-status"').length - 1, 1, 'the real page has the line once');
  assert.ok(real.indexOf('id="official-status"') < real.indexOf('id="official-hazard-status"'), 'under the status line');
  assert.ok(real.includes('class="official-status official-status--hazards"'));
  assert.ok(!demo.includes('official-hazard-status'), 'the Demo never draws a GDACS freshness notice');
});

// ---- The answer never outlives the fresh limit (Phase 5 review fix CR-B01) ----
// Added 2026-10-29. The page asks the server again once its answer is older
// than the 30 minute fresh limit, when the tab is shown again, and when a row
// it shows has ended; the claim never stays up over an answer that is no
// longer fresh.

const hasClaim = (page) => /no official alerts in force for your area/i.test(visibleText(page.doc.body));
const hasInForce = (page) => /in force now/i.test(visibleText(page.doc.body));
const showTab = (page, state = 'visible') => {
  page.doc.visibilityState = state;
  (page.doc.listeners.visibilitychange || []).forEach((h) => h({ type: 'visibilitychange' }));
};

test('CR-B01: a fresh and empty answer is asked again once it reaches the fresh limit', async () => {
  const page = await open({}, view());
  assert.ok(hasClaim(page));
  page.advance(25 * 60000); // age 240 s + 25 min = 1740 s, still fresh
  await flush();
  assert.equal(page.requests.length, 1, 'no new request while the answer is fresh');
  assert.ok(hasClaim(page));
  page.advance(60000); // age 1800 s: the fresh limit
  await flush();
  assert.equal(page.requests.length, 2, 'a second request once the answer reaches 30 minutes');
  assert.equal(hasClaim(page), false, 'the claim is not kept up while the new answer is out');
  answer(page.requests[1], 200, view({ age_seconds: 30 }));
  await flush();
  assert.ok(hasClaim(page), 'the new fresh answer may say it again');
});

test('CR-B01: a fresh answer with rows drops In force now at the fresh limit and asks again', async () => {
  const page = await open({}, withRows());
  assert.ok(hasInForce(page));
  for (let i = 0; i < 27; i++) { page.advance(60000); }
  await flush();
  assert.equal(page.requests.length, 2);
  assert.equal(hasInForce(page), false, 'In force now is not kept over an answer past the fresh limit');
});

test('CR-B01: a stale answer is asked again, at most once every five minutes', async () => {
  const page = await open({}, view(staleAt()));
  page.advance(4 * 60000);
  await flush();
  assert.equal(page.requests.length, 1, 'no request a minute for a stale feed');
  page.advance(60000);
  await flush();
  assert.equal(page.requests.length, 2, 'asked again after five minutes');
  answer(page.requests[1], 200, view({ state: 'unavailable', age_seconds: 7500, last_success_at: '2026-10-29T08:35:00Z' }));
  await flush();
  assert.ok(shown(page, 'official-unavailable'), 'a stale feed can move on to unavailable');
});

test('CR-B01: showing the tab again asks again when the answer is older than a minute', async () => {
  const page = await open({}, view());
  showTab(page, 'hidden');
  page.advance(30000);
  showTab(page);
  await flush();
  assert.equal(page.requests.length, 1, 'an answer under a minute old is kept');
  page.advance(40000);
  showTab(page, 'hidden');
  showTab(page);
  await flush();
  assert.equal(page.requests.length, 2, 'the tab shown again asks again');
  assert.equal(hasClaim(page), false);
});

test('CR-B01: a page restored from the back and forward cache asks again', async () => {
  const page = await open({}, view());
  page.advance(5 * 60000);
  (page.sandbox.windowListeners.pageshow || []).forEach((h) => h({ type: 'pageshow', persisted: false }));
  await flush();
  assert.equal(page.requests.length, 1, 'a normal page show is the first load, nothing more');
  (page.sandbox.windowListeners.pageshow || []).forEach((h) => h({ type: 'pageshow', persisted: true }));
  await flush();
  assert.equal(page.requests.length, 2, 'a restored page asks again');
});

test('CR-B01: a shown row that ends asks again', async () => {
  // The row ends at 4:20 pm local, sixteen minutes after the clock.
  const page = await open({}, withRows({ groups: [group('reader', 'Where you are', [row({ expires_at: '2026-10-29T10:50:00Z' })])] }));
  page.advance(15 * 60000);
  await flush();
  assert.equal(page.requests.length, 1);
  page.advance(2 * 60000);
  await flush();
  assert.equal(page.requests.length, 2, 'a row past its Until time is asked about again');
});

test('CR-B01: a row that had ended before the answer does not ask every minute', async () => {
  const page = await open({}, withRows({ groups: [group('reader', 'Where you are', [row({ expires_at: '2026-10-29T10:00:00Z' })])] }));
  for (let i = 0; i < 5; i++) { page.advance(60000); }
  await flush();
  assert.equal(page.requests.length, 1);
});

// ---- A request that never answers (Phase 5 review fix WR-B01) ----
// Added 2026-10-29. A request with no answer is given up on the first minute
// tick at least 10 seconds after it went out (the page keeps its one timer, the
// minute tick): it is aborted, the load error shows, and later loads go out.

const withAbort = (page) => {
  page.sandbox.AbortController = class { constructor() { this.signal = { aborted: false }; } abort() { this.signal.aborted = true; } };
  return page;
};

test('WR-B01: a load with no answer is given up on the next tick and never blocks Try again', async () => {
  const page = withAbort(loadPage());
  page.advance(1000);
  el(page, 'official-retry').disabled = false;
  fire(el(page, 'official-retry'), 'click'); // still out: nothing new
  await flush();
  assert.equal(page.requests.length, 1);
  const first = page.requests[0];
  page.advance(59000);
  await flush();
  assert.ok(shown(page, 'official-error'), 'the hung load becomes the load error');
  assert.equal(status(page), 'Not checked');
  assert.equal(el(page, 'official-retry').disabled, false);
  fire(el(page, 'official-retry'), 'click');
  await flush();
  assert.equal(page.requests.length, 2, 'Try again sends a new request');
  answer(first, 200, view());
  await flush();
  assert.equal(hasClaim(page), false, 'the late answer of the given up request is dropped');
  answer(page.requests[1], 200, view());
  await flush();
  assert.ok(hasClaim(page));
});

test('WR-B01: the request carries an abort signal that the time limit aborts', async () => {
  const page = withAbort(loadPage());
  // The page made its first request before the fake was in place; ask again.
  page.advance(60000);
  await flush();
  fire(el(page, 'official-retry'), 'click');
  await flush();
  const req = page.requests[1];
  assert.ok(req.init.signal, 'the request carries an abort signal');
  page.advance(60000);
  await flush();
  assert.equal(req.init.signal.aborted, true);
});

test('WR-B01: a re-ask at the fresh limit that hangs shows no claim and gives way', async () => {
  const page = await open({}, view());
  page.advance(26 * 60000);
  await flush();
  assert.equal(page.requests.length, 2);
  assert.equal(hasClaim(page), false);
  page.advance(60000);
  await flush();
  assert.ok(shown(page, 'official-error'));
  assert.equal(hasClaim(page), false);
  showTab(page, 'hidden');
  showTab(page);
  await flush();
  assert.equal(page.requests.length, 3, 'the next load goes out');
});

// ---- The Demo fails closed, and the page base is checked (Phase 5 review fixes CR-B02, IN-B04) ----
// Added 2026-10-29.

test('CR-B02: on a Demo page with api-base.js missing the page asks its own Demo base', async () => {
  const page = loadPage({ account: null, demo: true, dataApiBase: '/demo/api/v/abc_DEF-123', fixedLat: '16.5424', fixedLon: '80.6386' });
  await flush();
  assert.equal(page.requests.length, 1);
  assert.ok(page.requests[0].url.startsWith('/demo/api/v/abc_DEF-123/official/alerts?lat=16.5424&lon=80.6386'), page.requests[0].url);
});

test('CR-B02: a Demo page with no usable base asks nothing and shows the load error', async () => {
  for (const bad of [undefined, '', 'https://evil.example/api', '//evil.example/api', '/demo/../x y', '/']) {
    const page = loadPage({ account: null, demo: true, dataApiBase: bad, fixedLat: '16.5424', fixedLon: '80.6386' });
    await flush();
    assert.equal(page.requests.length, 0, 'no request for base ' + JSON.stringify(bad));
    assert.ok(shown(page, 'official-error'));
    assertNoClaim(page, 'a Demo page with no base');
  }
});

test('IN-B04: a real page whose data-api-base fails the check asks /api', async () => {
  for (const bad of ['//evil.example', 'https://evil.example/api', 'javascript:alert(1)']) {
    const page = loadPage({ dataApiBase: bad });
    await flush();
    assert.ok(page.requests[0].url.startsWith('/api/official/alerts'), bad + ' -> ' + page.requests[0].url);
  }
});

// ---- The clock never breaks before am or pm (Phase 5 review fix WR-T02) ----
// Added 2026-10-29.

// Amended 2026-11-26 (owner, quick 261126-wsp): the stale notice has no clock
// now, so the check moves to the "As of 2:05 pm" line over the stale list.
test('WR-T02: the character before pm in the stale As of line and a row Until is a no break space', async () => {
  const page = await open({}, withRows(staleAt()));
  const asOf = el(page, 'official-districts').textContent;
  const at = asOf.indexOf('pm');
  assert.ok(at > 0, asOf);
  assert.equal(asOf.charCodeAt(at - 1), 0xa0, 'U+00A0 before pm');
  assert.equal(page.api.untilText('2026-10-29T15:05:00Z', false).charCodeAt('Until 8:35'.length), 0xa0);
  assert.doesNotMatch(visibleText(page.doc.body), /\d:\d\d [ap]m/, 'no plain space before am or pm anywhere');
});

// ---- The stale notice is not a live region (Phase 5 review fix WR-B06, WR-T05) ----
// Added 2026-10-29. The notice carries an age that moves every minute, so it is
// never a live region: a screen reader would hear it once a minute. The page
// already shows it on load; nothing needs announcing later.
// Amended 2026-11-26 (owner, quick 261126-wsp): the notice is now a fixed
// sentence with no age, and it is still never a live region.

const liveRegions = (page) => findAll(page.doc.body, (n) => n.hasAttribute('role') || n.hasAttribute('aria-live'));

test('WR-B06: the ticking stale notice is never a live region, even on a template that marks it', async () => {
  // noticeLive marks the notice as both templates shipped it before the fix.
  const page = await open({ noticeLive: true }, withRows(staleAt()));
  assert.equal(shown(page, 'official-notice'), true);
  assert.equal(liveRegions(page).length, 0, 'no live region on the page');
  const before = el(page, 'official-notice-text').textContent;
  page.advance(60000);
  page.advance(60000);
  assert.ok(el(page, 'official-notice-text').textContent !== '', before);
  assert.equal(liveRegions(page).length, 0, 'still none after two minute ticks');
});

test('WR-T05: alerts.html.tmpl carries no live region on the stale notice', () => {
  const real = fs.readFileSync(path.join(here, 'templates', 'alerts.html.tmpl'), 'utf8');
  const tag = /<div[^>]*id="official-notice"[^>]*>/.exec(real)[0];
  assert.doesNotMatch(tag, /role=|aria-live/);
});

// ---- "Where you are" is never an old or a made up place (Phase 5 review fix WR-B09) ----
// Added 2026-10-29. A stored device fix or tab centre older than 30 minutes, or
// with no saved time, is not sent: the server then uses the home area alone.

test('WR-B09: a stored device fix older than 30 minutes, or with no time, is not sent', async () => {
  const old = loadPage({ position: { lat: 16.5, lon: 80.6, savedAt: T0 - 31 * 60000 } });
  assert.equal(old.api.areaSource(), null);
  await flush();
  assert.equal(old.requests[0].url, '/api/official/alerts', 'no lat or lon: the server uses the home area');
  const timeless = loadPage({ position: { lat: 16.5, lon: 80.6, savedAt: null } });
  assert.equal(timeless.api.areaSource(), null);
  const recent = loadPage({ position: { lat: 16.5, lon: 80.6, savedAt: T0 - 29 * 60000 } });
  assert.deepEqual(JSON.parse(JSON.stringify(recent.api.areaSource())), { lat: 16.5, lon: 80.6 });
});

test('WR-B09: a tab centre older than 30 minutes, or with no time, is not used', () => {
  const old = loadPage({ position: { lat: 1, lon: 2, savedAt: T0 } });
  old.sessionStorage.setItem('pinalert.nearbyCentre', JSON.stringify({ account: '7', lat: 17.38, lon: 78.48, savedAt: T0 - 31 * 60000 }));
  assert.deepEqual(JSON.parse(JSON.stringify(old.api.areaSource())), { lat: 1, lon: 2 }, 'the fresher stored fix is used instead');
  const timeless = loadPage();
  timeless.sessionStorage.setItem('pinalert.nearbyCentre', JSON.stringify({ account: '7', lat: 17.38, lon: 78.48 }));
  assert.equal(timeless.api.areaSource(), null);
});

// ---- An ended Demo visit restarts the Demo (Phase 5 review fix WR-B08) ----
// Added 2026-10-29. The Demo API answers 404 with the field visit once the
// visit is gone; the page then hands over to window.PinalertDemoEnded (set by
// demo.js on Demo pages only) instead of blaming the connection for ever.

test('WR-B08: a 404 for an ended visit calls PinalertDemoEnded once', async () => {
  const page = loadPage({ account: null, demo: true, dataApiBase: '/demo/api/v/abc_DEF-123', fixedLat: '16.5', fixedLon: '80.6' });
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  await flush();
  answer(page.requests[0], 404, { error: { field: 'visit', message: 'This Demo has ended. Reload the page to start again.' } });
  await flush();
  assert.equal(ended, 1);
});

test('WR-B08: any other failure keeps the load error and never restarts anything', async () => {
  const page = loadPage();
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  await flush();
  answer(page.requests[0], 404, { error: { field: 'body', message: 'Not found' } });
  await flush();
  assert.equal(ended, 0);
  assert.ok(shown(page, 'official-error'));
  fire(el(page, 'official-retry'), 'click');
  await flush();
  answer(page.requests[1], 500, { error: { field: 'visit' } });
  await flush();
  assert.equal(ended, 0, 'only a 404 says the visit is gone');
});

// ---- GDACS rows after the server fixes WR-S04 and IN-S05 (browser side) ----
// Added 2026-10-29 for WR-S04-browser and IN-S05-browser. The answer can carry
// GDACS rows marked ended: true (listed, never counted as in force), a missing
// GDACS date is an empty string, and fresh GDACS rows can come with a SACHET
// state of unavailable. These fakes supply those shapes directly.

const gdacs = (over = {}) => row({
  id: 900, source: 'gdacs', level: 'severe', level_word: 'Orange', badge: 'GDACS', headline: 'Earthquake in Krishna district',
  issuer: 'GDACS', area_text: '', issued_at: '2026-10-28T04:30:00Z', expires_at: '2026-10-28T04:30:00Z', ended: true, ...over
});
// Added 2026-11-27 (quick 261127-jwe): the server's last group, the GDACS
// events whose end has passed, and the rows the page draws from it.
const endedGroup = (rows) => group('ended', 'Recently ended', rows);
const endedRowsOf = (page) => byClass(el(page, 'official-ended-list'), 'official-row');

// Amended 2026-11-27 (quick 261127-jwe): the server sends the ended row in its
// own ended group, and the page draws it in the Recently ended section, not in
// the main list under In force now.
test('WR-S04-browser: an ended GDACS row is listed, marked Ended and not counted in In force now', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are: Ntr district', [row()]), endedGroup([gdacs()])], count: 1 }));
  assert.equal(el(page, 'official-title').textContent, 'In force now 1', 'only the row in force is counted');
  const rows = rowsOf(page);
  assert.equal(rows.length, 1, 'the main list holds the row in force only');
  assert.ok(!/Ended/.test(textOf(rows[0])), 'a row in force is not marked');
  const endedRows = endedRowsOf(page);
  assert.equal(endedRows.length, 1, 'the ended row is still listed, in Recently ended');
  const ended = textOf(endedRows[0]);
  assert.ok(/Ended/.test(ended), ended);
  assert.ok(!/Until/.test(ended), 'an ended row never says Until: ' + ended);
});

// Added 2026-11-27 (owner, quick 261126-wsp review fix): Issued and Until sit
// together in one footer after the issuer and before the chevron, so the phone
// can keep them on one line; the reading order is unchanged. "Ended" is not a
// clipped column word, so the laptop's Until cell says Ended too.
test('261126-wsp: Issued and Until share one footer, and Ended is never a clipped word', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are: Ntr district', [row(), gdacs()])], count: 1 }));
  const rows = rowsOf(page);
  for (const r of rows) {
    const kids = r.children.map((c) => c.className);
    assert.deepEqual(kids, ['official-row__level', 'official-row__alert', 'official-row__issuer', 'official-row__when', 'official-row__chevron'], kids.join(' '));
    const when = byClass(r, 'official-row__when')[0];
    assert.deepEqual(when.children.map((c) => c.className), ['official-row__issued', 'official-row__until']);
  }
  const live = byClass(rows[0], 'official-row__until')[0];
  assert.equal(byClass(live, 'official-prefix')[0].textContent, 'Until ', 'Until stays the clipped column word');
  const ended = byClass(rows[1], 'official-row__until')[0];
  assert.ok(/^Ended /.test(textOf(ended)), textOf(ended));
  assert.equal(byClass(ended, 'official-prefix').length, 0, 'Ended shows on the laptop too');
  assert.equal(byClass(ended, 'official-row__ended')[0].textContent, 'Ended ');
});

// Amended 2026-11-27 (quick 261127-jwe): the ended row comes in the ended
// group, its title is on the Recently ended section, and the main section
// stays hidden.
test('WR-S04-browser: with only ended rows the page neither claims nothing is in force nor says In force now', async () => {
  const page = await open({}, view({ groups: [endedGroup([gdacs()])], count: 0 }));
  assertNoClaim(page, 'only ended rows');
  assert.equal(hasInForce(page), false);
  assert.equal(shown(page, 'official-section'), false);
  assert.equal(el(page, 'official-ended-title').textContent, 'Recently ended');
  assert.equal(endedRowsOf(page).length, 1);
});

// Added 2026-11-27 (quick 261127-vlu): GDACS's todate is the date of its latest
// data, not an end. A current flood whose date has passed comes with ongoing
// true and no expires_at, and the row says Ongoing where Until would be.
test('261127-vlu: a current GDACS row whose date has passed reads Ongoing', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are: Ntr district',
    [gdacs({ headline: 'Flood in Krishna district', ended: false, expires_at: '', ongoing: true })])], count: 1 }));
  assert.equal(el(page, 'official-title').textContent, 'In force now 1', 'the live row is counted');
  const rows = rowsOf(page);
  assert.equal(rows.length, 1);
  const until = byClass(rows[0], 'official-row__until')[0];
  assert.equal(textOf(until), 'Ongoing');
  assert.equal(byClass(rows[0], 'official-row__ended').length, 0, 'no Ended tag');
  assert.ok(!/Ended|Until/.test(textOf(rows[0])), textOf(rows[0]));
});

test('261127-vlu: a current earthquake row has an empty end cell', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are: Ntr district',
    [gdacs({ ended: false, expires_at: '', ongoing: false })])], count: 1 }));
  const rows = rowsOf(page);
  const until = byClass(rows[0], 'official-row__until')[0];
  assert.equal(textOf(until), '');
  assert.ok(!/Ended|Until|Ongoing/.test(textOf(rows[0])), textOf(rows[0]));
});

test('WR-S04-browser: an empty GDACS date draws no date at all', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are', [row(), gdacs({ issued_at: '', expires_at: '', ended: false })])], count: 2 }));
  const text = textOf(rowsOf(page)[1]);
  assert.ok(!/Issued \d|ago|Until|0001|Jan/.test(text.replace('Issued by', '')), text);
});

test('IN-S05-browser: fresh GDACS rows are drawn under the unavailable notice, with no SACHET claim', async () => {
  const page = await open({}, view({
    state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z',
    hazards_state: 'fresh', hazards_age_seconds: 300, hazards_last_success_at: '2026-10-29T10:29:00Z',
    groups: [group('reader', 'Where you are: Ntr district', [gdacs({ ended: false, expires_at: '2026-10-29T15:05:00Z' })])], count: 1
  }));
  assert.ok(shown(page, 'official-unavailable'), 'the SACHET feed still says it could not be checked');
  assert.ok(shown(page, 'official-section'));
  assert.equal(rowsOf(page).length, 1);
  assert.equal(el(page, 'official-title').textContent, 'Hazard events from GDACS 1');
  assert.equal(hasInForce(page), false, 'no In force now: that is the SACHET claim');
  assertNoClaim(page, 'unavailable with GDACS rows');
});

test('IN-S05-browser: under the unavailable notice nothing is drawn unless the GDACS feed is fresh, and never a SACHET row', async () => {
  for (const hazards of ['stale', 'unavailable', undefined]) {
    const page = await open({}, view({
      state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z', hazards_state: hazards,
      groups: [group('reader', 'Where you are', [gdacs({ ended: false }), row()])], count: 2
    }));
    assert.equal(shown(page, 'official-section'), false, String(hazards));
  }
  const page = await open({}, view({
    state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z', hazards_state: 'fresh',
    groups: [group('reader', 'Where you are', [row()])], count: 1
  }));
  assert.equal(shown(page, 'official-section'), false, 'a SACHET row is never drawn from an unavailable feed');
});

// ---- An idle Demo visit never leaves the page by itself (Phase 5 review fix NP-1) ----
// Added 2026-10-29. The Demo's sample answer never ages (it is always fresh
// with age 0, and the world behind it ends after 30 idle minutes), so a Demo
// page never asks again on its own: not at the fresh limit, not when a shown
// row ends, not when the tab is shown again. Only the reader's own load (the
// first one and Try again) may hand an ended visit over to PinalertDemoEnded,
// which starts a new visit, so no visit is spent without a press.

const demoShell = () => ({ account: null, demo: true, dataApiBase: '/demo/api/v/abc_DEF-123', fixedLat: '16.5', fixedLon: '80.6' });
const demoAnswer = () => withRows({ age_seconds: 0, last_success_at: '2026-10-29T10:34:00Z',
  groups: [group('reader', 'Where you are', [row({ demo: true, expires_at: '2026-10-29T10:50:00Z' })])] });
const visitEnded = { error: { field: 'visit', message: 'This Demo has ended. Reload the page to start again.' } };

// Amended 2026-10-29 by the Phase 5 review fix (NP2-1): the old last line
// asserted hasInForce after 121 idle minutes ("the sample answer stays drawn"),
// which kept "In force now" up forever on an idle Demo page (CR-B01). Every
// old case stays: no ask, no hand over, no ask on a shown tab or a restored
// page. What changed is the end state: at the fresh limit the page drops the
// claim and shows the error block (no request), with focus on the error title.
test('NP-1: an idle Demo Official alerts page makes no request and never restarts on its own', async () => {
  const page = await open(demoShell(), demoAnswer());
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  rowsOf(page)[0].focus();
  for (let i = 0; i < 31; i++) { page.advance(60000); }
  await flush();
  assert.equal(page.requests.length, 1, 'no ask at the fresh limit or when the sample row ends');
  assert.equal(ended, 0, 'no hand over at the fresh limit');
  assert.equal(hasInForce(page), false, 'NP2-1: the claim is dropped once the answer is too old');
  assert.ok(shown(page, 'official-error'), 'NP2-1: the error block shows, with Try again');
  assert.ok(page.doc.activeElement === el(page, 'official-error-title'), 'NP2-1: focus is on the error title, not the body');
  showTab(page, 'hidden');
  for (let i = 0; i < 90; i++) { page.advance(60000); }
  showTab(page);
  (page.sandbox.windowListeners.pageshow || []).forEach((h) => h({ type: 'pageshow', persisted: true }));
  await flush();
  assert.equal(page.requests.length, 1, 'no ask when the tab is shown again or the page is restored');
  assert.equal(ended, 0, 'nothing restarted the Demo');
  assert.equal(hasInForce(page), false, 'NP2-1: the claim stays gone (was: the sample answer stays drawn)');
  assert.ok(shown(page, 'official-error'), 'NP2-1: the error block still shows');
});

test('NP2-1: on an idle Demo page the claim is dropped once, and Try again with an ended visit hands over once', async () => {
  const page = await open(demoShell(), demoAnswer());
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  for (let i = 0; i < 31; i++) { page.advance(60000); }
  await flush();
  assert.equal(hasInForce(page), false);
  assert.ok(shown(page, 'official-error'));
  for (let i = 0; i < 60; i++) { page.advance(60000); }
  await flush();
  assert.equal(page.requests.length, 1, 'later ticks add no request');
  assert.equal(ended, 0, 'no navigation without a press');
  fire(el(page, 'official-retry'), 'click');
  await flush();
  assert.equal(page.requests.length, 2, 'the press asks once');
  answer(page.requests[1], 404, visitEnded);
  await flush();
  assert.equal(ended, 1, 'the press with an ended visit answer hands over exactly once');
});

test('NP-1: on the Demo, Try again on an ended visit starts the Demo again, once', async () => {
  const page = loadPage(demoShell());
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  await flush();
  answer(page.requests[0], 500);
  await flush();
  assert.ok(shown(page, 'official-error'));
  assert.equal(ended, 0);
  fire(el(page, 'official-retry'), 'click');
  await flush();
  answer(page.requests[1], 404, visitEnded);
  await flush();
  assert.equal(ended, 1, 'the press hands the ended visit over');
});

test('NP-1: an automatic ask that meets an ended visit never restarts anything', async () => {
  // A page that asks on its own (not the Demo) and still has the hand over set.
  const page = await open({}, view(staleAt()));
  let ended = 0;
  page.sandbox.PinalertDemoEnded = () => { ended += 1; };
  page.advance(5 * 60000);
  await flush();
  assert.equal(page.requests.length, 2);
  answer(page.requests[1], 404, visitEnded);
  await flush();
  assert.equal(ended, 0, 'only a load the reader started hands over');
  assert.ok(shown(page, 'official-error'), 'the load error with Try again shows instead');
});

// ---- An automatic ask keeps focus and open rows (Phase 5 review fix NP-4) ----
// Added 2026-10-29. The asks of CR-B01 rebuild the list. A reader who has a row
// focused and open keeps it: after the new answer is drawn, the row with the
// same id is open again and holds focus. The fake document leaves activeElement
// on the old, removed button, so each case checks that focus is on a button
// that is in the list now, not on one that was thrown away.

const panelOf = (page, button) => page.doc.byId[button.getAttribute('aria-controls')];
const focusAndOpen = (page, button) => { button.focus(); fire(button, 'click'); };
const assertKept = (page, label, headline) => {
  const active = page.doc.activeElement;
  assert.ok(rowsOf(page).includes(active), label + ': focus is on a row of the list as drawn now');
  assert.ok(textOf(active).includes(headline), label + ': it is the same row');
  assert.equal(active.getAttribute('aria-expanded'), 'true', label + ': the row is still open');
  assert.equal(panelOf(page, active).hidden, false, label + ': its details show');
};

test('NP-4: the five minute ask of a stale answer keeps the focused, open row', async () => {
  const page = await open({}, withRows(staleAt()));
  focusAndOpen(page, rowsOf(page)[1]);
  page.advance(5 * 60000);
  await flush();
  assert.equal(page.requests.length, 2);
  answer(page.requests[1], 200, withRows({ ...staleAt(), age_seconds: 7500 }));
  await flush();
  assertKept(page, 'stale', 'Heavy rain');
});

test('NP-4: the ask at the fresh limit keeps the focused, open row', async () => {
  const page = await open({}, withRows());
  focusAndOpen(page, rowsOf(page)[0]);
  for (let i = 0; i < 26; i++) { page.advance(60000); }
  await flush();
  assert.equal(page.requests.length, 2);
  assert.equal(hasInForce(page), false, 'the claim still goes while the new answer is out');
  answer(page.requests[1], 200, withRows({ age_seconds: 30 }));
  await flush();
  assertKept(page, 'fresh limit', 'Cyclone warning for the coast');
});

test('NP-4: the ask when the tab is shown again keeps the focused, open row', async () => {
  const page = await open({}, withRows());
  focusAndOpen(page, rowsOf(page)[1]);
  page.advance(70000);
  showTab(page, 'hidden');
  showTab(page);
  await flush();
  assert.equal(page.requests.length, 2);
  answer(page.requests[1], 200, withRows());
  await flush();
  assertKept(page, 'tab shown', 'Heavy rain');
});

test('NP-4: the ask of a restored page keeps the focused, open row', async () => {
  const page = await open({}, withRows());
  focusAndOpen(page, rowsOf(page)[0]);
  page.advance(70000);
  (page.sandbox.windowListeners.pageshow || []).forEach((h) => h({ type: 'pageshow', persisted: true }));
  await flush();
  assert.equal(page.requests.length, 2);
  answer(page.requests[1], 200, withRows());
  await flush();
  assertKept(page, 'restored', 'Cyclone warning for the coast');
});

test('NP-4: every open row is open again, and focus stays where it was', async () => {
  const page = await open({}, withRows(staleAt()));
  const [first, second] = rowsOf(page);
  fire(first, 'click');
  focusAndOpen(page, second);
  page.advance(5 * 60000);
  await flush();
  answer(page.requests[1], 200, withRows({ ...staleAt(), age_seconds: 7500 }));
  await flush();
  const now = rowsOf(page);
  assert.equal(now[0].getAttribute('aria-expanded'), 'true', 'the first open row is open again');
  assert.equal(panelOf(page, now[0]).hidden, false);
  assertKept(page, 'two open', 'Heavy rain');
});

test('NP-4: a focused row that left the answer puts focus on the section title, never the body', async () => {
  const page = await open({}, withRows(staleAt()));
  focusAndOpen(page, rowsOf(page)[1]);
  page.advance(5 * 60000);
  await flush();
  answer(page.requests[1], 200, withRows({ ...staleAt(), age_seconds: 7500, groups: [group('reader', 'Where you are', [row()])] }));
  await flush();
  assert.ok(page.doc.activeElement === el(page, 'official-title'), 'focus is on the section title');
  assert.equal(el(page, 'official-title').getAttribute('tabindex'), '-1');
});

test('NP-4: focus the reader moved elsewhere is never pulled back to a row', async () => {
  const page = await open({}, withRows(staleAt()));
  focusAndOpen(page, rowsOf(page)[1]);
  const elsewhere = el(page, 'official-status');
  page.advance(5 * 60000);
  await flush();
  elsewhere.focus();
  answer(page.requests[1], 200, withRows({ ...staleAt(), age_seconds: 7500 }));
  await flush();
  assert.ok(page.doc.activeElement === elsewhere, 'focus stays where the reader put it');
  assert.equal(rowsOf(page)[1].getAttribute('aria-expanded'), 'true', 'the open row is still open again');
});

// ---- Fewer words and the GDACS line (quick 261126-wsp) ----------------------
// Added 2026-11-26 (owner, quick 261126-wsp). The credit at the foot of the
// page is short, so the list itself ends with the acknowledgement GDACS asks
// for wherever its events are shown (internal/official/gdacs.go), only when a
// drawn row is from GDACS, and never on the Demo, whose rows are made up. The
// fixed sentences carry no age, so they never move with the minute tick, and
// none of them ever says that nothing is in force.

const GDACS_LINE = 'Global Disaster Alert and Coordination System, GDACS';
const gdacsLines = (page) => byClass(page.doc.body, 'official-gdacs');
const lastOfList = (page) => {
  const kids = el(page, 'official-list').children;
  return kids[kids.length - 1];
};
const liveGdacs = (over = {}) => gdacs({ ended: false, expires_at: '2026-10-29T15:05:00Z', ...over });
const unavailableAt = (over = {}) => view({ state: 'unavailable', age_seconds: 25200, last_success_at: '2026-10-29T03:40:00Z', ...over });

test('261126-wsp: a fresh answer with a GDACS row ends the list with the GDACS line', async () => {
  const page = await open({ hazardLine: true }, withHazards({
    groups: [group('reader', 'Where you are: Ntr district', [row(), liveGdacs()])], count: 2
  }));
  assert.equal(gdacsLines(page).length, 1, 'one GDACS line');
  const last = lastOfList(page);
  assert.ok(hasClass(last, 'official-gdacs'), 'it is the last child of the list: ' + last.className);
  assert.equal(last.tagName, 'P');
  assert.equal(last.textContent, GDACS_LINE);
  assert.equal(last.children.length, 0, 'plain text, no markup');
  assert.ok(shown(page, 'official-list'));
});

test('261126-wsp: fresh GDACS rows under the unavailable box end with the GDACS line (IN-S05)', async () => {
  const page = await open({ hazardLine: true }, unavailableAt({
    hazards_state: 'fresh', hazards_age_seconds: 300, hazards_last_success_at: '2026-10-29T10:29:00Z',
    groups: [group('reader', 'Where you are: Ntr district', [liveGdacs()])], count: 1
  }));
  assert.ok(shown(page, 'official-unavailable'));
  assert.ok(shown(page, 'official-section'));
  assert.ok(hasClass(lastOfList(page), 'official-gdacs'));
  assert.equal(lastOfList(page).textContent, GDACS_LINE);
  assertNoClaim(page, 'unavailable with GDACS rows and the GDACS line');
});

test('261126-wsp: the GDACS line is absent with no GDACS row drawn', async () => {
  const cases = [
    ['only SACHET rows', withRows()],
    ['empty', view()],
    ['stale with no rows', view(staleAt())],
    ['stale with SACHET rows', withRows(staleAt())],
    ['unavailable with no GDACS rows', unavailableAt({ hazards_state: 'fresh', hazards_age_seconds: 300,
      hazards_last_success_at: '2026-10-29T10:29:00Z', groups: [group('reader', 'Where you are', [row()])], count: 1 })],
    ['unavailable with GDACS rows that are not fresh', unavailableAt({ hazards_state: 'stale',
      groups: [group('reader', 'Where you are', [liveGdacs()])], count: 1 })],
    ['no area, even with a GDACS row in the answer', view({ area_known: false,
      groups: [group('reader', 'Where you are', [liveGdacs()])], count: 1 })]
  ];
  for (const [label, body] of cases) {
    const page = await open({ hazardLine: true }, body);
    assert.equal(gdacsLines(page).length, 0, label);
  }
  const failed = await open({}, { error: 'nope' }, 503);
  assert.equal(gdacsLines(failed).length, 0, 'error');
});

test('261126-wsp: a Demo page never draws the GDACS line, even for a row marked gdacs', async () => {
  const page = await open(demoShell(), withRows({ age_seconds: 0, last_success_at: '2026-10-29T10:34:00Z',
    groups: [group('reader', 'Where you are', [liveGdacs({ demo: true, badge: '' })])], count: 1 }));
  assert.equal(rowsOf(page).length, 1, 'the row is drawn');
  assert.equal(gdacsLines(page).length, 0, 'no GDACS line on the Demo');
});

test('261126-wsp: a headline of markup next to the GDACS line is still text', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are', [liveGdacs({ headline: '<img src=x onerror=1>' })])], count: 1 }));
  assert.equal(findAll(page.doc.body, (n) => n.tagName === 'IMG').length, 0, 'no element is built from the headline');
  assert.ok(visibleText(page.doc.body).includes('<img src=x onerror=1>'), 'the headline shows as text');
  assert.equal(lastOfList(page).textContent, GDACS_LINE);
});

test('261126-wsp: the stale notice and the unavailable line stay the same over two minute ticks while the status line moves', async () => {
  const stale = await open({}, withRows({ state: 'stale', age_seconds: 2000, last_success_at: '2026-10-29T10:00:40Z' }));
  const notice = el(stale, 'official-notice-text').textContent;
  assert.equal(notice, 'Could not check for new alerts.');
  assert.equal(status(stale), 'Last checked 33 minutes ago');
  stale.advance(60000);
  stale.advance(60000);
  assert.equal(el(stale, 'official-notice-text').textContent, notice, 'the notice does not move');
  assert.equal(status(stale), 'Last checked 35 minutes ago', 'the status line moves');

  const down = await open({}, unavailableAt({ age_seconds: 2000, last_success_at: '2026-10-29T10:00:40Z' }));
  const line = el(down, 'official-unavailable-body').textContent;
  assert.equal(line, 'Check your state disaster management authority for warnings.');
  down.advance(60000);
  down.advance(60000);
  assert.equal(el(down, 'official-unavailable-body').textContent, line, 'the unavailable line does not move');
  assert.equal(status(down), 'Last checked 35 minutes ago');
});

test('261126-wsp: the honesty sweep, no new line ever holds a claim', async () => {
  const lines = [];
  const stale = await open({}, view(staleAt()));
  lines.push(['stale notice', el(stale, 'official-notice-text').textContent]);
  const down = await open({}, unavailableAt());
  lines.push(['unavailable line', el(down, 'official-unavailable-body').textContent]);
  const never = await open({}, view({ state: 'unavailable', age_seconds: null, last_success_at: null }));
  lines.push(['never checked line', el(never, 'official-unavailable-body').textContent]);
  const noarea = await open({}, view({ area_known: false }));
  lines.push(['no area line', el(noarea, 'official-noarea-body').textContent]);
  const withLine = await open({}, view({ groups: [group('reader', 'Where you are', [liveGdacs()])], count: 1 }));
  lines.push(['GDACS line', lastOfList(withLine).textContent]);
  for (const hazards of [
    { hazards_state: 'fresh', hazards_age_seconds: 360, hazards_last_success_at: '2026-10-29T10:28:00Z' },
    { hazards_state: 'stale', hazards_age_seconds: 7200, hazards_last_success_at: '2026-10-29T08:35:00Z' },
    { hazards_state: 'unavailable', hazards_age_seconds: null, hazards_last_success_at: null }
  ]) {
    const page = await open({ hazardLine: true }, view(hazards));
    lines.push(['hazard line ' + hazards.hazards_state, hazardLine(page)]);
  }
  for (const [label, text] of lines) {
    assert.notEqual(text, '', label + ' is drawn');
    for (const claim of CLAIMS) {
      assert.doesNotMatch(text, claim, label + ' holds ' + claim);
    }
  }
});

// ---- Recently ended is its own section (quick 261127-jwe) -------------------
// Added 2026-11-27. Seen live: an ended Red GDACS cyclone sat second under
// "In force now 6". The server now sends ended GDACS events in one last group
// of kind ended, and the page draws it in #official-ended after the main
// section, in the order sent, under the server's label. The main title, its
// count, the districts line and the main list hold live rows only. The cases
// follow the plan's state table, one per cell.

const mixedGroups = () => [
  group('reader', 'Where you are: Ntr district', [row()]),
  endedGroup([gdacs({ id: 901, headline: 'Tropical Cyclone MONTHA-26' }), gdacs({ id: 902, headline: 'Flood in India' })])
];
const endedIds = (page) => endedRowsOf(page).map((b) => b.getAttribute('data-row-key'));
const countOf = (text, word) => text.split(word).length - 1;

test('261127-jwe: fresh with live and ended rows draws Recently ended after In force now', async () => {
  const page = await open({}, view({ groups: mixedGroups(), count: 1 }));
  assert.equal(el(page, 'official-title').textContent, 'In force now 1');
  assert.ok(shown(page, 'official-districts'), 'the districts line is shown');
  const live = rowsOf(page);
  assert.equal(live.length, 1, 'the main list holds the live row only');
  assert.ok(!/Ended/.test(textOf(live[0])), textOf(live[0]));
  assert.ok(shown(page, 'official-section'));
  assert.ok(shown(page, 'official-ended'));
  assert.equal(el(page, 'official-ended-title').textContent, 'Recently ended');
  assert.deepEqual(endedIds(page), ['ended:gdacs:901', 'ended:gdacs:902'], 'in the order sent');
  for (const r of endedRowsOf(page)) {
    assert.ok(/Ended/.test(textOf(r)), textOf(r));
  }
  const main = visibleText(el(page, 'official-section'));
  assert.ok(!/Ended/.test(main), 'the main section says nothing ended: ' + main);
  assert.ok(!/Recently ended/.test(main));
  const kids = el(page, 'official-page').children;
  assert.ok(kids.indexOf(el(page, 'official-ended')) > kids.indexOf(el(page, 'official-section')), 'after the main section');
  assertNoClaim(page, 'fresh mixed');
});

test('261127-jwe: fresh with only ended rows shows Recently ended alone, with no claim either way', async () => {
  const page = await open({}, view({ groups: [endedGroup([gdacs()])], count: 0 }));
  assert.equal(shown(page, 'official-section'), false);
  assert.equal(hasInForce(page), false);
  assert.ok(shown(page, 'official-ended'));
  assert.equal(el(page, 'official-ended-title').textContent, 'Recently ended');
  assert.equal(countOf(visibleText(page.doc.body), 'Recently ended'), 1, 'said once, as the title, with no group label under it');
  assert.equal(byClass(el(page, 'official-ended-list'), 'official-group__label').length, 0);
  assert.equal(shown(page, 'official-empty'), false);
  assertNoClaim(page, 'fresh all ended');
});

test('261127-jwe: stale keeps Last known alerts and As of, then Recently ended', async () => {
  const mixed = await open({}, view({ ...staleAt(), groups: mixedGroups(), count: 1 }));
  assert.equal(el(mixed, 'official-title').textContent, 'Last known alerts 1');
  assert.ok(/^As of /.test(el(mixed, 'official-districts').textContent));
  assert.ok(shown(mixed, 'official-list'));
  assert.equal(rowsOf(mixed).length, 1);
  assert.ok(shown(mixed, 'official-ended'));
  assert.equal(endedRowsOf(mixed).length, 2);
  assert.equal(hasInForce(mixed), false);
  assertNoClaim(mixed, 'stale mixed');

  const allEnded = await open({}, view({ ...staleAt(), groups: [endedGroup([gdacs()])], count: 0 }));
  assert.ok(shown(allEnded, 'official-section'), 'the stale heading still shows');
  assert.equal(el(allEnded, 'official-title').textContent, 'Last known alerts');
  assert.ok(/^As of /.test(el(allEnded, 'official-districts').textContent));
  assert.equal(shown(allEnded, 'official-list'), false, 'the main list is hidden with no live rows');
  assert.ok(shown(allEnded, 'official-ended'));
  assert.equal(endedRowsOf(allEnded).length, 1);
  assert.equal(hasInForce(allEnded), false);
  assertNoClaim(allEnded, 'stale all ended');
});

test('261127-jwe: unavailable with fresh GDACS draws live hazards, then Recently ended, never a SACHET row', async () => {
  const fresh = { hazards_state: 'fresh', hazards_age_seconds: 300, hazards_last_success_at: '2026-10-29T10:29:00Z' };
  const both = await open({}, unavailableAt({ ...fresh,
    groups: [group('reader', 'Where you are: Ntr district', [row(), liveGdacs()]), endedGroup([gdacs()])], count: 2 }));
  assert.ok(shown(both, 'official-unavailable'));
  assert.equal(el(both, 'official-title').textContent, 'Hazard events from GDACS 1');
  assert.equal(rowsOf(both).length, 1, 'the live GDACS row only');
  assert.equal(rowsOf(both)[0].getAttribute('data-row-key'), 'reader:gdacs:900');
  assert.ok(shown(both, 'official-ended'));
  assert.equal(endedRowsOf(both).length, 1);
  assert.equal(findAll(both.doc.body, (n) => hasClass(n, 'official-row') && /sachet/.test(n.getAttribute('data-row-key') || '')).length, 0);
  assertNoClaim(both, 'unavailable, live and ended');

  const onlyEnded = await open({}, unavailableAt({ ...fresh,
    groups: [group('reader', 'Where you are', [row()]), endedGroup([gdacs()])], count: 1 }));
  assert.ok(shown(onlyEnded, 'official-unavailable'));
  assert.equal(shown(onlyEnded, 'official-section'), false, 'no bare GDACS title with nothing under it');
  assert.ok(shown(onlyEnded, 'official-ended'));
  assert.equal(endedRowsOf(onlyEnded).length, 1);
  assert.equal(rowsOf(onlyEnded).length, 0, 'no SACHET row from an unavailable feed');
  assertNoClaim(onlyEnded, 'unavailable, only ended');

  for (const hazards of ['stale', 'unavailable', undefined]) {
    const page = await open({}, unavailableAt({ hazards_state: hazards,
      groups: [group('reader', 'Where you are', [liveGdacs()]), endedGroup([gdacs()])], count: 1 }));
    assert.equal(shown(page, 'official-section'), false, String(hazards));
    assert.equal(shown(page, 'official-ended'), false, String(hazards));
  }
});

test('261127-jwe: the Demo page draws Recently ended the same way, with no GDACS line', async () => {
  const page = await open(demoShell(), withRows({ age_seconds: 0, last_success_at: '2026-10-29T10:34:00Z',
    groups: [group('reader', 'Where you are', [row({ demo: true })]), endedGroup([gdacs({ demo: true, badge: '' })])], count: 1 }));
  assert.equal(el(page, 'official-title').textContent, 'In force now 1');
  assert.ok(shown(page, 'official-ended'));
  assert.equal(el(page, 'official-ended-title').textContent, 'Recently ended');
  assert.equal(endedRowsOf(page).length, 1);
  assert.equal(gdacsLines(page).length, 0, 'no GDACS line on the Demo');
});

test('261127-jwe: one GDACS line, at the end of the last list that holds a GDACS row', async () => {
  const withEnded = await open({}, view({ groups: [group('reader', 'Where you are', [row(), liveGdacs()]), endedGroup([gdacs()])], count: 2 }));
  assert.equal(gdacsLines(withEnded).length, 1);
  const endedKids = el(withEnded, 'official-ended-list').children;
  assert.ok(hasClass(endedKids[endedKids.length - 1], 'official-gdacs'), 'the last child of the ended list');
  assert.equal(endedKids[endedKids.length - 1].textContent, GDACS_LINE);
  assert.ok(!hasClass(lastOfList(withEnded), 'official-gdacs'), 'not in the main list as well');

  const noEnded = await open({}, view({ groups: [group('reader', 'Where you are', [row(), liveGdacs()])], count: 2 }));
  assert.equal(gdacsLines(noEnded).length, 1);
  assert.ok(hasClass(lastOfList(noEnded), 'official-gdacs'), 'still the last child of the main list');
  assert.equal(shown(noEnded, 'official-ended'), false);

  const sachetAndEnded = await open({}, view({ groups: mixedGroups(), count: 1 }));
  assert.equal(gdacsLines(sachetAndEnded).length, 1);
  assert.ok(!hasClass(lastOfList(sachetAndEnded), 'official-gdacs'));
});

test('261127-jwe: each drawn list has its own column head row', async () => {
  const both = await open({}, view({ groups: mixedGroups(), count: 1 }));
  assert.equal(byClass(both.doc.body, 'official-columns').length, 2);
  assert.equal(byClass(el(both, 'official-list'), 'official-columns').length, 1);
  assert.equal(byClass(el(both, 'official-ended-list'), 'official-columns').length, 1);
  const one = await open({}, withRows());
  assert.equal(byClass(one.doc.body, 'official-columns').length, 1);
});

test('261127-jwe: loading, a load error and an answer with no ended group hide Recently ended', async () => {
  const page = await open({}, view({ groups: mixedGroups(), count: 1 }));
  assert.ok(shown(page, 'official-ended'));
  el(page, 'official-retry').disabled = false;
  fire(el(page, 'official-retry'), 'click');
  await flush();
  assert.equal(shown(page, 'official-ended'), false, 'loading hides it');
  answer(page.requests[1], 503, { error: 'nope' });
  await flush();
  assert.ok(shown(page, 'official-error'));
  assert.equal(shown(page, 'official-ended'), false, 'the load error hides it');
  assert.equal(el(page, 'official-ended-list').children.length, 0, 'and empties its list');

  const again = await open({}, view({ groups: mixedGroups(), count: 1 }));
  fire(el(again, 'official-retry'), 'click');
  await flush();
  answer(again.requests[1], 200, withRows());
  await flush();
  assert.equal(shown(again, 'official-ended'), false, 'an answer with no ended group hides it again');
  assert.equal(el(again, 'official-ended-list').children.length, 0);
  assert.equal(rowsOf(again).length, 2);
});

test('261127-jwe: an ended row that held focus moves to Recently ended and focus lands on a shown title', async () => {
  const page = await open({}, view({ groups: [group('reader', 'Where you are', [row(), liveGdacs({ expires_at: '2026-10-29T10:40:00Z' })])], count: 2 }));
  rowsOf(page)[1].focus();
  for (let i = 0; i < 10 && page.requests.length < 2; i++) { page.advance(60000); await flush(); }
  await flush();
  assert.equal(page.requests.length, 2, 'the row that ended is asked about again');
  answer(page.requests[1], 200, view({ groups: [group('reader', 'Where you are', [row()]), endedGroup([gdacs({ expires_at: '2026-10-29T10:40:00Z' })])], count: 1 }));
  await flush();
  assert.ok(page.doc.activeElement === el(page, 'official-title'), 'focus is on the main title, never the page body');
  assert.equal(endedRowsOf(page).length, 1);
});
