// moderate_history_test.mjs runs the real web/static/js/moderate.js in a Node
// sandbox against a fake page and checks the History part of quick 261127-kn7
// (owner 2026-11-27): the menu row, the day controls, one card per decision,
// the item view that can change a decision, and the address with reload, Back
// and Forward. Its harness is the one of moderate_message_test.mjs with the
// History view. Run it with: node --test web/moderate_history_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'moderate.js'), 'utf8');

// One selector of the forms moderate.js uses: tag, #id, .class, [attr],
// [attr="v"] and the :not([hidden]) suffix.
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
    this.classList = {
      add: (c) => classes.add(c),
      remove: (c) => classes.delete(c),
      contains: (c) => classes.has(c),
    };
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
  // shown is true when neither this element nor a parent is hidden.
  get shown() {
    for (let el = this; el; el = el.parentNode) { if (el.hidden) { return false; } }
    return true;
  }
}

const flush = async () => { for (let i = 0; i < 40; i += 1) { await Promise.resolve(); } };

// Quick 261130-vb9 (owner 2026-11-30: "if you're like even accepting it,
// you'll see that pop up"): Keep, Restore, Keep removed and Keep comment open
// the decision box; decide types the words, if any, and presses its button.
function decide(env, words) {
  assert.equal(env.dbox.open, true, 'the decision box is open');
  if (typeof words === 'string') {
    env.dinput.value = words;
  }
  env.dgo.click();
}

function report(id, over = {}) {
  return {
    id, category: 'flood', severity: 'critical', description: 'Water on the road ' + id,
    created_at: '2026-11-25T10:00:00Z', expires_at: '2026-11-25T18:00:00Z', serious: true,
    moderation: 'clear', view: 'active', visibility_word: 'Showing to everyone',
    flags: { total: 5, reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 1 }, { reason: 'false', label: 'False or a hoax', count: 4 }], notes: [] },
    ...over
  };
}

// Amended 2026-11-27 (owner, quick 261127-kn7): the owner's names.
const PARTS = [
  ['people', 'people', 'Flagged reports'], ['check', 'auto', 'Flagged by word check'], ['comments', 'comments', 'Flagged comments'],
  ['asks', 'asks', 'Review'], ['pending', 'pending', 'Not checked yet'], ['removed', 'removed', 'Removed'], ['history', 'history', 'History'],
  ['find', 'find', 'Find a report'], ['ratings', 'ratings', 'Ratings'],
];

