// votes_stars_test.mjs - runs the real web/static/js/votes.js and the real
// web/static/js/stars.js in a Node sandbox and checks the skippable star box
// that follows "Yes, mark resolved" (Phase 9 plan 17, D-02, UI-SPEC 3b, V18):
//
//   - the box exists only when the server's resolve answer carries rate_prompt,
//     and only when the star script is on the page;
//   - it is one div.rate-box inside the card's actions group, right after the vote
//     block and before the Share button, never a sibling in the popup wrapper
//     (review M6), so it moves with the card into the laptop panel and the phone
//     detail pane and sits above the timeline (card.page);
//   - Skip removes it, sends nothing, and keeps it away for that report;
//   - a tap saves through the shared control and the box collapses to the line
//     "You rated {username} 4 stars.";
//   - an Undo of the resolve, in the card or in the toast, removes it;
//   - a report the resolve closed (its popup gone after the refetch) gets none;
//   - the box mounts at once (Amended 2026-11-03 by quick 261103-jal: the first
//     post or vote pop-up it used to wait for was removed);
//   - every string goes in by textContent.
//
// Run it with: node --test web/votes_stars_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.
// The fakes cover only what the two scripts call: a small element model with a
// class list, a class selector, closest, contains and a connected check.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const read = (name) => fs.readFileSync(path.join(here, 'static', 'js', name), 'utf8');
const votesSource = read('votes.js');
const starsSource = read('stars.js');
const mapSource = read('map.js');

const NAME = 'star box: ';
const REPORT = 41;
const settle = async () => { for (let i = 0; i < 12; i += 1) { await new Promise((r) => setImmediate(r)); } };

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
    this.dataset = {};
    this.hidden = false;
    this.disabled = false;
    this.type = '';
    this.id = '';
  }
  get classList() {
    const el = this;
    const names = () => (el.className ? el.className.split(/\s+/).filter(Boolean) : []);
    return {
      add: (c) => { if (!names().includes(c)) { el.className = names().concat(c).join(' '); } },
      remove: (c) => { el.className = names().filter((n) => n !== c).join(' '); },
      contains: (c) => names().includes(c),
      toggle(c, force) {
        const on = force === undefined ? !names().includes(c) : !!force;
        if (on) { this.add(c); } else { this.remove(c); }
        return on;
      }
    };
  }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) {
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
    this.own = String(v);
  }
  // No markup sink: the scripts must never use these.
  set innerHTML(v) { throw new Error('innerHTML was used: ' + v); }
  get innerHTML() { throw new Error('innerHTML was read'); }
  set outerHTML(v) { throw new Error('outerHTML was used: ' + v); }
  insertAdjacentHTML() { throw new Error('insertAdjacentHTML was used'); }
  get isConnected() {
    for (let n = this; n; n = n.parentNode) { if (n === this.doc.body) { return true; } }
    return false;
  }
  setAttribute(n, v) { this.attrs[n] = String(v); }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  removeAttribute(n) { delete this.attrs[n]; }
  detach(node) { if (node.parentNode) { node.parentNode.removeChild(node); } }
  appendChild(node) { this.detach(node); this.children.push(node); node.parentNode = this; return node; }
  insertBefore(node, ref) {
    this.detach(node);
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
  get nextSibling() {
    if (!this.parentNode) { return null; }
    const sibs = this.parentNode.children;
    return sibs[sibs.indexOf(this) + 1] || null;
  }
  get previousSibling() {
    if (!this.parentNode) { return null; }
    const sibs = this.parentNode.children;
    return sibs[sibs.indexOf(this) - 1] || null;
  }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  contains(node) {
    for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } }
    return false;
  }
  closest(selector) {
    const klass = selector.startsWith('.') ? selector.slice(1) : null;
    for (let n = this; n; n = n.parentNode) {
      if (klass && n.classList && n.classList.contains(klass)) { return n; }
    }
    return null;
  }
  querySelectorAll(selector) {
    const classes = selector.split(',').map((s) => s.trim()).filter((s) => /^\.[A-Za-z0-9_-]+$/.test(s)).map((s) => s.slice(1));
    const found = [];
    const walk = (node) => {
      node.children.forEach((child) => {
        if (classes.some((c) => child.classList.contains(c))) { found.push(child); }
        walk(child);
      });
    };
    walk(this);
    return found;
  }
  querySelector(selector) { return this.querySelectorAll(selector)[0] || null; }
  getClientRects() { return [{}]; }
  focus() { this.doc.activeElement = this; }
}

