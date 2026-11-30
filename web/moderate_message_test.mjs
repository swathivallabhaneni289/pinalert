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
  // Quick 261130-vb9: the label, which Other turns into Tell the author why.
  const boxLabel = make('label', '', boxField);
  boxLabel.setAttribute('for', 'mod-remove-message');
  boxLabel.own = 'Message to the author (optional)';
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
  if (opts.noDecideBox) {
    delete doc.byId['mod-decide-confirm'];
  }

  const fetches = [];
  const toasts = [];
  const Pinalert = {
    // Amended 2026-12-01 (quick 261201-0nu review fix): each write is kept,
    // so a test can see the status line emptied before its words.
    setText(el, text) { el.own = String(text); (el.writes || (el.writes = [])).push(String(text)); },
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

// ---- Quick 261130-vb9 (owner 2026-11-30: "for the Message to the author
// optional thing, I think we don't have to see it like particularly open all
// the time. If you're like removing it, it's gonna pop up anyway, and if
// you're like even accepting it, you'll see that pop up."). These replace the
// kn7 and qub tests that pinned a field on every item: no item has one; Keep
// report, Restore, Keep removed and Keep comment open one decision box with the
// optional message, and its button sends. ----

const dkeep = (env) => env.item().querySelector('button[data-mod-comment-action="keep"]');

test('vb9: no item has a message field: every list, Find, a comment, a History item', async () => {
  const cases = [['people', 'people'], ['check', 'auto'], ['pending', 'pending'], ['asks', 'asks'], ['removed', 'removed'], ['comments', 'comments']];
  for (const [part, slug] of cases) {
    const env = await open(part, slug);
    assert.equal(env.item().querySelectorAll('textarea').length, 0, part);
    assert.equal(env.item().querySelectorAll('[data-mod-message]').length, 0, part);
    assert.equal(env.item().querySelectorAll('.mod-message').length, 0, part);
  }
  const withButtons = await found({}, ['flagged']);
  assert.equal(withButtons.item().querySelectorAll('textarea').length, 0, 'a found report');
});

test('vb9: each decision opens the box named for it and sends nothing', async () => {
  const cases = [
    ['people', 'people', (env) => button(env.item(), 'keep'), 'Keep this report?', 'Keep report'],
    ['removed', 'removed', (env) => button(env.item(), 'restore'), 'Restore this report?', 'Restore'],
    ['asks', 'asks', (env) => button(env.item(), 'restore'), 'Restore this report?', 'Restore'],
    ['asks', 'asks', (env) => button(env.item(), 'keep-removed'), 'Keep it removed?', 'Keep removed'],
    ['comments', 'comments', dkeep, 'Keep this comment?', 'Keep comment']
  ];
  for (const [part, slug, pick, title, go] of cases) {
    const env = await open(part, slug);
    const before = env.fetches.length;
    const starter = pick(env);
    assert.equal(starter.getAttribute('aria-haspopup'), 'dialog', title);
    starter.click();
    assert.equal(env.dbox.open, true, title);
    assert.equal(env.box.open, false, title + ': not the Why remove? box');
    assert.equal(env.dtitle.textContent, title);
    assert.equal(env.dgo.textContent, go);
    assert.equal(env.doc.activeElement, env.dtitle, 'the title takes the first focus');
    assert.equal(env.dinput.value, '');
    assert.equal(env.derror.hidden, true);
    assert.equal(env.fetches.length, before, title + ': nothing sent');
  }
});

test('vb9: the box button sends the old body when empty and the message when it has words', async () => {
  let env = await open('people', 'people');
  button(env.item(), 'keep').click();
  decide(env, '   ');
  assert.equal(last(env).url, '/api/moderation/reports/3/keep');
  assert.equal(bodyOf(last(env)), undefined);

  env = await open('asks', 'asks');
  button(env.item(), 'keep-removed').click();
  decide(env);
  assert.deepEqual(bodyOf(last(env)), { seen_action: 7 });

  env = await open('removed', 'removed');
  button(env.item(), 'restore').click();
  decide(env, 'Back up now.');
  assert.deepEqual(bodyOf(last(env)), { message: 'Back up now.' });

  env = await open('comments', 'comments');
  dkeep(env).click();
  decide(env, 'Thanks, kept.');
  assert.equal(last(env).url, '/api/moderation/comments/31/keep');
  assert.deepEqual(bodyOf(last(env)), { message: 'Thanks, kept.' });
});

test('vb9: the counter shows only in the last 40, counts code points and speaks each band once', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'keep').click();
  const counter = env.doc.byId['mod-decide-message-counter'];
  const status = env.doc.byId['mod-decide-message-status'];
  typeIn(env.dinput, 'a'.repeat(239));
  assert.equal(counter.hidden, true);
  typeIn(env.dinput, 'a'.repeat(240));
  assert.equal(counter.textContent, '40 left');
  assert.equal(status.textContent, '40 left');
  typeIn(env.dinput, 'a'.repeat(245));
  assert.equal(status.textContent, '40 left', 'the 40 band is spoken once');
  typeIn(env.dinput, 'a'.repeat(279) + '\u{1F30A}');
  assert.equal(counter.textContent, '0 left', 'an emoji counts as one');
});

