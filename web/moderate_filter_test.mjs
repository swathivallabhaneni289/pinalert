// moderate_filter_test.mjs - the owner, 2026-12-08: "i think we should have
// like a filter for flagged reports or comments in the moderator page", then,
// offered a filter inside a list by reason, "yeah which filters stuff and
// helps us finds reports easily". It runs the real web/static/js/moderate.js
// against a fake page with a recording PinalertModMap and checks what the Go
// source tests cannot:
//
//   - Flagged reports and Flagged comments each get one row: All, then only
//     the reasons a loaded item carries, in the flag box's order, each with
//     how many items carry it; a list with no flagged item has no row;
//   - one choice at a time with aria-pressed; a reason shows only its items
//     (a report flags hid included), All or the reason again shows all, and
//     the heading and menu counts stay the full totals;
//   - the item's place, the next item after a decision and the map follow
//     the filter;
//   - the choice survives Refresh lists and a decision, and falls back to
//     All when no item carries it any more;
//   - Forward to an item the filter hides opens it with the filter on All.
//
// Run it with: node --test web/moderate_filter_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'moderate.js'), 'utf8');

const SELECTOR = /^([a-z0-9]*)(?:#([\w-]+))?(?:\.([\w-]+))?(?:\[([\w-]+)(?:="([^"]*)")?\])?(:not\(\[hidden\]\))?$/i;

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
    this.open = false;
    this.value = '';
    const classes = new Set();
    this.classList = { add: (c) => classes.add(c), remove: (c) => classes.delete(c), contains: (c) => classes.has(c) };
  }
  // Only a getter: text must go through Pinalert.setText.
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  get firstChild() { return this.children[0] || null; }
  get nextElementSibling() {
    if (!this.parentNode) { return null; }
    const s = this.parentNode.children;
    return s[s.indexOf(this) + 1] || null;
  }
  get nextSibling() { return this.nextElementSibling; }
  setAttribute(n, v) { this.attrs[n] = String(v); if (n === 'id') { this.id = String(v); } }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    const reg = (el) => { if (el.id) { this.doc.byId[el.id] = el; } el.children.forEach(reg); };
    reg(node);
    return node;
  }
  insertBefore(node, ref) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    const at = ref ? this.children.indexOf(ref) : -1;
    if (at < 0) { this.children.push(node); } else { this.children.splice(at, 0, node); }
    node.parentNode = this;
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at >= 0) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  focus() { this.doc.activeElement = this; }
  matches(sel) {
    const m = SELECTOR.exec(sel);
    if (!m) { return false; }
    const [, tag, id, cls, attr, val, notHidden] = m;
    if (tag && this.tagName !== tag.toUpperCase()) { return false; }
    if (id && this.id !== id) { return false; }
    if (cls && !this.className.split(' ').includes(cls)) { return false; }
    if (attr) {
      const have = this.getAttribute(attr);
      if (have === null || (val !== undefined && have !== val)) { return false; }
    }
    if (notHidden && this.hidden) { return false; }
    return true;
  }
  closest(sel) {
    for (let el = this; el; el = el.parentNode) { if (el.matches && el.matches(sel)) { return el; } }
    return null;
  }
  querySelectorAll(sel) {
    const out = [];
    const walk = (el) => { el.children.forEach((c) => { if (c.matches(sel)) { out.push(c); } walk(c); }); };
    walk(this);
    return out;
  }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  fire(type, extra = {}) {
    const evt = { type, target: this, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, ...extra };
    for (let el = this; el; el = el.parentNode) { (el.handlers[type] || []).slice().forEach((fn) => fn(evt)); }
    return evt;
  }
  click(extra) { return this.fire('click', extra); }
  showModal() { this.open = true; }
  close() { this.open = false; }
}

const plain = (x) => JSON.parse(JSON.stringify(x));
// The script runs in its own realm, so its arrays are compared as plain data.
const deq = (a, b, msg) => assert.deepStrictEqual(plain(a), plain(b), msg);
const flush = async () => { for (let i = 0; i < 40; i += 1) { await Promise.resolve(); } };

