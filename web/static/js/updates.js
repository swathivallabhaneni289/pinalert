// updates.js: the bell's own script (Phase 3.2, plan 08).
//
// It keeps the red count on the bell, fills the bell list with the latest 10
// updates and marks updates read. It makes the only two requests of the bell:
// GET /api/updates and POST /api/updates/read.
//
// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): every row also has a
// small x that removes just that row, with a third request, POST
// /api/updates/dismiss. The row leaves the screen at once; while a remove is on
// its way a poll answer asked before it finished is dropped whole (drawFrom,
// like freshFrom for the count), so the row is never drawn back from an older
// answer. A failed remove puts the row back with a short line. The script
// sends the row's created_at back exactly as the server wrote it and never
// parses a time: a parsed time loses microseconds and would miss the row.
//
// The list head also has Clear all, which asks first (the Log out box style) and
// sends POST /api/updates/clear with the largest drawn id and the first drawn
// row's created_at. It is not optimistic: the list empties only when the server
// says yes, and a row that arrived or was raised again since the list was drawn
// comes back on the poll that follows.
//
// Amended 2026-12-07 (owner, quick 261207-td2: "but the updates doesnt have
// clear all or x"): the Updates page of My activity has the same x on each row
// and the same Clear all in its head, through the same two requests and the same
// box. The page reads each row's id and created_at from its own li
// (data-update-id, data-created-at), never from the bell's last answer, since
// the page lists up to 50 rows and the bell holds 10.
//
// Why this is its own file. app-bar.js opens and closes the list and must stay
// request free (Phase 3.4 pins that). app.js is pinned at two network calls,
// and its refresh timer runs on Nearby only, while the bell is on four pages
// (Nearby, Official alerts, My activity, Settings), two of which do not load
// app.js. Research Pitfall 1 and D-04: the bell uses its own request on its own
// timer. The roadmap says the bell "rides on the existing 30 second refresh";
// that is met by the same 30 second interval, not by the same request. That
// wording has not been put to the owner; raise it at UAT in plain words.
//
// This file needs no other script and no app global, so it works on every page
// that has the bell. Every word comes from the server and is written with
// textContent or setAttribute; no markup is ever built from a string. A row can
// open only "/?report=" plus an id that passes a digits check. Since quick
// 261118-rz6 the rows that say the reader's own report was removed or stays
// removed open the reader's box instead (why, and Ask for review), the
// #review-ask-box dialog the page renders as a child of body; this file reads
// and sends it through the same request helper, at
// "/api/reports/" plus a checked id plus "/review-ask". Since quick 261120-w7m
// the row that says the reader's own report is hidden while it is reviewed
// opens the same box (Under review, with the report), and the box shows the
// author's own report in every state.
//
// The list is frozen while open: an update that arrives while a person reads
// raises the count behind the list and shows the next time the list opens.
// Opening clears the count at once and marks the shown updates read on the
// server; each row keeps its new mark until the list closes. There is no
// "mark all read" button, and the count carries no live region (the number is
// in the button's name only, research Pitfall 11).
(function () {
  'use strict';

  var trigger = document.getElementById('bell-trigger');
  var panel = document.getElementById('bell-list');
  if (!trigger || !panel) {
    return;
  }

  var LIST_URL = '/api/updates';
  var READ_URL = '/api/updates/read';
  var DISMISS_URL = '/api/updates/dismiss';
  var CLEAR_URL = '/api/updates/clear';
  var REMOVE_LABEL_PREFIX = 'Remove ';
  var DEFAULT_INTERVAL_MS = 30000;
  var REQUEST_TIMEOUT_MS = 10000;
  var MAX_ROWS = 10;
  var UNREAD_CAP = 99;
  var LAPTOP_QUERY = '(min-width: 900px)';
  var MIDDLE_DOT = '·';

  // A report id the row link may carry: digits, no leading zero, at most 18.
  var ID_PATTERN = /^[1-9][0-9]{0,17}$/;

  // The address of the reader's box for one report (quick 261118-rz6), built
  // only around an id that passes ID_PATTERN.
  // Quick 261127-kn7 (owner 2026-11-27): a moderator's message on a decision
  // about the reader's own report or comment is shown after this mark. The
  // server holds the same words once (service.ModeratorMessagePrefix).
  var MODERATOR_MESSAGE_PREFIX = 'From a moderator: ';

  // The name rowTarget gives focus on a row's x (quick 261207-mbh); an address
  // never starts with it.
  var REMOVE_TARGET = 'remove:';

  var REVIEW_ASK_PREFIX = '/api/reports/';
  var REVIEW_ASK_SUFFIX = '/review-ask';

  // ---- The Demo (quick 261208-wsz plan 03, 2026-12-09) ---------------------
  //
  // A Demo page is drawn for a real signed in visitor, so the real bell would
  // read and change the real account's bell. On a page that says data-demo="1"
  // every address therefore comes from the page, never from the defaults above:
  // the four bell addresses are the page's own Demo API base plus /updates,
  // /updates/read, /updates/dismiss and /updates/clear, and a row opens the
  // Demo report address the bell's data-report-href holds. Both are checked
  // against a closed pattern before they are used. When either check fails the
  // bell fails closed: it starts nothing, sends nothing and draws no link. A
  // review box row and a follower row are drawn plain on a Demo page, so no
  // request under REVIEW_ASK_PREFIX and no /u/ link can happen there. A real
  // page has no data-demo, so none of this changes it: LIST_URL and the other
  // defaults stay as declared and REPORT_HREF stays '/?report='.
  var REPORT_HREF = '/?report=';
  var SAFE_BASE = /^\/(?!\/)[A-Za-z\d\/_-]*$/;
  var DEMO_BASE = /^\/demo\/api\/v\/[A-Za-z0-9_-]{22}$/;
  var DEMO_REPORT_HREF = /^\/demo\?(?:[A-Za-z0-9_-]+=[A-Za-z0-9_-]*&)*report=$/;

  // pageCarrier is the element that carries a page attribute: the app shell,
  // or main, as comments.js and api-base.js find it.
  function pageCarrier(attr) {
    var shell = typeof document.getElementById === 'function' ? document.getElementById('app-shell') : null;
    if (shell && typeof shell.getAttribute === 'function' && shell.getAttribute(attr) !== null) {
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

  function isDemoPage() {
    if (window.PinalertDemoPage === true) {
      return true;
    }
    var carrier = pageCarrier('data-demo');
    return !!(carrier && carrier.getAttribute('data-demo') === '1');
  }

  // demoBase is the page's Demo API base when it has the exact shape, else null.
  function demoBase() {
    var base = window.PinalertApiBase;
    if (typeof base !== 'string' || base === '') {
      var carrier = pageCarrier('data-api-base');
      base = carrier ? carrier.getAttribute('data-api-base') : null;
    }
    if (typeof base !== 'string' || !SAFE_BASE.test(base)) {
      return null;
    }
    base = base.replace(/\/+$/, '');
    return DEMO_BASE.test(base) ? base : null;
  }

  // demoPageOk is false on a Demo page whose base or report address failed its
  // check, and on that page nothing below runs; it is true on every real page.
  var demoPageOk = true;
  var onDemoPage = isDemoPage();
  if (onDemoPage) {
    var demoApi = demoBase();
    var demoReport = trigger.getAttribute('data-report-href');
    if (demoApi !== null && typeof demoReport === 'string' && DEMO_REPORT_HREF.test(demoReport)) {
      LIST_URL = demoApi + '/updates';
      READ_URL = demoApi + '/updates/read';
      DISMISS_URL = demoApi + '/updates/dismiss';
      CLEAR_URL = demoApi + '/updates/clear';
      REPORT_HREF = demoReport;
    } else {
      demoPageOk = false;
    }
  }
  if (!demoPageOk) {
    return;
  }
  // A Demo page draws no review box row and no follower row (see above).
  var plainOnly = onDemoPage;

  // The plain row that says the reader's own report is hidden for review.
  var KIND_OWN_REVIEW = 'own_review';

  // The follower row (quick 261207-imq): "{username} started following you".
  // It opens the follower's profile, never a report. PROFILE_PATH is the same
  // expression trust.js uses for a profile address.
  var KIND_NEW_FOLLOWER = 'new_follower';
  var PROFILE_PATH = /^\/u\/[a-z\d_][a-z\d_.][a-z\d_.]+$/;

  // The like row (quick 261207-niy, owner 2026-12-07: "it should just say liked
  // your comment"): "{username} liked your comment". It opens the report at
  // the liked comment, the address map.js reads since quick 261130-vb9
  // (/?report=R&comment=C, plus &thread=T for a reply), built only from ids
  // that pass ID_PATTERN and never falling back to a bare report address.
  var KIND_COMMENT_LIKED = 'comment_liked';

  // The comment and reply rows (owner, 2026-12-08: "i think when we click the
  // notification it shuld open the comment section"): "{username} commented on
  // your report" and "{username} replied to your comment". Each opens the
  // report at the newest comment it is about, the like row's address, built
  // only from ids that pass ID_PATTERN. When the server sent no comment (none
  // is shown any more) it opens the report at its comments, COMMENTS_OPEN, a
  // fixed word map.js reads once. Never a bare report address.
  var KIND_COMMENT_ON_YOURS = 'comment_on_yours';
  var KIND_REPLY_TO_YOURS = 'reply_to_yours';
  var COMMENTS_OPEN = '&comments=open';

  // The only severity classes a dot can get. Anything else gets none.
  var SEVERITY_CLASS = { low: 'sev-low', medium: 'sev-medium', critical: 'sev-critical' };

  // The category values the review box's card may draw an icon for, the
  // closed list of app.js KNOWN_CATEGORIES (amended 2026-12-08). Anything else
  // draws the Other icon, as Pinalert.iconClass does.
  var CARD_CATEGORIES = [
    'flood', 'earthquake', 'fire', 'storm_cyclone', 'road_blocked',
    'power_outage', 'shelter_open', 'traffic', 'rescue_needed', 'other'
  ];

  var countEl = document.getElementById('bell-count');
  var bodyEl = document.getElementById('bell-body');
  var loadingEl = document.getElementById('bell-loading');
  var errorEl = document.getElementById('bell-error');
  var staleEl = document.getElementById('bell-stale');
  var rowsEl = document.getElementById('bell-rows');
  var emptyEl = panel.querySelector('.bell-list__empty');
  var removeErrorEl = document.getElementById('bell-remove-error');

  // Clear all and its box (quick 261207-mbh). The box is the native dialog
  // the bar template renders in the Log out box style; it is usable only when
  // every part is there and the browser can show a modal dialog.
  var clearBtn = document.getElementById('bell-clear');
  var clearBox = document.getElementById('bell-clear-confirm');
  var clearTitle = document.getElementById('bell-clear-title');
  var clearError = document.getElementById('bell-clear-error');
  var clearCancel = document.getElementById('bell-clear-cancel');
  var clearYes = document.getElementById('bell-clear-yes');
  var clearUsable = !!(clearBox && clearTitle && clearError && clearCancel && clearYes &&
    typeof clearBox.showModal === 'function');

  var last = null; // the last good answer: { unread, updates }
  var lastFailed = false; // the most recent poll failed
  var stopped = false; // the person is signed out: stop polling quietly
  var inFlight = false;
  var queued = false;
  var open = false;
  var shownRows = false; // rows were drawn in the current open session
  var shownKey = ''; // rowsKey of the rows on screen in this open session
  var sessionNew = {}; // ids drawn with the new mark in this open session
  var firstLink = null;
  var intervalId = null;
  var pollSeq = 0; // how many polls have started
  var freshFrom = 0; // only an answer to a poll with a number from here sets the count
  var readsInFlight = 0;
  var readUpTo = 0; // the largest id this page has asked the server to mark read
  var drawFrom = 0; // only an answer to a poll with a number from here may change the rows
  var writesInFlight = 0; // removes and clears on their way; while any, no answer may change the rows
  var clearBusy = false; // a Clear is on its way
  var clearBounds = null; // { upTo, createdAt } of what was drawn when the box opened
  var clearByTap = false; // the box was opened and answered by pointer presses: no focus ring after it
  var clearForPage = false; // the box was asked by the Updates page's Clear all (quick 261207-td2)

  // ---- Words --------------------------------------------------------------

  // clampUnread turns the server's count into a whole number from 0 to 99.
  function clampUnread(value) {
    var n = Number(value);
    if (!isFinite(n) || n < 0) {
      return 0;
    }
    return Math.min(Math.floor(n), UNREAD_CAP);
  }

  // badgeText is the digits on the badge: nothing at zero, 1 to 9, then 9+.
  function badgeText(n) {
    if (!(n > 0)) {
      return '';
    }
    return n >= 10 ? '9+' : String(n);
  }

  // buttonLabel is the bell button's name (P32-C2).
  function buttonLabel(n) {
    if (!(n > 0)) {
      return 'Updates';
    }
    if (n >= UNREAD_CAP) {
      return 'Updates, 99 or more new';
    }
    return 'Updates, ' + n + ' new';
  }

  function text(value) {
    return typeof value === 'string' ? value : '';
  }

  // setBadge shows the count on the bell and in its name, quietly.
  function setBadge(n) {
    var shown = badgeText(n);
    if (countEl) {
      countEl.textContent = shown;
      countEl.hidden = shown === '';
    }
    trigger.setAttribute('aria-label', buttonLabel(n));
  }

  // ---- The request --------------------------------------------------------

  // request sends one request with a time limit that also covers reading the
  // body, so a request WebKit leaves unsettled still ends. It resolves to
  // {status, ok, body} and rejects on a network failure or the limit. It is the
  // helper settings.js uses; this file carries its own copy because it must not
  // depend on another script.
  function request(url, init, ms) {
    var controller = typeof AbortController === 'function' ? new AbortController() : null;
    if (controller !== null) {
      init.signal = controller.signal;
    }
    var timer = null;
    var expired = new Promise(function (resolve, reject) {
      timer = window.setTimeout(function () {
        timer = null;
        if (controller !== null) {
          controller.abort();
        }
        reject(new Error('no answer in time'));
      }, ms);
    });
    expired.catch(function () {});
    function clear() {
      if (timer !== null) {
        window.clearTimeout(timer);
        timer = null;
      }
    }
    var work = fetch(url, init).then(function (res) {
      return res.json().then(function (body) {
        return body;
      }, function () {
        return {};
      }).then(function (body) {
        return { status: res.status, ok: res.ok, body: body };
      });
    });
    return Promise.race([work, expired]).then(function (answer) {
      clear();
      return answer;
    }, function (err) {
      clear();
      throw err;
    });
  }

  // ---- Drawing the list ---------------------------------------------------

  // boxId is the report id whose box a row opens, or the empty string: only
  // the removed and stays removed rows about the reader's own report carry
  // review_report_id, and only while that report is still removed (quick
  // 261118-rz6, which replaced vvb's Policy link on the removed row). It is
  // checked first, so a box row is never a link. Amended 2026-11-20 (quick
  // 261120-w7m): the hidden while reviewed row (own_review) carries
  // review_report_id too while the report is under review or removed; the
  // server decides when it is set, so this check takes it like the others.
  function boxId(u) {
    if (plainOnly) {
      return '';
    }
    return carriesBox(u) ? String(u.review_report_id) : '';
  }

  // carriesBox is true for a row the server marked as a box row, whatever the
  // page. On a Demo page such a row is drawn plain (boxId is empty there), and
  // rowHref still gives it no link, so it never falls through to a report.
  function carriesBox(u) {
    return u.available === true && ID_PATTERN.test(String(u.review_report_id));
  }

  // commentHref is the report at one comment, /?report=R&comment=C, with
  // &thread=T added only when the thread id passes too. The caller has checked
  // the report and comment ids.
  function commentHref(u) {
    var href = REPORT_HREF + String(u.report_id) + '&comment=' + String(u.comment_id);
    if (ID_PATTERN.test(String(u.thread_id))) {
      href += '&thread=' + String(u.thread_id);
    }
    return href;
  }

  // rowHref is the one address a row opens, or the empty string for a plain
  // row or a box row.
  function rowHref(u) {
    if (carriesBox(u)) {
      return '';
    }
    // A follower row opens the follower's profile only when the server's path
    // has the shape of a profile address, and never falls through to a report.
    if (u.kind === KIND_NEW_FOLLOWER) {
      if (!plainOnly && u.available === true && typeof u.profile_path === 'string' && PROFILE_PATH.test(u.profile_path)) {
        return u.profile_path;
      }
      return '';
    }
    // A like row opens the report at the liked comment, only when the report
    // and the comment ids both pass; the thread id is added only when it passes
    // too. Anything else is a plain row, never a bare report link.
    if (u.kind === KIND_COMMENT_LIKED) {
      if (u.available === true && ID_PATTERN.test(String(u.report_id)) && ID_PATTERN.test(String(u.comment_id))) {
        return commentHref(u);
      }
      return '';
    }
    // A comment or reply row opens the report at its comment, or at its
    // comments when no comment id passes.
    if (u.kind === KIND_COMMENT_ON_YOURS || u.kind === KIND_REPLY_TO_YOURS) {
      if (u.available === true && ID_PATTERN.test(String(u.report_id))) {
        if (ID_PATTERN.test(String(u.comment_id))) {
          return commentHref(u);
        }
        return REPORT_HREF + String(u.report_id) + COMMENTS_OPEN;
      }
      return '';
    }
    if (u.available === true && u.kind !== 'more' && ID_PATTERN.test(String(u.report_id))) {
      return REPORT_HREF + String(u.report_id);
    }
    return '';
  }

  function isLinkRow(u) {
    return rowHref(u) !== '';
  }

  // marksNew says whether a row may carry the new mark while unread: every link
  // row, every box row (quick 261118-rz6), and the plain row that says the
  // reader's own report is hidden for review (quick 261117-vvb review,
  // 2026-11-18).
  function marksNew(u) {
    return isLinkRow(u) || boxId(u) !== '' || (u.available === true && u.kind === KIND_OWN_REVIEW);
  }

  // typeLine is the words of a row's type line: "{category} · {severity}" and,
  // when the server sent one, " · {area}" (quick 261119-sps, owner 2026-11-19).
  // With no area the line is exactly as before. Only called for a row with a
  // category, so a row with no type line never shows an area.
  function typeLine(u) {
    var words = u.category;
    if (text(u.severity) !== '') {
      words += ' ' + MIDDLE_DOT + ' ' + u.severity;
    }
    if (text(u.area) !== '') {
      words += ' ' + MIDDLE_DOT + ' ' + u.area;
    }
    return words;
  }

  function severityClass(level) {
    return typeof level === 'string' && Object.prototype.hasOwnProperty.call(SEVERITY_CLASS, level) ? SEVERITY_CLASS[level] : '';
  }

  function span(className, words) {
    var el = document.createElement('span');
    el.setAttribute('class', className);
    el.textContent = words;
    return el;
  }

  // buildRow draws one update (UI-SPEC A3). A link row is one anchor to the
  // report; the "and N more" and "no longer available" shapes are plain blocks
  // that cannot be focused or pressed.
  //
  // The row that says the reader's own report is hidden for review is plain but
  // is news, so it carries the new mark while unread like a link row, and says
  // New. to a screen reader through hidden text, since a plain block has no
  // label (quick 261117-vvb review, 2026-11-18). Other plain rows never do.
  // Since quick 261120-w7m that row is a box row or a link row while its
  // report exists, so it is plain only once the report is gone.
  //
  // A box row (quick 261118-rz6) is one button that opens the reader's box for
  // that report. It is named by its label like a link row and carries the new
  // mark the same way.
  function buildRow(u, newIds) {
    var li = document.createElement('li');
    var link = isLinkRow(u);
    var box = boxId(u);
    var ownPlain = !link && box === '' && marksNew(u);
    var isNew = marksNew(u) && newIds[Number(u.id)] === true;
    var classes = 'bell-row';
    if (isNew) {
      classes += ' bell-row--new';
    }
    if (!link && box === '') {
      classes += ' bell-row--plain';
    }
    if (box !== '') {
      classes += ' bell-row--box';
    }
    if (u.kind === 'more') {
      classes += ' bell-row--more';
    }
    var el = document.createElement(link ? 'a' : (box !== '' ? 'button' : 'div'));
    el.setAttribute('class', classes);
    if (link || box !== '') {
      if (link) {
        el.setAttribute('href', rowHref(u));
      } else {
        el.setAttribute('type', 'button');
        el.setAttribute('data-review-ask', box);
        el.setAttribute('aria-haspopup', 'dialog');
      }
      if (text(u.label) !== '') {
        el.setAttribute('aria-label', u.label);
      }
      if (firstLink === null) {
        firstLink = el;
      }
    }
    if (ownPlain && isNew) {
      el.appendChild(span('visually-hidden', 'New. '));
    }
    el.appendChild(span('bell-row__event', text(u.event)));
    if (text(u.report_line) !== '') {
      el.appendChild(span('bell-row__line', u.report_line));
    }
    if (text(u.category) !== '') {
      var what = document.createElement('span');
      what.setAttribute('class', 'bell-row__what');
      var dot = document.createElement('span');
      var sev = severityClass(u.severity_level);
      dot.setAttribute('class', sev === '' ? 'bell-row__sev' : 'bell-row__sev ' + sev);
      dot.setAttribute('aria-hidden', 'true');
      what.appendChild(dot);
      what.appendChild(document.createTextNode(typeLine(u)));
      el.appendChild(what);
    }
    // Quick 261127-qub: a removed comment's reason, right after the type line
    // and before the message, as text.
    if (text(u.why) !== '') {
      el.appendChild(span('bell-row__why', u.why));
    }
    // Quick 261127-kn7: the moderator's message, after the type line and
    // before the trust line and the time, as text.
    if (text(u.moderator_message) !== '') {
      el.appendChild(span('bell-row__message', MODERATOR_MESSAGE_PREFIX + u.moderator_message));
    }
    if (text(u.trust) !== '') {
      el.appendChild(span('bell-row__trust', u.trust));
    }
    el.appendChild(span('bell-row__when', text(u.when)));
    li.appendChild(el);
    // Quick 261207-mbh: the x is its own button after the row element, never
    // inside the anchor or the box button. It needs an id that passes the
    // digits check and the server's created_at, which it sends back verbatim.
    if (ID_PATTERN.test(String(u.id)) && text(u.created_at) !== '') {
      li.appendChild(buildRemove(u));
    }
    return li;
  }

  // removeLabel is the x's name: Remove plus the row's words, with the leading
  // New. of an unread row dropped; the event words when the row has no label.
  function removeLabel(u) {
    var words = text(u.label) !== '' ? u.label.replace(/^New\. /, '') : text(u.event);
    return (REMOVE_LABEL_PREFIX + words).replace(/\s+$/, '');
  }

  function buildRemove(u) {
    var button = document.createElement('button');
    button.setAttribute('type', 'button');
    button.setAttribute('class', 'bell-row__remove');
    button.setAttribute('data-remove', String(u.id));
    button.setAttribute('aria-label', removeLabel(u));
    var icon = document.createElement('span');
    icon.setAttribute('class', 'app-icon app-icon--x');
    icon.setAttribute('aria-hidden', 'true');
    button.appendChild(icon);
    return button;
  }

  // showOnly shows one of the four bodies of the list and hides the rest. The
  // body is busy only while it loads.
  function showOnly(which) {
    if (loadingEl) {
      loadingEl.hidden = which !== 'loading';
    }
    if (errorEl) {
      errorEl.hidden = which !== 'error';
    }
    if (rowsEl) {
      rowsEl.hidden = which !== 'rows';
    }
    if (emptyEl) {
      emptyEl.hidden = which !== 'empty';
    }
    // Quick 261207-mbh: Clear all shows only while the list shows rows.
    if (clearBtn) {
      clearBtn.hidden = which !== 'rows';
    }
    if (bodyEl) {
      if (which === 'loading') {
        bodyEl.setAttribute('aria-busy', 'true');
      } else {
        bodyEl.removeAttribute('aria-busy');
      }
    }
  }

  function setStale(on) {
    if (staleEl) {
      staleEl.hidden = !on;
    }
  }

  // render draws the rows. newIds holds the ids to draw with the new mark.
  function render(updates, newIds) {
    if (!rowsEl) {
      return;
    }
    rowsEl.textContent = '';
    firstLink = null;
    for (var i = 0; i < updates.length; i++) {
      if (updates[i] && typeof updates[i] === 'object') {
        rowsEl.appendChild(buildRow(updates[i], newIds || {}));
      }
    }
    showOnly(updates.length > 0 ? 'rows' : 'empty');
  }

  // ---- Read marks ---------------------------------------------------------

  // applyLocalRead drops the unread flag from every row up to what this page
  // has already asked the server to mark, so the next open does not draw it
  // new again from an older answer.
  function applyLocalRead(updates) {
    for (var i = 0; i < updates.length; i++) {
      if (updates[i] && Number(updates[i].id) <= readUpTo) {
        updates[i].unread = false;
      }
    }
  }

  // sendRead asks the server to mark the account's updates up to an id read,
  // then polls for the true count. While it runs, no poll answer may set the
  // count: one asked before the mark finished would bring the old number back.
  function sendRead(upTo) {
    var previous = readUpTo;
    if (upTo > readUpTo) {
      readUpTo = upTo;
    }
    readsInFlight += 1;
    freshFrom = Infinity;
    function done(ok) {
      if (!ok && readUpTo === upTo) {
        readUpTo = previous;
      }
      readsInFlight -= 1;
      if (readsInFlight === 0) {
        freshFrom = pollSeq + 1;
      }
      poll();
    }
    request(READ_URL, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ up_to: upTo })
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      done(answer.ok === true);
    }, function () {
      done(false);
    });
  }

  // ---- Removing one row (quick 261207-mbh) --------------------------------

  function hideRemoveError() {
    if (removeErrorEl) {
      removeErrorEl.hidden = true;
      removeErrorEl.textContent = '';
    }
  }

  function showRemoveError() {
    if (removeErrorEl) {
      removeErrorEl.textContent = text(removeErrorEl.getAttribute('data-failed'));
      removeErrorEl.hidden = false;
    }
  }

  // removeButtonOf is the x of a drawn row (the second child of its li).
  function removeButtonOf(li) {
    return li && li.children ? li.children[1] || null : null;
  }

  // removeRow takes one row off the screen at once and tells the server. The
  // row's created_at goes back exactly as the server wrote it (never parsed),
  // so a row raised again since then is left and shows new on the next poll.
  // While any remove is on its way drawFrom is Infinity, so a poll answer asked
  // before it finished never draws the row back; when the last one ends the
  // script polls and the server's truth is drawn next. A failed remove puts the
  // row back where it was and shows a short line.
  function removeRow(id, evt) {
    if (!last || !rowsEl) {
      return;
    }
    var index = -1;
    for (var i = 0; i < last.updates.length; i++) {
      if (last.updates[i] && String(last.updates[i].id) === id) {
        index = i;
        break;
      }
    }
    if (index < 0) {
      return;
    }
    var saved = last.updates[index];
    var shownAt = text(saved.created_at);
    if (shownAt === '') {
      return;
    }
    var lis = rowsEl.children;
    var li = null;
    var at = -1;
    for (var j = 0; j < lis.length; j++) {
      var x = removeButtonOf(lis[j]);
      if (x && x.getAttribute('data-remove') === id) {
        li = lis[j];
        at = j;
        break;
      }
    }
    if (li === null) {
      return;
    }
    hideRemoveError();

    // Where focus goes if it was inside the row: the next row's x, else the
    // previous row's, else the list's close X.
    var active = document.activeElement;
    var hadFocus = !!active && li.contains(active);
    var focusTo = null;
    if (hadFocus) {
      focusTo = removeButtonOf(lis[at + 1]) || removeButtonOf(lis[at - 1]) || panel.querySelector('.bell-list__close');
    }

    last.updates.splice(index, 1);
    rowsEl.removeChild(li);
    shownKey = rowsKey(last.updates);
    if (firstLink !== null && li.contains(firstLink)) {
      firstLink = null;
      for (var k = 0; k < rowsEl.children.length; k++) {
        var el = rowsEl.children[k].children[0];
        if (el && (el.tagName === 'A' || el.tagName === 'BUTTON')) {
          firstLink = el;
          break;
        }
      }
    }
    if (last.updates.length === 0) {
      showOnly('empty');
    }
    if (hadFocus && focusTo) {
      if (evt && evt.detail > 0) {
        focusTo.focus({ focusVisible: false });
      } else {
        focusTo.focus();
      }
    }

    sendDismiss(id, shownAt, function (ok) {
      if (!ok && last !== null) {
        last.updates.splice(Math.min(index, last.updates.length), 0, saved);
        if (open) {
          var target = rowTarget();
          render(last.updates, sessionNew);
          shownKey = rowsKey(last.updates);
          if (target !== '') {
            refocus(target);
          }
          showRemoveError();
        }
      }
    });
  }

  // writeStarted and writeEnded are the bookkeeping of every remove and clear,
  // the bell's and the page's (quick 261207-td2). While any write is on its way
  // drawFrom is Infinity, so a poll answer asked before it finished never draws
  // a row back; when the last one ends the script polls.
  function writeStarted() {
    writesInFlight += 1;
    drawFrom = Infinity;
  }

  function writeEnded() {
    writesInFlight -= 1;
    if (writesInFlight === 0) {
      drawFrom = pollSeq + 1;
    }
    poll();
  }

  // sendDismiss is the one dismiss request. done(ok) runs first, then the
  // write ends and the poll runs.
  function sendDismiss(id, shownAt, done) {
    writeStarted();
    function finish(ok) {
      done(ok);
      writeEnded();
    }
    request(DISMISS_URL, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: Number(id), created_at: shownAt })
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      finish(answer.ok === true);
    }, function () {
      finish(false);
    });
  }

  // onRowsClick finds the x that was pressed. The id is checked before any
  // request is built.
  function onRowsClick(e) {
    var t = e.target;
    var button = t && typeof t.closest === 'function' ? t.closest('[data-remove]') : null;
    if (!button) {
      return;
    }
    var id = text(button.getAttribute('data-remove'));
    if (!ID_PATTERN.test(id)) {
      return;
    }
    removeRow(id, e);
  }

  if (rowsEl) {
    rowsEl.addEventListener('click', onRowsClick);
  }

  // ---- Clear all (quick 261207-mbh) -----------------------------------------

  // The box is rendered inside the bar, which a phone page may hide, and a
  // hidden ancestor gives even an open modal dialog no box, so it moves to the
  // end of the body once, as account-menu.js does for the Log out box.
  if (clearBox && document.body && clearBox.parentNode !== document.body) {
    document.body.appendChild(clearBox);
  }

  function closeXOfPanel() {
    return panel.querySelector('.bell-list__close');
  }

  function setClearButtonsDisabled(on) {
    clearCancel.disabled = on;
    clearYes.disabled = on;
  }

  // openClear freezes the bounds of what is drawn at this moment: the largest
  // id and the created_at of the first (newest) row, the server's own string.
  // The question takes the first focus, so no button looks chosen.
  function openClear(evt) {
    if (clearBusy || !last || last.updates.length === 0) {
      return;
    }
    var maxId = 0;
    var newest = '';
    for (var i = 0; i < last.updates.length; i++) {
      var u = last.updates[i];
      if (!u || typeof u !== 'object') {
        continue;
      }
      var id = Number(u.id);
      if (isFinite(id) && id > maxId) {
        maxId = id;
      }
      if (newest === '') {
        newest = text(u.created_at);
      }
    }
    if (maxId <= 0 || newest === '') {
      return;
    }
    askClear({ upTo: maxId, createdAt: newest }, evt, false);
  }

  // askClear opens the bell's own box (or window.confirm without dialog
  // support) for the bounds it is given. forPage says the ask came from the
  // Updates page's Clear all (quick 261207-td2): the box and its words are the
  // same, only what happens after it differs.
  function askClear(bounds, evt, forPage) {
    clearBounds = bounds;
    clearForPage = forPage;
    clearByTap = !!evt && evt.detail > 0;
    if (!clearUsable) {
      var words = clearTitle && text(clearTitle.textContent) !== '' ? clearTitle.textContent.trim() : 'Clear all updates?';
      if (window.confirm(words)) {
        sendClear();
      } else {
        clearBounds = null;
        clearByTap = false;
        clearForPage = false;
      }
      return;
    }
    clearError.hidden = true;
    clearError.textContent = '';
    clearBox.showModal();
    clearTitle.focus();
  }

  // sendClear is not optimistic: both buttons are disabled while it is sent. On
  // success the box closes and the list shows No updates yet, then a poll runs
  // and any row newer than the bounds comes back. On failure the box stays open
  // with its line and the title takes focus.
  function sendClear() {
    if (clearBusy || clearBounds === null) {
      return;
    }
    var bounds = clearBounds;
    var forPage = clearForPage;
    clearBusy = true;
    if (clearUsable) {
      setClearButtonsDisabled(true);
    }
    writeStarted();
    function done(ok) {
      clearBusy = false;
      if (clearUsable) {
        setClearButtonsDisabled(false);
      }
      if (ok && forPage) {
        // The page's own rows leave; the bell's answer is never touched, the
        // poll that follows brings it up to date.
        pageEmptyOut();
        if (clearUsable && clearBox.open) {
          clearBox.close();
        } else {
          clearBounds = null;
          clearByTap = false;
          clearForPage = false;
          if (pageEmptyTitle) {
            pageEmptyTitle.focus();
          }
        }
      } else if (ok) {
        if (last !== null) {
          last.updates = [];
        }
        shownKey = rowsKey([]);
        render([], sessionNew);
        if (clearUsable && clearBox.open) {
          // The box's close handler sends focus to the close X, because Clear
          // all is hidden by now.
          clearBox.close();
        } else {
          clearBounds = null;
          clearByTap = false;
          var closeX = closeXOfPanel();
          if (open && closeX) {
            closeX.focus();
          }
        }
      } else if (clearUsable && clearBox.open) {
        clearError.textContent = text(clearError.getAttribute('data-failed'));
        clearError.hidden = false;
        clearTitle.focus();
      } else {
        clearBounds = null;
        clearByTap = false;
        clearForPage = false;
        if (forPage) {
          if (pageError) {
            pageError.textContent = text(pageError.getAttribute('data-failed-clear'));
            pageError.hidden = false;
          }
        } else if (removeErrorEl) {
          removeErrorEl.textContent = text(clearError ? clearError.getAttribute('data-failed') : '');
          removeErrorEl.hidden = false;
        }
      }
      writeEnded();
    }
    request(CLEAR_URL, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ up_to: bounds.upTo, created_at: bounds.createdAt })
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      done(answer.ok === true);
    }, function () {
      done(false);
    });
  }

  // onClearClosed runs however the box closes. The bounds are forgotten and
  // focus goes back to Clear all when it is shown and the list is open, else to
  // the close X, else to the bell. A pointer press draws no ring, a key keeps it.
  function onClearClosed() {
    clearBounds = null;
    var byTap = clearByTap;
    clearByTap = false;
    var forPage = clearForPage;
    clearForPage = false;
    var back = null;
    if (forPage) {
      back = pageClearBtn && !pageClearBtn.hidden ? pageClearBtn : pageEmptyTitle;
    } else if (open) {
      back = clearBtn && !clearBtn.hidden ? clearBtn : closeXOfPanel();
    } else {
      back = trigger;
    }
    if (back && typeof back.focus === 'function') {
      if (byTap) {
        back.focus({ focusVisible: false });
      } else {
        back.focus();
      }
    }
  }

  if (clearBtn) {
    clearBtn.addEventListener('click', openClear);
  }
  if (clearUsable) {
    clearCancel.addEventListener('click', function (evt) {
      clearByTap = clearByTap && !!evt && evt.detail > 0;
      if (!clearBusy) {
        clearBox.close();
      }
    });
    clearYes.addEventListener('click', function (evt) {
      clearByTap = clearByTap && !!evt && evt.detail > 0;
      sendClear();
    });
    // Escape is the browser's cancel event: the same as Cancel, held while a
    // Clear is on its way. There is no click handler on the box itself.
    clearBox.addEventListener('cancel', function (evt) {
      clearByTap = false;
      if (clearBusy) {
        evt.preventDefault();
      }
    });
    clearBox.addEventListener('close', onClearClosed);
  }

  // ---- Opening and closing ------------------------------------------------

  // rowsKey is what the rows say, without the read flag, the time words and
  // the label that holds both, so two answers with the same rows give the same
  // key and the open list is not drawn again for nothing.
  function rowsKey(updates) {
    return JSON.stringify(updates, function (key, value) {
      return key === 'unread' || key === 'when' || key === 'label' ? undefined : value;
    });
  }

  // rowTarget names the focused row by its address or its box, or '' when
  // focus is not on a row.
  function rowTarget() {
    var el = document.activeElement;
    if (!el || !rowsEl || el === rowsEl || !rowsEl.contains(el)) {
      return '';
    }
    // Quick 261207-mbh: focus on a row's x is named by that row's id.
    var removeKey = text(el.getAttribute('data-remove'));
    if (removeKey !== '') {
      return REMOVE_TARGET + removeKey;
    }
    return text(el.getAttribute('href')) || text(el.getAttribute('data-review-ask'));
  }

  // refocus puts focus back on the row with that address or box, or the x of
  // that row, if it is still drawn; otherwise on the first row, so focus never
  // falls to the page.
  function refocus(target) {
    var rows = rowsEl ? rowsEl.children : [];
    var byRemove = target.indexOf(REMOVE_TARGET) === 0 ? target.slice(REMOVE_TARGET.length) : '';
    for (var i = 0; i < rows.length; i++) {
      if (byRemove !== '') {
        var x = rows[i].children[1];
        if (x && x.getAttribute('data-remove') === byRemove) {
          x.focus();
          return;
        }
        continue;
      }
      var el = rows[i].children[0];
      if (el && (el.getAttribute('href') === target || el.getAttribute('data-review-ask') === target)) {
        el.focus();
        return;
      }
    }
    if (firstLink !== null) {
      firstLink.focus();
    }
  }

  // renderOpen draws the last good answer for this open session, clears the
  // count and marks the shown updates read. moveFocus is false when the rows
  // arrive while the person is already reading, so focus does not jump.
  //
  // Amended 2026-12-07 (owner, after an unfollow: "didn't disappear
  // automatically. I had to refresh"): the open list is no longer frozen
  // (UI-SPEC 03.2 left that default to the owner). Every poll answer while it
  // is open draws it again, but only when the rows changed; a row keeps its new
  // mark for the rest of this open session, and a focused row keeps focus.
  function renderOpen(moveFocus) {
    var updates = last.updates;
    var newIds = {};
    var maxId = 0;
    var anyUnread = false;
    for (var i = 0; i < updates.length; i++) {
      var u = updates[i];
      if (!u || typeof u !== 'object') {
        continue;
      }
      var id = Number(u.id);
      if (isFinite(id) && id > maxId) {
        maxId = id;
      }
      if (u.unread === true) {
        anyUnread = true;
        if (marksNew(u)) {
          newIds[id] = true;
        }
      }
    }
    for (var n in newIds) {
      if (Object.prototype.hasOwnProperty.call(newIds, n)) {
        sessionNew[n] = true;
      }
    }
    var key = rowsKey(updates);
    if (!shownRows || key !== shownKey) {
      var target = shownRows ? rowTarget() : '';
      render(updates, sessionNew);
      shownKey = key;
      if (target !== '') {
        refocus(target);
      }
    }
    setStale(lastFailed);
    shownRows = true;
    setBadge(0);
    if (anyUnread && maxId > 0) {
      sendRead(maxId);
      applyLocalRead(updates);
    }
    if (moveFocus && firstLink !== null) {
      firstLink.focus();
    }
  }

  function onOpen() {
    open = true;
    shownRows = false;
    shownKey = '';
    sessionNew = {};
    if (stopped) {
      setStale(false);
      showOnly('empty');
      return;
    }
    if (last === null) {
      setStale(false);
      showOnly(lastFailed ? 'error' : 'loading');
      return;
    }
    renderOpen(true);
  }

  function onClose() {
    open = false;
    shownRows = false;
    shownKey = '';
    sessionNew = {};
    hideRemoveError();
  }

  // syncOpenState compares the panel with what this script last saw and runs
  // the open or close step once per change. It runs after the trigger click
  // (this script loads after app-bar.js, so the panel has already toggled) and
  // when the panel's hidden attribute changes (Escape, the X, an outside click).
  function syncOpenState() {
    var nowOpen = !panel.hidden;
    if (nowOpen === open) {
      return;
    }
    if (nowOpen) {
      onOpen();
    } else {
      onClose();
    }
  }

  // ---- The poll -----------------------------------------------------------

  function stop() {
    stopped = true;
    if (intervalId !== null) {
      window.clearInterval(intervalId);
      intervalId = null;
    }
    setBadge(0);
  }

  function onFailure() {
    lastFailed = true;
    if (!open) {
      return;
    }
    if (last === null) {
      showOnly('error');
    } else {
      setStale(true);
    }
  }

  function onAnswer(answer, seq) {
    if (answer.status === 401) {
      stop();
      return;
    }
    var data = answer.body;
    if (answer.ok !== true || !data || !Array.isArray(data.updates)) {
      onFailure();
      return;
    }
    // Quick 261207-mbh: an answer to a poll asked before a remove finished may
    // still hold the removed row, so it is dropped whole. This mirrors
    // freshFrom, which does the same for the count. drawFrom is Infinity while
    // a remove is on its way and the next poll number once the last one ends.
    if (seq < drawFrom) {
      return;
    }
    var updates = data.updates.slice(0, MAX_ROWS);
    var fresh = seq >= freshFrom;
    if (!fresh) {
      applyLocalRead(updates);
    }
    last = { unread: clampUnread(data.unread), updates: updates };
    lastFailed = false;
    setStale(false);
    if (fresh) {
      setBadge(last.unread);
    }
    // Amended 2026-12-07 (owner): the open list follows each answer, see
    // renderOpen; it used to be drawn once per open session.
    if (open) {
      renderOpen(false);
    }
  }

  function runQueued() {
    if (queued) {
      queued = false;
      poll();
    }
  }

  // poll asks for the bell once. A request during a request queues exactly one
  // more poll, never more.
  function poll() {
    if (stopped) {
      return;
    }
    if (inFlight) {
      queued = true;
      return;
    }
    inFlight = true;
    pollSeq += 1;
    var seq = pollSeq;
    request(LIST_URL, {
      method: 'GET',
      credentials: 'same-origin',
      cache: 'no-store',
      headers: { Accept: 'application/json' }
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      inFlight = false;
      onAnswer(answer, seq);
      runQueued();
    }, function () {
      inFlight = false;
      onFailure();
      runQueued();
    });
  }

  function retry() {
    if (last === null) {
      setStale(false);
      showOnly('loading');
    }
    poll();
  }

  // ---- My activity: the Updates rows on view -------------------------------

  // partName is the part screen My activity shows, empty on the list.
  function partName() {
    var main = document.querySelector('main.profile-page');
    return main ? text(main.getAttribute('data-part')) : '';
  }

  // markPartRead marks the Updates rows of My activity read once when they are
  // on view: the whole stack on a laptop, the Updates screen on a phone (UI-SPEC
  // B1, B2). It returns true when it sent the mark, which then polls.
  function markPartRead() {
    var list = document.getElementById('updates-rows');
    if (!list) {
      return false;
    }
    var onView = (typeof window.matchMedia === 'function' && window.matchMedia(LAPTOP_QUERY).matches) ||
      partName() === 'updates';
    if (!onView) {
      return false;
    }
    var items = list.querySelectorAll('li');
    var maxId = 0;
    var anyNew = false;
    for (var i = 0; i < items.length; i++) {
      var id = Number(items[i].getAttribute('data-update-id'));
      if (isFinite(id) && id > maxId) {
        maxId = id;
      }
      var cls = text(items[i].getAttribute('class'));
      if (cls.split(' ').indexOf('urow--new') !== -1 || items[i].getAttribute('data-unread') === 'true') {
        anyNew = true;
      }
    }
    if (!anyNew || maxId <= 0) {
      return false;
    }
    sendRead(maxId);
    return true;
  }

  // ---- My activity: the x and Clear all on the Updates rows (quick 261207-td2)

  // The page's own parts, each of which may be missing. Words are written with
  // textContent only, as the bell does: this file never loads the Pinalert
  // global, since the bell runs on pages without app.js (TestUpdatesScriptContract).
  // Every id and created_at comes from the page's own li, never from the bell's
  // last answer, and the success paths never touch last or draw the bell.
  var pageList = document.getElementById('updates-rows');
  var pageError = document.getElementById('updates-remove-error');
  var pageEmpty = document.getElementById('updates-empty');
  var pageEmptyTitle = document.getElementById('updates-empty-title');
  var pageCut = document.getElementById('updates-cut');
  var pageCount = document.querySelector('#part-updates .activity-part__count');
  var pageClearBtn = document.getElementById('updates-clear');

  function pageRows() {
    return pageList ? pageList.children : [];
  }

  // pageXOf is the x of one page row (the li's child that carries data-remove).
  function pageXOf(li) {
    if (!li || !li.children) {
      return null;
    }
    for (var i = 0; i < li.children.length; i++) {
      if (li.children[i].getAttribute('data-remove') !== null) {
        return li.children[i];
      }
    }
    return null;
  }

  // pageSync shows what the rows left say: the list, the count, the cut line and
  // Clear all while there are rows, No updates yet when there are none.
  function pageSync() {
    var n = pageRows().length;
    if (pageList) {
      pageList.hidden = n === 0;
    }
    if (pageEmpty) {
      pageEmpty.hidden = n !== 0;
    }
    if (pageClearBtn) {
      pageClearBtn.hidden = n === 0;
    }
    if (pageCut && n === 0) {
      pageCut.hidden = true;
    }
    if (pageCount) {
      pageCount.textContent = String(n);
      pageCount.hidden = n === 0;
    }
  }

  function pageEmptyOut() {
    while (pageList && pageList.children.length > 0) {
      pageList.removeChild(pageList.children[0]);
    }
    pageSync();
  }

  function pageFocus(el, evt) {
    if (!el || typeof el.focus !== 'function') {
      return;
    }
    if (evt && evt.detail > 0) {
      el.focus({ focusVisible: false });
    } else {
      el.focus();
    }
  }

  // pageRemove takes one page row off the screen at once and tells the server,
  // with the row's own id and created_at. A failed remove puts the row back at
  // its old place and shows the short line; a failure does not move focus.
  function pageRemove(button, id, evt) {
    // The x is a child of its li, never of the row element.
    var li = button.parentNode;
    if (!li || !pageList || li.parentNode !== pageList) {
      return;
    }
    var shownAt = text(li.getAttribute('data-created-at'));
    if (shownAt === '') {
      return;
    }
    var rows = pageList.children;
    var at = -1;
    for (var i = 0; i < rows.length; i++) {
      if (rows[i] === li) {
        at = i;
        break;
      }
    }
    if (at < 0) {
      return;
    }
    if (pageError) {
      pageError.hidden = true;
      pageError.textContent = '';
    }
    var active = document.activeElement;
    var hadFocus = !!active && li.contains(active);
    var focusTo = null;
    if (hadFocus) {
      focusTo = pageXOf(rows[at + 1]) || pageXOf(rows[at - 1]) || pageEmptyTitle;
    }
    pageList.removeChild(li);
    pageSync();
    if (hadFocus) {
      pageFocus(focusTo, evt);
    }
    sendDismiss(id, shownAt, function (ok) {
      if (ok) {
        return;
      }
      pageList.insertBefore(li, pageList.children[at] || null);
      pageSync();
      if (pageError) {
        pageError.textContent = text(pageError.getAttribute('data-failed'));
        pageError.hidden = false;
      }
    });
  }

  function onPageRowsClick(e) {
    var t = e.target;
    var button = t && typeof t.closest === 'function' ? t.closest('[data-remove]') : null;
    if (!button) {
      return;
    }
    var id = text(button.getAttribute('data-remove'));
    if (!ID_PATTERN.test(id)) {
      return;
    }
    pageRemove(button, id, e);
  }

  // openPageClear freezes the bounds of the page's own rows: the largest id and
  // the first (newest) row's created_at, then asks in the bell's box.
  function openPageClear(evt) {
    if (clearBusy || !pageList) {
      return;
    }
    var rows = pageList.children;
    var maxId = 0;
    for (var i = 0; i < rows.length; i++) {
      var raw = text(rows[i].getAttribute('data-update-id'));
      if (!ID_PATTERN.test(raw)) {
        continue;
      }
      var id = Number(raw);
      if (id > maxId) {
        maxId = id;
      }
    }
    var newest = rows.length > 0 ? text(rows[0].getAttribute('data-created-at')) : '';
    if (maxId <= 0 || newest === '') {
      return;
    }
    askClear({ upTo: maxId, createdAt: newest }, evt, true);
  }

  if (pageList) {
    pageList.addEventListener('click', onPageRowsClick);
  }
  if (pageClearBtn) {
    pageClearBtn.addEventListener('click', openPageClear);
  }

  // ---- The reader's box for their own removed report (quick 261118-rz6) ----

  // The box is the #review-ask-box dialog the page renders as a child of body.
  // Without it, or without dialog support, a box row does nothing. Every word
  // in it is the template's or the server's: the Why line and a refused ask's
  // line come from the answer, the rest is in the template.
  //
  // Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check:
  // "show which report it is"): the box also shows the author's own report
  // under the title (the server's text, type words and posted line), and has a
  // fourth state, in_review, for the row that says the report is hidden while
  // it is reviewed: the title reads Under review, one line says it is hidden
  // from others, and only the X shows.
  //
  // Amended 2026-11-20 (quick 261120-b4k, owner on the Phase 4 flag check:
  // "instead of close maybe we should have a symbol"): the box has the
  // Settings window head, and its X (review-ask-close, named Close) replaces
  // the Close button and does exactly what Close did.
  //
  // Amended 2026-12-08 (owner: "i think this should whatever the details are
  // there while its posted", then "yes" to showing the report the way it
  // looks on the map): the report block holds the report as its map card,
  // built here because this page may have no trust.js or map.js. See
  // buildReportCard.
  var askBox = document.getElementById('review-ask-box');
  var ask = null;
  if (askBox && typeof askBox.showModal === 'function') {
    ask = {
      title: document.getElementById('review-ask-title'),
      report: document.getElementById('review-ask-report'),
      inReview: document.getElementById('review-ask-in-review'),
      why: document.getElementById('review-ask-why'),
      form: document.getElementById('review-ask-form'),
      note: document.getElementById('review-ask-note'),
      asked: document.getElementById('review-ask-asked'),
      none: document.getElementById('review-ask-none'),
      error: document.getElementById('review-ask-error'),
      close: document.getElementById('review-ask-close'),
      send: document.getElementById('review-ask-send'),
      id: '', // the report the open box is about
      opener: null, // the row button that opened it
      busy: false
    };
    for (var part in ask) {
      if (Object.prototype.hasOwnProperty.call(ask, part) && ask[part] === null && part !== 'opener') {
        ask = null;
        break;
      }
    }
    // Quick 261127-kn7: the moderator's message line. Optional, so a page
    // drawn from an older template still opens the box.
    if (ask) {
      ask.message = document.getElementById('review-ask-message');
    }
  }

  function askAddress(id) {
    return REVIEW_ASK_PREFIX + id + REVIEW_ASK_SUFFIX;
  }

  function showAskError(words) {
    ask.error.textContent = text(words) !== '' ? words : text(ask.error.getAttribute('data-failed'));
    ask.error.hidden = false;
  }

  // cardPart builds one element of the card with a fixed class and, when
  // given, its words set as text.
  function cardPart(tag, className, words) {
    var el = document.createElement(tag);
    el.setAttribute('class', className);
    if (typeof words === 'string') {
      el.textContent = words;
    }
    return el;
  }

  // initialOf is the letter of the author's disc: the first a to z letter of
  // the username in upper case, else its first character upper cased, the
  // rule of trust.js initialOf (and service.initialOf).
  function initialOf(username) {
    for (var i = 0; i < username.length; i++) {
      var c = username.charAt(i);
      if (c >= 'a' && c <= 'z') {
        return c.toUpperCase();
      }
    }
    return username.charAt(0).toUpperCase();
  }

  // buildReportCard builds the author's own report as its map card (amended
  // 2026-12-08, owner), in the laptop bubble's order: the author's letter
  // disc, name and @username (not a link; none without a username), the
  // severity tag, the words as the bold title, the category icon disc then
  // "{Category} · {when}", and the "{n} confirmed · {n} disputed" line. It
  // has no vote, resolve, More, Share or Open full report control and no
  // fade line. Every word is the server's and goes in as text; the severity
  // and the icon reach a class name only through the closed lists above. The
  // counts line shows only when the server sent both numerals, so it never
  // invents a "0 confirmed" (as trust.js validTrust).
  function buildReportCard(body, words) {
    var level = typeof body.severity_level === 'string' &&
      Object.prototype.hasOwnProperty.call(SEVERITY_CLASS, body.severity_level) ? body.severity_level : '';
    var card = cardPart('div', level === '' ? 'review-ask__card' : 'review-ask__card ' + SEVERITY_CLASS[level]);

    var username = text(body.username);
    if (username !== '') {
      var head = cardPart('div', 'review-ask__reporter');
      var disc = cardPart('span', 'review-ask__disc', initialOf(username));
      disc.setAttribute('aria-hidden', 'true');
      var who = cardPart('span', 'review-ask__who');
      var name = text(body.name).trim();
      who.appendChild(cardPart('span', 'review-ask__name', name !== '' ? name : username));
      who.appendChild(cardPart('span', 'review-ask__handle', '@' + username));
      head.appendChild(disc);
      head.appendChild(who);
      card.appendChild(head);
    }

    if (level !== '' && text(body.severity) !== '') {
      var pills = cardPart('div', 'review-ask__pills');
      pills.appendChild(cardPart('span', 'review-ask__severity review-ask__severity--' + level, body.severity));
      card.appendChild(pills);
    }

    card.appendChild(cardPart('p', 'review-ask__title', words));

    var category = text(body.category);
    var when = text(body.when);
    if (category !== '' || when !== '') {
      var meta = cardPart('div', 'review-ask__meta');
      if (category !== '') {
        var key = CARD_CATEGORIES.indexOf(body.category_key) === -1 ? 'other' : body.category_key;
        var badge = cardPart('span', 'icon-badge icon-badge--sm');
        badge.setAttribute('aria-hidden', 'true');
        var glyph = cardPart('span', 'icon-glyph icon-glyph--' + key);
        glyph.setAttribute('aria-hidden', 'true');
        badge.appendChild(glyph);
        meta.appendChild(badge);
      }
      var line = category !== '' && when !== '' ? category + ' ' + MIDDLE_DOT + ' ' + when : category + when;
      meta.appendChild(cardPart('p', 'review-ask__meta-line', line));
      card.appendChild(meta);
    }

    var confirmed = text(body.confirmed_text);
    var disputed = text(body.disputed_text);
    if (confirmed !== '' && disputed !== '') {
      var trust = cardPart('div', 'review-ask__trust');
      var counts = cardPart('p', 'review-ask__counts');
      var first = cardPart('span', 'review-ask__count');
      first.appendChild(cardPart('span', 'review-ask__num', confirmed));
      first.appendChild(document.createTextNode(' confirmed'));
      var dot = cardPart('span', 'review-ask__dot', MIDDLE_DOT);
      dot.setAttribute('aria-hidden', 'true');
      var second = cardPart('span', 'review-ask__count');
      second.appendChild(cardPart('span', 'review-ask__num', disputed));
      second.appendChild(document.createTextNode(' disputed'));
      // The spaces are text outside the hidden dot, so a screen reader hears
      // two counters, as on the map card.
      counts.appendChild(first);
      counts.appendChild(document.createTextNode(' '));
      counts.appendChild(dot);
      counts.appendChild(document.createTextNode(' '));
      counts.appendChild(second);
      trust.appendChild(counts);
      card.appendChild(trust);
    }
    return card;
  }

  // renderReport draws the author's own report under the title (quick
  // 261120-w7m), as its map card since 2026-12-08, or empties and hides the
  // block when the answer carries no text.
  function renderReport(body) {
    var words = body && typeof body.text === 'string' ? body.text : '';
    ask.report.textContent = '';
    if (words === '') {
      ask.report.hidden = true;
      return;
    }
    ask.report.appendChild(buildReportCard(body, words));
    ask.report.hidden = false;
  }

  // renderAsk draws one state of the box from the server's answer: the title
  // (Under review for in_review, Removed otherwise, both the template's
  // words), the report, then the Under review line (in_review), or the Why
  // line when there is one, then the note and Ask for review (can_ask), the
  // Asked. line (asked) or the No asks left. line (no_asks_left).
  function renderAsk(body) {
    var why = body && typeof body.why === 'string' ? body.why : '';
    var state = body && typeof body.state === 'string' ? body.state : '';
    var inReview = state === 'in_review';
    var title = text(ask.title.getAttribute(inReview ? 'data-review' : 'data-removed'));
    if (title !== '') {
      ask.title.textContent = title;
    }
    renderReport(body);
    ask.inReview.hidden = !inReview;
    ask.why.textContent = inReview ? '' : why;
    ask.why.hidden = inReview || why === '';
    // Quick 261127-kn7: the moderator's message, under Why, never while the
    // report is in review.
    if (ask.message) {
      var message = body && typeof body.moderator_message === 'string' ? body.moderator_message : '';
      ask.message.textContent = inReview || message === '' ? '' : MODERATOR_MESSAGE_PREFIX + message;
      ask.message.hidden = inReview || message === '';
    }
    ask.form.hidden = state !== 'can_ask';
    ask.send.hidden = state !== 'can_ask';
    ask.asked.hidden = state !== 'asked';
    ask.none.hidden = state !== 'no_asks_left';
    ask.error.hidden = true;
  }

  function setAskBusy(on) {
    ask.busy = on;
    if (on) {
      ask.send.setAttribute('aria-disabled', 'true');
    } else {
      ask.send.removeAttribute('aria-disabled');
    }
  }

  // openAsk reads the box of one report, then opens it with the title taking
  // the first focus, so no button looks chosen. A report that is no longer the
  // reader's removed report (restored since, say) answers 404: the box stays
  // shut and the bell reads again, which draws that row plain.
  //
  // A box opened from the bell list closes that list first, without moving
  // focus, the way the Log out box closes the person menu, so nothing behind
  // the box changes while it is open (review fix, 2026-11-18). It sets the two
  // attributes app-bar.js setOpen(false) sets; app-bar.js then finds nothing
  // left to close. The X sends focus to the bell (onAskClosed).
  function openAsk(id, opener) {
    if (!ask || ask.busy || askBox.open) {
      return;
    }
    ask.id = id;
    ask.opener = opener;
    ask.note.value = '';
    setAskBusy(true);
    function show() {
      setAskBusy(false);
      if (ask.opener && panel.contains(ask.opener) && !panel.hidden) {
        panel.hidden = true;
        trigger.setAttribute('aria-expanded', 'false');
      }
      askBox.showModal();
      ask.title.focus();
    }
    request(askAddress(id), {
      method: 'GET',
      credentials: 'same-origin',
      cache: 'no-store',
      headers: { Accept: 'application/json' }
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      if (answer.status === 404) {
        setAskBusy(false);
        poll();
        return;
      }
      if (answer.ok !== true) {
        renderAsk(null);
        showAskError('');
        show();
        return;
      }
      renderAsk(answer.body);
      show();
    }, function () {
      renderAsk(null);
      showAskError('');
      show();
    });
  }

  // focusAskOutcome moves focus to the state line the answer shows, Asked. or
  // No asks left. (tabindex -1, drawn with no ring), so a screen reader reads
  // the outcome; with neither shown it goes to the X (review fix, 2026-11-18).
  // Ask for review is hidden by then, so focus must move somewhere.
  function focusAskOutcome() {
    if (!ask.asked.hidden) {
      ask.asked.focus();
    } else if (!ask.none.hidden) {
      ask.none.focus();
    } else {
      ask.close.focus();
    }
  }

  // sendAsk sends Ask for review with the note. On success the box shows
  // Asked. in place. A refused ask (409) reads the box again, so it shows
  // Asked. or No asks left. A too long note (400) shows the server's line.
  function sendAsk() {
    if (!ask || ask.busy || ask.id === '') {
      return;
    }
    setAskBusy(true);
    ask.error.hidden = true;
    var id = ask.id;
    request(askAddress(id), {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({ note: ask.note.value })
    }, REQUEST_TIMEOUT_MS).then(function (answer) {
      setAskBusy(false);
      if (answer.ok === true) {
        renderAsk(answer.body);
        focusAskOutcome();
        poll();
        return;
      }
      if (answer.status === 409) {
        setAskBusy(true);
        return request(askAddress(id), {
          method: 'GET',
          credentials: 'same-origin',
          cache: 'no-store',
          headers: { Accept: 'application/json' }
        }, REQUEST_TIMEOUT_MS).then(function (again) {
          setAskBusy(false);
          if (again.ok === true) {
            renderAsk(again.body);
            focusAskOutcome();
          } else {
            showAskError('');
          }
        });
      }
      if (answer.status === 404) {
        closeAsk();
        poll();
        return;
      }
      var line = answer.body && answer.body.error && typeof answer.body.error.message === 'string' ? answer.body.error.message : '';
      showAskError(answer.status === 400 ? line : '');
      return null;
    }).then(null, function () {
      setAskBusy(false);
      showAskError('');
    });
  }

  function closeAsk() {
    if (askBox.open) {
      askBox.close();
    }
  }

  // onAskClosed runs however the box closes (the X, or Escape on a keyboard).
  // Focus goes back to the row that opened it, or to the bell when that row
  // sat in the bell list, which is closed by now.
  function onAskClosed() {
    var back = ask.opener;
    ask.opener = null;
    ask.id = '';
    ask.busy = false;
    if (back && panel.contains(back) && panel.hidden) {
      back = trigger;
    }
    if (back && typeof back.focus === 'function') {
      back.focus();
    }
  }

  // onBoxRowClick opens the box for any box row on the page: the bell's and
  // the full updates list's. The id is checked before any address is built.
  function onBoxRowClick(e) {
    var t = e.target;
    var row = t && typeof t.closest === 'function' ? t.closest('[data-review-ask]') : null;
    if (!row) {
      return;
    }
    var id = text(row.getAttribute('data-review-ask'));
    if (!ID_PATTERN.test(id)) {
      return;
    }
    e.preventDefault();
    openAsk(id, row);
  }

  if (ask) {
    document.addEventListener('click', onBoxRowClick);
    ask.close.addEventListener('click', closeAsk);
    ask.send.addEventListener('click', sendAsk);
    askBox.addEventListener('close', onAskClosed);
  }

  // ---- Start --------------------------------------------------------------

  var interval = parseInt(trigger.getAttribute('data-poll-interval-ms'), 10);
  if (!isFinite(interval) || interval <= 0) {
    interval = DEFAULT_INTERVAL_MS;
  }
  intervalId = window.setInterval(function () {
    if (!document.hidden) {
      poll();
    }
  }, interval);

  document.addEventListener('visibilitychange', function () {
    if (!document.hidden) {
      poll();
    }
  });
  // A page restored from the back and forward cache missed its timer.
  window.addEventListener('pageshow', function (e) {
    if (e && e.persisted === true) {
      poll();
    }
  });
  document.addEventListener('pinalert:updates-refresh', poll);

  trigger.addEventListener('click', syncOpenState);
  if (typeof MutationObserver === 'function') {
    new MutationObserver(syncOpenState).observe(panel, { attributes: true, attributeFilter: ['hidden'] });
  }
  var retryButtons = [errorEl, staleEl];
  for (var r = 0; r < retryButtons.length; r++) {
    var button = retryButtons[r] ? retryButtons[r].querySelector('.bell-list__retry') : null;
    if (button) {
      button.addEventListener('click', retry);
    }
  }

  window.PinalertUpdates = {
    refresh: poll,
    render: render,
    badgeText: badgeText,
    buttonLabel: buttonLabel
  };

  if (!markPartRead()) {
    poll();
  }
}());