test('vb9: Cancel and Escape close the box with focus on its button, drop the words and send nothing', async () => {
  const env = await open('people', 'people');
  const before = env.fetches.length;
  button(env.item(), 'keep').click();
  typeIn(env.dinput, 'Some words');
  env.dcancel.click();
  assert.equal(env.dbox.open, false);
  assert.equal(env.doc.activeElement, button(env.item(), 'keep'));
  button(env.item(), 'keep').click();
  assert.equal(env.dinput.value, '', 'the box opens empty after a Cancel with words');
  env.dbox.fire('cancel');
  assert.equal(env.dbox.open, false);
  assert.equal(env.doc.activeElement, button(env.item(), 'keep'));

  const c = await open('comments', 'comments');
  const cb = c.fetches.length;
  dkeep(c).click();
  c.dbox.fire('cancel');
  assert.equal(c.doc.activeElement, dkeep(c));
  assert.equal(c.fetches.length, cb);
  assert.equal(env.fetches.length, before, 'nothing sent');
});

test('vb9: while busy the box holds; a 422 keeps it open with the line, a 200 closes it and moves on', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'keep').click();
  decide(env, 'Rude words');
  assert.equal(env.dgo.textContent, 'Sending');
  assert.equal(env.dgo.getAttribute('aria-disabled'), 'true');
  assert.equal(env.dcancel.getAttribute('aria-disabled'), 'true');
  assert.equal(env.dinput.readOnly, true);
  env.dbox.fire('cancel');
  assert.equal(env.dbox.open, true, 'Escape does nothing while busy');
  const sent = env.fetches.length;
  env.dgo.click();
  assert.equal(env.fetches.length, sent, 'a second press sends nothing');
  fail(env, 422, '<i>refused</i>');
  await flush();
  assert.equal(env.dbox.open, true);
  assert.equal(env.derror.hidden, false);
  assert.equal(env.derror.textContent, '<i>refused</i>');
  assert.equal(env.derror.children.length, 0, 'the line is text');
  assert.equal(env.doc.activeElement, env.dinput);
  assert.equal(env.dinput.value, 'Rude words');
  assert.equal(env.dgo.textContent, 'Keep report');
  assert.equal(env.dinput.readOnly, false);
  decide(env, 'Kind words');
  assert.deepEqual(bodyOf(last(env)), { message: 'Kind words' });
  env.answer(env.fetches.length - 1, 200, { report: report(3) });
  await flush();
  assert.equal(env.dbox.open, false);
  assert.equal(env.location.search, '?part=people&item=4', 'the next item opens');
});