class FakeDoc {
  constructor() {
    this.body = new FakeEl(this, 'body');
    this.activeElement = this.body;
  }
  createElement(tag) { return new FakeEl(this, tag); }
  getElementById(id) { return this.ids && this.ids[id] ? this.ids[id] : null; }
  querySelectorAll(selector) { return this.body.querySelectorAll(selector); }
  querySelector(selector) { return this.body.querySelector(selector); }
  dispatchEvent() {}
}

// fire dispatches a click on el and lets it bubble through the delegated
// listeners, the way the browser does.
function fire(el, type = 'click') {
  let stopped = false;
  const evt = { type, target: el, stopPropagation() { stopped = true; }, key: '' };
  for (let n = el; n && !stopped; n = n.parentNode) {
    (n.handlers[type] || []).forEach((fn) => fn(evt));
  }
}

// load evaluates stars.js (unless withStars is false) and votes.js on a small
// page. answers maps a request tail to { status, body }; a resolve answers with
// the prompt it is given.
function load({ prompt, withStars = true, onRefetch = null, resolveBody = null, disputeAnswer = null, withMap = false } = {}) {
  // 2026-12-08: intervals are kept, so a test can run the vote wait timer.
  const intervals = [];
  const doc = new FakeDoc();
  const calls = [];
  const toasts = [];
  const timers = [];
  doc.ids = {};
  const answers = { people: { status: 204, body: null } };
  const sandbox = {
    document: doc,
    navigator: { onLine: true },
    sessionStorage: {
      getItem: () => JSON.stringify({ latitude: 12.9716, longitude: 77.5946, at: Date.now() }),
      setItem() {},
      removeItem() {}
    },
    localStorage: { getItem: () => null, setItem() {}, removeItem() {} },
    CustomEvent: class CustomEvent { constructor(type) { this.type = type; } },
    setTimeout(fn, ms) { timers.push({ fn, ms, live: true }); return timers.length; },
    clearTimeout(id) { if (timers[id - 1]) { timers[id - 1].live = false; } },
    setInterval(fn) { intervals.push(fn); return intervals.length; },
    clearInterval(id) { if (id) { intervals[id - 1] = null; } },
    addEventListener() {},
    Pinalert: {
      setText(el, text) { el.textContent = text; },
      showToast(message, action) { toasts.push({ message, action }); },
      state: { status: 'ok', focusId: null, view: 'active', category: '', center: { lat: 0, lon: 0 }, reports: [] },
      setFocusId() {},
      fetchReports() {
        calls.push('refetch');
        if (onRefetch) { onRefetch(); }
        return Promise.resolve();
      },
      formatWait: (s) => s + ' seconds',
      serverNow: () => Date.now()
    },
    fetch(target, init) {
      const tail = String(target);
      calls.push((init && init.method ? init.method : 'GET') + ' ' + tail + (init && init.body ? ' ' + init.body : ''));
      let status = 200;
      let body = {};
      if (tail.startsWith('/api/people/')) {
        status = answers.people.status;
        body = answers.people.body;
      } else if (tail.endsWith('/resolve')) {
        body = resolveBody || { visibility: 'live', reason: 'confirmed', undos_left: 2 };
        if (prompt) { body = Object.assign({}, body, { rate_prompt: prompt }); }
      } else if (tail.endsWith('/unresolve')) {
        body = { visibility: 'live', reason: 'confirmed', undos_left: 1 };
      } else if (tail.endsWith('/dispute') && disputeAnswer) {
        status = disputeAnswer.status;
        body = disputeAnswer.body;
      }
      return Promise.resolve({
        ok: status < 400,
        status,
        headers: { get: () => null },
        json: () => (body === null ? Promise.reject(new Error('no body')) : Promise.resolve(body))
      });
    },
    Promise, Date, Math, JSON, Array, Object, String, Number, isFinite, isNaN, parseFloat, parseInt, encodeURIComponent
  };
  sandbox.window = sandbox;
  // 2026-12-08 (owner: "the rating should be happening in the same place like
  // previously"): a map that keeps a card open when asked, as map.js does for
  // an open card. holds records each report id it was asked to keep.
  const holds = [];
  if (withMap) {
    sandbox.PinalertMap = { holdReport(id) { holds.push(String(id)); return true; } };
  }
  vm.createContext(sandbox);
  if (withStars) { vm.runInContext(starsSource, sandbox); }
  vm.runInContext(votesSource, sandbox);
  return { votes: sandbox.PinalertVotes, doc, calls, toasts, answers, sandbox, timers, intervals, holds };
}

