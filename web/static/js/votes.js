// votes.js — window.PinalertVotes: the client half of the confirm/dispute/
// resolve/reopen mechanic. One block builder and one updater serve both the
// feed row (feed.js) and the map pin popup (map.js) from this single module
// (D-01) — not two implementations of the same controls.
//
// A DIVERGENCE FROM THE REPORT-SUBMISSION PATH, STATED IN THE STRONGEST
// TERMS: the report-submission flow deliberately falls back to a configured
// default position when the browser's location prompt is denied, because
// submission must never dead-end during an emergency. Voting requires the
// exact opposite (D-18): a vote cast from a position the voter is not
// standing in silently destroys TRUST-03's distinct-geohash-cell
// independence predicate. Nothing in this file may recentre a view or read
// a fallback coordinate on denial — it must reject outright. The two
// existing call sites with the submission behaviour are correct where they
// are and must not be "made consistent" with this file.
//
// SECURITY (T-01-03): every string reaching the DOM — including the
// server's own error messages — goes through Pinalert.setText, never a
// markup-parsing sink. The rule is about the sink, not about who authored
// the string.
//
// D-04: this module never predicts a vote's outcome. It renders whatever
// the server most recently answered and refetches after every write rather
// than guessing.
//
// Deliberate deviation from 02-RESEARCH.md's own code sketch, which attaches
// castVote onto window.Pinalert: this file exports window.PinalertVotes
// instead. window.Pinalert is the shared store (app.js's own returned
// object) — neither map.js nor feed.js mutates another module's public API
// from outside, and this module owns its own surface for the same reason
// window.PinalertMap does.
(function () {
  'use strict';

  // The four path segments 02-03b mounted under /api/reports/{id}/{action}.
  // All four are listed even though this plan renders controls for only
  // the first two: the allowlist describes the API's shape, not this
  // plan's UI, so a future resolve/reopen control can call castVote with
  // 'resolve' or 'reopen' without editing a security control. Same purpose
  // as app.js's iconClass CATEGORIES allowlist (T-01-17): a caller-supplied
  // string is validated against a fixed list before it is interpolated
  // into a URL path.
  //
  // 'unresolve' is the fifth path segment (03.1 plan 08): the take back of a
  // mistaken Mark resolved. It joins the closed list like the others, so it
  // is validated before it is interpolated, and nothing else is.
  var VOTE_ACTIONS = ['confirm', 'dispute', 'resolve', 'reopen', 'unresolve'];

  var VOTER_LOCATION_CACHE_KEY = 'pinalert_voter_location';

  // The worst accuracy radius, in metres, at which a fix may be cached
  // (WR-07). 300 m is about two geohash 7 cells (a cell is roughly 150 m
  // across), so a fix worse than this can land in a neighbouring cell and
  // would turn one person into several places if it were reused. A fix worse
  // than 300 m may still be used for the single vote that asked for it, but is
  // never stored. A client side limit, not a trust rule.
  var VOTER_LOCATION_MAX_CACHE_ACCURACY_M = 300;

  // The code a GeolocationPositionError carries when the voter or the browser
  // refused the request. The other two codes, position unavailable (2) and
  // timeout (3), are not refusals (WR-07).
  var GEOLOCATION_PERMISSION_DENIED = 1;

  // The hard ceiling on reusing a cached fix as the voter's place when a new
  // fix could not be taken (10 minutes, WR-02). Beyond it the cached position
  // is no longer where the voter is, so the vote is refused with the location
  // sentence rather than sent from an old place. An entry with no capture
  // time never passes. A client side limit, not a trust rule: the server's
  // 1 km check stays the only authority on whether a vote counts.
  var VOTER_LOCATION_STALE_MAX_MS = 10 * 60 * 1000;

  // How long a cached fix is reused without asking again, in milliseconds
  // (outline UI-SPEC open item 6). This is a client side timer for location
  // freshness, not a trust rule: the server's 1 km check stays the only
  // authority on whether a vote counts (D-02).
  var VOTER_LOCATION_FRESH_MS = 60000;

  // How old a cached fix may be and still drive the too far hint, in
  // milliseconds (UI-SPEC open item 6: a stale fix never marks a button). A
  // client side timer, not a trust threshold: the server decides every vote.
  var VOTER_LOCATION_HINT_MS = 120000;

  // The three buttons the too far hint marks (RR-3). Yes, Cancel and Reopen
  // are never in this list.
  var HINT_BUTTON_SELECTORS = ['.vote-btn--confirm', '.vote-btn--dispute', '.vote-btn--resolve'];

  // The too far sentence is these two literals around the radius the page
  // supplies. The tail starts with a non breaking space so the unit never
  // wraps alone. A Go test checks the joined sentence against the server's.
  var TOO_FAR_LEAD = 'Too far to vote. You need to be within ';
  var TOO_FAR_TAIL = '\u00a0km of this report.';

  // The Copywriting Contract's GPS-denial sentence, verbatim. Its tone
  // deliberately differs from the submission path's location notice: that
  // copy offers a workaround because one exists; this copy must not imply
  // one, because D-18 means there is none.
  var GPS_DENIED_MESSAGE = 'Voting needs your location, so nearby confirmations can be verified as independent. Turn on location access for this site and try again.';

  // The Copywriting Contract's generic vote-failure sentence, verbatim.
  // Used only when no server message is available (a transport failure
  // with no response body); whenever the server answered, its own message
  // wins — 02-03b already ships the Copywriting Contract's exact strings
  // for 400/401/403/404/409, and duplicating them here would create two
  // copies to keep in sync.
  var GENERIC_FAILURE_MESSAGE = "Couldn't record your vote. Check your connection and try again.";
  // Owner, 2026-12-08: a press on the vote already cast says so and sends
  // nothing (one person extends a report once, extend.sql).
  var ALREADY_CONFIRMED_MESSAGE = 'You confirmed this.';
  var ALREADY_DISPUTED_MESSAGE = 'You disputed this.';

  // Shown in the row when the server recorded the vote but the refetch that
  // follows it failed, so the counters on screen are the old ones (WR-08).
  var VOTE_SAVED_REFRESH_FAILED_MESSAGE = 'Your vote was saved, but the list could not refresh. The counts shown may be out of date.';

  // Copywriting Contract strings for Mark Resolved (Task 1, 02-07), verbatim.
  var RESOLVE_BUTTON_LABEL = 'Mark resolved';
  var RESOLVE_BUTTON_LABEL_IN_FLIGHT = 'Marking…';
  var RESOLVE_CONFIRM_HEADING = 'Mark this report resolved?';
  var RESOLVE_CONFIRM_AFFIRM_LABEL = 'Yes, mark resolved';
  var RESOLVE_CONFIRM_CANCEL_LABEL = 'Cancel';
  var RESOLVE_SUCCEEDED_TOAST = 'Report marked resolved.';
  var RESOLVE_PENDING_TOAST = "Your resolve vote was recorded. It needs agreement from other nearby confirmers before it's marked resolved.";

  // Copywriting Contract strings for Reopen, declared here and exported so
  // Task 3's activity.js consumes them rather than declaring a second copy
  // table. Only REOPEN_BUTTON_LABEL, REOPEN_BUTTON_LABEL_IN_FLIGHT and
  // REOPEN_SUCCEEDED_TOAST are ever rendered by this phase — the Activity
  // page's button has exactly one outcome (D-16 amended 2026-09-15) and
  // never reaches REOPEN_PENDING_TOAST. It stays declared for
  // API-consistency with castVote's generic outcome handling, per
  // 02-UI-SPEC.md's amended Reopen section, which states plainly it is
  // retained but unreachable through that button.
  var REOPEN_BUTTON_LABEL = 'Reopen · not actually resolved';
  var REOPEN_BUTTON_LABEL_IN_FLIGHT = 'Reopening…';
  var REOPEN_SUCCEEDED_TOAST = 'Report reopened.';
  var REOPEN_PENDING_TOAST = 'Your reopen vote was recorded. It needs agreement from other nearby confirmers before it reopens.';

  // The take back words (03.1 UI-SPEC C42 to C57), verbatim. The server owns
  // the limit and sends undos_left; these are only the sentences around it.
  var CLOSED_NOTE_RESOLVED = 'This report was marked resolved, so voting is off.';
  var CLOSED_NOTE_EXPIRED = 'This report has faded, so voting is off.';
  var TAKE_BACK_STATEMENT = 'You marked this resolved.';
  var TAKE_BACK_STATEMENT_WAITING = 'You marked this resolved. It closes when other people nearby agree.';
  var TAKE_BACK_STATEMENT_POSTER = 'People nearby marked this resolved.';
  var TAKE_BACK_BUTTON_LABEL = 'Undo';
  var TAKE_BACK_BUTTON_NAME = 'Undo my resolved mark';
  var TAKE_BACK_BUTTON_LABEL_IN_FLIGHT = 'Undoing…';
  var TAKE_BACK_USED_MESSAGE = 'You have used both undos on this report.';
  var TAKE_BACK_LIMIT_CONFIRM_LINE = "You have used both undos on this report, so this can't be undone.";
  var TAKE_BACK_ERROR_MESSAGE = "Couldn't undo that. Try again.";
  var TAKE_BACK_FADED_MESSAGE = "This report has faded, so it can't be changed.";
  var TAKE_BACK_SUCCEEDED_CLOSED_TOAST = 'Taken back. The report is open again.';
  var TAKE_BACK_SUCCEEDED_WAITING_TOAST = 'Taken back.';
  var TOAST_ACTION_LABEL = 'Undo';
  var TOAST_ACTION_NAME = 'Undo marking this report resolved';

  // The server's own sentence for a vote on a report that has run out its
  // time (handlers/votes.go). A take back that meets it shows the faded line
  // instead, because to the reader the report has simply faded.
  var SERVER_EXPIRED_REFUSAL = 'This report has expired.';

  // The retracted visibility slug, held here as its own constant rather
  // than imported: this module loads before visibility.js (see the header
  // comment on window.PinalertVisibility's own file) and so cannot read
  // its VISIBILITY_STATES array at evaluation time. Kept in step with that
  // array by TestResolutionOutcomeSlugMatchesVisibilityStates.
  var RETRACTED_VISIBILITY_SLUG = 'retracted';

  // Numbers the vote blocks this page builds, so the question id and the
  // too far sentence id are unique per block. They are never built from
  // report data.
  var voteBlockSeq = 0;

  // The waits the server has told this page about, one entry per report and
  // vote kind (D-12). It lives in memory only: it is never written to any
  // browser storage or queue, because a vote is never saved for later (D-18),
  // and a reload starts with none. A tap during a wait is answered here and
  // sends nothing.
  var voteWaits = {};

  // Which button takes focus back once a vote is released, keyed by the
  // action that was sent. Confirm and Dispute return to the pressed button
  // (UI-SPEC Busy state). Yes returns to Mark resolved (A52).
  var RELEASE_FOCUS_SELECTORS = {
    confirm: '.vote-btn--confirm',
    dispute: '.vote-btn--dispute',
    'confirm-resolve': '.vote-btn--resolve'
  };

  // Reads one cache entry, as stored text, into latitude, longitude and the
  // capture time in epoch milliseconds, or null. Unparsable text and a
  // non finite coordinate give null. A missing or non numeric capture time
  // gives a null time, and an entry with no capture time is unusable for any
  // vote, fresh or stale (WR-02).
  function parseVoterLocation(raw) {
    if (!raw) {
      return null;
    }
    var parsed;
    try {
      parsed = JSON.parse(raw);
    } catch (e) {
      return null;
    }
    if (!parsed || !isFinite(parsed.latitude) || !isFinite(parsed.longitude)) {
      return null;
    }
    return {
      latitude: parsed.latitude,
      longitude: parsed.longitude,
      at: (typeof parsed.at === 'number' && isFinite(parsed.at)) ? parsed.at : null
    };
  }

  // True only for a parsed entry with a capture time that is not in the
  // future and is younger than maxAgeMs. A capture time ahead of the clock
  // counts as stale. Plan 03-18's hint reuses this with its own bound.
  function isFreshVoterLocation(entry, maxAgeMs) {
    if (!entry || entry.at === null) {
      return false;
    }
    var age = Date.now() - entry.at;
    return age >= 0 && age < maxAgeMs;
  }

  // Resolves to 'granted', 'denied', 'prompt' or 'unknown' and never
  // rejects. 'unknown' covers a browser without the Permissions API, a query
  // that throws or rejects, and any state outside the closed list. Where the
  // API is missing the silent refresh of D-02 simply does not run and the
  // cached fix is reused (RESEARCH A7).
  function geolocationPermissionState() {
    return new Promise(function (resolve) {
      try {
        if (!navigator.permissions || typeof navigator.permissions.query !== 'function') {
          resolve('unknown');
          return;
        }
        navigator.permissions.query({ name: 'geolocation' }).then(function (status) {
          var state = status && status.state;
          if (state === 'granted' || state === 'denied' || state === 'prompt') {
            resolve(state);
          } else {
            resolve('unknown');
          }
        }, function () {
          resolve('unknown');
        });
      } catch (e) {
        resolve('unknown');
      }
    });
  }

  // The Demo page's pretend position, from data-fixed-lat and data-fixed-lon on
  // the page shell, or null when the page has no such pair (every real page) or
  // either half is not a number. Both halves are needed. Demo My activity writes
  // the pair on its main page root instead of #app-shell, and it is read there
  // too (Phase 5 review fix IN-B03), so Reopen there never reads the real
  // voter cache.
  function fixedPosition() {
    var shell = pageCarrier('data-fixed-lat');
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

  // The base of the report calls: '/api' on every real page, the visit's sandbox
  // path on the Demo page (api-base.js sets window.PinalertApiBase). The same
  // rule as app.js.
  //
  // The Demo fails closed (Phase 5 review fix CR-B02): when api-base.js did not
  // run, the base is read from the page with the same check, and a page marked
  // data-demo="1" with no usable base answers null, so no vote goes out, never
  // to the real /api with the Demo's pretend position.
  var SAFE_BASE = /^\/(?!\/)[A-Za-z0-9\/_-]*$/;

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

  // Resolves a Promise of latitude and longitude only. The capture time is
  // never resolved. The rules, in order (D-02, builds on D-17 and D-18):
  //  1. A cached fix younger than VOTER_LOCATION_FRESH_MS is reused without
  //     asking, unless the caller passed fresh true.
  //  2. Otherwise the permission state decides. Denied rejects outright.
  //     Granted takes a silent fix with maximumAge 0 and, if that fails,
  //     reuses the cached fix unless fresh was asked for or the cached fix
  //     is older than VOTER_LOCATION_STALE_MAX_MS.
  //  3. Prompt or unknown (no Permissions API) reuses a cached fix that is
  //     younger than VOTER_LOCATION_STALE_MAX_MS and does not ask the browser
  //     again. A session with no usable cached fix raises the browser's own
  //     prompt, exactly as the first vote of a session always has. A fresh
  //     request in this state rejects: a retry never prompts.
  // Every rejection carries fieldMessage set to GPS_DENIED_MESSAGE, matching
  // the submitReport convention in app.js so one catch clause upstream
  // handles a denied prompt and a server refusal identically. No rejection
  // is ever turned into a substitute position (D-18).
  function getVoterLocation(opts) {
    // The Demo page (plan 05-13, D-05) gives every vote the one pretend
    // position on its shell. It is not a fallback for a refused prompt: the page
    // never asks, reads and writes no stored fix, and the Demo server judges the
    // 1 km rule from the same pretend position whatever is sent. A real page has
    // no such attributes, so this returns null there and the rules below apply.
    var fixed = fixedPosition();
    if (fixed !== null) {
      return Promise.resolve({ latitude: fixed.lat, longitude: fixed.lon });
    }
    var fresh = !!(opts && opts.fresh);
    return new Promise(function (resolve, reject) {
      var cached = null;
      try {
        cached = parseVoterLocation(sessionStorage.getItem(VOTER_LOCATION_CACHE_KEY));
      } catch (e) {
        // A browser in a privacy mode can throw on storage access. A cache
        // that cannot be read is treated as absent: a fresh prompt
        // follows below, degrading D-17's convenience while D-18 still
        // holds, which is the property that actually matters.
      }

      function useCached() {
        resolve({ latitude: cached.latitude, longitude: cached.longitude });
      }

      function deny() {
        var deniedErr = new Error(GPS_DENIED_MESSAGE);
        deniedErr.fieldMessage = GPS_DENIED_MESSAGE;
        reject(deniedErr);
      }

      // The one and only place the module asks the browser for a position.
      // onFailure runs when the browser has no geolocation support or the
      // request fails. There is no recentring, no notice and no default
      // position. D-18 is a hard stop.
      //
      // The first attempt asks for a high accuracy fix. A device that cannot
      // give one within the timeout (a cold GPS start, a GPS only provider
      // indoors) reports a timeout or "position unavailable", which is not a
      // refusal, so it gets exactly one more attempt at the default accuracy
      // before the vote is turned away (WR-07). Only a refusal by the voter or
      // the browser ends the request at once, and only that is the permission
      // case the denial sentence is about. The second attempt is a real fix
      // taken now, never a substitute position.
      function requestPosition(onFailure) {
        if (!navigator.geolocation) {
          onFailure();
          return;
        }
        function attempt(highAccuracy) {
          navigator.geolocation.getCurrentPosition(
            function (pos) {
              var coords = {
                latitude: pos.coords.latitude,
                longitude: pos.coords.longitude
              };
              // A fix with no accuracy figure, or one worse than the bound, is
              // used for this vote only and never cached.
              var accuracy = pos.coords.accuracy;
              if (typeof accuracy === 'number' && accuracy <= VOTER_LOCATION_MAX_CACHE_ACCURACY_M) {
                try {
                  sessionStorage.setItem(VOTER_LOCATION_CACHE_KEY, JSON.stringify({
                    latitude: coords.latitude,
                    longitude: coords.longitude,
                    at: Date.now()
                  }));
                } catch (e) {
                  // Same privacy-mode/quota concern as the read above. A cache
                  // write that fails costs only the next vote's convenience,
                  // never this vote's correctness.
                }
              }
              resolve(coords);
            },
            function (err) {
              if (highAccuracy && !(err && err.code === GEOLOCATION_PERMISSION_DENIED)) {
                attempt(false);
                return;
              }
              onFailure();
            },
            highAccuracy
              ? { enableHighAccuracy: true, timeout: 8000, maximumAge: 0 }
              : { enableHighAccuracy: false, timeout: 8000, maximumAge: 0 }
          );
        }
        attempt(true);
      }

      if (!fresh && isFreshVoterLocation(cached, VOTER_LOCATION_FRESH_MS)) {
        useCached();
        return;
      }

      function decide(state) {
        if (state === 'denied') {
          deny();
          return;
        }
        if (state === 'granted') {
          requestPosition(function () {
            if (!fresh && isFreshVoterLocation(cached, VOTER_LOCATION_STALE_MAX_MS)) {
              useCached();
            } else {
              deny();
            }
          });
          return;
        }
        // Prompt or unknown. A retry never prompts.
        if (fresh) {
          deny();
          return;
        }
        if (isFreshVoterLocation(cached, VOTER_LOCATION_STALE_MAX_MS)) {
          useCached();
          return;
        }
        requestPosition(deny);
      }

      geolocationPermissionState().then(decide, function () {
        decide('unknown');
      });
    });
  }

  // The position a reporter's own resolve or reopen carries (WR-04). The
  // server exempts the reporter from the 1 km rule for these two actions, so
  // the browser must not ask for a location it does not need and must not
  // block the action when location is denied. It still sends a cached fix
  // that is fresh, because that is a real position. With none, it sends
  // 0,0 as a placeholder the server never judges for the reporter. It never
  // prompts and never rejects.
  function ownReportLocation() {
    var fix = peekVoterLocation();
    if (isFreshVoterLocation(fix, VOTER_LOCATION_FRESH_MS)) {
      return Promise.resolve({ latitude: fix.latitude, longitude: fix.longitude });
    }
    return Promise.resolve({ latitude: 0, longitude: 0 });
  }

  // voteWaitKind names the cooldown a vote action belongs to, in the server's
  // own key words: Mark resolved, Reopen and the take back share the
  // resolution cooldown, every other action is content (D-12).
  function voteWaitKind(action) {
    if (action === 'resolve' || action === 'reopen' || action === 'unresolve') {
      return 'resolution';
    }
    return 'content';
  }

  // rememberVoteWait keeps the server's wait answer for one report and vote
  // kind, and returns the whole seconds it kept (at least 1). The message is
  // the server's own sentence, shown as it came.
  function rememberVoteWait(reportId, action, seconds, message, field) {
    var wait = Math.ceil(Number(seconds));
    if (!isFinite(wait) || wait < 1) {
      wait = 1;
    }
    voteWaits[String(reportId) + ':' + voteWaitKind(action)] = {
      until: Date.now() + wait * 1000,
      seconds: wait,
      message: String(message || GENERIC_FAILURE_MESSAGE),
      field: field || ''
    };
    return wait;
  }

  // knownVoteWait returns null when no wait runs for this report and vote
  // kind. While one runs it returns an Error shaped like the one a 429 answer
  // gives, with the stored sentence reworded for the time left. When the
  // original wait phrase is not found in the sentence, the sentence is kept
  // exactly as the server sent it.
  function knownVoteWait(reportId, action) {
    var key = String(reportId) + ':' + voteWaitKind(action);
    var entry = voteWaits[key];
    if (!entry) {
      return null;
    }
    if (Date.now() >= entry.until) {
      delete voteWaits[key];
      return null;
    }
    var left = Math.max(1, Math.ceil((entry.until - Date.now()) / 1000));
    var original = Pinalert.formatWait(entry.seconds);
    var at = entry.message.indexOf(original);
    var message = at === -1
      ? entry.message
      : entry.message.slice(0, at) + Pinalert.formatWait(left) + entry.message.slice(at + original.length);
    var err = new Error(message);
    err.field = entry.field;
    err.fieldMessage = message;
    err.status = 429;
    err.retryAfterSeconds = left;
    return err;
  }

  // castVote POSTs a vote and resolves with the parsed 200 body
  // ({visibility, reason}). It retries once, and only when the server
  // refused the vote with error field location (too far from the report),
  // using a fix taken silently now under an already granted permission. If
  // no such fix can be taken, the server's own sentence is what the caller
  // sees. Transport only: no DOM, no refetch, no decision about what to
  // show. Keeping this function DOM-free is what lets a future
  // resolve/reopen control reuse it unchanged (D-02). opts.ownReport is true
  // only for the viewer's own report and only matters for resolve and reopen:
  // those two skip the location request entirely (WR-04). The server decides
  // from the database identity, never from this flag, so a wrong flag costs
  // at most a 403 that the retry below answers with a real fix.
  //
  // opts.location is a fix that getVoterLocation has just resolved for this
  // very tap (refreshHintThenRetry, WR-03): it is sent as it is, so a coarse
  // fix that was not cached still serves the tap that took it, and the tap
  // does not take a second fix. Only a finite latitude and longitude pair is
  // accepted. Anything else is ignored and the normal location request runs.
  function castVote(reportId, action, opts) {
    if (VOTE_ACTIONS.indexOf(action) === -1) {
      var actionErr = new Error(GENERIC_FAILURE_MESSAGE);
      actionErr.fieldMessage = GENERIC_FAILURE_MESSAGE;
      return Promise.reject(actionErr);
    }

    // While the server's wait for this report and vote kind still runs, the
    // tap is answered here with the same sentence and nothing is read or
    // sent. This also covers the take back below.
    var pendingWait = knownVoteWait(reportId, action);
    if (pendingWait) {
      return Promise.reject(pendingWait);
    }

    // A take back adds no claim, so it asks for no location at all and sends
    // an empty object (03.1 D-22): the server checks the account and reads no
    // position for it. This is neither of the two sanctioned location
    // exceptions below; it is a request with no coordinates in it, so it
    // cannot weaken the independence rule that the location is there to keep.
    if (action === 'unresolve') {
      return postVote(null);
    }

    var skipLocation = !!(opts && opts.ownReport) && (action === 'resolve' || action === 'reopen');
    var given = opts && opts.location;
    var haveGiven = !!given && typeof given.latitude === 'number' && isFinite(given.latitude) &&
      typeof given.longitude === 'number' && isFinite(given.longitude);
    var firstFix;
    if (skipLocation) {
      firstFix = ownReportLocation();
    } else if (haveGiven) {
      firstFix = Promise.resolve({ latitude: given.latitude, longitude: given.longitude });
    } else {
      firstFix = getVoterLocation({ fresh: false });
    }
    return firstFix.then(postVote).catch(function (err) {
      // A location denial carries no field, a transport failure carries
      // none either and a 400 carries another field, so none of those is
      // retried. The retry never prompts: a fresh fix is taken only under
      // an already granted permission.
      if (!err || err.field !== 'location') {
        throw err;
      }
      return getVoterLocation({ fresh: true }).then(postVote, function () {
        throw err;
      });
    });

    function postVote(coords) {
      var base = apiBase();
      if (base === null) {
        var refused = new Error(GENERIC_FAILURE_MESSAGE);
        refused.field = 'body';
        refused.fieldMessage = GENERIC_FAILURE_MESSAGE;
        refused.status = 0;
        return Promise.reject(refused);
      }
      return fetch(base + '/reports/' + encodeURIComponent(String(reportId)) + '/' + action, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        // Exactly the two fields the server's decoder declares. That
        // decoder runs with an unknown-field guard, so any extra key here
        // would be a loud 400 rather than a silently dropped field. The
        // voter's cell is computed server-side and must never be sent
        // from here (T-02-01). The cached capture time stays out of it.
        // A take back (coords is null) sends the empty object.
        body: coords === null ? '{}' : JSON.stringify({ latitude: coords.latitude, longitude: coords.longitude })
      }).then(function (res) {
        return res.json().catch(function () {
          return {};
        }).then(function (body) {
          if (!res.ok) {
            var fieldError = (body && body.error) || {
              field: 'body',
              message: GENERIC_FAILURE_MESSAGE
            };
            var err = new Error(fieldError.message);
            err.field = fieldError.field;
            err.fieldMessage = fieldError.message;
            err.status = res.status;
            // An ended Demo visit answers 404 with the field visit: the Demo
            // starts again (Phase 5 review fix IN-B01). The rejection is the
            // same, so the controls stay as they were. window.PinalertDemoEnded
            // is set by demo.js on Demo pages only.
            if (res.status === 404 && fieldError.field === 'visit' &&
                typeof window.PinalertDemoEnded === 'function') {
              window.PinalertDemoEnded();
            }
            if (res.status === 429) {
              // The server's own sentence and wait are remembered, so a tap
              // during the wait is answered without a request. A 429 is
              // never retried.
              var waitSeconds = Number(body && body.retry_after_seconds);
              if (!isFinite(waitSeconds) || !(waitSeconds > 0)) {
                waitSeconds = Number(res.headers.get('Retry-After'));
              }
              err.retryAfterSeconds = rememberVoteWait(reportId, action, waitSeconds, fieldError.message, fieldError.field);
            }
            throw err;
          }
          // Phase 3.2, UI-SPEC A1: the bell refreshes once after a saved vote.
          // The voter's own action is never announced to them (D-13), so this
          // only keeps the bell's cursor and the Mute control current.
          if (typeof CustomEvent === 'function') {
            document.dispatchEvent(new CustomEvent('pinalert:updates-refresh'));
          }
          return body;
        });
      });
    }
  }

  // createVoteBlock builds the DOM for one report's controls: two buttons
  // (Confirm first, Dispute second, the Copywriting Contract's reading
  // order) inside a .vote-controls container, plus a hidden .vote-error
  // paragraph. It applies no state of its own — updateVoteBlock is always
  // called immediately after it. Built entirely with document.createElement,
  // never a markup string (T-01-03). It returns the controls, the note and
  // the error, and the consumers append them in that order. The resolve
  // option set to false builds the block without Mark resolved and its
  // confirmation (the Low data view); any other value builds them.
  function createVoteBlock(reportId, options) {
    var seq = ++voteBlockSeq;
    var withResolve = !(options && options.resolve === false);
    var controls = document.createElement('div');
    controls.className = 'vote-controls';
    controls.dataset.reportId = String(reportId);

    var confirmBtn = createVoteButton('vote-btn vote-btn--confirm', 'confirm', 'vote-btn__icon--check', 'Confirm');
    confirmBtn.setAttribute('aria-pressed', 'false');

    var disputeBtn = createVoteButton('vote-btn vote-btn--dispute', 'dispute', 'vote-btn__icon--ban', 'Dispute');
    disputeBtn.setAttribute('aria-pressed', 'false');

    controls.appendChild(confirmBtn);
    controls.appendChild(disputeBtn);

    if (withResolve) {
      // Mark resolved (Task 1, 02-07, D-13/D-15): the third button, appended
      // after Dispute per the Copywriting Contract's reading order. It
      // renders for the reporter and the non-reporter alike; the server's
      // response (via resolutionOutcomeMessage) is what distinguishes D-13's
      // instant path from D-14's threshold-gated one, never the markup.
      var resolveBtn = createVoteButton('vote-btn vote-btn--resolve', 'resolve', 'vote-btn__icon--shield-check', RESOLVE_BUTTON_LABEL);
      controls.appendChild(resolveBtn);

      // The inline destructive confirmation (D-15). Mounted INSIDE
      // .vote-controls, one level deeper than 02-UI-SPEC.md's sketch, which
      // drew it as a sibling with no data-action attributes, so its two
      // buttons are reached by the one delegated listener below rather than
      // needing a second one. Same markup, classes and copy either way; only
      // the nesting differs. Recorded in the SUMMARY as a deliberate
      // divergence.
      //
      // The confirmation is a group named by its question, so a screen reader
      // reads the question before either answer (A16, A63). Cancel comes
      // first in the DOM and takes focus when the group opens, so the safe
      // choice is the first one reached. The question id comes from the block
      // counter, never from the report id.
      var confirmBlock = document.createElement('div');
      confirmBlock.className = 'resolve-confirm';
      confirmBlock.hidden = true;
      var questionId = 'pinalert-resolve-q-' + seq;
      confirmBlock.setAttribute('role', 'group');
      confirmBlock.setAttribute('aria-labelledby', questionId);

      var confirmHeading = document.createElement('p');
      confirmHeading.id = questionId;
      Pinalert.setText(confirmHeading, RESOLVE_CONFIRM_HEADING);
      confirmBlock.appendChild(confirmHeading);

      // The line under the question that tells a reader who has no undo left
      // that this mark cannot be taken back (C53). Hidden until updateVoteBlock
      // finds the server's undos_left at zero. A plain paragraph in the group.
      var confirmLimit = document.createElement('p');
      confirmLimit.className = 'resolve-confirm__limit';
      confirmLimit.hidden = true;
      Pinalert.setText(confirmLimit, TAKE_BACK_LIMIT_CONFIRM_LINE);
      confirmBlock.appendChild(confirmLimit);

      var cancelBtn = document.createElement('button');
      cancelBtn.type = 'button';
      cancelBtn.className = 'vote-btn vote-btn--cancel-resolve';
      cancelBtn.dataset.action = 'cancel-resolve';
      Pinalert.setText(cancelBtn, RESOLVE_CONFIRM_CANCEL_LABEL);
      confirmBlock.appendChild(cancelBtn);

      var affirmBtn = document.createElement('button');
      affirmBtn.type = 'button';
      affirmBtn.className = 'vote-btn vote-btn--confirm-resolve';
      affirmBtn.dataset.action = 'confirm-resolve';
      Pinalert.setText(affirmBtn, RESOLVE_CONFIRM_AFFIRM_LABEL);
      confirmBlock.appendChild(affirmBtn);

      controls.appendChild(confirmBlock);
    }

    // The closed note and the take back block (03.1 D-22). Both live inside
    // the controls container, so a surface that already mounts the controls
    // shows them with no change of its own. They ship hidden and empty;
    // updateVoteBlock fills and reveals them from the report.
    var closedNote = document.createElement('p');
    closedNote.className = 'vote-note vote-closed-note';
    closedNote.hidden = true;
    controls.appendChild(closedNote);

    var takeBack = createTakeBackBlock(reportId);
    controls.appendChild(takeBack.el);

    var error = document.createElement('p');
    error.className = 'vote-error';
    error.setAttribute('role', 'alert');
    error.hidden = true;

    // The slot for the too far sentence. It ships hidden and empty, and is
    // a sibling of the controls, never a child of them.
    var note = document.createElement('p');
    note.className = 'vote-note';
    note.id = 'pinalert-vote-note-' + seq;
    note.hidden = true;

    var block = { controls: controls, note: note, error: error };
    block.confirmLimit = confirmLimit;
    block.closedNote = closedNote;
    block.takeBack = takeBack;

    // One listener on the container, not one per button. Delegation at
    // this level is what lets a future third button be appended with no
    // new wiring.
    controls.addEventListener('click', function (evt) {
      evt.stopPropagation();
      var btn = evt.target.closest('.vote-btn');
      if (!btn) {
        return;
      }
      onControlsClick(block, btn);
    });

    // This listener exists solely to stop the feed row's own keydown
    // handler from also firing on Enter/Space — the browser already
    // synthesises a click from a keyboard activation of a <button>, so
    // casting a vote here too would double-submit.
    controls.addEventListener('keydown', function (evt) {
      if (evt.target.closest('.vote-btn') &&
          (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar')) {
        evt.stopPropagation();
      }
    });

    return block;
  }

  // createTakeBackBlock builds the take back part of the opened report (03.1
  // D-22): a statement, the Undo button, the poster's Reopen button and the
  // undos left line. It is built once, hidden, and updateVoteBlock decides
  // which parts show. The poster's Reopen is the button of the one Reopen
  // builder (createReopenControl), mounted here without that builder's own
  // controls wrapper and error line, so there is no second .vote-controls
  // nested in the first and the one delegated listener of the block reaches
  // it. Every string goes through Pinalert.setText.
  function createTakeBackBlock(reportId) {
    var el = document.createElement('div');
    el.className = 'vote-takeback';
    el.hidden = true;

    var statement = document.createElement('p');
    statement.className = 'vote-note vote-takeback__statement';

    var undoBtn = createVoteButton('vote-btn vote-btn--takeback', 'unresolve', 'vote-btn__icon--rotate-ccw', TAKE_BACK_BUTTON_LABEL);
    undoBtn.setAttribute('aria-label', TAKE_BACK_BUTTON_NAME);
    undoBtn.hidden = true;

    var reopenBtn = createReopenControl(reportId).button;
    reopenBtn.hidden = true;

    var count = document.createElement('p');
    count.className = 'vote-note vote-takeback__count';

    el.appendChild(statement);
    el.appendChild(undoBtn);
    el.appendChild(reopenBtn);
    el.appendChild(count);
    return { el: el, statement: statement, undoBtn: undoBtn, reopenBtn: reopenBtn, count: count };
  }

  // isReportFaded says whether a report has run out its time, on the server's
  // clock (the same comparison formatFade makes). A report in the past view is
  // faded by definition; a report with no readable expires_at is never called
  // faded here, so a missing field cannot hide a control by itself.
  function isReportFaded(report) {
    if (!report) {
      return false;
    }
    if (report.view === 'past') {
      return true;
    }
    var expires = new Date(report.expires_at).getTime();
    if (!isFinite(expires)) {
      return false;
    }
    return expires <= Pinalert.serverNow();
  }

  // takeBackState reads only the report's own fields and decides which take
  // back control, if any, the viewer sees. It never computes a limit: the
  // server sends undos_left and refuses a third undo regardless (D-22, D-28).
  //   undo          : the viewer's mark closed the report, undos left
  //   undo-waiting  : the viewer's mark is waiting for agreement, undos left
  //   used          : the viewer's mark stands and no undo is left
  //   reopen        : the poster, report closed by other people, undos left
  //   reopen-used   : the same with none left
  //   none          : nothing, and always nothing for a faded report
  function takeBackState(report) {
    if (!report || isReportFaded(report) || typeof report.undos_left !== 'number') {
      return 'none';
    }
    var left = report.undos_left;
    var finished = report.view === 'resolved' || report.view === 'past';
    if (report.your_resolution === 'resolve') {
      if (left > 0) {
        return finished ? 'undo' : 'undo-waiting';
      }
      return 'used';
    }
    if (report.is_own_report === true && report.view === 'resolved') {
      return left > 0 ? 'reopen' : 'reopen-used';
    }
    return 'none';
  }

  // undosLeftLine is C51 for a count, "1 undo left" in the singular.
  function undosLeftLine(left) {
    if (left === 1) {
      return '1 undo left on this report.';
    }
    return String(left) + ' undos left on this report.';
  }

  // applyTakeBackBlock shows the finished report rule and the take back block
  // for one report. It reads the report only, never the busy state, and it
  // never assigns the native disabled property (setBlockBusy owns it). Nothing
  // is disabled instead of hidden: a control that does not apply is hidden, as
  // the own report rule removes its buttons.
  function applyTakeBackBlock(block, report) {
    var state = takeBackState(report);
    var finished = report.view === 'resolved' || report.view === 'past';
    var faded = isReportFaded(report);
    var confirmBtn = block.controls.querySelector('.vote-btn--confirm');
    var disputeBtn = block.controls.querySelector('.vote-btn--dispute');
    var resolveBtn = block.controls.querySelector('.vote-btn--resolve');
    var confirmBlock = block.controls.querySelector('.resolve-confirm');
    var hideResolve = finished || state === 'undo-waiting' || state === 'used';
    var confirmOpen = !!confirmBlock && !confirmBlock.hidden;
    var focusWasInConfirm = false;

    // A confirmation left open by a report that has just closed or whose
    // mark has just been recorded closes by itself. Focus that was inside it
    // moves to the take back button below when that can take it, so it never
    // falls to the page body.
    if (confirmOpen && hideResolve) {
      focusWasInConfirm = confirmBlock.contains(document.activeElement);
      confirmBlock.hidden = true;
      confirmOpen = false;
    }

    // While the confirmation is open the three primary buttons are hidden by
    // it, and a poll must not unhide them (a render never touches the open
    // confirmation's own state).
    if (!confirmOpen) {
      if (confirmBtn) {
        confirmBtn.hidden = finished;
      }
      if (disputeBtn) {
        disputeBtn.hidden = finished;
      }
      if (resolveBtn) {
        resolveBtn.hidden = hideResolve;
      }
    }

    // The line under the confirmation question: shown when the viewer has no
    // undo left on this report, from the server's own count.
    if (block.confirmLimit) {
      block.confirmLimit.hidden = !(typeof report.undos_left === 'number' && report.undos_left === 0);
    }

    // The closed note replaces the vote buttons of a finished report.
    if (finished) {
      Pinalert.setText(block.closedNote, faded ? CLOSED_NOTE_EXPIRED : CLOSED_NOTE_RESOLVED);
      block.closedNote.hidden = false;
    } else {
      Pinalert.setText(block.closedNote, '');
      block.closedNote.hidden = true;
    }

    var tb = block.takeBack;
    if (state === 'none') {
      tb.el.hidden = true;
      tb.undoBtn.hidden = true;
      tb.reopenBtn.hidden = true;
      Pinalert.setText(tb.statement, '');
      Pinalert.setText(tb.count, '');
      return;
    }

    var statement = TAKE_BACK_STATEMENT;
    if (state === 'undo-waiting' || (state === 'used' && !finished)) {
      statement = TAKE_BACK_STATEMENT_WAITING;
    } else if (state === 'reopen' || state === 'reopen-used') {
      statement = TAKE_BACK_STATEMENT_POSTER;
    }
    Pinalert.setText(tb.statement, statement);
    tb.undoBtn.hidden = !(state === 'undo' || state === 'undo-waiting');
    tb.reopenBtn.hidden = state !== 'reopen';
    if (state === 'used' || state === 'reopen-used') {
      Pinalert.setText(tb.count, TAKE_BACK_USED_MESSAGE);
    } else {
      Pinalert.setText(tb.count, undosLeftLine(report.undos_left));
    }
    tb.el.hidden = false;
    if (focusWasInConfirm && canTakeFocus(tb.undoBtn)) {
      tb.undoBtn.focus();
    }
  }

  // applyOwnReportRule removes the reporter's own Confirm/Dispute buttons
  // from the DOM rather than leaving them present but non-interactive
  // (D-03) — a UI courtesy layered on the server's enforced refusal
  // (02-03b), never a replacement for it. Runs on every call, including
  // every 30-second poll, so it must be idempotent: it queries the buttons
  // fresh each time and tolerates their already being gone.
  function applyOwnReportRule(block, report) {
    block.isOwnReport = !!report.is_own_report;
    block.lastReport = report;
    if (report.is_own_report) {
      var confirmBtn = block.controls.querySelector('.vote-btn--confirm');
      var disputeBtn = block.controls.querySelector('.vote-btn--dispute');
      if (confirmBtn) {
        confirmBtn.remove();
      }
      if (disputeBtn) {
        disputeBtn.remove();
      }
    }

    var hasAnyButton = block.controls.querySelector('.vote-btn') !== null;
    block.controls.hidden = !hasAnyButton;
  }

  // updateVoteBlock writes aria-pressed on both buttons from
  // report.your_vote — rewriting both on every call, since writing only
  // the newly active one leaves a stale pressed state on the other after
  // a vote change (D-02) — and applies the own-report rule above. It never
  // reads or writes the busy state; see the next function's own doc
  // comment for why that separation matters.
  function updateVoteBlock(block, report) {
    // The saved-but-not-refreshed sentence ends with the first render that
    // follows a good fetch. A render of stale rows, such as the map redrawing
    // during a failed poll, leaves it in place.
    if (block.refreshNotice && Pinalert.state.status === 'ok') {
      clearVoteError(block);
    }
    applyOwnReportRule(block, report);

    var confirmBtn = block.controls.querySelector('.vote-btn--confirm');
    var disputeBtn = block.controls.querySelector('.vote-btn--dispute');
    if (confirmBtn) {
      confirmBtn.setAttribute('aria-pressed', report.your_vote === 'confirm' ? 'true' : 'false');
    }
    if (disputeBtn) {
      disputeBtn.setAttribute('aria-pressed', report.your_vote === 'dispute' ? 'true' : 'false');
    }
    applyTakeBackBlock(block, report);
    var hintWasShowing = !!block.note && !block.note.hidden;
    // A finished report offers no vote, so it can be neither too far to vote
    // on nor marked so: the too far sentence is cleared under "voting is off".
    if (report.view === 'resolved' || report.view === 'past') {
      clearDistanceHint(block);
    } else {
      applyDistanceHint(block, report);
    }
    clearRefusalWithHint(block, hintWasShowing);
  }

  // setBlockBusy is the sole owner of the busy state on a vote block: it
  // toggles the interactive attribute that takes every button in the
  // block out of the tab order and pointer-event path while a vote is in
  // flight, plus aria-busy on the container itself. No label change: the
  // Copywriting Contract supplies no in-flight string for Confirm/Dispute
  // and states outright that their labels never change, so the busy
  // treatment is carried entirely by this attribute and aria-busy.
  function setBlockBusy(block, busy) {
    var btns = block.controls.querySelectorAll('.vote-btn');
    for (var i = 0; i < btns.length; i++) {
      btns[i].disabled = busy;
    }
    if (busy) {
      block.controls.setAttribute('aria-busy', 'true');
    } else {
      block.controls.removeAttribute('aria-busy');
    }
  }

  // Reads the cached voter fix and nothing else, for the too far hint. It
  // never asks the browser for a position, never queries the permission and
  // never writes the cache: the silent refresh of the vote path keeps the
  // cache current. A browser that throws on storage access gives no fix.
  function peekVoterLocation() {
    // On the Demo page the pretend position is always known and always current,
    // so the too far hint judges every report from it (plan 05-13). No storage
    // is read.
    var fixed = fixedPosition();
    if (fixed !== null) {
      return { latitude: fixed.lat, longitude: fixed.lon, at: Date.now() };
    }
    try {
      return parseVoterLocation(sessionStorage.getItem(VOTER_LOCATION_CACHE_KEY));
    } catch (e) {
      return null;
    }
  }

  // The vote radius in kilometres, read straight from the page shell's
  // attribute. A missing, empty, unreadable or zero value gives null, which
  // means no hint. There is no default number here on purpose (D-22).
  function readVoteRadiusKm() {
    var shell = document.getElementById('app-shell');
    if (!shell) {
      return null;
    }
    var raw = shell.getAttribute('data-vote-radius-km');
    if (raw === null || raw === '') {
      return null;
    }
    var radius = Number(raw);
    if (isFinite(radius) && radius > 0) {
      return radius;
    }
    return null;
  }

  // One great circle distance in kilometres, the same earth radius as the
  // server's. It is the only geometry in the browser and it grants nothing.
  function greatCircleKm(lat1, lon1, lat2, lon2) {
    var toRad = Math.PI / 180;
    var dLat = (lat2 - lat1) * toRad;
    var dLon = (lon2 - lon1) * toRad;
    var a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(lat1 * toRad) * Math.cos(lat2 * toRad) *
      Math.sin(dLon / 2) * Math.sin(dLon / 2);
    a = Math.min(1, Math.max(0, a));
    return 2 * 6371 * Math.asin(Math.sqrt(a));
  }

  // Removes the too far marks from the three hint buttons and empties and
  // hides the note. A node that an aria reference points at is still read
  // out, so the note is emptied as well as hidden.
  function clearDistanceHint(block) {
    HINT_BUTTON_SELECTORS.forEach(function (selector) {
      var btn = block.controls.querySelector(selector);
      if (btn) {
        btn.removeAttribute('aria-disabled');
        btn.removeAttribute('data-too-far');
        btn.removeAttribute('aria-describedby');
      }
    });
    if (block.note) {
      Pinalert.setText(block.note, '');
      block.note.hidden = true;
    }
  }

  // Marks Confirm, Dispute and Mark resolved too far, with the reason as
  // visible text in the note, only when the radius is known, the cached fix
  // is younger than the hint bound and the report lies strictly farther than
  // the radius. Every other case clears the marks, so the hint fails open and
  // the first tap asks for location as before. The reporter's own report is
  // never marked. Marked buttons stay focusable. The server refuses far votes
  // on its own, so this grants and decides nothing (D-01, D-22). The optional
  // third argument is a fix the caller has just taken (latitude, longitude and
  // capture time): the mark is then computed from it and not from the session
  // cache, because a coarse fix is never cached (WR-07) and the tap that took
  // it must still be judged by it (WR-03).
  function applyDistanceHint(block, report, justTaken) {
    if (report.is_own_report || !block.note) {
      clearDistanceHint(block);
      return;
    }
    var radiusKm = readVoteRadiusKm();
    var fix = justTaken || peekVoterLocation();
    if (radiusKm === null || fix === null || !isFreshVoterLocation(fix, VOTER_LOCATION_HINT_MS)) {
      clearDistanceHint(block);
      return;
    }
    var distanceKm = greatCircleKm(fix.latitude, fix.longitude, report.latitude, report.longitude);
    if (!isFinite(distanceKm)) {
      clearDistanceHint(block);
      return;
    }
    if (distanceKm > radiusKm) {
      HINT_BUTTON_SELECTORS.forEach(function (selector) {
        var btn = block.controls.querySelector(selector);
        if (btn) {
          btn.setAttribute('aria-disabled', 'true');
          btn.setAttribute('data-too-far', 'true');
          btn.setAttribute('aria-describedby', block.note.id);
        }
      });
      Pinalert.setText(block.note, TOO_FAR_LEAD + String(radiusKm) + TOO_FAR_TAIL);
      block.note.hidden = false;
    } else {
      clearDistanceHint(block);
    }
  }

  // knownPosition is the position a flag carries (quick 261117-vvb): the same
  // cached fix a vote reuses without asking, while it is younger than
  // VOTER_LOCATION_STALE_MAX_MS, as { latitude, longitude }, or null. It never
  // asks the browser, never queries the permission and never writes the cache,
  // so flagging never causes a location prompt. On the Demo page it is the
  // pretend position, like every vote there.
  function knownPosition() {
    var fix = peekVoterLocation();
    if (fix === null || !isFreshVoterLocation(fix, VOTER_LOCATION_STALE_MAX_MS)) {
      return null;
    }
    if (typeof fix.latitude !== 'number' || typeof fix.longitude !== 'number' ||
        !isFinite(fix.latitude) || !isFinite(fix.longitude)) {
      return null;
    }
    return { latitude: fix.latitude, longitude: fix.longitude };
  }

  // farFromCachedFix says whether a list row shows the Too far to vote fact
  // (03.1 D-14). It keeps every guard of applyDistanceHint so the row and the
  // opened report agree: the reporter's own report, an unknown radius, no
  // cached fix, a fix older than the hint bound and an unreadable distance all
  // answer false. It reads the cached fix only. It never asks the browser for
  // a position, never queries the permission and never writes the cache, so a
  // row cannot cause a location prompt. The server still refuses far votes.
  function farFromCachedFix(report) {
    if (!report || report.is_own_report) {
      return false;
    }
    var radiusKm = readVoteRadiusKm();
    var fix = peekVoterLocation();
    if (radiusKm === null || fix === null || !isFreshVoterLocation(fix, VOTER_LOCATION_HINT_MS)) {
      return false;
    }
    var distanceKm = greatCircleKm(fix.latitude, fix.longitude, report.latitude, report.longitude);
    return isFinite(distanceKm) && distanceKm > radiusKm;
  }

  // showVoteError writes message into the block's error paragraph and
  // reveals it. Goes through Pinalert.setText even though the message may
  // be server-authored (T-01-03: the discipline is about the sink, not
  // the author).
  function showVoteError(block, message) {
    stopVoteWait(block);
    Pinalert.setText(block.error, message);
    block.error.hidden = false;
  }

  function stopVoteWait(block) {
    if (block.waitTimer) {
      window.clearInterval(block.waitTimer);
      block.waitTimer = null;
      block.error.setAttribute('role', 'alert');
    }
  }

  // showVoteWait (owner, 2026-12-08: "make it 1 minutes with timer and once
  // the timer is done it should disappear"): the wait phrase becomes an m:ss
  // timer and the line goes when the wait ends. While it counts the line is no
  // alert, so the sentence is read once.
  function showVoteWait(block, message, seconds) {
    var phrase = Pinalert.formatWait(seconds);
    var at = message.indexOf(phrase);
    var until = Date.now() + Math.ceil(seconds) * 1000;
    if (at === -1 || !(seconds > 0)) {
      return;
    }
    block.waitTimer = window.setInterval(function () {
      var left = Math.ceil((until - Date.now()) / 1000);
      if (left <= 0) {
        clearVoteError(block);
        return;
      }
      block.error.removeAttribute('role');
      Pinalert.setText(block.error, message.slice(0, at) + Math.floor(left / 60) + ':' + (left % 60 < 10 ? '0' : '') + (left % 60) + message.slice(at + phrase.length));
    }, 1000);
  }

  function clearVoteError(block) {
    stopVoteWait(block);
    block.error.hidden = true;
    Pinalert.setText(block.error, '');
    block.refreshNotice = false;
    block.refusedTooFar = false;
  }

  // clearRefusalWithHint removes the earlier too far refusal line together
  // with the hint (A8, D-22). When the hint was showing before a render, is
  // hidden after it, and the error line holds the server's too far refusal,
  // the line goes. Every other message sharing the line is left alone.
  function clearRefusalWithHint(block, hintWasShowing) {
    if (hintWasShowing && block.note && block.note.hidden && block.refusedTooFar) {
      clearVoteError(block);
    }
  }

  // showSavedButNotRefreshed is what a row shows when the server answered 200
  // to a vote and the refetch after it then failed. The 200 is the server's own
  // word that the vote was recorded, so for Confirm and Dispute the row takes
  // the pressed state from the action that was just recorded, in the store as
  // well so that a later render of the stale data does not undo it. Counters are
  // not touched: they stay as the server last sent them, and the plain sentence
  // beside the buttons says they may be out of date. The sentence goes away on
  // the next render that follows a good fetch (updateVoteBlock).
  function showSavedButNotRefreshed(block, action) {
    if (action === 'confirm' || action === 'dispute') {
      var reports = Pinalert.state.reports || [];
      for (var i = 0; i < reports.length; i++) {
        if (String(reports[i].id) === String(block.controls.dataset.reportId)) {
          reports[i].your_vote = action;
          updateVoteBlock(block, reports[i]);
          break;
        }
      }
    }
    showVoteError(block, VOTE_SAVED_REFRESH_FAILED_MESSAGE);
    block.refreshNotice = true;
  }

  // openResolveConfirm implements D-15's inline destructive confirmation:
  // hides the three primary buttons via the hidden attribute, reveals
  // .resolve-confirm, and moves focus to Cancel, the safe answer (A16).
  // Never touches `disabled` — setBlockBusy remains its sole owner (see its
  // own doc comment), which is what keeps a background poll landing
  // mid-flight from re-enabling a button whose vote is in the air.
  function openResolveConfirm(block) {
    var confirmBlock = block.controls.querySelector('.resolve-confirm');
    if (!confirmBlock) {
      return;
    }
    var primaryBtns = block.controls.querySelectorAll(
      '.vote-btn--confirm, .vote-btn--dispute, .vote-btn--resolve'
    );
    for (var i = 0; i < primaryBtns.length; i++) {
      primaryBtns[i].hidden = true;
    }
    confirmBlock.hidden = false;
    var cancelBtn = block.controls.querySelector('.vote-btn--cancel-resolve');
    if (cancelBtn) {
      cancelBtn.focus();
    }
  }

  // closeResolveConfirm reverses openResolveConfirm. Same `disabled`
  // discipline as above — this function never touches it either. It also
  // never moves focus: each caller decides where focus goes next (A52).
  function closeResolveConfirm(block) {
    var primaryBtns = block.controls.querySelectorAll(
      '.vote-btn--confirm, .vote-btn--dispute, .vote-btn--resolve'
    );
    for (var i = 0; i < primaryBtns.length; i++) {
      primaryBtns[i].hidden = false;
    }
    var confirmBlock = block.controls.querySelector('.resolve-confirm');
    if (!confirmBlock) {
      return;
    }
    confirmBlock.hidden = true;
  }

  // setVoteButtonLabel writes the visible word of a vote button into its
  // label span. It never writes on the button itself, because the text
  // setter replaces every child and would delete the icon span.
  function setVoteButtonLabel(button, text) {
    if (!button) {
      return;
    }
    var label = button.querySelector('.vote-btn__label');
    if (label) {
      Pinalert.setText(label, text);
    }
  }

  // createVoteButton builds one icon plus word vote button: an aria-hidden
  // icon span, then a label span holding the word, so a screen reader hears
  // the word alone. The icon modifier class is a literal passed by the
  // builders (check, ban, shield-check or rotate-ccw), never report data.
  // The icon span carries no shared glyph base class: the vote button icon
  // rule in the stylesheet repeats its own mask base.
  function createVoteButton(className, action, iconClass, labelText) {
    var button = document.createElement('button');
    button.type = 'button';
    button.className = className;
    button.dataset.action = action;

    var icon = document.createElement('span');
    icon.className = 'vote-btn__icon ' + iconClass;
    icon.setAttribute('aria-hidden', 'true');

    var label = document.createElement('span');
    label.className = 'vote-btn__label';

    button.appendChild(icon);
    button.appendChild(label);
    setVoteButtonLabel(button, labelText);
    return button;
  }

  // createReopenControl is the one Reopen builder the Activity page uses
  // (D-20, A64). It returns the controls, the button and the error line, with
  // no note, because Reopen never shows the too far state (A66), and with no
  // listener, because the Activity page attaches its own single delegated
  // one. setBlockBusy and showVoteError work on the returned object
  // unchanged.
  function createReopenControl(reportId) {
    var controls = document.createElement('div');
    controls.className = 'vote-controls';
    controls.dataset.reportId = String(reportId);

    var reopenBtn = createVoteButton('vote-btn vote-btn--reopen', 'reopen', 'vote-btn__icon--rotate-ccw', REOPEN_BUTTON_LABEL);
    controls.appendChild(reopenBtn);

    var error = document.createElement('p');
    error.className = 'vote-error';
    error.setAttribute('role', 'alert');
    error.hidden = true;

    return { controls: controls, button: reopenBtn, error: error };
  }

  // isDisplayed is true only for an element that is attached to the page and
  // has at least one layout box, so it is false for anything inside a pane
  // that is not shown.
  function isDisplayed(el) {
    return !!(el && el.isConnected && el.getClientRects().length > 0);
  }

  // canTakeFocus is true when the element is shown, not hidden and not
  // natively disabled. It only reads those properties. Focus is never
  // relied on for an element that cannot take it.
  function canTakeFocus(el) {
    return isDisplayed(el) && !el.hidden && !el.disabled;
  }

  // focusIsLost is true when focus sits on nothing useful: no active
  // element, the page body, or anywhere inside scope (the controls or the
  // row that is about to go away or was just closed).
  function focusIsLost(scope) {
    var active = document.activeElement;
    return !active || active === document.body || (!!scope && scope.contains(active));
  }

  // focusResolveButton puts focus on this block's Mark resolved when it can
  // take it. Used by the Cancel path and by the cancel hook for Escape.
  function focusResolveButton(block) {
    var resolveBtn = block.controls.querySelector('.vote-btn--resolve');
    if (canTakeFocus(resolveBtn)) {
      resolveBtn.focus();
    }
  }

  // captureVoteOrigin records where a vote started: the report id, whether
  // the controls sit in the map popup or in a feed row, and the controls
  // node itself. A map redraw can replace that node while the vote is in
  // flight, so later steps look the live node up again from this record.
  function captureVoteOrigin(block) {
    var inPopup = block.controls.closest('.leaflet-popup') !== null;
    return {
      reportId: block.controls.dataset.reportId,
      surface: inPopup ? 'popup' : 'row',
      controls: block.controls
    };
  }

  // isInOpenPopup says whether the controls sit in a map popup that is still
  // open. map.js sets data-popup-open on the popup element when it opens and
  // clears it synchronously when it closes, which the render does for a
  // retracted report before the refetch resolves. Leaflet then keeps the
  // closing node attached for a 200 ms fade, so isConnected alone would call
  // that dying popup live. The mark is the truthful signal at that moment, and
  // reading it needs no timer, animation event or style.
  function isInOpenPopup(controls) {
    var popup = controls.closest('.leaflet-popup');
    return popup !== null && popup.getAttribute('data-popup-open') === 'true';
  }

  // findLiveControls returns the controls node to focus into: the original
  // one while it is still attached, else the first attached vote controls
  // with the same report id on the same surface, else null. A popup that
  // map.js has marked closed is not live even while its node stays attached
  // for the fade. Ids are compared as strings and are never built into a
  // selector.
  function findLiveControls(origin) {
    var wantPopup = origin.surface === 'popup';
    if (origin.controls.isConnected && (!wantPopup || isInOpenPopup(origin.controls))) {
      return origin.controls;
    }
    var all = document.querySelectorAll('.vote-controls');
    for (var i = 0; i < all.length; i++) {
      var inPopup = all[i].closest('.leaflet-popup') !== null;
      if (all[i].dataset.reportId === origin.reportId && inPopup === wantPopup &&
          (!wantPopup || isInOpenPopup(all[i]))) {
        return all[i];
      }
    }
    return null;
  }

  // findFeedRow returns the feed row for a report id, or null. String
  // comparison only, no selector built from the id.
  function findFeedRow(reportId) {
    var rows = document.querySelectorAll('.report-row');
    for (var i = 0; i < rows.length; i++) {
      if (rows[i].dataset.reportId === reportId) {
        return rows[i];
      }
    }
    return null;
  }

  // captureRemovalFocus records the neighbours of the report's list row and
  // the map container before a resolve can remove the report. For a vote
  // from the popup, the list row is the row of the same report, found by id.
  function captureRemovalFocus(origin) {
    var row = null;
    if (origin.surface === 'row' && origin.controls.isConnected) {
      row = origin.controls.closest('.report-row');
    } else {
      row = findFeedRow(origin.reportId);
    }
    var map = origin.controls.closest('.leaflet-container') || document.querySelector('.leaflet-container');
    return {
      row: row,
      next: row ? row.nextElementSibling : null,
      prev: row ? row.previousElementSibling : null,
      map: map
    };
  }

  // focusAfterRetract moves focus when a resolve took the report out of the
  // feed and focus was lost with it (A52). From the popup it goes to the map
  // container. From the list it goes to the row that took the place, else
  // the previous row, else the sheet handle, else the empty state, which is
  // made focusable for the purpose. Nothing is announced.
  function focusAfterRetract(origin, removal) {
    if (!focusIsLost(origin.controls) && !focusIsLost(removal.row)) {
      return;
    }
    if (origin.surface === 'popup' && canTakeFocus(removal.map)) {
      removal.map.focus();
      return;
    }
    var neighbours = [removal.next, removal.prev];
    for (var i = 0; i < neighbours.length; i++) {
      var candidate = neighbours[i];
      if (candidate && candidate.classList.contains('report-row') && canTakeFocus(candidate)) {
        candidate.focus();
        return;
      }
    }
    // The strip link of the tab that is showing: the strip always exists on
    // a report page, so focus lands on a real control and never on the body
    // (03.1 UI-SPEC, ending on the tab strip). It is found by its selector.
    var tabLink = currentTabLink();
    if (canTakeFocus(tabLink)) {
      tabLink.focus();
      return;
    }
    var toggle = document.getElementById('sheet-handle');
    if (canTakeFocus(toggle)) {
      toggle.focus();
      return;
    }
    var emptyStates = [
      document.getElementById('feed-empty'),
      document.getElementById('feed-empty-history'),
      document.getElementById('disputed-empty'),
      document.getElementById('confirmed-empty'),
      document.getElementById('filter-empty')
    ];
    for (var j = 0; j < emptyStates.length; j++) {
      if (isDisplayed(emptyStates[j])) {
        emptyStates[j].setAttribute('tabindex', '-1');
        emptyStates[j].focus();
        return;
      }
    }
  }

  // focusAfterVote runs once a vote is released, after the refetch has
  // redrawn both surfaces. If the controls are still on the page, the button
  // that matches the action takes focus back, but only when focus fell to
  // the body or is still on a hidden button. If the controls are gone, the
  // report left the feed, which is read here from the live page and not
  // from the response, and the removal steps apply when the vote was a
  // resolve.
  function focusAfterVote(origin, action, removal) {
    var selector = RELEASE_FOCUS_SELECTORS[action];
    if (!selector) {
      return;
    }
    var live = findLiveControls(origin);
    if (live) {
      var target = live.querySelector(selector);
      // A resolve that is still waiting for agreement replaces Mark resolved
      // with the take back block, so the Undo button takes the focus instead.
      if (!canTakeFocus(target) && action === 'confirm-resolve') {
        target = live.querySelector('.vote-btn--takeback');
      }
      if (canTakeFocus(target) && focusIsLost(origin.controls)) {
        target.focus();
      }
      return;
    }
    if (removal) {
      focusAfterRetract(origin, removal);
    }
  }

  // cancelResolveConfirm closes an open confirmation inside container by the
  // Cancel path, sends nothing, puts focus on that block's Mark resolved and
  // returns true. It returns false when no confirmation is open, and when
  // the block is busy: Cancel is natively disabled while a resolve is in
  // flight, so that path does not exist then. Plan 03-13's one key listener
  // calls this hook.
  function cancelResolveConfirm(container) {
    if (!container || typeof container.querySelector !== 'function') {
      return false;
    }
    var open = container.querySelector('.resolve-confirm:not([hidden])');
    if (!open) {
      return false;
    }
    var controls = open.closest('.vote-controls');
    if (!controls || controls.getAttribute('aria-busy') === 'true') {
      return false;
    }
    var block = { controls: controls };
    closeResolveConfirm(block);
    focusResolveButton(block);
    return true;
  }

  // resolutionOutcomeMessage (Task 1, 02-07) is the only place in the
  // client that DECIDES whether a resolution vote took effect (D-13,
  // D-16 amended): it reads result's visibility field and returns one of
  // four fixed Copywriting Contract strings, branching on nothing else —
  // no identity check, no threshold arithmetic, no is_own_report read.
  // The resolve path below — which genuinely has two possible outcomes —
  // is this function's caller. The reopen branches are retained for
  // API-consistency with castVote's generic outcome handling, per
  // 02-UI-SPEC.md's amended Reopen section; 02-07 Task 3's Activity page
  // does NOT call this function, because there a reopen has exactly one
  // outcome (D-16 amended 2026-09-15).
  function resolutionOutcomeMessage(action, result) {
    var retracted = !!(result && result.visibility === RETRACTED_VISIBILITY_SLUG);
    if (action === 'resolve') {
      return retracted ? RESOLVE_SUCCEEDED_TOAST : RESOLVE_PENDING_TOAST;
    }
    return retracted ? REOPEN_PENDING_TOAST : REOPEN_SUCCEEDED_TOAST;
  }

  // refreshHintThenRetry is what a tap on a button marked too far does
  // (WR-03). The mark comes from a cached fix that may be minutes old, and
  // nothing else rewrites that cache while the mark blocks every tap, so a
  // voter who has walked closer would be locked out. The tap therefore asks
  // for one fresh fix (silent: it never prompts), recomputes the mark from the
  // coordinates that fix resolved with and goes on with the original tap only
  // if the button is no longer marked. The tap sends those same coordinates and
  // takes no second fix. The fix is used even when it was too coarse to be
  // cached (WR-07), so a voter indoors is not locked out by an older, far fix
  // that is still in the cache. If no fix can be taken, or the voter is still
  // too far, the mark stays and nothing is sent. The server remains the only
  // judge of every vote.
  function refreshHintThenRetry(block, button) {
    if (block.hintRefreshing) {
      return;
    }
    // While the server's wait for this report and vote kind still runs, the
    // tap is answered with that sentence and no position is read at all.
    var tappedAction = button.dataset.action === 'confirm-resolve' ? 'resolve' : button.dataset.action;
    var pendingWait = knownVoteWait(block.controls.dataset.reportId, tappedAction);
    if (pendingWait) {
      showVoteError(block, pendingWait.fieldMessage);
      return;
    }
    block.hintRefreshing = true;
    getVoterLocation({ fresh: true }).then(function (coords) {
      block.hintRefreshing = false;
      if (!block.lastReport) {
        return;
      }
      var taken = { latitude: coords.latitude, longitude: coords.longitude, at: Date.now() };
      var hintWasShowing = !!block.note && !block.note.hidden;
      applyDistanceHint(block, block.lastReport, taken);
      clearRefusalWithHint(block, hintWasShowing);
      if (button.getAttribute('aria-disabled') !== 'true') {
        onControlsClick(block, button, taken);
      }
    }, function () {
      block.hintRefreshing = false;
    });
  }

  // onControlsClick is the only place D-04 is implemented: nothing about
  // the block's rendering changes until the server has answered. The
  // resolve/cancel-resolve branches (Task 1, 02-07) short-circuit before
  // any of that: opening or closing the inline confirmation posts nothing
  // and reads no location. The optional third argument is the fix that
  // refreshHintThenRetry just took for this tap, handed on to castVote.
  function onControlsClick(block, button, taken) {
    if (/^(confirm|dispute)$/.test(button.dataset.action) && button.getAttribute('aria-pressed') === 'true') {
      Pinalert.showToast(button.dataset.action === 'confirm' ? ALREADY_CONFIRMED_MESSAGE : ALREADY_DISPUTED_MESSAGE);
      return;
    }
    // A button marked too far sends no vote. The tap refreshes the fix and
    // the mark first, and the vote follows only if the mark is gone (WR-03).
    if (button.getAttribute('aria-disabled') === 'true') {
      refreshHintThenRetry(block, button);
      return;
    }
    var action = button.dataset.action;

    if (action === 'resolve') {
      openResolveConfirm(block);
      return;
    }
    if (action === 'cancel-resolve') {
      closeResolveConfirm(block);
      focusResolveButton(block);
      return;
    }
    // The take back and the poster's Reopen are the two buttons of the take
    // back block (03.1 D-22). They need no location and have their own busy
    // label, error line and focus steps, so they leave this flow here.
    if (action === 'unresolve' || action === 'reopen') {
      onTakeBackClick(block, button);
      return;
    }

    clearVoteError(block);
    setBlockBusy(block, true);

    var reportId = block.controls.dataset.reportId;
    var origin = captureVoteOrigin(block);
    var removal = null;
    // confirm-resolve is a UI-only dispatch key (never a member of
    // VOTE_ACTIONS) — its transport action is the ordinary 'resolve'
    // castVote already accepts, unchanged.
    var isResolveAffirm = action === 'confirm-resolve';
    var transportAction = isResolveAffirm ? 'resolve' : action;
    var affirmBtn = isResolveAffirm
      ? block.controls.querySelector('.vote-btn--confirm-resolve')
      : null;
    // The in-flight label swap targets the affirm button AFTER
    // setBlockBusy(block, true) above, never before, so the label and the
    // disabled attribute are never applied out of order.
    if (affirmBtn) {
      Pinalert.setText(affirmBtn, RESOLVE_BUTTON_LABEL_IN_FLIGHT);
    }

    var resolveResult = null;
    castVote(reportId, transportAction, { ownReport: block.isOwnReport === true, location: taken }).then(function (result) {
      if (isResolveAffirm) {
        resolveResult = result;
        removal = captureRemovalFocus(origin);
        closeResolveConfirm(block);
        Pinalert.showToast(resolutionOutcomeMessage('resolve', result), resolveToastAction(reportId, result));
      }
      // Keep the block busy across the refetch: releasing it before the
      // re-render would show buttons that still carry the pre-vote state
      // for the duration of the round trip, exactly the optimistic-
      // looking window D-04 forbids. The re-render is what applies the
      // server's your_vote — this module never assigns it itself. D-12's
      // removal of a newly-retracted report from the feed/map happens
      // here too, via this same refetch, never a local DOM removal.
      return Pinalert.fetchReports({ afterWrite: true });
    }).then(function () {
      if (affirmBtn) {
        Pinalert.setText(affirmBtn, RESOLVE_CONFIRM_AFFIRM_LABEL);
      }
      setBlockBusy(block, false);
      // fetchReports never rejects. A failed refetch shows up as the store's
      // error status, and the row must then say the vote was saved (WR-08).
      if (Pinalert.state.status === 'error') {
        showSavedButNotRefreshed(block, action);
      }
      focusAfterVote(origin, action, removal);
      // The skippable star box (plan 09-17), after the refetch so a report the
      // resolve just closed, whose card is gone by now, shows no box.
      if (isResolveAffirm) {
        offerRateBox(block, reportId, resolveResult);
      }
    }).catch(function (err) {
      // Order is load-bearing here: clear busy BEFORE closing the
      // confirmation. Closing sets hidden on the two confirmation
      // buttons; clearing disabled afterwards would mean the restored
      // three-button row was re-enabled while the still-disabled
      // confirmation buttons were the ones being cleared, leaving a row
      // that looks normal and cannot be tapped.
      setBlockBusy(block, false);
      if (affirmBtn) {
        Pinalert.setText(affirmBtn, RESOLVE_CONFIRM_AFFIRM_LABEL);
      }
      if (isResolveAffirm) {
        closeResolveConfirm(block);
      }
      showVoteError(block, (err && err.fieldMessage) || GENERIC_FAILURE_MESSAGE);
      if (err && err.field === 'rate_vote_change' && err.fieldMessage) {
        showVoteWait(block, err.fieldMessage, err.retryAfterSeconds);
      }
      block.refusedTooFar = !!(err && err.field === 'location');
      focusAfterVote(origin, action, null);
    });
  }

  // currentTabLink is the Show button of the list head (Phase 3.4 replaced the
  // tab strip with it), found by its id, or null. The button is feed.js's and
  // show-menu.js's; this module only reads it. The old name stays so the
  // focus order below reads as it always did.
  function currentTabLink() {
    return document.getElementById('show-button');
  }

  // takeBackSuccessMessage is C56 when the take back reopened a report that
  // had closed, and C57 in every other case: a mark that was only waiting, or
  // a report that stays closed because other people also marked it. It reads
  // the server's answer and predicts nothing (D-04).
  function takeBackSuccessMessage(wasClosed, result) {
    var stillClosed = !!(result && result.visibility === RETRACTED_VISIBILITY_SLUG);
    return wasClosed && !stillClosed ? TAKE_BACK_SUCCEEDED_CLOSED_TOAST : TAKE_BACK_SUCCEEDED_WAITING_TOAST;
  }

  // takeBackErrorMessage picks the line under the block: C54 when the server
  // sent nothing usable, C55 for the expired refusal, and any other server
  // sentence exactly as sent.
  function takeBackErrorMessage(err) {
    var message = err && err.fieldMessage;
    if (!message || message === GENERIC_FAILURE_MESSAGE) {
      return TAKE_BACK_ERROR_MESSAGE;
    }
    if (message === SERVER_EXPIRED_REFUSAL) {
      return TAKE_BACK_FADED_MESSAGE;
    }
    return message;
  }

  // answeredByServer is true for an error the server sent (a 409 refusal, the
  // expired refusal, any other refused take back): postVote gives those a
  // field. A transport failure has none, and there is no newer state to read.
  function answeredByServer(err) {
    return !!err && typeof err.field === 'string' && err.field !== '';
  }

  // focusAfterTakeBack runs after a take back or a poster Reopen succeeded and
  // the refetch has redrawn. When focus sat on a control that is now hidden or
  // gone (the Undo button, the toast), it goes to the report's own row if the
  // list still holds it, else to the current tab link, so it never falls to
  // the page body (A52, A67). Focus the reader has already moved is left.
  function focusAfterTakeBack(origin) {
    if (!focusIsLost(origin.controls)) {
      return;
    }
    var row = findFeedRow(origin.reportId);
    if (row && canTakeFocus(row)) {
      row.focus();
      return;
    }
    var tabLink = currentTabLink();
    if (canTakeFocus(tabLink)) {
      tabLink.focus();
    }
  }

  // readAfterWrite reads the report list again after a take back. A block of
  // the opened report reads the Nearby store (Pinalert.fetchReports). A block
  // mounted by createTakeBackFor carries its own read (block.readAgain, the
  // page's own list), which resolves true when the list was read again and
  // false when it could not be; neither ever rejects.
  function readAfterWrite(block) {
    if (typeof block.readAgain === 'function') {
      return block.readAgain().then(function (ok) {
        block.readWasLost = ok === false;
      });
    }
    return Pinalert.fetchReports({ afterWrite: true });
  }

  // readFailed says whether the read readAfterWrite just made failed, so the
  // row can say the take back was saved but the list is not refreshed.
  function readFailed(block) {
    if (typeof block.readAgain === 'function') {
      return block.readWasLost === true;
    }
    return Pinalert.state.status === 'error';
  }

  // createTakeBackFor mounts the take back of the person who marked a report
  // resolved on a row outside the opened report (My activity, Ended nearby;
  // 03.1 D-22, 03.4 D-21). It is the one take back builder: the block is
  // createTakeBackBlock, which part shows is takeBackState (this function
  // computes no limit and judges nobody: the server sends undos_left and
  // your_resolution for the viewer and refuses anyone else and a third undo),
  // and the Undo button runs onTakeBackClick, the opened report's own handler
  // with its labels, toasts and error lines. It returns null when the viewer
  // has no take back on this report. The poster's Reopen is not part of it,
  // Posted by you has that. options.readAgain reads the page's list again
  // after a take back and resolves true or false (see readAfterWrite).
  // It returns { el, update(report), message(), showMessage(text) }: update
  // shows what a later answer of the server says, and the message pair lets a
  // list that redraws its rows keep the line of a refused take back.
  function createTakeBackFor(report, options) {
    var firstState = takeBackState(report);
    if (firstState !== 'undo' && firstState !== 'used') {
      return null;
    }
    var parts = createTakeBackBlock(report.id);
    parts.el.removeChild(parts.statement);
    parts.el.removeChild(parts.reopenBtn);
    parts.el.dataset.reportId = String(report.id);

    var error = document.createElement('p');
    error.className = 'vote-error';
    error.setAttribute('role', 'alert');
    error.hidden = true;
    parts.el.appendChild(error);

    var block = {
      controls: parts.el,
      error: error,
      takeBack: parts,
      lastReport: report,
      isOwnReport: false,
      readAgain: options && typeof options.readAgain === 'function' ? options.readAgain : null
    };
    parts.undoBtn.addEventListener('click', function () {
      onTakeBackClick(block, parts.undoBtn);
    });

    function update(next) {
      block.lastReport = next;
      var state = takeBackState(next);
      var showUndo = state === 'undo';
      var showUsed = state === 'used';
      parts.undoBtn.hidden = !showUndo;
      Pinalert.setText(parts.count, showUsed ? TAKE_BACK_USED_MESSAGE : '');
      parts.count.hidden = !showUsed;
      parts.el.hidden = !(showUndo || showUsed);
    }
    update(report);

    return {
      el: parts.el,
      update: update,
      message: function () {
        return error.hidden ? '' : error.textContent;
      },
      showMessage: function (text) {
        if (text === '') {
          clearVoteError(block);
        } else {
          showVoteError(block, text);
        }
      }
    };
  }

  // onTakeBackClick handles the Undo button and the poster's Reopen in the
  // opened report. Neither needs a location. The block is busy for the
  // request and the label names the action ("Undoing…" or "Reopening…"). The
  // block shows what the server answered after the refetch, never a guess.
  function onTakeBackClick(block, button) {
    var isReopen = button.dataset.action === 'reopen';
    var action = isReopen ? 'reopen' : 'unresolve';
    var restingLabel = isReopen ? REOPEN_BUTTON_LABEL : TAKE_BACK_BUTTON_LABEL;
    var origin = captureVoteOrigin(block);
    var wasClosed = takeBackState(block.lastReport) === 'undo';

    clearVoteError(block);
    setBlockBusy(block, true);
    setVoteButtonLabel(button, isReopen ? REOPEN_BUTTON_LABEL_IN_FLIGHT : TAKE_BACK_BUTTON_LABEL_IN_FLIGHT);

    castVote(origin.reportId, action, { ownReport: isReopen && block.isOwnReport === true }).then(function (result) {
      // A taken back resolve takes the star box with it (plan 09-17).
      takeRateBoxBack(origin.reportId);
      var message = isReopen ? REOPEN_SUCCEEDED_TOAST : takeBackSuccessMessage(wasClosed, result);
      return readAfterWrite(block).then(function () {
        setVoteButtonLabel(button, restingLabel);
        setBlockBusy(block, false);
        if (readFailed(block)) {
          showVoteError(block, VOTE_SAVED_REFRESH_FAILED_MESSAGE);
          block.refreshNotice = true;
        }
        Pinalert.showToast(message);
        focusAfterTakeBack(origin);
      });
    }, function (err) {
      // A refusal means this block is out of date: the toast Undo, another
      // device or another tab already took the mark back, or both undos are
      // spent. The list is read again before the block is released, as on
      // success, so the render replaces the stale Undo; the Past tab is never
      // polled, so nothing else would (WR-05). The refusal line and the
      // release come first, so the reader is not kept waiting for a list
      // round trip; the render keeps the line. Focus stays on the button
      // while it is shown; when the render hides it, focus follows the take
      // back's own route (row, then tab link).
      setVoteButtonLabel(button, restingLabel);
      setBlockBusy(block, false);
      showVoteError(block, takeBackErrorMessage(err));
      if (canTakeFocus(button)) {
        button.focus();
      }
      var refresh = answeredByServer(err) ? readAfterWrite(block) : Promise.resolve();
      return refresh.then(function () {
        if (!canTakeFocus(button)) {
          focusAfterTakeBack(origin);
        }
      });
    });
  }

  // takeBackFromToast is the short Undo's own flow. The opened report may be
  // closed by then (a resolved report leaves the list), so it works from the
  // report id alone and resolves with the sentence the toast shows next. It
  // never rejects: a refusal comes back as the sentence to show. link is the
  // set key resolveToastAction kept when this report was the link, else null.
  function takeBackFromToast(reportId, wasClosed, link) {
    var origin = { reportId: String(reportId), controls: document.getElementById('toast') };
    return castVote(reportId, 'unresolve').then(function (result) {
      // A taken back resolve takes the star box with it (plan 09-17), and calls
      // off one that is still waiting for the first pop-up (SK-I04).
      takeRateBoxBack(reportId);
      relinkAfterToastUndo(reportId, wasClosed, link, result);
      return Pinalert.fetchReports({ afterWrite: true }).then(function () {
        focusAfterTakeBack(origin);
        return takeBackSuccessMessage(wasClosed, result);
      });
    }, function (err) {
      // A refused toast Undo reads the list again too (WR-05), so the opened
      // report's own Undo never outlives the mark the server no longer has.
      // The toast shows the sentence at once; the list read is not waited for.
      var sentence = takeBackErrorMessage(err);
      if (answeredByServer(err)) {
        Pinalert.fetchReports({ afterWrite: true });
      }
      return sentence;
    });
  }

  // resolveToastAction is the optional second argument of the message that
  // follows Yes, mark resolved (C58). It exists only when the server says an
  // undo is left on this report; the browser computes no limit of its own.
  // The toast is built before the refetch that follows the mark, so the link
  // is still held here when this report is the one a /?report=ID link opened.
  // That refetch usually ends the link (a closed report leaves Active and its
  // pin goes), so the toast keeps the link and the set it was seen in.
  function resolveToastAction(reportId, result) {
    if (!result || typeof result.undos_left !== 'number' || result.undos_left <= 0) {
      return undefined;
    }
    var wasClosed = result.visibility === RETRACTED_VISIBILITY_SLUG;
    var link = Pinalert.state.focusId === String(reportId) ? linkSetKey() : null;
    return {
      label: TOAST_ACTION_LABEL,
      ariaLabel: TOAST_ACTION_NAME,
      onClick: function () {
        return takeBackFromToast(reportId, wasClosed, link);
      }
    };
  }

  // linkSetKey names the tab, the chip and the centre the reader is on, so a
  // toast Undo can tell whether the reader is still on the set the link was
  // seen in.
  function linkSetKey() {
    var s = Pinalert.state;
    return s.view + '|' + s.category + '|' + s.center.lat + '|' + s.center.lon;
  }

  // relinkAfterToastUndo puts a report link back for the toast Undo's own
  // refetch, so a linked report that the mark moved off the map comes back
  // with its pin and popup from the server's answer. It acts only when the
  // take back reopened the report, the link has not been put back already,
  // and the reader is still on the same set; a reader who moved on keeps the
  // link ended, and a report that stays closed would have no pin to hold it.
  function relinkAfterToastUndo(reportId, wasClosed, link, result) {
    var stillClosed = !!(result && result.visibility === RETRACTED_VISIBILITY_SLUG);
    if (link === null || !wasClosed || stillClosed || Pinalert.state.focusId !== null || link !== linkSetKey()) {
      return;
    }
    Pinalert.setFocusId(reportId);
  }

  // The skippable star box after Yes, mark resolved (Phase 9 plan 17, D-02,
  // UI-SPEC 3b). The server alone decides when it is offered: it sends
  // rate_prompt on the resolve answer for a reader who may rate the reporter, has
  // not yet, and may open that reporter's profile. The browser reads that member
  // and nothing else; it never looks at who the reporter is or who the reader is.
  // The box is one div.rate-box inside the card's actions group, right after the
  // vote block, so it travels with the card node into the laptop panel and the
  // phone detail pane and always sits above the timeline. It holds the shared
  // star control (stars.js, titled Rate {username}) and an outlined Skip. Skip
  // sends nothing and keeps the box away for this report until the page is read
  // again; a saved tap collapses the box to one line; an Undo of the resolve
  // removes it. Every string reaches the page through textContent.
  var RATE_SKIP_LABEL = 'Skip';
  var RATE_LEGEND_PREFIX = 'Rate ';
  // report id -> the box on this page, and the ids Skip was pressed for.
  var rateBoxes = {};
  var rateSkipped = {};
  // report id -> what stops the timers of that box when it leaves.
  var rateCleanups = {};

  // removeRateBox takes the box of one report out of the page, if there is one.
  function removeRateBox(reportId) {
    var key = String(reportId);
    var box = rateBoxes[key];
    delete rateBoxes[key];
    var cleanup = rateCleanups[key];
    delete rateCleanups[key];
    if (typeof cleanup === 'function') {
      cleanup();
    }
    if (box && box.parentNode && typeof box.parentNode.removeChild === 'function') {
      box.parentNode.removeChild(box);
    }
    stopWindowWatchIfIdle();
  }

  // takeRateBoxBack is the Undo of a resolve: the box goes.
  function takeRateBoxBack(reportId) {
    removeRateBox(reportId);
  }

  // dismissHostedRateBoxes takes away every box that sits in the page host. The
  // report card calls it through map.js whenever a report opens, so the host box
  // of an earlier report never stays over the next one (skeptic SK-W01).
  function dismissHostedRateBoxes() {
    var host = rateHostElement();
    if (host === null) {
      return;
    }
    Object.keys(rateBoxes).forEach(function (key) {
      var box = rateBoxes[key];
      if (box && box.parentNode === host) {
        removeRateBox(key);
      }
    });
  }

  // While a box sits in the page host, a watch on the hidden and open attributes
  // sees a window or a dialog open and drops the box, so it never stays beside
  // a sheet. The watch exists only while a hosted box does. A browser without
  // MutationObserver relies on the stacking alone, which keeps the host under
  // every window (stars.css).
  var windowWatch = null;

  function openedWindowIn(records) {
    for (var i = 0; i < records.length; i++) {
      var record = records[i];
      var node = record && record.target;
      if (!node) {
        continue;
      }
      var isWindow = (node.classList && typeof node.classList.contains === 'function' && node.classList.contains('app-window')) ||
        String(node.tagName || '').toLowerCase() === 'dialog';
      if (!isWindow) {
        continue;
      }
      var opened = record.attributeName === 'open' ? node.open === true : node.hidden === false;
      if (opened) {
        return true;
      }
    }
    return false;
  }

  function startWindowWatch() {
    if (windowWatch !== null || typeof MutationObserver !== 'function' || !document.body) {
      return;
    }
    windowWatch = new MutationObserver(function (records) {
      if (openedWindowIn(records)) {
        dismissHostedRateBoxes();
      }
    });
    windowWatch.observe(document.body, { attributes: true, attributeFilter: ['hidden', 'open'], subtree: true });
  }

  function stopWindowWatchIfIdle() {
    if (windowWatch === null) {
      return;
    }
    var host = rateHostElement();
    var anyHosted = host !== null && Object.keys(rateBoxes).some(function (key) {
      return rateBoxes[key] && rateBoxes[key].parentNode === host;
    });
    if (!anyHosted) {
      windowWatch.disconnect();
      windowWatch = null;
    }
  }

  // rateHostIsLive says the vote controls are still on the page and, in a map
  // popup, that the popup is still open (a closing popup stays attached for a
  // fade, see isInOpenPopup). A report the resolve just closed has no live host.
  function rateHostIsLive(block) {
    var controls = block && block.controls;
    if (!controls || controls.isConnected !== true) {
      return false;
    }
    return controls.closest('.leaflet-popup') === null || isInOpenPopup(controls);
  }

  // RATE_HOST_ID names the page's own place for the star box when the report
  // card has closed (09-REVIEW K2, UI-SPEC 3b). It sits next to the message
  // (#toast) in index and profile, is not a live region, and is empty most of
  // the time. A page without it, or without the star script, shows no box for a
  // closed report, as before.
  var RATE_HOST_ID = 'rate-host';
  // In the page host a rated box shows its one line for this long, then leaves.
  var RATE_HOST_LINE_MS = 6000;
  var RATE_STAR_COUNT = 5;

  // writeRatedStatus fills the box's one line (amended 2026-12-01, owner:
  // "i think instead of text it should just show the stars"). A saved rating
  // shows five stars with the rating filled, hidden from a screen reader,
  // and the sentence ("You rated asha_k 4 stars.") stays as visually hidden
  // words, so the line reads the same and its text is the sentence. Any other
  // line (no count) is plain words as before.
  function writeRatedStatus(status, line, count) {
    status.textContent = '';
    var n = typeof count === 'number' && isFinite(count) ? Math.floor(count) : 0;
    if (n < 1 || n > RATE_STAR_COUNT) {
      status.textContent = line;
      return;
    }
    var row = document.createElement('span');
    row.className = 'rate-box__stars';
    row.setAttribute('aria-hidden', 'true');
    for (var i = 1; i <= RATE_STAR_COUNT; i++) {
      var glyph = document.createElement('span');
      glyph.className = 'stars-control__glyph rate-box__star';
      if (i <= n) {
        glyph.setAttribute('data-filled', 'true');
      }
      row.appendChild(glyph);
    }
    var words = document.createElement('span');
    words.className = 'visually-hidden';
    words.textContent = line;
    status.appendChild(row);
    status.appendChild(words);
  }
  // A box in the page host also has an end of its own (skeptic SK-W01): the card
  // it belonged to is gone, so it does not wait for ever. A reader who has focus
  // in it is given the time again once, so a tap in progress is not cut off.
  var RATE_HOST_MAX_MS = 30000;

  function rateHostElement() {
    var host = document.getElementById(RATE_HOST_ID);
    return host && typeof host.appendChild === 'function' ? host : null;
  }

  // focusAfterHostBoxLeaves hands focus that sat inside a box in the page host to
  // the Undo of the resolve message while it is still there, else leaves it.
  function focusAfterHostBoxLeaves() {
    var toast = document.getElementById('toast');
    var undo = toast && typeof toast.querySelector === 'function' ? toast.querySelector('.toast__action') : null;
    if (undo && canTakeFocus(undo)) {
      undo.focus();
    }
  }

  // buildRateBox makes the box for one prompt and returns it. username is the
  // server's own word; it is shown by textContent only. inHost is true when the
  // box is mounted in the page host: it then leaves a few seconds after a
  // saved rating, and a hand off of focus goes to the message's Undo.
  function buildRateBox(block, reportId, username, inHost) {
    var box = document.createElement('div');
    box.className = 'rate-box';
    box.dataset.reportId = String(reportId);

    var status = document.createElement('p');
    status.className = 'rate-box__status';
    status.setAttribute('role', 'status');
    status.setAttribute('tabindex', '-1');
    var leaveTimer = null;
    var endTimer = null;

    var errorLine = document.createElement('p');
    errorLine.className = 'inline-error';
    errorLine.setAttribute('role', 'alert');
    errorLine.hidden = true;

    var skip = document.createElement('button');
    skip.type = 'button';
    skip.className = 'btn rate-box__skip';
    skip.textContent = RATE_SKIP_LABEL;

    var control = window.PinalertStars.createControl({
      username: username,
      current: 0,
      legend: RATE_LEGEND_PREFIX + username,
      onError: function (line) {
        errorLine.textContent = line;
        errorLine.hidden = line === '';
      },
      onStatus: function (line, count) {
        // The box collapses in place to the one line. Focus that sat on a star
        // moves to the line, so it never falls to the page body.
        var hadFocus = box.contains(document.activeElement);
        writeRatedStatus(status, line, count);
        control.destroy();
        if (errorLine.parentNode === box) {
          box.removeChild(errorLine);
        }
        if (skip.parentNode === box) {
          box.removeChild(skip);
        }
        if (hadFocus && typeof status.focus === 'function') {
          status.focus();
        }
        if (inHost) {
          // The page host holds no box for good: the one line is read, then the
          // box leaves (the report view it belonged to is already closed). The
          // line has its own time, so the end timer of the box is done.
          if (endTimer !== null) {
            clearTimeout(endTimer);
            endTimer = null;
          }
          leaveTimer = setTimeout(function () {
            leaveTimer = null;
            dismiss();
          }, RATE_HOST_LINE_MS);
        }
      },
      onGone: function () {
        // The person is gone: the box leaves quietly. A star that had focus
        // hands it to Undo, as Skip does, and the control is destroyed so its
        // own settle step does not focus a star that is no longer on the page
        // (09-REVIEW IN-B05).
        dismiss();
        control.destroy();
      }
    });

    // dismiss takes the box out and, when focus sat inside it, moves focus to
    // the Undo of the resolve if it can take focus.
    function dismiss() {
      var hadFocus = box.contains(document.activeElement);
      stopTimers();
      removeRateBox(reportId);
      if (hadFocus) {
        var undo = block.takeBack && block.takeBack.undoBtn;
        if (undo && canTakeFocus(undo)) {
          undo.focus();
        } else if (inHost) {
          focusAfterHostBoxLeaves();
        }
      }
    }

    // stopTimers ends the line timer and the end timer of this box. It is also
    // what removeRateBox calls when the box leaves by any other road.
    function stopTimers() {
      if (leaveTimer !== null) {
        clearTimeout(leaveTimer);
        leaveTimer = null;
      }
      if (endTimer !== null) {
        clearTimeout(endTimer);
        endTimer = null;
      }
    }

    // armEnd gives a hosted box its end (skeptic SK-W01). A reader whose focus is
    // inside the box is given the time again, so a tap in progress is not cut
    // off; otherwise the box leaves.
    function armEnd() {
      endTimer = setTimeout(function () {
        endTimer = null;
        if (box.contains(document.activeElement)) {
          armEnd();
          return;
        }
        dismiss();
      }, RATE_HOST_MAX_MS);
    }
    if (inHost) {
      armEnd();
    }
    rateCleanups[String(reportId)] = stopTimers;

    // Amended 2026-12-08 (owner: "the whole report disappears" after Skip):
    // the press stops here. Skip takes its own box out of the page during the
    // press, so the map, which closes the open report on a press outside it,
    // no longer found the button inside the card and closed the whole report.
    // Only the box goes now.
    skip.addEventListener('click', function (evt) {
      if (evt && typeof evt.stopPropagation === 'function') {
        evt.stopPropagation();
      }
      rateSkipped[String(reportId)] = true;
      dismiss();
    });

    box.appendChild(control.el);
    box.appendChild(errorLine);
    box.appendChild(skip);
    box.appendChild(status);
    return box;
  }

  // mountRateBox puts the box right after the vote block of the card, once the
  // page and the host are known to be there.
  function mountRateBox(block, reportId, prompt) {
    var key = String(reportId);
    var live = rateHostIsLive(block);
    if (rateSkipped[key] === true || (!live && rateHostElement() === null)) {
      return;
    }
    var existing = rateBoxes[key];
    if (existing && existing.isConnected === true) {
      return;
    }
    if (existing) {
      // A box that is no longer on the page: its timers go with it, so they can
      // never remove the box built next.
      removeRateBox(key);
    }
    if (!live) {
      // The card is gone (the resolve closed the report): the box goes in the
      // page's own host beside the message, with no live region of its own and
      // no move of focus on mount (09-REVIEW K2). It leaves when another report
      // or a window opens and after a time of its own (skeptic SK-W01).
      var pageHost = rateHostElement();
      var hosted = buildRateBox(block, reportId, prompt.username, true);
      pageHost.appendChild(hosted);
      rateBoxes[key] = hosted;
      startWindowWatch();
      return;
    }
    // The vote block is the controls, the too far slot and the error line, in
    // that order; the box follows the last of them, before the Share button.
    var anchor = block.error && block.error.parentNode ? block.error : block.controls;
    var host = anchor.parentNode;
    if (!host) {
      return;
    }
    var box = buildRateBox(block, reportId, prompt.username, false);
    host.insertBefore(box, anchor.nextSibling);
    rateBoxes[key] = box;
  }

  // offerRateBox runs after a resolve was saved and the list was read again. It
  // never throws and never changes the vote's outcome: a page without the star
  // script, a prompt with no username, or any failure inside simply shows
  // nothing. The box mounts at once (the first post or vote pop-up it used to wait
  // for was removed on 2026-11-03, quick 261103-jal, D6).
  function offerRateBox(block, reportId, result) {
    try {
      var prompt = result && result.rate_prompt;
      if (!prompt || typeof prompt.username !== 'string' || prompt.username === '') {
        return;
      }
      if (!window.PinalertStars || typeof window.PinalertStars.createControl !== 'function') {
        return;
      }
      if (rateSkipped[String(reportId)] === true || (!rateHostIsLive(block) && rateHostElement() === null)) {
        return;
      }
      mountRateBox(block, reportId, prompt);
    } catch (err) {
      // The star box never changes a vote's result.
    }
  }

  window.PinalertVotes = {
    getVoterLocation: getVoterLocation,
    castVote: castVote,
    createVoteBlock: createVoteBlock,
    cancelResolveConfirm: cancelResolveConfirm,
    createReopenControl: createReopenControl,
    createTakeBackFor: createTakeBackFor,
    setReopenLabel: setVoteButtonLabel,
    updateVoteBlock: updateVoteBlock,
    farFromCachedFix: farFromCachedFix,
    knownPosition: knownPosition,
    setBlockBusy: setBlockBusy,
    dismissHostedRateBoxes: dismissHostedRateBoxes,
    showVoteError: showVoteError,
    resolutionOutcomeMessage: resolutionOutcomeMessage,
    GPS_DENIED_MESSAGE: GPS_DENIED_MESSAGE,
    GENERIC_FAILURE_MESSAGE: GENERIC_FAILURE_MESSAGE,
    RESOLVE_BUTTON_LABEL: RESOLVE_BUTTON_LABEL,
    RESOLVE_BUTTON_LABEL_IN_FLIGHT: RESOLVE_BUTTON_LABEL_IN_FLIGHT,
    REOPEN_BUTTON_LABEL: REOPEN_BUTTON_LABEL,
    REOPEN_BUTTON_LABEL_IN_FLIGHT: REOPEN_BUTTON_LABEL_IN_FLIGHT,
    REOPEN_SUCCEEDED_TOAST: REOPEN_SUCCEEDED_TOAST,
    REOPEN_PENDING_TOAST: REOPEN_PENDING_TOAST,
    RETRACTED_VISIBILITY_SLUG: RETRACTED_VISIBILITY_SLUG,
    takeBackState: takeBackState,
    TAKE_BACK_BUTTON_LABEL: TAKE_BACK_BUTTON_LABEL,
    TAKE_BACK_BUTTON_NAME: TAKE_BACK_BUTTON_NAME,
    TAKE_BACK_BUTTON_LABEL_IN_FLIGHT: TAKE_BACK_BUTTON_LABEL_IN_FLIGHT,
    TAKE_BACK_USED_MESSAGE: TAKE_BACK_USED_MESSAGE,
    TAKE_BACK_ERROR_MESSAGE: TAKE_BACK_ERROR_MESSAGE,
    TAKE_BACK_FADED_MESSAGE: TAKE_BACK_FADED_MESSAGE,
    TAKE_BACK_SUCCEEDED_CLOSED_TOAST: TAKE_BACK_SUCCEEDED_CLOSED_TOAST,
    TAKE_BACK_SUCCEEDED_WAITING_TOAST: TAKE_BACK_SUCCEEDED_WAITING_TOAST
  };
}());
