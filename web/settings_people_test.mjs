// settings_people_test.mjs - runs the real web/static/js/settings-people.js in a
// Node sandbox and checks the people rows of the Settings page (Phase 9 plan 12,
// D-04, D-12, UI-SPEC Surface 7):
//
//   - the list rows call PinalertPeopleList.open with the right kind, own true
//     and the person's username, and after a change the count goes down by one;
//   - every string reaches the page through textContent.
//
// Amended 2026-11-17 (quick 261117-lq0): the Following and Followers rows left
// Settings (both lists are on your profile) and the switch is named Public
// profile. The Followers count the switch reads is the wrapper's
// data-followers now, so the tests that read the Followers row's number check
// the same count through what the switch does next. Each test keeps its intent.
//
// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so the
// switch, its confirm box and every test of them are gone; the page has no
// switch and the script sends nothing about one.
//
// Run it with: node --test web/settings_people_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'settings-people.js'), 'utf8');

class FakeEl {
  constructor(doc, tag, id) {
    this.doc = doc;
    this.tagName = tag.toUpperCase();
    this.id = id || '';
    this.own = '';
    this.attrs = {};
    this.handlers = {};
    this.disabled = false;
    this.checked = false;
  }
  get textContent() { return this.own; }
  set textContent(v) { this.own = String(v); }
  set innerHTML(v) { throw new Error('innerHTML must never be used: ' + v); }
  get open() { return Object.hasOwn(this.attrs, 'open'); }
  get hidden() { return Object.hasOwn(this.attrs, 'hidden'); }
  set hidden(v) { if (v) { this.attrs.hidden = ''; } else { delete this.attrs.hidden; } }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  focus() { this.doc.activeElement = this; }
}

// The ids settings.html.tmpl renders for the people rows.
function buildPage({ blocked = 1, mutedPeople = 2, mutedRow = true, username = 'asha_k' } = {}) {
  const doc = { activeElement: null, byId: {} };
  const make = (tag, id) => {
    const el = new FakeEl(doc, tag, id);
    doc.byId[id] = el;
    return el;
  };
  doc.getElementById = (id) => doc.byId[id] || null;
  make('div', 'notice-live');
  const wrap = make('div', 'settings-people-wrap');
  wrap.setAttribute('data-username', username);
  make('button', 'settings-blocked-row');
  // Plan 20 (D-12): the Muted people row and its count.
  if (mutedRow) {
    make('button', 'settings-muted-people-row');
    make('span', 'settings-muted-people-value').textContent = String(mutedPeople);
  }
  make('span', 'settings-blocked-value').textContent = String(blocked);
  make('p', 'settings-people-error').hidden = true;
  return { doc };
}

function load(options = {}) {
  const page = buildPage(options);
  const requests = [];
  const opens = [];
  const sandbox = {
    console,
    document: page.doc,
    fetch(target, init) {
      return new Promise((resolve, reject) => {
        requests.push({ url: String(target), init: init || {}, resolve, reject });
      });
    },
    setTimeout() { return 1; },
    clearTimeout() {},
    AbortController: class { constructor() { this.signal = { aborted: false }; } abort() { this.signal.aborted = true; } },
    navigator: { onLine: options.onLine !== false },
    PinalertPeopleList: options.noList ? undefined : { open(o) { opens.push(o); } }
  };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'settings-people.js' });
  return { ...page, requests, opens, navigator: sandbox.navigator, api: sandbox.PinalertSettingsPeople };
}

const flush = async () => { for (let i = 0; i < 8; i++) { await new Promise((r) => setImmediate(r)); } };

const el = (page, id) => page.doc.byId[id];
const fire = (target, type, extra) => {
  const event = { type, target, prevented: false, preventDefault() { this.prevented = true; }, ...extra };
  (target.handlers[type] || []).forEach((h) => h(event));
  return event;
};
test('the script leaves quietly on a page without the people rows', () => {
  const doc = { byId: {}, getElementById() { return null; } };
  const sandbox = { console, document: doc };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'settings-people.js' });
  assert.equal(sandbox.PinalertSettingsPeople, undefined);
});

