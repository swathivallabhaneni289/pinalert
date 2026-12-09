// demo-tour.js: the Demo plays itself as a guided tour (quick 261209-2jt,
// 2026-12-09; owner: "maybe we just automate it and just show everything around
// the main important features").
//
// A fresh Demo visit starts the tour by itself on the Demo's Nearby page. A bar
// at the bottom holds one short caption and a Stop button, a steady ring marks
// the real control the tour is about to press, and then the tour presses it:
// the real Post a report opener, the Flood tile, the description box (typed
// letter by letter) and Post report. The practice report goes through the real
// window and the Demo API exactly as a visitor's would, and the tour then waits
// on the real feed until the pretend neighbours have made it Confirmed.
//
// What it never does:
//   - it sends no request of any kind and names no address of the real API: it
//     only presses controls that already send to the visit's own Demo base;
//   - it writes nothing to the browser (no storage, no cookie) and never goes
//     back in history;
//   - it sets words as text only, through created elements.
//
// Stop is always there. Over the post window too: the bar's id is exempt from
// the page lock (app.js LOCK_EXEMPT_IDS), and Tab is kept on the bar's buttons
// while the tour plays, so Stop is reachable by keyboard through every trap.
// Stopping, or the end, leaves every page part exactly as the tour left it: an
// open window, a typed line, an open report.
//
// With Reduce motion on, nothing is pressed until Next is pressed, the line is
// typed in one write, and nothing moves: the ring is a steady outline in every
// mode, never a pointer.
//
// Plan 02 (steps 3 to 7) adds: confirming a nearby report, the Too far to vote
// line of a far report (looked at, never voted on), the full report with its
// history and comments, Mark resolved on the nearby report (never on the
// practice report, so the bell keeps its row) and the bell's Now confirmed row.
// Which reports are used is chosen by two rules over the app's own feed state
// (nearReport and farReport): a row the page marks Too far to vote is far, any
// other is near, and the feed item's own distance_km orders them. The tour
// measures nothing and never names a report id or report words.
//
// Plan 03 (2026-12-09) walks the other Demo pages: Official alerts, Profile,
// Settings and My activity. The tour crosses pages only by pressing the real
// Demo links of the same visit, after adding one hand over word to the link
// (tour=alerts, profile, settings, activity, end or start). A page honours that word
// only for its own visit and its own path; a reload drops it (demo.js
// dropVisit), so a reload never resumes a tour, it starts a fresh one: on
// Nearby at once, on any other Demo page by pressing the real Nearby place
// first.
//
// demo.js loads first and owns the address and the step line; this file reads
// the address through window.PinalertDemoSteps and hides the step line while it
// plays (setTourPlaying).
(function () {
  'use strict';

  // Amended 2026-12-09: the tour ends back on the map with closing words (owner).
  // The words of the bar, in the order the tour uses them. All thirteen are
  // declared here; each beat names its caption by index.
  var CAPTIONS = [
    'Post a report',
    'Neighbours confirm it',
    'Confirm a report nearby',
    'Too far to vote',
    'History and comments',
    'Mark resolved',
    'Your updates',
    'Official alerts',
    'Your profile',
    'Settings',
    'My activity',
    'Back to the map',
    "You're ready to help. Create your account and share only what you see."
  ];
  var END_CAPTION = 12;

  // The timing, in milliseconds. A ring shows RING_MS before its tap.
  // Amended 2026-12-09: the owner asked for a slower tour, so the pacing
  // values below are about a third longer; the wait caps are unchanged.
  var START_HOLD_MS = 1600;
  var RING_MS = 1300;
  var AFTER_MS = 700;
  var TYPE_MS = 50;
  var LOOK_MS = 3300;
  var CONFIRMED_HOLD_MS = 2700;
  var END_MS = 4000;
  var FIND_POLL_MS = 150;
  var FIND_WAIT_MS = 8000;
  var POST_WAIT_MS = 10000;
  var CONFIRM_WAIT_MS = 20000;
  var TIMING = {
    START_HOLD_MS: START_HOLD_MS,
    RING_MS: RING_MS,
    AFTER_MS: AFTER_MS,
    TYPE_MS: TYPE_MS,
    LOOK_MS: LOOK_MS,
    CONFIRMED_HOLD_MS: CONFIRMED_HOLD_MS,
    END_MS: END_MS,
    FIND_POLL_MS: FIND_POLL_MS,
    FIND_WAIT_MS: FIND_WAIT_MS,
    POST_WAIT_MS: POST_WAIT_MS,
    CONFIRM_WAIT_MS: CONFIRM_WAIT_MS
  };

  // The practice report's words. The server accepts them (a Go test posts this
  // exact line through the Demo API).
  var PRACTICE_LINE = 'Water is knee deep on our street.';

  var BAR_ID = 'demo-tour';
  var CAPTION_ID = 'demo-tour-caption';
  var NEXT_ID = 'demo-tour-next';
  var STOP_ID = 'demo-tour-stop';
  var RING_CLASS = 'demo-tour-ring';
  var ROOT_MARK = 'data-demo-tour';
  // Added 2026-12-09 (owner, marks behind a pin after the tour closed a
  // report): set when the tour stops with focus outside the bar, kept until
  // the first key press. demo.css draws no focus ring while it is set.
  var QUIET_MARK = 'data-demo-tour-quiet';
  var HEIGHT_PROPERTY = '--demo-tour-height';
  var REPORT_POSTED_EVENT = 'pinalert:report-posted';
  // The open report: the popup (the laptop bubble, the laptop panel and the
  // phone report view alike) that map.js marks as open.
  var OPEN = '.leaflet-popup[data-popup-open="true"]';
  var REPORT_ID_RE = /^[1-9][0-9]{0,17}$/;
  // The hand over words, a closed list: the tour param of an arrived address is
  // only ever compared with these six constants and the page's path with the
  // constant path at the same place. It is never written anywhere.
  var HANDOVER_KEYS = ['start', 'alerts', 'profile', 'settings', 'activity', 'end'];
  var HANDOVER_PATHS = ['/demo', '/demo/alerts', '/demo/profile', '/demo/settings', '/demo/activity', '/demo'];
  var DEMO_HREF_RE = /^\/demo(?:[/?#]|$)/;
  var TOUR_PAIR_RE = /^tour(?:=|$)/;
  var TOO_FAR_WORDS = 'Too far to vote';

  // The beats of Nearby (steps 1 to 7 and the end), in order. A beat is
  // { key, caption (index), kind, find, pick, text, after, until, cap, hold,
  // when, choose, closed, before, warm }. The kinds are tap, type, look, close
  // and end. find is a selector, or a function that answers one; pick is a
  // function that answers the element itself. when() false skips the beat at
  // once; choose() false ends the tour quietly (no report to use); closed()
  // true skips a close beat at once. warm waits for the first rows and a short
  // hold before the first ring.
  var CLOSE_REPORT = OPEN + ' a.leaflet-popup-close-button';
  var COMMENTS = OPEN + ' .report-comments';
  var NEARBY_BEATS = [
    {
      key: 'post-open', caption: 0, kind: 'tap', warm: true, find: '[data-open-report]',
      after: function () { return isOpen('report-modal'); }
    },
    {
      key: 'post-flood', caption: 0, kind: 'tap', find: '#report-modal .category-tile[data-category="flood"]',
      after: function () {
        var tile = findShown('#report-modal .category-tile[data-category="flood"]');
        return !!tile && tile.getAttribute('aria-checked') === 'true';
      }
    },
    { key: 'post-type', caption: 0, kind: 'type', find: '#report-modal #description', text: PRACTICE_LINE },
    {
      key: 'post-send', caption: 0, kind: 'tap', find: '#report-modal #submit-report', cap: POST_WAIT_MS,
      before: function () { run.postedSeen = false; },
      after: function () { return run.postedSeen === true; }
    },
    {
      key: 'neighbours', caption: 1, kind: 'look', find: OPEN + ' .trust-card',
      until: function () { return ownReportConfirmed(); }, cap: CONFIRM_WAIT_MS, hold: CONFIRMED_HOLD_MS
    },
    // Step 3: confirm a report nearby.
    { key: 'close-own', caption: 2, kind: 'close', find: CLOSE_REPORT, closed: noReportOpen, after: noReportOpen },
    {
      key: 'near-row', caption: 2, kind: 'tap', choose: chooseNear,
      find: function () { return rowSelector(run.nearId); }, after: reportDrawn
    },
    {
      key: 'near-confirm', caption: 2, kind: 'tap', find: OPEN + ' .vote-btn--confirm',
      after: function () { return yourVote(run.nearId) === 'confirm'; }
    },
    // Step 4: a report too far to vote on. Its line is looked at, its buttons
    // are never pressed.
    { key: 'close-near', caption: 3, kind: 'close', find: CLOSE_REPORT, closed: noReportOpen, after: noReportOpen },
    {
      key: 'far-row', caption: 3, kind: 'tap', choose: chooseFar,
      find: function () { return rowSelector(run.farId); }, after: reportDrawn
    },
    { key: 'far-note', caption: 3, kind: 'look', pick: pickTooFarLine },
    // Step 5: the full report, its history and its comments.
    { key: 'close-far', caption: 4, kind: 'close', find: CLOSE_REPORT, closed: noReportOpen, after: noReportOpen },
    {
      key: 'near-row-2', caption: 4, kind: 'tap',
      find: function () { return rowSelector(run.nearId); }, after: reportDrawn
    },
    {
      key: 'open-full', caption: 4, kind: 'tap', find: OPEN + ' .popup-card__open-report',
      when: function () { return !!findShown(OPEN + ' .popup-card__open-report'); },
      after: function () { return !!findShown(OPEN + ' .report-page__timeline'); }
    },
    { key: 'history', caption: 4, kind: 'look', find: OPEN + ' .report-page__timeline' },
    {
      key: 'comments-open', caption: 4, kind: 'tap', find: OPEN + ' .report-page__comments-toggle',
      when: function () { return !findShown(COMMENTS); },
      before: function () { run.openedComments = true; },
      after: function () { return !!findShown(COMMENTS); }
    },
    // Amended 2026-12-09 (owner: no unnecessary gaps): the comments are looked
    // at only when the tour opened them. On a laptop they show beside the
    // history, so the history look already shows both.
    {
      key: 'comments', caption: 4, kind: 'look', find: COMMENTS,
      when: function () { return run.openedComments === true; }
    },
    {
      key: 'comments-close', caption: 4, kind: 'close', find: COMMENTS + ' .comments__close-button',
      when: function () { return run.openedComments === true; },
      closed: function () { return !findShown(COMMENTS); },
      after: function () { return !findShown(COMMENTS); }
    },
    // Step 6: Mark resolved, on the nearby report and never on the practice
    // report, so the bell keeps the practice report's row.
    {
      key: 'resolve', caption: 5, kind: 'tap', find: OPEN + ' .vote-btn--resolve',
      after: function () { return !!findShown(OPEN + ' .vote-btn--confirm-resolve'); }
    },
    {
      key: 'resolve-yes', caption: 5, kind: 'tap', find: OPEN + ' .vote-btn--confirm-resolve',
      after: function () {
        var report = reportById(run.nearId);
        return (!!report && report.your_resolution === 'resolve') || !!findShown(OPEN + ' .vote-takeback');
      }
    },
    // Step 7: the bell.
    { key: 'close-resolved', caption: 6, kind: 'close', find: CLOSE_REPORT, closed: noReportOpen, after: noReportOpen },
    // Amended 2026-12-09 (owner: no unnecessary gaps): the bell opens at once.
    // It no longer waits about six seconds for the resolve toast to leave; the
    // toast sits at the bottom and the list at the top.
    { key: 'bell', caption: 6, kind: 'tap', find: '#bell-trigger', after: function () { return isOpen('bell-list'); } },
    { key: 'bell-row', caption: 6, kind: 'look', find: '#bell-rows > li' },
    {
      key: 'bell-close', caption: 6, kind: 'close', find: '#bell-list .bell-list__close',
      closed: function () { return !isOpen('bell-list'); }, after: function () { return !isOpen('bell-list'); }
    },
    // Step 8: on to Official alerts, by the real place of the bar.
    { key: 'go-alerts', caption: 7, kind: 'go', find: linkSelector('/demo/alerts'), handover: 'alerts' }
  ];

  // The beats of the other Demo pages (plan 03). A go beat presses a real Demo
  // link of the same visit with the next page's hand over word on it.
  var ALERTS_BEATS = [
    { key: 'alerts', caption: 7, kind: 'look', find: '#official-list .official-item' },
    { key: 'go-profile', caption: 8, kind: 'go', find: linkSelector('/demo/profile'), handover: 'profile' }
  ];
  var GEAR = '.app-topbar__gear';
  var PROFILE_BEATS = [
    { key: 'profile', caption: 8, kind: 'look', find: '#person-header' },
    // Settings is the gear. Amended 2026-12-09 (owner: "yeah remove that box"):
    // the Demo has no person menu, so the laptop uses the gear as the phone
    // does (it was the person menu and its Settings item there).
    { key: 'go-settings-gear', caption: 9, kind: 'go', find: GEAR, handover: 'settings' }
  ];
  var SETTINGS_BEATS = [
    { key: 'settings', caption: 9, kind: 'look', find: '#settings-activity-section' },
    {
      key: 'go-activity', caption: 10, kind: 'go', find: '#settings-activity-box a.place-row[href^="/demo/activity"]',
      handover: 'activity'
    }
  ];
  var ACTIVITY_BEATS = [
    { key: 'activity', caption: 10, kind: 'look', find: 'nav.activity-hub' },
    // Amended 2026-12-09: the tour ends back on the map (owner), so My activity
    // presses the real Nearby place with the word end.
    { key: 'go-end', caption: 11, kind: 'go', find: linkSelector('/demo'), handover: 'end' }
  ];
  // Back on Nearby, the closing words show and the tour stops there.
  var END_BEATS = [
    { key: 'end', caption: END_CAPTION, kind: 'end' }
  ];
  // A fresh visit on a Demo page other than Nearby starts by pressing the real
  // Nearby place of the bar, because the first step is there.
  var ENTRY_BEATS = [
    { key: 'go-nearby', caption: 0, kind: 'go', find: linkSelector('/demo'), handover: 'start' }
  ];
  // beatsFor answers the beats of the page a hand over word names.
  function beatsFor(key) {
    return [NEARBY_BEATS, ALERTS_BEATS, PROFILE_BEATS, SETTINGS_BEATS, ACTIVITY_BEATS, END_BEATS][HANDOVER_KEYS.indexOf(key)];
  }

  // run is the tour that is playing, or null.
  var run = null;

  // ---- The page --------------------------------------------------------------

  function byId(id) {
    return typeof document.getElementById === 'function' ? document.getElementById(id) : null;
  }

  function isDemoPage() {
    var shell = byId('app-shell');
    if (shell && shell.getAttribute('data-demo') === '1') {
      return true;
    }
    if (typeof document.querySelector !== 'function') {
      return false;
    }
    try {
      return !!document.querySelector('main[data-demo="1"]');
    } catch (err) {
      return false;
    }
  }

  // isNearby is true on the Demo's Nearby page: the shell with the report list.
  function isNearby() {
    var shell = byId('app-shell');
    return !!shell && shell.getAttribute('data-demo') === '1' && !!byId('report-list');
  }

  function isOpen(id) {
    var el = byId(id);
    return !!el && !el.hidden;
  }

  function tourLink() {
    return typeof document.querySelector === 'function' ? document.querySelector('.demo-strip__tour') : null;
  }

  function showTourLink() {
    var link = tourLink();
    if (link) {
      link.hidden = false;
    }
  }

  // isShown says whether an element takes part in layout and has no inert
  // ancestor.
  function isShown(el) {
    if (typeof el.getClientRects !== 'function' || el.getClientRects().length === 0) {
      return false;
    }
    return !(typeof el.closest === 'function' && el.closest('[inert]'));
  }

  // findShown is the first element for the selector that is shown, or null.
  function findShown(selector) {
    var list = document.querySelectorAll(selector);
    for (var i = 0; i < list.length; i += 1) {
      if (isShown(list[i])) {
        return list[i];
      }
    }
    return null;
  }

  // locate is the element a beat acts on: its pick answer, or the first shown
  // element of its selector.
  function locate(beat) {
    if (typeof beat.pick === 'function') {
      return beat.pick();
    }
    return findShown(typeof beat.find === 'function' ? beat.find() : beat.find);
  }

  // linkSelector is the bar's place link for a Demo path, of this visit only: the
  // phone bottom bar and the laptop top bar carry them as path?v=..., so the '?'
  // keeps /demo apart from /demo/alerts, and the wordmark and the alert banner
  // are never matched.
  function linkSelector(path) {
    return '.app-topbar__nav a[href^="' + path + '?"], .app-bar a[href^="' + path + '?"]';
  }

  function reportOpen() {
    return !!findShown(OPEN);
  }

  function noReportOpen() {
    return !reportOpen();
  }

  // reportDrawn says the open report's card is drawn: the popup is marked open a
  // moment before its content is in, and the next beats read that content.
  function reportDrawn() {
    return !!findShown(OPEN + ' .trust-card');
  }

  // ---- The reports the tour uses ---------------------------------------------

  function reportList() {
    var pinalert = window.Pinalert;
    var list = pinalert && pinalert.state && pinalert.state.reports;
    return Array.isArray(list) ? list : [];
  }

  function reportById(id) {
    var list = reportList();
    for (var i = 0; i < list.length; i += 1) {
      if (list[i] && String(list[i].id) === String(id)) {
        return list[i];
      }
    }
    return null;
  }

  function yourVote(id) {
    var report = reportById(id);
    return report ? report.your_vote : null;
  }

  function rowSelector(id) {
    return '#report-list li.report-row[data-report-id="' + id + '"]';
  }

  // hasRow says whether the list shows the report's row: drawn and taking part
  // in layout, because the tour has to press it, and because the row's Too far
  // to vote mark only means something on a row that is shown. The id is checked
  // before it enters a selector.
  function hasRow(id) {
    return REPORT_ID_RE.test(String(id)) && !!findShown(rowSelector(id));
  }

  // isFar says whether the list row shows the page's own Too far to vote mark.
  // votes.js decides that from the pretend position and the page's vote radius
  // (farFromCachedFix) and feed.js draws it on the row, so the tour measures
  // nothing and reads no radius: it only asks what the page shows (2026-12-09,
  // owner order: no second great circle calculation in the tour).
  function isFar(id) {
    return REPORT_ID_RE.test(String(id)) && !!findShown(rowSelector(id) + ' .report-row__far');
  }

  // kmOf is the feed item's own distance field (the server's number), or
  // Infinity when it carries none, so a missing number sorts last on a tie.
  function kmOf(report) {
    var km = report.distance_km;
    return typeof km === 'number' && isFinite(km) && km >= 0 ? km : Infinity;
  }

  // candidates are the reports a visitor could be sent to: not their own, in the
  // active view, with a list row and a safe id.
  function candidates(reports, ctx) {
    var out = [];
    for (var i = 0; i < reports.length; i += 1) {
      var report = reports[i];
      if (!report || report.is_own_report === true || report.view !== 'active') {
        continue;
      }
      if (!REPORT_ID_RE.test(String(report.id)) || typeof ctx.hasRow !== 'function' || !ctx.hasRow(report.id)) {
        continue;
      }
      out.push({ report: report, km: kmOf(report), far: ctx.isFar(report.id) === true });
    }
    return out;
  }

  // nearReport is the id of the report to confirm: not the visitor's own, no
  // confirm or dispute of theirs yet, active, with a row that does not show Too
  // far to vote; the one with the most comments, ties to the nearest by the
  // feed's distance. null for none.
  function nearReport(reports, ctx) {
    var best = null;
    var list = candidates(reports, ctx);
    for (var i = 0; i < list.length; i += 1) {
      var vote = list[i].report.your_vote;
      if (list[i].far || vote === 'confirm' || vote === 'dispute') {
        continue;
      }
      var count = Number(list[i].report.comment_count) || 0;
      if (best === null || count > best.count || (count === best.count && list[i].km < best.km)) {
        best = { id: String(list[i].report.id), count: count, km: list[i].km };
      }
    }
    return best === null ? null : best.id;
  }

  // farReport is the id of the nearest (by the feed's distance) active report
  // whose row shows Too far to vote and that is not the visitor's own. null for
  // none.
  function farReport(reports, ctx) {
    var best = null;
    var list = candidates(reports, ctx);
    for (var i = 0; i < list.length; i += 1) {
      if (list[i].far && (best === null || list[i].km < best.km)) {
        best = { id: String(list[i].report.id), km: list[i].km };
      }
    }
    return best === null ? null : best.id;
  }

  // pageContext is what the choice rules ask of the page.
  function pageContext() {
    return { hasRow: hasRow, isFar: isFar };
  }

  // chooseNear and chooseFar run when their beat starts; false ends the tour
  // quietly. The choice is made once and kept.
  function chooseNear() {
    var id = nearReport(reportList(), pageContext());
    if (id === null) {
      return false;
    }
    run.nearId = id;
    return true;
  }

  function chooseFar() {
    var id = farReport(reportList(), pageContext());
    if (id === null) {
      return false;
    }
    run.farId = id;
    return true;
  }

  // pickTooFarLine is the shown line of the open report that says it is too far
  // to vote. Nothing is pressed on that report.
  function pickTooFarLine() {
    var list = document.querySelectorAll(OPEN + ' .popup-card__actions > .vote-note');
    for (var i = 0; i < list.length; i += 1) {
      var words = typeof list[i].textContent === 'string' ? list[i].textContent : '';
      if (isShown(list[i]) && words.indexOf(TOO_FAR_WORDS) === 0) {
        return list[i];
      }
    }
    return null;
  }

  // ownReportConfirmed says whether the practice report the tour posted reads
  // confirmed_by_people in the feed state the app holds.
  function ownReportConfirmed() {
    var pinalert = window.Pinalert;
    var list = pinalert && pinalert.state && pinalert.state.reports;
    if (!run || run.ownId === null || !Array.isArray(list)) {
      return false;
    }
    for (var i = 0; i < list.length; i += 1) {
      if (list[i] && String(list[i].id) === String(run.ownId)) {
        return list[i].confirmed_by_people === true;
      }
    }
    return false;
  }

  function setWords(el, words) {
    var pinalert = window.Pinalert;
    if (pinalert && typeof pinalert.setText === 'function') {
      pinalert.setText(el, words);
    } else {
      el.textContent = words;
    }
  }

  // ---- Timers and the run ----------------------------------------------------

  // later runs fn after ms for the current run only. Every timer is held by the
  // run, so Stop clears them all; a callback that arrives for a run that is
  // gone does nothing. An error inside ends the tour quietly.
  function later(fn, ms) {
    var mine = run;
    var id = window.setTimeout(function () {
      var at = mine.timers.indexOf(id);
      if (at !== -1) {
        mine.timers.splice(at, 1);
      }
      if (run !== mine) {
        return;
      }
      guard(fn);
    }, ms);
    mine.timers.push(id);
    return id;
  }

  function cancel(id) {
    if (!run) {
      return;
    }
    var at = run.timers.indexOf(id);
    if (at !== -1) {
      run.timers.splice(at, 1);
    }
    window.clearTimeout(id);
  }

  // guard runs fn for the current run. A thrown error ends the tour quietly:
  // never an uncaught error on the page.
  function guard(fn) {
    var mine = run;
    try {
      fn();
    } catch (err) {
      if (run === mine) {
        stop();
      }
    }
  }

  // waitFor polls test every FIND_POLL_MS, at once first, until it answers
  // true (then ok) or cap milliseconds have passed (then fail).
  function waitFor(test, cap, ok, fail) {
    var waited = 0;
    function poll() {
      if (test()) {
        ok();
        return;
      }
      if (waited >= cap) {
        fail();
        return;
      }
      // The last wait is cut short, so the cap is exact.
      var step = Math.min(FIND_POLL_MS, cap - waited);
      waited += step;
      later(poll, step);
    }
    poll();
  }

  // findTarget polls for the element a beat acts on.
  function findTarget(beat, cap, ok) {
    var found = null;
    waitFor(function () {
      found = locate(beat);
      return found !== null;
    }, cap, function () { ok(found); }, stop);
  }

  // gate is the wait before a tap: RING_MS in normal motion; with Reduce motion
  // nothing happens until Next is pressed.
  function gate(ms, fn) {
    if (run.reduced) {
      run.gateFn = fn;
      return;
    }
    later(fn, ms);
  }

  // pause is the short wait after a tap (normal motion only).
  function pause(fn) {
    if (run.reduced) {
      fn();
      return;
    }
    later(fn, AFTER_MS);
  }

  // ---- The ring ----------------------------------------------------------------

  function unring() {
    if (run && run.ringWatch) {
      run.ringWatch.disconnect();
      run.ringWatch = null;
    }
    if (run && run.ringEl) {
      run.ringEl.classList.remove(RING_CLASS);
      run.ringEl = null;
    }
  }

  function rectsMeet(a, b) {
    return a.top < b.bottom && a.bottom > b.top && a.left < b.right && a.right > b.left;
  }

  // covered says the point at the middle of a target (kept inside the screen)
  // belongs to something else: a target scrolled partly under the page's own
  // top row is not seen, though it is on the screen (found in the browser look,
  // 2026-12-09, phone: the Comments button after the history was centred).
  function covered(el, rect, width, height) {
    if (typeof document.elementFromPoint !== 'function') {
      return false;
    }
    var x = rect.left + (rect.width || (rect.right - rect.left)) / 2;
    var y = rect.top + (rect.height || (rect.bottom - rect.top)) / 2;
    if (width > 0) {
      x = Math.min(Math.max(x, 0), width - 1);
    }
    if (height > 0) {
      y = Math.min(Math.max(y, 0), height - 1);
    }
    var hit = document.elementFromPoint(x, y);
    return !!hit && hit !== el && !(typeof el.contains === 'function' && el.contains(hit));
  }

  // scrollIfNeeded brings a target to the middle when it lies under the bar,
  // outside the screen or under something else. No smooth option: nothing
  // moves slowly.
  function scrollIfNeeded(el) {
    if (typeof el.getBoundingClientRect !== 'function' || typeof el.scrollIntoView !== 'function') {
      return;
    }
    var rect = el.getBoundingClientRect();
    var barRect = run.bar.getBoundingClientRect();
    var root = document.documentElement;
    var height = window.innerHeight || (root && root.clientHeight) || 0;
    var width = window.innerWidth || (root && root.clientWidth) || 0;
    var outside = rect.bottom < 0 || rect.right < 0 || (height > 0 && rect.top > height) || (width > 0 && rect.left > width);
    if (outside || rectsMeet(rect, barRect) || covered(el, rect, width, height)) {
      el.scrollIntoView({ block: 'center', inline: 'nearest' });
    }
  }

  // watchSize keeps the ringed block clear of the bar when it changes size: the
  // trust block grows when it reads confirmed, a frame after the state change,
  // and a check made only at the moment of the change would miss that (found in
  // the browser look, 2026-12-09, phone). Where there is no ResizeObserver the
  // block is checked once, when it is ringed.
  function watchSize(el) {
    if (typeof ResizeObserver !== 'function') {
      return;
    }
    var mine = run;
    mine.ringWatch = new ResizeObserver(function () {
      if (run === mine && mine.ringEl === el) {
        guard(function () { scrollIfNeeded(el); });
      }
    });
    mine.ringWatch.observe(el);
  }

  // ring marks the control the tour is about to press. Only one ring is ever
  // set.
  function ring(el) {
    unring();
    el.classList.add(RING_CLASS);
    run.ringEl = el;
    scrollIfNeeded(el);
    watchSize(el);
  }

  // view brings a block the tour points at into sight, clear of the bar, with
  // no ring. Added 2026-12-09: a ring round a block of words sat on the words
  // (owner), so only a control about to be pressed gets the ring.
  function view(el) {
    unring();
    run.ringEl = el;
    scrollIfNeeded(el);
    watchSize(el);
  }

  // ---- The bar -----------------------------------------------------------------

  function makeButton(id, className, words) {
    var button = document.createElement('button');
    button.id = id;
    button.className = className;
    button.setAttribute('type', 'button');
    setWords(button, words);
    return button;
  }

  function measureBar() {
    if (!run || !run.bar) {
      return;
    }
    document.documentElement.style.setProperty(HEIGHT_PROPERTY, run.bar.getBoundingClientRect().height + 'px');
  }

  function buildBar() {
    var bar = document.createElement('div');
    bar.id = BAR_ID;
    bar.className = 'demo-tour';
    bar.setAttribute('role', 'region');
    bar.setAttribute('aria-label', 'Tour');

    var caption = document.createElement('p');
    caption.id = CAPTION_ID;
    caption.className = 'demo-tour__caption';
    caption.setAttribute('role', 'status');
    caption.setAttribute('aria-live', 'polite');

    var next = makeButton(NEXT_ID, 'btn demo-tour__next', 'Next');
    next.hidden = !run.reduced;
    next.addEventListener('click', onNextClick);
    var stopButton = makeButton(STOP_ID, 'btn demo-tour__stop', 'Stop');
    stopButton.addEventListener('click', onStopClick);

    bar.appendChild(caption);
    bar.appendChild(next);
    bar.appendChild(stopButton);
    document.body.appendChild(bar);
    run.bar = bar;
    run.captionEl = caption;
    run.nextEl = next;
    run.stopEl = stopButton;
    document.documentElement.setAttribute(ROOT_MARK, '1');
    measureBar();
    window.addEventListener('resize', measureBar);
    if (typeof ResizeObserver === 'function') {
      run.observer = new ResizeObserver(measureBar);
      run.observer.observe(bar);
    }
  }

  // setCaption writes the bar's words when they change, through the live
  // region, and never moves focus.
  function setCaption(index) {
    var words = CAPTIONS[index];
    if (!run || run.caption === words) {
      return;
    }
    run.caption = words;
    setWords(run.captionEl, words);
  }

  function onNextClick(e) {
    e.stopPropagation();
    advance();
  }

  function onStopClick(e) {
    e.stopPropagation();
    stop();
  }

  // advance is Next: it runs the wait the tour is at, when that is a gate.
  function advance() {
    if (!run || !run.gateFn) {
      return;
    }
    var fn = run.gateFn;
    run.gateFn = null;
    guard(fn);
  }

  // onKeydown keeps Tab and Shift+Tab on the bar's shown buttons while the
  // tour plays, so Stop is reachable from anywhere, through the post window's
  // own Tab trap too. No other key is taken.
  function onKeydown(e) {
    if (!run || !e || e.key !== 'Tab') {
      return;
    }
    e.preventDefault();
    e.stopPropagation();
    var buttons = [];
    if (!run.nextEl.hidden) {
      buttons.push(run.nextEl);
    }
    buttons.push(run.stopEl);
    var at = buttons.indexOf(document.activeElement);
    var target;
    if (at === -1) {
      target = e.shiftKey ? buttons[buttons.length - 1] : buttons[0];
    } else {
      target = buttons[(at + (e.shiftKey ? buttons.length - 1 : 1)) % buttons.length];
    }
    target.focus();
  }

  // ---- The beats ----------------------------------------------------------------

  function runBeat(index) {
    if (!run) {
      return;
    }
    if (index >= run.beats.length) {
      stop();
      return;
    }
    var beat = run.beats[index];
    run.index = index;
    if (typeof beat.when === 'function' && !beat.when()) {
      runBeat(index + 1);
      return;
    }
    if (typeof beat.choose === 'function' && !beat.choose()) {
      stop();
      return;
    }
    run.key = beat.key;
    unring();
    setCaption(beat.caption);
    var next = function () { runBeat(index + 1); };
    if (beat.warm) {
      waitFor(function () {
        return document.querySelectorAll('#report-list li.report-row[data-report-id]').length > 0;
      }, FIND_WAIT_MS, function () {
        later(function () { play(beat, next); }, START_HOLD_MS);
      }, stop);
      return;
    }
    play(beat, next);
  }

  function play(beat, next) {
    if (beat.kind === 'type') {
      playType(beat, next);
    } else if (beat.kind === 'look') {
      playLook(beat, next);
    } else if (beat.kind === 'end') {
      gate(END_MS, stop);
    } else if (beat.kind === 'go') {
      playGo(beat);
    } else if (beat.kind === 'wait') {
      waitFor(beat.until, beat.cap, next, next);
    } else if (beat.kind === 'close') {
      if (typeof beat.closed === 'function' && beat.closed()) {
        next();
        return;
      }
      playTap(beat, next);
    } else {
      playTap(beat, next);
    }
  }

  // playTap rings the control, waits, finds it again at that moment and
  // presses it, then waits until the press has taken effect.
  function playTap(beat, next) {
    findTarget(beat, FIND_WAIT_MS, function (target) {
      ring(target);
      gate(RING_MS, function () {
        var again = locate(beat);
        if (!again) {
          stop();
          return;
        }
        unring();
        if (typeof beat.before === 'function') {
          beat.before();
        }
        again.click();
        if (typeof beat.after !== 'function') {
          pause(next);
          return;
        }
        waitFor(beat.after, beat.cap || FIND_WAIT_MS, function () { pause(next); }, stop);
      });
    });
  }

  // withHandOver writes the hand over word into a Demo link's address, before
  // any #, and answers true. Any other link is left alone and answers false.
  // The word is one of the six constants of the beat list, never page text.
  function withHandOver(link, key) {
    var href = typeof link.getAttribute === 'function' ? link.getAttribute('href') : null;
    if (typeof href !== 'string' || !DEMO_HREF_RE.test(href) || HANDOVER_KEYS.indexOf(key) === -1) {
      return false;
    }
    var hashAt = href.indexOf('#');
    var hash = hashAt === -1 ? '' : href.slice(hashAt);
    var base = hashAt === -1 ? href : href.slice(0, hashAt);
    var queryAt = base.indexOf('?');
    var path = queryAt === -1 ? base : base.slice(0, queryAt);
    var kept = queryAt === -1 ? [] : base.slice(queryAt + 1).split('&').filter(function (pair) {
      return pair !== '' && !TOUR_PAIR_RE.test(pair);
    });
    kept.push('tour=' + key);
    link.setAttribute('href', path + '?' + kept.join('&') + hash);
    return true;
  }

  // playGo rings a real Demo link, adds the hand over word to it and presses
  // it. The next page takes the tour from there, so nothing more runs here: the
  // timers and subscriptions are cleared before the press, and the bar stays
  // until the page goes. The link is given its own address back right after the
  // press (the address a press goes to is read during the press itself), so a
  // page that comes back from the browser's back button carries no word, and a
  // later tap on the link never resumes the tour.
  function playGo(beat) {
    findTarget(beat, FIND_WAIT_MS, function (target) {
      ring(target);
      gate(RING_MS, function () {
        var link = locate(beat);
        if (!link) {
          stop();
          return;
        }
        var own = link.getAttribute('href');
        if (!withHandOver(link, beat.handover)) {
          stop();
          return;
        }
        unring();
        clearWork();
        link.click();
        link.setAttribute('href', own);
      });
    });
  }

  // writeValue sets the box's whole value and says so the way typing does: one
  // bubbling input event.
  function writeValue(box, value) {
    box.value = value;
    box.dispatchEvent(new Event('input', { bubbles: true }));
  }

  // playType rings the box and then types the line into it, one letter every
  // TYPE_MS (the whole line in one write with Reduce motion).
  function playType(beat, next) {
    findTarget(beat, FIND_WAIT_MS, function (target) {
      ring(target);
      gate(RING_MS, function () {
        var box = locate(beat);
        if (!box) {
          stop();
          return;
        }
        var text = beat.text;
        if (run.reduced) {
          writeValue(box, text);
          unring();
          next();
          return;
        }
        var typed = 0;
        var step = function () {
          typed += 1;
          writeValue(box, text.slice(0, typed));
          if (typed >= text.length) {
            unring();
            pause(next);
            return;
          }
          later(step, TYPE_MS);
        };
        step();
      });
    });
  }

  // playLook rings what is to be looked at, waits for the thing it shows to
  // happen when there is one, and holds so it can be read.
  function playLook(beat, next) {
    findTarget(beat, FIND_WAIT_MS, function (target) {
      view(target);
      var hold = function () { gate(beat.hold || LOOK_MS, next); };
      if (typeof beat.until !== 'function') {
        hold();
        return;
      }
      var pinalert = window.Pinalert;
      var finished = false;
      var timer = 0;
      var unsubscribe = null;
      var waited = 0;
      // finish ends the wait. The subscription goes on the next tick: finish
      // may be running inside the app's own walk over its subscribers, and a
      // subscriber that leaves during the walk would make the next one skipped.
      var finish = function () {
        finished = true;
        cancel(timer);
        if (typeof unsubscribe === 'function') {
          later(function () {
            var at = run.subs.indexOf(unsubscribe);
            if (at !== -1) {
              run.subs.splice(at, 1);
            }
            unsubscribe();
          }, 0);
        }
      };
      // check looks at the thing waited for: at once, on every change of the
      // app's state, and on a short poll too. The poll matters: the app walks
      // its subscribers by index, and the practice watch of demo.js leaves that
      // walk at the very moment the report reads confirmed, which makes the
      // next subscriber miss that one call.
      var check = function () {
        if (finished || !run) {
          return;
        }
        if (target.isConnected === false) {
          var fresh = locate(beat);
          if (fresh) {
            target = fresh;
            view(fresh);
          }
        }
        if (beat.until()) {
          finish();
          hold();
        }
      };
      var tick = function () {
        check();
        if (finished) {
          return;
        }
        if (waited >= beat.cap) {
          finish();
          if (run.reduced) {
            hold();
          } else {
            next();
          }
          return;
        }
        var step = Math.min(FIND_POLL_MS, beat.cap - waited);
        waited += step;
        timer = later(tick, step);
      };
      if (pinalert && typeof pinalert.subscribe === 'function') {
        unsubscribe = pinalert.subscribe(function () { guard(check); });
        run.subs.push(unsubscribe);
      }
      tick();
    });
  }

  // ---- Start and stop ------------------------------------------------------------

  function onPosted(e) {
    var report = e && e.detail ? e.detail.report : null;
    if (!run || !report || report.id === undefined || report.id === null) {
      return;
    }
    run.ownId = report.id;
    run.postedSeen = true;
  }

  // onPageHide clears every timer and subscription of a tour that is playing.
  // Nothing is set again: the page may come back from the back/forward cache,
  // and then it is shown stopped (onPageShow).
  function onPageHide() {
    if (run) {
      clearWork();
    }
  }

  function onPageShow(e) {
    if (run && e && e.persisted) {
      stop();
    }
  }

  function clearWork() {
    if (run.ringWatch) {
      run.ringWatch.disconnect();
      run.ringWatch = null;
    }
    for (var i = 0; i < run.timers.length; i += 1) {
      window.clearTimeout(run.timers[i]);
    }
    run.timers = [];
    for (var j = 0; j < run.subs.length; j += 1) {
      run.subs[j]();
    }
    run.subs = [];
    run.gateFn = null;
  }

  // focusAfterStop moves focus off the bar that just went away, to the first
  // control of these that takes it: Watch tour, the window's title while the
  // post window is open, Exit demo. Focus never falls to the page.
  function focusAfterStop() {
    var targets = [tourLink(), isOpen('report-modal') ? byId('modal-title') : null];
    if (typeof document.querySelector === 'function') {
      targets.push(document.querySelector('.demo-strip__exit'));
    }
    for (var i = 0; i < targets.length; i += 1) {
      var el = targets[i];
      if (!el || typeof el.getClientRects !== 'function' || el.getClientRects().length === 0 || typeof el.focus !== 'function') {
        continue;
      }
      el.focus();
      if (document.activeElement === el) {
        return;
      }
    }
  }

  // quietUntilKey keeps the focus ring off after the tour, from a stop with
  // focus outside the bar (Stop pressed by mouse or touch, or the end) until
  // the first key press. The tour pressed for the visitor, so the control it
  // pressed last, or the place the page then sent focus to, is no keyboard
  // focus and shows no ring when the bar goes (amended 2026-12-09, owner:
  // marks behind a pin after the tour closed a report). A key press is the
  // keyboard coming in, and the ring is back for it. A Stop from the keyboard
  // has focus in the bar and moves it with its ring, as before.
  function quietUntilKey(root) {
    root.setAttribute(QUIET_MARK, '1');
    window.addEventListener('keydown', endQuiet, true);
  }

  // endQuiet ends the quiet at the first key press after the tour.
  function endQuiet() {
    document.documentElement.removeAttribute(QUIET_MARK);
    window.removeEventListener('keydown', endQuiet, true);
  }

  // stop is Stop, the end and a quiet end alike. Every page part the tour
  // opened or filled is left exactly as it is.
  function stop() {
    var mine = run;
    if (!mine) {
      return;
    }
    clearWork();
    unring();
    var active = document.activeElement;
    var hadFocus = !!active && !!mine.bar && typeof mine.bar.contains === 'function' && mine.bar.contains(active);
    document.removeEventListener(REPORT_POSTED_EVENT, onPosted);
    window.removeEventListener('keydown', onKeydown, true);
    window.removeEventListener('resize', measureBar);
    window.removeEventListener('pagehide', onPageHide);
    window.removeEventListener('pageshow', onPageShow);
    if (mine.observer && typeof mine.observer.disconnect === 'function') {
      mine.observer.disconnect();
    }
    run = null;
    if (mine.bar) {
      if (typeof mine.bar.remove === 'function') {
        mine.bar.remove();
      } else if (mine.bar.parentNode) {
        mine.bar.parentNode.removeChild(mine.bar);
      }
    }
    var root = document.documentElement;
    if (!hadFocus) {
      quietUntilKey(root);
    }
    root.removeAttribute(ROOT_MARK);
    root.style.removeProperty(HEIGHT_PROPERTY);
    window.PinalertDemoSteps.setTourPlaying(false);
    showTourLink();
    if (hadFocus) {
      focusAfterStop();
    }
  }

  // chooseBeats answers the beats this page plays, or null when it plays
  // nothing. Two ways in:
  //   - a hand over: the arrived tour word is one of the six constants, the
  //     page's path is the path of that word and the arrived visit is the
  //     page's own visit (the visit the tour was handed over inside); the page
  //     plays from its first beat;
  //   - a fresh visit (the arrived address did not name the page's own visit,
  //     and asked for no post or report): on Nearby the whole tour from the
  //     first step; on any other Demo page it starts by pressing the real
  //     Nearby place, and only when that place is shown at once (no polling),
  //     because a caption that leads nowhere is worse than none.
  // Anything else plays nothing, and the strip shows Watch tour.
  function chooseBeats() {
    var steps = window.PinalertDemoSteps;
    var visit = steps.pageVisit();
    if (visit === null) {
      return null;
    }
    var loc = window.location;
    var pathname = loc && typeof loc.pathname === 'string' ? loc.pathname : '';
    var word = steps.arrivedParam('tour');
    var at = word === null ? -1 : HANDOVER_KEYS.indexOf(word);
    if (at !== -1) {
      var resumes = HANDOVER_PATHS[at] === pathname && steps.arrivedParam('v') === visit &&
        (HANDOVER_PATHS[at] !== '/demo' || isNearby());
      return resumes ? beatsFor(HANDOVER_KEYS[at]) : null;
    }
    var fresh = steps.arrivedParam('v') !== visit &&
      steps.arrivedParam('post') === null && steps.arrivedParam('report') === null;
    if (!fresh) {
      return null;
    }
    if (isNearby()) {
      return NEARBY_BEATS;
    }
    return findShown(linkSelector('/demo')) ? ENTRY_BEATS : null;
  }

  // start builds the bar and starts the beats of chooseBeats; with none it
  // shows Watch tour and plays nothing.
  function start() {
    var steps = window.PinalertDemoSteps;
    var beats = chooseBeats();
    if (beats === null) {
      showTourLink();
      return;
    }
    var reduced = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches === true;
    run = {
      reduced: reduced,
      beats: beats,
      index: -1,
      key: null,
      caption: null,
      timers: [],
      subs: [],
      gateFn: null,
      ringEl: null,
      ringWatch: null,
      ownId: null,
      nearId: null,
      farId: null,
      openedComments: false,
      postedSeen: false,
      bar: null,
      captionEl: null,
      nextEl: null,
      stopEl: null,
      observer: null
    };
    buildBar();
    steps.setTourPlaying(true);
    document.addEventListener(REPORT_POSTED_EVENT, onPosted);
    window.addEventListener('keydown', onKeydown, true);
    window.addEventListener('pagehide', onPageHide);
    window.addEventListener('pageshow', onPageShow);
    // The words are written a tick after the bar is in the page, so the live
    // region exists before it changes.
    later(function () { runBeat(0); }, 0);
  }

  // The hooks (for the node tests and the browser look).
  window.PinalertDemoTour = {
    CAPTIONS: CAPTIONS,
    TIMING: TIMING,
    PRACTICE_LINE: PRACTICE_LINE,
    beats: function () {
      var list = isDemoPage() ? chooseBeats() : null;
      return list === null ? [] : list.map(function (beat) { return beat.key; });
    },
    HANDOVER_KEYS: HANDOVER_KEYS,
    nearReport: nearReport,
    farReport: farReport,
    playing: function () { return run !== null; },
    beat: function () { return run ? run.key : null; },
    // viewed is the block a look beat shows with no ring (added 2026-12-09).
    viewed: function () { return run && run.ringEl && !run.ringEl.classList.contains(RING_CLASS) ? run.ringEl : null; },
    stop: stop,
    next: advance
  };

  if (isDemoPage() && window.PinalertDemoSteps) {
    start();
  }
}());
