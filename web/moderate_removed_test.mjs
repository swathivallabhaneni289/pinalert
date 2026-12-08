// moderate_removed_test.mjs - the owner, 2026-12-08, after removing a flagged
// comment on the moderator page: "i think removed comments should also be
// placed in the removed section in the moderator and it should have a
// dropdown for comments and reports". It runs the real
// web/static/js/moderate.js against a fake page with a recording
// PinalertModMap and checks what the Go source tests cannot:
//
//   - the Show select of Removed starts on Reports, also when the browser put
//     back Comments, and Reports shows the removed reports as before;
//   - Comments shows the removed comments with their removal line, the reason
//     it was removed and the flags the Remove closed, and (amended
//     2026-12-08, owner: "yes" to a Restore of a removed comment) Restore,
//     which asks first in the box of a report Restore and sends the Remove's
//     id as seen_action;
//   - the heading counts the list chosen, the menu row counts both;
//   - the choice survives Refresh lists and the return to the part, and the
//     empty line follows it;
//   - the map follows it, one pin per report;
//   - Back and Forward open a comment item from Comments even after the
//     select went back to Reports, with a report of the same id there;
//   - a comment a moderator removed shows in Removed, Comments at the next
//     read of the lists.
//
// Run it with: node --test web/moderate_removed_test.mjs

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

const SPAM = 'Spam or gibberish';
const ABUSIVE = 'Abusive or hateful';

function report(id, over = {}) {
  return {
    id, category: 'flood', severity: 'low', description: 'Water on the road ' + id,
    created_at: '2026-12-08T10:00:00Z', expires_at: '2026-12-08T18:00:00Z', serious: false,
    moderation: 'removed', view: 'none', removed_reason: 'false', decided_action: 'remove', decided_by: 'Asha',
    flags: { total: 0, reasons: [], notes: [] }, flagged_by: [], posted_by: 'rep_r', last_action_id: 7,
    lat: 16.5 + id / 100, lon: 80.6 + id / 100, approximate: true,
    ...over
  };
}

const onReport = (id, over = {}) => ({ id, category: 'flood', severity: 'low', description: 'Report ' + id, serious: false,
  moderation: 'clear', view: 'active', lat: 16.1 + id / 100, lon: 80.1 + id / 100, ...over });

function removedComment(id, reportId, over = {}) {
  return {
    id, report_id: reportId, report: onReport(reportId), category: 'flood', words: 'Removed words ' + id,
    at: '2026-12-08T09:00:00Z', posted_by: 'ann_a', flagged_by: ['ben_b'], flags: 1,
    flag_counts: [{ reason: 'spam', label: SPAM, count: 1 }], flag_notes: [],
    removed_reason: 'spam', removed_at: '2026-12-08T11:00:00Z', decided_by: 'Asha',
    ...over
  };
}

function flaggedComment(id, reportId) {
  return {
    id, report_id: reportId, report: onReport(reportId), category: 'flood', words: 'Flagged words ' + id,
    at: '2026-12-08T10:00:00Z', reasons: ['Flagged by people'], flag_reasons: [ABUSIVE], flag_notes: [],
    flag_counts: [{ reason: 'abusive', label: ABUSIVE, count: 1 }], flags: 1, flagged_by: ['ben_b'],
    held: false, needs_review: false, last_action_id: 0, posted_by: 'ann_a'
  };
}

// Two removed reports, one of them with the id of a removed comment (51).
const REMOVED_REPORTS = [report(41), report(51, { removed_reason: 'spam' })];
const QUEUE = {
  asks: [], review: [], flagged: [], pending: [],
  removed: REMOVED_REPORTS,
  counts: { asks: 0, review: 0, flagged: 0, pending: 0, removed: 2 }
};
// Three removed comments: two on report 3, one on report 9 with no reason
// recorded and a moderator account that was deleted.
const REMOVED_COMMENTS = [
  removedComment(51, 3, {
    flagged_by: ['ben_b', 'cat_c'], flags: 2,
    flag_counts: [{ reason: 'spam', label: SPAM, count: 2 }, { reason: 'abusive', label: ABUSIVE, count: 1 }],
    flag_notes: [{ reasons: [{ reason: 'spam', label: SPAM }], note: 'it sells phones' }]
  }),
  removedComment(52, 3),
  removedComment(53, 9, { removed_reason: undefined, decided_by: undefined, flagged_by: [], flags: 0, flag_counts: [] }),
];
const COMMENTS = { comments: [flaggedComment(31, 3)], removed: REMOVED_COMMENTS, removed_count: 3 };

