// settings_people_test.mjs - runs the real web/static/js/settings-people.js in a
// Node sandbox and checks the people rows of the Settings page (Phase 9 plan 12,
// D-04, D-12, UI-SPEC Surface 7).
//
// Amended 2026-11-17 (quick 261117-lq0): the Following and Followers rows left
// Settings. Amended 2026-12-01 (owner, quick 261201-jle): every profile is
// public, so the switch and its tests are gone.
//
// Amended 2026-12-08 (owner: "i think the blocked page should open in like a
// new page instead of pop up", then, of the People and reports rows: "all these
// should open in a new page instead of pop ups"): Muted reports, Muted people
// and Blocked people are links to their own pages, so the script opens no list
// window and lowers no count. The tests of the window (the right kind, the
// count going down by one after an Unblock or an Unmute) moved with the lists
// to settings_list_page_test.mjs, which checks the Unblock and Unmute
// themselves. What the script keeps, and what is checked here: a Settings page
// the browser shows again from its back-forward cache is loaded again, so the
// counts are the server's, and an ordinary load does nothing.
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

// load runs the script on a page with or without the People and reports box.
// The three rows are links, as settings.html.tmpl draws them.
function load({ withRows = true } = {}) {
  const els = {};
  const sinks = [];
  const reloads = [];
  const windowListeners = {};
  const fetched = [];
  function fakeEl(tag, id) {
    const el = {
      tag,
      id,
      attrs: {},
      listeners: [],
      textContent: '',
      addEventListener(type, fn) { this.listeners.push({ type, fn }); },
      setAttribute(name, value) { this.attrs[name] = String(value); },
      getAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name) ? this.attrs[name] : null; }
    };
    for (const sink of ['innerHTML', 'outerHTML']) {
      Object.defineProperty(el, sink, { set(v) { sinks.push(sink + ' = ' + v); }, get() { return ''; } });
    }
    els[id] = el;
    return el;
  }
  if (withRows) {
    fakeEl('div', 'settings-people-wrap').setAttribute('data-username', 'asha_k');
    fakeEl('div', 'settings-people-box');
    fakeEl('a', 'settings-muted-row').setAttribute('href', '/settings/muted-reports');
    fakeEl('span', 'settings-muted-value').textContent = '2';
    fakeEl('a', 'settings-muted-people-row').setAttribute('href', '/settings/muted-people');
    fakeEl('span', 'settings-muted-people-value').textContent = '1';
    fakeEl('a', 'settings-blocked-row').setAttribute('href', '/settings/blocked');
    fakeEl('span', 'settings-blocked-value').textContent = '3';
  }
  const document = {
    getElementById: (id) => els[id] || null,
    createElement: (tag) => fakeEl(tag, ''),
    write(...args) { sinks.push('document.write ' + args.join(' ')); }
  };
  const window = {
    addEventListener(type, fn) { (windowListeners[type] = windowListeners[type] || []).push(fn); },
    location: { reload() { reloads.push('reload'); } }
  };
  const fetch = (...args) => { fetched.push(args); return Promise.reject(new Error('no fetch here')); };
  vm.runInNewContext(source, { document, window, fetch });
  const show = (persisted) => (windowListeners.pageshow || []).forEach((fn) => fn({ type: 'pageshow', persisted }));
  return { api: window.PinalertSettingsPeople, els, sinks, reloads, windowListeners, fetched, show };
}

test('the script leaves quietly on a page without the people rows', () => {
  const h = load({ withRows: false });
  assert.equal(h.api, undefined);
  assert.deepEqual(h.windowListeners, {}, 'no listener on a page without the rows');
});

test('the three rows are links the script leaves alone: no click handler, no window, no read', () => {
  const h = load();
  for (const id of ['settings-muted-row', 'settings-muted-people-row', 'settings-blocked-row']) {
    assert.equal(h.els[id].listeners.length, 0, id + ' has no handler: the browser follows the link');
  }
  assert.equal(h.api.openList, undefined);
  assert.equal(h.api.refreshCounts, undefined);
  assert.deepEqual(h.fetched, []);
});

test('Settings shown again from the back-forward cache is loaded again, once, so the counts are the server\'s', () => {
  const h = load();
  h.show(true);
  assert.deepEqual(h.reloads, ['reload']);
  // The counts are never lowered or rewritten by the script.
  assert.equal(h.els['settings-blocked-value'].textContent, '3');
  assert.equal(h.els['settings-muted-people-value'].textContent, '1');
  assert.equal(h.els['settings-muted-value'].textContent, '2');
});

test('an ordinary load of Settings is not loaded again', () => {
  const h = load();
  h.show(false);
  h.show(undefined);
  assert.deepEqual(h.reloads, []);
});

test('the script uses no markup sink', () => {
  const h = load();
  h.show(true);
  assert.deepEqual(h.sinks, []);
  for (const sink of ['innerHTML', 'outerHTML', 'insertAdjacentHTML', 'document.write']) {
    assert.ok(!source.includes(sink), 'settings-people.js names ' + sink);
  }
});

test('the script has no profile switch and sends no profile_public', () => {
  for (const gone of ['profile_public', '/api/me/visibility', 'settings-profile-switch', 'data-followers']) {
    assert.ok(!source.includes(gone), 'settings-people.js still holds ' + gone);
  }
});