// The flag box's words, as the server sends them (FlagReasonLabel).
const SPAM = 'Spam or gibberish';
const ABUSIVE = 'Abusive or hateful';
const FALSE = 'False or a hoax';
const DANGEROUS = 'Dangerous or illegal';
const OTHER = 'Something else';
const fr = (reason, label, count) => ({ reason, label, count });

function report(id, reasons, over = {}) {
  const total = reasons.reduce((n, r) => n + r.count, 0);
  return {
    id, category: 'flood', severity: 'critical', description: 'Water on the road ' + id,
    created_at: '2026-12-08T10:00:00Z', expires_at: '2026-12-08T18:00:00Z', serious: true,
    moderation: 'clear', view: 'active', visibility_word: 'Showing to everyone',
    flags: { total, reasons, notes: [] }, lat: 16.5 + id / 100, lon: 80.6 + id / 100,
    ...over
  };
}

// Four flagged reports: False is carried by three (one of them hidden by
// flags), Spam, Abusive and Something else by one each, Dangerous by none.
const FLAGGED = [
  report(3, [fr('spam', SPAM, 1), fr('false', FALSE, 3)]),
  report(4, [fr('false', FALSE, 3)], { moderation: 'review', view: 'none', visibility_word: undefined }),
  report(5, [fr('abusive', ABUSIVE, 1)]),
  report(6, [fr('false', FALSE, 2), fr('other', OTHER, 1)]),
];
const QUEUE = {
  asks: [],
  review: [report(21, [], { scores: { harassment: 0.41 } })],
  flagged: FLAGGED,
  pending: [],
  removed: [],
  counts: { asks: 0, review: 1, flagged: 4, pending: 0, removed: 0 }
};

const onReport = (id) => ({ id, category: 'flood', severity: 'low', description: 'Report ' + id, serious: false, moderation: 'clear', view: 'active', lat: 16.1 + id / 100, lon: 80.1 + id / 100 });
function comment(id, reportId, counts, over = {}) {
  return {
    id, report_id: reportId, report: onReport(reportId), category: 'flood', words: 'Comment words ' + id, at: '2026-12-08T10:00:00Z',
    reasons: counts.length ? ['Flagged by people'] : ['Near the line'], flag_reasons: counts.map((c) => c.label),
    flag_counts: counts, flag_notes: [], flags: counts.reduce((n, c) => Math.max(n, c.count), 0), flagged_by: [],
    held: false, needs_review: counts.length === 0, last_action_id: 0,
    ...over
  };
}
// Abusive on two comments, Spam on one, and one comment only the word check
// put here, with no flag.
const COMMENTS = [
  comment(31, 3, [fr('abusive', ABUSIVE, 2)]),
  comment(32, 8, [], { scores: { harassment: 0.4 }, model: 'pinalert-wordlist-1' }),
  comment(33, 7, [fr('spam', SPAM, 1), fr('abusive', ABUSIVE, 1)]),
];

const PARTS = [
  ['people', 'people'], ['check', 'auto'], ['comments', 'comments'], ['asks', 'asks'], ['pending', 'pending'],
  ['removed', 'removed'], ['find', 'find'],
];
const LIST_PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed'];
const FILTER_PARTS = ['people', 'comments'];