// buildCard mirrors the order map.js buildPopupCard gives the card: a popup
// wrapper holding the card node, whose body holds the actions group (the vote
// block, then Share) and, last, the page node that carries the timeline.
function buildCard(m, id = REPORT) {
  const doc = m.doc;
  const make = (tag, cls) => { const e = doc.createElement(tag); e.className = cls || ''; return e; };
  const popup = make('div', 'leaflet-popup');
  popup.setAttribute('data-popup-open', 'true');
  const el = make('div', 'popup-card');
  const body = make('div', 'popup-card__body');
  const actions = make('div', 'popup-card__actions');
  const block = m.votes.createVoteBlock(id);
  actions.appendChild(block.controls);
  actions.appendChild(block.note);
  actions.appendChild(block.error);
  const share = make('button', 'report-page__share');
  actions.appendChild(share);
  const page = make('div', 'report-page');
  body.appendChild(actions);
  body.appendChild(page);
  el.appendChild(body);
  popup.appendChild(el);
  doc.body.appendChild(popup);
  return { popup, el, body, actions, block, share, page };
}

async function resolve(card) {
  const affirm = card.block.controls.querySelector('.vote-btn--confirm-resolve');
  fire(affirm);
  await settle();
}

const boxesIn = (root) => root.querySelectorAll('.rate-box');
const PROMPT = { username: 'asha_k', profile_path: '/u/asha_k' };

test(NAME + 'a resolve answer with rate_prompt mounts one box right after the vote block, not in the popup wrapper', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  const boxes = boxesIn(m.doc.body);
  assert.equal(boxes.length, 1);
  const box = boxes[0];
  assert.equal(box.parentNode, card.actions, 'inside the actions group');
  assert.equal(box.previousSibling, card.block.error, 'right after the vote block');
  assert.equal(box.nextSibling, card.share, 'before the Share button');
  assert.equal(card.popup.children.length, 1, 'the popup wrapper holds only the card node');
  assert.ok(card.el.contains(box));
  assert.equal(box.dataset.reportId, String(REPORT));
  assert.equal(box.querySelector('.stars-control__legend').textContent, 'Rate asha_k');
  assert.equal(box.querySelector('.rate-box__skip').textContent, 'Skip');
  assert.equal(box.querySelectorAll('.stars-control__star').length, 5);
  assert.equal(box.querySelector('.rate-box__status').getAttribute('role'), 'status');
  assert.equal(m.toasts.length, 1, 'the resolve message was shown as before');
});

test(NAME + 'an answer without rate_prompt mounts nothing', async () => {
  const m = load({ prompt: null });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.equal(m.toasts.length, 1);
});

test(NAME + 'a page without the star script mounts nothing and still saves the resolve', async () => {
  const m = load({ prompt: PROMPT, withStars: false });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.equal(m.toasts.length, 1);
  assert.ok(m.calls.some((c) => c.includes('/resolve')));
  assert.equal(card.block.error.hidden, true, 'no error line was shown');
});

test(NAME + 'a prompt with no username mounts nothing', async () => {
  const m = load({ prompt: { username: '', profile_path: '' } });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0);
});

test(NAME + 'Skip removes the box, sends nothing, and a second resolve of the same report shows none', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  const before = m.calls.length;
  fire(boxesIn(m.doc.body)[0].querySelector('.rate-box__skip'));
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.equal(m.calls.length, before, 'Skip sent no request');
  assert.ok(!m.calls.some((c) => c.includes('/api/people/')));
  // The reader takes the resolve back and marks it again in the same view.
  fire(card.block.controls.querySelector('.vote-btn--takeback'));
  await settle();
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0, 'the box does not come back for this report');
});

