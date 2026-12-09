// demo_tour_test.mjs - runs the real web/static/js/demo-tour.js in a Node sandbox
// and checks the Demo's guided tour (quick 261209-2jt, 2026-12-09; owner: "maybe
// we just automate it and just show everything around the main important
// features"). Plan 01 covers the engine, steps 1 and 2 and the end:
//
//   - the start rule: a fresh visit on Nearby plays, a visit the address
//     already named, a post or report asked for in the address, and any page
//     that is not the Demo do not, and each says so in the strip;
//   - step 1 presses the real controls in order, each after a steady ring, and
//     types the pinned line one letter at a time;
//   - step 2 waits on the real feed state for the practice report to read
//     confirmed, holds, never waits past its cap;
//   - Stop at any moment clears every timer and leaves every page part alone;
//   - with Reduce motion nothing is pressed until Next is pressed and the line
//     is written in one go;
//   - Tab stays on the bar's buttons while it plays;
//   - the script holds no request API, storage or cookie (the sandbox defines
//     none), and a replay starts a fresh run.
//
// Run it with: node --test web/demo_tour_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const source = fs.readFileSync(path.join(here, 'static', 'js', 'demo-tour.js'), 'utf8');

const VISIT = 'abcDEF123_-xyzABCDEF12';
const OTHER_VISIT = 'ZYXwvu987_-zyxZYXWVU98';
const LINE = 'Water is knee deep on our street.';
const OPEN = '.leaflet-popup[data-popup-open="true"]';
const RING = 'demo-tour-ring';
const CAPTIONS = [
  'Post a report', 'Neighbours confirm it', 'Confirm a report nearby', 'Too far to vote',
  'History and comments', 'Mark resolved', 'Your updates', 'Official alerts', 'Your profile', 'Settings',
  // Amended 2026-12-09: the tour ends back on the map with new closing words.
  'My activity', 'Back to the map', "You're ready to help. Create your account and share only what you see."
];

