// settings_list_page_test.mjs - runs the real web/static/js/settings-list-page.js
// in a Node sandbox and checks the Muted reports, Muted people and Blocked
// people pages of Settings. The owner, 2026-12-08: "i think the blocked page
// should open in like a new page instead of pop up", then, of the People and
// reports rows: "all these should open in a new page instead of pop ups".
//
// The tests of the windows these lists came from moved here with them, kept to
// the same behaviour and words: the Muted people and Blocked people tests of
// people_list_test.mjs (Phase 9 plans 11 and 20, 09-REVIEW IN-B01 and IN-B03)
// and the Muted reports tests of settings_alerts_test.mjs (Phase 3.2 plan 12).
// What a page cannot have is gone: the window's title, X, Escape and page
// lock, and the Settings count it lowered (Settings reads its counts again,
// settings_people_test.mjs).
//
// Run it with: node --test web/settings_list_page_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what settings-list-page.js calls.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'settings-list-page.js'), 'utf8');

const flush = async () => {
  for (let i = 0; i < 6; i++) {
    await new Promise((resolve) => setImmediate(resolve));
  }
};

// load builds the page of one kind as fake nodes and runs the script.
// route(method, address) answers each call with {status, body, headers} or a
// promise of one.
function load({ kind = 'blocked', route, online = true, withPage = true } = {}) {
  const sinks = [];
  const state = { active: null };
  const calls = [];
  const els = {};
  const timers = [];
  let timerSeq = 0;

  function fakeEl(tag, id) {
    const el = {
      tag,
      tagName: tag.toUpperCase(),
      id: id || '',
      hidden: false,
      className: '',
      attrs: {},
      children: [],
      parentNode: null,
      listeners: [],
      own: '',
      disabled: false,
      type: '',
      get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); },
      set textContent(v) {
        this.children.forEach((c) => { c.parentNode = null; });
        this.children = [];
        this.own = String(v);
      },
      get firstChild() { return this.children[0] || null; },
      get nextElementSibling() {
        if (!this.parentNode) { return null; }
        const at = this.parentNode.children.indexOf(this);
        return this.parentNode.children[at + 1] || null;
      },
      addEventListener(type, fn) { this.listeners.push({ type, fn }); },
      setAttribute(name, value) {
        this.attrs[name] = String(value);
        if (name === 'id') { this.id = String(value); }
      },
      getAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name) ? this.attrs[name] : null; },
      removeAttribute(name) { delete this.attrs[name]; },
      appendChild(node) { node.parentNode = this; this.children.push(node); return node; },
      removeChild(node) { this.children = this.children.filter((c) => c !== node); node.parentNode = null; return node; },
      descendants() {
        const out = [];
        for (const c of this.children) { out.push(c, ...c.descendants()); }
        return out;
      },
      contains(node) { return node === this || this.descendants().includes(node); },
      querySelectorAll(selector) {
        return this.descendants().filter((d) => (selector.startsWith('.')
          ? String(d.className).split(' ').includes(selector.slice(1))
          : d.tag === selector));
      },
      querySelector(selector) { return this.querySelectorAll(selector)[0] || null; },
      focus() { state.active = this; },
      fire(type, e = {}) {
        const evt = { prevented: false, preventDefault() { this.prevented = true; }, target: this, ...e };
        this.listeners.filter((l) => l.type === type).forEach((l) => l.fn(evt));
        return evt;
      }
    };
    for (const sink of ['innerHTML', 'outerHTML']) {
      Object.defineProperty(el, sink, { set(v) { sinks.push(sink + ' = ' + v); }, get() { return ''; } });
    }
    el.insertAdjacentHTML = (...args) => { sinks.push('insertAdjacentHTML ' + args.join(' ')); };
    return el;
  }

  function add(tag, id, extra = {}) {
    const el = fakeEl(tag, id);
    Object.assign(el, extra);
    els[id] = el;
    return el;
  }

  // The markup of settings_list_page.html.tmpl, as the ids settings-list-page.js
  // reads. The words of the empty and error states are the server's.
  const WORDS = {
    blocked: ['No blocked people', 'People you block show here, with a way to unblock them.', 'Couldn\'t load this list'],
    'muted-people': ['No muted people', 'People you mute show here, with a way to unmute them.', 'Couldn\'t load this list'],
    'muted-reports': ['No muted reports', 'Reports you mute show here, with a way to turn them back on.', 'Couldn\'t load muted reports']
  };
  if (withPage) {
    const main = add('main', 'settings-list');
    main.setAttribute('data-kind', kind);
    add('p', 'settings-list-error', { hidden: true });
    add('div', 'settings-list-loading');
    add('ul', 'settings-list-rows', { hidden: true });
    const empty = add('div', 'settings-list-empty', { hidden: true });
    const words = WORDS[kind] || WORDS.blocked;
    empty.appendChild(add('h2', 'settings-list-empty-title', { own: words[0] }));
    empty.appendChild(fakeEl('p')).own = words[1];
    const failed = add('div', 'settings-list-load-error', { hidden: true });
    failed.appendChild(fakeEl('h2')).own = words[2];
    failed.appendChild(add('button', 'settings-list-retry', { own: 'Try again' }));
  }
  add('div', 'notice-live');

  const document = {
    readyState: 'complete',
    getElementById: (id) => els[id] || null,
    createElement: (tag) => fakeEl(tag),
    addEventListener() {},
    write(...args) { sinks.push('document.write ' + args.join(' ')); },
    get activeElement() { return state.active; }
  };
  const window = {
    setTimeout: (fn, ms) => { timerSeq += 1; timers.push({ id: timerSeq, fn, ms }); return timerSeq; },
    clearTimeout(id) {
      const at = timers.findIndex((t) => t.id === id);
      if (at >= 0) { timers.splice(at, 1); }
    },
    location: { assign(target) { calls.push({ method: 'NAVIGATE', address: target }); } }
  };
  const fetch = (address, init = {}) => {
    const method = init.method || 'GET';
    calls.push({ method, address, init });
    return Promise.resolve(route(method, address)).then((answer) => ({
      status: answer.status,
      ok: answer.status >= 200 && answer.status < 300,
      headers: { get: (name) => (answer.headers && Object.prototype.hasOwnProperty.call(answer.headers, name) ? answer.headers[name] : null) },
      json: () => (answer.body === undefined ? Promise.reject(new Error('no body')) : Promise.resolve(answer.body))
    }));
  };
  const navigator = { onLine: online };
  vm.runInNewContext(source, { document, window, fetch, navigator, Promise, encodeURIComponent, AbortController });

  // expire runs the request time limit of every call still waiting.
  const expire = () => {
    for (const t of timers.splice(0)) { t.fn(); }
  };
  return { api: window.PinalertSettingsListPage, els, calls, sinks, state, navigator, expire };
}

