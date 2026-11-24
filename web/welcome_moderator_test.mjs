// welcome_moderator_test.mjs - runs the real web/static/js/welcome.js in a Node
// sandbox against the page a moderator account gets (quick 261124-v8n, owner
// 2026-11-24, "i think it should just ask for name"):
//
//   - three steps: Welcome, Disclaimer and policy, and About you with the Name
//     only; Agree leads to step 3 and there is no Your location step;
//   - Continue is on once the name holds a letter, sends display_name alone and
//     then first-run-done, with no alerts pop-up even on a device that could
//     show one, and the flow lands on the moderator screen;
//   - a window left on ?step=4 (the owner's half finished sign up) reloads on the
//     Name step;
//   - a 409 with field profile sends the person back to step 3 with the
//     server's sentence; a landing address of the wrong shape lands on /.
//
// Run it with: node --test web/welcome_moderator_test.mjs
// The fakes cover only what welcome.js calls for this page.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'welcome.js'), 'utf8');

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
    this.value = '';
    this.disabled = false;
    this.className = '';
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) { this.children = []; this.own = String(v); }
  set innerHTML(v) { throw new Error('innerHTML must never be used: ' + v); }
  get hidden() { return Object.hasOwn(this.attrs, 'hidden'); }
  set hidden(v) { if (v) { this.attrs.hidden = ''; } else { delete this.attrs.hidden; } }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) { this.children.push(node); node.parentNode = this; return node; }
  contains(node) { for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } } return false; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  removeEventListener(type, fn) { this.handlers[type] = (this.handlers[type] || []).filter((h) => h !== fn); }
  matches(selector) {
    return selector.split(',').map((s) => s.trim()).some((part) => {
      if (part === 'a[href]') { return this.tagName === 'A' && Object.hasOwn(this.attrs, 'href'); }
      if (part.startsWith('.')) { return this.className.split(/\s+/).includes(part.slice(1)); }
      if (part.startsWith('[tabindex]')) { return Object.hasOwn(this.attrs, 'tabindex') && this.attrs.tabindex !== '-1'; }
      if (part.startsWith('[')) { return false; }
      return this.tagName === part.toUpperCase();
    });
  }
  querySelectorAll(selector) {
    const found = [];
    const walk = (node) => node.children.forEach((c) => { if (c.matches(selector)) { found.push(c); } walk(c); });
    walk(this);
    return found;
  }
  focus() { this.doc.activeElement = this; }
}

const STEP_NAMES = ['Welcome', 'Disclaimer and policy', 'About you'];

// buildPage draws what welcome.html.tmpl draws for a moderator account: three
// sections, the About you section numbered 3 with the Name only, and the root's
// data-moderator, data-about-step and data-land-on. The alerts pop-up markup
// is there, as the template draws it for everyone, with no push key.
function buildPage({ start = 1, name = '', landOn = '/moderate' } = {}) {
  const doc = {
    activeElement: null,
    byId: {},
    createElement(tag) { return new FakeEl(doc, tag); },
    getElementById(id) { return doc.byId[id] || null; },
    addEventListener() {},
    removeEventListener() {}
  };
  const make = (tag, id, parent, cls) => {
    const el = new FakeEl(doc, tag, id);
    if (id) { doc.byId[id] = el; }
    if (cls) { el.className = cls; }
    if (parent) { parent.appendChild(el); }
    return el;
  };
  doc.documentElement = new FakeEl(doc, 'html');
  doc.body = make('body');
  const root = make('div', 'welcome', doc.body);
  root.setAttribute('data-start-step', String(start));
  root.setAttribute('data-after-terms-step', '3');
  root.setAttribute('data-about-step', '3');
  root.setAttribute('data-land-on', landOn);
  root.setAttribute('data-moderator', 'true');
  root.setAttribute('data-account-id', '7');
  root.setAttribute('data-push-key', '');
  const side = make('aside', '', root, 'welcome__side');
  const list = make('ol', '', side, 'welcome__steps');
  const items = STEP_NAMES.map((label, i) => {
    const li = make('li', '', list, 'welcome__steps-item');
    li.setAttribute('data-step', String(i + 1));
    const btn = make('button', '', li, 'welcome__steps-button');
    btn.setAttribute('data-step', String(i + 1));
    btn.own = label;
    li.button = btn;
    return li;
  });
  const pane = make('div', '', root, 'welcome__pane');
  const steps = [1, 2, 3].map((n) => {
    const sec = make('section', 'welcome-step-' + n, pane, 'welcome__step');
    if (n !== start) { sec.hidden = true; }
    make('h1', 'welcome-step-' + n + '-title', sec, 'welcome__title').setAttribute('tabindex', '-1');
    return sec;
  });
  make('a', 'welcome-try-demo-1', steps[0]).setAttribute('href', '/demo?from=welcome');
  make('button', 'welcome-continue-1', steps[0]);
  [2, 3].forEach((n) => make('button', 'welcome-back-' + n, steps[n - 1], 'welcome__back'));
  make('div', 'welcome-scrollbox', steps[1], 'welcome__scrollbox').setAttribute('tabindex', '0');
  const consentRow = make('div', 'welcome-consent-actions', steps[1]);
  make('button', 'welcome-disagree', consentRow);
  make('button', 'welcome-agree', consentRow);
  const disagreeBox = make('div', 'welcome-disagree-message', steps[1]);
  disagreeBox.hidden = true;
  make('button', 'welcome-reread', disagreeBox);
  make('p', 'welcome-error-2', steps[1]).hidden = true;
  const nameInput = make('input', 'welcome-name-input', steps[2]);
  nameInput.value = name;
  make('p', 'welcome-error-4', steps[2]).hidden = true;
  const continue4 = make('button', 'welcome-continue-4', steps[2], 'btn btn--off');
  continue4.setAttribute('aria-disabled', 'true');
  const dialog = make('dialog', 'welcome-alerts-ask', doc.body);
  dialog.showCalls = 0;
  dialog.showModal = function () { this.showCalls += 1; this.open = true; };
  dialog.close = function () { this.open = false; };
  make('h2', 'welcome-alerts-ask-title', dialog).setAttribute('tabindex', '-1');
  make('button', 'welcome-alerts-later', dialog);
  make('button', 'welcome-alerts-allow', dialog);
  return { doc, root, steps, items, dialog };
}

