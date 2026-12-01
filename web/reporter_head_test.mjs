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
  const header = body.appendChild(new FakeEl(doc, 'div')); // the header row
  header.appendChild(new FakeEl(doc, 'div')); // the pills row
  body.appendChild(new FakeEl(doc, 'h2')); // the title
  return { body, header };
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

// Amended 2026-12-01 (owner, quick 261201-juk): Reliable shows only as the tag
// of a reliable reporter (the cases below); the old row's words never show.
test('the line carries no old row words and the module uses no markup sink', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar');
  assert.doesNotMatch(c.body.children[0].textContent, /reliable|see this reporter/i);
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', { reporter: { tag: 'reliable', label: 'Reliable reporter' } });
  assert.doesNotMatch(c.body.children[0].textContent, /see this reporter/i);

  const js = read('trust.js');
  const at = js.indexOf('function setReporterHead(');
  assert.ok(at !== -1, 'setReporterHead is defined');
  const end = js.indexOf('\n  }\n', at);
  const body = js.slice(at, end);
  for (const sink of ['innerHTML', 'insertAdjacentHTML', 'textContent =']) {
    assert.equal(body.includes(sink), false, sink);
  }
});

// Amended 2026-12-01 (owner, quick 261201-juk, review): the line shows the
// Reliable tag when the card does (the trust data's reporter tag is reliable),
// and in the full report (the phone page and the laptop panel) it sits in the
// header row before the badges, so Confirm does not move down there.
const RELIABLE = { reporter: { tag: 'reliable', label: 'Reliable reporter' } };
const tags = (line) => line.children.filter((c) => c.hasClass('popup-card__reporter-tag'));

test('a reliable reporter gets the Reliable tag, others get none', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  const line = c.body.children[0];
  assert.equal(tags(line).length, 1);
  assert.equal(tags(line)[0].textContent, 'Reliable');
  assert.equal(line.children[line.children.length - 1], tags(line)[0]);

  for (const t of [undefined, null, {}, { reporter: null }, { reporter: { tag: 'mixed', label: 'Mixed' } },
    { reporter: { tag: 'new', label: 'New' } }, { reporter: { tag: 'none', label: '' } }, { reporter: { tag: 'reliable' } }]) {
    const d = card();
    trust.setReporterHead(d, '/u/ravi.k', 'Ravi Kumar', t);
    assert.equal(tags(d.body.children[0]).length, 0, JSON.stringify(t));
    assert.doesNotMatch(d.body.children[0].textContent, /reliable/i);
  }
});

test('the tag follows the trust data on a later poll, and an unchanged poll keeps the node', () => {
  const trust = load();
  const c = card();
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  const first = c.body.children[0];
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  assert.equal(c.body.children[0], first);
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', { reporter: { tag: 'mixed', label: 'Mixed' } });
  assert.equal(heads(c.body).length, 1);
  assert.equal(tags(c.body.children[0]).length, 0);
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  assert.equal(tags(c.body.children[0]).length, 1);
});

test('in the full report the line is the header row first child, and moves back for the bubble', () => {
  const trust = load();
  const c = card();
  const pills = c.header.children[0];
  trust.placeReporterHead(c, true);
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  assert.equal(heads(c.body).length, 0);
  assert.equal(heads(c.header).length, 1);
  assert.equal(c.header.children[0].hasClass('popup-card__reporter'), true);
  assert.equal(c.header.children[1], pills);
  const line = c.header.children[0];

  // A poll with the same data keeps the same node where it is.
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  assert.equal(c.header.children[0], line);
  trust.placeReporterHead(c, true);
  assert.equal(c.header.children[0], line);

  // Back to the bubble: the same node, as the body's first child.
  trust.placeReporterHead(c, false);
  assert.equal(heads(c.header).length, 0);
  assert.equal(c.body.children[0], line);
  trust.setReporterHead(c, '/u/ravi.k', 'Ravi Kumar', RELIABLE);
  assert.equal(c.body.children[0], line);

  // A path that first comes after the card was placed lands in the header.
  const d = card();
  trust.placeReporterHead(d, true);
  trust.setReporterHead(d, '/u/anita.r', 'Anita Rao');
  assert.equal(d.header.children[0].getAttribute('href'), '/u/anita.r');
  // A changed name replaces the node in the same place.
  trust.setReporterHead(d, '/u/anita.r', 'Anita R');
  assert.equal(heads(d.header).length, 1);
  assert.equal(heads(d.body).length, 0);
  assert.equal(d.header.children[0].hasClass('popup-card__reporter'), true);
});

test('placing a card with no line or no header does nothing', () => {
  const trust = load();
  const c = card();
  trust.placeReporterHead(c, true);
  trust.placeReporterHead(c, false);
  assert.equal(c.body.children.length, 2);
  assert.equal(c.header.children.length, 1);
  const e = { body: c.body };
  trust.placeReporterHead(e, true);
  trust.setReporterHead(e, '/u/ravi.k', 'Ravi Kumar');
  assert.equal(e.body.children[0].hasClass('popup-card__reporter'), true);
});