// load builds the page as the template draws it: the menu, a view per part
// with its map button, and in Flagged reports and Flagged comments the
// filter row above the list and its line under it; then the item view, the
// map box and the two boxes. It answers the two reads of the lists.
async function load(opts = {}) {
  const doc = {
    activeElement: null,
    byId: {},
    createElement(tag) { return new FakeEl(doc, tag); },
    getElementById(id) { return doc.byId[id] || null; },
    querySelector(sel) { return sel === '.mod-page' ? doc.root : null; },
  };
  const make = (tag, id, parent) => {
    const el = new FakeEl(doc, tag, id);
    if (id) { doc.byId[id] = el; }
    if (parent) { parent.appendChild(el); }
    return el;
  };
  const root = make('main', '', null);
  root.className = 'mod-page';
  doc.root = root;
  make('h1', '', root);
  make('button', 'mod-refresh', root);
  make('p', 'mod-refresh-error', root).hidden = true;
  const menu = make('nav', 'mod-menu', root);
  const rows = {};
  PARTS.forEach(([part]) => {
    const row = make('a', '', menu);
    row.setAttribute('href', '?part=' + part);
    row.setAttribute('data-mod-part', part);
    if (LIST_PARTS.includes(part)) { make('span', 'mod-menu-count-' + part, row).hidden = true; }
    rows[part] = row;
  });
  const toggles = {};
  PARTS.forEach(([part, slug]) => {
    const view = make('div', '', root);
    view.setAttribute('data-mod-view-part', part);
    view.hidden = true;
    const section = make('section', '', view);
    const head = make('div', '', section);
    make('button', '', head).setAttribute('data-mod-back', '');
    make('h2', 'mod-h-' + slug, head);
    if (LIST_PARTS.includes(part)) {
      const t = make('button', '', head);
      t.className = 'mod-map-toggle';
      t.setAttribute('data-mod-map-toggle', part);
      t.hidden = true;
      make('span', '', t).className = 'auth-icon mod-map-toggle__icon mod-map-toggle__icon--map';
      toggles[part] = t;
    }
    const body = make('div', '', section);
    if (part === 'find') {
      make('form', 'mod-find-form', body);
      make('input', 'mod-find', body);
      make('div', 'mod-find-result', body);
      return;
    }
    make('span', 'mod-count-' + slug, doc.byId['mod-h-' + slug]);
    if (FILTER_PARTS.includes(part) && !opts.noFilter) {
      const row = make('div', 'mod-filter-' + part, body);
      row.className = 'mod-filter';
      row.setAttribute('role', 'group');
      row.setAttribute('aria-label', 'Filter by reason');
      row.hidden = true;
    }
    make('ol', 'mod-list-' + slug, body);
    if (FILTER_PARTS.includes(part) && !opts.noFilter) {
      make('p', 'mod-filter-none-' + part, body).hidden = true;
    }
    make('p', 'mod-empty-' + slug, body).hidden = true;
  });
  const itemView = make('div', 'mod-item-view', root);
  itemView.hidden = true;
  make('button', '', itemView).setAttribute('data-mod-back', '');
  make('div', 'mod-item-name', itemView);
  make('p', 'mod-item-place', itemView);
  make('div', 'mod-item', itemView);
  const holder = make('div', 'mod-map', root);
  holder.hidden = true;
  make('div', 'mod-map-canvas', holder);
  make('p', 'mod-map-none', holder).hidden = true;
  make('p', 'mod-map-error', holder).hidden = true;
  const box = make('dialog', 'mod-remove-confirm', root);
  make('h2', 'mod-remove-title', box);
  const group = make('div', 'mod-remove-reasons', box);
  ['spam', 'abusive', 'false', 'dangerous', 'other'].forEach((slug) => make('button', '', group).setAttribute('data-mod-reason', slug));
  make('button', 'mod-remove-cancel', box).setAttribute('data-mod-remove-box', 'cancel');
  make('button', 'mod-remove-go', box).setAttribute('data-mod-remove-box', 'go');
  const dbox = make('dialog', 'mod-decide-confirm', root);
  make('h2', 'mod-decide-title', dbox);
  const dfield = make('div', '', dbox);
  make('textarea', 'mod-decide-message', dfield).setAttribute('data-mod-message', '');
  make('p', 'mod-decide-message-counter', dfield).hidden = true;
  make('p', 'mod-decide-message-status', dfield);
  make('p', 'mod-decide-error', dbox).hidden = true;
  make('button', 'mod-decide-cancel', dbox).setAttribute('data-mod-decide-box', 'cancel');
  const dgo = make('button', 'mod-decide-go', dbox);
  dgo.setAttribute('data-mod-decide-box', 'go');

  const modMap = {
    shows: [],
    show(c, pins, key, onOpen, onState) { modMap.shows.push({ pins, key, onOpen }); onState('ready'); },
    focusPin() { return true; },
    hide() {},
  };
  const fetches = [];
  const Pinalert = {
    setText(el, text) { el.own = String(text); },
    requestTimeout() { return { signal: undefined, expired: new Promise(() => {}), clear() {} }; },
    relativeTime() { return '2 hours ago'; },
    writtenLine() { return ''; },
    showToast() {},
    CATEGORY_LABELS: { flood: 'Flood' },
    SEVERITY_WORDS: { low: 'Low', medium: 'Medium', critical: 'Critical' },
    categoryLabel(c) { return c === 'flood' ? 'Flood' : 'Other'; },
    iconClass(c) { return 'icon-glyph icon-glyph--' + c; },
  };
  const sandbox = {
    document: doc, Pinalert, PinalertTrust: { createSeverityLabel() { return new FakeEl(doc, 'span'); }, updateSeverityLabel() {} },
    PinalertModMap: modMap,
    fetch: (target, init) => new Promise((resolve) => { fetches.push({ url: target, init, resolve, done: false }); }),
    JSON, Promise, Array, Object, String, Number, Math, Date, isFinite, encodeURIComponent, URLSearchParams,
  };
  sandbox.window = sandbox;
  const start = opts.search || '';
  const entries = [{ state: null, search: start }];
  let at = 0;
  const popHandlers = [];
  const location = { pathname: '/moderate', search: start };
  const setUrl = (u) => { const q = String(u).indexOf('?'); location.search = q >= 0 ? String(u).slice(q) : ''; };
  const pop = () => { location.search = entries[at].search; Promise.resolve().then(() => popHandlers.forEach((fn) => fn({}))); };
  const history = {
    scrollRestoration: 'auto',
    get state() { return entries[at].state; },
    pushState(s, _t, u) { entries.splice(at + 1); setUrl(u); entries.push({ state: structuredClone(s), search: location.search }); at += 1; },
    replaceState(s, _t, u) { setUrl(u); entries[at] = { state: structuredClone(s), search: location.search }; },
    back() { if (at > 0) { at -= 1; pop(); } },
    forward() { if (at < entries.length - 1) { at += 1; pop(); } },
  };
  sandbox.location = location;
  sandbox.history = history;
  sandbox.scrollY = 0;
  sandbox.scrollTo = () => {};
  sandbox.addEventListener = (type, fn) => { if (type === 'popstate') { popHandlers.push(fn); } };
  sandbox.matchMedia = () => ({ matches: !!opts.laptop, addEventListener() {} });
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox);

  // answer settles the oldest unanswered request to this address.
  const answer = (target, status, body) => {
    const f = fetches.find((x) => x.url === target && !x.done);
    assert.ok(f, 'a request to ' + target + ' is waiting');
    f.done = true;
    f.resolve({ ok: status >= 200 && status < 300, status, json: async () => structuredClone(body) });
  };
  const env = { doc, root, rows, toggles, itemView, holder, dbox, dgo, modMap, fetches, history, location, answer };
  // lists answers a read of both lists.
  env.lists = async (queue, comments) => {
    answer('/api/moderation/queue', 200, queue);
    await flush();
    answer('/api/moderation/comments', 200, { comments });
    await flush();
  };
  env.view = () => root.getAttribute('data-mod-view');
  env.row = (part) => doc.byId['mod-filter-' + part];
  env.none = (part) => doc.byId['mod-filter-none-' + part];
  env.buttons = (part) => env.row(part).children;
  env.words = (part) => env.buttons(part).map((b) => b.textContent);
  env.pressed = (part) => env.buttons(part).filter((b) => b.getAttribute('aria-pressed') === 'true').map((b) => b.getAttribute('data-mod-filter'));
  env.press = (part, key) => {
    const b = env.buttons(part).find((x) => x.getAttribute('data-mod-filter') === key);
    assert.ok(b, 'the ' + part + ' row has a button for "' + key + '"');
    b.click();
    return b;
  };
  env.ids = (slug) => doc.byId['mod-list-' + slug].children.map((li) => Number(li.querySelector('a[data-mod-item]').getAttribute('data-mod-item')));
  env.place = () => doc.byId['mod-item-place'].textContent;
  env.lastShow = () => modMap.shows[modMap.shows.length - 1];
  await env.lists(opts.queue || QUEUE, opts.comments || COMMENTS);
  return env;
}

