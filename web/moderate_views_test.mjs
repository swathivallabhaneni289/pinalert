// moderate_views_test.mjs - runs the real web/static/js/moderate.js in a Node
// sandbox against a fake page and checks quick 261125-mds (owner 2026-11-25:
// "we should only have like the reports on the page, and then we have to have
// like one menu kind of a section where we'll be able to select all these
// things. Then we'll be seeing them in a particular page"), which the Go
// source tests cannot:
//
//   - the menu shows a count beside a list only when it is above 0;
//   - a part shows only its list, as cards that hold no button, and says
//     "Showing the first 100." at the server's cap;
//   - a card opens the whole item with its actions; Back returns to the list
//     and to the card;
//   - after Keep or Remove the next item opens in place (replaceState), so
//     after two decisions Back lands on the list; after the last one the list
//     shows its empty line; a 409 reads the lists again and moves on;
//   - the address: an unknown part, an unknown item, a non number item, a
//     reload on an item, and nothing from it written as markup;
//   - the laptop opens the first part with items and writes it in the
//     address; Find a report opens the found report as an item; the Ratings
//     view shows its section.
//
// Run it with: node --test web/moderate_views_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what moderate.js calls.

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
    fetch: (target, init) => new Promise((resolve) => { fetches.push({ url: target, init, resolve }); }),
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
  const env = { dbox, dtitle, dinput, dgo, dcancel, derror, doc, root, h1, rows, views, itemView, box, reasons, go, fetches, answer, toasts, history, location, scrolls, sandbox };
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

test('the menu shows a count beside a list only when it is above 0, read with its label', async () => {
  const env = await load();
  const count = (part) => env.doc.byId['mod-menu-count-' + part];
  assert.equal(count('people').hidden, false);
  assert.equal(count('people').textContent, ', 3', 'a hidden comma, then the number, so the row reads "Flagged by people, 3"');
  assert.equal(count('people').children[0].className, 'visually-hidden');
  assert.equal(count('check').textContent, ', 1');
  assert.equal(count('comments').textContent, ', 2');
  for (const part of ['asks', 'pending']) {
    assert.equal(count(part).hidden, true, part + ' has 0, so no count shows');
  }
  assert.equal(env.view(), 'menu', 'the phone opens on the menu');
  assert.equal(env.location.search, '');
});

test('a part shows only its list as cards with no buttons, three lines each, and a part with 0 still opens', async () => {
  const env = await load();
  env.rows.people.click();
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people');
  PARTS.forEach(([part]) => {
    assert.equal(env.views[part].view.hidden, part !== 'people', part + ' view');
  });
  assert.equal(env.itemView.hidden, true);
  assert.equal(env.rows.people.getAttribute('aria-current'), 'page');
  assert.equal(env.rows.check.getAttribute('aria-current'), null);
  assert.equal(env.doc.activeElement, env.views.people.heading, 'focus goes to the part heading');
  assert.equal(env.views.people.heading.getAttribute('tabindex'), '-1');
  const cards = env.cards('people');
  assert.equal(cards.length, 3);
  cards.forEach((li) => assert.equal(li.querySelectorAll('button').length, 0, 'a card holds no button'));
  const first = env.card('people', 0);
  assert.equal(first.getAttribute('href'), '?part=people&item=3');
  assert.equal(first.querySelector('.mod-card__meta').textContent, 'Flood · Critical · 2 hours ago');
  assert.equal(first.querySelector('.mod-card__text').textContent, 'Water on the road 3');
  assert.equal(first.querySelector('.mod-card__signal').textContent, '5 flags · mostly False or a hoax');
  assert.ok(first.querySelector('.icon-glyph'), 'the type icon the feed uses');
  assert.equal(first.querySelector('.mod-card__mark'), null, 'a public report has no Hidden mark');
  assert.equal(env.card('people', 1).querySelector('.mod-card__mark').textContent, 'Hidden');
  assert.match(env.card('auto', 0).querySelector('.mod-card__signal').textContent, /^Harassment 0\.41$/);
  // Amended 2026-11-27 (owner, quick 261127-kcd review: cards hold no names):
  // a removed card shows the reason only; the item says who removed it.
  assert.equal(env.card('removed', 0).querySelector('.mod-card__signal').textContent, 'Spam');
  assert.equal(env.card('comments', 0).querySelector('.mod-card__signal').textContent, '2 flags');
  assert.equal(env.card('comments', 1).querySelector('.mod-card__signal').textContent, 'Near the line');
  assert.equal(env.card('comments', 1).querySelector('.mod-card__mark').textContent, 'Hidden');

  env.rows.asks.click();
  assert.equal(env.location.search, '?part=asks');
  assert.equal(env.views.asks.view.hidden, false);
  assert.equal(env.doc.byId['mod-empty-asks'].hidden, false, 'an empty part shows its empty line');
});

test('a card opens the whole item with its actions, and Back returns to the list and to the card', async () => {
  const env = await load();
  env.rows.people.click();
  const evt = env.card('people', 1).click();
  assert.equal(evt.defaultPrevented, true);
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=people&item=4');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '2 of 3');
  const row = env.item();
  // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 4/);
  assert.match(row.textContent, /Hidden by flags/);
  assert.match(row.textContent, /Water on the road 4/);
  // Amended 2026-11-27 (owner, quick 261127-kcd): the reasons are labels with their counts, and no sentence counts the flags.
  assert.match(row.textContent, /False or a hoax, 4/);
  assert.doesNotMatch(row.textContent, /flagged this/);
  assert.ok(button(row, 'keep'));
  assert.ok(button(row, 'remove'));
  assert.equal(env.doc.activeElement, env.doc.byId['mod-people-4-name'], 'focus goes to the item heading');

  env.doc.byId['mod-item-view'].querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.doc.activeElement, env.card('people', 1), 'focus goes back to the card');
  // Back from a part on the phone goes to the menu and to its row.
  env.views.people.back.click();
  await flush();
  assert.equal(env.view(), 'menu');
  assert.equal(env.doc.activeElement, env.rows.people);
});

test('a modified click on a card keeps the link (a new tab) and changes nothing', async () => {
  const env = await load();
  env.rows.people.click();
  const evt = env.card('people', 0).click({ metaKey: true });
  assert.equal(evt.defaultPrevented, false);
  assert.equal(env.view(), 'part');
});

test('Back keeps the scroll position of the list', async () => {
  const env = await load();
  env.rows.people.click();
  env.sandbox.scrollY = 640;
  env.card('people', 2).click();
  assert.equal(env.history.state.back, 'list');
  env.history.back();
  await flush();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.scrolls[env.scrolls.length - 1], 640, 'the list returns at the same place');
  assert.equal(env.doc.activeElement, env.card('people', 2));
});

test('Keep and Remove move to the next item in place; after two decisions Back lands on the list', async () => {
  const env = await load();
  env.rows.people.click();
  env.card('people', 0).click();
  const before = env.entries().length;
  button(env.item(), 'keep').click(); decide(env);
  assert.equal(env.fetches[2].url, '/api/moderation/reports/3/keep');
  env.answer(2, 200, { report: report(3) });
  await flush();
  assert.deepEqual(env.toasts, ['Report 3 kept.']);
  assert.equal(env.location.search, '?part=people&item=4', 'the next item opens');
  assert.equal(env.entries().length, before, 'the move replaced the address');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '1 of 2');
  assert.equal(env.doc.activeElement, env.doc.byId['mod-people-4-name']);
  assert.equal(env.doc.byId['mod-count-people'].textContent, '(2)');
  assert.equal(env.doc.byId['mod-menu-count-people'].textContent, ', 2');
  assert.equal(env.cards('people').length, 2);

  button(env.item(), 'remove').click();
  assert.equal(env.box.open, true, 'Remove still opens the Why remove? box');
  env.reasons[0].click();
  env.go.click();
  assert.deepEqual(JSON.parse(env.fetches[3].init.body), { reason: 'spam' });
  env.answer(3, 200, { report: report(4, { moderation: 'removed' }) });
  await flush();
  assert.equal(env.location.search, '?part=people&item=5');
  assert.equal(env.entries().length, before);

  env.history.back();
  await flush();
  assert.equal(env.location.search, '?part=people', 'Back lands on the list, not on a handled item');
  assert.equal(env.view(), 'part');
});

test('after the last item the list shows its empty line, with no extra history entry', async () => {
  const env = await load({ queue: { ...QUEUE, flagged: [report(3)], counts: { ...QUEUE.counts, flagged: 1 } } });
  env.rows.people.click();
  env.card('people', 0).click();
  const entries = env.entries();
  button(env.item(), 'keep').click(); decide(env);
  env.answer(2, 200, { report: report(3) });
  await flush();
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.doc.byId['mod-empty-people'].hidden, false);
  assert.equal(env.doc.byId['mod-menu-count-people'].hidden, true, 'the count left the menu at 0');
  assert.equal(env.doc.activeElement, env.views.people.heading);
  assert.deepEqual(env.entries(), entries, 'the list entry was returned to, not added');
});

