// comments_test.mjs - runs the real web/static/js/comments.js in a Node sandbox
// with a fake document, a fake fetch and a fake clock, and checks the comments
// half of the report page (Phase 8 plan 16, PAGE-02, D-02, D-12, D-13, D-15,
// UI-SPEC Surface 7):
//
//   - every word reaches the page as a text node; the only bold part is the
//     leading @username of a reply that equals the reply_to_author the server
//     sent, and the fake element throws if anything writes through a markup
//     sink (review W3, threat T-08-70);
//   - own comments show the username and no tag, others see Reporter, the
//     placeholders and the two names that are not usernames read as the
//     UI-SPEC says;
//   - replies fold behind View N replies, one level;
//   - one box serves comments and replies: Reply fills the mention only for a
//     person shown by a username, Cancel removes only the mention it inserted,
//     the counter counts code points, Enter posts and Shift with Enter adds a
//     line, and no key typed in the box reaches the map;
//   - every failure keeps the words, a closed report replaces the box with one
//     line, a held own comment shows its waiting line, Show more appends;
//   - a poll never rebuilds the list and keeps the typed words, the focus, the
//     selection and the open threads (research Pitfall 6).
//
// Run it with: node --test web/comments_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what comments.js calls.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'comments.js'), 'utf8');
// The real shared time limit of app.js (Pinalert.requestTimeout), cut out of
// the file so the sandbox runs the page's own limit on its fake timers (review
// fix WR-B01, 2026-10-29).
const appSource = fs.readFileSync(path.join(here, 'static', 'js', 'app.js'), 'utf8');
const limitAt = appSource.indexOf('  function requestTimeout(ms, what) {');
assert.notEqual(limitAt, -1, 'app.js defines requestTimeout');
const limitSource = appSource.slice(limitAt, appSource.indexOf('\n  }\n', limitAt) + 4);

class FakeText {
  constructor(value) {
    this.textContent = String(value);
    this.parentNode = null;
    this.tagName = '#text';
    this.children = [];
  }
}

// FakeEl keeps real parent semantics and bubbles events, so a test of "never
// reaches the map" means something. Writing innerHTML throws, so a markup sink
// anywhere in comments.js fails the run.
class FakeEl {
  constructor(doc, tag) {
    this.doc = doc;
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.parentNode = null;
    this.own = '';
    this.attrs = {};
    this.handlers = {};
    this.className = '';
    this.hidden = false;
    this.value = '';
    this.style = {};
    this.scrollHeight = 0;
    this.selectionStart = 0;
    this.selectionEnd = 0;
    this.focusCalls = 0;
    this.id = '';
  }
  set innerHTML(v) { throw new Error('innerHTML written: ' + v); }
  set outerHTML(v) { throw new Error('outerHTML written: ' + v); }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  get nextSibling() {
    if (!this.parentNode) { return null; }
    const sib = this.parentNode.children;
    return sib[sib.indexOf(this) + 1] || null;
  }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  detach(node) {
    if (node.parentNode) {
      const siblings = node.parentNode.children;
      siblings.splice(siblings.indexOf(node), 1);
      node.parentNode = null;
    }
  }
  appendChild(node) { this.detach(node); this.children.push(node); node.parentNode = this; return node; }
  insertBefore(node, ref) {
    this.detach(node);
    const at = ref ? this.children.indexOf(ref) : -1;
    if (at < 0) { this.children.push(node); } else { this.children.splice(at, 0, node); }
    node.parentNode = this;
    return node;
  }
  removeChild(node) { this.detach(node); return node; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  focus() { this.focusCalls += 1; this.doc.activeElement = this; }
  setSelectionRange(a, b) { this.selectionStart = a; this.selectionEnd = b; }
  fire(type, evt = {}) {
    const event = {
      type, target: this, stopped: false, defaultPrevented: false,
      preventDefault() { this.defaultPrevented = true; },
      stopPropagation() { this.stopped = true; },
      ...evt
    };
    let node = this;
    while (node && !event.stopped) {
      (node.handlers[type] || []).slice().forEach((fn) => fn(event));
      node = node.parentNode;
    }
    return event;
  }
  hasClass(name) { return this.className.split(' ').includes(name); }
  contains(node) {
    for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } }
    return false;
  }
}

function walk(el, out = []) {
  out.push(el);
  el.children.forEach((c) => walk(c, out));
  return out;
}
function findAll(el, cls) { return walk(el).filter((n) => n.hasClass && n.hasClass(cls)); }
function find(el, cls) { return findAll(el, cls)[0] || null; }

const flush = async () => { for (let i = 0; i < 30; i += 1) { await Promise.resolve(); } };

// Amended 2026-11-24 (quick 261124-v8n): readOnly marks the root element
// data-read-only, as a moderator account's page is drawn.
//
// Amended 2026-11-27 (owner, quick 261127-03h): demo runs the section as the
// Demo page does, with window.PinalertApiBase set to a visit's sandbox base and
// window.PinalertDemoPage true. demoCarrier is the fail closed form: the page
// shell says data-demo="1" but no script set a base and the shell has none.
const DEMO_BASE = '/demo/api/v/AbCdEfGhIjKlMnOpQrStUv';
function load({ online = true, visible = true, ignoreAbort = false, readOnly = false, demo = false, demoCarrier = false } = {}) {
  const doc = {
    activeElement: null,
    visibilityState: visible ? 'visible' : 'hidden',
    documentElement: { hasAttribute(n) { return readOnly && n === 'data-read-only'; } },
    createElement(tag) { return new FakeEl(doc, tag); },
    createTextNode(v) { return new FakeText(v); },
    // The section listens for the tab coming back (review fix IN-B06, 2026-10-29).
    listeners: {},
    addEventListener(type, fn) { (doc.listeners[type] = doc.listeners[type] || []).push(fn); },
    removeEventListener(type, fn) { doc.listeners[type] = (doc.listeners[type] || []).filter((f) => f !== fn); },
    dispatch(type) { (doc.listeners[type] || []).slice().forEach((fn) => fn({ type })); }
  };
  const fetches = [];
  const timers = { now: 0, nextId: 1, list: [] };
  class FakeAbortController {
    constructor() {
      const handlers = [];
      this.signal = { aborted: false, addEventListener(type, fn) { handlers.push(fn); } };
      this.fire = () => handlers.forEach((fn) => fn());
    }
    abort() { if (!this.signal.aborted) { this.signal.aborted = true; this.fire(); } }
  }
  const sandbox = {
    document: doc,
    navigator: { onLine: online },
    Pinalert: {
      setText(el, value) { el.textContent = value === null || value === undefined ? '' : String(value); },
      relativeTime(iso) { return 'at ' + iso; },
      severityClass(r) { return 'sev-' + ((r && r.severity) || 'low'); },
      iconClass(c) { return 'icon-glyph icon-glyph--' + c; }
    },
    AbortController: FakeAbortController,
    fetch(address, opts) {
      return new Promise((resolve, reject) => {
        const call = {
          address, opts, settled: false,
          body: opts.body ? JSON.parse(opts.body) : null,
          reply(status, body) {
            call.settled = true;
            resolve({ ok: status >= 200 && status < 300, status, json: () => Promise.resolve(body) });
          },
          fail(err) { call.settled = true; reject(err || new Error('network')); },
          // stall answers with the headers and a body read that never ends.
          stall(status) {
            call.settled = true;
            resolve({ ok: status >= 200 && status < 300, status, json: () => new Promise(() => {}) });
          }
        };
        // ignoreAbort is the WebKit case: an aborted request whose promise
        // never settles (app.js requestTimeout).
        if (!ignoreAbort && opts.signal) {
          opts.signal.addEventListener('abort', () => {
            if (!call.settled) { call.settled = true; reject(new Error('aborted')); }
          });
        }
        fetches.push(call);
      });
    },
    setTimeout(fn, ms) { const id = timers.nextId++; timers.list.push({ id, fn, at: timers.now + ms, every: 0 }); return id; },
    setInterval(fn, ms) { const id = timers.nextId++; timers.list.push({ id, fn, at: timers.now + ms, every: ms }); return id; },
    clearTimeout(id) { timers.list = timers.list.filter((t) => t.id !== id); },
    clearInterval(id) { timers.list = timers.list.filter((t) => t.id !== id); },
    console
  };
  if (demo) {
    sandbox.PinalertApiBase = DEMO_BASE;
    sandbox.PinalertDemoPage = true;
  }
  if (demoCarrier) {
    const shell = new FakeEl(doc, 'div');
    shell.setAttribute('data-demo', '1');
    doc.getElementById = (id) => (id === 'app-shell' ? shell : null);
  }
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(limitSource, sandbox);
  sandbox.Pinalert.requestTimeout = sandbox.requestTimeout;
  vm.runInContext(source, sandbox, { filename: 'comments.js' });
  return {
    doc, fetches, sandbox, timers,
    Comments: sandbox.PinalertComments,
    advance(ms) {
      const to = timers.now + ms;
      for (;;) {
        const due = timers.list.filter((t) => t.at <= to).sort((a, b) => a.at - b.at)[0];
        if (!due) { break; }
        timers.now = due.at;
        if (due.every) { due.at += due.every; } else { timers.list = timers.list.filter((t) => t !== due); }
        due.fn();
      }
      timers.now = to;
    },
    intervals() { return timers.list.filter((t) => t.every > 0).length; }
  };
}

function report(over = {}) {
  return { id: 'r1', category: 'flood', severity: 'critical', created_at: '2026-10-29T08:00:00Z', comments_open: true, comment_count: 0, ...over };
}

function cm(id, over = {}) {
  return {
    id, author: 'ravi.k', author_kind: 'user', is_own: false, is_reporter: false, can_delete: false,
    viewer_liked: false, viewer_flagged: false, likes: 0, reply_count: 0, at: '2026-10-29T08:00:00Z',
    deleted: false, removed: false, held: false, words: 'The road is open', replies: [], ...over
  };
}

function body(comments, over = {}) {
  const count = comments.reduce((n, c) => n + 1 + (c.replies ? c.replies.length : 0), 0);
  return { comments, comment_count: count, comments_open: true, more: false, next_after: 0, ...over };
}

// start builds the section, opens it and answers the first list with comments.
async function start(env, comments, over = {}, rep = report()) {
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(rep, mount);
  view.open();
  assert.equal(env.fetches.length >= 1, true, 'open fetches the list');
  env.fetches[env.fetches.length - 1].reply(200, body(comments, over));
  await flush();
  const form = find(view.el, 'composer');
  return {
    view, mount, form,
    input: find(view.el, 'composer__input'),
    post: find(view.el, 'composer__post'),
    counter: find(view.el, 'composer__counter'),
    status: find(view.el, 'composer__status'),
    error: find(view.el, 'composer__error'),
    replying: find(view.el, 'composer__replying'),
    cancel: find(view.el, 'composer__cancel'),
    list: find(view.el, 'comments__list'),
    items: () => findAll(view.el, 'comment').filter((n) => n.tagName === 'LI' && !n.hasClass('comment--reply'))
  };
}

function type(page, value) {
  page.input.value = value;
  page.input.fire('input');
}

function wordsOf(li) { return find(li, 'comment__words'); }
function replyButton(li) { return find(li, 'comment__reply'); }
function lastFetch(env) { return env.fetches[env.fetches.length - 1]; }
function posts(env) { return env.fetches.filter((f) => f.opts.method === 'POST'); }

test('build and open', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  assert.equal(mount.children.length, 1, 'built into the mount, once');
  assert.equal(view.el.tagName, 'SECTION');
  assert.ok(view.el.hasClass('comments'));
  assert.equal(env.fetches.length, 0, 'building fetches nothing');
  for (const name of ['update', 'open', 'close', 'refresh']) { assert.equal(typeof view[name], 'function', name); }
  const heading = find(view.el, 'comments__heading');
  assert.equal(heading.tagName, 'H2');
  assert.equal(heading.getAttribute('tabindex'), '-1');
  assert.equal(heading.textContent, 'Comments');
  const input = find(view.el, 'composer__input');
  assert.equal(input.getAttribute('maxlength'), null, 'no length attribute: it counts UTF-16 units (review W2)');
  assert.equal(input.getAttribute('placeholder'), 'Add a comment…');
  assert.equal(input.getAttribute('aria-label'), 'Add a comment');
  assert.equal(input.getAttribute('rows'), '1');
  assert.equal(input.getAttribute('enterkeyhint'), 'send');
});

test('skeleton while loading then the list', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  view.open();
  const list = find(view.el, 'comments__list');
  assert.equal(findAll(list, 'comment--skeleton').length, 3);
  assert.equal(list.getAttribute('aria-busy'), 'true');
  assert.equal(find(view.el, 'composer').hidden, true, 'no box before the list is known');
  assert.match(lastFetch(env).address, /^\/api\/reports\/r1\/comments$/);
  lastFetch(env).reply(200, body([cm(1)]));
  await flush();
  assert.equal(findAll(list, 'comment--skeleton').length, 0);
  assert.equal(list.getAttribute('aria-busy'), 'false');
  assert.equal(findAll(list, 'comment').length, 1);
  assert.equal(find(view.el, 'composer').hidden, false);
});

test('empty list and the heading count', async () => {
  const env = load();
  const page = await start(env, []);
  assert.equal(find(page.view.el, 'comments__empty').hidden, false);
  assert.equal(find(page.view.el, 'comments__empty').textContent, 'No comments yet.');
  assert.equal(page.form.hidden, false, 'the box follows the empty line');
  assert.equal(find(page.view.el, 'comments__count').hidden, true, 'the count is omitted at zero');
  const env2 = load();
  const page2 = await start(env2, [cm(1, { replies: [cm(2)] }), cm(3)]);
  const count = find(page2.view.el, 'comments__count');
  assert.equal(count.hidden, false);
  assert.equal(count.textContent, '3', 'replies are counted');
  assert.equal(find(page2.view.el, 'comments__empty').hidden, true);
});

test('load failure and offline', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  view.open();
  lastFetch(env).fail();
  await flush();
  const block = find(view.el, 'comments__error');
  assert.equal(block.hidden, false);
  assert.equal(find(view.el, 'comments__error-title').textContent, "Couldn't load comments");
  assert.equal(find(view.el, 'comments__error-line').textContent, 'Check your connection and try again.');
  assert.equal(find(view.el, 'comments__retry').textContent, 'Try again');
  const before = env.fetches.length;
  find(view.el, 'comments__retry').fire('click');
  assert.equal(env.fetches.length, before + 1, 'Try again asks again');
  assert.equal(env.doc.activeElement, find(view.el, 'comments__heading'), 'focus goes to the heading');
  lastFetch(env).reply(200, body([cm(1)]));
  await flush();
  assert.equal(block.hidden, true);

  const offline = load({ online: false });
  const m2 = new FakeEl(offline.doc, 'div');
  const v2 = offline.Comments.create(report(), m2);
  v2.open();
  assert.equal(offline.fetches.length, 0, 'offline asks nothing');
  assert.equal(find(v2.el, 'comments__error-line').textContent, "You're offline, so comments can't load. Try again when you have a signal.");
});

test('text only and a strong mention', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { author: 'ndma.fan', words: '@ndma Evacuate now' }),
    cm(2, { author: 'ravi.k', words: 'Water is rising', replies: [
      cm(3, { author: 'priya.v', words: '@ravi.k yes', reply_to_author: 'ravi.k' }),
      cm(4, { author: 'priya.v', words: '@ndma yes', reply_to_author: 'ravi.k' }),
      cm(5, { author: 'priya.v', words: '@ravi.k no reply_to_author sent' }),
      cm(6, { author: 'priya.v', words: '@ravi.kk typo', reply_to_author: 'ravi.k' }),
      cm(7, { author: 'priya.v', words: '<b>bold</b> & <img src=x onerror=alert(1)>' })
    ] })
  ]);
  const top = wordsOf(page.items()[0]);
  assert.equal(top.textContent, '@ndma Evacuate now');
  assert.equal(top.children.length, 0, 'a top level @word is one plain text node, never a mention');
  const replies = findAll(page.items()[1], 'comment--reply');
  assert.equal(replies.length, 5);
  const mention = wordsOf(replies[0]);
  assert.equal(mention.children.length, 2);
  assert.equal(mention.children[0].tagName, 'STRONG');
  assert.equal(mention.children[0].textContent, '@ravi.k');
  assert.equal(mention.children[1].tagName, '#text');
  assert.equal(mention.children[1].textContent, ' yes');
  assert.equal(mention.textContent, '@ravi.k yes');
  for (const i of [1, 2, 3]) {
    const plain = wordsOf(replies[i]);
    assert.equal(plain.children.length, 0, 'reply ' + i + ' keeps its words plain');
  }
  assert.equal(wordsOf(replies[3]).textContent, '@ravi.kk typo');
  const angle = wordsOf(replies[4]);
  assert.equal(angle.textContent, '<b>bold</b> & <img src=x onerror=alert(1)>');
  assert.equal(angle.children.length, 0, 'angle brackets are literal text');
  const markup = walk(page.view.el).filter((n) => ['B', 'IMG', 'A'].includes(n.tagName));
  assert.equal(markup.length, 0);
});

test('own comment shows the username and no tag', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { author: 'priya.vja', is_own: true, can_delete: true, words: 'Mine' }),
    cm(2, { author: 'ravi.k', is_reporter: true, words: 'I posted this' }),
    cm(3, { author: 'meena.s', words: 'Plain' })
  ]);
  const [own, reporter, plain] = page.items();
  assert.equal(find(own, 'comment__author').textContent, 'priya.vja');
  assert.notEqual(find(own, 'comment__author').textContent, 'You');
  assert.equal(find(own, 'comment__tag').hidden, true, 'no Reporter tag on your own comment');
  assert.equal(find(reporter, 'comment__tag').hidden, false);
  assert.equal(find(reporter, 'comment__tag').textContent, 'Reporter');
  // Amended 2026-12-07 (owner: "i think we should make how comments look
  // better"): the reporter's disc is a letter disc like everyone's; the
  // Reporter words mark who posted the report.
  const disc = find(reporter, 'comment__disc');
  assert.equal(disc.hasClass('icon-badge'), false, 'the reporter disc is a letter disc');
  assert.equal(disc.textContent, 'R', 'the first character of ravi.k, upper case');
  assert.equal(find(disc, 'icon-glyph--flood'), null, 'no report category glyph');
  assert.equal(disc.getAttribute('aria-hidden'), 'true');
  assert.equal(find(plain, 'comment__tag').hidden, true);
  const letter = find(plain, 'comment__disc');
  assert.equal(letter.textContent, 'M', 'a letter disc: the first character, upper case');
  assert.equal(letter.hasClass('icon-badge'), false);
  // Amended 2026-11-23 (quick 261123-p5w, owner: "i think we should show the
  // comments section how instagram does"): a comment draws its time once, at
  // the start of the line under the words, on both sizes. The head line copy
  // the phone used is gone.
  assert.equal(find(own, 'comment__time--head'), null, 'no time on the head line');
  assert.equal(find(own, 'comment__time--meta').getAttribute('datetime'), '2026-10-29T08:00:00Z');
  assert.equal(find(own, 'comment__time--meta').textContent, 'at 2026-10-29T08:00:00Z');
  assert.equal(find(page.view.el, 'comment__disc--own').textContent, 'P', 'the box shows your own letter once your name is known');
});

test('placeholders and names', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { deleted: true, author: '', author_kind: '', words: '', replies: [cm(5, { words: 'still here' })] }),
    cm(2, { removed: true, author: '', author_kind: '', words: '' }),
    cm(3, { author: 'New member', author_kind: 'new_member' }),
    cm(4, { author: 'Deleted account', author_kind: 'deleted_account' })
  ]);
  const items = page.items();
  const gone = find(items[0], 'comment__gone');
  assert.equal(gone.hidden, false);
  assert.equal(gone.textContent, 'Comment deleted');
  assert.equal(find(items[0], 'comment__meta').hidden, true, 'no Reply on a placeholder');
  assert.equal(find(items[0], 'comment__head').hidden, true);
  assert.ok(find(items[0], 'comment__disc--empty'), 'the empty neutral disc');
  assert.equal(find(items[1], 'comment__gone').textContent, 'Comment removed');
  assert.equal(find(items[0], 'comment-thread__toggle').textContent, 'View 1 reply', 'its replies stay');
  assert.equal(find(items[2], 'comment__author').textContent, 'New member');
  assert.ok(find(items[2], 'comment__disc--glyph'), 'the user glyph disc');
  assert.equal(find(items[3], 'comment__author').textContent, 'Deleted account');
  assert.ok(find(items[3], 'comment__disc--glyph'));
});