const PARTS = [
  ['people', 'people'], ['check', 'auto'], ['comments', 'comments'], ['asks', 'asks'], ['pending', 'pending'],
  ['removed', 'removed'], ['find', 'find'],
];
const LIST_PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed'];

// load builds the page as the template draws it, with the Show select and the
// empty line of the comments in Removed, then answers the two reads of the
// lists. opts.restored is the value a browser put back in the select.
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
  let select = null;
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
    if (part === 'removed' && !opts.noSelect) {
      const row = make('div', '', body);
      row.className = 'mod-removed-of';
      make('label', '', row).setAttribute('for', 'mod-removed-of');
      select = make('select', 'mod-removed-of', row);
      select.value = opts.restored || 'reports';
    }
    make('ol', 'mod-list-' + slug, body);
    make('p', 'mod-empty-' + slug, body).hidden = true;
    if (part === 'removed' && !opts.noSelect) {
      make('p', 'mod-empty-removed-comments', body).hidden = true;
    }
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
  const rgo = make('button', 'mod-remove-go', box);
  rgo.setAttribute('data-mod-remove-box', 'go');
  const dbox = make('dialog', 'mod-decide-confirm', root);
  make('h2', 'mod-decide-title', dbox);
  const dfield = make('div', '', dbox);
  make('textarea', 'mod-decide-message', dfield).setAttribute('data-mod-message', '');
  make('p', 'mod-decide-message-counter', dfield).hidden = true;
  make('p', 'mod-decide-message-status', dfield);
  make('p', 'mod-decide-error', dbox).hidden = true;
  make('button', 'mod-decide-cancel', dbox).setAttribute('data-mod-decide-box', 'cancel');
  make('button', 'mod-decide-go', dbox).setAttribute('data-mod-decide-box', 'go');

  const modMap = {
    shows: [],
    show(c, pins, key, onOpen, onState) { modMap.shows.push({ pins, key, onOpen }); onState('ready'); },
    focusPin() { return true; },
    hide() {},
  };
  const fetches = [];
  const toasts = [];
  const Pinalert = {
    setText(el, text) { el.own = String(text); },
    requestTimeout() { return { signal: undefined, expired: new Promise(() => {}), clear() {} }; },
    relativeTime() { return '2 hours ago'; },
    writtenLine() { return ''; },
    showToast(words) { toasts.push(String(words)); },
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
  const entries = [{ state: opts.state === undefined ? null : opts.state, search: start }];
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
  const env = { doc, root, rows, toggles, select, itemView, holder, box, rgo, dbox, modMap, fetches, toasts, history, location, answer };
  env.lists = async (queue, comments) => {
    answer('/api/moderation/queue', 200, queue);
    await flush();
    answer('/api/moderation/comments', 200, comments);
    await flush();
  };
  env.view = () => root.getAttribute('data-mod-view');
  env.cards = () => doc.byId['mod-list-removed'].children.map((li) => li.querySelector('a[data-mod-item]'));
  env.ids = () => env.cards().map((a) => Number(a.getAttribute('data-mod-item')));
  env.heading = () => doc.byId['mod-count-removed'].textContent;
  env.menu = () => doc.byId['mod-menu-count-removed'].textContent;
  env.choose = (value) => { select.value = value; select.fire('change'); };
  env.item = () => doc.byId['mod-item'];
  env.lastShow = () => modMap.shows[modMap.shows.length - 1];
  env.refresh = async (queue, comments) => {
    doc.byId['mod-refresh'].click();
    await env.lists(queue, comments);
  };
  if (!opts.noLists) {
    await env.lists(opts.queue || QUEUE, opts.comments || COMMENTS);
  }
  return env;
}