// Amended 2026-11-17 (quick 261117-lq0): the Following and Followers rows left
// Settings, so the Blocked people row is the list row this test opens; Muted
// people has its own tests below.
test('the Blocked people row opens the list window with the right kind', async () => {
  const page = load({ username: 'asha_k' });
  fire(el(page, 'settings-blocked-row'), 'click');
  assert.equal(page.opens.length, 1);
  assert.deepEqual(page.opens.map((o) => o.kind), ['blocked']);
  assert.deepEqual(page.opens.map((o) => o.own), [true]);
  assert.deepEqual(page.opens.map((o) => o.username), ['']);
  assert.equal(page.opens[0].opener, el(page, 'settings-blocked-row'));
  assert.equal(typeof page.opens[0].onChange, 'function');
});

// Amended 2026-11-17 (quick 261117-lq0): the read of the Followers and Following
// counts went with their rows; Blocked people still goes down by one.
test('after the Blocked list changed, the count goes down by one with no read', async () => {
  const page = load({ blocked: 2, username: 'asha_k' });

  // 2026-10-30 (09-REVIEW WR-B04): Blocked people goes down by one per Unblock
  // and is not read from the list, which leaves out a name still being checked
  // and stops at a cap.
  fire(el(page, 'settings-blocked-row'), 'click');
  page.opens[0].onChange();
  await flush();
  assert.equal(page.requests.length, 0, 'no read is sent');
  assert.equal(el(page, 'settings-blocked-value').textContent, '1');
  page.opens[0].onChange();
  page.opens[0].onChange();
  await flush();
  assert.equal(el(page, 'settings-blocked-value').textContent, '0', 'never below zero');
  assert.equal(page.requests.length, 0);
});

test('a person with no username opens only the Blocked people list', () => {
  const page = load({ username: '' });
  assert.equal(page.opens.length, 0);
  fire(el(page, 'settings-blocked-row'), 'click');
  assert.equal(page.opens.length, 1);
  assert.equal(page.opens[0].kind, 'blocked');
});

// ---- plan 09-20: the Muted people row (UI-SPEC 7a, D-12) ----------------------

test('the Muted people row opens the list window with kind muted and no username', () => {
  const page = load({ username: 'asha_k' });
  fire(el(page, 'settings-muted-people-row'), 'click');
  assert.equal(page.opens.length, 1);
  assert.equal(page.opens[0].kind, 'muted');
  assert.equal(page.opens[0].own, true);
  assert.equal(page.opens[0].username, '');
  assert.equal(page.opens[0].opener, el(page, 'settings-muted-people-row'));
  assert.equal(typeof page.opens[0].onChange, 'function');
  assert.equal(page.requests.length, 0, 'opening the window sends nothing from this script');
});

test('a person with no username can still open Muted people', () => {
  const page = load({ username: '' });
  fire(el(page, 'settings-muted-people-row'), 'click');
  assert.equal(page.opens.length, 1);
  assert.equal(page.opens[0].kind, 'muted');
});

test('each Unmute takes the Muted people count down by one and never below zero', async () => {
  const page = load({ mutedPeople: 2 });
  fire(el(page, 'settings-muted-people-row'), 'click');
  page.opens[0].onChange();
  await flush();
  assert.equal(el(page, 'settings-muted-people-value').textContent, '1');
  page.opens[0].onChange();
  await flush();
  assert.equal(el(page, 'settings-muted-people-value').textContent, '0');
  page.opens[0].onChange();
  await flush();
  assert.equal(el(page, 'settings-muted-people-value').textContent, '0');
  assert.equal(page.requests.length, 0, 'the count is not read from a list');
});

test('a page without the Muted people row still wires the other rows', () => {
  const page = load({ mutedRow: false });
  fire(el(page, 'settings-blocked-row'), 'click');
  assert.equal(page.opens.length, 1);
  assert.equal(page.opens[0].kind, 'blocked');
});

test('the script uses no markup sink', () => {
  assert.ok(!/innerHTML|outerHTML|insertAdjacentHTML|document\.write/.test(source));
});

// Amended 2026-12-01 (owner, quick 261201-jle): the script names no switch and
// no visibility route, and opening and changing the lists sends nothing from it.
test('the script has no profile switch and sends no profile_public', () => {
  assert.ok(!/profile_public|\/api\/me\/visibility|settings-profile-switch|settings-profile-off|data-followers/.test(source));
  const page = load({ username: 'asha_k' });
  assert.equal(typeof page.api.save, 'undefined');
  fire(el(page, 'settings-blocked-row'), 'click');
  page.opens[0].onChange();
  assert.equal(page.requests.length, 0);
});
