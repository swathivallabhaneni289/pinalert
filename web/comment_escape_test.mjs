// comment_escape_test.mjs - runs the real web/static/js/app.js, trust.js and
// comments.js together in one Node sandbox, with a fake document that has a
// capture phase, and checks the Escape order inside the report panel (quick
// 261127-lp0, found by the live look of quick 261127-03h):
//
//   - with a comment's More menu open, Escape closes only the menu and puts
//     focus back on More; the next Escape closes the panel;
//   - while the box holds a reply, Escape in the text field, on Cancel reply
//     or on Post drops the reply and leaves the panel open; the next Escape
//     closes the panel;
//   - the Delete box, the Block box and the Share window take Escape before
//     the panel does;
//   - with nothing open, one Escape closes the panel, as before;
//   - the Demo page behaves the same.
//
// comments_test.mjs runs comments.js alone, with no trust.js and no capture
// phase, so it could not see trust.js close the panel first.
//
// Run it with: node --test web/comment_escape_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const read = (name) => fs.readFileSync(path.join(here, 'static', 'js', name), 'utf8');

class FakeText {
  constructor(value) {
    this.nodeType = 3;
    this.tagName = '#text';
    this.textContent = String(value);
    this.parentNode = null;
    this.children = [];
  }
}

// matchCompound tests one compound selector: an optional tag, then any
// number of .class, [attr] and [attr="v"] parts.
function matchCompound(el, sel) {
  if (!el || el.nodeType !== 1) { return false; }
  const re = /^([a-zA-Z][\w-]*)?((?:\.[\w-]+|\[[\w-]+(?:="[^"]*")?\])*)$/;
  const m = sel.trim().match(re);
  if (!m) { throw new Error('the fake DOM does not know the selector ' + sel); }
  if (m[1] && el.tagName !== m[1].toUpperCase()) { return false; }
  const parts = m[2].match(/\.[\w-]+|\[[\w-]+(?:="[^"]*")?\]/g) || [];
  for (const part of parts) {
    if (part[0] === '.') {
      if (!el.classList.contains(part.slice(1))) { return false; }
    } else {
      const am = part.match(/^\[([\w-]+)(?:="([^"]*)")?\]$/);
      if (!el.hasAttribute(am[1])) { return false; }
      if (am[2] !== undefined && el.getAttribute(am[1]) !== am[2]) { return false; }
    }
  }
  return true;
}

function matches(el, list) {
  return list.split(',').some((sel) => matchCompound(el, sel));
}

class FakeEl {
  constructor(doc, tag) {
    this.doc = doc;
    this.nodeType = 1;
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.parentNode = null;
    this.own = '';
    this.attrs = {};
    this.listeners = [];
    this.className = '';
    this.hidden = false;
    this.value = '';
    this.style = {};
    this.scrollHeight = 0;
    this.id = '';
    const el = this;
    this.classList = {
      add(c) { if (!el.classList.contains(c)) { el.className = (el.className + ' ' + c).trim(); } },
      remove(c) { el.className = el.className.split(/\s+/).filter((x) => x && x !== c).join(' '); },
      contains(c) { return el.className.split(/\s+/).includes(c); }
    };
  }
  set innerHTML(v) { throw new Error('innerHTML written: ' + v); }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  get firstChild() { return this.children[0] || null; }
  get nextSibling() {
    if (!this.parentNode) { return null; }
    const sib = this.parentNode.children;
    return sib[sib.indexOf(this) + 1] || null;
  }
  hasClass(c) { return this.classList.contains(c); }
  setAttribute(n, v) { if (n === 'id') { this.id = String(v); } this.attrs[n] = String(v); }
  getAttribute(n) { if (n === 'id' && this.id) { return this.id; } return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return n === 'id' ? this.id !== '' : Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  detach(node) {
    if (node.parentNode) {
      const sib = node.parentNode.children;
      sib.splice(sib.indexOf(node), 1);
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
  contains(node) {
    for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } }
    return false;
  }
  closest(list) {
    for (let n = this; n && n.nodeType === 1; n = n.parentNode) {
      if (matches(n, list)) { return n; }
    }
    return null;
  }
  descendants() {
    const out = [];
    const walk = (n) => { n.children.forEach((c) => { if (c.nodeType === 1) { out.push(c); walk(c); } }); };
    walk(this);
    return out;
  }
  querySelectorAll(list) { return this.descendants().filter((n) => matches(n, list)); }
  querySelector(list) { return this.querySelectorAll(list)[0] || null; }
  // One rect while the element is in the page and no ancestor is hidden.
  getClientRects() {
    for (let n = this; n; n = n.parentNode) {
      if (n.hidden) { return []; }
      if (n === this.doc.documentElement) { return [{ top: 0, bottom: 1, left: 0, right: 1 }]; }
    }
    return [];
  }
  addEventListener(type, fn, capture) { this.listeners.push({ type, fn, capture: capture === true }); }
  removeEventListener(type, fn, capture) {
    this.listeners = this.listeners.filter((l) => !(l.type === type && l.fn === fn && l.capture === (capture === true)));
  }
  focus() { this.doc.activeElement = this; }
  setSelectionRange() {}
  click() { this.doc.dispatch(this, 'click', {}); }
  // The dialog fakes: showModal opens, close shuts and fires close.
  showModal() { this.setAttribute('open', ''); }
  close() {
    if (!this.hasAttribute('open')) { return; }
    this.removeAttribute('open');
    this.doc.dispatch(this, 'close', {}, true);
  }
}

function makeDoc() {
  const docListeners = [];
  const doc = {
    nodeType: 9,
    activeElement: null,
    visibilityState: 'visible',
    createElement(tag) { return new FakeEl(doc, tag); },
    createElementNS(ns, tag) { return new FakeEl(doc, tag); },
    createTextNode(v) { return new FakeText(v); },
    getElementById(id) {
      return [doc.documentElement, ...doc.documentElement.descendants()].find((n) => n.id === id) || null;
    },
    querySelector(list) { return doc.documentElement.querySelector(list); },
    querySelectorAll(list) { return doc.documentElement.querySelectorAll(list); },
    addEventListener(type, fn, capture) { docListeners.push({ type, fn, capture: capture === true }); },
    removeEventListener(type, fn, capture) {
      const at = docListeners.findIndex((l) => l.type === type && l.fn === fn && l.capture === (capture === true));
      if (at !== -1) { docListeners.splice(at, 1); }
    },
    // dispatch runs an event the way a browser does: the document's capture
    // listeners, then each ancestor's capture listeners from the top, then
    // the bubble listeners from the target up to the document. A stop ends
    // it. noBubble runs only the target's own listeners (a close event).
    dispatch(target, type, init, noBubble) {
      const evt = {
        type, target, key: undefined, stopped: false, defaultPrevented: false,
        stopPropagation() { this.stopped = true; },
        preventDefault() { this.defaultPrevented = true; },
        ...init
      };
      const run = (list, capture) => {
        for (const l of list.slice()) {
          if (l.type === type && l.capture === capture) { l.fn(evt); }
        }
      };
      if (noBubble) {
        run(target.listeners, false);
        return evt;
      }
      const chain = [];
      for (let n = target; n && n.nodeType === 1; n = n.parentNode) { chain.push(n); }
      run(docListeners, true);
      for (let i = chain.length - 1; i >= 0 && !evt.stopped; i -= 1) { run(chain[i].listeners, true); }
      for (let i = 0; i < chain.length && !evt.stopped; i += 1) { run(chain[i].listeners, false); }
      if (!evt.stopped) { run(docListeners, false); }
      return evt;
    }
  };
  doc.documentElement = new FakeEl(doc, 'html');
  doc.body = new FakeEl(doc, 'body');
  doc.documentElement.appendChild(doc.body);
  return doc;
}

const flush = async () => { for (let i = 0; i < 40; i += 1) { await Promise.resolve(); } };

function cm(id, over = {}) {
  return {
    id, author: 'ravi.k', author_kind: 'user', is_own: false, is_reporter: false, can_delete: false,
    viewer_liked: false, viewer_flagged: false, likes: 0, reply_count: 0, at: '2026-10-29T08:00:00Z',
    deleted: false, removed: false, held: false, words: 'The road is open', replies: [], ...over
  };
}

function body(comments) {
  return { comments, comment_count: comments.length, comments_open: true, more: false, next_after: 0 };
}

// addBox puts a confirm box in the page the way index.html.tmpl does: a
// dialog child of body with a title and its buttons.
function addBox(doc, ids) {
  const box = doc.createElement('dialog');
  box.id = ids.box;
  for (const id of ids.parts) {
    const part = doc.createElement(id.endsWith('-title') ? 'h2' : (id.endsWith('-text') ? 'div' : 'button'));
    part.id = id;
    box.appendChild(part);
  }
  doc.body.appendChild(box);
  return box;
}

// setup loads the three scripts, builds an open popup with a report page in
// it, builds the comments section inside and answers its list.
async function setup(comments, { demo = false } = {}) {
  const doc = makeDoc();
  const fetches = [];
  class FakeAbortController {
    constructor() { this.signal = { aborted: false, addEventListener() {} }; }
    abort() { this.signal.aborted = true; }
  }
  const sandbox = {
    document: doc,
    navigator: { onLine: true },
    AbortController: FakeAbortController,
    fetch(address, opts) {
      return new Promise((resolve) => {
        fetches.push({
          address, opts,
          reply(status, b) { resolve({ ok: status >= 200 && status < 300, status, json: () => Promise.resolve(b) }); }
        });
      });
    },
    setTimeout() { return 1; },
    clearTimeout() {},
    setInterval() { return 1; },
    clearInterval() {},
    addEventListener() {},
    removeEventListener() {},
    location: { search: '', pathname: '/' },
    matchMedia: () => ({ matches: false, addEventListener() {}, addListener() {} }),
    URLSearchParams,
    console
  };
  if (demo) {
    sandbox.PinalertApiBase = '/demo/api/v/AbCdEfGhIjKlMnOpQrStUv';
    sandbox.PinalertDemoPage = true;
  }
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(read('app.js'), sandbox, { filename: 'app.js' });
  vm.runInContext(read('trust.js'), sandbox, { filename: 'trust.js' });
  vm.runInContext(read('comments.js'), sandbox, { filename: 'comments.js' });

  addBox(doc, { box: 'comment-delete-confirm', parts: ['comment-delete-title', 'comment-delete-cancel', 'comment-delete-yes'] });
  addBox(doc, { box: 'comment-block-confirm', parts: ['comment-block-title', 'comment-block-text', 'comment-block-cancel', 'comment-block-yes'] });

  // The popup: the laptop panel and the phone report page are both one.
  const popup = doc.createElement('div');
  popup.className = 'leaflet-popup';
  popup.setAttribute('data-popup-open', 'true');
  const closeButton = doc.createElement('a');
  closeButton.className = 'leaflet-popup-close-button';
  const closes = { n: 0 };
  closeButton.addEventListener('click', () => {
    closes.n += 1;
    popup.removeAttribute('data-popup-open');
  });
  popup.appendChild(closeButton);
  const page = doc.createElement('div');
  page.className = 'report-page';
  popup.appendChild(page);
  const mount = doc.createElement('div');
  page.appendChild(mount);
  doc.body.appendChild(popup);

  const view = sandbox.PinalertComments.create(
    { id: 'r1', category: 'flood', severity: 'critical', created_at: '2026-10-29T08:00:00Z', comments_open: true, comment_count: comments.length },
    mount);
  view.open();
  fetches[fetches.length - 1].reply(200, body(comments));
  await flush();

  const root = view.el;
  const one = (cls) => root.querySelector('.' + cls);
  const items = () => root.querySelectorAll('li.comment');
  return {
    doc, sandbox, popup, closes, view, root, fetches,
    form: one('composer'),
    input: one('composer__input'),
    post: one('composer__post'),
    cancel: one('composer__cancel'),
    replying: one('composer__replying'),
    items,
    more: (li) => li.querySelector('.comment__more'),
    menu: (li) => li.querySelector('.comment__menu'),
    replyButton: (li) => li.querySelector('.comment__reply'),
    escape() { return doc.dispatch(doc.activeElement || doc.body, 'keydown', { key: 'Escape' }); },
    // escapeWithDefault also runs what a browser does with an Escape nobody
    // prevented inside an open modal dialog: it cancels the dialog.
    escapeWithDefault() {
      const evt = doc.dispatch(doc.activeElement || doc.body, 'keydown', { key: 'Escape' });
      const box = doc.activeElement && doc.activeElement.closest('dialog[open]');
      if (!evt.defaultPrevented && box) { box.close(); }
      return evt;
    }
  };
}

const ESCAPE_FIRST = 'data-escape-first';

test('1. More opened by a click: Escape closes only the menu, the next closes the panel', async () => {
  const env = await setup([cm(1, { is_own: true, can_delete: true })]);
  const li = env.items()[0];
  const more = env.more(li);
  const menu = env.menu(li);
  more.focus();
  more.click();
  assert.equal(menu.hidden, false, 'the menu is open');
  assert.equal(env.doc.activeElement, li.querySelector('.comment__delete'), 'focus is on its first item');
  env.escape();
  assert.equal(env.closes.n, 0, 'the panel stays open');
  assert.equal(menu.hidden, true, 'the menu is closed');
  assert.equal(more.getAttribute('aria-expanded'), 'false');
  assert.equal(env.doc.activeElement, more, 'focus is back on More');
  assert.equal(menu.hasAttribute(ESCAPE_FIRST), false, 'a closed menu is not marked');
  env.escape();
  assert.equal(env.closes.n, 1, 'the second Escape closes the panel');
});

test('2. More opened by ArrowDown: Escape closes only the menu', async () => {
  const env = await setup([cm(1)]);
  const li = env.items()[0];
  const more = env.more(li);
  const menu = env.menu(li);
  more.focus();
  env.doc.dispatch(more, 'keydown', { key: 'ArrowDown' });
  assert.equal(menu.hidden, false);
  assert.equal(env.doc.activeElement, li.querySelector('.comment__flag'), 'focus is on its first item');
  env.escape();
  assert.equal(env.closes.n, 0);
  assert.equal(menu.hidden, true);
  assert.equal(env.doc.activeElement, more);
  env.escape();
  assert.equal(env.closes.n, 1);
});

test('3. Reply, then Escape in the text field drops the reply and keeps the panel', async () => {
  const env = await setup([cm(1)]);
  const li = env.items()[0];
  env.replyButton(li).focus();
  env.replyButton(li).click();
  assert.equal(env.replying.hidden, false, 'the reply row shows');
  assert.equal(env.doc.activeElement, env.input);
  env.escape();
  assert.equal(env.replying.hidden, true, 'the reply is gone');
  assert.equal(env.input.getAttribute('aria-label'), 'Add a comment');
  assert.equal(env.closes.n, 0, 'the panel stays open');
  assert.equal(env.doc.activeElement, env.input, 'focus stays in the field');
  assert.equal(env.form.hasAttribute(ESCAPE_FIRST), false, 'the box is not marked without a reply');
  env.escape();
  assert.equal(env.closes.n, 1, 'the second Escape closes the panel');
});

test('4. Reply, then Escape on Cancel reply or on Post drops the reply', async () => {
  for (const from of ['cancel', 'post']) {
    const env = await setup([cm(1)]);
    const li = env.items()[0];
    env.replyButton(li).click();
    env[from].focus();
    const evt = env.escape();
    assert.equal(env.replying.hidden, true, from + ': the reply is gone');
    assert.equal(env.closes.n, 0, from + ': the panel stays open');
    assert.equal(evt.defaultPrevented, true, from + ': the key is used');
    if (from === 'cancel') {
      assert.equal(env.doc.activeElement, env.input, 'Cancel hides with its row, so focus goes to the field');
    } else {
      assert.equal(env.doc.activeElement, env.post, 'focus stays on Post');
    }
    env.escape();
    assert.equal(env.closes.n, 1, from + ': the second Escape closes the panel');
  }
});

test('5. the Delete box and the Block box take Escape before the panel', async () => {
  const env = await setup([cm(1, { is_own: true, can_delete: true }), cm(2, { author: 'meena.r' })]);
  const [own, other] = env.items();

  env.more(own).click();
  own.querySelector('.comment__delete').click();
  const delBox = env.doc.getElementById('comment-delete-confirm');
  assert.equal(delBox.hasAttribute('open'), true, 'the Delete box is open');
  assert.equal(env.doc.activeElement, env.doc.getElementById('comment-delete-title'), 'focus is on its title');
  env.escapeWithDefault();
  assert.equal(env.closes.n, 0, 'the panel stays open behind the Delete box');
  assert.equal(delBox.hasAttribute('open'), false, 'the Delete box closed');
  assert.equal(env.doc.activeElement, env.more(own), 'focus is back on More');
  env.escape();
  assert.equal(env.closes.n, 1, 'the next Escape closes the panel');

  env.popup.setAttribute('data-popup-open', 'true');
  env.more(other).click();
  other.querySelector('.comment__block').click();
  const blockBox = env.doc.getElementById('comment-block-confirm');
  assert.equal(blockBox.hasAttribute('open'), true, 'the Block box is open');
  assert.equal(env.doc.activeElement, env.doc.getElementById('comment-block-title'));
  env.escapeWithDefault();
  assert.equal(env.closes.n, 1, 'the panel stays open behind the Block box');
  assert.equal(blockBox.hasAttribute('open'), false);
  assert.equal(env.doc.activeElement, env.more(other), 'focus is back on More');
  env.escape();
  assert.equal(env.closes.n, 2);
});

test('6. the Share window keeps Escape: the panel stays open', async () => {
  const env = await setup([cm(1)]);
  // Pinalert.lockPage marks the root; the window's backdrop sits outside the popup.
  env.doc.documentElement.setAttribute('data-modal-open', 'true');
  const backdrop = env.doc.createElement('div');
  backdrop.className = 'modal-backdrop share-window';
  const shareButton = env.doc.createElement('button');
  backdrop.appendChild(shareButton);
  env.doc.body.appendChild(backdrop);
  shareButton.focus();
  env.escape();
  assert.equal(env.closes.n, 0, 'the panel stays open behind the Share window');
  // With focus inside the panel too, the locked page still keeps the panel.
  env.input.focus();
  env.escape();
  assert.equal(env.closes.n, 0);
});

test('7. with nothing open one Escape closes the panel, as before', async () => {
  for (const where of ['reply', 'box']) {
    const env = await setup([cm(1)]);
    const li = env.items()[0];
    if (where === 'reply') {
      env.replyButton(li).focus();
    } else {
      env.input.focus();
    }
    env.escape();
    assert.equal(env.closes.n, 1, where + ': one Escape closes the panel');
  }
  // A reply row left open while focus moved elsewhere in the panel: the
  // panel holds focus, so Escape closes it.
  const env = await setup([cm(1)]);
  const li = env.items()[0];
  env.replyButton(li).click();
  env.replyButton(li).focus();
  env.escape();
  assert.equal(env.closes.n, 1, 'focus on Reply with a reply row open: the panel closes');
});

test('8. the Demo page: the menu and the reply close first too', async () => {
  const env = await setup([cm(1, { is_own: true, can_delete: true }), cm(2)], { demo: true });
  assert.match(env.fetches[0].address, /^\/demo\/api\/v\//, 'the Demo base is used');
  const [own] = env.items();
  const more = env.more(own);
  more.focus();
  more.click();
  assert.equal(env.menu(own).hidden, false);
  env.escape();
  assert.equal(env.closes.n, 0, 'Demo: the menu closes, the panel stays');
  assert.equal(env.doc.activeElement, more);

  env.replyButton(env.items()[1]).click();
  assert.equal(env.replying.hidden, false);
  env.escape();
  assert.equal(env.replying.hidden, true, 'Demo: the reply is gone');
  assert.equal(env.closes.n, 0);
  env.escape();
  assert.equal(env.closes.n, 1);
});

// ---- quick 261128-0cw (owner 2026-11-28: "i wish the comments open on the
// side"): the comments open in a column beside the laptop panel, or full
// screen on a phone, from the real report-page.js. Escape closes the innermost
// open thing first: the More menu or a held reply, then the comments, then
// the report. ----

// setupHosted builds the popup as map.js does: the close anchor, the wrapper
// with the card's actions (the tools row) and the page, and the comments host
// as the container's last child.
async function setupHosted(comments, mode = 'column') {
  const doc = makeDoc();
  const fetches = [];
  class FakeAbortController {
    constructor() { this.signal = { aborted: false, addEventListener() {} }; }
    abort() { this.signal.aborted = true; }
  }
  const sandbox = {
    document: doc,
    navigator: { onLine: true },
    AbortController: FakeAbortController,
    fetch(address, opts) {
      return new Promise((resolve) => {
        fetches.push({
          address, opts,
          reply(status, b) { resolve({ ok: status >= 200 && status < 300, status, json: () => Promise.resolve(b) }); }
        });
      });
    },
    setTimeout() { return 1; },
    clearTimeout() {},
    setInterval() { return 1; },
    clearInterval() {},
    addEventListener() {},
    removeEventListener() {},
    location: { search: '', pathname: '/' },
    matchMedia: () => ({ matches: false, addEventListener() {}, addListener() {} }),
    URLSearchParams,
    console
  };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(read('app.js'), sandbox, { filename: 'app.js' });
  vm.runInContext(read('trust.js'), sandbox, { filename: 'trust.js' });
  vm.runInContext(read('comments.js'), sandbox, { filename: 'comments.js' });
  vm.runInContext(read('report-page.js'), sandbox, { filename: 'report-page.js' });

  addBox(doc, { box: 'comment-delete-confirm', parts: ['comment-delete-title', 'comment-delete-cancel', 'comment-delete-yes'] });
  addBox(doc, { box: 'comment-block-confirm', parts: ['comment-block-title', 'comment-block-text', 'comment-block-cancel', 'comment-block-yes'] });

  const popup = doc.createElement('div');
  popup.className = 'leaflet-popup';
  popup.setAttribute('data-popup-open', 'true');
  const closeButton = doc.createElement('a');
  closeButton.className = 'leaflet-popup-close-button';
  const closes = { n: 0 };
  const rep = { id: 'r1', category: 'flood', severity: 'critical', created_at: '2026-10-29T08:00:00Z', comments_open: true, comment_count: comments.length };
  const page = sandbox.PinalertReportPage.create(rep);
  closeButton.addEventListener('click', () => {
    closes.n += 1;
    popup.removeAttribute('data-popup-open');
    page.close();
  });
  popup.appendChild(closeButton);
  const wrapper = doc.createElement('div');
  wrapper.className = 'leaflet-popup-content-wrapper';
  const confirm = doc.createElement('button');
  confirm.className = 'vote-btn vote-btn--confirm';
  wrapper.appendChild(confirm);
  wrapper.appendChild(page.tools);
  wrapper.appendChild(page.el);
  popup.appendChild(wrapper);
  popup.appendChild(page.commentsHost);
  doc.body.appendChild(popup);
  page.setHosted(true);
  page.setCommentsMode(mode);
  page.open();
  const list = fetches.find((f) => /\/comments/.test(f.address));
  list.reply(200, body(comments));
  await flush();

  const host = page.commentsHost;
  const one = (cls) => host.querySelector('.' + cls);
  return {
    doc, popup, closes, page, host, confirm, fetches,
    toggle: page.tools.querySelector('.report-page__comments-toggle'),
    x: one('comments__close-button'),
    input: one('composer__input'),
    replying: one('composer__replying'),
    items: () => host.querySelectorAll('li.comment'),
    more: (li) => li.querySelector('.comment__more'),
    menu: (li) => li.querySelector('.comment__menu'),
    replyButton: (li) => li.querySelector('.comment__reply'),
    escape() { return doc.dispatch(doc.activeElement || doc.body, 'keydown', { key: 'Escape' }); }
  };
}

test('0cw 1. focus in the box with no reply: the first Escape closes the column, the panel stays', async () => {
  const env = await setupHosted([cm(1)]);
  assert.equal(env.host.hidden, false, 'the column is open with the report');
  env.input.focus();
  const evt = env.escape();
  assert.equal(evt.defaultPrevented, true);
  assert.equal(env.host.hidden, true, 'the column is closed');
  assert.equal(env.closes.n, 0, 'the panel stays open');
  assert.equal(env.doc.activeElement, env.toggle, 'focus is on the Comments button');
  env.escape();
  assert.equal(env.closes.n, 1, 'the next Escape closes the panel');
});

test('0cw 2. More open: the menu, then the column, then the panel', async () => {
  const env = await setupHosted([cm(1, { is_own: true, can_delete: true })]);
  const li = env.items()[0];
  env.more(li).focus();
  env.more(li).click();
  assert.equal(env.menu(li).hidden, false);
  env.escape();
  assert.equal(env.menu(li).hidden, true, 'the menu first');
  assert.equal(env.host.hidden, false);
  env.escape();
  assert.equal(env.host.hidden, true, 'then the column');
  assert.equal(env.closes.n, 0);
  env.escape();
  assert.equal(env.closes.n, 1, 'then the panel');
});

test('0cw 3. a held reply, then the column, then the panel', async () => {
  const env = await setupHosted([cm(1)]);
  const li = env.items()[0];
  env.replyButton(li).click();
  assert.equal(env.replying.hidden, false);
  env.escape();
  assert.equal(env.replying.hidden, true, 'the reply first');
  assert.equal(env.host.hidden, false);
  env.escape();
  assert.equal(env.host.hidden, true, 'then the column');
  env.escape();
  assert.equal(env.closes.n, 1, 'then the panel');
});

test('0cw 4. focus on a panel control with the column open: the column first', async () => {
  const env = await setupHosted([cm(1)]);
  env.confirm.focus();
  env.escape();
  assert.equal(env.host.hidden, true);
  assert.equal(env.closes.n, 0);
  assert.equal(env.doc.activeElement, env.confirm, 'focus the reader put on Confirm stays there');
  env.escape();
  assert.equal(env.closes.n, 1);
});

test('0cw 5. column closed: one Escape closes the panel, as before', async () => {
  const env = await setupHosted([cm(1)]);
  env.toggle.focus();
  env.toggle.click();
  assert.equal(env.host.hidden, true);
  env.escape();
  assert.equal(env.closes.n, 1);
});

test('0cw 6. the phone sheet open with focus in its box: Escape closes the sheet and the report stays', async () => {
  const env = await setupHosted([cm(1)], 'sheet');
  assert.equal(env.host.hidden, true, 'the sheet starts closed');
  env.toggle.focus();
  env.toggle.click();
  assert.equal(env.host.hidden, false);
  assert.equal(env.host.getAttribute('role'), 'dialog');
  env.input.focus();
  const evt = env.escape();
  assert.equal(evt.defaultPrevented, true);
  assert.equal(env.host.hidden, true, 'the sheet is closed');
  assert.equal(env.host.hasAttribute('aria-modal'), false);
  assert.equal(env.closes.n, 0, 'the report stays open');
  assert.ok(env.doc.activeElement === env.toggle, 'focus is back on the Comments button');
  env.escape();
  assert.equal(env.closes.n, 1, 'the next Escape closes the report');
});

test('0cw 7. the sheet keeps Tab inside even though the box stops keys at its form', async () => {
  const env = await setupHosted([cm(1)], 'sheet');
  env.toggle.click();
  const stops = env.host.querySelectorAll('a[href], button, input, textarea, select, [tabindex]')
    .filter((n) => !n.disabled && n.getAttribute('tabindex') !== '-1' && n.getClientRects().length > 0);
  const first = stops[0];
  const last = stops[stops.length - 1];
  assert.ok(first === env.x, 'the close button is the first stop');
  last.focus();
  const evt = env.doc.dispatch(last, 'keydown', { key: 'Tab' });
  assert.equal(evt.defaultPrevented, true);
  assert.ok(env.doc.activeElement === first, 'Tab from the last control wraps to the first');
  env.input.focus();
  const back = env.doc.dispatch(env.input, 'keydown', { key: 'Tab', shiftKey: true });
  if (env.input === first) {
    assert.equal(back.defaultPrevented, true);
  } else {
    assert.equal(back.defaultPrevented, false, 'a Shift+Tab in the middle is left to the browser');
  }
});
