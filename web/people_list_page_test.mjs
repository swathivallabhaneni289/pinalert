// people_list_page_test.mjs - runs the real web/static/js/people-list-page.js in
// a Node sandbox and checks the Followers and Following page of quick
// 261201-jma (owner 2026-12-01: "What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see"): the first read asks for 30 rows, each row is the letter, the
// name, @username, the Reliable reporter tag and the reader's Follow or
// Following button, and no markup sink is used.
//
// Run it with: node --test web/people_list_page_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what people-list-page.js calls.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'people-list-page.js'), 'utf8');

const flush = async () => {
  for (let i = 0; i < 5; i++) {
    await new Promise((resolve) => setImmediate(resolve));
  }
};

// load builds the page as fake nodes and runs the script. route(method,
// address) answers each call with {status, body} or a promise of one.
function load({ route, kind = 'followers', username = 'asha_k', self = false, referrer = '', online = true, dialogSupport = true } = {}) {
  const sinks = [];
  const state = { active: null };
  const calls = [];
  const els = {};
  const timers = [];
  let timerSeq = 0;
  const historyCalls = [];

  function fakeEl(tag, id) {
    const el = {
      tag,
      id: id || '',
      hidden: false,
      className: '',
      attrs: {},
      children: [],
      parentNode: null,
      listeners: [],
      textContent: '',
      value: '',
      disabled: false,
      type: '',
      focused: 0,
      get firstChild() { return this.children[0] || null; },
      get nextElementSibling() {
        if (!this.parentNode) { return null; }
        const at = this.parentNode.children.indexOf(this);
        return this.parentNode.children[at + 1] || null;
      },
      addEventListener(type, fn) { this.listeners.push({ type, fn }); },
      setAttribute(name, value) { this.attrs[name] = String(value); },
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
        const parts = selector.split(',').map((s) => s.trim());
        return this.descendants().filter((d) => parts.some((p) => (p.startsWith('.')
          ? String(d.className).split(' ').includes(p.slice(1))
          : d.tag === p)));
      },
      querySelector(selector) { return this.querySelectorAll(selector)[0] || null; },
      focus() { this.focused += 1; state.active = this; },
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

  const main = add('main', 'people-page');
  main.setAttribute('data-kind', kind);
  main.setAttribute('data-username', username);
  main.setAttribute('data-self', self ? 'true' : 'false');
  const back = add('a', 'people-page-back');
  back.setAttribute('href', '/u/' + username);
  add('h1', 'people-page-title');
  add('span', 'people-page-word', { textContent: kind === 'followers' ? 'Followers' : 'Following' });
  add('span', 'people-page-count', { textContent: '12' });
  add('input', 'people-page-search');
  add('button', 'people-page-search-clear', { hidden: true });
  add('p', 'people-page-error', { hidden: true });
  add('div', 'people-page-loading');
  add('ul', 'people-page-rows', { hidden: true });
  add('p', 'people-page-none', { hidden: true, textContent: 'No one matches' });
  add('p', 'people-page-others', { hidden: true });
  add('button', 'people-page-more', { hidden: true });
  add('div', 'people-page-empty', { hidden: true });
  add('h2', 'people-page-empty-title');
  add('p', 'people-page-empty-line');
  add('div', 'people-page-load-error', { hidden: true });
  add('button', 'people-page-retry');
  const live = add('div', 'notice-live');
  let confirm = null;
  if (self && kind === 'followers') {
    add('button', 'people-page-remove-all', { hidden: true });
    confirm = add('dialog', 'people-page-confirm', { open: false });
    if (dialogSupport) {
      confirm.showModal = function () { this.open = true; this.shown = (this.shown || 0) + 1; };
      confirm.close = function () { if (this.open) { this.open = false; this.fire('close'); } };
    }
    add('h2', 'people-page-confirm-title');
    add('p', 'people-page-confirm-error', { hidden: true });
    add('button', 'people-page-confirm-cancel');
    add('button', 'people-page-confirm-go');
  }

  const document = {
    readyState: 'complete',
    referrer,
    body: fakeEl('body'),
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
    confirm() { return false; },
    location: { origin: 'https://pinalert.test', href: 'https://pinalert.test/u/' + username + '/' + kind },
    history: {
      back() { historyCalls.push('back'); },
      pushState(...args) { historyCalls.push('pushState ' + args.join(' ')); },
      replaceState(...args) { historyCalls.push('replaceState ' + args.join(' ')); }
    }
  };
  const fetch = (address, init = {}) => {
    const method = init.method || 'GET';
    calls.push({ method, address, init });
    return Promise.resolve(route(method, address)).then((answer) => ({
      status: answer.status,
      ok: answer.status >= 200 && answer.status < 300,
      json: () => (answer.body === undefined ? Promise.reject(new Error('no body')) : Promise.resolve(answer.body))
    }));
  };
  const navigator = { onLine: online };
  vm.runInNewContext(source, { document, window, fetch, navigator, Promise, encodeURIComponent, URL });

  // tick runs the timers of up to ms (the search pause), never the 10 second
  // request timeout.
  const tick = (ms = 300) => {
    const due = timers.filter((t) => t.ms <= ms);
    for (const t of due) {
      window.clearTimeout(t.id);
      t.fn();
    }
  };
  return { api: window.PinalertPeopleListPage, els, calls, sinks, state, confirm, live, tick, timers, historyCalls, navigator };
}

const ROWS = {
  entries: [
    { username: 'ravi_a', name: 'Ravi A', reliable: true, following: true, can_follow: false, is_you: false },
    { username: 'rani_b', name: 'Sita Kumari', reliable: true, following: false, can_follow: true, is_you: false },
    { username: 'jl_plain', name: '', reliable: false, following: false, can_follow: false, is_you: false },
    { username: 'asha_me', name: 'Asha', reliable: true, following: false, can_follow: false, is_you: true }
  ],
  others_count: 2,
  others_text: 'and 2 others',
  next: ''
};

const okRoute = (body) => () => ({ status: 200, body });

function rowsOf(h) {
  return h.els['people-page-rows'].children;
}

function partsOf(row) {
  const link = row.children[0];
  const button = row.children[1] || null;
  return { link, button };
}

test('the first read asks for 30 rows of this list', async () => {
  const h = load({ route: okRoute(ROWS) });
  await flush();
  assert.deepEqual(h.calls.map((c) => c.method + ' ' + c.address), ['GET /api/people/asha_k/followers?limit=30']);
  const h2 = load({ route: okRoute(ROWS), kind: 'following', username: 'a.b' });
  await flush();
  assert.equal(h2.calls[0].address, '/api/people/a.b/following?limit=30');
});

test('a row is the letter, the name, @username and the tag, and the link opens the profile', async () => {
  const h = load({ route: okRoute(ROWS) });
  await flush();
  const rows = rowsOf(h);
  assert.equal(rows.length, 4);
  assert.equal(h.els['people-page-rows'].hidden, false);
  assert.equal(h.els['people-page-loading'].hidden, true);

  const { link } = partsOf(rows[0]);
  assert.equal(link.tag, 'a');
  assert.equal(link.getAttribute('href'), '/u/ravi_a');
  const disc = link.querySelector('.people-page__disc');
  assert.equal(disc.textContent, 'R');
  assert.equal(disc.getAttribute('aria-hidden'), 'true');
  assert.equal(link.querySelector('.people-page__name').textContent, 'Ravi A');
  assert.equal(link.querySelector('.people-page__handle').textContent, '@ravi_a');
  assert.equal(link.querySelector('.people-page__tag').textContent, 'Reliable reporter');

  // The name falls back to the username, and a person who is not Reliable has no tag.
  const plain = partsOf(rows[2]).link;
  assert.equal(plain.querySelector('.people-page__name').textContent, 'jl_plain');
  assert.equal(plain.querySelector('.people-page__tag'), null);

  // Rows are in the server's order.
  assert.deepEqual(rows.map((r) => partsOf(r).link.getAttribute('href')), ['/u/ravi_a', '/u/rani_b', '/u/jl_plain', '/u/asha_me']);
});

test('the button is Following for a person you follow, Follow for one you may follow, and none otherwise', async () => {
  const h = load({ route: okRoute(ROWS) });
  await flush();
  const rows = rowsOf(h);

  const following = partsOf(rows[0]).button;
  assert.equal(following.tag, 'button');
  assert.equal(following.type, 'button');
  assert.equal(following.className, 'btn people-page__action');
  assert.equal(following.getAttribute('aria-pressed'), 'true');
  assert.equal(following.querySelector('.people-page__word').textContent, 'Following');
  assert.equal(following.querySelector('.visually-hidden').textContent, ' ravi_a');

  const follow = partsOf(rows[1]).button;
  assert.equal(follow.className, 'btn btn--primary people-page__action');
  assert.equal(follow.getAttribute('aria-pressed'), null);
  assert.equal(follow.querySelector('.people-page__word').textContent, 'Follow');

  assert.equal(partsOf(rows[2]).button, null, 'no button for a person you may not follow');
  assert.equal(partsOf(rows[3]).button, null, 'no button on your own row');
  // The link never holds the button.
  for (const row of rows) {
    assert.equal(partsOf(row).link.querySelector('button'), null);
  }
});

test('the others line is plain text and never focusable', async () => {
  const h = load({ route: okRoute(ROWS) });
  await flush();
  const others = h.els['people-page-others'];
  assert.equal(others.hidden, false);
  assert.equal(others.textContent, 'and 2 others');
  assert.equal(others.getAttribute('tabindex'), null);
  assert.equal(others.listeners.length, 0);
});

test('an empty list shows the words of the list', async () => {
  const empty = { entries: [], others_count: 0, others_text: '', next: '' };
  const cases = [
    [{ kind: 'followers', self: false }, 'No followers yet', 'Nobody follows asha_k yet.'],
    [{ kind: 'followers', self: true }, 'No followers yet', 'People who follow you will show here.'],
    [{ kind: 'following', self: false }, 'Not following anyone', 'asha_k does not follow anyone yet.'],
    [{ kind: 'following', self: true }, 'You are not following anyone', 'People you follow show here.']
  ];
  for (const [opts, title, line] of cases) {
    const h = load({ route: okRoute(empty), ...opts });
    await flush();
    assert.equal(h.els['people-page-empty'].hidden, false);
    assert.equal(h.els['people-page-empty-title'].textContent, title);
    assert.equal(h.els['people-page-empty-line'].textContent, line);
    assert.equal(h.els['people-page-rows'].hidden, true);
    assert.equal(h.els['people-page-none'].hidden, true);
  }
});

test('a failed first read shows the error state and Try again reads again', async () => {
  let fail = true;
  const h = load({ route: () => (fail ? { status: 500, body: {} } : { status: 200, body: ROWS }) });
  await flush();
  assert.equal(h.els['people-page-load-error'].hidden, false);
  assert.equal(h.els['people-page-rows'].hidden, true);
  fail = false;
  h.els['people-page-retry'].fire('click');
  await flush();
  assert.equal(h.els['people-page-load-error'].hidden, true);
  assert.equal(rowsOf(h).length, 4);
});

test('a hostile name is drawn as text and the address is encoded', async () => {
  const h = load({ route: okRoute({ entries: [{ username: 'x<b>', name: '<img src=x onerror=alert(1)>', reliable: false }], others_count: 0, others_text: '', next: '' }) });
  await flush();
  const link = partsOf(rowsOf(h)[0]).link;
  assert.equal(link.getAttribute('href'), '/u/x%3Cb%3E');
  assert.equal(link.querySelector('.people-page__name').textContent, '<img src=x onerror=alert(1)>');
  assert.deepEqual(h.sinks, []);
});

test('the script uses no markup sink', () => {
  for (const sink of ['innerHTML', 'outerHTML', 'insertAdjacentHTML', 'document.write']) {
    assert.equal(source.includes(sink), false, 'people-list-page.js uses ' + sink);
  }
});