// Added 2026-10-29 by Phase 9 plan 10 (D-12, UI-SPEC P9-C31): the placeholder of
// a comment written by someone the viewer blocked and that others answered.
test('hidden placeholder', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, {
      hidden: true, author: '', author_kind: '', words: '', likes: 0,
      replies: [cm(5, { words: 'still here' })]
    })
  ]);
  const item = page.items()[0];
  const gone = find(item, 'comment__gone');
  assert.equal(gone.hidden, false);
  assert.equal(gone.textContent, 'Comment hidden');
  assert.equal(find(item, 'comment__head').hidden, true, 'no author name or Reporter tag');
  assert.equal(find(item, 'comment__words').hidden, true, 'no words');
  assert.equal(find(item, 'comment__meta').hidden, true, 'no Reply, Like or Flag on a hidden placeholder');
  assert.ok(find(item, 'comment__disc--empty'), 'the empty neutral disc, like Comment deleted');
  assert.equal(find(item, 'comment-thread__toggle').textContent, 'View 1 reply', 'its replies stay');
});

test('folded replies', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { replies: [cm(2, { words: 'a' }), cm(3, { words: 'b' }), cm(4, { words: 'c' })] }),
    cm(5, { replies: [cm(6)] }),
    cm(7)
  ]);
  const [a, b, c] = page.items().filter((li) => !li.hasClass('comment--reply'));
  const toggle = find(a, 'comment-thread__toggle');
  const thread = find(a, 'comment-thread');
  assert.equal(toggle.textContent, 'View 3 replies');
  assert.equal(toggle.getAttribute('aria-expanded'), 'false');
  assert.equal(thread.hidden, true);
  assert.equal(toggle.getAttribute('aria-controls'), thread.id);
  assert.ok(thread.id !== '');
  toggle.fire('click');
  assert.equal(toggle.textContent, 'Hide replies');
  assert.equal(toggle.getAttribute('aria-expanded'), 'true');
  assert.equal(thread.hidden, false);
  assert.equal(findAll(thread, 'comment').length, 3);
  assert.equal(find(b, 'comment-thread__toggle').textContent, 'View 1 reply');
  assert.equal(find(c, 'comment__replies').hidden, true, 'no replies, no toggle');
  toggle.fire('click');
  assert.equal(toggle.textContent, 'View 3 replies');
  assert.equal(thread.hidden, true);
});

test('reply fills the box', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { author: 'ravi.k' }),
    cm(2, { author: 'priya.vja', is_own: true }),
    cm(3, { author: 'New member', author_kind: 'new_member' }),
    cm(4, { author: 'Deleted account', author_kind: 'deleted_account' })
  ]);
  const [other, own, member, deleted] = page.items();
  replyButton(other).fire('click');
  assert.equal(page.input.value, '@ravi.k ');
  assert.equal(page.replying.hidden, false);
  assert.equal(find(page.replying, 'composer__replying-name').textContent, 'ravi.k');
  assert.equal(page.replying.textContent, 'Replying to ravi.k');
  assert.equal(page.input.getAttribute('aria-label'), 'Reply to ravi.k');
  assert.equal(env.doc.activeElement, page.input, 'focus moves to the box');
  assert.equal(page.input.selectionStart, 8);
  assert.equal(page.post.getAttribute('aria-disabled'), 'false');
  for (const [li, shown] of [[own, 'priya.vja'], [member, 'New member'], [deleted, 'Deleted account']]) {
    replyButton(li).fire('click');
    assert.equal(page.input.value, '', 'no mention for ' + shown + ' (review W3)');
    assert.equal(find(page.replying, 'composer__replying-name').textContent, shown);
  }
  assert.equal(page.replying.hidden, false);
});

test('cancel removes only the inserted mention', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' })]);
  const [li] = page.items();
  replyButton(li).fire('click');
  page.cancel.fire('click');
  assert.equal(page.input.value, '', 'the untouched mention goes');
  assert.equal(page.replying.hidden, true);
  assert.equal(page.input.getAttribute('aria-label'), 'Add a comment');
  assert.equal(env.doc.activeElement, page.input);
  replyButton(li).fire('click');
  type(page, '@ravi.k thanks for this');
  page.cancel.fire('click');
  assert.equal(page.input.value, '@ravi.k thanks for this', 'typed words stay');
  assert.equal(page.replying.hidden, true);
  replyButton(li).fire('click');
  assert.equal(page.input.value, '@ravi.k thanks for this', 'a second Reply does not stack the mention');
  type(page, '@ravi.k ');
  const esc = page.input.fire('keydown', { key: 'Escape' });
  assert.equal(page.replying.hidden, true, 'Escape cancels the target');
  assert.equal(page.input.value, '');
  assert.equal(esc.defaultPrevented, true);
});

test('counter counts code points', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'a'.repeat(239));
  assert.equal(page.counter.hidden, true, 'hidden above 40 left');
  type(page, 'a'.repeat(240));
  assert.equal(page.counter.hidden, false);
  assert.equal(page.counter.textContent, '40 left');
  assert.equal(page.status.textContent, '40 left', 'spoken when it first shows');
  type(page, '\u{1F600}'.repeat(240));
  assert.equal(page.input.value.length, 480, 'the emoji are 2 UTF-16 units each');
  assert.equal(page.counter.textContent, '40 left', 'a 4 byte emoji counts as one');
  type(page, 'తెలుగు'.repeat(40));
  assert.equal(page.counter.textContent, '40 left', 'a Telugu word counts its code points');
  page.status.textContent = 'marker';
  type(page, 'a'.repeat(241));
  assert.equal(page.counter.textContent, '39 left');
  assert.equal(page.status.textContent, 'marker', 'not spoken on every key');
  type(page, 'a'.repeat(270));
  assert.equal(page.status.textContent, '10 left');
  page.status.textContent = 'marker';
  type(page, 'a'.repeat(271));
  assert.equal(page.status.textContent, 'marker');
  type(page, 'a'.repeat(280));
  assert.equal(page.status.textContent, '0 left');
  type(page, '');
  assert.equal(page.counter.hidden, true);
});

test('enter posts and shift enter adds a line', async () => {
  const env = load();
  const page = await start(env, []);
  assert.equal(page.post.getAttribute('aria-disabled'), 'true', 'off with nothing typed');
  page.post.fire('click');
  assert.equal(posts(env).length, 0, 'a press on an off Post does nothing');
  type(page, 'Road open now');
  assert.equal(page.post.getAttribute('aria-disabled'), 'false');
  const shift = page.input.fire('keydown', { key: 'Enter', shiftKey: true });
  assert.equal(shift.defaultPrevented, false, 'Shift with Enter adds a line');
  assert.equal(posts(env).length, 0);
  const enter = page.input.fire('keydown', { key: 'Enter' });
  assert.equal(enter.defaultPrevented, true);
  assert.equal(posts(env).length, 1);
  const call = posts(env)[0];
  assert.equal(call.address, '/api/reports/r1/comments');
  assert.deepEqual(call.body, { words: 'Road open now' });
  assert.equal(call.opts.credentials, 'same-origin');
  assert.equal(page.post.textContent, 'Posting…');
  assert.equal(page.post.getAttribute('aria-disabled'), 'true', 'off while posting');
  page.input.fire('keydown', { key: 'Enter' });
  assert.equal(posts(env).length, 1, 'no second post while posting');
  call.reply(201, cm(9, { author: 'priya.vja', is_own: true, words: 'Road open now' }));
  await flush();
  assert.equal(page.input.value, '', 'the box clears');
  assert.equal(page.status.textContent, 'Comment posted.');
  assert.equal(page.post.textContent, 'Post');
  assert.equal(env.doc.activeElement, page.input, 'focus stays in the box');
  assert.equal(page.items().length, 1, 'the comment appears in place');
  assert.equal(find(page.view.el, 'comments__count').textContent, '1');
  assert.equal(page.error.hidden, true);
});

test('a reply posts to the comment and opens its thread', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' })]);
  const [li] = page.items();
  replyButton(li).fire('click');
  page.input.value = '@ravi.k yes it is';
  page.input.fire('input');
  page.input.fire('keydown', { key: 'Enter' });
  const call = posts(env)[0];
  assert.deepEqual(call.body, { words: '@ravi.k yes it is', reply_to: 1 });
  call.reply(201, cm(10, { author: 'priya.vja', is_own: true, words: '@ravi.k yes it is', reply_to_author: 'ravi.k' }));
  await flush();
  assert.equal(page.replying.hidden, true, 'the reply target clears');
  const toggle = find(li, 'comment-thread__toggle');
  assert.equal(toggle.getAttribute('aria-expanded'), 'true', 'posting a reply opens its thread');
  assert.equal(toggle.textContent, 'Hide replies');
  const reply = findAll(li, 'comment--reply')[0];
  assert.equal(wordsOf(reply).children[0].tagName, 'STRONG');
});

test('escape never reaches the map', async () => {
  const env = load();
  const map = new FakeEl(env.doc, 'div');
  let seen = 0;
  for (const type of ['keydown', 'keypress', 'keyup']) { map.addEventListener(type, () => { seen += 1; }); }
  const mount = new FakeEl(env.doc, 'div');
  map.appendChild(mount);
  const view = env.Comments.create(report(), mount);
  view.open();
  lastFetch(env).reply(200, body([cm(1)]));
  await flush();
  const input = find(view.el, 'composer__input');
  const keys = ['Escape', 'Enter', 'ArrowUp', 'ArrowLeft', '+', '-', ' ', 'a'];
  for (const key of keys) {
    for (const type of ['keydown', 'keypress', 'keyup']) { input.fire(type, { key }); }
  }
  assert.equal(seen, 0, 'no key typed in the box reaches the map');
  const cancel = find(view.el, 'composer__cancel');
  cancel.fire('keydown', { key: 'Enter' });
  assert.equal(seen, 0, 'nor a key on the box buttons');
  const reply = find(view.el, 'comment__reply');
  reply.fire('keydown', { key: 'Enter' });
  reply.fire('keydown', { key: ' ' });
  assert.equal(seen, 0, 'Enter and Space on a control act on the control');
  const outside = reply.fire('keydown', { key: 'Escape' });
  assert.equal(outside.stopped, false, 'Escape outside the box still closes the report');
  assert.equal(seen, 1);
});

test('rejected keeps the words', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'a hateful sentence');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(422, { error: { field: 'words', message: "This text looks hateful, so it can't be posted. Reword it and try again." } });
  await flush();
  assert.equal(page.input.value, 'a hateful sentence');
  assert.equal(page.error.hidden, false);
  assert.equal(page.error.textContent, "This text looks hateful, so it can't be posted. Reword it and try again.");
  assert.equal(page.error.getAttribute('role'), 'alert');
  assert.ok(page.error.hasClass('inline-error'));
  assert.equal(page.post.textContent, 'Post');
  assert.equal(page.items().length, 0);
});

test('rate limited keeps the words', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'one more thing');
  page.input.fire('keydown', { key: 'Enter' });
  const sentence = "You're commenting very quickly. You can comment again in 20 seconds. Your words are still here.";
  posts(env)[0].reply(429, { error: { field: 'rate_comment', message: sentence, retry_after_seconds: 20 } });
  await flush();
  assert.equal(page.input.value, 'one more thing');
  assert.equal(page.error.textContent, sentence);
  assert.equal(page.error.hidden, false);
  page.input.fire('keydown', { key: 'Enter' });
  assert.equal(page.error.hidden, true, 'the sentence clears when the person tries again');
});

test('offline keeps the words', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'no signal here');
  env.sandbox.navigator.onLine = false;
  page.input.fire('keydown', { key: 'Enter' });
  assert.equal(posts(env).length, 0, 'comments are never queued');
  assert.equal(page.input.value, 'no signal here');
  assert.equal(page.error.textContent, "You're offline, so this comment wasn't posted. Your words are still here. Try again when you have a signal.");
  env.sandbox.navigator.onLine = true;
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].fail();
  await flush();
  assert.equal(page.input.value, 'no signal here');
  assert.equal(page.error.textContent, "Couldn't post your comment. Try again.");
});

test('other failures keep the words', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'words to keep');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(500, { error: { field: 'body', message: 'internal' } });
  await flush();
  assert.equal(page.input.value, 'words to keep');
  assert.equal(page.error.textContent, "Couldn't post your comment. Try again.");
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[1].reply(409, { error: { field: 'username', message: 'Choose a username in Settings first.' } });
  await flush();
  assert.equal(page.input.value, 'words to keep');
  assert.equal(page.error.textContent, 'Choose a username in Settings first.');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[2].reply(400, { error: { field: 'words', message: 'A comment can be up to 280 letters.' } });
  await flush();
  assert.equal(page.error.textContent, 'A comment can be up to 280 letters.');
  assert.equal(page.input.value, 'words to keep');
});

test('closed replaces the box', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' })]);
  type(page, 'typed before it closed');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(409, { error: { field: 'comments', message: 'Comments are closed' } });
  await flush();
  const closed = find(page.view.el, 'comments__closed');
  assert.equal(closed.hidden, false);
  assert.equal(closed.textContent, 'Comments are closed');
  assert.equal(page.form.hidden, true, 'the box is replaced');
  assert.equal(replyButton(page.items()[0]).hidden, true, 'Reply is not drawn');
  assert.equal(page.input.value, '', 'the typed words are dropped with the box');

  const env2 = load();
  const page2 = await start(env2, [cm(1)], { comments_open: false });
  assert.equal(page2.form.hidden, true);
  assert.equal(find(page2.view.el, 'comments__closed').hidden, false);
  assert.equal(replyButton(page2.items()[0]).hidden, true);
  const env3 = load();
  const page3 = await start(env3, [], { comments_open: false });
  assert.equal(find(page3.view.el, 'comments__empty').hidden, true, 'an empty closed list shows only the line');
  assert.equal(find(page3.view.el, 'comments__closed').hidden, false);
  assert.equal(page3.form.hidden, true);
});

// Review fix, quick 261123-p5w (2026-11-23): a profile lists finished reports
// for 30 days while the comments read serves them for 7, so the profile's report
// window asks for gone_as_closed and a 404 shows the closed line instead of an
// empty column. Without the flag, as on the report page, the section hides.
test('a report the read no longer serves: hidden by default, closed when asked', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report({ comments_open: false }), mount);
  view.open();
  lastFetch(env).reply(404, { error: { field: 'report', message: 'This report is no longer available.' } });
  await flush();
  assert.equal(view.el.hidden, true, 'the report page hides the section');

  const env2 = load();
  const mount2 = new FakeEl(env2.doc, 'div');
  const view2 = env2.Comments.create(report({ comments_open: false, gone_as_closed: true }), mount2);
  view2.open();
  lastFetch(env2).reply(404, { error: { field: 'report', message: 'This report is no longer available.' } });
  await flush();
  const check = () => {
    assert.equal(view2.el.hidden, false, 'the section stays');
    assert.equal(find(view2.el, 'comments__heading').textContent, 'Comments');
    const closed = find(view2.el, 'comments__closed');
    assert.equal(closed.hidden, false, 'the one quiet line');
    assert.equal(closed.textContent, 'Comments are closed');
    assert.equal(find(view2.el, 'composer').hidden, true, 'no box');
    assert.equal(find(view2.el, 'comments__empty').hidden, true);
    assert.equal(find(view2.el, 'comments__count').hidden, true, 'no count');
    const list = find(view2.el, 'comments__list');
    assert.equal(list.hidden, true);
    assert.equal(list.getAttribute('aria-busy'), 'false', 'the list is not left busy');
    assert.equal(findAll(list, 'comment--skeleton').length, 0);
  };
  check();
  env2.advance(30000);
  assert.equal(env2.fetches.length, 2, 'the poll asks again');
  lastFetch(env2).reply(404, { error: { field: 'report', message: 'This report is no longer available.' } });
  await flush();
  check();
});

// Quick 261124-f3c (owner 2026-11-24: "yes for the comments"): the comments read
// now serves a finished report for as long as its reporter's profile lists it,
// so the profile's report window, which builds the section with exactly the
// shape below (person_report_window_test.mjs pins it: the row's id, category and
// severity, comments_open false, gone_as_closed true), gets 200 with the
// comments and comments_open false for a report that ended 8 to 30 days ago. It
// shows the comments, read only, under "Comments are closed", with no box.
test('a profile window report that ended days ago shows its comments, closed, with no box', async () => {
  const env = load();
  const rep = { id: '5', category: 'flood', severity: 'low', comments_open: false, gone_as_closed: true };
  const page = await start(env, [cm(1, { words: 'Water was knee deep here' }), cm(2, { author: 'anita.r', words: 'Cleared by noon' })], { comments_open: false }, rep);
  assert.equal(page.view.el.hidden, false, 'the section shows');
  assert.equal(String(env.fetches[0].address).indexOf('/api/reports/5/comments') >= 0, true, 'the row\'s own report is read');
  const items = page.items();
  assert.equal(items.length, 2, 'both comments are listed');
  assert.equal(wordsOf(items[0]).textContent, 'Water was knee deep here');
  assert.equal(wordsOf(items[1]).textContent, 'Cleared by noon');
  const closed = find(page.view.el, 'comments__closed');
  assert.equal(closed.hidden, false, 'the closed line shows');
  assert.equal(closed.textContent, 'Comments are closed');
  assert.equal(page.form.hidden, true, 'no box');
  for (const li of items) {
    assert.equal(replyButton(li).hidden, true, 'no Reply on a closed report');
  }
  assert.equal(find(page.view.el, 'comments__empty').hidden, true, 'no empty line');
});

// Review fix, quick 261124-f3c: past the 7 days the server serves the list for
// reading only and still refuses Flag and Block (they keep the 7 day report
// check), so the list answer says read_only and the section offers neither,
// and More goes with them. Your own comment keeps Delete, which has no report
// check (D-14).
test('a read only list offers no Flag and no Block, and your own comment keeps Delete', async () => {
  const env = load();
  const rep = { id: '5', category: 'flood', severity: 'low', comments_open: false, gone_as_closed: true };
  const page = await start(env, [
    cm(1, { words: 'Water was knee deep here' }),
    cm(2, { author: 'anita.r', is_own: true, can_delete: true, words: 'Cleared by noon' })
  ], { comments_open: false, read_only: true }, rep);
  const [other, own] = page.items();
  assert.equal(flagButton(other).hidden, true, 'no Flag past the 7 days');
  assert.equal(blockButton(other).hidden, true, 'no Block past the 7 days');
  assert.equal(moreButton(other).hidden, true, 'no More with nothing in it');
  assert.equal(deleteButton(own).hidden, false, 'your own comment keeps Delete');
  assert.equal(moreButton(own).hidden, false, 'and the More that holds it');
});

test('a list that turns read only on a poll drops Flag and Block at once', async () => {
  const env = load();
  const page = await start(env, [cm(1)], { comments_open: false });
  assert.equal(flagButton(page.items()[0]).hidden, false, 'Flag on a closed report within the 7 days');
  assert.equal(blockButton(page.items()[0]).hidden, false, 'Block on a closed report within the 7 days');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1)], { comments_open: false, read_only: true }));
  await flush();
  assert.equal(flagButton(page.items()[0]).hidden, true, 'Flag goes once the list is read only');
  assert.equal(blockButton(page.items()[0]).hidden, true, 'Block goes once the list is read only');
  assert.equal(moreButton(page.items()[0]).hidden, true, 'and More with them');
});