const QUEUE = {
  asks: [],
  review: [report(21, { scores: { harassment: 0.41, violence: 0.2 } })],
  flagged: [report(3), report(4, { moderation: 'review', view: 'none', visibility_word: undefined }), report(5)],
  pending: [],
  removed: [report(9, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', decided_action: 'remove', decided_by: 'Asha' })],
  counts: { asks: 0, review: 1, flagged: 3, pending: 0, removed: 1 }
};
const COMMENTS = [
  { id: 31, report_id: 3, category: 'flood', words: 'Not true any more', at: '2026-11-25T10:00:00Z', reasons: ['Flagged by people'], flag_reasons: ['Spam or gibberish'], flags: 2, held: false },
  { id: 32, report_id: 3, category: 'flood', words: 'Second comment', at: '2026-11-25T10:00:00Z', reasons: ['Near the line'], flag_reasons: [], flags: 0, held: true },
];

// load builds the whole page (the menu, a view per part, the item view and
// the Why remove? box), sets the address to search, evaluates moderate.js and
// answers the queue and the comments reads. laptop makes the width query
// match.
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
  root.setAttribute('data-mod-view', 'menu');
  doc.root = root;
  const h1 = make('h1', '', root);
  make('button', 'mod-refresh', root);
  make('p', 'mod-refresh-error', root).hidden = true;
  const menu = make('nav', 'mod-menu', root);
  const rows = {};
  PARTS.forEach(([part, , label], i) => {
    const row = make('a', '', menu);
    row.className = 'mod-menu__row';
    row.setAttribute('href', '?part=' + part);
    row.setAttribute('data-mod-part', part);
    const name = make('span', '', row);
    name.className = 'mod-menu__label';
    name.own = label;
    if (i < 6) { make('span', 'mod-menu-count-' + part, row).hidden = true; }
    rows[part] = row;
  });
  const views = {};
  PARTS.forEach(([part, slug]) => {
    const view = make('div', '', root);
    view.setAttribute('data-mod-view-part', part);
    view.hidden = true;
    const section = make('section', '', view);
    section.className = 'mod-section';
    const head = make('div', '', section);
    const backBtn = make('button', '', head);
    backBtn.setAttribute('data-mod-back', '');
    make('h2', 'mod-h-' + slug, head);
    const body = make('div', '', section);
    if (part === 'find') {
      make('form', 'mod-find-form', body);
      make('input', 'mod-find', body);
      make('div', 'mod-find-result', body);
    } else if (part === 'history') {
      make('input', 'mod-history-day', body);
      make('button', 'mod-history-prev', body);
      make('button', 'mod-history-next', body);
      make('p', 'mod-history-error', body).hidden = true;
      make('span', 'mod-count-history', doc.byId['mod-h-history']);
      make('ol', 'mod-list-history', body);
      make('p', 'mod-empty-history', body).hidden = true;
    } else if (part === 'ratings') {
      make('form', 'mod-ratings-form', body);
      make('input', 'mod-ratings-name', body);
      make('p', 'mod-ratings-error', body).hidden = true;
      make('div', 'mod-ratings-status', body);
      make('ol', 'mod-ratings-list', body);
    } else {
      make('span', 'mod-count-' + slug, doc.byId['mod-h-' + slug]);
      make('ol', 'mod-list-' + slug, body);
      make('p', 'mod-empty-' + slug, body).hidden = true;
    }
    views[part] = { view, back: backBtn, heading: doc.byId['mod-h-' + slug] };
  });
  const itemView = make('div', 'mod-item-view', root);
  itemView.hidden = true;
  const itemBack = make('button', '', itemView);
  itemBack.setAttribute('data-mod-back', '');
  // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name has its own slot in the top row.
  make('div', 'mod-item-name', itemView);
  make('p', 'mod-item-place', itemView);
  make('div', 'mod-item', itemView);
  const ratingsBox = make('dialog', 'mod-ratings-confirm', root);
  make('h2', 'mod-ratings-confirm-title', ratingsBox);
  make('p', 'mod-ratings-confirm-error', ratingsBox);
  make('button', 'mod-ratings-confirm-cancel', ratingsBox);
  make('button', 'mod-ratings-confirm-go', ratingsBox);
  const box = make('dialog', 'mod-remove-confirm', root);
  make('h2', 'mod-remove-title', box);
  const group = make('div', 'mod-remove-reasons', box);
  const reasons = ['spam', 'abusive', 'false', 'dangerous', 'other'].map((slug) => {
    const b = make('button', '', group);
    b.setAttribute('data-mod-reason', slug);
    return b;
  });
  // Quick 261127-kn7: the box's message field and error line, as the template.
  const boxField = make('div', '', box);
  boxField.className = 'mod-message';
  const boxInput = make('textarea', 'mod-remove-message', boxField);
  boxInput.setAttribute('data-mod-message', '');
  make('p', 'mod-remove-message-counter', boxField).hidden = true;
  make('p', 'mod-remove-message-status', boxField);
  make('p', 'mod-remove-error', box).hidden = true;
  make('button', 'mod-remove-cancel', box).setAttribute('data-mod-remove-box', 'cancel');
  const go = make('button', 'mod-remove-go', box);
  go.setAttribute('data-mod-remove-box', 'go');

  // Quick 261130-vb9 (owner 2026-11-30): the decision box, as the template.
  const dbox = make('dialog', 'mod-decide-confirm', root);
  const dtitle = make('h2', 'mod-decide-title', dbox);
  const dfield = make('div', '', dbox);
  dfield.className = 'mod-message';
  const dinput = make('textarea', 'mod-decide-message', dfield);
  dinput.setAttribute('data-mod-message', '');
  make('p', 'mod-decide-message-counter', dfield).hidden = true;
  make('p', 'mod-decide-message-status', dfield);
  const derror = make('p', 'mod-decide-error', dbox);
  derror.hidden = true;
  const dcancel = make('button', 'mod-decide-cancel', dbox);
  dcancel.setAttribute('data-mod-decide-box', 'cancel');
  const dgo = make('button', 'mod-decide-go', dbox);
  dgo.setAttribute('data-mod-decide-box', 'go');

  const fetches = [];
  const toasts = [];
  const Pinalert = {
    setText(el, text) { el.own = String(text); },
    requestTimeout() { return { signal: undefined, expired: new Promise(() => {}), clear() {} }; },
    relativeTime() { return '2 hours ago'; },
    writtenLine() { return ''; },
    showToast(t) { toasts.push(t); },
    CATEGORY_LABELS: { flood: 'Flood' },
    SEVERITY_WORDS: { low: 'Low', medium: 'Medium', critical: 'Critical' },
    categoryLabel(c) { return c === 'flood' ? 'Flood' : 'Other'; },
    iconClass(c) { return 'icon-glyph icon-glyph--' + (c === 'flood' ? 'flood' : 'other'); },
  };
  const PinalertTrust = {
    createSeverityLabel() { return new FakeEl(doc, 'span'); },
    updateSeverityLabel() {},
  };
  const sandbox = {
    document: doc, Pinalert, PinalertTrust,
    fetch: (target, init) => new Promise((resolve, reject) => { fetches.push({ url: target, init, resolve, reject }); }),
    JSON, Promise, Array, Object, String, Number, Math, Date, isFinite, encodeURIComponent, URLSearchParams,
  };
  sandbox.window = sandbox;
  // The address and the history, as a browser keeps them: push and replace
  // write the query string, back and forward move one entry and fire popstate.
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
    get length() { return entries.length; },
    pushState(s, _t, u) { entries.splice(at + 1); setUrl(u); entries.push({ state: structuredClone(s), search: location.search }); at += 1; },
    replaceState(s, _t, u) { setUrl(u); entries[at] = { state: structuredClone(s), search: location.search }; },
    back() { if (at > 0) { at -= 1; pop(); } else { history.left = true; } },
    forward() { if (at < entries.length - 1) { at += 1; pop(); } },
  };
  sandbox.location = location;
  sandbox.history = history;
  sandbox.scrollY = 0;
  const scrolls = [];
  sandbox.scrollTo = (x, y) => { scrolls.push(y); sandbox.scrollY = y; };
  sandbox.addEventListener = (type, fn) => { if (type === 'popstate') { popHandlers.push(fn); } };
  sandbox.matchMedia = () => ({ matches: !!opts.laptop, addEventListener() {} });
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox);

  const answer = (i, status, body) => fetches[i].resolve({ ok: status >= 200 && status < 300, status, json: async () => structuredClone(body) });
  const env = { dbox, dtitle, dinput, dgo, dcancel, derror, doc, root, h1, rows, views, itemView, box, boxInput, reasons, go, fetches, answer, toasts, history, location, scrolls, sandbox };
  env.view = () => root.getAttribute('data-mod-view');
  env.item = () => doc.byId['mod-item'].children[0];
  env.cards = (slug) => doc.byId['mod-list-' + slug].children;
  env.card = (slug, i = 0) => env.cards(slug)[i].querySelector('a[data-mod-item]');
  env.entries = () => entries.map((e) => e.search);
  // A reload on a found report looks it up before the lists are read, so the
  // two reads of the lists are found by their address.
  const queueAt = fetches.findIndex((f) => f.url === '/api/moderation/queue');
  assert.ok(queueAt >= 0, 'the lists are read on load');
  if (opts.hold) {
    return env;
  }
  answer(queueAt, 200, opts.queue || QUEUE);
  await flush();
  const commentsAt = fetches.findIndex((f) => f.url === '/api/moderation/comments');
  assert.ok(commentsAt >= 0, 'the comments are read after the queue');
  answer(commentsAt, 200, { comments: opts.comments || COMMENTS });
  await flush();
  return env;
}


