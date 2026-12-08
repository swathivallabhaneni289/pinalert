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
// demo.js loads first and owns the address and the step line; this file reads
// the address through window.PinalertDemoSteps and hides the step line while it
// plays (setTourPlaying). Plans 02 and 03 add the rest of the beats to the same
// beat list.
(function () {
  'use strict';

  // The words of the bar, in the order the tour uses them. All twelve are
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
    'Now try it yourself'
  ];
  var END_CAPTION = 11;

  // The timing, in milliseconds. A ring shows RING_MS before its tap.
  var START_HOLD_MS = 1200;
  var RING_MS = 1000;
  var AFTER_MS = 500;
  var TYPE_MS = 40;
  var LOOK_MS = 2500;
  var CONFIRMED_HOLD_MS = 2000;
  var END_MS = 3000;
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
  var HEIGHT_PROPERTY = '--demo-tour-height';
  var REPORT_POSTED_EVENT = 'pinalert:report-posted';
  // The open report: the popup (the laptop bubble, the laptop panel and the
  // phone report view alike) that map.js marks as open.
  var OPEN = '.leaflet-popup[data-popup-open="true"]';

  // The beats of Nearby (steps 1 and 2 and the end), in order. A beat is
  // { key, caption (index), kind, find, text, after, until, cap, hold, when,
  // warm }. The kinds are tap, type, look, close and end. when() false skips the
  // beat at once. warm waits for the first rows and a short hold before the
  // first ring.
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
    { key: 'end', caption: END_CAPTION, kind: 'end' }
  ];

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

  // findShown is the first element for the selector that takes part in layout
  // and has no inert ancestor, or null.
  function findShown(selector) {
    var list = document.querySelectorAll(selector);
    for (var i = 0; i < list.length; i += 1) {
      var el = list[i];
      if (typeof el.getClientRects !== 'function' || el.getClientRects().length === 0) {
        continue;
      }
      if (typeof el.closest === 'function' && el.closest('[inert]')) {
        continue;
      }
      return el;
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

  // findTarget polls for a shown element for the selector.
  function findTarget(selector, cap, ok) {
    var found = null;
    waitFor(function () {
      found = findShown(selector);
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

  // scrollIfNeeded brings a target to the middle when it lies under the bar or
  // outside the screen. No smooth option: nothing moves slowly.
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
    if (outside || rectsMeet(rect, barRect)) {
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
    findTarget(beat.find, FIND_WAIT_MS, function (target) {
      ring(target);
      gate(RING_MS, function () {
        var again = findShown(beat.find);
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

  // writeValue sets the box's whole value and says so the way typing does: one
  // bubbling input event.
  function writeValue(box, value) {
    box.value = value;
    box.dispatchEvent(new Event('input', { bubbles: true }));
  }

  // playType rings the box and then types the line into it, one letter every
  // TYPE_MS (the whole line in one write with Reduce motion).
  function playType(beat, next) {
    findTarget(beat.find, FIND_WAIT_MS, function (target) {
      ring(target);
      gate(RING_MS, function () {
        var box = findShown(beat.find);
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
    findTarget(beat.find, FIND_WAIT_MS, function (target) {
      ring(target);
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
          var fresh = findShown(beat.find);
          if (fresh) {
            target = fresh;
            ring(fresh);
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
    root.removeAttribute(ROOT_MARK);
    root.style.removeProperty(HEIGHT_PROPERTY);
    window.PinalertDemoSteps.setTourPlaying(false);
    showTourLink();
    if (hadFocus) {
      focusAfterStop();
    }
  }

  // start builds the bar and starts the beats. The tour starts when the visit
  // is fresh (the page's own visit is not the one the address arrived with: a
  // new world) and no practice post or open report was asked for in the
  // address. Plan 03 adds the hand over resume for the other pages as one more
  // branch here.
  function start() {
    var steps = window.PinalertDemoSteps;
    var visit = steps.pageVisit();
    var fresh = visit !== null && steps.arrivedParam('v') !== visit &&
      steps.arrivedParam('post') === null && steps.arrivedParam('report') === null;
    if (!isNearby() || !fresh) {
      showTourLink();
      return;
    }
    var reduced = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches === true;
    run = {
      reduced: reduced,
      beats: NEARBY_BEATS,
      index: -1,
      key: null,
      caption: null,
      timers: [],
      subs: [],
      gateFn: null,
      ringEl: null,
      ringWatch: null,
      ownId: null,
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
      return isDemoPage() && isNearby() ? NEARBY_BEATS.map(function (beat) { return beat.key; }) : [];
    },
    playing: function () { return run !== null; },
    beat: function () { return run ? run.key : null; },
    stop: stop,
    next: advance
  };

  if (isDemoPage() && window.PinalertDemoSteps) {
    start();
  }
}());
