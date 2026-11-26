// demo.js: the Demo strip's height (plan 05-13, UI-SPEC 4a).
//
// Every shell on the page subtracts --disclaimer-bar-height from the screen
// height. On the real pages theme.js writes that token from the laptop notice
// strip. The Demo draws its own strip instead (on a phone too), so this file
// measures the Demo strip and writes its height into the same token on the
// root. It runs after theme.js (it is a deferred script, theme.js measured while
// the page was being read), so the Demo's value is the one that stays. The strip
// wraps and grows at narrow widths and enlarged text, so the measurement is
// repeated when the strip changes size, on every window resize, and once on the
// next frame for fonts that arrive late.
//
// It reads the page and writes one style property. It stores nothing in the
// browser and never asks for a location. On the Demo's Nearby page the step
// line under the strip (quick 261126-x3r) is measured with it; the step line's
// own section is at the end of this file.
(function () {
  'use strict';

  var PROPERTY = '--disclaimer-bar-height';
  var strip = null;
  var frame = 0;

  // stepsLine is the step line under the strip (quick 261126-x3r), or null. Only
  // the Demo's Nearby page draws it.
  function stepsLine() {
    return typeof document.getElementById === 'function' ? document.getElementById('demo-steps') : null;
  }

  // measureStrip writes the strip's real height into the token. A strip that is
  // gone from the page writes nothing, and one that takes no part in layout
  // writes 0px, as theme.js does for its strip. Amended by quick 261126-x3r:
  // the step line right under the strip counts too while it is shown, so the
  // parts that start below the token start below the line.
  function measureStrip() {
    if (!strip || !strip.isConnected) {
      return;
    }
    var height = strip.offsetHeight === 0 ? 0 : strip.getBoundingClientRect().height;
    var line = stepsLine();
    if (line && line.isConnected && !line.hidden && line.offsetHeight !== 0) {
      height += line.getBoundingClientRect().height;
    }
    document.documentElement.style.setProperty(PROPERTY, height + 'px');
  }

  // scheduleMeasure asks for a measurement on the next frame, so a write never
  // resizes the shells inside the strip observer's own delivery (the same care
  // theme.js takes).
  function scheduleMeasure() {
    if (frame || typeof window.requestAnimationFrame !== 'function') {
      return;
    }
    frame = window.requestAnimationFrame(function () {
      frame = 0;
      measureStrip();
    });
  }

  function init() {
    strip = document.querySelector('.demo-strip');
    if (!strip) {
      return;
    }
    measureStrip();
    window.addEventListener('resize', measureStrip);
    if (typeof ResizeObserver === 'function') {
      var observer = new ResizeObserver(scheduleMeasure);
      observer.observe(strip);
      var line = stepsLine();
      if (line) {
        observer.observe(line);
      }
    }
    scheduleMeasure();
  }

  window.PinalertDemoStrip = { measureStrip: measureStrip, init: init };
  init();

  // The practice flow (plan 05-17, D-01, D-05, UI-SPEC 4d).
  //
  // A visitor posts a practice report through the real Post a report window. The
  // app raises pinalert:report-posted once the new report is in the store. This
  // file then shows the toast, opens the report on its trust block, and follows
  // the feed state while the pretend neighbours' votes come due: it reloads the
  // feed every PRACTICE_POLL_MS until the server says the report is confirmed,
  // and then says so once in the polite status line.
  //
  // Every trust word comes from the server (the report's trust object, which the
  // real rules wrote). This file holds no trust sentence of its own: it only
  // adds the practice prefix to the server's confirmed sentence (TRUST-02,
  // T-05-92). Everything it writes is text content (T-05-93). Only the Demo page
  // takes part: on any other page the post event is ignored.
  // Two seconds, at most half the pretend neighbours' gap (NeighbourInterval,
  // 4 s), so the climb shows near 4 s and 8 s (Phase 5 review fix IN-B02).
  var PRACTICE_POLL_MS = 2000;
  // The poll gives up after this many ticks (two minutes): the neighbours
  // finish within seconds, so a report that never shows up is a dropped visit or
  // a filtered list and polling forever would only be noise (T-05-94).
  var PRACTICE_POLL_LIMIT = 60;
  var POSTED_TOAST = 'Practice report posted. Pretend neighbours will confirm it in a few seconds.';
  var CONFIRMED_PREFIX = 'Practice report confirmed. ';
  var REPORT_POSTED_EVENT = 'pinalert:report-posted';
  var STATUS_ID = 'feed-status';
  var WELCOME_WORD = 'welcome';

  // watch is the one practice report being followed, or null.
  var watch = null;

  function app() {
    return window.Pinalert || null;
  }

  // isDemoPage also reads the page itself (Phase 5 review fix CR-B02): when
  // api-base.js failed to load, window.PinalertDemoPage is unset, but the page
  // root still says data-demo="1", and an ended visit must still restart the
  // Demo rather than leave the page asking a visit that is gone.
  function isDemoPage() {
    if (window.PinalertDemoPage === true) {
      return true;
    }
    var shell = typeof document.getElementById === 'function' ? document.getElementById('app-shell') : null;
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

  // reportInState finds the report with this id in the feed state, or null.
  function reportInState(id) {
    var pinalert = app();
    var list = pinalert && pinalert.state && pinalert.state.reports;
    if (!Array.isArray(list)) {
      return null;
    }
    for (var i = 0; i < list.length; i += 1) {
      if (list[i] && String(list[i].id) === String(id)) {
        return list[i];
      }
    }
    return null;
  }

  // stopWatching ends the poll and the state subscription of the current watch.
  function stopWatching() {
    if (!watch) {
      return;
    }
    var ending = watch;
    watch = null;
    window.clearInterval(ending.timer);
    if (typeof ending.unsubscribe === 'function') {
      ending.unsubscribe();
    }
  }

  // announceConfirmed writes the practice announcement into the polite status
  // line: the practice prefix and the server's own confirmed sentence.
  function announceConfirmed(sentence) {
    var el = document.getElementById(STATUS_ID);
    if (!el) {
      return;
    }
    var text = CONFIRMED_PREFIX + (typeof sentence === 'string' ? sentence : '');
    var pinalert = app();
    if (pinalert && typeof pinalert.setText === 'function') {
      pinalert.setText(el, text);
    } else {
      el.textContent = text;
    }
  }

  // checkWatched looks at the watched report in the feed state. When the server
  // says it is confirmed it announces that once and ends the watch.
  function checkWatched(mine) {
    if (watch !== mine) {
      return;
    }
    var report = reportInState(mine.id);
    if (!report || report.confirmed_by_people !== true) {
      return;
    }
    var trust = report.trust || {};
    stopWatching();
    announceConfirmed(trust.confirmed_sentence);
  }

  // watchPractice follows the practice report with this id. A watch that is
  // already running is ended first, so only the newest practice report counts.
  function watchPractice(id) {
    stopWatching();
    var pinalert = app();
    if (!pinalert || typeof pinalert.subscribe !== 'function') {
      return;
    }
    var mine = { id: id, timer: null, unsubscribe: null, ticks: 0 };
    watch = mine;
    mine.unsubscribe = window.Pinalert.subscribe(function () {
      checkWatched(mine);
    });
    mine.timer = window.setInterval(function () {
      if (watch !== mine) {
        return;
      }
      mine.ticks += 1;
      if (mine.ticks > PRACTICE_POLL_LIMIT) {
        stopWatching();
        return;
      }
      if (typeof pinalert.fetchReports === 'function') {
        pinalert.fetchReports();
      }
    }, PRACTICE_POLL_MS);
    // The report may already be confirmed in the state it was posted into.
    checkWatched(mine);
  }

  // onPosted runs for a created practice report. The post window is still
  // closing when the event arrives, so the toast and the opening wait one tick:
  // the report then opens on its trust block (the detail sheet on the phone, the
  // popup on the laptop) as if its row or its pin had been tapped.
  function onPosted(report) {
    if (!report || report.id === undefined || report.id === null) {
      return;
    }
    var id = report.id;
    var pinalert = app();
    markPosted();
    window.setTimeout(function () {
      if (pinalert && typeof pinalert.showToast === 'function') {
        pinalert.showToast(POSTED_TOAST);
      }
      var map = window.PinalertMap;
      var opened = !!(map && typeof map.openReport === 'function' && map.openReport(id));
      if (!opened && pinalert && typeof pinalert.openReport === 'function') {
        pinalert.openReport(id);
      }
    }, 0);
    watchPractice(id);
  }

  // onEndedVisit is called by the app when the Demo API says this visit is gone
  // (404, field visit). The page starts again at /demo and keeps from=welcome
  // when it came with it; no other value of from is carried.
  function onEndedVisit() {
    var search = window.location && typeof window.location.search === 'string' ? window.location.search : '';
    var from = /(?:^|[?&])from=([^&]*)/.exec(search);
    var target = '/demo';
    if (from && from[1] === WELCOME_WORD) {
      target += '?from=' + WELCOME_WORD;
    }
    stopWatching();
    window.location.replace(target);
  }

  if (isDemoPage()) {
    document.addEventListener(REPORT_POSTED_EVENT, function (e) {
      onPosted(e && e.detail ? e.detail.report : null);
    });
    window.PinalertDemoEnded = onEndedVisit;
  }

  // One visit across the three places (plan 05-19, D-01, D-05).
  //
  // The bars of a Demo page link to the other places with ?v=<visit>, so
  // Nearby, Official alerts and My activity show one world in one visit. The
  // visit is only a hand over: as soon as a page loads it takes the v parameter
  // off its own address with history.replaceState, so a reload or a copied
  // address starts a fresh Demo (leaving or reloading starts the Demo fresh), and
  // nothing is kept in the browser. The other parameters (from, post) stay.
  //
  // The wordmark and the Report links are written by the shared bar with the
  // bare Demo address, so this file adds the visit to them from the page's own
  // data-visit, and from=welcome when the address says so. A visit of any other
  // shape than the ids the server hands out is never written into a link.
  var VISIT_PATTERN = /^[A-Za-z0-9_-]{22}$/;
  var VISIT_PARAM = 'v';

  function searchOf() {
    var loc = window.location;
    return loc && typeof loc.search === 'string' ? loc.search : '';
  }

  // dropVisit rewrites the address without the v parameter. An address without
  // it, and a page without history, are left as they are.
  function dropVisit() {
    var loc = window.location;
    var hist = window.history;
    if (!loc || !hist || typeof hist.replaceState !== 'function') {
      return;
    }
    var search = searchOf();
    var pairs = search.replace(/^\?/, '').split('&').filter(function (pair) {
      return pair !== '';
    });
    var kept = pairs.filter(function (pair) {
      return pair.split('=')[0] !== VISIT_PARAM;
    });
    if (kept.length === pairs.length) {
      return;
    }
    var path = typeof loc.pathname === 'string' ? loc.pathname : '/demo';
    var hash = typeof loc.hash === 'string' ? loc.hash : '';
    hist.replaceState(hist.state, '', path + (kept.length ? '?' + kept.join('&') : '') + hash);
  }

  // carryVisit adds the visit to the bar links that do not name one.
  function carryVisit() {
    if (typeof document.querySelector !== 'function' || typeof document.querySelectorAll !== 'function') {
      return;
    }
    var holder = document.querySelector('[data-visit]');
    var visit = holder ? holder.getAttribute('data-visit') : null;
    if (typeof visit !== 'string' || !VISIT_PATTERN.test(visit)) {
      return;
    }
    var from = /(?:^|[?&])from=welcome(?:&|$)/.test(searchOf()) ? '&from=' + WELCOME_WORD : '';
    var links = document.querySelectorAll('a[data-open-report], a.app-topbar__brand');
    for (var i = 0; i < links.length; i += 1) {
      var href = links[i].getAttribute('href');
      if (typeof href !== 'string' || href.indexOf('/demo') !== 0 || /[?&]v=/.test(href)) {
        continue;
      }
      links[i].setAttribute('href', href + (href.indexOf('?') === -1 ? '?' : '&') + VISIT_PARAM + '=' + visit + from);
    }
  }

  carryVisit();
  dropVisit();

  // The step line (quick 261126-x3r).
  //
  // The Demo's Nearby page draws one short line under the strip that says what
  // to try next: post a practice report, watch people nearby confirm it, then
  // confirm or dispute a report near you. It moves on by itself. Three flags,
  // which never go back once set, come from the post event and from the
  // server's own feed fields:
  //
  //   - posted: the practice post event, or a report of the visitor's own
  //     (is_own_report) in the feed;
  //   - confirmed: the visitor's own report reads confirmed_by_people;
  //   - voted: another report carries the visitor's vote (your_vote is confirm
  //     or dispute). A Too far refusal saves no vote, and Mark resolved changes
  //     another field, so neither counts.
  //
  // The line shows the first step not done, so a step done out of order counts.
  // It is a polite live region: a change is written on the next tick, after the
  // practice announcement of the same moment, through setText, and it never
  // moves focus. Only a page that draws #demo-steps takes part: anywhere else
  // this section subscribes to nothing and writes nothing.
  var STEPS_TEXT_ID = 'demo-steps-text';
  var STEP_LINES = [
    'Step 1 of 3: Post a practice report',
    'Step 2 of 3: Watch people nearby confirm it',
    'Step 3 of 3: Confirm or dispute a report near you',
    "That's it. Look around, or exit the demo."
  ];

  // steps is the running line, or null where there is none.
  var steps = null;

  // stepIndex is the first step not done: 0 to 2, or 3 when all are done.
  function stepIndex() {
    if (!steps.posted) {
      return 0;
    }
    if (!steps.confirmed) {
      return 1;
    }
    return steps.voted ? 3 : 2;
  }

  // writeStep writes the current line when it changed. A hidden line is left
  // as it is.
  function writeStep() {
    if (!steps || steps.box.hidden) {
      return;
    }
    var index = stepIndex();
    if (index === steps.shown) {
      return;
    }
    steps.shown = index;
    var pinalert = app();
    if (pinalert && typeof pinalert.setText === 'function') {
      pinalert.setText(steps.text, STEP_LINES[index]);
    } else {
      steps.text.textContent = STEP_LINES[index];
    }
  }

  // scheduleStep asks for one write on the next tick, when the line would
  // change. Only one is ever waiting.
  function scheduleStep() {
    if (!steps || steps.waiting || steps.box.hidden || stepIndex() === steps.shown) {
      return;
    }
    steps.waiting = true;
    window.setTimeout(function () {
      steps.waiting = false;
      writeStep();
    }, 0);
  }

  // markPosted is the practice post event's part: the first step is done.
  function markPosted() {
    if (!steps) {
      return;
    }
    steps.posted = true;
    scheduleStep();
  }

  // readSteps sets the flags from the feed state the app holds.
  function readSteps(state) {
    if (!steps) {
      return;
    }
    var list = state && state.reports;
    if (Array.isArray(list)) {
      for (var i = 0; i < list.length; i += 1) {
        var report = list[i];
        if (!report) {
          continue;
        }
        if (report.is_own_report === true) {
          steps.posted = true;
          if (report.confirmed_by_people === true) {
            steps.confirmed = true;
          }
        } else if (report.your_vote === 'confirm' || report.your_vote === 'dispute') {
          steps.voted = true;
        }
      }
    }
    scheduleStep();
  }

  // initSteps starts the line where the page draws one and the app can tell
  // about the feed.
  function initSteps() {
    var box = stepsLine();
    var text = typeof document.getElementById === 'function' ? document.getElementById(STEPS_TEXT_ID) : null;
    var pinalert = app();
    if (!box || !text || !isDemoPage() || !pinalert || typeof pinalert.subscribe !== 'function') {
      return;
    }
    steps = { box: box, text: text, posted: false, confirmed: false, voted: false, shown: 0, waiting: false };
    readSteps(pinalert.state);
    pinalert.subscribe(readSteps);
  }

  initSteps();

  window.PinalertDemoSteps = { STEP_LINES: STEP_LINES, stepIndex: function () { return steps ? stepIndex() : null; } };

  window.PinalertDemoPractice = {
    PRACTICE_POLL_MS: PRACTICE_POLL_MS,
    onPosted: onPosted,
    watchPractice: watchPractice,
    stopWatching: stopWatching,
    announceConfirmed: announceConfirmed,
    onEndedVisit: onEndedVisit
  };
}());
