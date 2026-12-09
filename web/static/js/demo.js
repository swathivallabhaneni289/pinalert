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

  // ARRIVED_SEARCH is the address's query as the page arrived, read before
  // dropVisit takes the visit off it (quick 261126-x3r): the step line's Hide
  // steps choice is carried on the address and read from here.
  var ARRIVED_SEARCH = window.location && typeof window.location.search === 'string' ? window.location.search : '';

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
  // At most half the pretend neighbours' gap (NeighbourInterval), so every step
  // of the climb shows (Phase 5 review fix IN-B02). Amended 2026-12-09 (owner:
  // no unnecessary gaps in the Demo): the gap is 2 s now (it was 4 s), so the
  // poll is one second (it was two) and the climb shows near 2 s and 4 s.
  var PRACTICE_POLL_MS = 1000;
  // The poll gives up after this many ticks (two minutes): the neighbours
  // finish within seconds, so a report that never shows up is a dropped visit or
  // a filtered list and polling forever would only be noise (T-05-94).
  // Amended 2026-12-09: 120 one second ticks, still two minutes (it was 60).
  var PRACTICE_POLL_LIMIT = 120;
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
  // STEPS_PARAM carries the step line's Hide steps choice to the next Demo page
  // of the visit (quick 261126-x3r). It is a hand over like v, so it goes too.
  var STEPS_PARAM = 'steps';
  // TOUR_PARAM carries the guided tour's hand over to the next Demo page of the
  // visit (quick 261209-2jt, 2026-12-09). Like v and steps it is only a hand
  // over, so dropVisit takes it off the address and a reload never resumes it.
  var TOUR_PARAM = 'tour';

  function searchOf() {
    var loc = window.location;
    return loc && typeof loc.search === 'string' ? loc.search : '';
  }

  // dropVisit rewrites the address without the v parameter. An address without
  // it, and a page without history, are left as they are. Amended by quick
  // 261126-x3r: the steps parameter goes with it, so a reload starts a new
  // visit with the step line shown from Step 1. Amended 2026-12-09 (quick
  // 261209-2jt): the tour parameter goes with them, so a reload starts the
  // tour again from step 1 and never resumes a hand over.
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
      var name = pair.split('=')[0];
      return name !== VISIT_PARAM && name !== STEPS_PARAM && name !== TOUR_PARAM;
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
  // The server also keeps these three for the visit, each set once and never
  // cleared (quick 261126-x3r review), and the line starts from them and adds
  // them in: the page draws them as data-posted, data-confirmed and data-voted
  // on #demo-steps, so coming back from My activity or Official alerts never
  // shows a done step as to do; and every Demo feed answer sends them as its
  // Demo-Steps header (state.demoSteps, kept by app.js on a Demo page only),
  // so the line moves on even when the practice report is no longer listed:
  // Mark resolved, a chip or Show: Disputed.
  //
  // The line shows the first step not done, so a step done out of order counts.
  // It is a polite live region: a change is written on the next tick, through
  // setText, and it never moves focus. At the confirmed moment the practice
  // announcement is written first and the step line after it. At the post
  // moment the step line comes first: the feed answer that holds the new
  // report is read before the post event, and the practice toast waits a tick
  // of its own after that event, so "Step 2 of 3" is spoken just before the
  // toast. Only a page that draws #demo-steps takes part: anywhere else this
  // section subscribes to nothing and writes nothing.
  //
  // Its X, Hide steps, hides it for the rest of the visit. The browser keeps
  // nothing: the choice travels as the visit does, as steps=off on the next
  // Demo link that carries the visit, and the server draws the line hidden for
  // it. dropVisit takes steps off the address, so a reload starts at Step 1.
  var STEPS_TEXT_ID = 'demo-steps-text';
  var STEPS_HIDE_ID = 'demo-steps-hide';
  var STEPS_HIDDEN = 'off';
  var STEP_LINES = [
    'Step 1 of 3: Post a practice report',
    'Step 2 of 3: Watch people nearby confirm it',
    'Step 3 of 3: Confirm or dispute a report near you',
    // Amended 2026-12-09: the closing words asked for by the owner (was "That's it. Look
    // around, or exit the demo.").
    "You're ready to help. Create your account and share only what you see."
  ];

  // steps is the running line, or null where there is none.
  var steps = null;

  // hiddenForVisit is true once the visitor pressed Hide steps in this visit:
  // on Nearby after the X, or when the server drew the line hidden; on the
  // Demo's other pages when the page arrived with steps=off for its own visit.
  // While it is true, the Demo links that carry the visit carry steps=off too.
  var hiddenForVisit = false;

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

  // readDone sets the flags a comma separated list of done steps names
  // (posted, confirmed, voted): the Demo feed answer's Demo-Steps header.
  // Other words are ignored, and a flag is only ever set, never cleared.
  function readDone(list) {
    if (typeof list !== 'string' || list === '') {
      return;
    }
    var words = list.split(',');
    for (var i = 0; i < words.length; i += 1) {
      var word = words[i].trim();
      if (word === 'posted') {
        steps.posted = true;
      } else if (word === 'confirmed') {
        steps.confirmed = true;
      } else if (word === 'voted') {
        steps.voted = true;
      }
    }
  }

  // askBell asks the bell to read its list now (quick 261208-wsz plan 03,
  // 2026-12-09): the one reached_live row is written by the world at the very
  // moment the practice report reads confirmed, and the bell would otherwise
  // show it at its next 30 second poll. The event is the one updates.js listens
  // for, fired once, the first time this page sees the confirmed step; a page
  // that loads already confirmed (the marks the server drew) fires nothing, as
  // the bell reads its list on load. It carries no data and sends no request
  // itself.
  function askBell() {
    if (steps.bellAsked) {
      return;
    }
    steps.bellAsked = true;
    if (typeof CustomEvent !== 'function' || typeof document.dispatchEvent !== 'function') {
      return;
    }
    document.dispatchEvent(new CustomEvent('pinalert:updates-refresh'));
  }

  // readSteps sets the flags from the feed state the app holds.
  function readSteps(state) {
    if (!steps) {
      return;
    }
    var wasConfirmed = steps.confirmed;
    readDone(state && state.demoSteps);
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
    if (steps.confirmed && !wasConfirmed) {
      askBell();
    }
    scheduleStep();
  }

  // arrivedParam is the raw value of the first name=value pair of the address
  // the page arrived with, or null when there is none.
  function arrivedParam(name) {
    var pairs = ARRIVED_SEARCH.replace(/^\?/, '').split('&');
    for (var i = 0; i < pairs.length; i += 1) {
      var eq = pairs[i].indexOf('=');
      var key = eq === -1 ? pairs[i] : pairs[i].slice(0, eq);
      if (key === name) {
        return eq === -1 ? '' : pairs[i].slice(eq + 1);
      }
    }
    return null;
  }

  // pageVisit is the visit the page itself names, or null.
  function pageVisit() {
    if (typeof document.querySelector !== 'function') {
      return null;
    }
    var holder = document.querySelector('[data-visit]');
    var visit = holder ? holder.getAttribute('data-visit') : null;
    return typeof visit === 'string' && VISIT_PATTERN.test(visit) ? visit : null;
  }

  // isShown says whether an element takes part in layout, so focus can land.
  function isShown(el) {
    return !!el && typeof el.getClientRects === 'function' && el.getClientRects().length > 0;
  }

  // focusAfterHide moves focus off the line that just went away, to the first
  // control shown of: the map chip All (the first control of the page on both
  // sizes, and pressing it again changes nothing), the open report's close
  // button (the phone hides the map chips while a report is open), and Exit
  // demo, which is always shown. Focus never falls to the page.
  function focusAfterHide() {
    var targets = [
      '.map-chip[data-category=""]',
      '.leaflet-popup a.leaflet-popup-close-button',
      '.demo-strip__exit'
    ];
    for (var i = 0; i < targets.length; i += 1) {
      var el = document.querySelector(targets[i]);
      if (!isShown(el) || typeof el.focus !== 'function') {
        continue;
      }
      el.focus();
      if (document.activeElement === el) {
        return;
      }
    }
  }

  // onHide is the X: the line goes for the rest of the visit, the token shrinks
  // back to the strip at once, and focus moves on only when it was in the line.
  function onHide() {
    var box = stepsLine();
    if (!box) {
      return;
    }
    var active = document.activeElement;
    var hadFocus = !!active && typeof box.contains === 'function' && box.contains(active);
    box.hidden = true;
    hiddenForVisit = true;
    measureStrip();
    if (hadFocus) {
      focusAfterHide();
    }
  }

  // carryHidden adds steps=off to a clicked Demo link that carries the visit,
  // before any #, once the line is hidden for this visit. A link with no visit
  // starts a new world, which shows the line again, and Exit demo leaves the
  // Demo, so both are left alone, as is a link that already says steps.
  function carryHidden(e) {
    if (!hiddenForVisit || !e || !e.target || typeof e.target.closest !== 'function') {
      return;
    }
    var link = e.target.closest('a[href]');
    var href = link ? link.getAttribute('href') : null;
    if (typeof href !== 'string' || !/^\/demo(?:[/?#]|$)/.test(href)) {
      return;
    }
    var hashAt = href.indexOf('#');
    var base = hashAt === -1 ? href : href.slice(0, hashAt);
    var hash = hashAt === -1 ? '' : href.slice(hashAt);
    if (!/[?&]v=/.test(base) || /[?&]steps=/.test(base)) {
      return;
    }
    link.setAttribute('href', base + (base.indexOf('?') === -1 ? '?' : '&') + STEPS_PARAM + '=' + STEPS_HIDDEN + hash);
  }

  // tourPaused is true while the guided tour plays (quick 261209-2jt,
  // 2026-12-09). The tour owns the screen's words then, so the step line is
  // hidden without being hidden by the visitor: hiddenForVisit stays as it was,
  // so a clicked Demo link that carries the visit gets no steps=off from the
  // tour's hiding, and Hide steps still means what the visitor pressed.
  var tourPaused = false;

  // setTourPlaying is called by the tour script. On true the line goes and the
  // token shrinks to the strip alone. On false the line comes back unless the
  // visitor hid it, is written again with the true step on the next tick
  // through setText (the flags kept moving while it was hidden), and the token
  // counts it again. Calling it twice with the same value changes nothing.
  function setTourPlaying(on) {
    var playing = on === true;
    if (playing === tourPaused) {
      return;
    }
    tourPaused = playing;
    var box = stepsLine();
    if (!box) {
      return;
    }
    if (playing) {
      box.hidden = true;
    } else {
      box.hidden = hiddenForVisit;
      if (!box.hidden && steps) {
        steps.shown = -1;
        scheduleStep();
      }
    }
    measureStrip();
  }

  // initSteps starts the line where the page draws one and the app can tell
  // about the feed, and on every Demo page carries a Hide steps choice on.
  function initSteps() {
    if (!isDemoPage()) {
      return;
    }
    var box = stepsLine();
    if (box) {
      hiddenForVisit = box.hidden === true;
      var hide = typeof document.getElementById === 'function' ? document.getElementById(STEPS_HIDE_ID) : null;
      if (hide && typeof hide.addEventListener === 'function') {
        hide.addEventListener('click', onHide);
      }
    } else {
      var visit = pageVisit();
      hiddenForVisit = visit !== null && arrivedParam(STEPS_PARAM) === STEPS_HIDDEN && arrivedParam(VISIT_PARAM) === visit;
    }
    if (typeof document.addEventListener === 'function') {
      document.addEventListener('click', carryHidden, true);
    }
    var text = typeof document.getElementById === 'function' ? document.getElementById(STEPS_TEXT_ID) : null;
    var pinalert = app();
    if (!box || !text || !pinalert || typeof pinalert.subscribe !== 'function') {
      return;
    }
    // The flags start from the visit's own marks, drawn by the server (quick
    // 261126-x3r review), so a page loaded again within the visit keeps them.
    steps = {
      box: box,
      text: text,
      posted: box.getAttribute('data-posted') === '1',
      confirmed: box.getAttribute('data-confirmed') === '1',
      voted: box.getAttribute('data-voted') === '1',
      shown: 0,
      waiting: false,
      bellAsked: box.getAttribute('data-confirmed') === '1'
    };
    readSteps(pinalert.state);
    pinalert.subscribe(readSteps);
  }

  initSteps();

  window.PinalertDemoSteps = {
    STEP_LINES: STEP_LINES,
    stepIndex: function () { return steps ? stepIndex() : null; },
    hiddenForVisit: function () { return hiddenForVisit; },
    onHide: onHide,
    // Amended 2026-12-09 (quick 261209-2jt): what the tour script reads and
    // calls. arrivedParam reads the address as it arrived, pageVisit the visit
    // the page itself names.
    setTourPlaying: setTourPlaying,
    arrivedParam: arrivedParam,
    pageVisit: pageVisit
  };

  window.PinalertDemoPractice = {
    PRACTICE_POLL_MS: PRACTICE_POLL_MS,
    onPosted: onPosted,
    watchPractice: watchPractice,
    stopWatching: stopWatching,
    announceConfirmed: announceConfirmed,
    onEndedVisit: onEndedVisit
  };
}());