test('held own comment', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'priya.vja', is_own: true, can_delete: true, held: true, words: 'Pending words' })], { comment_count: 0 });
  const [li] = page.items();
  const held = find(li, 'comment__held');
  assert.equal(held.hidden, false);
  assert.equal(held.textContent, 'Waiting for a text check. Only you can see it until then.');
  assert.equal(replyButton(li).hidden, true, 'the line takes the place of Reply');
  assert.equal(find(page.view.el, 'comments__count').hidden, true, 'a held comment is not counted');
  type(page, 'another');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(201, cm(2, { author: 'priya.vja', is_own: true, held: true, words: 'another' }));
  await flush();
  assert.equal(page.items().length, 2);
  assert.equal(find(page.items()[1], 'comment__held').hidden, false);
  assert.equal(find(page.view.el, 'comments__count').hidden, true);
});

test('show more', async () => {
  const env = load();
  const page = await start(env, [cm(1), cm(2)], { more: true, next_after: 2 });
  const more = find(page.view.el, 'comments__more');
  assert.equal(more.hidden, false);
  assert.equal(more.textContent, 'Show more comments');
  more.fire('click');
  assert.equal(lastFetch(env).address, '/api/reports/r1/comments?after=2');
  lastFetch(env).fail();
  await flush();
  const err = find(page.view.el, 'comments__more-error');
  assert.equal(err.hidden, false);
  assert.equal(err.textContent, "Couldn't load more comments. Try again.");
  assert.ok(err.hasClass('inline-error'));
  more.fire('click');
  assert.equal(err.hidden, true);
  lastFetch(env).reply(200, body([cm(3), cm(4)], { more: false, next_after: 0, comment_count: 4 }));
  await flush();
  assert.equal(page.items().length, 4, 'the new ones are appended');
  assert.equal(more.hidden, true);
  assert.equal(find(page.view.el, 'comments__count').textContent, '4');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1), cm(2)], { more: true, next_after: 2, comment_count: 4 }));
  await flush();
  assert.equal(page.items().length, 4, 'a poll never drops what Show more loaded');
  assert.equal(more.hidden, true, 'and does not reset the cursor');
});

test('poll keeps text, focus and open thread', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { replies: [cm(2, { words: 'first reply' })] }),
    cm(3, { author: 'meena.s' })
  ]);
  const before = page.items();
  const toggle = find(before[0], 'comment-thread__toggle');
  toggle.fire('click');
  type(page, 'half typed words');
  page.input.focus();
  page.input.setSelectionRange(5, 9);
  const focusCalls = page.input.focusCalls;
  const listChildren = page.list.children.slice();
  env.advance(30000);
  assert.equal(lastFetch(env).address, '/api/reports/r1/comments');
  lastFetch(env).reply(200, body([
    cm(1, { replies: [cm(2, { words: 'first reply' }), cm(8, { words: 'second reply' })] }),
    cm(3, { author: 'meena.s' }),
    cm(9, { author: 'late.one', words: 'new from someone' })
  ]));
  await flush();
  assert.equal(page.input.value, 'half typed words');
  assert.equal(env.doc.activeElement, page.input);
  assert.equal(page.input.focusCalls, focusCalls, 'a poll never calls focus');
  assert.equal(page.input.selectionStart, 5);
  assert.equal(page.input.selectionEnd, 9);
  assert.equal(page.form, find(page.view.el, 'composer'), 'the box is the same node');
  assert.equal(page.list.children[0], listChildren[0], 'the same comment nodes');
  assert.equal(page.list.children[1], listChildren[1]);
  assert.equal(page.list.children.length, 3, 'the new comment arrives in place');
  assert.equal(toggle.getAttribute('aria-expanded'), 'true', 'the open thread stays open');
  assert.equal(findAll(before[0], 'comment--reply').length, 2);
  assert.equal(page.list.children[2].children[0].children[1].children[0].children[0].textContent, 'late.one');
});

test('a poll drops a comment that no longer exists', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'priya.vja', is_own: true, held: true }), cm(2)]);
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(2)]));
  await flush();
  assert.equal(page.items().length, 1, 'a held comment that failed its check disappears');
});

test('open and close drive the poll', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  view.open();
  assert.equal(env.intervals(), 1);
  view.open();
  assert.equal(env.intervals(), 1, 'never a second interval');
  lastFetch(env).reply(200, body([cm(1)]));
  await flush();
  view.close();
  assert.equal(env.intervals(), 0);
  const count = env.fetches.length;
  env.advance(90000);
  assert.equal(env.fetches.length, count, 'a closed section fetches nothing');
  view.open();
  assert.equal(env.fetches.length, count + 1);
  env.doc.visibilityState = 'hidden';
  env.advance(30000);
  assert.equal(env.fetches.length, count + 1, 'a hidden tab does not poll');
});

test('update follows the card without a rebuild', async () => {
  const env = load();
  const page = await start(env, [cm(1)], {}, report({ comment_count: 1 }));
  const first = page.items()[0];
  const count = env.fetches.length;
  page.view.update(report({ comment_count: 1 }));
  assert.equal(env.fetches.length, count, 'the same count asks nothing');
  page.view.update(report({ comment_count: 2 }));
  assert.equal(env.fetches.length, count + 1, 'a changed count asks again');
  lastFetch(env).reply(200, body([cm(1), cm(2)]));
  await flush();
  assert.equal(page.items()[0], first);
  page.view.update(report({ comment_count: 2, comments_open: false }));
  assert.equal(find(page.view.el, 'comments__closed').hidden, false);
  assert.equal(page.form.hidden, true);
});

// ---- Phase 8 plan 17 (PAGE-02, D-02, D-14): Like, Delete and Flag ----

// addBoxes puts the Delete box into the fake page the way index.html.tmpl does.
function addBoxes(env) {
  const byId = {};
  const make = (tag, id) => { const el = new FakeEl(env.doc, tag); el.id = id; byId[id] = el; return el; };
  const box = make('dialog', 'comment-delete-confirm');
  const title = make('h2', 'comment-delete-title');
  const cancelButton = make('button', 'comment-delete-cancel');
  const yes = make('button', 'comment-delete-yes');
  box.open = false;
  box.showModal = () => { box.open = true; };
  box.close = () => { if (box.open) { box.open = false; box.fire('close'); } };
  // Amended 2026-10-30 by quick 261030-u78: the Block box (WR-E04) is in the
  // page too, with the same showModal and close fakes, returned as block.
  const blockBox = make('dialog', 'comment-block-confirm');
  const blockTitle = make('h2', 'comment-block-title');
  const blockText = make('div', 'comment-block-text');
  const blockCancel = make('button', 'comment-block-cancel');
  const blockYes = make('button', 'comment-block-yes');
  blockBox.open = false;
  blockBox.showModal = () => { blockBox.open = true; };
  blockBox.close = () => { if (blockBox.open) { blockBox.open = false; blockBox.fire('close'); } };
  env.doc.getElementById = (id) => byId[id] || null;
  return {
    box, title, cancel: cancelButton, yes,
    block: { box: blockBox, title: blockTitle, text: blockText, cancel: blockCancel, yes: blockYes }
  };
}

function likeButton(li) { return find(li, 'comment__like'); }
function deleteButton(li) { return find(li, 'comment__delete'); }
function flagButton(li) { return find(li, 'comment__flag'); }
// Quick 261123-p5w: the ⋯ button that holds Delete, Flag and Block.
function moreButton(li) { return find(li, 'comment__more'); }
function actionError(li) { return find(li, 'comment__error'); }

test('like toggles with aria-pressed', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 2 })]);
  const li = page.items()[0];
  const like = likeButton(li);
  assert.equal(like.getAttribute('aria-pressed'), 'false');
  like.fire('click');
  assert.equal(posts(env).length, 1);
  assert.equal(lastFetch(env).address, '/api/comments/1/like');
  assert.equal(like.getAttribute('aria-disabled'), 'true', 'busy while the request runs');
  like.fire('click');
  assert.equal(posts(env).length, 1, 'a second press sends nothing');
  assert.equal(like.getAttribute('aria-pressed'), 'false', 'nothing is guessed before the answer');
  lastFetch(env).reply(200, { likes: 3, viewer_liked: true });
  await flush();
  assert.equal(like.getAttribute('aria-pressed'), 'true');
  assert.equal(like.hasAttribute('aria-disabled'), false);
  assert.ok(like.hasClass('comment__like--on'));
  assert.equal(find(like, 'comment__like-count').textContent, '3', 'the count is the server count');
  like.fire('click');
  assert.equal(lastFetch(env).address, '/api/comments/1/unlike');
  lastFetch(env).reply(200, { likes: 2, viewer_liked: false });
  await flush();
  assert.equal(like.getAttribute('aria-pressed'), 'false');
  assert.equal(find(like, 'comment__like-count').textContent, '2');
  assert.equal(like.hasClass('comment__like--on'), false);
});

test('like names and counts', async () => {
  const env = load();
  const page = await start(env, [cm(1), cm(2, { likes: 1 }), cm(3, { likes: 3, viewer_liked: true })]);
  const [zero, one, three] = page.items();
  assert.equal(likeButton(zero).getAttribute('aria-label'), 'Like');
  assert.equal(find(likeButton(zero), 'comment__like-count').hidden, true, 'no count at zero');
  assert.equal(likeButton(one).getAttribute('aria-label'), 'Like, 1 like');
  assert.equal(find(likeButton(one), 'comment__like-count').hidden, false);
  assert.equal(likeButton(three).getAttribute('aria-label'), 'Like, 3 likes');
  assert.equal(likeButton(three).getAttribute('aria-pressed'), 'true');
  assert.equal(likeButton(zero).getAttribute('type'), 'button');
});

test('closed shows the count as text', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 4 }), cm(2), cm(3, { can_delete: true, is_own: true })], { comments_open: false });
  const [counted, none, own] = page.items();
  assert.equal(replyButton(counted).hidden, true);
  assert.equal(likeButton(counted).hidden, true, 'the Like button is not drawn');
  const text = find(counted, 'comment__likes');
  assert.equal(text.hidden, false);
  assert.equal(text.getAttribute('role'), 'img');
  assert.equal(text.getAttribute('aria-label'), '4 likes');
  assert.equal(text.tagName, 'SPAN');
  assert.equal(find(none, 'comment__likes').hidden, true, 'hidden at zero');
  assert.equal(flagButton(counted).hidden, false, 'Flag stays when comments are closed');
  assert.equal(deleteButton(own).hidden, false, 'Delete stays when comments are closed');
  assert.equal(flagButton(own).hidden, true);
  assert.equal(deleteButton(counted).hidden, true);
});

test('delete asks first and leaves a placeholder', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [
    cm(1, { is_own: true, can_delete: true, author: 'me', replies: [cm(2, { reply_to_author: 'me' })], reply_count: 1, likes: 2 }),
    cm(3, { is_own: true, can_delete: true, author: 'me' })
  ]);
  const [withReplies, alone] = page.items();
  deleteButton(withReplies).fire('click');
  assert.equal(boxes.box.open, true, 'the box opens');
  assert.equal(posts(env).length, 0, 'nothing is sent until the box says Delete');
  assert.equal(env.doc.activeElement, boxes.title, 'focus is on the title');
  assert.equal(boxes.cancel.focusCalls + boxes.yes.focusCalls, 0, 'no button is focused');
  boxes.cancel.fire('click');
  assert.equal(boxes.box.open, false);
  assert.equal(posts(env).length, 0, 'Cancel sends nothing');
  // Amended 2026-11-23 (quick 261123-p5w): Delete sits in the ⋯ menu, which is
  // closed while the box is open, so focus returns to ⋯.
  assert.equal(env.doc.activeElement, moreButton(withReplies), 'focus returns to the ⋯ button');
  deleteButton(withReplies).fire('click');
  boxes.yes.fire('click');
  assert.equal(lastFetch(env).address, '/api/comments/1/delete');
  assert.equal(lastFetch(env).opts.method, 'POST');
  lastFetch(env).reply(200, { deleted: true });
  await flush();
  assert.equal(find(withReplies, 'comment__gone').hidden, false);
  assert.equal(find(withReplies, 'comment__gone').textContent, 'Comment deleted');
  assert.equal(find(withReplies, 'comment__meta').hidden, true, 'no controls on the placeholder');
  assert.equal(findAll(withReplies, 'comment--reply').length, 1, 'its replies stay');
  // the list is asked again; answer it with the server's own picture
  lastFetch(env).reply(200, body([cm(1, { deleted: true, author: '', words: '', replies: [cm(2)] }), cm(3, { is_own: true, can_delete: true, author: 'me' })]));
  await flush();
  assert.equal(page.items().length, 2);
  deleteButton(alone).fire('click');
  boxes.yes.fire('click');
  lastFetch(env).reply(200, { deleted: true });
  await flush();
  assert.equal(page.items().length, 1, 'a comment with no replies disappears');
  assert.equal(find(page.view.el, 'comments__status').textContent, 'Comment deleted.');
});

test('delete moves focus to the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1, { is_own: true, can_delete: true, author: 'me' })]);
  const li = page.items()[0];
  deleteButton(li).fire('click');
  boxes.yes.fire('click');
  assert.equal(deleteButton(li).getAttribute('aria-disabled'), 'true', 'busy while it runs');
  lastFetch(env).reply(200, { deleted: true });
  await flush();
  assert.equal(env.doc.activeElement, find(page.view.el, 'comments__heading'));
  assert.equal(find(page.view.el, 'comments__empty').hidden, false, 'an empty list says so');
});

test('delete failure keeps the comment and says why', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1, { is_own: true, can_delete: true, author: 'me' })]);
  const li = page.items()[0];
  deleteButton(li).fire('click');
  boxes.yes.fire('click');
  lastFetch(env).reply(429, { error: { field: 'rate_like', message: "You're reacting very quickly. You can try again in 20 seconds." } });
  await flush();
  assert.equal(page.items().length, 1);
  assert.equal(actionError(li).hidden, false);
  assert.equal(actionError(li).textContent, "You're reacting very quickly. You can try again in 20 seconds.");
  assert.equal(env.doc.activeElement, moreButton(li), 'focus returns to ⋯ (quick 261123-p5w)');
});

test('flag opens comment mode', async () => {
  const env = load();
  const opened = [];
  env.sandbox.PinalertFlag = { openForComment(opts) { opened.push(opts); } };
  const page = await start(env, [cm(7)]);
  const li = page.items()[0];
  const flag = flagButton(li);
  assert.equal(flag.getAttribute('aria-label'), 'Flag this comment');
  assert.equal(flag.textContent, 'Flag');
  flag.fire('click');
  assert.equal(opened.length, 1);
  assert.equal(String(opened[0].commentId), '7');
  assert.equal(opened[0].opener, moreButton(li), 'the Flag window returns focus to ⋯ (quick 261123-p5w)');
  assert.equal(posts(env).length, 0, 'this control never sends a flag itself');
  assert.equal(typeof opened[0].onSent, 'function');
  opened[0].onSent();
  assert.equal(flag.textContent, 'Flagged');
  assert.equal(flag.getAttribute('aria-disabled'), 'true');
  flag.fire('click');
  assert.equal(opened.length, 1, 'Flagged opens nothing again');
});

test('flagged reads Flagged', async () => {
  const env = load();
  const page = await start(env, [cm(1, { viewer_flagged: true }), cm(2)]);
  const [flagged, plain] = page.items();
  assert.equal(flagButton(flagged).textContent, 'Flagged');
  assert.equal(flagButton(flagged).getAttribute('aria-disabled'), 'true');
  assert.equal(flagButton(flagged).getAttribute('aria-label'), null, 'its name is its word');
  assert.equal(flagButton(plain).textContent, 'Flag');
  assert.equal(flagButton(plain).hasAttribute('aria-disabled'), false);
});

test('placeholders have no controls', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { deleted: true, author: '', words: '', likes: 3, viewer_liked: true, replies: [cm(2)] }),
    cm(3, { removed: true, author: '', words: '', likes: 2 })
  ]);
  const [deleted, removed] = page.items();
  for (const li of [deleted, removed]) {
    assert.equal(find(li, 'comment__meta').hidden, true, 'the whole meta line is hidden');
  }
  // a poll never adds them back
  page.view.refresh();
  lastFetch(env).reply(200, body([
    cm(1, { deleted: true, author: '', words: '', likes: 3, can_delete: true, replies: [cm(2)] }),
    cm(3, { removed: true, author: '', words: '', likes: 2, can_delete: true })
  ]));
  await flush();
  for (const li of page.items()) {
    assert.equal(find(li, 'comment__meta').hidden, true);
  }
  // and the replies of a deleted comment keep theirs
  assert.equal(flagButton(findAll(page.items()[0], 'comment--reply')[0]).hidden, false);
});

test('held own comment keeps Delete', async () => {
  const env = load();
  const page = await start(env, [cm(1, { held: true, is_own: true, can_delete: true, author: 'me' })]);
  const li = page.items()[0];
  assert.equal(deleteButton(li).hidden, false);
  assert.equal(likeButton(li).hidden, true);
  assert.equal(flagButton(li).hidden, true);
});

test('reacting too fast keeps the thread', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: [cm(2)], reply_count: 1 })]);
  const li = page.items()[0];
  find(li, 'comment-thread__toggle').fire('click');
  page.input.value = 'my words';
  page.input.fire('input');
  likeButton(li).fire('click');
  lastFetch(env).reply(429, { error: { field: 'rate_like', message: "You're reacting very quickly. You can try again in 3 seconds." } });
  await flush();
  assert.equal(actionError(li).hidden, false);
  assert.equal(actionError(li).textContent, "You're reacting very quickly. You can try again in 3 seconds.");
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'false');
  assert.equal(page.input.value, 'my words', 'the box keeps its words');
  assert.equal(find(li, 'comment-thread').hidden, false, 'the open thread stays open');
  likeButton(li).fire('click');
  assert.equal(actionError(li).hidden, true, 'the sentence clears on the next try');
  lastFetch(env).reply(200, { likes: 1, viewer_liked: true });
  await flush();
  assert.equal(actionError(li).hidden, true);
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'true');
});

test('offline like says so', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  env.sandbox.navigator.onLine = false;
  const li = page.items()[0];
  const before = env.fetches.length;
  likeButton(li).fire('click');
  assert.equal(env.fetches.length, before, 'nothing is sent');
  assert.equal(actionError(li).textContent, "You're offline, so this wasn't saved. Try again when you have a signal.");
});

// ---- review fix WR-B01 (2026-10-29): every comment request ends at the page's
// own 10 s limit (Pinalert.requestTimeout), even when the aborted request never
// settles (WebKit) or the body read stalls after the headers. ----

test('WR-B01: a post whose aborted request never settles gives Post back at 10 s', async () => {
  const env = load({ ignoreAbort: true });
  const page = await start(env, [cm(1)]);
  type(page, 'Water at knee height near the bus stand');
  page.post.fire('click');
  assert.equal(page.post.textContent, 'Posting…');
  env.advance(10000);
  await flush();
  assert.equal(page.post.textContent, 'Post', 'Post is back');
  assert.equal(page.post.getAttribute('aria-disabled'), 'false');
  assert.equal(page.error.hidden, false);
  assert.equal(page.error.textContent, "Couldn't post your comment. Try again.");
  assert.equal(page.input.value, 'Water at knee height near the bus stand', 'the words stay');
  const before = posts(env).length;
  page.post.fire('click');
  assert.equal(posts(env).length, before + 1, 'a second press sends a second POST');
});

test('WR-B01: a like whose aborted request never settles gives Like back at 10 s', async () => {
  const env = load({ ignoreAbort: true });
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  likeButton(li).fire('click');
  assert.equal(likeButton(li).getAttribute('aria-disabled'), 'true');
  env.advance(10000);
  await flush();
  assert.equal(likeButton(li).getAttribute('aria-disabled'), null, 'Like is back on');
  assert.equal(actionError(li).hidden, false);
  const before = posts(env).length;
  likeButton(li).fire('click');
  assert.equal(posts(env).length, before + 1, 'a second tap sends a second POST');
});