// load builds a page around demo-tour.js. params is the address the page
// arrived with (name to value); visit is the page's own data-visit; demoPage and
// nearby say what kind of page it is; reduced is the Reduce motion setting.
// The sandbox defines no request API and no storage at all.
//
// Amended 2026-12-09 (quick 261209-2jt, plan 02): the page now also holds a
// small world for steps 3 to 7: the shell's vote radius and fixed position, a
// feed state with a near report (31, 6 comments), a nearer one with fewer
// comments (32) and a far one (41), a row for each, the open report's parts
// (close arrow, vote buttons, the too far line, Open full report, the history,
// the comments toggle and column, Mark resolved and its Yes, the take back
// block) and the bell (trigger, list, one row, close). layout says where the
// report opens: 'phone' (the report view is the full report: history shown,
// comments behind a button) or 'laptop' (a bubble with Open full report;
// commentsColumn true shows the comments column beside the panel from the
// start). world false leaves the page as plan 01 left it.
function load({
  params = {}, visit = VISIT, demoPage = true, nearby = true, reduced = false, rows = true, steps = true,
  openerShown = true, postMode = 'now', reportId = 26, withResizeObserver = true,
  world = true, layout = 'phone', commentsColumn = false, confirmSetsState = true, resolveSetsState = true,
  takebackShows = true, bellRows = true, reports = null,
  path = '/demo', phone = true, navLinks = true, menuCloser = false, toastMs = 8000, settingsItem = true
} = {}) {
  const log = {
    rings: [], clicks: [], inputs: [], scrolls: [], focus: [], violations: [], tourPlaying: [], errors: [],
    docAdds: [], winAdds: [], stopPropagation: 0, navs: []
  };
  const all = [];
  const timers = [];
  let nextTimer = 1;
  let now = 0;
  const docListeners = [];
  const winListeners = [];
  const select = {};
  const rootProps = {};
  const rootAttrs = {};

  class FakeEvent {
    constructor(type, init) { this.type = type; this.bubbles = !!(init && init.bubbles); }
  }

  const doc = { activeElement: null };

  class El {
    constructor(tag, id = '') {
      this.tag = tag;
      this.id = id;
      this.hidden = false;
      this.shown = true;
      this.textContent = '';
      this.value = '';
      this.className = '';
      this.attrs = {};
      this.children = [];
      this.parentNode = null;
      this.own = [];
      this.rect = { top: 100, bottom: 140, left: 10, right: 200, height: 40 };
      this.inert = false;
      this.onClick = null;
      this.classes = new Set();
      const self = this;
      this.classList = {
        add(c) {
          if (c === RING) {
            const other = all.find((x) => x !== self && x.classes.has(RING));
            if (other) { log.violations.push(`ring set on ${self.id || self.tag} while ${other.id || other.tag} still has it`); }
            log.rings.push(['add', self.id || self.tag]);
          }
          self.classes.add(c);
        },
        remove(c) {
          if (c === RING && self.classes.has(RING)) { log.rings.push(['remove', self.id || self.tag]); }
          self.classes.delete(c);
        },
        contains(c) { return self.classes.has(c); }
      };
      all.push(this);
    }
    get isConnected() { let n = this; while (n) { if (n === body) { return true; } n = n.parentNode; } return false; }
    getClientRects() { return this.hidden || !this.shown ? [] : [{}]; }
    getBoundingClientRect() { return this.rect; }
    setAttribute(n, v) { this.attrs[n] = String(v); }
    getAttribute(n) { return Object.hasOwn(this.attrs, n) ? this.attrs[n] : null; }
    removeAttribute(n) { delete this.attrs[n]; }
    appendChild(c) { c.parentNode = this; this.children.push(c); return c; }
    removeChild(c) { this.children = this.children.filter((x) => x !== c); c.parentNode = null; }
    remove() {
      if (this.parentNode) { this.parentNode.removeChild(this); }
      if (doc.activeElement && (doc.activeElement === this || this.contains(doc.activeElement))) { doc.activeElement = body; }
    }
    contains(x) { return x === this || this.children.some((c) => c.contains(x)); }
    closest(sel) {
      if (sel !== '[inert]') { return null; }
      let n = this;
      while (n) { if (n.inert) { return n; } n = n.parentNode; }
      return null;
    }
    addEventListener(type, fn) { this.own.push({ type, fn }); }
    removeEventListener(type, fn) { this.own = this.own.filter((l) => !(l.type === type && l.fn === fn)); }
    click() {
      log.clicks.push(this.id || this.tag);
      const event = {
        type: 'click', target: this, cancelBubble: false,
        stopPropagation() { this.cancelBubble = true; log.stopPropagation += 1; }
      };
      if (this.onClick) { this.onClick(event); }
      this.own.filter((l) => l.type === 'click').forEach((l) => l.fn(event));
      if (!event.cancelBubble) {
        docListeners.filter((l) => l.type === 'click').forEach((l) => l.fn(event));
      }
    }
    dispatchEvent(ev) {
      if (ev.type === 'input') { log.inputs.push({ value: this.value, bubbles: ev.bubbles }); }
      return true;
    }
    scrollIntoView(opts) { log.scrolls.push({ id: this.id || this.tag, opts }); }
    focus() { log.focus.push(this.id || this.tag); if (!this.hidden && this.shown) { doc.activeElement = this; } }
  }

  const body = new El('body');
  doc.activeElement = body;
  const root = new El('html');
  root.style = {
    setProperty(n, v) { rootProps[n] = v; },
    removeProperty(n) { delete rootProps[n]; }
  };
  root.setAttribute = (n, v) => { rootAttrs[n] = String(v); };
  root.removeAttribute = (n) => { delete rootAttrs[n]; };
  root.clientHeight = 800;
  root.clientWidth = 390;

  // The page.
  const mk = (tag, id, extra = {}) => { const e = new El(tag, id); Object.assign(e, extra); body.appendChild(e); return e; };
  const shell = mk('div', 'app-shell');
  if (demoPage) { shell.attrs['data-demo'] = '1'; shell.attrs['data-visit'] = visit; }
  const list = nearby ? mk('ol', 'report-list') : null;
  const row = mk('li', 'row-1');
  select['#report-list li.report-row[data-report-id]'] = rows ? [row] : [];
  const modal = mk('div', 'report-modal', { hidden: true });
  const title = mk('h2', 'modal-title');
  const laptopOpener = mk('a', 'open-laptop', { shown: !openerShown });
  const phoneOpener = mk('a', 'open-phone', { shown: openerShown });
  select['[data-open-report]'] = [laptopOpener, phoneOpener];
  laptopOpener.onClick = () => { modal.hidden = false; };
  phoneOpener.onClick = () => { modal.hidden = false; };
  const tile = mk('button', 'tile-flood');
  tile.attrs['aria-checked'] = 'false';
  tile.onClick = () => { tile.attrs['aria-checked'] = 'true'; };
  select['#report-modal .category-tile[data-category="flood"]'] = [tile];
  const description = mk('textarea', 'description');
  select['#report-modal #description'] = [description];
  const card = mk('div', 'trust-card', { shown: true });
  const submit = mk('button', 'submit-report');
  select['#report-modal #submit-report'] = [submit];
  // Amended 2026-12-09 (quick 261209-2jt plan 03): the page's real Demo links.
  // The bar's three places (Nearby, Official alerts, Profile), the phone's gear,
  // the laptop's person menu with its Settings item, the My activity row of
  // Settings, the real toast, and the parts the other pages look at. A press on
  // a link is recorded in log.navs with the address it had when it was pressed.
  const linkKey = (p) => '.app-topbar__nav a[href^="' + p + '?"], .app-bar a[href^="' + p + '?"]';
  const nav = {};
  [['/demo', 'nav-nearby'], ['/demo/alerts', 'nav-alerts'], ['/demo/profile', 'nav-profile']].forEach(([p, id]) => {
    const a = mk('a', id, { shown: navLinks });
    a.attrs.href = p + '?v=' + visit;
    a.onClick = () => { log.navs.push(a.attrs.href); };
    select[linkKey(p)] = [a];
    nav[id] = a;
  });
  const gear = mk('a', 'gear', { shown: phone });
  gear.attrs.href = '/demo/settings?v=' + visit;
  gear.onClick = () => { log.navs.push(gear.attrs.href); };
  select['.app-topbar__gear'] = [gear];
  const trigger = mk('button', 'account-menu-trigger', { shown: !phone });
  const menu = mk('div', 'account-menu', { hidden: true });
  const menuItem = mk('a', 'account-item-settings', { shown: false });
  menuItem.attrs.href = '/demo/settings?v=' + visit;
  menuItem.onClick = () => { log.navs.push(menuItem.attrs.href); };
  select['#account-menu-trigger'] = [trigger];
  select['#account-menu a[href^="/demo/settings"]'] = settingsItem ? [menuItem] : [];
  // The real trigger stops its own click, as account-menu.js does.
  trigger.onClick = (event) => {
    event.stopPropagation();
    menu.hidden = !menu.hidden;
    menuItem.shown = !menu.hidden;
  };
  if (menuCloser) {
    // account-menu.js: a click on the document outside the trigger and the menu
    // closes the menu.
    docListeners.push({ type: 'click', fn: (e) => {
      if (e.target !== trigger && e.target !== menuItem && !menu.hidden) { menu.hidden = true; menuItem.shown = false; }
    } });
  }
  const toast = mk('div', 'toast', { hidden: true });
  const officialItem = mk('li', 'official-item');
  select['#official-list .official-item'] = [officialItem];
  select['#person-header'] = [mk('section', 'person-header')];
  select['#settings-activity-section'] = [mk('section', 'settings-activity-section')];
  const activityRow = mk('a', 'settings-activity-row');
  activityRow.attrs.href = '/demo/activity?v=' + visit;
  activityRow.onClick = () => { log.navs.push(activityRow.attrs.href); };
  select['#settings-activity-box a.place-row[href^="/demo/activity"]'] = [activityRow];
  select['nav.activity-hub'] = [mk('nav', 'activity-hub')];
  const link = mk('a', 'watch-tour', { hidden: true });
  link.attrs.href = '/demo?from=welcome';
  select['.demo-strip__tour'] = [link];
  const exit = mk('a', 'exit-demo');
  select['.demo-strip__exit'] = [exit];

  const state = { reports: [] };
  const subscribers = [];
  const pinalert = {
    state,
    subscribe(fn) {
      subscribers.push(fn);
      return () => { const i = subscribers.indexOf(fn); if (i !== -1) { subscribers.splice(i, 1); } };
    },
    setText(node, value) { node.textContent = value; log.words = (log.words || []).concat([[node.id, value]]); }
  };

  Object.assign(doc, {
    body,
    documentElement: root,
    getElementById(id) { return all.find((e) => e.id === id && e.isConnected) || null; },
    querySelector(sel) {
      if (sel === 'main[data-demo="1"]') { return null; }
      return (select[sel] || [])[0] || null;
    },
    querySelectorAll(sel) { return (select[sel] || []).slice(); },
    elementFromPoint(x, y) { return typeof m.hitFn === "function" ? m.hitFn(x, y) : null; },
    createElement(tag) { return new El(tag); },
    addEventListener(type, fn) { docListeners.push({ type, fn }); log.docAdds.push(type); },
    removeEventListener(type, fn) {
      const i = docListeners.findIndex((l) => l.type === type && l.fn === fn);
      if (i !== -1) { docListeners.splice(i, 1); }
    }
  });

  const stepsStub = {
    setTourPlaying(on) { log.tourPlaying.push(on); },
    arrivedParam(name) { return Object.hasOwn(params, name) ? params[name] : null; },
    pageVisit() { return demoPage ? visit : null; }
  };

  const win = {
    Pinalert: pinalert,
    PinalertDemoSteps: steps ? stepsStub : undefined,
    innerHeight: 800,
    innerWidth: 390,
    location: { pathname: path },
    setTimeout(fn, ms) {
      const id = nextTimer;
      nextTimer += 1;
      timers.push({ id, due: now + (ms || 0), fn });
      return id;
    },
    clearTimeout(id) {
      const i = timers.findIndex((t) => t.id === id);
      if (i !== -1) { timers.splice(i, 1); }
    },
    matchMedia(q) { return { matches: reduced && q.includes('prefers-reduced-motion') }; },
    addEventListener(type, fn, capture) { winListeners.push({ type, fn, capture: capture === true }); log.winAdds.push(type); },
    removeEventListener(type, fn, capture) {
      const i = winListeners.findIndex((l) => l.type === type && l.fn === fn && l.capture === (capture === true));
      if (i !== -1) { winListeners.splice(i, 1); }
    }
  };
  win.window = win;
  // A ResizeObserver that reports a size change when the test says so.
  const observers = [];
  class FakeResizeObserver {
    constructor(cb) { this.cb = cb; this.targets = []; this.disconnected = false; observers.push(this); }
    observe(target) { this.targets.push(target); }
    disconnect() { this.disconnected = true; }
  }
  const sandbox = { window: win, document: doc, Event: FakeEvent };
  if (withResizeObserver) { sandbox.ResizeObserver = FakeResizeObserver; }
  vm.createContext(sandbox);

  // ---- The world of steps 3 to 7 ----
  const W = { near: 31, nearer: 32, far: 41, openId: null };
  const parts = {};
  const part = (key, tag, id, extra = {}) => {
    parts[key] = mk(tag, id, { shown: false, ...extra });
    return parts[key];
  };
  // km is the feed item's own distance_km. The page marks a row Too far to vote
  // beyond 1 km (votes.js decides that on the real page; here the row's mark is
  // drawn by the sandbox from the same number).
  const reportAt = (id, km, comments, extra = {}) => ({
    id, is_own_report: false, view: 'active', latitude: 16.5424, longitude: 80.6386, distance_km: km,
    comment_count: comments, your_vote: null, your_resolution: null, confirmed_by_people: false, ...extra
  });
  const worldRows = {};
  const bellList = mk('div', 'bell-list', { hidden: true });
  const bellTrigger = mk('button', 'bell-trigger');
  const bellRow = mk('li', 'bell-row-1', { shown: false });
  const bellClose = mk('button', 'bell-close');
  const setBell = (open) => { bellList.hidden = !open; bellRow.shown = open && bellRows; };
  let noteWords = '';
  const hideParts = () => { Object.values(parts).forEach((p) => { p.shown = false; }); };
  const closeReport = () => { hideParts(); W.openId = null; };
  const openReport = (id) => {
    hideParts();
    W.openId = id;
    parts.popup.shown = true;
    const own = id === reportId;
    select[OPEN + ' .trust-card'] = [own ? card : parts.card2];
    card.shown = own;
    parts.card2.shown = !own;
    parts.close.shown = true;
    if (id === W.near || id === W.nearer) {
      parts.nearConfirm.shown = true;
      parts.nearResolve.shown = true;
      parts.note.shown = false;
    }
    if (id === W.far) {
      parts.farConfirm.shown = true;
      parts.farDispute.shown = true;
      parts.farResolve.shown = true;
      parts.note.shown = true;
      parts.note.textContent = noteWords;
    }
    if (layout === 'laptop') {
      parts.openFull.shown = true;
      parts.timeline.shown = false;
      parts.toggle.shown = false;
      parts.comments.shown = false;
    } else {
      parts.timeline.shown = true;
      parts.toggle.shown = true;
      parts.comments.shown = false;
    }
  };
  const nearEntry = () => state.reports.find((r) => r.id === W.near);
  const notifyAll = () => { subscribers.slice().forEach((fn) => fn(state)); };
  if (world) {
    state.reports = reports || [
      reportAt(W.near, 0.12, 6),
      reportAt(W.nearer, 0.85, 2),
      reportAt(W.far, 1.5, 9)
    ];
    [W.near, W.nearer, W.far].forEach((id) => {
      const r = mk('li', 'row-' + id);
      r.onClick = () => openReport(id);
      worldRows[id] = r;
      select['#report-list li.report-row[data-report-id="' + id + '"]'] = [r];
      const entry = state.reports.find((x) => x.id === id);
      const mark = mk('span', 'far-mark-' + id, { shown: !!entry && entry.distance_km > 1 });
      select['#report-list li.report-row[data-report-id="' + id + '"] .report-row__far'] = [mark];
    });
    part('popup', 'div', 'popup');
    part('close', 'a', 'popup-close');
    part('card2', 'div', 'trust-card-2');
    part('nearConfirm', 'button', 'near-confirm-btn');
    part('nearResolve', 'button', 'near-resolve-btn');
    part('confirmResolve', 'button', 'near-resolve-yes-btn');
    part('takeback', 'div', 'near-takeback');
    part('farConfirm', 'button', 'far-confirm-btn');
    part('farDispute', 'button', 'far-dispute-btn');
    part('farResolve', 'button', 'far-resolve-btn');
    part('note', 'p', 'vote-note');
    part('openFull', 'button', 'open-full-btn');
    part('timeline', 'section', 'timeline');
    part('toggle', 'button', 'comments-toggle');
    part('comments', 'div', 'comments');
    part('commentsClose', 'button', 'comments-close-btn');
    noteWords = 'Too far to vote. You need to be within 1 km of this report.';
    select[OPEN] = [parts.popup];
    select[OPEN + ' a.leaflet-popup-close-button'] = [parts.close];
    select[OPEN + ' .vote-btn--confirm'] = [parts.nearConfirm, parts.farConfirm];
    select[OPEN + ' .vote-btn--dispute'] = [parts.farDispute];
    select[OPEN + ' .vote-btn--resolve'] = [parts.nearResolve, parts.farResolve];
    select[OPEN + ' .vote-btn--confirm-resolve'] = [parts.confirmResolve];
    select[OPEN + ' .vote-takeback'] = [parts.takeback];
    select[OPEN + ' .popup-card__actions > .vote-note'] = [parts.note];
    select[OPEN + ' .popup-card__open-report'] = [parts.openFull];
    select[OPEN + ' .report-page__timeline'] = [parts.timeline];
    select[OPEN + ' .report-page__comments-toggle'] = [parts.toggle];
    select[OPEN + ' .report-comments'] = [parts.comments];
    select[OPEN + ' .report-comments .comments__close-button'] = [parts.commentsClose];
    select['#bell-trigger'] = [bellTrigger];
    select['#bell-rows > li'] = [bellRow];
    select['#bell-list .bell-list__close'] = [bellClose];

    parts.close.onClick = closeReport;
    parts.nearConfirm.onClick = () => {
      if (confirmSetsState) { nearEntry().your_vote = 'confirm'; notifyAll(); }
    };
    parts.nearResolve.onClick = () => {
      parts.nearConfirm.shown = false;
      parts.nearResolve.shown = false;
      parts.confirmResolve.shown = true;
    };
    parts.confirmResolve.onClick = () => {
      parts.confirmResolve.shown = false;
      parts.takeback.shown = takebackShows;
      // The real toast of Mark resolved shows for toastMs and then goes.
      toast.hidden = false;
      win.setTimeout(() => { toast.hidden = true; }, toastMs);
      if (resolveSetsState) { nearEntry().view = 'resolved'; nearEntry().your_resolution = 'resolve'; notifyAll(); }
    };
    parts.openFull.onClick = () => {
      parts.openFull.shown = false;
      parts.timeline.shown = true;
      parts.toggle.shown = true;
      parts.comments.shown = commentsColumn;
      parts.commentsClose.shown = false;
    };
    parts.toggle.onClick = () => {
      parts.comments.shown = true;
      parts.commentsClose.shown = true;
    };
    parts.commentsClose.onClick = () => {
      parts.comments.shown = false;
      parts.commentsClose.shown = false;
    };
    bellTrigger.onClick = () => setBell(true);
    bellClose.onClick = () => setBell(false);
  }

  // The submit button: the real window posts through the Demo API and the app
  // raises the posted event; here the page does that by hand.
  const fireCreated = () => {
    if (world) {
      state.reports = state.reports.concat([{
        id: reportId, is_own_report: true, view: 'active', latitude: 16.5424, longitude: 80.6386, distance_km: 0,
        comment_count: 0, your_vote: null, confirmed_by_people: false
      }]);
    }
    docListeners.filter((l) => l.type === 'pinalert:report-posted')
      .forEach((l) => l.fn({ type: 'pinalert:report-posted', detail: { report: { id: reportId } } }));
    select[OPEN + ' .trust-card'] = [card];
    if (world) { openReport(reportId); }
  };
  submit.onClick = () => {
    if (postMode === 'now') {
      fireCreated();
    } else if (postMode === 'later') {
      win.setTimeout(fireCreated, 300);
    }
  };

  const m = {
    win, doc, log, state, body, root, rootProps, rootAttrs, select, shell, list, modal, title, laptopOpener,
    phoneOpener, tile, description, card, submit, link, exit, all, row, nav, gear, trigger, menu, menuItem, toast,
    activityRow, officialItem,
    // done is true once the tour has ended or has pressed a link to hand over to
    // the next page (it plays nothing more on this page then).
    done() { return !win.PinalertDemoTour.playing() || log.navs.length > 0; },
    docListeners, winListeners, subscribers,
    hitFn: null,
    get tour() { return win.PinalertDemoTour; },
    bar() { return all.find((e) => e.id === 'demo-tour' && e.isConnected) || null; },
    caption() { const c = all.find((e) => e.id === 'demo-tour-caption' && e.isConnected); return c ? c.textContent : null; },
    nextBtn() { return all.find((e) => e.id === 'demo-tour-next' && e.isConnected) || null; },
    stopBtn() { return all.find((e) => e.id === 'demo-tour-stop' && e.isConnected) || null; },
    ringed() { return all.filter((e) => e.classes.has(RING)); },
    // Added 2026-12-09: a look beat now shows its block with no ring (owner: the
    // ring sat on the words); pointed() is the viewed block, else the ringed control.
    pointed() { const v = win.PinalertDemoTour && win.PinalertDemoTour.viewed(); return v ? [v] : all.filter((e) => e.classes.has(RING)); },
    pending() { return timers.length; },
    now() { return now; },
    // advance moves the fake clock by ms, running every timer that falls due.
    advance(ms) {
      const target = now + ms;
      for (;;) {
        const due = timers.filter((t) => t.due <= target).sort((a, b) => a.due - b.due || a.id - b.id)[0];
        if (!due) { break; }
        timers.splice(timers.indexOf(due), 1);
        now = Math.max(now, due.due);
        due.fn();
      }
      now = target;
    },
    // advanceUntil steps the clock by 10 ms until test() holds, or fails.
    advanceUntil(test, limit = 120000) {
      let spent = 0;
      while (!test()) {
        if (spent >= limit) { assert.fail('the condition did not come within ' + limit + ' ms; beat ' + (win.PinalertDemoTour && win.PinalertDemoTour.beat())); }
        m.advance(10);
        spent += 10;
      }
      return spent;
    },
    observers,
    // resized tells every live observer of el that its size changed.
    resized(el) { observers.filter((o) => !o.disconnected && o.targets.includes(el)).forEach((o) => o.cb([{ target: el }])); },
    notify() { subscribers.slice().forEach((fn) => fn(state)); },
    // confirm makes the neighbours' votes reach the practice report. With the
    // world of steps 3 to 7 it keeps every other report of the feed state.
    confirm() {
      const mine = { id: reportId, is_own_report: true, view: 'active', confirmed_by_people: true };
      state.reports = world ? state.reports.filter((r) => r.id !== reportId).concat([mine]) : [mine];
      m.notify();
    },
    W, parts, worldRows, bellList, bellRow, bellTrigger, bellClose, openReport, closeReport, setBell,
    nearEntry,
    openId() { return W.openId; },
    keydown(init) {
      const event = {
        type: 'keydown', key: 'Tab', shiftKey: false, ...init, defaultPrevented: false, stopped: false,
        preventDefault() { this.defaultPrevented = true; },
        stopPropagation() { this.stopped = true; }
      };
      winListeners.filter((l) => l.type === 'keydown' && l.capture).forEach((l) => l.fn(event));
      return event;
    }
  };
  vm.runInContext(source, sandbox, { filename: 'demo-tour.js' });
  return m;
}