test('the select starts on Reports, which shows the removed reports as before, and the menu counts both lists', async () => {
  const env = await load({ restored: 'comments' });
  assert.equal(env.select.value, 'reports', 'a value the browser put back is set to Reports');
  env.rows.removed.click();
  assert.equal(env.view(), 'part');
  deq(env.ids(), [41, 51]);
  assert.equal(env.cards()[0].textContent.includes('False'), true, 'a report card names why it was removed');
  assert.equal(env.heading(), '(2)', 'the heading counts the removed reports');
  assert.equal(env.menu(), ', 5', 'the menu row counts 2 reports and 3 comments');
  assert.equal(env.doc.byId['mod-empty-removed'].hidden, true);
  assert.equal(env.doc.byId['mod-empty-removed-comments'].hidden, true);
  env.cards()[0].click();
  assert.equal(env.location.search, '?part=removed&item=41');
  assert.ok(env.item().querySelector('button[data-mod-action="restore"]'), 'a removed report keeps Restore');
});

test('Comments shows the removed comments, each with its removal line, its reasons and Restore', async () => {
  const env = await load();
  env.rows.removed.click();
  env.choose('comments');
  deq(env.ids(), [51, 52, 53], 'newest removal first, as the server sends them');
  assert.equal(env.heading(), '(3)', 'the heading counts the list chosen');
  assert.equal(env.menu(), ', 5', 'the menu row still counts both');
  const first = env.cards()[0];
  assert.equal(first.getAttribute('href'), '?part=removed&item=51');
  const card = first.textContent;
  assert.ok(card.includes('Comment') && card.includes('Flood report 3') && card.includes('Removed words 51') && card.includes('Spam'),
    'the card reads as a comment card with the reason it was removed: ' + card);
  assert.ok(env.cards()[2].textContent.includes('No reason given'), 'a removal with no recorded reason says so');

  first.click();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=removed&item=51');
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 51');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '1 of 3');
  const item = env.item();
  // Amended 2026-12-08 (owner, asked whether a mistaken comment Remove should
  // be undone: "yes"): one button, Restore, last, as on a removed report.
  const buttons = item.querySelectorAll('button');
  assert.equal(buttons.length, 1, 'Restore and no other decision button');
  assert.equal(buttons[0].textContent, 'Restore');
  assert.equal(buttons[0].getAttribute('aria-label'), 'Restore comment 51');
  assert.equal(buttons[0].getAttribute('data-mod-comment-action'), 'restore');
  const shown = item.children[0];
  assert.equal(shown.children[shown.children.length - 1].className, 'mod-row__actions', 'Restore comes last');
  assert.equal(item.querySelector('blockquote').textContent, 'Removed words 51');
  const by = item.querySelector('p.mod-row__by');
  assert.equal(by.textContent, 'Removed by Asha · 2 hours ago', 'who removed it and when, as a removed report says who');
  const people = item.querySelectorAll('p.mod-row__people').map((p) => p.textContent);
  deq(people, ['Flagged by ben_b and cat_c']);
  assert.ok(item.querySelector('p.mod-row__byline').textContent.includes('by ann_a'), 'Posted by in the by line');
  const why = item.querySelector('ul.mod-tags');
  assert.equal(why.getAttribute('aria-label'), 'Why it was removed');
  assert.equal(why.textContent, 'Spam');
  const reasons = item.querySelectorAll('li.mod-why__count').map((li) => li.textContent);
  deq(reasons, [SPAM + ', 2', ABUSIVE + ', 1'], 'the flags the Remove closed, each reason with its count');
  assert.equal(item.querySelector('p.mod-flag-note__text').textContent, 'it sells phones');
  const link = item.querySelector('a.mod-row__link');
  assert.equal(link.getAttribute('href'), '/?report=3&list=removed', 'the map button opens the report, naming no removed comment');

  // A removal by a moderator account that was deleted, with no reason.
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  env.cards()[2].click();
  assert.equal(env.item().querySelector('p.mod-row__by').textContent, 'Removed · 2 hours ago');
  assert.equal(env.item().querySelector('ul.mod-tags').textContent, 'No reason given');
  assert.equal(env.item().querySelectorAll('p.mod-row__people').length, 0, 'no Flagged by line with no flag');
});