test('WR-B01: a like answered with a body that never ends gives Like back at 10 s', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  likeButton(li).fire('click');
  lastFetch(env).stall(200);
  await flush();
  env.advance(10000);
  await flush();
  assert.equal(likeButton(li).getAttribute('aria-disabled'), null, 'Like is back on');
  const before = posts(env).length;
  likeButton(li).fire('click');
  assert.equal(posts(env).length, before + 1);
});

test('WR-B01: Show more whose body never ends can be pressed again at 10 s', async () => {
  const env = load();
  const page = await start(env, [cm(1)], { more: true, next_after: 1 });
  const more = find(page.view.el, 'comments__more');
  more.fire('click');
  lastFetch(env).stall(200);
  await flush();
  env.advance(10000);
  await flush();
  assert.equal(more.getAttribute('aria-disabled'), null);
  assert.equal(find(page.view.el, 'comments__more-error').hidden, false);
  const before = env.fetches.length;
  more.fire('click');
  assert.equal(env.fetches.length, before + 1, 'Show more asks again');
});

// ---- review fix WR-B03 (2026-10-29): a post that succeeds keeps the words
// typed while it was in flight, and a reply target chosen meanwhile. ----

test('WR-B03: words typed while the post was out stay in the box', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  type(page, 'Road closed at the flyover');
  page.post.fire('click');
  const sent = lastFetch(env);
  type(page, 'Road closed at the flyover Use the service road instead');
  sent.reply(201, cm(2, { is_own: true, can_delete: true, author: 'me.k', words: 'Road closed at the flyover' }));
  await flush();
  assert.equal(page.input.value, 'Use the service road instead', 'only the sent words go');
});

test('WR-B03: a box rewritten while the post was out is left alone', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  type(page, 'Road closed');
  page.post.fire('click');
  const sent = lastFetch(env);
  type(page, 'Something else');
  sent.reply(201, cm(2, { is_own: true, author: 'me.k', words: 'Road closed' }));
  await flush();
  assert.equal(page.input.value, 'Something else');
});

test('WR-B03: a reply target chosen while the post was out survives', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' }), cm(3, { author: 'asha.m' })]);
  type(page, 'Road closed');
  page.post.fire('click');
  const sent = lastFetch(env);
  replyButton(page.items()[1]).fire('click');
  assert.equal(page.input.value, '@asha.m Road closed');
  sent.reply(201, cm(4, { is_own: true, author: 'me.k', words: 'Road closed' }));
  await flush();
  assert.equal(page.replying.hidden, false, 'the new reply target stays');
  assert.equal(page.input.getAttribute('aria-label'), 'Reply to asha.m');
});

test('WR-B03: the sent reply clears its own target and the box', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' })]);
  replyButton(page.items()[0]).fire('click');
  type(page, '@ravi.k thanks');
  page.post.fire('click');
  lastFetch(env).reply(201, cm(5, { is_own: true, author: 'me.k', words: '@ravi.k thanks', reply_to_author: 'ravi.k' }));
  await flush();
  assert.equal(page.input.value, '');
  assert.equal(page.replying.hidden, true);
});

// ---- review fix WR-B04 (2026-10-29): after Show more the poll also reads the
// last page, so new comments keep appearing on a report with more than 50, and
// every top level comment sits in id order, your own post too. ----

function roots(from, to) {
  const out = [];
  for (let id = from; id <= to; id += 1) { out.push(cm(id, { words: 'c' + id })); }
  return out;
}
function shownIds(page) { return page.items().map((li) => wordsOf(li).textContent); }

test('WR-B04: after Show more, a new comment on the last page appears at the next poll', async () => {
  const env = load();
  const page = await start(env, roots(1, 50), { more: true, next_after: 50, comment_count: 70 });
  find(page.view.el, 'comments__more').fire('click');
  assert.ok(lastFetch(env).address.endsWith('?after=50'));
  lastFetch(env).reply(200, body(roots(51, 70), { more: false, next_after: 0 }));
  await flush();
  assert.equal(page.items().length, 70);
  env.advance(30000);
  lastFetch(env).reply(200, body(roots(1, 50), { more: true, next_after: 50, comment_count: 71 }));
  await flush();
  const tail = lastFetch(env);
  assert.ok(tail.address.endsWith('?after=50'), 'the poll reads the last page too, it asked ' + tail.address);
  tail.reply(200, body(roots(51, 71), { more: false, next_after: 0, comment_count: 71 }));
  await flush();
  const ids = shownIds(page);
  assert.equal(ids.length, 71);
  assert.equal(ids[70], 'c71', 'the new comment is last');
  assert.equal(ids[0], 'c1', 'the first page stays first');
});

test('WR-B04: a last page that grew past 50 brings Show more back', async () => {
  const env = load();
  const page = await start(env, roots(1, 50), { more: true, next_after: 50 });
  const more = find(page.view.el, 'comments__more');
  more.fire('click');
  lastFetch(env).reply(200, body(roots(51, 60), { more: false, next_after: 0 }));
  await flush();
  assert.equal(more.hidden, true);
  env.advance(30000);
  lastFetch(env).reply(200, body(roots(1, 50), { more: true, next_after: 50 }));
  await flush();
  lastFetch(env).reply(200, body(roots(51, 100), { more: true, next_after: 100 }));
  await flush();
  assert.equal(more.hidden, false, 'Show more is back for the comments past the last page');
  more.fire('click');
  assert.ok(lastFetch(env).address.endsWith('?after=100'));
});

test('WR-B04: your own post on a long report lands after the older pages', async () => {
  const env = load();
  const page = await start(env, roots(1, 50), { more: true, next_after: 50, comment_count: 70 });
  type(page, 'Shelter is full');
  page.post.fire('click');
  lastFetch(env).reply(201, cm(100, { is_own: true, can_delete: true, author: 'me.k', words: 'c100' }));
  await flush();
  lastFetch(env).reply(200, body(roots(1, 50), { more: true, next_after: 50, comment_count: 71 }));
  await flush();
  find(page.view.el, 'comments__more').fire('click');
  lastFetch(env).reply(200, body(roots(51, 70).concat([cm(100, { is_own: true, author: 'me.k', words: 'c100' })]), { more: false, next_after: 0 }));
  await flush();
  const ids = shownIds(page);
  assert.equal(ids.length, 71);
  assert.equal(ids[50], 'c51', 'page 2 follows page 1');
  assert.equal(ids[70], 'c100', 'your own post is last, in order');
});

// ---- review fix WR-B05 (2026-10-29): a list answer whose request left before
// a Like answered never writes the older like state over the newer one. ----

test('WR-B05: a poll sent before the like and answered after it keeps the like', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 3 })]);
  const li = page.items()[0];
  env.advance(30000);
  const poll = lastFetch(env);
  assert.equal(poll.opts.method, 'GET');
  likeButton(li).fire('click');
  lastFetch(env).reply(200, { likes: 4, viewer_liked: true });
  await flush();
  poll.reply(200, body([cm(1, { likes: 3, viewer_liked: false })]));
  await flush();
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'true');
  assert.equal(find(li, 'comment__like-count').textContent, '4');
});

test('WR-B05: a poll sent while the like was out keeps the like too', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 3 })]);
  const li = page.items()[0];
  // The like leaves at 25 s and the poll at 30 s, inside the like's 10 s limit.
  env.advance(25000);
  likeButton(li).fire('click');
  const like = lastFetch(env);
  env.advance(5000);
  const poll = lastFetch(env);
  assert.equal(poll.opts.method, 'GET');
  like.reply(200, { likes: 4, viewer_liked: true });
  await flush();
  poll.reply(200, body([cm(1, { likes: 3, viewer_liked: false })]));
  await flush();
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'true');
  assert.equal(find(li, 'comment__like-count').textContent, '4');
});

test('WR-B05: a poll sent after the like answered is written as it comes', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 3 })]);
  const li = page.items()[0];
  likeButton(li).fire('click');
  lastFetch(env).reply(200, { likes: 4, viewer_liked: true });
  await flush();
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { likes: 2, viewer_liked: false })]));
  await flush();
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'false', 'a newer answer wins');
  assert.equal(find(li, 'comment__like-count').textContent, '2');
});

// ---- review fix IN-B07 (2026-10-29): the Enter that ends a composition in
// Safari (keyCode 229, isComposing false) never posts. ----

test('IN-B07: an Enter with keyCode 229 ends the composition and does not post', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  type(page, 'నీరు');
  const before = posts(env).length;
  page.input.fire('keydown', { key: 'Enter', keyCode: 229, isComposing: false });
  assert.equal(posts(env).length, before, 'nothing is posted');
  page.input.fire('keydown', { key: 'Enter', keyCode: 13 });
  assert.equal(posts(env).length, before + 1, 'a plain Enter posts');
});

// ---- review fix IN-B02 (2026-10-29): a post with no readable answer asks for
// the list again, so a comment the server did store shows before a second press. ----

test('IN-B02: a post that timed out asks for the list again', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  type(page, 'Shelter is open');
  page.post.fire('click');
  env.advance(10000);
  await flush();
  const last = lastFetch(env);
  assert.equal(last.opts.method, 'GET', 'the list is asked for after the unknown outcome');
  last.reply(200, body([cm(1), cm(2, { is_own: true, author: 'me.k', words: 'Shelter is open' })]));
  await flush();
  assert.equal(page.items().length, 2, 'the stored comment shows');
  assert.equal(page.input.value, 'Shelter is open', 'the words stay');
});

test('IN-B02: a 201 whose body cannot be read asks for the list again', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  type(page, 'Shelter is open');
  page.post.fire('click');
  lastFetch(env).stall(201);
  await flush();
  env.advance(10000);
  await flush();
  assert.equal(lastFetch(env).opts.method, 'GET');
  assert.equal(page.error.textContent, "Couldn't post your comment. Try again.");
});

// ---- review fix IN-B06 (2026-10-29): the comments refresh when the tab comes
// back, and the listener goes with the section's close. ----

test('IN-B06: the comments refresh when the tab comes back, and not after close', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const before = env.fetches.length;
  env.doc.visibilityState = 'hidden';
  env.doc.dispatch('visibilitychange');
  assert.equal(env.fetches.length, before, 'nothing while hidden');
  env.doc.visibilityState = 'visible';
  env.doc.dispatch('visibilitychange');
  assert.equal(env.fetches.length, before + 1, 'the list is asked for again');
  page.view.close();
  assert.equal((env.doc.listeners.visibilitychange || []).length, 0, 'the listener is removed on close');
  page.view.open();
  page.view.open();
  assert.equal(env.doc.listeners.visibilitychange.length, 1, 'one listener per open section');
});

// ---- review fix round 2, SK-01 (2026-10-29): a thread longer than the reply
// cap keeps every reply reachable. The toggle counts reply_count, Show more
// replies reads the rest of the thread, and a poll that covers only the first
// replies never drops the ones after them, a reader's own new reply included. ----

function replyRange(from, to) {
  const out = [];
  for (let id = from; id <= to; id++) { out.push(cm(id, { words: 'reply ' + id })); }
  return out;
}
function threadIds(li) { return findAll(li, 'comment--reply').map((n) => wordsOf(n).textContent); }

test('SK-01: a long thread counts reply_count and Show more replies reads the rest', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: replyRange(2, 101), reply_count: 101 })]);
  const [li] = page.items();
  const toggle = find(li, 'comment-thread__toggle');
  const more = find(li, 'comment-thread__more');
  assert.equal(toggle.textContent, 'View 101 replies', 'the toggle counts every reply, not the 100 sent');
  assert.equal(more.hidden, true, 'folded, the thread shows no Show more replies');
  toggle.fire('click');
  assert.equal(more.hidden, false, 'an open thread with replies left offers them');
  assert.equal(more.textContent, 'Show more replies');
  assert.equal(more.tagName, 'BUTTON');
  more.fire('click');
  const call = lastFetch(env);
  assert.equal(call.address, '/api/reports/r1/comments?replies_of=1&reply_after=101');
  call.reply(200, body([cm(1, { reply_count: 101, replies: [cm(102, { words: 'reply 102' })] })], { more: false, next_after: 102 }));
  await flush();
  const ids = threadIds(li);
  assert.equal(ids.length, 101);
  assert.equal(ids[100], 'reply 102', 'the 101st reply lands last, oldest first');
  assert.equal(more.hidden, true, 'nothing is left to show');

  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { replies: replyRange(2, 101), reply_count: 101 })]));
  await flush();
  assert.equal(threadIds(li).length, 101, 'a poll that covers the first 100 keeps the 101st');
  assert.equal(threadIds(li)[100], 'reply 102');
});

test('SK-01: your own reply in a long thread stays at the next poll', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k', replies: replyRange(2, 101), reply_count: 101 })]);
  const [li] = page.items();
  replyButton(li).fire('click');
  type(page, 'the hall next door has room');
  page.post.fire('click');
  posts(env)[0].reply(201, cm(103, { is_own: true, words: 'mine' }));
  await flush();
  assert.equal(threadIds(li).length, 101);
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { author: 'ravi.k', replies: replyRange(2, 101), reply_count: 102 })]));
  await flush();
  const ids = threadIds(li);
  assert.equal(ids.length, 101, 'the poll did not drop the new reply');
  assert.equal(ids[100], 'mine');
  const toggle = find(li, 'comment-thread__toggle');
  toggle.fire('click');
  assert.equal(toggle.textContent, 'View 102 replies');
  toggle.fire('click');
  const more = find(li, 'comment-thread__more');
  assert.equal(more.hidden, false, 'reply 102 is still to be read');
  more.fire('click');
  lastFetch(env).reply(200, body([cm(1, { reply_count: 102, replies: [cm(102, { words: 'reply 102' }), cm(103, { is_own: true, words: 'mine' })] })], { more: false, next_after: 103 }));
  await flush();
  const after = threadIds(li);
  assert.equal(after.length, 102);
  assert.deepEqual(after.slice(99), ['reply 101', 'reply 102', 'mine'], 'the read reply sits before the newer own one');
  assert.equal(more.hidden, true);
});

test('SK-01: a failed Show more replies says so and can be pressed again', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: replyRange(2, 101), reply_count: 101 })]);
  const [li] = page.items();
  find(li, 'comment-thread__toggle').fire('click');
  const more = find(li, 'comment-thread__more');
  more.fire('click');
  lastFetch(env).reply(500, null);
  await flush();
  const error = find(li, 'comment-thread__more-error');
  assert.equal(error.hidden, false);
  assert.equal(error.textContent, "Couldn't load more replies. Try again.");
  assert.equal(more.hidden, false);
  const before = env.fetches.length;
  more.fire('click');
  assert.equal(env.fetches.length, before + 1, 'a second press asks again');
});

test('SK-01: a thread the server sends whole still drops a reply that went', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: [cm(2, { words: 'a' }), cm(3, { words: 'b' })], reply_count: 2 })]);
  const [li] = page.items();
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { replies: [cm(3, { words: 'b' })], reply_count: 1 })]));
  await flush();
  assert.deepEqual(threadIds(li), ['b']);
  assert.equal(find(li, 'comment-thread__toggle').textContent, 'View 1 reply');
});

// ---- review fix round 3, SK2-01 (2026-10-29): an open capped thread whose
// tail was read rereads that tail at the next poll, so a reply gone from it
// leaves the screen and a new reply beyond the first 100 becomes reachable
// without reopening the panel. ----

function openedLongThread(page) {
  const [li] = page.items();
  find(li, 'comment-thread__toggle').fire('click');
  const more = find(li, 'comment-thread__more');
  more.fire('click');
  return { li, more };
}

test('SK2-01: a gone reply and a new reply in the read tail of an open thread follow the poll', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: replyRange(2, 101), reply_count: 150 })]);
  const { li, more } = openedLongThread(page);
  lastFetch(env).reply(200, body([cm(1, { reply_count: 150, replies: replyRange(102, 151) })], { more: false, next_after: 151 }));
  await flush();
  assert.equal(threadIds(li).length, 150);
  assert.equal(more.hidden, true);

  // Reply 120 goes and reply 152 is posted by someone else: the counts agree.
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { replies: replyRange(2, 101), reply_count: 150 })]));
  await flush();
  const call = lastFetch(env);
  assert.equal(call.address, '/api/reports/r1/comments?replies_of=1&reply_after=101', 'the read tail is read again');
  call.reply(200, body([cm(1, { reply_count: 150, replies: replyRange(102, 152).filter((c) => c.id !== 120) })], { more: false, next_after: 152 }));
  await flush();
  const ids = threadIds(li);
  assert.equal(ids.length, 150);
  assert.equal(ids.includes('reply 120'), false, 'the gone reply left the screen');
  assert.equal(ids[149], 'reply 152', 'the new reply is on the screen');
  assert.equal(more.hidden, true);
});

test('SK2-01: a reread tail longer than one page keeps Show more replies', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: replyRange(2, 101), reply_count: 150 })]);
  const { li, more } = openedLongThread(page);
  lastFetch(env).reply(200, body([cm(1, { reply_count: 150, replies: replyRange(102, 151) })], { more: false, next_after: 151 }));
  await flush();
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { replies: replyRange(2, 101), reply_count: 300 })]));
  await flush();
  lastFetch(env).reply(200, body([cm(1, { reply_count: 300, replies: replyRange(102, 201) })], { more: true, next_after: 201 }));
  await flush();
  assert.equal(threadIds(li).length, 200, 'the held tail stays');
  assert.equal(more.hidden, false, 'replies after the page read are still to be read');
});

test('SK2-01: a thread never read past the first 100 is not read again', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: replyRange(2, 101), reply_count: 101 })]);
  find(page.items()[0], 'comment-thread__toggle').fire('click');
  const before = env.fetches.length;
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { replies: replyRange(2, 101), reply_count: 101 })]));
  await flush();
  assert.equal(env.fetches.length, before + 1, 'only the poll itself went out');
});

// ---- Quick 261030-u78 (WR-E04, D-12): Block beside Flag ----

function blockButton(li) { return find(li, 'comment__block'); }

// recordToasts gives the sandbox the app's toast function and keeps what it was
// asked to show.
function recordToasts(env) {
  const toasts = [];
  env.sandbox.Pinalert.showToast = (message) => { toasts.push(message); };
  return toasts;
}

function blockPosts(env) { return posts(env).filter((f) => /block-author$/.test(f.address)); }

test('Block sits right after Flag with its own name', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const [named] = page.items();
  const block = blockButton(named);
  assert.ok(block, 'a Block button exists');
  assert.equal(block.tagName, 'BUTTON');
  assert.equal(block.getAttribute('type'), 'button');
  assert.equal(block.textContent, 'Block');
  assert.equal(block.getAttribute('aria-label'), 'Block ravi.k');
  assert.equal(block.hidden, false);
  // Amended 2026-11-23 (quick 261123-p5w): Flag and Block are items of the ⋯
  // menu now, Block still right after Flag.
  const menu = find(named, 'comment__menu');
  assert.equal(menu.children[menu.children.indexOf(flagButton(named)) + 1], block, 'the next item after Flag');
  assert.equal(block.getAttribute('role'), 'menuitem');
});

test('Block is hidden where it does not belong', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { is_own: true, can_delete: true, author: 'me' }),
    cm(2, { is_own: true, held: true, author: 'me' }),
    cm(3, { author: '', author_kind: 'deleted_account' }),
    cm(4, { deleted: true, author: '', words: '' }),
    cm(5, { removed: true, author: '', words: '' }),
    cm(6, { hidden: true, author: '', words: '' })
  ]);
  const items = page.items();
  items.forEach((li, i) => assert.equal(blockButton(li).hidden, true, 'comment ' + (i + 1)));
  env.advance(30000);
  lastFetch(env).reply(200, body([
    cm(4, { deleted: true, author: '', words: '' }), cm(5, { removed: true, author: '', words: '' })
  ]));
  await flush();
  assert.equal(blockButton(page.items()[0]).hidden, true, 'still hidden after a poll');
});

test('Block stays when comments are closed', async () => {
  const env = load();
  const page = await start(env, [cm(1)], { comments_open: false });
  assert.equal(blockButton(page.items()[0]).hidden, false);
});

