// moderate_message_test.mjs runs the real web/static/js/moderate.js in a Node
// sandbox against a fake page and checks quick 261127-kn7 (owner 2026-11-27,
// a message on every decision) on the moderator screen: the message field
// right before the buttons of every item that has them, its counter, the
// bodies each decision sends with and without words, the Why remove? box
// holding the item's words, and the answers that keep or close the box. Its
// harness is copied from moderate_views_test.mjs, with the box's own field and
// error line. Run it with: node --test web/moderate_message_test.mjs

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
  ['people', 'people', 'Flagged by people'], ['check', 'auto', 'Flagged by word check'], ['comments', 'comments', 'Flagged comments'],
  ['asks', 'asks', 'Asked to look again'], ['pending', 'pending', 'Not checked yet'], ['removed', 'removed', 'Removed'],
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
  const env = { doc, root, h1, rows, views, itemView, box, boxInput, reasons, go, fetches, answer, toasts, history, location, scrolls, sandbox };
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
const MESSAGE_LABEL = 'Message to the author (optional)';
const MSG_QUEUE = {
  ...QUEUE,
  asks: [report(41, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', last_action_id: 7 })],
  pending: [report(51, { moderation: 'pending', serious: false, view: 'none', visibility_word: undefined })],
  counts: { ...QUEUE.counts, asks: 1, pending: 1 },
};

async function open(part, slug, at = 0) {
  const env = await load({ queue: MSG_QUEUE });
  env.rows[part].click();
  env.card(slug, at).click();
  return env;
}

async function found(over, lists) {
  const env = await load({ queue: MSG_QUEUE });
  env.rows.find.click();
  env.doc.byId['mod-find'].value = '42';
  env.doc.byId['mod-find-form'].fire('submit');
  const at = env.fetches.findIndex((f) => f.url === '/api/moderation/reports/42');
  env.answer(at, 200, { report: report(42, over), lists });
  await flush();
  return env;
}

const fieldOf = (env) => env.item().querySelector('textarea[data-mod-message]');
const typeIn = (el, words) => { el.value = words; el.fire('input'); };
const last = (env) => env.fetches[env.fetches.length - 1];
const bodyOf = (f) => (f.init.body === undefined ? undefined : JSON.parse(f.init.body));
const fail = (env, status, message) => env.answer(env.fetches.length - 1, status, { error: { field: 'message', message } });

test('kn7: every item with a button has the field right before its buttons, and a found removed report has none', async () => {
  const cases = [['people', 'people'], ['check', 'auto'], ['pending', 'pending'], ['asks', 'asks'], ['removed', 'removed'], ['comments', 'comments']];
  for (const [part, slug] of cases) {
    const env = await open(part, slug);
    const fields = env.item().querySelectorAll('textarea[data-mod-message]');
    assert.equal(fields.length, 1, part);
    const wrap = fields[0].parentNode;
    assert.equal(wrap.className, 'mod-message', part);
    assert.equal(wrap.nextElementSibling.className, 'mod-row__actions', part + ': the field comes right before the buttons');
    const label = wrap.children[0];
    assert.equal(label.tagName, 'LABEL', part);
    assert.equal(label.textContent, MESSAGE_LABEL, part);
    assert.equal(label.getAttribute('for'), fields[0].id, part);
    assert.equal(fields[0].getAttribute('placeholder'), null, part + ': no placeholder');
    assert.equal(fields[0].getAttribute('maxlength'), null, part + ': no length cap');
    assert.equal(fields[0].getAttribute('rows'), '3', part);
    assert.equal(fields[0].getAttribute('autocomplete'), 'off', part);
    assert.equal(fields[0].getAttribute('autocapitalize'), 'sentences', part);
    assert.equal(wrap.querySelector('[role="status"]').className, 'visually-hidden', part);
  }
  const withButtons = await found({}, ['flagged']);
  assert.equal(withButtons.item().querySelectorAll('textarea[data-mod-message]').length, 1, 'a found report with buttons');
  const gone = await found({ moderation: 'removed', view: 'none', visibility_word: undefined }, []);
  assert.equal(gone.item().querySelectorAll('textarea[data-mod-message]').length, 0, 'a found removed report has no field');
});

test('kn7: the counter shows only in the last 40, counts code points and speaks each band once', async () => {
  const env = await open('people', 'people');
  const input = fieldOf(env);
  const counter = env.doc.byId[input.id + '-counter'];
  const status = env.doc.byId[input.id + '-status'];
  typeIn(input, 'a'.repeat(239));
  assert.equal(counter.hidden, true);
  typeIn(input, 'a'.repeat(240));
  assert.equal(counter.hidden, false);
  assert.equal(counter.textContent, '40 left');
  assert.equal(status.textContent, '40 left');
  typeIn(input, 'a'.repeat(245));
  assert.equal(counter.textContent, '35 left');
  assert.equal(status.textContent, '40 left', 'the 40 band is spoken once');
  typeIn(input, 'a'.repeat(270));
  assert.equal(status.textContent, '10 left');
  typeIn(input, 'a'.repeat(279) + '\u{1F30A}');
  assert.equal(counter.textContent, '0 left', 'an emoji counts as one');
  assert.equal(status.textContent, '0 left');
  typeIn(input, 'a'.repeat(285));
  assert.equal(counter.textContent, '-5 left');
  assert.equal(status.textContent, '0 left');
});

test('kn7: with an empty field every decision sends exactly the old body', async () => {
  let env = await open('people', 'people');
  typeIn(fieldOf(env), '   ');
  button(env.item(), 'keep').click();
  assert.equal(last(env).url, '/api/moderation/reports/3/keep');
  assert.equal(bodyOf(last(env)), undefined);

  env = await open('removed', 'removed');
  button(env.item(), 'restore').click();
  assert.equal(bodyOf(last(env)), undefined);

  env = await open('asks', 'asks');
  button(env.item(), 'keep-removed').click();
  assert.deepEqual(bodyOf(last(env)), { seen_action: 7 });

  env = await open('comments', 'comments');
  env.item().querySelector('button[data-mod-comment-action="keep"]').click();
  assert.equal(last(env).url, '/api/moderation/comments/31/keep');
  assert.equal(bodyOf(last(env)), undefined);

  env = await open('people', 'people');
  button(env.item(), 'remove').click();
  env.reasons[1].click();
  env.go.click();
  assert.deepEqual(bodyOf(last(env)), { reason: 'abusive' });
});

test('kn7: with words every decision sends them as message', async () => {
  const words = 'Please say which road.';
  let env = await open('people', 'people');
  typeIn(fieldOf(env), words);
  button(env.item(), 'keep').click();
  assert.deepEqual(bodyOf(last(env)), { message: words });

  env = await open('removed', 'removed');
  typeIn(fieldOf(env), words);
  button(env.item(), 'restore').click();
  assert.deepEqual(bodyOf(last(env)), { message: words });

  env = await open('asks', 'asks');
  typeIn(fieldOf(env), words);
  button(env.item(), 'keep-removed').click();
  assert.deepEqual(bodyOf(last(env)), { seen_action: 7, message: words });

  // Amended 2026-11-27 (owner, quick 261127-qub): Remove comment opens the
  // Why remove? box with the words, and its Remove sends them with the reason.
  env = await open('comments', 'comments');
  typeIn(fieldOf(env), words);
  env.item().querySelector('button[data-mod-comment-action="remove"]').click();
  env.reasons[0].click();
  env.go.click();
  assert.deepEqual(bodyOf(last(env)), { reason: 'spam', message: words });
  assert.equal(fieldOf(env).readOnly, true, 'the field is read only while busy');
});

test('kn7: the box holds the item words, Cancel puts edited words back, and Remove sends the box words', async () => {
  const env = await open('people', 'people');
  const input = fieldOf(env);
  typeIn(input, 'First words');
  button(env.item(), 'remove').click();
  assert.equal(env.box.open, true);
  assert.equal(env.boxInput.value, 'First words');
  typeIn(env.boxInput, 'Edited words');
  env.doc.byId['mod-remove-cancel'].click();
  assert.equal(env.box.open, false);
  assert.equal(input.value, 'Edited words');
  assert.equal(env.doc.activeElement, button(env.item(), 'remove'));
  button(env.item(), 'remove').click();
  assert.equal(env.boxInput.value, 'Edited words');
  typeIn(env.boxInput, 'Box words');
  env.box.fire('cancel');
  assert.equal(input.value, 'Box words', 'Escape puts the words back too');
  button(env.item(), 'remove').click();
  env.reasons[2].click();
  env.go.click();
  assert.deepEqual(bodyOf(last(env)), { reason: 'false', message: 'Box words' });
  assert.equal(env.box.open, true, 'the box stays open until the answer');
  assert.equal(env.go.textContent, 'Sending');
  assert.equal(env.doc.byId['mod-remove-cancel'].getAttribute('aria-disabled'), 'true');
  assert.equal(env.boxInput.readOnly, true);
  const count = env.fetches.length;
  env.doc.byId['mod-remove-cancel'].click();
  env.box.fire('cancel');
  env.go.click();
  assert.equal(env.box.open, true, 'Cancel and Escape do nothing while sending');
  assert.equal(env.fetches.length, count, 'and nothing is sent twice');
});

test('kn7: a 422 keeps the box open with the server line, then a 200 closes it and moves on', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'remove').click();
  typeIn(env.boxInput, 'Rude words');
  env.reasons[0].click();
  env.go.click();
  const line = 'This text looks hateful, so it can\'t be posted. Reword it and try again.';
  fail(env, 422, line);
  await flush();
  const error = env.doc.byId['mod-remove-error'];
  assert.equal(env.box.open, true);
  assert.equal(error.hidden, false);
  assert.equal(error.textContent, line);
  assert.equal(error.children.length, 0, 'the line is text');
  assert.equal(env.boxInput.value, 'Rude words');
  assert.equal(env.doc.activeElement, env.boxInput);
  assert.notEqual(env.go.textContent, 'Sending');
  assert.equal(env.boxInput.readOnly, false);
  typeIn(env.boxInput, 'Kind words');
  env.go.click();
  assert.deepEqual(bodyOf(last(env)), { reason: 'spam', message: 'Kind words' });
  env.answer(env.fetches.length - 1, 200, { report: report(3, { moderation: 'removed', removed_reason: 'spam' }) });
  await flush();
  assert.equal(env.box.open, false);
  assert.ok(env.toasts.includes('Report 3 removed.'));
  assert.equal(env.location.search, '?part=people&item=4', 'the next item opens');
});

