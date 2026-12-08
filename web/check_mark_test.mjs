// check_mark_test.mjs - runs the real web/static/js/trust.js (with the real
// app.js) in a Node sandbox and checks the Being checked mark of quick
// 261118-saj (owner 2026-11-18):
//
//   - only being_checked true shows the mark; anything else hides it;
//   - every word is written as text.
//
// Amended 2026-12-08 (owner, of the flag beside the Critical tag: "keep the
// wording only"): the mark is the words "Being checked" on the card, with no
// button, no line, no hover and no Escape level, so a press on it is a press
// on the row like any other words.
//
// Run it with: node --test web/check_mark_test.mjs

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
    const el = this;
    this.classList = {
      add(c) { if (!el.className.split(/\s+/).includes(c)) { el.className = (el.className + ' ' + c).trim(); } },
      remove(c) { el.className = el.className.split(/\s+/).filter((x) => x && x !== c).join(' '); },
      contains(c) { return el.className.split(/\s+/).includes(c); }
    };
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  setAttribute(n, v) { if (n === 'hidden') { this.hidden = true; } this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { if (n === 'hidden') { this.hidden = false; } delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at !== -1) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  contains(node) {
    for (let n = node; n; n = n.parentNode) {
      if (n === this) { return true; }
    }
    return false;
  }
  closest() { return null; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener() {}
  focus() { this.doc.activeElement = this; }
  // dispatch runs this element's handlers, then its ancestors', until one
  // stops the event. It returns whether the event got past this element.
  dispatch(type, init) {
    const evt = Object.assign({
      type, target: this, stopped: false, defaultPrevented: false,
      stopPropagation() { this.stopped = true; },
      preventDefault() { this.defaultPrevented = true; }
    }, init || {});
    for (let n = this; n; n = n.parentNode) {
      for (const fn of (n.handlers[type] || [])) { fn(evt); }
      if (evt.stopped) { break; }
    }
    return evt;
  }
}

function load() {
  const docHandlers = {};
  const doc = {
    createElement(tag) { return new FakeEl(doc, tag); },
    createElementNS(ns, tag) { return new FakeEl(doc, tag); },
    createTextNode(text) { return { nodeType: 3, textContent: String(text), parentNode: null }; },
    getElementById() { return null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    addEventListener(type, fn, capture) { (docHandlers[type] = docHandlers[type] || []).push({ fn, capture }); },
    removeEventListener() {},
    documentElement: { hasAttribute() { return false; } },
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
  // fire sends a document level event to the capture listeners, the way a
  // press or a key reaches the page before its target.
  const fire = (type, init) => {
    const evt = Object.assign({ type, stopped: false, defaultPrevented: false,
      stopPropagation() { this.stopped = true; }, preventDefault() { this.defaultPrevented = true; } }, init || {});
    for (const h of (docHandlers[type] || [])) { h.fn(evt); }
    return evt;
  };
  return { trust: window.PinalertTrust, doc, fire, window };
}

// mounted builds a mark inside a row that opens a report on click, Enter and
// Space, and returns both with a counter of row opens.
function mounted(env, report) {
  const row = new FakeEl(env.doc, 'li');
  const opens = { n: 0 };
  row.addEventListener('click', () => { opens.n += 1; });
  row.addEventListener('keydown', (evt) => {
    if (evt.key === 'Enter' || evt.key === ' ') { opens.n += 1; }
  });
  const mark = env.trust.createCheckMark();
  row.appendChild(mark.el);
  env.doc.body.appendChild(row);
  env.trust.updateCheckMark(mark, report === undefined ? { being_checked: true } : report);
  return { row, mark, opens };
}

test('only being_checked true shows the mark', () => {
  const env = load();
  for (const [report, want] of [
    [{ being_checked: true }, true],
    [{ being_checked: false }, false],
    [{ being_checked: 'true' }, false],
    [{ being_checked: 1 }, false],
    [{}, false],
    [null, false]
  ]) {
    const { mark } = mounted(env, report);
    assert.equal(mark.el.hidden, !want, JSON.stringify(report));
  }
});

test('the mark is the words Being checked, as text, with nothing to open', () => {
  const env = load();
  const { mark, row, opens } = mounted(env);
  assert.equal(mark.el.tagName, 'SPAN');
  assert.equal(mark.el.className, 'check-mark');
  assert.equal(mark.el.textContent, 'Being checked');
  assert.equal(mark.el.children.length, 0, 'no flag, button or line inside');
  assert.equal(mark.el.getAttribute('role'), null);
  assert.deepEqual(Object.keys(mark), ['el']);
  assert.equal(mark.el.handlers.click, undefined, 'no press of its own');
  for (const h of row.handlers.click) { h({ type: 'click', target: mark.el }); }
  assert.equal(opens.n, 1, 'a press on the words is a press on the row');
  assert.equal(env.trust.closeCheckLine, undefined);
  const esc = env.fire('keydown', { key: 'Escape' });
  assert.equal(esc.defaultPrevented, false, 'Escape has nothing of the mark to close');
  assert.equal(mark.el.hidden, false);
});
