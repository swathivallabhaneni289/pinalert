// mod_back_test.mjs - runs the real web/static/js/mod-back.js in a Node
// sandbox and checks the Back to list button of quick 261126-vx7 (owner
// 2026-11-26, "i think we should have like have an option get me back to the
// list"):
//
//   - each word of the moderator screen's lists shows the button, pointed at
//     the base the server wrote plus ?part=<word>;
//   - any other value, or none, leaves it hidden with its address unchanged;
//   - a base that is not a plain path leaves it hidden;
//   - a page without the button is left alone;
//   - once shown it stays;
//   - its list of words is the one moderate.js has.
//
// Run it with: node --test web/mod_back_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'mod-back.js'), 'utf8');
const moderate = fs.readFileSync(path.join(here, 'static', 'js', 'moderate.js'), 'utf8');

// Amended 2026-11-27 (owner, quick 261127-kn7): History after Removed.
const WORDS = ['people', 'check', 'comments', 'asks', 'pending', 'removed', 'history', 'find', 'ratings'];

// load runs mod-back.js on a page whose address has search. With button false
// the page has no #mod-back. The fake reports .href as a whole address, the
// way a browser does, and getAttribute as written, so reading the wrong one
// fails here too.
function load({ search = '', button = true, base = '/moderate' } = {}) {
  const attrs = { href: base, id: 'mod-back' };
  const el = {
    hidden: true,
    get href() { return new URL(attrs.href, 'https://pinalert.example/').href; },
    getAttribute(n) { return Object.hasOwn(attrs, n) ? attrs[n] : null; },
    setAttribute(n, v) { attrs[n] = String(v); },
  };
  const sandbox = {
    document: { getElementById: (id) => (button && id === 'mod-back' ? el : null) },
    URLSearchParams,
    Object,
  };
  sandbox.window = { location: { search, pathname: '/' } };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'mod-back.js' });
  return { el, attrs, window: sandbox.window };
}

test('each word of the lists shows the button with the base from the element and ?part=<word>', () => {
  for (const word of WORDS) {
    const m = load({ search: '?report=7&list=' + word });
    assert.equal(m.el.hidden, false, word);
    assert.equal(m.attrs.href, '/moderate?part=' + word, word);
    assert.equal(m.window.PinalertModBack.word, word);
    // Quick 261201-mbu: the address too, for the report Back in map.js.
    assert.equal(m.window.PinalertModBack.href, '/moderate?part=' + word, word);
    assert.ok(Object.isFrozen(m.window.PinalertModBack));
  }
  const ended = load({ search: '?part=ended&report=7&list=check&from=link' });
  assert.equal(ended.el.hidden, false);
  assert.equal(ended.attrs.href, '/moderate?part=check');
});

test('any other value, or none, leaves it hidden with its address unchanged', () => {
  const bad = ['?report=7', '?report=7&list=', '?list=People', '?list=peoplex', '?list=constructor',
    '?list=__proto__', '?list=%3Cimg%20src%3Dx%3E', '?list=people%26x', '?list=nope&list=people',
    '?list=+people', '?list=hasOwnProperty'];
  for (const search of bad) {
    const m = load({ search });
    assert.equal(m.el.hidden, true, search);
    assert.equal(m.attrs.href, '/moderate', search);
    assert.equal(m.window.PinalertModBack, undefined, search);
  }
});

test('a base that is not a plain path leaves it hidden', () => {
  for (const base of ['//x', '/moderate?x=1', '/moderate#x', 'https://x', 'moderate', '', '/\\x']) {
    const m = load({ search: '?list=people', base });
    assert.equal(m.el.hidden, true, base);
    assert.equal(m.attrs.href, base, base);
    assert.equal(m.window.PinalertModBack, undefined, base);
  }
});

test('a page without the button is left alone', () => {
  const m = load({ search: '?list=people', button: false });
  assert.equal(m.window.PinalertModBack, undefined);
});

test('once shown it stays when the address loses list', () => {
  const m = load({ search: '?report=7&list=asks' });
  m.window.location.search = '';
  assert.equal(m.el.hidden, false);
  assert.equal(m.attrs.href, '/moderate?part=asks');
});

test('its list of words is the list moderate.js has, in the same order', () => {
  const pick = (code) => {
    const found = code.match(/var PARTS = (\[[^\]]*\]);/);
    assert.ok(found, 'a PARTS list');
    return JSON.parse(found[1].replace(/'/g, '"'));
  };
  assert.deepEqual(pick(source), WORDS);
  assert.deepEqual(pick(moderate), WORDS);
});