const rowsOf = (h) => h.els['settings-list-rows'].children;
const live = (h) => h.els['notice-live'].textContent;
const PEOPLE = { entries: [{ username: 'first_x' }, { username: 'second_y' }] };
const OFFLINE = 'You\'re offline, so this wasn\'t saved. Try again when you have a signal.';

// ---- Every kind ---------------------------------------------------------------

test('each kind reads its own list once, with the session cookie, showing the loading rows first', async () => {
  for (const [kind, address] of [['blocked', '/api/me/blocked'], ['muted-people', '/api/me/muted-people'], ['muted-reports', '/api/me/muted-reports']]) {
    let answer = null;
    const h = load({ kind, route: () => new Promise((resolve) => { answer = resolve; }) });
    assert.equal(h.calls.length, 1, kind);
    assert.equal(h.calls[0].method, 'GET');
    assert.equal(h.calls[0].address, address);
    assert.equal(h.calls[0].init.credentials, 'same-origin');
    assert.equal(h.els['settings-list-loading'].hidden, false, kind + ': loading rows while it reads');
    assert.equal(h.els['settings-list-rows'].hidden, true);
    answer({ status: 200, body: kind === 'muted-reports' ? { reports: [] } : { entries: [] } });
    await flush();
    assert.equal(h.els['settings-list-loading'].hidden, true);
  }
});

test('a page without the list, or with a kind it does not know, reads nothing', () => {
  const none = load({ withPage: false, route: () => ({ status: 200, body: PEOPLE }) });
  assert.equal(none.calls.length, 0);
  const odd = load({ kind: 'followers', route: () => ({ status: 200, body: PEOPLE }) });
  assert.equal(odd.calls.length, 0);
});