test('kn7: a 409 closes the box and says Already handled; offline keeps it open with the offline line', async () => {
  let env = await open('people', 'people');
  button(env.item(), 'remove').click();
  env.reasons[0].click();
  env.go.click();
  env.answer(env.fetches.length - 1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.equal(env.box.open, false);
  assert.ok(env.toasts.includes('Already handled.'));
  assert.equal(env.item().querySelector('.mod-row__error').textContent, 'Already handled.');

  env = await open('people', 'people');
  button(env.item(), 'remove').click();
  typeIn(env.boxInput, 'Kept words');
  env.reasons[0].click();
  env.go.click();
  last(env).reject(new TypeError('offline'));
  await flush();
  assert.equal(env.box.open, true);
  assert.equal(env.doc.byId['mod-remove-error'].textContent, 'No signal. Nothing changed. Try again.');
  assert.equal(env.doc.activeElement, env.go);
  assert.equal(env.boxInput.value, 'Kept words');
});

test('kn7: a 422 on Keep or on a comment button shows the line on the item and keeps the words', async () => {
  const line = 'A message can be up to 280 letters.';
  let env = await open('people', 'people');
  typeIn(fieldOf(env), 'Long words');
  button(env.item(), 'keep').click();
  fail(env, 400, line);
  await flush();
  assert.equal(env.item().querySelector('.mod-row__error').textContent, line);
  assert.equal(fieldOf(env).value, 'Long words');
  assert.equal(env.doc.activeElement, fieldOf(env));
  assert.equal(fieldOf(env).readOnly, false);

  env = await open('comments', 'comments');
  typeIn(fieldOf(env), '<b>words</b>');
  env.item().querySelector('button[data-mod-comment-action="keep"]').click();
  fail(env, 422, '<i>refused</i>');
  await flush();
  const error = env.item().querySelector('.mod-row__error');
  assert.equal(error.textContent, '<i>refused</i>');
  assert.equal(error.children.length, 0, 'the server line is drawn as text');
  assert.equal(fieldOf(env).value, '<b>words</b>');
  assert.equal(env.doc.activeElement, fieldOf(env));
});

// Quick 261127-kn7 review: a refused message is said right under the field
// that gets focus, not after the buttons, where a phone often had it below
// the screen. Any other failure stays after the buttons.
test('kn7 review: a refused message puts the line under the field; another failure puts it after the buttons', async () => {
  const line = 'A message can be up to 280 letters.';
  for (const [part, slug, selector] of [['people', 'people', 'button[data-mod-action="keep"]'], ['comments', 'comments', 'button[data-mod-comment-action="keep"]']]) {
    const env = await open(part, slug);
    typeIn(fieldOf(env), 'Long words');
    env.item().querySelector(selector).click();
    fail(env, 400, line);
    await flush();
    const error = env.item().querySelector('.mod-row__error');
    const fieldBox = fieldOf(env).parentNode;
    assert.ok(fieldBox.nextSibling === error, part + ': the line sits right under the field');
    assert.equal(env.doc.activeElement, fieldOf(env));
    assert.equal(error.getAttribute('role'), 'alert');

    env.item().querySelector(selector).click();
    env.answer(env.fetches.length - 1, 500, {});
    await flush();
    const actions = env.item().querySelector(selector).parentNode;
    assert.ok(actions.nextSibling === env.item().querySelector('.mod-row__error'), part + ': any other failure is after the buttons');
    assert.equal(env.item().querySelectorAll('.mod-row__error').length, 1, 'one line only');
  }
});

// Quick 261127-qub (owner 2026-11-27: "when i remove it should give me a text
// box for the moderator to explain why or like maybe multiple choice of why i
// removed that"): Remove comment opens the same Why remove? box a report
// Remove opens, and its Remove sends the comment remove with the reason.
const commentRemove = (env) => env.item().querySelector('button[data-mod-comment-action="remove"]');

async function openComment(comments) {
  const env = await load({ queue: MSG_QUEUE, comments });
  env.rows.comments.click();
  env.card('comments', 0).click();
  return env;
}

test('qub: Remove comment opens the box with the words, nothing picked and nothing sent; Remove sends the reason', async () => {
  const env = await openComment([{ ...COMMENTS[0], last_action_id: 6 }, COMMENTS[1]]);
  typeIn(fieldOf(env), 'Please be kind.');
  const before = env.fetches.length;
  commentRemove(env).click();
  assert.equal(env.fetches.length, before, 'no request yet');
  assert.equal(env.box.open, true);
  assert.equal(env.boxInput.value, 'Please be kind.');
  assert.ok(env.reasons.every((r) => r.getAttribute('aria-checked') === 'false'), 'no reason picked');
  assert.equal(env.go.getAttribute('aria-disabled'), 'true', 'Remove is off');
  env.go.click();
  assert.equal(env.fetches.length, before, 'Remove off sends nothing');

  env.reasons[3].click();
  env.go.click();
  assert.equal(env.fetches.length, before + 1, 'one request');
  assert.equal(last(env).url, '/api/moderation/comments/31/remove');
  assert.equal(last(env).init.method, 'POST');
  assert.deepEqual(bodyOf(last(env)), { seen_action: 6, reason: 'dangerous', message: 'Please be kind.' });
  assert.equal(env.box.open, true, 'the box stays open until the answer');
  assert.equal(env.go.textContent, 'Sending');
  const count = env.fetches.length;
  env.doc.byId['mod-remove-cancel'].click();
  env.box.fire('cancel');
  env.go.click();
  commentRemove(env).click();
  assert.equal(env.box.open, true, 'nothing answers while sending');
  assert.equal(env.fetches.length, count, 'nothing is sent twice');

  env.answer(env.fetches.length - 1, 200, { id: 31, action: 'remove' });
  await flush();
  assert.equal(env.box.open, false);
  assert.ok(env.toasts.includes('Comment 31 removed.'));
  assert.equal(env.location.search, '?part=comments&item=32', 'the next comment opens');
});

test('qub: Cancel and Escape put the words back in the comment field and focus Remove comment, sending nothing', async () => {
  const env = await openComment(COMMENTS);
  const input = fieldOf(env);
  typeIn(input, 'First words');
  const before = env.fetches.length;
  commentRemove(env).click();
  typeIn(env.boxInput, 'Edited words');
  env.reasons[0].click();
  env.doc.byId['mod-remove-cancel'].click();
  assert.equal(env.box.open, false);
  assert.equal(input.value, 'Edited words');
  assert.equal(env.doc.activeElement, commentRemove(env));
  commentRemove(env).click();
  assert.equal(env.boxInput.value, 'Edited words');
  assert.equal(env.go.getAttribute('aria-disabled'), 'true', 'the pick does not stay');
  typeIn(env.boxInput, 'Box words');
  env.box.fire('cancel');
  assert.equal(input.value, 'Box words', 'Escape puts the words back too');
  assert.equal(env.doc.activeElement, commentRemove(env));
  assert.equal(env.fetches.length, before, 'nothing sent');
});

test('qub: a 422 keeps the box open with its line; a 409 closes it with Already handled; offline keeps it open', async () => {
  let env = await openComment(COMMENTS);
  commentRemove(env).click();
  typeIn(env.boxInput, 'Rude words');
  env.reasons[0].click();
  env.go.click();
  fail(env, 422, '<i>refused</i>');
  await flush();
  const error = env.doc.byId['mod-remove-error'];
  assert.equal(env.box.open, true);
  assert.equal(error.hidden, false);
  assert.equal(error.textContent, '<i>refused</i>');
  assert.equal(error.children.length, 0, 'the line is text');
  assert.equal(env.boxInput.value, 'Rude words');
  assert.equal(env.doc.activeElement, env.boxInput);
  assert.notEqual(env.go.textContent, 'Sending');
  assert.equal(env.boxInput.readOnly, false);
  assert.equal(fieldOf(env).readOnly, false, 'the comment is not busy any more');

  env = await openComment(COMMENTS);
  commentRemove(env).click();
  env.reasons[0].click();
  env.go.click();
  env.answer(env.fetches.length - 1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.equal(env.box.open, false);
  assert.equal(env.item().querySelector('.mod-row__error').textContent, 'Already handled.');

  env = await openComment(COMMENTS);
  commentRemove(env).click();
  typeIn(env.boxInput, 'Kept words');
  env.reasons[0].click();
  env.go.click();
  last(env).reject(new TypeError('offline'));
  await flush();
  assert.equal(env.box.open, true);
  assert.equal(env.doc.byId['mod-remove-error'].textContent, 'No signal. Nothing changed. Try again.');
  assert.equal(env.doc.activeElement, env.go);
  assert.equal(env.boxInput.value, 'Kept words');
});

test('qub: Keep comment still sends at once with no box and no reason', async () => {
  const env = await openComment(COMMENTS);
  typeIn(fieldOf(env), 'It stays.');
  env.item().querySelector('button[data-mod-comment-action="keep"]').click();
  assert.equal(env.box.open, false);
  assert.equal(last(env).url, '/api/moderation/comments/31/keep');
  assert.deepEqual(bodyOf(last(env)), { message: 'It stays.' });
});