test('a 409 says Already handled, reads the lists again and moves on to the next item', async () => {
  const env = await load();
  env.rows.people.click();
  env.card('people', 0).click();
  button(env.item(), 'keep').click(); decide(env);
  env.answer(2, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.match(env.item().textContent, /Already handled\./);
  assert.ok(env.toasts.includes('Already handled.'));
  assert.equal(env.fetches[3].url, '/api/moderation/queue');
  env.answer(3, 200, { ...QUEUE, flagged: [report(4), report(5)], counts: { ...QUEUE.counts, flagged: 2 } });
  await flush();
  env.answer(4, 200, { comments: COMMENTS });
  await flush();
  assert.equal(env.location.search, '?part=people&item=4');
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 4/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
  assert.equal(env.doc.activeElement, env.doc.byId['mod-people-4-name']);
});

test('an answer that comes after the moderator went Back leaves the view where it is', async () => {
  const env = await load();
  env.rows.people.click();
  env.card('people', 0).click();
  button(env.item(), 'keep').click(); decide(env);
  env.doc.byId['mod-item-view'].querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.location.search, '?part=people');
  const entries = env.entries();
  env.answer(2, 200, { report: report(3) });
  await flush();
  assert.equal(env.view(), 'part', 'the list stays');
  assert.equal(env.location.search, '?part=people');
  assert.deepEqual(env.entries(), entries, 'no address was written');
  assert.equal(env.cards('people').length, 2, 'the list is drawn without the decided report');
  assert.deepEqual(env.toasts, ['Report 3 kept.']);
});

test('an Already handled answer after the moderator opened another item does not move them', async () => {
  const env = await load();
  env.rows.people.click();
  env.card('people', 0).click();
  button(env.item(), 'keep').click(); decide(env);
  env.doc.byId['mod-item-view'].querySelector('button[data-mod-back]').click();
  await flush();
  env.card('people', 2).click();
  assert.equal(env.location.search, '?part=people&item=5');
  env.answer(2, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  env.answer(3, 200, { ...QUEUE, flagged: [report(4), report(5)], counts: { ...QUEUE.counts, flagged: 2 } });
  await flush();
  env.answer(4, 200, { comments: COMMENTS });
  await flush();
  assert.equal(env.location.search, '?part=people&item=5', 'the item the moderator opened stays');
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 5/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
});

test('a comment decision moves on to the next comment', async () => {
  const env = await load();
  env.rows.comments.click();
  env.card('comments', 0).click();
  assert.match(env.doc.byId['mod-item-name'].textContent, /Comment 31/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
  assert.match(env.item().textContent, /Flood report 3/);
  env.item().querySelector('button[data-mod-comment-action="keep"]').click(); decide(env);
  assert.equal(env.fetches[2].url, '/api/moderation/comments/31/keep');
  env.answer(2, 200, {});
  await flush();
  assert.equal(env.location.search, '?part=comments&item=32');
  assert.equal(env.doc.byId['mod-count-comments'].textContent, '(1)');
});

test('the address: an unknown part, an unknown item and a non number item', async () => {
  let env = await load({ search: '?part=nope' });
  assert.equal(env.view(), 'menu');
  assert.equal(env.location.search, '', 'an unknown part is put right');

  env = await load({ search: '?part=people&item=999' });
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people');
  const gone = env.root.querySelectorAll('.mod-gone').filter((el) => el.shown);
  assert.equal(gone.length, 1);
  assert.equal(gone[0].textContent, 'That item is no longer in this list.');

  env = await load({ search: '?part=people&item=4abc' });
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.root.querySelectorAll('.mod-gone').filter((el) => el.shown).length, 0);

  env = await load({ search: '?part=%3Cimg%20src%3Dx%3E&item=-1' });
  assert.equal(env.view(), 'menu');
  const all = (el) => [el, ...el.children.flatMap(all)];
  assert.ok(all(env.root).every((el) => !/img/.test(el.own)), 'nothing from the address is written to the page');
});

test('a reload on an item opens it once the lists are in', async () => {
  const env = await load({ search: '?part=people&item=5', hold: true });
  assert.equal(env.view(), 'part', 'the list shows while the lists load');
  env.answer(0, 200, QUEUE);
  await flush();
  env.answer(1, 200, { comments: COMMENTS });
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=people&item=5');
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 5/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
  // Back from a reloaded item has no list entry behind it, so it replaces.
  env.doc.byId['mod-item-view'].querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.history.left, undefined, 'Back never leaves the page');
  assert.equal(env.doc.activeElement, env.card('people', 2), 'focus goes to the card of the item');
});

test('the laptop opens the first part with items and writes it in the address', async () => {
  const env = await load({ laptop: true, queue: { ...QUEUE, flagged: [], counts: { ...QUEUE.counts, flagged: 0 } } });
  assert.equal(env.view(), 'part');
  assert.equal(env.location.search, '?part=check', 'Flagged by people is empty, so the next part in menu order');
  assert.equal(env.entries().length, 1, 'replaced, not pushed');
  const empty = await load({ laptop: true, queue: { asks: [], review: [], flagged: [], pending: [], removed: [], counts: {} }, comments: [] });
  assert.equal(empty.location.search, '?part=people', 'with every list empty, Flagged by people');
});

test('Find a report opens the found report as an item, and Back returns to the Find view', async () => {
  const env = await load();
  env.rows.find.click();
  env.doc.byId['mod-find'].value = '/?report=0042';
  env.doc.byId['mod-find-form'].fire('submit');
  assert.equal(env.fetches[2].url, '/api/moderation/reports/42');
  env.answer(2, 200, { report: report(42), lists: ['flagged'] });
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=find&item=42');
  assert.equal(env.doc.byId['mod-item-place'].textContent, 'Found report 42.');
  assert.ok(button(env.item(), 'keep'), 'a report on a list keeps Keep, as the Find result did');
  assert.ok(button(env.item(), 'remove'));
  env.doc.byId['mod-item-view'].querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.location.search, '?part=find');
  assert.equal(env.views.find.view.hidden, false);
});

test('a reload on a found report looks it up again', async () => {
  const env = await load({ search: '?part=find&item=42' });
  const look = env.fetches.find((f) => f.url === '/api/moderation/reports/42');
  assert.ok(look, 'the report is looked up again');
  look.resolve({ ok: true, status: 200, json: async () => ({ report: report(42), lists: [] }) });
  await flush();
  assert.equal(env.view(), 'item');
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 42/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
});

test('the Ratings view shows its section and its form', async () => {
  const env = await load();
  env.rows.ratings.click();
  assert.equal(env.location.search, '?part=ratings');
  assert.equal(env.views.ratings.view.hidden, false);
  assert.equal(env.doc.byId['mod-ratings-form'].shown, true);
  env.doc.byId['mod-ratings-name'].value = 'ravi.k';
  env.doc.byId['mod-ratings-form'].fire('submit');
  assert.equal(env.fetches[2].url, '/api/moderation/people/ravi.k/ratings');
});

test('a list at the server cap says Showing the first 100.', async () => {
  const many = Array.from({ length: 100 }, (_, i) => report(100 + i));
  const env = await load({ queue: { ...QUEUE, flagged: many, counts: { ...QUEUE.counts, flagged: 140 } } });
  assert.equal(env.cards('people').length, 100);
  const cap = env.root.querySelectorAll('.mod-cap').filter((el) => !el.hidden);
  assert.equal(cap.length, 1);
  assert.equal(cap[0].textContent, 'Showing the first 100.');
  assert.equal(env.doc.byId['mod-count-people'].textContent, '(140)', 'the heading keeps the server count');
});

// Review fixes, 2026-11-25 (review of quick 261125-mds).

test('a card keeps its age in one piece and puts the Hidden mark on line 3', async () => {
  const env = await load();
  const first = env.card('people', 0);
  assert.equal(first.querySelector('.mod-card__age').textContent, '2 hours ago');
  const mark = env.card('people', 1).querySelector('.mod-card__mark');
  assert.ok(mark.closest('.mod-card__foot'), 'the Hidden mark sits on the signal line');
  assert.equal(mark.closest('.mod-card__top'), null, 'line 1 holds no Hidden mark');
  assert.equal(env.card('comments', 0).querySelector('.mod-card__age').textContent, '2 hours ago');
});

test('Forward from the menu into a list puts focus on the card it was left from', async () => {
  const env = await load();
  env.rows.people.click();
  env.sandbox.scrollY = 640;
  env.card('people', 2).click();
  env.history.back();
  await flush();
  env.views.people.back.click();
  await flush();
  assert.equal(env.view(), 'menu');
  env.history.forward();
  await flush();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.scrolls[env.scrolls.length - 1], 640);
  assert.equal(env.doc.activeElement, env.card('people', 2), 'focus is on the card, not an off screen heading');
});

test('Back after the last card was decided opens the list at its top on its heading', async () => {
  const env = await load();
  env.rows.people.click();
  env.sandbox.scrollY = 640;
  env.card('people', 2).click();
  button(env.item(), 'keep').click(); decide(env);
  env.answer(2, 200, { report: report(5) });
  await flush();
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.scrolls[env.scrolls.length - 1], 0);
  assert.equal(env.doc.activeElement, env.views.people.heading);
});