test('each kind shows its empty state with the server\'s words when the list is empty', async () => {
  for (const [kind, title] of [['blocked', 'No blocked people'], ['muted-people', 'No muted people'], ['muted-reports', 'No muted reports']]) {
    const h = load({ kind, route: () => ({ status: 200, body: kind === 'muted-reports' ? { reports: [] } : { entries: [] } }) });
    await flush();
    assert.equal(h.els['settings-list-empty'].hidden, false, kind);
    assert.equal(h.els['settings-list-rows'].hidden, true);
    assert.equal(h.els['settings-list-load-error'].hidden, true);
    assert.equal(h.els['settings-list-empty-title'].textContent, title);
  }
  const b = load({ kind: 'blocked', route: () => ({ status: 200, body: { entries: [] } }) });
  await flush();
  assert.ok(b.els['settings-list-empty'].textContent.includes('People you block show here, with a way to unblock them.'));
});

test('a failed read shows the error state and Try again reads again', async () => {
  for (const kind of ['blocked', 'muted-people', 'muted-reports']) {
    let fail = true;
    const ok = kind === 'muted-reports' ? { reports: [{ report_id: 4, available: true, text: 'Water', category: 'Flood', severity: 'Low' }] } : PEOPLE;
    const h = load({ kind, route: () => (fail ? { status: 500, body: {} } : { status: 200, body: ok }) });
    await flush();
    assert.equal(h.els['settings-list-load-error'].hidden, false, kind);
    assert.equal(h.els['settings-list-loading'].hidden, true);
    assert.equal(h.els['settings-list-rows'].hidden, true);
    fail = false;
    h.els['settings-list-retry'].fire('click');
    await flush();
    assert.equal(h.calls.length, 2);
    assert.equal(h.els['settings-list-load-error'].hidden, true);
    assert.ok(rowsOf(h).length >= 1);
  }
});

test('a read that never answers still ends in the error state', async () => {
  const h = load({ kind: 'blocked', route: () => new Promise(() => {}) });
  h.expire();
  await flush();
  assert.equal(h.els['settings-list-load-error'].hidden, false);
  assert.equal(h.els['settings-list-loading'].hidden, true);
});

test('no markup sink is used and every word reaches the page as text', async () => {
  const p = load({ kind: 'blocked', route: (m) => (m === 'GET' ? { status: 200, body: { entries: [{ username: '<img src=x>' }] } } : { status: 204 }) });
  await flush();
  assert.ok(rowsOf(p)[0].textContent.includes('<img src=x>'));
  rowsOf(p)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(p.calls[1].address, '/api/people/%3Cimg%20src%3Dx%3E/unblock');
  const r = load({ kind: 'muted-reports', route: () => ({ status: 200, body: { reports: [{ report_id: 5, available: true, text: '<img src=x onerror=alert(1)>', category: '<b>Flood</b>', severity: 'Low' }] } }) });
  await flush();
  assert.ok(rowsOf(r)[0].textContent.includes('<img src=x onerror=alert(1)>'));
  assert.ok(rowsOf(r)[0].textContent.includes('<b>Flood</b> · Low'));
  assert.deepEqual(p.sinks, []);
  assert.deepEqual(r.sinks, []);
  assert.equal(/\.(innerHTML|outerHTML)\s*=|insertAdjacentHTML|document\.write/.test(source), false);
});

// ---- Blocked people and Muted people (from people_list_test.mjs) ----------------

test('a blocked row has no link; Unblock posts once, removes the row and moves focus', async () => {
  const h = load({ kind: 'blocked', route: (method) => (method === 'GET' ? { status: 200, body: PEOPLE } : { status: 204 }) });
  await flush();
  const rows = rowsOf(h);
  assert.equal(rows.length, 2);
  assert.equal(rows[0].querySelectorAll('a').length, 0, 'a blocked row holds no link');
  assert.equal(rows[0].getAttribute('data-username'), 'first_x');
  assert.equal(rows[0].querySelector('.people-page__name').textContent, 'first_x', 'the username is shown');
  assert.equal(rows[0].querySelector('.people-page__disc').textContent, 'F');
  assert.equal(rows[0].querySelector('.people-page__disc').getAttribute('aria-hidden'), 'true');
  const button = rows[0].querySelector('button');
  assert.equal(button.textContent, 'Unblock');
  assert.equal(button.className, 'btn people-page__action', 'an outlined button, not a primary one');
  assert.equal(button.type, 'button');
  button.fire('click');
  button.fire('click');
  await flush();
  const posts = h.calls.filter((c) => c.method === 'POST');
  assert.equal(posts.length, 1, 'one tap sends one call');
  assert.equal(posts[0].address, '/api/people/first_x/unblock');
  assert.equal(posts[0].init.credentials, 'same-origin');
  assert.equal(rowsOf(h).length, 1);
  assert.equal(live(h), 'first_x is unblocked.');
  assert.equal(h.state.active, rowsOf(h)[0].querySelector('button'), 'focus moves to the next row button');

  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.els['settings-list-empty'].hidden, false);
  assert.equal(h.els['settings-list-rows'].hidden, true);
  assert.equal(h.state.active, h.els['settings-list-empty-title'], 'focus moves to the empty heading');
  assert.equal(h.els['settings-list-empty-title'].textContent, 'No blocked people');
});

