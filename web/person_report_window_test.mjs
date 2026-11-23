// person_report_window_test.mjs - runs the real web/static/js/person-reports.js
// in a Node sandbox with a small fake document and checks the report window a
// profile row opens (quick 261123-p5w, owner, Phase 9 check 1, 2026-11-23:
// "they should also open right?" and "the comments section should beside the
// report like how instagram shows"):
//
//   - every row the server drew as a button opens the window, live and
//     finished alike, and fills the report half from that row through
//     textContent; a row that does not open (a finished Rescue row) does not;
//   - the comments are comments.js's own section, built for the report with
//     the server's comments_open, opened with the window and closed with it;
//   - Show on map is offered on a live report only, and only for the server's
//     own /?report= address;
//   - the X and Escape close it and give focus back to the row; Escape stands
//     aside while a box or the Flag window the comments opened is up;
//   - while it is open the page behind is inert and does not scroll, and the
//     Flag window, the comment boxes, the toast and the status line stay
//     usable.
//
// The two arrangements (beside on a laptop, stacked on a phone) are CSS and
// are pinned in report_window_contract_test.go.
//
// Run it with: node --test web/person_report_window_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'person-reports.js'), 'utf8');

class FakeEl {
  constructor(doc, tag, attrs = {}) {
    this.doc = doc;
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.parentNode = null;
    this.attrs = {};
    this.handlers = {};
    this.own = '';
    this.hidden = false;
    this.inert = false;
    this.disabled = false;
    this.open = false;
    this.scrollTop = 0;
    this.focusCalls = 0;
    Object.keys(attrs).forEach((k) => this.setAttribute(k, attrs[k]));
  }
  get id() { return this.attrs.id || ''; }
  get className() { return this.attrs.class || ''; }
  set className(v) { this.attrs.class = String(v); }
  get textContent() { return this.own + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) { this.children.forEach((c) => { c.parentNode = null; }); this.children = []; this.own = String(v); }
  get firstChild() { return this.children[0] || null; }
  setAttribute(n, v) { this.attrs[n] = String(v); if (n === 'hidden') { this.hidden = true; } }
  getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
  hasAttribute(n) { return Object.hasOwn(this.attrs, n); }
  removeAttribute(n) { delete this.attrs[n]; }
  appendChild(node) {
    if (node.parentNode) { node.parentNode.removeChild(node); }
    this.children.push(node);
    node.parentNode = this;
    return node;
  }
  removeChild(node) {
    const at = this.children.indexOf(node);
    if (at >= 0) { this.children.splice(at, 1); }
    node.parentNode = null;
    return node;
  }
  add(...nodes) { nodes.forEach((n) => this.appendChild(n)); return this; }
  contains(node) { for (let n = node; n; n = n.parentNode) { if (n === this) { return true; } } return false; }
  addEventListener(type, fn) { (this.handlers[type] = this.handlers[type] || []).push(fn); }
  focus() { this.focusCalls += 1; this.doc.activeElement = this; }
  fire(type, over = {}) {
    const evt = {
      type, target: this, currentTarget: null, stopped: false, defaultPrevented: false,
      preventDefault() { this.defaultPrevented = true; }, stopPropagation() { this.stopped = true; }, ...over
    };
    // The document hears the event first in the capture phase and last in the
    // bubble phase, as a browser does (review fix: the window listens there).
    const docl = (capture) => (this.doc.listeners[type] || []).filter((l) => l.capture === capture).slice();
    docl(true).forEach((l) => { if (!evt.stopped) { evt.currentTarget = this.doc; l.fn(evt); } });
    for (let n = this; n && !evt.stopped; n = n.parentNode) {
      evt.currentTarget = n;
      (n.handlers[type] || []).slice().forEach((fn) => fn(evt));
    }
    docl(false).forEach((l) => { if (!evt.stopped) { evt.currentTarget = this.doc; l.fn(evt); } });
    return evt;
  }
  hasClass(c) { return this.className.split(/\s+/).includes(c); }
  all() { const out = []; const walk = (n) => n.children.forEach((c) => { out.push(c); walk(c); }); walk(this); return out; }
  querySelectorAll(sel) { return this.all().filter((el) => matches(el, sel, this)); }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
}