test('the choice survives Refresh lists and the return to the part; the empty line follows it', async () => {
  const env = await load();
  env.rows.removed.click();
  env.choose('comments');
  await env.refresh(QUEUE, COMMENTS);
  assert.equal(env.select.value, 'comments');
  deq(env.ids(), [51, 52, 53]);
  assert.equal(env.heading(), '(3)');

  env.rows.people.click();
  env.rows.removed.click();
  assert.equal(env.select.value, 'comments', 'the choice stays when the part is opened again');
  deq(env.ids(), [51, 52, 53]);

  // An item and Back to the list keep it too.
  env.cards()[1].click();
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  assert.equal(env.view(), 'part');
  deq(env.ids(), [51, 52, 53]);

  // No removed comment left: the comments' empty line shows, not the reports'.
  await env.refresh(QUEUE, { comments: [], removed: [], removed_count: 0 });
  deq(env.ids(), []);
  assert.equal(env.heading(), '(0)');
  assert.equal(env.menu(), ', 2');
  assert.equal(env.doc.byId['mod-empty-removed-comments'].hidden, false);
  assert.equal(env.doc.byId['mod-empty-removed'].hidden, true);
  env.choose('reports');
  deq(env.ids(), [41, 51]);
  assert.equal(env.heading(), '(2)');
  assert.equal(env.doc.byId['mod-empty-removed-comments'].hidden, true);

  // And no removed report: Reports shows its own line.
  await env.refresh({ ...QUEUE, removed: [], counts: { ...QUEUE.counts, removed: 0 } }, { comments: [], removed: [], removed_count: 0 });
  assert.equal(env.doc.byId['mod-empty-removed'].hidden, false);
  assert.equal(env.doc.byId['mod-empty-removed-comments'].hidden, true);
});

test('the map follows the choice, one pin per report holding removed comments', async () => {
  const env = await load();
  env.rows.removed.click();
  env.toggles.removed.click();
  assert.equal(env.holder.hidden, false);
  deq(env.lastShow().pins.map((p) => p.id), [41, 51]);
  assert.equal(env.lastShow().key, 'removed:41,51');
  env.choose('comments');
  deq(env.lastShow().pins.map((p) => [p.id, p.count]), [[51, 2], [53, 1]], 'report 3 holds two, report 9 one');
  assert.equal(env.lastShow().key, 'removed-comments:51,53', 'a new key, so the map is drawn again for comment ids');
  assert.ok(env.lastShow().pins[0].label.includes('2 removed comments'));
  env.lastShow().onOpen(51);
  assert.equal(env.view(), 'item');
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 51', 'the pin opens the comment, not report 51');
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  env.choose('reports');
  deq(env.lastShow().pins.map((p) => p.id), [41, 51]);
});

test('Back and Forward open a comment item from Comments after the select went back to Reports', async () => {
  const env = await load();
  env.rows.removed.click();
  env.choose('comments');
  env.cards()[0].click();
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 51');
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  env.choose('reports');
  deq(env.ids(), [41, 51]);
  env.history.forward();
  await flush();
  assert.equal(env.view(), 'item');
  assert.equal(env.location.search, '?part=removed&item=51');
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 51', 'the comment, not the report with the same id');
  assert.equal(env.select.value, 'comments', 'the select follows');
  env.history.back();
  await flush();
  deq(env.ids(), [51, 52, 53]);

  // A report item opened on Reports opens from Reports again.
  env.choose('reports');
  env.cards()[1].click();
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Report 51');
  env.itemView.querySelector('button[data-mod-back]').click();
  await flush();
  env.choose('comments');
  env.history.forward();
  await flush();
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Report 51');
  assert.equal(env.select.value, 'reports');
});