test('Unblock on the last row moves focus to the row before it', async () => {
  const h = load({ kind: 'blocked', route: (method) => (method === 'GET' ? { status: 200, body: PEOPLE } : { status: 204 }) });
  await flush();
  rowsOf(h)[1].querySelector('button').fire('click');
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(h.state.active, rowsOf(h)[0].querySelector('button'));
});

test('a refused Unblock keeps the row and shows the sentence', async () => {
  const h = load({ kind: 'blocked', route: (method) => (method === 'GET' ? { status: 200, body: { entries: [{ username: 'first_x' }] } } : { status: 500, body: {} }) });
  await flush();
  const button = rowsOf(h)[0].querySelector('button');
  button.fire('click');
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(h.els['settings-list-error'].hidden, false);
  assert.equal(h.els['settings-list-error'].textContent, 'Couldn\'t unblock. Try again.');
  assert.equal(button.disabled, false, 'the button is given back');
  assert.equal(live(h), '', 'no status line on a failure');
});

// 2026-10-30 (09-REVIEW IN-B01): the server's 429 or 409 sentence and the
// offline line are shown here as on the profile page.
test('a 429 on Unblock shows the server sentence and a dropped signal shows the offline line', async () => {
  const wait = 'You are doing that too fast. Try again in a minute.';
  const a = load({
    kind: 'blocked',
    route: (method) => (method === 'GET'
      ? { status: 200, body: { entries: [{ username: 'first_x' }] } }
      : { status: 429, body: { error: { field: 'people', message: wait } } })
  });
  await flush();
  rowsOf(a)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(a.els['settings-list-error'].textContent, wait);
  assert.equal(rowsOf(a).length, 1);

  let h = null;
  h = load({
    kind: 'blocked',
    route: (method) => {
      if (method === 'GET') { return { status: 200, body: { entries: [{ username: 'first_x' }] } }; }
      h.navigator.onLine = false;
      return Promise.reject(new Error('network down'));
    }
  });
  await flush();
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.els['settings-list-error'].textContent, OFFLINE);
});

test('offline before the tap, Unblock sends nothing and shows the offline line', async () => {
  const h = load({ kind: 'blocked', route: () => ({ status: 200, body: { entries: [{ username: 'first_x' }] } }) });
  await flush();
  h.navigator.onLine = false;
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.calls.length, 1, 'only the list read');
  assert.equal(h.els['settings-list-error'].textContent, OFFLINE);
  assert.equal(rowsOf(h).length, 1);
});

test('the muted kind reads /api/me/muted-people and draws plain rows with an outlined Unmute', async () => {
  const h = load({ kind: 'muted-people', route: (method) => (method === 'GET' ? { status: 200, body: PEOPLE } : { status: 204 }) });
  await flush();
  assert.equal(h.calls[0].address, '/api/me/muted-people');
  const rows = rowsOf(h);
  assert.equal(rows.length, 2);
  assert.equal(rows[0].querySelectorAll('a').length, 0, 'a muted row holds no link');
  assert.equal(rows[0].querySelector('.people-page__name').textContent, 'first_x', 'the username is shown');
  const button = rows[0].querySelector('button');
  assert.equal(button.textContent, 'Unmute');
  assert.equal(button.className, 'btn people-page__action', 'an outlined button, not a primary one');
});

test('Unmute posts once, removes the row, says the sentence and moves focus', async () => {
  const h = load({ kind: 'muted-people', route: (method) => (method === 'GET' ? { status: 200, body: PEOPLE } : { status: 204 }) });
  await flush();
  const button = rowsOf(h)[0].querySelector('button');
  button.fire('click');
  button.fire('click');
  await flush();
  const posts = h.calls.filter((c) => c.method === 'POST');
  assert.equal(posts.length, 1, 'one tap sends one call');
  assert.equal(posts[0].address, '/api/people/first_x/unmute');
  assert.equal(rowsOf(h).length, 1);
  assert.equal(live(h), 'first_x is unmuted.');
  assert.equal(h.state.active, rowsOf(h)[0].querySelector('button'), 'focus moves to the next row button');

  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.els['settings-list-empty'].hidden, false);
  assert.equal(h.state.active, h.els['settings-list-empty-title'], 'focus moves to the empty heading');
  assert.equal(h.els['settings-list-empty-title'].textContent, 'No muted people');
});