// timing is the script's own timing table, so the tests follow the numbers.
function timing() { return load().tour.TIMING; }

// atBeat runs a normal motion page until the tour is at the beat with this key.
function atBeat(m, key) {
  m.advanceUntil(() => m.tour.beat() === key);
}

// walkToEnd presses Next, with a short wait between presses for the page to
// answer, until a reduced motion tour is at the given beat (by default the last
// beat of Nearby, which presses the Official alerts place).
// Amended 2026-12-09 (plan 03): Nearby no longer ends with the closing words; its
// last beat presses the Official alerts place, and the closing words are on My
// activity (walkPage).
function walkToEnd(m, key = 'go-alerts', limit = 120) {
  for (let i = 0; i < limit && m.tour.beat() !== key; i += 1) {
    m.advance(200);
    if (m.toast && m.toast.hidden === false) { m.advance(9000); }
    m.nextBtn().click();
  }
  assert.equal(m.tour.beat(), key, 'the walk reached the ' + key + ' beat');
}

// loadPage loads the Demo page a hand over word names, as that hand over
// arrives: its path, the page's own visit in the address and the word.
const PAGE_PATHS = {
  start: '/demo', alerts: '/demo/alerts', profile: '/demo/profile', settings: '/demo/settings', activity: '/demo/activity',
  // Added 2026-12-09: the tour ends back on the map.
  end: '/demo'
};
function loadPage(key, opts = {}) {
  const { params = {}, ...rest } = opts;
  return load({ path: PAGE_PATHS[key], nearby: key === 'start' || key === 'end', ...rest, params: { v: VISIT, tour: key, ...params } });
}

// ---- The hooks ---------------------------------------------------------------

// Amended 2026-12-09: thirteen captions now (the tour ends back on the map).
test('hooks: the thirteen captions, the timing table and the pinned line', () => {
  const t = load().tour;
  assert.deepEqual(Array.from(t.CAPTIONS), CAPTIONS);
  assert.equal(t.PRACTICE_LINE, LINE);
  assert.equal(t.PRACTICE_LINE.length, 33);
  // Amended 2026-12-09: the owner asked for a slower tour; the pacing values
  // are about a third longer (was 1200, 1000, 500, 40, 2500, 2000, 3000; typing went to 50, since the fake clock steps by 10 ms) and
  // the wait caps are unchanged.
  assert.deepEqual(JSON.parse(JSON.stringify(t.TIMING)), {
    START_HOLD_MS: 1600, RING_MS: 1300, AFTER_MS: 700, TYPE_MS: 50, LOOK_MS: 3300, CONFIRMED_HOLD_MS: 2700,
    END_MS: 4000, FIND_POLL_MS: 150, FIND_WAIT_MS: 8000, POST_WAIT_MS: 10000, CONFIRM_WAIT_MS: 20000,
    TOAST_WAIT_MS: 9000
  });
  // Amended 2026-12-09: end added, the tour ends back on the map.
  assert.deepEqual(Array.from(t.HANDOVER_KEYS), ['start', 'alerts', 'profile', 'settings', 'activity', 'end']);
  // Amended 2026-12-09 (plan 02): the beat list now runs on through steps 3 to 7.
  assert.deepEqual(Array.from(t.beats()), [
    'post-open', 'post-flood', 'post-type', 'post-send', 'neighbours',
    'close-own', 'near-row', 'near-confirm',
    'close-near', 'far-row', 'far-note',
    'close-far', 'near-row-2', 'open-full', 'history', 'comments-open', 'comments', 'comments-close',
    'resolve', 'resolve-yes',
    'close-resolved', 'toast-gone', 'bell', 'bell-row', 'bell-close',
    'go-alerts'
  ]);
  // Amended 2026-12-09 (plan 03): Nearby ends by pressing the Official alerts
  // place; the other pages carry the rest of the order.
  assert.deepEqual(Array.from(loadPage('alerts').tour.beats()), ['alerts', 'go-profile']);
  assert.deepEqual(Array.from(loadPage('profile').tour.beats()),
    ['profile', 'go-settings-gear', 'settings-menu', 'go-settings-item']);
  assert.deepEqual(Array.from(loadPage('settings').tour.beats()), ['settings', 'go-activity']);
  // Amended 2026-12-09: My activity hands over to the map, where the tour ends.
  assert.deepEqual(Array.from(loadPage('activity').tour.beats()), ['activity', 'go-end']);
  assert.deepEqual(Array.from(loadPage('end').tour.beats()), ['end']);
  assert.deepEqual(Array.from(load({ path: '/demo/alerts', nearby: false }).tour.beats()), ['go-nearby']);
});

// ---- The start rule ------------------------------------------------------------

test('start: a fresh Nearby visit builds the bar, hides the step line and writes the first caption a tick later', () => {
  const m = load();
  const bar = m.bar();
  assert.ok(bar, 'the bar is in the page');
  assert.equal(bar.parentNode, m.body, 'the bar is a child of the body');
  assert.equal(bar.attrs.role, 'region');
  assert.equal(bar.attrs['aria-label'], 'Tour');
  const caption = bar.children[0];
  assert.equal(caption.attrs.role, 'status');
  assert.equal(caption.attrs['aria-live'], 'polite');
  assert.equal(m.caption(), '', 'the caption is empty while the bar arrives');
  assert.equal(m.nextBtn().hidden, true, 'Next shows only with Reduce motion');
  assert.equal(m.stopBtn().textContent, 'Stop');
  assert.deepEqual(m.log.tourPlaying, [true], 'the step line is told once, at once');
  assert.equal(m.rootAttrs['data-demo-tour'], '1');
  assert.ok(Object.hasOwn(m.rootProps, '--demo-tour-height'));
  assert.equal(m.link.hidden, true, 'Watch tour stays hidden while the tour plays');
  assert.equal(m.tour.playing(), true);
  m.advance(0);
  assert.equal(m.caption(), 'Post a report');
  assert.equal(m.log.clicks.length, 0, 'nothing is pressed at the start');
});

test('start: a visit the address already named plays nothing and shows Watch tour', () => {
  const m = load({ params: { v: VISIT } });
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.winListeners.length, 0, 'no keydown listener');
  assert.equal(m.docListeners.length, 0);
  assert.deepEqual(m.log.tourPlaying, []);
  m.advance(60000);
  assert.deepEqual(m.log.clicks, []);
  assert.equal(m.link.hidden, false);
});

test('start: a visit named by an other visit (an ended one) is a new world and plays', () => {
  const m = load({ params: { v: OTHER_VISIT } });
  assert.equal(m.tour.playing(), true);
  assert.ok(m.bar());
});

test('start: a post or a report in the address is an explicit intent and plays nothing', () => {
  for (const params of [{ post: '1' }, { report: '12' }, { post: '1', report: '3' }]) {
    const m = load({ params });
    assert.equal(m.bar(), null, JSON.stringify(params));
    assert.equal(m.winListeners.length, 0);
    m.advance(60000);
    assert.deepEqual(m.log.clicks, []);
    assert.equal(m.link.hidden, false);
  }
});

test('start: a page that is not the Demo does nothing at all', () => {
  const m = load({ demoPage: false });
  assert.equal(m.bar(), null);
  assert.equal(m.winListeners.length, 0);
  assert.equal(m.docListeners.length, 0);
  assert.equal(m.pending(), 0);
  assert.equal(m.link.hidden, true, 'nothing is shown');
  assert.equal(m.tour.playing(), false);
  assert.deepEqual(Array.from(m.tour.beats()), []);
});

test('start: a Demo page without Nearby and without a shown Nearby place shows Watch tour and plays nothing', () => {
  // Amended 2026-12-09 (plan 03): with the bar's Nearby place shown, a fresh
  // visit on such a page starts by pressing it (the next test).
  const m = load({ nearby: false, navLinks: false });
  assert.equal(m.bar(), null);
  assert.equal(m.link.hidden, false);
  assert.equal(m.winListeners.length, 0);
  m.advance(60000);
  assert.deepEqual(m.log.clicks, []);
});

test('start: without the step line script nothing happens', () => {
  const m = load({ steps: false });
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
});

// ---- Step 1: the post window ----------------------------------------------------

test('step 1: the shown opener is ringed, then pressed; the hidden one is never touched', () => {
  const m = load();
  const t = timing();
  m.advance(t.START_HOLD_MS - 1);
  assert.deepEqual(m.ringed(), [], 'no ring before the hold is over');
  m.advance(1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['open-phone']);
  m.advance(t.RING_MS - 1);
  assert.deepEqual(m.log.clicks, [], 'the ring shows RING_MS before the tap');
  m.advance(1);
  assert.deepEqual(m.log.clicks, ['open-phone']);
  assert.equal(m.modal.hidden, false);
  assert.deepEqual(m.ringed(), [], 'the ring goes with the tap');
});

test('step 1: the first beat waits for the first rows, then for the start hold', () => {
  const m = load({ rows: false });
  const t = timing();
  m.advance(3000);
  assert.deepEqual(m.ringed(), []);
  assert.equal(m.tour.beat(), 'post-open');
  m.select['#report-list li.report-row[data-report-id]'] = [m.row];
  m.advance(t.FIND_POLL_MS);
  m.advance(t.START_HOLD_MS - 1);
  assert.deepEqual(m.ringed(), []);
  m.advance(1);
  assert.equal(m.ringed().length, 1);
});

test('step 1: Flood is ringed and pressed after the window opens, each ring gone before the next', () => {
  const m = load();
  atBeat(m, 'post-flood');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['tile-flood']);
  m.advanceUntil(() => m.log.clicks.includes('tile-flood'));
  assert.equal(m.tile.attrs['aria-checked'], 'true');
  assert.deepEqual(m.log.violations, []);
});

test('step 1: the pinned line is typed one letter every TYPE_MS with one bubbling input event per letter', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'post-type');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['description']);
  assert.equal(m.description.value, '', 'nothing typed while the ring shows');
  m.advanceUntil(() => m.description.value.length === 1);
  const started = m.now();
  m.advance(t.TYPE_MS);
  assert.equal(m.description.value, LINE.slice(0, 2), 'one more letter after TYPE_MS');
  m.advanceUntil(() => m.description.value === LINE);
  assert.equal(m.now() - started, (LINE.length - 1) * t.TYPE_MS);
  assert.equal(m.log.inputs.length, LINE.length, 'one input event per letter');
  assert.ok(m.log.inputs.every((i) => i.bubbles === true));
  assert.deepEqual(m.log.inputs.map((i) => i.value), Array.from({ length: LINE.length }, (_, i) => LINE.slice(0, i + 1)));
  assert.deepEqual(m.ringed(), [], 'the ring goes when the line is done');
});

test('step 1: Post report is pressed last, and the post event moves the tour on', () => {
  const m = load();
  atBeat(m, 'post-send');
  m.advanceUntil(() => m.log.clicks.includes('submit-report'));
  assert.deepEqual(m.log.clicks, ['open-phone', 'tile-flood', 'submit-report']);
  m.advanceUntil(() => m.tour.beat() === 'neighbours');
  assert.equal(m.caption(), 'Neighbours confirm it');
});

test('step 1: a post that arrives later is waited for; one that never arrives ends the tour quietly', () => {
  const t = timing();
  const slow = load({ postMode: 'later' });
  slow.advanceUntil(() => slow.tour.beat() === 'neighbours');
  assert.equal(slow.tour.playing(), true);

  const refused = load({ postMode: 'never' });
  atBeat(refused, 'post-send');
  refused.advanceUntil(() => refused.log.clicks.includes('submit-report'));
  refused.advance(t.POST_WAIT_MS - 1000);
  assert.equal(refused.tour.playing(), true, 'still waiting inside the cap');
  refused.advance(2000);
  assert.equal(refused.tour.playing(), false, 'a refused post ends the tour');
  assert.equal(refused.bar(), null);
  assert.equal(refused.modal.hidden, false, 'the window stays for the visitor');
  assert.equal(refused.description.value, LINE, 'and so does the typed line');
  assert.ok(!refused.log.words || !refused.log.words.some((w) => w[1] === CAPTIONS[CAPTIONS.length - 1]), 'no end caption on a quiet end');
});

// ---- Step 2: the neighbours ------------------------------------------------------

