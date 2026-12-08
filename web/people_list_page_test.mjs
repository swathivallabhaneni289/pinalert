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
function load({ route, kind = 'followers', username = 'asha_k', self = false, referrer = '', online = true, dialogSupport = true, historyState = null, followers = 12, io = false } = {}) {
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
  // Amended 2026-12-01 (owner, quick 261201-ppd): the current cell is the h1
  // and the other list is a link cell; each carries the server's singular and
  // plural word for its count.
  const words = (k) => (k === 'followers' ? { one: 'Follower', many: 'Followers' } : { one: 'Following', many: 'Following' });
  const otherKind = kind === 'followers' ? 'following' : 'followers';
  const title = add('h1', 'people-page-title');
  title.setAttribute('data-word-one', words(kind).one);
  title.setAttribute('data-word-many', words(kind).many);
  add('span', 'people-page-word', { textContent: words(kind).many });
  add('span', 'people-page-count', { textContent: '12' });
  const other = add('a', 'people-page-other');
  other.setAttribute('data-word-one', words(otherKind).one);
  other.setAttribute('data-word-many', words(otherKind).many);
  other.setAttribute('href', '/u/' + username + '/' + otherKind);
  add('span', 'people-page-other-word', { textContent: words(otherKind).many });
  add('span', 'people-page-other-count', { textContent: '3' });
  add('input', 'people-page-search');
  add('button', 'people-page-search-clear', { hidden: true });
  add('p', 'people-page-error', { hidden: true });
  add('div', 'people-page-loading');
  add('ul', 'people-page-rows', { hidden: true });
  add('p', 'people-page-none', { hidden: true, textContent: 'No one matches' });
  add('p', 'people-page-others', { hidden: true });
  add('button', 'people-page-more', { hidden: true });
  add('div', 'people-page-sentinel', { hidden: true });
  add('div', 'people-page-empty', { hidden: true });
  add('h2', 'people-page-empty-title');
  add('p', 'people-page-empty-line');
  add('div', 'people-page-load-error', { hidden: true });
  add('button', 'people-page-retry');
  const live = add('div', 'notice-live');
  let confirm = null;
  if (self && kind === 'followers') {
    // Amended 2026-12-02 (owner, quick 261202-ral): the server draws Remove all
    // held (its place kept, unseen) when someone follows you, else hidden.
    add('button', 'people-page-remove-all', followers > 0
      ? { hidden: false, className: 'people-page__remove-all is-held' }
      : { hidden: true, className: 'people-page__remove-all' });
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
    location: { origin: 'https://pinalert.test', pathname: '/u/' + username + '/' + kind, href: 'https://pinalert.test/u/' + username + '/' + kind },
    // Amended 2026-12-01 (owner, quick 261201-jma review): the fake history
    // keeps one entry's state, so Back to the page can find its place again.
    history: {
      state: historyState,
      scrollRestoration: 'auto',
      back() { historyCalls.push('back'); },
      pushState(...args) { historyCalls.push('pushState ' + args.join(' ')); },
      replaceState(value, ...args) {
        historyCalls.push('replaceState');
        this.state = value;
      }
    },
    scrollY: 0,
    scrollCalls: [],
    scrollTo(x, y) { this.scrollCalls.push([x, y]); this.scrollY = y; }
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
  // Quick fix 2026-12-07: with io the page gets a fake IntersectionObserver;
  // seen(true) or seen(false) answers every target it watches now.
  const watchers = [];
  if (io) {
    window.IntersectionObserver = function (fn, options) {
      this.fn = fn;
      this.options = options;
      this.targets = [];
      watchers.push(this);
    };
    window.IntersectionObserver.prototype.observe = function (el) { this.targets.push(el); };
    window.IntersectionObserver.prototype.unobserve = function (el) { this.targets = this.targets.filter((t) => t !== el); };
  }
  const seen = (near) => {
    for (const w of watchers) {
      if (w.targets.length > 0) {
        w.fn(w.targets.map((target) => ({ target, isIntersecting: near })));
      }
    }
  };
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
  return { api: window.PinalertPeopleListPage, els, calls, sinks, state, confirm, live, tick, timers, historyCalls, navigator, window, watchers, seen };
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
  // Amended 2026-12-01 (owner, quick 261201-ppd: "A looks good but rating is
  // looking off"): the tag sits right after the name, on the name line inside
  // the text, never in a column of its own; @username is the next line.
  const text = link.querySelector('.people-page__text');
  const line = text.children[0];
  assert.equal(line.className, 'people-page__line');
  assert.deepEqual(line.children.map((c) => c.className), ['people-page__name', 'people-page__tag']);
  assert.equal(text.children[1].className, 'people-page__handle');
  assert.deepEqual(link.children.map((c) => c.className), ['people-page__disc', 'people-page__text']);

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
  // Amended 2026-12-01 (owner, quick 261201-jma review): the button is two plain
  // words, as on the profile, never a pressed toggle.
  assert.equal(following.getAttribute('aria-pressed'), null);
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
    // Amended 2026-12-08 (owner: "no need of that down line"): the title alone.
    [{ kind: 'followers', self: false }, 'No followers yet', ''],
    [{ kind: 'followers', self: true }, 'No followers yet', ''],
    [{ kind: 'following', self: false }, 'Not following anyone', ''],
    [{ kind: 'following', self: true }, 'You are not following anyone', '']
  ];
  for (const [opts, title, line] of cases) {
    const h = load({ route: okRoute(empty), ...opts });
    await flush();
    assert.equal(h.els['people-page-empty'].hidden, false);
    assert.equal(h.els['people-page-empty-title'].textContent, title);
    assert.equal(h.els['people-page-empty-line'].textContent, line);
    assert.equal(h.els['people-page-empty-line'].hidden, true);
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

// ---- Search, Show more, follow, Remove all followers and Back ------------------

const page = (names, next = '') => ({
  entries: names.map((n) => ({ username: n, name: '', reliable: true, following: false, can_follow: true, is_you: false })),
  others_count: 1,
  others_text: 'and 1 other',
  next
});

test('search waits 300ms, sends q, drops a stale answer and shows No one matches', async () => {
  const pending = {};
  const h = load({
    route: (method, address) => {
      if (!address.includes('q=')) { return { status: 200, body: page(['ravi_a', 'zed_b']) }; }
      return new Promise((resolve) => { pending[address] = resolve; });
    }
  });
  await flush();
  const box = h.els['people-page-search'];
  assert.equal(h.els['people-page-search-clear'].hidden, true);
  box.value = 'ra';
  box.fire('input');
  assert.equal(h.els['people-page-search-clear'].hidden, false, 'the clear button shows once the box holds text');
  assert.equal(h.calls.length, 1, 'nothing is sent at once');
  h.tick(300);
  assert.equal(h.calls[1].address, '/api/people/asha_k/followers?limit=30&q=ra');
  box.value = 'zz';
  box.fire('input');
  h.tick(300);
  assert.equal(h.calls[2].address, '/api/people/asha_k/followers?limit=30&q=zz');
  pending['/api/people/asha_k/followers?limit=30&q=zz']({ status: 200, body: { entries: [], others_count: 0, others_text: '', next: '' } });
  await flush();
  pending['/api/people/asha_k/followers?limit=30&q=ra']({ status: 200, body: page(['ravi_a']) });
  await flush();
  assert.equal(rowsOf(h).length, 0, 'the older answer is dropped');
  assert.equal(h.els['people-page-none'].hidden, false);
  assert.equal(h.live.textContent, 'No one matches');
  assert.equal(h.els['people-page-others'].hidden, true);
  assert.equal(h.els['people-page-more'].hidden, true);
  assert.equal(h.els['people-page-empty'].hidden, true);
  assert.deepEqual(h.historyCalls, [], 'search never touches history');
});

test('Enter searches at once and the clear button empties the box and reads the whole list', async () => {
  const h = load({ route: (m, a) => ({ status: 200, body: a.includes('q=') ? page(['ravi_a']) : page(['ravi_a', 'zed_b']) }) });
  await flush();
  const box = h.els['people-page-search'];
  box.value = 'ra';
  box.fire('input');
  const evt = box.fire('keydown', { key: 'Enter' });
  assert.equal(evt.prevented, true);
  assert.equal(h.calls[1].address, '/api/people/asha_k/followers?limit=30&q=ra');
  h.tick(300);
  assert.equal(h.calls.length, 2, 'the pause sends nothing more for the same text');
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(h.els['people-page-others'].hidden, true, 'no others line while searching');
  h.els['people-page-search-clear'].fire('click');
  assert.equal(box.value, '');
  assert.equal(h.els['people-page-search-clear'].hidden, true);
  assert.equal(h.state.active, box, 'focus goes to the box');
  assert.equal(h.calls[2].address, '/api/people/asha_k/followers?limit=30');
  await flush();
  assert.equal(rowsOf(h).length, 2);
  assert.equal(h.els['people-page-others'].hidden, false);
});

test('a 429 shows the server sentence and offline shows the offline line', async () => {
  let mode = 'ok';
  const h = load({
    route: () => {
      if (mode === 'limit') { return { status: 429, body: { error: { field: 'rate_people_read', message: 'Too many reads. Wait a minute.' } } }; }
      if (mode === 'offline') { return Promise.reject(new Error('offline')); }
      return { status: 200, body: page(['ravi_a']) };
    }
  });
  await flush();
  mode = 'limit';
  h.els['people-page-search'].value = 'ra';
  h.els['people-page-search'].fire('keydown', { key: 'Enter' });
  await flush();
  assert.equal(h.els['people-page-error'].hidden, false);
  assert.equal(h.els['people-page-error'].textContent, 'Too many reads. Wait a minute.');
  mode = 'offline';
  h.navigator.onLine = false;
  h.els['people-page-search'].value = 'rav';
  h.els['people-page-search'].fire('keydown', { key: 'Enter' });
  await flush();
  assert.equal(h.els['people-page-error'].textContent, 'You\'re offline, so this wasn\'t saved. Try again when you have a signal.');
});

test('Show more sends the cursor with q, appends and moves focus to the first new row', async () => {
  const h = load({
    route: (m, a) => {
      if (a.includes('after=')) { return { status: 200, body: page(['p3', 'p4']) }; }
      return { status: 200, body: page(['p1', 'p2'], 'c 1') };
    }
  });
  await flush();
  const more = h.els['people-page-more'];
  assert.equal(more.hidden, false);
  more.fire('click');
  assert.equal(more.disabled, true);
  assert.equal(more.getAttribute('aria-busy'), 'true');
  assert.equal(h.calls[1].address, '/api/people/asha_k/followers?limit=30&after=c%201');
  await flush();
  assert.equal(rowsOf(h).length, 4);
  assert.equal(more.disabled, false);
  assert.equal(more.hidden, true);
  assert.equal(h.state.active, partsOf(rowsOf(h)[2]).link, 'focus is on the first new row');

  const h2 = load({ route: (m, a) => ({ status: 200, body: a.includes('after=') ? page(['r2']) : page(['r1'], 'n') }) });
  await flush();
  h2.els['people-page-search'].value = 'r';
  h2.els['people-page-search'].fire('keydown', { key: 'Enter' });
  await flush();
  h2.els['people-page-more'].fire('click');
  assert.equal(h2.calls[2].address, '/api/people/asha_k/followers?limit=30&after=n&q=r');
});

// Amended 2026-12-07 (owner: "why will i even see that page could not be
// read?", then "ok"): a refused cursor reads the drawn rows again from the top
// and goes on quietly, with no line.
test('a refused cursor reads the rows again from the top, quietly', async () => {
  let restarted = false;
  const h = load({
    route: (m, a) => {
      if (a.includes('after=old')) {
        restarted = true;
        return { status: 400, body: { error: { field: 'after', message: 'That page could not be read.' } } };
      }
      if (a.includes('after=new')) { return { status: 200, body: page(['p2']) }; }
      return { status: 200, body: page(['p1'], restarted ? 'new' : 'old') };
    }
  });
  await flush();
  h.els['people-page-more'].fire('click');
  await flush();
  assert.equal(h.calls[2].address, '/api/people/asha_k/followers?limit=30');
  assert.equal(rowsOf(h).length, 2, 'the drawn row again, then the next page');
  assert.equal(h.els['people-page-error'].hidden, true, 'no line');
  assert.equal(h.els['people-page-more'].hidden, true);
});

test('a cursor refused again while starting over fails once and never loops', async () => {
  const h = load({
    route: (m, a) => (a.includes('after=')
      ? { status: 400, body: { error: { field: 'after', message: 'That page could not be read.' } } }
      : { status: 200, body: page(['p1'], 'old') })
  });
  await flush();
  h.els['people-page-more'].fire('click');
  await flush();
  assert.equal(h.calls.length, 4, 'page 1, the refused page, page 1 again, the refused page: then it stops');
  assert.equal(h.els['people-page-more'].hidden, false, 'Show more is there to try again');
  assert.equal(h.els['people-page-error'].hidden, false);
});

test('Follow flips the same button to Following and says it; unfollow mirrors it', async () => {
  const h = load({ route: (m) => (m === 'POST' ? { status: 204 } : { status: 200, body: ROWS }) });
  await flush();
  const button = partsOf(rowsOf(h)[1]).button;
  button.fire('click');
  assert.equal(button.disabled, true);
  await flush();
  assert.equal(h.calls[1].method + ' ' + h.calls[1].address, 'POST /api/people/rani_b/follow');
  assert.equal(h.calls.length, 2, 'one POST, and no count read on someone else\'s page');
  assert.equal(button.getAttribute('aria-pressed'), null, 'Amended 2026-12-01 (owner, quick 261201-jma review): no pressed toggle');
  assert.equal(button.className, 'btn people-page__action');
  assert.equal(button.querySelector('.people-page__word').textContent, 'Following');
  assert.equal(h.state.active, button);
  assert.equal(h.live.textContent, 'You followed rani_b.');
  button.fire('click');
  await flush();
  assert.equal(h.calls[2].address, '/api/people/rani_b/unfollow');
  assert.equal(button.querySelector('.people-page__word').textContent, 'Follow');
  assert.equal(button.getAttribute('aria-pressed'), null);
  assert.equal(h.live.textContent, 'You unfollowed rani_b.');
});

// Amended 2026-12-02 (owner, quick 261202-fal: "everything should be there for all
// accounts"): every account can be followed, so the button stays after an unfollow
// whatever the tag, and reads Follow again.
test('unfollowing a person who is not Reliable keeps the button, now reading Follow', async () => {
  const body = { entries: [{ username: 'old_r', name: '', reliable: false, following: true, can_follow: false, is_you: false }], others_count: 0, others_text: '', next: '' };
  const h = load({ route: (m) => (m === 'POST' ? { status: 204 } : { status: 200, body }) });
  await flush();
  const row = rowsOf(h)[0];
  const button = partsOf(row).button;
  button.fire('click');
  await flush();
  assert.equal(row.children.length, 2);
  assert.equal(partsOf(row).button, button);
  assert.equal(button.querySelector('.people-page__word').textContent, 'Follow');
  assert.equal(h.state.active, button);
  assert.equal(h.live.textContent, 'You unfollowed old_r.');
});

test('on your own page a follow change redraws the count from the server, and a 409 keeps the button', async () => {
  let refuse = false;
  const h = load({
    self: true,
    kind: 'following',
    route: (m, a) => {
      if (m === 'POST') { return refuse ? { status: 409, body: { error: { field: 'follow', message: 'You can follow up to 200 people.' } } } : { status: 204 }; }
      if (a === '/api/people/asha_k') { return { status: 200, body: { followers_count: 4, following_count: 7 } }; }
      return { status: 200, body: ROWS };
    }
  });
  await flush();
  const button = partsOf(rowsOf(h)[1]).button;
  button.fire('click');
  await flush();
  assert.equal(h.calls[2].address, '/api/people/asha_k');
  assert.equal(h.els['people-page-count'].textContent, '7');
  // Amended 2026-12-01 (owner, quick 261201-ppd): both cells are redrawn; with
  // no word in the answer each cell takes its own plural word for a count
  // other than 1.
  assert.equal(h.els['people-page-other-count'].textContent, '4');
  assert.equal(h.els['people-page-other-word'].textContent, 'Followers');
  assert.equal(h.els['people-page-word'].textContent, 'Following');
  refuse = true;
  const other = partsOf(rowsOf(h)[0]).button;
  other.fire('click');
  await flush();
  assert.equal(h.els['people-page-error'].textContent, 'You can follow up to 200 people.');
  assert.equal(other.querySelector('.people-page__word').textContent, 'Following', 'the button is left as it was');
});

// Added 2026-12-01 (owner, quick 261201-ppd: "i think you can show the number
// of people following better instead of just writing it following 1"): on
// your own Followers page, following someone back changes the Following cell,
// so both cells are redrawn with the server's own words.
test('on your own Followers page a follow redraws both cells with the server words', async () => {
  const h = load({
    self: true,
    route: (m, a) => {
      if (m === 'POST') { return { status: 204 }; }
      if (a === '/api/people/asha_k') { return { status: 200, body: { followers_count: 1, following_count: 5, followers_word: 'Follower', following_word: 'Following' } }; }
      return { status: 200, body: ROWS };
    }
  });
  await flush();
  partsOf(rowsOf(h)[1]).button.fire('click');
  await flush();
  assert.equal(h.els['people-page-count'].textContent, '1');
  assert.equal(h.els['people-page-word'].textContent, 'Follower');
  assert.equal(h.els['people-page-other-count'].textContent, '5');
  assert.equal(h.els['people-page-other-word'].textContent, 'Following');
});

test('with no word in the answer a count of 1 takes the cell\'s singular word', async () => {
  const h = load({
    self: true,
    route: (m, a) => {
      if (m === 'POST') { return { status: 204 }; }
      if (a === '/api/people/asha_k') { return { status: 200, body: { followers_count: 1, following_count: 1 } }; }
      return { status: 200, body: ROWS };
    }
  });
  await flush();
  partsOf(rowsOf(h)[1]).button.fire('click');
  await flush();
  assert.equal(h.els['people-page-word'].textContent, 'Follower');
  assert.equal(h.els['people-page-other-word'].textContent, 'Following');
});

test('Remove all followers asks first, then clears the list, the count and says it', async () => {
  let fail = false;
  const h = load({
    self: true,
    route: (m) => (m === 'POST' ? (fail ? { status: 429, body: { error: { message: 'Wait a minute.' } } } : { status: 204 }) : { status: 200, body: ROWS })
  });
  await flush();
  // Amended 2026-12-01 (owner, quick 261201-ppd): one follower reads 1
  // Follower, and after Remove all the cell reads 0 Followers, never 0 Follower.
  h.els['people-page-count'].textContent = '1';
  h.els['people-page-word'].textContent = 'Follower';
  const removeAll = h.els['people-page-remove-all'];
  assert.equal(removeAll.hidden, false);
  removeAll.fire('click');
  assert.equal(h.confirm.open, true);
  assert.equal(h.state.active, h.els['people-page-confirm-title']);
  assert.equal(h.calls.length, 1, 'nothing is sent until Remove all is pressed');
  fail = true;
  h.els['people-page-confirm-go'].fire('click');
  await flush();
  assert.equal(h.els['people-page-confirm-error'].textContent, 'Wait a minute.');
  assert.equal(h.confirm.open, true);
  fail = false;
  h.els['people-page-confirm-go'].fire('click');
  const esc = h.confirm.fire('cancel');
  assert.equal(esc.prevented, true, 'Escape does nothing while sending');
  await flush();
  assert.equal(h.calls[h.calls.length - 1].address, '/api/me/followers/remove-all');
  assert.equal(h.confirm.open, false);
  assert.equal(rowsOf(h).length, 0);
  assert.equal(h.els['people-page-empty'].hidden, false);
  assert.equal(h.state.active, h.els['people-page-empty-title']);
  assert.equal(h.els['people-page-count'].textContent, '0');
  assert.equal(h.els['people-page-word'].textContent, 'Followers');
  assert.equal(h.els['people-page-other-count'].textContent, '3', 'Remove all leaves the Following cell as it was');
  assert.equal(h.live.textContent, 'No one follows you now.');
  assert.equal(removeAll.hidden, true, 'with no followers Remove all is gone');
});

// Amended 2026-12-02 (owner, quick 261202-ral review): Remove all sits after
// the search, so it keeps its place while the list loads and while a search is
// typed (held: unseen, out of the tab order), and the search never moves. Only
// no followers drops it.
const held = (el) => String(el.className).split(' ').includes('is-held');

test('Remove all keeps its place while loading and searching and goes only with no followers', async () => {
  let failNext = false;
  const h = load({
    self: true,
    route: (m, a) => {
      if (failNext) { failNext = false; return { status: 500, body: {} }; }
      if (a.includes('q=zz')) { return { status: 200, body: { entries: [], others_count: 0, others_text: '', next: '' } }; }
      return { status: 200, body: a.includes('q=') ? page(['ravi_a']) : ROWS };
    }
  });
  const removeAll = h.els['people-page-remove-all'];
  assert.equal(removeAll.hidden, false, 'held from the server while the first page loads');
  assert.equal(held(removeAll), true);
  await flush();
  assert.equal(removeAll.hidden, false);
  assert.equal(held(removeAll), false, 'shown once the list is drawn');
  const box = h.els['people-page-search'];
  box.value = 'ra';
  box.fire('input');
  h.tick(300);
  assert.equal(removeAll.hidden, false, 'a search keeps its place');
  assert.equal(held(removeAll), true);
  await flush();
  assert.equal(rowsOf(h).length, 1);
  assert.equal(removeAll.hidden, false);
  assert.equal(held(removeAll), true, 'held while a search is shown');
  box.value = 'zz';
  box.fire('keydown', { key: 'Enter' });
  await flush();
  assert.equal(h.els['people-page-none'].hidden, false);
  assert.equal(removeAll.hidden, false);
  assert.equal(held(removeAll), true, 'held on No one matches');
  h.els['people-page-search-clear'].fire('click');
  await flush();
  assert.equal(removeAll.hidden, false);
  assert.equal(held(removeAll), false, 'shown again when the search is cleared');
  failNext = true;
  box.value = 'ra';
  box.fire('keydown', { key: 'Enter' });
  await flush();
  assert.equal(h.els['people-page-load-error'].hidden, false);
  assert.equal(removeAll.hidden, false);
  assert.equal(held(removeAll), true, 'held on the error state');
});

test('with no followers Remove all stays hidden, and an empty list drops a held one', async () => {
  const empty = { entries: [], others_count: 0, others_text: '', next: '' };
  const none = load({ self: true, followers: 0, route: okRoute(empty) });
  assert.equal(none.els['people-page-remove-all'].hidden, true);
  await flush();
  assert.equal(none.els['people-page-remove-all'].hidden, true);
  const gone = load({ self: true, route: okRoute(empty) });
  await flush();
  assert.equal(gone.els['people-page-remove-all'].hidden, true, 'the list found no one, so it goes');
  assert.equal(gone.els['people-page-empty'].hidden, false);
});

test('Back goes back in history only for an unmodified click from this profile', async () => {
  const h = load({ route: okRoute(ROWS), referrer: 'https://pinalert.test/u/asha_k' });
  await flush();
  const back = h.els['people-page-back'];
  assert.equal(back.fire('click', { button: 0 }).prevented, true);
  assert.deepEqual(h.historyCalls, ['back']);
  assert.equal(back.fire('click', { button: 0, metaKey: true }).prevented, false);
  const other = load({ route: okRoute(ROWS), referrer: 'https://elsewhere.test/u/asha_k' });
  await flush();
  assert.equal(other.els['people-page-back'].fire('click', { button: 0 }).prevented, false);
  assert.deepEqual(other.historyCalls, []);
  const fresh = load({ route: okRoute(ROWS), referrer: '' });
  await flush();
  assert.equal(fresh.els['people-page-back'].fire('click', { button: 0 }).prevented, false);
});

// ---- Review fixes (Amended 2026-12-01, owner, quick 261201-jma) ----------------
// The owner: "What if I have like 100 people that I'm following? ... I think we
// should make sure it does something which will be easy to see." A search of
// only "@" is no search, as on the server, and Back from a profile opened from
// the list finds the reader's place again.

test('a box holding only @ or spaces is no search: nothing is sent and the others line stays', async () => {
  const h = load({ route: okRoute(ROWS) });
  await flush();
  const box = h.els['people-page-search'];
  box.value = '@';
  box.fire('input');
  h.tick(300);
  box.value = '  @  ';
  box.fire('keydown', { key: 'Enter' });
  await flush();
  assert.equal(h.calls.length, 1, 'only the first read was sent');
  assert.equal(h.els['people-page-others'].hidden, false);
  assert.equal(h.els['people-page-search-clear'].hidden, false, 'the clear button follows the box text');
  box.value = ' @Ravi   K ';
  box.fire('keydown', { key: 'Enter' });
  assert.equal(h.calls[1].address, '/api/people/asha_k/followers?limit=30&q=ravi%20k', 'the text is normalised as the server does');
});

test('opening a row keeps q, the rows loaded, the person and the scroll in this history entry', async () => {
  const h = load({ route: (m, a) => ({ status: 200, body: a.includes('q=') ? page(['p1', 'p2', 'p3']) : page(['p1', 'p2', 'p3', 'p4']) }) });
  await flush();
  h.els['people-page-search'].value = 'P';
  h.els['people-page-search'].fire('keydown', { key: 'Enter' });
  await flush();
  h.window.scrollY = 640;
  const link = partsOf(rowsOf(h)[1]).link;
  const evt = link.fire('click', { button: 0 });
  assert.equal(evt.prevented, false, 'the link still opens the profile');
  assert.deepEqual(h.historyCalls, ['replaceState'], 'the entry is replaced, never pushed');
  assert.deepEqual(JSON.parse(JSON.stringify(h.window.history.state.peopleList)), { path: '/u/asha_k/followers', q: 'p', rows: 3, opened: 'p2', y: 640 });
});

test('Back to the page reads as many rows as were loaded, puts q back and focuses the opened row', async () => {
  const names = (from, n) => Array.from({ length: n }, (_, i) => 'p' + (from + i));
  const h = load({
    historyState: { other: 1, peopleList: { path: '/u/asha_k/followers', q: 'lak', rows: 72, opened: 'p65', y: 3616 } },
    route: (m, a) => {
      if (a.includes('after=c50')) { return { status: 200, body: page(names(51, 22), 'c72') }; }
      return { status: 200, body: page(names(1, 50), 'c50') };
    }
  });
  await flush();
  assert.equal(h.window.history.scrollRestoration, 'manual');
  assert.deepEqual(h.calls.map((c) => c.address), [
    '/api/people/asha_k/followers?limit=50&q=lak',
    '/api/people/asha_k/followers?limit=22&after=c50&q=lak'
  ]);
  assert.equal(h.els['people-page-search'].value, 'lak');
  assert.equal(h.els['people-page-search-clear'].hidden, false);
  assert.equal(rowsOf(h).length, 72);
  assert.equal(h.els['people-page-more'].hidden, false, 'Show more goes on from the last cursor');
  assert.deepEqual(h.window.scrollCalls, [[0, 3616]]);
  assert.equal(h.state.active, partsOf(rowsOf(h)[64]).link, 'focus is on the row that was opened');
  h.els['people-page-more'].fire('click');
  assert.equal(h.calls[2].address, '/api/people/asha_k/followers?limit=30&after=c72&q=lak');
});

test('a place saved for another page, a bad one or a failed read starts from the top', async () => {
  const other = load({ historyState: { peopleList: { path: '/u/someone/following', q: 'x', rows: 90, opened: 'p1', y: 9 } }, route: okRoute(ROWS) });
  await flush();
  assert.deepEqual(other.calls.map((c) => c.address), ['/api/people/asha_k/followers?limit=30']);
  const bad = load({ historyState: { peopleList: { path: '/u/asha_k/followers', q: 5, rows: 'many' } }, route: okRoute(ROWS) });
  await flush();
  assert.deepEqual(bad.calls.map((c) => c.address), ['/api/people/asha_k/followers?limit=30']);
  let n = 0;
  const failed = load({
    historyState: { peopleList: { path: '/u/asha_k/followers', q: '', rows: 80, opened: 'p1', y: 10 } },
    route: () => { n += 1; return n === 2 ? { status: 500, body: {} } : { status: 200, body: page(['p1'], n === 1 ? 'c' : '') }; }
  });
  await flush();
  assert.deepEqual(failed.calls.map((c) => c.address), [
    '/api/people/asha_k/followers?limit=50',
    '/api/people/asha_k/followers?limit=50&after=c'
  ]);
  assert.equal(failed.els['people-page-error'].hidden, false, 'the failed read says so and keeps what it drew');
  assert.equal(rowsOf(failed).length, 1);
  // A huge saved count is capped at 200 rows.
  const big = load({ historyState: { peopleList: { path: '/u/asha_k/followers', q: '', rows: 5000, opened: '', y: 0 } }, route: okRoute(page(['p1'], '')) });
  await flush();
  assert.deepEqual(big.calls.map((c) => c.address), ['/api/people/asha_k/followers?limit=50']);
});

// Quick fix 2026-12-07 (owner: "i wish it just all of them with no show
// more"): with an IntersectionObserver the next people load by themselves as
// the end of the list nears, Show more stays hidden, and focus does not move.
test('the end of the list reads the next people by itself, with no Show more', async () => {
  const h = load({
    io: true,
    route: (m, a) => {
      if (a.includes('after=c2')) { return { status: 200, body: page(['p5']) }; }
      if (a.includes('after=c1')) { return { status: 200, body: page(['p3', 'p4'], 'c2') }; }
      return { status: 200, body: page(['p1', 'p2'], 'c1') };
    }
  });
  await flush();
  const more = h.els['people-page-more'];
  const sentinel = h.els['people-page-sentinel'];
  assert.equal(h.watchers.length, 1);
  assert.equal(more.hidden, true, 'no Show more while the page reads by itself');
  assert.equal(sentinel.hidden, false, 'the marker is drawn while there is a next page');
  const before = h.state.active;

  h.seen(true);
  h.seen(true);
  assert.equal(h.calls.length, 2, 'one read at a time');
  assert.equal(h.calls[1].address, '/api/people/asha_k/followers?limit=30&after=c1');
  await flush();
  assert.equal(rowsOf(h).length, 4);
  assert.equal(h.state.active, before, 'focus does not move');

  h.seen(false);
  assert.equal(h.calls.length, 2, 'nothing is read while the end is far');
  h.seen(true);
  await flush();
  assert.equal(rowsOf(h).length, 5);
  assert.equal(sentinel.hidden, true, 'no marker under the whole list');
  assert.equal(more.hidden, true);
  h.seen(true);
  assert.equal(h.calls.length, 3, 'nothing more to read');
});

test('a failed read by itself shows Show more to try again, and the page then reads by itself again', async () => {
  let fail = true;
  const h = load({
    io: true,
    route: (m, a) => {
      if (a.includes('after=c1')) {
        return fail ? { status: 503, body: { error: { field: '', message: 'Try again.' } } } : { status: 200, body: page(['p3'], 'c2') };
      }
      if (a.includes('after=c2')) { return { status: 200, body: page(['p4']) }; }
      return { status: 200, body: page(['p1', 'p2'], 'c1') };
    }
  });
  await flush();
  h.seen(true);
  await flush();
  const more = h.els['people-page-more'];
  assert.equal(more.hidden, false, 'Show more is the way to try again');
  assert.equal(h.els['people-page-error'].hidden, false);
  h.seen(true);
  assert.equal(h.calls.length, 2, 'the page does not keep trying by itself');

  fail = false;
  more.fire('click');
  await flush();
  assert.equal(rowsOf(h).length, 3);
  assert.equal(more.hidden, true, 'reading by itself again');
  h.seen(true);
  await flush();
  assert.equal(rowsOf(h).length, 4);
});

test('without an IntersectionObserver Show more stays and the marker is never drawn', async () => {
  const h = load({ route: (m, a) => ({ status: 200, body: a.includes('after=') ? page(['p2']) : page(['p1'], 'c1') }) });
  await flush();
  assert.equal(h.els['people-page-more'].hidden, false);
  assert.equal(h.els['people-page-sentinel'].hidden, true);
});