test('after the last loaded item of a list over the cap, the lists are read again and the next item opens', async () => {
  const env = await load({ queue: { ...QUEUE, flagged: [report(3)], counts: { ...QUEUE.counts, flagged: 5 } } });
  env.rows.people.click();
  env.card('people', 0).click();
  const entries = env.entries().length;
  button(env.item(), 'keep').click(); decide(env);
  env.answer(2, 200, { report: report(3) });
  await flush();
  assert.equal(env.fetches[3].url, '/api/moderation/queue', 'the lists are read again');
  env.answer(3, 200, { ...QUEUE, flagged: [report(6), report(7)], counts: { ...QUEUE.counts, flagged: 4 } });
  await flush();
  env.answer(4, 200, { comments: COMMENTS });
  await flush();
  assert.equal(env.location.search, '?part=people&item=6');
  assert.equal(env.entries().length, entries, 'the move replaced the address');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '1 of 2');
  assert.equal(env.doc.activeElement, env.doc.byId['mod-people-6-name']);
  env.history.back();
  await flush();
  assert.equal(env.location.search, '?part=people', 'Back lands on the list');
});

test('a list whose count disagrees with what it sends reads again once, then says how many are left', async () => {
  const env = await load({ queue: { ...QUEUE, flagged: [report(3)], counts: { ...QUEUE.counts, flagged: 5 } } });
  env.rows.people.click();
  env.card('people', 0).click();
  button(env.item(), 'keep').click(); decide(env);
  env.answer(2, 200, { report: report(3) });
  await flush();
  env.answer(3, 200, { ...QUEUE, flagged: [], counts: { ...QUEUE.counts, flagged: 4 } });
  await flush();
  env.answer(4, 200, { comments: COMMENTS });
  await flush();
  assert.equal(env.fetches.length, 5, 'no second read of the lists');
  assert.equal(env.location.search, '?part=people');
  assert.equal(env.view(), 'part');
  assert.equal(env.doc.byId['mod-empty-people'].hidden, true, 'no empty line while the server counts more');
  const cap = env.root.querySelectorAll('.mod-cap').filter((el) => el.shown);
  assert.equal(cap.length, 1);
  assert.equal(cap[0].textContent, '4 more. Refresh lists to see them.');
});

// Quick 261126-vx7 (owner 2026-11-26, "i think we should have like have an
// option get me back to the list"): the main page link carries the list it
// was opened from, so the page it opens can draw Back to list.
// Amended 2026-11-30 (owner, quick 261130-klk): its words are View on the map,
// after the map pin icon.
const mainLink = (row) => row.querySelector('a.mod-row__link');

test('View on the map carries the open list, check for the check list', async () => {
  const queue = {
    ...QUEUE,
    asks: [report(41, { ask_note: 'Please look again' })],
    pending: [report(51)],
    flagged: [...QUEUE.flagged, report(6, { view: 'resolved' })],
    counts: { ...QUEUE.counts, asks: 1, pending: 1, flagged: 4 },
  };
  const cases = [['people', 3, '/?report=3&list=people'], ['check', 21, '/?report=21&list=check'],
    ['asks', 41, '/?report=41&list=asks'], ['pending', 51, '/?report=51&list=pending'],
    ['people', 6, '/profile?part=ended&report=6&list=people']];
  // Amended 2026-11-30 (owner, quick 261130-vb9: the button says "View on the
  // map" but opens My activity, Ended): an ended report's button reads See the
  // ended report with the history icon; its href is unchanged.
  for (const [part, id, want] of cases) {
    const env = await load({ search: '?part=' + part + '&item=' + id, queue });
    assert.equal(env.view(), 'item', part + ' ' + id);
    const link = mainLink(env.item());
    assert.ok(link, part + ' ' + id + ' has a main page link');
    assert.equal(link.getAttribute('href'), want);
    const ended = want.indexOf('/profile?part=ended') === 0;
    const words = ended ? 'See the ended report' : 'View on the map';
    assert.equal(link.textContent, words);
    assert.equal(link.tagName, 'A');
    assert.equal(link.children.length, 2, 'the icon and the words');
    assert.equal(link.children[0].className, ended ? 'auth-icon auth-icon--history' : 'auth-icon auth-icon--map-pin');
    assert.equal(link.children[0].getAttribute('aria-hidden'), 'true');
    assert.equal(link.children[1].textContent, words);
  }
  // A report the public does not see still has no link.
  const hidden = await load({ search: '?part=people&item=4', queue });
  assert.equal(mainLink(hidden.item()), null, 'Hidden by flags draws no main page link');
  const removed = await load({ search: '?part=removed&item=9', queue });
  assert.equal(mainLink(removed.item()), null, 'Removed draws no main page link');
});

// Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me see
// the main report"): a comment item shows the report it is on under its facts
// line, and the button to it, which names the comment and a reply's thread.
const onReport = (row) => row.querySelector('.mod-row__on-report');
const vb9Comment = (over = {}) => ({
  id: 12, report_id: 3, category: 'flood', words: 'Not true any more', at: '2026-11-25T10:00:00Z', reasons: ['Flagged by people'],
  flag_reasons: [], flags: 1, held: false,
  report: { id: 3, category: 'flood', severity: 'medium', description: 'Water on <b>the</b> road', serious: false, moderation: 'clear', view: 'active', visibility_word: 'Showing' },
  ...over,
});

test('vb9: a comment item shows On the report:, the words, the meta and View on the map', async () => {
  // Quick 261201-mbu: a poster, so the item has its Posted by line.
  const env = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ posted_by: 'mbu_author' })] });
  assert.equal(env.view(), 'item');
  const block = onReport(env.item());
  assert.ok(block, 'the report block');
  // Amended 2026-12-02 (owner, quick 261202-mci): the block is the On the
  // report part, under its label, after Why it's here and before Keep and
  // Remove, and the button is back under the report's words it belongs to.
  assert.equal(block.children[0].textContent, 'On the report');
  assert.equal(block.children[1].textContent, 'Water on <b>the</b> road', 'words go in as text');
  assert.equal(block.children[1].children.length, 0);
  assert.equal(block.children[2].textContent, 'Flood · Medium');
  const link = mainLink(env.item());
  assert.equal(link.getAttribute('href'), '/?report=3&list=comments&comment=12');
  assert.equal(link.children[0].className, 'auth-icon auth-icon--map-pin');
  assert.equal(link.children[1].textContent, 'View on the map');
  const kids = block.parentNode.children;
  const at = (el) => kids.indexOf(el);
  assert.ok(at(block) > at(kids.find((el) => el.className.split(' ')[0] === 'mod-row__evidence')), 'after Why it\'s here');
  assert.ok(at(block) < at(kids.find((el) => el.className === 'mod-row__actions')), 'before Keep and Remove');
  assert.ok(link.parentNode === block, 'the button is in the report part');
  assert.ok(block.children[block.children.length - 1] === link, 'under the words');
  assert.equal(env.item().querySelectorAll('a.mod-row__link').length, 1, 'one button');

  const reply = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ thread_id: 9 })] });
  assert.equal(mainLink(reply.item()).getAttribute('href'), '/?report=3&list=comments&comment=12&thread=9');
});

test('vb9: an ended report says See the ended report; a removed or hidden one has its line and no button', async () => {
  const ended = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ thread_id: 9, report: { ...vb9Comment().report, view: 'past', visibility_word: 'Expired' } })] });
  const link = mainLink(ended.item());
  assert.equal(link.getAttribute('href'), '/profile?part=ended&report=3&list=comments');
  assert.equal(link.children[0].className, 'auth-icon auth-icon--history');
  assert.equal(link.children[1].textContent, 'See the ended report');

  const removed = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ report: { ...vb9Comment().report, moderation: 'removed', view: 'none', visibility_word: undefined } })] });
  assert.equal(mainLink(removed.item()), null);
  assert.equal(onReport(removed.item()).querySelector('.mod-row__on-report-state').textContent, 'The report was removed');
  assert.equal(onReport(removed.item()).children[1].textContent, 'Water on <b>the</b> road', 'its words still show');

  const hidden = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ report: { ...vb9Comment().report, moderation: 'review' } })] });
  assert.equal(mainLink(hidden.item()), null);
  assert.equal(onReport(hidden.item()).querySelector('.mod-row__on-report-state').textContent, 'The report is hidden');

  // Amended 2026-12-02 (owner, quick 261202-mci): no report object draws the part
  // with the report's name only, and no button.
  const none = await load({ search: '?part=comments&item=12', comments: [vb9Comment({ report: undefined })] });
  assert.deepEqual(onReport(none.item()).children.map((c) => c.textContent), ['On the report', 'Flood report 3']);
  assert.equal(mainLink(none.item()), null);
});

test('a found report links with list=find', async () => {
  const env = await load();
  env.rows.find.click();
  env.doc.byId['mod-find'].value = '42';
  env.doc.byId['mod-find-form'].fire('submit');
  env.answer(2, 200, { report: report(42), lists: [] });
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(mainLink(env.item()).getAttribute('href'), '/?report=42&list=find');
});

// Quick 261126-w3y (owner 2026-11-26, "yeah do both"): the one item view says
// who posted and who flagged, in two lines right after the meta line; the
// cards never name anyone. Kept in one block at the end of this file.
// Amended 2026-11-27 (owner, quick 261127-kcd): the two lines now sit right
// under the item's words, before the evidence and the meta line.