// 2026-12-08 (owner: "the whole report disappears" after Skip): Skip takes its
// own box out of the page during the press, so a press that travelled on up
// reached the map as a press outside the card and closed the report. The press
// stops at Skip. The fake fire above walks the live parents, which the removal
// cuts, so the handler is called by hand here.
test(NAME + 'Skip stops its press, so the map never sees it and the report stays open', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  const skip = boxesIn(m.doc.body)[0].querySelector('.rate-box__skip');
  let stopped = false;
  const evt = { type: 'click', target: skip, stopPropagation() { stopped = true; }, key: '' };
  (skip.handlers.click || []).forEach((fn) => fn(evt));
  assert.ok(stopped, 'the Skip press does not travel up to the map');
  assert.equal(boxesIn(m.doc.body).length, 0, 'the box still goes');
});

test(NAME + 'Skip is not a rating: a different report still gets its own box', async () => {
  const m = load({ prompt: PROMPT });
  const first = buildCard(m, 41);
  await resolve(first);
  fire(boxesIn(m.doc.body)[0].querySelector('.rate-box__skip'));
  const second = buildCard(m, 42);
  await resolve(second);
  assert.equal(boxesIn(m.doc.body).length, 1);
  assert.equal(boxesIn(m.doc.body)[0].dataset.reportId, '42');
});

test(NAME + 'a tap saves through the shared control and collapses the box to one status line', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  const box = boxesIn(m.doc.body)[0];
  const stars = box.querySelectorAll('.stars-control__star');
  stars[3].focus();
  fire(stars[3]);
  await settle();
  assert.ok(m.calls.includes('POST /api/people/asha_k/rating {"stars":4}'), m.calls.join('\n'));
  assert.equal(box.querySelectorAll('.stars-control__star').length, 0, 'the five stars are gone');
  assert.equal(box.querySelector('.rate-box__skip'), null, 'Skip is gone');
  const status = box.querySelector('.rate-box__status');
  assert.equal(status.textContent, 'You rated asha_k 4 stars.');
  // Amended 2026-12-01 (owner, "instead of text it should just show the
  // stars"): the line shows five stars with four filled; the sentence is
  // visually hidden words.
  const ratedStars = Array.from(status.querySelectorAll(".rate-box__star"));
  assert.equal(ratedStars.length, 5);
  assert.equal(ratedStars.filter((s) => s.getAttribute('data-filled') === 'true').length, 4);
  assert.equal(status.querySelector('.rate-box__stars').getAttribute('aria-hidden'), 'true');
  assert.equal(status.querySelector('.visually-hidden').textContent, 'You rated asha_k 4 stars.');
  assert.equal(status.getAttribute('role'), 'status');
  assert.equal(m.doc.activeElement, status, 'focus that sat on a star moves to the line');
  assert.equal(boxesIn(m.doc.body).length, 1, 'the box stays until the report view closes');
});

test(NAME + 'one star reads 1 star in the line', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  fire(boxesIn(m.doc.body)[0].querySelectorAll('.stars-control__star')[0]);
  await settle();
  assert.equal(boxesIn(m.doc.body)[0].querySelector('.rate-box__status').textContent, 'You rated asha_k 1 star.');
});

test(NAME + 'a refusal shows the server sentence in the box and keeps the stars', async () => {
  const m = load({ prompt: PROMPT });
  m.answers.people = { status: 409, body: { error: { field: 'stars', message: 'You can\'t rate this person right now.' } } };
  const card = buildCard(m);
  await resolve(card);
  const box = boxesIn(m.doc.body)[0];
  fire(box.querySelectorAll('.stars-control__star')[1]);
  await settle();
  const line = box.querySelector('.inline-error');
  assert.equal(line.hidden, false);
  assert.equal(line.textContent, 'You can\'t rate this person right now.');
  assert.equal(box.querySelectorAll('.stars-control__star').length, 5);
  assert.equal(box.querySelector('.rate-box__status').textContent, '');
});

test(NAME + 'a 404 from the rating route removes the box quietly', async () => {
  const m = load({ prompt: PROMPT });
  m.answers.people = { status: 404, body: { error: { field: 'person', message: 'Profile not found.' } } };
  const card = buildCard(m);
  await resolve(card);
  fire(boxesIn(m.doc.body)[0].querySelectorAll('.stars-control__star')[2]);
  await settle();
  assert.equal(boxesIn(m.doc.body).length, 0);
});