test('a reload of the list starts on Reports, and a reload of a comment item opens that comment', async () => {
  const list = await load({ search: '?part=removed', state: { mod: true }, restored: 'comments' });
  assert.equal(list.select.value, 'reports');
  deq(list.ids(), [41, 51]);
  const item = await load({ search: '?part=removed&item=51', state: { mod: true, removedOf: 'comments' } });
  assert.equal(item.view(), 'item');
  assert.equal(item.doc.byId['mod-item-name'].textContent, 'Comment 51');
  assert.equal(item.select.value, 'comments');
});

test('a comment removed from Flagged comments shows in Removed, Comments at the next read of the lists', async () => {
  const env = await load({ comments: { comments: [flaggedComment(31, 3)], removed: [], removed_count: 0 } });
  env.rows.removed.click();
  env.choose('comments');
  deq(env.ids(), []);
  env.rows.comments.click();
  env.doc.byId['mod-list-comments'].children[0].querySelector('a[data-mod-item]').click();
  env.item().querySelector('button[data-mod-comment-action="remove"]').click();
  assert.equal(env.box.open, true, 'the Why remove? box is open');
  env.box.querySelector('button[data-mod-reason="spam"]').click();
  env.rgo.click();
  env.answer('/api/moderation/comments/31/remove', 200, { id: 31, action: 'remove' });
  await flush();
  await env.refresh(QUEUE, { comments: [], removed: [removedComment(31, 3)], removed_count: 1 });
  assert.equal(env.menu(), ', 3', 'the menu row counts the new removed comment');
  env.rows.removed.click();
  assert.equal(env.select.value, 'comments');
  deq(env.ids(), [31]);
  assert.equal(env.heading(), '(1)');
});

test('an answer without removed comments and a page without the select work as before', async () => {
  const env = await load({ comments: { comments: [] } });
  env.rows.removed.click();
  env.choose('comments');
  deq(env.ids(), []);
  assert.equal(env.heading(), '(0)');
  assert.equal(env.menu(), ', 2');

  const bare = await load({ noSelect: true });
  bare.rows.removed.click();
  deq(bare.ids(), [41, 51]);
  assert.equal(bare.heading(), '(2)');
  assert.equal(bare.menu(), ', 2', 'with no select the menu counts reports only, as before');
});

// Owner 2026-12-08, asked whether a mistaken comment Remove should be undone
// from Removed: "yes". The comments below carry the id of their Remove.
const RESTORABLE = {
  comments: [],
  removed: [removedComment(51, 3, { last_action_id: 71 }), removedComment(52, 3, { last_action_id: 72 })],
  removed_count: 2,
};

// openRemovedComment opens Removed, Comments and the item of one comment.
async function openRemovedComment(at) {
  const env = await load({ comments: RESTORABLE });
  env.rows.removed.click();
  env.choose('comments');
  env.cards()[at].click();
  return env;
}

const restoreSent = (env) => env.fetches.filter((f) => f.url.endsWith('/restore'));

test('Restore asks first in the box of a report Restore; Cancel sends nothing and gives focus back', async () => {
  const env = await openRemovedComment(0);
  const restore = env.item().querySelector('button[data-mod-comment-action="restore"]');
  assert.equal(restore.getAttribute('aria-haspopup'), 'dialog');
  restore.click();
  assert.equal(env.dbox.open, true, 'the decision box is open');
  assert.equal(env.doc.byId['mod-decide-title'].textContent, 'Restore this comment?');
  assert.equal(env.doc.byId['mod-decide-go'].textContent, 'Restore');
  assert.equal(restoreSent(env).length, 0, 'nothing is sent before the box');
  env.doc.byId['mod-decide-cancel'].click();
  assert.equal(env.dbox.open, false);
  assert.equal(env.doc.activeElement, restore, 'focus is back on Restore');
  assert.equal(restoreSent(env).length, 0);
});