// keep presses Keep on the item shown, and its decision box's button.
function keep(env) {
  const item = env.doc.byId['mod-item'];
  const b = item.querySelector('button[data-mod-action="keep"]') || item.querySelector('button[data-mod-comment-action="keep"]');
  assert.ok(b, 'the item has Keep');
  b.click();
  assert.equal(env.dbox.open, true, 'the decision box is open');
  env.dgo.click();
}

test('Flagged reports shows All, then only the reasons its items carry, in the flag box order, each with how many carry it', async () => {
  const env = await load();
  env.rows.people.click();
  const row = env.row('people');
  assert.equal(row.hidden, false);
  deq(env.buttons('people').map((b) => b.getAttribute('data-mod-filter')), ['', 'spam', 'abusive', 'false', 'other'],
    'Dangerous is carried by no item, so it is not offered');
  deq(env.words('people'), ['All', SPAM + ', 1', ABUSIVE + ', 1', FALSE + ', 3', OTHER + ', 1'],
    'the number counts items, not flags: three reports carry False with 8 flags between them');
  const falseButton = env.buttons('people')[3];
  assert.equal(falseButton.tagName, 'BUTTON');
  assert.equal(falseButton.getAttribute('type'), 'button');
  assert.equal(falseButton.className, 'btn mod-filter__btn');
  deq(falseButton.children.map((c) => [c.className, c.textContent]),
    [['mod-filter__words', FALSE], ['visually-hidden', ', '], ['mod-filter__count', '3']],
    'the words, a comma only a screen reader hears, then the count in its own span, as the menu counts');
  assert.equal(env.buttons('people')[0].children.length, 1, 'All has no count');
  deq(env.pressed('people'), [''], 'All is pressed by default');
  env.buttons('people').forEach((b) => assert.ok(['true', 'false'].includes(b.getAttribute('aria-pressed'))));
  deq(env.ids('people'), [3, 4, 5, 6]);
  assert.equal(env.none('people').hidden, true);
  assert.ok(!env.words('people').some((w) => w.startsWith(DANGEROUS)));
});