// 2026-10-30 (09-REVIEW IN-B05): a 404 while a star has focus must not leave
// focus on a star that is no longer on the page; it goes to Undo as Skip does.
test(NAME + 'a 404 with focus on a star hands focus to Undo, not to a removed star', async () => {
  const m = load({ prompt: PROMPT });
  m.answers.people = { status: 404, body: { error: { field: 'person', message: 'Profile not found.' } } };
  const card = buildCard(m);
  await resolve(card);
  const undo = card.block.takeBack && card.block.takeBack.undoBtn;
  assert.ok(undo, 'the card has an Undo');
  undo.hidden = false; // the refetch is faked here, so show it as the card would
  const star = boxesIn(m.doc.body)[0].querySelectorAll('.stars-control__star')[2];
  star.focus();
  fire(star);
  await settle();
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.notEqual(m.doc.activeElement, star, 'focus is not left on the removed star');
  assert.equal(m.doc.activeElement, undo);
});

test(NAME + 'the Undo in the card removes the box', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1);
  fire(card.block.controls.querySelector('.vote-btn--takeback'));
  await settle();
  assert.ok(m.calls.some((c) => c.includes('/unresolve')));
  assert.equal(boxesIn(m.doc.body).length, 0);
});

test(NAME + 'the Undo in the message removes the box', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1);
  const action = m.toasts[0].action;
  assert.ok(action && typeof action.onClick === 'function', 'the message carries the short Undo');
  await action.onClick();
  assert.equal(boxesIn(m.doc.body).length, 0);
});

test(NAME + 'resolve, Undo, resolve again leaves exactly one box', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  fire(card.block.controls.querySelector('.vote-btn--takeback'));
  await settle();
  assert.equal(boxesIn(m.doc.body).length, 0);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1);
});

test(NAME + 'a resolve that closes the report, whose card is gone after the refetch, shows no box', async () => {
  let card = null;
  const m = load({
    prompt: PROMPT,
    resolveBody: { visibility: 'retracted', reason: 'resolved', undos_left: 2 },
    onRefetch: () => {
      // map.js removes the marker, the popup and the card of a closed report.
      card.popup.setAttribute('data-popup-open', 'false');
      card.popup.parentNode.removeChild(card.popup);
    }
  });
  card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.equal(m.toasts.length, 1, 'the message still shows');
});

test(NAME + 'a closing popup that is still attached for its fade gets no box', async () => {
  let card = null;
  const m = load({
    prompt: PROMPT,
    onRefetch: () => { card.popup.setAttribute('data-popup-open', 'false'); }
  });
  card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 0);
});

test(NAME + 'review M6: resolving in the laptop bubble and then entering the panel leaves exactly one box, inside the moved card', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1);
  // enterPanel closes the popup and opens it again in the detail pane host: the
  // same card node moves, nothing is rebuilt.
  const panel = m.doc.createElement('div');
  panel.className = 'leaflet-popup';
  panel.setAttribute('data-popup-open', 'true');
  m.doc.body.appendChild(panel);
  panel.appendChild(card.el);
  card.popup.parentNode.removeChild(card.popup);
  const boxes = boxesIn(m.doc.body);
  assert.equal(boxes.length, 1);
  assert.equal(boxesIn(card.el).length, 1, 'the box is inside the moved card');
  assert.equal(boxes[0].parentNode, card.actions);
  assert.equal(card.popup.children.length, 0, 'nothing is left behind in the old wrapper');
  // A later resolve of the same report does not stack a second box.
  fire(card.block.controls.querySelector('.vote-btn--takeback'));
  await settle();
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1);
});

test(NAME + 'review M6: in the phone detail pane the box sits inside the card, before the page node, so it is above the timeline', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  const box = boxesIn(m.doc.body)[0];
  assert.ok(card.el.contains(box));
  const bodyKids = card.body.children;
  assert.equal(bodyKids[bodyKids.length - 1], card.page, 'the page node is still the last child of the card body');
  assert.ok(bodyKids.indexOf(box.parentNode) < bodyKids.indexOf(card.page), 'the box comes before the page node');
  assert.equal(card.page.querySelector('.rate-box'), null, 'the box is not inside the page node');
});

test(NAME + 'map.js keeps the order the box relies on: the vote block, then Share in the actions group, the page node last', () => {
  const at = (needle) => {
    const i = mapSource.indexOf(needle);
    assert.ok(i > -1, 'map.js lacks ' + needle);
    return i;
  };
  const controls = at('actions.appendChild(block.controls);');
  const note = at('actions.appendChild(block.note);');
  const error = at('actions.appendChild(block.error);');
  // Amended 2026-11-28 (owner, quick 261128-0cw): Share sits in the page's tools
  // row with the Comments button, so the row joins the actions group.
  const share = at('actions.appendChild(page.tools);');
  assert.ok(controls < note && note < error && error < share, 'controls, note, error, then Share');
  assert.ok(at('body.appendChild(actions);') < at('body.appendChild(page.el);'), 'the page node comes after the actions group');
  assert.ok(!/rate-box/.test(mapSource), 'map.js does not build the box');
});