test('Restore sends the Remove id and the message, then the next removed comment opens and the counts go down', async () => {
  const env = await openRemovedComment(0);
  env.item().querySelector('button[data-mod-comment-action="restore"]').click();
  env.doc.byId['mod-decide-message'].value = 'Sorry, my mistake.';
  env.doc.byId['mod-decide-go'].click();
  assert.equal(env.doc.byId['mod-decide-go'].textContent, 'Sending');
  const sent = restoreSent(env);
  assert.equal(sent.length, 1);
  assert.equal(sent[0].url, '/api/moderation/comments/51/restore');
  assert.equal(sent[0].init.method, 'POST');
  deq(JSON.parse(sent[0].init.body), { seen_action: 71, message: 'Sorry, my mistake.' }, 'no reason, the seen Remove and the message');
  env.answer('/api/moderation/comments/51/restore', 200, { id: 51, action: 'restore' });
  await flush();
  assert.equal(env.dbox.open, false);
  assert.ok(env.toasts.includes('Comment 51 restored.'), 'the toast says so: ' + env.toasts.join(' | '));
  assert.equal(env.view(), 'item');
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 52', 'the next removed comment opens');
  assert.equal(env.doc.byId['mod-item-place'].textContent, '1 of 1');
  assert.equal(env.location.search, '?part=removed&item=52');
  deq(env.ids(), [52]);
  assert.equal(env.heading(), '(1)');
  assert.equal(env.menu(), ', 3', 'the menu row counts 2 reports and the 1 comment left');

  // The last one: the list opens, with its empty line.
  env.item().querySelector('button[data-mod-comment-action="restore"]').click();
  env.doc.byId['mod-decide-go'].click();
  const last = restoreSent(env);
  assert.equal(last[1].url, '/api/moderation/comments/52/restore');
  deq(JSON.parse(last[1].init.body), { seen_action: 72 });
  env.answer('/api/moderation/comments/52/restore', 200, { id: 52, action: 'restore' });
  await flush();
  assert.equal(env.view(), 'part');
  deq(env.ids(), []);
  assert.equal(env.heading(), '(0)');
  assert.equal(env.doc.byId['mod-empty-removed-comments'].hidden, false);
  assert.equal(env.select.value, 'comments', 'the choice stays');
});

test('a Restore another moderator made first says Already handled and reads the lists again', async () => {
  const env = await openRemovedComment(0);
  env.item().querySelector('button[data-mod-comment-action="restore"]').click();
  env.doc.byId['mod-decide-go'].click();
  env.answer('/api/moderation/comments/51/restore', 409, { field: 'id', message: 'This comment was already handled. Refresh the lists.' });
  await flush();
  assert.equal(env.dbox.open, false);
  assert.equal(env.item().querySelector('p.mod-row__error').textContent, 'Already handled.');
  assert.ok(env.toasts.includes('Already handled.'));
  const restore = env.item().querySelector('button[data-mod-comment-action="restore"]');
  assert.equal(restore.getAttribute('aria-disabled'), null, 'Restore is on again');
  // The lists are read again; without comment 51 the next one opens.
  await env.lists(QUEUE, { comments: [], removed: [removedComment(52, 3, { last_action_id: 72 })], removed_count: 1 });
  assert.equal(env.view(), 'item');
  assert.equal(env.doc.byId['mod-item-name'].textContent, 'Comment 52');
  deq(env.ids(), [52]);
});

test('a failed Restore keeps the box open with the words and says so there', async () => {
  const env = await openRemovedComment(1);
  env.item().querySelector('button[data-mod-comment-action="restore"]').click();
  env.doc.byId['mod-decide-message'].value = 'Kept words';
  env.doc.byId['mod-decide-go'].click();
  env.answer('/api/moderation/comments/52/restore', 500, {});
  await flush();
  assert.equal(env.dbox.open, true, 'the box stays open');
  assert.equal(env.doc.byId['mod-decide-error'].hidden, false);
  assert.equal(env.doc.byId['mod-decide-message'].value, 'Kept words');
  assert.equal(env.doc.byId['mod-decide-go'].textContent, 'Restore', 'the button reads Restore again');
  deq(env.ids(), [51, 52], 'nothing left the list');
});
