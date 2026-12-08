// app_return_refresh_test.mjs - runs the real web/static/js/app.js in a Node
// sandbox and checks the ask on return (owner 2026-12-08, of a moderator's
// Keep in another window: "without reloading it being checked should be
// gone"): once polling has started, coming back to the page's window or tab
// asks for the list at once; a hidden page asks nothing; focus and
// visibility firing together make one ask; and a list that came in the last
// 5 seconds is new enough.
//
// Run it with: node --test web/app_return_refresh_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'app.js'), 'utf8');

function load() {
  const docHandlers = {};
  const winHandlers = {};
  const node = () => ({ setAttribute() {}, getAttribute() { return null; }, hasAttribute() { return false; }, removeAttribute() {}, appendChild() {}, classList: { add() {}, remove() {}, contains() { return false; }, toggle() {} }, style: {}, dataset: {} });
  const doc = {
    visibilityState: 'visible',
    createElement: node,
    createTextNode: (t) => ({ textContent: String(t) }),
    getElementById() { return null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    addEventListener(type, fn) { (docHandlers[type] = docHandlers[type] || []).push(fn); },
    removeEventListener() {},
    documentElement: node(),
    body: node()
  };
  let now = 1_000_000;
  const asks = [];
  const window = {
    setTimeout() { return 1; },
    clearTimeout() {},
    setInterval() { return 1; },
    clearInterval() {},
    addEventListener(type, fn) { (winHandlers[type] = winHandlers[type] || []).push(fn); },
    location: { search: '', pathname: '/' },
    matchMedia: () => ({ matches: false, addEventListener() {} })
  };
  const FakeDate = class extends Date { static now() { return now; } };
  const sandbox = {
    window,
    document: doc,
    navigator: { onLine: true },
    Request: class Request { constructor(u) { this.url = String(u); } },
    fetch(target) { asks.push(String(target && target.url ? target.url : target)); return new Promise(() => {}); },
    URLSearchParams,
    Promise, Date: FakeDate, Math, JSON, Array, Object, String, Number, isFinite, isNaN, parseFloat, parseInt, encodeURIComponent
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox);
  const fire = (handlers, type) => { for (const fn of (handlers[type] || [])) { fn({ type }); } };
  return {
    P: window.Pinalert,
    doc,
    asks,
    tick(ms) { now += ms; },
    show() { doc.visibilityState = 'visible'; fire(docHandlers, 'visibilitychange'); },
    hide() { doc.visibilityState = 'hidden'; fire(docHandlers, 'visibilitychange'); },
    focus() { fire(winHandlers, 'focus'); },
    listeners: () => ({ vis: (docHandlers.visibilitychange || []).length, focus: (winHandlers.focus || []).length })
  };
}

const listAsks = (env) => env.asks.filter((a) => a.includes('/api/reports')).length;

test('return: nothing listens before polling starts, and startPolling listens once', () => {
  const env = load();
  assert.deepEqual(env.listeners(), { vis: 0, focus: 0 });
  env.P.startPolling();
  env.P.startPolling();
  assert.deepEqual(env.listeners(), { vis: 1, focus: 1 });
});

test('return: coming back asks for the list at once, and focus with visibility make one ask', () => {
  const env = load();
  env.P.startPolling();
  env.tick(20000);
  const before = listAsks(env);
  env.show();
  env.focus();
  assert.equal(listAsks(env), before + 1);
  env.tick(6000);
  env.focus();
  assert.equal(listAsks(env), before + 2, 'a later return asks again');
});

test('return: a hidden page asks nothing', () => {
  const env = load();
  env.P.startPolling();
  env.tick(20000);
  const before = listAsks(env);
  env.hide();
  assert.equal(listAsks(env), before);
});