test('step 2: the trust block is shown, nothing moves on until the report reads confirmed, then it holds', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  assert.deepEqual(m.pointed().map((e) => e.id), ['trust-card']);
  assert.equal(m.caption(), 'Neighbours confirm it');
  m.advance(8000);
  assert.equal(m.tour.beat(), 'neighbours', 'still waiting on the neighbours');
  m.state.reports = [{ id: 26, is_own_report: true, confirmed_by_people: false }];
  m.notify();
  m.advance(5000);
  assert.equal(m.tour.beat(), 'neighbours', 'a vote that does not confirm moves nothing');
  m.confirm();
  m.advance(t.CONFIRMED_HOLD_MS - 1);
  assert.equal(m.tour.beat(), 'neighbours', 'it holds so the words can be read');
  m.advance(1);
  // Amended 2026-12-09 (plan 02): the tour goes on to step 3 after the hold (it
  // used to reach the end beat here). The practice report is still open, so the
  // step 3 beat that follows is the one that closes it.
  assert.equal(m.tour.beat(), 'close-own');
  assert.equal(m.caption(), 'Confirm a report nearby');
});

test('step 2: an other report confirming does not count, only the practice report with the posted id', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.state.reports = [{ id: 99, confirmed_by_people: true }, { id: 26, confirmed_by_people: false }];
  m.notify();
  m.advance(10000);
  assert.equal(m.tour.beat(), 'neighbours');
});

test('step 2: a report already confirmed when the look begins is seen at once', () => {
  const m = load();
  m.state.reports = [{ id: 26, confirmed_by_people: true }];
  const t = timing();
  atBeat(m, 'neighbours');
  m.advance(t.CONFIRMED_HOLD_MS);
  assert.equal(m.tour.beat(), 'close-own', 'amended 2026-12-09 (plan 02): step 3 follows, it used to be end');
});

test('step 2: with no confirmation the tour moves on at CONFIRM_WAIT_MS and never waits longer', () => {
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  const began = m.now();
  m.advance(t.CONFIRM_WAIT_MS - 10);
  assert.equal(m.tour.beat(), 'neighbours');
  m.advance(10);
  assert.equal(m.tour.beat(), 'close-own', 'amended 2026-12-09 (plan 02): step 3 follows, it used to be end');
  assert.ok(m.now() - began <= t.CONFIRM_WAIT_MS);
});

test('step 2: the confirmation is seen even when the app never calls the subscriber for it', () => {
  // The app walks its subscribers by index and the practice watch of demo.js
  // leaves the walk at the confirmed moment, so the next subscriber misses that
  // one call (found in the browser look, 2026-12-09). A short poll covers it.
  const m = load();
  const t = timing();
  atBeat(m, 'neighbours');
  m.state.reports = [{ id: 26, is_own_report: true, confirmed_by_people: true }];
  m.advance(t.FIND_POLL_MS);
  m.advance(t.CONFIRMED_HOLD_MS);
  assert.equal(m.tour.beat(), 'close-own', 'amended 2026-12-09 (plan 02): step 3 follows, it used to be end');
});

test('step 2: a block that grows under the bar after it reads confirmed is scrolled clear', () => {
  // The trust block grows a frame after the state change (found in the phone
  // look, 2026-12-09): the check made at the moment of the change saw the old
  // size. The ringed block is watched for size changes instead.
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390, height: 52 };
  m.card.rect = { top: 500, bottom: 700, left: 16, right: 374, height: 200 };
  atBeat(m, 'neighbours');
  m.advance(500);
  assert.deepEqual(m.log.scrolls, [], 'clear of the bar while it reads the lead sentence');
  m.resized(m.card);
  assert.deepEqual(m.log.scrolls, [], 'a size change that stays clear moves nothing');
  m.confirm();
  m.advance(30);
  assert.deepEqual(m.log.scrolls, [], 'still the old size at the moment of the change');
  m.card.rect = { top: 500, bottom: 790, left: 16, right: 374, height: 290 };
  m.resized(m.card);
  assert.equal(m.log.scrolls.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(m.log.scrolls[0].opts)), { block: 'center', inline: 'nearest' });
});

test('the ring watch goes with the ring: a new ring, Stop and pagehide all disconnect it', () => {
  const live = (m) => m.observers.filter((o) => !o.disconnected && o.targets.some((t) => t !== m.bar()));
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(live(m).length, 1);
  m.confirm();
  m.advanceUntil(() => m.log.navs.length > 0);
  assert.equal(live(m).length, 0, 'the press of the Official alerts place has no ring left, so nothing is watched');

  const n = load();
  atBeat(n, 'neighbours');
  n.stopBtn().click();
  assert.equal(live(n).length, 0);
  assert.equal(n.observers.every((o) => o.disconnected), true, 'the bar observer goes too');

  const o = load();
  atBeat(o, 'neighbours');
  o.winListeners.filter((l) => l.type === 'pagehide').forEach((l) => l.fn({}));
  assert.equal(live(o).length, 0);
});

test('without a ResizeObserver the tour still runs, the block checked once when it is ringed', () => {
  const m = load({ withResizeObserver: false });
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390, height: 52 };
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.navs, ['/demo/alerts?v=' + VISIT + '&tour=alerts']);
});

test('step 2: the block is shown again when it is drawn anew while waiting', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load();
  atBeat(m, 'neighbours');
  assert.deepEqual(m.pointed().map((e) => e.id), ['trust-card']);
  m.card.parentNode.removeChild(m.card);
  const again = m.doc.createElement('div');
  again.id = 'trust-card-2';
  m.body.appendChild(again);
  m.select[OPEN + ' .trust-card'] = [again];
  m.advance(200);
  assert.deepEqual(m.pointed().map((e) => e.id), ['trust-card-2']);
});

test('step 2: the tour adds no subscription after the look and leaves none behind at the end', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(m.subscribers.length, 1);
  m.confirm();
  m.advance(10);
  assert.equal(m.subscribers.length, 0, 'the wait is over, so the subscription goes');
});

// ---- The end ----------------------------------------------------------------------

test('end: the closing words show for END_MS and then the tour cleans up like Stop', () => {
  // Amended 2026-12-09 (plan 03): the closing words are on My activity.
  // Amended 2026-12-09 again: they are back on the map (owner).
  const m = loadPage('end');
  const t = timing();
  atBeat(m, 'end');
  assert.deepEqual(m.ringed(), [], 'the ring of the last look is gone while the closing words show');
  assert.equal(m.caption(), CAPTIONS[CAPTIONS.length - 1]);
  // Amended 2026-12-09: on the map the end beat is the first beat, so atBeat
  // (a 10 ms step) lands up to 10 ms after it began; the margin is 20 ms.
  m.advance(t.END_MS - 20);
  assert.equal(m.tour.playing(), true);
  m.advance(20);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.link.hidden, false);
  assert.equal(m.pending(), 0);
});

test('end: the whole run in normal motion presses each control once, in order, in about 51 seconds when the neighbours take 8', () => {
  // Amended 2026-12-09 (plan 02): the run now goes through steps 3 to 7 too (it
  // used to end after the three presses of step 1), so the list of presses and
  // the planned time grew.
  const m = load();
  atBeat(m, 'neighbours');
  m.advance(8000);
  m.confirm();
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.clicks, [
    'open-phone', 'tile-flood', 'submit-report',
    'popup-close', 'row-31', 'near-confirm-btn',
    'popup-close', 'row-41',
    'popup-close', 'row-31', 'comments-toggle', 'comments-close-btn',
    'near-resolve-btn', 'near-resolve-yes-btn',
    'popup-close', 'bell-trigger', 'bell-close', 'nav-alerts'
  ]);
  assert.deepEqual(m.log.navs, ['/demo/alerts?v=' + VISIT + '&tour=alerts'], 'the last press hands over to Official alerts');
  assert.equal(m.description.value, LINE);
  assert.deepEqual(m.log.violations, []);
  // Amended 2026-12-09 (plan 03): the wait for the real toast and the press of
  // the Official alerts place add to the Nearby part.
  assert.ok(m.now() > 40000 && m.now() < 70000, 'ends within the planned time: ' + m.now());
  assert.deepEqual(m.ringed(), []);
});

// ---- Stop ---------------------------------------------------------------------------

test('stop: at any moment no timer fires afterwards and the page is left as it is', () => {
  for (const stopAt of [0, 1300, 2300, 3000, 4500, 5400, 5600, 7000, 8000]) {
    const m = load();
    m.advance(stopAt);
    m.stopBtn().click();
    const clicks = m.log.clicks.slice();
    const value = m.description.value;
    const inputs = m.log.inputs.length;
    const modalHidden = m.modal.hidden;
    assert.equal(m.pending(), 0, 'no timer is left at ' + stopAt);
    m.advance(120000);
    assert.deepEqual(m.log.clicks, clicks, 'nothing is pressed after Stop at ' + stopAt);
    assert.equal(m.description.value, value);
    assert.equal(m.log.inputs.length, inputs);
    assert.equal(m.modal.hidden, modalHidden, 'the window is left as it was');
    assert.deepEqual(m.ringed(), []);
    assert.equal(m.bar(), null);
    assert.ok(!Object.hasOwn(m.rootAttrs, 'data-demo-tour'));
    assert.ok(!Object.hasOwn(m.rootProps, '--demo-tour-height'));
    assert.deepEqual(m.log.tourPlaying, [true, false], 'told once each way');
    assert.equal(m.link.hidden, false);
    assert.equal(m.tour.playing(), false);
    assert.equal(m.tour.beat(), null);
  }
});

test('stop: the typed line stays where Stop found it', () => {
  const m = load();
  atBeat(m, 'post-type');
  m.advanceUntil(() => m.description.value.length === 12);
  m.stopBtn().click();
  m.advance(60000);
  assert.equal(m.description.value, LINE.slice(0, 12));
  assert.equal(m.modal.hidden, false);
});

test('stop: the hook stops the same way, and a second stop changes nothing', () => {
  const m = load();
  m.advance(2000);
  m.tour.stop();
  m.tour.stop();
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.bar(), null);
});

test('stop: the keydown, resize, pagehide and pageshow listeners go, so Tab is not taken any more', () => {
  const m = load();
  assert.ok(m.winListeners.some((l) => l.type === 'keydown' && l.capture));
  m.stopBtn().click();
  assert.deepEqual(m.winListeners.map((l) => l.type), []);
  assert.equal(m.docListeners.filter((l) => l.type === 'pinalert:report-posted').length, 0);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, false);
});

test('stop: focus that was on the bar goes to Watch tour; focus elsewhere is not moved', () => {
  const m = load();
  m.stopBtn().focus();
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.stopBtn().click();
  assert.equal(m.doc.activeElement, m.link);

  const n = load();
  n.exit.focus();
  n.log.focus.length = 0;
  n.stopBtn().click();
  assert.equal(n.doc.activeElement, n.exit);
  assert.deepEqual(n.log.focus, []);
});

test('stop: focus from the bar goes to the window title while the window is open and Watch tour cannot take it', () => {
  const m = load();
  atBeat(m, 'post-flood');
  m.link.shown = false;
  m.stopBtn().focus();
  m.stopBtn().click();
  assert.equal(m.doc.activeElement, m.title);
});

test('stop: Stop works while the post window is open', () => {
  const m = load();
  atBeat(m, 'post-type');
  assert.equal(m.modal.hidden, false);
  assert.equal(m.stopBtn().closest('[inert]'), null);
  m.stopBtn().click();
  assert.equal(m.tour.playing(), false);
  assert.equal(m.modal.hidden, false);
});

test('clicks on Next and Stop never reach a document bubble listener', () => {
  const m = load({ reduced: true });
  let seen = 0;
  m.doc.addEventListener('click', () => { seen += 1; });
  m.nextBtn().click();
  assert.equal(seen, 0);
  m.stopBtn().click();
  assert.equal(seen, 0);
  assert.equal(m.log.stopPropagation, 2);
});

// ---- Reduce motion --------------------------------------------------------------------

test('reduced motion: Next is shown, and nothing is pressed until Next is pressed', () => {
  const m = load({ reduced: true });
  assert.equal(m.nextBtn().hidden, false);
  m.advance(5000);
  assert.deepEqual(m.log.clicks, []);
  assert.deepEqual(m.ringed().map((e) => e.id), ['open-phone'], 'the ring is a steady outline on the next control');
  m.nextBtn().click();
  assert.deepEqual(m.log.clicks.filter((c) => c !== 'demo-tour-next'), ['open-phone']);
});