test(NAME + 'every string reaches the page by textContent: the scripts use no markup sink', () => {
  for (const [file, source] of [['votes.js', votesSource], ['stars.js', starsSource]]) {
    assert.ok(!/\.innerHTML|\.outerHTML|insertAdjacentHTML|document\.write\(/.test(source), file + ' uses a markup sink');
  }
});

test(NAME + 'a username with markup is shown as text and builds no element', async () => {
  const m = load({ prompt: { username: '<b>x</b>', profile_path: '/u/x' } });
  const card = buildCard(m);
  await resolve(card);
  const box = boxesIn(m.doc.body)[0];
  assert.equal(box.querySelector('.stars-control__legend').textContent, 'Rate <b>x</b>');
  assert.equal(box.querySelectorAll('.stars-control__star').length, 5);
});

// 2026-10-30 (09-REVIEW K2): a resolve that closed the report lost its card and
// the box went to a page host beside the message. Amended 2026-12-08 (owner:
// "make sure this is how people will rate no matter what"): the box is only
// ever in the report's own card. A closing resolve keeps the card (the map
// holds it), and a card that is gone shows no box anywhere. The page host, its
// timers and its window watch are gone, with their tests.
function closeOnRefetch(holder) {
  return () => {
    holder.card.popup.setAttribute('data-popup-open', 'false');
    if (holder.card.popup.parentNode) { holder.card.popup.parentNode.removeChild(holder.card.popup); }
  };
}

const CLOSED = { visibility: 'retracted', reason: 'resolved', undos_left: 2 };

// 2026-12-08 (owner: "i dont like it the rating should be happening in the same
// place like previously"): when the map can keep the card, a resolve that closes
// the report keeps it, the box goes in the card, and the card's vote block shows
// the closed report (no Mark resolved to press again).
const OPEN_REPORT = { id: REPORT, view: 'active', your_vote: null, your_resolution: null, undos_left: 2, expires_at: new Date(Date.now() + 3600000).toISOString() };

test(NAME + 'a resolve that closes the report keeps the card, and the box goes in the card', async () => {
  const m = load({ prompt: PROMPT, withMap: true, resolveBody: CLOSED });
  const card = buildCard(m);
  m.votes.updateVoteBlock(card.block, OPEN_REPORT);
  await resolve(card);
  assert.deepEqual(m.holds, [String(REPORT)], 'the map was asked to keep the card');
  const boxes = boxesIn(m.doc.body);
  assert.equal(boxes.length, 1);
  assert.equal(boxes[0].parentNode, card.actions, 'the box is in the card, after the vote block');
  assert.equal(card.block.controls.querySelector('.vote-btn--resolve').hidden, true, 'Mark resolved is not offered again');
  assert.equal(card.block.closedNote.hidden, false);
  assert.equal(card.block.closedNote.textContent, 'This report was marked resolved, so voting is off.');
  assert.equal(m.toasts.length, 1, 'the resolve message was shown as before');
});

test(NAME + 'a closing resolve with no prompt (the poster\'s own) keeps no card', async () => {
  const holder = { card: null };
  const m = load({ prompt: null, withMap: true, resolveBody: CLOSED, onRefetch: closeOnRefetch(holder) });
  holder.card = buildCard(m);
  m.votes.updateVoteBlock(holder.card.block, OPEN_REPORT);
  await resolve(holder.card);
  assert.deepEqual(m.holds, [], 'nothing was held');
  assert.equal(boxesIn(m.doc.body).length, 0);
});

test(NAME + 'a resolve that waits keeps no card: the report is still open', async () => {
  const m = load({ prompt: PROMPT, withMap: true });
  const card = buildCard(m);
  m.votes.updateVoteBlock(card.block, OPEN_REPORT);
  await resolve(card);
  assert.deepEqual(m.holds, []);
  assert.equal(boxesIn(m.doc.body).length, 1);
});

test(NAME + 'a closing resolve whose card is gone shows no box anywhere', async () => {
  const holder = { card: null };
  const m = load({ prompt: PROMPT, resolveBody: CLOSED, onRefetch: closeOnRefetch(holder) });
  holder.card = buildCard(m);
  await resolve(holder.card);
  assert.equal(boxesIn(m.doc.body).length, 0);
  assert.equal(m.toasts.length, 1, 'the resolve message was shown as before');
});

test(NAME + 'no page host is left: votes.js and map.js never look for one', () => {
  assert.ok(!votesSource.includes('rate-host'), 'votes.js still names the page host');
  assert.ok(!votesSource.includes('MutationObserver'), 'votes.js still watches for windows');
  assert.ok(!votesSource.includes('dismissHostedRateBoxes'));
  assert.ok(!mapSource.includes('dismissHostedRateBoxes'), 'map.js still drops hosted boxes');
});

// Amended 2026-11-03 by quick 261103-jal (owner, two row notifications box, D6):
// the box no longer waits for the first post or vote pop-up, which was removed,
// so the SK-I04 cases that held an Undo while the pop-up was open became this
// one: a card Undo takes the box away, and the next resolve is offered one.
test(NAME + 'SK-I04: a card Undo means no box after it, and a later resolve is offered one', async () => {
  const m = load({ prompt: PROMPT });
  const card = buildCard(m);
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1, 'the box mounts at once');
  fire(card.block.controls.querySelector('.vote-btn--takeback'));
  await settle();
  assert.equal(boxesIn(m.doc.body).length, 0, 'no box for a resolve that was taken back');
  await resolve(card);
  assert.equal(boxesIn(m.doc.body).length, 1, 'the next resolve of the same report is offered a box');
});