test('pressing a reason shows only its items, and All or the reason again shows them all; the counts stay full', async () => {
  const env = await load();
  env.rows.people.click();
  const buttonsBefore = env.buttons('people').slice();
  const pressed = env.buttons('people')[3];
  pressed.focus();
  env.press('people', 'false');
  deq(env.pressed('people'), ['false']);
  deq(env.ids('people'), [3, 4, 6], 'the report flags hid (4) is filtered by its flags like the rest');
  assert.equal(env.doc.byId['mod-count-people'].textContent, '(4)', 'the heading keeps the full total');
  assert.equal(env.doc.byId['mod-menu-count-people'].textContent, ', 4', 'and the menu too');
  assert.equal(env.doc.activeElement, pressed, 'the pressed button keeps focus');
  env.buttons('people').forEach((b, i) => assert.equal(b, buttonsBefore[i], 'a press keeps the buttons; only their state changes'));
  assert.equal(env.none('people').hidden, true);

  env.press('people', 'false');
  deq(env.pressed('people'), [''], 'the pressed reason again goes back to All');
  deq(env.ids('people'), [3, 4, 5, 6]);

  env.press('people', 'spam');
  deq(env.pressed('people'), ['spam'], 'one choice at a time');
  deq(env.ids('people'), [3]);
  env.press('people', 'other');
  deq(env.pressed('people'), ['other']);
  deq(env.ids('people'), [6]);
  env.press('people', '');
  deq(env.pressed('people'), ['']);
  deq(env.ids('people'), [3, 4, 5, 6]);
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people', 'the address carries no filter');
});

test('an item opened under a filter counts its place in the filtered list, and Keep opens the next item of that reason', async () => {
  const env = await load();
  env.rows.people.click();
  env.press('people', 'false');
  env.doc.byId['mod-list-people'].children[0].querySelector('a[data-mod-item]').click();
  assert.equal(env.location.search, '?part=people&item=3');
  assert.equal(env.place(), '1 of 3');
  keep(env);
  env.answer('/api/moderation/reports/3/keep', 200, { report: FLAGGED[0] });
  await flush();
  assert.equal(env.location.search, '?part=people&item=4', 'the next False report, not report 5');
  assert.equal(env.place(), '1 of 2');
  deq(env.pressed('people'), ['false'], 'the choice survives the decision');
  deq(env.words('people'), ['All', ABUSIVE + ', 1', FALSE + ', 2', OTHER + ', 1'], 'the counts follow the list');
  deq(env.ids('people'), [4, 6]);
  assert.equal(env.doc.byId['mod-count-people'].textContent, '(3)');
});