const button = (row, action) => row.querySelector('button[data-mod-action="' + action + '"]');
const at = (env, url) => { for (let i = env.fetches.length - 1; i >= 0; i -= 1) { if (env.fetches[i].url === url) { return i; } } return -1; };
const bodyOf = (f) => (f.init.body === undefined ? undefined : JSON.parse(f.init.body));

function decision(key, over = {}) {
  return {
    key, item: 'report', item_id: 3, report_id: 3, category: 'flood', severity: 'low', words: 'Water on the road',
    item_at: '2026-11-27T04:00:00Z', state: 'clear', action: 'keep', at: '2026-11-27T05:00:00Z', item_last_action_id: 9, ...over
  };
}
const DAY = {
  day: '2026-11-27', today: '2026-11-27', first_day: '2026-11-20', count: 3,
  decisions: [
    decision(22, { action: 'remove', reason: 'false', decided_by: 'Asha', message: 'Say <b>which</b> road.', message_screen: 'borderline' }),
    decision(18, { action: 'keep', decided_by: 'Ravi' }),
    decision(11, { item: 'comment', item_id: 31, words: 'Kind words', action: 'keep', item_last_action_id: 5 }),
  ],
};

async function openHistory(answer = DAY, opts = {}) {
  const env = await load(opts);
  env.rows.history.click();
  const i = at(env, '/api/moderation/history');
  assert.ok(i >= 0, 'opening History reads today');
  env.answer(i, 200, answer);
  await flush();
  return env;
}