const w3yPeople = (row) => row.querySelectorAll('.mod-row__people').map((el) => el.textContent);
// Amended 2026-11-27 (owner, quick 261127-kcd: the words first, "then who
// reported it and who flagged"): the two lines sit in the who group right
// under the item's words, inside the lead group, with the class
// mod-row__people only. w3yLead answers the words, then each who line.
const w3yLead = (row) => {
  const lead = row.children[0];
  assert.equal(lead.className, 'mod-row__lead', 'the row starts with its lead group');
  // Quick 261201-mbu: the map button, when there is one, sits between the
  // words and who.
  const [text, ...rest] = lead.children;
  const who = rest.find((c) => c.className === 'mod-row__who');
  return [text.className + '|' + text.textContent, ...(who ? who.children.map((c) => c.className + '|' + c.textContent) : [])];
};
async function w3yOpenFlagged(over) {
  const env = await load({ queue: { ...QUEUE, flagged: [report(3, over)], counts: { ...QUEUE.counts, flagged: 1 } } });
  env.rows.people.click();
  env.card('people', 0).click();
  return env.item();
}

test('w3y: a flagged report item says the text, then Posted by, then Flagged by', async () => {
  const row = await w3yOpenFlagged({ posted_by: 'v8n_author', flagged_by: ['v8n_target', 'v8n_walker', 'v8n_reader'],
    flags: { total: 3, reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 3 }], notes: [] } });
  const after = w3yLead(row);
  assert.equal(after[0], 'mod-row__text|Water on the road 3');
  assert.equal(after[1], 'mod-row__people|Posted by v8n_author');
  assert.equal(after[2], 'mod-row__people|Flagged by v8n_target, v8n_walker and v8n_reader');
  assert.equal(row.querySelectorAll('.mod-row__people').length, 2);
});

test('w3y: the Flagged by wording for 0, 1, 2, 3 and more names', async () => {
  const twenty = Array.from({ length: 20 }, (_, i) => 'n' + String(i + 1).padStart(2, '0'));
  const cases = [
    [[], 0, null],
    [['a'], 1, 'Flagged by a'],
    [['a', 'b'], 2, 'Flagged by a and b'],
    [['a', 'b', 'c'], 3, 'Flagged by a, b and c'],
    [['a', 'b', 'c', 'd', 'e'], 5, 'Flagged by a, b, c and 2\u00a0more'],
    [twenty, 25, 'Flagged by n01, n02, n03 and 22\u00a0more'],
    [['a'], 5, 'Flagged by a and 4\u00a0more'],
    [['a', 'b'], 1, 'Flagged by a and b'],
    [['New member', 'New member'], 3, 'Flagged by New member, New member and 1\u00a0more'],
    [['', 7, null, 'a'], 1, 'Flagged by a'],
  ];
  for (const [names, total, want] of cases) {
    const row = await w3yOpenFlagged({ posted_by: 'v8n_author', flagged_by: names, flags: { total, reasons: [], notes: [] } });
    const lines = w3yPeople(row);
    assert.equal(lines[0], 'Posted by v8n_author');
    assert.deepEqual(lines.slice(1), want === null ? [] : [want], JSON.stringify(names) + ' of ' + total);
  }
});

test('w3y: no Posted by line without a name, and the placeholders are drawn as sent', async () => {
  let row = await w3yOpenFlagged({ flagged_by: ['v8n_reader'] });
  assert.deepEqual(w3yPeople(row), ['Flagged by v8n_reader and 4\u00a0more']);
  row = await w3yOpenFlagged({ posted_by: '', flagged_by: [] });
  assert.deepEqual(w3yPeople(row), []);
  row = await w3yOpenFlagged({ posted_by: 'New member', flagged_by: ['Deleted account', 'New member'], flags: { total: 2, reasons: [], notes: [] } });
  assert.deepEqual(w3yPeople(row), ['Posted by New member', 'Flagged by Deleted account and New member']);
  row = await w3yOpenFlagged({ posted_by: 'Deleted account' });
  assert.deepEqual(w3yPeople(row), ['Posted by Deleted account']);
});

test('w3y: an item from Flagged by the check and a found report also show Flagged by', async () => {
  const env = await load({ queue: { ...QUEUE, review: [report(21, { scores: { harassment: 0.41 }, posted_by: 'v8n_author', flagged_by: ['v8n_walker'], flags: { total: 1, reasons: [], notes: [] } })] } });
  env.rows.check.click();
  env.card('auto', 0).click();
  assert.deepEqual(w3yPeople(env.item()), ['Posted by v8n_author', 'Flagged by v8n_walker']);

  env.rows.find.click();
  env.doc.byId['mod-find'].value = '42';
  env.doc.byId['mod-find-form'].fire('submit');
  const at = env.fetches.findIndex((f) => f.url === '/api/moderation/reports/42');
  env.answer(at, 200, { report: report(42, { posted_by: 'v8n_author', flagged_by: ['a', 'b'] }), lists: ['flagged'] });
  await flush();
  assert.equal(env.view(), 'item');
  assert.deepEqual(w3yPeople(env.item()), ['Posted by v8n_author', 'Flagged by a, b and 3\u00a0more']);
});

test('w3y: a comment item says its words, then Posted by and Flagged by', async () => {
  const comments = [{ ...COMMENTS[0], posted_by: 'v8n_reader', flagged_by: ['v8n_target', 'v8n_walker'] }, COMMENTS[1]];
  const env = await load({ comments });
  env.rows.comments.click();
  env.card('comments', 0).click();
  // Amended 2026-12-02 (owner, quick 261202-mci): the Comment part has its
  // label, the words as a quote, then by and the age in place of Posted by,
  // then Flagged by, all in the who group.
  const lead = env.item().children[0];
  assert.deepEqual(lead.children.map((c) => c.className + '|' + c.textContent).slice(0, 2),
    ['mod-part__label|Comment', 'mod-row__text mod-row__text--comment|Not true any more']);
  assert.deepEqual(lead.querySelector('.mod-row__who').children.map((c) => c.className + '|' + c.textContent),
    ['mod-row__byline|by v8n_reader · 2 hours ago', 'mod-row__people|Flagged by v8n_target and v8n_walker']);
});