test('a refused Unmute keeps the row and shows Couldn\'t unmute. Try again. above the list', async () => {
  const h = load({ kind: 'muted-people', route: (method) => (method === 'GET' ? { status: 200, body: { entries: [{ username: 'first_x' }] } } : { status: 500, body: {} }) });
  await flush();
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(h.els['settings-list-error'].hidden, false);
  assert.equal(h.els['settings-list-error'].textContent, 'Couldn\'t unmute. Try again.');
  assert.equal(live(h), '', 'no status line on a failure');
});

// 2026-10-30 (09-REVIEW IN-B03): a 204 whose Pinalert-Changed header is 0 means
// nothing was undone (the person renamed since the list was read). The row is not
// removed with an untrue sentence; the list is read again and a calm line shows.
// Without the header (an older server) the row still goes.
for (const [kind, action, said] of [['muted-people', 'unmute', 'is unmuted.'], ['blocked', 'unblock', 'is unblocked.']]) {
  test('a ' + action + ' that changed nothing reads the list again and says no success (' + kind + ')', async () => {
    let reads = 0;
    const h = load({
      kind,
      route: (method) => {
        if (method === 'GET') {
          reads += 1;
          return { status: 200, body: { entries: [{ username: 'old_name' }, { username: 'second_y' }] } };
        }
        return { status: 204, headers: { 'Pinalert-Changed': '0' } };
      }
    });
    await flush();
    assert.equal(reads, 1);
    rowsOf(h)[0].querySelector('button').fire('click');
    await flush();
    assert.equal(reads, 2, 'the list was read again');
    assert.equal(rowsOf(h).length, 2, 'the row was not removed on a guess');
    assert.notEqual(live(h), 'old_name ' + said);
    assert.equal(live(h), '');
    assert.equal(h.els['settings-list-error'].hidden, false);
    assert.equal(h.els['settings-list-error'].textContent, 'That person is no longer listed under that name. The list is up to date now.');
    assert.equal(h.state.active, rowsOf(h)[0].querySelector('button'));
  });

  test('a ' + action + ' with Pinalert-Changed 1 or no header removes the row as before (' + kind + ')', async () => {
    for (const headers of [{ 'Pinalert-Changed': '1' }, undefined]) {
      const h = load({ kind, route: (method) => (method === 'GET' ? { status: 200, body: PEOPLE } : { status: 204, headers }) });
      await flush();
      rowsOf(h)[0].querySelector('button').fire('click');
      await flush();
      assert.equal(rowsOf(h).length, 1);
      assert.equal(live(h), 'first_x ' + said);
    }
  });
}

test('an entry without a username is never drawn', async () => {
  const h = load({ kind: 'blocked', route: () => ({ status: 200, body: { entries: [{ username: '' }, {}, null, { username: 'ok_z' }] } }) });
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(rowsOf(h)[0].getAttribute('data-username'), 'ok_z');
});

// ---- Muted reports (from settings_alerts_test.mjs) -------------------------------

const REPORTS = [
  { report_id: 17, available: true, text: 'Water over the bridge', category: 'Flood', severity: 'Critical', severity_level: 'critical' },
  { report_id: 18, available: false, text: '', category: '', severity: '', severity_level: '' },
  { report_id: 19, available: true, text: 'Road open again', category: 'Road', severity: 'Low', severity_level: 'low' }
];

const mutedRoute = (reports, post = () => ({ status: 204 })) => (method, address) => (method === 'GET' ? { status: 200, body: { reports } } : post(address));

