// moderate_remove_test.mjs - runs the real web/static/js/moderate.js in a Node
// sandbox against a small fake page and checks quick 261118-rz6 (owner
// 2026-11-18) on the moderator screen, which the Go source tests cannot:
//
//   - Remove report opens the Why remove? box and sends nothing; the box opens
//     with no reason picked, its title focused and Remove off;
//   - the five reasons are one radio group: a press picks one, the arrow keys
//     move the pick, and only the picked reason is in the tab order;
//   - Remove does nothing until a reason is picked, then sends one remove with
//     the reason in the body; Cancel and Escape send nothing and put focus back
//     on the row's Remove report;
//   - the Review asks rows show Why and the author's note as text, with
//     Restore and Keep removed; the Removed rows show Why and Restore;
//   - Restore drops the report from both lists and Keep removed from the asks
//     list only, each lowering the heading counts.
//
// Amended 2026-11-25 (owner, quick 261125-mds): a list now holds cards with no
// buttons, and a card opens the whole item with its actions in the one item
// view, so every test opens the item first (openItem) and reads the row there.
// What each test checks is unchanged; moderate_views_test.mjs checks the
// views themselves.
//
// Run it with: node --test web/moderate_remove_test.mjs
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

// One selector of the forms moderate.js uses: tag, #id, .class, [attr], [attr="v"],
// and the :not([hidden]) suffix of firstRowButton.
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
    const classes = new Set();
    this.classList = {
      add: (c) => classes.add(c),
      remove: (c) => classes.delete(c),
      contains: (c) => classes.has(c),
    };
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  get firstChild() { return this.children[0] || null; }
  get nextElementSibling() {
    if (!this.parentNode) { return null; }
    const s = this.parentNode.children;
    return s[s.indexOf(this) + 1] || null;
  }
  get previousElementSibling() {
    if (!this.parentNode) { return null; }
    const s = this.parentNode.children;
    return s[s.indexOf(this) - 1] || null;
  }
  get nextSibling() { return this.nextElementSibling; }
  setAttribute(n, v) { this.attrs[n] = String(v); if (n === 'id') { this.id = String(v); } }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    if (node.id) { this.doc.byId[node.id] = node; }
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
  click() { return this.fire('click'); }
  showModal() { this.open = true; this.shown = (this.shown || 0) + 1; }
  close() { this.open = false; }
}

const flush = async () => { for (let i = 0; i < 30; i += 1) { await Promise.resolve(); } };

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
    id, category: 'flood', severity: 'low', description: 'Water on the road ' + id,
    created_at: '2026-11-18T10:00:00Z', expires_at: '2026-11-18T18:00:00Z', serious: false,
    moderation: 'clear', view: 'active', visibility_word: 'Showing to everyone',
    flags: { total: 1, reasons: [], notes: [] }, ...over
  };
}

const REASONS = ['spam', 'abusive', 'false', 'dangerous', 'other'];
const WORDS = { spam: 'Spam', abusive: 'Abusive', false: 'False', dangerous: 'Dangerous', other: 'Other' };