test('after the last item of the picked reason is decided the filter falls back to All and the list opens', async () => {
  const env = await load();
  env.rows.people.click();
  env.press('people', 'spam');
  env.doc.byId['mod-list-people'].children[0].querySelector('a[data-mod-item]').click();
  assert.equal(env.location.search, '?part=people&item=3');
  assert.equal(env.place(), '1 of 1');
  keep(env);
  env.answer('/api/moderation/reports/3/keep', 200, { report: FLAGGED[0] });
  await flush();
  assert.equal(env.view(), 'part', 'no item of another reason opens');
  assert.equal(env.location.search, '?part=people');
  deq(env.pressed('people'), ['']);
  deq(env.words('people'), ['All', ABUSIVE + ', 1', FALSE + ', 2', OTHER + ', 1'], 'Spam is no longer offered');
  deq(env.ids('people'), [4, 5, 6]);
});

test('the choice survives Refresh lists, and falls back to All when no loaded item carries it', async () => {
  const env = await load();
  env.rows.people.click();
  env.press('people', 'false');
  env.doc.byId['mod-refresh'].click();
  await env.lists(QUEUE, COMMENTS);
  deq(env.pressed('people'), ['false']);
  deq(env.ids('people'), [3, 4, 6]);

  // A newer list where report 7 carries False too: the count follows.
  const more = { ...QUEUE, flagged: [...FLAGGED, report(7, [fr('false', FALSE, 1)])], counts: { ...QUEUE.counts, flagged: 5 } };
  env.doc.byId['mod-refresh'].click();
  await env.lists(more, COMMENTS);
  deq(env.pressed('people'), ['false']);
  deq(env.ids('people'), [3, 4, 6, 7]);
  assert.equal(env.words('people')[3], FALSE + ', 4');

  // Then nobody's False flag is open any more.
  const noFalse = { ...QUEUE, flagged: [report(5, [fr('abusive', ABUSIVE, 1)]), report(8, [fr('dangerous', DANGEROUS, 2)])], counts: { ...QUEUE.counts, flagged: 2 } };
  env.doc.byId['mod-refresh'].click();
  await env.lists(noFalse, COMMENTS);
  deq(env.pressed('people'), [''], 'the choice falls back to All');
  deq(env.words('people'), ['All', ABUSIVE + ', 1', DANGEROUS + ', 1']);
  deq(env.ids('people'), [5, 8]);
  assert.equal(env.none('people').hidden, true);
});

test('Flagged comments filters the same way, counting only flagged comments, and Keep moves to the next of that reason', async () => {
  const env = await load();
  env.rows.comments.click();
  assert.equal(env.row('comments').hidden, false);
  deq(env.words('comments'), ['All', SPAM + ', 1', ABUSIVE + ', 2'], 'comment 32 has no flag, so it adds no reason');
  deq(env.pressed('comments'), ['']);
  deq(env.ids('comments'), [31, 32, 33]);
  env.press('comments', 'abusive');
  deq(env.ids('comments'), [31, 33], 'the comment only the word check put here is not shown');
  assert.equal(env.doc.byId['mod-count-comments'].textContent, '(3)', 'the heading keeps the full total');
  assert.equal(env.doc.byId['mod-menu-count-comments'].textContent, ', 3');
  env.press('comments', 'spam');
  deq(env.ids('comments'), [33]);
  env.press('comments', '');
  deq(env.ids('comments'), [31, 32, 33]);

  env.press('comments', 'abusive');
  env.doc.byId['mod-list-comments'].children[0].querySelector('a[data-mod-item]').click();
  assert.equal(env.location.search, '?part=comments&item=31');
  assert.equal(env.place(), '1 of 2');
  keep(env);
  env.answer('/api/moderation/comments/31/keep', 200, {});
  await flush();
  assert.equal(env.location.search, '?part=comments&item=33', 'the next Abusive comment, not comment 32');
  deq(env.pressed('comments'), ['abusive']);
  deq(env.words('comments'), ['All', SPAM + ', 1', ABUSIVE + ', 1']);
  // The filters of the two parts are apart.
  env.rows.people.click();
  deq(env.pressed('people'), ['']);
});