function load(options = {}) {
  const page = buildPage(options);
  const requests = [];
  const replaced = [];
  const session = {};
  const sandbox = {
    console,
    document: page.doc,
    fetch(target, init) {
      return new Promise((resolve, reject) => { requests.push({ url: String(target), init: init || {}, resolve, reject }); });
    },
    setTimeout() { return 0; },
    clearTimeout() {},
    sessionStorage: { setItem(k, v) { session[k] = String(v); }, getItem(k) { return Object.hasOwn(session, k) ? session[k] : null; } },
    localStorage: { setItem() {}, getItem() { return null; } },
    location: { search: options.search || '', replace(target) { replaced.push(target); } },
    history: { pushState() {}, replaceState() {} },
    // A device that could show alerts: a moderator still gets no pop-up.
    PinalertNotify: {
      baseState() { return 'maybe'; },
      enable() { return Promise.resolve({ ok: true, state: 'on' }); },
      INTENT_KEY: 'pinalert.notifyIntent'
    },
    getComputedStyle() { return { display: 'block' }; },
    addEventListener() {}
  };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'welcome.js' });
  return { ...page, requests, replaced, session };
}

const flush = async () => { for (let i = 0; i < 8; i++) { await new Promise((r) => setImmediate(r)); } };
const answer = (req, status, body) => req.resolve({
  ok: status >= 200 && status < 300,
  status,
  json: () => (status === 204 ? Promise.reject(new Error('no body')) : Promise.resolve(body || {}))
});
const byId = (page, id) => page.doc.byId[id];
const fire = (el, type) => (el.handlers[type] || []).forEach((h) => h({ type, target: el, preventDefault() {} }));
const click = (page, id) => fire(byId(page, id), 'click');
const visibleStep = (page) => page.steps.findIndex((s) => !s.hidden) + 1;

test('v8n: a moderator walks Welcome, Agree and the Name step, and lands on the moderator screen', async () => {
  const page = load();
  assert.equal(visibleStep(page), 1);
  click(page, 'welcome-continue-1');
  assert.equal(visibleStep(page), 2);
  click(page, 'welcome-agree');
  assert.equal(page.requests[0].url, '/api/me/consent');
  answer(page.requests[0], 204);
  await flush();
  assert.equal(visibleStep(page), 3, 'Agree leads to the Name step, with no location step');

  // Continue is off with no name, and pressing it says what is missing.
  assert.equal(byId(page, 'welcome-continue-4').getAttribute('aria-disabled'), 'true');
  click(page, 'welcome-continue-4');
  assert.equal(byId(page, 'welcome-error-4').textContent, 'Add your name.');
  assert.equal(page.requests.length, 1, 'nothing is sent while the name is missing');

  const nameInput = byId(page, 'welcome-name-input');
  nameInput.value = 'Asha Mod';
  fire(nameInput, 'input');
  assert.equal(byId(page, 'welcome-continue-4').getAttribute('aria-disabled'), null, 'Continue is on with a name');
  click(page, 'welcome-continue-4');
  const profile = page.requests[1];
  assert.equal(profile.url, '/api/me/profile');
  assert.equal(profile.init.method, 'PATCH');
  assert.deepEqual(JSON.parse(profile.init.body), { display_name: 'Asha Mod' }, 'the name alone, never a username or a home area');
  answer(profile, 200, { display_name: 'Asha Mod', home_area_name: null });
  await flush();
  assert.equal(page.dialog.showCalls, 0, 'no alerts pop-up for a moderator account');
  const done = page.requests[2];
  assert.equal(done.url, '/api/me/first-run-done');
  answer(done, 204);
  await flush();
  assert.deepEqual(page.replaced, ['/moderate']);
});

test('v8n: a window left on ?step=4 reloads on the Name step', async () => {
  const page = load({ start: 3, search: '?step=4' });
  assert.equal(visibleStep(page), 3);
  assert.equal(page.items[2].getAttribute('data-state'), 'current');
});

test('v8n: a 409 with field profile goes back to the Name step with the server sentence', async () => {
  const page = load({ start: 3, name: 'Asha Mod' });
  click(page, 'welcome-continue-4');
  // The stored name is unchanged, so nothing is saved and the flow is recorded.
  const done = page.requests[0];
  assert.equal(done.url, '/api/me/first-run-done');
  answer(done, 409, { error: { field: 'profile', message: 'Add your name.' } });
  await flush();
  assert.equal(visibleStep(page), 3);
  assert.equal(byId(page, 'welcome-error-4').textContent, 'Add your name.');
  assert.deepEqual(page.replaced, []);
});

test('v8n: a landing address of the wrong shape lands on /', async () => {
  const page = load({ start: 3, name: 'Asha Mod', landOn: '//evil.example' });
  click(page, 'welcome-continue-4');
  answer(page.requests[0], 204);
  await flush();
  assert.deepEqual(page.replaced, ['/']);
});