test('kn7: the History menu row comes after Removed and has no count', async () => {
  const env = await load();
  const rows = env.doc.byId['mod-menu'].children.map((r) => r.getAttribute('data-mod-part'));
  assert.equal(rows[rows.indexOf('removed') + 1], 'history');
  assert.equal(env.doc.byId['mod-menu-count-history'], undefined);
});

test('kn7: History opens on today with one card per decision, the day controls and the address', async () => {
  const env = await openHistory();
  assert.equal(env.location.search, '?part=history&day=2026-11-27');
  const cards = env.cards('history');
  assert.equal(cards.length, 3, 'two decisions on one item are two cards');
  const first = env.card('history', 0);
  assert.equal(first.getAttribute('data-mod-item'), '22');
  assert.equal(first.querySelector('.mod-card__text').textContent, 'Water on the road');
  assert.equal(first.querySelector('.mod-card__signal').textContent, 'Removed by Asha · False');
  assert.equal(first.querySelector('.mod-card__message').textContent, 'Message: Say <b>which</b> road.');
  assert.equal(first.querySelector('.mod-card__message').children.length, 0, 'server words are text');
  assert.equal(first.querySelector('.mod-card__mark').textContent, 'Near the line');
  assert.equal(env.card('history', 2).querySelector('.mod-card__meta').textContent.startsWith('Comment · Flood report 3'), true);
  assert.equal(cards[0].querySelectorAll('button').length, 0, 'a card holds no button');
  assert.equal(env.doc.byId['mod-count-history'].textContent, '(3)');
  const input = env.doc.byId['mod-history-day'];
  assert.equal(input.value, '2026-11-27');
  assert.equal(input.getAttribute('min'), '2026-11-20');
  assert.equal(input.getAttribute('max'), '2026-11-27');
  assert.equal(env.doc.byId['mod-history-next'].getAttribute('aria-disabled'), 'true', 'Next day is off on today');
  assert.equal(env.doc.byId['mod-history-prev'].getAttribute('aria-disabled'), null);
});

test('kn7: Previous day reads the day before and replaces the address; a bad date box value is put back', async () => {
  const env = await openHistory();
  const length = env.history.length;
  env.doc.byId['mod-history-prev'].click();
  const i = at(env, '/api/moderation/history?day=2026-11-26');
  assert.ok(i >= 0);
  env.answer(i, 200, { ...DAY, day: '2026-11-26', count: 0, decisions: [] });
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-26');
  assert.equal(env.history.length, length, 'a day change adds no Back step');
  assert.equal(env.doc.byId['mod-empty-history'].hidden, false);
  const input = env.doc.byId['mod-history-day'];
  const before = env.fetches.length;
  input.value = '2026-11-01';
  input.fire('change');
  assert.equal(env.fetches.length, before, 'a day before the first one reads nothing');
  assert.equal(input.value, '2026-11-26', 'and the box is put back');
  input.value = '';
  input.fire('change');
  assert.equal(input.value, '2026-11-26');
  input.value = '2026-11-21';
  input.fire('change');
  assert.ok(at(env, '/api/moderation/history?day=2026-11-21') >= 0, 'a whole day in range opens');
});

// Quick 261127-kn7 review: a browser fires change on every date part typed,
// so while the box has focus a half typed value is left alone, only the last
// read counts, and leaving the box puts it right.
test('kn7 review: typing in the date box part by part keeps the typing, and the last day typed wins', async () => {
  const env = await openHistory();
  const input = env.doc.byId['mod-history-day'];
  input.focus();
  const before = env.fetches.length;
  for (const partial of ['0002-11-27', '0020-11-27', '0202-11-27', '']) {
    input.value = partial;
    input.fire('change');
    assert.equal(input.value, partial, 'a half typed value stays while the box has focus');
  }
  assert.equal(env.fetches.length, before, 'a half typed value reads nothing');

  input.value = '2026-11-21';
  input.fire('change');
  input.value = '2026-11-25';
  input.fire('change');
  const first = at(env, '/api/moderation/history?day=2026-11-21');
  const last = at(env, '/api/moderation/history?day=2026-11-25');
  assert.ok(first >= 0 && last > first);
  env.answer(last, 200, { ...DAY, day: '2026-11-25', count: 1, decisions: [decision(7)] });
  await flush();
  env.answer(first, 200, { ...DAY, day: '2026-11-21', count: 2, decisions: [decision(5), decision(4)] });
  await flush();
  assert.equal(env.cards('history').length, 1, 'the earlier answer, landing last, is dropped');
  assert.equal(env.location.search, '?part=history&day=2026-11-25');
  assert.equal(input.value, '2026-11-25');

  input.value = '2026-11';
  input.fire('change');
  assert.equal(input.value, '2026-11');
  env.doc.activeElement = null;
  input.fire('blur');
  assert.equal(input.value, '2026-11-25', 'leaving the box puts the day shown back');

  // A whole day still in the box when it loses focus opens, whichever of
  // change and blur a browser fires first.
  input.focus();
  input.value = '2026-11-23';
  env.doc.activeElement = null;
  input.fire('blur');
  assert.ok(at(env, '/api/moderation/history?day=2026-11-23') >= 0);
});