// load builds the page with the five lists and the Why remove? box, evaluates
// moderate.js and answers its queue read with queue. Amended 2026-11-23 (quick
// 261123-q7r, owner on the moderator screen: "Use the whole screen"): each
// section holds a head wrapper (the heading) and a body wrapper (the list and
// the empty line), as the template does. With hold set, the queue read is left
// unanswered so a test can read the page while the lists load.
async function load(queue, opts = {}) {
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
  make('button', 'mod-refresh', root);
  make('p', 'mod-refresh-error', root).hidden = true;
  make('form', 'mod-find-form', root);
  make('input', 'mod-find', root);
  make('div', 'mod-find-result', root);
  // Amended 2026-11-25 (owner, quick 261125-mds): each section sits in a view
  // wrapper named by its part word, the page has its heading and the one item
  // view, and the script reads the address and writes the history.
  make('h1', '', root);
  const PART_OF = { asks: 'asks', auto: 'check', people: 'people', pending: 'pending', removed: 'removed' };
  const sections = {};
  ['asks', 'auto', 'people', 'pending', 'removed'].forEach((slug) => {
    const view = make('div', '', root);
    view.setAttribute('data-mod-view-part', PART_OF[slug]);
    view.hidden = true;
    const section = make('section', '', view);
    section.className = 'mod-section';
    const head = make('div', '', section);
    head.className = 'mod-section__head';
    const heading = make('h2', 'mod-h-' + slug, head);
    make('span', 'mod-count-' + slug, heading);
    const body = make('div', '', section);
    body.className = 'mod-section__body';
    make('ol', 'mod-list-' + slug, body);
    make('p', 'mod-empty-' + slug, body);
    sections[slug] = { section, head, body, view };
  });
  const itemView = make('div', 'mod-item-view', root);
  itemView.hidden = true;
  const back = make('button', '', itemView);
  back.setAttribute('data-mod-back', '');
  // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name has its own slot in the top row.
  make('div', 'mod-item-name', itemView);
  make('p', 'mod-item-place', itemView);
  make('div', 'mod-item', itemView);
  const box = make('dialog', 'mod-remove-confirm', root);
  make('h2', 'mod-remove-title', box);
  const group = make('div', 'mod-remove-reasons', box);
  const reasons = REASONS.map((slug, i) => {
    const b = make('button', '', group);
    b.className = 'btn mod-reason';
    b.setAttribute('role', 'radio');
    b.setAttribute('aria-checked', 'false');
    b.setAttribute('tabindex', i === 0 ? '0' : '-1');
    b.setAttribute('data-mod-reason', slug);
    b.own = WORDS[slug];
    return b;
  });
  const cancel = make('button', 'mod-remove-cancel', box);
  cancel.setAttribute('data-mod-remove-box', 'cancel');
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
  go.setAttribute('aria-disabled', 'true');

  const fetches = [];
  const toasts = [];
  const Pinalert = {
    setText(el, text) { el.own = String(text); },
    requestTimeout() { return { signal: undefined, expired: new Promise(() => {}), clear() {} }; },
    relativeTime(iso) { return 'when ' + iso; },
    writtenLine() { return ''; },
    showToast(t) { toasts.push(t); },
    CATEGORY_LABELS: { flood: 'Flood' },
    // Amended 2026-11-25 (quick 261125-mds): the cards name the type with its
    // icon and the severity word.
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
    JSON, Promise, Array, Object, String, Number, Math, Date, isFinite, encodeURIComponent,
  };
  sandbox.window = sandbox;
  // The address and the history: pushState and replaceState keep the query
  // string, back moves one entry and fires popstate.
  const entries = [{ state: null, search: '' }];
  let at = 0;
  const popHandlers = [];
  sandbox.URLSearchParams = URLSearchParams;
  sandbox.location = { pathname: '/moderate', search: '' };
  const setUrl = (u) => { const q = String(u).indexOf('?'); sandbox.location.search = q >= 0 ? String(u).slice(q) : ''; };
  sandbox.history = {
    get state() { return entries[at].state; },
    pushState(s, _t, u) { entries.splice(at + 1); setUrl(u); entries.push({ state: s, search: sandbox.location.search }); at += 1; },
    replaceState(s, _t, u) { setUrl(u); entries[at] = { state: s, search: sandbox.location.search }; },
    back() { if (at > 0) { at -= 1; sandbox.location.search = entries[at].search; Promise.resolve().then(() => popHandlers.forEach((fn) => fn({}))); } },
  };
  sandbox.scrollTo = () => {};
  sandbox.scrollY = 0;
  sandbox.addEventListener = (type, fn) => { if (type === 'popstate') { popHandlers.push(fn); } };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox);

  // Each answer is parsed afresh, as a real response is, so the page never
  // shares an object with the fixtures of another test.
  const answer = (i, status, body) => fetches[i].resolve({ ok: status >= 200 && status < 300, status, json: async () => structuredClone(body) });
  assert.equal(fetches[0].url, '/api/moderation/queue');
  const env = { dbox, dtitle, dinput, dgo, dcancel, derror, doc, root, box, reasons, cancel, go, fetches, answer, toasts, sections, sandbox };
  if (opts.hold) {
    return env;
  }
  answer(0, 200, queue);
  await flush();
  return env;
}