test('Block asks first in the box and only its Block button sends', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  const b = boxes.block;
  blockButton(li).fire('click');
  assert.equal(b.box.open, true, 'the box opens');
  assert.equal(blockPosts(env).length, 0, 'nothing is sent until the box says Block');
  assert.equal(b.title.textContent, 'Block ravi.k?');
  const lines = b.text.children.map((p) => p.textContent);
  // Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
  // have to see it."): a block hides their reports too, so the line names both.
  assert.deepEqual(lines, ['You will not see their reports or comments. They are not told.', 'You can unblock them in Settings, Blocked people.']);
  assert.equal(env.doc.activeElement, b.title, 'focus is on the title');
  assert.equal(b.cancel.focusCalls + b.yes.focusCalls, 0, 'no button is focused');
  b.cancel.fire('click');
  assert.equal(b.box.open, false);
  assert.equal(blockPosts(env).length, 0, 'Cancel sends nothing');
  assert.equal(env.doc.activeElement, moreButton(li), 'focus returns to ⋯ (quick 261123-p5w)');
  blockButton(li).fire('click');
  assert.equal(b.text.children.length, 2, 'the lines are replaced, not added to');
  b.yes.fire('click');
  assert.equal(blockPosts(env).length, 1);
  assert.equal(lastFetch(env).address, '/api/comments/1/block-author');
  assert.equal(lastFetch(env).opts.method, 'POST');
  assert.equal(lastFetch(env).opts.body, undefined, 'no body');
  blockButton(li).fire('click');
  assert.equal(b.box.open, false, 'a second press while it is out opens nothing');
  assert.equal(blockPosts(env).length, 1, 'and sends nothing more');
});

// Review CR-01 (2026-10-30): Block is offered only where the name is shown, so
// a New member comment has no Block, not even after a poll, and a press on the
// hidden button opens nothing.
test('no Block on a New member comment', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1, { author: 'New member', author_kind: 'new_member' }), cm(2, { author: '', author_kind: 'new_member' })]);
  page.items().forEach((li, i) => assert.equal(blockButton(li).hidden, true, 'comment ' + (i + 1)));
  assert.equal(flagButton(page.items()[0]).hidden, false, 'Flag stays');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { author: 'New member', author_kind: 'new_member' })]));
  await flush();
  assert.equal(blockButton(page.items()[0]).hidden, true, 'still hidden after a poll');
  blockButton(page.items()[0]).fire('click');
  assert.equal(boxes.block.box.open, false, 'no box opens');
  assert.equal(blockPosts(env).length, 0, 'nothing is sent');
});

test('a name that clears brings Block back at the next poll', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'New member', author_kind: 'new_member' })]);
  assert.equal(blockButton(page.items()[0]).hidden, true);
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1)]));
  await flush();
  assert.equal(blockButton(page.items()[0]).hidden, false);
  assert.equal(blockButton(page.items()[0]).getAttribute('aria-label'), 'Block ravi.k');
});

test('Block success: one toast, the list reloaded, focus on the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const toasts = recordToasts(env);
  const page = await start(env, [cm(1), cm(2, { author: 'meena.r' })]);
  const [named] = page.items();
  blockButton(named).fire('click');
  boxes.block.yes.fire('click');
  assert.equal(blockButton(named).getAttribute('aria-disabled'), 'true', 'busy while it runs');
  const before = env.fetches.length;
  lastFetch(env).reply(204, null);
  await flush();
  assert.deepEqual(toasts, ['ravi.k is blocked.']);
  assert.equal(env.fetches.length, before + 1, 'the list is asked again at once');
  assert.equal(lastFetch(env).opts.method, 'GET');
  assert.equal(env.doc.activeElement, find(page.view.el, 'comments__heading'));
  lastFetch(env).reply(200, body([cm(2, { author: 'meena.r' })]));
  await flush();
  assert.equal(page.items().length, 1, 'the blocked person left the list');
  assert.equal(wordsOf(page.items()[0]).textContent, 'The road is open');
  assert.equal(blockButton(page.items()[0]).getAttribute('aria-label'), 'Block meena.r');
  assert.equal(toasts.length, 1, 'one toast');
});

test('Block failures show the calm line and change nothing', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const toasts = recordToasts(env);
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  const attempt = async (answer) => {
    blockButton(li).fire('click');
    boxes.block.yes.fire('click');
    const before = env.fetches.length;
    answer(lastFetch(env));
    await flush();
    return env.fetches.length - before;
  };
  assert.equal(await attempt((f) => f.reply(429, { error: { field: 'rate_people', message: 'Too fast. You can try again in 20 seconds.' } })), 0, 'no list read');
  assert.equal(actionError(li).hidden, false);
  assert.equal(actionError(li).textContent, 'Too fast. You can try again in 20 seconds.');
  assert.equal(env.doc.activeElement, moreButton(li), 'focus returns to ⋯ (quick 261123-p5w)');
  assert.equal(blockButton(li).hasAttribute('aria-disabled'), false);
  assert.equal(await attempt((f) => f.reply(500, null)), 0);
  assert.equal(actionError(li).textContent, "Couldn't save that. Try again.");
  assert.equal(await attempt((f) => f.fail(new Error('network'))), 0);
  assert.equal(actionError(li).textContent, "Couldn't save that. Try again.");
  assert.deepEqual(toasts, [], 'no toast on any failure');
  assert.equal(page.items().length, 1);
});

test('Block on a comment that is gone reloads and shows no toast', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const toasts = recordToasts(env);
  const page = await start(env, [cm(1)]);
  blockButton(page.items()[0]).fire('click');
  boxes.block.yes.fire('click');
  const before = env.fetches.length;
  lastFetch(env).reply(404, { error: { field: 'comment', message: 'This comment is no longer available.' } });
  await flush();
  assert.equal(env.fetches.length, before + 1, 'a list read follows');
  assert.equal(lastFetch(env).opts.method, 'GET');
  assert.deepEqual(toasts, []);
  // Review WR-03: the comment is gone, so focus goes to the heading, never to
  // a Block button the reload may take away.
  assert.equal(env.doc.activeElement, find(page.view.el, 'comments__heading'));
});

test('Block offline sends nothing', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  env.sandbox.navigator.onLine = false;
  blockButton(li).fire('click');
  boxes.block.yes.fire('click');
  assert.equal(blockPosts(env).length, 0);
  assert.equal(actionError(li).textContent, "You're offline, so this wasn't saved. Try again when you have a signal.");
  assert.equal(env.doc.activeElement, moreButton(li), 'focus returns to ⋯ (quick 261123-p5w)');
});

test('Block with no box in the page asks with window.confirm', async () => {
  const env = load();
  const asked = [];
  env.doc.getElementById = () => null;
  env.sandbox.confirm =(question) => { asked.push(question); return true; };
  const page = await start(env, [cm(1)]);
  blockButton(page.items()[0]).fire('click');
  assert.deepEqual(asked, ['Block ravi.k?']);
  assert.equal(blockPosts(env).length, 1);
  assert.equal(lastFetch(env).address, '/api/comments/1/block-author');
});

test('a username written into the Block box is plain text', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1, { author: '<b>x</b>' })]);
  blockButton(page.items()[0]).fire('click');
  assert.equal(boxes.block.title.textContent, 'Block <b>x</b>?');
  assert.equal(blockButton(page.items()[0]).getAttribute('aria-label'), 'Block <b>x</b>');
});

// ---- Review WR-03 (2026-10-30): focus never lands on a gone or hidden Block ----

function heading(page) { return find(page.view.el, 'comments__heading'); }

test('WR-03: Cancel after the comment became a placeholder focuses the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1), cm(2)]);
  const li = page.items()[0];
  blockButton(li).fire('click');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { hidden: true, author: '', words: '' }), cm(2)]));
  await flush();
  assert.equal(find(li, 'comment__meta').hidden, true, 'the row is a placeholder now');
  boxes.block.cancel.fire('click');
  assert.equal(env.doc.activeElement, heading(page), 'focus is on the heading');
  assert.equal(blockButton(li).hidden, true);
});

test('WR-03: Cancel after the comment left the list focuses the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1), cm(2)]);
  const li = page.items()[0];
  blockButton(li).fire('click');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(2)]));
  await flush();
  assert.equal(page.items().length, 1, 'the comment left the list');
  boxes.block.cancel.fire('click');
  assert.equal(env.doc.activeElement, heading(page));
});

test('WR-03: a failed Block on a comment that became a placeholder keeps Block hidden and focuses the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  // The block leaves at 25 s and the poll at 30 s, inside the block's 10 s limit.
  env.advance(25000);
  blockButton(li).fire('click');
  boxes.block.yes.fire('click');
  const sent = lastFetch(env);
  assert.equal(sent.opts.method, 'POST');
  env.advance(5000);
  const poll = lastFetch(env);
  assert.equal(poll.opts.method, 'GET');
  poll.reply(200, body([cm(1, { removed: true, author: '', words: '' })]));
  await flush();
  sent.reply(500, null);
  await flush();
  assert.equal(blockButton(li).hidden, true, 'writeActions never unhides Block in a placeholder');
  assert.equal(find(li, 'comment__meta').hidden, true);
  assert.equal(env.doc.activeElement, heading(page), 'focus is on the heading');
});

test('WR-03: an offline Block on a comment that left the list focuses the heading', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1), cm(2)]);
  const li = page.items()[0];
  blockButton(li).fire('click');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(2)]));
  await flush();
  env.sandbox.navigator.onLine = false;
  boxes.block.yes.fire('click');
  assert.equal(blockPosts(env).length, 0);
  assert.equal(env.doc.activeElement, heading(page));
});

// ---- Review WR-04 (2026-10-30): after a block no loaded page keeps their words ----

// blockOn presses Block on li, says yes and answers the block with 204.
async function blockOn(env, boxes, li) {
  blockButton(li).fire('click');
  boxes.block.yes.fire('click');
  const sent = lastFetch(env);
  assert.ok(/block-author$/.test(sent.address));
  sent.reply(204, null);
  await flush();
}

// The reset drops the list at once, so the reply target is checked here and
// not by a later removeRoot: a reply to the blocked person is dropped with its
// mention, and a reply to anyone else stays.
test('WR-04: a reply to the blocked person is dropped from the box', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, [cm(1), cm(2, { author: 'meena.r' })]);
  const [ravi] = page.items();
  replyButton(ravi).fire('click');
  assert.equal(page.input.value, '@ravi.k ');
  await blockOn(env, boxes, ravi);
  assert.equal(page.replying.hidden, true, 'no Replying to the blocked person');
  assert.equal(page.input.value, '', 'the mention went with the target');
  lastFetch(env).reply(200, body([cm(2, { author: 'meena.r' })]));
  await flush();
  assert.equal(page.replying.hidden, true);
});

test('WR-04: a reply to someone else survives a block', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, [cm(1), cm(2, { author: 'meena.r' })]);
  const [ravi, meena] = page.items();
  replyButton(meena).fire('click');
  await blockOn(env, boxes, ravi);
  lastFetch(env).reply(200, body([cm(2, { author: 'meena.r' })]));
  await flush();
  assert.equal(page.replying.hidden, false, 'the reply to meena.r stays');
  assert.equal(page.input.value, '@meena.r ');
});

test('WR-04: a block on a middle page reads the list again from the first page', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, roots(1, 50), { more: true, next_after: 50, comment_count: 110 });
  const more = find(page.view.el, 'comments__more');
  more.fire('click');
  lastFetch(env).reply(200, body(roots(51, 100).map((c) => (c.id === 60 ? cm(60, { author: 'meena.r', words: 'c60' }) : c)), { more: true, next_after: 100, comment_count: 110 }));
  await flush();
  more.fire('click');
  lastFetch(env).reply(200, body(roots(101, 110), { more: false, next_after: 0, comment_count: 110 }));
  await flush();
  assert.equal(page.items().length, 110);
  await blockOn(env, boxes, page.items()[59]);
  const reload = lastFetch(env);
  assert.equal(reload.opts.method, 'GET');
  assert.ok(reload.address.endsWith('/comments'), 'the first page, it asked ' + reload.address);
  const sentBefore = env.fetches.length;
  reload.reply(200, body(roots(1, 50), { more: true, next_after: 50, comment_count: 109 }));
  await flush();
  assert.equal(env.fetches.length, sentBefore, 'no later page is read again by itself');
  const ids = shownIds(page);
  assert.equal(ids.length, 50, 'only the first page is on the list');
  assert.equal(ids.includes('c60'), false, 'the blocked words are gone');
  assert.equal(more.hidden, false, 'Show more is back for the rest');
  more.fire('click');
  assert.ok(lastFetch(env).address.endsWith('?after=50'), 'Show more starts again after the first page');
});

test('WR-04: a Show more answer already out when the block lands is ignored', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, roots(1, 50), { more: true, next_after: 50, comment_count: 70 });
  const more = find(page.view.el, 'comments__more');
  more.fire('click');
  const stale = lastFetch(env);
  assert.ok(stale.address.endsWith('?after=50'));
  await blockOn(env, boxes, page.items()[0]);
  const reload = lastFetch(env);
  assert.equal(reload.opts.method, 'GET');
  stale.reply(200, body(roots(51, 70), { more: false, next_after: 0, comment_count: 70 }));
  await flush();
  reload.reply(200, body(roots(2, 50), { more: true, next_after: 50, comment_count: 69 }));
  await flush();
  const ids = shownIds(page);
  assert.equal(ids.length, 49, 'the stale page was not written');
  assert.equal(ids.includes('c51'), false);
  assert.equal(more.hidden, false);
  assert.equal(more.hasAttribute('aria-disabled'), false, 'Show more can be pressed again');
  more.fire('click');
  assert.ok(lastFetch(env).address.endsWith('?after=50'));
});

test('WR-04: a failed Show more already out when the block lands says nothing', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, roots(1, 50), { more: true, next_after: 50, comment_count: 70 });
  find(page.view.el, 'comments__more').fire('click');
  const stale = lastFetch(env);
  await blockOn(env, boxes, page.items()[0]);
  const reload = lastFetch(env);
  reload.reply(200, body(roots(2, 50), { more: true, next_after: 50, comment_count: 69 }));
  await flush();
  stale.fail(new Error('network'));
  await flush();
  assert.equal(find(page.view.el, 'comments__more-error').hidden, true, 'no error for a read the block made stale');
});

test('WR-04: a reply read already out when the block lands is ignored', async () => {
  const env = load();
  const boxes = addBoxes(env);
  recordToasts(env);
  const page = await start(env, [
    cm(1, { author: 'meena.r', words: 'root', replies: replyRange(2, 101), reply_count: 102 }),
    cm(300, { author: 'ravi.k', words: 'ravi root' })
  ]);
  const [threadLi, raviLi] = page.items();
  find(threadLi, 'comment-thread__toggle').fire('click');
  find(threadLi, 'comment-thread__more').fire('click');
  const stale = lastFetch(env);
  assert.ok(stale.address.includes('replies_of=1'));
  await blockOn(env, boxes, raviLi);
  const reload = lastFetch(env);
  reload.reply(200, body([cm(1, { author: 'meena.r', words: 'root', replies: [], reply_count: 0 })]));
  await flush();
  stale.reply(200, body([cm(1, { author: 'meena.r', reply_count: 102, replies: [cm(102, { words: 'reply 102' })] })], { more: false, next_after: 102 }));
  await flush();
  const [li] = page.items();
  assert.equal(page.items().length, 1);
  assert.deepEqual(threadIds(li), [], 'no reply by the blocked person came back');
});

// Review IN-01 (2026-10-30): sendBlock has its own busy guard. The box here
// fires its close event later, as a browser may, so a second fast press of its
// Block button reaches sendBlock while the first request is out.
test('IN-01: a second Block press while sending sends nothing more', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const b = boxes.block;
  const later = [];
  b.box.close = () => { if (b.box.open) { b.box.open = false; later.push(() => b.box.fire('close')); } };
  const page = await start(env, [cm(1)]);
  blockButton(page.items()[0]).fire('click');
  b.yes.fire('click');
  b.yes.fire('click');
  later.forEach((fn) => fn());
  assert.equal(blockPosts(env).length, 1, 'one request');
});

// ---- Quick 261123-p5w (owner, Phase 9 check 1: "i think we should show the
// comments section how instagram does"): the line under a comment is
// "2 min ago · Reply", the thumbs up sits at the right end of the comment, and
// Delete, Flag and Block sit in the small menu of one ⋯ button. ----

function menuOf(li) { return find(li, 'comment__menu'); }
function shownItems(li) { return menuOf(li).children.filter((n) => !n.hidden); }
function key(el, name, over = {}) { return el.fire('keydown', { key: name, ...over }); }

test('p5w: the line under a comment is the time, a dot and Reply, and the like is at the right end', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 3 })]);
  const li = page.items()[0];
  const meta = find(li, 'comment__meta');
  const shown = meta.children.filter((n) => !n.hidden).map((n) => n.className);
  assert.deepEqual(shown, ['comment__time comment__time--meta', 'comment__dot', 'comment__reply', 'comment__more-wrap'], 'time · Reply, then ⋯ at the end');
  assert.equal(meta.children[meta.children.length - 1].children[0], moreButton(li), '⋯ ends the line');
  assert.equal(find(meta, 'comment__dot').getAttribute('aria-hidden'), 'true', 'the dot is not read');
  assert.equal(find(meta, 'comment__like'), null, 'the like left the meta line');
  const row = find(li, 'comment__row');
  const side = row.children[row.children.length - 1];
  assert.ok(side.hasClass('comment__side'), 'the side column is the last part of the row');
  assert.equal(side.children[0], likeButton(li), 'the thumbs up is first at the right end');
  assert.equal(likeButton(li).getAttribute('aria-pressed'), 'false');
  assert.equal(find(likeButton(li), 'comment__like-count').textContent, '3', 'the count is beside the thumb');
});

test('p5w: a closed report shows the time alone, with no dot and no Reply', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 2 })], { comments_open: false });
  const li = page.items()[0];
  assert.equal(find(li, 'comment__dot').hidden, true);
  assert.equal(find(li, 'comment__reply').hidden, true);
  assert.equal(likeButton(li).hidden, true, 'no Like on a closed report');
  assert.equal(find(li, 'comment__likes').hidden, false, 'the count shows as plain text');
  assert.equal(moreButton(li).hidden, false, 'Flag and Block stay, so ⋯ stays');
});

test('p5w: ⋯ holds only what applies', async () => {
  const env = load();
  const page = await start(env, [
    cm(1, { is_own: true, can_delete: true, author: 'me' }),
    cm(2, { author: 'ravi.k' }),
    cm(3, { author: 'New member', author_kind: 'new_member' }),
    cm(4, { is_own: true, held: true, can_delete: true, author: 'me' }),
    cm(5, { deleted: true, author: '', words: '' })
  ]);
  const [own, other, newbie, held, gone] = page.items();
  assert.deepEqual(shownItems(own).map((n) => n.textContent), ['Delete'], 'your own comment: Delete only');
  assert.deepEqual(shownItems(other).map((n) => n.textContent), ['Flag', 'Block'], 'someone else: Flag and Block');
  assert.deepEqual(shownItems(newbie).map((n) => n.textContent), ['Flag'], 'a name not shown: Flag only');
  assert.deepEqual(shownItems(held).map((n) => n.textContent), ['Delete'], 'your held comment: Delete only');
  assert.equal(moreButton(gone).hidden, true, 'a placeholder has no ⋯');
  assert.equal(find(gone, 'comment__side').hidden, true, 'and no side column');
  const more = moreButton(other);
  assert.equal(more.tagName, 'BUTTON');
  assert.equal(more.getAttribute('type'), 'button');
  assert.equal(more.getAttribute('aria-label'), 'More for this comment');
  assert.equal(more.getAttribute('aria-haspopup'), 'menu');
  assert.equal(more.getAttribute('aria-expanded'), 'false');
  assert.equal(more.getAttribute('aria-controls'), menuOf(other).id);
  assert.equal(menuOf(other).getAttribute('role'), 'menu');
  assert.equal(menuOf(other).hidden, true, 'the menu starts closed');
  shownItems(other).forEach((item) => {
    assert.equal(item.tagName, 'BUTTON');
    assert.equal(item.getAttribute('role'), 'menuitem');
    assert.ok(item.hasClass('comment__item'), item.textContent + ' keeps the menu item look after a write');
  });
});