test('reduced motion: each Next press taps exactly one ringed control, the line is one write, and the end waits for Next', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load({ reduced: true });
  const pressed = () => m.log.clicks.filter((c) => c !== 'demo-tour-next');
  m.advance(5000);
  assert.deepEqual(pressed(), []);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone']);
  m.advance(60000);
  assert.deepEqual(pressed(), ['open-phone'], 'the next control only gets a ring and waits');
  assert.deepEqual(m.pointed().map((e) => e.id), ['tile-flood']);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone', 'tile-flood']);
  assert.deepEqual(m.pointed().map((e) => e.id), ['description']);
  assert.equal(m.description.value, '');
  m.nextBtn().click();
  assert.equal(m.description.value, LINE, 'the whole line in one write');
  assert.equal(m.log.inputs.length, 1, 'and one input event');
  assert.deepEqual(m.log.inputs[0], { value: LINE, bubbles: true });
  assert.deepEqual(m.pointed().map((e) => e.id), ['submit-report']);
  m.nextBtn().click();
  assert.deepEqual(pressed(), ['open-phone', 'tile-flood', 'submit-report']);
  assert.equal(m.tour.beat(), 'neighbours');
  assert.deepEqual(m.pointed().map((e) => e.id), ['trust-card']);
});

test('reduced motion: the neighbours beat waits for the confirmation before Next counts', () => {
  const m = load({ reduced: true });
  m.advance(timing().START_HOLD_MS + 100); // Amended 2026-12-09: past the start hold, not a fixed 1300 ms.
  for (let i = 0; i < 4; i += 1) { m.nextBtn().click(); }
  assert.equal(m.tour.beat(), 'neighbours');
  m.nextBtn().click();
  m.advance(5000);
  assert.equal(m.tour.beat(), 'neighbours', 'Next before the confirmation does nothing');
  m.confirm();
  m.advance(60000);
  assert.equal(m.tour.beat(), 'neighbours', 'confirmed, and still nothing moves until Next');
  m.nextBtn().click();
  // Amended 2026-12-09 (plan 02): Next now leads into step 3 (it used to reach the
  // end beat); the walk to the end is checked in the step 3 to 7 tests.
  assert.equal(m.tour.beat(), 'close-own');
  assert.equal(m.caption(), 'Confirm a report nearby');
  walkToEnd(m);
  assert.equal(m.caption(), 'Official alerts');
  m.advance(60000);
  assert.deepEqual(m.log.navs, [], 'the press of the Official alerts place waits for Next as well');
  m.nextBtn().click();
  assert.equal(m.log.navs.length, 1);
});

test('reduced motion: the next hook is the same as pressing Next', () => {
  const m = load({ reduced: true });
  m.advance(timing().START_HOLD_MS + 100); // Amended 2026-12-09: past the start hold, not a fixed 1300 ms.
  m.tour.next();
  assert.deepEqual(m.log.clicks, ['open-phone']);
});

test('reduced motion: Stop still works and clears everything', () => {
  const m = load({ reduced: true });
  m.advance(100);
  m.stopBtn().click();
  m.advance(60000);
  assert.deepEqual(m.log.clicks.filter((c) => c !== 'demo-tour-stop'), []);
  assert.equal(m.pending(), 0);
});

// ---- Tab -------------------------------------------------------------------------------

test('tab: with only Stop shown, Tab and Shift+Tab both land on Stop and the page does not see the key', () => {
  const m = load();
  m.advance(3000);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, true);
  assert.equal(e.stopped, true);
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.keydown({});
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.doc.activeElement = m.body;
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn());
});

test('tab: with Next shown, Tab goes Next then Stop then wraps, and Shift+Tab goes the other way', () => {
  const m = load({ reduced: true });
  m.body.focus();
  m.keydown({});
  assert.equal(m.doc.activeElement, m.nextBtn(), 'from outside, Tab goes to the first');
  m.keydown({});
  assert.equal(m.doc.activeElement, m.stopBtn());
  m.keydown({});
  assert.equal(m.doc.activeElement, m.nextBtn(), 'wraps forward');
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn(), 'wraps back');
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.nextBtn());
  m.doc.activeElement = m.body;
  m.keydown({ shiftKey: true });
  assert.equal(m.doc.activeElement, m.stopBtn(), 'from outside, Shift+Tab goes to the last');
});

test('tab: reaches Stop from inside the open window', () => {
  const m = load();
  atBeat(m, 'post-type');
  m.description.focus();
  assert.equal(m.doc.activeElement, m.description);
  const e = m.keydown({});
  assert.equal(e.defaultPrevented, true);
  assert.equal(m.doc.activeElement, m.stopBtn());
});

test('tab: no other key is taken', () => {
  const m = load();
  for (const key of ['Enter', 'Escape', 'a', ' ']) {
    const e = m.keydown({ key });
    assert.equal(e.defaultPrevented, false, key);
    assert.equal(e.stopped, false, key);
  }
});

// ---- A target that does not show, errors, the page going away -------------------------------

test('a target that never shows ends the tour quietly after FIND_WAIT_MS', () => {
  const t = timing();
  const m = load({ openerShown: true });
  m.phoneOpener.shown = false;
  m.advance(t.START_HOLD_MS + t.FIND_WAIT_MS - 200);
  assert.equal(m.tour.playing(), true);
  m.advance(t.FIND_POLL_MS * 3);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.clicks, []);
  assert.equal(m.link.hidden, false);
  assert.ok(!(m.log.words || []).some((w) => w[1] === CAPTIONS[CAPTIONS.length - 1]));
});

test('a control inside an inert part is not a target', () => {
  const t = timing();
  const m = load();
  m.phoneOpener.inert = true;
  m.advance(t.START_HOLD_MS + t.FIND_WAIT_MS + 1000);
  assert.equal(m.tour.playing(), false);
  assert.deepEqual(m.log.clicks, []);
});

test('an error inside a beat ends the tour quietly, never an uncaught error', () => {
  const m = load();
  m.phoneOpener.onClick = () => { throw new Error('the page broke'); };
  m.advance(120000);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.bar(), null);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  assert.equal(m.pending(), 0);
});

test('pagehide clears every timer and subscription; pageshow with persisted shows the stopped state and never resumes', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.equal(m.subscribers.length, 1);
  m.winListeners.filter((l) => l.type === 'pagehide').forEach((l) => l.fn({}));
  assert.equal(m.pending(), 0);
  assert.equal(m.subscribers.length, 0);
  const clicks = m.log.clicks.length;
  m.advance(120000);
  assert.equal(m.log.clicks.length, clicks);
  m.winListeners.filter((l) => l.type === 'pageshow').forEach((l) => l.fn({ persisted: true }));
  assert.equal(m.bar(), null);
  assert.equal(m.tour.playing(), false);
  assert.equal(m.link.hidden, false);
  assert.deepEqual(m.log.tourPlaying, [true, false]);
  m.advance(120000);
  assert.deepEqual(m.ringed(), []);
});

test('pageshow without persisted does nothing', () => {
  const m = load();
  m.winListeners.filter((l) => l.type === 'pageshow').forEach((l) => l.fn({ persisted: false }));
  assert.equal(m.tour.playing(), true);
});

// ---- The ring ------------------------------------------------------------------------------

test('the ring sits under the bar: a target that meets the bar is scrolled to the middle, with no smooth option', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.phoneOpener.rect = { top: 760, bottom: 790, left: 10, right: 100 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.equal(m.log.scrolls.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(m.log.scrolls[0].opts)), { block: 'center', inline: 'nearest' });
});

test('the ring: a target on screen and clear of the bar is not scrolled', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.log.scrolls, []);
});

test('the ring: a target off the screen is scrolled to the middle', () => {
  const m = load();
  m.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  m.phoneOpener.rect = { top: 1200, bottom: 1240, left: 10, right: 100 };
  m.advanceUntil(() => m.ringed().length === 1);
  assert.equal(m.log.scrolls.length, 1);
});

test('the ring: a target on the screen but under something else is scrolled to the middle (plan 02, 2026-12-09)', () => {
  // Found in the phone look: the Comments button was scrolled partly under the
  // page's own top row by the step before it, and the point at its middle was
  // not its own.
  const under = load();
  under.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  under.hitFn = () => under.body;
  under.advanceUntil(() => under.ringed().length === 1);
  assert.equal(under.log.scrolls.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(under.log.scrolls[0].opts)), { block: 'center', inline: 'nearest' });

  const own = load();
  own.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  own.hitFn = () => own.phoneOpener;
  own.advanceUntil(() => own.ringed().length === 1);
  assert.deepEqual(own.log.scrolls, [], 'the point belongs to the target');

  const child = load();
  child.bar().rect = { top: 748, bottom: 800, left: 0, right: 390 };
  const inner = child.doc.createElement('span');
  child.phoneOpener.appendChild(inner);
  child.hitFn = () => inner;
  child.advanceUntil(() => child.ringed().length === 1);
  assert.deepEqual(child.log.scrolls, [], 'the point belongs to a part of the target');
});

// ---- Replay ----------------------------------------------------------------------------------

test('replay: the script never rewrites the Watch tour link, and a second load with no visit starts again', () => {
  const m = load({ params: { from: 'welcome' } });
  const href = m.link.attrs.href;
  m.stopBtn().click();
  assert.equal(m.link.attrs.href, href, 'only hidden changes');
  assert.equal(m.link.hidden, false);
  const again = load({ params: { from: 'welcome' }, visit: OTHER_VISIT });
  assert.equal(again.tour.playing(), true);
  assert.equal(again.link.hidden, true);
  again.advance(0);
  assert.equal(again.caption(), 'Post a report');
});

// ---- Steps 3 to 7 (plan 02, 2026-12-09) ---------------------------------------------------------

// The rules ask the page two things: has the report a row, and does that row show
// the page's own Too far to vote mark. The sandbox says a row is far beyond 1 km
// of the feed item's own distance_km; the tour measures nothing itself
// (amended 2026-12-09: the tour's own great circle calculation and radius read
// are gone, the page's mark and the feed's distance field decide).
const ctxOf = (opts = {}) => ({
  hasRow: opts.hasRow || (() => true),
  isFar: opts.isFar || ((id) => ids.get(String(id)) > 1)
});
const ids = new Map();
const rep = (id, km, extra = {}) => {
  ids.set(String(id), km);
  return { id, is_own_report: false, view: 'active', distance_km: km, comment_count: 0, ...extra };
};
const CTX = ctxOf();

// beatLog walks a normal motion tour and records every beat once, with the
// caption it showed, until the tour ends.
function walkLog(m, limit = 200000) {
  const seen = [];
  let spent = 0;
  while (m.tour.playing() && spent < limit) {
    const key = m.tour.beat();
    if (key !== null && (seen.length === 0 || seen[seen.length - 1][0] !== key)) { seen.push([key, m.caption()]); }
    m.advance(10);
    spent += 10;
  }
  return seen;
}

test('near rule: the most comments win, ties go to the nearest, rows without the Too far mark only', () => {
  const t = load().tour;
  const near = (list, ctx = CTX) => t.nearReport(list, ctx);
  assert.equal(near([rep(1, 0.1, { comment_count: 2 }), rep(2, 0.4, { comment_count: 5 })]), '2');
  assert.equal(near([rep(1, 0.4, { comment_count: 3 }), rep(2, 0.1, { comment_count: 3 })]), '2', 'a tie goes to the nearest');
  assert.equal(near([rep(1, 0.1), rep(2, 0.4)]), '1', 'missing and zero counts tie on distance');
  assert.equal(near([rep(1, 0.1, { comment_count: undefined }), rep(2, 0.4, { comment_count: 1 })]), '2', 'a missing count is 0');
  assert.equal(near([rep(1, 2.5, { comment_count: 9 }), rep(2, 0.1, { comment_count: 1 })]), '2', 'a row marked Too far to vote is not near');
  assert.equal(near([rep(1, 2.5, { comment_count: 9 })]), null, 'nothing near gives null');
  assert.equal(near([]), null);
  assert.equal(near([rep(1, undefined), rep(2, 0.4)]), '2', 'a missing distance sorts last on a tie');
  assert.equal(near([rep(1, NaN), rep(2, 0.4)]), '2', 'an unreadable distance sorts last on a tie');
});

test('near rule: own, voted, disputed, past and rowless reports are skipped', () => {
  const t = load().tour;
  const base = { comment_count: 50 };
  const list = [
    rep(1, 0.1, { ...base, is_own_report: true }),
    rep(2, 0.1, { ...base, your_vote: 'confirm' }),
    rep(3, 0.1, { ...base, your_vote: 'dispute' }),
    rep(4, 0.1, { ...base, view: 'disputed' }),
    rep(5, 0.1, { ...base, view: 'past' }),
    rep(6, 0.1, { ...base, view: 'resolved' }),
    rep(7, 0.1, { ...base }),
    rep(8, 0.2, { comment_count: 1 })
  ];
  assert.equal(t.nearReport(list, ctxOf({ hasRow: (id) => String(id) !== '7' })), '8', 'the best one has no row, so the next goes');
  assert.equal(t.nearReport(list.slice(0, 6), CTX), null);
  assert.equal(t.nearReport([rep(9, 0.1, { your_vote: null })], CTX), '9');
});