test('the map of a part shows the items its filter shows, and the row stays above it', async () => {
  const env = await load();
  env.rows.people.click();
  env.toggles.people.click();
  assert.equal(env.holder.hidden, false);
  deq(env.lastShow().pins.map((p) => p.id), [3, 4, 5, 6]);
  assert.equal(env.row('people').hidden, false, 'the row stays while the map shows');
  env.press('people', 'false');
  deq(env.lastShow().pins.map((p) => p.id), [3, 4, 6]);
  assert.equal(env.lastShow().key, 'people:3,4,6', 'a new set, so the map fits it');
  assert.equal(env.location.search, '?part=people&show=map');
  env.lastShow().onOpen(6);
  assert.equal(env.location.search, '?part=people&show=map&item=6');
  assert.equal(env.place(), '3 of 3');
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.holder.hidden, false);
  deq(env.lastShow().pins.map((p) => p.id), [3, 4, 6], 'Back lands on the same filtered map');
  env.press('people', '');
  deq(env.lastShow().pins.map((p) => p.id), [3, 4, 5, 6]);

  env.rows.comments.click();
  env.toggles.comments.click();
  deq(env.lastShow().pins.map((p) => [p.id, p.count]), [[31, 1], [32, 1], [33, 1]]);
  env.press('comments', 'abusive');
  deq(env.lastShow().pins.map((p) => [p.id, p.count]), [[31, 1], [33, 1]], 'one pin per report of the filtered comments');
});

test('a list with no flagged item shows no row, and unknown or empty reasons are never offered', async () => {
  const queue = {
    ...QUEUE,
    flagged: [report(5, [fr('rude', 'Rude', 3), fr('spam', SPAM, 0), fr('false', '', 2)])],
    counts: { ...QUEUE.counts, flagged: 1 }
  };
  const env = await load({ queue, comments: [COMMENTS[1]] });
  env.rows.people.click();
  assert.equal(env.row('people').hidden, true);
  assert.equal(env.buttons('people').length, 0);
  deq(env.ids('people'), [5]);
  env.rows.comments.click();
  assert.equal(env.row('comments').hidden, true, 'a comment only the word check put here is no flag');
  assert.equal(env.buttons('comments').length, 0);
  deq(env.ids('comments'), [32]);

  const empty = await load({ queue: { ...QUEUE, flagged: [], counts: { ...QUEUE.counts, flagged: 0 } }, comments: [] });
  empty.rows.people.click();
  assert.equal(empty.row('people').hidden, true);
  assert.equal(empty.doc.byId['mod-empty-people'].hidden, false, 'the empty line of the list is unchanged');
  assert.equal(empty.none('people').hidden, true);
});

test('Forward to an item the filter hides opens it with the filter back on All', async () => {
  const env = await load();
  env.rows.people.click();
  env.doc.byId['mod-list-people'].children[2].querySelector('a[data-mod-item]').click();
  assert.equal(env.location.search, '?part=people&item=5');
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.location.search, '?part=people');
  env.press('people', 'false');
  deq(env.ids('people'), [3, 4, 6]);
  env.history.forward();
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=people&item=5', 'the item opens, not the gone line');
  assert.equal(env.place(), '3 of 4');
  deq(env.pressed('people'), ['']);
  deq(env.ids('people'), [3, 4, 5, 6]);
});

test('a page without the filter rows works as before', async () => {
  const env = await load({ noFilter: true });
  env.rows.people.click();
  assert.equal(env.view(), 'part');
  deq(env.ids('people'), [3, 4, 5, 6]);
  env.rows.comments.click();
  deq(env.ids('comments'), [31, 32, 33]);
});