test('p5w: ⋯ opens on its first item, the arrows move, Escape closes and returns focus', async () => {
  const env = load();
  const page = await start(env, [cm(1, { author: 'ravi.k' })]);
  const li = page.items()[0];
  const more = moreButton(li);
  more.fire('click');
  assert.equal(menuOf(li).hidden, false, 'Enter, Space or a press opens it');
  assert.equal(more.getAttribute('aria-expanded'), 'true');
  assert.equal(env.doc.activeElement, flagButton(li), 'focus is on the first item');
  key(menuOf(li), 'ArrowDown');
  assert.equal(env.doc.activeElement, blockButton(li));
  key(menuOf(li), 'ArrowDown');
  assert.equal(env.doc.activeElement, flagButton(li), 'the arrows wrap');
  key(menuOf(li), 'ArrowUp');
  assert.equal(env.doc.activeElement, blockButton(li));
  key(menuOf(li), 'Home');
  assert.equal(env.doc.activeElement, flagButton(li));
  key(menuOf(li), 'End');
  assert.equal(env.doc.activeElement, blockButton(li));
  const esc = key(menuOf(li), 'Escape');
  assert.equal(esc.stopped, true, 'Escape stops at the menu, so no window or panel around it closes');
  assert.equal(menuOf(li).hidden, true);
  assert.equal(more.getAttribute('aria-expanded'), 'false');
  assert.equal(env.doc.activeElement, more, 'focus returns to ⋯');
  key(more, 'ArrowUp');
  assert.equal(menuOf(li).hidden, false, 'ArrowUp opens it');
  assert.equal(env.doc.activeElement, blockButton(li), 'on its last item');
  key(menuOf(li), 'Tab');
  assert.equal(menuOf(li).hidden, true, 'Tab closes it');
  more.fire('click');
  more.fire('click');
  assert.equal(menuOf(li).hidden, true, 'a second press closes it');
  assert.equal(env.doc.activeElement, more);
});

test('p5w: one menu is open at a time and a press elsewhere closes it', async () => {
  const env = load();
  const page = await start(env, [cm(1), cm(2)]);
  const [a, b] = page.items();
  moreButton(a).fire('click');
  moreButton(b).fire('click');
  assert.equal(menuOf(a).hidden, true, 'opening the second closes the first');
  assert.equal(menuOf(b).hidden, false);
  (env.doc.listeners.pointerdown || []).slice().forEach((fn) => fn({ type: 'pointerdown', target: find(a, 'comment__words') }));
  assert.equal(menuOf(b).hidden, true, 'a press outside closes it');
  assert.equal((env.doc.listeners.pointerdown || []).length, 0, 'the outside listener goes with it');
});

test('p5w: an item closes the menu and its box returns focus to ⋯', async () => {
  const env = load();
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1, { is_own: true, can_delete: true, author: 'me' })]);
  const li = page.items()[0];
  moreButton(li).fire('click');
  assert.equal(env.doc.activeElement, deleteButton(li));
  deleteButton(li).fire('click');
  assert.equal(menuOf(li).hidden, true, 'the menu closes before the box opens');
  assert.equal(boxes.box.open, true);
  boxes.cancel.fire('click');
  assert.equal(env.doc.activeElement, moreButton(li), 'focus returns to ⋯');
});

test('p5w: Flagged stays in the menu and opens nothing', async () => {
  const env = load();
  const opened = [];
  env.sandbox.PinalertFlag = { openForComment(opts) { opened.push(opts); } };
  const page = await start(env, [cm(1, { viewer_flagged: true })]);
  const li = page.items()[0];
  moreButton(li).fire('click');
  assert.equal(flagButton(li).textContent, 'Flagged');
  assert.equal(flagButton(li).getAttribute('aria-disabled'), 'true');
  assert.ok(flagButton(li).hasClass('comment__item'), 'Flagged keeps the menu item look');
  flagButton(li).fire('click');
  assert.equal(opened.length, 0);
  assert.equal(menuOf(li).hidden, false, 'the menu stays open');
});

test('p5w: a comment that becomes a placeholder while its menu is open closes it', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: [cm(2)], reply_count: 1 })]);
  const li = page.items()[0];
  moreButton(li).fire('click');
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { removed: true, author: '', words: '', replies: [cm(2)], reply_count: 1 })]));
  await flush();
  assert.equal(menuOf(li).hidden, true);
  assert.equal(moreButton(li).hidden, true);
  assert.equal(env.doc.activeElement, heading(page), 'focus goes to the heading, never to a hidden item');
});

test('p5w: closing the section closes an open menu', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const li = page.items()[0];
  moreButton(li).fire('click');
  page.view.close();
  assert.equal(menuOf(li).hidden, true);
});

// Quick 261124-v8n (owner 2026-11-24): on a moderator account's page (the root
// marked data-read-only) the comments stay readable but there is no box, no
// Reply, no Like (the count shows as text), and no Delete, Flag, Block or More.
test('v8n: a read only page shows the comments with no controls', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, [cm(1, { likes: 3 }), cm(2), cm(3, { can_delete: true, is_own: true })]);
  assert.equal(page.form.hidden, true, 'no comment box');
  const [counted, none, own] = page.items();
  assert.equal(wordsOf(counted).textContent, 'The road is open', 'the words stay readable');
  for (const li of [counted, none, own]) {
    assert.equal(replyButton(li).hidden, true, 'no Reply');
    assert.equal(likeButton(li).hidden, true, 'no Like');
    assert.equal(moreButton(li).hidden, true, 'no More');
    assert.equal(flagButton(li).hidden, true, 'no Flag');
    assert.equal(deleteButton(li).hidden, true, 'no Delete');
  }
  const text = find(counted, 'comment__likes');
  assert.equal(text.hidden, false, 'the like count shows as text');
  assert.equal(text.getAttribute('aria-label'), '3 likes');
  assert.equal(find(none, 'comment__likes').hidden, true);
  assert.equal(posts(env).length, 0);
});

test('v8n: a normal page keeps every control', async () => {
  const env = load();
  const page = await start(env, [cm(1, { likes: 3 })]);
  assert.equal(page.form.hidden, false);
  const [li] = page.items();
  assert.equal(replyButton(li).hidden, false);
  assert.equal(likeButton(li).hidden, false);
  assert.equal(moreButton(li).hidden, false);
});

// ---- quick 261127-03h (owner 2026-11-27: "we should have the comment section
// also"): the comments on the Demo page. Every call goes to the visit's sandbox
// base, Flag and Block are never offered (the Demo has no route for either),
// the box, Reply, Like and Delete stay, and a Demo page with no usable base
// sends nothing at all (fail closed, CR-B02). The real page's cases above stay
// as they are. ----

test('03h: on the Demo page the list, a post, a like, an unlike and a delete go to the Demo base', async () => {
  const env = load({ demo: true });
  const boxes = addBoxes(env);
  const page = await start(env, [cm(1), cm(2, { author: 'demo_visitor', is_own: true, can_delete: true })]);
  assert.equal(env.fetches[0].address, DEMO_BASE + '/reports/r1/comments', 'the list');
  assert.equal(env.fetches[0].opts.method, 'GET');

  type(page, 'Water is at the second step now');
  page.input.fire('keydown', { key: 'Enter' });
  const post = posts(env)[0];
  assert.equal(post.address, DEMO_BASE + '/reports/r1/comments', 'a post');
  post.reply(201, cm(3, { author: 'demo_visitor', is_own: true, can_delete: true, words: 'Water is at the second step now' }));
  await flush();

  const [other, own] = page.items();
  likeButton(other).fire('click');
  assert.equal(lastFetch(env).address, DEMO_BASE + '/comments/1/like', 'a like');
  lastFetch(env).reply(200, { likes: 1, viewer_liked: true });
  await flush();
  likeButton(other).fire('click');
  assert.equal(lastFetch(env).address, DEMO_BASE + '/comments/1/unlike', 'an unlike');
  lastFetch(env).reply(200, { likes: 0, viewer_liked: false });
  await flush();

  deleteButton(own).fire('click');
  assert.equal(boxes.box.open, true, 'the Delete box asks first');
  boxes.yes.fire('click');
  assert.equal(lastFetch(env).address, DEMO_BASE + '/comments/2/delete', 'a delete');
  assert.equal(lastFetch(env).opts.method, 'POST');
  for (const call of env.fetches) {
    assert.equal(call.address.startsWith('/api/'), false, 'nothing goes to the real /api: ' + call.address);
  }
});

test('03h: on the Demo page someone else\'s comment has no Flag, no Block and no More', async () => {
  const env = load({ demo: true });
  const page = await start(env, [cm(1), cm(2, { author: 'relief_volunteer', likes: 2 })]);
  for (const li of page.items()) {
    assert.equal(flagButton(li).hidden, true, 'no Flag');
    assert.equal(blockButton(li).hidden, true, 'no Block');
    assert.equal(moreButton(li).hidden, true, 'no More with nothing in it');
  }
  // A poll rewrites the actions and they stay hidden.
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1), cm(2, { author: 'relief_volunteer', likes: 2 })]));
  await flush();
  assert.equal(flagButton(page.items()[0]).hidden, true, 'still no Flag after a poll');
  assert.equal(blockButton(page.items()[0]).hidden, true, 'still no Block after a poll');
});

test('03h: on the Demo page your own comment has More with Delete only, and Reply, Like and the box stay', async () => {
  const env = load({ demo: true });
  const page = await start(env, [cm(1), cm(2, { author: 'demo_visitor', is_own: true, can_delete: true })]);
  const [other, own] = page.items();
  assert.equal(moreButton(own).hidden, false, 'More on your own comment');
  assert.equal(deleteButton(own).hidden, false, 'it holds Delete');
  assert.equal(flagButton(own).hidden, true, 'and no Flag');
  assert.equal(blockButton(own).hidden, true, 'and no Block');
  assert.equal(page.form.hidden, false, 'the box is there');
  assert.equal(replyButton(other).hidden, false, 'Reply is there');
  assert.equal(likeButton(other).hidden, false, 'Like is there');
  assert.equal(likeButton(own).hidden, false, 'Like on your own comment too');
});

test('03h: the data-demo carrier alone hides Flag and Block', async () => {
  const env = load({ demoCarrier: true });
  env.sandbox.PinalertApiBase = DEMO_BASE;
  const page = await start(env, [cm(1)]);
  assert.equal(env.fetches[0].address, DEMO_BASE + '/reports/r1/comments');
  assert.equal(flagButton(page.items()[0]).hidden, true, 'no Flag');
  assert.equal(blockButton(page.items()[0]).hidden, true, 'no Block');
});

test('03h: a Demo page with no usable base sends no request at all', async () => {
  const env = load({ demoCarrier: true });
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  view.open();
  await flush();
  assert.equal(env.fetches.length, 0, 'nothing is sent, never to /api');
  assert.equal(find(view.el, 'comments__error').hidden, false, 'the error line shows');
  assert.equal(find(view.el, 'comments__error-line').textContent, 'Check your connection and try again.');
  find(view.el, 'comments__retry').fire('click');
  await flush();
  assert.equal(env.fetches.length, 0, 'Try again sends nothing either');
  env.advance(30000);
  await flush();
  assert.equal(env.fetches.length, 0, 'the poll sends nothing');
  view.close();
});

test('03h: with no Demo flag, Flag and Block still show', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  assert.equal(env.fetches[0].address, '/api/reports/r1/comments', 'the real page stays on /api');
  assert.equal(flagButton(page.items()[0]).hidden, false, 'Flag');
  assert.equal(blockButton(page.items()[0]).hidden, false, 'Block');
  assert.equal(moreButton(page.items()[0]).hidden, false, 'More');
});

// ---- quick 261127-lp0: the box stays in view, the over limit counter, whole
// usernames ----
//
// inScroller puts the section's mount inside a scroller with the browser parts
// revealComposer reads: the scroller's box and scrollTo, the form's box, the
// computed styles, matchMedia and visualViewport. The numbers are the live
// look of quick 261127-03h on a 390 wide phone: the form ended at 794 and the
// bottom bar started at 779, the scroller's bottom. The gap is the box's
// scroll-margin-bottom, 16px.
//
// Amended 2026-11-27 (quick 261127-lp0, review): the fake is honest. scrollTo
// clamps to scrollHeight - clientHeight, as a browser does, and moves the box
// by the distance really scrolled; the keyboard room after the box adds to the
// scrollHeight. Before, a scrollTo moved nothing, so no case could show a
// scroller stuck at its end. position replaces fixed: 'fixed' is the laptop's
// pinned box and 'sticky' the profile report window's. atEnd starts the
// scroller at its end. move(dy) is the person scrolling by hand.
function inScroller(env, page, {
  form = { top: 700, bottom: 794 }, view = { top: 100, bottom: 779 },
  position = 'static', calm = false, viewport = null, between = false, scroller: hasScroller = true,
  atEnd = false
} = {}) {
  const box = { ...form };
  const roomHeight = () => {
    const parent = page.form.parentNode;
    const room = parent ? parent.children.find((n) => n.hasClass('composer__room')) : null;
    return room ? parseFloat(room.style.height) || 0 : 0;
  };
  const record = (el, moves) => {
    el.scrolls = [];
    el.scrollTo = (opts) => {
      el.scrolls.push(opts);
      const to = Math.max(0, Math.min(opts.top, el.scrollHeight - el.clientHeight));
      if (moves) {
        box.top -= to - el.scrollTop;
        box.bottom -= to - el.scrollTop;
      }
      el.scrollTop = to;
    };
    el.getBoundingClientRect = () => ({ top: view.top, bottom: view.bottom, height: view.bottom - view.top });
    return el;
  };
  const outer = record(new FakeEl(env.doc, 'div'), true);
  outer.overflowY = hasScroller ? 'auto' : 'visible';
  Object.defineProperty(outer, 'scrollHeight', { get() { return 2000 + roomHeight(); }, configurable: true });
  outer.clientHeight = view.bottom - view.top;
  outer.scrollTop = atEnd ? 2000 - outer.clientHeight : 400;
  let holder = outer;
  let mid = null;
  if (between) {
    // overflow-x hidden alone reports overflowY auto, but this box never scrolls.
    mid = record(new FakeEl(env.doc, 'div'), false);
    mid.overflowY = 'auto';
    mid.scrollTop = 0;
    mid.scrollHeight = 900;
    mid.clientHeight = 900;
    outer.appendChild(mid);
    holder = mid;
  }
  holder.appendChild(page.mount);
  env.doc.body = new FakeEl(env.doc, 'body');
  env.doc.body.appendChild(outer);
  page.form.getBoundingClientRect = () => ({ top: box.top, bottom: box.bottom, height: box.bottom - box.top });
  env.sandbox.getComputedStyle = (n) => (n === page.form
    ? { position, scrollMarginBottom: '16px', overflowY: 'visible' }
    : { position: 'static', overflowY: n.overflowY || 'visible' });
  env.sandbox.matchMedia = (q) => ({ matches: calm && q === '(prefers-reduced-motion: reduce)' });
  env.sandbox.visualViewport = viewport;
  const pageScrolls = [];
  env.sandbox.scrollTo = (...a) => { pageScrolls.push(['scrollTo', a]); };
  env.sandbox.scrollBy = (...a) => { pageScrolls.push(['scrollBy', a]); };
  const move = (dy) => { outer.scrollTop += dy; box.top -= dy; box.bottom -= dy; };
  const room = () => {
    const parent = page.form.parentNode;
    return parent ? parent.children.find((n) => n.hasClass('composer__room')) || null : null;
  };
  return { outer, mid, box, pageScrolls, move, room };
}

// fakeViewport is a visualViewport with its resize listeners.
function fakeViewport(height) {
  const vp = {
    offsetTop: 0, height, listeners: [],
    addEventListener(type, fn) { if (type === 'resize') { vp.listeners.push(fn); } },
    removeEventListener(type, fn) { if (type === 'resize') { vp.listeners = vp.listeners.filter((f) => f !== fn); } },
    resize(h) { vp.height = h; vp.listeners.slice().forEach((fn) => fn({ type: 'resize' })); }
  };
  return vp;
}

test('lp0 a: Reply at the page end scrolls the box above the bottom bar, once', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const s = inScroller(env, page);
  replyButton(page.items()[0]).fire('click');
  assert.equal(page.replying.hidden, false);
  assert.equal(s.outer.scrolls.length, 1, 'one scroll for the whole change');
  assert.equal(s.outer.scrolls[0].top, 400 + 31, '794 + 16 - 779 = 31');
  assert.equal(s.outer.scrolls[0].behavior, 'smooth');
  assert.equal(s.pageScrolls.length, 0, 'the window is never scrolled');
});

test('lp0 b: with reduced motion the scroll is instant', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const s = inScroller(env, page, { calm: true });
  replyButton(page.items()[0]).fire('click');
  assert.equal(s.outer.scrolls.length, 1);
  assert.equal(s.outer.scrolls[0].behavior, 'auto');
});

// Amended 2026-11-27 (quick 261127-lp0, review): the profile report window's
// sticky box is pinned too. A stuck sticky box never moves when its scroller
// scrolls, so a scroll would only move the comments under it.
test('lp0 c and d: a box already in view, or a pinned box (laptop fixed, profile window sticky), is not scrolled', async () => {
  for (const opts of [{ form: { top: 500, bottom: 600 } }, { position: 'fixed' }, { position: 'sticky' }]) {
    const env = load();
    const page = await start(env, [cm(1)]);
    const s = inScroller(env, page, opts);
    replyButton(page.items()[0]).fire('click');
    assert.equal(page.replying.hidden, false);
    assert.equal(s.outer.scrolls.length, 0, JSON.stringify(opts));
  }
});

test('lp0 e: a refused post shows its line in view and keeps the words', async () => {
  const env = load();
  const page = await start(env, []);
  const s = inScroller(env, page);
  type(page, 'words to keep');
  assert.equal(s.outer.scrolls.length, 0, 'typing alone never scrolls');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(400, { error: { field: 'words', message: 'A comment can be up to 280 letters.' } });
  await flush();
  assert.equal(page.error.hidden, false);
  assert.equal(page.error.textContent, 'A comment can be up to 280 letters.');
  assert.equal(s.outer.scrolls.length, 1, 'one reveal for the error line');
  assert.equal(page.input.value, 'words to keep');
});

test('lp0 f: the counter reveals the box when it first shows, not on every key', async () => {
  const env = load();
  const page = await start(env, []);
  const s = inScroller(env, page);
  type(page, 'a'.repeat(240));
  assert.equal(page.counter.hidden, false);
  assert.equal(s.outer.scrolls.length, 1, 'the first show at 240 reveals once');
  for (let n = 241; n <= 250; n += 1) {
    type(page, 'a'.repeat(n));
  }
  assert.equal(s.outer.scrolls.length, 1, '241 to 250 do not');
  type(page, 'a'.repeat(239));
  assert.equal(page.counter.hidden, true);
  // Amended 2026-11-27 (quick 261127-lp0, review): with the honest fake the
  // first reveal left the box in view, so the person scrolls it back under the
  // bar before the counter shows again.
  s.move(-31);
  type(page, 'a'.repeat(240));
  assert.equal(s.outer.scrolls.length, 2, 'shown again, it reveals again');
});

test('lp0 g: the keyboard opening reveals the box while the field has focus', async () => {
  const env = load();
  const page = await start(env, []);
  const vp = fakeViewport(844);
  const s = inScroller(env, page, { form: { top: 400, bottom: 520 }, viewport: vp });
  page.input.focus();
  page.input.fire('focus');
  page.input.fire('focus');
  assert.equal(vp.listeners.length, 1, 'one listener, however often the field takes focus');
  assert.equal(s.outer.scrolls.length, 0, 'in view before the keyboard');
  vp.resize(500);
  assert.equal(s.outer.scrolls.length, 1, 'one reveal against the 500 high view');
  assert.equal(s.outer.scrolls[0].top, 400 + (520 + 16 - 500));
  page.input.fire('blur');
  assert.equal(vp.listeners.length, 0, 'blur removes the listener');
  vp.resize(400);
  assert.equal(s.outer.scrolls.length, 1, 'a resize after blur does nothing');
  page.input.fire('focus');
  assert.equal(vp.listeners.length, 1);
  page.view.close();
  assert.equal(vp.listeners.length, 0, 'close removes the listener');
});