test('w3y: no card of any part names anyone, with names in the data', async () => {
  const named = { posted_by: 'v8n_author', flagged_by: ['v8n_target', 'v8n_walker'] };
  const queue = {
    asks: [report(41, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', ...named })],
    review: [report(21, { scores: { harassment: 0.41 }, ...named })],
    flagged: [report(3, named), report(4, named)],
    pending: [report(51, named)],
    removed: [report(9, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', decided_action: 'remove', decided_by: 'Asha', ...named })],
    counts: { asks: 1, review: 1, flagged: 2, pending: 1, removed: 1 }
  };
  const comments = COMMENTS.map((c) => ({ ...c, posted_by: 'v8n_reader', flagged_by: ['v8n_target'] }));
  const env = await load({ queue, comments });
  for (const [part, slug] of [['people', 'people'], ['check', 'auto'], ['comments', 'comments'], ['asks', 'asks'], ['pending', 'pending'], ['removed', 'removed']]) {
    env.rows[part].click();
    const cards = env.cards(slug);
    assert.ok(cards.length > 0, part + ' has cards');
    for (const card of cards) {
      const text = card.textContent;
      assert.ok(!text.includes('v8n_'), part + ' card names someone: ' + text);
      assert.ok(!text.includes('Posted by'), part + ' card: ' + text);
      assert.ok(!/Flagged by (?!people)/.test(text), part + ' card: ' + text);
      assert.equal(card.querySelectorAll('.mod-row__people').length, 0);
    }
  }
});

test('w3y: a name that looks like markup is drawn as plain text and adds no element', async () => {
  const bad = '<img src=x onerror=alert(1)>';
  const row = await w3yOpenFlagged({ posted_by: bad, flagged_by: [bad], flags: { total: 1, reasons: [], notes: [] } });
  const lines = row.querySelectorAll('.mod-row__people');
  assert.deepEqual(lines.map((l) => l.textContent), ['Posted by ' + bad, 'Flagged by ' + bad]);
  lines.forEach((l) => assert.equal(l.children.length, 0, 'the line holds text only'));
  assert.equal(row.querySelectorAll('img').length, 0);
});

// Quick 261127-kcd (owner 2026-11-27: "can you make the complain in bold and
// that should be the first thing to be seen clearly and then who reported it
// and who flagged and i think we can display it better without using too much
// text", and "all the text in the moderator page is like too small with no
// designing rules"): every part's item reads in one order: the words, then
// who, then the evidence as labels, then one quiet line with at most one
// chip, then the buttons and the main page link. The name sits in the top row
// beside Back. Kept in one block at the end of this file.
// Amended 2026-11-30 (owner, quick 261130-klk): the map button comes right
// after the facts line, before the message field and the buttons.

const kcdName = (env) => env.doc.byId['mod-item-name'];
const kcdTags = (row) => row.querySelectorAll('.mod-tag').map((t) => t.textContent);
const kcdChips = (row) => row.querySelectorAll('.mod-row__state').map((c) => c.textContent);
const kcdOrder = (row) => row.children.map((c) => c.className.split(' ')[0]);
const KCD_PENDING = [
  report(51, { moderation: 'pending', serious: false, view: 'none', visibility_word: undefined }),
  report(52, { moderation: 'pending', serious: true }),
];
const KCD_QUEUE = {
  ...QUEUE,
  asks: [report(41, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', ask_note: 'Please look again' })],
  pending: KCD_PENDING,
  counts: { ...QUEUE.counts, asks: 1, pending: 2 },
};

async function kcdOpen(part, slug, at = 0, opts = {}) {
  const env = await load({ queue: opts.queue || KCD_QUEUE, comments: opts.comments });
  env.rows[part].click();
  env.card(slug, at).click();
  return env;
}

async function kcdFind(over, lists) {
  const env = await load({ queue: KCD_QUEUE });
  env.rows.find.click();
  env.doc.byId['mod-find'].value = '42';
  env.doc.byId['mod-find-form'].fire('submit');
  const at = env.fetches.findIndex((f) => f.url === '/api/moderation/reports/42');
  env.answer(at, 200, { report: report(42, over), lists });
  await flush();
  return env;
}

// kcdShape checks the slot, the name and the order of the row's groups.
function kcdShape(env, want, label, wantLink) {
  const row = env.item();
  const slot = kcdName(env);
  assert.equal(slot.children.length, 1, label + ': the slot holds one name');
  const name = slot.children[0];
  assert.equal(name.tagName, 'H2', label);
  assert.equal(row.getAttribute('aria-labelledby'), name.id, label + ': the row is named by the heading in the slot');
  assert.equal(row.querySelectorAll('h2').length, 0, label + ': the name is not inside the item');
  assert.deepEqual(kcdOrder(row), want, label);
  const lead = row.children[0];
  assert.equal(lead.children[0].className.split(' ')[0], 'mod-row__text', label + ': the words come first');
  // Quick 261201-mbu (owner 2026-12-01, "can we move that view on the map to
  // somewhere up?"): the map button, when there is one, sits right under the
  // words and before who.
  const rest = lead.children.slice(1).map((c) => c.className);
  const link = rest[0] === 'mod-row__link' ? ['mod-row__link'] : [];
  assert.deepEqual(rest, link.concat(rest.slice(link.length).map(() => 'mod-row__who')), label);
  assert.equal(link.length === 1, wantLink, label + ': the button is in the lead');
}

test('kcd: every part draws its item as words, the link, who, evidence, facts, then the buttons', async () => {
  // Amended 2026-11-27 (owner, quick 261127-kn7): the message field sits right
  // before the buttons on every item that has them.
  // Amended 2026-11-30 (owner, quick 261130-vb9: "we don't have to see it like
  // particularly open all the time"): no item has a message field; the
  // message is typed in the box each decision opens.
  // Amended 2026-12-01 (owner, quick 261201-mbu: "can we move that view on
  // the map to somewhere up?"): the link sits in the lead, under the words.
  const order = ['mod-row__lead', 'mod-row__evidence', 'mod-row__facts', 'mod-row__actions'];
  kcdShape(await kcdOpen('people', 'people', 0), order, 'people', true);
  kcdShape(await kcdOpen('check', 'auto', 0), order, 'check', true);
  kcdShape(await kcdOpen('pending', 'pending', 0), order, 'pending held', false);
  kcdShape(await kcdOpen('pending', 'pending', 1), order, 'pending serious', true);
  kcdShape(await kcdOpen('asks', 'asks', 0), order, 'asks', false);
  kcdShape(await kcdOpen('removed', 'removed', 0), order, 'removed', false);
  // Amended 2026-12-02 (owner, quick 261202-mci): a comment item reads in
  // three labelled parts, Comment, Why it's here and On the report, then the
  // buttons; the mci tests pin each part.
  assert.deepEqual(kcdOrder((await kcdOpen('comments', 'comments', 0)).item()),
    ['mod-row__lead', 'mod-row__evidence', 'mod-row__on-report', 'mod-row__actions'], 'comments');
  kcdShape(await kcdFind({}, ['flagged']), order, 'find', true);
  // A found removed report has no buttons and no link, and no sentence.
  // Amended 2026-11-27 (owner, quick 261127-kcd review): it shows its reason
  // label, No reason given when the server sends none, as its card does.
  const gone = await kcdFind({ moderation: 'removed', view: 'none', visibility_word: undefined, decided_action: 'remove', decided_by: 'Asha' }, []);
  kcdShape(gone, ['mod-row__lead', 'mod-row__evidence', 'mod-row__facts'], 'find removed', false);
  assert.deepEqual(kcdTags(gone.item()), ['No reason given']);
  assert.deepEqual(kcdChips(gone.item()), ['Removed']);
  assert.deepEqual(gone.item().querySelectorAll('.mod-row__by').map((l) => l.textContent), ['Removed by Asha']);
  // The words, the map button, then the who lines, in order.
  const named = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(3, { posted_by: 'kcd_author', flagged_by: ['kcd_flagger'] })] } });
  const lead = named.item().children[0];
  assert.deepEqual(lead.children.map((c) => c.className + '|' + c.textContent),
    ['mod-row__text|Water on the road 3', 'mod-row__link|View on the map', 'mod-row__who|Posted by kcd_authorFlagged by kcd_flagger and 4 more']);
});

test('kcd: an item shows at most one chip, in the agreed order', async () => {
  const cases = [
    [report(61, { moderation: 'removed', view: 'none', visibility_word: undefined }), ['Removed']],
    [report(62, { moderation: 'review', view: 'none', visibility_word: undefined }), ['Hidden by flags']],
    [report(63, { moderation: 'pending', serious: false, view: 'none', visibility_word: undefined }), ['Hidden until checked']],
    [report(64, { moderation: 'pending', serious: true }), ['Showing to everyone']],
    [report(65, { being_checked: true }), ['Still showing']],
    [report(66), ['Showing to everyone']],
    [report(67, { view: 'none', visibility_word: undefined }), []],
    [report(68, { moderation: 'review', being_checked: true, view: 'none', visibility_word: 'Showing to everyone' }), ['Hidden by flags']],
  ];
  const queue = { ...QUEUE, flagged: cases.map((c) => c[0]), counts: { ...QUEUE.counts, flagged: cases.length } };
  const env = await load({ queue });
  env.rows.people.click();
  for (const [i, [r, want]] of cases.entries()) {
    env.card('people', i).click();
    assert.deepEqual(kcdChips(env.item()), want, 'report ' + r.id);
    assert.ok(kcdChips(env.item()).length <= 1);
    env.history.back();
    await flush();
  }
  const comments = [{ ...COMMENTS[1], held: true }, { ...COMMENTS[0], held: false }];
  const c = await load({ comments });
  c.rows.comments.click();
  c.card('comments', 0).click();
  assert.deepEqual(kcdChips(c.item()), ['Hidden until checked'], 'a held comment');
  c.history.back();
  await flush();
  c.card('comments', 1).click();
  assert.deepEqual(kcdChips(c.item()), [], 'a comment that is not held');
});

test('kcd: the evidence is labels with counts, notes and captions', async () => {
  const flagged = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(3, { flags: { total: 3,
    reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 2 }, { reason: 'false', label: 'False or a hoax', count: 1 }, { reason: 'other', label: 'Something else', count: 0 }],
    notes: [{ note: 'Not there now', reasons: [{ label: 'False or a hoax' }] }, { note: '', reasons: [] }] } })] } });
  const row = flagged.item();
  // Amended 2026-12-02 (owner, quick 261202-mci): the reasons are plain
  // lines with their counts in the Why it's here part, not chips, and the
  // check's evidence is one plain line; asks and removed keep their labels.
  const counts = (r) => r.querySelectorAll('.mod-why__count').map((li) => li.textContent);
  const lines = (r) => r.querySelectorAll('.mod-why__line').map((p) => p.textContent);
  assert.deepEqual(counts(row), ['Spam or gibberish, 2', 'False or a hoax, 1'], 'a reason under 1 is left out');
  const tag = row.querySelector('.mod-why__count');
  assert.deepEqual(tag.children.map((c) => c.className), ['', 'visually-hidden', 'mod-why__n']);
  assert.equal(row.querySelector('.mod-why__counts').getAttribute('aria-label'), 'Flag reasons');
  const notes = row.querySelector('.mod-flag-notes');
  assert.equal(notes.getAttribute('aria-label'), 'What people wrote');
  // Amended 2026-11-27 (owner, quick 261127-kcd review): both lists state
  // their role, which Safari drops from a list with no bullets, so VoiceOver
  // reads their names.
  assert.equal(row.querySelector('.mod-why__counts').getAttribute('role'), 'list');
  assert.equal(notes.getAttribute('role'), 'list');
  // Amended 2026-12-02 (owner, quick 261202-mci review): a note is the
  // quoted note alone, with no caption repeating the reasons.
  assert.deepEqual(notes.children.map((n) => n.children.map((c) => c.className + '|' + c.textContent)),
    [['mod-flag-note__text|Not there now']]);
  assert.doesNotMatch(row.textContent, /What people wrote|flagged this/);

  const words = await kcdOpen('check', 'auto', 0, { queue: { ...KCD_QUEUE, review: [report(22, { model: 'pinalert-wordlist-7', scores: { profanity: 0.5 } })] } });
  assert.deepEqual(lines(words.item()), ['Word check: Swearing']);
  assert.equal(words.item().querySelectorAll('details').length, 0, 'no Show all scores for the word check');
  assert.doesNotMatch(words.item().querySelector('.mod-row__evidence').textContent, /[0-9]/, 'no number for the word check');

  const scored = await kcdOpen('check', 'auto', 0);
  assert.deepEqual(lines(scored.item()), ['Text check: Harassment 0.41, Violence 0.20']);
  const details = scored.item().querySelector('details');
  assert.ok(details, 'another model keeps Show all scores');
  assert.equal(details.querySelector('summary').textContent, 'Show all scores');

  const pending = await kcdOpen('pending', 'pending', 0);
  assert.deepEqual(lines(pending.item()), ['Word check did not finish']);
  assert.deepEqual(pending.item().querySelectorAll('.mod-why__sub').map((p) => p.textContent), ['Waiting 2 hours']);

  const ask = await kcdOpen('asks', 'asks', 0);
  assert.deepEqual(kcdTags(ask.item()), ['False']);
  assert.equal(ask.item().querySelector('.mod-tags').getAttribute('aria-label'), 'Why it was removed');
  assert.deepEqual(ask.item().querySelector('.mod-row__ask-note').children.map((c) => c.textContent), ["Author's note", 'Please look again']);

  const removed = await kcdOpen('removed', 'removed', 0);
  assert.deepEqual(kcdTags(removed.item()), ['Spam']);
  // Every list of labels states its role (quick 261127-kcd review).
  for (const env of [words, scored, pending, ask, removed]) {
    env.item().querySelectorAll('.mod-tags').forEach((l) => assert.equal(l.getAttribute('role'), 'list'));
  }
  // Amended 2026-11-27 (owner, quick 261127-kcd review): a removal with no
  // known reason says No reason given in the item, as its card does.
  const bare = await kcdOpen('removed', 'removed', 0, { queue: { ...KCD_QUEUE,
    removed: [report(9, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: '' })] } });
  assert.equal(bare.card('removed', 0).querySelector('.mod-card__signal').textContent, 'No reason given');
  assert.deepEqual(kcdTags(bare.item()), ['No reason given']);
  const foundFalse = await kcdFind({ moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false' }, []);
  assert.deepEqual(kcdTags(foundFalse.item()), ['False'], 'a found removed report shows its reason');
  assert.equal(foundFalse.item().querySelectorAll('button').length, 0, 'and still no Restore or other button');

  const comment = await kcdOpen('comments', 'comments', 0, { comments: [{ ...COMMENTS[0], flag_reasons: ['Spam or gibberish', 'False or a hoax'], needs_review: true, held: true }, COMMENTS[1]] });
  // A held comment has no settled check result, so no check line.
  assert.deepEqual(lines(comment.item()), ['Flagged by 2 people', 'Word check did not finish']);
  assert.deepEqual(counts(comment.item()), ['Spam or gibberish', 'False or a hoax']);
  assert.equal(comment.item().querySelector('.mod-why__counts').getAttribute('role'), 'list');
  const plain = await kcdOpen('comments', 'comments', 1);
  assert.deepEqual(lines(plain.item()), ['Word check did not finish'], 'a held comment nobody flagged');
});