test('each muted report is one row with its words and an Unmute this report button', async () => {
  const h = load({ kind: 'muted-reports', route: mutedRoute(REPORTS) });
  await flush();
  assert.equal(h.els['settings-list-loading'].hidden, true);
  assert.equal(h.els['settings-list-rows'].hidden, false);
  assert.equal(h.els['settings-list-empty'].hidden, true);
  assert.equal(rowsOf(h).length, 3);

  const first = rowsOf(h)[0].textContent;
  assert.ok(first.includes('Water over the bridge'));
  assert.ok(first.includes('Flood · Critical'));
  assert.ok(first.includes('Unmute this report'));
  const gone = rowsOf(h)[1].textContent;
  assert.ok(gone.includes('This report is no longer available'));
  assert.ok(!gone.includes('·'));
  assert.ok(gone.includes('Unmute this report'));

  for (const li of rowsOf(h)) {
    assert.equal(li.className, 'muted-row');
    const button = li.querySelector('button');
    assert.equal(button.textContent, 'Unmute this report');
    assert.equal(button.className, 'btn');
    const target = button.getAttribute('aria-describedby');
    const described = li.descendants().find((d) => d.id === target);
    assert.ok(target && described, 'aria-describedby points at the row\'s text block');
    assert.equal(described.className, 'muted-row__text');
  }
});

test('a muted list answer without a reports list shows the error state', async () => {
  const h = load({ kind: 'muted-reports', route: () => ({ status: 200, body: { entries: [] } }) });
  await flush();
  assert.equal(h.els['settings-list-load-error'].hidden, false);
  assert.ok(h.els['settings-list-load-error'].textContent.includes('Couldn\'t load muted reports'));
});

test('a report id that is not digits is never listed or requested', async () => {
  const h = load({
    kind: 'muted-reports',
    route: mutedRoute([
      { report_id: '../x', available: true, text: 'Bad', category: 'Flood', severity: 'Low', severity_level: 'low' },
      { report_id: 0, available: true, text: 'Zero', category: 'Flood', severity: 'Low', severity_level: 'low' },
      { report_id: 42, available: true, text: 'Good', category: 'Flood', severity: 'Low', severity_level: 'low' }
    ])
  });
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.ok(rowsOf(h)[0].textContent.includes('Good'));
});

test('Unmute this report posts, removes the row, moves focus and says so', async () => {
  const h = load({ kind: 'muted-reports', route: mutedRoute(REPORTS) });
  await flush();
  const nextButton = rowsOf(h)[1].querySelector('button');
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.calls.length, 2);
  assert.equal(h.calls[1].address, '/api/reports/17/unmute');
  assert.equal(h.calls[1].method, 'POST');
  assert.equal(h.calls[1].init.credentials, 'same-origin');
  assert.equal(rowsOf(h).length, 2);
  assert.ok(!h.els['settings-list-rows'].textContent.includes('Water over the bridge'));
  assert.equal(h.state.active, nextButton);
  assert.equal(live(h), 'Updates are on again for that report.');
});

test('clearing the last mute shows the empty state and focuses its heading', async () => {
  const h = load({ kind: 'muted-reports', route: mutedRoute([REPORTS[0]]) });
  await flush();
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(h.els['settings-list-empty'].hidden, false);
  assert.equal(h.els['settings-list-rows'].hidden, true);
  assert.equal(h.state.active, h.els['settings-list-empty-title']);
  assert.equal(h.els['settings-list-empty-title'].textContent, 'No muted reports');
});

test('a failed Unmute this report keeps the row and says so under it', async () => {
  let fail = true;
  const h = load({ kind: 'muted-reports', route: mutedRoute(REPORTS, () => (fail ? { status: 500, body: {} } : { status: 204 })) });
  await flush();
  const button = rowsOf(h)[0].querySelector('button');
  button.fire('click');
  assert.equal(button.disabled, true, 'busy while it is sent');
  button.fire('click');
  await flush();
  assert.equal(h.calls.length, 2, 'a second tap while busy sends nothing');
  assert.equal(rowsOf(h).length, 3);
  assert.ok(rowsOf(h)[0].textContent.includes('Couldn\'t turn updates back on. Try again.'));
  assert.equal(button.disabled, false);
  assert.equal(h.els['settings-list-error'].hidden, true, 'the line is under the row, not above the list');
  // A second try is allowed, and a success clears the row.
  fail = false;
  button.fire('click');
  await flush();
  assert.equal(h.calls.length, 3);
  assert.equal(rowsOf(h).length, 2);
});

test('a network failure on Unmute this report says the same under the row', async () => {
  const h = load({ kind: 'muted-reports', route: mutedRoute(REPORTS, () => Promise.reject(new Error('down'))) });
  await flush();
  rowsOf(h)[0].querySelector('button').fire('click');
  await flush();
  assert.equal(rowsOf(h).length, 3);
  assert.ok(rowsOf(h)[0].textContent.includes('Couldn\'t turn updates back on. Try again.'));
});
