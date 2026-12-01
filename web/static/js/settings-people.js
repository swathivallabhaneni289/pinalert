// settings-people.js: the people rows of the Settings page, People and reports
// (Phase 9 plan 12, D-04, D-12, UI-SPEC Surface 7).
//
//   - The Muted people and Blocked people rows open the shared list window
//     (people-list.js) with own true. After the list changed something the
//     row's count is taken down by one for the one Unmute or Unblock that was
//     done (the count can exceed the list by the people whose new username is
//     pending, so reading the list length would lose them). Amended 2026-11-17
//     (quick 261117-lq0, owner: "I don't think the followers and following list
//     should be on the settings"): the Following and Followers rows left
//     Settings, so their openers and count writes are gone; both lists open
//     from your profile.
//   - Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so
//     the profile switch, its confirm box and its save are gone.
//
// A separate file from settings.js and settings-alerts.js on purpose, so both
// stay as built. It is self contained: it needs only the ids settings.html.tmpl
// renders and window.PinalertPeopleList, and it leaves quietly on a page that
// does not have them.
//
// SECURITY (T-09-46): textContent only, no markup sink of any kind. It sends
// nothing itself; the lists are read and changed by people-list.js.
window.PinalertSettingsPeople = (function () {
  'use strict';

  var wrap = document.getElementById('settings-people-wrap');
  var blockedRow = document.getElementById('settings-blocked-row');
  var blockedValue = document.getElementById('settings-blocked-value');
  // The Muted people row (plan 20). It is optional here so a page drawn without
  // it still gets the other rows.
  var mutedPeopleRow = document.getElementById('settings-muted-people-row');
  var mutedPeopleValue = document.getElementById('settings-muted-people-value');
  if (!wrap || !blockedRow || !blockedValue) {
    return undefined;
  }

  var username = wrap.getAttribute('data-username') || '';

  function setText(node, value) {
    node.textContent = value === null || value === undefined ? '' : String(value);
  }

  // ---- The list rows ---------------------------------------------------------

  // refreshCounts updates a row's count after its list changed something.
  // Amended 2026-11-17 (quick 261117-lq0): only Muted people and Blocked people
  // open a list from Settings now, so the read of the Followers and Following
  // counts is gone with their rows.
  function refreshCounts(kind) {
    if (kind === 'muted' || kind === 'blocked') {
      // One Unmute or Unblock was done in the window. Take the shown count down
      // by one and never below zero. The list is not read for this: it leaves
      // out a person whose name is still being checked and stops at a cap, so
      // its length is not the count (09-REVIEW WR-B04).
      var target = kind === 'muted' ? mutedPeopleValue : blockedValue;
      var shown = parseInt(target ? target.textContent : '0', 10);
      if (target) {
        setText(target, isNaN(shown) || shown < 1 ? 0 : shown - 1);
      }
    }
    return Promise.resolve();
  }

  // openList opens the shared list window for one row. Followers and Following
  // are read through the person's own username; a person with no username has
  // no lists yet, so those two kinds do nothing (the first time flow gives every
  // account a username before Settings can be reached). Since quick 261117-lq0
  // no Settings row opens those two kinds; openList still takes them.
  function openList(kind, opener) {
    var lists = typeof window !== 'undefined' ? window.PinalertPeopleList : null;
    if (!lists || typeof lists.open !== 'function') {
      return;
    }
    var mine = kind === 'blocked' || kind === 'muted';
    if (!mine && username === '') {
      return;
    }
    lists.open({
      kind: kind,
      username: mine ? '' : username,
      own: true,
      opener: opener,
      onChange: function () { refreshCounts(kind); }
    });
  }

  if (mutedPeopleRow) {
    mutedPeopleRow.addEventListener('click', function () { openList('muted', mutedPeopleRow); });
  }
  blockedRow.addEventListener('click', function () { openList('blocked', blockedRow); });

  return {
    openList: openList,
    refreshCounts: refreshCounts
  };
}());