test('vb9: a 409 closes the box and says Already handled; offline keeps it open with focus on its button', async () => {
  let env = await open('people', 'people');
  button(env.item(), 'keep').click();
  decide(env);
  env.answer(env.fetches.length - 1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.equal(env.dbox.open, false);
  assert.ok(env.toasts.includes('Already handled.'));

  env = await open('comments', 'comments');
  dkeep(env).click();
  decide(env, 'Kept words');
  last(env).reject(new TypeError('offline'));
  await flush();
  assert.equal(env.dbox.open, true);
  assert.equal(env.derror.textContent, 'No signal. Nothing changed. Try again.');
  assert.equal(env.doc.activeElement, env.dgo);
  assert.equal(env.dinput.value, 'Kept words');
});

test('vb9: the Why remove? box opens empty, Cancel drops its words, and Remove sends the box words', async () => {
  const env = await openComment([{ ...COMMENTS[0], last_action_id: 6 }, COMMENTS[1]]);
  const before = env.fetches.length;
  commentRemove(env).click();
  assert.equal(env.box.open, true);
  assert.equal(env.dbox.open, false);
  assert.equal(env.boxInput.value, '');
  typeIn(env.boxInput, 'Edited words');
  env.doc.byId['mod-remove-cancel'].click();
  assert.equal(env.doc.activeElement, commentRemove(env));
  commentRemove(env).click();
  assert.equal(env.boxInput.value, '', 'Cancel dropped the words');
  typeIn(env.boxInput, 'Please be kind.');
  env.reasons[1].click();
  env.go.click();
  assert.equal(env.fetches.length, before + 1);
  assert.equal(last(env).url, '/api/moderation/comments/31/remove');
  assert.deepEqual(bodyOf(last(env)), { seen_action: 6, reason: 'abusive', message: 'Please be kind.' });
});

test('vb9: a page without the decision box sends nothing and throws nothing', async () => {
  const page = await load({ queue: MSG_QUEUE, noDecideBox: true });
  page.rows.people.click();
  page.card('people', 0).click();
  const before = page.fetches.length;
  assert.doesNotThrow(() => button(page.item(), 'keep').click());
  assert.equal(page.fetches.length, before);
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
  // Amended 2026-11-30 (owner, quick 261130-vb9): no field on the item; the comment is not busy any more.
  assert.equal(env.item().getAttribute('aria-busy'), null, 'the comment is not busy any more');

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

// ---- Quick 261130-vb9 (owner 2026-11-30: "yes it should have a written"):
// in the Why remove? box, Other makes the message required. ----

const removeLabel = (env) => env.box.querySelector('label');

test('vb9: Other turns the label into Tell the author why with aria-required; another reason turns it back', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'remove').click();
  assert.equal(removeLabel(env).textContent, MESSAGE_LABEL);
  env.reasons[4].click();
  assert.equal(removeLabel(env).textContent, 'Tell the author why');
  assert.equal(env.boxInput.getAttribute('aria-required'), 'true');
  env.reasons[0].click();
  assert.equal(removeLabel(env).textContent, MESSAGE_LABEL);
  assert.equal(env.boxInput.getAttribute('aria-required'), null);
  env.reasons[4].click();
  env.doc.byId['mod-remove-cancel'].click();
  button(env.item(), 'remove').click();
  assert.equal(removeLabel(env).textContent, MESSAGE_LABEL, 'a reopened box starts on the optional label');
  assert.equal(env.boxInput.getAttribute('aria-required'), null);
});

test('vb9: Other with nothing written sends nothing and says Write why you removed it. under the field', async () => {
  for (const words of ['', '   ', '​']) {
    for (const kind of ['report', 'comment']) {
      const env = kind === 'report' ? await open('people', 'people') : await openComment(COMMENTS);
      const before = env.fetches.length;
      (kind === 'report' ? button(env.item(), 'remove') : commentRemove(env)).click();
      typeIn(env.boxInput, words);
      env.reasons[4].click();
      env.go.click();
      assert.equal(env.fetches.length, before, kind + ' ' + JSON.stringify(words) + ': nothing sent');
      const error = env.doc.byId['mod-remove-error'];
      assert.equal(error.hidden, false);
      assert.equal(error.textContent, 'Write why you removed it.');
      assert.equal(env.doc.activeElement, env.boxInput);
      assert.equal(env.box.open, true);
      env.reasons[0].click();
      assert.equal(error.hidden, true, 'another pick hides the line');
    }
  }
});

test('vb9: Other with words sends the remove with the message; a server 400 on message shows in the box', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'remove').click();
  typeIn(env.boxInput, 'It was an advert');
  env.reasons[4].click();
  env.go.click();
  assert.equal(last(env).url, '/api/moderation/reports/3/remove');
  assert.deepEqual(bodyOf(last(env)), { reason: 'other', message: 'It was an advert' });
  fail(env, 400, 'Write why you removed it.');
  await flush();
  assert.equal(env.box.open, true);
  assert.equal(env.doc.byId['mod-remove-error'].textContent, 'Write why you removed it.');
  assert.equal(env.doc.activeElement, env.boxInput);
});