test('kcd: no item says what its buttons do; only a report flags hid keeps its one note', async () => {
  const does = /Keep clears|Remove hides|tells the author|Keep lets|Keep shows/;
  const seen = [];
  for (const [part, slug, n] of [['people', 'people', 3], ['check', 'auto', 1], ['pending', 'pending', 2], ['asks', 'asks', 1], ['removed', 'removed', 1], ['comments', 'comments', 2]]) {
    for (let i = 0; i < n; i += 1) {
      const env = await kcdOpen(part, slug, i);
      const row = env.item();
      assert.doesNotMatch(row.textContent, does, part + ' ' + i);
      assert.doesNotMatch(row.textContent, /Removed after review|The check scored|hasn't finished|Why: |Note: /, part + ' ' + i);
      seen.push([part + ' ' + i, row.querySelectorAll('.mod-row__keep-note').map((p) => p.textContent)]);
    }
  }
  const withNote = seen.filter(([, notes]) => notes.length > 0);
  assert.deepEqual(withNote, [['people 1', ["Once kept, flags can't hide it again."]]], 'only report 4, hidden by flags');
  const find = await kcdFind({}, ['flagged']);
  assert.doesNotMatch(find.item().textContent, does);
});

test('kcd: the name slot is emptied and filled again on every draw', async () => {
  const env = await kcdOpen('people', 'people', 0);
  assert.equal(kcdName(env).textContent, 'Report 3');
  env.history.back();
  await flush();
  env.card('people', 1).click();
  assert.equal(kcdName(env).children.length, 1);
  assert.equal(kcdName(env).textContent, 'Report 4');

  const keep = await kcdOpen('people', 'people', 0);
  button(keep.item(), 'keep').click(); decide(keep);
  keep.answer(2, 200, { report: report(3) });
  await flush();
  assert.equal(keep.location.search, '?part=people&item=4');
  assert.equal(kcdName(keep).children.length, 1);
  assert.equal(kcdName(keep).textContent, 'Report 4', 'after Keep moves on');

  const handled = await kcdOpen('people', 'people', 0);
  button(handled.item(), 'keep').click(); decide(handled);
  handled.answer(2, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  handled.answer(3, 200, { ...KCD_QUEUE, flagged: [report(4), report(5)], counts: { ...KCD_QUEUE.counts, flagged: 2 } });
  await flush();
  handled.answer(4, 200, { comments: COMMENTS });
  await flush();
  assert.equal(kcdName(handled).children.length, 1);
  assert.equal(kcdName(handled).textContent, 'Report 4', 'after a 409');

  const stale = await kcdOpen('people', 'people', 0);
  stale.history.pushState(null, '', '?part=people&item=999');
  stale.history.back();
  await flush();
  stale.history.forward();
  await flush();
  assert.equal(kcdName(stale).children.length, 0, 'an item that is gone leaves no name behind');
  const cold = await load({ queue: KCD_QUEUE, search: '?part=people&item=999' });
  assert.equal(kcdName(cold).children.length, 0);
});

test('kcd: names appear only in the who group, never beside a reason, a note or the facts', async () => {
  const named = { posted_by: 'kcd_author', flagged_by: ['kcd_flagger', 'kcd_walker'], decided_action: 'remove', decided_by: 'kcd_mod',
    flags: { total: 2, reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 2 }], notes: [{ note: 'Fake', reasons: [{ label: 'Spam or gibberish' }] }] } };
  const queue = { ...KCD_QUEUE, flagged: [report(3, named)], review: [report(21, { scores: { hate: 0.6 }, ...named })] };
  const comments = [{ ...COMMENTS[0], posted_by: 'kcd_author', flagged_by: ['kcd_flagger'] }];
  const opened = [await kcdOpen('people', 'people', 0, { queue }), await kcdOpen('check', 'auto', 0, { queue }),
    await kcdOpen('comments', 'comments', 0, { comments }), await kcdFind(named, ['flagged'])];
  opened.forEach((env, i) => {
    const row = env.item();
    ['.mod-row__evidence', '.mod-row__facts'].forEach((sel) => {
      const part = row.querySelector(sel);
      if (part) {
        assert.ok(!/kcd_/.test(part.textContent), i + ' ' + sel + ': ' + part.textContent);
      }
    });
    assert.ok(/kcd_author/.test(row.querySelector('.mod-row__who').textContent), String(i));
  });
});

test('kcd: the cards say Swearing for the word check, keep the removed line and hold no button or name', async () => {
  const queue = { ...KCD_QUEUE, review: [report(22, { model: 'pinalert-wordlist-3', scores: { profanity: 0.5 }, posted_by: 'kcd_author' })] };
  const env = await load({ queue });
  env.rows.check.click();
  const check = env.cards('auto')[0].textContent;
  assert.match(check, /Swearing/);
  assert.doesNotMatch(check, /0\.50|profanity/);
  env.rows.removed.click();
  // Amended 2026-11-27 (owner, quick 261127-kcd review: cards hold no names):
  // the removed card says the reason only, never who removed it.
  assert.match(env.cards('removed')[0].textContent, /Spam/);
  assert.doesNotMatch(env.cards('removed')[0].textContent, /Asha|by /);
  for (const [part, slug] of [['people', 'people'], ['check', 'auto'], ['comments', 'comments'], ['asks', 'asks'], ['pending', 'pending'], ['removed', 'removed']]) {
    env.rows[part].click();
    for (const card of env.cards(slug)) {
      assert.equal(card.querySelectorAll('button').length, 0, part);
      assert.ok(!/kcd_|Posted by/.test(card.textContent), part);
    }
  }
});

test('kcd: View on the map shows only for a report the public can see', async () => {
  const link = (env) => env.item().querySelector('a.mod-row__link');
  assert.equal(link(await kcdOpen('people', 'people', 1)), null, 'hidden by flags');
  assert.equal(link(await kcdOpen('pending', 'pending', 0)), null, 'held while the check waits');
  assert.equal(link(await kcdOpen('removed', 'removed', 0)), null, 'removed');
  assert.equal(link(await kcdFind({ moderation: 'removed', view: 'active' }, [])), null, 'a found removed report');
  const serious = link(await kcdOpen('pending', 'pending', 1));
  assert.ok(serious, 'a serious report shows while the check waits');
  assert.equal(serious.getAttribute('href'), '/?report=52&list=pending');
});