test('lp0 h: a box taller than the view stops where its top meets the view top', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const s = inScroller(env, page, { form: { top: 300, bottom: 1100 } });
  replyButton(page.items()[0]).fire('click');
  assert.equal(s.outer.scrolls.length, 1);
  assert.equal(s.outer.scrolls[0].top, 400 + (300 - 100), 'the Replying to row stays in view');
});

test('lp0 i: with no scroller nothing scrolls, not the page either', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const s = inScroller(env, page, { scroller: false });
  replyButton(page.items()[0]).fire('click');
  assert.equal(s.outer.scrolls.length, 0);
  assert.equal(s.pageScrolls.length, 0, 'the window is never scrolled');
});

test('lp0 j: a box that reports overflowY auto but cannot scroll is passed', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const s = inScroller(env, page, { between: true });
  replyButton(page.items()[0]).fire('click');
  assert.equal(s.mid.scrolls.length, 0, 'the box that never scrolls is passed');
  assert.equal(s.outer.scrolls.length, 1, 'the real scroller gets the one scroll');
});

test('lp0: past 280 letters the counter reads N too many, spoken once', async () => {
  const env = load();
  const page = await start(env, []);
  type(page, 'a'.repeat(280));
  assert.equal(page.counter.textContent, '0 left');
  assert.equal(page.counter.className, 'composer__counter');
  type(page, 'a'.repeat(281));
  assert.equal(page.counter.textContent, '1 too many', 'never "-1 left"');
  assert.ok(page.counter.hasClass('composer__counter--over'));
  assert.ok(page.counter.hasClass('composer__counter'));
  assert.equal(page.status.textContent, '1 too many', 'spoken on crossing');
  page.status.textContent = 'marker';
  type(page, 'a'.repeat(282));
  assert.equal(page.counter.textContent, '2 too many');
  assert.equal(page.status.textContent, 'marker', 'not spoken on the next key');
  type(page, 'a'.repeat(290));
  assert.equal(page.counter.textContent, '10 too many');
  assert.ok(page.counter.hasClass('composer__counter--over'));
  type(page, 'a'.repeat(280));
  assert.equal(page.counter.textContent, '0 left');
  assert.equal(page.counter.className, 'composer__counter', 'no over class at 280');
  // Post still sends, and the server's own sentence is shown.
  type(page, 'a'.repeat(281));
  page.input.fire('keydown', { key: 'Enter' });
  assert.equal(posts(env).length, 1, 'no client side block');
  posts(env)[0].reply(400, { error: { field: 'words', message: 'A comment can be up to 280 letters.' } });
  await flush();
  assert.equal(page.error.textContent, 'A comment can be up to 280 letters.');
  assert.equal(page.input.value, 'a'.repeat(281), 'the words stay');
});

test('lp0: a break chance sits between the username and the words', async () => {
  const env = load();
  const page = await start(env, [cm(1, { replies: [cm(2, { author: 'relief_volunteer', words: '@ravi.k singhnagar_updates' })], reply_count: 1 })]);
  const check = (li, label) => {
    const bodyEl = find(li, 'comment__body');
    assert.ok(bodyEl.children[0].hasClass('comment__head'), label + ': the head first');
    assert.equal(bodyEl.children[1].tagName, 'WBR', label + ': then a wbr');
    assert.ok(bodyEl.children[2].hasClass('comment__words'), label + ': then the words');
    assert.equal(bodyEl.children[1].children.length, 0, label + ': the wbr holds nothing');
    assert.equal(bodyEl.children[1].textContent, '', label + ': and nothing is read');
  };
  check(page.items()[0], 'a comment');
  const replyLi = findAll(page.view.el, 'comment--reply')[0];
  assert.ok(replyLi, 'the reply is built');
  check(replyLi, 'a reply');
  // A poll rewrites the comment in place and keeps the order.
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { words: 'The road is closed again', replies: [cm(2, { author: 'relief_volunteer', words: '@ravi.k singhnagar_updates' })], reply_count: 1 })]));
  await flush();
  assert.equal(wordsOf(page.items()[0]).textContent, 'The road is closed again');
  check(page.items()[0], 'after a poll');
});

// Amended 2026-11-27 (quick 261127-lp0, review): every host now gets a plain
// focus, so a phone keeps its own lift of the field above the keyboard. The
// reveal runs two frames later instead (case n), after WebKit's caret scroll.
test('lp0 k: Reply focuses plainly on every host, so the browser keeps its own scroll', async () => {
  for (const [opts, want] of [[{}, false], [{ position: 'fixed' }, false], [{ position: 'sticky' }, false], [{ scroller: false }, false]]) {
    const env = load();
    const page = await start(env, [cm(1)]);
    inScroller(env, page, opts);
    const calls = [];
    const own = page.input.focus;
    page.input.focus = function (arg) { calls.push(arg); return own.call(this, arg); };
    replyButton(page.items()[0]).fire('click');
    assert.equal(calls.length, 1, JSON.stringify(opts));
    assert.equal(!!(calls[0] && calls[0].preventScroll === true), want, JSON.stringify(opts) + ': the browser keeps its own scroll');
    assert.equal(env.doc.activeElement, page.input);
  }
});

test('lp0 l: the counter shown by a paste reveals the box after the field grows', async () => {
  const env = load();
  const page = await start(env, []);
  const s = inScroller(env, page, { form: { top: 600, bottom: 700 } });
  // autosize grows the field; the box's bottom moves from 700 to 800 with it.
  Object.defineProperty(page.input, 'scrollHeight', { get() { return page.input.value.length > 100 ? 120 : 24; }, configurable: true });
  const grow = page.form.getBoundingClientRect;
  page.form.getBoundingClientRect = () => {
    const r = grow();
    return page.input.style.height === '120px' ? { top: r.top, bottom: r.bottom + 100, height: r.height + 100 } : r;
  };
  type(page, 'a'.repeat(281));
  assert.equal(s.outer.scrolls.length, 1);
  assert.equal(s.outer.scrolls[0].top, 400 + (800 + 16 - 779), 'measured after autosize');
});

// ---- quick 261127-lp0, review fixes ----

test('lp0 m: the sticky box in the profile report window is never scrolled, not on a new line or the keyboard', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const vp = fakeViewport(844);
  const s = inScroller(env, page, { position: 'sticky', viewport: vp, atEnd: true });
  Object.defineProperty(page.input, 'scrollHeight', { get() { return 24 * (1 + Math.floor(page.input.value.length / 40)); }, configurable: true });
  replyButton(page.items()[0]).fire('click');
  page.input.fire('focus');
  type(page, 'a'.repeat(90));
  vp.resize(500);
  assert.equal(s.outer.scrolls.length, 0, 'the scroller under a stuck sticky box is left alone');
  assert.equal(s.room(), null, 'no keyboard room either');
});

test('lp0 n: the Reply reveal waits two frames, after the browser\'s caret scroll', async () => {
  const env = load();
  const page = await start(env, [cm(1)]);
  const frames = [];
  env.sandbox.requestAnimationFrame = (fn) => { frames.push(fn); return frames.length; };
  const s = inScroller(env, page);
  const runFrame = () => { const now = frames.splice(0); now.forEach((fn) => fn(0)); };
  replyButton(page.items()[0]).fire('click');
  assert.equal(env.doc.activeElement, page.input);
  assert.equal(s.outer.scrolls.length, 0, 'nothing on the click');
  runFrame();
  assert.equal(s.outer.scrolls.length, 0, 'nothing on the first frame, when WebKit scrolls the caret');
  runFrame();
  assert.equal(s.outer.scrolls.length, 1, 'one reveal on the second frame');
  assert.equal(s.outer.scrolls[0].top, 400 + 31);
  assert.equal(s.outer.scrolls[0].behavior, 'smooth');
  assert.equal(frames.length, 0, 'no frame left waiting');
});

test('lp0 o: a new line in the field reveals the box at once, and other keys do not', async () => {
  const env = load();
  const page = await start(env, []);
  const s = inScroller(env, page, { form: { top: 700, bottom: 760 } });
  // One line is 24px; each 40 letters adds a line, and the box grows with it.
  Object.defineProperty(page.input, 'scrollHeight', { get() { return 24 * (1 + Math.floor(page.input.value.length / 40)); }, configurable: true });
  const base = page.form.getBoundingClientRect;
  page.form.getBoundingClientRect = () => {
    const r = base();
    const extra = (parseFloat(page.input.style.height) || 24) - 24;
    return { top: r.top, bottom: r.bottom + extra, height: r.height + extra };
  };
  for (let n = 1; n < 40; n += 1) {
    type(page, 'a'.repeat(n));
  }
  assert.equal(s.outer.scrolls.length, 0, 'one line, in view: no scroll');
  type(page, 'a'.repeat(40));
  assert.equal(page.input.style.height, '48px');
  assert.equal(s.outer.scrolls.length, 1, 'the second line reveals the box');
  assert.equal(s.outer.scrolls[0].behavior, 'auto', 'instant, so the next key cannot stop it short');
  assert.equal(s.outer.scrolls[0].top, 400 + (760 + 24 + 16 - 779));
  for (let n = 41; n < 80; n += 1) {
    type(page, 'a'.repeat(n));
  }
  assert.equal(s.outer.scrolls.length, 1, 'keys on the same line do not scroll');
  type(page, 'a'.repeat(80));
  assert.equal(s.outer.scrolls.length, 2, 'the third line reveals it again');
});

test('lp0 p: the box keeps its height while the field is measured, so nothing around it moves', async () => {
  const env = load();
  const page = await start(env, []);
  inScroller(env, page);
  page.form.offsetHeight = 94;
  page.form.style.minHeight = '';
  let height = '';
  const seen = [];
  Object.defineProperty(page.input.style, 'height', {
    get() { return height; },
    set(v) { if (v === 'auto') { seen.push(page.form.style.minHeight); } height = v; },
    configurable: true
  });
  page.input.scrollHeight = 48;
  type(page, 'words');
  assert.deepEqual(seen, ['94px'], 'held at its height while the field is one line high');
  assert.equal(page.form.style.minHeight, '', 'and let go after');
  assert.equal(height, '48px');
});

test('lp0 q: at the page end the keyboard gets room, so the box lifts above it; the room goes with the keyboard', async () => {
  const env = load();
  const page = await start(env, []);
  const vp = fakeViewport(844);
  const s = inScroller(env, page, { form: { top: 700, bottom: 763 }, viewport: vp, atEnd: true });
  page.input.focus();
  page.input.fire('focus');
  assert.equal(s.room(), null, 'no room before the keyboard');
  vp.resize(500);
  const room = s.room();
  assert.notEqual(room, null, 'the keyboard covers 279px of the scroller');
  assert.equal(room.style.height, '279px');
  assert.equal(room.getAttribute('aria-hidden'), 'true');
  assert.equal(page.form.nextSibling, room, 'right after the box');
  assert.equal(s.outer.scrolls.length, 1);
  assert.equal(s.outer.scrolls[0].behavior, 'auto', 'instant: the browser may lift the field at the same moment');
  assert.equal(s.box.bottom + 16 <= 500, true, 'the whole box sits above the keyboard, not stuck at the old end: ' + s.box.bottom);
  vp.resize(844);
  assert.equal(s.room(), null, 'the keyboard closed: the room goes');
  vp.resize(500);
  assert.notEqual(s.room(), null);
  page.input.fire('blur');
  assert.equal(s.room(), null, 'blur takes the room away');
  page.input.focus();
  page.input.fire('focus');
  vp.resize(520);
  assert.notEqual(s.room(), null);
  page.view.close();
  assert.equal(s.room(), null, 'close takes the room away');
});

test('lp0 r: without the keyboard room the box stayed under the keyboard (the end of page clamp)', async () => {
  // The honest fake on its own: at the scroller's end a scrollTo cannot go
  // further, which is why the room exists.
  const env = load();
  const page = await start(env, []);
  const s = inScroller(env, page, { form: { top: 700, bottom: 763 }, atEnd: true });
  s.outer.scrollTo({ top: s.outer.scrollTop + 279, behavior: 'auto' });
  assert.equal(s.box.bottom, 763, 'clamped: nothing moved');
});

// ---- quick 261128-0cw (owner 2026-11-28: "i wish the comments open on the
// side"): the report page asks for a head row with a close button and follows
// the count. Without options the section is built as before. ----

test('0cw: with closeLabel the heading and a Close comments button share a head row', async () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const closes = [];
  const counts = [];
  const view = env.Comments.create(report({ comment_count: 2 }), mount, {
    closeLabel: 'Close comments',
    onClose: () => closes.push('close'),
    onCount: (n) => counts.push(n)
  });
  const head = view.el.children[0];
  assert.ok(head.hasClass('comments__head'), 'the head row is the section\'s first child');
  assert.equal(head.children[0].tagName, 'H2');
  assert.ok(head.children[0].hasClass('comments__heading'));
  const x = head.children[1];
  assert.ok(x.hasClass('comments__close-button'));
  assert.equal(x.tagName, 'BUTTON');
  assert.equal(x.getAttribute('type'), 'button');
  assert.equal(x.getAttribute('aria-label'), 'Close comments');
  assert.equal(x.getAttribute('title'), 'Close comments');
  assert.equal(view.heading, head.children[0]);
  assert.equal(view.closeButton, x);
  const evt = x.fire('click');
  assert.deepEqual(closes, ['close']);
  assert.equal(evt.stopped, true, 'the press never reaches the map');

  assert.deepEqual(counts, [2], 'the first count is told once');
  view.open();
  lastFetch(env).reply(200, body([cm('1'), cm('2')]));
  await flush();
  assert.deepEqual(counts, [2], 'the same count is not told again');
  view.update(report({ comment_count: 3 }));
  lastFetch(env).reply(200, body([cm('1'), cm('2'), cm('3')]));
  await flush();
  assert.deepEqual(counts, [2, 3], 'a new count is told once');
});

test('0cw: without options the heading is still the section\'s first child', () => {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount);
  assert.ok(view.el.children[0].hasClass('comments__heading'));
  assert.equal(findAll(view.el, 'comments__head').length, 0);
  assert.equal(findAll(view.el, 'comments__close-button').length, 0);
  assert.equal(view.closeButton, null);
});

// Added 2026-11-28 (quick 261128-0cw): the phone comments sheet pins its box
// with position sticky at the sheet's foot (phone.css), and the sheet itself
// follows the visual viewport (report-page.js), so the keyboard never needs a
// room block after the box there: the field in focus and the keyboard opening
// add none and scroll nothing.
test('0cw: the sheet\'s sticky box adds no keyboard room when the field takes focus and the keyboard opens', async () => {
  const env = load();
  const page = await start(env, [cm(1), cm(2)]);
  const vp = fakeViewport(844);
  const s = inScroller(env, page, { position: 'sticky', viewport: vp, atEnd: true });
  page.input.focus();
  page.input.fire('focus');
  vp.resize(420);
  type(page, 'hello');
  assert.equal(s.room(), null, 'no keyboard room block');
  assert.equal(s.outer.scrolls.length, 0, 'nothing is scrolled under the pinned box');
});

// Added 2026-11-28 (review, quick 261128-0cw): in the laptop column and the
// phone sheet the box is pinned at the section's foot, so a new comment landed
// under it, out of sight. With opts.revealPosted the section, its own
// scroller, moves just far enough that the new comment sits above the box,
// never under the pinned head row. Smooth, or instant with reduced motion. A
// reply keeps its place, and a host that does not ask (the profile's report
// window) scrolls nothing. The fake is honest: the new comment's box moves by
// the distance really scrolled, and scrollTo clamps to the scroller's end.
async function postInColumn({ reveal = true, calm = false, reply = false, frames = false } = {}) {
  const env = load();
  const queue = [];
  if (frames) { env.sandbox.requestAnimationFrame = (fn) => { queue.push(fn); return queue.length; }; }
  const mount = new FakeEl(env.doc, 'div');
  const opts = { closeLabel: 'Close comments' };
  if (reveal) { opts.revealPosted = true; }
  const view = env.Comments.create(report(), mount, opts);
  view.open();
  lastFetch(env).reply(200, body([cm(1), cm(2)]));
  await flush();
  const form = find(view.el, 'composer');
  const input = find(view.el, 'composer__input');
  const head = find(view.el, 'comments__head');
  const scroller = view.el;
  scroller.overflowY = 'auto';
  scroller.scrollTop = 0;
  scroller.clientHeight = 744;
  scroller.scrollHeight = 1300;
  scroller.scrolls = [];
  scroller.scrollTo = (o) => {
    scroller.scrolls.push(o);
    scroller.scrollTop = Math.max(0, Math.min(o.top, scroller.scrollHeight - scroller.clientHeight));
  };
  scroller.getBoundingClientRect = () => ({ top: 100, bottom: 844, height: 744 });
  head.getBoundingClientRect = () => ({ top: 100, bottom: 144, height: 44 });
  form.getBoundingClientRect = () => ({ top: 765, bottom: 844, height: 79 });
  env.sandbox.getComputedStyle = (n) => ({ position: n === form ? 'sticky' : 'static', overflowY: n.overflowY || 'visible' });
  env.sandbox.matchMedia = (q) => ({ matches: calm && q === '(prefers-reduced-motion: reduce)' });
  // Every comment sits by its place in the list, 92px tall, the list from
  // y 1000 in the scroll's own coordinates: the new third one at 1184 to 1276.
  const proto = Object.getPrototypeOf(form);
  proto.getBoundingClientRect = function () {
    const ul = this.parentNode;
    const at = ul ? ul.children.indexOf(this) : 0;
    const top = 1000 + at * 92 - scroller.scrollTop;
    return { top, bottom: top + 92, height: 92 };
  };
  try {
    if (reply) {
      replyButton(findAll(view.el, 'comment').filter((n) => n.tagName === 'LI')[0]).fire('click');
    }
    input.value = reply ? '@a yes' : 'Water at the second step now';
    input.fire('input');
    input.fire('keydown', { key: 'Enter' });
    posts(env)[0].reply(201, cm(reply ? 10 : 3, { is_own: true, author: 'me.k', words: input.value, reply_to: reply ? 1 : undefined }));
    await flush();
    const beforeFrames = scroller.scrolls.length;
    let ran = 0;
    while (queue.length) { queue.shift()(); ran += 1; }
    const li = findAll(view.el, 'comment').filter((n) => n.tagName === 'LI' && !n.hasClass('comment--reply'))[2] || null;
    return { env, view, scroller, li, input, beforeFrames, ran, posted: find(view.el, 'composer__status').textContent };
  } finally {
    delete proto.getBoundingClientRect;
  }
}

test('0cw review: after a post in the column the new comment sits just above the pinned box', async () => {
  const r = await postInColumn();
  assert.equal(r.posted, 'Comment posted.');
  assert.equal(r.scroller.scrolls.length, 1, 'one scroll');
  // 1000 + 2 * 92 + 92 = 1276; 1276 - 765 = 511; its top 1184 - 144 is more.
  assert.equal(r.scroller.scrolls[0].top, 511);
  assert.equal(r.scroller.scrolls[0].behavior, 'smooth');
  const top = 1000 + 2 * 92 - r.scroller.scrollTop;
  assert.equal(top + 92 <= 765, true, 'the new comment ends above the box');
  assert.equal(top >= 144, true, 'and starts under the head row');
  assert.equal(r.env.doc.activeElement, r.input, 'focus stays in the box');
});

test('0cw review: with reduced motion the scroll to the new comment is instant', async () => {
  const r = await postInColumn({ calm: true });
  assert.equal(r.scroller.scrolls.length, 1);
  assert.equal(r.scroller.scrolls[0].behavior, 'auto');
});

