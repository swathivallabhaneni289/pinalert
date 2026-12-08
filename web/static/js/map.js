// map.js — window.PinalertMap: Leaflet init, badge pins, safe popups.
//
// This module performs no fetch of its own — app.js owns the one nearby-
// reports fetch. map.js only subscribes to the shared store and reconciles
// Leaflet markers against Pinalert.state.reports.
//
// SECURITY (T-01-03, T-01-17, T-03-06): marker badge markup is assembled from
// fixed strings and Pinalert.iconClass's validated class name only, with no
// report-authored value anywhere in it. Each popup is built exactly once per
// marker as a tree of DOM elements (never a markup string) and handed to
// Leaflet as an Element. Every 30 second poll then calls updatePopupCard,
// which writes text, classes and attributes on the existing nodes, so an open
// popup, an open confirmation and an open trust panel survive a poll. Strings
// reach the card only through Pinalert.setText and class names only through
// validated helpers. The pin badge and the popup container carry a
// server-supplied state value, validated against a fixed list before it is
// reflected into a class name or an attribute, the same discipline the
// category value has always been under here. The popup's own outer Leaflet
// container carries the same set of three validated state classes (severity,
// age, visibility) that buildBadgeElement puts on the pin badge, so no new
// class of value ever reaches the DOM.
window.PinalertMap = (function () {
  'use strict';

  var map = null;
  var markers = {}; // report id -> L.Marker
  var cards = {}; // report id -> popup card (see buildPopupCard)
  var popupTitleSeq = 0;

  // A finished Rescue report is approximate (03.1 D-23): the server sends a
  // point about a kilometre off and an empty description, and the map must not
  // suggest more precision than that. No code driven zoom for such a pin goes
  // past this level, and no circle is drawn. Live reports keep zoom 16.
  var MAX_APPROX_ZOOM = 14;
  // The fixed words of a finished Rescue report (C17, C18, C19). The title
  // takes the place of the blank description; the label takes the shelter
  // line's slot; the privacy line sits under it.
  var FINISHED_RESCUE_TITLE = 'Rescue needed';
  var APPROX_LABEL = 'Approximate location';
  var PRIVACY_LINE = 'Details of finished rescue requests are hidden to protect privacy.';

  // The report id of a /?report=ID link whose popup this script has opened, so
  // a later poll or a tab change never opens it a second time.
  var openedFocusId = null;

  // Numbers every Back to my location and every cancel of one, so a position
  // that arrives after a newer search or pick is ignored (IN-07).
  var recenterSeq = 0;

  // The open Leaflet popup, or null.
  var activePopup = null;
  // The one open GDACS card (plan 05-22), or null, with what its layer asked for:
  // { opener, onClose }. A GDACS card is a popup that belongs to no report, so
  // the report address, the report link and the report focus paths skip it.
  var officialPopup = null;
  var officialMeta = null;
  // Report ids whose card stays open after the report closed (amended
  // 2026-12-08, owner: "the rating should be happening in the same place like
  // previously"). votes.js holds one when the reader's resolve closed the report
  // and the star box is offered, so the box sits in the card. A redraw keeps the
  // pin and its card while the card is open; the hold ends when the reader
  // closes the card, and the closed report then leaves the map.
  var heldIds = {};
  // True while focus sits inside the open popup. Kept by focusin and focusout
  // because Leaflet can remove the container before popupclose fires.
  var popupFocusInside = false;
  // True from a press on the popup close button, made while focus was inside
  // the popup, until that popup closes. WebKit moves focus to the map
  // container on that press, which clears popupFocusInside first (A74).
  var closePressHadFocus = false;
  // Who opened the open popup, as { id, kind } with kind 'list' or 'marker' (A74).
  var popupOpener = null;
  // The report id a list row asked flyTo to open, consumed by the next popupopen.
  var listOpenerId = null;
  // True when the popup opened while its pane was hidden, so it was measured empty (A59).
  var openedWhileHidden = false;
  // True when a poll removed the report whose popup held focus. feed.js reads
  // and clears it through takeRemovedPopupFocus (A67).
  var removedPopupFocus = false;
  // True only while render removes a marker, so the popup close does not also
  // pull focus back to a pin that is gone.
  var removingPopup = false;
  // True only while a resize that crossed 900px closes the open popup, so that
  // close does not end a report link: the reader did not close it, and the
  // report is still in the set.
  var resizeClosing = false;
  // Reduced motion is read once. It turns off the map's fade and zoom
  // animations, the animated fly and Leaflet's own autopan (A60, A68).
  var reducedMotion = mediaMatches('(prefers-reduced-motion: reduce)');
  // The two media conditions trust.css switches the popup max height at (A65).
  // NARROW_QUERY is also the condition phone.css lays the report detail out as
  // a full screen sheet at, so the pane choice below follows the stylesheet.
  var NARROW_QUERY = '(max-width: 899.98px)';
  var SHORT_QUERY = '(max-height: 359px)';
  // The last answer to NARROW_QUERY, so a resize that crosses 900px closes the
  // open popup and one that does not (an address bar, a keyboard) leaves it.
  var lastNarrow = false;
  // Autopan paddings in pixels, derived from the spacing tokens (A60).
  var panPad = { topLeft: [0, 0], bottomRight: [0, 0] };
  // How many tools row corrections ran in a row for one popup, so a pan the
  // map's bounds undo is not tried for ever (keepCardClearOfTools).
  var TOOLS_TRIES = 3;
  var toolsTried = { popup: null, count: 0 };
  // True only while keepCardClearOfTools pans. A pan with no animation fires
  // moveend before it returns, and that nested check would see the card clear
  // and reset the count, so the cap above could never be reached.
  var clearingTools = false;

  // replacePrefixedClass is a deliberate third copy of feed.js's and
  // visibility.js's private helper of the same name and behaviour, not an
  // extraction: feed.js's copy is private to its own IIFE, map.js had none
  // of its own, and visibility.js's own comment already names this helper
  // by name as the pattern map for swapping these classes. Strips every
  // class beginning with prefix off el, then appends newClass.
  function replacePrefixedClass(el, prefix, newClass) {
    var kept = [];
    var current = el.className ? el.className.split(/\s+/) : [];
    for (var i = 0; i < current.length; i++) {
      if (current[i] && current[i].indexOf(prefix) !== 0) {
        kept.push(current[i]);
      }
    }
    kept.push(newClass);
    el.className = kept.join(' ');
  }

  // mediaMatches says whether a media query holds right now.
  function mediaMatches(query) {
    return !!(window.matchMedia && window.matchMedia(query).matches);
  }

  // readSpaceToken reads one spacing token from the root element as a pixel
  // number, or 0 when it is not a number.
  function readSpaceToken(name) {
    var value = parseFloat(window.getComputedStyle(document.documentElement).getPropertyValue(name));
    return isNaN(value) ? 0 : value;
  }

  // refreshPanPadding derives the autopan paddings from the same tokens and
  // media conditions as the popup max height in trust.css (A60, A65). Below
  // 900px the card must clear the account trigger at the top and the column of
  // floating buttons at the bottom; elsewhere, and on a very short screen,
  // every side is one medium space.
  function refreshPanPadding() {
    var spaceMd = readSpaceToken('--space-md');
    var spaceLg = readSpaceToken('--space-lg');
    var touchMin = readSpaceToken('--touch-target-min');
    var top = spaceMd;
    var bottom = spaceMd;
    if (mediaMatches(NARROW_QUERY) && !mediaMatches(SHORT_QUERY)) {
      top = spaceMd + touchMin + spaceMd;
      bottom = spaceLg + touchMin + spaceMd;
      // The account trigger hangs under the unofficial bar, so measure how far
      // down the map container its bottom edge reaches and clear that (P4-A4).
      // The sum above stays as the fallback when either box has no size.
      var header = document.querySelector('.app-header');
      if (map && header) {
        var headerRect = header.getBoundingClientRect();
        var mapRect = map.getContainer().getBoundingClientRect();
        if (headerRect.height > 0 && mapRect.height > 0) {
          top = Math.max(spaceMd, headerRect.bottom - mapRect.top + spaceMd);
        }
      }
    }
    // The tools layer sits over the top of the map, so the card must also
    // clear it (03.1 P4-A4). The larger of the two values wins.
    top = Math.max(top, toolsReserve());
    // Amended 2026-12-07 (owner, the wider bubble: "this is looking off"):
    // the card also keeps clear of the zoom buttons at the left, which hang
    // below the tools layer, so the left padding is at least their right edge.
    panPad = { topLeft: [Math.max(spaceMd, zoomReserve()), top], bottomRight: [spaceMd, bottom] };
  }

  // toolsReserve is how far down from the top of the map container the card
  // must stay to clear the tools layer: the measured bottom of .map-tools plus
  // one small space. It is measured, never a literal, because the layer is one
  // row on a phone and two on a laptop. It is 0 when there is no layer or when
  // the layer is not drawn (the phone detail sheet hides it).
  function toolsReserve() {
    var container = document.getElementById('map');
    var tools = document.querySelector('.map-tools');
    if (!container || !tools) {
      return 0;
    }
    var toolsBox = tools.getBoundingClientRect();
    if (toolsBox.width === 0 && toolsBox.height === 0) {
      return 0;
    }
    var gap = readSpaceToken('--space-sm');
    return Math.max(0, toolsBox.bottom - container.getBoundingClientRect().top + gap);
  }

  // zoomReserve is how far in from the left of the map container the card
  // must stay to clear the zoom buttons: their measured right edge plus one
  // small space. It is 0 when they are not drawn.
  function zoomReserve() {
    var container = document.getElementById('map');
    var zoom = container ? container.querySelector('.leaflet-control-zoom') : null;
    if (!zoom) {
      return 0;
    }
    var zoomBox = zoom.getBoundingClientRect();
    if (zoomBox.width === 0 && zoomBox.height === 0) {
      return 0;
    }
    var gap = readSpaceToken('--space-sm');
    return Math.max(0, zoomBox.right - container.getBoundingClientRect().left + gap);
  }

  // applyPanPadding writes the current paddings onto one popup, because a popup
  // reads its options when it opens and the viewport may have changed since.
  function applyPanPadding(popup) {
    if (!popup) {
      return;
    }
    popup.options.autoPanPaddingTopLeft = panPad.topLeft;
    popup.options.autoPanPaddingBottomRight = panPad.bottomRight;
  }

  // phoneDetail says whether the report detail opens as the full screen sheet
  // of phone.css: the same condition the stylesheet switches at.
  function phoneDetail() {
    return mediaMatches(NARROW_QUERY);
  }

  // applyPopupPlacement writes where one popup opens and whether Leaflet pans
  // for it. A popup reads both options every time it opens, and the viewport
  // may have crossed 900px since it was bound. On a phone the popup opens in
  // the detail pane, which sits outside the map pane's transform and which
  // phone.css lays out as a sheet, so Leaflet's own autopan must be off before
  // the open: it runs inside the open, ahead of the popupopen event.
  function applyPopupPlacement(popup, card) {
    if (!popup) {
      return;
    }
    // The detail pane is the phone's sheet, or the laptop panel while it is
    // open (Phase 8 plan 07). The bubble stays the bubble otherwise.
    var phone = detailInPane();
    popup.options.pane = phone ? 'detailPane' : 'popupPane';
    popup.options.autoPan = !reducedMotion && !phone;
    if (phone && typeof closeMoreMenu === 'function') {
      closeMoreMenu(false);
    }
    arrangeCard(card, phone);
    // The report page (the history, Share and the comments mount) shows in the
    // detail pane only: the phone's sheet and the laptop panel. The laptop
    // bubble keeps its look, so its page stays hidden and fetches nothing
    // there. The bottom row (Comments and Open report) and More are the bubble's
    // alone.
    if (card && card.page) {
      card.page.setHosted(phone);
      // Where the comments open (quick 261128-0cw): full screen on a phone, a
      // column beside the laptop panel, nowhere in the laptop bubble.
      if (typeof card.page.setCommentsMode === 'function') {
        card.page.setCommentsMode(phoneDetail() ? 'sheet' : (panelOpen ? 'column' : 'none'));
      }
    }
    if (card && card.endRow) {
      card.endRow.hidden = phone;
    }
    if (card) {
      card.inPane = phone;
      if (typeof syncMoreButton === 'function') {
        syncMoreButton(card);
      }
    }
  }

  // arrangeCard puts the fade line and the actions (Confirm and Dispute, Mark
  // resolved, Flag) right under the report's title and meta line on a phone,
  // before the trust details, so the buttons show without scrolling (owner,
  // 2026-10-21: "make sure this confirm and dispute buttons are more
  // visible"). The laptop popup keeps its order (owner: do not disturb the
  // laptop). The nodes move rather than being reordered by CSS, so the reading
  // and tab order stay the same as what is seen.
  function arrangeCard(card, phone) {
    // The reporter's top line sits in the badge row in the full report, so
    // it adds no height above Confirm there (amended 2026-12-01, owner, quick
    // 261201-juk, review), and on its own above the badges in the bubble.
    if (card && window.PinalertTrust && typeof window.PinalertTrust.placeReporterHead === 'function') {
      window.PinalertTrust.placeReporterHead(card, phone);
    }
    if (!card || !card.trust || !card.trust.el || !card.fade || !card.actions) {
      return;
    }
    var body = card.fade.parentNode;
    var trust = card.trust.el;
    var fade = card.fade;
    var actions = card.actions;
    if (!body || trust.parentNode !== body || actions.parentNode !== body) {
      return;
    }
    var flag = card.flag && card.flag.el ? card.flag.el : null;
    // Mute and its error line sit just above Flag at the bottom of the report
    // on both sizes, two calm rows (plan 04-30, owner, 2026-10-22). Mute
    // comes before Flag in the tab order wherever they are.
    var mute = card.mute && card.mute.el ? card.mute : null;
    // put moves node to sit just before ref in parent (ref null: at the end),
    // and only when it is not there already. Moving a node takes focus off it
    // and off anything inside it, and the card is placed again on every map
    // resize, which opening or closing the laptop comments column makes, so
    // a move that changes nothing would drop the focus of the Comments
    // button, Confirm or Flag (quick 261128-0cw).
    function put(parent, node, ref) {
      if (node.parentNode !== parent || node.nextSibling !== ref) {
        parent.insertBefore(node, ref);
      }
    }
    if (phone) {
      put(body, actions, trust);
      put(body, fade, actions);
    } else {
      // Amended 2026-12-07 (owner, on the bubble: "Fades in 1 hour. That line
      // is like, should be closer to whatever the top option is"): in the
      // bubble the fade line sits under the time line, above the trust block,
      // and the actions follow the trust block. The puts run from the actions
      // backwards, so a card the phone arranged is put right and a card
      // already in place moves nothing. The Comments and Open full report row
      // stays after the actions, where the card builds it.
      put(body, trust, actions);
      put(body, fade, trust);
    }
    // Amended 2026-11-28 (owner, quick 261128-0cw: "move the flag this report
    // to top or something when we open the full report", "i wamt smaller ver
    // of flag"): in the full report (the phone and the laptop panel) Flag is
    // a small button at the right end of the badge row, reading Flag, and
    // Stop updates is the last row, under the history. The comments are no
    // longer in the page node (they open in their own host), so the page node
    // is no longer the body's last child there (research Pitfall 5b,
    // amended). The laptop bubble keeps Stop updates as the last row of its
    // actions block. Every move is to a fixed place, so placing the card
    // again, a resize across 900px included, leaves one of each node in the
    // same order.
    // Amended 2026-12-07 (owner, quick 261207-t68: "keep the bell also small
    // just the button is fine" and "keep no bell and flag there for these
    // cards"): in the full report Stop updates then Flag end the badge row as
    // two small buttons, in the bubble both are rows of the More menu, and the
    // Stop updates error line sits under the header in the full report and
    // just above the bottom row in the bubble.
    // Amended 2026-12-07 (owner, quick 261207-ne9: "maybe we can reduce the
    // flag this report to smothing small. instead giving it a whole line"):
    // the bubble's Flag was the small symbol in its bottom row; the short
    // form is asked for in the full report only.
    // Amended 2026-12-07 (owner, on the full report: "When we open the full
    // report, it should still be in those 3 dots. The flag and that bell
    // thing"): Stop updates and Flag are rows of the More menu in the full
    // report too, on the phone and the laptop, so the badge row holds only
    // the chips. The badge row is their home only for a card with no menu.
    var menu = card.moreMenu ? card.moreMenu : null;
    var pills = !menu && phone && card.pills && card.pills.parentNode ? card.pills : null;
    var home = menu || pills;
    if (flag && home) {
      put(home, flag, null);
      if (menu) {
        flag.setAttribute('role', 'menuitem');
      } else {
        flag.removeAttribute('role');
      }
    }
    if (flag && window.PinalertFlag && typeof window.PinalertFlag.setFlagShort === 'function') {
      // Amended 2026-12-07 (owner, of the More menu: "instead of text in the
      // ... keep the symbols", then "short"): the menu rows are short too, a
      // glyph and a short word.
      window.PinalertFlag.setFlagShort(card.flag, home !== null);
    }
    if (mute && home) {
      put(home, mute.el, flag && flag.parentNode === home ? flag : null);
      if (menu) {
        mute.el.setAttribute('role', 'menuitem');
      } else {
        mute.el.removeAttribute('role');
      }
    }
    if (mute && window.PinalertMute && typeof window.PinalertMute.setMuteShort === 'function') {
      window.PinalertMute.setMuteShort(card.mute, home !== null);
    }
    if (mute && mute.error) {
      var titleEl = card.title && card.title.parentNode === body ? card.title : null;
      // Amended 2026-12-07 (owner: "middle", then "this is looking off", then
      // the fade line moved under the time line): in the bubble the error
      // line sits above the fade line, near More at the top where Stop
      // updates is pressed, so every placement after the first moves nothing.
      // In the full report it stays under the header, beside More.
      put(body, mute.error, phone ? titleEl : fade);
    }
  }

  // ---- The comments beside the report (quick 261128-0cw) ----
  // Amended 2026-11-28 (owner: "i wish the comments open on the side"): on a
  // laptop the comments open in a column beside the report panel and the map
  // gives it room (report-panel.css narrows the grid while the root carries
  // data-comments-open="column"). The map then puts the open report's pin in
  // the middle of what is left. On a phone they open full screen, and the
  // browser's back closes them first (noteSheetChange, in the report view
  // section below).
  // The one timer of the recentre, so it is never scheduled twice.
  var recentreTimer = 0;

  // Amended 2026-11-30 (quick 261130-nrw): the column needs room. With the
  // 520px panel and a column c = clamp(360px, 28vw, 400px) wide (360 below
  // 1286px), a map beside both is W - 520 - c wide: 400px at 1280 and 430 at
  // 1320. From 1320px the map narrows as before. Below that the column lies
  // over the map's left part instead (the root carries data-comments-over):
  // the map keeps W - 520 and the column covers c of it, so W - 880 shows,
  // and the zoom buttons, the chips, the label and the credit move into that
  // part (report-panel.css). Under 1120px that part is under 240px, so the
  // column starts closed when a report opens there and the Comments button
  // opens it. Both rules read the window, never the map, whose width the
  // mode itself changes.
  // Amended 2026-12-01 (quick 261201-0nu): three places. From 1320px the
  // column sits beside the panel (no mark); from 1120px it lies over the
  // map's left part (the mark 'true'); below 1120px it lies over the report
  // panel (the mark 'panel'), so the whole map, its chips, zoom buttons and
  // credit stay in view and the pin stays in the middle.
  var COLUMN_BESIDE_QUERY = '(min-width: 1320px)';
  var COLUMN_ROOM_QUERY = '(min-width: 1120px)';
  var COLUMN_OVER_ATTRIBUTE = 'data-comments-over';

  // columnStartsOpen says whether the column opens with the full report:
  // only where at least 240px of map shows beside it. report-page.js asks it
  // only when a report opens, never on a resize.
  function columnStartsOpen() {
    return mediaMatches(COLUMN_ROOM_QUERY);
  }

  // syncColumnRoom puts data-comments-over on the root while the laptop
  // panel is open below 1320px, and takes it away otherwise: 'true' from
  // 1120px (over the map), 'panel' below (over the report panel). It returns
  // true only when the mark changed. The mark does not follow the column:
  // every rule keyed on it also needs data-comments-open="column".
  function syncColumnRoom() {
    var root = document.documentElement;
    var next = null;
    if (panelOpen && !phoneDetail() && !mediaMatches(COLUMN_BESIDE_QUERY)) {
      next = mediaMatches(COLUMN_ROOM_QUERY) ? 'true' : 'panel';
    }
    if (next === root.getAttribute(COLUMN_OVER_ATTRIBUTE)) {
      return false;
    }
    if (next) {
      root.setAttribute(COLUMN_OVER_ATTRIBUTE, next);
    } else {
      root.removeAttribute(COLUMN_OVER_ATTRIBUTE);
    }
    return true;
  }

  // watchColumnRoom listens for the window crossing 1320px and 1120px. A
  // jump across both fires both; the second finds the mark set and does
  // nothing.
  function watchColumnRoom() {
    if (!window.matchMedia) {
      return;
    }
    var queries = [window.matchMedia(COLUMN_BESIDE_QUERY), window.matchMedia(COLUMN_ROOM_QUERY)];
    for (var i = 0; i < queries.length; i++) {
      var query = queries[i];
      if (typeof query.addEventListener === 'function') {
        query.addEventListener('change', onColumnRoomChange);
      } else if (typeof query.addListener === 'function') {
        query.addListener(onColumnRoomChange);
      }
    }
  }

  // onColumnRoomChange sets the mark again and, when the open report's
  // column is open, puts its pin back in the middle of the map that shows.
  // Amended 2026-12-01 (quick 261201-0nu): when the column comes to lie over
  // the panel and focus was on a panel control it now covers, focus goes to
  // the comments heading. Focus anywhere else is never moved.
  function onColumnRoomChange() {
    if (!syncColumnRoom() || !panelOpen) {
      return;
    }
    var id = activePopup ? reportIdForPopup(activePopup) : null;
    var card = id !== null ? cards[id] : null;
    if (card && card.page && card.page.commentsOpen()) {
      scheduleRecentre();
      if (document.documentElement.getAttribute(COLUMN_OVER_ATTRIBUTE) === 'panel' && focusUnderColumn(card.page.commentsHost)) {
        card.page.focusComments();
      }
    }
  }

  // focusUnderColumn says whether focus is in the open popup but not in its
  // comments host, so on a panel control the column covers.
  function focusUnderColumn(host) {
    var active = document.activeElement;
    var box = activePopup && typeof activePopup.getElement === 'function' ? activePopup.getElement() : null;
    if (!active || !box || typeof box.contains !== 'function' || !box.contains(active)) {
      return false;
    }
    return !(host && typeof host.contains === 'function' && host.contains(active));
  }

  // columnCover is how many pixels of the map's left part the open column
  // covers, measured, never a literal. Beside the panel it is 0.
  function columnCover(host) {
    if (!map || !host || host.hidden) {
      return 0;
    }
    return Math.max(0, Math.round(host.getBoundingClientRect().right - map.getContainer().getBoundingClientRect().left));
  }

  // moveBesideColumn puts the pin in the middle of the map right of the
  // column: the map centres on a spot half the cover to the left of the pin.
  // moveTo adds its own shift for the tools layer and keeps the reduced
  // motion rule.
  function moveBesideColumn(at, zoom, host) {
    var cover = columnCover(host);
    if (cover === 0) {
      moveTo(at.lat, at.lng, zoom);
      return;
    }
    var spot = map.unproject(map.project(at, zoom).subtract([cover / 2, 0]), zoom);
    moveTo(spot.lat, spot.lng, zoom);
  }

  // onPinFocus is a capture listener on the map (review fix, quick
  // 261130-nrw). With the column open over the map, a pin that takes keyboard
  // focus is moved clear of the column at once, before the pin's own focus
  // pan (Leaflet's, which knows only the map's edges) runs: that pan then
  // finds the pin in view and moves nothing. It also keeps the pin below the
  // tools layer (the chips and the zoom buttons, moved right of the column).
  // It works on every pin, the official ones included, and does nothing
  // beside the panel. A press focuses the pin before its click, so only a
  // keyboard focus moves it: a move under the pointer would send the click
  // to the map.
  function onPinFocus(evt) {
    var el = evt ? evt.target : null;
    var root = document.documentElement;
    if (!map || !el || typeof el.className !== 'string' || (' ' + el.className + ' ').indexOf(' leaflet-marker-icon ') < 0) {
      return;
    }
    if (!pinKeyboardFocus(el)) {
      return;
    }
    // Amended 2026-12-01 (quick 261201-0nu): only over the map; over the
    // panel the map is whole and Leaflet's own pan is enough.
    if (root.getAttribute(COLUMN_OVER_ATTRIBUTE) !== 'true' || root.getAttribute('data-comments-open') !== 'column') {
      return;
    }
    var id = activePopup ? reportIdForPopup(activePopup) : null;
    var host = id !== null && cards[id] && cards[id].page ? cards[id].page.commentsHost : null;
    var cover = columnCover(host);
    if (cover === 0) {
      return;
    }
    var box = map.getContainer().getBoundingClientRect();
    var pin = el.getBoundingClientRect();
    var pad = readSpaceToken('--space-md');
    var dx = shiftInto(pin.left - box.left, pin.right - box.left, cover + pad, box.width - pad);
    var dy = shiftInto(pin.top - box.top, pin.bottom - box.top, Math.max(pad, toolsReserve()), box.height - pad);
    if (dx !== 0 || dy !== 0) {
      map.panBy([dx, dy], { animate: false });
    }
  }

  // pinKeyboardFocus is false for a focus a press gave, as sheet.js's
  // keyboardFocus. A browser without :focus-visible counts every focus.
  function pinKeyboardFocus(el) {
    if (typeof el.matches !== 'function') {
      return true;
    }
    try {
      return el.matches(':focus-visible');
    } catch (e) {
      return true;
    }
  }

  // shiftInto is how far the map moves so the span lo to hi sits between min
  // and max; the start wins when the span is wider than the room.
  function shiftInto(lo, hi, min, max) {
    if (lo < min) {
      return lo - min;
    }
    if (hi > max) {
      return hi - max;
    }
    return 0;
  }

  // onCommentsChange is every report page's hook (report-page.js). The column
  // recentres when it opens with the report, and when the reader opens or
  // closes it; a close because the report closed or moved (Back, the panel
  // closing, a switch) moves nothing, as before.
  function onCommentsChange(id, open, mode, reason) {
    if (mode === 'column') {
      // Amended 2026-11-30 (quick 261130-vb9): a moderator's link opens the
      // column too, and it recentres as the report's own open does.
      if ((open && (reason === 'report' || reason === 'link')) || reason === 'reader') {
        scheduleRecentre();
      }
      // Amended 2026-12-01 (quick 261201-0nu): over the panel the column
      // covers the Comments button the reader just pressed, so focus goes to
      // the comments heading. Amended 2026-12-01 (quick 261201-0nu review
      // fix): a moderator's link too, since the column hides the card that
      // would take focus, and focus left on the page leaves Escape nothing
      // to close.
      if (open && (reason === 'reader' || reason === 'link') && document.documentElement.getAttribute(COLUMN_OVER_ATTRIBUTE) === 'panel') {
        var card = cards[id];
        if (card && card.page) {
          card.page.focusComments();
        }
      }
      return;
    }
    if (mode === 'sheet' && typeof noteSheetChange === 'function') {
      noteSheetChange(id, open, reason, function () {
        var card = cards[id];
        if (card && card.page) {
          card.page.closeComments('history');
        }
      });
    }
  }

  // scheduleRecentre measures the map again one turn later, once the grid
  // has its new width, and moves the open report's pin to the middle of the
  // map. moveTo keeps the reduced motion rule (no animation then). Amended
  // 2026-11-30 (quick 261130-nrw): the middle of the part the column leaves
  // showing, through moveBesideColumn.
  function scheduleRecentre() {
    if (recentreTimer) {
      return;
    }
    recentreTimer = window.setTimeout(function () {
      recentreTimer = 0;
      var id = activePopup ? reportIdForPopup(activePopup) : null;
      var marker = id !== null ? markers[id] : null;
      if (!map || !marker || phoneDetail() || !panelOpen) {
        return;
      }
      map.invalidateSize({ animate: false, pan: false });
      var at = marker.getLatLng();
      var host = cards[id] && cards[id].page && cards[id].page.commentsHost ? cards[id].page.commentsHost : null;
      moveBesideColumn(at, map.getZoom(), host);
    }, 0);
  }
  // ---- End of the comments beside the report (quick 261128-0cw) ----

  // ---- The laptop report panel (Phase 8 plan 07) ----
  // D-18 default A (owner, 2026-10-19: "the laptop ver looks good i dont want
  // you to disturb that"): a pin tap opens the bubble exactly as built, and its
  // one new row, Open report, opens the same card and page sections in a 520px
  // panel that takes the Nearby list's place. D-01 option B (a pin tap opens the
  // full report at once) is one plan away: see the plan's "If the owner picks
  // B". The panel reuses the phone's detail pane host, which sits outside the
  // map container, so Leaflet still owns open, close, focus return and both
  // popup events and typing in the panel never reaches the map's key handlers.
  var PANEL_ATTRIBUTE = 'data-report-panel';
  var BACK_TO_LIST_LABEL = 'Back to the list';
  // Amended 2026-11-19 (owner on the Phase 4 checks: the row "could've
  // displayed them better", then "yes do just that"): the row says Open full
  // report, shows a count only when there are comments, and is drawn like the
  // See this reporter row, with no icon.
  // Amended 2026-12-07 (owner, quick 261207-ne9: "i dont see comment option on
  // this", then "but showing the comments option like a symbol on this will
  // look better and maybe we can reduce the flag this report to smothing
  // small. instead giving it a whole line"): the message symbol comes back as
  // its own button with the count, left of a small Flag, in one row with this
  // one; this row keeps its words and chevron and no longer shows the count.
  // Amended 2026-12-07 (owner, quick 261207-t68: "i think the comments thing
  // should be more visible", then "remove those boxes for comment and flag"):
  // the symbol is a full width Comments button with the word and the count and
  // no box, right after the actions block.
  // Amended 2026-12-07 (owner, on the two bubble buttons: "At the end of the
  // day, they're both opening the same thing"): the Comments button is gone
  // and Open full report is the one full width button at the end of the
  // bubble, with the comment count words beside its words.
  var OPEN_REPORT_WORDS = 'Open full report';
  // True while the laptop panel is the report's home.
  var panelOpen = false;
  // True only while enterPanel closes and reopens the one popup so its card
  // moves into the detail pane: that is not a close of the report. The address,
  // the report link and the focus return stay as they are.
  var hostSwitching = false;
  // The timer every close in the panel starts. An open in the same turn clears
  // it: a pin tap closes the open report first, which is a switch.
  var panelExitTimer = 0;
  // Who opened the report the panel closed last, for the focus return.
  var panelOpener = null;
  // Watches the open panel's popup container; see holdPanelPosition.
  var panelPositionWatch = null;

  // detailInPane says whether the open report shows in the detail pane: the
  // phone's sheet, or the laptop panel while it is open.
  function detailInPane() {
    return phoneDetail() || panelOpen;
  }

  // openReportWords is the count words of the Comments symbol's name, from the
  // server's comment_count only. A count that is not a whole number gives no
  // words, so a made up number is never shown (D-03, SC4, T-08-30). Amended
  // 2026-11-19: no comments gives no words either (it said No comments).
  function openReportWords(count) {
    if (typeof count !== 'number' || !isFinite(count) || count < 1 || Math.floor(count) !== count) {
      return '';
    }
    return count + ' comment' + (count === 1 ? '' : 's');
  }

  // buildOpenReportRow makes the Open full report button of the laptop bubble:
  // the words and the chevron. Pressing it opens the panel for this report.
  // Amended 2026-12-07 (owner, of the comment count on the button: "we move
  // the comments next to the 1.8 km away"): the count moved to the category
  // and time line (buildMetaCount), so the button is the words alone.
  function buildOpenReportRow(reportId) {
    var row = document.createElement('button');
    row.type = 'button';
    row.className = 'popup-card__open-report';
    var label = document.createElement('span');
    label.className = 'popup-card__open-label';
    Pinalert.setText(label, OPEN_REPORT_WORDS);
    var chevron = document.createElement('span');
    chevron.className = 'popup-card__open-chevron';
    chevron.setAttribute('aria-hidden', 'true');
    row.appendChild(label);
    row.appendChild(chevron);
    row.setAttribute('aria-label', OPEN_REPORT_WORDS);
    row.addEventListener('click', function () {
      enterPanel(reportId);
    });
    return { el: row };
  }

  // buildMetaCount makes the comment count at the right end of the category
  // and time row (owner, 2026-12-07: "we move the comments next to the 1.8 km
  // away", then "is this the best we can do"): the message glyph (drawn by
  // CSS) and the digits, then the rest of the words for a screen reader only,
  // so it reads "3 comments". It stays hidden until writeCommentCount writes a
  // count from the server's comment_count (D-03, T-08-30).
  // Amended 2026-12-07 (owner: "make that comment symbol big and i think it
  // should open the comment section when clicked"): the glyph, the digits and
  // the words are a button that opens the comments (openCardComments).
  function buildMetaCount(reportId) {
    var el = document.createElement('span');
    el.className = 'popup-card__meta-count';
    el.hidden = true;
    var button = document.createElement('button');
    button.type = 'button';
    button.className = 'popup-card__meta-comments';
    var num = document.createElement('span');
    num.className = 'popup-card__meta-count-num';
    var word = document.createElement('span');
    word.className = 'visually-hidden';
    button.appendChild(num);
    button.appendChild(word);
    button.addEventListener('click', function (evt) {
      if (evt && typeof evt.stopPropagation === 'function') {
        evt.stopPropagation();
      }
      openCardComments(reportId);
    });
    el.appendChild(button);
    return { el: el, button: button, num: num, word: word };
  }

  // openCardComments is the comment count's press (owner, 2026-12-07: "i
  // think it should open the comment section when clicked"). On a phone, and
  // in the laptop full report, the card already holds its comments, so it
  // opens them: the full screen sheet or the column, with focus on the
  // comments heading in the column. From the laptop bubble it enters the
  // full report as Open full report does and, only when that worked, opens
  // the column (below 1120px it starts closed) the same way. The recentre
  // timer is single, so the map still moves once.
  function openCardComments(id) {
    var key = String(id);
    var card = typeof cards === 'object' && cards ? cards[key] : null;
    if (!card || !card.page || typeof card.page.openComments !== 'function') {
      return false;
    }
    if (!phoneDetail() && !panelOpen) {
      if (!enterPanel(id)) {
        return false;
      }
      card = cards[key];
      if (!card || !card.page) {
        return false;
      }
    }
    card.page.openComments('reader');
    if (typeof card.page.focusComments === 'function') {
      card.page.focusComments();
    }
    return true;
  }

  // writeCommentCount rewrites the comment count on the category and time
  // line from the report the server sent. It writes only when the words
  // change, builds nothing and moves no focus.
  function writeCommentCount(card, report) {
    if (!card || !card.metaCount) {
      return;
    }
    var words = openReportWords(report.comment_count);
    var digits = words === '' ? '' : String(report.comment_count);
    var rest = words.slice(digits.length);
    if (card.metaCount.num.textContent !== digits) {
      Pinalert.setText(card.metaCount.num, digits);
    }
    if (card.metaCount.word.textContent !== rest) {
      Pinalert.setText(card.metaCount.word, rest);
    }
    card.metaCount.el.hidden = digits === '';
  }

  // replaceAllPlacements applies the current placement to every bound popup,
  // the loop a resize runs (A59, A68), so a popup first opened after the host
  // changed opens in the right pane.
  function replaceAllPlacements() {
    var ids = Object.keys(markers);
    for (var i = 0; i < ids.length; i++) {
      applyPanPadding(markers[ids[i]].getPopup());
      applyPopupPlacement(markers[ids[i]].getPopup(), cards[ids[i]]);
    }
  }

  // enterPanel moves the open report into the laptop panel. The same card node
  // moves to the detail pane: the popup closes and opens again with the host
  // switch flag up, so no address, history entry, report link or focus return
  // is touched (T-08-32). It does nothing on a phone, where the card is
  // already the page.
  function enterPanel(id) {
    var marker = markers[String(id)];
    if (phoneDetail() || panelOpen || !map || !marker) {
      return false;
    }
    var opener = popupOpener;
    panelOpen = true;
    document.documentElement.setAttribute(PANEL_ATTRIBUTE, 'true');
    // The column lies over the map below 1320px (quick 261130-nrw); the mark
    // is right before the report opens in the panel.
    if (typeof syncColumnRoom === 'function') {
      syncColumnRoom();
    }
    hostSwitching = true;
    try {
      replaceAllPlacements();
      marker.closePopup();
      marker.openPopup();
    } finally {
      hostSwitching = false;
    }
    // The reopen above would otherwise record the pin as the opener.
    if (opener && popupOpener) {
      popupOpener = opener;
    }
    // Review fix (quick 261130-nrw): below 1120px the column starts closed,
    // so nothing above asked for the recentre the column's open used to ask
    // for. The pin goes to the middle of the map here instead.
    var opened = typeof cards === 'object' && cards ? cards[String(id)] : null;
    if (typeof scheduleRecentre === 'function' && opened && opened.page && !opened.page.commentsOpen()) {
      scheduleRecentre();
    }
    return true;
  }

  // exitPanel puts the list back and the bubble as the placement for the next
  // pin tap, then returns focus to the pin or the row that opened the bubble,
  // but only when focus was in the panel or lost, never when the reader has
  // moved it on purpose.
  function exitPanel() {
    panelExitTimer = 0;
    if (!panelOpen) {
      return;
    }
    panelOpen = false;
    if (typeof writeFullAddress === 'function') {
      writeFullAddress(false);
    }
    document.documentElement.removeAttribute(PANEL_ATTRIBUTE);
    if (typeof syncColumnRoom === 'function') {
      syncColumnRoom();
    }
    replaceAllPlacements();
    var opener = panelOpener;
    panelOpener = null;
    var active = document.activeElement;
    var host = document.querySelector('.report-view-host');
    // A GDACS card that replaced the report keeps its focus (review fix
    // WR-B02): the old report's opener is not where the reader is now.
    if (isOfficialPopup(activePopup)) {
      return;
    }
    if (opener && (!active || active === document.body || (host && host.contains(active)))) {
      returnFocusToOpener(opener);
    }
  }

  // panelNoteClose runs on every close of a report popup. A close in the panel
  // is settled a turn later, so an open that follows at once (a pin tap) can
  // cancel it and the panel stays.
  function panelNoteClose(opener, popupEl) {
    if (!panelOpen || hostSwitching) {
      return;
    }
    panelOpener = opener;
    // The closing popup fades for 200ms where it stands. Without the panel's
    // rules (after the exit) it would drift to the corner of the page, so it is
    // hidden at once; panelNoteOpen shows the container again if it reopens.
    if (popupEl) {
      popupEl.style.visibility = 'hidden';
    }
    if (panelExitTimer) {
      window.clearTimeout(panelExitTimer);
    }
    panelExitTimer = window.setTimeout(exitPanel, 0);
  }

  // panelNoteOpen runs on every open of a report popup: an open right after a
  // close in the panel is the switch to another report.
  function panelNoteOpen(popupEl) {
    if (popupEl) {
      popupEl.style.visibility = '';
    }
    if (panelExitTimer) {
      window.clearTimeout(panelExitTimer);
      panelExitTimer = 0;
    }
  }

  // holdPanelPosition keeps Leaflet's inline left and transform off the open
  // popup while it is the panel. Leaflet writes both on every open, update,
  // zoom and view reset, and an inline style outranks the stylesheet, so a
  // watcher on the container clears them as they are written (before the next
  // paint). Clearing an empty value changes nothing, so it cannot loop. The
  // bottom and the width Leaflet writes are beaten in the stylesheet itself.
  function clearLeafletOffsets(el) {
    if (el.style.left) {
      el.style.left = '';
    }
    if (el.style.transform) {
      el.style.transform = '';
    }
  }

  function holdPanelPosition(container) {
    releasePanelPosition();
    if (!container || !panelOpen) {
      return;
    }
    clearLeafletOffsets(container);
    if (typeof MutationObserver !== 'function') {
      return;
    }
    panelPositionWatch = new MutationObserver(function () {
      clearLeafletOffsets(container);
    });
    panelPositionWatch.observe(container, { attributes: true, attributeFilter: ['style'] });
  }

  function releasePanelPosition() {
    if (panelPositionWatch) {
      panelPositionWatch.disconnect();
      panelPositionWatch = null;
    }
  }
  // ---- End of the laptop report panel (Phase 8 plan 07) ----

  // ---- The bubble's More menu (quick 261207-t68) ----
  // Amended 2026-12-07 (owner, quick 261207-t68: "or like add ... and keep no
  // bell and flag there for these cards"): the laptop bubble keeps Stop
  // updates and Flag in a menu behind More, at the left of its bottom row. It
  // is the comment More menu's pattern (comments.js): a real button opens a
  // role menu of real buttons, and the items are the flag.js and mute.js
  // buttons themselves, so every state, word, name and handler stays theirs.
  // Amended 2026-12-07 (owner, quick 261207-t68, the bubble was cut off at the
  // bottom: "now that flag and stop updates about this report will go to those
  // 3 dots, and those 3 dots are gonna be on the top, right? Not anywhere"):
  // More sits at the top right of the card, beside the popup's close button,
  // and its menu opens below it; the bottom row is Comments and Open report.
  var MORE_REPORT_NAME = 'More for this report';
  var REPORT_MENU_NAME = 'Report options';
  var MORE_ESCAPE_FIRST = 'data-escape-first';
  var moreMenuSeq = 0;
  // The open { button, menu } record, or null: one menu is open at a time.
  var moreOpen = null;

  // buildMoreMenu makes More and its menu, both born hidden. The items arrive
  // later, when arrangeCard moves Flag and Stop updates into the menu.
  function buildMoreMenu() {
    var button = document.createElement('button');
    button.type = 'button';
    button.className = 'popup-card__more';
    button.setAttribute('aria-label', MORE_REPORT_NAME);
    button.setAttribute('aria-haspopup', 'menu');
    button.setAttribute('aria-expanded', 'false');
    button.hidden = true;
    var icon = document.createElement('span');
    icon.className = 'popup-card__more-icon';
    icon.setAttribute('aria-hidden', 'true');
    button.appendChild(icon);
    var menu = document.createElement('div');
    menu.className = 'popup-card__menu';
    moreMenuSeq += 1;
    menu.id = 'popup-card-menu-' + moreMenuSeq;
    menu.setAttribute('role', 'menu');
    menu.setAttribute('aria-label', REPORT_MENU_NAME);
    menu.hidden = true;
    button.setAttribute('aria-controls', menu.id);
    var rec = { button: button, menu: menu };
    // Safari does not focus a clicked button, so closing with focus back on
    // More keeps focus off a hidden item.
    button.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (moreOpen === rec) {
        closeMoreMenu(true);
      } else {
        openMoreMenu(rec, false);
      }
    });
    button.addEventListener('keydown', function (evt) {
      if (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar') {
        evt.stopPropagation();
      } else if (evt.key === 'ArrowDown' || evt.key === 'ArrowUp') {
        evt.preventDefault();
        evt.stopPropagation();
        openMoreMenu(rec, evt.key === 'ArrowUp');
      }
    });
    menu.addEventListener('keydown', function (evt) {
      onMoreMenuKeydown(rec, evt);
    });
    // The capture phase, because flag.js and mute.js stop their own click in
    // the bubble phase: the menu closes first, then the item runs.
    menu.addEventListener('click', function (evt) {
      onMoreItemPress(rec, evt);
    }, true);
    return rec;
  }

  // moreItems lists the menu's shown items, in order.
  function moreItems(menu) {
    var out = [];
    for (var i = 0; i < menu.children.length; i++) {
      if (!menu.children[i].hidden) {
        out.push(menu.children[i]);
      }
    }
    return out;
  }

  // syncMoreButton shows More while Flag or Stop updates shows. It reads the
  // controls, not the menu. Amended 2026-12-07 (owner: "When we open the full
  // report, it should still be in those 3 dots"): More shows in the full
  // report too, on the phone and the laptop, not only in the bubble.
  function syncMoreButton(card) {
    if (!card || !card.moreButton) {
      return;
    }
    var shown = !!(card.flag && card.flag.el && !card.flag.el.hidden) ||
      !!(card.mute && card.mute.el && !card.mute.el.hidden);
    card.moreButton.hidden = !shown;
    if (!shown && moreOpen && moreOpen.menu === card.moreMenu) {
      closeMoreMenu(false);
    }
  }

  // openMoreMenu shows the menu and focuses its first shown item (the last
  // when asked). It does nothing while More is hidden or no item shows.
  function openMoreMenu(rec, last) {
    if (moreOpen && moreOpen !== rec) {
      closeMoreMenu(false);
    }
    var items = moreItems(rec.menu);
    if (rec.button.hidden || items.length === 0) {
      return;
    }
    rec.menu.hidden = false;
    rec.menu.setAttribute(MORE_ESCAPE_FIRST, '');
    rec.button.setAttribute('aria-expanded', 'true');
    moreOpen = rec;
    document.addEventListener('pointerdown', onMoreOutsidePress, true);
    items[last ? items.length - 1 : 0].focus();
  }

  // closeMoreMenu hides the open menu, with focus back on More or left alone.
  function closeMoreMenu(restoreFocus) {
    var rec = moreOpen;
    if (!rec) {
      return;
    }
    moreOpen = null;
    rec.menu.hidden = true;
    rec.menu.removeAttribute(MORE_ESCAPE_FIRST);
    rec.button.setAttribute('aria-expanded', 'false');
    document.removeEventListener('pointerdown', onMoreOutsidePress, true);
    if (restoreFocus && !rec.button.hidden) {
      rec.button.focus();
    }
  }

  // onMoreOutsidePress closes the menu for a press anywhere but More and the
  // menu, leaving focus where the press put it.
  function onMoreOutsidePress(evt) {
    var rec = moreOpen;
    if (!rec) {
      return;
    }
    var target = evt && evt.target;
    if (target && (rec.button.contains(target) || rec.menu.contains(target))) {
      return;
    }
    closeMoreMenu(false);
  }

  // onMoreMenuKeydown moves between the items and closes the menu, as the
  // comment More menu does. Escape closes this menu only, with focus on More.
  function onMoreMenuKeydown(rec, evt) {
    var items = moreItems(rec.menu);
    var at = items.indexOf(document.activeElement);
    switch (evt.key) {
      case 'ArrowDown':
        evt.preventDefault();
        evt.stopPropagation();
        if (items.length > 0) {
          items[(at + 1) % items.length].focus();
        }
        break;
      case 'ArrowUp':
        evt.preventDefault();
        evt.stopPropagation();
        if (items.length > 0) {
          items[(at <= 0 ? items.length : at) - 1].focus();
        }
        break;
      case 'Home':
        evt.preventDefault();
        evt.stopPropagation();
        if (items.length > 0) {
          items[0].focus();
        }
        break;
      case 'End':
        evt.preventDefault();
        evt.stopPropagation();
        if (items.length > 0) {
          items[items.length - 1].focus();
        }
        break;
      case 'Escape':
        evt.preventDefault();
        evt.stopPropagation();
        closeMoreMenu(true);
        break;
      case 'Tab':
        closeMoreMenu(false);
        break;
      default:
        break;
    }
  }

  // onMoreItemPress closes the menu, with focus on More, before a shown item
  // that is not disabled runs its own click handler. A Flagged item does
  // nothing and keeps the menu open. The event is not stopped here.
  function onMoreItemPress(rec, evt) {
    var item = evt && evt.target;
    while (item && item.parentNode !== rec.menu) {
      item = item.parentNode;
    }
    if (!item || item.hidden || item.getAttribute('aria-disabled') === 'true') {
      return;
    }
    closeMoreMenu(true);
  }
  // ---- End of the bubble's More menu (quick 261207-t68) ----

  // hasVectorBasemap reports whether this browser can render the
  // OpenFreeMap vector basemap through the MapLibre bridge: both vendor
  // globals must have loaded, and the browser must grant a WebGL2
  // rendering context, which is the version the renderer actually targets
  // — a WebGL1-only probe would let a device through that still cannot
  // paint. When any of that fails, the caller falls back to the raster
  // layer instead.
  //
  // This probe is the only safety net for renderer failures in this file.
  // The vector construction below is deliberately NOT wrapped in a second
  // try/catch: Leaflet defers a layer's add hook until the map's first
  // view is set, so a renderer failure would throw asynchronously from
  // that later call, outside any try/catch placed around the construction
  // itself.
  function hasVectorBasemap() {
    if (typeof L.maplibreGL !== 'function') {
      return false;
    }
    if (typeof maplibregl === 'undefined') {
      return false;
    }
    try {
      return !!document.createElement('canvas').getContext('webgl2');
    } catch (e) {
      return false;
    }
  }

  // LAPTOP_SETTLE_MS is how long the map box must hold one size before the map
  // is told about it.
  var LAPTOP_SETTLE_MS = 150;

  // watchMapBox tells the map its new size once the laptop layout has settled
  // (Phase 3.4 plan 20, D-03). On a laptop the map is the right column of the
  // grid, so the window, the 900px breakpoint, the top bar or a strip line can
  // each change the size of its box; Leaflet's own window listener does not see
  // all of those. A ResizeObserver on the map element waits for it to hold one
  // size for LAPTOP_SETTLE_MS and then measures once, with no animation and no
  // pan, never on every frame. The phone keeps its own settle path (sheet.js,
  // resizeToSheet), whose height ease would otherwise fire this on each frame,
  // so a phone width does nothing here. Browsers without ResizeObserver keep
  // Leaflet's window listener alone.
  function watchMapBox(container) {
    if (typeof ResizeObserver !== 'function') {
      return;
    }
    var timer = 0;
    new ResizeObserver(function () {
      if (timer) {
        window.clearTimeout(timer);
      }
      timer = window.setTimeout(function () {
        timer = 0;
        if (map && !phoneDetail()) {
          map.invalidateSize({ animate: false, pan: false });
        }
      }, LAPTOP_SETTLE_MS);
    }).observe(container);
  }

  function init() {
    var container = document.getElementById('map');
    if (!container || typeof L === 'undefined') {
      return;
    }

    refreshPanPadding();

    // maxBounds/maxBoundsViscosity/minZoom are the vector bridge
    // maintainers' own boilerplate, copied verbatim from their published
    // example — maxBounds' inverted-looking lat/lng ordering prevents a
    // documented renderer bug and must not be "corrected". maxZoom is NOT
    // part of that boilerplate: it moved onto the map because the vector
    // layer extends bare Leaflet's own layer base and registers no zoom
    // limit of its own, which would otherwise leave pinch-zoom unbounded.
    map = L.map(container, {
      maxBounds: [[180, -Infinity], [-180, Infinity]],
      maxBoundsViscosity: 1,
      minZoom: 1,
      maxZoom: 19,
      fadeAnimation: !reducedMotion,
      markerZoomAnimation: !reducedMotion,
      zoomAnimation: !reducedMotion
    });

    // The report detail pane lives in its own page level host, not inside the
    // map container: Safari on the iPhone clips a fixed position popup to the
    // map container's overflow box, which cut the report view off at the map's
    // bottom edge and hid Back and Report (iPhone 17 Pro simulator, 2026-10-21;
    // desktop WebKit does not clip). The host keeps the leaflet-container class
    // so every existing rule still matches, and phone.css gives it no size and
    // no clipping. Presses and wheel turns on the sheet stop here, the same
    // protection Leaflet gives its own popup container, so they never reach the
    // map under it.
    var detailHost = document.createElement('div');
    detailHost.className = 'leaflet-container report-view-host';
    document.body.appendChild(detailHost);
    var detailPane = map.createPane('detailPane', detailHost);
    L.DomEvent.disableClickPropagation(detailPane);
    L.DomEvent.disableScrollPropagation(detailPane);
    lastNarrow = phoneDetail();

    if (hasVectorBasemap()) {
      L.maplibreGL({
        style: 'https://tiles.openfreemap.org/styles/liberty',
        attributionControl: {
          customAttribution:
            '<a href="https://openfreemap.org" target="_blank" rel="noopener">OpenFreeMap</a> ' +
            '<a href="https://www.openmaptiles.org/" target="_blank" rel="noopener">&copy; OpenMapTiles</a> ' +
            'Data from <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a>'
        }
      }).addTo(map);
    } else {
      var rasterLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        detectRetina: true,
        attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
      });
      rasterLayer.addTo(map);
      // Re-derive the map's own maximum zoom from the fallback layer's
      // post-construction value. Leaflet's high-density-display branch can
      // decrement that value below the map's fixed ceiling above, and the
      // grid layer renders no tiles above its own maximum — so without
      // this line a fallback visitor on such a display could reach a zoom
      // at which the map goes blank. Reading it back off the layer gets
      // this right on every display with no hardcoded number.
      map.setMaxZoom(rasterLayer.options.maxZoom);
    }

    map.on('popupopen', onPopupOpen);
    map.on('popupclose', onPopupClose);
    map.on('resize', onMapResize);
    map.on('moveend', onMapMoveEnd);
    container.addEventListener('focusin', onMapFocusIn);
    container.addEventListener('focusout', onMapFocusOut);
    container.addEventListener('pointerdown', onMapPointerDown);
    container.addEventListener('keydown', onMapKeydown);
    // The report Back to the moderator list, before Leaflet's own close
    // (quick 261201-mbu).
    document.addEventListener('click', onModListBack, true);
    watchMapBox(container);
    // The comments column beside or over the map at 1320px (quick 261130-nrw).
    watchColumnRoom();
    // A focused pin is kept clear of the column over the map; capture, so it
    // runs before the pin's own focus pan (review fix, quick 261130-nrw).
    container.addEventListener('focus', onPinFocus, true);
    // The browser's back and forward close and open a report (plan 39).
    window.addEventListener('popstate', onReportPopState);
    wireReportGone();

    Pinalert.subscribe(render);
    Pinalert.onSelect(function (id, source) {
      applyChosenPin(id);
      if (source === 'list') {
        // The phone map view to come back to, before the fly moves it (plan 39).
        if (!activePopup) {
          rememberNearbyView();
        }
        flyTo(id);
      }
    });

    centerOnVisitor();
  }

  // centerOnVisitor centres on the visitor's geolocation when granted, and
  // on Pinalert.config's fallback otherwise, then hands the resolved centre
  // to the shared store so the one fetch + polling loop can start. The own
  // flag tells the store whether the centre is the reader's own position, so
  // the popup shows a distance only when it is the reader's (A94).
  function centerOnVisitor() {
    var fallbackLat = Pinalert.config.fallbackLat;
    var fallbackLon = Pinalert.config.fallbackLon;
    var fallbackZoom = Pinalert.config.fallbackZoom;
    // reusing is true while the map starts from the kept fix: that fix is not a
    // new reading, so it is not saved again (its time stays honest).
    var reusing = false;

    function boot(lat, lon, zoom, own) {
      map.setView([lat, lon], zoom);
      Pinalert.setCenter(lat, lon, own);
      if (!reusing) {
        saveReaderFix(lat, lon, own);
      }
      Pinalert.fetchReports();
      Pinalert.startPolling();
    }

    function useFix() {
      locateReader(
        function (pos) {
          boot(pos.coords.latitude, pos.coords.longitude, 13, true);
        },
        function () {
          boot(fallbackLat, fallbackLon, fallbackZoom, false);
        }
      );
    }

    // The browser's own question is asked on its own only once per account in
    // a browser (plan 36). After that the map starts from the kept fix, else
    // the home area centre or the configured fallback, and Back to my location
    // is how the person refreshes. A browser that already allows location is
    // read silently, because nothing is shown for that.
    askMode(function (mode) {
      if (mode !== 'reuse') {
        useFix();
        return;
      }
      var kept = keptReaderFix();
      if (kept) {
        reusing = true;
        boot(kept.lat, kept.lon, 13, true);
        return;
      }
      // Not a call to the browser: the fallback centre, as when location is off.
      boot(fallbackLat, fallbackLon, fallbackZoom, false);
    });
  }

  // askMode calls back once with 'silent', 'reuse' or 'ask' (see
  // PinalertPosition.startMode). A page without that module, or a browser with
  // no location API to ask, behaves as before: 'ask' (the failure branch of the
  // location step then answers the fallback).
  function askMode(callback) {
    var position = window.PinalertPosition;
    if (!position || typeof position.startMode !== 'function') {
      callback('ask');
      return;
    }
    position.startMode(callback);
  }

  // keptReaderFix is the device fix this account kept in this browser, or null.
  function keptReaderFix() {
    var position = window.PinalertPosition;
    if (!position || typeof position.read !== 'function') {
      return null;
    }
    return position.read();
  }

  // markReaderAsked notes that the person has been asked on this browser, so a
  // tap on Back to my location also counts as the one question.
  function markReaderAsked() {
    var position = window.PinalertPosition;
    if (position && typeof position.markAsked === 'function') {
      position.markAsked();
    }
  }

  // saveReaderFix keeps a device fix in this browser through PinalertPosition
  // (Phase 3.4 D-20), so My activity can show Ended nearby and its distances.
  // Only the reader's own fix is saved, never the fallback centre, and the
  // position goes nowhere else: it stays in this browser. A page without the
  // module saves nothing.
  function saveReaderFix(lat, lon, own) {
    if (own === true && window.PinalertPosition && typeof window.PinalertPosition.save === 'function') {
      window.PinalertPosition.save(lat, lon);
    }
  }

  // fixedPosition is the Demo page's pretend position, from data-fixed-lat and
  // data-fixed-lon on the page shell, or null when the page has no such pair
  // (every real page) or either half is not a number.
  function fixedPosition() {
    var shell = document.getElementById('app-shell');
    if (!shell) {
      return null;
    }
    var lat = parseFloat(shell.getAttribute('data-fixed-lat'));
    var lon = parseFloat(shell.getAttribute('data-fixed-lon'));
    if (!isFinite(lat) || !isFinite(lon)) {
      return null;
    }
    return { lat: lat, lon: lon };
  }

  // locateReader asks the browser for the reader's position once. A missing
  // geolocation API, a refusal and a timeout all answer through onFail, so the
  // caller has one fallback branch. The first centring and the return to the
  // reader share this step.
  function locateReader(onFix, onFail) {
    // The Demo page (plan 05-13, D-05) carries one pretend position on its
    // shell, and the map uses it as the reader's own fix instead of asking the
    // browser. A real page has no such pair, so this finds none and the browser
    // is asked as before.
    var fixed = fixedPosition();
    if (fixed !== null) {
      onFix({ coords: { latitude: fixed.lat, longitude: fixed.lon } });
      return;
    }
    if (!navigator.geolocation) {
      onFail();
      return;
    }
    navigator.geolocation.getCurrentPosition(onFix, onFail, { timeout: 8000 });
  }

  // moveTo puts the map on a place, with the target in the middle of the part
  // of the map the tools layer leaves free: the target is shifted down by half
  // the measured reserve, so a pin there is never lost under the tools. It
  // never reads the list; the caller refetches once (D-14).
  function moveTo(lat, lon, zoom) {
    if (!map) {
      return;
    }
    var shift = toolsReserve() / 2;
    var target = map.project([lat, lon], zoom).subtract([0, shift]);
    map.setView(map.unproject(target, zoom), zoom, { animate: !reducedMotion });
  }

  // recenterOnReader is Back to my location: it runs the geolocation step
  // again, stores the centre with its own flag (a fix is the reader's own, the
  // fallback never is), moves the map there, reads the list once and resolves
  // with { own }. It does not start polling: the poll loop is already running.
  // The searched place is dropped only here, in the same step as the centre,
  // so during the wait for a position the place line, the distance words and
  // the list all still describe the searched area (IN-07).
  // A place search or a picked result made during the wait cancels it
  // (cancelRecenter): the latest action wins, and a position that arrives
  // after that changes nothing and resolves with { cancelled: true }.
  function recenterOnReader() {
    recenterSeq += 1;
    var mine = recenterSeq;
    // The person tapped, so the browser may ask; it counts as the one question.
    markReaderAsked();
    return new Promise(function (resolve) {
      function done(lat, lon, zoom, own) {
        if (mine !== recenterSeq) {
          resolve({ cancelled: true });
          return;
        }
        Pinalert.clearPlace();
        clearPlaceMark();
        Pinalert.setCenter(lat, lon, own);
        saveReaderFix(lat, lon, own);
        moveTo(lat, lon, zoom);
        Pinalert.fetchReports();
        resolve({ own: own });
      }
      locateReader(
        function (pos) {
          done(pos.coords.latitude, pos.coords.longitude, 13, true);
        },
        function () {
          done(Pinalert.config.fallbackLat, Pinalert.config.fallbackLon, Pinalert.config.fallbackZoom, false);
        }
      );
    });
  }

  // cancelRecenter makes a pending Back to my location ignore its position.
  function cancelRecenter() {
    recenterSeq += 1;
  }

  // The place mark (plan 04-32): a calm mark at the place picked in the place
  // search, so the map points at it. It is a solid pin in a dark neutral with a
  // white edge (main.css .place-mark), never a severity colour. It takes no click
  // and no focus, sits under every report pin, and is read by no screen reader:
  // the place line already names the place. It goes when Back to my location
  // lands (recenterOnReader) or another place is picked.
  var placeMark = null;
  var PLACE_MARK_Z_OFFSET = -1000;

  // setPlaceMark draws the place mark at lat, lon, taking it off any earlier place.
  function setPlaceMark(lat, lon) {
    if (!map) {
      return;
    }
    clearPlaceMark();
    var icon = L.divIcon({ html: buildPlaceMarkPin(), className: 'place-mark', iconSize: [32, 42], iconAnchor: [16, 41] });
    placeMark = L.marker([lat, lon], {
      icon: icon,
      interactive: false,
      keyboard: false,
      zIndexOffset: PLACE_MARK_Z_OFFSET
    }).addTo(map);
    var el = placeMark.getElement();
    if (el) {
      el.setAttribute('aria-hidden', 'true');
    }
  }

  // buildPlaceMarkPin draws the pin of the place mark (owner 2026-10-25, the
  // outline glyph "looks odd"): a teardrop in a 32 by 42 box with a round head
  // and a centre dot. Its tip, at (16, 41), is the iconAnchor, so the tip sits
  // on the place.
  function buildPlaceMarkPin() {
    var ns = 'http://www.w3.org/2000/svg';
    var svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('viewBox', '0 0 32 42');
    svg.setAttribute('width', '32');
    svg.setAttribute('height', '42');
    svg.setAttribute('focusable', 'false');
    var body = document.createElementNS(ns, 'path');
    body.setAttribute('class', 'place-mark__body');
    body.setAttribute('d', 'M16 41C11 34 2 24.5 2 15A14 14 0 1 1 30 15C30 24.5 21 34 16 41Z');
    var dot = document.createElementNS(ns, 'circle');
    dot.setAttribute('class', 'place-mark__dot');
    dot.setAttribute('cx', '16');
    dot.setAttribute('cy', '15');
    dot.setAttribute('r', '5');
    svg.appendChild(body);
    svg.appendChild(dot);
    return svg;
  }

  // clearPlaceMark takes the place mark off the map, if one is drawn.
  function clearPlaceMark() {
    if (placeMark) {
      placeMark.remove();
      placeMark = null;
    }
  }

  // getZoom is the map's zoom, or null before the map exists.
  function getZoom() {
    return map ? map.getZoom() : null;
  }

  // getCenter is the visible centre of the map as { lat, lon }, the bias of a
  // place search, or null before the map exists. The longitude is wrapped
  // because the map scrolls sideways without a bound and the server refuses a
  // longitude outside 180.
  function getCenter() {
    if (!map) {
      return null;
    }
    var centre = map.getCenter().wrap();
    return { lat: centre.lat, lon: centre.lng };
  }

  // The marker offset that lifts the chosen pin above its neighbours. Leaflet
  // writes the stacking order of a marker inline from its position and this
  // offset, so a z-index on the badge inside it would not lift it.
  var CHOSEN_Z_OFFSET = 1000;

  // isChosen says whether a report is the one the person last chose, in the
  // list or on the map. The choice lives in the shared store (Pinalert.select).
  function isChosen(id) {
    var chosen = Pinalert.state.selectedId;
    return chosen !== null && chosen !== undefined && String(chosen) === String(id);
  }

  // applyChosenPin moves the grown look to the pin of report id and takes it
  // off every other pin. The class sits on the badge, which the next poll
  // builds again (buildBadgeElement reads the same selection), and the raise
  // sits on the marker, which keeps its offset through setIcon.
  function applyChosenPin(id) {
    var ids = Object.keys(markers);
    for (var i = 0; i < ids.length; i++) {
      var marker = markers[ids[i]];
      var chosen = id !== null && id !== undefined && String(id) === ids[i];
      var el = marker.getElement();
      var badge = el ? el.querySelector('.icon-badge--pin') : null;
      if (badge) {
        badge.classList.toggle('map-pin--chosen', chosen);
      }
      marker.setZIndexOffset(chosen ? CHOSEN_Z_OFFSET : 0);
    }
  }

  // buildBadgeElement assembles a white category glyph on a solid
  // severity-coloured circular badge (D-11, D-12), desaturating toward gray
  // as the report ages (D-17). Fixed classes/strings plus the validated
  // icon class only. The glyph is a span carrying Pinalert.iconClass's
  // mask-based class pair (see main.css's .icon-glyph rules) rather than a
  // replaced-element image, so its color resolves from this badge's own
  // `color` through the ordinary CSS cascade.
  function buildBadgeElement(report) {
    var sevClass = Pinalert.severityClass(report);
    var ageClass = 'age-' + PinalertTrust.fadeStage(report);

    var badge = document.createElement('span');
    badge.className = 'icon-badge icon-badge--pin ' + sevClass + ' ' + ageClass;

    // The chosen pin grows (D-17) and a disputed pin is grey (D-14). Both are
    // fixed class names, set here from the shared selection and from the
    // server's own view word, so the next poll's new badge keeps them and no
    // report-authored value reaches a class name. The disputed test is the one
    // the list row reads (report.view === 'disputed'), never a count.
    if (isChosen(report.id)) {
      badge.classList.add('map-pin--chosen');
    }
    if (report.view === 'disputed') {
      badge.classList.add('icon-badge--disputed');
    }

    // On this surface the state class goes on the badge element itself,
    // because there is no row ancestor — the same split main.css's own
    // comment documents for the age ramp, and precisely why the
    // stylesheet's hidden-badge rule carries both the compound and the
    // descendant selector form.
    PinalertVisibility.applyVisibilityClass(badge, report);

    // A finished report also takes its ring modifier (03.1 D-13), so the
    // stylesheet can draw it as a ring and never as a filled severity dot.
    var ring = finishedPinClass(report);
    if (ring !== '') {
      badge.classList.add(ring);
    }

    var glyph = document.createElement('span');
    glyph.className = Pinalert.iconClass(report.category);
    glyph.setAttribute('aria-hidden', 'true');
    badge.appendChild(glyph);

    return badge;
  }

  // finishedPinClass names the ring modifier of a finished pin from the same
  // display state the header word and the pin class read: a Resolved report
  // gets the solid ring and an Expired one the dashed ring. Any other state
  // answers the empty string and the pin stays a filled dot. Both names are
  // fixed strings, so no report-authored value reaches a class name.
  function finishedPinClass(report) {
    var state = PinalertVisibility.displayState(report);
    if (state === 'retracted') {
      return 'icon-badge--resolved';
    }
    if (state === 'expired') {
      return 'icon-badge--expired';
    }
    return '';
  }

  // closedLineText is the line a finished report shows in place of the fade
  // sentence (C44, C45), or the empty string for a report that is not
  // finished. A Resolved report reads the server's closed words and the time
  // ("Resolved by the poster, 2 days ago."); an Expired one reads "Expired 3
  // days ago.". The closed words are the server's own (closed_text); the
  // browser only joins them to the relative time of the server's history
  // time, and compares no date.
  //
  // Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check:
  // "that after situation is really confusing and doesn't make sense"): the
  // expired line no longer ends with the lifetime (", after 8 hrs"). The
  // server still sends history.lifetime_text (no API change); the page no
  // longer shows it.
  function closedLineText(report) {
    var history = report && report.history;
    if (!history || typeof history.at !== 'string') {
      return '';
    }
    var when = Pinalert.relativeTime(history.at);
    if (history.state === 'resolved') {
      var who = typeof history.closed_text === 'string' && history.closed_text !== '' ? history.closed_text : 'Resolved';
      return who + ', ' + when + '.';
    }
    if (history.state === 'expired') {
      return 'Expired ' + when + '.';
    }
    return '';
  }

  // buildPopupCard constructs the popup card once per marker, as DOM nodes
  // only (D-20, A21). The header is the pills row (severity label, state
  // label), then come the title, the meta lines (the round category badge
  // first), the trust block and the actions. The
  // card has no comments link (A11); its last row is Open report, with the
  // server's comment count (Phase 8 plan 07). The report text is the
  // title and reports have no edit path, so it is written once here. Every
  // other field is written by updatePopupCard, which this builder ends with.
  function buildPopupCard(report) {
    var el = document.createElement('div');
    el.className = 'popup-card';
    el.setAttribute('tabindex', '-1');

    var body = document.createElement('div');
    body.className = 'popup-card__body';

    var header = document.createElement('div');
    header.className = 'popup-card__header';
    var pills = document.createElement('div');
    pills.className = 'popup-card__pills';
    var severity = PinalertTrust.createSeverityLabel();
    var tag = PinalertVisibility.createVisibilityTag();
    pills.appendChild(severity);
    // Amended 2026-12-01 (owner, quick 261201-bfl): the state pill sits right
    // after the severity pill on the one pills row, which wraps only when it is
    // too narrow; it used to have a state line of its own. The space keeps the
    // two words apart for a screen reader and is not drawn between flex items.
    pills.appendChild(document.createTextNode(' '));
    pills.appendChild(tag);
    // Quick 261118-saj: the Being checked mark, after the severity and state
    // pills.
    var check = PinalertTrust.createCheckMark();
    pills.appendChild(check.el);
    // The Demo tag in the badge row of the popup and the detail sheet (plan
    // 05-13, D-02): every report on the Demo page is a pretend one.
    if (window.PinalertDemoPage === true) {
      var demoTag = document.createElement('span');
      demoTag.className = 'demo-tag';
      Pinalert.setText(demoTag, 'Demo');
      pills.appendChild(demoTag);
    }
    header.appendChild(pills);

    var titleEl = document.createElement('p');
    titleEl.className = 'popup-card__title';
    titleEl.id = 'pinalert-popup-title-' + (++popupTitleSeq);
    Pinalert.setText(titleEl, report.description);

    var meta = document.createElement('div');
    meta.className = 'popup-card__meta';
    // Amended 2026-12-01 (owner, quick 261201-bfl, "b"): the round category
    // badge, the same 32px and severity tint, starts the meta line in place of
    // the small glyph, beside its first line. It is hidden from a screen
    // reader: the meta words already name the category. updatePopupCard
    // writes its glyph on every refresh, and the tint comes from the popup's
    // severity class.
    var badge = document.createElement('span');
    badge.className = 'icon-badge icon-badge--sm';
    badge.setAttribute('aria-hidden', 'true');
    var glyph = document.createElement('span');
    glyph.setAttribute('aria-hidden', 'true');
    badge.appendChild(glyph);
    var metaLines = document.createElement('div');
    metaLines.className = 'popup-card__meta-lines';
    var metaLine = document.createElement('p');
    metaLine.className = 'popup-card__meta-line';
    var metaCount = buildMetaCount(report.id);
    // The Written line of a late report, directly under the category and time
    // line. It stays hidden until the report carries written_at (D-19).
    var writtenLine = document.createElement('p');
    writtenLine.className = 'popup-card__meta-line';
    writtenLine.hidden = true;
    var shelterLine = document.createElement('p');
    shelterLine.className = 'popup-card__meta-line';
    shelterLine.hidden = true;
    // The privacy line of a finished Rescue report (C19). It is hidden for
    // every other report and styled by trust.css as its own paragraph.
    var privacyLine = document.createElement('p');
    privacyLine.className = 'popup-card__privacy';
    privacyLine.hidden = true;
    metaLines.appendChild(metaLine);
    metaLines.appendChild(writtenLine);
    metaLines.appendChild(shelterLine);
    metaLines.appendChild(privacyLine);
    meta.appendChild(badge);
    meta.appendChild(metaLines);
    // The comment count at the right end of the category and time row
    // (owner, 2026-12-07: "we move the comments next to the 1.8 km away",
    // then "is this the best we can do"): its own button beside the facts,
    // not a part of them.
    if (metaCount) {
      meta.appendChild(metaCount.el);
    }

    // The popup holds the always showing trust card (A91, A92). It has no
    // reporter words, so the state label needs no line of its own and sits in
    // the pills row (quick 261201-bfl).
    var trust = PinalertTrust.createTrustCard();

    // The fade line sits under the card, above the vote buttons (A95).
    var fade = document.createElement('p');
    fade.className = 'popup-card__fade';
    fade.hidden = true;

    var actions = document.createElement('div');
    actions.className = 'popup-card__actions';
    var block = PinalertVotes.createVoteBlock(report.id);
    actions.appendChild(block.controls);
    // The too far sentence slot sits between the buttons and the error and is
    // owned by votes.js.
    actions.appendChild(block.note);
    actions.appendChild(block.error);
    // The report page (Phase 8 plan 05): the Share button joins the actions
    // group right after the vote block, and the history and the comments mount
    // are one node appended last in the body. A failed report-page.js load
    // leaves the card without the page rather than stopping the map after its
    // first pin (WR-W04). Amended 2026-11-27 (owner, quick 261127-03h): the
    // Demo page builds the page too, reading the history and the comments from
    // the visit's own Demo routes through the API base; report-page.js keeps
    // Share hidden there.
    // Amended 2026-11-28 (owner, quick 261128-0cw): Share sits in the page's
    // tools row with the Comments button, and the page tells this file when
    // its comments open or close (onCommentsChange).
    var reportKey = String(report.id);
    var page = window.PinalertReportPage ? PinalertReportPage.create(report, {
      onCommentsChange: function (open, mode, reason) {
        onCommentsChange(reportKey, open, mode, reason);
      },
      // The column starts closed on a narrow laptop window (quick 261130-nrw).
      columnStartsOpen: columnStartsOpen
    }) : null;
    if (page) {
      actions.appendChild(page.tools);
    }
    // The Mute control (Phase 3.2, D-11) comes first, then the Flag control, so
    // the two are rows with Mute just above Flag (plan 04-30; arrangeCard puts
    // both at the bottom of the report on a phone). It is hidden for
    // a reader who neither follows the report nor muted it. A failed mute.js
    // load leaves the card without it.
    // The Demo page draws neither Mute nor Flag, whatever scripts loaded: the
    // Demo has no routes for them (plan 05-10, 05-13).
    var muteControl = window.PinalertMute && !window.PinalertDemoPage ? PinalertMute.createMuteControl(report) : null;
    if (muteControl) {
      actions.appendChild(muteControl.el);
      actions.appendChild(muteControl.error);
    }
    // The Flag control sits outside the vote controls. Phase 3.1 moved it off
    // the list row into the opened report.
    // Amended 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag
    // there for these cards"): arrangeCard moves Flag and Stop updates into
    // the More menu at the left of the bubble's bottom row, and into the badge
    // row in the full report.
    // Amended 2026-12-07 (owner, quick
    // 261207-ne9: "maybe we can reduce the flag this report to smothing small.
    // instead giving it a whole line"): in the laptop bubble it is the small
    // symbol in the bottom row, between the Comments symbol and Open report.
    // A failed flag.js load leaves the card without it rather than stopping
    // the map after its first pin (WR-W04).
    var flagControl = window.PinalertFlag && !window.PinalertDemoPage ? PinalertFlag.createFlagControl(report) : null;

    // More and its menu come first (quick 261207-t68): report-page.css puts
    // More at the top right of the bubble, beside the close button.
    var more = muteControl || flagControl ? buildMoreMenu() : null;
    if (more) {
      body.appendChild(more.button);
      body.appendChild(more.menu);
    }
    body.appendChild(header);
    body.appendChild(titleEl);
    body.appendChild(meta);
    body.appendChild(trust.el);
    // The laptop bubble's bottom row (Phase 8 plan 07, D-18 A; quick
    // 261207-ne9, 261207-t68; amended 2026-12-07, owner: "At the end of the
    // day, they're both opening the same thing"): the one Open full report
    // button with the server's comment count. It comes before the page node,
    // which stays the last child (research Pitfall 5b), and the whole row is
    // hidden in the detail pane. Only a card with a page has it, so a failed
    // report-page.js load gets none. The Demo page has it since quick
    // 261127-03h.
    var endRow = document.createElement('div');
    endRow.className = 'popup-card__end-row';
    var openReport = page ? buildOpenReportRow(report.id) : null;
    if (flagControl) {
      endRow.appendChild(flagControl.el);
    }
    if (openReport) {
      endRow.appendChild(openReport.el);
    }
    // Amended 2026-12-07 (owner: "the comment and like open the full report
    // thing is like just a random line", "make it a little bit more
    // specific"): the row is the last part of the card, two buttons under
    // Mark resolved; arrangeCard puts the fade line under the time line.
    body.appendChild(fade);
    body.appendChild(actions);
    body.appendChild(endRow);
    if (page) {
      body.appendChild(page.el);
    }
    el.appendChild(body);

    var card = {
      el: el,
      body: body,
      header: header,
      glyph: glyph,
      severity: severity,
      check: check,
      tag: tag,
      title: titleEl,
      metaLine: metaLine,
      metaCount: metaCount,
      writtenLine: writtenLine,
      shelterLine: shelterLine,
      privacy: privacyLine,
      trust: trust,
      fade: fade,
      votes: block,
      pills: pills,
      mute: muteControl,
      actions: actions,
      flag: flagControl,
      page: page,
      endRow: endRow,
      openRow: openReport ? openReport.el : null,
      moreButton: more ? more.button : null,
      moreMenu: more ? more.menu : null,
      approximate: false,
      observer: null,
      frame: 0
    };
    updatePopupCard(card, report);
    return card;
  }

  // updatePopupCard refreshes the card on every poll by writing text, classes
  // and attributes on the nodes buildPopupCard made. It builds nothing and
  // never touches focus, the trust panel's open state or the vote controls'
  // own state, which is what lets a poll leave an open popup alone (A19).
  function updatePopupCard(card, report) {
    card.glyph.className = Pinalert.iconClass(report.category);

    PinalertTrust.updateSeverityLabel(card.severity, report);
    PinalertTrust.updateCheckMark(card.check, report);
    PinalertVisibility.updateVisibilityTag(card.tag, report);
    // Amended 2026-12-01 (owner, quick 261201-bfl, review): the header says
    // whether the state pill shows, so the full report gives the reporter its
    // own width then and the longer pills row wraps under it rather than
    // clipping the @username (trust.css).
    card.header.classList.toggle('popup-card__header--state', !card.tag.hasAttribute('hidden'));

    // A finished Rescue report arrives approximate with a blank description,
    // so its title is the fixed Rescue needed words (C17). Any other report
    // shows its own text. The node is written only when the words change, so
    // a poll never replaces the text under a reader's selection.
    var approximate = report.approximate === true;
    card.approximate = approximate;
    var titleText = approximate ? FINISHED_RESCUE_TITLE : report.description;
    if (card.title.textContent !== titleText) {
      Pinalert.setText(card.title, titleText);
    }

    // Category, relative time and the distance sentence of the store: the
    // reader's own distance, a distance from a searched place or an
    // approximate one, and nothing around the default centre. No severity
    // word: the label above says it (A24, A94, C20, C21).
    var categoryLabel = Pinalert.categoryLabel(report.category);
    var away = Pinalert.distanceText(report);
    var meta = categoryLabel + ' \u00b7 ' + Pinalert.relativeTime(report.created_at);
    if (away) {
      meta += ' \u00b7 ' + away;
    }
    Pinalert.setText(card.metaLine, meta);
    var written = Pinalert.writtenLine(report);
    Pinalert.setText(card.writtenLine, written);
    card.writtenLine.hidden = !written;

    // The line under the card has two voices in one slot. A finished report
    // shows its closed line (C44, C45) and never the fade sentence, because a
    // Resolved report may still have time left on its clock. A live report
    // shows the fade line, computed from its own end time in the shared
    // formatter and refreshed on every store update, like the relative time
    // above. An empty line stays hidden (A95).
    var closedText = closedLineText(report);
    var fadeText = closedText !== '' ? closedText : Pinalert.formatFade(report);
    Pinalert.setText(card.fade, fadeText);
    card.fade.hidden = !fadeText;
    card.fade.classList.toggle('popup-card__fade--closed', closedText !== '');

    // A shelter adds a second line, and so does an approximate report, whose
    // second line is the fixed Approximate location label (C18) in the same
    // slot. The shared formatter returns an empty string for any other
    // category, and an empty line stays hidden (RR-6). The privacy line sits
    // under it and shows for an approximate report only (C19).
    var shelter = approximate ? APPROX_LABEL : Pinalert.formatShelterLine(report);
    Pinalert.setText(card.shelterLine, shelter || '');
    card.shelterLine.hidden = !shelter;
    Pinalert.setText(card.privacy, approximate ? PRIVACY_LINE : '');
    card.privacy.hidden = !approximate;

    PinalertTrust.updateTrustCard(card.trust, report.trust);
    // The reporter's disc, name and @username as the card's top line, a link to
    // their profile, removed when a later read no longer sends the path (quick
    // 261201-juk, owner 2026-12-01; was the See this reporter row of plan 09-09).
    // The trust data says whether the line shows the Reliable tag (review fix).
    PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name, report.trust);
    PinalertVotes.updateVoteBlock(card.votes, report);
    if (card.mute && window.PinalertMute) {
      PinalertMute.updateMuteControl(card.mute, report);
    }
    if (card.flag && window.PinalertFlag) {
      PinalertFlag.updateFlagControl(card.flag, report);
    }
    syncMoreButton(card);
    // Last, so the page reads the same report the rest of the card now shows.
    // It writes into its own nodes and never rebuilds, moves focus or touches
    // the comments mount point.
    // The comment count at the end of the category and time line, from the
    // server's comment_count only.
    writeCommentCount(card, report);
    if (card.page) {
      card.page.update(report);
    }
  }

  // observePopupCard repositions an open popup when its card changes height,
  // for example when the resolve confirmation opens (A32). Browsers without
  // ResizeObserver keep the last position.
  function observePopupCard(marker, card) {
    if (typeof ResizeObserver !== 'function') {
      return;
    }
    card.observer = new ResizeObserver(function () {
      if (card.frame) {
        return;
      }
      card.frame = window.requestAnimationFrame(function () {
        card.frame = 0;
        relayoutOpenPopup(marker, card);
      });
    });
    card.observer.observe(card.el);
  }

  // relayoutOpenPopup moves the open popup to where it already is, which
  // makes Leaflet recompute its position and re-run the keep in view pan. It
  // never calls the popup content refresh, because that re-appends the card
  // and drops keyboard focus (A32).
  function relayoutOpenPopup(marker, card) {
    var popup = marker.getPopup();
    if (!popup || !popup.isOpen()) {
      return;
    }
    popup.setLatLng(popup.getLatLng());
    panPopupIntoView(popup);
  }

  // onPopupOpen is the one popupopen handler. It moves Leaflet's close anchor
  // in front of the card, so the close button is the first element a keyboard
  // or screen reader user meets in the popup (A20). Leaflet builds the anchor
  // once per popup and appends it last, so the move happens on the first open
  // and later opens find it already first. Moving the node keeps Leaflet's own
  // click listener. It then names the popup as a non modal dialog, marks the
  // popup and its pin for the Escape handler in trust.js, records who opened
  // it and puts focus on the card when the map pane is shown (A23, A74).
  function onPopupOpen(evt) {
    var container = evt.popup.getElement();
    if (!container) {
      return;
    }
    var close = container.querySelector('.leaflet-popup-close-button');
    if (close && close !== container.firstChild) {
      container.insertBefore(close, container.firstChild);
    }
    // On a phone the anchor is Back in the report view's top row, beside the
    // heading Report (plan 39). The laptop popup keeps Leaflet's own name.
    if (close) {
      close.setAttribute('aria-label', phoneDetail() ? BACK_LABEL : CLOSE_LABEL);
    }
    // A GDACS card belongs to no report: it takes the open path of its own below
    // (plan 05-22), which sets the same marks and puts focus the same way. Its
    // heading, where focus lands on a phone, says Hazard, never Report, so it is
    // never announced as a crowd report (Phase 5 review fix WR-B03).
    if (isOfficialPopup(evt.popup)) {
      ensureReportHeading(container, close, OFFICIAL_TITLE);
      openOfficialPopup(evt.popup, container);
      return;
    }
    ensureReportHeading(container, close, REPORT_TITLE);

    var popup = evt.popup;
    activePopup = popup;
    var id = reportIdForPopup(popup);
    popupOpener = { id: id, kind: listOpenerId !== null && listOpenerId === id ? 'list' : 'marker' };
    listOpenerId = null;
    // An open right after a close in the laptop panel is a switch: the panel stays.
    panelNoteOpen(container);
    // In the laptop panel the anchor is Back to the list; the phone's stays Back.
    if (close && panelOpen && !phoneDetail()) {
      close.setAttribute('aria-label', BACK_TO_LIST_LABEL);
    }
    // The report page starts its history read. It touches no focus, address or
    // history entry. Its comments host goes in the popup container as its
    // last child, beside the scrolling wrapper and never inside it, so a fixed
    // column or sheet is never clipped (real iPhone Safari clips fixed
    // children of a scroller). It moves only by appendChild and is never
    // rebuilt (quick 261128-0cw).
    if (id !== null && cards[id] && cards[id].page) {
      var commentsHost = cards[id].page.commentsHost;
      if (commentsHost && container.lastChild !== commentsHost) {
        container.appendChild(commentsHost);
      }
      cards[id].page.open();
      if (pendingComment && pendingComment.report === String(id)) {
        useCommentLink(String(id));
      }
      if (pendingFull === String(id)) {
        useFullLink(String(id));
      }
      if (panelOpen) {
        writeFullAddress(true);
      }
    }

    container.setAttribute('role', 'dialog');
    container.setAttribute('aria-modal', 'false');
    container.setAttribute('data-popup-open', 'true');
    document.documentElement.setAttribute('data-popup-open', 'true');
    var title = container.querySelector('.popup-card__title');
    if (title && title.id) {
      container.setAttribute('aria-labelledby', title.id);
    }
    var pin = id !== null && markers[id] ? markers[id].getElement() : null;
    if (pin) {
      pin.setAttribute('data-popup-open', 'true');
    }

    var card = popupCardOf(popup);
    openedWhileHidden = !card || card.offsetParent === null;
    // The address and, on a phone, the map view to come back to (plan 39).
    // It runs before the strip centring below moves the map.
    // The host switch of the laptop panel (enterPanel) is not a new open: the
    // address already names this report.
    if (!hostSwitching) {
      noteReportOpened(id);
    }
    if (panelOpen && !phoneDetail()) {
      holdPanelPosition(container);
    }
    refreshPanPadding();
    applyPanPadding(popup);
    panPopupIntoView(popup);
    toolsTried = { popup: popup, count: 0 };
    keepCardClearOfTools(popup);
    // The laptop card takes focus as before. On a phone focus goes to the
    // heading of the report view, Report, in the top row (plan 39).
    if (!openedWhileHidden && !phoneDetail()) {
      card.focus({ preventScroll: true });
    }
    if (phoneDetail()) {
      // A list row flies the map to the pin again right after this open
      // (feed.js activateRow), which left the pin at the bottom edge of the
      // strip, under the report. The centring therefore runs one turn later:
      // its setView stops that fly (plan 39).
      window.setTimeout(function () {
        if (activePopup === popup) {
          centerPinInStrip(popup, container);
        }
      }, 0);
      focusReportHeading(container);
    }
  }

  // centerPinInStrip puts the open report's pin in the middle of the short map
  // strip that shows above the sheet on a phone. The strip height is read from
  // where the sheet starts, not assumed. setView stops a running fly, and the
  // offset then moves the pin from the middle of the whole map to the middle
  // of the strip. It runs at once, with no animation.
  function centerPinInStrip(popup, popupEl) {
    if (!map || !popup) {
      return;
    }
    var strip = popupEl.getBoundingClientRect().top - map.getContainer().getBoundingClientRect().top;
    if (!(strip > 0)) {
      return;
    }
    // A live pin is shown at street level at least. An approximate one is
    // shown at the ceiling exactly, the same level the fly from a list row
    // ends at, so the strip does not imply a street level spot for a blurred
    // point and a phone matches a laptop (T-31-58). This call stops a running
    // fly, whose zoom has not yet left its start, so it must set the level
    // itself and not read the map's current one.
    var id = reportIdForPopup(popup);
    var approximate = id !== null && cards[id] && cards[id].approximate === true;
    var zoom = approximate ? MAX_APPROX_ZOOM : Math.max(map.getZoom(), 16);
    map.setView(popup.getLatLng(), zoom, { animate: false });
    map.panBy([0, Math.round(map.getSize().y / 2 - strip / 2)], { animate: false });
  }

  // reportIdForPopup returns the id of the marker that owns this popup, or
  // null.
  function reportIdForPopup(popup) {
    var ids = Object.keys(markers);
    for (var i = 0; i < ids.length; i++) {
      if (markers[ids[i]].getPopup() === popup) {
        return ids[i];
      }
    }
    return null;
  }

  // markerForElement returns the marker of a list row or a Past card (found
  // by its report id as a key, never through a selector built from report
  // data), or the marker whose pin element is el, or null.
  function markerForElement(el) {
    if (el && typeof el.closest === 'function') {
      var opener = el.closest('.report-row[data-report-id], .past-card[data-report-id]');
      if (opener && opener.dataset.reportId && markers[opener.dataset.reportId]) {
        return markers[opener.dataset.reportId];
      }
    }
    var ids = Object.keys(markers);
    for (var i = 0; i < ids.length; i++) {
      if (markers[ids[i]].getElement() === el) {
        return markers[ids[i]];
      }
    }
    return null;
  }

  // popupCardOf returns the card element inside an open popup, or null.
  function popupCardOf(popup) {
    var el = popup ? popup.getElement() : null;
    return el ? el.querySelector('.popup-card') : null;
  }

  // pinName is the accessible name of a pin: the category, the severity word,
  // the relative time and, when one shows, the state word (A45). Pins stay
  // colour only to the eye (owner decision Q5). Every part comes from a fixed
  // table or the shared time formatter.
  function pinName(report) {
    var parts = [Pinalert.categoryLabel(report.category)];
    if (Object.prototype.hasOwnProperty.call(Pinalert.SEVERITY_WORDS, report.severity)) {
      parts.push(Pinalert.SEVERITY_WORDS[report.severity]);
    }
    parts.push(Pinalert.relativeTime(report.created_at));
    var state = PinalertVisibility.stateWord(report);
    if (typeof state === 'string' && state !== '') {
      parts.push(state);
    }
    // A finished Rescue pin sits at a blurred point, and the name says so
    // (D-23).
    if (report.approximate === true) {
      parts.push('approximate location');
    }
    // On the Demo page every pin name starts with Demo (plan 05-13, UI-SPEC 4b).
    return (window.PinalertDemoPage === true ? 'Demo. ' : '') + parts.join(', ');
  }

  // applyPinName writes the name as an attribute, never as markup.
  function applyPinName(marker, report) {
    var el = marker.getElement();
    if (el) {
      el.setAttribute('aria-label', pinName(report));
    }
  }

  // onMapFocusIn keeps popupFocusInside true while focus is in the open popup.
  function onMapFocusIn(evt) {
    var el = activePopup ? activePopup.getElement() : null;
    popupFocusInside = !!(el && el.contains(evt.target));
  }

  // onMapFocusOut clears the flag only when focus moves to a node outside the
  // popup. A null target leaves it alone, because some browsers fire focusout
  // with no target when Leaflet removes a focused container at once.
  function onMapFocusOut(evt) {
    var el = activePopup ? activePopup.getElement() : null;
    if (el && evt.relatedTarget && !el.contains(evt.relatedTarget)) {
      popupFocusInside = false;
    }
  }

  // onMapPointerDown records whether a press landed on the popup close button
  // while focus was inside the popup. The press comes before the browser moves
  // focus, so popupFocusInside is still true here. Every press sets the answer
  // again.
  function onMapPointerDown(evt) {
    var target = evt.target;
    closePressHadFocus = !!(popupFocusInside && target && target.closest && target.closest('.leaflet-popup-close-button'));
  }

  // onMapKeydown adds Space to what Enter already does on the map (A49):
  // Space opens a focused pin and presses the popup close button. Enter stays
  // Leaflet's own.
  function onMapKeydown(evt) {
    if (evt.key !== ' ' && evt.key !== 'Spacebar') {
      return;
    }
    var target = evt.target;
    if (!target || !target.classList) {
      return;
    }
    if (target.classList.contains('leaflet-popup-close-button')) {
      evt.preventDefault();
      map.closePopup();
      return;
    }
    if (target.classList.contains('leaflet-marker-icon')) {
      var marker = markerForElement(target);
      if (marker) {
        evt.preventDefault();
        marker.openPopup();
      }
    }
  }

  // onPopupClose clears the marks and returns focus to the opener when focus
  // was in the popup and has not gone elsewhere (A74). The popup's trust card
  // is always showing, so there is no panel to collapse.
  // Focus on the map container counts as lost only after a close button press,
  // because that is where WebKit puts it on a mouse press.
  function onPopupClose(evt) {
    // The report detail is closed: the phone list sheet that dropped to short
    // beneath it returns to the position it had (D-17, orchestrator decision 8).
    // It does nothing on a laptop or when the sheet was not moved for this report.
    if (window.PinalertSheet && typeof window.PinalertSheet.restore === 'function') {
      window.PinalertSheet.restore();
    }
    if (isOfficialPopup(evt.popup)) {
      closeOfficialPopup(evt.popup);
      return;
    }
    var popup = evt.popup;
    var el = popup.getElement();
    var id = reportIdForPopup(popup);
    // The report page stops its history polling. It touches no focus, address
    // or history entry.
    if (id !== null && cards[id] && cards[id].page) {
      cards[id].page.close();
    }
    closeMoreMenu(false);
    var pressedClose = closePressHadFocus;
    var hadFocus = popupFocusInside || pressedClose;
    // The host switch of the laptop panel is not a close the reader made, so no
    // focus goes back to the opener for it.
    if (hostSwitching) {
      hadFocus = false;
    }
    var opener = popupOpener;
    closePressHadFocus = false;
    // A close in the laptop panel is settled a turn later (a pin tap is a
    // switch and keeps the panel); the host switch of enterPanel is no close.
    releasePanelPosition();
    panelNoteClose(opener, el);

    document.documentElement.removeAttribute('data-popup-open');
    if (el) {
      el.removeAttribute('data-popup-open');
    }
    var pin = id !== null && markers[id] ? markers[id].getElement() : null;
    if (pin) {
      pin.removeAttribute('data-popup-open');
    }

    popupFocusInside = false;
    popupOpener = null;
    openedWhileHidden = false;
    if (activePopup === popup) {
      activePopup = null;
    }

    var active = document.activeElement;
    var lost = !active || active === document.body || !!(el && el.contains(active)) ||
      (pressedClose && active === map.getContainer());
    if (hadFocus && lost && !removingPopup) {
      returnFocusToOpener(opener);
    }

    // Every close of the linked popup ends the link but the one a resize
    // makes, which the reader did not ask for and which leaves the report in
    // the set. A redraw that keeps the report updates its marker in place
    // and never closes its popup, so a redraw closes it only by removing the
    // pin: the report has left the tab or the chip the reader is on (a
    // resolve from Active, a take back off Past, a fade). Keeping the link
    // then would send report=ID on every poll and could bring the pin back
    // with no popup.
    if (!hostSwitching) {
      if (id !== null && String(id) === openedFocusId && !resizeClosing) {
        endLinkOnClose();
      }
    }

    // The report's address ends, or moves to the next report when one opens in
    // the same turn (plan 39).
    if (!hostSwitching) {
      noteReportClosed();
    }

    // The reader closed a held card: the hold ends. The host switch of the
    // laptop panel keeps it.
    if (!hostSwitching && id !== null && heldIds[id]) {
      endHoldOnClose(id);
    }
  }

  // endHoldOnClose ends the hold of a card the reader closed (see heldIds). The
  // redraw that takes the closed report off the map runs after Leaflet has
  // finished the close, as endLinkOnClose does, because removing a marker
  // inside its own popup close would remove that popup a second time.
  function endHoldOnClose(id) {
    delete heldIds[id];
    window.setTimeout(redrawAfterLinkEnded, 0);
  }

  // holdReport keeps the open card of one report on the map after the report
  // left the list (see heldIds). It holds only a report whose card is open and
  // answers whether it did.
  function holdReport(id) {
    var key = id === null || id === undefined ? '' : String(id);
    if (!REPORT_ID_TEXT.test(key) || !markers[key] || !markers[key].isPopupOpen()) {
      return false;
    }
    heldIds[key] = true;
    return true;
  }

  // endLinkOnClose ends a report link when its popup closes (CR-01): the
  // store stops asking for the report and forgets its focus object. The pin
  // only the link put on the map goes at a redraw run after Leaflet has
  // finished the close, because removing a marker inside its own popup close
  // would remove that popup a second time. When a redraw made the close, the
  // pin is already gone and the later redraw changes nothing. The focus
  // return of onPopupClose above stays synchronous; the redraw only catches a
  // focus the removed pin was holding. The once per link mark is cleared
  // too: the one way the same id is linked again is the toast Undo of a mark
  // that moved the linked report off the map, and its popup opens again then.
  function endLinkOnClose() {
    openedFocusId = null;
    Pinalert.dropFocus();
    window.setTimeout(redrawAfterLinkEnded, 0);
  }

  // redrawAfterLinkEnded draws the pins again once a report link has ended,
  // which takes off the pin the link alone kept. When the pin it takes off
  // held focus (the close above hands focus back to the pin), focus goes to
  // the map, never to the page body.
  function redrawAfterLinkEnded() {
    var before = document.activeElement;
    render(Pinalert.state);
    if (map && before && before !== document.body && !before.isConnected) {
      map.getContainer().focus({ preventScroll: true });
    }
  }

  // returnFocusToOpener sends focus back to the list row that opened the
  // popup when that row is connected and displayed, else to the pin (A74). The
  // row is found by comparing its data attribute, never by a selector built
  // from report data. When neither takes focus, as while another set loads
  // and its loading mark hides the rows and the pins, focus goes to the map,
  // never to the page body.
  function returnFocusToOpener(opener) {
    if (!opener) {
      return;
    }
    if (opener.kind === 'list') {
      var rows = document.querySelectorAll('.report-row, .past-card');
      for (var i = 0; i < rows.length; i++) {
        if (rows[i].dataset.reportId === String(opener.id) && rows[i].isConnected && rows[i].offsetParent !== null) {
          rows[i].focus();
          if (document.activeElement === rows[i]) {
            return;
          }
          break;
        }
      }
    }
    var marker = opener.id !== null ? markers[opener.id] : null;
    var pin = marker ? marker.getElement() : null;
    if (pin) {
      pin.focus({ preventScroll: true });
      if (document.activeElement === pin) {
        return;
      }
    }
    if (map) {
      map.getContainer().focus({ preventScroll: true });
    }
  }

  // popupHoldsFocus is true only when focus is inside this popup right now and
  // on a control that still takes part in layout. A focus already lost before
  // the refetch, such as the hidden Mark resolved button, is not claimed here,
  // so the Mark resolved focus path keeps sending it to the map (A52).
  function popupHoldsFocus(popup) {
    var el = popup ? popup.getElement() : null;
    if (!popupFocusInside || !el || !el.contains(document.activeElement)) {
      return false;
    }
    return document.activeElement.getClientRects().length > 0;
  }

  // takeRemovedPopupFocus says whether a poll just removed the popup that held
  // focus, and clears the answer so it is read once (A67).
  function takeRemovedPopupFocus() {
    var had = removedPopupFocus;
    removedPopupFocus = false;
    return had;
  }

  // onMapResize recomputes the autopan paddings, applies them to every bound
  // popup so one first opened after a breakpoint change pans with current
  // values, and re-measures the open popup, but never while focus is inside it
  // (A59, A68). Leaflet fires the resize event from its size check, which the
  // window resize event and a phone rotation both reach.
  function onMapResize() {
    refreshPanPadding();
    // A resize that crosses 900px closes the open popup through the existing
    // close path, which returns focus to the opener, so the next open lands in
    // the right pane. A resize that does not cross it does nothing new.
    var narrow = phoneDetail();
    var crossed = narrow !== lastNarrow;
    lastNarrow = narrow;
    if (crossed && activePopup) {
      resizeClosing = true;
      map.closePopup();
      resizeClosing = false;
    }
    var ids = Object.keys(markers);
    for (var i = 0; i < ids.length; i++) {
      applyPanPadding(markers[ids[i]].getPopup());
      applyPopupPlacement(markers[ids[i]].getPopup(), cards[ids[i]]);
    }
    var el = activePopup ? activePopup.getElement() : null;
    if (el && !el.contains(document.activeElement)) {
      activePopup.update();
      var card = popupCardOf(activePopup);
      if (card && card.offsetParent !== null) {
        openedWhileHidden = false;
      }
    }
  }

  // onMapMoveEnd stands in for the keep in view pan that Leaflet skips when
  // autopan is off under reduced motion (A68).
  function onMapMoveEnd() {
    if (activePopup) {
      panPopupIntoView(activePopup);
      keepCardClearOfTools(activePopup);
    }
  }

  // keepCardClearOfTools moves the map at once when the open card's top edge
  // sits above the top reserve, which is never less than the bottom of the
  // tools layer (the place search and the chips) plus one small space, so the
  // close button is never under the Search button (browser finding F-P4-7).
  // Leaflet's own autopan runs inside the open, ahead of popupopen, and a list
  // row press flies the map while that pan runs, so the card could settle
  // under the tools row with no correction. This runs after every open and
  // every move, at any motion setting. It refreshes the paddings first, so
  // Leaflet's keep in view pan reads the same numbers, and it only ever moves
  // the card down. The phone sheet is fixed in the detail pane and is left
  // alone, as is a map the reader is still dragging. The map's bounds can undo
  // a pan (the whole world shown at a low zoom), so at most TOOLS_TRIES
  // corrections run in a row before the card is seen clear again or another
  // popup opens, and the two can never pan back and forth for ever. The
  // moveend of its own pan is skipped (clearingTools), so only a later, separate
  // move can clear the count.
  function keepCardClearOfTools(popup) {
    if (clearingTools || !map || !popup || !popup.isOpen() || phoneDetail() || panelOpen) {
      return;
    }
    if (map.dragging && map.dragging.moving()) {
      return;
    }
    refreshPanPadding();
    applyPanPadding(popup);
    var el = popup.getElement();
    if (!el) {
      return;
    }
    var box = map.getContainer().getBoundingClientRect();
    var rect = el.getBoundingClientRect();
    if (box.height === 0 || rect.height === 0) {
      return;
    }
    if (toolsTried.popup !== popup) {
      toolsTried = { popup: popup, count: 0 };
    }
    var dy = Math.round(rect.top - box.top - panPad.topLeft[1]);
    if (dy >= 0) {
      toolsTried.count = 0;
      return;
    }
    if (toolsTried.count >= TOOLS_TRIES) {
      return;
    }
    toolsTried.count += 1;
    clearingTools = true;
    try {
      map.panBy([0, dy], { animate: false });
    } finally {
      clearingTools = false;
    }
  }

  // panPopupIntoView moves the map at once, with no animation, so the open
  // card sits inside the padded view (A68). It acts only under reduced motion,
  // when Leaflet's own autopan is off. The offset is clamped per axis with the
  // top left edge winning, as Leaflet does, so a card larger than the padded
  // view settles with its top left inside and two calls in a row can never
  // pan back and forth.
  function panPopupIntoView(popup) {
    if (!reducedMotion || !map || !popup || !popup.isOpen()) {
      return;
    }
    // On a phone the detail is a fixed sheet, so there is nothing to pan into
    // view.
    if (phoneDetail()) {
      return;
    }
    // The laptop panel is fixed too.
    if (panelOpen) {
      return;
    }
    if (map.dragging && map.dragging.moving()) {
      return;
    }
    var el = popup.getElement();
    if (!el) {
      return;
    }
    var box = map.getContainer().getBoundingClientRect();
    var rect = el.getBoundingClientRect();
    if (box.width === 0 || box.height === 0 || rect.width === 0 || rect.height === 0) {
      return;
    }
    var left = rect.left - box.left;
    var right = rect.right - box.left;
    var top = rect.top - box.top;
    var bottom = rect.bottom - box.top;
    var padL = panPad.topLeft[0];
    var padT = panPad.topLeft[1];
    var padR = panPad.bottomRight[0];
    var padB = panPad.bottomRight[1];
    var dx = 0;
    var dy = 0;
    if (right > box.width - padR) {
      dx = right - (box.width - padR);
    }
    if (left - dx < padL) {
      dx = left - padL;
    }
    if (bottom > box.height - padB) {
      dy = bottom - (box.height - padB);
    }
    if (top - dy < padT) {
      dy = top - padT;
    }
    dx = Math.round(dx);
    dy = Math.round(dy);
    if (dx !== 0 || dy !== 0) {
      map.panBy([dx, dy], { animate: false });
    }
  }

  // focusOpenPopup lands focus on the open card when its pane is shown and
  // says whether it did (A51). A popup opened while its pane was hidden was
  // measured empty, so it is re-measured here, unless focus is already inside
  // it (A59).
  function focusOpenPopup() {
    var card = popupCardOf(activePopup);
    if (!card || card.offsetParent === null) {
      return false;
    }
    if (openedWhileHidden && !activePopup.getElement().contains(document.activeElement)) {
      activePopup.update();
      openedWhileHidden = false;
    }
    card.focus({ preventScroll: true });
    return true;
  }

  // popupStateClasses returns the space joined triple of state classes this
  // report's popup container must carry: severity, age and visibility, in
  // that order. All three are already validated against fixed allowlists by
  // their own modules (Pinalert.severityClass, PinalertTrust.fadeStage,
  // PinalertVisibility.displayState, which also answers Expired for a
  // finished report, the same word the pin and the header show), so no report-authored value ever
  // reaches this class name, the same discipline buildBadgeElement is
  // already under. The age class is included for parity with the feed
  // row's own class list even though no age rule touches --severity-tint,
  // so carrying it cannot introduce a fade-with-age behaviour on the popup
  // tint, and nothing inside .map-popup consumes --severity-current or
  // --badge-glyph-fg today either.
  function popupStateClasses(report) {
    return Pinalert.severityClass(report) + ' age-' + PinalertTrust.fadeStage(report) +
      ' vis-' + PinalertVisibility.displayState(report);
  }

  // syncPopupState keeps a marker's popup container carrying the current
  // state classes, without ever rebinding or unbinding the popup itself.
  // render()'s own comment states that dropping an open popup a reader is
  // looking at is exactly the failure its reconcile-by-id loop exists to
  // prevent, and unbinding to pass a fresh className would do exactly that
  // on every 30 second poll. Returns early when the marker carries no
  // popup yet.
  //
  // Two things happen here, and both are needed, not either alone. First,
  // it writes the className option directly onto the popup instance. This
  // is the only path that works for a popup that has never been opened:
  // Leaflet reads options.className exactly once, inside its own layout
  // step on first open, and never again, so a popup opened for the first
  // time after this call still paints with the right classes even though
  // the container does not exist yet. Second, it reads the popup's already
  // built container element, Leaflet's own documented accessor for it, and
  // if one exists (the popup has been opened at least once), it swaps the
  // three prefixed classes on that live element in place: the sev- and
  // age- prefixes through this file's own replacePrefixedClass, and the
  // vis- prefix through PinalertVisibility's own class helper, so visibility
  // state stays owned by the module that validates it. Swapping by prefix
  // rather than replacing the whole class list is what makes this safe on
  // an element Leaflet also owns: it leaves leaflet-popup,
  // leaflet-zoom-animated, leaflet-interactive and any other Leaflet class
  // completely untouched.
  function syncPopupState(marker, report) {
    var popup = marker.getPopup();
    if (!popup) {
      return;
    }

    popup.options.className = popupStateClasses(report);

    var el = popup.getElement();
    if (!el) {
      return;
    }
    replacePrefixedClass(el, 'sev-', Pinalert.severityClass(report));
    replacePrefixedClass(el, 'age-', 'age-' + PinalertTrust.fadeStage(report));
    PinalertVisibility.applyVisibilityClass(el, report);
  }

  function upsertMarker(report) {
    var icon = L.divIcon({
      html: buildBadgeElement(report),
      className: '',
      iconSize: [44, 44],
      popupAnchor: [0, -22]
    });

    var existing = markers[report.id];
    if (existing) {
      var at = existing.getLatLng();
      if (at.lat !== report.latitude || at.lng !== report.longitude) {
        existing.setLatLng([report.latitude, report.longitude]);
      }
      existing.setIcon(icon);
      applyPinName(existing, report);
      updatePopupCard(cards[report.id], report);
      syncPopupState(existing, report);
      return;
    }

    var marker = L.marker([report.latitude, report.longitude], {
      icon: icon,
      zIndexOffset: isChosen(report.id) ? CHOSEN_Z_OFFSET : 0
    }).addTo(map);
    applyPinName(marker, report);
    var card = buildPopupCard(report);
    cards[report.id] = card;
    // Amended 2026-12-07 (owner, the bubble being cut off at the bottom on a
    // laptop: "make it wider"): the report bubble is 400px, so a two line
    // title and the trust lines unwrap and the card is shorter. The GDACS
    // card keeps 340.
    marker.bindPopup(card.el, { className: popupStateClasses(report), minWidth: 400, maxWidth: 400, keepInView: true, autoPan: !reducedMotion, autoPanPaddingTopLeft: panPad.topLeft, autoPanPaddingBottomRight: panPad.bottomRight });
    applyPopupPlacement(marker.getPopup(), card);
    marker.on('click', function () {
      Pinalert.select(report.id, 'map');
    });
    observePopupCard(marker, card);
    markers[report.id] = marker;
  }

  // updateMapLabel writes the one line label at the bottom left of the map
  // (C41, D-13). It names the set only while Show Disputed is chosen, so a
  // reader who sees only pins that are in dispute knows which set the map
  // shows. The words are fixed strings written through the text sink, and the
  // label is hidden and emptied otherwise. It reads only the store's choice.
  function updateMapLabel(state) {
    var labelEl = document.getElementById('map-label');
    if (!labelEl) {
      return;
    }
    var words = '';
    if (state.view === 'disputed') {
      words = 'Showing disputed reports';
    }
    Pinalert.setText(labelEl, words);
    labelEl.hidden = words === '';
  }

  // render reconciles markers by report id rather than clearing and
  // rebuilding the layer on every poll, which would drop an open popup
  // every 30 seconds.
  function render(state) {
    if (!map) {
      return;
    }
    removedPopupFocus = false;
    updateMapLabel(state);

    // The pins are the list's reports under the Show choice (the same set the
    // rows draw, one call for both) plus, when a report link asked for one
    // outside the list, that one report under the Show choice and chip that
    // fit it (D-11, D-13). A copy is made so the store's own array is never
    // changed.
    var shown = Pinalert.visibleReports();
    var linked = focusPinReport(state);
    if (linked !== null) {
      shown = shown.concat([linked]);
    }

    var seenIds = {};
    for (var i = 0; i < shown.length; i++) {
      var report = shown[i];
      seenIds[report.id] = true;
      upsertMarker(report);
    }

    var existingIds = Object.keys(markers);
    for (var j = 0; j < existingIds.length; j++) {
      var id = existingIds[j];
      if (!seenIds[id]) {
        // A held card stays while it is open (see heldIds); a hold whose card
        // is no longer open ends here.
        if (heldIds[id] && markers[id].isPopupOpen()) {
          continue;
        }
        delete heldIds[id];
        if (markers[id].isPopupOpen()) {
          removedPopupFocus = popupHoldsFocus(markers[id].getPopup());
        }
        removingPopup = true;
        map.removeLayer(markers[id]);
        removingPopup = false;
        delete markers[id];
        if (cards[id]) {
          if (cards[id].frame) {
            window.cancelAnimationFrame(cards[id].frame);
          }
          if (cards[id].observer) {
            cards[id].observer.disconnect();
          }
          if (cards[id].page) {
            cards[id].page.close();
          }
          delete cards[id];
        }
      }
    }

    openFocusOnce(state);
    noteFocusAnswer(state);
  }

  // belongsToShow says whether a linked report is a member of the Show choice
  // the reader is on, from the server's own view word on the report. Nearby
  // draws only reports that are active or disputed: a finished report is no
  // longer drawn here, its link lands on My activity (Phase 3.4, orchestrator
  // decision 6). The Confirmed filter reads the server's confirmed_by_people.
  // Nothing here reads a date or a count.
  function belongsToShow(report, show) {
    var own = report ? report.view : '';
    if (own !== 'active' && own !== 'disputed') {
      return false;
    }
    return Pinalert.reportInShow(report, show);
  }

  // focusPinReport answers the linked report that needs its own pin, or null.
  // It needs the store's focus to be ok, a report that is not already among
  // the drawn pins (the list's own pin is used then), a place on the map, a
  // Show choice the reader is on and a chip, when one is on, that matches its
  // category. The focus object is the newest answer's (CR-01), so the pin and
  // its popup always show the server's current state, and the store drops it
  // when the link ends. The Show rule keeps the pin off a set the report does
  // not belong to (D-13), and the Only Reliable reporters tick keeps it off
  // when the server's word says the tick leaves the report out (3.2 D-26).
  function focusPinReport(state) {
    var focus = state.focus;
    if (!focus || focus.status !== 'ok' || !focus.report) {
      return null;
    }
    var report = focus.report;
    if (typeof report.latitude !== 'number' || typeof report.longitude !== 'number') {
      return null;
    }
    var drawn = Pinalert.visibleReports();
    for (var i = 0; i < drawn.length; i++) {
      if (String(drawn[i].id) === String(report.id)) {
        return null;
      }
    }
    if (!belongsToShow(report, state.show)) {
      return null;
    }
    if (!Pinalert.reportKeptByReliable(report, state.reliable)) {
      return null;
    }
    if (state.category !== '' && report.category !== state.category) {
      return null;
    }
    return report;
  }

  // openFocusOnce opens the popup of a /?report=ID link, once per link. It
  // waits until the pin exists under the Show choice the reader is on, and a
  // later poll, Show change or return never opens it again. A link to a
  // finished report never gets here: the list leaves Nearby for My activity
  // (feed.js handleFocus). It reads the store and moves
  // the map only; the list is not touched. The selection is announced as the
  // map's own, which lets the list highlight the row when it is in the list.
  function openFocusOnce(state) {
    var focus = state.focus;
    if (!focus || focus.status !== 'ok' || !focus.report) {
      return;
    }
    var id = String(focus.report.id);
    if (openedFocusId === id) {
      return;
    }
    if (!markers[id]) {
      return;
    }
    openedFocusId = id;
    if (!activePopup) {
      rememberNearbyView();
    }
    Pinalert.select(id, 'map');
    flyTo(id);
  }

  // zoomFor is the zoom a code driven move to a report ends at: street level
  // (16) for a live report, and the approximate ceiling for a finished Rescue
  // report, whose point is blurred and must not read as a street level spot.
  function zoomFor(id) {
    var card = cards[id];
    if (card && card.approximate === true) {
      return MAX_APPROX_ZOOM;
    }
    return 16;
  }

  // flyTo pans to a report and opens its popup only when the popup
  // is closed. That is the wide-screen "clicking a list row pans/flies the
  // map" half of D-06's sync contract. The selection callback has usually
  // opened the popup already, and Leaflet's open call on an open popup removes
  // the card node and appends it again, which drops the focus popupopen just
  // gave it and fires no second popupopen. The list names itself as the opener
  // through opts (A74) and the opener is claimed here either way.
  function flyTo(id, opts) {
    var marker = markers[id];
    if (!marker || !map) {
      return false;
    }
    if (opts && opts.opener === 'list') {
      listOpenerId = String(id);
    }
    var zoom = zoomFor(id);
    if (reducedMotion) {
      map.setView(marker.getLatLng(), zoom, { animate: false });
    } else {
      map.flyTo(marker.getLatLng(), zoom);
    }
    if (!marker.isPopupOpen()) {
      marker.openPopup();
    }
    if (listOpenerId !== null && marker.isPopupOpen()) {
      popupOpener = { id: listOpenerId, kind: 'list' };
      listOpenerId = null;
    }
    return true;
  }

  // PIN_HALF is half the 44 by 44 marker box: a pin whose centre is this far
  // from an edge is whole inside it.
  var PIN_HALF = 22;

  // resizeToSheet runs when the phone list sheet has settled (sheet.js, after
  // a snap, a resize or an orientation change). The map element's height
  // follows the sheet's top by CSS (phone.css, the sheet top plus 16px), so
  // here the map only measures itself again, with no animation and no pan of
  // its own, and then brings the chosen pin inside the part of the map that
  // shows above the sheet, so no pin is ever left under it (D-16, D-03). A
  // sheet at full hides the whole map, so there is nothing to bring in. The
  // report detail sheet covers the map from the 192px line down and
  // centerPinInStrip has already put the pin in the strip above it, so an
  // open phone detail is left alone. Whether the MapLibre basemap follows a
  // resize of its Leaflet container is confirmed in a browser, not assumed.
  function resizeToSheet(sheetTop) {
    if (!map) {
      return;
    }
    map.invalidateSize({ animate: false, pan: false });
    if (!(sheetTop > 0) || (phoneDetail() && activePopup)) {
      return;
    }
    var id = Pinalert.state.selectedId;
    var marker = id === null || id === undefined ? null : markers[String(id)];
    if (!marker) {
      return;
    }
    var spaceMd = readSpaceToken('--space-md');
    map.panInside(marker.getLatLng(), {
      paddingTopLeft: [spaceMd + PIN_HALF, toolsReserve() + PIN_HALF],
      paddingBottomRight: [spaceMd + PIN_HALF, spaceMd + PIN_HALF],
      animate: !reducedMotion
    });
  }

  // focusMarker puts focus on the pin of report id when it is on the page, so a
  // closed dialog can hand focus back to the pin of a popup that has gone. It
  // does not scroll or pan the map. It returns whether a pin took the focus.
  // Flag's focus return lands here when the Flag that opened its dialog sits in
  // the closed More menu (quick 261207-t68), so More takes the focus.
  function focusMarker(id) {
    var card = cards[String(id)];
    var more = card && card.moreButton ? card.moreButton : null;
    if (more && more.isConnected && !more.hidden) {
      more.focus({ preventScroll: true });
      if (document.activeElement === more) {
        return true;
      }
    }
    var marker = markers[String(id)] || markers[id];
    if (!marker) {
      return false;
    }
    var el = marker.getElement ? marker.getElement() : null;
    if (!el || !el.isConnected) {
      return false;
    }
    el.focus({ preventScroll: true });
    return true;
  }

  // ---- The report view and its address (plan 39) ----
  // On a phone an opened report fills the screen inside Nearby: the top row
  // reads Back, the title Report, the bell and the gear, a short map strip
  // keeps every pin with this one grown and centred, and the report scrolls
  // under it to its last control (phone.css). It is still the report's own
  // popup in the detail pane, so the card, the trust block, the votes, Mark
  // resolved, Undo and Flag are the same nodes and behave as before. The laptop
  // keeps its popup over the map exactly as it was (owner, 2026-10-19).
  // On both sizes an open report has its own address, ?report=ID: opening one
  // from Nearby adds one history entry, another pin switches the report in that
  // entry, and Back, Escape or the browser's back close it. A page that arrived
  // with the address adds no entry, and closing strips the id. Pinalert.openReport
  // (app.js) hands its id to openReport here, as does an address on load.

  var REPORT_PARAM = 'report';
  var HISTORY_KEY = 'pinalertReport';
  // The phone comments sheet's own history entry (quick 261128-0cw): the same
  // address as the report's, so the browser's back closes the sheet first and
  // the report stays.
  var SHEET_KEY = 'pinalertComments';
  var REPORT_ID_TEXT = /^[1-9][0-9]{0,17}$/;
  // The phone's Back is Leaflet's own close anchor in the top row, so its name
  // is Back there. The laptop keeps Leaflet's own name.
  var BACK_LABEL = 'Back';
  var CLOSE_LABEL = 'Close popup';
  var REPORT_TITLE = 'Report';
  // The heading of a GDACS card in the same place (Phase 5 review fix WR-B03).
  var OFFICIAL_TITLE = 'Hazard';
  // 'pushed' when this script added the address entry of the open report,
  // 'url' when the page arrived with it, null when none is open.
  var historyMode = null;
  // The timer every close starts. An open in the same turn clears it: Leaflet
  // closes the open report first when another one opens, which is a switch.
  var closeSettle = 0;
  // True while the browser's back or forward closes the open report, so that
  // close does not move the history again.
  var closeFromHistory = false;
  // The id the browser's back or forward asked to open, so its open adds no entry.
  var historyOpenId = null;
  // Phone: where the map was before the first report opened, put back on close.
  var nearbyView = null;
  // The last focus answer the not available line was shown for, and what had
  // focus before it showed.
  var goneFocus = null;
  var goneOpener = null;
  // The open phone sheet: its report id and how to close it, or null.
  var sheetOpen = null;
  // True for the one popstate after a back this script made because a report
  // closed under its open sheet in a page that arrived with the address: that
  // popstate only takes the id out of the address and never reopens it.
  var sheetBackPending = false;

  // currentReportParam is the report id in the address, or null.
  function currentReportParam() {
    var value = new URLSearchParams(window.location.search).get(REPORT_PARAM);
    return value !== null && REPORT_ID_TEXT.test(value) ? value : null;
  }

  // Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
  // see the main report"): a moderator's link names a comment of the report
  // (and a reply's thread). They are read once, here at the start, as plain
  // digits only and only beside a valid report, and used for that report
  // only; nothing read is ever written as markup.
  var COMMENT_PARAM = 'comment';
  var THREAD_PARAM = 'thread';
  // Amended 2026-12-08 (owner, on the bell row "{username} replied to your
  // comment": "i think when we click the notification it shuld open the
  // comment section"): a bell comment or reply row whose comments are no
  // longer shown links to comments=open beside the report instead. It is read
  // once here the same way, as that one fixed word only, and opens the report
  // at its comments with no comment named (comment null), on the same path.
  var COMMENTS_PARAM = 'comments';
  var COMMENTS_OPEN = 'open';
  var pendingComment = readCommentLink();

  function readCommentLink() {
    var params = new URLSearchParams(window.location.search);
    var report = currentReportParam();
    if (report === null) {
      return null;
    }
    var comment = params.get(COMMENT_PARAM);
    if (comment !== null && REPORT_ID_TEXT.test(comment)) {
      var thread = params.get(THREAD_PARAM);
      return { report: report, comment: comment, thread: thread !== null && REPORT_ID_TEXT.test(thread) ? thread : null };
    }
    if (params.get(COMMENTS_PARAM) === COMMENTS_OPEN) {
      return { report: report, comment: null, thread: null };
    }
    return null;
  }

  // useCommentLink runs when the linked report opens. On a laptop the bubble
  // first moves into the panel, one turn later (its own open comes back
  // here); then, or at once on a phone, the link is used once: comment,
  // thread and comments leave the address (every other parameter stays) and
  // the report opens its comments with the comment shown, or with none named
  // for comments=open (revealComment then only opens them).
  function useCommentLink(id) {
    var link = pendingComment;
    if (!phoneDetail() && !panelOpen) {
      if (!hostSwitching) {
        window.setTimeout(function () {
          if (pendingComment === link) {
            enterPanel(id);
          }
        }, 0);
      }
      return;
    }
    pendingComment = null;
    var history = window.history;
    if (history && typeof history.replaceState === 'function') {
      var params = new URLSearchParams(window.location.search);
      params.delete(COMMENT_PARAM);
      params.delete(THREAD_PARAM);
      params.delete(COMMENTS_PARAM);
      var query = params.toString();
      history.replaceState(history.state, '', window.location.pathname + (query ? '?' + query : '') + window.location.hash);
    }
    var card = cards[id];
    if (card && card.page && typeof card.page.revealComment === 'function') {
      card.page.revealComment(link.comment, link.thread);
    }
  }

  // Amended 2026-12-07 (owner: "refresh the after clicking the full report
  // option, it's disappearing. So I think we should fix that."): on a laptop
  // the full report is in the address as open=full, so a refresh opens it again.
  // (Not full=1: the server keeps that address for leaving Low data.)
  // It is written whenever a report opens in the panel and taken out when
  // the panel closes or the report leaves the address, always by replace, so
  // no history entry is added. An address that arrives (or that back or
  // forward brings) with a report and open=full opens that report straight in
  // the full report, once. A phone has no panel and only tidies it away.
  var FULL_PARAM = 'open';
  var FULL_VALUE = 'full';
  var pendingFull = readFullLink();

  function readFullLink() {
    var report = currentReportParam();
    return report !== null && new URLSearchParams(window.location.search).get(FULL_PARAM) === FULL_VALUE ? report : null;
  }

  function useFullLink(id) {
    pendingFull = null;
    if (phoneDetail()) {
      writeFullAddress(false);
      return;
    }
    if (panelOpen || hostSwitching) {
      return;
    }
    window.setTimeout(function () {
      enterPanel(id);
    }, 0);
  }

  function writeFullAddress(on) {
    var history = window.history;
    if (!history || typeof history.replaceState !== 'function') {
      return;
    }
    var params = new URLSearchParams(window.location.search);
    if (on === (params.get(FULL_PARAM) === FULL_VALUE) || (on && params.get(REPORT_PARAM) === null)) {
      return;
    }
    if (on) {
      params.set(FULL_PARAM, FULL_VALUE);
    } else {
      params.delete(FULL_PARAM);
    }
    var query = params.toString();
    history.replaceState(history.state, '', window.location.pathname + (query ? '?' + query : '') + window.location.hash);
  }

  // writeReportAddress puts id in the address (or takes it out for null),
  // keeping every other parameter. how is 'push' for a new entry; anything else
  // replaces the current one. An entry this script made carries HISTORY_KEY.
  function writeReportAddress(id, how) {
    var history = window.history;
    if (!history || typeof history.replaceState !== 'function' || typeof history.pushState !== 'function') {
      return;
    }
    var params = new URLSearchParams(window.location.search);
    if (id === null) {
      params.delete(REPORT_PARAM);
      params.delete(FULL_PARAM);
    } else {
      params.set(REPORT_PARAM, id);
    }
    var query = params.toString();
    var address = window.location.pathname + (query ? '?' + query : '') + window.location.hash;
    var entry = null;
    if (id !== null && (how === 'push' || historyMode === 'pushed')) {
      entry = {};
      entry[HISTORY_KEY] = id;
    }
    if (how === 'push') {
      history.pushState(entry, '', address);
    } else {
      history.replaceState(entry, '', address);
    }
  }

  // rememberNearbyView keeps where the phone map is before the first report
  // opens: the place at its top left corner and the zoom. The corner, not the
  // centre, because the map's height follows the list sheet and every resize
  // keeps the top left corner where it is (sheet.js, resizeToSheet), so the
  // corner is what still matches once the sheet is back. A switch keeps the
  // first answer; the laptop keeps nothing, so its map stays where the report
  // left it, as before.
  function rememberNearbyView() {
    if (nearbyView !== null || !map || !phoneDetail()) {
      return;
    }
    nearbyView = { corner: map.containerPointToLatLng([0, 0]), zoom: map.getZoom() };
  }

  // restoreNearbyView puts the phone map back where it was, with no animation:
  // the remembered place in the top left corner again at the remembered zoom.
  function restoreNearbyView() {
    var view = nearbyView;
    nearbyView = null;
    if (view === null || !map) {
      return;
    }
    var corner = map.project(view.corner, view.zoom);
    var size = map.getSize();
    map.setView(map.unproject([corner.x + size.x / 2, corner.y + size.y / 2], view.zoom), view.zoom, { animate: false });
  }

  // noteReportOpened runs on every open (onPopupOpen). An open right after a
  // close in the same turn is a switch and keeps the one entry. Otherwise the
  // first open from Nearby adds the entry, unless the address already names
  // this report (a page loaded from it, or the browser's back or forward).
  function noteReportOpened(id) {
    var key = String(id);
    var fromHistory = historyOpenId === key;
    historyOpenId = null;
    hideReportGone(false);
    if (closeSettle) {
      window.clearTimeout(closeSettle);
      closeSettle = 0;
      if (!fromHistory && currentReportParam() !== key) {
        writeReportAddress(key, 'replace');
      }
      return;
    }
    rememberNearbyView();
    if (fromHistory) {
      var state = window.history ? window.history.state : null;
      historyMode = state && state[HISTORY_KEY] ? 'pushed' : 'url';
      return;
    }
    // The address already names this report: a page loaded from it. An entry
    // this script pushed before a reload keeps its mark, so closing still goes
    // back to Nearby instead of leaving a second Nearby entry behind it.
    if (currentReportParam() === key) {
      var current = window.history ? window.history.state : null;
      historyMode = current && current[HISTORY_KEY] === key ? 'pushed' : 'url';
      return;
    }
    historyMode = 'pushed';
    writeReportAddress(key, 'push');
  }

  // noteReportClosed runs on every close (onPopupClose). What the close means
  // for the address and the phone map is settled a turn later, so an open that
  // follows at once (a switch) can cancel it.
  function noteReportClosed() {
    var fromHistory = closeFromHistory;
    closeFromHistory = false;
    if (closeSettle) {
      window.clearTimeout(closeSettle);
    }
    closeSettle = window.setTimeout(function () {
      closeSettle = 0;
      settleReportClosed(fromHistory);
    }, 0);
  }

  // settleReportClosed ends the address of a closed report: back one entry
  // when this script added it (the browser lands on Nearby), else the id is
  // taken out of the address. A close the browser made moves nothing. The
  // phone map goes back to where it was before the report opened.
  function settleReportClosed(fromHistory) {
    var mode = historyMode;
    historyMode = null;
    if (!fromHistory) {
      var state = window.history ? window.history.state : null;
      // The report closed under its open sheet (a resize across 900px, a poll
      // that took it away): the sheet's entry goes too, in one traversal.
      if (state && state[SHEET_KEY]) {
        if (mode === 'pushed') {
          window.history.go(-2);
        } else {
          sheetBackPending = true;
          window.history.back();
        }
      } else if (mode === 'pushed' && state && state[HISTORY_KEY]) {
        window.history.back();
      } else if (currentReportParam() !== null) {
        writeReportAddress(null, 'replace');
      }
    }
    restoreNearbyView();
  }

  // onReportPopState follows the browser's back and forward. An address with
  // no report closes the open one (or the not available line); an address with
  // a report opens it.
  function onReportPopState() {
    var key = currentReportParam();
    if (sheetBackPending) {
      sheetBackPending = false;
      if (key !== null && !activePopup) {
        writeReportAddress(null, 'replace');
      }
      return;
    }
    // The browser's back with the phone sheet open closes the sheet and
    // leaves the report open (quick 261128-0cw).
    var state = window.history ? window.history.state : null;
    if (sheetOpen && !(state && state[SHEET_KEY])) {
      var sheet = sheetOpen;
      sheetOpen = null;
      sheet.close();
      return;
    }
    hideReportGone(false);
    if (key === null) {
      historyMode = null;
      if (activePopup && map) {
        closeFromHistory = true;
        map.closePopup();
        closeFromHistory = false;
      }
      return;
    }
    if (activePopup && reportIdForPopup(activePopup) === key) {
      return;
    }
    pendingFull = readFullLink();
    historyOpenId = key;
    Pinalert.openReport(key);
  }

  // noteSheetChange follows the phone comments sheet (report-page.js, through
  // onCommentsChange). The reader opening it adds one entry with the same
  // address; the reader closing it (the X, Escape) goes back over that entry.
  // A close because the report closed or moved, or one the browser's back
  // made, moves no history here (settleReportClosed and onReportPopState own
  // those).
  function noteSheetChange(id, open, reason, close) {
    var history = window.history;
    if (open) {
      sheetOpen = { id: String(id), close: typeof close === 'function' ? close : function () {} };
    } else if (sheetOpen && sheetOpen.id === String(id)) {
      sheetOpen = null;
    }
    if (reason !== 'reader' || !history || typeof history.pushState !== 'function') {
      return;
    }
    if (open) {
      var entry = {};
      entry[HISTORY_KEY] = String(id);
      entry[SHEET_KEY] = true;
      history.pushState(entry, '', window.location.pathname + window.location.search + window.location.hash);
      return;
    }
    var state = history.state;
    if (state && state[SHEET_KEY]) {
      history.back();
    }
  }

  // openReport opens one report that has a pin, by id, and says whether it
  // did. It is the map half of the one public way in, Pinalert.openReport
  // (app.js), which an address on load uses too. The report opens as a tap on
  // its pin opens it: the report first, then the selection, so the phone sheet
  // is not raised under it. For any other id it answers false and app.js asks
  // the server for it as a report link, the same path an address on load
  // takes: focusPinReport decides whether it gets a pin, openFocusOnce opens
  // it, and noteFocusAnswer shows the not available line on a phone when the
  // server cannot show it. map.js itself never writes the link or reads the list.
  function openReport(id) {
    var key = id === null || id === undefined ? '' : String(id);
    if (!REPORT_ID_TEXT.test(key) || !map || !markers[key]) {
      return false;
    }
    if (activePopup && reportIdForPopup(activePopup) === key) {
      return true;
    }
    if (!activePopup) {
      rememberNearbyView();
    }
    flyTo(key);
    Pinalert.select(key, 'map');
    return true;
  }

  // noteFocusAnswer shows the not available line on a phone once per answer
  // that says a linked report cannot be shown. The laptop keeps the toast
  // feed.js shows, as before.
  function noteFocusAnswer(state) {
    var focus = state ? state.focus : null;
    if (!focus || focus.status === 'ok' || focus === goneFocus) {
      return;
    }
    goneFocus = focus;
    if (phoneDetail()) {
      showReportGone();
    }
  }

  // showReportGone opens the not available view and moves focus to its heading.
  function showReportGone() {
    var panel = document.getElementById('report-gone');
    if (!panel) {
      return;
    }
    goneOpener = document.activeElement;
    panel.hidden = false;
    document.documentElement.setAttribute('data-report-gone', 'true');
    var title = document.getElementById('report-gone-title');
    if (title) {
      title.focus({ preventScroll: true });
    }
  }

  // hideReportGone closes the not available view. With returnFocus it hands
  // focus back to what had it, else to the map, never to the page body.
  function hideReportGone(returnFocus) {
    var panel = document.getElementById('report-gone');
    if (!panel || panel.hidden) {
      return;
    }
    panel.hidden = true;
    document.documentElement.removeAttribute('data-report-gone');
    var opener = goneOpener;
    goneOpener = null;
    if (!returnFocus) {
      return;
    }
    if (opener && opener !== document.body && opener.isConnected && typeof opener.focus === 'function') {
      opener.focus({ preventScroll: true });
      if (document.activeElement === opener) {
        return;
      }
    }
    if (map) {
      map.getContainer().focus({ preventScroll: true });
    }
  }

  // closeReportGone is Back and Escape on the not available view: it closes
  // and takes the id out of the address.
  function closeReportGone() {
    hideReportGone(true);
    if (currentReportParam() !== null) {
      writeReportAddress(null, 'replace');
    }
  }

  // wireReportGone connects Back and Escape on the not available view.
  function wireReportGone() {
    var panel = document.getElementById('report-gone');
    var back = document.getElementById('report-gone-back');
    if (back) {
      back.addEventListener('click', closeReportGone);
    }
    if (panel) {
      panel.addEventListener('keydown', function (evt) {
        if (evt.key === 'Escape') {
          evt.preventDefault();
          evt.stopPropagation();
          closeReportGone();
        }
      });
    }
  }

  // ensureReportHeading gives a popup container its heading, Report, once,
  // right after the close anchor. phone.css shows it in the top row beside
  // Back; everywhere else it is not drawn, so the laptop popup is unchanged.
  function ensureReportHeading(container, close, words) {
    var title = typeof words === 'string' ? words : REPORT_TITLE;
    var heading = container.querySelector('.report-view__title');
    if (heading) {
      Pinalert.setText(heading, title);
      return heading;
    }
    heading = document.createElement('h2');
    heading.className = 'report-view__title';
    heading.setAttribute('tabindex', '-1');
    Pinalert.setText(heading, title);
    container.insertBefore(heading, close ? close.nextSibling : container.firstChild);
    return heading;
  }

  // focusReportHeading moves focus to the heading of the phone report view.
  function focusReportHeading(container) {
    var heading = container.querySelector('.report-view__title');
    if (heading && heading.getClientRects().length > 0) {
      heading.focus({ preventScroll: true });
    }
  }
  // ---- End of the report view (plan 39) ----

  // ---- Back to the moderator list (quick 261201-mbu) ----
  // Owner, 2026-12-01: "when we click the back option it should move us back
  // to the list". On a page a moderator's link opened (mod-back.js showed
  // Back to list and set window.PinalertModBack), the report's own Back, the
  // phone report page's top row arrow or the laptop panel's Back to the list,
  // goes to the Back to list address instead of closing the report. One rule
  // for both sizes. The laptop bubble's X, a Hazard card, Escape, the
  // browser's back and every page without the list word are as before. The
  // address is mod-back.js's own, read at the press and checked again here:
  // a plain path and ?part= with a word of lower case letters.
  var MOD_LIST_HREF = /^\/(?!\/)[A-Za-z0-9\/_-]*\?part=[a-z]+$/;

  // modListHref is the Back to list address, or null.
  function modListHref() {
    var back = window.PinalertModBack;
    if (!back || typeof back !== 'object' || typeof back.href !== 'string' || !MOD_LIST_HREF.test(back.href)) {
      return null;
    }
    return back.href;
  }

  // followModListBack goes to the list when the open report's close anchor is
  // its Back (the phone page or the laptop panel, never a Hazard card), and
  // says whether it did.
  function followModListBack() {
    if (!activePopup || isOfficialPopup(activePopup) || !detailInPane()) {
      return false;
    }
    var href = modListHref();
    if (href === null) {
      return false;
    }
    window.location.assign(href);
    return true;
  }

  // onModListBack is a capture listener on the document, so it runs before
  // Leaflet's own close on the anchor: a click or Enter on the open report's
  // Back goes to the list, and the report is not closed first. A click made
  // by script, like trust.js's Escape pressing the same anchor, is left to
  // close the report as before.
  function onModListBack(evt) {
    if (evt.isTrusted === false) {
      return;
    }
    var target = evt.target;
    var close = target && target.closest ? target.closest('.leaflet-popup-close-button') : null;
    var el = activePopup ? activePopup.getElement() : null;
    if (!close || !el || !el.contains(close)) {
      return;
    }
    if (followModListBack()) {
      evt.preventDefault();
      evt.stopPropagation();
    }
  }
  // ---- End of Back to the moderator list (quick 261201-mbu) ----

  // ---- Overlays and the GDACS card (plan 05-22) ----
  // official-pins.js draws the GDACS hazard pins on a layer group of its own and
  // opens a read only card for one. These two functions are the whole seam: the
  // layer is added to the map as it is, and the card opens in the same popup and
  // the same phone detail pane a crowd report uses, with the same close button,
  // Escape and focus return. Nothing here reads a report, a count or the store.

  // addOverlay adds a Leaflet layer group to the map and says whether it did.
  function addOverlay(layer) {
    if (!map || !layer || typeof layer.addTo !== 'function') {
      return false;
    }
    layer.addTo(map);
    return true;
  }

  // isOfficialPopup says whether a popup is the open GDACS card.
  function isOfficialPopup(popup) {
    return officialPopup !== null && popup === officialPopup;
  }

  // openCard opens a node as the GDACS card at a place and says whether it did.
  // name is the card's accessible name when it holds no title. opts.opener is the
  // pin element, which carries the open mark and gets focus back on close, and
  // opts.onClose is called once when the card closes. An open crowd report or
  // card closes first, the way one report closes for the next.
  function openCard(latlng, node, name, opts) {
    if (!map || !node || !latlng) {
      return false;
    }
    // An open GDACS card closes through its own path first, so its pin is
    // released before the next card is set up.
    if (officialPopup !== null) {
      map.closePopup(officialPopup);
    }
    var popup = L.popup({
      className: 'official-popup',
      minWidth: 340,
      maxWidth: 340,
      keepInView: true,
      autoPan: !reducedMotion,
      autoPanPaddingTopLeft: panPad.topLeft,
      autoPanPaddingBottomRight: panPad.bottomRight,
      offset: [0, -22]
    });
    applyPopupPlacement(popup, null);
    // The card's place comes from the phone test alone (Phase 8 review fix
    // WR-B02): a card opened while the laptop report panel is open closes that
    // report, and the panel exits a turn later, so the card is the laptop
    // bubble, never the detail pane the panel is about to leave.
    var phoneCard = phoneDetail();
    popup.options.pane = phoneCard ? 'detailPane' : 'popupPane';
    popup.options.autoPan = !reducedMotion && !phoneCard;
    popup.setLatLng(latlng);
    popup.setContent(node);
    officialPopup = popup;
    officialMeta = {
      opener: opts && opts.opener ? opts.opener : null,
      onClose: opts && typeof opts.onClose === 'function' ? opts.onClose : null,
      name: typeof name === 'string' ? name : ''
    };
    map.openPopup(popup);
    return true;
  }

  // closeCard closes the open GDACS card, if any, through its own close path
  // (Phase 5 review fix WR-B02): the layer calls it when the pin of the open card
  // is removed or replaced, or the layer is cleared.
  function closeCard() {
    if (map && officialPopup !== null) {
      map.closePopup(officialPopup);
    }
    return true;
  }

  // openOfficialPopup is the open path of the GDACS card. It sets the marks the
  // report path sets (the dialog name, data-popup-open on the popup, the page
  // and the pin, which trust.js and phone.css read) and puts focus on the card on
  // a laptop and on the heading on a phone. It writes no address, no report link
  // and no selection.
  function openOfficialPopup(popup, container) {
    activePopup = popup;
    popupOpener = { id: null, kind: 'official' };
    listOpenerId = null;
    container.setAttribute('role', 'dialog');
    container.setAttribute('aria-modal', 'false');
    container.setAttribute('data-popup-open', 'true');
    document.documentElement.setAttribute('data-popup-open', 'true');
    var title = container.querySelector('.official-card__title');
    if (title && title.id) {
      container.setAttribute('aria-labelledby', title.id);
    } else if (officialMeta && officialMeta.name !== '') {
      container.setAttribute('aria-label', officialMeta.name);
    }
    if (officialMeta && officialMeta.opener) {
      officialMeta.opener.setAttribute('data-popup-open', 'true');
    }
    var card = container.querySelector('.official-card');
    openedWhileHidden = !card || card.offsetParent === null;
    hideReportGone(false);
    if (closeSettle) {
      // A switch from a report to a pin: the report's close is still queued, and
      // its step back in the browser would close this card when it lands. The
      // address loses the report id in place instead, and the phone map keeps
      // the view it remembered for the report, to return to when this card closes.
      window.clearTimeout(closeSettle);
      closeSettle = 0;
      historyMode = null;
      closeFromHistory = false;
      if (currentReportParam() !== null) {
        writeReportAddress(null, 'replace');
      }
    } else {
      rememberNearbyView();
    }
    // The keep in view pan and the clearance from the tools row are what every
    // move of the map runs for the open popup, so one call does both here.
    refreshPanPadding();
    applyPanPadding(popup);
    toolsTried = { popup: popup, count: 0 };
    onMapMoveEnd();
    if (!openedWhileHidden && !phoneDetail() && card) {
      card.focus({ preventScroll: true });
    }
    if (phoneDetail()) {
      window.setTimeout(function () {
        if (activePopup === popup) {
          centerOfficialInStrip(popup, container);
        }
      }, 0);
      focusReportHeading(container);
    }
  }

  // centerOfficialInStrip puts the GDACS pin in the middle of the short map
  // strip above the phone sheet, at the zoom the reader already has: a hazard is
  // an area, so the map is not zoomed in to a street.
  function centerOfficialInStrip(popup, popupEl) {
    if (!map || !popup) {
      return;
    }
    var strip = popupEl.getBoundingClientRect().top - map.getContainer().getBoundingClientRect().top;
    if (!(strip > 0)) {
      return;
    }
    map.setView(popup.getLatLng(), map.getZoom(), { animate: false });
    map.panBy([0, Math.round(map.getSize().y / 2 - strip / 2)], { animate: false });
  }

  // closeOfficialPopup is the close path of the GDACS card: it takes the marks
  // off, hands focus back to the pin when focus was in the card and was lost,
  // tells the layer, and lets the phone map return to where it was. It touches
  // no report, address or link.
  function closeOfficialPopup(popup) {
    var meta = officialMeta;
    officialPopup = null;
    officialMeta = null;
    var el = popup.getElement();
    var pressedClose = closePressHadFocus;
    // On a phone the card sits in the detail pane, outside the map container,
    // so the container's focusin listener never set popupFocusInside: focus
    // inside the card right now counts too (Phase 5 review fix NP-2), or a
    // refresh that removes its pin would leave focus on the page body.
    var hadFocus = popupFocusInside || pressedClose || !!(el && el.contains(document.activeElement));
    closePressHadFocus = false;

    document.documentElement.removeAttribute('data-popup-open');
    if (el) {
      el.removeAttribute('data-popup-open');
    }
    var opener = meta ? meta.opener : null;
    if (opener) {
      opener.removeAttribute('data-popup-open');
    }

    popupFocusInside = false;
    popupOpener = null;
    openedWhileHidden = false;
    if (activePopup === popup) {
      activePopup = null;
    }

    var active = document.activeElement;
    var lost = !active || active === document.body || !!(el && el.contains(active)) ||
      (pressedClose && active === map.getContainer());
    if (hadFocus && lost) {
      if (opener && opener.isConnected && typeof opener.focus === 'function') {
        opener.focus({ preventScroll: true });
      }
      if (!opener || document.activeElement !== opener) {
        map.getContainer().focus({ preventScroll: true });
      }
    }
    if (meta && meta.onClose) {
      meta.onClose();
    }
    noteReportClosed();
  }
  // ---- End of the overlays and the GDACS card (plan 05-22) ----

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }

  return {
    flyTo: flyTo,
    moveTo: moveTo,
    recenterOnReader: recenterOnReader,
    cancelRecenter: cancelRecenter,
    getCenter: getCenter,
    getZoom: getZoom,
    setPlaceMark: setPlaceMark,
    clearPlaceMark: clearPlaceMark,
    resizeToSheet: resizeToSheet,
    focusOpenPopup: focusOpenPopup,
    takeRemovedPopupFocus: takeRemovedPopupFocus,
    focusMarker: focusMarker,
    openReport: openReport,
    addOverlay: addOverlay,
    openCard: openCard,
    closeCard: closeCard,
    holdReport: holdReport
  };
}());