test('far rule: the nearest report whose row shows Too far to vote, active, with a row, not the visitor\'s own', () => {
  const t = load().tour;
  const far = (list, ctx = CTX) => t.farReport(list, ctx);
  assert.equal(far([rep(1, 4), rep(2, 1.6), rep(3, 0.1)]), '2');
  assert.equal(far([rep(1, 0.1), rep(2, 0.5)]), null, 'nothing far gives null');
  assert.equal(far([rep(1, 1.6, { is_own_report: true }), rep(2, 4)]), '2');
  assert.equal(far([rep(1, 1.6, { view: 'past' }), rep(2, 1.6, { view: 'disputed' }), rep(3, 4)]), '3');
  assert.equal(far([rep(1, 1.6), rep(2, 4)], ctxOf({ hasRow: (id) => String(id) !== '1' })), '2');
  assert.equal(far([rep(1, 1.6, { your_vote: 'confirm' })]), '1', 'a vote does not make a report not far');
  assert.equal(far([rep(1, undefined, {}), rep(2, 4)], ctxOf({ isFar: () => true })), '2', 'a missing distance sorts last');
  assert.equal(far([]), null);
});

test('the rules take the page\'s Too far mark and the feed\'s distance, and measure nothing', () => {
  const t = load().tour;
  // The page decides what is far: the same distances give different answers
  // when the page marks other rows.
  const list = [rep(1, 0.4), rep(2, 0.9)];
  assert.equal(t.nearReport(list, ctxOf({ isFar: () => false })), '1');
  assert.equal(t.farReport(list, ctxOf({ isFar: () => false })), null);
  assert.equal(t.nearReport(list, ctxOf({ isFar: (id) => String(id) === '1' })), '2', 'the page marked row 1 far');
  assert.equal(t.farReport(list, ctxOf({ isFar: (id) => String(id) === '1' })), '1');
  assert.ok(!/Math\.asin|6371|vote-radius|data-fixed/.test(source.replace(/^\s*\/\/.*$/gm, '')), 'no geometry and no radius read in the script');
});

test('a row that is not shown is never chosen, near or far', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.worldRows[m.W.near].shown = false;
  m.confirm();
  m.advanceUntil(() => m.log.clicks.includes('near-confirm-btn'));
  assert.ok(!m.log.clicks.includes('row-31'), 'the hidden row of the best report is not pressed');
  assert.ok(m.log.clicks.includes('row-32'), 'the next near report is used');
  const none = load();
  atBeat(none, 'neighbours');
  none.worldRows[none.W.far].shown = false;
  none.confirm();
  none.advanceUntil(() => none.done());
  assert.ok(!none.log.clicks.includes('row-41'), 'no far row is shown, so none is pressed');
  const t = load().tour;
  const ctx = { hasRow: (id) => String(id) !== '1', isFar: () => false };
  assert.equal(t.nearReport([{ id: 1, is_own_report: false, view: 'active', comment_count: 9 }], ctx), null);
});

test('the rules refuse an unsafe report id, so it never enters a selector', () => {
  const t = load().tour;
  for (const id of ['0', '01', '12"]', '1e3', '', -4, 1234567890123456789012, null, undefined]) {
    assert.equal(t.nearReport([rep(id, 0.1)], CTX), null, String(id));
    assert.equal(t.farReport([rep(id, 4)], CTX), null, String(id));
  }
  assert.equal(t.nearReport([rep(123456789012345678, 0.1)], CTX), '123456789012345680', 'a long number is read as the page reads it');
});

test('steps 3 to 7: the beats run in order with their captions', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  const seen = walkLog(m);
  const expected = [
    ['neighbours', 'Neighbours confirm it'],
    ['close-own', 'Confirm a report nearby'], ['near-row', 'Confirm a report nearby'], ['near-confirm', 'Confirm a report nearby'],
    ['close-near', 'Too far to vote'], ['far-row', 'Too far to vote'], ['far-note', 'Too far to vote'],
    ['close-far', 'History and comments'], ['near-row-2', 'History and comments'],
    ['history', 'History and comments'], ['comments-open', 'History and comments'],
    ['comments', 'History and comments'], ['comments-close', 'History and comments'],
    ['resolve', 'Mark resolved'], ['resolve-yes', 'Mark resolved'],
    ['close-resolved', 'Your updates'], ['toast-gone', 'Your updates'], ['bell', 'Your updates'], ['bell-row', 'Your updates'],
    ['bell-close', 'Your updates'],
    ['go-alerts', 'Official alerts']
  ];
  assert.deepEqual(seen, expected, 'the phone has no Open full report beat');
});

test('steps 3 to 7: each target shows its ring before it is pressed, and only one ring is ever set', () => {
  const m = load();
  const ringsBeforeClicks = [];
  const clicksSeen = new Set();
  atBeat(m, 'neighbours');
  m.confirm();
  while (!m.done()) {
    m.advance(10);
    for (const id of m.log.clicks) {
      if (!clicksSeen.has(id + m.log.clicks.indexOf(id))) { clicksSeen.add(id + m.log.clicks.indexOf(id)); }
    }
    const ringed = m.ringed().map((e) => e.id);
    if (ringed.length) { ringsBeforeClicks.push(ringed[0]); }
  }
  for (const id of ['popup-close', 'row-31', 'near-confirm-btn', 'row-41', 'comments-toggle', 'comments-close-btn',
    'near-resolve-btn', 'near-resolve-yes-btn', 'bell-trigger', 'bell-close']) {
    assert.ok(ringsBeforeClicks.includes(id), id + ' was ringed before it was pressed');
  }
  assert.deepEqual(m.log.violations, []);
});

test('steps 3 to 7: the far report is only looked at, no vote button of it is ever pressed', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'far-note');
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['vote-note'], 'the Too far to vote line is ringed');
  m.advanceUntil(() => m.done());
  for (const id of ['far-confirm-btn', 'far-dispute-btn', 'far-resolve-btn']) {
    assert.ok(!m.log.clicks.includes(id), id + ' is never pressed');
  }
  assert.equal(m.nearEntry().your_vote, 'confirm');
});

test('steps 3 to 7: only a line that starts with Too far to vote is the far note', () => {
  const m = load();
  m.worldRows[41].onClick = () => { m.openReport(41); m.parts.note.textContent = 'Closed on purpose.'; };
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'far-note');
  m.advance(7000);
  assert.deepEqual(m.ringed(), [], 'another line is not rung');
  assert.equal(m.tour.playing(), true);
  m.advance(1200);
  assert.equal(m.tour.playing(), false, 'no such line: the tour ends quietly');
  assert.ok(!(m.log.words || []).some((w) => w[1] === CAPTIONS[CAPTIONS.length - 1]));
});

test('steps 3 to 7: the near report is chosen once and kept for step 5 and step 6', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'close-near');
  // Another report becomes the best candidate by the rule; the tour keeps its own pick.
  m.state.reports.find((r) => r.id === 32).comment_count = 99;
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.clicks.filter((c) => c.startsWith('row-')), ['row-31', 'row-41', 'row-31']);
  assert.equal(m.nearEntry().your_resolution, 'resolve');
  assert.equal(m.state.reports.find((r) => r.id === 32).your_resolution, null);
});

test('steps 3 to 7: Mark resolved is pressed on the nearby report only, never on the practice report', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.done());
  const practice = m.state.reports.find((r) => r.id === 26);
  assert.ok(!practice.your_resolution && practice.view === 'active', 'the practice report is untouched');
  assert.equal(m.nearEntry().view, 'resolved');
  assert.ok(m.log.clicks.indexOf('near-resolve-btn') > m.log.clicks.indexOf('row-31'));
});

test('steps 3 to 7: the laptop opens the full report into the panel, and the comments column that is open from the start is not toggled', () => {
  const m = load({ layout: 'laptop', commentsColumn: true });
  atBeat(m, 'neighbours');
  m.confirm();
  const seen = walkLog(m).map((s) => s[0]);
  assert.ok(seen.includes('open-full'));
  assert.ok(seen.includes('comments'), 'the column is looked at');
  assert.ok(!seen.includes('comments-open'), 'no beat opens a column that is open');
  assert.ok(!seen.includes('comments-close'), 'and none closes it');
  assert.ok(m.log.clicks.includes('open-full-btn'));
  assert.ok(!m.log.clicks.includes('comments-toggle'));
  assert.ok(!m.log.clicks.includes('comments-close-btn'));
  assert.ok(m.log.clicks.indexOf('open-full-btn') > m.log.clicks.lastIndexOf('row-41'));
});

test('steps 3 to 7: the comments are opened with their button and closed again where the tour opened them', () => {
  for (const layout of ['phone', 'laptop']) {
    const m = load({ layout });
    atBeat(m, 'neighbours');
    m.confirm();
    const seen = walkLog(m).map((s) => s[0]);
    assert.equal(seen.includes('open-full'), layout === 'laptop', layout);
    assert.ok(seen.includes('comments-open') && seen.includes('comments-close'), layout);
    const open = m.log.clicks.indexOf('comments-toggle');
    const close = m.log.clicks.indexOf('comments-close-btn');
    assert.ok(open !== -1 && close > open, layout + ': opened, then closed');
    assert.equal(m.parts.comments.shown, false, layout + ': closed again');
  }
});

test('steps 3 to 7: the phone report view is already the full report, so there is no Open full report press', () => {
  const m = load({ layout: 'phone' });
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.done());
  assert.ok(!m.log.clicks.includes('open-full-btn'));
});

test('steps 3 to 7: the full report waits for the card to be drawn before the Open full report check', () => {
  // The popup is marked open a moment before its content is in; a check made at
  // that moment would skip the laptop's Open full report.
  const m = load({ layout: 'laptop' });
  m.worldRows[31].onClick = () => {
    m.openReport(31);
    m.parts.card2.shown = false;
    m.parts.openFull.shown = false;
    m.win.setTimeout(() => { m.parts.card2.shown = true; m.parts.openFull.shown = true; }, 600);
  };
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.done());
  assert.ok(m.log.clicks.includes('near-confirm-btn'), 'the confirm waited for the card too');
  assert.ok(m.log.clicks.includes('open-full-btn'), 'the late button was found');
});

test('steps 3 to 7: nothing near ends the tour quietly at the near report, and nothing far at the far report', () => {
  const noNear = load({ reports: [rep(41, 1.5, { comment_count: 3 })] });
  atBeat(noNear, 'neighbours');
  noNear.confirm();
  noNear.advanceUntil(() => noNear.done());
  assert.ok(!noNear.log.clicks.includes('row-41'));
  assert.ok(!(noNear.log.words || []).some((w) => w[1] === CAPTIONS[CAPTIONS.length - 1]));

  const noFar = load({ reports: [rep(31, 0.12, { comment_count: 3 })] });
  atBeat(noFar, 'neighbours');
  noFar.confirm();
  noFar.advanceUntil(() => noFar.done());
  assert.ok(noFar.log.clicks.includes('near-confirm-btn'), 'the confirm still happened');
  assert.ok(!noFar.log.clicks.includes('near-resolve-btn'));
  assert.equal(noFar.bar(), null);
  assert.ok(!(noFar.log.words || []).some((w) => w[1] === CAPTIONS[CAPTIONS.length - 1]));
});

test('steps 3 to 7: a confirm that never shows in the state ends the tour quietly after FIND_WAIT_MS', () => {
  const t = timing();
  const m = load({ confirmSetsState: false });
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.log.clicks.includes('near-confirm-btn'));
  m.advance(t.FIND_WAIT_MS - 100);
  assert.equal(m.tour.playing(), true, 'still waiting for the vote to show');
  m.advance(200);
  assert.equal(m.tour.playing(), false);
  assert.ok(!m.log.clicks.includes('row-41'), 'nothing further is pressed');
});

test('steps 3 to 7: the take back block alone is enough for Yes, mark resolved, and so is the state alone', () => {
  for (const options of [{ resolveSetsState: false }, { takebackShows: false }]) {
    const m = load(options);
    atBeat(m, 'neighbours');
    m.confirm();
    m.advanceUntil(() => m.done());
    assert.ok(m.log.clicks.includes('bell-close'), JSON.stringify(options) + ': the tour went on to the bell');
  }
  const neither = load({ resolveSetsState: false, takebackShows: false });
  atBeat(neither, 'neighbours');
  neither.confirm();
  neither.advanceUntil(() => neither.done());
  assert.ok(!neither.log.clicks.includes('bell-trigger'), 'with no sign of the resolve the tour stops quietly');
});

