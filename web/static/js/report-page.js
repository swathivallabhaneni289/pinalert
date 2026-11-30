// report-page.js is the body of the report page: the Share button, the history
// called What happened so far, and an empty mount point for the comments. It is
// built once per report card and refreshed in place, and it is mount agnostic:
// it holds no breakpoint test, no panel width and no host class, because
// placement belongs to the host (map.js today, the laptop panel later; D-17,
// D-18, UI-SPEC Surface 1). It holds no trust rule and no threshold either: the
// trust block above it is trust.js's own, drawn by the card, and this file only
// reads the numbers the feed sends to notice that the history is out of date
// (A-P8-7). Comments mount into report-page__comments (comments.js, plan
// 08-16), which opens and closes with the page and polls on its own timer.
//
// The history comes from GET /api/reports/{id}/timeline. The server writes
// every sentence, so each one is shown as text, never as markup. The page
// fetches only while a host shows it and the report is open, once on open,
// once more when the trust numbers, the visibility, the view or the reader's
// own vote change, and every TIMELINE_POLL_MS while the tab is visible. A
// refresh writes into the nodes it already has: it never rebuilds the page,
// never moves focus and never replaces the comments mount point (research
// Pitfall 6).
//
// Every number in this file is a named constant on its own line below. The
// history is a record the server built; nothing here compares a count with a
// limit.
//
// Amended 2026-11-27 (owner, quick 261127-03h: "we should have the comment
// section also"): the Demo page builds this page too, through the Demo's two
// seams. The history is read from apiBase() + '/reports/{id}/timeline', which
// is /api on every real page and the visit's sandbox path on the Demo page
// (window.PinalertApiBase, set by api-base.js). A page marked data-demo="1"
// with no usable base fails closed: no request goes out and the error block
// shows. Share never shows on the Demo page (isDemoPage), whatever scripts
// loaded, because the Demo has no share route.
window.PinalertReportPage = (function () {
  'use strict';

  var TIMELINE_POLL_MS = 30000;
  var TIMELINE_TIMEOUT_MS = 10000;
  var JUST_NOW_MS = 60000;
  var SKELETON_ROWS = 3;
  var HALF_DAY_HOURS = 12;
  var TWO_DIGITS = 10;
  var STATUS_GONE = 404;

  var HISTORY_TITLE = 'What happened so far';
  var ERROR_TITLE = "Couldn't load the history";
  var ERROR_LINE = 'Check your connection and try again.';
  var OFFLINE_LINE = "You're offline, so the history can't load. Try again when you have a signal.";
  var RETRY_LABEL = 'Try again';
  var SHARE_LABEL = 'Share';
  // The comments open beside the laptop panel, or full screen on a phone, from
  // a Comments button beside Share (owner, quick 261128-0cw).
  var COMMENTS_LABEL = 'Comments';
  var CLOSE_COMMENTS_LABEL = 'Close comments';
  var COMMENTS_ATTRIBUTE = 'data-comments-open';
  var COMMENTS_MODES = ['column', 'sheet', 'none'];
  // A moderator account is view only (owner, 2026-11-24): its page, whose root
  // element is marked data-read-only, never shows Share; the server refuses
  // the share link for it.
  var VIEW_ONLY = !!(document.documentElement && typeof document.documentElement.hasAttribute === 'function' &&
    document.documentElement.hasAttribute('data-read-only'));
  var NOW_WORD = 'Now';
  var WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  var TONES = ['good', 'neutral', 'bad'];
  // The history reads newest first, and each sentence starts with its action
  // word in semibold (owner, quick 261128-0cw: "what happend so far ... maybe
  // you can design it better"). The word comes from the event's kind through
  // this fixed list, never from splitting the server's sentence, and is shown
  // only when the sentence really starts with it; the sentence itself is the
  // server's, unchanged (timelinecopy.go).
  var ACTION_WORDS = {
    posted: 'Posted',
    confirmed: 'Confirmed',
    disputed: 'Disputed',
    resolved: 'Resolved',
    reopened: 'Reopened',
    faded: 'Faded'
  };

  var headingSeq = 0;
  var commentsSeq = 0;
  // The page whose comments set the root attribute last. A close takes the
  // attribute away only when it is its own, so a close and an open in the same
  // turn, in either order, end with the open page's value.
  var commentsOwner = null;

  // The base of the history call: '/api' on every real page, the visit's
  // sandbox path on the Demo page (api-base.js sets window.PinalertApiBase).
  // The same rule as votes.js, fail closed included (Phase 5 review fix
  // CR-B02): when api-base.js did not run, the base is read from the page with
  // the same check, and a page marked data-demo="1" with no usable base
  // answers null, so nothing is sent, never to the real /api.
  var SAFE_BASE = /^\/(?!\/)[A-Za-z\d\/_-]*$/;

  function pageCarrier(attr) {
    var shell = typeof document.getElementById === 'function' ? document.getElementById('app-shell') : null;
    if (shell && shell.getAttribute(attr) !== null) {
      return shell;
    }
    if (typeof document.querySelector !== 'function') {
      return null;
    }
    try {
      return document.querySelector('main[' + attr + ']');
    } catch (err) {
      return null;
    }
  }

  function apiBase() {
    var base = window.PinalertApiBase;
    if (typeof base === 'string' && base !== '') {
      return base;
    }
    var carrier = pageCarrier('data-api-base');
    var own = carrier ? carrier.getAttribute('data-api-base') : null;
    if (typeof own === 'string' && SAFE_BASE.test(own) && own.replace(/\/+$/, '') !== '') {
      return own.replace(/\/+$/, '');
    }
    var demo = pageCarrier('data-demo');
    return demo && demo.getAttribute('data-demo') === '1' ? null : '/api';
  }

  // isDemoPage is true on the Demo page, even when api-base.js failed to load:
  // the flag it sets, or the page carrier's own data-demo="1".
  function isDemoPage() {
    if (window.PinalertDemoPage === true) {
      return true;
    }
    var demo = pageCarrier('data-demo');
    return !!(demo && demo.getAttribute('data-demo') === '1');
  }

  function pad(n) {
    return (n < TWO_DIGITS ? '0' : '') + n;
  }

  function clockWords(at) {
    var hours = at.getHours();
    var shown = hours % HALF_DAY_HOURS;
    if (shown === 0) {
      shown = HALF_DAY_HOURS;
    }
    return shown + ':' + pad(at.getMinutes()) + ' ' + (hours >= HALF_DAY_HOURS ? 'pm' : 'am');
  }

  function sameDay(a, b) {
    return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
  }

  // formatTimelineTime builds the words of the time column from an RFC 3339
  // time: Now for the reader's own line under a minute old, the clock time
  // ("2:10 pm") on the same day and the short weekday and the clock time
  // ("Mon 2:10 pm") on another day. It reads getHours, getMinutes and a fixed
  // weekday list, so the words do not depend on the browser's locale. now may
  // be a Date or a number of milliseconds.
  function formatTimelineTime(iso, now, yours) {
    var at = new Date(iso);
    if (isNaN(at.getTime())) {
      return '';
    }
    var nowMs = now !== null && typeof now === 'object' && typeof now.getTime === 'function' ? now.getTime() :
      (typeof now === 'number' ? now : Date.now());
    if (yours === true && nowMs - at.getTime() < JUST_NOW_MS) {
      return NOW_WORD;
    }
    var clock = clockWords(at);
    if (sameDay(at, new Date(nowMs))) {
      return clock;
    }
    return WEEKDAYS[at.getDay()] + ' ' + clock;
  }

  function signatureOf(report) {
    var trust = report && report.trust ? report.trust : {};
    return [trust.confirmed_places, trust.disputed_places, report.visibility, report.view, report.your_vote].join('|');
  }

  function element(tag, className) {
    var el = document.createElement(tag);
    el.className = className;
    return el;
  }

  // create builds the page for one report card. The nodes are made here, once.
  // The returned object is { el, share, tools, commentsHost, update,
  // setHosted, open, close, refresh, setCommentsMode, openComments,
  // closeComments, commentsOpen }. hooks is optional:
  // hooks.onCommentsChange(open, mode, reason) is called after every change
  // of the comments' open state (quick 261128-0cw). hooks.columnStartsOpen()
  // returning false keeps the column closed when the report opens (quick
  // 261130-nrw); without it the column opens as before.
  function create(report, hooks) {
    var reportId = String(report.id);
    var current = report;
    var lastSig = signatureOf(report);
    var hosted = false;
    var opened = false;
    var gone = false;
    var mode = 'none';
    var seq = 0;
    var inflight = null;
    var inflightTimer = null;
    var pollTimer = null;
    // The history rows on the page, one record per event, in order.
    var rows = [];

    var el = element('section', 'report-page');
    el.hidden = true;

    var section = element('section', 'report-page__timeline');
    var heading = element('h2', 'report-page__heading');
    headingSeq += 1;
    heading.id = 'report-page-history-' + headingSeq;
    Pinalert.setText(heading, HISTORY_TITLE);
    var list = element('ol', 'report-timeline');
    list.setAttribute('aria-labelledby', heading.id);
    list.setAttribute('aria-busy', 'false');
    list.hidden = true;

    var errorBlock = element('div', 'report-timeline__error');
    errorBlock.hidden = true;
    var errorTitle = element('p', 'report-timeline__error-title');
    var errorLine = element('p', 'report-timeline__error-line');
    var retry = element('button', 'report-page__retry');
    retry.setAttribute('type', 'button');
    Pinalert.setText(retry, RETRY_LABEL);
    errorBlock.appendChild(errorTitle);
    errorBlock.appendChild(errorLine);
    errorBlock.appendChild(retry);

    section.appendChild(heading);
    section.appendChild(list);
    section.appendChild(errorBlock);

    el.appendChild(section);

    // The Share button sits in the tools row of the card's actions group, not
    // inside el (map.js places the row). It is hidden until a host shows the
    // page and the Share window script has loaded. Amended 2026-11-28 (owner,
    // quick 261128-0cw: "share option can be smaller maybe just the symbol is
    // enough"): a 44px square with the share glyph alone, named and titled
    // Share.
    var share = element('button', 'vote-btn report-page__share');
    share.setAttribute('type', 'button');
    share.setAttribute('aria-label', SHARE_LABEL);
    share.setAttribute('title', SHARE_LABEL);
    share.hidden = true;

    // The tools row (quick 261128-0cw): Share, then the Comments button.
    var tools = element('div', 'report-page__tools');
    tools.hidden = true;
    tools.appendChild(share);

    // The comments host (quick 261128-0cw). Amended 2026-11-28 (owner: "the
    // comments are placed too down", "i wish the comments open on the side"):
    // the comments no longer sit at the foot of the page. They live in one
    // host, report-comments, which map.js puts in the popup container beside
    // the scrolling wrapper, never inside it, so a fixed column or sheet is
    // never clipped. The host opens as a column beside the laptop panel or
    // full screen on a phone. The mount keeps the report-page class so the
    // comments.css scope still matches. The comments section is comments.js's
    // own (plan 08-16), built once into the mount; a failed comments.js load
    // leaves the page with no host and no Comments button.
    var host = null;
    var mount = null;
    var toggle = null;
    var toggleCount = null;
    var commentsView = null;
    var commentsMode = 'none';
    var commentsShown = false;
    var commentsTotal = typeof report.comment_count === 'number' && report.comment_count > 0 ? report.comment_count : 0;
    var hooksIn = hooks || {};
    var token = {};
    if (window.PinalertComments && typeof window.PinalertComments.create === 'function') {
      commentsSeq += 1;
      host = element('div', 'report-comments');
      host.id = 'report-comments-' + commentsSeq;
      host.hidden = true;
      mount = element('div', 'report-page report-page__comments');
      mount.setAttribute('data-report-id', reportId);
      host.appendChild(mount);
      commentsView = window.PinalertComments.create(report, mount, {
        closeLabel: CLOSE_COMMENTS_LABEL,
        revealPosted: true,
        onClose: function () {
          closeComments('reader');
        },
        onCount: function (total) {
          writeToggleCount(total);
        }
      });
      if (!commentsView) {
        host = null;
        mount = null;
      }
    }
    if (commentsView) {
      toggle = element('button', 'vote-btn report-page__comments-toggle');
      toggle.setAttribute('type', 'button');
      toggle.setAttribute('aria-controls', host.id);
      toggle.setAttribute('aria-expanded', 'false');
      var toggleWord = element('span', 'report-page__comments-word');
      Pinalert.setText(toggleWord, COMMENTS_LABEL);
      toggleCount = element('span', 'report-page__comments-count');
      toggle.appendChild(toggleWord);
      toggle.appendChild(toggleCount);
      tools.appendChild(toggle);
      writeToggleCount(commentsTotal);
      toggle.addEventListener('click', function (evt) {
        evt.stopPropagation();
        if (commentsShown) {
          closeComments('reader');
        } else {
          openComments('reader');
        }
      });
      toggle.addEventListener('keydown', function (evt) {
        if (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar') {
          evt.stopPropagation();
        }
      });
    }
    share.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (window.PinalertShare && typeof window.PinalertShare.open === 'function') {
        window.PinalertShare.open({ reportId: reportId, category: current.category, opener: share });
      }
    });
    share.addEventListener('keydown', function (evt) {
      if (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar') {
        evt.stopPropagation();
      }
    });

    function isActive() {
      return hosted && opened;
    }

    function syncShare() {
      share.hidden = VIEW_ONLY || isDemoPage() ||
        !(hosted && window.PinalertShare && typeof window.PinalertShare.open === 'function');
      if (toggle) {
        toggle.hidden = !hosted;
      }
      tools.hidden = !hosted || (share.hidden && !toggle);
    }

    // writeToggleCount writes the Comments button's count and name from the
    // count the comments heading shows (comments.js onCount), seeded from the
    // server's comment_count, so the two never disagree (D-03). No comments
    // reads Comments alone.
    function writeToggleCount(total) {
      commentsTotal = typeof total === 'number' && isFinite(total) && total > 0 ? Math.floor(total) : 0;
      if (!toggle) {
        return;
      }
      var words = commentsTotal > 0 ? String(commentsTotal) : '';
      if (toggleCount.textContent !== words) {
        Pinalert.setText(toggleCount, words);
      }
      toggleCount.hidden = words === '';
      toggle.setAttribute('aria-label', words === '' ? COMMENTS_LABEL : COMMENTS_LABEL + ', ' + words);
    }

    function rootEl() {
      var root = document.documentElement;
      return root && typeof root.setAttribute === 'function' ? root : null;
    }

    function setRootMark(value) {
      var root = rootEl();
      if (!root) {
        return;
      }
      root.setAttribute(COMMENTS_ATTRIBUTE, value);
      commentsOwner = token;
    }

    function clearRootMark() {
      var root = rootEl();
      if (!root || commentsOwner !== token) {
        return;
      }
      root.removeAttribute(COMMENTS_ATTRIBUTE);
      commentsOwner = null;
    }

    function focusLost() {
      var active = document.activeElement;
      return !active || active === document.body;
    }

    function focusInHost() {
      var active = document.activeElement;
      if (!active || !host) {
        return false;
      }
      for (var n = active; n; n = n.parentNode) {
        if (n === host) {
          return true;
        }
      }
      return false;
    }

    function tellComments(open, reason) {
      if (typeof hooksIn.onCommentsChange === 'function') {
        hooksIn.onCommentsChange(open, commentsMode, reason);
      }
    }

    // startsOpen says whether the column opens with the full report (quick
    // 261130-nrw): the host may say no where the window leaves too little map
    // beside it. It is asked only where the column would open with the
    // report, never on a resize, so a resize never opens or closes it.
    function startsOpen() {
      return !(typeof hooksIn.columnStartsOpen === 'function' && hooksIn.columnStartsOpen() === false);
    }

    // openComments shows the comments in the current mode: a column beside the
    // laptop panel or the phone's full screen sheet. The laptop bubble has no
    // comments of its own (mode none), so nothing opens there.
    function openComments(reason) {
      if (!host || commentsShown || commentsMode === 'none' || !isActive()) {
        return;
      }
      commentsShown = true;
      host.hidden = false;
      toggle.setAttribute('aria-expanded', 'true');
      setRootMark(commentsMode);
      if (commentsMode === 'sheet') {
        openSheet();
      }
      tellComments(true, reason);
    }

    // closeComments hides them. A close the reader made (the button, the X,
    // Escape, the browser's back) puts focus on the Comments button when focus
    // was in the comments or lost; a close because the report closed or moved
    // touches no focus.
    function closeComments(reason) {
      if (!host || !commentsShown) {
        return;
      }
      var takeFocus = reason !== 'report' && (focusInHost() || focusLost());
      commentsShown = false;
      if (commentsMode === 'sheet') {
        closeSheet();
      }
      host.hidden = true;
      toggle.setAttribute('aria-expanded', 'false');
      clearRootMark();
      if (takeFocus) {
        toggle.focus({ preventScroll: true });
      }
      tellComments(false, reason);
    }

    // setCommentsMode is the host's say where the comments show: 'column'
    // beside the laptop panel, 'sheet' full screen on a phone, 'none' in the
    // laptop bubble. map.js calls it on every placement, so it acts only on a
    // change: a resize that does not cross 900px never reopens a column the
    // reader closed. The column opens whenever the full report opens; the
    // sheet only from the button. Amended 2026-11-30 (quick 261130-nrw):
    // the column only where startsOpen says yes.
    function setCommentsMode(next) {
      var m = COMMENTS_MODES.indexOf(next) >= 0 ? next : 'none';
      if (m === commentsMode) {
        return;
      }
      closeComments('report');
      commentsMode = m;
      if (commentsMode === 'column' && startsOpen()) {
        openComments('report');
      }
    }

    function commentsOpen() {
      return commentsShown;
    }

    // focusComments puts focus on the comments heading while the column is
    // open (quick 261201-0nu): map.js asks for it when the column lies over
    // the report panel and covers the control that had focus.
    function focusComments() {
      if (!commentsShown || commentsMode !== 'column') {
        return;
      }
      var title = headingOf();
      if (title) {
        title.setAttribute('tabindex', '-1');
        title.focus({ preventScroll: true });
      }
    }

    // revealComment opens the comments for a moderator's link (quick
    // 261130-vb9, owner 2026-11-30: "but these complaints doesnt let me see the
    // main report"), the column even where startsOpen says no, or the sheet,
    // and asks the comments to show the linked comment. Reason 'link': the
    // page came with its address, so the sheet pushes no history entry.
    function revealComment(commentId, threadId) {
      openComments('link');
      if (commentsView && typeof commentsView.reveal === 'function') {
        commentsView.reveal(commentId, threadId);
      }
    }

    // ---- The phone sheet (quick 261128-0cw) ----
    // Amended 2026-11-28 (owner: "i like the phone ver"): on a phone the
    // comments open full screen over the report as a modal dialog. While it is
    // open: the host is the dialog, named by the comments heading; focus starts
    // on that heading and Tab and Shift+Tab wrap inside the host (a capture
    // listener, because the comment box stops every key at its form); every
    // other child of the popup container (the scrolling wrapper, Back, the
    // Report heading) is inert, never anything outside the container, since the
    // Delete, Block and Flag boxes are body children; and the host follows the
    // visual viewport so the box stays above the soft keyboard. A close first
    // takes inert away, then the dialog marks, and only then may focus go back
    // to the Comments button, which sits in the wrapper: focus() does nothing
    // inside an inert part of the page.
    var FOCUSABLE = 'a[href], button, input, textarea, select, [tabindex]';
    var sheetInert = [];
    var watchedViewport = null;
    // True when the last Tab inside the sheet went backwards (Shift+Tab).
    var tabBack = false;

    function headingOf() {
      return commentsView && commentsView.heading ? commentsView.heading : null;
    }

    function tabStops() {
      if (!host || typeof host.querySelectorAll !== 'function') {
        return [];
      }
      var all = host.querySelectorAll(FOCUSABLE);
      var out = [];
      for (var i = 0; i < all.length; i++) {
        var n = all[i];
        if (n.disabled || n.getAttribute('tabindex') === '-1') {
          continue;
        }
        if (typeof n.getClientRects === 'function' && n.getClientRects().length === 0) {
          continue;
        }
        out.push(n);
      }
      return out;
    }

    // onSheetKey keeps Tab inside the open sheet. From the heading, where
    // focus starts, Tab goes to the first control and Shift+Tab to the last.
    function onSheetKey(evt) {
      if (evt.key !== 'Tab' || !commentsShown || commentsMode !== 'sheet') {
        return;
      }
      tabBack = evt.shiftKey === true;
      var stops = tabStops();
      var active = document.activeElement;
      var inside = focusInHost();
      if (stops.length === 0) {
        evt.preventDefault();
        return;
      }
      var first = stops[0];
      var last = stops[stops.length - 1];
      var onHeading = active === headingOf();
      if (evt.shiftKey) {
        if (!inside || active === first || onHeading) {
          evt.preventDefault();
          last.focus();
        }
      } else if (!inside || active === last) {
        evt.preventDefault();
        first.focus();
      }
    }

    // onSheetFocusIn brings focus back when it still leaves the open sheet.
    // Safari's Tab skips buttons by default, so from the field it can go
    // past the last stop the key listener knows to the map behind (found in
    // the live check). Focus comes back to the first control, or to the last
    // one after Shift+Tab. A dialog opened from the sheet (Delete, Block, a
    // Flag) keeps its own focus: its box is a dialog element, or it locks the
    // page (the root carries data-modal-open).
    function onSheetFocusIn(evt) {
      if (!host || !commentsShown || commentsMode !== 'sheet') {
        return;
      }
      for (var n = evt.target; n && n.nodeType === 1; n = n.parentNode) {
        if (n === host || n.tagName === 'DIALOG') {
          return;
        }
      }
      var root = document.documentElement;
      if (root && typeof root.hasAttribute === 'function' && root.hasAttribute('data-modal-open')) {
        return;
      }
      var stops = tabStops();
      var to = stops.length > 0 ? (tabBack ? stops[stops.length - 1] : stops[0]) : headingOf();
      tabBack = false;
      if (to) {
        to.focus({ preventScroll: true });
      }
    }

    function followViewport() {
      var vv = window.visualViewport;
      if (!host || !vv || typeof vv.height !== 'number') {
        return;
      }
      host.style.top = (typeof vv.offsetTop === 'number' ? vv.offsetTop : 0) + 'px';
      host.style.height = vv.height + 'px';
      host.style.bottom = 'auto';
    }

    function openSheet() {
      var parent = host.parentNode;
      sheetInert = [];
      if (parent && parent.children) {
        for (var i = 0; i < parent.children.length; i++) {
          var sib = parent.children[i];
          if (sib !== host && typeof sib.setAttribute === 'function' && !sib.hasAttribute('inert')) {
            sib.setAttribute('inert', '');
            sheetInert.push(sib);
          }
        }
      }
      host.setAttribute('role', 'dialog');
      host.setAttribute('aria-modal', 'true');
      var title = headingOf();
      if (title && title.id) {
        host.setAttribute('aria-labelledby', title.id);
      }
      var vv = window.visualViewport;
      if (vv && typeof vv.addEventListener === 'function') {
        watchedViewport = vv;
        vv.addEventListener('resize', followViewport);
        vv.addEventListener('scroll', followViewport);
      }
      followViewport();
      tabBack = false;
      if (typeof document.addEventListener === 'function') {
        document.addEventListener('focusin', onSheetFocusIn, true);
      }
      if (title) {
        title.setAttribute('tabindex', '-1');
        title.focus({ preventScroll: true });
      }
    }

    function closeSheet() {
      if (typeof document.removeEventListener === 'function') {
        document.removeEventListener('focusin', onSheetFocusIn, true);
      }
      for (var i = 0; i < sheetInert.length; i++) {
        sheetInert[i].removeAttribute('inert');
      }
      sheetInert = [];
      host.removeAttribute('role');
      host.removeAttribute('aria-modal');
      host.removeAttribute('aria-labelledby');
      if (watchedViewport) {
        watchedViewport.removeEventListener('resize', followViewport);
        watchedViewport.removeEventListener('scroll', followViewport);
        watchedViewport = null;
      }
      host.style.top = '';
      host.style.height = '';
      host.style.bottom = '';
    }

    if (host) {
      host.addEventListener('keydown', onSheetKey, true);
    }

    function clearList() {
      rows = [];
      while (list.firstChild) {
        list.removeChild(list.firstChild);
      }
    }

    function showSection() {
      section.hidden = false;
    }

    function showSkeleton() {
      if (mode === 'skeleton') {
        return;
      }
      mode = 'skeleton';
      clearList();
      for (var i = 0; i < SKELETON_ROWS; i++) {
        var row = element('li', 'report-timeline__row report-timeline__row--skeleton');
        row.appendChild(element('span', 'report-timeline__bar report-timeline__bar--dot'));
        row.appendChild(element('span', 'report-timeline__bar report-timeline__bar--text'));
        row.appendChild(element('span', 'report-timeline__bar report-timeline__bar--time'));
        list.appendChild(row);
      }
      list.setAttribute('aria-busy', 'true');
      list.hidden = false;
      errorBlock.hidden = true;
      showSection();
    }

    function showError(line) {
      mode = 'error';
      clearList();
      list.setAttribute('aria-busy', 'false');
      list.hidden = true;
      Pinalert.setText(errorTitle, ERROR_TITLE);
      Pinalert.setText(errorLine, line);
      errorBlock.hidden = false;
      showSection();
    }

    function markGone() {
      gone = true;
      mode = 'none';
      clearList();
      list.setAttribute('aria-busy', 'false');
      list.hidden = true;
      errorBlock.hidden = true;
      section.hidden = true;
    }

    function makeRow() {
      var row = element('li', 'report-timeline__row');
      var time = element('time', 'report-timeline__time');
      var dot = element('span', 'report-timeline__dot');
      dot.setAttribute('aria-hidden', 'true');
      var text = element('p', 'report-timeline__text');
      // The sentence is read before its time (quick 261128-0cw).
      row.appendChild(dot);
      row.appendChild(text);
      row.appendChild(time);
      return { el: row, time: time, dot: dot, text: text, key: null };
    }

    // actionWord is the word to show in semibold at the start of the
    // sentence: the kind's own word when the sentence starts with it and a
    // space or a full stop, else none ("You confirmed it.", "No longer marked
    // Disputed.").
    function actionWord(event, words) {
      var kind = typeof event.kind === 'string' ? event.kind : '';
      if (!Object.prototype.hasOwnProperty.call(ACTION_WORDS, kind)) {
        return '';
      }
      var word = ACTION_WORDS[kind];
      if (words.indexOf(word) !== 0) {
        return '';
      }
      var next = words.charAt(word.length);
      return next === ' ' || next === '.' ? word : '';
    }

    // writeText writes the sentence as text nodes only: a strong with the
    // action word, then the rest, or the whole sentence as one text node.
    // The row's text always equals the server's sentence.
    function writeText(node, words, bold) {
      while (node.firstChild) {
        node.removeChild(node.firstChild);
      }
      if (bold !== '') {
        var strong = document.createElement('strong');
        strong.appendChild(document.createTextNode(bold));
        node.appendChild(strong);
        node.appendChild(document.createTextNode(words.slice(bold.length)));
      } else {
        node.appendChild(document.createTextNode(words));
      }
    }

    // writeRow writes one event into a row it already has. A node is written
    // only when its words change, so a refresh leaves a reader's selection
    // alone.
    function writeRow(row, event) {
      var time = row.time;
      var dot = row.dot;
      var text = row.text;
      var tone = TONES.indexOf(event.tone) >= 0 ? event.tone : 'neutral';
      var when = formatTimelineTime(event.at, Date.now(), event.yours === true);
      if (time.textContent !== when) {
        Pinalert.setText(time, when);
      }
      time.setAttribute('datetime', typeof event.at === 'string' ? event.at : '');
      var dotClass = 'report-timeline__dot report-timeline__dot--' + tone;
      if (dot.className !== dotClass) {
        dot.className = dotClass;
      }
      var words = typeof event.text === 'string' ? event.text : '';
      var bold = actionWord(event, words);
      var key = bold + '|' + words;
      if (row.key !== key) {
        row.key = key;
        writeText(text, words, bold);
      }
    }

    function render(body) {
      var events = body && Array.isArray(body.events) ? body.events : null;
      if (events === null) {
        throw new Error('the history answer has no events');
      }
      if (events.length === 0) {
        markGone();
        return;
      }
      if (mode !== 'rows') {
        clearList();
        mode = 'rows';
      }
      // Newest first: the server sends the events oldest first, so row i
      // shows the event i places from the end. Rows are written in place.
      for (var i = 0; i < events.length; i++) {
        if (!rows[i]) {
          rows[i] = makeRow();
          list.appendChild(rows[i].el);
        }
        writeRow(rows[i], events[events.length - 1 - i]);
      }
      while (rows.length > events.length) {
        list.removeChild(rows.pop().el);
      }
      list.setAttribute('aria-busy', 'false');
      list.hidden = false;
      errorBlock.hidden = true;
      showSection();
    }

    // stopRequest drops the request in flight. The sequence moves on, so the
    // answer of a dropped request is ignored whenever it arrives.
    function stopRequest() {
      seq += 1;
      if (inflightTimer !== null) {
        window.clearTimeout(inflightTimer);
        inflightTimer = null;
      }
      if (inflight !== null) {
        inflight.abort();
        inflight = null;
      }
    }

    // load asks the server for the history. The first answer shows a skeleton;
    // a later one is written over the rows already on the page, and a failed
    // later one leaves those rows alone.
    function load() {
      if (!isActive()) {
        return;
      }
      stopRequest();
      var mine = seq;
      if (navigator.onLine === false) {
        if (mode !== 'rows') {
          showError(OFFLINE_LINE);
        }
        return;
      }
      // A Demo page with no usable base sends nothing (fail closed).
      var base = apiBase();
      if (base === null) {
        if (mode !== 'rows') {
          showError(ERROR_LINE);
        }
        return;
      }
      if (mode !== 'rows') {
        showSkeleton();
      }
      var controller = new AbortController();
      inflight = controller;
      inflightTimer = window.setTimeout(function () {
        controller.abort();
      }, TIMELINE_TIMEOUT_MS);
      fetch(base + '/reports/' + encodeURIComponent(reportId) + '/timeline', {
        credentials: 'same-origin',
        headers: { Accept: 'application/json' },
        signal: controller.signal
      }).then(function (res) {
        if (mine !== seq) {
          return null;
        }
        if (res.status === STATUS_GONE) {
          settle();
          markGone();
          return null;
        }
        if (!res.ok) {
          throw new Error('the history answered with an error');
        }
        return res.json().then(function (body) {
          if (mine !== seq) {
            return;
          }
          settle();
          render(body);
        });
      }).catch(function () {
        if (mine !== seq) {
          return;
        }
        settle();
        if (mode !== 'rows') {
          showError(navigator.onLine === false ? OFFLINE_LINE : ERROR_LINE);
        }
      });
    }

    // settle ends the bookkeeping of the request that just answered.
    function settle() {
      if (inflightTimer !== null) {
        window.clearTimeout(inflightTimer);
        inflightTimer = null;
      }
      inflight = null;
    }

    function tick() {
      if (!isActive() || gone || document.visibilityState !== 'visible') {
        return;
      }
      load();
    }

    // onVisible asks for the history again when the tab comes back, so a
    // reader back from another app does not wait for the next tick (review fix
    // IN-B06). It is listened for only while the poll runs.
    function onVisible() {
      tick();
    }

    function startPolling() {
      if (pollTimer === null) {
        pollTimer = window.setInterval(tick, TIMELINE_POLL_MS);
        if (typeof document.addEventListener === 'function') {
          document.addEventListener('visibilitychange', onVisible);
        }
      }
    }

    function stopPolling() {
      if (pollTimer !== null) {
        window.clearInterval(pollTimer);
        pollTimer = null;
        if (typeof document.removeEventListener === 'function') {
          document.removeEventListener('visibilitychange', onVisible);
        }
      }
    }

    retry.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (!isActive()) {
        return;
      }
      // The button is about to leave the page, so focus goes to the heading
      // of its own section; this is a reader's own press, not a refresh.
      heading.setAttribute('tabindex', '-1');
      heading.focus({ preventScroll: true });
      gone = false;
      mode = 'none';
      load();
    });
    retry.addEventListener('keydown', function (evt) {
      if (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar') {
        evt.stopPropagation();
      }
    });

    // update records what the card now shows. Counts, flags and the history are
    // written into the nodes this page already has; nothing is rebuilt. A
    // changed signature refetches once, and only when the page is showing.
    function update(next) {
      current = next;
      syncShare();
      if (commentsView) {
        commentsView.update(next);
      }
      var sig = signatureOf(next);
      if (sig === lastSig) {
        return;
      }
      lastSig = sig;
      if (isActive()) {
        gone = false;
        load();
      }
    }

    // setHosted says whether a host shows the page. A host that does not show
    // it (the laptop bubble today) leaves it hidden and fetching nothing.
    function setHosted(on) {
      var next = on === true;
      el.hidden = !next;
      var changed = next !== hosted;
      hosted = next;
      syncShare();
      if (!changed) {
        return;
      }
      if (hosted && opened) {
        gone = false;
        startPolling();
        load();
        if (commentsView) {
          commentsView.open();
        }
        if (commentsMode === 'column' && startsOpen()) {
          openComments('report');
        }
      } else if (!hosted) {
        closeComments('report');
        stopPolling();
        stopRequest();
        if (commentsView) {
          commentsView.close();
        }
      }
    }

    // open marks the report as opened. It fetches at once and starts the one
    // interval, when a host shows the page.
    function open() {
      opened = true;
      if (!hosted) {
        return;
      }
      gone = false;
      startPolling();
      load();
      if (commentsView) {
        commentsView.open();
      }
      // The column opens every time the full report opens; the phone sheet
      // starts closed and opens only from the Comments button. Amended
      // 2026-11-30 (quick 261130-nrw): the column too, where startsOpen says
      // no (a narrow laptop window).
      if (commentsMode === 'column' && startsOpen()) {
        openComments('report');
      } else {
        closeComments('report');
      }
    }

    function close() {
      closeComments('report');
      opened = false;
      stopPolling();
      stopRequest();
      if (commentsView) {
        commentsView.close();
      }
    }

    // refresh asks for the history again now, if the page is showing.
    function refresh() {
      if (isActive()) {
        gone = false;
        load();
      }
    }

    return {
      el: el,
      share: share,
      tools: tools,
      commentsHost: host,
      update: update,
      setHosted: setHosted,
      open: open,
      close: close,
      refresh: refresh,
      setCommentsMode: setCommentsMode,
      openComments: openComments,
      closeComments: closeComments,
      commentsOpen: commentsOpen,
      revealComment: revealComment,
      focusComments: focusComments
    };
  }

  return {
    create: create,
    formatTimelineTime: formatTimelineTime
  };
})();