const QUEUE = {
  asks: [report(7, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', ask_note: 'I took the photo myself.' })],
  review: [],
  flagged: [report(3)],
  pending: [],
  removed: [
    report(7, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false' }),
    report(8, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'text_check' }),
    report(9, { moderation: 'removed', view: 'none', visibility_word: undefined })
  ],
  counts: { asks: 1, review: 0, flagged: 1, pending: 0, removed: 3 }
};

// Amended 2026-11-25 (owner, quick 261125-mds): a list holds cards with no
// buttons, and a card opens the whole item, with its actions, in the one item
// view. rowsOf gives the cards of a list; openItem taps one, as a moderator
// does, and answers the row the item view then shows.
const rowsOf = (env, slug) => env.doc.byId['mod-list-' + slug].children;
const openItem = (env, slug, i = 0) => {
  rowsOf(env, slug)[i].querySelector('a[data-mod-item]').click();
  return env.doc.byId['mod-item'].children[0];
};
const cardIds = (env, slug) => rowsOf(env, slug).map((li) => li.querySelector('a[data-mod-item]').getAttribute('data-mod-item'));
const buttonOf = (row, action) => row.querySelector('button[data-mod-action="' + action + '"]');
const checked = (env) => env.reasons.filter((b) => b.getAttribute('aria-checked') === 'true').map((b) => b.getAttribute('data-mod-reason'));

test('Remove report opens the Why remove? box with nothing picked and Remove off, and sends nothing', async () => {
  const env = await load(QUEUE);
  const removeBtn = buttonOf(openItem(env, 'people'), 'remove');
  assert.equal(removeBtn.getAttribute('aria-haspopup'), 'dialog');
  removeBtn.click();
  assert.equal(env.box.open, true);
  assert.equal(env.doc.activeElement, env.doc.byId['mod-remove-title'], 'the title takes the first focus');
  assert.deepEqual(checked(env), []);
  assert.equal(env.go.getAttribute('aria-disabled'), 'true');
  assert.equal(env.reasons[0].getAttribute('tabindex'), '0');
  assert.ok(env.reasons.slice(1).every((b) => b.getAttribute('tabindex') === '-1'));
  env.go.click();
  assert.equal(env.fetches.length, 1, 'Remove sends nothing until a reason is picked');
  assert.equal(env.box.open, true);
});

test('the reasons are one radio group: a press picks one and the arrow keys move the pick', async () => {
  const env = await load(QUEUE);
  buttonOf(openItem(env, 'people'), 'remove').click();
  env.reasons[2].click();
  assert.deepEqual(checked(env), ['false']);
  assert.equal(env.go.getAttribute('aria-disabled'), null, 'Remove is on once a reason is picked');
  assert.equal(env.reasons[2].getAttribute('tabindex'), '0');
  assert.ok(env.reasons.filter((_, i) => i !== 2).every((b) => b.getAttribute('tabindex') === '-1'));
  let evt = env.reasons[2].fire('keydown', { key: 'ArrowRight' });
  assert.equal(evt.defaultPrevented, true);
  assert.deepEqual(checked(env), ['dangerous']);
  assert.equal(env.doc.activeElement, env.reasons[3]);
  env.reasons[3].fire('keydown', { key: 'ArrowDown' });
  env.reasons[4].fire('keydown', { key: 'ArrowDown' });
  assert.deepEqual(checked(env), ['spam'], 'the pick wraps at the end');
  env.reasons[0].fire('keydown', { key: 'ArrowLeft' });
  assert.deepEqual(checked(env), ['other'], 'and at the start');
});

test('Remove sends one remove with the picked reason and closes the box', async () => {
  const env = await load(QUEUE);
  const row = openItem(env, 'people');
  buttonOf(row, 'remove').click();
  env.reasons[1].click();
  env.go.click();
  // Amended 2026-11-27 (owner, quick 261127-kn7): the box stays open, busy,
  // until the answer, and closes on the 200.
  assert.equal(env.box.open, true);
  assert.equal(env.fetches.length, 2);
  const sent = env.fetches[1];
  assert.equal(sent.url, '/api/moderation/reports/3/remove');
  assert.equal(sent.init.method, 'POST');
  assert.deepEqual(JSON.parse(sent.init.body), { reason: 'abusive' });
  env.answer(1, 200, { report: report(3, { moderation: 'removed', removed_reason: 'abusive' }) });
  await flush();
  assert.equal(env.box.open, false);
  assert.equal(rowsOf(env, 'people').length, 0);
  assert.equal(env.doc.byId['mod-count-people'].textContent, '(0)');
  assert.deepEqual(env.toasts, ['Report 3 removed.']);
});

test('Cancel and Escape close the box, send nothing and put focus back on Remove report', async () => {
  const env = await load(QUEUE);
  const removeBtn = buttonOf(openItem(env, 'people'), 'remove');
  removeBtn.click();
  env.reasons[0].click();
  env.cancel.click();
  assert.equal(env.box.open, false);
  assert.equal(env.doc.activeElement, removeBtn);
  removeBtn.click();
  assert.deepEqual(checked(env), [], 'the box opens fresh each time');
  const evt = env.box.fire('cancel');
  assert.equal(evt.defaultPrevented, true);
  assert.equal(env.box.open, false);
  assert.equal(env.doc.activeElement, removeBtn);
  assert.equal(env.fetches.length, 1);
});

test('Review asks rows show Why and the note as text with Restore and Keep removed; Removed rows show Why and Restore', async () => {
  const env = await load(QUEUE);
  const ask = openItem(env, 'asks');
  // Amended 2026-11-27 (owner, quick 261127-kcd: "display it better without
  // using too much text"): the reason is a label, the author's note sits under
  // its caption, and the two prefixes left.
  const tagWords = (row) => row.querySelectorAll('.mod-tag').map((t) => t.textContent);
  assert.deepEqual(tagWords(ask), ['False']);
  const askNote = ask.querySelector('.mod-row__ask-note');
  assert.deepEqual(askNote.children.map((c) => c.className + '|' + c.textContent),
    ["mod-flag-note__reasons|Author's note", 'mod-flag-note__text|I took the photo myself.']);
  assert.doesNotMatch(ask.textContent, /Why: |Note: /);
  assert.ok(buttonOf(ask, 'restore'));
  assert.ok(buttonOf(ask, 'keep-removed'));
  assert.equal(buttonOf(ask, 'remove'), null);
  assert.equal(buttonOf(ask, 'keep'), null);
  assert.doesNotMatch(ask.textContent, /Restore shows|tells the author/, 'no does sentence on an ask row (review fix 2026-11-18)');
  assert.equal(rowsOf(env, 'removed').length, 3);
  const removed = [0, 1, 2].map((i) => openItem(env, 'removed', i));
  assert.deepEqual(tagWords(removed[0]), ['False']);
  assert.deepEqual(tagWords(removed[1]), ['Text check']);
  // Amended 2026-11-27 (owner, quick 261127-kcd review): a removal with no
  // recorded reason says No reason given, the words of its card.
  assert.deepEqual(tagWords(removed[2]), ['No reason given'], 'No reason given without a recorded reason');
  removed.forEach((r) => {
    assert.ok(buttonOf(r, 'restore'));
    assert.equal(buttonOf(r, 'keep-removed'), null);
    assert.doesNotMatch(r.textContent, /Note:/);
    assert.doesNotMatch(r.textContent, /Restore shows|tells the author/, 'no does sentence on a removed row');
  });
  assert.equal(env.doc.byId['mod-count-asks'].textContent, '(1)');
  assert.equal(env.doc.byId['mod-count-removed'].textContent, '(3)');
});

test('Keep removed drops the report from the asks list only; Restore drops it from both', async () => {
  const env = await load(QUEUE);
  buttonOf(openItem(env, 'asks'), 'keep-removed').click(); decide(env);
  assert.equal(env.fetches[1].url, '/api/moderation/reports/7/keep-removed');
  assert.equal(env.fetches[1].init.body, undefined);
  env.answer(1, 200, { report: report(7, { moderation: 'removed' }) });
  await flush();
  assert.equal(rowsOf(env, 'asks').length, 0);
  assert.equal(rowsOf(env, 'removed').length, 3, 'it stays on the Removed list');
  assert.equal(env.doc.byId['mod-count-asks'].textContent, '(0)');
  assert.equal(env.doc.byId['mod-count-removed'].textContent, '(3)');
  assert.deepEqual(env.toasts, ['Report 7 stays removed.']);

  buttonOf(openItem(env, 'removed'), 'restore').click(); decide(env);
  assert.equal(env.fetches[2].url, '/api/moderation/reports/7/restore');
  env.answer(2, 200, { report: report(7) });
  await flush();
  assert.equal(rowsOf(env, 'removed').length, 2);
  assert.equal(env.doc.byId['mod-count-removed'].textContent, '(2)');
  assert.equal(env.toasts[1], 'Report 7 restored.');
});

test('Restore from the asks list drops the report from the Removed list too', async () => {
  const env = await load(QUEUE);
  buttonOf(openItem(env, 'asks'), 'restore').click(); decide(env);
  env.answer(1, 200, { report: report(7) });
  await flush();
  assert.equal(rowsOf(env, 'asks').length, 0);
  assert.deepEqual(cardIds(env, 'removed'), ['8', '9']);
  assert.equal(env.doc.byId['mod-count-asks'].textContent, '(0)');
  assert.equal(env.doc.byId['mod-count-removed'].textContent, '(2)');
});

// Quick 261118-saj: a Critical report flags marked Being checked is tagged
// Still showing in place of the showing word, keeps Keep and Remove and its
// main page link, and a hidden one keeps its own tag.
test('a marked report is tagged Still showing with Keep, Remove and its link; a hidden one keeps Hidden by flags', async () => {
  const env = await load({
    ...QUEUE,
    flagged: [
      report(11, { severity: 'critical', serious: true, being_checked: true }),
      report(12, { moderation: 'review', view: 'none', visibility_word: undefined, being_checked: false }),
      report(13, { being_checked: false })
    ],
    counts: { ...QUEUE.counts, flagged: 3 }
  });
  const marked = openItem(env, 'people', 0);
  assert.match(marked.textContent, /Still showing/);
  assert.doesNotMatch(marked.textContent, /Showing to everyone/);
  assert.ok(buttonOf(marked, 'keep'));
  assert.ok(buttonOf(marked, 'remove'));
  assert.ok(marked.querySelector('a'), 'a marked report is shown, so it keeps its main page link');
  const hidden = openItem(env, 'people', 1);
  assert.match(hidden.textContent, /Hidden by flags/);
  assert.doesNotMatch(hidden.textContent, /Still showing/);
  const plain = openItem(env, 'people', 2);
  assert.doesNotMatch(plain.textContent, /Still showing/);
  assert.match(plain.textContent, /Showing to everyone/);
});

test('a stale Restore shows the already handled line and keeps the row', async () => {
  const env = await load(QUEUE);
  const row = openItem(env, 'removed', 1);
  buttonOf(row, 'restore').click(); decide(env);
  env.answer(1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.equal(rowsOf(env, 'removed').length, 3);
  // Amended 2026-11-24 (owner, quick 261124-v8n): the line is two words and the
  // lists are read again at once (the read is not answered here).
  assert.match(row.textContent, /Already handled\./);
  assert.equal(env.doc.activeElement, buttonOf(row, 'restore'));
});

// Quick 261123-q7r (owner 2026-11-23 on the moderator screen: "Use the whole
// screen"): the heading sits in a head wrapper, so the busy state must still
// land on the section element. Amended 2026-11-25 (owner, quick 261125-mds:
// "I don't want to see like a lot of text"): the Nothing needs a decision hint
// left; an empty part shows its own empty line only.
test('aria-busy lands on the section element while the lists load, not on a wrapper, and no hint follows an empty line', async () => {
  const env = await load(QUEUE, { hold: true });
  const slugs = ['asks', 'auto', 'people', 'pending', 'removed'];
  slugs.forEach((slug) => {
    const s = env.sections[slug];
    assert.equal(s.section.getAttribute('aria-busy'), 'true', slug + ': the section is busy while the lists load');
    assert.equal(s.head.getAttribute('aria-busy'), null, slug + ': the head wrapper is not the section');
    assert.equal(s.body.getAttribute('aria-busy'), null, slug + ': the body wrapper is not the section');
  });
  env.answer(0, 200, QUEUE);
  await flush();
  slugs.forEach((slug) => {
    assert.equal(env.sections[slug].section.getAttribute('aria-busy'), null, slug + ': busy is cleared after the load');
  });
  const empty = env.doc.byId['mod-empty-auto'];
  assert.equal(empty.hidden, false);
  assert.equal(env.root.querySelectorAll('.mod-hint').length, 0, 'no Nothing needs a decision hint');
  assert.equal(empty.parentNode, env.sections.auto.body, 'the empty line sits in the section body');
});

// Quick 261124-v8n (owner 2026-11-24, more than one moderator): a decision
// sends back the newest decision id the row was drawn with, a 404 or 409 says
// Already handled and reads the lists again, and a past decision names the
// moderator on the Review asks and Removed lists only.
const QUEUE_V8N = {
  asks: [],
  review: [],
  flagged: [report(3, { last_action_id: 0, decided_action: 'keep', decided_by: 'Asha' })],
  pending: [],
  removed: [
    report(7, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', last_action_id: 41, decided_action: 'remove', decided_by: 'Asha' }),
    report(8, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'spam', last_action_id: 42, decided_action: 'remove' })
  ],
  counts: { asks: 0, review: 0, flagged: 1, pending: 0, removed: 2 }
};

test('v8n: Remove and Restore send the decision id the row was drawn with as seen_action', async () => {
  const env = await load(QUEUE_V8N);
  buttonOf(openItem(env, 'people'), 'remove').click();
  env.reasons[0].click();
  env.go.click();
  assert.deepEqual(JSON.parse(env.fetches[1].init.body), { reason: 'spam', seen_action: 0 });
  buttonOf(openItem(env, 'removed'), 'restore').click(); decide(env);
  assert.equal(env.fetches[2].url, '/api/moderation/reports/7/restore');
  assert.deepEqual(JSON.parse(env.fetches[2].init.body), { seen_action: 41 });
});

test('v8n: a row drawn without last_action_id sends no seen_action, as an older page did', async () => {
  const env = await load(QUEUE);
  buttonOf(openItem(env, 'removed'), 'restore').click(); decide(env);
  assert.equal(env.fetches[1].init.body, undefined);
});

// Amended 2026-11-25 (owner, quick 261125-mds): when the lists are in again,
// the view moves on from the handled item to the next one of its list.
test('v8n: a 409 says Already handled on the row and in a toast, reads the lists again and moves on', async () => {
  const env = await load(QUEUE_V8N);
  const row = openItem(env, 'removed', 0);
  buttonOf(row, 'restore').click(); decide(env);
  env.answer(1, 409, { error: { field: 'id', message: 'x' } });
  await flush();
  assert.match(row.textContent, /Already handled\./);
  assert.ok(env.toasts.includes('Already handled.'));
  assert.equal(env.fetches.length, 3);
  assert.equal(env.fetches[2].url, '/api/moderation/queue', 'the lists are read again');
  const after = Object.assign({}, QUEUE_V8N, { removed: [QUEUE_V8N.removed[1]], counts: Object.assign({}, QUEUE_V8N.counts, { removed: 1 }) });
  env.answer(2, 200, after);
  await flush();
  assert.equal(rowsOf(env, 'removed').length, 1, 'the refreshed list replaces the stale row');
  assert.equal(env.sandbox.location.search, '?part=removed&item=8', 'the next item opens');
  assert.match(env.doc.byId['mod-item-name'].textContent, /Report 8/); // Amended 2026-11-27 (owner, quick 261127-kcd): the item's name sits in the top row's slot.
});

test('v8n: after Keep removed on the asks row, Restore on the Removed row sends the new decision id', async () => {
  const queue = Object.assign({}, QUEUE_V8N, {
    asks: [report(7, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', last_action_id: 41 })],
    counts: Object.assign({}, QUEUE_V8N.counts, { asks: 1 })
  });
  const env = await load(queue);
  buttonOf(openItem(env, 'asks'), 'keep-removed').click(); decide(env);
  assert.deepEqual(JSON.parse(env.fetches[1].init.body), { seen_action: 41 });
  env.answer(1, 200, { report: report(7, { moderation: 'removed', view: 'none', visibility_word: undefined, removed_reason: 'false', last_action_id: 43 }) });
  await flush();
  assert.equal(rowsOf(env, 'asks').length, 0);
  buttonOf(openItem(env, 'removed'), 'restore').click(); decide(env);
  assert.equal(env.fetches[2].url, '/api/moderation/reports/7/restore');
  assert.deepEqual(JSON.parse(env.fetches[2].init.body), { seen_action: 43 }, 'the Removed row sends the id of the Keep removed just made');
});

test('v8n: a Removed row names the moderator who decided; a queue row and a nameless decision do not', async () => {
  const env = await load(QUEUE_V8N);
  assert.match(openItem(env, 'removed', 0).textContent, /Removed by Asha/);
  assert.doesNotMatch(openItem(env, 'removed', 1).textContent, / by /);
  assert.doesNotMatch(openItem(env, 'people', 0).textContent, /Kept by/);
});