test('steps 3 to 7: a close beat whose thing is already closed is skipped at once', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'bell-row');
  m.advanceUntil(() => m.pointed().length === 1);
  m.setBell(false);
  m.advanceUntil(() => m.tour.beat() === 'go-alerts');
  assert.ok(!m.log.clicks.includes('bell-close'), 'the list was closed by something else, so nothing is pressed');
  const nothingOpen = load();
  atBeat(nothingOpen, 'neighbours');
  nothingOpen.closeReport();
  nothingOpen.confirm();
  nothingOpen.advanceUntil(() => nothingOpen.tour.beat() === 'near-row');
  assert.equal(nothingOpen.log.clicks.filter((c) => c === 'popup-close').length, 0, 'no report is open, so close-own presses nothing');
});

test('steps 3 to 7: the bell waits for its list to open and its row to show', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load({ bellRows: false });
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'bell-row');
  m.advance(3000);
  assert.deepEqual(m.pointed(), [], 'no row yet, so no ring');
  assert.equal(m.tour.playing(), true);
  m.bellRow.shown = true;
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['bell-row-1']);
});

test('steps 3 to 7: Stop during step 5 leaves the open report and its comments as they are', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'comments');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.equal(m.parts.comments.shown, true);
  m.stopBtn().click();
  const clicks = m.log.clicks.length;
  m.advance(120000);
  assert.equal(m.log.clicks.length, clicks, 'nothing is pressed after Stop');
  assert.equal(m.parts.popup.shown, true, 'the report stays open');
  assert.equal(m.parts.comments.shown, true, 'and so do its comments');
  assert.deepEqual(m.ringed(), []);
  assert.equal(m.pending(), 0);
});

test('steps 3 to 7: Stop at any moment of the run leaves no timer, no ring and no further press', () => {
  for (const stopAt of [2000, 6000, 12000, 20000, 27000, 33000]) {
    const m = load();
    atBeat(m, 'neighbours');
    m.confirm();
    m.advance(stopAt);
    assert.equal(m.tour.playing(), true, 'the run is still going at ' + stopAt);
    m.stopBtn().click();
    const clicks = m.log.clicks.slice();
    m.advance(120000);
    assert.deepEqual(m.log.clicks, clicks, 'nothing pressed after Stop at ' + stopAt);
    assert.equal(m.pending(), 0);
    assert.deepEqual(m.ringed(), []);
    assert.equal(m.bar(), null);
  }
});

test('steps 3 to 7 with Reduce motion: every new beat waits for Next, one thing at a time', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = load({ reduced: true, layout: 'laptop' });
  const pressed = () => m.log.clicks.filter((c) => !c.startsWith('demo-tour-'));
  m.advance(timing().START_HOLD_MS + 100); // Amended 2026-12-09: past the start hold, not a fixed 1300 ms.
  for (let i = 0; i < 4; i += 1) { m.nextBtn().click(); }
  m.confirm();
  m.advance(100);
  m.nextBtn().click();
  assert.equal(m.tour.beat(), 'close-own');
  const keys = [];
  const clicksAt = [];
  while (m.tour.beat() !== 'go-alerts') {
    m.advance(500);
    if (m.tour.beat() === 'toast-gone') { m.advance(9000); m.advance(500); }
    const before = pressed().length;
    const key = m.tour.beat();
    keys.push(key);
    const ringed = m.pointed().map((e) => e.id);
    assert.equal(ringed.length, 1, key + ' has one ring waiting');
    m.advance(60000);
    assert.equal(pressed().length, before, key + ' presses nothing until Next');
    m.nextBtn().click();
    clicksAt.push(pressed().length - before);
    assert.ok(keys.length < 40, 'the walk ends');
  }
  assert.deepEqual(keys, ['close-own', 'near-row', 'near-confirm', 'close-near', 'far-row', 'far-note',
    'close-far', 'near-row-2', 'open-full', 'history', 'comments-open', 'comments', 'comments-close',
    'resolve', 'resolve-yes', 'close-resolved', 'bell', 'bell-row', 'bell-close']);
  assert.ok(clicksAt.every((n) => n === 0 || n === 1), 'each Next presses at most one control: ' + clicksAt);
  assert.equal(m.caption(), 'Official alerts');
  assert.deepEqual(m.pointed().map((e) => e.id), ['nav-alerts']);
  assert.deepEqual(m.log.navs, []);
  m.advance(60000);
  assert.deepEqual(m.log.navs, [], 'the press of the Official alerts place waits for Next');
});

test('steps 3 to 7 with Reduce motion: a Next press that closes the bell list (the page closes it on any click) skips Close', () => {
  const m = load({ reduced: true });
  m.advance(timing().START_HOLD_MS + 100); // Amended 2026-12-09: past the start hold, not a fixed 1300 ms.
  for (let i = 0; i < 4; i += 1) { m.nextBtn().click(); }
  m.confirm();
  m.advance(100);
  m.nextBtn().click();
  while (m.tour.beat() !== 'bell-row') {
    m.advance(300);
    m.nextBtn().click();
  }
  m.advance(500);
  assert.equal(m.bellList.hidden, false, 'the list is open at the row beat');
  // The page's own outside click rule runs before Next gets the click.
  m.setBell(false);
  m.nextBtn().click();
  assert.equal(m.tour.beat(), 'go-alerts', 'the close beat is skipped because the list is closed');
  assert.ok(!m.log.clicks.includes('bell-close'));
  assert.equal(m.tour.playing(), true);
});

// ---- The other pages and the hand over (plan 03, 2026-12-09) -------------------------------------

const HANDOVER_WORDS = ['start', 'alerts', 'profile', 'settings', 'activity'];
const FIRST_BEAT = { start: 'post-open', alerts: 'alerts', profile: 'profile', settings: 'settings', activity: 'activity' };
const FIRST_CAPTION = {
  start: 'Post a report', alerts: 'Official alerts', profile: 'Your profile', settings: 'Settings', activity: 'My activity'
};
// ownPress is the clicks that are not the bar's own buttons.
const ownPress = (m) => m.log.clicks.filter((c) => !c.startsWith('demo-tour-'));

test('hand over: each word on its own path with the page\'s own visit plays from that page\'s first beat', () => {
  for (const word of HANDOVER_WORDS) {
    const m = loadPage(word);
    assert.equal(m.tour.playing(), true, word);
    assert.equal(m.link.hidden, true, word + ': Watch tour waits while the tour plays');
    m.advance(0);
    assert.equal(m.tour.beat(), FIRST_BEAT[word], word);
    assert.equal(m.caption(), FIRST_CAPTION[word], word);
  }
});

test('hand over: a wrong path, a wrong visit, an unknown word, or the word with no visit plays nothing and shows Watch tour', () => {
  const cases = [
    ['a word on the wrong path', { path: '/demo/alerts', nearby: false, params: { v: VISIT, tour: 'profile' } }],
    ['the start word off Nearby', { path: '/demo/alerts', nearby: false, params: { v: VISIT, tour: 'start' } }],
    ['the start word on a page that is not Nearby', { path: '/demo', nearby: false, params: { v: VISIT, tour: 'start' } }],
    ['an other visit', { path: '/demo/alerts', nearby: false, params: { v: OTHER_VISIT, tour: 'alerts' } }],
    ['no visit (a reload address)', { path: '/demo/alerts', nearby: false, params: { tour: 'alerts' } }],
    ['an unknown word', { path: '/demo/alerts', nearby: false, params: { v: VISIT, tour: 'bell' } }],
    ['an empty word', { path: '/demo/alerts', nearby: false, params: { v: VISIT, tour: '' } }],
    ['a word with other letters', { path: '/demo/alerts', nearby: false, params: { v: VISIT, tour: 'Alerts' } }],
    ['a word on a list page', { path: '/demo/profile/followers', nearby: false, params: { v: VISIT, tour: 'profile' } }],
    ['a word on a settings list page', { path: '/demo/settings/blocked', nearby: false, params: { v: VISIT, tour: 'settings' } }],
    ['a word with a longer path', { path: '/demo/alerts/x', nearby: false, params: { v: VISIT, tour: 'alerts' } }]
  ];
  for (const [label, opts] of cases) {
    const m = load(opts);
    assert.equal(m.bar(), null, label);
    assert.equal(m.tour.playing(), false, label);
    assert.equal(m.link.hidden, false, label + ': Watch tour shows');
    assert.equal(m.winListeners.length, 0, label);
    m.advance(120000);
    assert.deepEqual(m.log.clicks, [], label);
    assert.deepEqual(Array.from(m.tour.beats()), [], label);
  }
});

test('hand over: the page never writes the word anywhere, only compares it with its five constants', () => {
  const m = loadPage('alerts', { params: { tour: 'alerts' } });
  m.advanceUntil(() => m.done());
  assert.ok(m.log.navs.every((h) => h.includes('tour=profile')), 'only the constant word of the next page is written');
  const code = source.split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n');
  assert.ok(!/arrivedParam\('tour'\)[^;]*(setAttribute|textContent|setWords)/.test(code));
});

test('fresh visit on a page other than Nearby: the tour starts by pressing the real Nearby place', () => {
  for (const p of ['/demo/alerts', '/demo/profile', '/demo/settings', '/demo/activity', '/demo/profile/followers', '/demo/settings/muted-people']) {
    const m = load({ path: p, nearby: false });
    assert.equal(m.tour.playing(), true, p);
    assert.equal(m.link.hidden, true, p);
    m.advance(0);
    assert.equal(m.tour.beat(), 'go-nearby', p);
    assert.equal(m.caption(), 'Post a report', p);
    m.advance(1);
    assert.deepEqual(m.ringed().map((e) => e.id), ['nav-nearby'], p + ': ringed first');
    assert.deepEqual(m.log.navs, [], p + ': not pressed yet');
    m.advance(timing().RING_MS);
    assert.deepEqual(m.log.navs, ['/demo?v=' + VISIT + '&tour=start'], p);
    assert.deepEqual(m.ringed(), [], p + ': the ring is gone after the press');
  }
});

test('fresh visit on a page other than Nearby: with no Nearby place shown, nothing plays, and it never polls for one', () => {
  const m = load({ path: '/demo/profile', nearby: false, navLinks: false });
  assert.equal(m.bar(), null);
  assert.equal(m.link.hidden, false);
  assert.equal(m.pending(), 0, 'no timer is waiting for the place to appear');
  m.nav['nav-nearby'].shown = true;
  m.advance(120000);
  assert.equal(m.bar(), null, 'a place that shows up later does not start the tour');
  // A post or a report in the address, or a visit the address named, plays nothing here either.
  for (const params of [{ post: '1' }, { report: '9' }, { v: VISIT }]) {
    const n = load({ path: '/demo/profile', nearby: false, params });
    assert.equal(n.bar(), null, JSON.stringify(params));
    assert.equal(n.link.hidden, false);
  }
});

test('go: the link gets exactly tour=<word> before any #, keeps v, from and steps, and is pressed once', () => {
  const m = loadPage('alerts');
  m.nav['nav-profile'].attrs.href = '/demo/profile?v=' + VISIT + '&from=welcome&steps=off#top';
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.navs, ['/demo/profile?v=' + VISIT + '&from=welcome&steps=off&tour=profile#top']);
  assert.deepEqual(ownPress(m), ['nav-profile']);
  // The link has its own address back right after the press, so a page that comes
  // back from the back button, and a later tap on the link, carry no word.
  assert.equal(m.nav['nav-profile'].attrs.href, '/demo/profile?v=' + VISIT + '&from=welcome&steps=off#top');
  // A word the link already had is replaced, never doubled.
  const n = loadPage('alerts');
  n.nav['nav-profile'].attrs.href = '/demo/profile?tour=old&v=' + VISIT + '&tour=other';
  n.advanceUntil(() => n.done());
  assert.deepEqual(n.log.navs, ['/demo/profile?v=' + VISIT + '&tour=profile']);
  // A link with no query gets one.
  const o = loadPage('alerts');
  o.nav['nav-profile'].attrs.href = '/demo/profile';
  o.advanceUntil(() => o.done());
  assert.deepEqual(o.log.navs, ['/demo/profile?tour=profile']);
});

test('go: every hand over press gives the link its own address back at once', () => {
  for (const word of ['alerts', 'profile', 'settings']) {
    const m = loadPage(word, { phone: true });
    const own = [m.nav['nav-profile'].attrs.href, m.gear.attrs.href, m.activityRow.attrs.href, m.nav['nav-alerts'].attrs.href];
    m.advanceUntil(() => m.done());
    assert.deepEqual([m.nav['nav-profile'].attrs.href, m.gear.attrs.href, m.activityRow.attrs.href, m.nav['nav-alerts'].attrs.href], own, word);
    assert.ok(m.log.navs[0].includes('tour='), word + ': the press itself carried the word');
  }
  const n = load();
  atBeat(n, 'neighbours');
  n.confirm();
  n.advanceUntil(() => n.done());
  assert.equal(n.nav['nav-alerts'].attrs.href, '/demo/alerts?v=' + VISIT);
  assert.ok(n.log.navs[0].endsWith('&tour=alerts'));
  const l = loadPage('profile', { phone: false });
  l.advanceUntil(() => l.done());
  assert.equal(l.menuItem.attrs.href, '/demo/settings?v=' + VISIT);
  assert.ok(l.log.navs[0].endsWith('&tour=settings'));
});

