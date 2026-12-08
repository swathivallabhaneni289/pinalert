// settings-people.js: the people rows of the Settings page, People and reports
// (Phase 9 plan 12, D-04, D-12, UI-SPEC Surface 7).
//
// Amended 2026-12-08 (owner: "i think the blocked page should open in like a
// new page instead of pop up", then, of the People and reports rows: "all these
// should open in a new page instead of pop ups"): the Muted reports, Muted
// people and Blocked people rows are plain links to their own pages, so this
// script no longer opens a window or lowers a count after an Unmute or an
// Unblock. What it keeps is the counts: they are the server's, written into
// the page, and a person who unblocks someone and goes Back would otherwise
// see the old number when the browser brings Settings back from its
// back-forward cache (Safari keeps a no-store page there; the owner saw the
// same on a profile, 2026-12-02: "i had to refresh to see 3 followers"). So a
// Settings page shown again from that cache is loaded again, and its counts
// come from the server. An ordinary load has persisted false and does nothing.
// It reads no list and counts nothing itself (09-REVIEW WR-B04: the list leaves
// out a person whose name is still being checked, so its length is not the
// count).
//
// Earlier amendments: 2026-11-17 (quick 261117-lq0) the Following and
// Followers rows left Settings; 2026-12-01 (quick 261201-jle) the profile
// switch is gone.
//
// It is self contained and leaves quietly on a page without the People and
// reports rows. SECURITY (T-09-46): no markup sink of any kind, and it sends
// nothing.
window.PinalertSettingsPeople = (function () {
  'use strict';

  if (!document.getElementById('settings-people-box')) {
    return undefined;
  }

  // onShow loads the page again when the browser showed it from its
  // back-forward cache.
  function onShow(evt) {
    if (evt && evt.persisted === true && window.location && typeof window.location.reload === 'function') {
      window.location.reload();
    }
  }

  window.addEventListener('pageshow', onShow);

  return {
    onShow: onShow
  };
}());