// ---- Added 2026-12-01 (quick 261201-0nu): past 280 letters the counter reads
// "N too many" in the warning look, as the comment box since quick 261127-lp0 ----

const OVER_CLASS = 'mod-message__counter mod-message__counter--over';

test('0nu: the decision box counter reads N too many past 280, spoken once on crossing, and N left again at 280', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'keep').click();
  const counter = env.doc.byId['mod-decide-message-counter'];
  const status = env.doc.byId['mod-decide-message-status'];
  typeIn(env.dinput, 'a'.repeat(280));
  assert.equal(counter.textContent, '0 left');
  assert.equal(counter.className, 'mod-message__counter');
  typeIn(env.dinput, 'a'.repeat(281));
  assert.equal(counter.hidden, false);
  assert.equal(counter.textContent, '1 too many');
  assert.equal(counter.className, OVER_CLASS);
  assert.equal(status.textContent, '1 too many', 'spoken on crossing');
  typeIn(env.dinput, 'a'.repeat(285));
  assert.equal(counter.textContent, '5 too many');
  assert.equal(status.textContent, '1 too many', 'not spoken again');
  typeIn(env.dinput, 'a'.repeat(280));
  assert.equal(counter.textContent, '0 left');
  assert.equal(counter.className, 'mod-message__counter', 'the over look is gone');
  typeIn(env.dinput, 'a'.repeat(239));
  assert.equal(counter.hidden, true);
  assert.equal(counter.className, 'mod-message__counter');
  typeIn(env.dinput, 'a'.repeat(281));
  assert.equal(status.textContent, '1 too many');
  typeIn(env.dinput, 'a'.repeat(280));
  typeIn(env.dinput, 'a'.repeat(282));
  assert.equal(counter.textContent, '2 too many');
  assert.equal(status.textContent, '2 too many', 'crossing past 280 again speaks again');
});

test('0nu: the Why remove? box counter reads 1 too many at 281 and 0 left at 280', async () => {
  const env = await openComment([{ ...COMMENTS[0], last_action_id: 6 }, COMMENTS[1]]);
  commentRemove(env).click();
  const counter = env.doc.byId['mod-remove-message-counter'];
  const status = env.doc.byId['mod-remove-message-status'];
  typeIn(env.boxInput, 'a'.repeat(281));
  assert.equal(counter.textContent, '1 too many');
  assert.equal(counter.className, OVER_CLASS);
  assert.equal(status.textContent, '1 too many');
  typeIn(env.boxInput, 'a'.repeat(280));
  assert.equal(counter.textContent, '0 left');
  assert.equal(counter.className, 'mod-message__counter');
});

// Added 2026-12-01 (quick 261201-0nu review fix): the status line is emptied
// before its words, as the comment box, so the same words crossed again are
// spoken again.
test('0nu: 281, 280, 281 empties the status line and writes 1 too many again, in both boxes', async () => {
  const env = await open('people', 'people');
  button(env.item(), 'keep').click();
  const status = env.doc.byId['mod-decide-message-status'];
  typeIn(env.dinput, 'a'.repeat(281));
  assert.deepEqual(status.writes.slice(-2), ['', '1 too many'], 'emptied, then the words');
  typeIn(env.dinput, 'a'.repeat(280));
  status.writes.length = 0;
  typeIn(env.dinput, 'a'.repeat(281));
  assert.deepEqual(status.writes, ['', '1 too many'], 'the same words are written again after an empty line');
  assert.equal(status.textContent, '1 too many');

  const cenv = await openComment([{ ...COMMENTS[0], last_action_id: 6 }, COMMENTS[1]]);
  commentRemove(cenv).click();
  const cstatus = cenv.doc.byId['mod-remove-message-status'];
  typeIn(cenv.boxInput, 'a'.repeat(281));
  typeIn(cenv.boxInput, 'a'.repeat(280));
  cstatus.writes.length = 0;
  typeIn(cenv.boxInput, 'a'.repeat(281));
  assert.deepEqual(cstatus.writes, ['', '1 too many']);
});