test('go: after the press nothing more runs on the page', () => {
  for (const word of ['alerts', 'profile', 'settings']) {
    const m = loadPage(word);
    m.advanceUntil(() => m.done());
    const clicks = m.log.clicks.slice();
    const navs = m.log.navs.slice();
    m.advance(120000);
    assert.deepEqual(m.log.clicks, clicks, word + ': no press after the hand over');
    assert.deepEqual(m.log.navs, navs, word);
    assert.equal(m.pending(), 0, word + ': no timer left');
    assert.deepEqual(m.ringed(), [], word);
    assert.equal(m.subscribers.length, 0, word);
  }
});

test('go: only a Demo link is rewritten and pressed; any other address ends the tour quietly', () => {
  for (const href of ['https://example.com/demo/profile?v=x', '//evil.example/demo/profile', '/demonic?v=x', '/login', '', 'javascript:void(0)']) {
    const m = loadPage('alerts');
    m.nav['nav-profile'].attrs.href = href;
    m.advanceUntil(() => !m.tour.playing());
    assert.deepEqual(m.log.navs, [], JSON.stringify(href));
    assert.equal(m.nav['nav-profile'].attrs.href, href, 'the address is left exactly as it was');
    assert.equal(m.link.hidden, false);
    assert.equal(m.bar(), null);
  }
});

test('go: a link that never shows ends the tour quietly after FIND_WAIT_MS', () => {
  const m = loadPage('alerts', { navLinks: false });
  m.advanceUntil(() => !m.tour.playing());
  assert.deepEqual(m.log.navs, []);
  assert.equal(m.bar(), null);
});

test('official alerts: the first card is looked at, then the Profile place is pressed with tour=profile', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = loadPage('alerts');
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['official-item']);
  const t = timing();
  const at = m.now();
  m.advanceUntil(() => m.tour.beat() === 'go-profile');
  assert.ok(m.now() - at >= t.LOOK_MS - 10, 'the card is held for a moment');
  assert.equal(m.caption(), 'Your profile');
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.navs, ['/demo/profile?v=' + VISIT + '&tour=profile']);
});

test('official alerts: the cards are waited for, and a list that stays empty ends the tour quietly', () => {
  const m = loadPage('alerts');
  m.select['#official-list .official-item'] = [];
  m.advance(3000);
  assert.deepEqual(m.ringed(), [], 'nothing to ring yet');
  assert.equal(m.tour.playing(), true);
  m.select['#official-list .official-item'] = [m.officialItem];
  m.advanceUntil(() => m.ringed().length === 1);
  const n = loadPage('alerts');
  n.select['#official-list .official-item'] = [];
  n.advanceUntil(() => !n.tour.playing());
  assert.deepEqual(n.log.navs, []);
});

test('profile on the phone: the gear is pressed and the person menu is never touched', () => {
  const m = loadPage('profile');
  m.advanceUntil(() => m.done());
  assert.deepEqual(ownPress(m), ['gear']);
  assert.deepEqual(m.log.navs, ['/demo/settings?v=' + VISIT + '&tour=settings']);
  assert.equal(m.menu.hidden, true);
  assert.equal(m.caption(), 'Settings');
});

test('profile on the laptop: the person menu is opened, then its Settings item is pressed; the gear is never touched', () => {
  const m = loadPage('profile', { phone: false });
  m.advanceUntil(() => m.tour.beat() === 'settings-menu');
  m.advanceUntil(() => m.ringed().length === 1);
  assert.deepEqual(m.ringed().map((e) => e.id), ['account-menu-trigger']);
  assert.equal(m.menu.hidden, true);
  m.advanceUntil(() => m.done());
  assert.deepEqual(ownPress(m), ['account-menu-trigger', 'account-item-settings']);
  assert.deepEqual(m.log.navs, ['/demo/settings?v=' + VISIT + '&tour=settings']);
  assert.equal(m.caption(), 'Settings');
});

test('profile on the laptop: the Settings item waits for the menu to be open and is ringed before it is pressed', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = loadPage('profile', { phone: false });
  const seen = [];
  while (!m.done() && m.now() < 60000) {
    m.advance(50);
    const ringed = m.pointed().map((e) => e.id).join();
    if (ringed && seen[seen.length - 1] !== ringed) { seen.push(ringed); }
  }
  assert.deepEqual(seen, ['person-header', 'account-menu-trigger', 'account-item-settings']);
});

test('profile: a laptop whose menu never opens ends the tour quietly', () => {
  const m = loadPage('profile', { phone: false });
  m.trigger.onClick = () => {};
  m.advanceUntil(() => !m.tour.playing());
  assert.deepEqual(m.log.navs, []);
  assert.equal(m.link.hidden, false);
});

test('profile: with neither the gear nor the person button the tour ends quietly on that page', () => {
  const m = loadPage('profile', { phone: false });
  m.trigger.shown = false;
  m.advanceUntil(() => !m.tour.playing());
  assert.deepEqual(m.log.navs, []);
  assert.equal(m.link.hidden, false);
});

test('reduced motion on the laptop: a Next press while the person menu is open leaves it open, so the Settings item is found', () => {
  const m = loadPage('profile', { phone: false, reduced: true, menuCloser: true });
  // The stand-in for account-menu.js really does close the menu on an outside press.
  m.trigger.click();
  assert.equal(m.menu.hidden, false);
  m.exit.click();
  assert.equal(m.menu.hidden, true, 'the stand-in closes the menu on a press outside it');
  m.advance(100);
  let opened = false;
  for (let i = 0; i < 40 && m.log.navs.length === 0; i += 1) {
    m.advance(300);
    if (m.tour.beat() === 'go-settings-item') {
      assert.equal(m.menu.hidden, false, 'the menu is open at the item beat');
      opened = true;
    }
    m.nextBtn().click();
    if (opened && m.log.navs.length === 0) { assert.equal(m.menu.hidden, false, 'a Next press never closes the menu'); }
  }
  assert.equal(opened, true);
  assert.deepEqual(m.log.navs, ['/demo/settings?v=' + VISIT + '&tour=settings']);
});

test('settings: the activity section is looked at, then the My activity row is pressed with tour=activity', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = loadPage('settings');
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['settings-activity-section']);
  assert.equal(m.caption(), 'Settings');
  m.advanceUntil(() => m.tour.beat() === 'go-activity');
  assert.equal(m.caption(), 'My activity');
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['settings-activity-row']);
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.navs, ['/demo/activity?v=' + VISIT + '&tour=activity']);
});

// Amended 2026-12-09: My activity now goes back to the map with the word end;
// the closing words show there (see the end tests).
test('my activity: the hub is looked at, then the Nearby place is pressed with tour=end', () => {
  // Amended 2026-12-09: look beats show their block with no ring, so this
  // test follows what the tour points at (pointed) rather than the ring.
  const m = loadPage('activity');
  m.advanceUntil(() => m.pointed().length === 1);
  assert.deepEqual(m.pointed().map((e) => e.id), ['activity-hub']);
  assert.equal(m.caption(), 'My activity');
  m.advanceUntil(() => m.tour.beat() === 'go-end');
  assert.equal(m.caption(), 'Back to the map');
  m.advanceUntil(() => m.log.navs.length === 1);
  assert.deepEqual(m.log.navs, ['/demo?v=' + VISIT + '&tour=end']);
});

test('every page: Stop at any moment leaves the page as it is, and nothing runs afterwards', () => {
  // Amended 2026-12-09: the end on the map is checked too.
  for (const word of ['alerts', 'profile', 'settings', 'activity', 'end']) {
    for (const stopAt of [0, 400, 1500, 3000, 4500, 7000]) {
      const m = loadPage(word, { phone: word !== 'profile' || stopAt % 2 === 0 });
      m.advance(stopAt);
      if (!m.tour.playing()) { continue; }
      m.stopBtn().click();
      const clicks = m.log.clicks.slice();
      m.advance(120000);
      assert.deepEqual(m.log.clicks, clicks, word + ' at ' + stopAt);
      assert.equal(m.pending(), 0, word + ' at ' + stopAt);
      assert.equal(m.bar(), null);
      assert.equal(m.link.hidden, false);
      assert.deepEqual(m.ringed(), []);
    }
  }
});

test('every page: Next under Reduce motion presses one thing at a time and the closing words wait for Next', () => {
  // Amended 2026-12-09: My activity hands over too; the closing words are on the map.
  for (const word of ['alerts', 'profile', 'settings', 'activity', 'end']) {
    const m = loadPage(word, { reduced: true, phone: false });
    m.advance(100);
    let guard = 0;
    let lastCaption = null;
    while (m.tour.playing() && m.log.navs.length === 0 && guard < 20) {
      guard += 1;
      const before = ownPress(m).length;
      m.advance(30000);
      lastCaption = m.caption();
      assert.equal(ownPress(m).length, before, word + ': nothing is pressed without Next');
      m.nextBtn().click();
      assert.ok(ownPress(m).length - before <= 1, word + ': at most one press per Next');
    }
    if (word === 'end') {
      assert.equal(lastCaption, CAPTIONS[CAPTIONS.length - 1], 'the closing words waited for the last Next');
      assert.equal(m.tour.playing(), false);
    } else {
      assert.equal(m.log.navs.length, 1, word + ' hands over to the next page');
    }
  }
});

test('the real toast of Mark resolved is waited for before the bell opens, and never touched', () => {
  const m = load();
  atBeat(m, 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.tour.beat() === 'toast-gone');
  assert.equal(m.toast.hidden, false, 'the real toast is still up');
  assert.deepEqual(m.ringed(), [], 'nothing is ringed while waiting');
  m.advanceUntil(() => m.log.clicks.includes('bell-trigger'));
  assert.equal(m.toast.hidden, true, 'the bell opened only once the toast had gone');
  assert.ok(!m.log.clicks.includes('toast'), 'the toast is never pressed');
});

test('the toast wait ends at its cap when the toast stays, and at once when there is no toast', () => {
  const t = timing();
  const stuck = load({ toastMs: 10 * 60 * 1000 });
  atBeat(stuck, 'neighbours');
  stuck.confirm();
  stuck.advanceUntil(() => stuck.tour.beat() === 'toast-gone');
  const at = stuck.now();
  stuck.advanceUntil(() => stuck.tour.beat() === 'bell');
  assert.ok(stuck.now() - at <= t.TOAST_WAIT_MS + 20, 'never waits longer than its cap: ' + (stuck.now() - at));
  assert.ok(stuck.now() - at >= t.TOAST_WAIT_MS - 20);

  const none = load();
  atBeat(none, 'neighbours');
  none.confirm();
  none.advanceUntil(() => none.tour.beat() === 'toast-gone');
  none.toast.hidden = true;
  const from = none.now();
  none.advanceUntil(() => none.tour.beat() === 'bell');
  assert.ok(none.now() - from <= 200, 'with no toast the bell comes at once');
});

// ---- No requests, no storage ---------------------------------------------------------------------

test('the script sends nothing, stores nothing and holds no markup string', () => {
  const code = source.split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n');
  for (const word of ['fetch(', 'XMLHttpRequest', 'sendBeacon', '/api/', 'localStorage', 'sessionStorage', 'indexedDB',
    'document.cookie', 'innerHTML', 'insertAdjacentHTML', 'history.back', 'history.go', 'location.', 'showModal',
    'bell-clear']) {
    assert.ok(!code.includes(word), 'the script must not use ' + word);
  }
  // The sandbox defines no request API; a whole run works with none.
  const m = load();
  m.advanceUntil(() => m.tour.beat() === 'neighbours');
  m.confirm();
  m.advanceUntil(() => m.done());
  assert.deepEqual(m.log.errors, []);
});

test('look beats show their block with no ring; only a control about to be pressed is ringed (2026-12-09)', () => {
  const m = load();
  atBeat(m, 'neighbours');
  assert.deepEqual(m.ringed(), [], 'the trust block gets no ring');
  assert.deepEqual(m.pointed().map((e) => e.id), ['trust-card'], 'but it is the block shown');
  const p = loadPage('settings');
  p.advanceUntil(() => p.pointed().length === 1);
  assert.deepEqual(p.ringed(), []);
  p.advanceUntil(() => p.ringed().length === 1);
  assert.deepEqual(p.ringed().map((e) => e.id).length, 1, 'the row to press is ringed');
  assert.equal(p.tour.viewed(), null);
});
