// person-reports.js - window.PinalertPersonReports: the distance cells of the
// Recent reports section of a profile (Phase 9 plan 11, D-06, D-07, UI-SPEC
// Surface 5).
//
// The rows are drawn by the server, the way My activity draws its rows. This
// script only fills each Distance cell, in the browser, from the position
// Nearby last kept (PinalertPosition.read), exactly as My activity does. The
// position is read here and measured here: it is never sent anywhere, so the
// server learns no reader location.
//
// A live report's cell carries the exact point the map already shows and reads
// "{d} km". A finished report's cell carries only the coarse cell centre the
// server wrote (data-approx is true) and reads "About {d} km", at least 1, so
// the reader is never given a finished report's exact place. With no known
// position, or with numbers that cannot be used, the cell is left empty (quick
// 261109-n25, owner decision 2026-11-09: fewer words) and its foot is hidden
// unless it also holds the live row's chevron. A cell with no coordinates is
// left alone.
//
// The distance is for display only. It is never an input to a vote, a count or
// any trust figure.
//
// Since quick 261123-p5w (2026-11-23) it also opens the report window from a
// row, with the report's comments beside it; see "The report window" below.
//
// SECURITY: every word reaches the page through textContent. No markup is
// parsed here.
window.PinalertPersonReports = (function () {
  'use strict';

  // The earth's mean radius in kilometres, for the great circle distance.
  var EARTH_RADIUS_KM = 6371;

  // greatCircleKm is the haversine distance between two points, in the arctan
  // form of the same formula ended-nearby.js uses.
  function greatCircleKm(lat1, lon1, lat2, lon2) {
    var rad = Math.PI / 180;
    var dLat = (lat2 - lat1) * rad;
    var dLon = (lon2 - lon1) * rad;
    var a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(lat1 * rad) * Math.cos(lat2 * rad) * Math.sin(dLon / 2) * Math.sin(dLon / 2);
    a = Math.min(1, Math.max(0, a));
    return 2 * EARTH_RADIUS_KM * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
  }

  // liveWords is the words of a live cell: under 100 m below a tenth of a
  // kilometre, one decimal under 10 km, a whole number from there.
  function liveWords(km) {
    if (km < 0.1) {
      return 'under 100 m';
    }
    if (km < 9.95) {
      return km.toFixed(1) + ' km';
    }
    return Math.round(km) + ' km';
  }

  // finishedWords is the words of a finished cell: about, and a whole number of
  // at least 1, the same words the server writes for the JSON route.
  function finishedWords(km) {
    return 'About ' + Math.max(1, Math.round(km)) + ' km';
  }

  function readNumber(cell, name) {
    var raw = cell.getAttribute(name);
    if (raw === null || raw === '') {
      return NaN;
    }
    return Number(raw);
  }

  // showFoot hides the foot of a row that has nothing to show: no distance and
  // no chevron (a finished row). A live row keeps its foot for the chevron.
  function showFoot(cell, hasText) {
    var foot = cell.parentNode;
    if (!foot || typeof foot.querySelector !== 'function') {
      return;
    }
    foot.hidden = !hasText && !foot.querySelector('.person-report__chevron');
  }

  // fillDistances writes every Distance cell of the section from a position
  // {lat, lon}, or nothing when there is none or a cell has unusable numbers.
  function fillDistances(position) {
    var cells = document.querySelectorAll('.person-report__distance');
    for (var i = 0; i < cells.length; i++) {
      var cell = cells[i];
      if (cell.getAttribute('data-lat') === null && cell.getAttribute('data-lon') === null) {
        continue;
      }
      var lat = readNumber(cell, 'data-lat');
      var lon = readNumber(cell, 'data-lon');
      var text = '';
      if (position && isFinite(position.lat) && isFinite(position.lon) && isFinite(lat) && isFinite(lon)) {
        var km = greatCircleKm(position.lat, position.lon, lat, lon);
        text = cell.getAttribute('data-approx') === 'true' ? finishedWords(km) : liveWords(km);
      }
      cell.textContent = text;
      showFoot(cell, text !== '');
    }
  }

  // ---- The report window (quick 261123-p5w) ----
  //
  // Owner, Phase 9 check 1: "they should also open right?" and "the comments
  // section should beside the report like how instagram shows". Every row the
  // server drew as a button (live and finished alike, never a finished Rescue
  // row) opens #report-window: the report on the left and its comments on the
  // right on a laptop, the report on top and the comments under it on a phone.
  // The report half is filled here with textContent from the row that opened
  // it, so every word is still the server's. The comments are the one comments
  // section of the report page (window.PinalertComments, comments.js), built
  // afresh for each opening and closed with the window, so its 30 second poll
  // stops. Whether people may still comment is the server's comments_open, as
  // on the report page: a finished report shows "Comments are closed" and no
  // box. Amended 2026-11-24 (owner, quick 261124-f3c: "yes for the comments"):
  // the comments read serves a finished report for as long as this profile
  // lists it, so its comments show, read only, for the full 30 days. A report
  // the read no longer serves (it left the profile while the window was open)
  // still shows that line, never an empty column (review fix).
  //
  // The window closes by its X and by Escape, as the windows that hold a typed
  // field do (window.css); a press on the dim area does nothing. Tab and
  // Escape are heard on the document while it is open, so focus stays inside
  // and Escape still works after a press on its text (review fix). Focus goes
  // back to the row. While it is open the page behind is inert and does not
  // scroll. The Flag window, the comment Delete and Block boxes, the toast and
  // the polite status line stay usable, so the lock leaves them alone; the Flag
  // window locks and unlocks the page itself (app.js), so the scroll lock is
  // put back when it closes.

  var SEVERITIES = ['low', 'medium', 'critical'];
  var GLYPH_PATTERN = /^icon-glyph--[a-z_]+$/;
  var CHIP_PATTERN = /^person-chip--[a-z-]+$/;

  var win = null;
  var winEls = null;
  var opener = null;
  var section = null;
  var lockedNodes = [];
  var rootObserver = null;

  function byId(id) {
    return document.getElementById(id);
  }

  function setWords(node, words) {
    if (node) {
      node.textContent = words;
    }
  }

  function textOf(row, selector) {
    var node = row.querySelector(selector);
    return node ? node.textContent : '';
  }

  // windowRefs finds the window's parts once; null when the page has none.
  function windowRefs() {
    if (winEls) {
      return winEls;
    }
    win = byId('report-window');
    if (!win) {
      return null;
    }
    winEls = {
      panel: win.querySelector('.app-window__panel'),
      title: byId('report-window-title'),
      close: byId('report-window-close'),
      main: byId('report-window-main'),
      report: byId('report-window-report'),
      disc: byId('report-window-disc'),
      glyph: byId('report-window-glyph'),
      chip: byId('report-window-chip'),
      words: byId('report-window-words'),
      counts: byId('report-window-counts'),
      disputed: byId('report-window-disputed'),
      when: byId('report-window-when'),
      area: byId('report-window-area'),
      map: byId('report-window-map'),
      comments: byId('report-window-comments')
    };
    winEls.close.addEventListener('click', function () {
      closeWindow(true);
    });
    return winEls;
  }

  // The nodes the lock never silences: the window itself, the native boxes
  // and the Flag window the comments open, the toast and the status lines.
  function keepAwake(node) {
    if (node === win || node.tagName === 'SCRIPT' || node.tagName === 'DIALOG') {
      return true;
    }
    return node.id === 'flag-dialog' || node.id === 'toast' || node.id === 'notice-live';
  }

  function lockPage() {
    unlockPage();
    var kids = Array.prototype.slice.call(document.body.children);
    for (var i = 0; i < kids.length; i++) {
      var node = kids[i];
      if (keepAwake(node)) {
        continue;
      }
      if ('inert' in node) {
        if (node.inert === true) {
          continue;
        }
        node.inert = true;
        lockedNodes.push({ node: node, attr: 'inert' });
      } else {
        if (node.getAttribute('aria-hidden') === 'true') {
          continue;
        }
        node.setAttribute('aria-hidden', 'true');
        lockedNodes.push({ node: node, attr: 'aria-hidden' });
      }
    }
    document.documentElement.setAttribute('data-modal-open', 'true');
    // The Flag window's own unlock (app.js) takes the scroll lock off the root
    // when it closes; while this window is open it is put straight back.
    if (typeof MutationObserver === 'function' && !rootObserver) {
      rootObserver = new MutationObserver(function () {
        if (win && !win.hidden && !document.documentElement.hasAttribute('data-modal-open')) {
          document.documentElement.setAttribute('data-modal-open', 'true');
        }
      });
      rootObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['data-modal-open'] });
    }
  }

  function unlockPage() {
    if (rootObserver) {
      rootObserver.disconnect();
      rootObserver = null;
    }
    for (var i = 0; i < lockedNodes.length; i++) {
      var entry = lockedNodes[i];
      if (entry.attr === 'inert') {
        entry.node.inert = false;
        entry.node.removeAttribute('inert');
      } else {
        entry.node.removeAttribute('aria-hidden');
      }
    }
    lockedNodes = [];
    document.documentElement.removeAttribute('data-modal-open');
  }

  // A box or window the comments opened sits above this one; while it is open
  // Escape and Tab belong to it.
  function aboveOpen() {
    var flag = byId('flag-dialog');
    if (flag && !flag.hidden) {
      return true;
    }
    var boxes = document.querySelectorAll('dialog');
    for (var i = 0; i < boxes.length; i++) {
      if (boxes[i].open) {
        return true;
      }
    }
    return false;
  }

  // focusables lists the window's controls in page order, leaving out the
  // items of an open comment menu: the menu keeps its own arrow keys, and Tab
  // from it moves on from its More button (review fix, quick 261123-p5w).
  function focusables() {
    var all = win.querySelectorAll('button, a[href], textarea, input, select, [tabindex]:not([tabindex="-1"])');
    var out = [];
    for (var i = 0; i < all.length; i++) {
      var el = all[i];
      if (el.disabled || el.getAttribute('tabindex') === '-1') {
        continue;
      }
      var shown = true;
      for (var n = el; n && n !== win; n = n.parentNode) {
        if (n.hidden || (n.getAttribute && n.getAttribute('role') === 'menu')) {
          shown = false;
          break;
        }
      }
      if (shown) {
        out.push(el);
      }
    }
    return out;
  }

  // tabFrom is where Tab counts from: the More button of an open comment
  // menu when focus is in that menu, and the focused node otherwise.
  function tabFrom(active) {
    for (var n = active; n && n !== win; n = n.parentNode) {
      if (n.getAttribute && n.getAttribute('role') === 'menu' && n.id) {
        var more = win.querySelector('[aria-controls="' + n.id + '"]');
        return more || active;
      }
    }
    return active;
  }

  // onWindowTab runs in the capture phase on the document while the window is
  // open, so the comment box, which stops every key at its form, cannot keep
  // Tab from it. Every Tab is moved by hand to the next or the previous
  // control of the window, wrapping at either end: Safari's own Tab skips
  // buttons and would leave the window from the comment box. Focus that is on
  // no control of the window (the title, or the page after a press on text)
  // counts as before the first one (review fix, quick 261123-p5w).
  function onWindowTab(evt) {
    if (evt.key !== 'Tab' || !win || win.hidden || aboveOpen()) {
      return;
    }
    var items = focusables();
    if (items.length === 0) {
      return;
    }
    evt.preventDefault();
    var at = items.indexOf(tabFrom(document.activeElement));
    var next;
    if (evt.shiftKey) {
      next = at <= 0 ? items[items.length - 1] : items[at - 1];
    } else {
      next = at < 0 || at === items.length - 1 ? items[0] : items[at + 1];
    }
    next.focus();
  }

  // onWindowEscape runs in the bubble phase on the document while the window
  // is open, so Escape still closes it after a press on its text has put focus
  // on the page. An Escape a comment menu or the comment box already used (to
  // close the menu or drop a reply) never gets here or is marked used, and a
  // box or the Flag window above takes Escape first (review fix, quick
  // 261123-p5w).
  function onWindowEscape(evt) {
    if (evt.key !== 'Escape' || evt.defaultPrevented || !win || win.hidden || aboveOpen()) {
      return;
    }
    evt.preventDefault();
    closeWindow(true);
  }

  function listenKeys(on) {
    var fn = on ? 'addEventListener' : 'removeEventListener';
    if (typeof document[fn] !== 'function') {
      return;
    }
    document[fn]('keydown', onWindowTab, true);
    document[fn]('keydown', onWindowEscape, false);
  }

  // fillReport writes the report half from the row: the icon in the row's
  // severity colour, the status chip, the words, the counts line, the
  // disputed line, Posted or Ended, the rough area and, for a live report,
  // Show on map.
  function fillReport(row) {
    var els = winEls;
    var live = row.getAttribute('data-live') === 'true';
    var severity = row.getAttribute('data-severity');
    if (SEVERITIES.indexOf(severity) < 0) {
      severity = '';
    }
    els.report.className = 'report-window__report ' + (live ? 'report-window__report--live' : 'report-window__report--finished') +
      (live && severity ? ' sev-' + severity : '');
    var glyph = row.querySelector('.person-report__disc .icon-glyph');
    var glyphClass = '';
    if (glyph) {
      var parts = glyph.className.split(/\s+/);
      for (var i = 0; i < parts.length; i++) {
        if (GLYPH_PATTERN.test(parts[i])) {
          glyphClass = parts[i];
        }
      }
    }
    els.glyph.className = 'icon-glyph' + (glyphClass ? ' ' + glyphClass : '');
    var chip = row.querySelector('.person-chip');
    var chipClass = '';
    if (chip) {
      var chipParts = chip.className.split(/\s+/);
      for (var j = 0; j < chipParts.length; j++) {
        if (CHIP_PATTERN.test(chipParts[j])) {
          chipClass = chipParts[j];
        }
      }
    }
    els.chip.className = 'person-chip' + (chipClass ? ' ' + chipClass : '');
    setWords(els.chip, chip ? chip.textContent : '');
    setWords(els.words, textOf(row, '.person-report__title'));
    setWords(els.counts, textOf(row, '.person-report__counts'));
    var disputed = textOf(row, '.person-report__disputed');
    setWords(els.disputed, disputed);
    els.disputed.hidden = disputed === '';
    setWords(els.when, textOf(row, '.person-report__when'));
    var area = row.getAttribute('data-area') || '';
    setWords(els.area, area);
    els.area.hidden = area === '';
    var href = row.getAttribute('data-map-href') || '';
    // Only the server's own /?report= address, and only for a live report.
    if (live && /^\/\?report=\d+$/.test(href)) {
      els.map.setAttribute('href', href);
      els.map.hidden = false;
    } else {
      els.map.setAttribute('href', '/');
      els.map.hidden = true;
    }
  }

  function mountComments(row) {
    if (!window.PinalertComments || typeof window.PinalertComments.create !== 'function' || !window.Pinalert) {
      return;
    }
    var id = row.getAttribute('data-report-id');
    if (!id || !/^\d+$/.test(id)) {
      return;
    }
    var severity = row.getAttribute('data-severity');
    section = window.PinalertComments.create({
      id: id,
      category: row.getAttribute('data-category') || '',
      severity: SEVERITIES.indexOf(severity) >= 0 ? severity : '',
      comments_open: row.getAttribute('data-comments-open') === 'true',
      // A finished report the comments read no longer serves (since quick
      // 261124-f3c, one that left the profile while the window was open) shows
      // the closed line, never an empty column (review fix, quick 261123-p5w).
      gone_as_closed: true
    }, winEls.comments);
    section.open();
  }

  function dropComments() {
    if (section) {
      section.close();
      if (section.el && section.el.parentNode) {
        section.el.parentNode.removeChild(section.el);
      }
      section = null;
    }
    if (winEls && winEls.comments) {
      while (winEls.comments.firstChild) {
        winEls.comments.removeChild(winEls.comments.firstChild);
      }
    }
  }

  function openWindow(row) {
    if (!windowRefs() || !row) {
      return;
    }
    if (!win.hidden) {
      closeWindow(false);
    }
    opener = row;
    fillReport(row);
    dropComments();
    win.hidden = false;
    if (winEls.main) {
      winEls.main.scrollTop = 0;
    }
    lockPage();
    listenKeys(true);
    mountComments(row);
    winEls.title.focus();
  }

  function closeWindow(restoreFocus) {
    if (!win || win.hidden) {
      return;
    }
    dropComments();
    win.hidden = true;
    listenKeys(false);
    unlockPage();
    if (restoreFocus && opener && typeof opener.focus === 'function') {
      opener.focus();
    }
    opener = null;
  }

  // wireRows makes every row button open the window.
  function wireRows() {
    var rows = document.querySelectorAll('.person-report__body--opens');
    for (var i = 0; i < rows.length; i++) {
      if (rows[i] && typeof rows[i].addEventListener === 'function') {
        rows[i].addEventListener('click', onRowClick);
      }
    }
  }

  function onRowClick(evt) {
    openWindow(evt.currentTarget);
  }

  // fixedPosition is the Demo's pretend position, from data-fixed-lat and
  // data-fixed-lon on #person-page (amended 2026-12-09, quick 261208-wsz), or
  // null when the page names no valid pair. Both must be numbers in range, the
  // same checks ended-nearby.js makes. It is used only when no position was
  // kept, so a real page, which has neither attribute, is unchanged.
  function fixedPosition() {
    var page = document.querySelector ? document.querySelector('#person-page') : null;
    if (!page || typeof page.getAttribute !== 'function') {
      return null;
    }
    var rawLat = page.getAttribute('data-fixed-lat');
    var rawLon = page.getAttribute('data-fixed-lon');
    if (rawLat === null || rawLon === null || rawLat === '' || rawLon === '') {
      return null;
    }
    var lat = Number(rawLat);
    var lon = Number(rawLon);
    if (!isFinite(lat) || !isFinite(lon) || Math.abs(lat) > 90 || Math.abs(lon) > 180) {
      return null;
    }
    return { lat: lat, lon: lon };
  }

  function init() {
    wireRows();
    var kept = null;
    if (window.PinalertPosition && typeof window.PinalertPosition.read === 'function') {
      kept = window.PinalertPosition.read();
    }
    if (!kept) {
      kept = fixedPosition();
    }
    fillDistances(kept);
  }

  if (typeof document !== 'undefined' && document.querySelector && document.querySelector('.person-report__distance')) {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', init);
    } else {
      init();
    }
  }

  return {
    fillDistances: fillDistances,
    greatCircleKm: greatCircleKm,
    wireRows: wireRows,
    openWindow: openWindow,
    closeWindow: closeWindow
  };
}());