test('kn7 review: two quick taps on Previous day ask for two days back, and only the last answer is drawn', async () => {
  const env = await openHistory();
  env.doc.byId['mod-history-prev'].click();
  env.doc.byId['mod-history-prev'].click();
  const one = at(env, '/api/moderation/history?day=2026-11-26');
  const two = at(env, '/api/moderation/history?day=2026-11-25');
  assert.ok(one >= 0 && two > one, 'the second tap steps from the day asked for');
  assert.equal(env.doc.byId['mod-history-day'].value, '2026-11-25', 'the box shows the day asked for');
  env.answer(two, 200, { ...DAY, day: '2026-11-25', count: 0, decisions: [] });
  await flush();
  env.answer(one, 200, { ...DAY, day: '2026-11-26', count: 1, decisions: [decision(7)] });
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-25');
  assert.equal(env.cards('history').length, 0);
  assert.equal(env.doc.byId['mod-empty-history'].hidden, false);
});

test('kn7 review: Forward to an item while History is read again opens the item, with its place right', async () => {
  const env = await openHistory();
  env.card('history', 1).click();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3, { last_action_id: 18 }), lists: [] });
  await flush();
  assert.equal(env.doc.byId['mod-item-place'].textContent, '2 of 3');
  const item = env.item();
  button(item, 'remove').click();
  env.reasons[0].click();
  env.go.click();
  env.answer(env.fetches.length - 1, 200, { report: report(3, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', last_action_id: 30 }) });
  await flush();
  const reread = at(env, '/api/moderation/history?day=2026-11-27');
  // Back and Forward before the read lands.
  env.history.back();
  await flush();
  assert.equal(env.view(), 'part');
  env.history.forward();
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-27&item=18');
  const more = { ...DAY, count: 4, decisions: [decision(30, { action: 'remove', reason: 'spam' }), ...DAY.decisions] };
  env.answer(reread, 200, more);
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-27&item=18', 'the item stays in the address');
  assert.equal(env.view(), 'item', 'and opens');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '3 of 4');

  // A decision from the item, read again, puts the place right without a
  // new draw: the words typed stay. Amended 2026-11-30 (owner, quick
  // 261130-vb9): the words are typed in the decision box that Restore opens,
  // which the read again leaves open with its words.
  const env2 = await openHistory();
  env2.card('history', 1).click();
  env2.answer(at(env2, '/api/moderation/reports/3'), 200, { report: report(3, { last_action_id: 18 }), lists: [] });
  await flush();
  button(env2.item(), 'remove').click();
  env2.reasons[0].click();
  env2.go.click();
  env2.answer(env2.fetches.length - 1, 200, { report: report(3, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', last_action_id: 30 }) });
  await flush();
  assert.equal(env2.item().querySelector('textarea[data-mod-message]'), null, 'no field on the item');
  button(env2.item(), 'restore').click();
  env2.dinput.value = 'Back up soon.';
  env2.answer(at(env2, '/api/moderation/history?day=2026-11-27'), 200, more);
  await flush();
  assert.equal(env2.doc.byId['mod-item-place'].textContent, '3 of 4');
  assert.equal(env2.dbox.open, true);
  assert.equal(env2.dinput.value, 'Back up soon.');
});

test('kn7 review: a decision made elsewhere makes a History report card read Find again', async () => {
  const env = await openHistory();
  env.card('history', 1).click();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3, { last_action_id: 18 }), lists: ['flagged'] });
  await flush();
  env.history.back();
  await flush();
  // Report 3 is removed from Flagged by people.
  env.rows.people.click();
  await flush();
  env.card('people', 0).click();
  await flush();
  button(env.item(), 'remove').click();
  env.reasons[0].click();
  env.go.click();
  env.answer(env.fetches.length - 1, 200, { report: report(3, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', last_action_id: 30 }) });
  await flush();
  env.rows.history.click();
  env.answer(at(env, '/api/moderation/history?day=2026-11-27'), 200, DAY);
  await flush();
  const finds = env.fetches.filter((f) => f.url === '/api/moderation/reports/3').length;
  env.card('history', 1).click();
  assert.equal(env.fetches.filter((f) => f.url === '/api/moderation/reports/3').length, finds + 1, 'Find is read again');
});

test('kn7: a failed read keeps the shown day and says so; the cap line shows at 100', async () => {
  const env = await openHistory();
  env.doc.byId['mod-history-prev'].click();
  env.answer(at(env, '/api/moderation/history?day=2026-11-26'), 500, {});
  await flush();
  assert.equal(env.cards('history').length, 3);
  assert.equal(env.doc.byId['mod-history-error'].hidden, false);
  assert.equal(env.doc.byId['mod-history-error'].textContent, "Couldn't load this day. Try again.");
  assert.equal(env.doc.byId['mod-history-day'].value, '2026-11-27');
  assert.equal(env.location.search, '?part=history&day=2026-11-27');

  const many = { ...DAY, count: 150, decisions: Array.from({ length: 100 }, (_, n) => decision(1000 - n)) };
  const capped = await openHistory(many);
  assert.equal(capped.doc.byId['mod-count-history'].textContent, '(150)');
  const cap = capped.doc.byId['mod-list-history'].nextElementSibling;
  assert.equal(cap.textContent, 'Showing the first 100.');
});

test('kn7: a future address day reads today and puts the address right', async () => {
  const env = await load({ search: '?part=history&day=2099-01-01' });
  const i = at(env, '/api/moderation/history?day=2099-01-01');
  assert.ok(i >= 0);
  env.answer(i, 400, { error: { field: 'day', message: 'Pick a day up to today.' } });
  await flush();
  env.answer(at(env, '/api/moderation/history'), 200, DAY);
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-27');
});

test('kn7: a report card reads Find, pushes the item, and Remove there sends the message and the Find decision id', async () => {
  const env = await openHistory();
  env.card('history', 1).click();
  const find = at(env, '/api/moderation/reports/3');
  assert.ok(find >= 0, 'the report is read first');
  env.card('history', 1).click();
  assert.equal(env.fetches.filter((f) => f.url === '/api/moderation/reports/3').length, 1, 'a second tap waits');
  env.answer(find, 200, { report: report(3, { last_action_id: 18 }), lists: ['flagged'] });
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-27&item=18');
  const item = env.item();
  // Amended 2026-12-01 (owner, quick 261201-mbu: "can we move that view on
  // the map to somewhere up?"): View on the map sits in the lead, right under
  // the words and before who, so above the facts and the History decision.
  const lead = item.children[0];
  assert.equal(lead.children[0].className, 'mod-row__text');
  assert.equal(lead.children[1].className, 'mod-row__link', 'the link follows the words');
  assert.equal(item.children.filter((c) => c.className.split(' ')[0] === 'mod-row__link').length, 0, 'not after the facts');
  const mapLink = item.querySelector('a.mod-row__link');
  assert.equal(mapLink.getAttribute('href'), '/?report=3&list=history');
  assert.equal(mapLink.textContent, 'View on the map');
  assert.equal(item.querySelector('.mod-history__line').textContent.startsWith('Kept by Ravi · '), true);
  assert.equal(button(item, 'keep'), null, 'never Keep here');
  assert.equal(button(item, 'keep-removed'), null);
  assert.ok(button(item, 'remove'));
  // Amended 2026-11-30 (owner, quick 261130-vb9): no field on the item; the
  // words are typed in the Why remove? box.
  assert.equal(item.querySelector('textarea[data-mod-message]'), null);
  button(item, 'remove').click();
  env.boxInput.value = 'Taking it down.';
  env.reasons[0].click();
  env.go.click();
  const sent = env.fetches[env.fetches.length - 1];
  assert.equal(sent.url, '/api/moderation/reports/3/remove');
  assert.deepEqual(bodyOf(sent), { reason: 'spam', seen_action: 18, message: 'Taking it down.' });
  env.answer(env.fetches.length - 1, 200, { report: report(3, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', last_action_id: 30 }) });
  await flush();
  assert.ok(button(env.item(), 'restore'), 'a report just removed offers Restore');
  assert.equal(button(env.item(), 'remove'), null);
  assert.ok(at(env, '/api/moderation/history?day=2026-11-27') >= 0, 'History is read again');

  env.history.back();
  await flush();
  assert.equal(env.location.search, '?part=history&day=2026-11-27');
  assert.equal(env.view(), 'part');
});

// Amended 2026-11-30 (owner, quick 261130-vb9: "but these complaints doesnt
// let me see the main report"): a comment card reads its report through Find
// first, and opens whatever the answer (here a 404, so no report block).
test('kn7: a comment card opens after the read of its report; a kept comment offers Remove comment, a deleted one none', async () => {
  const env = await openHistory({ ...DAY, decisions: [...DAY.decisions, decision(13, { item: 'comment', item_id: 32, words: '', state: 'deleted', action: 'remove' })] });
  env.card('history', 2).click();
  const read = at(env, '/api/moderation/reports/3');
  assert.ok(read >= 0, 'the report is read');
  env.answer(read, 404, { error: 'not found' });
  await flush();
  const before = env.fetches.length;
  const item = env.item();
  assert.equal(item.querySelector('.mod-row__on-report'), null, 'no report block after a 404');
  assert.equal(item.querySelector('button[data-mod-comment-action="keep"]'), null);
  const remove = item.querySelector('button[data-mod-comment-action="remove"]');
  assert.ok(remove);
  assert.equal(item.querySelector('textarea[data-mod-message]'), null, 'no field on the item');
  // Amended 2026-11-27 (owner, quick 261127-qub): Remove comment opens the Why
  // remove? box and sends nothing; its Remove sends the reason with the item's
  // seen_action and words. Amended 2026-11-30 (owner, quick 261130-vb9): the
  // box opens empty and the words are typed there.
  remove.click();
  assert.equal(env.fetches.length, before, 'Remove comment alone sends nothing');
  assert.equal(env.box.open, true);
  assert.equal(env.boxInput.value, '');
  env.boxInput.value = 'Please be kind.';
  env.reasons[1].click();
  env.go.click();
  const sent = env.fetches[env.fetches.length - 1];
  assert.equal(sent.url, '/api/moderation/comments/31/remove');
  assert.deepEqual(bodyOf(sent), { seen_action: 5, reason: 'abusive', message: 'Please be kind.' });
  env.answer(env.fetches.length - 1, 200, { id: 31, action: 'remove' });
  await flush();
  assert.equal(env.box.open, false, 'a 200 closes the box');
  assert.equal(env.item().querySelector('button[data-mod-comment-action="remove"]'), null, 'a comment just removed has no button');

  env.history.back();
  await flush();
  env.card('history', 3).click();
  env.answer(env.fetches.length - 1, 404, { error: 'not found' });
  await flush();
  assert.equal(env.item().querySelector('.mod-row__text').textContent, 'Comment deleted');
  assert.equal(env.item().querySelectorAll('button').length, 0);
});

// Quick 261127-qub (owner 2026-11-27): a comment Remove carries its reason,
// shown on its card line and under Why it was removed on its item, as a
// report Remove's is.
test('qub: a comment Remove shows its reason on the card and under Why it was removed', async () => {
  const env = await openHistory({ ...DAY, count: 1, decisions: [decision(15, { item: 'comment', item_id: 32, words: 'Rude words', state: 'removed', action: 'remove', reason: 'abusive', decided_by: 'Asha' })] });
  const card = env.card('history', 0);
  assert.equal(card.querySelector('.mod-card__signal').textContent, 'Removed by Asha · Abusive');
  card.click();
  // Amended 2026-11-30 (owner, quick 261130-vb9): the item opens after the
  // read of its report.
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3), lists: [] });
  await flush();
  const why = env.item().querySelector('.mod-tags[aria-label="Why it was removed"]');
  assert.ok(why, 'the item has the Why it was removed labels');
  assert.equal(why.textContent, 'Abusive');
  assert.equal(env.item().querySelector('button[data-mod-comment-action="remove"]'), null, 'a removed comment has no button');
});

// Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me see
// the main report"): a History comment item shows its report, read through
// Find, with the button to the map (no thread); a failed read still opens it.
test('vb9: a History comment item shows its report and its button after the read', async () => {
  const env = await openHistory({ ...DAY, count: 1, decisions: [decision(15, { item: 'comment', item_id: 12, words: 'Rude words', state: 'clear', action: 'keep' })] });
  env.card('history', 0).click();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3, { description: 'Water <b>here</b>' }), lists: ['flagged'] });
  await flush();
  const block = env.item().querySelector('.mod-row__on-report');
  assert.ok(block, 'the report block');
  assert.equal(block.children[0].textContent, 'On the report:');
  assert.equal(block.children[1].textContent, 'Water <b>here</b>');
  const link = env.item().querySelector('a.mod-row__link');
  assert.equal(link.getAttribute('href'), '/?report=3&list=history&comment=12');
  assert.equal(link.children[1].textContent, 'View on the map');
  // Quick 261201-mbu: the button sits right under the comment's words.
  assert.deepEqual(env.item().children[0].children.map((c) => c.className.split(' ')[0]), ['mod-row__text', 'mod-row__link']);
  assert.ok(block.querySelector('a.mod-row__link') === null, 'no button in the report block');

  const failed = await openHistory({ ...DAY, count: 1, decisions: [decision(15, { item: 'comment', item_id: 12, words: 'Rude words', state: 'clear', action: 'keep' })] });
  failed.card('history', 0).click();
  failed.answer(at(failed, '/api/moderation/reports/3'), 500, {});
  await flush();
  assert.equal(failed.view(), 'item', 'a failed read still opens the item');
  assert.equal(failed.item().querySelector('.mod-row__on-report'), null);
  assert.equal(failed.item().querySelector('a.mod-row__link'), null);
  assert.ok(failed.item().querySelector('button[data-mod-comment-action="remove"]'), 'its Remove stays');
});