// matches understands the selectors person-reports.js uses: a comma list of
// descendant chains of tag, .class, #id, [attr] and [attr="v"] parts; :not()
// is left out, which only widens the focus walk the tests do not count on.
function matchesSimple(el, simple) {
  const s = simple.replace(/:not\([^)]*\)/g, '');
  const tag = s.match(/^[a-z]+/i);
  if (tag && el.tagName !== tag[0].toUpperCase()) { return false; }
  for (const m of s.matchAll(/\.([\w-]+)/g)) { if (!el.hasClass(m[1])) { return false; } }
  for (const m of s.matchAll(/#([\w-]+)/g)) { if (el.id !== m[1]) { return false; } }
  for (const m of s.matchAll(/\[([\w-]+)(?:="([^"]*)")?\]/g)) {
    if (!el.hasAttribute(m[1])) { return false; }
    if (m[2] !== undefined && el.getAttribute(m[1]) !== m[2]) { return false; }
  }
  return true;
}
function matches(el, sel, scope) {
  return sel.split(',').some((one) => {
    const parts = one.trim().split(/\s+/);
    if (!matchesSimple(el, parts[parts.length - 1])) { return false; }
    let i = parts.length - 2;
    for (let n = el.parentNode; n && i >= 0; n = n.parentNode) {
      if (n === scope.parentNode) { break; }
      if (matchesSimple(n, parts[i])) { i -= 1; }
    }
    return i < 0;
  });
}

// page draws the profile: a live row, a finished row, a finished Rescue row
// that does not open, the window, and the body level boxes.
function page({ liveHref = '/?report=7', liveId = '7' } = {}) {
  const doc = {
    readyState: 'complete', activeElement: null, listeners: {},
    addEventListener(type, fn, capture) { (doc.listeners[type] = doc.listeners[type] || []).push({ fn, capture: capture === true }); },
    removeEventListener(type, fn, capture) { doc.listeners[type] = (doc.listeners[type] || []).filter((l) => !(l.fn === fn && l.capture === (capture === true))); },
    getElementById(id) { return doc.body.all().find((el) => el.id === id) || null; },
    querySelector(sel) { return doc.body.querySelector(sel); },
    querySelectorAll(sel) { return doc.body.querySelectorAll(sel); }
  };
  const el = (tag, attrs, ...kids) => new FakeEl(doc, tag, attrs).add(...kids);
  const text = (tag, attrs, words) => { const n = el(tag, attrs); n.textContent = words; return n; };
  doc.body = el('body');
  doc.documentElement = el('html');

  const row = (attrs, { title, counts, chip, chipClass, when, disputed }) => el('button', { type: 'button', class: 'person-report__body person-report__body--opens', ...attrs },
    el('span', { class: 'icon-badge person-report__disc' }, el('span', { class: 'icon-glyph icon-glyph--flood' })),
    el('span', { class: 'person-report__report' },
      text('span', { class: 'person-report__title' }, title),
      el('span', { class: 'person-report__label' }, text('span', { class: 'person-report__counts' }, counts)),
      ...(disputed ? [text('span', { class: 'person-report__disputed' }, disputed)] : [])),
    el('span', { class: 'person-report__status' }, text('span', { class: 'person-chip ' + chipClass }, chip)),
    text('span', { class: 'person-report__when' }, when),
    el('span', { class: 'person-report__foot' }, el('span', { class: 'person-report__distance', 'data-lat': '16.5', 'data-lon': '80.6', 'data-approx': 'false' })));
  const live = row({ 'data-report-id': liveId, 'data-category': 'flood', 'data-severity': 'medium', 'data-comments-open': 'true', 'data-live': 'true', 'data-map-href': liveHref, 'data-area': 'Near Benz Circle' },
    { title: 'Water is rising on the slip road', counts: 'Flood · Medium · 6 confirmed · 1 disputed', chip: 'Disputed', chipClass: 'person-chip--grey', when: 'Posted 2 h ago', disputed: 'Disputed: may not be true' });
  const finished = row({ 'data-report-id': '5', 'data-category': 'flood', 'data-severity': 'low', 'data-comments-open': 'false', 'data-live': 'false' },
    { title: 'Knee deep water under the flyover', counts: 'Flood · Low · 2 confirmed · 0 disputed', chip: 'Expired', chipClass: 'person-chip--grey', when: 'Ended 19 November 2026' });
  const rescue = el('div', { class: 'person-report__body' }, text('span', { class: 'person-report__title' }, 'Rescue needed, Critical'));

  const win = el('div', { class: 'app-window report-window', id: 'report-window' },
    el('div', { class: 'app-window__panel' },
      el('div', { class: 'app-window__head' },
        el('h2', { id: 'report-window-title', tabindex: '-1' }),
        el('button', { type: 'button', id: 'report-window-close' })),
      el('div', { id: 'report-window-main' },
        el('article', { id: 'report-window-report' },
          el('span', { id: 'report-window-disc' }, el('span', { id: 'report-window-glyph', class: 'icon-glyph' })),
          el('span', { id: 'report-window-chip', class: 'person-chip' }),
          el('p', { id: 'report-window-words' }), el('p', { id: 'report-window-counts' }),
          el('p', { id: 'report-window-disputed' }), el('p', { id: 'report-window-when' }),
          el('p', { id: 'report-window-area' }), el('a', { id: 'report-window-map', href: '/' })),
        el('div', { class: 'report-window__comments' }, el('div', { class: 'report-page', id: 'report-window-comments' })))));
  win.hidden = true;
  const content = el('div', { class: 'app-content' }, el('main', {}, el('ol', {}, el('li', {}, live), el('li', {}, finished), el('li', {}, rescue))));
  const flag = el('div', { id: 'flag-dialog' });
  flag.hidden = true;
  const delBox = el('dialog', { id: 'comment-delete-confirm' });
  const toast = el('div', { id: 'toast' });
  const notice = el('div', { id: 'notice-live' });
  const bar = el('nav', { class: 'app-bar' });
  doc.body.add(el('div', { class: 'top-chrome' }), notice, content, win, flag, delBox, toast, bar);

  const made = [];
  const window = {
    Pinalert: {},
    PinalertPosition: { read: () => null },
    PinalertComments: {
      create(report, mount) {
        const section = { report, mount, el: el('section', { class: 'comments' }), opened: 0, closed: 0 };
        section.open = () => { section.opened += 1; };
        section.close = () => { section.closed += 1; };
        mount.appendChild(section.el);
        made.push(section);
        return section;
      }
    }
  };
  vm.runInNewContext(source, { document: doc, window, Math, Number, isFinite, Array });
  const id = (x) => doc.getElementById(x);
  return { doc, window, live, finished, rescue, win, content, flag, delBox, toast, notice, bar, made, id };
}

test('a live row opens the window with its report, Show on map and open comments', () => {
  const p = page();
  p.live.fire('click');
  assert.equal(p.win.hidden, false, 'the window opens');
  assert.equal(p.doc.activeElement, p.id('report-window-title'), 'the title takes focus');
  assert.equal(p.id('report-window-words').textContent, 'Water is rising on the slip road');
  assert.equal(p.id('report-window-counts').textContent, 'Flood · Medium · 6 confirmed · 1 disputed');
  assert.equal(p.id('report-window-when').textContent, 'Posted 2 h ago');
  assert.equal(p.id('report-window-disputed').textContent, 'Disputed: may not be true');
  assert.equal(p.id('report-window-disputed').hidden, false);
  assert.equal(p.id('report-window-area').textContent, 'Near Benz Circle');
  assert.equal(p.id('report-window-area').hidden, false);
  assert.equal(p.id('report-window-chip').textContent, 'Disputed');
  assert.ok(p.id('report-window-chip').hasClass('person-chip--grey'));
  assert.ok(p.id('report-window-glyph').hasClass('icon-glyph--flood'), 'the category glyph of the row');
  assert.ok(p.id('report-window-report').hasClass('sev-medium'), 'the severity colour of a live report');
  const map = p.id('report-window-map');
  assert.equal(map.hidden, false, 'Show on map on a live report');
  assert.equal(map.getAttribute('href'), '/?report=7');
  assert.equal(p.made.length, 1, 'one comments section');
  assert.deepEqual({ ...p.made[0].report }, { id: '7', category: 'flood', severity: 'medium', comments_open: true, gone_as_closed: true });
  assert.equal(p.made[0].mount, p.id('report-window-comments'), 'mounted beside the report');
  assert.equal(p.made[0].opened, 1, 'and opened, so it loads');
});

test('a finished row opens with read only comments and no Show on map', () => {
  const p = page();
  p.finished.fire('click');
  assert.equal(p.win.hidden, false);
  assert.equal(p.id('report-window-words').textContent, 'Knee deep water under the flyover');
  assert.equal(p.id('report-window-chip').textContent, 'Expired');
  assert.equal(p.id('report-window-when').textContent, 'Ended 19 November 2026');
  assert.equal(p.id('report-window-disputed').hidden, true);
  assert.equal(p.id('report-window-area').hidden, true, 'no area line when the row has none');
  assert.equal(p.id('report-window-map').hidden, true, 'no Show on map on a finished report');
  assert.equal(p.id('report-window-report').hasClass('sev-low'), false, 'a finished report keeps the grey disc');
  assert.equal(p.made[0].report.comments_open, false, 'the server said comments are closed');
});

test('a row that does not open (a finished Rescue row) opens nothing', () => {
  const p = page();
  p.rescue.fire('click');
  assert.equal(p.win.hidden, true);
  assert.equal(p.made.length, 0);
});

test('the X closes the window, stops the comments and gives focus back to the row', () => {
  const p = page();
  p.live.fire('click');
  const section = p.made[0];
  p.id('report-window-close').fire('click');
  assert.equal(p.win.hidden, true);
  assert.equal(section.closed, 1, 'the comments stop polling');
  assert.equal(p.id('report-window-comments').children.length, 0, 'the section leaves the window');
  assert.equal(p.doc.activeElement, p.live, 'focus is back on the row');
});

test('while open the page behind is inert and still, and the boxes the comments use are not', () => {
  const p = page();
  p.live.fire('click');
  assert.equal(p.content.inert, true, 'the page is inert');
  assert.equal(p.bar.inert, true, 'the app bar too');
  assert.equal(p.doc.documentElement.getAttribute('data-modal-open'), 'true', 'the page does not scroll');
  for (const [name, node] of [['window', p.win], ['Flag window', p.flag], ['Delete box', p.delBox], ['toast', p.toast], ['status line', p.notice]]) {
    assert.equal(node.inert, false, name + ' stays usable');
  }
  p.id('report-window-close').fire('click');
  assert.equal(p.content.inert, false, 'the lock is undone');
  assert.equal(p.bar.inert, false);
  assert.equal(p.doc.documentElement.hasAttribute('data-modal-open'), false);
});

test('Escape closes the window, but not while a box or the Flag window is open', () => {
  const p = page();
  p.live.fire('click');
  p.delBox.open = true;
  p.id('report-window-title').fire('keydown', { key: 'Escape' });
  assert.equal(p.win.hidden, false, 'the Delete box takes Escape first');
  p.delBox.open = false;
  p.flag.hidden = false;
  p.id('report-window-title').fire('keydown', { key: 'Escape' });
  assert.equal(p.win.hidden, false, 'the Flag window takes Escape first');
  p.flag.hidden = true;
  const evt = p.id('report-window-title').fire('keydown', { key: 'Escape' });
  assert.equal(evt.defaultPrevented, true);
  assert.equal(p.win.hidden, true, 'Escape closes the window');
  assert.equal(p.doc.activeElement, p.live);
});

test('opening another row replaces the report and its comments', () => {
  const p = page();
  p.live.fire('click');
  p.finished.fire('click');
  assert.equal(p.made.length, 2);
  assert.equal(p.made[0].closed, 1, 'the first section is closed');
  assert.equal(p.id('report-window-comments').children.length, 1, 'only the new section is in the window');
  assert.equal(p.id('report-window-words').textContent, 'Knee deep water under the flyover');
});

test('only the server\'s own report address is used for Show on map, and only a number is a report id', () => {
  const p = page({ liveHref: 'https://example.com/?report=7', liveId: '7x' });
  p.live.fire('click');
  assert.equal(p.id('report-window-map').hidden, true, 'a foreign address is never followed');
  assert.equal(p.id('report-window-map').getAttribute('href'), '/');
  assert.equal(p.made.length, 0, 'no comments are read for an id that is not a number');
});

test('every word reaches the window as text', () => {
  const src = source.slice(source.indexOf('The report window'));
  for (const sink of ['innerHTML', 'outerHTML', 'insertAdjacentHTML', 'document.write']) {
    assert.equal(src.includes(sink), false, 'person-reports.js uses ' + sink);
  }
});

// Review fix, quick 261123-p5w (2026-11-23): Tab and Escape are heard on the
// document while the window is open. The comment box stops every key at its
// form, focus starts on the title (no control), and a press on text puts focus
// on the page, and none of those may let focus out or stop Escape.
function withComments(p) {
  const el = (tag, attrs, ...kids) => new FakeEl(p.doc, tag, attrs).add(...kids);
  p.window.PinalertComments.create = (report, mount) => {
    const more = el('button', { type: 'button', class: 'comment__more', 'aria-controls': 'menu-1' });
    const item = el('button', { type: 'button', role: 'menuitem' });
    const menu = el('div', { class: 'comment__menu', role: 'menu', id: 'menu-1' }, item);
    menu.hidden = true;
    menu.addEventListener('keydown', (evt) => {
      if (evt.key === 'Escape') { evt.preventDefault(); evt.stopPropagation(); menu.hidden = true; more.focus(); }
      if (evt.key === 'Tab') { menu.hidden = true; }
    });
    const like = el('button', { type: 'button', class: 'comment__like' });
    const input = el('textarea', {});
    const post = el('button', { type: 'button', class: 'composer__post' });
    const form = el('form', { class: 'composer' }, input, post);
    form.addEventListener('keydown', (evt) => { evt.stopPropagation(); });
    const section = { report, el: el('section', { class: 'comments' }, like, more, menu, form), more, item, menu, like, input, post };
    section.open = () => {};
    section.close = () => {};
    mount.appendChild(section.el);
    p.made.push(section);
    return section;
  };
  return p;
}

test('Tab never leaves the window, from the title, the comment box or the last control', () => {
  const p = withComments(page());
  p.finished.fire('click');
  const s = p.made[0];
  const close = p.id('report-window-close');
  let evt = p.id('report-window-title').fire('keydown', { key: 'Tab' });
  assert.equal(evt.defaultPrevented, true);
  assert.equal(p.doc.activeElement, close, 'Tab from the title goes to the first control');
  p.id('report-window-title').focus();
  p.id('report-window-title').fire('keydown', { key: 'Tab', shiftKey: true });
  assert.equal(p.doc.activeElement, s.post, 'Shift+Tab from the title goes to the last control');
  s.input.focus();
  evt = s.input.fire('keydown', { key: 'Tab' });
  assert.equal(evt.defaultPrevented, true, 'heard although the form stops the key');
  assert.equal(p.doc.activeElement, s.post, 'Tab from the box goes to Post');
  s.post.fire('keydown', { key: 'Tab' });
  assert.equal(p.doc.activeElement, close, 'and from Post wraps to the X');
  close.fire('keydown', { key: 'Tab', shiftKey: true });
  assert.equal(p.doc.activeElement, s.post, 'Shift+Tab from the X wraps to Post');
  p.doc.activeElement = p.doc.body;
  p.doc.body.fire('keydown', { key: 'Tab' });
  assert.equal(p.doc.activeElement, close, 'focus on the page counts as before the first control');
});

test('Tab from an open comment menu moves on from its More button', () => {
  const p = withComments(page());
  p.finished.fire('click');
  const s = p.made[0];
  s.menu.hidden = false;
  s.item.focus();
  s.item.fire('keydown', { key: 'Tab' });
  assert.equal(p.doc.activeElement, s.input, 'the control after More');
  assert.equal(s.menu.hidden, true, 'and the menu closes itself');
});

test('Escape closes the window with focus on the page, and a menu Escape closes only the menu', () => {
  const p = withComments(page());
  p.finished.fire('click');
  const s = p.made[0];
  s.menu.hidden = false;
  s.item.focus();
  s.item.fire('keydown', { key: 'Escape' });
  assert.equal(s.menu.hidden, true, 'the menu closes');
  assert.equal(p.win.hidden, false, 'the window stays');
  p.doc.activeElement = p.doc.body;
  const evt = p.doc.body.fire('keydown', { key: 'Escape' });
  assert.equal(evt.defaultPrevented, true);
  assert.equal(p.win.hidden, true, 'Escape after a press on text closes the window');
  assert.equal(p.doc.activeElement, p.finished, 'focus is back on the row');
  p.doc.activeElement = p.doc.body;
  const after = p.doc.body.fire('keydown', { key: 'Tab' });
  assert.equal(after.defaultPrevented, false, 'a closed window hears no keys');
});