test('0cw review: without revealPosted (the profile report window) a post scrolls nothing', async () => {
  const r = await postInColumn({ reveal: false });
  assert.equal(r.posted, 'Comment posted.');
  assert.equal(r.scroller.scrolls.length, 0);
});

test('0cw review: a reply keeps its place, nothing scrolls', async () => {
  const r = await postInColumn({ reply: true });
  assert.equal(posts(r.env)[0].body.reply_to, 1, 'it was sent as a reply');
  assert.equal(r.posted, 'Comment posted.');
  assert.equal(r.scroller.scrolls.length, 0);
});

test('0cw review: the scroll to the new comment waits two frames, after the focus back to the field', async () => {
  const r = await postInColumn({ frames: true });
  assert.equal(r.beforeFrames, 0, 'nothing scrolls in the frame of the focus (WebKit stopped a smooth scroll there)');
  assert.equal(r.ran, 2, 'two frames');
  assert.equal(r.scroller.scrolls.length, 1);
  assert.equal(r.scroller.scrolls[0].top, 511);
});

// ---- Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
// see the main report"): a moderator's link names a comment; reveal opens its
// thread, scrolls it into view and marks it briefly. ----

function vb9Li(view, id) {
  return findAll(view.el, 'comment').find((n) => n.tagName === 'LI' && wordsOf(n) && wordsOf(n).textContent === 'w' + id) || null;
}
function vb9Linked(view) {
  return findAll(view.el, 'comment--linked');
}
function vb9Comments() {
  return [cm(1, { words: 'w1', replies: [cm(2, { words: 'w2' }), cm(3, { words: 'w3' })] }), cm(4, { words: 'w4' })];
}
function fmkFlagged(view) {
  return findAll(view.el, 'comment--flagged');
}
function fmkTags(view) {
  return findAll(view.el, 'comment__flagged');
}
// Review fix (quick 261202-fmk): the lasting mark needs a moderator's page
// (data-read-only) and a yes from the moderator only comments list. fmkChecks
// lists the requests to it; fmkConfirm answers the one open check.
function fmkChecks(env) {
  return env.fetches.filter((f) => String(f.address).indexOf('/moderation/') >= 0);
}
async function fmkConfirm(env, ids, { status = 200, reportId = 'r1' } = {}) {
  const open = fmkChecks(env).filter((f) => !f.settled);
  assert.equal(open.length, 1, 'one moderator check is asked');
  assert.equal(open[0].address, '/api/moderation/comments');
  assert.equal(open[0].opts.method, 'GET');
  open[0].reply(status, status === 200 ? { comments: ids.map((id) => ({ id, report_id: reportId, flags: 1 })) } : null);
  await flush();
}

// Amended 2026-12-02 (owner, quick 261202-fmk: "i think you know it should be
// more signficant of what comment is flagged"): a live comment's mark is
// comment--flagged and stays; the brief comment--linked fill is left to a
// removed, deleted or hidden comment (see the fmk tests below).
test('vb9: reveal before the first answer marks the comment once drawn, and the mark stays after the old timer', async () => {
  const env = load({ readOnly: true });
  const view = env.Comments.create(report(), new FakeEl(env.doc, 'div'));
  view.open();
  view.reveal('4', null);
  assert.equal(fmkFlagged(view).length, 0, 'nothing yet');
  assert.equal(fmkChecks(env).length, 0, 'no check before the list is drawn');
  lastFetch(env).reply(200, body(vb9Comments()));
  await flush();
  await fmkConfirm(env, [4]);
  const li = vb9Li(view, 4);
  assert.ok(li.hasClass('comment--flagged'), 'the comment is marked');
  assert.equal(fmkFlagged(view).length, 1);
  env.advance(2000);
  assert.ok(li.hasClass('comment--flagged'), 'still marked after two seconds');
  assert.equal(vb9Linked(view).length, 0, 'a live comment never gets the brief fill');
  assert.ok(li.hasClass('comment'), 'its other classes stay');
});

test('vb9: a folded reply opens its thread and only the reply is marked; a root marks only the root', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  const toggle = find(page.items()[0], 'comment-thread__toggle');
  assert.equal(toggle.getAttribute('aria-expanded'), 'false');
  page.view.reveal('3', '1');
  assert.equal(toggle.getAttribute('aria-expanded'), 'true', 'the thread opens');
  await fmkConfirm(env, [3]);
  assert.deepEqual(fmkFlagged(page.view), [vb9Li(page.view, 3)]);

  const env2 = load({ readOnly: true });
  const page2 = await start(env2, vb9Comments());
  page2.view.reveal('1', null);
  await fmkConfirm(env2, [1]);
  const root = vb9Li(page2.view, 1);
  assert.deepEqual(fmkFlagged(page2.view), [root], 'the root alone carries the class');
  assert.equal(vb9Li(page2.view, 2).hasClass('comment--flagged'), false);
  const css = fs.readFileSync(path.join(here, 'static', 'css', 'comments.css'), 'utf8');
  const rules = css.split('\n').filter((l) => l.includes('comment--linked'));
  assert.ok(rules.length >= 2);
  rules.forEach((l) => assert.match(l, /\.comment--linked > \.comment__row/, 'every mark rule targets the row: ' + l));
});

// Amended 2026-12-02 (owner, quick 261202-fmk): the comment is centred in the
// band between the head row and the box, not put under the head row: 900 -
// 100 - (500 - 90) / 2 = 595.
test('vb9: the scroll is smooth, or at once with reduced motion', async () => {
  for (const calm of [false, true]) {
    const env = load();
    const page = await start(env, vb9Comments());
    const scroller = page.view.el;
    scroller.overflowY = 'auto';
    scroller.scrollTop = 0;
    scroller.clientHeight = 500;
    scroller.scrollHeight = 1500;
    scroller.scrolls = [];
    scroller.scrollTo = (o) => { scroller.scrolls.push(o); };
    scroller.getBoundingClientRect = () => ({ top: 100, bottom: 600, height: 500 });
    env.sandbox.getComputedStyle = (n) => ({ position: 'static', overflowY: n.overflowY || 'visible' });
    env.sandbox.matchMedia = (q) => ({ matches: calm && q === '(prefers-reduced-motion: reduce)' });
    const li = vb9Li(page.view, 4);
    li.getBoundingClientRect = () => ({ top: 900, bottom: 990, height: 90 });
    page.view.reveal('4');
    assert.equal(JSON.stringify(scroller.scrolls), JSON.stringify([{ top: 595, behavior: calm ? 'auto' : 'smooth' }]));
  }
});

test('vb9: a comment not in the list opens the named thread unmarked; otherwise nothing; bad ids are ignored', async () => {
  const env = load();
  const page = await start(env, vb9Comments());
  const toggle = find(page.items()[0], 'comment-thread__toggle');
  page.view.reveal('99', '1');
  assert.equal(toggle.getAttribute('aria-expanded'), 'true', 'thread 1 opens');
  assert.equal(vb9Linked(page.view).length, 0, 'nothing is marked');

  const env2 = load();
  const page2 = await start(env2, vb9Comments());
  assert.doesNotThrow(() => page2.view.reveal('99'));
  assert.doesNotThrow(() => page2.view.reveal('__proto__', '__proto__'));
  assert.doesNotThrow(() => page2.view.reveal('4x', null));
  assert.equal(vb9Linked(page2.view).length, 0);
  assert.equal(find(page2.items()[0], 'comment-thread__toggle').getAttribute('aria-expanded'), 'false');
  // Amended 2026-12-02 (owner, quick 261202-fmk): a missing comment gets no
  // lasting mark and no tag either.
  assert.equal(fmkFlagged(page.view).length + fmkFlagged(page2.view).length, 0);
  assert.equal(fmkTags(page.view).length + fmkTags(page2.view).length, 0);
});

// ---- Quick 261202-fmk (owner, 2026-12-02: "i think you know it should be
// more signficant of what comment is flagged"): the comment a moderator's link
// names stays marked until the report closes, with a caution tint, a bar and
// a small Flagged tag beside the author name. Only the link path marks. ----

function fmkTagIn(li) {
  const head = find(li, 'comment__head');
  return head ? head.children.find((n) => n.hasClass && n.hasClass('comment__flagged')) || null : null;
}

test('fmk: the linked comment stays marked as time passes and polls come, with one Flagged tag in its head', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  await fmkConfirm(env, [4]);
  const li = vb9Li(page.view, 4);
  for (let i = 0; i < 3; i += 1) {
    env.advance(30000);
    lastFetch(env).reply(200, body(vb9Comments()));
    await flush();
  }
  assert.ok(li.hasClass('comment--flagged'), 'still marked after a minute and a half and three polls');
  assert.equal(fmkChecks(env).length, 1, 'polls never ask again');
  assert.deepEqual(fmkFlagged(page.view), [li]);
  assert.equal(fmkTags(page.view).length, 1, 'one tag in the whole list');
  const tag = fmkTagIn(li);
  assert.ok(tag, 'the tag sits in the comment head');
  assert.equal(tag.textContent, 'Flagged');
  assert.equal(tag.tagName, 'SPAN');
  assert.equal(tag.hidden, false);
  assert.equal(tag.getAttribute('aria-hidden'), null, 'screen readers hear it');
  const head = find(li, 'comment__head');
  assert.ok(head.children.indexOf(tag) > head.children.indexOf(find(li, 'comment__author')), 'after the author name');
});

test('fmk: a reply keeps the tag in its own head, never the root\'s', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('3', '1');
  await fmkConfirm(env, [3]);
  const reply = vb9Li(page.view, 3);
  const root = vb9Li(page.view, 1);
  assert.ok(fmkTagIn(reply), 'the reply has the tag');
  assert.equal(fmkTagIn(root), null, 'the root has none');
  assert.equal(fmkTags(page.view).length, 1);
});

test('fmk: close takes off the mark and the tag; another link moves them', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  await fmkConfirm(env, [4]);
  page.view.reveal('1', null);
  await fmkConfirm(env, [1, 4]);
  assert.deepEqual(fmkFlagged(page.view), [vb9Li(page.view, 1)], 'only the newest link is marked');
  assert.equal(fmkTags(page.view).length, 1);
  assert.ok(fmkTagIn(vb9Li(page.view, 1)));
  page.view.close();
  assert.equal(fmkFlagged(page.view).length, 0);
  assert.equal(fmkTags(page.view).length, 0);
});

test('fmk: without a link nothing is marked, not by a post and not by a reply', async () => {
  const env = load();
  const page = await start(env, vb9Comments());
  type(page, 'Water at the second step now');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[0].reply(201, cm(9, { is_own: true, author: 'me.k', words: 'Water at the second step now' }));
  await flush();
  replyButton(vb9Li(page.view, 4)).fire('click');
  type(page, '@ravi.k yes');
  page.input.fire('keydown', { key: 'Enter' });
  posts(env)[1].reply(201, cm(10, { is_own: true, author: 'me.k', words: '@ravi.k yes', reply_to: 4 }));
  await flush();
  env.advance(60000);
  assert.equal(fmkFlagged(page.view).length, 0);
  assert.equal(fmkTags(page.view).length, 0);
  assert.equal(vb9Linked(page.view).length, 0);
  assert.equal(fmkChecks(env).length, 0);
});

test('fmk: a removed comment keeps today\'s brief soft fill and gets no tag', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, [cm(1, { words: 'w1' }), cm(4, { removed: true })]);
  page.view.reveal('4', null);
  const li = page.items()[1];
  assert.ok(li.hasClass('comment--linked'), 'the brief fill');
  assert.equal(fmkChecks(env).length, 0, 'a removed comment asks nothing');
  assert.equal(fmkFlagged(page.view).length, 0, 'no lasting mark');
  assert.equal(fmkTags(page.view).length, 0, 'no tag');
  env.advance(1999);
  assert.ok(li.hasClass('comment--linked'));
  env.advance(1);
  assert.equal(vb9Linked(page.view).length, 0, 'gone after two seconds');
});

test('fmk: a comment that leaves the list and comes back is marked again', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  await fmkConfirm(env, [4]);
  env.advance(30000);
  lastFetch(env).reply(200, body([cm(1, { words: 'w1' })]));
  await flush();
  env.advance(30000);
  lastFetch(env).reply(200, body(vb9Comments()));
  await flush();
  const li = vb9Li(page.view, 4);
  assert.ok(li.hasClass('comment--flagged'), 'the new row is marked');
  assert.equal(fmkFlagged(page.view).length, 1);
  assert.equal(fmkTags(page.view).length, 1);
  assert.ok(fmkTagIn(li));
  assert.equal(fmkChecks(env).length, 1);
});

// Review fix (quick 261202-fmk): anyone could put Flagged on any comment with a
// crafted link. The lasting mark now needs a moderator's page and a yes from
// the moderator only list; everything else gets the brief fill and no tag.
async function fmkBriefOnly(env, page) {
  const li = vb9Li(page.view, 4);
  assert.ok(li.hasClass('comment--linked'), 'the brief fill');
  assert.equal(fmkFlagged(page.view).length, 0, 'no comment--flagged');
  assert.equal(fmkTags(page.view).length, 0, 'no comment__flagged');
  env.advance(2000);
  assert.equal(vb9Linked(page.view).length, 0, 'the fill goes after two seconds');
  assert.equal(fmkFlagged(page.view).length + fmkTags(page.view).length, 0);
}

test('fmk fix: a reader\'s link gets the brief fill, no tag, and asks no moderator list', async () => {
  const env = load();
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  assert.equal(fmkChecks(env).length, 0, 'a reader sends nothing to the moderator list');
  await flush();
  await fmkBriefOnly(env, page);
});

test('fmk fix: a moderator\'s link to a comment no longer open (after Keep) gets no tag', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  await fmkConfirm(env, [1, 3]);
  await fmkBriefOnly(env, page);
});

test('fmk fix: an open item of another report does not count', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  await fmkConfirm(env, [4], { reportId: 'r2' });
  await fmkBriefOnly(env, page);
});

test('fmk fix: a refused, failed or empty check gets no tag', async () => {
  for (const how of ['404', 'fail', 'junk']) {
    const env = load({ readOnly: true });
    const page = await start(env, vb9Comments());
    page.view.reveal('4', null);
    const check = fmkChecks(env)[0];
    assert.ok(check, 'one check');
    if (how === '404') { check.reply(404, null); }
    if (how === 'fail') { check.fail(); }
    if (how === 'junk') { check.reply(200, { comments: 'no' }); }
    await flush();
    await fmkBriefOnly(env, page);
  }
});

test('fmk fix: a confirmed link swaps the brief fill for the lasting mark, even after two seconds', async () => {
  for (const wait of [0, 5000]) {
    const env = load({ readOnly: true });
    const page = await start(env, vb9Comments());
    page.view.reveal('4', null);
    const li = vb9Li(page.view, 4);
    assert.ok(li.hasClass('comment--linked'), 'the brief fill while it asks');
    assert.equal(fmkFlagged(page.view).length, 0, 'no lasting mark before the yes');
    env.advance(wait);
    await fmkConfirm(env, [4]);
    assert.equal(li.hasClass('comment--linked'), false, 'the brief fill is gone');
    assert.ok(li.hasClass('comment--flagged'));
    assert.equal(fmkTags(page.view).length, 1);
    assert.equal(fmkTagIn(li).textContent, 'Flagged');
  }
});

test('fmk fix: a late yes after close or after another link marks nothing old', async () => {
  const env = load({ readOnly: true });
  const page = await start(env, vb9Comments());
  page.view.reveal('4', null);
  const first = fmkChecks(env)[0];
  page.view.close();
  if (!first.settled) { first.reply(200, { comments: [{ id: 4, report_id: 'r1', flags: 1 }] }); }
  await flush();
  assert.equal(fmkFlagged(page.view).length + fmkTags(page.view).length, 0, 'closed: nothing');

  const env2 = load({ readOnly: true });
  const page2 = await start(env2, vb9Comments());
  page2.view.reveal('4', null);
  const old = fmkChecks(env2)[0];
  page2.view.reveal('1', null);
  if (!old.settled) { old.reply(200, { comments: [{ id: 4, report_id: 'r1', flags: 1 }] }); }
  await flush();
  assert.equal(fmkFlagged(page2.view).length, 0, 'the old answer marks nothing');
  await fmkConfirm(env2, [1, 4]);
  assert.deepEqual(fmkFlagged(page2.view), [vb9Li(page2.view, 1)]);
  assert.equal(fmkTags(page2.view).length, 1);
});

async function fmkBand({ height = 92 } = {}) {
  const env = load();
  const mount = new FakeEl(env.doc, 'div');
  const view = env.Comments.create(report(), mount, { closeLabel: 'Close comments' });
  view.open();
  lastFetch(env).reply(200, body(vb9Comments()));
  await flush();
  const scroller = view.el;
  scroller.overflowY = 'auto';
  scroller.scrollTop = 0;
  scroller.clientHeight = 744;
  scroller.scrollHeight = 2000;
  scroller.scrolls = [];
  scroller.scrollTo = (o) => { scroller.scrolls.push(o); };
  scroller.getBoundingClientRect = () => ({ top: 100, bottom: 844, height: 744 });
  find(view.el, 'comments__head').getBoundingClientRect = () => ({ top: 100, bottom: 144, height: 44 });
  find(view.el, 'composer').getBoundingClientRect = () => ({ top: 765, bottom: 844, height: 79 });
  env.sandbox.getComputedStyle = (n) => ({ position: 'static', overflowY: n.overflowY || 'visible' });
  env.sandbox.matchMedia = () => ({ matches: false });
  const li = vb9Li(view, 4);
  li.getBoundingClientRect = () => ({ top: 1000, bottom: 1000 + height, height });
  view.reveal('4', null);
  return scroller.scrolls;
}

test('fmk: the comment is centred between the head row and the box; a tall one starts under the head row', async () => {
  // Band 144 to 765 (621 tall): 1000 - 144 - (621 - 92) / 2 = 591.5.
  assert.deepEqual(JSON.parse(JSON.stringify(await fmkBand())), [{ top: 592, behavior: 'smooth' }]);
  assert.deepEqual(JSON.parse(JSON.stringify(await fmkBand({ height: 700 }))), [{ top: 856, behavior: 'smooth' }]);
});

function fmkRule(css, selector, from = 0) {
  const at = css.indexOf(selector + ' {', from);
  assert.ok(at >= 0, 'rule for ' + selector);
  return css.slice(at, css.indexOf('}', at));
}

test('fmk: the stylesheet gives the row a caution tint and a 3px bar, the tag a frame, never red, and keeps both in forced colours', () => {
  const css = fs.readFileSync(path.join(here, 'static', 'css', 'comments.css'), 'utf8');
  assert.ok(css.includes('Amended 2026-12-02 (owner, quick 261202-fmk)'));
  const P = '.leaflet-container .report-page .comments ';
  const row = fmkRule(css, P + '.comment--flagged > .comment__row');
  assert.match(row, /background: var\(--color-severity-medium-bg\);/);
  assert.match(row, /border-left: 3px solid var\(--color-tone-caution\);/);
  const tag = fmkRule(css, P + '.comment__flagged:not([hidden])');
  assert.match(tag, /border: 1px solid var\(--color-tone-caution\);/);
  assert.match(tag, /color: var\(--color-text\);/);
  const lines = css.split('\n').filter((l) => l.includes('comment--flagged') || l.includes('comment__flagged'));
  assert.ok(lines.length >= 4);
  lines.forEach((l) => assert.match(l, /\.comment--flagged > \.comment__row|\.comment__flagged/, 'every rule targets the row or the tag: ' + l));
  const marked = css.split('}').filter((b) => b.includes('comment--flagged') || b.includes('comment__flagged')).join('}');
  assert.doesNotMatch(marked, /critical|tone-bad|alert/, 'never the red alarm tokens');
  const forced = css.indexOf('@media (forced-colors: active)');
  assert.ok(forced >= 0);
  assert.match(fmkRule(css, '  ' + P + '.comment--flagged > .comment__row', forced), /border-left-color: Highlight;/);
  assert.match(fmkRule(css, '  ' + P + '.comment__flagged', forced), /border-color: CanvasText;/);
});