test('kn7: a reload on an item address draws it after the read; an unknown key shows the gone line', async () => {
  const env = await load({ search: '?part=history&day=2026-11-27&item=18' });
  env.answer(at(env, '/api/moderation/history?day=2026-11-27'), 200, DAY);
  await flush();
  const find = at(env, '/api/moderation/reports/3');
  assert.ok(find >= 0);
  env.answer(find, 200, { report: report(3, { last_action_id: 18 }), lists: [] });
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=history&day=2026-11-27&item=18');

  const gone = await load({ search: '?part=history&day=2026-11-27&item=999' });
  gone.answer(at(gone, '/api/moderation/history?day=2026-11-27'), 200, DAY);
  await flush();
  assert.equal(gone.view(), 'part');
  assert.equal(gone.location.search, '?part=history&day=2026-11-27');
});

test('kn7: a bad day, a day on another part and a non number item are put right; a laptop never opens History', async () => {
  const other = await load({ search: '?part=people&day=2026-11-27' });
  assert.equal(other.location.search, '?part=people');
  const bad = await load({ search: '?part=history&day=2026-02-30&item=abc' });
  bad.answer(at(bad, '/api/moderation/history'), 200, DAY);
  await flush();
  assert.equal(bad.location.search, '?part=history&day=2026-11-27');
  const empty = await load({ laptop: true, queue: { asks: [], review: [], flagged: [], pending: [], removed: [], counts: {} }, comments: [] });
  assert.equal(empty.location.search, '?part=people');
});