test('kcd: a label or a note that looks like markup is drawn as plain text and adds no element', async () => {
  const bad = '<img src=x onerror=alert(1)>';
  const env = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(3, { flags: { total: 1,
    reasons: [{ reason: 'spam', label: bad, count: 1 }], notes: [{ note: bad, reasons: [{ label: bad }] }] } })] } });
  const row = env.item();
  // Amended 2026-12-02 (owner, quick 261202-mci): the reasons are lines, not chips.
  const counts = (r) => r.querySelectorAll('.mod-why__count').map((li) => li.textContent);
  assert.deepEqual(counts(row), [bad + ', 1']);
  assert.equal(row.querySelector('.mod-why__count').children[0].children.length, 0);
  // Amended 2026-12-02 (owner, quick 261202-mci review): a note has no
  // reason caption now; its own words stay plain text.
  assert.equal(row.querySelectorAll('.mod-flag-note__reasons').length, 0);
  assert.deepEqual(row.querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), [bad]);
  assert.equal(row.querySelectorAll('img').length, 0);
  // Amended 2026-11-30 (owner, quick 261130-lqw: "they should answer what it
  // is"): a comment item now shows its notes too, so its note and its reason
  // line are checked as plain text as well.
  const comment = await kcdOpen('comments', 'comments', 0, { comments: [{ ...COMMENTS[0], flag_reasons: [bad],
    flag_notes: [{ note: bad, reasons: [{ label: bad }] }] }] });
  assert.deepEqual(counts(comment.item()), [bad]);
  assert.equal(comment.item().querySelectorAll('.mod-flag-note__reasons').length, 0);
  assert.deepEqual(comment.item().querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), [bad]);
  assert.equal(comment.item().querySelectorAll('img').length, 0);
});

// Quick 261130-lqw (owner 2026-11-30: "they should answer what it is"): a
// comment item reads like a report item, the reason labels and then What
// people wrote with each note's reason line and its words.
test('lqw: a comment item shows what people wrote under its labels', async () => {
  const env = await kcdOpen('comments', 'comments', 0, { comments: [{ ...COMMENTS[0], flag_reasons: ['Something else'],
    flag_notes: [{ note: 'It is an advert.', reasons: [{ reason: 'other', label: 'Something else' }] }] }] });
  const row = env.item();
  // Amended 2026-12-02 (owner, quick 261202-mci): the notes sit in the
  // people block of Why it's here, under the reason lines.
  const evidence = row.querySelector('.mod-row__evidence');
  assert.deepEqual(evidence.children.map((c) => c.className), ['mod-part__label', 'mod-why']);
  assert.deepEqual(evidence.children[1].children.map((c) => c.className), ['mod-why__line', 'mod-why__counts', 'mod-flag-notes']);
  const notes = evidence.children[1].children[2];
  assert.equal(notes.getAttribute('role'), 'list');
  assert.equal(notes.getAttribute('aria-label'), 'What people wrote');
  // Amended 2026-12-02 (owner, quick 261202-mci review): no reason caption.
  assert.deepEqual(notes.children.map((n) => n.children.map((c) => c.className + '|' + c.textContent)),
    [['mod-flag-note__text|It is an advert.']]);
  assert.doesNotMatch(row.textContent, /What people wrote/);
});

test('lqw: a comment item with no notes draws no notes list', async () => {
  for (const [label, over] of [['missing', {}], ['empty', { flag_notes: [] }], ['blank', { flag_notes: [{ note: '', reasons: [] }] }]]) {
    const item = { ...COMMENTS[0], ...over };
    if (label === 'missing') {
      delete item.flag_notes;
    }
    const env = await kcdOpen('comments', 'comments', 0, { comments: [item] });
    const row = env.item();
    assert.equal(row.querySelector('.mod-flag-notes'), null, label);
    // Amended 2026-12-02 (owner, quick 261202-mci): the reason is a line, not a chip.
    assert.deepEqual(row.querySelectorAll('.mod-why__count').map((li) => li.textContent), ['Spam or gibberish'], label);
  }
});

// Quick 261202-mci (owner 2026-12-02, on a Flagged comments item: "i really
// cant tell what the complaint is and why is it reported and what was that
// comment"): an item reads in labelled parts with plain words. A comment
// item: Comment (the words as a quote, then "by" and the age), Why it's here
// (one plain line per reason, never the bare Near the line tag), On the
// report (its words, type and severity, then the map button), then Keep and
// Remove. A report item keeps its words, button and who, and its evidence is
// the same Why it's here part. Kept in one block at the end of this file.

const mciComment = (over = {}) => ({
  id: 5, report_id: 43, category: 'flood', words: 'Autos are getting through but this crap road has potholes under the water',
  at: '2026-12-02T08:00:00Z', reasons: ['Near the line'], flag_reasons: [], flag_counts: [], flag_notes: [], flags: 0,
  held: false, needs_review: true, model: 'pinalert-wordlist-7', scores: { profanity: 0.5, hate: 0 },
  posted_by: 'voter.b', flagged_by: [],
  report: { id: 43, category: 'flood', severity: 'medium', description: 'Water up to the knees on the slip road below the flyover',
    serious: false, moderation: 'clear', view: 'active', visibility_word: 'Showing to everyone' },
  ...over,
});
const mciOpenComment = async (over) => (await load({ search: '?part=comments&item=5', comments: [mciComment(over)] })).item();
const mciOrder = (row) => row.children.map((c) => c.className.split(' ')[0]);
const mciHeads = (row) => row.querySelectorAll('h3').map((h) => h.textContent);
const mciWhy = (row) => row.querySelector('.mod-row__evidence');
const mciLines = (row) => mciWhy(row).querySelectorAll('.mod-why__line').map((p) => p.textContent);
const mciCounts = (row) => mciWhy(row).querySelectorAll('.mod-why__count').map((li) => li.textContent);
const mciSubs = (row) => mciWhy(row).querySelectorAll('.mod-why__sub').map((p) => p.textContent);

test('mci: a comment item reads Comment, Why it\'s here, On the report, then Keep and Remove', async () => {
  const row = await mciOpenComment();
  assert.deepEqual(mciOrder(row), ['mod-row__lead', 'mod-row__evidence', 'mod-row__on-report', 'mod-row__actions']);
  assert.deepEqual(mciHeads(row), ['Comment', "Why it's here", 'On the report']);
  const ids = new Set();
  row.children.slice(0, 3).forEach((part) => {
    const head = part.children[0];
    assert.equal(head.tagName, 'H3', 'each part starts with its label');
    assert.equal(head.className, 'mod-part__label');
    assert.ok(head.id !== '' && !ids.has(head.id), 'each label has its own id');
    ids.add(head.id);
  });
  // Part 1: the words as a quote, then by and the age, in the who group.
  const lead = row.children[0];
  const quote = lead.children[1];
  assert.equal(quote.tagName, 'BLOCKQUOTE');
  assert.equal(quote.className, 'mod-row__text mod-row__text--comment');
  assert.equal(quote.textContent, 'Autos are getting through but this crap road has potholes under the water');
  const who = lead.children[2];
  assert.equal(who.className, 'mod-row__who');
  assert.deepEqual(who.children.map((c) => c.className + '|' + c.textContent), ['mod-row__byline|by voter.b · 2 hours ago']);
  // Part 2: plain words, not a tag.
  assert.deepEqual(mciLines(row), ['Word check: Swearing']);
  assert.equal(mciWhy(row).querySelectorAll('.mod-tag').length, 0);
  // Part 3: the report's words, its type and severity, then the button.
  const on = row.children[2];
  assert.deepEqual(on.children.map((c) => c.className.split(' ')[0]),
    ['mod-part__label', 'mod-row__on-report-text', 'mod-row__meta', 'mod-row__link']);
  assert.equal(on.children[1].textContent, 'Water up to the knees on the slip road below the flyover');
  assert.equal(on.children[2].textContent, 'Flood · Medium');
  assert.equal(on.children[3].getAttribute('href'), '/?report=43&list=comments&comment=5');
  assert.equal(on.children[3].textContent, 'View on the map');
  assert.equal(row.querySelectorAll('a.mod-row__link').length, 1, 'one button');
  assert.doesNotMatch(row.textContent, /Near the line|On the report:|Flood report 43|Posted by/);
  const actions = row.children[3];
  assert.deepEqual(actions.children.map((b) => b.textContent), ['Keep comment', 'Remove comment']);
});

