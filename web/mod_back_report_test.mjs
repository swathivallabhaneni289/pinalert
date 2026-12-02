// mod_back_report_test.mjs - the report Back on a page a moderator's link
// opened (quick 261201-mbu, owner 2026-12-01: "when we click the back option
// it should move us back to the list").
//
// map.js keeps its steps private, so this test cuts the Back to the moderator
// list section out of the real file text (it starts and ends with its own
// section comments) and runs it with a fake popup, a fake document and a fake
// address. It checks:
//
//   - with the list word (window.PinalertModBack from mod-back.js), the phone
//     report page's Back and the laptop panel's Back go to the Back to list
//     address, and Leaflet's own close never runs;
//   - without it, with an address of the wrong shape, in the laptop bubble,
//     on a Hazard card or on anything but the open report's Back, nothing
//     changes;
//   - a click made by script (trust.js's Escape presses the same anchor)
//     closes as before, and the click listener is a capture listener on the
//     document, so it runs before Leaflet's.
//
// Run it with: node --test web/mod_back_report_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const mapSource = fs.readFileSync(path.join(here, 'static', 'js', 'map.js'), 'utf8');
const modBackSource = fs.readFileSync(path.join(here, 'static', 'js', 'mod-back.js'), 'utf8');

function between(source, from, to) {
  const start = source.indexOf(from);
  const end = source.indexOf(to, start);
  assert.ok(start >= 0 && end > start, 'the source no longer has the text between "' + from + '" and "' + to + '"');
  return source.slice(start, end);
}

const section = between(mapSource, '  // ---- Back to the moderator list (quick 261201-mbu)',
  '  // ---- End of Back to the moderator list (quick 261201-mbu)');

// node is a fake element: closest walks up to the close anchor by class.
function node(className, parent) {
  return {
    className,
    parent,
    closest(sel) {
      const want = sel.replace(/^\./, '');
      for (let n = this; n; n = n.parent) {
        if (n.className.split(' ').indexOf(want) !== -1) {
          return n;
        }
      }
      return null;
    }
  };
}

// run builds the sandbox. phone is the phone report page, panel the laptop
// panel (neither is the laptop bubble), official a Hazard card, back what
// mod-back.js left on window (undefined when it drew no Back to list).
function run({ phone = false, panel = true, official = false, back, open = true } = {}) {
  const container = node('leaflet-popup', null);
  const close = node('leaflet-popup-close-button', container);
  const icon = node('app-icon', close);
  const other = node('popup-card__confirm', container);
  const outside = node('leaflet-popup-close-button', node('leaflet-popup', null));
  const popup = { getElement: () => container };
  container.contains = (n) => { for (let x = n; x; x = x.parent) { if (x === container) { return true; } } return false; };
  const went = [];
  const sandbox = {
    window: { PinalertModBack: back, location: { assign: (href) => went.push(href) } },
    env: { popup: open ? popup : null, phone, panel, official }
  };
  vm.createContext(sandbox);
  const code =
    'var activePopup = env.popup;\n' +
    'function isOfficialPopup(p) { return env.official && p === env.popup; }\n' +
    'function detailInPane() { return env.phone || env.panel; }\n' +
    section +
    '\nthis.api = { onModListBack: onModListBack, followModListBack: followModListBack };\n';
  vm.runInContext(code, sandbox);
  // click fires a click on target and answers what the listener did.
  function click(target, isTrusted) {
    const evt = { target, isTrusted, prevented: 0, stopped: 0, preventDefault() { this.prevented += 1; }, stopPropagation() { this.stopped += 1; } };
    sandbox.api.onModListBack(evt);
    return evt;
  }
  return { api: sandbox.api, went, click, close, icon, other, outside };
}

const BACK = Object.freeze({ word: 'comments', href: '/moderate?part=comments' });