test('kn7: a 409 says Already handled, then History and the item are read again and drawn with the state now', async () => {
  const env = await openHistory();
  env.card('history', 1).click();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3, { last_action_id: 18 }), lists: [] });
  await flush();
  button(env.item(), 'remove').click();
  env.reasons[0].click();
  env.go.click();
  env.answer(env.fetches.length - 1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.ok(env.toasts.includes('Already handled.'));
  env.answer(at(env, '/api/moderation/queue'), 200, QUEUE);
  await flush();
  env.answer(at(env, '/api/moderation/comments'), 200, { comments: COMMENTS });
  await flush();
  env.answer(at(env, '/api/moderation/history?day=2026-11-27'), 200, DAY);
  await flush();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3, { moderation: 'removed', view: 'none', visibility_word: undefined, last_action_id: 40 }), lists: [] });
  await flush();
  assert.equal(env.view(), 'item');
  assert.ok(button(env.item(), 'restore'), 'drawn with the state now');
});

// Owner 2026-12-08, asked whether a mistaken comment Remove should be undone:
// "yes". A comment Restore reads "Restored by" the moderator in History, as a
// report Restore does, and the comment, shown again, offers Remove comment.
test('2026-12-08: a comment Restore reads Restored by in History, with or without a name', async () => {
  const env = await openHistory({ ...DAY, count: 2, decisions: [
    decision(17, { item: 'comment', item_id: 32, words: 'Fine words', state: 'clear', action: 'restore', decided_by: 'Asha', item_last_action_id: 8 }),
    decision(15, { item: 'comment', item_id: 33, words: 'Other words', state: 'clear', action: 'restore' }),
  ] });
  assert.equal(env.card('history', 0).querySelector('.mod-card__signal').textContent, 'Restored by Asha');
  assert.equal(env.card('history', 1).querySelector('.mod-card__signal').textContent, 'Restored');
  env.card('history', 0).click();
  env.answer(at(env, '/api/moderation/reports/3'), 200, { report: report(3), lists: [] });
  await flush();
  assert.ok(env.item().querySelector('.mod-history__line').textContent.startsWith('Restored by Asha'));
  assert.ok(env.item().querySelector('button[data-mod-comment-action="remove"]'), 'a restored comment offers Remove comment');
  assert.equal(env.item().querySelector('button[data-mod-comment-action="restore"]'), null, 'and no Restore');
});
