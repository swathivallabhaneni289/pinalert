// person.js - window.PinalertPerson: the actions of the profile page (Phase 9
// plan 08, D-12, UI-SPEC 1d, 1e, 1g, 1h).
//
// The page is drawn by the server. This script only does what a person taps:
// Follow and Following (a one tap toggle), the Notify me bell (plan 09-24, a
// one tap on and off, shown only while you follow and have not muted), the More menu, Mute and Unmute (at
// once, no box), Remove follower and Block (each asks first in a system style
// box), and Unblock. It decides
// nothing about trust: the browser computes no star, no tag, no count and no
// eligibility. After an action it asks the server for the profile again and
// draws the strings and the booleans that come back.
//
// What it never does:
//   - It never parses markup. Every string reaches the page through
//     textContent, and every node it makes comes from createElement. Usernames
//     come from the data-username attribute of the page, which the server wrote
//     through html/template escaping.
//   - It never builds a button. Follow and Following are both in the page, the
//     server hides the one that does not apply, and this script only toggles the
//     hidden flags. The one exception is the Your rating control (plan 09-16),
//     whose five star buttons come from the shared stars.js and are mounted only
//     when the server's may_rate is true.
//   - It never closes the confirm box except through its own two buttons or
//     Escape, and it has no click handler on the box itself, so a tap on the dim
//     page does nothing.
//
// SECURITY (T-09-29): no markup sink of any kind. The only address it sends to
// is /api/people/ plus the encoded username of the page.
window.PinalertPerson = (function () {
  'use strict';

  var REQUEST_TIMEOUT_MS = 10000;
  var PEOPLE_URL = '/api/people/';

  // The words of the UI-SPEC (P9-C8, P9-C13, P9-C22). Each is shown as it is.
  var MESSAGE_OFFLINE = 'You\'re offline, so this wasn\'t saved. Try again when you have a signal.';
  var FAILED = {
    follow: 'Couldn\'t follow. Try again.',
    unfollow: 'Couldn\'t unfollow. Try again.',
    mute: 'Couldn\'t mute. Try again.',
    unmute: 'Couldn\'t unmute. Try again.',
    notify: 'Couldn\'t change this. Try again.',
    'remove-follower': 'Couldn\'t remove this follower. Try again.',
    block: 'Couldn\'t block. Try again.',
    unblock: 'Couldn\'t unblock. Try again.'
  };
  var BOX = {
    'remove-follower': {
      title: function (name) { return 'Remove ' + name + ' as a follower?'; },
      texts: ['They stop following you. They can follow you again.'],
      go: 'Remove'
    },
    block: {
      title: function (name) { return 'Block ' + name + '?'; },
      texts: [
        'They can no longer see your profile or follow you, and you stop following each other.',
        'Their reports still show in the feed. You will not see their comments.'
      ],
      go: 'Block'
    }
  };

  var inited = false;
  var page = null;
  var username = '';
  var busy = false;
  var asking = '';
  var boxByTap = false; // the confirm box came from a tap on the phone sheet
  var blockedNow = false;
  // control is the Your rating control of plan 09-16, or null when the server
  // said this reader may not rate. stars.js draws it; this script only mounts it.
  var control = null;

  var els = {};

  function byId(id) {
    return document.getElementById(id);
  }

  function setText(node, value) {
    if (node) {
      node.textContent = value === null || value === undefined ? '' : String(value);
    }
  }

  function say(message) {
    if (els.live) {
      els.live.textContent = message;
    }
  }

  // errorLine is the line that is on screen: the one in the blocked box while
  // that box shows, the one under the buttons otherwise.
  function errorLine() {
    if (els.blocked && els.blocked.hidden === false && els.blockedError) {
      return els.blockedError;
    }
    return els.error;
  }

  function showError(message) {
    var line = errorLine();
    if (line) {
      setText(line, message);
      line.hidden = false;
    }
  }

  function hideError() {
    var lines = [els.error, els.blockedError];
    for (var i = 0; i < lines.length; i++) {
      if (lines[i]) {
        setText(lines[i], '');
        lines[i].hidden = true;
      }
    }
  }

  function actionUrl(name) {
    return PEOPLE_URL + encodeURIComponent(username) + (name ? '/' + name : '');
  }

  // request sends one call and resolves to {status, ok, body}. A body that is
  // not JSON (a 204 has none) becomes an empty object.
  function request(url, init) {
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
      }, REQUEST_TIMEOUT_MS);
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

  function post(name) {
    return request(actionUrl(name), {
      method: 'POST',
      credentials: 'same-origin',
      headers: { Accept: 'application/json' }
    });
  }

  // postJSON sends one call with a JSON body (the Notify me bell, plan 09-24).
  function postJSON(name, body) {
    return request(actionUrl(name), {
      method: 'POST',
      credentials: 'same-origin',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    });
  }

  function reload() {
    window.location.reload();
  }

  // serverMessage is the sentence the server wrote for a refusal, when it sent
  // one in its error envelope.
  function serverMessage(answer) {
    var error = answer && answer.body && answer.body.error;
    if (error && typeof error.message === 'string' && error.message !== '') {
      return error.message;
    }
    return '';
  }

  // refusal turns a failed answer into the one line to show. A 404 redraws the
  // whole page from the server (it will say Profile not found), so it returns
  // null.
  function refusal(answer, action) {
    if (answer.status === 404) {
      reload();
      return null;
    }
    if ((answer.status === 409 || answer.status === 429) && serverMessage(answer) !== '') {
      return serverMessage(answer);
    }
    return FAILED[action];
  }

  function offlineOr(action) {
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return MESSAGE_OFFLINE;
    }
    return FAILED[action];
  }

  // ---- Redraw from the server's profile -------------------------------------

  function drawCount(countEl, wordEl, button, count, word, text) {
    setText(countEl, count);
    setText(wordEl, word);
    if (button && typeof text === 'string') {
      button.setAttribute('aria-label', text);
    }
  }

  // ---- The Your rating control (plan 09-16) -----------------------------------

  // mountRating draws the shared star control into the rating box. It does
  // nothing when stars.js did not load or when there is no box.
  function mountRating(yours) {
    var stars = typeof window !== 'undefined' ? window.PinalertStars : null;
    if (control !== null || !els.rating || !stars || typeof stars.createControl !== 'function') {
      return;
    }
    control = stars.createControl({
      username: username,
      current: yours,
      legend: 'Your rating',
      // A saved or removed rating can change the total and the tag, so the page
      // is drawn again from the server's profile (09-REVIEW WR-B03).
      onStatus: function (line) {
        say(line);
        refresh();
      },
      onError: function (line) {
        if (line === '') {
          hideError();
        } else {
          showError(line);
        }
      },
      onGone: reload
    });
    els.rating.hidden = false;
    els.rating.appendChild(control.el);
  }

  // syncRating follows the server's may_rate. When it is true the control is
  // drawn (or redrawn with the server's your_rating); when it turns false the
  // box is taken out with no message, because nothing explains why a reader may
  // not rate (UI-SPEC 3a). The browser decides nothing: it reads one boolean.
  function syncRating(may, yours) {
    if (typeof may !== 'boolean') {
      return;
    }
    if (!may) {
      if (control !== null) {
        control.destroy();
        control = null;
      }
      if (els.rating) {
        els.rating.hidden = true;
      }
      return;
    }
    if (control !== null) {
      control.set(yours);
      return;
    }
    // Quick 261108-fku (owner decision 2026-11-08): the box goes in beside the
    // error line wherever it is. Quick 261113-k9t: the error line is a direct
    // child of the header again, and Your rating sits right before it.
    if (!els.rating && els.error && els.error.parentNode) {
      var host = document.createElement('div');
      host.id = 'person-rating';
      host.className = 'person-rating';
      els.error.parentNode.insertBefore(host, els.error);
      els.rating = host;
    }
    mountRating(yours);
  }

  // ---- The stars and the tag (09-REVIEW WR-B03) ---------------------------------

  function makeSpan(className, text) {
    var span = document.createElement('span');
    span.className = className;
    setText(span, text);
    return span;
  }

  // drawStars follows the server's total after a rating: it redraws the number
  // and the label (the two parts are not drawn on the page since quick
  // 261109-n25, so a rating adds none), and builds the group
  // when the page lacks it. The browser computes no number; it writes the
  // strings that came back.
  // Amended 2026-12-02 (owner, quick 261202-sap: "the star line should be under
  // all profiles"): the cell is never taken out. With no number it switches to
  // the No ratings state (outlined star, the number hidden, "No ratings yet." as
  // its name) and back when a number comes, in the same place.
  function drawStars(profile) {
    if (typeof profile.stars_number !== 'string') {
      return;
    }
    var none = profile.stars_number === '';
    var group = byId('person-stars');
    if (!group) {
      // Quick 261113-t4y (owner decision 2026-11-13, the compact profile): the
      // counts group holds the stars total, Followers and Following, and the
      // reporter tag is on its own line under it, so the group is found by its
      // id and no longer through the tag.
      var row = byId('person-stats');
      if (!row) {
        return;
      }
      group = document.createElement('div');
      group.id = 'person-stars';
      group.className = 'person-stars';
      group.setAttribute('role', 'group');
      var icon = makeSpan('person-stars__icon', '');
      icon.setAttribute('aria-hidden', 'true');
      var total = makeSpan('person-stars__total', '');
      total.appendChild(makeSpan('person-stars__number', ''));
      if (typeof document.createTextNode === 'function') {
        total.appendChild(document.createTextNode(' '));
      }
      total.appendChild(makeSpan('person-stars__word', 'Stars'));
      group.appendChild(icon);
      group.appendChild(total);
      // The stars total is the first cell of the counts group, before Followers.
      row.insertBefore(group, row.firstChild);
    }
    group.className = none ? 'person-stars person-stars--none' : 'person-stars';
    if (none) {
      group.setAttribute('aria-label', 'No ratings yet.');
    } else if (typeof profile.stars_label === 'string' && profile.stars_label !== '') {
      group.setAttribute('aria-label', profile.stars_label);
    }
    var number = typeof group.querySelector === 'function'
      ? group.querySelector('.person-stars__number') : null;
    setText(number, profile.stars_number);
    if (number) {
      number.hidden = none;
    }
    // Quick 261202-pst: under the number, the count ("1 rating") from the first
    // rating, else the word Stars; quick 261202-sap: No ratings with no number.
    var word = typeof group.querySelector === 'function'
      ? group.querySelector('.person-stars__word') : null;
    var text = 'Stars';
    if (none) {
      text = 'No ratings';
    } else if (typeof profile.stars_count === 'string' && profile.stars_count !== '') {
      text = profile.stars_count;
    }
    setText(word, text);
  }

  // drawTag writes the tag word and its sentence from the server's strings.
  function drawTag(profile) {
    if (typeof profile.tag_word === 'string') {
      setText(byId('person-tag'), profile.tag_word);
    }
    if (typeof profile.tag_sentence === 'string') {
      var sentence = byId('person-tag-sentence');
      setText(sentence, profile.tag_sentence);
      // Quick 261202-pst: a New reporter with stars has no sentence.
      if (sentence) {
        sentence.hidden = profile.tag_sentence === '';
      }
    }
  }

  function draw(profile) {
    if (!profile || typeof profile !== 'object') {
      return;
    }
    if (profile.blocked_by_you === true) {
      showBlocked();
      return;
    }
    drawStars(profile);
    drawTag(profile);
    syncRating(profile.may_rate, profile.your_rating);
    drawCount(els.followersCount, els.followersWord, els.followersButton,
      profile.followers_count, profile.followers_word, profile.followers_text);
    drawCount(els.followingCount, els.followingWord, els.followingButton,
      profile.following_count, profile.following_word, profile.following_text);
    if (els.follow) {
      els.follow.hidden = profile.can_follow !== true;
    }
    if (els.unfollow) {
      els.unfollow.hidden = profile.following !== true;
    }
    if (els.removeFollower) {
      els.removeFollower.hidden = profile.follows_you !== true;
    }
    if (typeof profile.muted === 'boolean') {
      drawMute(profile.muted);
    }
    drawBell(profile);
  }

  // drawBell shows the Notify me bell only while the viewer follows the person
  // and has not muted them (UI-SPEC 1d and 1e), and sets its pressed state from
  // the server's notify flag. The browser reads three booleans and decides
  // nothing: Unfollow and Mute take the bell out, Follow and Unmute bring it
  // back, and the server always sends it back off.
  function drawBell(profile) {
    if (!els.bell) {
      return;
    }
    var show = profile.following === true && profile.muted !== true;
    els.bell.hidden = !show;
    if (typeof profile.notify === 'boolean') {
      els.bell.setAttribute('aria-pressed', profile.notify && show ? 'true' : 'false');
    } else if (!show) {
      els.bell.setAttribute('aria-pressed', 'false');
    }
  }

  // drawMute sets the first menu item to Mute or Unmute from the server's
  // muted flag. The flag is the viewer's own state only (plan 09-19), so the
  // browser reads one boolean and decides nothing else.
  function drawMute(on) {
    if (!els.mute) {
      return;
    }
    els.mute.textContent = on ? 'Unmute' : 'Mute';
    els.mute.setAttribute('data-muted', on ? 'true' : 'false');
  }

  // refresh asks the server for the profile again. A failed read reloads the
  // page, so the server's own drawing is what the person ends up with.
  function refresh() {
    return request(actionUrl(''), {
      method: 'GET',
      credentials: 'same-origin',
      headers: { Accept: 'application/json' }
    }).then(function (answer) {
      if (!answer.ok) {
        reload();
        return false;
      }
      draw(answer.body);
      return true;
    }, function () {
      reload();
      return false;
    });
  }

  // showBlocked draws the You blocked face in place of the header and the
  // reports, and puts focus on its heading.
  function showBlocked() {
    blockedNow = true;
    if (els.header) {
      els.header.hidden = true;
    }
    if (els.reports) {
      els.reports.hidden = true;
    }
    if (els.blocked) {
      els.blocked.hidden = false;
      if (els.blockedTitle) {
        els.blockedTitle.textContent = 'You blocked ' + username;
        els.blockedTitle.focus();
      }
    }
  }

  // ---- Follow and Following ---------------------------------------------------

  function setBusy(button, on) {
    if (!button) {
      return;
    }
    button.disabled = on;
    if (on) {
      button.setAttribute('aria-busy', 'true');
    } else if (button.removeAttribute) {
      button.removeAttribute('aria-busy');
    }
  }

  // toggle sends follow or unfollow, then redraws from the server's profile. The
  // label never changes while the call is out. Focus ends on the button now in
  // its place.
  function toggle(action, button, message) {
    if (busy || !button) {
      return Promise.resolve(false);
    }
    busy = true;
    hideError();
    setBusy(button, true);
    function done() {
      busy = false;
      setBusy(button, false);
    }
    function fail(text) {
      done();
      if (text !== null) {
        showError(text);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return post(action).then(function (answer) {
      if (!answer.ok) {
        var line = refusal(answer, action);
        if (action === 'follow' && answer.status === 409) {
          // The server decides whether Follow still applies (can_follow): it
          // stays after the follow cap, and goes when the person cannot be
          // followed right now. Focus stays on the control used, or goes to More
          // when that control is gone (09-REVIEW WR-B05).
          return refresh().then(function (drawn) {
            var out = fail(line);
            if (drawn) {
              if (els.follow && els.follow.hidden === false) {
                els.follow.focus();
              } else if (els.more) {
                els.more.focus();
              }
            }
            return out;
          });
        }
        return fail(line);
      }
      return refresh().then(function (drawn) {
        done();
        if (!drawn) {
          return false;
        }
        say(message);
        var next = action === 'follow' ? els.unfollow : els.follow;
        if (next && next.hidden === false) {
          next.focus();
        } else if (els.more) {
          els.more.focus();
        }
        return true;
      });
    }, function () {
      return fail(offlineOr(action));
    });
  }

  function follow() {
    return toggle('follow', els.follow, 'You followed ' + username + '.');
  }

  function unfollow() {
    return toggle('unfollow', els.unfollow, 'You unfollowed ' + username + '.');
  }

  // ---- The Notify me bell (plan 09-24, D-08, UI-SPEC 1d) ----------------------

  // toggleBell sends the opposite of the bell's pressed state, then sets the
  // pressed state from the server's saved answer and says the status line. A 409
  // shows the server's sentence and leaves the state. Focus stays on the bell.
  function toggleBell() {
    if (busy || !els.bell || els.bell.hidden === true) {
      return Promise.resolve(false);
    }
    var want = els.bell.getAttribute('aria-pressed') !== 'true';
    busy = true;
    hideError();
    setBusy(els.bell, true);
    function done() {
      busy = false;
      setBusy(els.bell, false);
      els.bell.focus();
    }
    function fail(text) {
      done();
      if (text !== null) {
        showError(text);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return postJSON('notify', { on: want }).then(function (answer) {
      if (!answer.ok) {
        var line = refusal(answer, 'notify');
        if (answer.status === 409) {
          // The follow may have ended since the page was drawn: draw it again,
          // so a bell that no longer applies is taken away (WR-B03).
          return refresh().then(function () {
            var out = fail(line);
            if (els.bell.hidden === true && els.more) {
              els.more.focus();
            }
            return out;
          });
        }
        return fail(line);
      }
      var saved = answer.body && typeof answer.body.notify === 'boolean' ? answer.body.notify : want;
      els.bell.setAttribute('aria-pressed', saved ? 'true' : 'false');
      done();
      say(saved
        ? 'You will be notified when ' + username + ' posts.'
        : 'You will not be notified when ' + username + ' posts.');
      return true;
    }, function () {
      return fail(offlineOr('notify'));
    });
  }

  // ---- Mute and Unmute (plan 09-20, UI-SPEC 1e) -------------------------------

  // isMuted reads the state the server drew: the label and data-muted are
  // written together and only ever redrawn from the refetched profile.
  function isMuted() {
    return !!els.mute && els.mute.getAttribute('data-muted') === 'true';
  }

  // toggleMute sends mute or unmute at once, with no confirmation, then redraws
  // from the server's profile and says the status line. The person is never told:
  // this sends nothing to them and shows nothing of the muted person's own page.
  // Focus ends on More, where the menu that held the item was opened from, with
  // no ring when a tap chose it (byPointer, quick 261202-shs).
  function toggleMute(byPointer) {
    if (busy || !els.mute) {
      return Promise.resolve(false);
    }
    var action = isMuted() ? 'unmute' : 'mute';
    var message = action === 'mute'
      ? username + ' is muted. Their reports still show.'
      : username + ' is unmuted.';
    busy = true;
    hideError();
    setBusy(els.mute, true);
    function done() {
      busy = false;
      setBusy(els.mute, false);
    }
    function fail(text) {
      done();
      if (text !== null) {
        showError(text);
      }
      if (els.more) {
        focusAfter(els.more, byPointer);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return post(action).then(function (answer) {
      if (!answer.ok) {
        return fail(refusal(answer, action));
      }
      // The server kept it. Draw the expected label now; the refetch below
      // overrides it with the server's own flag when it sends one.
      drawMute(action === 'mute');
      return refresh().then(function (drawn) {
        done();
        if (!drawn) {
          return false;
        }
        say(message);
        if (els.more) {
          focusAfter(els.more, byPointer);
        }
        return true;
      });
    }, function () {
      return fail(offlineOr(action));
    });
  }

  // ---- The More menu ----------------------------------------------------------
  //
  // Quick 261202-pmr (owner 2026-12-02): at 900px and up the menu is the small
  // popover under More. Under 900px the same menu opens as a bottom sheet. It is
  // moved to the body level beside a dim layer while it is open, because on the
  // phone the page scrolls inside .app-content and iPhone Safari has clipped a
  // fixed layer inside a scroller before. The page stops scrolling, Cancel shows,
  // and Escape, Cancel, a tap on the dim layer and Tab put focus back on More.
  // The width test is the stylesheet's own (min-width: 900px); a browser with no
  // matchMedia gets the popover.
  //
  // Amended 2026-12-02 (owner, quick 261202-shs): "the sheet looks off, can you
  // make the placement more smooth". The sheet slides up and the dim fades in;
  // a close slides it down and puts it home when the slide ends, at once with
  // reduced motion. data-sheet-away marks the start and end frames (person.css).
  // A tap open puts focus on the sheet itself (tabindex -1, no ring), so iPhone
  // Safari draws no ring on Mute; a keyboard open still puts focus on Mute.

  var WIDE = '(min-width: 900px)';
  var REDUCE = '(prefers-reduced-motion: reduce)';
  var SLIDE_MS = 260; // the 240ms slide in person.css, and a frame to spare
  var sheetOn = false;
  var sheetHome = null;
  var sheetNext = null;
  var sheetDim = null;
  var sheetClosing = false;
  var sheetTimer = null;

  // focusAfter moves focus with no ring after a tap: iPhone Safari rings a
  // script focus that follows another script focus, even after a tap.
  // A keyboard move keeps the plain focus and its ring.
  function focusAfter(node, byPointer) {
    if (byPointer) {
      node.focus({ focusVisible: false });
    } else {
      node.focus();
    }
  }

  function phoneWidth() {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return false;
    }
    return !window.matchMedia(WIDE).matches;
  }

  function reducedMotion() {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return false;
    }
    return window.matchMedia(REDUCE).matches;
  }

  function dimLayer() {
    if (!sheetDim) {
      sheetDim = document.createElement('div');
      sheetDim.className = 'person-sheet-dim';
      sheetDim.setAttribute('aria-hidden', 'true');
      sheetDim.hidden = true;
      // Its own click handler, so iPhone Safari sends the tap at all.
      sheetDim.addEventListener('click', function () {
        closeMenu(true, true);
      });
    }
    return sheetDim;
  }

  function openSheet() {
    var body = document.body;
    if (!body || !els.menu.parentNode) {
      return;
    }
    sheetOn = true;
    sheetHome = els.menu.parentNode;
    sheetNext = els.menu.nextSibling;
    var dim = dimLayer();
    body.appendChild(dim);
    body.appendChild(els.menu);
    dim.setAttribute('data-sheet-away', 'true');
    els.menu.setAttribute('data-sheet-away', 'true');
    dim.hidden = false;
    els.menu.setAttribute('data-sheet', 'true');
    els.menu.setAttribute('tabindex', '-1');
    if (els.moreCancel) {
      els.moreCancel.hidden = false;
    }
    if (document.documentElement) {
      document.documentElement.setAttribute('data-person-sheet', 'true');
    }
  }

  function closeSheet() {
    if (!sheetOn) {
      return;
    }
    sheetOn = false;
    els.menu.removeAttribute('data-sheet');
    els.menu.removeAttribute('data-sheet-away');
    els.menu.removeAttribute('tabindex');
    if (els.moreCancel) {
      els.moreCancel.hidden = true;
    }
    if (sheetDim) {
      sheetDim.hidden = true;
      sheetDim.removeAttribute('data-sheet-away');
    }
    if (sheetHome) {
      var next = sheetNext && sheetNext.parentNode === sheetHome ? sheetNext : null;
      sheetHome.insertBefore(els.menu, next);
    }
    sheetHome = null;
    sheetNext = null;
    if (document.documentElement) {
      document.documentElement.removeAttribute('data-person-sheet');
    }
  }

  // slideIn runs once the sheet is drawn at its start frame: reading its height
  // makes the browser lay that frame out, so dropping data-sheet-away starts the
  // slide up and the fade in.
  function slideIn() {
    void els.menu.offsetHeight;
    els.menu.removeAttribute('data-sheet-away');
    if (sheetDim) {
      sheetDim.removeAttribute('data-sheet-away');
    }
  }

  // endClose hides the menu and puts it home: after the slide down, or at once.
  function endClose() {
    if (sheetTimer !== null) {
      window.clearTimeout(sheetTimer);
      sheetTimer = null;
    }
    sheetClosing = false;
    els.menu.hidden = true;
    els.menu.removeAttribute('inert');
    closeSheet();
  }

  // A turn of the phone or a resized window that crosses 900px closes the menu.
  function watchWidth() {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return;
    }
    var mq = window.matchMedia(WIDE);
    var onChange = function () {
      if (menuOpen()) {
        closeMenu(true);
      }
    };
    if (typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', onChange);
    } else if (typeof mq.addListener === 'function') {
      mq.addListener(onChange);
    }
  }

  // A sheet that is sliding down counts as closed.
  function menuOpen() {
    return !!els.menu && els.menu.hidden === false && !sheetClosing;
  }

  function menuItems() {
    var all = els.menu ? els.menu.querySelectorAll('[role="menuitem"]') : [];
    var out = [];
    for (var i = 0; i < all.length; i++) {
      if (all[i].hidden !== true) {
        out.push(all[i]);
      }
    }
    return out;
  }

  var outsideBound = false;

  function onOutsideClick(evt) {
    var target = evt && evt.target;
    if (els.more && els.more.contains(target)) {
      return;
    }
    if (els.menu && els.menu.contains(target)) {
      return;
    }
    // On the phone the tap lands on the dim layer, so focus goes back to More.
    // Only a tap or a mouse reaches the dim layer.
    closeMenu(sheetOn, !!evt && (evt.detail > 0 || target === sheetDim));
  }

  // byPointer says a tap or a mouse opened it (quick 261202-shs).
  function openMenu(byPointer) {
    if (!els.menu || !els.more || menuOpen()) {
      return;
    }
    if (sheetClosing) {
      endClose();
    }
    if (phoneWidth()) {
      openSheet();
    }
    els.menu.hidden = false;
    if (sheetOn) {
      slideIn();
    }
    els.more.setAttribute('aria-expanded', 'true');
    if (!outsideBound) {
      document.addEventListener('click', onOutsideClick, true);
      outsideBound = true;
    }
    if (sheetOn && byPointer) {
      focusAfter(els.menu, true);
      return;
    }
    var items = menuItems();
    if (items.length > 0) {
      items[0].focus();
    }
  }

  // byPointer says a tap or a mouse closed it: on the phone, More then takes
  // focus with no ring. The laptop popover keeps its plain focus.
  function closeMenu(restoreFocus, byPointer) {
    if (!els.menu || !els.more || !menuOpen()) {
      return;
    }
    var wasSheet = sheetOn;
    els.more.setAttribute('aria-expanded', 'false');
    if (outsideBound) {
      document.removeEventListener('click', onOutsideClick, true);
      outsideBound = false;
    }
    if (sheetOn && !reducedMotion()) {
      sheetClosing = true;
      // Nothing in it can take focus or a tap while it slides down.
      els.menu.setAttribute('inert', '');
      els.menu.setAttribute('data-sheet-away', 'true');
      if (sheetDim) {
        sheetDim.setAttribute('data-sheet-away', 'true');
      }
      sheetTimer = window.setTimeout(endClose, SLIDE_MS);
    } else {
      endClose();
    }
    if (restoreFocus) {
      focusAfter(els.more, wasSheet && !!byPointer);
    }
  }

  // A click with detail 0 came from Enter or Space; a tap or a mouse sends 1.
  function onMoreClick(evt) {
    if (menuOpen()) {
      closeMenu(true, !!evt && evt.detail > 0);
    } else {
      openMenu(!!evt && evt.detail > 0);
    }
  }

  function onMoreKeydown(evt) {
    if (evt.key === 'ArrowDown' && !menuOpen()) {
      evt.preventDefault();
      openMenu();
    }
  }

  function onMenuKeydown(evt) {
    var items = menuItems();
    var at = items.indexOf(document.activeElement);
    switch (evt.key) {
      case 'ArrowDown':
        evt.preventDefault();
        if (items.length > 0) {
          items[(at + 1) % items.length].focus();
        }
        break;
      case 'ArrowUp':
        evt.preventDefault();
        if (items.length > 0) {
          items[(at <= 0 ? items.length : at) - 1].focus();
        }
        break;
      case 'Home':
        evt.preventDefault();
        if (items.length > 0) {
          items[0].focus();
        }
        break;
      case 'End':
        evt.preventDefault();
        if (items.length > 0) {
          items[items.length - 1].focus();
        }
        break;
      case 'Escape':
        evt.preventDefault();
        closeMenu(true);
        break;
      case 'Tab':
        // The sheet sits at the end of the page, so Tab would leave focus there.
        if (sheetOn) {
          evt.preventDefault();
          closeMenu(true);
        } else {
          closeMenu(false);
        }
        break;
      case 'Enter':
      case ' ':
        evt.preventDefault();
        if (at >= 0) {
          choose(items[at]);
        }
        break;
      default:
        break;
    }
  }

  // choose runs the item the person picked. Remove follower and Block ask first;
  // Mute and Unmute take effect at once. evt is the click; Enter and Space on
  // an item send none, so they keep the keyboard ring.
  function choose(item, evt) {
    // An item pressed while the sheet slides down does nothing.
    if (sheetClosing) {
      return;
    }
    var byPointer = sheetOn && !!evt && evt.detail > 0;
    if (item === els.moreCancel) {
      closeMenu(true, byPointer);
      return;
    }
    closeMenu(false);
    if (item === els.mute) {
      toggleMute(byPointer);
    } else if (item === els.removeFollower) {
      ask('remove-follower', byPointer);
    } else if (item === els.block) {
      ask('block', byPointer);
    }
  }

  // ---- The confirm box --------------------------------------------------------

  function canAskInBox() {
    return !!els.confirm && typeof els.confirm.showModal === 'function';
  }

  function ask(kind, byPointer) {
    var box = BOX[kind];
    if (!box || busy) {
      return;
    }
    asking = kind;
    boxByTap = !!byPointer;
    if (!canAskInBox()) {
      if (window.confirm(box.title(username))) {
        runConfirmed();
      }
      asking = '';
      return;
    }
    els.confirmTitle.textContent = box.title(username);
    var text = els.confirmText;
    while (text.firstChild) {
      text.removeChild(text.firstChild);
    }
    for (var i = 0; i < box.texts.length; i++) {
      var p = document.createElement('p');
      p.textContent = box.texts[i];
      text.appendChild(p);
    }
    els.confirmGo.textContent = box.go;
    if (els.confirmError) {
      els.confirmError.textContent = '';
      els.confirmError.hidden = true;
    }
    els.confirm.showModal();
    // The native box opens with focus on the question, so no button looks
    // chosen and nothing is sent until the confirm button is pressed.
    els.confirmTitle.focus();
  }

  function closeConfirm() {
    if (els.confirm && els.confirm.open) {
      els.confirm.close();
    }
  }

  // runConfirmed sends the asked action. On success the box closes and the page
  // redraws; on a refusal the box stays open with the sentence inside it.
  function runConfirmed() {
    var kind = asking;
    if (busy || !BOX[kind]) {
      return Promise.resolve(false);
    }
    busy = true;
    if (els.confirmGo) {
      els.confirmGo.disabled = true;
    }
    if (els.confirmCancel) {
      els.confirmCancel.disabled = true;
    }
    function settle() {
      busy = false;
      if (els.confirmGo) {
        els.confirmGo.disabled = false;
      }
      if (els.confirmCancel) {
        els.confirmCancel.disabled = false;
      }
    }
    function fail(text) {
      settle();
      if (text === null) {
        return false;
      }
      if (canAskInBox() && els.confirm.open) {
        setText(els.confirmError, text);
        els.confirmError.hidden = false;
        els.confirmTitle.focus();
      } else {
        showError(text);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return post(kind).then(function (answer) {
      if (!answer.ok) {
        return fail(refusal(answer, kind));
      }
      settle();
      asking = '';
      if (kind === 'block') {
        // The box closes after the page knows it is blocked, so its close
        // handler does not send focus back to a More button that is hidden.
        blockedNow = true;
        closeConfirm();
        showBlocked();
        return true;
      }
      closeConfirm();
      if (els.removeFollower) {
        els.removeFollower.hidden = true;
      }
      say(username + ' no longer follows you.');
      return refresh().then(function () { return true; });
    }, function () {
      return fail(offlineOr(kind));
    });
  }

  // ---- Unblock ----------------------------------------------------------------

  // unblock undoes the block with no confirmation and reloads, so the server
  // draws a normal profile, or the not found page if they can no longer be seen.
  function unblock() {
    if (busy) {
      return Promise.resolve(false);
    }
    busy = true;
    hideError();
    setBusy(els.unblock, true);
    function fail(text) {
      busy = false;
      setBusy(els.unblock, false);
      if (text !== null) {
        showError(text);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return post('unblock').then(function (answer) {
      if (!answer.ok) {
        return fail(refusal(answer, 'unblock'));
      }
      say(username + ' is unblocked.');
      reload();
      return true;
    }, function () {
      return fail(offlineOr('unblock'));
    });
  }

  // ---- The Followers and Following links (quick 261201-jma) -------------------

  // Quick 261201-jma (owner 2026-12-01: "that opens like a small pop-up. What if
  // I have like 100 people that I'm following?"): the two counts are links to the
  // list pages, so there is no window to open here. listHref is the address of
  // one list page for the current username.
  function listHref(kind) {
    return '/u/' + encodeURIComponent(username) + '/' + kind;
  }

  // ---- Wiring -----------------------------------------------------------------

  function on(node, type, fn) {
    if (node) {
      node.addEventListener(type, fn);
    }
  }

  function init() {
    if (inited) {
      return;
    }
    page = byId('person-page');
    if (!page) {
      return;
    }
    inited = true;
    username = page.getAttribute('data-username') || '';
    var ids = {
      live: 'notice-live', header: 'person-header', reports: 'person-reports-section',
      error: 'person-action-error', follow: 'person-follow', unfollow: 'person-unfollow',
      bell: 'person-bell', more: 'person-more', menu: 'person-more-menu', mute: 'person-mute-item', removeFollower: 'person-remove-follower',
      moreCancel: 'person-more-cancel',
      block: 'person-block', blocked: 'person-blocked', blockedTitle: 'person-blocked-title',
      blockedError: 'person-blocked-error', unblock: 'person-unblock',
      followersButton: 'person-followers-button', followingButton: 'person-following-button',
      followersCount: 'person-followers-count', followersWord: 'person-followers-word',
      followingCount: 'person-following-count', followingWord: 'person-following-word',
      confirm: 'person-confirm', confirmTitle: 'person-confirm-title',
      confirmText: 'person-confirm-text', confirmError: 'person-confirm-error',
      confirmCancel: 'person-confirm-cancel', confirmGo: 'person-confirm-go',
      rating: 'person-rating'
    };
    for (var key in ids) {
      if (Object.prototype.hasOwnProperty.call(ids, key)) {
        els[key] = byId(ids[key]);
      }
    }
    if (username === '') {
      return;
    }

    // Quick 261113-t4y (owner decision 2026-11-13): on your own page a username
    // saved from the edit window (profile-edit.js) changes the name every call
    // here is sent under, so the copy this script holds follows it. Nothing else
    // on the page holds the old name.
    if (typeof document.addEventListener === 'function') {
      document.addEventListener('pinalert:username-changed', function (evt) {
        var next = evt && evt.detail && evt.detail.username;
        if (typeof next === 'string' && next !== '') {
          username = next;
          // Quick 261201-jma: the two count links follow the new name too.
          if (els.followersButton) {
            els.followersButton.setAttribute('href', listHref('followers'));
          }
          if (els.followingButton) {
            els.followingButton.setAttribute('href', listHref('following'));
          }
        }
      });
    }

    // The server drew the rating box only because it said this reader may rate,
    // and wrote their rating into data-your-rating.
    if (els.rating) {
      mountRating(parseInt(els.rating.getAttribute('data-your-rating'), 10) || 0);
    }

    on(els.follow, 'click', function () { follow(); });
    on(els.unfollow, 'click', function () { unfollow(); });
    on(els.bell, 'click', function () { toggleBell(); });
    on(els.more, 'click', onMoreClick);
    on(els.more, 'keydown', onMoreKeydown);
    on(els.menu, 'keydown', onMenuKeydown);
    // A touch listener, so iPhone Safari paints the :active press fill.
    if (els.menu) {
      els.menu.addEventListener('touchstart', function () {}, { passive: true });
    }
    on(els.mute, 'click', function (evt) { choose(els.mute, evt); });
    on(els.removeFollower, 'click', function (evt) { choose(els.removeFollower, evt); });
    on(els.block, 'click', function (evt) { choose(els.block, evt); });
    on(els.moreCancel, 'click', function (evt) { choose(els.moreCancel, evt); });
    watchWidth();
    on(els.unblock, 'click', function () { unblock(); });
    on(els.confirmGo, 'click', function (evt) {
      boxByTap = boxByTap && !!evt && evt.detail > 0;
      runConfirmed();
    });
    on(els.confirmCancel, 'click', function (evt) {
      boxByTap = boxByTap && !!evt && evt.detail > 0;
      if (!busy) {
        closeConfirm();
      }
    });
    // Escape is the browser's cancel event, the same as Cancel except while an
    // action is being sent. There is no click handler on the box itself.
    on(els.confirm, 'cancel', function (evt) {
      boxByTap = false;
      if (busy) {
        evt.preventDefault();
      }
    });
    // A box opened and closed by taps from the phone sheet puts focus on More
    // with no ring (quick 261202-shs); a key keeps the ring.
    on(els.confirm, 'close', function () {
      asking = '';
      if (!blockedNow && els.more) {
        focusAfter(els.more, boxByTap);
      }
      boxByTap = false;
    });
  }

  // Amended 2026-12-02 (owner, "i had to refresh to see 3 followers"): a page
  // the browser brings back from its back-forward cache still shows the
  // counts and the Follow state it had, so it asks the server again, as the
  // feed does (feed.js pageshow). An ordinary load has persisted false.
  if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
    window.addEventListener('pageshow', function (evt) {
      if (evt && evt.persisted === true && inited && page) {
        refresh();
      }
    });
  }
  // The same when its tab or window is shown again after at least a second
  // away, since a follow or a removal may have been made on another page.
  var hiddenAt = 0;
  if (typeof document !== 'undefined' && typeof document.addEventListener === 'function') {
    document.addEventListener('visibilitychange', function () {
      if (document.visibilityState === 'hidden') {
        hiddenAt = Date.now();
        return;
      }
      if (hiddenAt !== 0 && Date.now() - hiddenAt >= 1000 && inited && page) {
        hiddenAt = 0;
        refresh();
      }
    });
  }

  if (typeof document !== 'undefined') {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', init);
    } else {
      init();
    }
  }

  return {
    init: init,
    follow: follow,
    unfollow: unfollow,
    toggleMute: toggleMute,
    toggleBell: toggleBell,
    openMenu: openMenu,
    closeMenu: closeMenu,
    ask: ask,
    unblock: unblock,
    refresh: refresh
  };
}());