test('with the list word, the panel Back goes to the list and Leaflet never closes', () => {
  const t = run({ back: BACK });
  const evt = t.click(t.close);
  assert.deepEqual(t.went, ['/moderate?part=comments']);
  assert.equal(evt.prevented, 1);
  assert.equal(evt.stopped, 1, 'stopped before the anchor, so Leaflet does not close the report');
});

test('with the list word, the phone report Back goes to the list, also from its icon', () => {
  const t = run({ phone: true, panel: false, back: BACK });
  const evt = t.click(t.icon);
  assert.deepEqual(t.went, ['/moderate?part=comments']);
  assert.equal(evt.stopped, 1);
});

test('every word mod-back.js shows goes to its own list', () => {
  const words = JSON.parse(modBackSource.match(/var PARTS = (\[[^\]]*\]);/)[1].replace(/'/g, '"'));
  for (const word of words) {
    const t = run({ back: { word, href: '/moderate?part=' + word } });
    t.click(t.close);
    assert.deepEqual(t.went, ['/moderate?part=' + word], word);
  }
});

test('without the list word, or with an address of the wrong shape, Back closes as before', () => {
  const bad = [undefined, null, 'x', {}, { word: 'comments' }, { href: 7 }, { href: '//evil.example/x?part=people' },
    { href: 'https://evil.example/moderate?part=people' }, { href: '/moderate?part=people&x=1' }, { href: '/moderate#x' },
    { href: '/moderate?part=People' }, { href: 'javascript:alert(1)' }, { href: '/moderate?part=' }, { href: '/\\x?part=people' }];
  for (const back of bad) {
    const t = run({ back });
    const evt = t.click(t.close);
    assert.deepEqual(t.went, [], JSON.stringify(back));
    assert.equal(evt.prevented + evt.stopped, 0, JSON.stringify(back));
  }
});

test('the laptop bubble X, a Hazard card and no open report close as before', () => {
  for (const opts of [{ phone: false, panel: false }, { official: true }, { phone: true, panel: false, official: true }, { open: false }]) {
    const t = run({ back: BACK, ...opts });
    const evt = t.click(t.close);
    assert.deepEqual(t.went, [], JSON.stringify(opts));
    assert.equal(evt.prevented + evt.stopped, 0, JSON.stringify(opts));
  }
});

test('a click anywhere else, or on another popup close, is left alone', () => {
  const t = run({ back: BACK });
  for (const target of [t.other, t.outside, null]) {
    const evt = t.click(target);
    assert.equal(evt.prevented + evt.stopped, 0);
  }
  assert.deepEqual(t.went, []);
});

test('a click made by script on Back, like trust.js Escape, closes as before', () => {
  for (const opts of [{}, { phone: true, panel: false }]) {
    const t = run({ back: BACK, ...opts });
    const evt = t.click(t.close, false);
    assert.deepEqual(t.went, [], JSON.stringify(opts));
    assert.equal(evt.prevented + evt.stopped, 0, JSON.stringify(opts));
    // A real click, tap or Enter is trusted and still goes to the list.
    t.click(t.close, true);
    assert.deepEqual(t.went, ['/moderate?part=comments'], JSON.stringify(opts));
  }
});

test('map.js wires the rule before Leaflet: a capture click on the document, and Space keeps closing', () => {
  assert.match(mapSource, /document\.addEventListener\('click', onModListBack, true\);/);
  const keydown = between(mapSource, '  function onMapKeydown(evt) {', '\n  }\n');
  assert.doesNotMatch(keydown, /followModListBack/);
  assert.match(keydown, /if \(target\.classList\.contains\('leaflet-popup-close-button'\)\) \{\n\s+evt\.preventDefault\(\);\n\s+map\.closePopup\(\);/);
});

test('the Back to list address map.js reads is the one mod-back.js writes', () => {
  assert.match(modBackSource, /window\.PinalertModBack = Object\.freeze\(\{ word: word, href: base \+ '\?part=' \+ word \}\);/);
});
