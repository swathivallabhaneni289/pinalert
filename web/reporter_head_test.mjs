// reporter_head_test.mjs - runs the real web/static/js/trust.js (with the real
// app.js) in a Node sandbox and checks PinalertTrust.setReporterHead, the
// report card's top line (quick 261201-juk, owner 2026-12-01): the reporter's
// letter disc, name and @username as one link to /u/{username}, in place of the
// See this reporter row the card used to end its trust card with.
//
// Run it with: node --test web/reporter_head_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const read = (name) => fs.readFileSync(path.join(here, 'static', 'js', name), 'utf8');

class FakeEl {
  constructor(doc, tag) {
    this.doc = doc;
    this.tagName = tag.toUpperCase();
    this.nodeType = 1;
    this.children = [];
    this.parentNode = null;
    this.own = '';
    this.attrs = {};
    this.handlers = {};
    this.className = '';
    this.id = '';
    this.dataset = {};
    this.hidden = false;
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  setAttribute(n, v) { if (n === 'hidden') { this.hidden = true; } this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { if (n === 'hidden') { this.hidden = false; } delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    return node;
  }
  get firstChild() { return this.children[0] || null; }
  insertBefore(node, ref) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    const at = ref ? this.children.indexOf(ref) : -1;
    if (at === -1) { this.children.push(node); } else { this.children.splice(at, 0, node); }
    node.parentNode = this;
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at !== -1) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  remove() { if (this.parentNode) { this.parentNode.removeChild(this); } }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener() {}
  focus() {}
  hasClass(c) { return this.className.split(/\s+/).includes(c); }
}

function load() {
  const doc = {
    createElement(tag) { return new FakeEl(doc, tag); },
    createElementNS(ns, tag) { return new FakeEl(doc, tag); },
    createTextNode(text) { return { nodeType: 3, textContent: String(text), parentNode: null }; },
    getElementById() { return null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    addEventListener() {},
    removeEventListener() {},
    activeElement: null
  };
  doc.body = new FakeEl(doc, 'body');
  const window = {
    setTimeout() { return 1; },
    clearTimeout() {},
    setInterval() { return 1; },
    clearInterval() {},
    addEventListener() {},
    location: { search: '' },
    matchMedia: () => ({ matches: false, addEventListener() {} })
  };
  const sandbox = {
    window,
    document: doc,
    navigator: {},
    fetch: () => new Promise(() => {}),
    URLSearchParams,
    Promise, Date, Math, JSON, Array, Object, String, Number, isFinite, isNaN, parseFloat, parseInt, encodeURIComponent
  };
  vm.createContext(sandbox);
  vm.runInContext(read('app.js'), sandbox);
  sandbox.Pinalert = window.Pinalert;
  vm.runInContext(read('trust.js'), sandbox);
  return window.PinalertTrust;
}

function card() {
  const doc = { createElement: (t) => new FakeEl(doc, t) };
  const body = new FakeEl(doc, 'div');
  body.appendChild(new FakeEl(doc, 'div')); // the header row
  body.appendChild(new FakeEl(doc, 'h2')); // the title
  return { body };
}

const heads = (body) => body.children.filter((c) => c.tagName === 'A' && c.hasClass('popup-card__reporter'));

test('a good path and name draw one line as the first child of the body', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');

  assert.equal(heads(c.body).length, 1);
  const line = c.body.children[0];
  assert.equal(line.hasClass('popup-card__reporter'), true);
  assert.equal(line.getAttribute('href'), '/u/ravi.k');
  assert.equal(line.children.length, 2);
  const disc = line.children[0];
  assert.equal(disc.hasClass('popup-card__reporter-disc'), true);
  assert.equal(disc.getAttribute('aria-hidden'), 'true');
  assert.equal(disc.textContent, 'R');
  const text = line.children[1];
  assert.equal(text.children.length, 2);
  assert.equal(text.children[0].hasClass('popup-card__reporter-name'), true);
  assert.equal(text.children[0].textContent, 'Ravi Kumar');
  assert.equal(text.children[1].hasClass('popup-card__reporter-handle'), true);
  assert.equal(text.children[1].textContent, '@ravi.k');
  assert.equal(c.body.children.length, 3);
});

test('the disc letter follows initialOf', () => {
  const trust = load();
  for (const [p, letter] of [['/u/_ravi.k', 'R'], ['/u/9lives', 'L'], ['/u/__1', '_']]) {
    const c = card();
    trust.setReporterHead(c, p, 'Someone');
    assert.equal(c.body.children[0].children[0].textContent, letter, p);
  }
});

test('an empty, missing or non string name shows the username', () => {
  const trust = load();
  for (const name of ['', '   ', undefined, null, 7, {}]) {
    const c = card();
    trust.setReporterHead(c, '/u/ravi.k', name);
    const text = c.body.children[0].children[1];
    assert.equal(text.children[0].textContent, 'ravi.k', String(name));
    assert.equal(text.children[1].textContent, '@ravi.k');
  }
});

test('no path or a bad path draws nothing and removes an earlier line', () => {
  const trust = load();
  for (const p of [undefined, null, '', '/u/', '/u/A', '/x/ravi.k', 'javascript:alert(1)', 42]) {
    const c = card();
    trust.setReporterHead(c, p, 'Ravi Kumar');
    assert.equal(heads(c.body).length, 0, String(p));
    trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');
    assert.equal(heads(c.body).length, 1);
    trust.setReporterHead(c, p, 'Ravi Kumar');
    assert.equal(heads(c.body).length, 0, String(p));
    assert.equal(c.body.children.length, 2);
  }
});

test('the same path and name keep the node; a change replaces it', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');
  const first = c.body.children[0];
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');
  assert.equal(c.body.children[0], first);
  assert.equal(heads(c.body).length, 1);

  trust.setReporterHead(c, '/u/ravi.k', 'Ravi K');
  assert.notEqual(c.body.children[0], first);
  assert.equal(heads(c.body).length, 1);
  assert.equal(c.body.children[0].children[1].children[0].textContent, 'Ravi K');

  trust.setReporterHead(c, '/u/asha_7', 'Ravi K');
  assert.equal(heads(c.body).length, 1);
  assert.equal(c.body.children[0].getAttribute('href'), '/u/asha_7');
});

test('the line carries no reporter words and the module uses no markup sink', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');
  assert.doesNotMatch(c.body.children[0].textContent, /reliable|see this reporter/i);

  const js = read('trust.js');
  const at = js.indexOf('function setReporterHead(');
  assert.ok(at !== -1, 'setReporterHead is defined');
  const end = js.indexOf('\n  }\n', at);
  const body = js.slice(at, end);
  for (const sink of ['innerHTML', 'insertAdjacentHTML', 'textContent =']) {
    assert.equal(body.includes(sink), false, sink);
  }
});