// ---- The vote already cast, and the vote change wait (owner, 2026-12-08) ----
// "if they click confirm after clicking confirm it should [say] you confirmed
// it" and "make it 1 minutes with timer and once the timer is done it should
// disappear".

test('vote: a press on the pressed Confirm sends nothing and the toast says You confirmed this.', async () => {
  const m = load({ prompt: null });
  const card = buildCard(m);
  const confirm = card.block.controls.querySelector('.vote-btn--confirm');
  confirm.setAttribute('aria-pressed', 'true');
  fire(confirm);
  await settle();
  assert.equal(m.calls.length, 0, 'no request');
  assert.deepEqual(m.toasts.map((t) => t.message), ['You confirmed this.']);
  const dispute = card.block.controls.querySelector('.vote-btn--dispute');
  dispute.setAttribute('aria-pressed', 'true');
  confirm.setAttribute('aria-pressed', 'false');
  fire(dispute);
  await settle();
  assert.equal(m.calls.length, 0, 'still no request');
  assert.equal(m.toasts[1].message, 'You disputed this.');
});

test('vote: the change wait counts down as m:ss, reads once, and the line goes when it ends', async () => {
  const sentence = 'You changed this vote a moment ago. You can change it again in 60 seconds.';
  const m = load({ prompt: null, disputeAnswer: { status: 429, body: { error: { field: 'rate_vote_change', message: sentence }, retry_after_seconds: 60 } } });
  const card = buildCard(m);
  const realNow = Date.now;
  let now = realNow();
  m.sandbox.Date.now = () => now;
  try {
    fire(card.block.controls.querySelector('.vote-btn--dispute'));
    await settle();
    const err = card.block.error;
    assert.equal(err.hidden, false);
    assert.equal(err.textContent, sentence, 'the sentence is shown as it came first');
    assert.equal(err.getAttribute('role'), 'alert');
    const tick = m.intervals.filter(Boolean);
    assert.equal(tick.length, 1, 'one timer runs');
    now += 1000;
    tick[0]();
    assert.equal(err.textContent, 'You changed this vote a moment ago. You can change it again in 0:59.');
    assert.equal(err.getAttribute('role'), null, 'no alert while it counts');
    now += 49000;
    tick[0]();
    assert.equal(err.textContent, 'You changed this vote a moment ago. You can change it again in 0:10.');
    now += 10000;
    tick[0]();
    assert.equal(err.hidden, true, 'the line goes when the wait ends');
    assert.equal(err.getAttribute('role'), 'alert', 'the line is an alert again');
    assert.equal(m.intervals.filter(Boolean).length, 0, 'the timer stopped');
  } finally {
    m.sandbox.Date.now = realNow;
  }
});