test('mci: a comment item says why in plain words for each reason', async () => {
  const people = [{ reason: 'spam', label: 'Spam or gibberish', count: 2 }, { reason: 'false', label: 'False or a hoax', count: 2 }];
  const cases = [
    ['word check', {}, ['Word check: Swearing'], []],
    ['word check, two words', { scores: { profanity: 0.5, harassment: 1 } }, ['Word check: Harassment, Swearing'], []],
    ['word check found no word', { scores: { profanity: 0 } }, ['Word check: may be rude'], []],
    ['no check result sent', { scores: undefined, model: undefined }, ['Word check: may be rude'], []],
    ['another model', { model: 'omni-moderation-latest', scores: { hate: 0.5, violence: 0.1 } }, ['Text check: Hate 0.50, Violence 0.10'], []],
    ['people', { needs_review: false, model: undefined, scores: undefined, flags: 3, flag_counts: people },
      ['Flagged by 3 people'], ['Spam or gibberish, 2', 'False or a hoax, 2']],
    ['one person', { needs_review: false, model: undefined, scores: undefined, flags: 1, flag_counts: [{ reason: 'other', label: 'Something else', count: 1 }] },
      ['Flagged by 1 person'], ['Something else, 1']],
    ['an older answer without counts', { needs_review: false, flags: 2, flag_counts: undefined, flag_reasons: ['Spam or gibberish'] },
      ['Flagged by 2 people'], ['Spam or gibberish']],
    ['check not finished', { needs_review: false, held: true, model: undefined, scores: undefined }, ['Word check did not finish'], []],
    ['several', { flags: 2, flag_counts: [{ reason: 'false', label: 'False or a hoax', count: 2 }], held: false },
      ['Word check: Swearing', 'Flagged by 2 people'], ['False or a hoax, 2']],
  ];
  for (const [label, over, lines, counts] of cases) {
    const row = await mciOpenComment(over);
    assert.deepEqual(mciLines(row), lines, label);
    assert.deepEqual(mciCounts(row), counts, label);
    assert.doesNotMatch(row.textContent, /Near the line|Check not finished/, label);
  }
  // The notes people wrote come under the counts, quoted, naming nobody.
  const noted = await mciOpenComment({ needs_review: false, flags: 2, flag_counts: people, flagged_by: ['mci_flagger'],
    flag_notes: [{ note: 'The road is fine now', reasons: [{ reason: 'false', label: 'False or a hoax' }] }] });
  const why = mciWhy(noted);
  assert.deepEqual(why.querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), ['The road is fine now']);
  assert.doesNotMatch(why.textContent, /mci_flagger/, 'no name beside a reason or a note');
  assert.deepEqual(noted.children[0].querySelectorAll('.mod-row__people').map((p) => p.textContent), ['Flagged by mci_flagger and 1\u00a0more']);
  // A held comment says so in its by line.
  const held = await mciOpenComment({ needs_review: false, held: true });
  assert.deepEqual(held.children[0].querySelectorAll('.mod-row__state').map((c) => c.textContent), ['Hidden until checked']);
  // No name: the by line is the age alone.
  const nameless = await mciOpenComment({ posted_by: '' });
  assert.equal(nameless.querySelector('.mod-row__byline').textContent, '2 hours ago');
});

test('mci: a comment on a removed or hidden report keeps its line and has no button; no report, its name', async () => {
  const removed = await mciOpenComment({ report: { ...mciComment().report, moderation: 'removed', view: 'none', visibility_word: undefined } });
  const on = removed.querySelector('.mod-row__on-report');
  assert.equal(on.querySelector('.mod-row__on-report-state').textContent, 'The report was removed');
  assert.equal(on.querySelector('a.mod-row__link'), null);
  const ended = await mciOpenComment({ report: { ...mciComment().report, view: 'past', visibility_word: 'Expired' } });
  assert.equal(ended.querySelector('.mod-row__on-report').querySelector('a.mod-row__link').textContent, 'See the ended report');
  // With no report object the part names the report, as the card does.
  const none = await mciOpenComment({ report: undefined });
  assert.deepEqual(mciOrder(none), ['mod-row__lead', 'mod-row__evidence', 'mod-row__on-report', 'mod-row__actions']);
  assert.deepEqual(none.querySelector('.mod-row__on-report').children.map((c) => c.textContent), ['On the report', 'Flood report 43']);
  assert.equal(none.querySelector('a.mod-row__link'), null);
});

test('mci: a report item says why in the same plain words, with its counts and notes', async () => {
  const words = await kcdOpen('check', 'auto', 0, { queue: { ...KCD_QUEUE, review: [report(22, { model: 'pinalert-wordlist-7', scores: { profanity: 0.5 } })] } });
  assert.deepEqual(mciLines(words.item()), ['Word check: Swearing']);
  assert.equal(mciWhy(words.item()).querySelector('h3').textContent, "Why it's here");
  assert.equal(words.item().querySelectorAll('details').length, 0);

  const scored = await kcdOpen('check', 'auto', 0);
  assert.deepEqual(mciLines(scored.item()), ['Text check: Harassment 0.41, Violence 0.20']);
  assert.equal(scored.item().querySelector('summary').textContent, 'Show all scores');

  const flagged = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(3, { flags: { total: 5,
    reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 1 }, { reason: 'false', label: 'False or a hoax', count: 4 }],
    notes: [{ note: 'Not there now', reasons: [{ label: 'False or a hoax' }] }] } })] } });
  assert.deepEqual(mciLines(flagged.item()), ['Flagged by 5 people']);
  // Amended 2026-12-02 (owner, quick 261202-mci review): highest count first.
  assert.deepEqual(mciCounts(flagged.item()), ['False or a hoax, 4', 'Spam or gibberish, 1']);
  assert.deepEqual(mciWhy(flagged.item()).querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), ['Not there now']);

  const pending = await kcdOpen('pending', 'pending', 0);
  assert.deepEqual(mciLines(pending.item()), ['Word check did not finish']);
  assert.deepEqual(mciSubs(pending.item()), ['Waiting 2 hours']);

  // A found report in two lists: one line each, in the order of the lists.
  const found = await kcdFind({ model: 'pinalert-wordlist-7', scores: { profanity: 0.5 } }, ['flagged', 'review']);
  assert.deepEqual(mciLines(found.item()), ['Word check: Swearing', 'Flagged by 5 people']);

  for (const env of [words, scored, flagged, pending, found]) {
    assert.doesNotMatch(env.item().textContent, /Near the line|Check not finished/);
    assert.equal(mciWhy(env.item()).querySelectorAll('.mod-tag').length, 0, 'no chips');
    assert.deepEqual(mciHeads(env.item()), ["Why it's here"]);
  }
  // Asked to look again and Removed keep their own facts, with no Why it's here.
  for (const [part, slug] of [['asks', 'asks'], ['removed', 'removed']]) {
    const env = await kcdOpen(part, slug, 0);
    assert.deepEqual(mciHeads(env.item()), [], part);
    assert.equal(env.item().querySelectorAll('.mod-tag').length, 1, part);
  }
});

test('mci: words that look like markup stay text in every part', async () => {
  const bad = '<img src=x onerror=alert(1)>';
  const row = await mciOpenComment({ words: bad, posted_by: bad, flags: 1, flagged_by: [bad],
    flag_counts: [{ reason: 'other', label: bad, count: 1 }], flag_notes: [{ note: bad, reasons: [{ label: bad }] }],
    report: { ...mciComment().report, description: bad } });
  assert.equal(row.querySelectorAll('img').length, 0);
  assert.equal(row.querySelector('blockquote').textContent, bad);
  assert.equal(row.querySelector('.mod-row__byline').textContent, 'by ' + bad + ' · 2 hours ago');
  assert.deepEqual(mciCounts(row), [bad + ', 1']);
  assert.equal(row.querySelector('.mod-row__on-report-text').textContent, bad);
});

// Fix round, quick 261202-mci review: the main complaint comes first, so the
// reasons are drawn by count, highest first, ties in the box's order; the
// API order stays as it is. A note inside Why it's here is just the quoted
// note, with no caption repeating the reasons counted above it.
test('mci: the reasons are drawn highest count first, ties in the box order', async () => {
  const comment = await mciOpenComment({ needs_review: false, flags: 4, flag_counts: [
    { reason: 'spam', label: 'Spam or gibberish', count: 1 }, { reason: 'false', label: 'False or a hoax', count: 3 }] });
  assert.deepEqual(mciCounts(comment), ['False or a hoax, 3', 'Spam or gibberish, 1']);
  const tied = await mciOpenComment({ needs_review: false, flags: 4, flag_counts: [
    { reason: 'spam', label: 'Spam or gibberish', count: 2 }, { reason: 'false', label: 'False or a hoax', count: 2 }] });
  assert.deepEqual(mciCounts(tied), ['Spam or gibberish, 2', 'False or a hoax, 2']);
  const older = await mciOpenComment({ needs_review: false, flags: 2, flag_counts: undefined,
    flag_reasons: ['Spam or gibberish', 'False or a hoax'] });
  assert.deepEqual(mciCounts(older), ['Spam or gibberish', 'False or a hoax'], 'an older answer keeps its order');
  const env = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(16, { flags: { total: 4,
    reasons: [{ reason: 'spam', label: 'Spam or gibberish', count: 1 }, { reason: 'false', label: 'False or a hoax', count: 2 },
      { reason: 'other', label: 'Something else', count: 1 }], notes: [] } })] } });
  assert.deepEqual(env.item().querySelectorAll('.mod-why__count').map((li) => li.textContent),
    ['False or a hoax, 2', 'Spam or gibberish, 1', 'Something else, 1']);
});

test('mci: a note in Why it\'s here is the quoted note alone, with no reason caption', async () => {
  const noted = await mciOpenComment({ needs_review: false, flags: 3, flag_counts: [
    { reason: 'false', label: 'False or a hoax', count: 2 }, { reason: 'spam', label: 'Spam or gibberish', count: 1 }],
  flag_notes: [{ note: 'Same words posted under three reports', reasons: [{ label: 'False or a hoax' }, { label: 'Spam or gibberish' }] }] });
  const why = mciWhy(noted);
  assert.equal(why.querySelectorAll('.mod-flag-note__reasons').length, 0);
  assert.deepEqual(why.querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), ['Same words posted under three reports']);
  const env = await kcdOpen('people', 'people', 0, { queue: { ...KCD_QUEUE, flagged: [report(3, { flags: { total: 1,
    reasons: [{ reason: 'false', label: 'False or a hoax', count: 1 }], notes: [{ note: 'Not there now', reasons: [{ label: 'False or a hoax' }] }] } })] } });
  const row = env.item();
  assert.equal(row.querySelector('.mod-flag-notes').querySelectorAll('.mod-flag-note__reasons').length, 0);
  assert.deepEqual(row.querySelectorAll('.mod-flag-note__text').map((p) => p.textContent), ['Not there now']);
});
