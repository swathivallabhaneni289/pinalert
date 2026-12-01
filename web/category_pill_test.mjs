// category_pill_test.mjs - runs the real web/static/js/trust.js (with the real
// app.js) in a Node sandbox and checks the report card's one pill (quick
// 261201-ltv, owner 2026-12-01: "that symbol looks stacked", "im talking about
// the yellow water drop and medium"): PinalertTrust.addCategoryIcon puts the
// category icon inside the severity pill, so the card header no longer draws a
// round category badge beside it.
//
// Run it with: node --test web/category_pill_test.mjs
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

const classes = (el) => el.className.split(/\s+/).filter(Boolean);

test('the pill carries the icon, the hidden category words and the severity word', () => {
  const trust = load();
  const pill = trust.addCategoryIcon(trust.createSeverityLabel());
  trust.updateSeverityLabel(pill, { severity: 'medium', category: 'flood' });

  assert.equal(pill.hidden, false);
  assert.deepEqual(classes(pill), ['severity-label', 'severity-label--medium', 'severity-label--icon']);
  assert.equal(pill.children.length, 3);
  const [icon, name, word] = pill.children;
  assert.deepEqual(classes(icon), ['icon-glyph', 'icon-glyph--flood', 'popup-card__sev-icon']);
  assert.equal(icon.getAttribute('aria-hidden'), 'true');
  assert.equal(icon.textContent, '');
  assert.deepEqual(classes(name), ['visually-hidden']);
  assert.equal(name.textContent, 'Flood, ');
  assert.equal(word.textContent, 'Medium');
  assert.equal(pill.textContent, 'Flood, Medium');
});

test('a poll rewrites the same three nodes and never builds new ones', () => {
  const trust = load();
  const pill = trust.addCategoryIcon(trust.createSeverityLabel());
  trust.updateSeverityLabel(pill, { severity: 'medium', category: 'flood' });
  const before = pill.children.slice();
  trust.updateSeverityLabel(pill, { severity: 'critical', category: 'traffic' });
  assert.equal(pill.children.length, 3);
  before.forEach((node, i) => assert.equal(pill.children[i], node));
  assert.deepEqual(classes(pill), ['severity-label', 'severity-label--critical', 'severity-label--icon']);
  assert.deepEqual(classes(pill.children[0]), ['icon-glyph', 'icon-glyph--traffic', 'popup-card__sev-icon']);
  assert.equal(pill.textContent, 'Traffic, Critical');
});

test('an unknown category draws the Other icon and words', () => {
  const trust = load();
  const pill = trust.addCategoryIcon(trust.createSeverityLabel());
  trust.updateSeverityLabel(pill, { severity: 'low', category: 'constructor' });
  assert.deepEqual(classes(pill.children[0]), ['icon-glyph', 'icon-glyph--other', 'popup-card__sev-icon']);
  assert.equal(pill.textContent, 'Other, Low');
});

test('an unknown severity keeps the icon and the category word, with no level class', () => {
  const trust = load();
  const pill = trust.addCategoryIcon(trust.createSeverityLabel());
  trust.updateSeverityLabel(pill, { severity: 'medium', category: 'flood' });
  trust.updateSeverityLabel(pill, { severity: 'extreme', category: 'flood' });
  assert.equal(pill.hidden, false);
  assert.deepEqual(classes(pill), ['severity-label', 'severity-label--icon']);
  assert.equal(pill.children.length, 3);
  assert.equal(pill.children[2].textContent, '');
  assert.equal(pill.textContent, 'Flood');
});

test('a plain severity label is unchanged: the word alone, no icon', () => {
  const trust = load();
  const label = trust.createSeverityLabel();
  trust.updateSeverityLabel(label, { severity: 'low', category: 'flood' });
  assert.deepEqual(classes(label), ['severity-label', 'severity-label--low']);
  assert.equal(label.children.length, 0);
  assert.equal(label.textContent, 'Low');
  trust.updateSeverityLabel(label, { severity: 'nope' });
  assert.equal(label.hidden, true);
  assert.equal(label.textContent, '');
});
